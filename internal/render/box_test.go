package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// boxWidths are the tiers the product actually draws at: the 80-column pane,
// the 45-column herdr pane and the 30-column floor.
var boxWidths = []int{80, 45, 30}

func TestBox(t *testing.T) {
	plain := Profile{}

	t.Run("every line is exactly the requested width", func(t *testing.T) {
		content := []string{
			"loc 12,345 code · 678 comment · 90 blank · counted · 2 minutes ago",
			"a line with a very long unbreakable token abcdefghijklmnopqrstuvwxyz0123456789",
			"",
			"short",
		}
		for _, w := range boxWidths {
			lines := Box(content, w, plain)
			if len(lines) == 0 {
				t.Fatalf("Box at %d cells drew nothing", w)
			}
			for i, line := range lines {
				if got := ansi.StringWidth(line); got != w {
					t.Fatalf("Box(%d) line %d measures %d cells, want %d: %q", w, i, got, w, line)
				}
			}
		}
	})

	t.Run("the frame is a rule top and bottom with railed interior lines", func(t *testing.T) {
		lines := Box([]string{"body"}, 40, plain)
		if len(lines) != 3 {
			t.Fatalf("Box drew %d lines for one content line, want 3 (two rules and one body)", len(lines))
		}
		if want := BoxTopLeft + strings.Repeat(BoxHorizontal, 38) + BoxTopRight; lines[0] != want {
			t.Fatalf("top rule = %q, want %q", lines[0], want)
		}
		if want := BoxBottomLeft + strings.Repeat(BoxHorizontal, 38) + BoxBottomRight; lines[2] != want {
			t.Fatalf("bottom rule = %q, want %q", lines[2], want)
		}
		if !strings.HasPrefix(lines[1], BoxRail) {
			t.Fatalf("interior line does not open with the box rail %q: %q", BoxRail, lines[1])
		}
		if !strings.HasSuffix(lines[1], " "+BoxVertical) {
			t.Fatalf("interior line does not close with the rail: %q", lines[1])
		}
	})

	t.Run("BoxRailPrefix is exactly the prefix every interior line opens with", func(t *testing.T) {
		// The recap's cursor marker strips this prefix to keep a selected row's
		// body text in its column, so a rail the box writes and a rail the
		// marker strips must be one string, under both profiles.
		for _, p := range []Profile{{}, {Enabled: true}} {
			lines := Box([]string{"body"}, 20, p)
			if !strings.HasPrefix(lines[1], BoxRailPrefix(p)) {
				t.Fatalf("Box(20, enabled=%v) interior line %q does not open with BoxRailPrefix %q",
					p.Enabled, lines[1], BoxRailPrefix(p))
			}
		}
	})

	t.Run("content wraps to the interior, word-aware then character fallback", func(t *testing.T) {
		// Interior is width-4: 10-4 = 6 cells.
		lines := Box([]string{"alpha beta gamma"}, 10, plain)
		want := []string{
			BoxTopLeft + strings.Repeat(BoxHorizontal, 8) + BoxTopRight,
			BoxRail + "alpha " + " " + BoxVertical,
			BoxRail + "beta  " + " " + BoxVertical,
			BoxRail + "gamma " + " " + BoxVertical,
			BoxBottomLeft + strings.Repeat(BoxHorizontal, 8) + BoxBottomRight,
		}
		if len(lines) != len(want) {
			t.Fatalf("Box drew %d lines, want %d:\n%s", len(lines), len(want), strings.Join(lines, "\n"))
		}
		for i := range want {
			if lines[i] != want[i] {
				t.Fatalf("line %d = %q, want %q", i, lines[i], want[i])
			}
		}

		// A word wider than the interior breaks mid-word rather than overflowing.
		lines = Box([]string{"abcdefghij"}, 10, plain)
		for _, want := range []string{BoxRail + "abcdef" + " " + BoxVertical, BoxRail + "ghij  " + " " + BoxVertical} {
			if !containsString(lines, want) {
				t.Fatalf("character-fallback wrap did not emit %q:\n%s", want, strings.Join(lines, "\n"))
			}
		}
	})

	t.Run("no interior is wider than the interior, even handed one", func(t *testing.T) {
		long := strings.Repeat("x", 100)
		lines := Box([]string{long}, 30, plain)
		for i, line := range lines {
			if got := ansi.StringWidth(line); got != 30 {
				t.Fatalf("line %d measures %d cells, want 30: %q", i, got, line)
			}
			if strings.Count(line, "x") > 26 {
				t.Fatalf("line %d kept %d body cells, want at most the 26-cell interior: %q", i, strings.Count(line, "x"), line)
			}
		}
	})

	t.Run("colour is an overlay: stripping a coloured box yields the monochrome bytes", func(t *testing.T) {
		on := Profile{Enabled: true}
		content := func(p Profile) []string {
			return []string{
				Style("loc 12,345 code · 678 comment · 90 blank", SGRBoldYellow, p.Enabled),
				Style("counted · 2 minutes ago · left out: vendor", SGRDim, p.Enabled),
			}
		}
		for _, w := range boxWidths {
			colored := Box(content(on), w, on)
			mono := Box(content(plain), w, plain)
			if len(colored) != len(mono) {
				t.Fatalf("Box(%d) drew %d coloured lines against %d monochrome lines", w, len(colored), len(mono))
			}
			for i := range mono {
				if got := stripSGR(colored[i]); got != mono[i] {
					t.Fatalf("Box(%d) line %d: stripping SGR changed the logical content:\n got %q\nwant %q", w, i, got, mono[i])
				}
			}
		}
	})

	t.Run("a styled span survives a wrap", func(t *testing.T) {
		on := Profile{Enabled: true}
		// The span straddles the break: the wrap must close it at the line's
		// end and re-open it on the line beneath.
		lines := Box([]string{Style("alpha beta gamma", SGRBoldYellow, true)}, 10, on)
		var styled int
		for _, line := range lines {
			if strings.Count(line, SGRBoldYellow) > 0 {
				styled++
				// Every line that opens a span closes it again before the rail.
				if !strings.Contains(line, SGRReset) {
					t.Fatalf("a line opened a span without closing it: %q", line)
				}
			}
		}
		if styled != 3 {
			t.Fatalf("the span was re-opened on %d lines, want one per wrapped body line (3):\n%s", styled, strings.Join(lines, "\n"))
		}
		if got, want := stripSGR(strings.Join(lines, "\n")), strings.Join(Box([]string{"alpha beta gamma"}, 10, plain), "\n"); got != want {
			t.Fatalf("the wrapped styled span changed the logical content:\n got %q\nwant %q", got, want)
		}
	})

	t.Run("colour disabled writes zero ESC bytes", func(t *testing.T) {
		for _, w := range boxWidths {
			lines := Box([]string{Style("loc 1,234 code", SGRBoldYellow, false), "counted · 5 minutes ago"}, w, plain)
			joined := strings.Join(lines, "\n")
			if strings.Contains(joined, "\x1b") {
				t.Fatalf("Box(%d) with colour disabled emitted an ESC byte: %q", w, joined)
			}
		}
	})

	t.Run("BoxDrawn is the threshold Box itself branches on", func(t *testing.T) {
		// The predicate is exported so a caller can find a boxed block's content
		// without counting lines, which is only sound while it agrees with what Box
		// drew: the assertion is against the drawn bytes, not against the constant.
		for _, w := range []int{boxMinWidth - 1, boxMinWidth, 40} {
			lines := Box([]string{"body"}, w, plain)
			draws := strings.HasPrefix(lines[0], BoxTopLeft)
			if draws != BoxDrawn(w) {
				t.Fatalf("Box(%d) opened with a top rule = %v, while BoxDrawn(%d) = %v", w, draws, w, BoxDrawn(w))
			}
			if !draws && BoxDrawn(w) {
				t.Fatalf("BoxDrawn(%d) promises a rectangle Box did not draw", w)
			}
		}
		if BoxDrawn(0) || BoxDrawn(-3) {
			t.Fatalf("BoxDrawn claims a rectangle at a width Box draws nothing at")
		}
	})

	t.Run("narrow and empty inputs degrade predictably", func(t *testing.T) {
		if lines := Box([]string{"body"}, 0, plain); lines != nil {
			t.Fatalf("Box at zero width = %q, want nil", lines)
		}
		if lines := Box([]string{"body"}, -3, plain); lines != nil {
			t.Fatalf("Box at negative width = %q, want nil", lines)
		}
		// Below the minimum there is no interior to draw a rectangle around:
		// the caller gets its own lines wrapped to the width, unboxed.
		lines := Box([]string{"alpha beta"}, boxMinWidth-1, plain)
		if len(lines) == 0 {
			t.Fatalf("Box below the minimum drew nothing")
		}
		for _, line := range lines {
			if got := ansi.StringWidth(line); got > boxMinWidth-1 {
				t.Fatalf("degraded line measures %d cells, want at most %d: %q", got, boxMinWidth-1, line)
			}
			if strings.ContainsAny(line, BoxTopLeft+BoxHorizontal+BoxVertical) {
				t.Fatalf("a width below the minimum still drew border runes: %q", line)
			}
		}

		// A box with no content is still a closed rectangle.
		empty := Box(nil, 30, plain)
		if len(empty) != 2 {
			t.Fatalf("Box(nil) drew %d lines, want the two rules", len(empty))
		}

		// An empty content line keeps its row rather than collapsing.
		blank := Box([]string{""}, 30, plain)
		if len(blank) != 3 {
			t.Fatalf("Box with one empty content line drew %d lines, want 3", len(blank))
		}
		if got := ansi.StringWidth(blank[1]); got != 30 {
			t.Fatalf("empty content line measures %d cells, want 30", got)
		}
	})
}

func TestBoxTitled(t *testing.T) {
	plain := Profile{}
	on := Profile{Enabled: true}

	t.Run("every line is exactly the requested width", func(t *testing.T) {
		content := []string{
			"loc 12,345 code · 678 comment · 90 blank · counted · 2 minutes ago",
			"a line with a very long unbreakable token abcdefghijklmnopqrstuvwxyz0123456789",
			"",
			"short",
		}
		for _, w := range boxWidths {
			for _, title := range []BoxTitle{{Text: "KPI"}, {Text: "Warming", Focused: true}} {
				lines := BoxTitled(content, w, title, plain)
				if len(lines) == 0 {
					t.Fatalf("BoxTitled at %d cells drew nothing", w)
				}
				for i, line := range lines {
					if got := ansi.StringWidth(line); got != w {
						t.Fatalf("BoxTitled(%d, %q) line %d measures %d cells, want %d: %q",
							w, title.Text, i, got, w, line)
					}
				}
			}
		}
	})

	t.Run("the title rides in the top rule, delimited by one dash and one space", func(t *testing.T) {
		lines := BoxTitled([]string{"body"}, 30, BoxTitle{Text: "KPI"}, plain)
		if len(lines) != 3 {
			t.Fatalf("BoxTitled drew %d lines for one content line, want 3", len(lines))
		}
		if want := BoxTopLeft + BoxHorizontal + " KPI " + strings.Repeat(BoxHorizontal, 22) + BoxTopRight; lines[0] != want {
			t.Fatalf("titled top rule = %q, want %q", lines[0], want)
		}
		if want := BoxBottomLeft + strings.Repeat(BoxHorizontal, 28) + BoxBottomRight; lines[2] != want {
			t.Fatalf("bottom rule = %q, want %q", lines[2], want)
		}
		if !strings.HasPrefix(lines[1], BoxRailPrefix(plain)) || !strings.HasSuffix(lines[1], " "+BoxVertical) {
			t.Fatalf("interior line is not railed: %q", lines[1])
		}
		// The rail is the same two cells whatever the focus state: the cursor
		// marker's contract is written against that prefix.
		focused := BoxTitled([]string{"body"}, 30, BoxTitle{Text: "KPI", Focused: true}, plain)
		if !strings.HasPrefix(focused[1], BoxRailPrefix(plain)) {
			t.Fatalf("a focused block's interior line does not open with BoxRailPrefix: %q", focused[1])
		}
	})

	t.Run("the focused title leads with the marker rune", func(t *testing.T) {
		lines := BoxTitled([]string{"body"}, 30, BoxTitle{Text: "KPI", Focused: true}, plain)
		if want := BoxTopLeft + BoxHorizontal + " " + BoxFocusMarker + " KPI " + strings.Repeat(BoxHorizontal, 20) + BoxTopRight; lines[0] != want {
			t.Fatalf("focused top rule = %q, want %q", lines[0], want)
		}
		if !strings.Contains(lines[0], BoxFocusMarker) {
			t.Fatalf("no marker rune in the focused rule: %q", lines[0])
		}
		unfocused := BoxTitled([]string{"body"}, 30, BoxTitle{Text: "KPI"}, plain)
		if strings.Contains(unfocused[0], BoxFocusMarker) {
			t.Fatalf("an unfocused rule carries the marker: %q", unfocused[0])
		}
	})

	t.Run("a title that does not fit is not drawn", func(t *testing.T) {
		lines := BoxTitled([]string{"body"}, 10, BoxTitle{Text: "Warming"}, plain)
		if want := BoxTopLeft + strings.Repeat(BoxHorizontal, 8) + BoxTopRight; lines[0] != want {
			t.Fatalf("an over-wide title was drawn anyway: %q, want %q", lines[0], want)
		}
	})

	t.Run("colour is an overlay: stripping a coloured block yields the monochrome bytes", func(t *testing.T) {
		for _, title := range []BoxTitle{{Text: "KPI"}, {Text: "KPI", Focused: true}} {
			for _, w := range boxWidths {
				colored := BoxTitled([]string{"body"}, w, title, on)
				mono := BoxTitled([]string{"body"}, w, title, plain)
				for i := range mono {
					if got := stripSGR(colored[i]); got != mono[i] {
						t.Fatalf("BoxTitled(%d) line %d: stripping SGR changed the logical content:\n got %q\nwant %q",
							w, i, got, mono[i])
					}
				}
				// The focus signal is a printable rune, so it survives a pane with
				// no colour to spend.
				if title.Focused && !strings.Contains(mono[0], BoxFocusMarker) {
					t.Fatalf("the monochrome focused rule carries no marker: %q", mono[0])
				}
			}
		}
	})

	t.Run("narrow and empty inputs degrade predictably", func(t *testing.T) {
		if lines := BoxTitled([]string{"body"}, 0, BoxTitle{Text: "KPI"}, plain); lines != nil {
			t.Fatalf("BoxTitled at zero width = %q, want nil", lines)
		}
		if lines := BoxTitled([]string{"body"}, -3, BoxTitle{Text: "KPI"}, plain); lines != nil {
			t.Fatalf("BoxTitled at negative width = %q, want nil", lines)
		}
		lines := BoxTitled([]string{"alpha beta"}, boxMinWidth-1, BoxTitle{Text: "KPI"}, plain)
		for _, line := range lines {
			if got := ansi.StringWidth(line); got > boxMinWidth-1 {
				t.Fatalf("degraded line measures %d cells, want at most %d: %q", got, boxMinWidth-1, line)
			}
			if strings.ContainsAny(line, BoxTopLeft+BoxHorizontal+BoxVertical) {
				t.Fatalf("a width below the minimum still drew border runes: %q", line)
			}
		}
	})

	t.Run("colour disabled writes zero ESC bytes", func(t *testing.T) {
		for _, w := range boxWidths {
			lines := BoxTitled([]string{Style("loc 1,234 code", SGRBoldYellow, false), "counted · 5 minutes ago"},
				w, BoxTitle{Text: "KPI", Focused: true}, plain)
			if joined := strings.Join(lines, "\n"); strings.Contains(joined, "\x1b") {
				t.Fatalf("BoxTitled(%d) with colour disabled emitted an ESC byte: %q", w, joined)
			}
		}
	})
}

func TestPadCells(t *testing.T) {
	cases := []struct {
		name string
		in   string
		w    int
		want string
	}{
		{"pads short", "ab", 5, "ab   "},
		{"exact passes through", "abcde", 5, "abcde"},
		{"cuts wide", "abcdefgh", 5, "abcde"},
		{"zero width is empty", "abc", 0, ""},
		{"measures styled strings ANSI-aware", Style("abc", SGRBoldYellow, true), 5, Style("abc", SGRBoldYellow, true) + "  "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := padCells(tc.in, tc.w); got != tc.want {
				t.Fatalf("padCells(%q, %d) = %q, want %q", tc.in, tc.w, got, tc.want)
			}
		})
	}
}

func TestWrapCells(t *testing.T) {
	t.Run("zero width wraps to nothing", func(t *testing.T) {
		if got := wrapCells("abc", 0); got != nil {
			t.Fatalf("wrapCells at zero width = %q, want nil", got)
		}
	})
	t.Run("empty input is one empty line", func(t *testing.T) {
		got := wrapCells("", 10)
		if len(got) != 1 || got[0] != "" {
			t.Fatalf("wrapCells(\"\", 10) = %q, want one empty line", got)
		}
	})
	t.Run("a cell wider than the line is taken alone", func(t *testing.T) {
		// A CJK rune is two cells; at a one-cell width it cannot be split and
		// must not loop.
		got := wrapCells("漢漢", 1)
		if len(got) != 2 || got[0] != "漢" || got[1] != "漢" {
			t.Fatalf("wrapCells(\"漢漢\", 1) = %q, want the two runes on their own lines", got)
		}
	})
	t.Run("a count and its noun are not split when another break exists", func(t *testing.T) {
		// 41 cells is the 45-column card's interior, the tier where the git
		// figure wraps. The last space inside the line separates `1` from
		// `conflict`, which is exactly the pair the reader reads as one figure.
		got := wrapCells("git: 3 modified · 2 untracked · 1 conflict", 41)
		want := []string{"git: 3 modified · 2 untracked ·", "1 conflict"}
		if len(got) != len(want) {
			t.Fatalf("wrapCells at 41 cells = %q, want %q", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("line %d = %q, want %q", i, got[i], want[i])
			}
		}

		// When the count's own gap is the line's only space it is still taken:
		// the alternative would be a break inside a word.
		if got := wrapCells("12 conflict", 5); got[0] != "12" {
			t.Fatalf("the line's only space was refused, so the break fell inside a word: %q", got)
		}
	})

	t.Run("no line exceeds the width", func(t *testing.T) {
		s := "the quick brown fox jumps over the lazy dog"
		for w := 1; w <= 20; w++ {
			for _, line := range wrapCells(s, w) {
				if got := ansi.StringWidth(line); got > w {
					t.Fatalf("wrapCells(%q, %d) emitted a %d-cell line: %q", s, w, got, line)
				}
			}
		}
	})
}

func containsString(haystack []string, needle string) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}
