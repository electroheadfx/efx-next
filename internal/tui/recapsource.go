package tui

// This file is the recap's planning source: the one place the recap learns that
// `.planning/` changed, and the one place the recap parses. It is a direct
// descendant of internal/follow's shape rather than a new invention — one
// fsnotify watcher over a deliberately coarse and bounded directory set, one
// debounce timer created stopped and armed only by an event, one parse seam,
// one generation, one emit path and one Close.
//
// Three disciplines bind every line here.
//
// Zero polling: the timer exists to let a burst of writes finish, and it is
// armed only from a filesystem event. Nothing in this file creates a ticker and
// nothing sleeps in a loop, so an idle project costs nothing.
//
// Never a silently narrowed set: the watch set is built in full or the source
// fails loudly with a typed error naming the path, exactly as internal/watch
// refuses to present a partial registration as healthy.
//
// Never a silent stall: parsers are serialized on the loop's own goroutine, so
// two parses cannot overlap; and a directory an agent creates mid-session joins
// the set at the same debounce fire that parses its first contents, because
// this backend's directory watch does not recurse.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"charm.land/bubbletea/v2"
	"github.com/fsnotify/fsnotify"

	"github.com/electroheadfx/efx-next/internal/gsd"
)

// planningDebounceWindow is how long the planning source waits for a burst of
// `.planning/` events to finish before it re-parses. It is deliberately the
// follower's window and its shape: an unexported constant, not a flag and not
// an environment override, because a tuning knob here would invite
// misconfiguring a value with a wide margin (observed artifact bursts complete
// in milliseconds against the second the product promises).
//
// A debounce timer is NOT polling: it is armed only by a filesystem event and
// cannot fire on its own, so the zero-idle-CPU invariant holds by construction.
const planningDebounceWindow = 100 * time.Millisecond

// planningWatchDepth bounds the watch set's descent under `.planning/`. Eight is
// the same bound internal/gsd's fingerprint walk uses (its own unexported
// fingerprintMaxDepth): a shallower set would miss events under a nested phase
// directory, and a deeper one would spend descriptors on directories that
// cannot carry a phase artifact.
const planningWatchDepth = 8

// planningMsg carries one parse result onto the update goroutine. gen is the
// planning epoch that produced it: a result whose source has been retired — the
// user left the recap, or a later entry replaced this one — is dropped rather
// than published.
type planningMsg struct {
	gen   int
	model gsd.Model
	err   error
}

// planningBusyMsg is the observation half of D-16's `updating…`: a filesystem
// event has been seen and no parse has published since. It is posted once per
// burst rather than once per write — the debounce window is the burst — and the
// model clears its flag on the planningMsg that ends the window, never on a
// timer.
type planningBusyMsg struct{ gen int }

// planningWatchErrMsg reports the source's own health rather than a parse
// result: a failed registration, or the watcher dying under a running source. A
// nil Err says a later registration attempt covered the declared set again — the
// only thing that may clear the loud banner the failure raised.
type planningWatchErrMsg struct {
	gen int
	err error
}

// planningWatchError is the planning source's typed failure: every failure
// names the operation and the path it concerns, exactly as follow.Error and
// watch.Error do.
type planningWatchError struct {
	Op   string
	Path string
	Err  error
}

func (e *planningWatchError) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("planning %s: %v", e.Op, e.Err)
	}
	return fmt.Sprintf("planning %s %s: %v", e.Op, e.Path, e.Err)
}

func (e *planningWatchError) Unwrap() error { return e.Err }

// planningSource is the model's handle on one running planning source: the
// operations the model drives it through. It is an interface for the same
// reason follower is one — the view-switch lifetime and the refresh path are
// testable without a kernel watcher — and the production implementation is
// *planningWatcher, built by newPlanningSource.
type planningSource interface {
	Run()
	Force()
	Close() error
}

// planningWatcher is the production source: one fsnotify watcher over the
// bounded coarse set, one debounce timer created stopped, and one parse loop
// that owns both the parse and the watch set's upkeep.
type planningWatcher struct {
	// root is the project root the parse seam reads. It is also the directory
	// watched when `.planning/` does not exist, so the directory's creation is
	// an event like any other rather than something the user has to relaunch
	// for.
	root  string
	parse func() (gsd.Model, error)
	gen   int
	// emit posts one message into the program: the model's send seam. It is
	// called from this source's own goroutine and never from the update
	// goroutine, so it must not block on the update loop's work.
	emit func(tea.Msg)

	watcher *fsnotify.Watcher
	// timer is the only timer in this file, and it is created stopped. Every
	// arm is a filesystem event; nothing re-arms it on a schedule.
	timer *time.Timer
	// force carries Force onto the loop's own select, so a forced parse is
	// serialized with every other parse rather than racing one. Capacity one:
	// a second request while one is queued is the same request.
	force chan struct{}
	// done is closed by Close. The loop selects on it, so a closed source
	// leaves its select at the next wake-up without anyone waiting on it.
	done chan struct{}

	// known is the set of directories this source has registered. It is written
	// at construction — before Run, so the loop goroutine may read it without a
	// lock — and by the loop goroutine alone thereafter.
	known map[string]bool
	// busy records that a busy announcement is outstanding for the current
	// burst, so a burst of N writes posts one planningBusyMsg rather than N.
	busy bool
	// degraded records that the last registration attempt could not cover the
	// declared set. It is what makes the recovery announcement fire exactly
	// once, on the attempt that covers the set again.
	degraded bool

	mu     sync.Mutex
	closed bool
}

// newPlanningSource builds one source over root and registers its initial watch
// set in full. Registration happens here, before Run parses, for the reason
// follow.New registers before Run emits: a caller that has the source knows the
// watch set is in place, and cannot race the next write against registration. A
// set that cannot be registered in full is a typed failure naming the path —
// never a narrowed set that presents as healthy (T-04-15, T-04-18).
func newPlanningSource(root string, parse func() (gsd.Model, error), gen int, emit func(tea.Msg)) (planningSource, error) {
	if emit == nil {
		return nil, &planningWatchError{Op: "new", Path: root, Err: errors.New("nil emit callback")}
	}
	if parse == nil {
		return nil, &planningWatchError{Op: "new", Path: root, Err: errors.New("nil parse seam")}
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, &planningWatchError{Op: "new", Path: root, Err: err}
	}
	s := &planningWatcher{
		root:    root,
		parse:   parse,
		gen:     gen,
		emit:    emit,
		watcher: w,
		timer:   newStoppedPlanningTimer(),
		force:   make(chan struct{}, 1),
		done:    make(chan struct{}),
		known:   map[string]bool{},
	}
	if err := s.refreshWatchSet(); err != nil {
		_ = w.Close()
		return nil, err
	}
	return s, nil
}

// planningWatchSet is the coarse deliberate set: the project root, the
// `.planning/` directory when it exists, and every real directory beneath it to
// planningWatchDepth. Directories are watched and files never are — on this
// project's macOS backend a directory watch already discovers the files inside
// it, and a file watch is the descriptor that is dropped on rename (the lesson
// Phase 1 paid for).
//
// `.planning/` absent is state, not damage: the recap has an empty state for
// exactly that case, so the set falls back to the project root alone and waits
// for the directory to appear. Symlinks are never followed — os.ReadDir's
// DirEntry reports a symlink as a symlink, and only IsDir entries descend — so a
// tree that links elsewhere cannot pull the watch off the project.
func planningWatchSet(root string) ([]string, error) {
	planning := filepath.Join(root, ".planning")
	info, err := os.Lstat(planning)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// No `.planning/` yet, or none any more: watch the root so its creation
		// is an event like any other.
		return []string{root}, nil
	case err != nil:
		return nil, &planningWatchError{Op: "watch set", Path: planning, Err: err}
	case !info.IsDir():
		// A `.planning` that is not a directory (a file, a symlink) is the
		// parse's business to report; it cannot be watched, and the root still
		// can.
		return []string{root}, nil
	}

	dirs := []string{root, planning}
	var walk func(dir string, level int) error
	walk = func(dir string, level int) error {
		if level >= planningWatchDepth {
			return nil
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				// Removed between the parent's listing and this read: a race, not
				// damage. Its recreation is an event on the parent, and the next
				// refresh re-adds it.
				return nil
			}
			return &planningWatchError{Op: "watch set", Path: dir, Err: err}
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue // files and symlinks: never followed, never watched
			}
			child := filepath.Join(dir, e.Name())
			dirs = append(dirs, child)
			if err := walk(child, level+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(planning, 1); err != nil {
		return nil, err
	}
	return dirs, nil
}

// refreshWatchSet re-discovers the coarse set and registers every directory not
// yet known. It runs at construction and again before every parse, so a
// directory an agent creates mid-session joins the set at the same fire that
// reads its first contents: fsnotify (kqueue here, and the bounded watch set in
// general) never enumerates a directory discovered inside an existing watch.
//
// A directory that vanished between discovery and Add is skipped rather than
// failed: a recreation is an event on its parent and the next refresh re-adds
// it. The root is the exception — nothing watches its parent, so a root that
// cannot be registered can never be recovered by an event, and presenting it as
// healthy would be exactly the silently narrowed set this file refuses. Every
// other failure — EMFILE and ENOSPC above all — is a typed error for the same
// reason.
func (s *planningWatcher) refreshWatchSet() error {
	dirs, err := planningWatchSet(s.root)
	if err != nil {
		return err
	}
	for _, dir := range dirs {
		if s.known[dir] {
			continue
		}
		if err := s.watcher.Add(dir); err != nil {
			if dir != s.root && errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return &planningWatchError{Op: "register", Path: dir, Err: err}
		}
		s.known[dir] = true
	}
	return nil
}

// Run performs the opening parse — the one the view entry promises within
// milliseconds — and then owns the loop: one select over the watcher's events,
// its errors, the debounce timer and the force channel.
//
// Parsing happens on this goroutine and nowhere else, which is what makes two
// concurrent parses impossible by construction rather than by a lock: an event
// that arrives while a parse is running waits in the watcher's channel, arms
// the debounce when it is read, and becomes exactly one further parse. The
// generation is still carried on every message — it is what drops this source's
// output once the view it belonged to is gone.
func (s *planningWatcher) Run() {
	s.parseNow()
	for {
		select {
		case <-s.done:
			return

		case ev, ok := <-s.watcher.Events:
			if !ok {
				return // the watcher was closed: Close ran, or is running
			}
			s.onEvent(ev)

		case err, ok := <-s.watcher.Errors:
			if !ok {
				return
			}
			if err != nil {
				s.registrationFailed(&planningWatchError{Op: "events", Path: filepath.Join(s.root, ".planning"), Err: err})
			}

		case <-s.force:
			if s.stopped() {
				return
			}
			// The request bypasses the debounce, never the serialization: this
			// case runs only when the loop is free, and the parse below is on
			// the loop's own goroutine.
			s.announceBusy()
			s.disarm()
			s.parseNow()

		case <-s.timer.C:
			if s.stopped() {
				return
			}
			s.parseNow()
		}
	}
}

// onEvent folds one filesystem event into the burst: the loop is told a write
// is in flight (once per burst), the debounce is armed, and a registered
// directory that was removed or renamed leaves the set so a recreation is
// registered again rather than silently unwatched.
//
// A pure chmod is not a content event: it cannot change what an artifact says,
// and on this backend it accompanies the writes that already arm the burst.
func (s *planningWatcher) onEvent(ev fsnotify.Event) {
	if ev.Op&^fsnotify.Chmod == 0 {
		return
	}
	if ev.Op.Has(fsnotify.Remove) || ev.Op.Has(fsnotify.Rename) {
		delete(s.known, filepath.Clean(ev.Name))
	}
	s.announceBusy()
	s.arm()
}

// announceBusy posts the one busy announcement a burst gets. It is what turns a
// write into D-16's `updating…` without a message per write.
func (s *planningWatcher) announceBusy() {
	if s.busy {
		return
	}
	s.busy = true
	s.post(planningBusyMsg{gen: s.gen})
}

// parseNow is the one place this source parses: it first re-discovers the watch
// set (a directory created inside the burst joins it before that same burst's
// parse reads the tree), then runs the parse seam and posts exactly one result.
// An error is the parse's own and rides the message: the model keeps the last
// good model on screen, which is D-15's policy and not this file's.
func (s *planningWatcher) parseNow() {
	if s.stopped() {
		return
	}
	s.refresh()
	model, err := s.parse()
	if s.stopped() {
		return
	}
	s.busy = false
	s.post(planningMsg{gen: s.gen, model: model, err: err})
}

// refresh re-registers the watch set and announces a recovery once: the banner
// a failed registration raised clears on the attempt that covers the declared
// set again, never on a timer and never on a key press alone.
func (s *planningWatcher) refresh() {
	err := s.refreshWatchSet()
	if err != nil {
		s.registrationFailed(err)
		return
	}
	if s.degraded {
		s.degraded = false
		s.post(planningWatchErrMsg{gen: s.gen})
	}
}

// registrationFailed records and posts one registration failure, at most once
// per degraded stretch: the model's flag is a boolean, and a repeating failure
// must not look like new information (nor post a message per burst for as long
// as the tree stays unwatchable).
func (s *planningWatcher) registrationFailed(err error) {
	if s.degraded {
		return
	}
	s.degraded = true
	s.post(planningWatchErrMsg{gen: s.gen, err: err})
}

// Force asks the loop for one immediate parse. It is called from the update
// goroutine, so it must not block or parse: the request is a non-blocking
// signal onto the loop's own select, and the busy announcement that accompanies
// it tells the frame a parse is running now — which is the one way D-16's
// `updating…` may be set without a write having been observed.
func (s *planningWatcher) Force() {
	if s.stopped() {
		return
	}
	select {
	case s.force <- struct{}{}:
	default: // one request is already queued; a second is the same request
	}
}

// Close stops the watcher and the timer. It is idempotent — the view-switch
// lifetime calls it on every exit — and it never waits on the loop, because the
// loop's emits post into the update goroutine that calls Close, and a wait here
// could deadlock against an emit that is themselves. The epoch on every message
// is what makes a straggler emitted during teardown land nowhere.
func (s *planningWatcher) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	s.mu.Unlock()

	s.timer.Stop()
	close(s.done)
	return s.watcher.Close()
}

// stopped reports whether Close has run. It is the check every emit path takes
// before posting, so a closed source is silent even before the loop's select
// notices done.
func (s *planningWatcher) stopped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// post hands one message to the emit seam unless the source has been closed.
// The check is deliberately not held across the emit: emit blocks until the
// program takes the message, and Close is called from the program's own
// goroutine, so holding the lock there would deadlock the two.
func (s *planningWatcher) post(msg tea.Msg) {
	if s.emit == nil || s.stopped() {
		return
	}
	s.emit(msg)
}

// arm restarts the debounce window. Stop-then-drain-then-Reset is the
// documented-safe way to reuse one timer: a timer that already fired leaves a
// value on its channel, and Reset must not be called with one pending.
func (s *planningWatcher) arm() {
	s.disarm()
	s.timer.Reset(planningDebounceWindow)
}

// disarm stops the timer and drains it, the way arm needs it and the way a
// forced parse leaves the burst with nothing pending behind it.
func (s *planningWatcher) disarm() {
	if !s.timer.Stop() {
		select {
		case <-s.timer.C:
		default:
		}
	}
}

// newStoppedPlanningTimer returns a timer that is not running and whose channel
// is empty, so the first arm re-arms it cleanly. The follower's newStoppedTimer
// is the precedent; the two are separate because the two packages' sources are.
func newStoppedPlanningTimer() *time.Timer {
	t := time.NewTimer(0)
	<-t.C
	return t
}
