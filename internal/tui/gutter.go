package tui

// This file owns the frame's pinned left gutter and the repair of the viewport's
// horizontal-pan arithmetic (LOG-05, LOG-06; RESEARCH Pattern 3, Pitfall 1).
//
// The gutter is the selection marker plus the loaded region's graph drawing. It
// is drawn by viewport.LeftGutterFunc, which the viewport excludes from the
// horizontal cut and prepends after it — so the body pans while the graph, the
// raccord lanes and the marker do not. Two consequences shape this file:
//
//   - the gutter's width must be a single constant for the whole frame. The
//     viewport measures it once, with a zero GutterContext, and never
//     re-measures it per row; a row whose gutter measured differently would
//     shift the body by that difference.
//   - the viewport's maxXOffset() is computed over the *full* width while the
//     cut uses the *body* width, so a pinned gutter silently costs the line's
//     last gutterWidth cells. padContent repairs it; see its comment.
//
// Every measurement and every cut here is ANSI-aware (ansi.StringWidth,
// ansi.Cut): a styled graph or a colour profile must never change a width.

import (
	"strings"

	"charm.land/bubbles/v2/viewport"
	"github.com/charmbracelet/x/ansi"
	"github.com/electroheadfx/efx-next/internal/render"
)

// panStep is the number of cells one pan key press moves the body. It is the
// same value newModel hands the viewport's own keymap (SetHorizontalStep); the
// model never forwards a pan key to the viewport (Pitfall 8's one-owner-per-key
// rule), so this constant is what actually moves the body.
const panStep = 4

// bodyFloor is the smallest body the gutter cap may leave: the UI-SPEC's
// `1 + min(maxGutterTextWidth, W − 1 − 4)` reserves four pannable cells at every
// width, so a graph-heavy frame can never squeeze the body to nothing.
const bodyFloor = 4

// gutterMarker is the selection cell, always gutter column 1 (UI-SPEC: the `>`
// cell, bold + accent; blank elsewhere). It is the only selection signal — no
// background is ever painted over a row.
const gutterMarker = ">"

// graphTextWidth is the widest pinned graph text in the loaded region: the
// maximum of every commit's graph prefix and every raccord line. It is computed
// once per rebuild from the whole region, never per row, because the gutter
// width is one constant for the frame.
func graphTextWidth(rows []row) int {
	w := 0
	for _, r := range rows {
		if n := ansi.StringWidth(r.graph); n > w {
			w = n
		}
	}
	return w
}

// gutterWidth is the frame's constant gutter width: the marker cell plus every
// graph prefix and raccord line in the loaded region, capped so the body keeps
// its four-cell floor. The minimum of one is the degenerate-width guard: a
// caller that has not been sized yet still gets a one-cell gutter rather than a
// zero or negative one.
func gutterWidth(w, maxGraphWidth int) int {
	if maxGraphWidth < 0 {
		maxGraphWidth = 0
	}
	width := 1 + min(maxGraphWidth, w-1-bodyFloor)
	if width < 1 {
		return 1
	}
	return width
}

// makeGutter returns the viewport's LeftGutterFunc for one frame: the marker
// cell for the cursor's row, a blank cell for every other row, then that row's
// graph text padded — or cut on the right, when it exceeds the cap — to
// `width-1` cells.
//
// cursorRow is an accessor, not a captured row index: the viewport calls the
// gutter once per visible line, at View() time, while the movement keys update
// the cursor and re-apply the viewport's offset without rebuilding its content.
// A row captured when the frame was last synced would therefore freeze the
// marker on the commit selected then, however far the cursor has since moved.
// Reading the row through the accessor restores the UI-SPEC's invariant on every
// frame: exactly one row carries the marker, and it is the cursor's row.
//
// The closure is total: the viewport calls it once with a zero GutterContext to
// measure the gutter (maxWidth), and may call it for an index outside the region
// while the content and the geometry settle. Both cases render the constant
// width, because a measurement mismatch silently resizes the body.
func makeGutter(rows []row, cursorRow func() int, width int, profile render.Profile) viewport.GutterFunc {
	if width < 1 {
		width = 1
	}
	graphCells := width - 1
	marker := render.Style(gutterMarker, render.SGRBoldYellow, profile.Enabled)
	return func(ctx viewport.GutterContext) string {
		cell := " "
		graph := ""
		if ctx.Index >= 0 && ctx.Index < len(rows) {
			if ctx.Index == cursorRow() {
				cell = marker
			}
			graph = rows[ctx.Index].graph
		}
		return cell + fitCells(graph, graphCells)
	}
}

// fitCells returns s cut to at most w cells and padded on the right to exactly
// w. It is the gutter's constant-width guarantee, and it is ANSI-aware on both
// halves: an over-long styled graph is cut without severing an escape sequence.
func fitCells(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if ansi.StringWidth(s) > w {
		s = ansi.Cut(s, 0, w)
	}
	if got := ansi.StringWidth(s); got < w {
		s += strings.Repeat(" ", w-got)
	}
	return s
}

// contentWidth is the widest line of a content slice, measured ANSI-aware. It is
// the value the viewport's own longestLineWidth holds once SetContentLines has
// run, and therefore the base of both its maxXOffset() and the footer's M: the
// counter and the pan must read the same number, or the counter lies.
func contentWidth(lines []string) int {
	w := 0
	for _, line := range lines {
		if n := ansi.StringWidth(line); n > w {
			w = n
		}
	}
	return w
}

// padContent returns the content lines with `width` trailing spaces appended to
// each one. It never mutates its input.
//
// This is the user-locked repair of the viewport's verified maxXOffset defect
// (RESEARCH Pitfall 1, fix B). bubbles/v2@v2.2.1 computes
// maxXOffset() = max(0, longestLineWidth − Width()) over the *full* width, but
// cuts the body at maxWidth() = Width() − gutterSize. The two disagree by
// exactly the gutter width, so without this padding the reachable window ends
// gutterWidth cells before the line does — and a line wider than the body but
// narrower than the pane cannot be panned at all, which is why LOG-06's edge
// marker would not even appear for it.
//
// Padding every line by the gutter width makes
//
//	maxXOffset = (L + g) − W = L − (W − g) = L − bodyWidth
//
// the line's true body overflow. The length must be exactly the gutter width:
// one cell less and the tail is silently unreachable, one cell more and the
// footer's counter (computed from the same padded width) would report overflow
// the pan cannot reach. The pad length and the gutter width are therefore read
// from the same value in syncBody.
func padContent(lines []string, width int) []string {
	if width < 0 {
		width = 0
	}
	out := make([]string, len(lines))
	pad := strings.Repeat(" ", width)
	for i, line := range lines {
		out[i] = line + pad
	}
	return out
}
