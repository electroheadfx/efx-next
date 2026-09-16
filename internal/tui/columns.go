package tui

// This file owns the multi-column arithmetic the recap's pages are laid out
// with: how a body width is split between the columns of a page and how a line
// is padded to the width a column was given.
//
// The arithmetic is read by the placement and by the composer, and by nothing
// else: the placement asks for the widths, hands each block its own, and the
// composer joins the block runs with the same gap the arithmetic reserved. A
// second, parallel computation of either is precisely the drift these helpers
// exist to prevent.

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// columnWidths splits a body width into the two columns the shared threshold
// opens. The left column takes three fifths of the cells the gap leaves and the
// right column the rest, so the two columns and the gap spend the body exactly:
// no cell is left unaccounted for between the columns at any tier, and no caller
// has arithmetic of its own to redo.
//
// ok is false below the shared threshold — the width the UI-SPEC's two-column
// rule begins at, which the help overlay and the recap root read as one boundary
// — and at a body so narrow that a column would have no cells; the caller stacks
// its sections there.
func columnWidths(body int, gap string) (left, right int, ok bool) {
	if body < twoColumnWidth {
		return 0, 0, false
	}
	return columnWidthsSplit(body, gap)
}

// columnWidthsSplit is the same three-fifths split without the page's fold: the
// two cells a body of any width can seat either side of the gap, whenever both
// are left with cells.
//
// It is split out of columnWidths because a block's interior is narrower than
// the pane its page is drawn in and its content may still seat two cells: the
// plan page's Execution box draws a 42-cell interior inside an 80-cell frame,
// well under the 60 cells a page's columns open at, and the four facts it
// carries read as a two-by-two grid rather than as a stack of four. The
// arithmetic stays stated once here — this file's header refuses a second
// computation of the split, and a copy of it under the block composer is
// exactly the drift it names.
//
// ok is false when the width leaves a cell with no cells, or nothing to the
// right of the gap at all; the caller then draws its rows one per line.
func columnWidthsSplit(body int, gap string) (left, right int, ok bool) {
	gapCells := ansi.StringWidth(gap)
	if gapCells <= 0 || body <= gapCells {
		return 0, 0, false
	}
	left = (body - gapCells) * 3 / 5
	right = body - gapCells - left
	if left <= 0 || right <= 0 {
		return 0, 0, false
	}
	return left, right, true
}

// columnWidthsN splits a body width into n columns separated by gap. One column
// takes the body whole — a page that populates a single column is that column,
// and splitting it would leave the pane's other cells empty — two columns keep
// columnWidths' 3/5 split exactly, and three or more split the cells the gaps
// leave in equal parts, with the remainder to the last column: the last is the
// one a rounding cell can do least harm to, because a block's content wraps
// inside whatever width it is given and the columns stay within a cell of each
// other either way.
//
// ok is false below the same threshold columnWidths folds at, and at a body the
// gaps would not leave a cell per column; the caller falls back to one column.
func columnWidthsN(body int, gap string, n int) ([]int, bool) {
	if n <= 0 {
		return nil, false
	}
	if n == 1 {
		if body <= 0 {
			return nil, false
		}
		return []int{body}, true
	}
	if n == 2 {
		left, right, ok := columnWidths(body, gap)
		if !ok {
			return nil, false
		}
		return []int{left, right}, true
	}
	gapCells := ansi.StringWidth(gap)
	if body < twoColumnWidth || gapCells <= 0 || body <= (n-1)*gapCells {
		return nil, false
	}
	free := body - (n-1)*gapCells
	width := free / n
	if width <= 0 {
		return nil, false
	}
	widths := make([]int, n)
	for i := range widths {
		widths[i] = width
	}
	widths[n-1] += free - width*n
	return widths, true
}

// columnPad pads s on the right to exactly w cells, cutting a line that is
// already wider rather than letting it through: a line wider than its column
// would push its neighbours off the frame's grid, so the primitive refuses to
// emit one. It is spent on a column's own lines and on nothing else.
func columnPad(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if got := ansi.StringWidth(s); got > w {
		return ansi.Cut(s, 0, w)
	} else if got < w {
		return s + strings.Repeat(" ", w-got)
	}
	return s
}
