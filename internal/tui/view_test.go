package tui

import (
	"strconv"
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/electroheadfx/efx-next/internal/render"
)

// TestFooterZones pins the footer's zone arithmetic as a pure function of
// (width, zones, ladder): exactly one unwrapped row at every supported width,
// the counter never dropped, the hint groups dropping by importance, and the
// state zone tail-truncating before `? help` is ever at risk — the footer's own
// overflow row in the UI-SPEC (LOG-06/LOG-07, T-02-19).
func TestFooterZones(t *testing.T) {
	h := newTestModel(render.Profile{}).help
	ladder := defaultKeyMap().hintLadder(viewLog)

	t.Run("a wide pane composes all three zones", func(t *testing.T) {
		// 95 is the first width at which the log's widest rung — which now
		// carries the switch, D-08 — still fits beside the whole state and the
		// counter: 10 counter + 2 gap + 29 state + 2 gap + 52 hints. Below it
		// the ladder outranks the state and the state tail-truncates into what
		// is left instead (the subtest below).
		got := footerZones(95, "[ ]0/52[>]", headNotLoaded, ladder, h)
		for _, want := range []string{"[ ]0/52[>]", headNotLoaded, "j/k move", "? help"} {
			if !strings.Contains(got, want) {
				t.Fatalf("the footer lost %q: %q", want, got)
			}
		}
		if strings.ContainsRune(got, '\n') {
			t.Fatalf("the footer is more than one row: %q", got)
		}
	})

	t.Run("the switch rides the widest rung where the state truncates", func(t *testing.T) {
		// The deliberate cost of D-08 at the 80-cell pane: the ladder outranks
		// the state, so the widest rung (which carries `tab OpenGSD-core`) is kept
		// and the state tail-truncates into the 14 cells left of it — never the
		// other way round, and never at the counter's or `? help`'s expense.
		got := footerZones(80, "[ ]0/52[>]", headNotLoaded, ladder, h)
		if !strings.Contains(got, "tab OpenGSD-core") || !strings.Contains(got, "? help") {
			t.Fatalf("the switch or `? help` was dropped: %q", got)
		}
		if !strings.HasPrefix(got, "[ ]0/52[>]"+zoneGap) {
			t.Fatalf("the counter was truncated: %q", got)
		}
		if want := truncateCells(headNotLoaded, 14); !strings.Contains(got, want) {
			t.Fatalf("the state zone is not the truncated %q: %q", want, got)
		}
		if w := lipgloss.Width(got); w != 80 {
			t.Fatalf("the footer measured %d cells at 80: %q", w, got)
		}
	})

	t.Run("the ladder drops j/k move first, and ? help never", func(t *testing.T) {
		// A ten-cell counter leaves twelve cells at the 24-cell floor: only the
		// ladder's last entry survives, and it is the one that must.
		got := footerZones(24, "[ ]0/93[>]", "", ladder, h)
		if !strings.Contains(got, "? help") {
			t.Fatalf("`? help` was dropped at the 24-cell floor: %q", got)
		}
		for _, wider := range []string{"j/k move", "/ search", "y copy"} {
			if strings.Contains(got, wider) {
				t.Fatalf("%q survived a 24-cell footer: %q", wider, got)
			}
		}
		if !strings.Contains(got, "[ ]0/93[>]") {
			t.Fatalf("the counter was dropped at the 24-cell floor: %q", got)
		}
		if w := lipgloss.Width(got); w > 24 {
			t.Fatalf("the footer measured %d cells at 24, so it wraps: %q", w, got)
		}
	})

	t.Run("the state truncates before ? help drops", func(t *testing.T) {
		got := footerZones(40, "[ ]0/93[>]", headNotLoaded, ladder, h)
		if !strings.Contains(got, "? help") {
			t.Fatalf("`? help` was dropped while the state was truncated: %q", got)
		}
		if !strings.Contains(got, ellipsis) {
			t.Fatalf("the state zone was not tail-truncated: %q", got)
		}
		if strings.HasPrefix(got, "[ ]0/93[>]"+zoneGap+"HEAD not loaded") {
			t.Fatalf("the state zone was not shortened: %q", got)
		}
		if strings.Contains(got, "j/k move") {
			t.Fatalf("the ladder kept `j/k move` while the state still needed room: %q", got)
		}
		if w := lipgloss.Width(got); w > 40 {
			t.Fatalf("the footer measured %d cells at 40, so it wraps: %q", w, got)
		}
	})

	t.Run("an empty zone leaves no orphan gap", func(t *testing.T) {
		withState := footerZones(80, "[ ]0/52[>]", headNotLoaded, ladder, h)
		without := footerZones(80, "[ ]0/52[>]", "", ladder, h)
		if !strings.HasPrefix(without, "[ ]0/52[>]"+zoneGap) {
			t.Fatalf("the counter and the hints are not joined by the zone gap: %q", without)
		}
		if strings.Contains(without, zoneGap+zoneGap) {
			t.Fatalf("the empty state left a double gap behind: %q", without)
		}
		if lipgloss.Width(without) >= lipgloss.Width(withState) {
			t.Fatalf("dropping the state did not shorten the footer: %d vs %d",
				lipgloss.Width(without), lipgloss.Width(withState))
		}
	})
}

// TestHintLadder sweeps the four declared widths and pins the UI-SPEC's drop
// order at each of them: the footer is exactly one unwrapped row everywhere,
// `j/k move` is the first group to go, `y copy` next and `/ search` after it,
// while `? help` and the counter survive at the 24-cell floor (LOG-07,
// Copywriting Contract's Footer hints row, T-02-19). It then pins D-08's
// per-view ladders — each keeps `? help` last, so the never-dropped rung is the
// one that always names the way out — with the recap's re-aimed for the focus
// model: its switch walks the blocks rather than leaving the view, and Esc is
// the key its tail names as the leaving one.
func TestHintLadder(t *testing.T) {
	km := defaultKeyMap()
	h := newTestModel(render.Profile{}).help
	ladder := km.hintLadder(viewLog)
	// A counter from a real frame at 80 cells: eleven cells wide, so the sweep
	// exercises the ladder and not the counter's own width.
	const counter = "[ ] 0/69[>]"

	cases := []struct {
		width  int
		want   []string
		absent []string
	}{
		// The switch rides the widest rung, so 80 names it and every narrower
		// sweep below is the UI-SPEC's own rung, untouched.
		{80, []string{"j/k move", "/ search", "y copy", "tab OpenGSD-core", "? help"}, nil},
		{44, []string{"/ search", "y copy", "? help"}, []string{"j/k move", "tab OpenGSD-core"}},
		{30, []string{"/ search", "? help"}, []string{"j/k move", "y copy", "tab OpenGSD-core"}},
		{24, []string{"? help"}, []string{"j/k move", "y copy", "/ search", "tab OpenGSD-core"}},
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.width), func(t *testing.T) {
			got := footerZones(tc.width, counter, "", ladder, h)
			for _, want := range append([]string{counter}, tc.want...) {
				if !strings.Contains(got, want) {
					t.Fatalf("the %d-cell footer lost %q: %q", tc.width, want, got)
				}
			}
			for _, absent := range tc.absent {
				if strings.Contains(got, absent) {
					t.Fatalf("the %d-cell footer kept %q: %q", tc.width, absent, got)
				}
			}
			if strings.ContainsRune(got, '\n') {
				t.Fatalf("the %d-cell footer is more than one row: %q", tc.width, got)
			}
			if w := lipgloss.Width(got); w > tc.width {
				t.Fatalf("the %d-cell footer measured %d cells: %q", tc.width, w, got)
			}
		})
	}

	t.Run("each ladder names its own switch and keeps help last", func(t *testing.T) {
		// D-08, re-aimed for the focus model: the log's ladder says
		// `tab OpenGSD-core`, and `? help` ends every rung of both, so the rung
		// the width ladder keeps is the one that still names its view's way out.
		// The recap's
		// switch no longer leaves — Tab walks the block focus — so what its
		// ladder must name is the focus cycle and the key that does leave, Esc
		// worded `back`.
		ladders := []struct {
			name   string
			ladder [][]key.Binding
			want   [][2]string // key/description pairs the ladder must carry
		}{
			{"log", km.hintLadder(viewLog), [][2]string{{"tab", "OpenGSD-core"}}},
			{"recap", km.hintLadder(viewRecap), [][2]string{{"tab", "next block"}, {"esc", "back"}}},
		}
		for _, tc := range ladders {
			t.Run(tc.name, func(t *testing.T) {
				present := make([]bool, len(tc.want))
				for _, entry := range tc.ladder {
					if len(entry) == 0 {
						t.Fatal("the ladder carries an empty rung")
					}
					if last := entry[len(entry)-1].Help(); last.Key != km.Help.Help().Key || last.Desc != km.Help.Help().Desc {
						t.Fatalf("a rung does not end in `? help`: %+v", last)
					}
					for _, b := range entry {
						help := b.Help()
						for i, want := range tc.want {
							if help.Key == want[0] && help.Desc == want[1] {
								present[i] = true
							}
						}
					}
				}
				for i, ok := range present {
					if !ok {
						t.Fatalf("the %s ladder never names `%s %s`", tc.name, tc.want[i][0], tc.want[i][1])
					}
				}
			})
		}
		// The recap's 24-cell footer has no counter, so its narrowest rung is
		// the whole tail: the focus cycle and Esc both overflow 24 cells, so
		// what survives there is the `? help` that points at the overlay — and
		// the overlay is where the two keys must therefore be documented, or
		// neither is reachable at the narrowest tier.
		got := footerZones(24, "", "", km.hintLadder(viewRecap), h)
		if !strings.Contains(got, "? help") {
			t.Fatalf("the recap's 24-cell footer lost the way to the overlay: %q", got)
		}
		named := map[string]bool{}
		for _, group := range km.fullHelp(viewRecap) {
			for _, b := range group {
				help := b.Help()
				named[help.Key+" "+help.Desc] = true
			}
		}
		for _, want := range []string{"tab next block", "esc back"} {
			if !named[want] {
				t.Fatalf("the recap's 24-cell footer points at `? help`, but the overlay never names `%s`", want)
			}
		}
	})
}

// TestTruncateCells pins the state zone's cut: the head survives, an ASCII
// ellipsis marks the cut, and a width with no room for the marker keeps the
// head rather than emitting a bare `...`.
func TestTruncateCells(t *testing.T) {
	cases := []struct {
		name  string
		in    string
		cells int
		want  string
	}{
		{"it fits", headNotLoaded, 40, headNotLoaded},
		{"the exact width", "abcdef", 6, "abcdef"},
		{"a tail cut", "abcdefgh", 6, "abc..."},
		{"no room for the ellipsis", "abcdefgh", 3, "abc"},
		{"a single cell", "abcdefgh", 1, "a"},
		{"a negative width", "abcdefgh", -1, ""},
		{"an empty input", "", 10, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := truncateCells(tc.in, tc.cells)
			if got != tc.want {
				t.Fatalf("truncateCells(%q, %d) = %q, want %q", tc.in, tc.cells, got, tc.want)
			}
			if tc.cells >= 1 && lipgloss.Width(got) > tc.cells {
				t.Fatalf("truncateCells(%q, %d) measured %d cells", tc.in, tc.cells, lipgloss.Width(got))
			}
		})
	}
}
