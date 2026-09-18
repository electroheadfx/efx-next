package tui

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/viewport"
	"github.com/charmbracelet/x/ansi"
	"github.com/electroheadfx/efx-next/internal/render"
)

// cursorRowAt pins a gutter's cursor row for a test: the production closure
// reads the row at call time (makeGutter's accessor), so a test that is not
// about movement fixes it with a closure over a constant.
func cursorRowAt(i int) func() int { return func() int { return i } }

// markerOf returns the gutter's first cell — the selection marker — with any
// styling stripped, so the assertion is about the token the UI-SPEC pins rather
// than about the SGR bytes a colour profile adds.
func markerOf(g viewport.GutterFunc, i int) string {
	s := stripSGR(g(viewport.GutterContext{Index: i, TotalLines: 1 << 20}))
	if s == "" {
		return ""
	}
	return string([]rune(s)[0])
}

// TestGutterWidth pins the constant-width gutter contract (LOG-05): the formula
// `1 + min(maxGutterTextWidth, W − 1 − 4)`, the cap that keeps the body four
// cells wide, and the width constancy the viewport's documentation requires of
// every index it is called with — including the zero GutterContext it measures
// the gutter with.
func TestGutterWidth(t *testing.T) {
	rs := buildRows(raccordWindow(), render.Profile{}, raccordLabels, tierFull)

	t.Run("the formula and its cap", func(t *testing.T) {
		cases := []struct {
			name              string
			w, maxGraph, want int
		}{
			{"a two-cell graph at the 24-cell floor", 24, 2, 3},
			{"a forty-cell graph at the floor keeps the body's four cells", 24, 40, 20},
			{"an 80-cell pane is uncapped", 80, 4, 5},
			{"the cap is the whole graph at the floor", 24, 19, 20},
			{"a zero graph is the marker cell alone", 80, 0, 1},
			{"a degenerate width never yields a zero gutter", 0, 2, 1},
			{"a negative graph width is the marker cell alone", 80, -3, 1},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := gutterWidth(tc.w, tc.maxGraph); got != tc.want {
					t.Fatalf("gutterWidth(%d, %d) = %d, want %d", tc.w, tc.maxGraph, got, tc.want)
				}
			})
		}
	})

	t.Run("graphTextWidth is the widest pinned graph", func(t *testing.T) {
		// raccordWindow's graphs are "*   " (4), "| * " (4) and "* " (2).
		if got, want := graphTextWidth(rs.rows), 4; got != want {
			t.Fatalf("graphTextWidth = %d, want %d", got, want)
		}
		if got := graphTextWidth(nil); got != 0 {
			t.Fatalf("graphTextWidth(nil) = %d, want 0", got)
		}
	})

	t.Run("every index and the zero context measure the same", func(t *testing.T) {
		gw := gutterWidth(24, graphTextWidth(rs.rows))
		gutter := makeGutter(rs.rows, cursorRowAt(1), gw, render.Profile{})
		for i := -2; i <= len(rs.rows)+2; i++ {
			got := ansi.StringWidth(gutter(viewport.GutterContext{Index: i, TotalLines: len(rs.rows)}))
			if got != gw {
				t.Fatalf("gutter at index %d measured %d cells, want the constant %d", i, got, gw)
			}
		}
		// The zero context is the viewport's own measurement call (maxWidth):
		// a width mismatch there would shrink or grow the body silently.
		if got := ansi.StringWidth(gutter(viewport.GutterContext{})); got != gw {
			t.Fatalf("the zero GutterContext measured %d cells, want the constant %d", got, gw)
		}
	})

	t.Run("a graph past the cap is cut on the right and the width holds", func(t *testing.T) {
		rows := []row{
			{kind: rowCommit, commitIdx: 0, graph: strings.Repeat("|", 40)},
			{kind: rowRaccord, commitIdx: -1, graph: "|\\"},
		}
		gw := gutterWidth(24, graphTextWidth(rows))
		gutter := makeGutter(rows, cursorRowAt(0), gw, render.Profile{})
		got := gutter(viewport.GutterContext{Index: 0, TotalLines: len(rows)})
		if w := ansi.StringWidth(got); w != gw {
			t.Fatalf("a past-cap graph rendered %d cells, want %d", w, gw)
		}
		if want := ">" + strings.Repeat("|", gw-1); got != want {
			t.Fatalf("the past-cap graph was not cut on the right:\n got %q\nwant %q", got, want)
		}
		// The cut is per row: the short graph on the same frame keeps its width.
		if w := ansi.StringWidth(gutter(viewport.GutterContext{Index: 1, TotalLines: len(rows)})); w != gw {
			t.Fatalf("a short graph rendered %d cells, want %d", w, gw)
		}
	})

	t.Run("the marker cell appears on exactly one row", func(t *testing.T) {
		gutter := makeGutter(rs.rows, cursorRowAt(2), 6, render.Profile{})
		var marked []int
		for i := range rs.rows {
			if markerOf(gutter, i) == gutterMarker {
				marked = append(marked, i)
			}
		}
		if len(marked) != 1 || marked[0] != 2 {
			t.Fatalf("the marker appeared on rows %v, want exactly [2]", marked)
		}
		// Every other row — commit or raccord — carries the blank cell.
		for i := range rs.rows {
			if i == 2 {
				continue
			}
			if got := markerOf(gutter, i); got != " " {
				t.Fatalf("row %d marker = %q, want a single blank cell", i, got)
			}
		}
	})

	t.Run("the marker carries the accent when colour is on", func(t *testing.T) {
		flat := makeGutter(rs.rows, cursorRowAt(0), 6, render.Profile{})
		coloured := makeGutter(rs.rows, cursorRowAt(0), 6, render.Profile{Enabled: true})
		if strings.ContainsRune(flat(viewport.GutterContext{}), '\x1b') {
			t.Fatal("colour is disabled but the gutter carries an ESC byte")
		}
		accented := coloured(viewport.GutterContext{Index: 0})
		if !strings.ContainsRune(accented, '\x1b') {
			t.Fatalf("the selection marker carries no accent when colour is on: %q", accented)
		}
		if got := stripSGR(accented); got != flat(viewport.GutterContext{Index: 0}) {
			t.Fatalf("stripping SGR changed the gutter:\n got %q\nwant %q", got, flat(viewport.GutterContext{Index: 0}))
		}
	})

	t.Run("an empty region still renders the constant width", func(t *testing.T) {
		gutter := makeGutter(nil, cursorRowAt(0), 3, render.Profile{})
		for _, ctx := range []viewport.GutterContext{{}, {Index: 0}, {Index: 7, TotalLines: 7}} {
			if got := ansi.StringWidth(gutter(ctx)); got != 3 {
				t.Fatalf("an empty region's gutter measured %d cells, want 3", got)
			}
		}
		if got := gutter(viewport.GutterContext{}); got != "   " {
			t.Fatalf("an empty region's gutter = %q, want three blanks", got)
		}
	})
}

// TestPadContent pins the padding rule that repairs the viewport's maxXOffset
// defect: the width appended is the gutter width, the input is never mutated,
// and the result is a non-nil slice whatever it was handed.
func TestPadContent(t *testing.T) {
	in := []string{"ab", "", "cde"}

	t.Run("every line grows by exactly the gutter width", func(t *testing.T) {
		out := padContent(in, 3)
		want := []string{"ab   ", "   ", "cde   "}
		if len(out) != len(want) {
			t.Fatalf("padContent returned %d lines, want %d", len(out), len(want))
		}
		for i := range want {
			if out[i] != want[i] {
				t.Fatalf("line %d = %q, want %q", i, out[i], want[i])
			}
			if got, wantW := ansi.StringWidth(out[i]), ansi.StringWidth(in[i])+3; got != wantW {
				t.Fatalf("line %d measured %d cells, want %d", i, got, wantW)
			}
		}
	})

	t.Run("the input slice is never mutated", func(t *testing.T) {
		_ = padContent(in, 3)
		if in[0] != "ab" || in[1] != "" || in[2] != "cde" {
			t.Fatalf("padContent mutated its input: %q", in)
		}
	})

	t.Run("a zero pad is a copy", func(t *testing.T) {
		out := padContent(in, 0)
		if len(out) != 3 || out[0] != "ab" {
			t.Fatalf("padContent(in, 0) = %q, want an equal copy", out)
		}
		out[0] = "changed"
		if in[0] != "ab" {
			t.Fatal("padContent(in, 0) aliased its input")
		}
	})

	t.Run("a negative width pads nothing and is still a copy", func(t *testing.T) {
		out := padContent(in, -2)
		if len(out) != 3 || out[0] != "ab" || out[1] != "" {
			t.Fatalf("padContent(in, -2) = %q, want an equal copy", out)
		}
	})

	t.Run("an empty region yields a non-nil empty slice", func(t *testing.T) {
		out := padContent(nil, 4)
		if out == nil {
			t.Fatal("padContent(nil, 4) returned nil; the house style is a non-nil empty slice")
		}
		if len(out) != 0 {
			t.Fatalf("padContent(nil, 4) returned %d lines, want 0", len(out))
		}
	})
}

// TestPanReachability is LOG-05's core proof and the phase's one verified
// upstream defect: with the gutter pinned by LeftGutterFunc, the viewport's
// maxXOffset() is computed over the full width while the cut uses the body
// width, so an unpadded line's last gutterWidth cells are unreachable — and a
// line wider than the body but narrower than the pane cannot be panned at all.
// Padding every content line by the gutter width raises longestLineWidth by
// exactly that amount and makes the maximum the true body overflow.
func TestPanReachability(t *testing.T) {
	const (
		paneW  = 24
		gutter = 4
		bodyW  = paneW - gutter
	)
	longest := "0123456789012345678901234567890123456789" // 40 cells
	if ansi.StringWidth(longest) != 40 {
		t.Fatalf("the fixture line is %d cells, want 40", ansi.StringWidth(longest))
	}

	// reached pans right until the offset stops growing and returns it.
	reached := func(lines []string) (vp *viewport.Model, max int) {
		v := viewport.New()
		v.SoftWrap = false
		v.SetHorizontalStep(panStep)
		v.SetWidth(paneW)
		v.SetHeight(6)
		v.LeftGutterFunc = func(viewport.GutterContext) string { return strings.Repeat(".", gutter) }
		v.SetContentLines(lines)
		for i := 0; i < 100; i++ {
			before := v.XOffset()
			v.ScrollRight(panStep)
			if v.XOffset() == before {
				break
			}
		}
		return &v, v.XOffset()
	}

	t.Run("the padded line's tail is reachable", func(t *testing.T) {
		vp, max := reached(padContent([]string{longest}, gutter))
		if want := 40 - bodyW; max != want {
			t.Fatalf("maximum XOffset = %d, want %d", max, want)
		}
		shown := ansi.Cut(longest, vp.XOffset(), vp.XOffset()+bodyW)
		if want := longest[40-bodyW:]; shown != want {
			t.Fatalf("at maximum pan the body shows %q, want the line's last %d cells %q", shown, bodyW, want)
		}
		// The counter's M is the same arithmetic the pan reaches.
		if got, want := max, 40-bodyW; got != want {
			t.Fatalf("M = %d, want %d", got, want)
		}
	})

	t.Run("without the padding the tail is unreachable", func(t *testing.T) {
		// The defect, pinned so a regression in padContent is visible here: the
		// same viewport fed the raw line stops gutterWidth cells early.
		vp, max := reached([]string{longest})
		if want := 40 - paneW; max != want {
			t.Fatalf("unpadded maximum XOffset = %d, want %d (the defect's signature)", max, want)
		}
		// The reachable cut stops at source cell 40-gutter, so the line's last
		// gutterWidth cells are outside every window the pan can produce.
		shown := ansi.Cut(longest, vp.XOffset(), vp.XOffset()+bodyW)
		if want := longest[40-paneW : 40-gutter]; shown != want {
			t.Fatalf("unpadded pan shows %q, want %q (ending %d cells short of the line)",
				shown, want, gutter)
		}
		// The padded run proves the repair moves that end: it pans strictly
		// further and its cut is the line's true tail.
		paddedVP, paddedMax := reached(padContent([]string{longest}, gutter))
		if paddedMax <= max {
			t.Fatalf("padding did not extend the reachable offset: %d vs %d", paddedMax, max)
		}
		if got := ansi.Cut(longest, paddedVP.XOffset(), paddedVP.XOffset()+bodyW); got != longest[40-bodyW:] {
			t.Fatalf("the padded run did not expose the line's tail: %q", got)
		}
	})

	t.Run("a line wider than the body but narrower than the pane can pan", func(t *testing.T) {
		// 23 cells: wider than the 20-cell body, narrower than the 24-cell pane.
		// Unpadded, maxXOffset is 0 and the last 3 cells are silently lost.
		narrow := longest[:23]
		vp, max := reached(padContent([]string{narrow}, gutter))
		if want := 23 - bodyW; max != want {
			t.Fatalf("maximum XOffset = %d, want %d", max, want)
		}
		if shown := ansi.Cut(narrow, vp.XOffset(), vp.XOffset()+bodyW); shown != narrow[23-bodyW:] {
			t.Fatalf("the pan cannot reach the line's tail: %q", shown)
		}
		// The unpadded form cannot pan at all: maxXOffset stays 0.
		if _, unpadded := reached([]string{narrow}); unpadded != 0 {
			t.Fatalf("the unpadded narrow line panned to %d; the defect's zero-overflow signature is gone", unpadded)
		}
	})
}

// TestGutterRaccordPinning pins the raccord rule the pinned gutter exists for:
// a raccord row's whole drawing lives in the gutter and its pannable half is
// empty, so lane continuity holds vertically while the body pans.
func TestGutterRaccordPinning(t *testing.T) {
	rs := buildRows(raccordWindow(), render.Profile{}, raccordLabels, tierFull)
	for j, r := range rs.rows {
		if r.kind != rowRaccord {
			continue
		}
		if r.text != "" {
			t.Fatalf("raccord row %d has pannable text %q; its drawing must be entirely in the gutter", j, r.text)
		}
		if r.graph == "" {
			t.Fatalf("raccord row %d has an empty graph", j)
		}
	}
	// A commit row's graph is the prefix and its text is the remainder, never
	// the other way round.
	c := raccordWindow().Commits[0]
	if got, want := rs.rows[0].graph, c.GraphPrefix; got != want {
		t.Fatalf("commit row graph = %q, want %q", got, want)
	}
	if strings.HasPrefix(rs.rows[0].text, c.GraphPrefix) {
		t.Fatalf("the commit's graph prefix leaked into the pannable text: %q", rs.rows[0].text)
	}
}
