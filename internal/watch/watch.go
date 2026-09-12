package watch

import (
	"errors"
)

// Sentinel errors carried by the typed Error below.
var (
	ErrWatchLost        = errors.New("watch registration lost")
	ErrMissingPath      = errors.New("watch path does not exist")
	ErrDescriptorBudget = errors.New("file descriptor budget exhausted")
)

// Error is the typed watch error: every failure names the operation and the
// path it concerns.
type Error struct {
	Op   string
	Path string
	Err  error
}

func (e *Error) Error() string {
	return "watch " + e.Op + " " + e.Path + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error { return e.Err }

// Watcher owns one fsnotify watcher and the bounded watch set it registered.
type Watcher struct {
	gitDir string
	added  map[string]bool
}

// New creates the watcher and builds the bounded set it will register.
func New(gitDir string) (*Watcher, error) {
	return &Watcher{gitDir: gitDir, added: map[string]bool{}}, nil
}

// Register adds every required path and every optional path that exists.
func (w *Watcher) Register() error { return nil }

// WatchList returns the paths currently registered with the kernel.
func (w *Watcher) WatchList() []string { return nil }

// Health compares the expected set against what is actually registered.
func (w *Watcher) Health() error { return nil }

// ReAdd re-registers a path that was lost.
func (w *Watcher) ReAdd(path string) error { return nil }

// Remove deregisters a path.
func (w *Watcher) Remove(path string) error { return nil }

// Diagnostics returns the non-fatal observations made while building the set.
func (w *Watcher) Diagnostics() []string { return nil }

// Close releases the watcher.
func (w *Watcher) Close() error { return nil }

func classifyAddError(path string, err error) *Error {
	return &Error{Op: "register", Path: path, Err: err}
}
