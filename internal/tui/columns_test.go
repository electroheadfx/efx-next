package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lmarques/efx-next/internal/render"
)

// TestJoinColumns is the composer's own gate, one subtest per property the
// primitive promises: each side wraps to its own width before anything is
// paired, no emitted line measures more than the pane, a railed row's
// continuations re-open with the rail the marker replaces, a row's identity
// rides its first line only, and a side that ends early leaves the other
// column's cells in their column. The cases are built from recapRows directly —
// the composer is a pure function of its two sides and its geometry — so a
// failure names the property rather than a frame.
func TestJoinColumns(t *testing.T) {
	rail := render.BoxRailPrefix(render.Profile{})
	geo := columnGeometry{left: 10, right: 6, gap: "  ", rail: rail}
	pane := geo.span() + geo.right

	// columnOf reads a joined line's right column back: the cells from the span
	// the left column and the gap spend to the end of the line.
	columnOf := func(line string) string {
		if ansi.StringWidth(line) <= geo.span() {
			return ""
		}
		return ansi.Cut(line, geo.span(), ansi.StringWidth(line))
	}
	// leftOf reads a joined line's left column back, trailing padding trimmed:
	// the comparison is against the side's own rows, which carry no padding.
	leftOf := func(line string) string {
		if ansi.StringWidth(line) <= geo.left {
			return strings.TrimRight(line, " ")
		}
		return strings.TrimRight(ansi.Cut(line, 0, geo.left), " ")
	}

	t.Run("each side wraps to its own width before the lines are paired", func(t *testing.T) {
		// Two unbreakable runs, so the wrap is a pure cell split and the pairing
		// is readable: 25 cells in a 10-cell column is three lines, 15 in a
		// 6-cell one is three too.
		left := recapTextRows(strings.Repeat("l", 25))
		right := recapTextRows(strings.Repeat("r", 15))

		rows := joinColumns(left, right, geo)
		if len(rows) != 3 {
			t.Fatalf("the join emitted %d rows, want the 3 lines each side wrapped into:\n%q", len(rows), rowTexts(rows))
		}
		for i, row := range rows[:2] {
			if got := leftOf(row.text); got != strings.Repeat("l", 10) {
				t.Errorf("row %d's left column is %q, want the side's own wrapped line 10 cells wide", i, got)
			}
			if got := columnOf(row.text); got != strings.Repeat("r", 6) {
				t.Errorf("row %d's right column is %q, want the side's own wrapped line 6 cells wide", i, got)
			}
		}
		// The tail: the wrap's last line is the short one on each side, and the two
		// short lines are paired with each other — the pairing is by line index,
		// never by which side happened to wrap where.
		if got, want := leftOf(rows[2].text), strings.Repeat("l", 5); got != want {
			t.Errorf("the join's last row carries %q in its left column, want %q", got, want)
		}
		if got, want := columnOf(rows[2].text), strings.Repeat("r", 3); got != want {
			t.Errorf("the join's last row carries %q in its right column, want %q", got, want)
		}
	})

	t.Run("no emitted line measures more than the pane", func(t *testing.T) {
		// The worst case each side can present: a single word wider than its
		// column (a character break), prose that breaks at its spaces, and a row
		// that already spends its whole column.
		left := recapTextRows(
			strings.Repeat("x", 33),
			"counted · left out: 1 excluded, 1 unresolved",
			strings.Repeat("b", 10),
		)
		right := recapTextRows(
			"  phases 0/2 (state: 1/3) · plans 0/2 (state: 2/4)",
			strings.Repeat("z", 29),
			"",
		)
		for i, row := range joinColumns(left, right, geo) {
			if w := ansi.StringWidth(row.text); w > pane {
				t.Errorf("joined row %d measures %d cells against the %d-cell pane:\n%q", i, w, pane, row.text)
			}
		}
	})

	t.Run("a railed row's continuations re-open with its rail", func(t *testing.T) {
		left := recapTextRows(rail + strings.Repeat("x", 25))
		rows := joinColumns(left, nil, geo)
		if len(rows) != 4 {
			t.Fatalf("the railed row wrapped into %d lines, want 4 (8 cells of body per 10-cell column):\n%q",
				len(rows), rowTexts(rows))
		}
		for i, row := range rows {
			if !strings.HasPrefix(row.text, rail) {
				t.Errorf("line %d of the railed row is %q, want the rail at its head", i, row.text)
			}
		}
		// The body wraps in the cells the rail leaves, and the wrap's last line is
		// the short one: 25 cells of body at 8 per line is three full lines and a
		// one-cell tail, and the rail rides every one of them.
		for i, row := range rows[:3] {
			if w := ansi.StringWidth(row.text); w != geo.left {
				t.Errorf("line %d of the railed row measures %d cells, want the column's %d", i, w, geo.left)
			}
		}
		if w, want := ansi.StringWidth(rows[3].text), ansi.StringWidth(rail)+1; w != want {
			t.Errorf("the railed row's tail measures %d cells, want the rail plus its one remaining cell (%d)", w, want)
		}
		// The rail is the marker's own two cells: stripping it leaves the body,
		// which is what a selected line has to keep.
		if body := strings.TrimPrefix(rows[0].text, rail); body != strings.Repeat("x", 8) {
			t.Errorf("the railed row's first body line is %q, want the run's 8 leading cells", body)
		}
	})

	t.Run("a row's identity rides its first line only", func(t *testing.T) {
		// A selectable row that wraps: the cursor is an identity, so it has to sit
		// on the row's first line — the line the marker replaces — and a
		// continuation must not carry it, or one row would be two cursor stops.
		left := []recapRow{{
			kind: recapRowPhase,
			id:   "7",
			text: strings.Repeat("p", 25),
		}}
		rows := joinColumns(left, recapTextRows("right"), geo)
		if len(rows) != 3 {
			t.Fatalf("the join emitted %d rows, want the 3 the left row wrapped into:\n%q", len(rows), rowTexts(rows))
		}
		if rows[0].id != "7" || rows[0].kind != recapRowPhase {
			t.Errorf("the joined first line is %+v, want the row's identity and kind", rows[0])
		}
		for _, row := range rows[1:] {
			if row.id != "" || row.kind != recapRowText {
				t.Errorf("a continuation carries %+v, want a plain text row with no identity", row)
			}
		}
		// The row's own leading cells stay on the first line: the marker replaces
		// exactly those, so a row that kept them keeps its body's column.
		indented := []recapRow{{kind: recapRowPhase, id: "8", text: "  > phase 8"}}
		if got := joinColumns(indented, nil, geo)[0].text; !strings.HasPrefix(got, "  >") {
			t.Errorf("the joined row is %q, want the row's own leading cells at its head", got)
		}
	})

	t.Run("a side that ends early leaves the other column in its column", func(t *testing.T) {
		// The right side outlives the left: its lines keep their column, behind
		// the left column's own width, rather than sliding left to the pane's
		// edge.
		left := recapTextRows("one")
		right := recapTextRows("alpha", "beta", "gamma")
		rows := joinColumns(left, right, geo)
		if len(rows) != 3 {
			t.Fatalf("the join emitted %d rows, want the 3 the right side holds:\n%q", len(rows), rowTexts(rows))
		}
		if got := leftOf(rows[0].text); got != "one" {
			t.Errorf("row 0's left column is %q, want the left side's only line", got)
		}
		for i, want := range []string{"beta", "gamma"} {
			row := rows[i+1]
			if got := columnOf(row.text); got != want {
				t.Errorf("row %d's right column is %q, want %q", i+1, got, want)
			}
			if head := row.text[:geo.span()]; strings.TrimRight(head, " ") != "" {
				t.Errorf("row %d spends %q before the right column, want the left column's blank span", i+1, head)
			}
		}
		// The left side outlives the right: its lines are emitted alone, with no
		// padding past their own content.
		rows = joinColumns(recapTextRows("alpha", "beta", "gamma"), recapTextRows("one"), geo)
		if len(rows) != 3 {
			t.Fatalf("the mirrored join emitted %d rows, want the 3 the left side holds:\n%q", len(rows), rowTexts(rows))
		}
		// Row 0 is the one both sides reached: padded to the column and joined,
		// with the left column's cells still the left column's.
		if got := leftOf(rows[0].text); got != "alpha" {
			t.Errorf("row 0's left column is %q, want the left side's first line", got)
		}
		// Rows 1 and 2 are the left side's alone — emitted as they are, with no
		// padding behind content no column follows.
		for i, want := range []string{"beta", "gamma"} {
			if got := rows[i+1].text; got != want {
				t.Errorf("row %d is %q, want the left side's own line %q with no trailing padding", i+1, got, want)
			}
		}
	})

	t.Run("blank rows are lines like any other", func(t *testing.T) {
		// The section separators ride the columns as empty rows: a blank has to
		// keep its line on both sides, or the sections would close up.
		rows := joinColumns(recapTextRows("", "after"), recapTextRows("x", "y"), geo)
		if len(rows) != 2 {
			t.Fatalf("the join emitted %d rows, want the 2 the sides hold:\n%q", len(rows), rowTexts(rows))
		}
		if got := columnOf(rows[0].text); got != "x" {
			t.Errorf("row 0's right column is %q, want the right side's first line", got)
		}
		if got := leftOf(rows[1].text); got != "after" {
			t.Errorf("row 1's left column is %q, want the left side's second line", got)
		}
	})

	t.Run("two empty sides join to nothing", func(t *testing.T) {
		if rows := joinColumns(nil, nil, geo); len(rows) != 0 {
			t.Errorf("the join of two empty sides emitted %q, want no rows", rowTexts(rows))
		}
	})
}

// TestColumnWidths pins the split's arithmetic: the two columns and the gap
// spend the body exactly at every tier above the shared threshold, the left
// column is the wider one, and below the threshold there is no split at all —
// the boundary the help overlay and the recap root read as one number.
func TestColumnWidths(t *testing.T) {
	for _, body := range []int{60, 61, 79, 80, 100, 200} {
		left, right, ok := columnWidths(body, columnGap)
		if !ok {
			t.Fatalf("the %d-cell body did not split, want two columns at or above the %d-cell threshold", body, twoColumnWidth)
		}
		if spent := left + ansi.StringWidth(columnGap) + right; spent != body {
			t.Errorf("the %d-cell body spends %d cells (%d + %d + %d), want the body exactly",
				body, spent, left, len(columnGap), right)
		}
		if left <= right {
			t.Errorf("the %d-cell body splits %d/%d, want the left column the wider one", body, left, right)
		}
	}
	// The 80-cell pane the goldens are frozen at: 46 cells of left column is what
	// carries the measured cards' 42-cell figures whole (recapCardWidth).
	if left, right, ok := columnWidths(80, columnGap); !ok || left != 46 || right != 32 {
		t.Errorf("the 80-cell body splits %d/%d (ok=%v), want 46/32", left, right, ok)
	}
	for _, body := range []int{0, 1, 44, 45, 59} {
		if left, right, ok := columnWidths(body, columnGap); ok {
			t.Errorf("the %d-cell body split into %d/%d, want the stacked path below the %d-cell threshold",
				body, left, right, twoColumnWidth)
		}
	}
}
