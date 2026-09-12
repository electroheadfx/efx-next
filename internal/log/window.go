package log

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// ErrTornRead reports that the repository changed between the two fingerprint
// reads of every attempt, so no extraction could be presented as final.
var ErrTornRead = errors.New("repository changed during extraction")

// Slice returns the tail slice of a replay-from-root extraction.
//
// skip and limit count commits, not rendered rows (decision lock): raccord
// lines are attached to their commit and are never counted. Flags are clamped
// defensively even though the CLI rejects negatives first. The result is a
// copy, so the caller may mutate it without disturbing the input, and it is
// never nil — an empty window is an empty slice (D-09).
func Slice(commits []Commit, skip, limit int) []Commit {
	if skip < 0 {
		skip = 0
	}
	if limit < 0 {
		limit = 0
	}
	if skip >= len(commits) || limit == 0 {
		return []Commit{}
	}
	end := skip + limit
	if end > len(commits) {
		end = len(commits)
	}
	out := make([]Commit, end-skip)
	copy(out, commits[skip:end])
	return out
}

// Fingerprint is the gc-invariant repository-state fingerprint: the lowercase
// hex SHA-256 over head, one 0x00 separator byte, then refs.
//
// The caller supplies both inputs, which is what keeps this package free of
// os. The inputs are deliberately HEAD's contents and for-each-ref's output:
// HEAD changes on a checkout between two branches pointing at the same commit,
// while for-each-ref is sorted and repack-invariant, so the fingerprint never
// moves because of mtimes, object counts or the loose/packed ref form
// (Pattern 2, Pitfall 8).
func Fingerprint(head, refs []byte) string {
	h := sha256.New()
	h.Write(head)
	h.Write([]byte{0x00})
	h.Write(refs)
	return hex.EncodeToString(h.Sum(nil))
}

// GuardedExtract is the double-read race guard, generalised from gitlglive's
// `while (( ++attempt <= 4 ))` loop.
//
// Read fp₁, call extract, read fp₂; when the fingerprints are equal, the
// extraction was bracketed by an unchanged repository and is returned.
// Otherwise the value is discarded — a mid-write snapshot is never presented
// as final — and the attempt repeats, up to the budget. Exhausting the budget
// returns a typed error wrapping ErrTornRead.
func GuardedExtract[T any](attempts int, extract func() (T, error), fingerprint func() (string, error)) (T, error) {
	var zero T
	if attempts < 1 {
		attempts = 1
	}
	var lastBefore, lastAfter string
	for i := 0; i < attempts; i++ {
		before, err := fingerprint()
		if err != nil {
			return zero, err
		}
		value, err := extract()
		if err != nil {
			return zero, err
		}
		after, err := fingerprint()
		if err != nil {
			return zero, err
		}
		if before == after {
			return value, nil
		}
		lastBefore, lastAfter = before, after
	}
	return zero, fmt.Errorf("%w after %d attempts (fingerprint moved from %s to %s)",
		ErrTornRead, attempts, lastBefore, lastAfter)
}
