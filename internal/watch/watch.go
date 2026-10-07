package watch

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/fsnotify/fsnotify"
)

// eventBuffer is the event-channel buffer size. A single `git gc` was measured
// at ~155 raw kernel events and a `git gc` on a larger repository is worse, so
// the buffer is cheap insurance; overflow is still handled — it arrives on the
// Errors channel as ErrEventOverflow and the follow loop treats it as a
// refresh-now signal rather than as a failure.
const eventBuffer = 4096

// Sentinel errors carried by the typed Error below.
var (
	// ErrWatchLost means a path we registered is no longer in the kernel's
	// watch list. It is the signature of the silent stall D-12 forbids.
	ErrWatchLost = errors.New("watch registration lost")
	// ErrMissingPath means the path to register does not exist.
	ErrMissingPath = errors.New("watch path does not exist")
	// ErrDescriptorBudget means Add failed with EMFILE or ENOSPC: the watch set
	// could not be established in full, and a partially established set is
	// never silently accepted.
	ErrDescriptorBudget = errors.New("file descriptor budget exhausted")
)

// Error is the typed watch error: every failure names the operation and the
// path it concerns, so the caller can surface it (D-12) without guessing.
type Error struct {
	Op   string
	Path string
	Err  error
}

func (e *Error) Error() string {
	return fmt.Sprintf("watch %s %s: %v", e.Op, e.Path, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

// Watcher owns one fsnotify watcher and the bounded set it registered.
//
// The fsnotify watcher is deliberately unexported: registration goes through
// Register and ReAdd, so no caller can add a path that the bounded set — and
// its health invariant — does not know about.
type Watcher struct {
	raw *fsnotify.Watcher
	set *Set
	// expected is every path Register actually added: the expected-state
	// invariant Health compares the kernel's WatchList against. Without it a
	// removed directory produces a silent stall with no heartbeat to notice it
	// (Pitfall 4). It covers exactly Required plus Optional: a namespace
	// directory that git later prunes is not a lost registration, so it must
	// not turn a normal ref deletion into watcher death.
	expected []string
}

// New builds the bounded watch set for a repository's roots and creates the
// buffered fsnotify watcher. It registers nothing — call Register.
func New(roots Roots) (*Watcher, error) {
	set, err := Build(roots)
	if err != nil {
		return nil, err
	}
	raw, err := fsnotify.NewBufferedWatcher(eventBuffer)
	if err != nil {
		return nil, fmt.Errorf("watch: create watcher: %w", err)
	}
	return &Watcher{raw: raw, set: set}, nil
}

// LockPath reports whether path names a git lock file.
//
// This is the hard rule the cross-repo descriptor leak demanded: a lock file is
// never retained by the watch set. The predicate is the plain `.lock` suffix,
// and git's own ref grammar forbids ref names ending in `.lock`, so under the
// watch set's directories — every one of them inside the target repository's
// git tree, derived from `git rev-parse` and never from path data — the suffix
// names only transient locks. No real ref file, config or content path can
// match it, which is what makes releasing every match safe: the parent
// directory's own NOTE_WRITE event still arms the debounce, so no refresh
// signal lives in a lock file's registration.
func LockPath(path string) bool {
	return strings.HasSuffix(filepath.Base(path), ".lock")
}

// Release unconditionally deregisters path with the kernel.
//
// It is the counterpart of Drop for paths whose registration is never
// coverage: a lock file's descriptor is a liability, not a watch. fsnotify's
// kqueue backend registers children of a watched directory internally — they
// never appear in WatchList — but Remove resolves a path internally, so a
// path known to be registered is enough to close its descriptor. An
// already-gone or never-registered path is the normal case and is swallowed
// exactly the way Drop swallows it: there is no registration left to hold a
// descriptor, which is the only outcome this function exists to produce.
//
// It is called from three places, and the redundancy is the point: at
// registration (the startup sweep, because fsnotify's enumeration opens every
// child's descriptor inside Add, before any event can be observed), on the
// Create event (the fast path in the follow loop, which may run ahead of
// fsnotify's own announce-before-open), and from Drop for a still-present lock
// (the tick re-release, which closes the re-enumeration window: kqueue's
// dirChange re-opens descriptors for children it finds on any later directory
// write).
func (w *Watcher) Release(path string) {
	_ = w.raw.Remove(path)
}

// sweepLockChildren releases every lock file directly inside a just-registered
// directory.
//
// Why here: fsnotify's kqueue backend enumerates a watched directory's direct
// children inside Add itself (watchDirectoryFiles -> internalWatch), opening
// an O_EVTONLY — lsof "read mode" — descriptor on each, including any
// `index.lock` already present. By the time Register returns, those descriptors
// exist; a registration-time sweep is the only layer that can close them
// without waiting for a Create event that a pre-existing file will never
// produce. Holding them is the reported symptom: a read-mode fd on a foreign
// repository's `.git/index.lock` blocks every commit in that repository, and a
// 0-byte lock left behind blocks it indefinitely.
func (w *Watcher) sweepLockChildren(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		// A directory that vanished between Add and the sweep is covered by
		// the health path, not here; a lock file that vanished with it is
		// already gone, which is the state this sweep exists to produce.
		return
	}
	for _, e := range entries {
		if LockPath(e.Name()) {
			w.Release(filepath.Join(dir, e.Name()))
		}
	}
}

// Register adds every required directory, then every optional directory that
// exists, then every discovered namespace directory.
//
// Required failures are fatal and typed: an absent required directory means the
// watch set cannot be established in full, and the fd-budget lock says a
// silently partial watch is strictly worse than a loud exit. Optional failures
// (a directory deleted between the Lstat and the Add) become diagnostics —
// absence is normal, not an error, and Add would otherwise hand back the raw
// os.Lstat error for a path that simply is not there.
//
// Namespace directories are repository-derived rather than fixed literals, so
// the same absent-skip rule applies, but with one exception: descriptor
// exhaustion stays fatal. A set that silently covers fewer namespaces than it
// declared is precisely the degraded mode D-12 forbids, and it must not be
// discoverable only as a diagnostic.
func (w *Watcher) Register() error {
	w.expected = nil
	for _, p := range w.set.Required {
		if err := w.raw.Add(p); err != nil {
			return classifyAddError(p, err)
		}
		w.sweepLockChildren(p)
		w.expected = append(w.expected, p)
	}
	for _, p := range w.set.Optional {
		if _, err := os.Lstat(p); err != nil {
			continue
		}
		if err := w.raw.Add(p); err != nil {
			w.set.Diagnostics = append(w.set.Diagnostics,
				fmt.Sprintf("optional watch directory %s could not be added: %v", p, err))
			continue
		}
		w.sweepLockChildren(p)
		w.expected = append(w.expected, p)
	}
	for _, p := range w.set.Namespaces {
		// IsDir, not just "Lstat succeeded": the namespace list is derived by
		// a ReadDir walk in Build and consumed here, and a path swapped for a
		// regular file or a symlink in that window must be skipped. fsnotify
		// follows a symlink on a user Add, which would extend the watch set
		// outside the git directory, and a file watch is a registration the
		// directory-only invariant never sanctioned (WR-02, T-04-01).
		fi, err := os.Lstat(p)
		if err != nil || !fi.IsDir() {
			continue
		}
		if err := w.raw.Add(p); err != nil {
			if errors.Is(err, syscall.EMFILE) || errors.Is(err, syscall.ENOSPC) {
				return classifyAddError(p, err)
			}
			w.set.Diagnostics = append(w.set.Diagnostics,
				fmt.Sprintf("namespace watch directory %s could not be added: %v", p, err))
			continue
		}
		w.sweepLockChildren(p)
	}
	sort.Strings(w.expected)
	return nil
}

// WatchList returns the paths currently registered with the kernel, sorted.
func (w *Watcher) WatchList() []string {
	list := append([]string{}, w.raw.WatchList()...)
	sort.Strings(list)
	return list
}

// WatchDir extends the watch set to a namespace directory that did not exist
// when the watcher registered: the runtime half of namespace coverage.
//
// Add is the right call here, and re-adding is not merely cosmetic: fsnotify
// registers a directory it discovers inside another watch with
// NOTE_DELETE|NOTE_RENAME only and never enumerates it, while an explicit Add
// registers NOTE_WRITE on the directory and walks its direct children
// (backend_kqueue.go addWatch -> watchDirectoryFiles -> internalWatch). That is
// exactly what makes a later ref write inside the directory observable.
//
// There is deliberately no in-memory "already covered" shortcut. The kernel's
// registration is dropped the moment git removes the directory (the kqueue
// backend calls remove() on every Remove or Rename event), while an in-memory
// list would keep naming it — so a namespace that git deletes and recreates
// would be skipped forever and the follower would go permanently stale
// (CR-01). Add is idempotent where it matters (kqueue returns early for an
// already-watched path; inotify merges flags with IN_MASK_ADD), and it is the
// only way to upgrade a delete/rename-only registration to a write
// registration.
//
// The subtree is covered, not just the named directory: a namespace created
// together with its descendants in one git command leaves every descendant
// write-invisible when only the named directory is added (CR-02), and the walk
// that closes it reuses the build-time depth bound so the runtime path cannot
// become the fd bomb maxNamespaceDepth exists to prevent.
//
// A refusal is loud: a path that is not a directory under the ref or log trees
// returns a typed error rather than being ignored. A path that is already gone
// returns nil — the Create event raced the directory's own removal, and there
// is nothing left to cover.
func (w *Watcher) WatchDir(path string) error {
	if !w.set.NamespaceDir(path) {
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return &Error{Op: "watchdir", Path: path, Err: errors.New("not a directory under the ref or log trees")}
	}
	if err := w.addNamespaceDir(path); err != nil {
		return err
	}
	for _, child := range w.set.NamespaceDescendants(path) {
		if err := w.addNamespaceDir(child); err != nil {
			return err
		}
	}
	return nil
}

// addNamespaceDir registers one namespace directory explicitly. It is the
// single registration path of the runtime half of coverage, so the typed error
// and the refused paths are identical wherever a runtime directory is added.
//
// A directory that vanished between the caller's check and fsnotify's own
// Lstat (backend addWatch) comes back as a raw ENOENT. It is the documented
// benign race — a fast `git branch hot/x && git branch -d hot/x` is ref churn,
// not watcher death — so it returns nil instead of the loudest possible
// failure. A genuine error stays typed and loud.
func (w *Watcher) addNamespaceDir(path string) error {
	if err := w.raw.Add(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil // the Create event raced the directory's own removal
		}
		return watchError("watchdir", path, err)
	}
	return nil
}

// Health returns a typed error naming the first expected path that is no longer
// registered. Call it after any Remove or Rename event that names a registered
// directory: fsnotify re-adds only the directory itself after an external
// recreation, never the user-added state or the children, so a recreation that
// is not noticed becomes a silent stall (Pitfall 3).
func (w *Watcher) Health() error {
	registered := make(map[string]struct{}, len(w.expected))
	for _, p := range w.raw.WatchList() {
		registered[p] = struct{}{}
	}
	for _, p := range w.expected {
		if _, ok := registered[p]; !ok {
			return &Error{Op: "health", Path: p, Err: ErrWatchLost}
		}
	}
	return nil
}

// ReAdd re-registers a path that was lost. It is the transparent resubscribe
// D-12 calls normal and invisible; a path that cannot be re-added comes back as
// a typed error instead of a panic or a silent no-op.
func (w *Watcher) ReAdd(path string) error {
	if _, err := os.Lstat(path); err != nil {
		return &Error{Op: "readd", Path: path, Err: fmt.Errorf("%w: %v", ErrMissingPath, err)}
	}
	if err := w.raw.Add(path); err != nil {
		return watchError("readd", path, err)
	}
	return nil
}

// Remove deregisters a path. The watcher normally loses registrations on its
// own — detecting that is Health's job — but a deliberate drop (and the test
// that exercises the health path) needs an explicit counterpart to ReAdd.
func (w *Watcher) Remove(path string) error {
	if err := w.raw.Remove(path); err != nil {
		return watchError("remove", path, err)
	}
	return nil
}

// Drop closes the registration fsnotify still holds for a path that no longer
// exists on disk, and reports whether it reaped one.
//
// It exists because a file watched through its parent directory can outlive
// its own registration: fsnotify sends the Create event *before* it opens a
// descriptor on the new file, so a path unlinked inside that window gets a
// live registration whose delete event will never arrive — the descriptor is
// then held for the life of the process. The soak finds exactly one such
// descriptor after ref churn (`.git/packed-refs.lock`), and it cannot be
// reached through the public API, because WatchList lists only what a caller
// explicitly added: fsnotify's directory scan registers children internally,
// where no enumeration can see them. The *path*, however, is public — it
// arrived as a Create event — and Remove resolves a path internally, so a path
// known to be gone is enough to release whatever registration is there.
//
// The existence check is enforced here rather than left to the caller: this is
// the one entry point that can end coverage, and a live path's registration is
// coverage. A path that still exists is left strictly alone — except a lock
// file (LockPath), whose registration is never coverage and whose descriptor
// is the cross-repo blocking symptom: kqueue's dirChange re-opens a child's
// descriptor on any later directory write while the file is on disk, so an
// existing lock is released anyway and the false return keeps the caller's
// reaper ring entry alive to release it again on every subsequent tick. The
// create-before-open race above (fsnotify announces the Create before it
// opens its own descriptor) is closed by that same tick re-release: the fast
// path may run ahead of the open, the tick always runs after it. Everything
// else about the drop is silent — a path fsnotify already reaped is the normal
// case (remove returns ErrNonExistentWatch) and needs no error channel to say
// so.
func (w *Watcher) Drop(path string) bool {
	if _, err := os.Lstat(path); err == nil {
		if LockPath(path) {
			w.Release(path)
			return false // the file is still there: the ring keeps its entry
		}
		return false
	}
	w.Release(path)
	return true
}

// Events exposes the kernel event channel. Every consumer must drain Errors
// alongside it: a loop that reads Events but never Errors is the silent-death
// signature (Pitfall 4).
func (w *Watcher) Events() <-chan fsnotify.Event { return w.raw.Events }

// Errors exposes the watcher's error channel.
func (w *Watcher) Errors() <-chan error { return w.raw.Errors }

// Set returns the watch set this watcher was built from.
func (w *Watcher) Set() *Set { return w.set }

// Diagnostics returns the non-fatal observations made while building and
// registering the set: absent required ref directories, optional directories
// that could not be added.
func (w *Watcher) Diagnostics() []string {
	return append([]string{}, w.set.Diagnostics...)
}

// Close releases the watcher and every descriptor it holds.
func (w *Watcher) Close() error { return w.raw.Close() }

// IsOverflow reports whether err is fsnotify's queue-overflow notification.
// Overflow means events were dropped, so the caller must refresh rather than
// treat it as a watcher failure.
func IsOverflow(err error) bool { return errors.Is(err, fsnotify.ErrEventOverflow) }

// watchError builds a typed error for one watch operation, classifying
// descriptor exhaustion so the fd-budget policy can be enforced by errors.Is.
func watchError(op, path string, err error) *Error {
	if errors.Is(err, syscall.EMFILE) || errors.Is(err, syscall.ENOSPC) {
		return &Error{Op: op, Path: path, Err: errors.Join(ErrDescriptorBudget, err)}
	}
	return &Error{Op: op, Path: path, Err: err}
}

// classifyAddError is watchError specialised to registration — the path the
// fd-budget policy is actually about.
func classifyAddError(path string, err error) *Error { return watchError("register", path, err) }
