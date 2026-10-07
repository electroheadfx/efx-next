package follow

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/watch"
)

// canonical resolves the symlinks in a temporary path: t.TempDir() spells
// /var/... on darwin while git answers with the realpath /private/var/..., and
// the watch set canonicalises every root to the realpath.
func canonical(t *testing.T, p string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatalf("EvalSymlinks(%s): %v", p, err)
	}
	return resolved
}

// initRepo creates a throwaway repository with one commit and returns its
// absolute git directory. Real git is used on purpose: the follower's whole
// subject is git's own ref and HEAD behaviour, so mocking git would only test
// the mock.
func initRepo(t *testing.T) string {
	t.Helper()
	dir := canonical(t, t.TempDir())
	gitAt(t, dir, "init", "-q", "-b", "main")
	gitAt(t, dir, "config", "user.email", "follow@example.com")
	gitAt(t, dir, "config", "user.name", "Follower")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("fixture\n"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	gitAt(t, dir, "add", "README.md")
	gitAt(t, dir, "commit", "-q", "-m", "initial")
	return filepath.Join(dir, ".git")
}

func gitAt(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v: %s", args, dir, err, out)
	}
	return string(out)
}

// commit adds a real commit with a real file change, so the files git moves on
// a plain `git commit` — index, reflog, branch ref — are the ones the watcher
// sees. An --allow-empty commit would skip the index write.
func commit(t *testing.T, gitDir, msg string) {
	t.Helper()
	dir := filepath.Dir(gitDir)
	name := fmt.Sprintf("file-%d.txt", time.Now().UnixNano())
	if err := os.WriteFile(filepath.Join(dir, name), []byte(msg+"\n"), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	gitAt(t, dir, "add", name)
	gitAt(t, dir, "commit", "-q", "-m", msg)
}

// recorder is the test emit callback: it counts refreshes and keeps the
// windows, guarded because Run emits from its own goroutine.
type recorder struct {
	mu      sync.Mutex
	windows []log.Window
}

func (r *recorder) emit(w log.Window) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.windows = append(r.windows, w)
	return nil
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.windows)
}

func (r *recorder) window(i int) log.Window {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.windows[i]
}

// waitCount polls until n windows have been emitted or the deadline passes.
// Polling in a test is fine; polling in the follower is what the design
// forbids.
func (r *recorder) waitCount(t *testing.T, n int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if r.count() >= n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("waited %v for %d emitted windows, got %d", timeout, n, r.count())
}

func newFollower(t *testing.T, gitDir string) (*Follower, *recorder) {
	t.Helper()
	rec := &recorder{}
	f, err := New(watch.Roots{GitDir: gitDir}, Options{Limit: 20}, rec.emit)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f, rec
}

// newWorktreeFollower creates a repository with a real linked worktree and
// returns a follower built on the two roots a process started inside that
// worktree resolves — the per-worktree git dir, and the shared common dir where
// the worktree's refs are actually written — together with its recorder and the
// worktree's working directory.
func newWorktreeFollower(t *testing.T) (*Follower, *recorder, string) {
	t.Helper()
	dir := canonical(t, t.TempDir())
	gitAt(t, dir, "init", "-q", "-b", "main")
	gitAt(t, dir, "config", "user.email", "follow@example.com")
	gitAt(t, dir, "config", "user.name", "Follower")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("fixture\n"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	gitAt(t, dir, "add", "README.md")
	gitAt(t, dir, "commit", "-q", "-m", "initial")

	wt := filepath.Join(canonical(t, t.TempDir()), "wt")
	gitAt(t, dir, "worktree", "add", "-q", "-b", "wtbranch", wt)

	wtGitDir := canonical(t, strings.TrimSpace(gitAt(t, wt, "rev-parse", "--absolute-git-dir")))
	common := canonical(t, strings.TrimSpace(gitAt(t, wt, "rev-parse", "--git-common-dir")))

	rec := &recorder{}
	f, err := New(watch.Roots{GitDir: wtGitDir, CommonDir: common}, Options{Limit: 20}, rec.emit)
	if err != nil {
		t.Fatalf("New over a linked worktree: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f, rec, wt
}

// timerArmed reports whether the debounce timer is currently running, then
// leaves it stopped and drained: Reset arms the timer as a side effect, so the
// probe restores the state it found.
func timerArmed(f *Follower) bool {
	armed := f.timer.Reset(debounceWindow)
	f.timer.Stop()
	return armed
}

func TestDebounceCoalescesABurstIntoExactlyOneFire(t *testing.T) {
	gitDir := initRepo(t)
	f, _ := newFollower(t, gitDir)

	// One empty commit was measured at roughly forty raw kernel events: the
	// debounce must collapse any burst into a single armed window.
	var lastEvent time.Time
	for i := 0; i < 40; i++ {
		if err := f.onEvent(fsnotify.Event{Name: filepath.Join(gitDir, "index"), Op: fsnotify.Write}); err != nil {
			t.Fatalf("onEvent: %v", err)
		}
		lastEvent = time.Now()
	}

	select {
	case <-f.timer.C:
	case <-time.After(5 * time.Second):
		t.Fatal("the debounce timer never fired for a burst of 40 events")
	}
	if elapsed := time.Since(lastEvent); elapsed < debounceWindow/2 {
		t.Errorf("the timer fired %v after the last event, want at least %v: the window did not cover the burst",
			elapsed, debounceWindow/2)
	}

	// A timer cannot fire twice for one armed window: a re-fire here would mean
	// something periodic, which the zero-polling invariant forbids.
	select {
	case <-f.timer.C:
		t.Error("the debounce timer fired a second time without any further event")
	case <-time.After(2 * debounceWindow):
	}
}

func TestDebounceResetsOnEachEvent(t *testing.T) {
	gitDir := initRepo(t)
	f, _ := newFollower(t, gitDir)

	name := filepath.Join(gitDir, "index")
	if err := f.onEvent(fsnotify.Event{Name: name, Op: fsnotify.Write}); err != nil {
		t.Fatalf("first onEvent: %v", err)
	}
	time.Sleep(80 * time.Millisecond) // less than the window: it must not have fired
	if err := f.onEvent(fsnotify.Event{Name: name, Op: fsnotify.Write}); err != nil {
		t.Fatalf("second onEvent: %v", err)
	}
	lastEvent := time.Now()

	select {
	case <-f.timer.C:
	case <-time.After(5 * time.Second):
		t.Fatal("the debounce timer never fired after the second event")
	}
	// Without a reset the fire would have happened debounceWindow after the
	// FIRST event, i.e. only ~20 ms after the second.
	if elapsed := time.Since(lastEvent); elapsed < debounceWindow/2 {
		t.Errorf("the timer fired %v after the second event, want at least %v: the second event must restart the window",
			elapsed, debounceWindow/2)
	}
}

func TestDebounceIgnoresChmodEvents(t *testing.T) {
	gitDir := initRepo(t)
	f, _ := newFollower(t, gitDir)

	name := filepath.Join(gitDir, "index")

	// Chmod (kqueue NOTE_ATTRIB) storms come from Spotlight, backup and
	// anti-virus software; they must not arm the timer.
	if err := f.onEvent(fsnotify.Event{Name: name, Op: fsnotify.Chmod}); err != nil {
		t.Fatalf("onEvent(Chmod): %v", err)
	}
	if timerArmed(f) {
		t.Error("a Chmod event armed the debounce timer")
	}

	// Positive control in the same test: a Write event does arm it, so the
	// assertion above cannot pass because events are ignored wholesale.
	if err := f.onEvent(fsnotify.Event{Name: name, Op: fsnotify.Write}); err != nil {
		t.Fatalf("onEvent(Write): %v", err)
	}
	if !timerArmed(f) {
		t.Error("a Write event did not arm the debounce timer")
	}
}

// TestChmodBitsDoNotSwallowOtherOps pins the bit-set handling of Op: Chmod
// alone is still ignored, but an event carrying Chmod together with Write must
// not lose the Write bit. The old early return dropped the whole event, which
// is the same class of silent stall the health path exists to prevent (WR-04).
func TestChmodBitsDoNotSwallowOtherOps(t *testing.T) {
	gitDir := initRepo(t)
	f, _ := newFollower(t, gitDir)
	name := filepath.Join(gitDir, "index")

	if err := f.onEvent(fsnotify.Event{Name: name, Op: fsnotify.Chmod}); err != nil {
		t.Fatalf("onEvent(Chmod): %v", err)
	}
	if timerArmed(f) {
		t.Error("a Chmod-only event armed the debounce timer")
	}

	if err := f.onEvent(fsnotify.Event{Name: name, Op: fsnotify.Chmod | fsnotify.Write}); err != nil {
		t.Fatalf("onEvent(Chmod|Write): %v", err)
	}
	if !timerArmed(f) {
		t.Error("a Chmod|Write event did not arm the debounce timer: the Chmod bit swallowed the other bits")
	}
}

// TestCoverageExtendsOnCreateEvent is the in-package half of the Create path: a
// namespace directory announced by a Create event must be added to the watch
// set, and a ref written inside it afterwards must reach the emit callback.
func TestCoverageExtendsOnCreateEvent(t *testing.T) {
	gitDir := initRepo(t)
	f, rec := newFollower(t, gitDir)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- f.Run(ctx) }()
	rec.waitCount(t, 1, 5*time.Second) // the opening window

	// `hot/first` creates refs/heads/hot and the ref in one command. The
	// refresh for it comes from the Create event on refs/heads, and that same
	// event is the only chance to extend coverage to the new namespace: kqueue
	// never enumerates a directory it discovers inside another watch.
	gitAt(t, filepath.Dir(gitDir), "branch", "hot/first")
	rec.waitCount(t, 2, 5*time.Second)
	time.Sleep(3 * debounceWindow)

	// The falsifiable half: a second write inside the already-created namespace
	// is observable only if the Create event bought coverage for it. The first
	// write cannot prove that — its own Create event on refs/heads arms the
	// debounce whether or not the namespace was added.
	gitAt(t, filepath.Dir(gitDir), "branch", "hot/again")
	rec.waitCount(t, 3, 5*time.Second)
	time.Sleep(3 * debounceWindow)
	if got := rec.count(); got != 3 {
		t.Errorf("emitted %d windows, want exactly 3: the opening window, the namespace-creating write, and the write inside the covered namespace", got)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned %v after cancellation, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after its context was cancelled")
	}
}

// TestDiagnosticsAreExposed pins the Watcher.Diagnostics ->
// Follower.Diagnostics hand-off. A watch set that covers less than it declared
// must be reportable by the caller: the degradation is recorded rather than
// raised as an error (absence is a normal repository state), so without an
// accessor the production caller would have no way to announce it and a
// degraded watch would look exactly like a healthy idle log.
//
// refs/heads is packed away and removed so the set is genuinely degraded while
// the repository stays readable and New still succeeds.
func TestDiagnosticsAreExposed(t *testing.T) {
	gitDir := initRepo(t)
	gitAt(t, filepath.Dir(gitDir), "pack-refs", "--all")
	if err := os.RemoveAll(filepath.Join(gitDir, "refs", "heads")); err != nil {
		t.Fatalf("remove refs/heads: %v", err)
	}

	f, _ := newFollower(t, gitDir)
	diagnostics := f.Diagnostics()
	if diagnostics == nil {
		t.Fatal("Diagnostics() returned nil, want the recorded observations")
	}
	if !strings.Contains(strings.Join(diagnostics, "\n"), "refs/heads") {
		t.Errorf("Diagnostics() = %q, want an entry naming the absent refs/heads directory", diagnostics)
	}
}

func TestGateInitialWindowIsEmittedExactlyOnce(t *testing.T) {
	gitDir := initRepo(t)
	f, rec := newFollower(t, gitDir)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- f.Run(ctx) }()

	rec.waitCount(t, 1, 5*time.Second)

	// Nothing has happened in the repository: the follower must stay silent.
	// A ticker or a safety-net tick would emit again here.
	time.Sleep(3 * debounceWindow)
	if got := rec.count(); got != 1 {
		t.Errorf("emitted %d windows while idle, want 1: nothing may fire without a filesystem event", got)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned %v after cancellation, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after its context was cancelled")
	}
	if got := rec.count(); got != 1 {
		t.Errorf("emitted %d windows in total, want 1", got)
	}
}

func TestGateEmitsOnceOnFingerprintChange(t *testing.T) {
	gitDir := initRepo(t)
	f, rec := newFollower(t, gitDir)
	ctx := context.Background()

	// The loop is not started: the gate is driven directly, so the assertion is
	// about the gate and not about event delivery.
	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick before any change: %v", err)
	}
	if got := rec.count(); got != 0 {
		t.Fatalf("onTick emitted %d windows without a repository change, want 0", got)
	}

	commit(t, gitDir, "second")

	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick after a commit: %v", err)
	}
	if got := rec.count(); got != 1 {
		t.Fatalf("onTick after a commit emitted %d windows, want exactly 1", got)
	}
	if f.lastFP == "" {
		t.Error("the gate did not store the fingerprint of the state it emitted")
	}
}

func TestGateFingerprintErrorTerminatesTheFollower(t *testing.T) {
	gitDir := initRepo(t)
	f, _ := newFollower(t, gitDir)
	ctx := context.Background()

	if err := os.Remove(filepath.Join(gitDir, "HEAD")); err != nil {
		t.Fatalf("remove HEAD: %v", err)
	}

	err := f.onTick(ctx)
	if err == nil {
		t.Fatal("onTick returned nil while the repository state could not be read")
	}
	var fe *Error
	if !errors.As(err, &fe) {
		t.Fatalf("onTick error is not the typed follow error: %T %v", err, err)
	}
	if fe.Op != "fingerprint" {
		t.Errorf("typed error op = %q, want %q", fe.Op, "fingerprint")
	}
}

func TestGateRunTerminatesOnFingerprintError(t *testing.T) {
	gitDir := initRepo(t)
	f, rec := newFollower(t, gitDir)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- f.Run(ctx) }()
	rec.waitCount(t, 1, 5*time.Second)

	// Break the repository read, then give the watcher something to react to:
	// the Create event in the git dir arms the debounce, and the tick that
	// follows cannot compute a fingerprint.
	if err := os.Remove(filepath.Join(gitDir, "HEAD")); err != nil {
		t.Fatalf("remove HEAD: %v", err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "efx-next-trigger"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write trigger: %v", err)
	}

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Run returned nil after the repository state became unreadable")
		}
		var fe *Error
		if !errors.As(err, &fe) {
			t.Fatalf("Run error is not the typed follow error: %T %v", err, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the follower did not terminate after the repository state became unreadable")
	}
}

func TestNoEmitWhenUnchanged(t *testing.T) {
	gitDir := initRepo(t)
	f, rec := newFollower(t, gitDir)
	ctx := context.Background()

	commit(t, gitDir, "change")
	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick after a commit: %v", err)
	}
	if got := rec.count(); got != 1 {
		t.Fatalf("a changed fingerprint emitted %d windows, want 1", got)
	}

	// Adjacency (EDGE-ABSENT / ROBUST-04): a repository state that differs only
	// in mtimes and lock-file existence is equal, not merely touching.
	now := time.Now()
	if err := os.Chtimes(gitDir, now, now); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
	lock := filepath.Join(gitDir, "index.lock")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatalf("write lock: %v", err)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatalf("remove lock: %v", err)
	}

	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick with an unchanged fingerprint: %v", err)
	}
	if got := rec.count(); got != 1 {
		t.Errorf("an unchanged fingerprint emitted %d windows in total, want 1: mtime churn must not refresh", got)
	}
}

func TestFingerprintGCIsInvariant(t *testing.T) {
	gitDir := initRepo(t)
	f, _ := newFollower(t, gitDir)
	ctx := context.Background()

	// A tag gives gc something to pack: gc deletes every loose ref and moves it
	// into packed-refs, which must be invisible to the fingerprint.
	gitAt(t, filepath.Dir(gitDir), "tag", "v1")

	before, err := f.fingerprint(ctx)
	if err != nil {
		t.Fatalf("fingerprint before gc: %v", err)
	}
	if len(before) != 64 {
		t.Fatalf("fingerprint = %q, want 64 hex characters", before)
	}

	gitAt(t, filepath.Dir(gitDir), "gc", "--prune=now")
	if _, err := os.Stat(filepath.Join(gitDir, "packed-refs")); err != nil {
		t.Fatalf("fixture assumption broken: gc did not create packed-refs: %v", err)
	}

	after, err := f.fingerprint(ctx)
	if err != nil {
		t.Fatalf("fingerprint after gc: %v", err)
	}
	if before != after {
		t.Errorf("the fingerprint moved across git gc --prune=now:\n before %s\n after  %s", before, after)
	}
}

func TestFingerprintGCProducesZeroRefreshesWhileTheFollowerSurvives(t *testing.T) {
	gitDir := initRepo(t)
	f, rec := newFollower(t, gitDir)
	ctx := context.Background()

	gitAt(t, filepath.Dir(gitDir), "tag", "v1")
	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick after a tag: %v", err)
	}
	if got := rec.count(); got != 1 {
		t.Fatalf("tag creation emitted %d windows, want 1", got)
	}

	gitAt(t, filepath.Dir(gitDir), "gc", "--prune=now")
	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick after gc: %v", err)
	}
	if got := rec.count(); got != 1 {
		t.Fatalf("git gc emitted a refresh: %d windows in total, want 1", got)
	}

	// gc must not kill the follower: the next real change is still observed.
	commit(t, gitDir, "after gc")
	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick after a commit following gc: %v", err)
	}
	if got := rec.count(); got != 2 {
		t.Errorf("the follower stopped observing after gc: %d windows in total, want 2", got)
	}
}

func TestHealthOnRemoveResubscribesWithoutBlindRefresh(t *testing.T) {
	gitDir := initRepo(t)
	f, _ := newFollower(t, gitDir)
	heads := filepath.Join(gitDir, "refs", "heads")

	// Simulate the kernel dropping the registration, which is what fsnotify
	// does silently after an external recreation of a watched directory.
	if err := f.watcher.Remove(heads); err != nil {
		t.Fatalf("Remove(%s): %v", heads, err)
	}
	if err := f.watcher.Health(); err == nil {
		t.Fatal("fixture assumption broken: the watch registration was not lost")
	}

	if err := f.onEvent(fsnotify.Event{Name: heads, Op: fsnotify.Remove}); err != nil {
		t.Fatalf("onEvent(Remove) must transparently re-add a lost directory: %v", err)
	}
	if err := f.watcher.Health(); err != nil {
		t.Errorf("the lost watch was not restored: %v", err)
	}
	if timerArmed(f) {
		t.Error("a Remove event on a registered directory armed a blind refresh")
	}
}

func TestHealthOnRemoveUnrestorableDirectoryIsWatcherDeath(t *testing.T) {
	gitDir := initRepo(t)
	f, _ := newFollower(t, gitDir)
	heads := filepath.Join(gitDir, "refs", "heads")

	if err := f.watcher.Remove(heads); err != nil {
		t.Fatalf("Remove(%s): %v", heads, err)
	}
	if err := os.RemoveAll(heads); err != nil {
		t.Fatalf("remove %s: %v", heads, err)
	}

	err := f.onEvent(fsnotify.Event{Name: heads, Op: fsnotify.Rename})
	if err == nil {
		t.Fatal("onEvent returned nil for a registered directory that cannot be re-added")
	}
	var fe *Error
	if !errors.As(err, &fe) {
		t.Fatalf("onEvent error is not the typed follow error: %T %v", err, err)
	}
	if !errors.Is(err, ErrWatcherDeath) {
		t.Errorf("onEvent error does not carry ErrWatcherDeath: %v", err)
	}
}

// TestFollowerOverWorktreeEmitsOnSharedRefChange is the unit-level twin of the
// end-to-end worktree integration test: a branch created from inside the
// worktree is written into the SHARED ref store, so a follower watching only
// the worktree's own empty refs/ would sit silent forever (LOG-02).
//
// It pins the other half of D-12 too: the legitimate worktree layout must
// produce no diagnostic at all, because the worktree's absent refs/heads is a
// normal shape rather than the exotic ref backend the diagnostic exists for
// (T-05-04).
func TestFollowerOverWorktreeEmitsOnSharedRefChange(t *testing.T) {
	f, rec, wt := newWorktreeFollower(t)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- f.Run(ctx) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("Run returned %v, want nil after cancellation", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("Run did not return after its context was cancelled")
		}
	}()

	rec.waitCount(t, 1, 10*time.Second)

	gitAt(t, wt, "branch", "shared/x")
	rec.waitCount(t, 2, 10*time.Second)

	// Exactly one more window, not a stream: a branch creation is one burst, and
	// the fingerprint gate must collapse it into one refresh.
	time.Sleep(3 * debounceWindow)
	if got := rec.count(); got != 2 {
		t.Errorf("a branch creation emitted %d windows in total, want 2", got)
	}

	if !windowCarriesRef(rec.window(1), "shared/x") {
		t.Errorf("the refresh after `git branch shared/x` carries no commit decorated with that ref: %+v",
			rec.window(1).Commits)
	}
	if d := f.Diagnostics(); len(d) != 0 {
		t.Errorf("a legitimate linked-worktree layout produced %d diagnostics, want none: %v", len(d), d)
	}
}

// windowCarriesRef reports whether any commit in the window is decorated with
// ref exactly. It compares whole ref names, so a prefix such as "shared" cannot
// satisfy the assertion.
func windowCarriesRef(win log.Window, ref string) bool {
	for _, c := range win.Commits {
		for _, r := range c.Refs {
			if r == ref {
				return true
			}
		}
	}
	return false
}

// appendCommits adds one real commit per subject, so a budget or query
// assertion has known history to be falsifiable against.
func appendCommits(t *testing.T, gitDir string, subjects ...string) {
	t.Helper()
	dir := filepath.Dir(gitDir)
	for i, subject := range subjects {
		name := fmt.Sprintf("filler-%d-%02d.txt", time.Now().UnixNano(), i)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(subject+"\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		gitAt(t, dir, "add", name)
		gitAt(t, dir, "commit", "-q", "-m", subject)
	}
}

// TestSetLimitChangesBudget pins the resizable extraction budget: SetLimit is
// what the TUI calls on resize and on auto-load (D-08), and a non-positive
// budget would become --max-count=0 and silently empty the log.
func TestSetLimitChangesBudget(t *testing.T) {
	gitDir := initRepo(t)
	appendCommits(t, gitDir, "c1", "c2", "c3", "c4")
	f, rec := newFollower(t, gitDir)
	ctx := context.Background()

	cases := []struct {
		name  string
		limit int
		want  int
	}{
		{"a smaller budget", 2, 2},
		{"a zero budget clamps to 1", 0, 1},
		{"a negative budget clamps to 1", -1, 1},
		{"a larger budget", 5, 5},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f.SetLimit(tc.limit)
			if err := f.ForceRefresh(ctx); err != nil {
				t.Fatalf("ForceRefresh after SetLimit(%d): %v", tc.limit, err)
			}
			win := rec.window(i)
			if got := len(win.Commits); got != tc.want {
				t.Fatalf("SetLimit(%d) emitted %d commits, want %d (--max-count must never reach 0)", tc.limit, got, tc.want)
			}
		})
	}
}

// TestForceRefreshBypassesGate pins D-13's escape hatch: a forced refresh emits
// even when the repository is unchanged, while the debounced path stays silent.
func TestForceRefreshBypassesGate(t *testing.T) {
	gitDir := initRepo(t)
	f, rec := newFollower(t, gitDir)
	ctx := context.Background()

	for i := 1; i <= 2; i++ {
		if err := f.ForceRefresh(ctx); err != nil {
			t.Fatalf("ForceRefresh #%d: %v", i, err)
		}
		if got := rec.count(); got != i {
			t.Fatalf("ForceRefresh #%d emitted %d windows in total, want %d: the gate must be bypassed", i, got, i)
		}
	}

	// The same unchanged repository through the debounced path emits nothing.
	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick with an unchanged fingerprint: %v", err)
	}
	if got := rec.count(); got != 2 {
		t.Errorf("the debounced path emitted %d windows in total, want 2: its fingerprint gate is unchanged", got)
	}
}

// TestQuerySelectsTraversal pins D-06's live lens at the extraction layer: a
// non-nil query routes to git.Search (a strict subset), a nil query routes to
// git.Extract (the whole bounded window), and clearing restores the union.
func TestQuerySelectsTraversal(t *testing.T) {
	gitDir := initRepo(t) // subject "initial"
	appendCommits(t, gitDir, "alpha one", "alpha two", "beta one")
	f, rec := newFollower(t, gitDir)
	ctx := context.Background()

	cases := []struct {
		name  string
		query *git.SearchSpec
		want  int
	}{
		{"a nil query is the unfiltered traversal", nil, 4},
		{"a grep query selects a strict subset", &git.SearchSpec{Grep: "alpha"}, 2},
		{"clearing the query restores the union", nil, 4},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f.SetQuery(tc.query)
			if err := f.ForceRefresh(ctx); err != nil {
				t.Fatalf("ForceRefresh with query %+v: %v", tc.query, err)
			}
			win := rec.window(i)
			if len(win.Commits) != tc.want {
				t.Fatalf("query %+v emitted %d commits, want %d", tc.query, len(win.Commits), tc.want)
			}
			if tc.query != nil {
				for _, c := range win.Commits {
					if !strings.Contains(c.Subject, "alpha") {
						t.Errorf("the filtered window carries %q, which does not match the query", c.Subject)
					}
				}
			}
		})
	}
}

// TestEmptyFilterResultIsNotAnError pins the probed zero-match contract: git
// exits 0 with empty output, so the follower emits a zero-commit window rather
// than an error, and the gate state still advances.
func TestEmptyFilterResultIsNotAnError(t *testing.T) {
	gitDir := initRepo(t)
	f, rec := newFollower(t, gitDir)
	f.SetQuery(&git.SearchSpec{Grep: "zz-no-such-subject-zz"})

	if err := f.ForceRefresh(context.Background()); err != nil {
		t.Fatalf("a zero-match filter returned %v, want nil", err)
	}
	win := rec.window(0)
	if win.Commits == nil {
		t.Error("Commits is nil; a zero-match window is an empty non-nil slice (D-09)")
	}
	if len(win.Commits) != 0 {
		t.Fatalf("a zero-match filter emitted %d commits, want 0", len(win.Commits))
	}
	if f.lastFP == "" {
		t.Error("the gate state did not advance after a zero-match refresh")
	}
}

// TestForceRefreshConcurrentWithRun drives SetLimit/SetQuery/ForceRefresh from
// a second goroutine while Run owns its loop. It is a race-detector test: its
// value is the -race run reporting nothing.
func TestForceRefreshConcurrentWithRun(t *testing.T) {
	gitDir := initRepo(t)
	f, rec := newFollower(t, gitDir)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- f.Run(ctx) }()
	rec.waitCount(t, 1, 5*time.Second)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			f.SetLimit(i + 1)
			f.SetQuery(&git.SearchSpec{Grep: "initial"})
			if err := f.ForceRefresh(context.Background()); err != nil {
				t.Errorf("ForceRefresh from the update loop: %v", err)
				return
			}
			f.SetQuery(nil)
		}
	}()
	wg.Wait()

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned %v after cancellation, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after its context was cancelled")
	}
}

// blockingEmit is an emit callback a test can park: the first call signals
// entered and every call blocks until release is closed, then records the
// window. It models the TUI's unbuffered Program.Send, which is exactly the
// window in which a SetQuery can land (WR-01).
type blockingEmit struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once

	mu      sync.Mutex
	windows []log.Window
}

func (b *blockingEmit) emit(w log.Window) error {
	b.once.Do(func() { close(b.entered) })
	<-b.release
	b.mu.Lock()
	defer b.mu.Unlock()
	b.windows = append(b.windows, w)
	return nil
}

func (b *blockingEmit) count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.windows)
}

func (b *blockingEmit) window(i int) log.Window {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.windows[i]
}

// TestQueryAppliedMidRefreshIsNotLost is WR-01's regression net for the parked
// case: a query set while a refresh is blocked in its emit callback must still
// reach the frame. ForceRefresh's TryLock gives way to the in-flight refresh,
// whose snapshot predates the query, so without the follower re-reading its
// options the parked window would be the last one emitted — and the
// fingerprint gate would then refuse to re-extract a repository that has not
// changed, leaving an unfiltered body under a filter marker.
func TestQueryAppliedMidRefreshIsNotLost(t *testing.T) {
	gitDir := initRepo(t) // subject "initial"
	appendCommits(t, gitDir, "alpha one", "alpha two", "beta one")
	emit := &blockingEmit{entered: make(chan struct{}), release: make(chan struct{})}
	f, err := New(watch.Roots{GitDir: gitDir}, Options{Limit: 20}, emit.emit)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	ctx := context.Background()

	refreshed := make(chan error, 1)
	go func() { refreshed <- f.ForceRefresh(ctx) }()
	select {
	case <-emit.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the refresh never reached its emit callback")
	}

	// The query lands while the refresh is parked in emit: the refresh holding
	// refreshMu has already snapshotted the unfiltered options.
	f.SetQuery(&git.SearchSpec{Grep: "alpha"})

	// The second forced refresh is the keypress that would accompany the query.
	// It gives way to the parked refresh and reports success.
	if err := f.ForceRefresh(ctx); err != nil {
		t.Fatalf("the forced refresh beside a parked one: %v", err)
	}
	if got := emit.count(); got != 0 {
		t.Fatalf("the parked refresh emitted %d windows before its callback was released, want 0", got)
	}

	close(emit.release)
	select {
	case err := <-refreshed:
		if err != nil {
			t.Fatalf("the parked ForceRefresh returned %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the parked ForceRefresh did not return after its emit was released")
	}

	if got := emit.count(); got != 2 {
		t.Fatalf("emitted %d windows, want 2: the unfiltered one extracted before the query, then the re-extracted filtered one", got)
	}
	win := emit.window(1)
	if len(win.Commits) != 2 {
		t.Fatalf("the window emitted after the query carries %d commits, want the 2 alpha commits", len(win.Commits))
	}
	for _, c := range win.Commits {
		if !strings.Contains(c.Subject, "alpha") {
			t.Errorf("the window emitted after the query carries %q, which does not match the query", c.Subject)
		}
	}
}

// TestStaleQueryRefreshesOnTheNextTick pins the other half of WR-01: a query
// applied while no refresh is in flight changes what the window should contain
// without changing the repository at all, so the fingerprint gate alone must
// not refuse the tick.
func TestStaleQueryRefreshesOnTheNextTick(t *testing.T) {
	gitDir := initRepo(t) // subject "initial"
	appendCommits(t, gitDir, "alpha one", "beta one")
	f, rec := newFollower(t, gitDir)
	ctx := context.Background()

	// The gate needs something to emit: New already recorded the current
	// fingerprint, so the repository must change once before the first tick.
	commit(t, gitDir, "second")
	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick before the query: %v", err)
	}
	if got := rec.count(); got != 1 {
		t.Fatalf("the first tick emitted %d windows, want 1", got)
	}

	// The repository has not changed; only the lens has.
	f.SetQuery(&git.SearchSpec{Grep: "alpha"})
	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick after the query: %v", err)
	}
	if got := rec.count(); got != 2 {
		t.Fatalf("a query applied while idle emitted %d windows in total, want 2: the tick must re-extract an unchanged repository", got)
	}
	win := rec.window(1)
	if len(win.Commits) != 1 || !strings.Contains(win.Commits[0].Subject, "alpha") {
		t.Fatalf("the tick after the query carries %+v, want the one alpha commit", win.Commits)
	}

	// And the gate is not now stuck open: the next unchanged tick is silent.
	if err := f.onTick(ctx); err != nil {
		t.Fatalf("onTick after the refresh settled: %v", err)
	}
	if got := rec.count(); got != 2 {
		t.Errorf("an unchanged tick after the query emitted %d windows in total, want 2", got)
	}
}

// ---- the lock-path rule (T-261007kqy): the Create fast path ----

// lsofFollower runs `lsof -p <own pid>` and returns its output; the test
// process is the follower's process, since the Follower runs in-process here.
// A platform without lsof skips the test (macOS is the target).
func lsofFollower(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skipf("lsof not available: %v", err)
	}
	out, err := exec.Command("lsof", "-p", strconv.Itoa(os.Getpid())).CombinedOutput()
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatalf("run lsof -p self: %v", err)
		}
	}
	return string(out)
}

// waitFollowerLsof polls until the process's descriptor state on path matches
// wantPresent, or fails on the deadline.
func waitFollowerLsof(t *testing.T, path string, wantPresent bool, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		holds := strings.Contains(lsofFollower(t), path)
		if holds == wantPresent {
			return
		}
		if time.Now().After(deadline) {
			if wantPresent {
				t.Fatalf("no descriptor on %s appeared within %v", path, timeout)
			}
			t.Fatalf("descriptor on %s was not released within %v:\n%s", path, timeout, lsofFollower(t))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestLockCreateFastPathReleasesRegistration pins the event layer of the
// lock-path rule: a Create naming a lock file releases its registration in
// onEvent — before the debounce fires — while rememberCreated still records
// the path so the tick's reap keeps re-releasing it for as long as the file
// exists (fsnotify's announce-before-open means this fast path can run ahead
// of the descriptor open; the tick is the guaranteed second hit).
func TestLockCreateFastPathReleasesRegistration(t *testing.T) {
	gitDir := initRepo(t)
	f, _ := newFollower(t, gitDir)

	lock := filepath.Join(gitDir, "index.lock")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatalf("write lock: %v", err)
	}
	// kqueue's dirChange opens the descriptor when it re-scans the directory;
	// the Create is announced before the open, so the fd appears around now.
	waitFollowerLsof(t, lock, true, 5*time.Second)

	if err := f.onEvent(fsnotify.Event{Name: lock, Op: fsnotify.Create}); err != nil {
		t.Fatalf("onEvent(Create on lock): %v", err)
	}
	waitFollowerLsof(t, lock, false, 5*time.Second)

	// The ring still holds the path: the tick re-release is what closes the
	// announce-before-open window this fast path can run ahead of.
	if !hasString(f.created, lock) {
		t.Fatalf("rememberCreated did not record %q; the ring is what re-releases the lock each tick: %v", lock, f.created)
	}
	// And the reaper keeps the entry while the file exists.
	f.reapCreated()
	if !hasString(f.created, lock) {
		t.Fatalf("reapCreated dropped %q while the file still exists; the entry must stay so each tick re-releases it", lock)
	}
}

// hasString reports whether slice contains want.
func hasString(slice []string, want string) bool {
	for _, s := range slice {
		if s == want {
			return true
		}
	}
	return false
}
