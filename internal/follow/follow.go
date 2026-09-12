// Package follow is the application tier that turns the watcher's filesystem
// events into refresh decisions.
//
// RED stub: the types and signatures exist so the tests compile; no behaviour
// is implemented yet. Every method below deliberately does nothing.
package follow

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/watch"
)

// debounceWindow is the coalescing window (decision lock: 100 ms, unexported).
const debounceWindow = 100 * time.Millisecond

// Options are the window options one refresh extracts with.
type Options struct {
	Limit int
	Skip  int
}

// EmitFunc receives one decoded window per refresh.
type EmitFunc func(log.Window) error

// ErrWatcherDeath reports that the watch tier can no longer guarantee liveness.
var ErrWatcherDeath = errors.New("watcher death")

// Error is the typed follow error.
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

// Follower owns the debounce timer, the refresh gate and the watch tier.
type Follower struct {
	gitDir  string
	opts    Options
	emit    EmitFunc
	watcher *watch.Watcher
	lastFP  string
	timer   *time.Timer
}

// New registers the watch set and computes the initial fingerprint without
// emitting.
func New(gitDir string, opts Options, emit EmitFunc) (*Follower, error) {
	w, err := watch.New(gitDir)
	if err != nil {
		return nil, &Error{Op: "new", Path: gitDir, Err: err}
	}
	if err := w.Register(); err != nil {
		_ = w.Close()
		return nil, &Error{Op: "new", Path: gitDir, Err: err}
	}
	t := time.NewTimer(0)
	<-t.C
	return &Follower{gitDir: gitDir, opts: opts, emit: emit, watcher: w, timer: t}, nil
}

// Run emits the initial window and then loops until ctx is cancelled.
func (f *Follower) Run(ctx context.Context) error { return nil }

// Close releases the watcher and its descriptors.
func (f *Follower) Close() error {
	f.timer.Stop()
	return f.watcher.Close()
}

func (f *Follower) onEvent(ev fsnotify.Event) error { return nil }

func (f *Follower) onTick(ctx context.Context) error { return nil }

func (f *Follower) fingerprint(ctx context.Context) (string, error) { return "", nil }
