// Package follow is the application tier that turns the watcher's filesystem
// events into refresh decisions: one debounce timer armed by events, one
// gc-invariant repository fingerprint as the refresh gate, and one emit per
// observable change.
//
// It is the only package that combines the watch tier (internal/watch) with
// the git tier (internal/git). The watch set says when to look; the
// fingerprint says whether anything observable changed; only a changed
// fingerprint reaches the extraction path. Wiring an event straight to a
// render is what produces roughly forty refreshes for one empty commit.
package follow

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/watch"
)

// debounceWindow is how long the follower waits for a burst of filesystem
// events to finish before it looks at the repository. Decision lock: 100 ms as
// an unexported constant — deliberately not a flag and not an environment
// override, because a tuning knob invites misconfiguring a value with a wide
// margin (observed bursts complete within ~30 ms against the 1 s budget).
//
// A debounce timer is NOT polling: it is armed only by a filesystem event and
// cannot fire on its own, so the zero-idle-CPU invariant holds. Nothing in
// this package creates a ticker, and nothing sleeps in a loop.
const debounceWindow = 100 * time.Millisecond

// extractAttempts is the double-read guard budget, inherited from gitlglive's
// `while (( ++attempt <= 4 ))` loop.
const extractAttempts = 4

// createdCap bounds the recency list of Create-announced paths the reaper
// walks. It is a recency window, not a repertoire: the paths that matter are
// the transient ones (git's lock files), and a bounded ring cannot grow with
// churn. Sixty-four is generous for that — a `git gc` announces roughly 155
// raw events, but the buffer-sized burst is exactly what the ring exists to
// survive, not to record in full.
const createdCap = 64

// Options are the window options one refresh extracts with: the same values
// cmd/efx-next resolves from --limit/--skip for the one-shot path, so a
// refresh is always the bounded window the CLI would have printed.
//
// Query is the optional search filter. It is a pointer so that nil means
// "unfiltered": a zero-valued struct cannot express that without a second
// boolean, and the unfiltered path must stay byte-identical to Phase 1's
// bounded extraction for the --follow regression net.
//
// A filter is a live lens (D-06), not a snapshot. The spec lives here and every
// refresh re-runs the traversal because extractWindow reads it — never because
// a caller filters a window it already holds.
type Options struct {
	Limit int
	Skip  int
	Query *git.SearchSpec
}

// EmitFunc receives one decoded window per refresh. The follower hands over
// the model value; the caller decides whether that becomes an NDJSON line, a
// full TTY repaint, or a test's counter.
type EmitFunc func(log.Window) error

// ErrWatcherDeath reports that the watch tier can no longer guarantee
// liveness: the event or error channel closed, a registered directory was lost
// and could not be re-added, or the repository state could not be read. It is
// the signature of the silent stall D-12 forbids, surfaced loudly instead.
var ErrWatcherDeath = errors.New("watcher death")

// Error is the typed follow error: every failure names the operation and, when
// one is involved, the path it concerns.
type Error struct {
	Op   string
	Path string
	Err  error
}

func (e *Error) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("follow %s: %v", e.Op, e.Err)
	}
	return fmt.Sprintf("follow %s %s: %v", e.Op, e.Path, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

// Follower owns the one debounce timer, the refresh gate and the watch tier.
type Follower struct {
	gitDir string
	// mu guards opts. SetLimit and SetQuery are called from the Bubble Tea
	// update loop while Run extracts on its own goroutine, so every read of the
	// mutable options takes this mutex: extractWindow snapshots them once at the
	// top and never touches f.opts again.
	mu   sync.Mutex
	opts Options
	emit EmitFunc
	// emitMu serializes every emission. The follower's goroutine and the update
	// loop's forced-refresh path can both trigger one, so the serialization
	// lives here rather than being assumed by the caller: two concurrent
	// refreshes must never interleave their frames.
	emitMu sync.Mutex
	// refreshMu makes a refresh atomic with respect to another refresh. A
	// forced refresh takes it with TryLock and gives up when a debounced one is
	// already in flight, so a keypress during a refresh is a no-op rather than
	// a queue that blocks the update loop.
	refreshMu sync.Mutex
	// watcher is the only fsnotify watcher in this package: registration goes
	// through internal/watch, so no path outside the bounded set can ever be
	// added and the health invariant always covers everything registered.
	watcher *watch.Watcher
	// created is the bounded recency list of paths fsnotify announced with a
	// Create event, reaped on tick once they no longer exist. It is the only
	// handle on the registrations fsnotify creates internally for files inside
	// a watched directory: those never appear in WatchList(), so a path whose
	// creation raced its own unlink keeps its descriptor with no way to find
	// it — except through the Create event that named it first (watch.Drop).
	//
	// It is touched only from Run's goroutine, by onEvent and onTick, so it
	// needs no lock.
	created []string
	// lastFP is the fingerprint of the repository state the last emitted
	// window reflects. It is the gate: an event burst whose fingerprint lands
	// back on this value emits nothing.
	lastFP string
	// stale records that the options moved since the last extraction took its
	// snapshot, so the window that extraction is producing no longer describes
	// the live lens. SetQuery writes it, extractWindow clears it in the same
	// critical section as the snapshot it protects, and the refresh paths read
	// it to decide whether to extract again.
	//
	// It is what keeps a filter applied mid-refresh from being lost twice over:
	// ForceRefresh's TryLock gives way to the refresh already in flight (whose
	// snapshot predates the query), and onTick's fingerprint gate then refuses
	// to re-extract a repository that has not changed — leaving `filter:` in
	// the footer over an unfiltered body with no way back (WR-01).
	stale bool
	// timer is the one and only timer in this package, and it is created
	// stopped. Every arm is an event; nothing re-arms it on a schedule.
	timer *time.Timer
}

// New registers the bounded watch set for a repository's roots and computes the
// initial fingerprint, without emitting anything (the initial-emission contract
// lives on Run).
//
// Registration happens here, before Run emits, which is what makes the first
// emitted line a readiness signal: a reader that has seen it knows the watch
// set is registered and cannot race the next git operation against
// registration.
func New(roots watch.Roots, opts Options, emit EmitFunc) (*Follower, error) {
	if emit == nil {
		return nil, &Error{Op: "new", Path: roots.GitDir, Err: errors.New("nil emit callback")}
	}
	w, err := watch.New(roots)
	if err != nil {
		return nil, &Error{Op: "new", Path: roots.GitDir, Err: err}
	}
	if err := w.Register(); err != nil {
		_ = w.Close()
		return nil, &Error{Op: "new", Path: roots.GitDir, Err: err}
	}
	f := &Follower{
		gitDir:  roots.GitDir,
		opts:    opts,
		emit:    emit,
		watcher: w,
		timer:   newStoppedTimer(),
	}
	fp, err := f.fingerprint(context.Background())
	if err != nil {
		_ = w.Close()
		return nil, &Error{Op: "new", Path: roots.GitDir, Err: err}
	}
	f.lastFP = fp
	return f, nil
}

// Run emits the initial window once and then loops until ctx is cancelled
// (returning nil) or the watcher dies (returning a typed error).
//
// Initial-emission contract, stated once and never restated: New emits
// nothing; Run emits the initial window exactly once before its loop; every
// later emit comes only from onTick and only when the fingerprint has changed.
// The initial window is what populates a TTY pane at startup rather than
// leaving it blank until the next commit, and it is the NDJSON stream's
// opening snapshot line. Because it reuses the state New() already recorded,
// the first tick after an idle period cannot produce a duplicate render.
func (f *Follower) Run(ctx context.Context) error {
	// The opening emission is a refresh like any other, so it takes refreshMu:
	// a forced refresh issued from the update loop must not interleave with it.
	f.refreshMu.Lock()
	err := f.refresh(ctx)
	f.refreshMu.Unlock()
	if err != nil {
		return err
	}

	events := f.watcher.Events()
	watchErrors := f.watcher.Errors()
	for {
		select {
		case <-ctx.Done():
			return nil

		case ev, ok := <-events:
			if !ok {
				return &Error{Op: "run", Path: f.gitDir, Err: errors.Join(ErrWatcherDeath, errors.New("event channel closed"))}
			}
			if err := f.onEvent(ev); err != nil {
				return err
			}

		case err, ok := <-watchErrors:
			if !ok {
				return &Error{Op: "run", Path: f.gitDir, Err: errors.Join(ErrWatcherDeath, errors.New("error channel closed"))}
			}
			if err == nil {
				continue
			}
			// Overflow means the kernel dropped events. It is a refresh-now
			// signal, not a failure: the fingerprint decides whether anything
			// actually changed, so a dropped event can never strand the view.
			if watch.IsOverflow(err) {
				if err := f.onTick(ctx); err != nil {
					return err
				}
				continue
			}
			return &Error{Op: "events", Path: f.gitDir, Err: err}

		case <-f.timer.C:
			if err := f.onTick(ctx); err != nil {
				return err
			}
		}
	}
}

// Diagnostics returns the non-fatal observations the watch tier made while
// building and registering the set: an absent required ref directory, a
// namespace directory that could not be added, a ref tree deeper than the
// watch bound.
//
// They are recorded rather than returned as errors because absence is a normal
// repository state, but they must not be swallowed either: a watch set that
// covers less than it declared is exactly the degradation D-12 requires to be
// visible. The production caller writes each one to stderr once, before the
// stream opens, so a degraded watch can never look like a healthy idle log.
func (f *Follower) Diagnostics() []string {
	return f.watcher.Diagnostics()
}

// Close releases the watcher and the descriptors it holds.
func (f *Follower) Close() error {
	f.timer.Stop()
	return f.watcher.Close()
}

// SetLimit updates the extraction budget the next refresh uses. The Bubble Tea
// update loop calls it on resize and on auto-load (D-08), so it takes the
// options mutex and returns immediately: no git fork happens here, and no
// caller ever builds argv.
//
// n is clamped to at least 1, because a non-positive budget would become
// --max-count=0 and silently empty the log. Nothing here arms a timer, starts
// a goroutine or touches the debounce window.
func (f *Follower) SetLimit(n int) {
	if n < 1 {
		n = 1
	}
	f.mu.Lock()
	f.opts.Limit = n
	f.mu.Unlock()
}

// SetQuery applies — or, with nil, clears — the live-lens filter (D-06). The
// spec pointer is stored, never copied into a snapshot: every later refresh
// re-runs the traversal, which is what makes a filter live rather than a
// one-time view of a window. The caller triggers the refresh itself
// (ForceRefresh), because the follower has no argument-less "something
// changed" signal to hang it on.
//
// The change also marks the options stale, which is the promise that makes the
// trigger optional: a refresh already in flight (the one ForceRefresh's TryLock
// gives way to) re-reads the options and re-extracts rather than emitting a
// window the new query no longer describes. Without it the correction would
// have to come from the caller, and the fingerprint gate would refuse to
// re-extract an unchanged repository.
//
// Same discipline as SetLimit: mutex-guarded, no I/O, nothing scheduled.
func (f *Follower) SetQuery(q *git.SearchSpec) {
	f.mu.Lock()
	f.opts.Query = q
	f.stale = true
	f.mu.Unlock()
}

// ForceRefresh bypasses the fingerprint gate and emits a window even when the
// repository has not changed: this is D-13's escape hatch, the `r` key's action
// and the trigger a filter application uses.
//
// A refresh already in flight wins: TryLock returns immediately and this call
// reports success without emitting, so a keypress during a refresh is a no-op
// rather than a queue that would block the update loop on a git fork. Nothing
// here arms a timer — a forced refresh is a user keypress, not a schedule, so
// the package's zero-polling invariant is unchanged.
//
// Giving way is not lossy for the one request that cannot be retried by hand:
// SetQuery marks the options stale, and the refresh this call deferred to
// re-reads them and re-extracts before it finishes (see refresh). The `r` key's
// re-extract is lossy in the same way, and is meant to be: the refresh already
// in flight emits a window of its own.
func (f *Follower) ForceRefresh(ctx context.Context) error {
	if !f.refreshMu.TryLock() {
		return nil
	}
	defer f.refreshMu.Unlock()
	return f.refresh(ctx)
}

// refresh extracts and emits unconditionally, storing the fingerprint the
// window reflects as the new gate value. It is the shared body of Run's opening
// emission (which must populate a pane at startup rather than leave it blank
// until the next commit) and of every forced refresh.
//
// The caller holds refreshMu.
func (f *Follower) refresh(ctx context.Context) error {
	for {
		win, settled, err := f.extractWindow(ctx)
		if err != nil {
			return err
		}
		// A window extracted from options that have since moved is dropped
		// rather than emitted: it would put a body under a marker that names a
		// different lens (WR-01). The iteration is bounded in practice by the
		// SetQuery calls that land mid-extraction, and only the last window of
		// the run is ever handed over.
		if f.staleOptions() {
			continue
		}
		if err := f.emitWindow(win); err != nil {
			return &Error{Op: "emit", Err: err}
		}
		f.lastFP = settled
		// The emit blocks on the caller's channel, so a SetQuery can land while
		// the window is being handed over. The gate cannot absorb that one — the
		// fingerprint has not changed — so the refresh runs once more rather
		// than leaving the frame a lens behind.
		if !f.staleOptions() {
			return nil
		}
	}
}

// emitWindow is the only path to the emit callback, so two concurrent refreshes
// cannot interleave their frames. The callback may block — a TUI's
// Program.Send is unbuffered — which is exactly why a second forced refresh
// gives up instead of queueing behind one.
func (f *Follower) emitWindow(win log.Window) error {
	f.emitMu.Lock()
	defer f.emitMu.Unlock()
	return f.emit(win)
}

// onEvent decides what one filesystem event means, and is the only place
// events are interpreted.
func (f *Follower) onEvent(ev fsnotify.Event) error {
	// Chmod (kqueue's NOTE_ATTRIB) is filtered out of the arm condition:
	// fsnotify's own documentation warns that attribute events fire very
	// frequently from Spotlight, backup and anti-virus software on macOS. The
	// fingerprint would reject any refresh they produced, so filtering them
	// here only saves the forks.
	//
	// The bit is *stripped*, not used to drop the whole event: a backend that
	// reports Chmod together with Write would otherwise lose the Write bit and
	// silence a real change (the same silent-stall class the health path
	// exists to prevent).
	ev.Op &^= fsnotify.Chmod
	if ev.Op == 0 {
		return nil
	}
	// A lock path is released the moment it is announced, before the debounce
	// fires: fsnotify's kqueue enumeration opened a read-mode descriptor on it
	// when its parent directory was registered (or when dirChange re-scanned
	// that directory), and a descriptor held on a lock file — a foreign
	// repository's index.lock above all — blocks that repository's commits.
	// fsnotify announced this event *before* it opens its own descriptor, so
	// the release can run ahead of the open and be a no-op; the ring entry
	// rememberCreated records below plus Drop's lock exception at the next
	// tick is the guaranteed second hit that closes that window. The event
	// still falls through to the ordinary flow: arming the debounce is what
	// makes that second hit happen.
	if watch.LockPath(ev.Name) {
		f.watcher.Release(ev.Name)
	}
	// A Create naming a ref namespace directory is a coverage event: extend
	// the watch set to the new directory before falling through to arm. It is
	// the runtime half of the coverage that Register performs at startup, and
	// it is required even though the Create event itself is already observable
	// — fsnotify's kqueue backend registers a directory it discovers inside
	// another watch with NOTE_DELETE|NOTE_RENAME only and never enumerates it,
	// so without this the *next* write inside the namespace is invisible.
	//
	// A failure here is watcher death, not a diagnostic: the watch set would
	// silently cover less than it declared, which is the degraded mode D-12
	// forbids (T-04-03).
	if ev.Op.Has(fsnotify.Create) && f.watcher.Set().NamespaceDir(ev.Name) {
		if err := f.watcher.WatchDir(ev.Name); err != nil {
			return &Error{Op: "coverage", Path: ev.Name, Err: errors.Join(ErrWatcherDeath, err)}
		}
	}
	// A Remove or Rename naming a registered directory is a liveness event,
	// not a content event: fsnotify re-adds only the directory itself after an
	// external recreation, never the user-added state or the children, so a
	// silent stall is the default outcome unless the watch is checked and
	// re-added. No timer is armed on this path — a blind refresh would paper
	// over the stall being repaired. A Remove naming a path *inside* a watched
	// directory (a deleted branch ref, say) is content and falls through.
	if ev.Op.Has(fsnotify.Remove) || ev.Op.Has(fsnotify.Rename) {
		if f.isRegistered(ev.Name) {
			return f.checkHealth(ev.Name)
		}
	}
	// Every Create is remembered, namespace directories included: fsnotify
	// sends this event before it opens its own descriptor, so it is the only
	// announcement a registration that outlives its file will ever get.
	if ev.Op.Has(fsnotify.Create) {
		f.rememberCreated(ev.Name)
	}
	f.arm()
	return nil
}

// rememberCreated records one Create-announced path in the bounded recency
// list the reaper walks. Duplicates are not collapsed: a path created twice is
// registered twice, and the newest entry is the one that matters, so
// collapsing would be bookkeeping with nothing to buy. The oldest entry is
// evicted once the list is full.
func (f *Follower) rememberCreated(name string) {
	if len(f.created) == createdCap {
		copy(f.created, f.created[1:])
		f.created = f.created[:createdCap-1]
	}
	f.created = append(f.created, name)
}

// reapCreated closes registrations fsnotify is still holding for
// Create-announced paths that no longer exist. The delete event that would
// close them normally never arrives when the file was unlinked inside the
// window between the Create event and fsnotify's own open, and the descriptor
// is then held for the life of the process — the accumulation the soak finds
// after ref churn, on a path no WatchList can enumerate.
//
// A path that still exists keeps its entry, and it leaves the list the moment
// it is gone. For a content file that is because its registration is real
// coverage; for a lock file (watch.LockPath) it is so Drop's lock exception
// re-releases the registration on every tick while the file lives — kqueue's
// dirChange re-opens the descriptor on any later directory write, and the
// reaper is what closes it again.
func (f *Follower) reapCreated() {
	if len(f.created) == 0 {
		return
	}
	kept := f.created[:0]
	for _, p := range f.created {
		if !f.watcher.Drop(p) {
			kept = append(kept, p)
		}
	}
	f.created = kept
}

// onTick is the refresh gate: it runs after a debounced event burst has
// ended, and emits only when the fingerprint moved. One empty commit emits
// roughly forty raw kernel events and one `git gc` roughly 155; this is the
// step that turns "exactly one refresh per change" into an achieved number
// rather than an aspiration.
func (f *Follower) onTick(ctx context.Context) error {
	// The whole tick is one refresh: holding refreshMu is what makes a forced
	// refresh from the update loop a no-op instead of an interleaved second
	// extraction.
	f.refreshMu.Lock()
	defer f.refreshMu.Unlock()

	// The reaper runs before the fingerprint gate can return early: returning a
	// churned repository's descriptor count to its baseline is not conditional
	// on the repository having changed, and this tick is the end of the same
	// debounced burst that produced the transient paths.
	f.reapCreated()

	fp, err := f.fingerprint(ctx)
	if err != nil {
		return err
	}
	// The fingerprint is the gate, but it is not the only reason to extract: a
	// query that moved since the last extraction changes what the window should
	// contain without changing the repository at all.
	if fp == f.lastFP && !f.staleOptions() {
		return nil // nothing observable changed
	}
	return f.refresh(ctx)
}

// staleOptions reports whether the options moved since the last extraction
// snapshotted them: the refresh paths' re-run condition. It reads under the
// options mutex, the same one SetQuery writes under, so a query can never be
// seen as applied while the extraction that ignored it is still being emitted.
func (f *Follower) staleOptions() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.stale
}

// extractWindow runs the bounded extraction behind the double-read guard and
// returns the decoded window together with the fingerprint the guard settled
// on, so the gate stores the state the emitted window actually reflects.
func (f *Follower) extractWindow(ctx context.Context) (log.Window, string, error) {
	// One snapshot, taken once under the options mutex: SetLimit and SetQuery
	// may run on the update loop's goroutine at any moment, and a torn read
	// across the mutex is exactly the bug the snapshot prevents. Nothing below
	// touches f.opts again.
	f.mu.Lock()
	skip, limit, query := f.opts.Skip, f.opts.Limit, f.opts.Query
	// The snapshot consumes the staleness it just acted on. A SetQuery landing
	// after this point marks the options stale again, and that is the signal the
	// refresh paths re-run on — so the flag and the snapshot can never disagree
	// about which options the window being extracted reflects.
	f.stale = false
	f.mu.Unlock()

	win := log.Window{Commits: []log.Commit{}}

	head, headOK, err := git.HeadSHAIn(ctx, f.gitDir)
	if err != nil {
		return log.Window{}, "", &Error{Op: "head", Path: f.gitDir, Err: err}
	}
	if !headOK {
		// An unborn repository has no history to walk; git log would fail on
		// it. head stays null and the window stays empty (D-09).
		fp, err := f.fingerprint(ctx)
		if err != nil {
			return log.Window{}, "", err
		}
		return win, fp, nil
	}
	win.Head = &head

	token, err := git.NewToken()
	if err != nil {
		return log.Window{}, "", &Error{Op: "token", Err: err}
	}

	settled := ""
	lines, err := log.GuardedExtract(extractAttempts,
		func() ([]string, error) {
			// The filter is a live lens (D-06): the query is re-run on every
			// refresh, not applied to a window the caller already holds.
			if query == nil {
				return git.Extract(ctx, f.gitDir, skip+limit, token)
			}
			return git.Search(ctx, f.gitDir, skip+limit, token, *query)
		},
		func() (string, error) {
			fp, err := f.fingerprint(ctx)
			if err == nil {
				settled = fp
			}
			return fp, err
		})
	if err != nil {
		return log.Window{}, "", &Error{Op: "extract", Path: f.gitDir, Err: err}
	}
	win.Commits = log.Slice(log.ParseWindow(lines, token).Commits, skip, limit)
	return win, settled, nil
}

// fingerprint recomputes the gc-invariant repository-state fingerprint:
// sha256(HEAD contents + 0x00 + for-each-ref output). Both inputs come from
// the git tier; this package never reads .git itself.
func (f *Follower) fingerprint(ctx context.Context) (string, error) {
	head, err := git.ReadHead(f.gitDir)
	if err != nil {
		return "", &Error{Op: "fingerprint", Path: f.gitDir, Err: err}
	}
	refs, err := git.RefsList(ctx, f.gitDir)
	if err != nil {
		return "", &Error{Op: "fingerprint", Path: f.gitDir, Err: err}
	}
	return log.Fingerprint(head, refs), nil
}

// arm restarts the debounce window. Stop-then-drain-then-Reset is the
// documented-safe way to reuse one timer: a timer that already fired leaves a
// value on its channel, and Reset must not be called with one pending.
func (f *Follower) arm() {
	if !f.timer.Stop() {
		select {
		case <-f.timer.C:
		default:
		}
	}
	f.timer.Reset(debounceWindow)
}

// isRegistered reports whether a path is one the bounded watch set covers. It
// asks the set's expected paths rather than the kernel's current watch list on
// purpose: fsnotify drops the registration while it is still dispatching the
// Remove/Rename event, so by the time the event is delivered the live list can
// no longer answer "was this path ours".
func (f *Follower) isRegistered(name string) bool {
	set := f.watcher.Set()
	for _, p := range set.Required {
		if p == name {
			return true
		}
	}
	for _, p := range set.Optional {
		if p == name {
			return true
		}
	}
	return false
}

// checkHealth is the transparent resubscribe D-12 calls normal and invisible:
// a registered directory that went missing is re-added and re-checked, and
// only one that cannot be restored is a watcher-death event.
func (f *Follower) checkHealth(name string) error {
	if f.watcher.Health() == nil {
		return nil // still fully registered
	}
	if err := f.watcher.ReAdd(name); err != nil {
		return &Error{Op: "health", Path: name, Err: errors.Join(ErrWatcherDeath, err)}
	}
	if err := f.watcher.Health(); err != nil {
		return &Error{Op: "health", Path: name, Err: errors.Join(ErrWatcherDeath, err)}
	}
	return nil
}

// newStoppedTimer returns a timer that is not running and whose channel is
// empty, so the first arm() re-arms it cleanly.
func newStoppedTimer() *time.Timer {
	t := time.NewTimer(0)
	<-t.C
	return t
}
