package tui

// This file owns the root's two-column layout: the arithmetic that splits a pane
// into two columns and the composer that lays two sides of rows side by side. It
// sits beside recap.go because the composer composes recapRows — the level's own
// row type, carrying the identity the cursor and the marker ride on.
//
// The recap soft-wraps (D-04): its viewport breaks any line wider than the pane,
// so laying two columns out by concatenating their rows and letting the viewport
// do the wrapping would interleave them — the left column's tail would surface
// under the right column's head. The composer therefore wraps each side to its
// own width FIRST and pairs the wrapped lines afterwards, so every line it emits
// already fits the pane and the viewport's wrap has nothing left to break. That
// bound is the point: a joined line the viewport could still wrap is a frame the
// reader sees scrambled, and the primitive refuses to emit one.
//
// The wrap is the block primitive's own ladder (render.WrapLine): one wrap
// decides where a line breaks in this product, whether the line is a card's
// interior or a column's text, so a reader's pane breaks both at the same cell.

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/lmarques/efx-next/internal/render"
)

// columnGeometry is the two-column root's arithmetic: each column's width, the
// gap between them and the rail a boxed row's continuations re-open with. It is
// one value rather than three loose parameters because the layout is read by
// three callers that must not disagree about it — the join, the width a measured
// card is drawn at (recapCardWidth), and the gates that read a column back out
// of the joined frame (foldRightColumn).
type columnGeometry struct {
	left  int
	right int
	gap   string
	// rail is the block primitive's leading cells at the model's profile
	// (render.BoxRailPrefix): the exact prefix recapMarkerText strips when the
	// cursor's marker replaces a selected row's leading two cells.
	rail string
}

// span is the cells one joined line spends before the right column begins: the
// left column's width and the gap. It is where the right column's cells start in
// a joined line, and the padding a right-column line carries when the left side
// has ended.
func (g columnGeometry) span() int { return g.left + ansi.StringWidth(g.gap) }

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
	gapCells := ansi.StringWidth(gap)
	if body < twoColumnWidth || gapCells <= 0 || body <= gapCells {
		return 0, 0, false
	}
	left = (body - gapCells) * 3 / 5
	right = body - gapCells - left
	if left <= 0 || right <= 0 {
		return 0, 0, false
	}
	return left, right, true
}

// columnRowLines wraps one row to a side's own width: the row's identity — its
// kind, its id and the command it names — stays on the first line, and every
// continuation line is a plain text row, so the cursor's marker lands on the row
// the cursor was put on and never on a line the row merely flowed onto
// (recapMarkerText replaces a row's leading cells, and a continuation is not
// that row).
//
// A row drawn inside a block carries that block's rail as its leading cells.
// Those cells are the marker's own, so they stay on the first line and are
// re-opened at the head of every continuation — a wrapped line without its rail
// would read as a line outside the card. The row's body wraps in the cells the
// rail leaves, so a railed line still measures at most the side's width.
func columnRowLines(row recapRow, width int, rail string) []recapRow {
	if width <= 0 {
		return nil
	}
	head, body, bodyWidth := "", row.text, width
	if rail != "" {
		if trimmed, ok := strings.CutPrefix(row.text, rail); ok {
			head, body, bodyWidth = rail, trimmed, max(1, width-ansi.StringWidth(rail))
		}
	}
	wrapped := render.WrapLine(body, bodyWidth)
	lines := make([]recapRow, 0, len(wrapped))
	for i, line := range wrapped {
		if i == 0 {
			lines = append(lines, recapRow{
				kind: row.kind,
				id:   row.id,
				run:  row.run,
				text: head + line,
			})
			continue
		}
		lines = append(lines, recapRow{kind: recapRowText, text: head + line})
	}
	return lines
}

// columnLines wraps one whole side: every row of it, in order, one output row
// per wrapped line. It is what the join pairs, and it is how a gate reads a
// column's wrap boundaries back (foldRightColumn), so the two cannot count lines
// differently.
func columnLines(rows []recapRow, width int, rail string) []recapRow {
	lines := make([]recapRow, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, columnRowLines(row, width, rail)...)
	}
	return lines
}

// joinColumns lays two sides of rows side by side and returns the joined rows,
// one per line of the taller side.
//
// Each side is wrapped to its own width first (columnLines), so the pairing is
// between finished lines and never between fragments a viewport would then
// re-wrap. Paired lines are joined by the gap; a line only one side has is
// emitted where that side's column is — the left side's alone, the right side's
// behind the left column's width — so a column that ends early leaves the other
// column's cells in their column instead of sliding them left. No line carries
// trailing padding past its own content: the viewport pads the frame to the pane
// anyway, and a joined line that spent cells nobody asked for would be bytes the
// frame's own greps have to see past.
//
// Identity rides the left side, and only the left: the marker replaces a row's
// leading two cells, which are the left column's rail or its indent, so a line
// the right side holds alone is composed as a plain text row — an identity there
// would put the marker in the left column's gutter rather than on the row. Every
// selectable row of the root's fold is in the left column by construction.
func joinColumns(left, right []recapRow, geo columnGeometry) []recapRow {
	leftLines := columnLines(left, geo.left, geo.rail)
	rightLines := columnLines(right, geo.right, geo.rail)

	rows := make([]recapRow, 0, max(len(leftLines), len(rightLines)))
	for i := 0; i < len(leftLines) || i < len(rightLines); i++ {
		leftRow, hasLeft := recapRowAt(leftLines, i)
		rightRow, hasRight := recapRowAt(rightLines, i)
		switch {
		case hasLeft && hasRight:
			rows = append(rows, recapRow{
				kind: leftRow.kind,
				id:   leftRow.id,
				run:  leftRow.run,
				text: columnPad(leftRow.text, geo.left) + geo.gap + rightRow.text,
			})
		case hasLeft:
			rows = append(rows, leftRow)
		case hasRight:
			rows = append(rows, recapRow{text: strings.Repeat(" ", geo.span()) + rightRow.text})
		}
	}
	return rows
}

// recapRowAt is the row at an index, or the zero row and false when the side has
// ended — the line where a column stops contributing to the join.
func recapRowAt(rows []recapRow, at int) (recapRow, bool) {
	if at < 0 || at >= len(rows) {
		return recapRow{}, false
	}
	return rows[at], true
}

// columnPad pads s on the right to exactly w cells, cutting a line that is
// already wider rather than letting it through: the composer's width guarantee is
// what keeps the viewport's wrap from re-breaking a joined line, so the primitive
// refuses to emit an over-wide one. The left column is the only side it is spent
// on — a right column's content ends its line.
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
