package tui

// This file is the body's row model and its cursor arithmetic (D-01).
//
// The cursor indexes commits, not rows. Raccord lines are graph continuation
// rows: they are rendered (dim) but they are never selectable, and no code path
// here can derive a selection from a row index. Every navigation target and
// every action resolves through a commit index. The two index spaces are kept
// in step by two O(1) maps, built once per arrival.
//
// It is pure arithmetic: no tea types, no clock, no I/O, so the whole cursor
// model is unit-testable without a terminal (asserted by TestRowModelImports).

import (
	"strings"

	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/render"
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

// tier is the narrow-pane content ladder (LOG-07). The full row renders at
// W >= 45; below that the compact row renders the graph gutter, the short hash
// and the subject only.
//
// It is deliberately a build-time parameter and not a post-hoc cut: the age
// label sits between the hash and the subject in the reading order, so cutting a
// rendered full row could never produce the compact form.
type tier uint8

const (
	// tierFull is the default tier: graph, short hash, age label, subject,
	// author and refs.
	tierFull tier = iota
	// tierCompact is the 24–44 cell tier: graph, short hash and subject.
	tierCompact
)

// row is one line of the loaded region's body, split into its pinned and its
// pannable half.
type row struct {
	kind      rowKind // commit or raccord, decided when the window arrives
	commitIdx int     // index into log.Window.Commits; -1 for a raccord row
	// graph is the pinned left-gutter text: a commit's GraphPrefix verbatim
	// (git's own lane drawing, never styled) or the whole dim continuation line
	// for a raccord row. It is the same 2D drawing as the body and must not pan,
	// or lane continuity would break vertically.
	graph string
	// text is the pannable remainder of the row — everything after the graph. A
	// raccord row's is empty, because its drawing is entirely in the gutter.
	text string
}

// line is the row's whole drawn line: the pinned graph then the pannable text.
// The frame never renders it as one string — the two halves take different paths
// (the gutter and the horizontal cut) — but callers that need the row's logical
// content as a whole use this.
func (r row) line() string { return r.graph + r.text }

// rowSet is the loaded region's rows plus the O(1) maps between the two index
// spaces (Pattern 2, D-01): the cursor indexes commits, the viewport indexes
// rows.
type rowSet struct {
	rows        []row
	rowOfCommit []int // len == commit count; rowOfCommit[i] is commit i's row
	commitOfRow []int // len == len(rows); -1 for a raccord row
}

// buildRows is the single row builder: it turns one window into the body rows
// and the two index maps, in one pass, in commit order.
//
// labels[i] is the caller-supplied age label for commit i (the model computes
// it from render.RelativeLabel when the window arrives), so this function never
// reads a clock and the row strings are frozen at arrival time. The two index
// slices are always non-nil, so an empty window yields empty slices rather than
// nil ones (Slice's defensive house style).
//
// t selects the content tier at build time. It is a parameter rather than a
// caller-side post-process because the compact form is a different field set,
// not a shorter rendering of the same one (LOG-07).
func buildRows(win log.Window, profile render.Profile, labels []string, t tier) rowSet {
	commits := len(win.Commits)
	rs := rowSet{
		rows:        make([]row, 0, commits),
		rowOfCommit: make([]int, commits),
		commitOfRow: make([]int, 0, commits),
	}
	for i, c := range win.Commits {
		rs.rowOfCommit[i] = len(rs.rows)
		rs.rows = append(rs.rows, row{
			kind:      rowCommit,
			commitIdx: i,
			graph:     c.GraphPrefix,
			text:      commitText(c, labelAt(labels, i), profile, t),
		})
		rs.commitOfRow = append(rs.commitOfRow, i)
		for _, raccord := range c.Raccord {
			rs.rows = append(rs.rows, row{
				kind:      rowRaccord,
				commitIdx: -1,
				graph:     render.Style(raccord, render.SGRDim, profile.Enabled),
			})
			rs.commitOfRow = append(rs.commitOfRow, -1)
		}
	}
	return rs
}

// labelAt is the total read of the caller's label slice: a short or missing
// label renders `(?)`, never `()`, for the same reason the text mirror's
// dateLabel does (UI-SPEC).
func labelAt(labels []string, i int) string {
	if i < 0 || i >= len(labels) || labels[i] == "" {
		return "?"
	}
	return labels[i]
}

// commitText assembles the pannable half of one commit row from the sanitized
// model: the short hash, then — in the full tier only — the age label, the
// subject in the terminal's default foreground, the author and the decorations.
// The graph prefix is not part of it; it is the row's pinned `graph` field and
// is never styled. Styling is reconstructed through render.Style, never
// forwarded (T-02-15).
//
// The compact tier emits exactly the short hash and the subject, so its field
// set never depends on how narrow the body is (LOG-07).
func commitText(c log.Commit, label string, profile render.Profile, t tier) string {
	var b strings.Builder
	b.WriteString(render.Style(c.ShortHash, render.SGRBoldBlue, profile.Enabled))
	if t == tierFull {
		b.WriteString(" - ")
		b.WriteString(render.Style("("+label+")", render.SGRBoldGreen, profile.Enabled))
	}
	b.WriteString(" ")
	b.WriteString(c.Subject) // terminal default foreground: the dominant tier
	if t == tierFull {
		b.WriteString(" ")
		b.WriteString(render.Style("- "+c.AuthorName, render.SGRDimWhite, profile.Enabled))
		if len(c.Refs) > 0 {
			b.WriteString(render.Style(" ("+strings.Join(c.Refs, ", ")+")", render.SGRBoldYellow, profile.Enabled))
		}
	}
	return b.String()
}

// commits is the number of commits the region holds.
func (rs rowSet) commits() int { return len(rs.rowOfCommit) }

// rowForCommit maps commit i to its row index, or -1 when out of range. It is
// the cursor-follow conversion: the cursor's commit becomes the row the
// viewport must bring into view.
func (rs rowSet) rowForCommit(i int) int {
	if i < 0 || i >= len(rs.rowOfCommit) {
		return -1
	}
	return rs.rowOfCommit[i]
}

// commitAtRow maps row j to its commit index, reporting whether row j is a
// commit row at all. A raccord row reports false, which is why no caller can
// select one by row.
func (rs rowSet) commitAtRow(j int) (int, bool) {
	if j < 0 || j >= len(rs.commitOfRow) {
		return 0, false
	}
	idx := rs.commitOfRow[j]
	if idx < 0 {
		return 0, false
	}
	return idx, true
}

// moveCursor returns the commit index delta commits away from cur, folded into
// [0, commits). One step is one *commit*: any number of raccord rows between
// two commits is crossed in a single keypress, and the result is never a row
// index.
//
// commits is the region's commit count as the caller knows it (the model passes
// rs.commits()); it is the authority for the clamp, so the arithmetic stays
// total even for a caller holding a stale set.
func (rs rowSet) moveCursor(cur, delta, commits int) int {
	if commits <= 0 {
		return 0
	}
	return rs.clampCommit(cur+delta, commits)
}

// pageSize counts the commit rows in the half-open row band [top, bottom) — the
// rows the pane actually shows. It is commit-aware by construction: raccord
// rows (and the trailing status row, which is not part of the set at all) never
// contribute, so a screen carrying three raccord rows still advances a full
// page of commits. The floor of one when the band holds no commit row is the
// caller's, because only the caller knows whether it is paging by a full or a
// half page.
//
// cur is the cursor's commit index. The count does not depend on it; it is part
// of the signature so a page is always measured for a named cursor, which is
// what keeps the call site readable.
func (rs rowSet) pageSize(cur, top, bottom int) int {
	if top < 0 {
		top = 0
	}
	if bottom > len(rs.commitOfRow) {
		bottom = len(rs.commitOfRow)
	}
	n := 0
	for j := top; j < bottom; j++ {
		if rs.commitOfRow[j] >= 0 {
			n++
		}
	}
	return n
}

// clampCommit folds a commit index into [0, commits), total for every input
// including an empty region.
func (rs rowSet) clampCommit(i, commits int) int {
	if commits <= 0 {
		return 0
	}
	if i < 0 {
		return 0
	}
	if i >= commits {
		return commits - 1
	}
	return i
}
