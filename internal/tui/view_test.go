package tui

import (
	"strconv"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/lmarques/efx-next/internal/render"
)

// TestFooterZones pins the footer's zone arithmetic as a pure function of
// (width, zones, ladder): exactly one unwrapped row at every supported width,
// the counter never dropped, the hint groups dropping by importance, and the
// state zone tail-truncating before `? help` is ever at risk — the footer's own
// overflow row in the UI-SPEC (LOG-06/LOG-07, T-02-19).
func TestFooterZones(t *testing.T) {
	h := newTestModel(render.Profile{}).help
	ladder := defaultKeyMap().hintLadder()

	t.Run("a wide pane composes all three zones", func(t *testing.T) {
		got := footerZones(80, "[ ]0/52[>]", headNotLoaded, ladder, h)
		for _, want := range []string{"[ ]0/52[>]", headNotLoaded, "j/k move", "? help"} {
			if !strings.Contains(got, want) {
				t.Fatalf("the footer lost %q: %q", want, got)
			}
		}
		if strings.ContainsRune(got, '\n') {
			t.Fatalf("the footer is more than one row: %q", got)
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
// Copywriting Contract's Footer hints row, T-02-19).
func TestHintLadder(t *testing.T) {
	h := newTestModel(render.Profile{}).help
	ladder := defaultKeyMap().hintLadder()
	// A counter from a real frame at 80 cells: eleven cells wide, so the sweep
	// exercises the ladder and not the counter's own width.
	const counter = "[ ] 0/69[>]"

	cases := []struct {
		width  int
		want   []string
		absent []string
	}{
		{80, []string{"j/k move", "/ search", "y copy", "? help"}, nil},
		{44, []string{"/ search", "y copy", "? help"}, []string{"j/k move"}},
		{30, []string{"/ search", "? help"}, []string{"j/k move", "y copy"}},
		{24, []string{"? help"}, []string{"j/k move", "y copy", "/ search"}},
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
