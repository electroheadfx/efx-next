package log

import "errors"

// ErrTornRead reports that the repository changed between the two fingerprint
// reads of every attempt, so no extraction could be presented as final.
var ErrTornRead = errors.New("repository changed during extraction")

// Slice returns the tail slice of a replay-from-root extraction.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func Slice(commits []Commit, skip, limit int) []Commit {
	return nil
}

// Fingerprint is the gc-invariant repository-state fingerprint.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func Fingerprint(head, refs []byte) string {
	return ""
}

// GuardedExtract is the double-read race guard.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func GuardedExtract[T any](attempts int, extract func() (T, error), fingerprint func() (string, error)) (T, error) {
	var zero T
	return zero, nil
}
