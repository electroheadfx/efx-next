package tui

import (
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
)

// rowKind classifies one body line structurally, never by scanning its text
// (the parse boundary's classification rule, internal/log/parse.go SplitLine).
type rowKind uint8

const (
	// rowCommit is a commit row: exactly one per commit, and the only kind the
	// cursor can land on (D-01).
	rowCommit rowKind = iota
	// rowRaccord is a graph-continuation line drawn under its commit. It is
	// rendered dim and is never selectable.
	rowRaccord
)

// row is one line of the loaded region's body.
type row struct {
	kind      rowKind // commit or raccord, decided when the window arrives
	commitIdx int     // index into log.Window.Commits; -1 for a raccord row
	text      string  // the assembled line, built once per arrival
}

// rowSet is the loaded region's rows plus the O(1) maps between the two index
// spaces (Pattern 2, D-01): the cursor indexes commits, the viewport indexes
// rows.
type rowSet struct {
	rows        []row
	rowOfCommit []int // len == commit count; rowOfCommit[i] is commit i's row
	commitOfRow []int // len == len(rows); -1 for a raccord row
}

// buildRows is the single row builder: it turns one window into the body lines
// and the two index maps. labels[i] is the caller-supplied age label for commit
// i, so this function never reads a clock.
func buildRows(win log.Window, profile render.Profile, labels []string) rowSet {
	return rowSet{rowOfCommit: []int{}, commitOfRow: []int{}}
}

// commits is the number of commits the region holds.
func (rs rowSet) commits() int { return 0 }

// rowForCommit maps commit i to its row index, or -1 when out of range.
func (rs rowSet) rowForCommit(i int) int { return -1 }

// commitAtRow maps row j to its commit index, reporting whether row j is a
// commit row at all.
func (rs rowSet) commitAtRow(j int) (int, bool) { return 0, false }

// moveCursor returns the commit index delta commits away from cur.
func (rs rowSet) moveCursor(cur, delta, commits int) int { return 0 }

// pageSize counts the commit rows in the half-open row band [top, bottom).
func (rs rowSet) pageSize(cur, top, bottom int) int { return 0 }

// clampCommit folds a commit index into [0, commits).
func (rs rowSet) clampCommit(i, commits int) int { return 0 }
