package tui

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/render"
)

// update rewrites the fixtures instead of comparing them:
//
//	go test ./internal/tui/ -run TestGolden -update
//
// It is a plain flag.Bool and the comparison is plain string equality: no
// third-party golden helper is imported (x/exp/golden is a test dependency of a
// dependency and would put a module the plan forbids into go.mod).
var update = flag.Bool("update", false, "rewrite the golden fixtures instead of comparing them")

// sgrPattern matches every SGR sequence our palette emits, so a colour-enabled
// frame can be reduced to its logical content and compared with the monochrome
// fixture.
var sgrPattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

// stripSGR removes our own styling.
func stripSGR(s string) string { return sgrPattern.ReplaceAllString(s, "") }

// firstRow is the frame's first row — the cursor's commit row, whose gutter cell
// carries the selection marker.
func firstRow(frame string) string {
	rows := strings.Split(frame, "\n")
	if len(rows) == 0 {
		return ""
	}
	return rows[0]
}

// goldenWindow is the window both live-log fixtures render. It is deliberately
// two commits: one merge commit carrying raccord lines and refs, one
// undecorated commit with a subject longer than 80 cells. Together they yield
// exactly three body rows, which is what lets the same window produce a frame
// of exactly four rows at the 24x4 hard floor (three body rows then the
// footer) — the property the floor fixture exists to pin.
func goldenWindow() log.Window {
	head := "aaa111122223333444455556666777788889999a"
	return log.Window{
		Head: &head,
		Commits: []log.Commit{
			{
				Hash:        "aaa111122223333444455556666777788889999a",
				ShortHash:   "aaa1111",
				Parents:     []string{"bbb2222", "ccc3333"},
				Refs:        []string{"HEAD -> main", "origin/main"},
				Subject:     "merge: wire the follower into the event loop",
				AuthorName:  "Laurent Marques",
				AuthorDate:  at(-2 * time.Hour),
				GraphPrefix: "*   ",
				Raccord:     []string{"|\\"},
			},
			{
				Hash:        "bbb222233334444555566667777888899990000b",
				ShortHash:   "bbb2222",
				Parents:     []string{"ddd4444"},
				Subject:     longSubject,
				AuthorName:  "Laurent Marques",
				AuthorDate:  at(-26 * time.Hour),
				GraphPrefix: "* ",
			},
		},
	}
}

// longSubject is the long-line case: with the graph prefix, the hash, the
// relative date and the author around it, the rendered row exceeds 80 cells.
// The row builder must emit it whole — wrapping is never this layer's
// decision — and the pane-width cut is the viewport's, at the pane edge.
const longSubject = "refactor: fold the relative-date ladder into the render seam so the TUI and the text mirror cannot drift"

// tierWindow is the tier fixtures' window: two short commits whose *full* rows
// fit inside a 45-cell pane whole, label and author included. goldenWindow
// cannot carry the tier fixtures: at 45 cells its body is 40 cells and its
// subjects are longer than that, so its author would be cut away exactly where
// the boundary fixture must show it. Here the width, not the content, is what
// decides the tier — the full form would still fit at 44 cells, and the compact
// form renders anyway (LOG-07).
func tierWindow() log.Window {
	head := "aaa111122223333444455556666777788889999a"
	return log.Window{
		Head: &head,
		Commits: []log.Commit{
			{
				Hash:        "aaa111122223333444455556666777788889999a",
				ShortHash:   "aaa1111",
				Subject:     "wire tui",
				AuthorName:  "Ada",
				AuthorDate:  at(-2 * time.Hour),
				GraphPrefix: "* ",
			},
			{
				Hash:        "bbb222233334444555566667777888899990000b",
				ShortHash:   "bbb2222",
				Subject:     "fix parser",
				AuthorName:  "Bo",
				AuthorDate:  at(-26 * time.Hour),
				GraphPrefix: "* ",
			},
		},
	}
}

// renderFrame builds one synthetic model from a window and a size and returns
// its frame with a single trailing newline normalized away.
func renderFrame(win log.Window, width, height int, profile render.Profile) string {
	m := newTestModel(profile)
	m.width, m.height = width, height
	m.setWindow(win)
	return strings.TrimSuffix(m.render(), "\n")
}

// goldenFrame compares renderFrame's bytes with testdata/<name>.golden
// byte-for-byte, normalising a single trailing newline on both sides so a
// stray newline cannot mask a real difference. With -update it writes the
// fixture instead, and it refuses to let an ESC byte into a monochrome
// fixture.
func goldenFrame(t *testing.T, name string, win log.Window, width, height int, profile render.Profile) string {
	t.Helper()
	got := renderFrame(win, width, height, profile)
	goldenBytes(t, name, got, profile)
	return got
}

// goldenBytes is goldenFrame's comparison half, split out for the fixtures that
// need a model the window-and-size constructor cannot express (the zero-match
// state is a window plus an applied filter).
func goldenBytes(t *testing.T, name, got string, profile render.Profile) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got+"\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
		return
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v (regenerate with -update)", path, err)
	}
	want := strings.TrimSuffix(string(raw), "\n")
	if got != want {
		t.Fatalf("golden mismatch for %s\n got:\n%s\n want:\n%s", name, got, want)
	}
	if !profile.Enabled && strings.ContainsRune(got, '\x1b') {
		t.Fatalf("monochrome fixture %s contains an ESC byte:\n%s", name, got)
	}
}

// TestGoldenFrames freezes the two live-log frames. The fixture bytes are the
// monochrome form — colour is the designed overlay, not the designed content —
// and the same window feeds both sizes.
func TestGoldenFrames(t *testing.T) {
	t.Run("80x24", func(t *testing.T) {
		got := goldenFrame(t, "live-log-80x24", goldenWindow(), 80, 24, render.Profile{})

		// The row string is assembled whole; the frame shows the pane-width
		// window minus the pinned gutter, so the viewport cuts the long row at
		// the body's edge.
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(goldenWindow())
		if !strings.Contains(m.rows.rows[2].text, longSubject) {
			t.Fatalf("the long subject was not assembled whole: %q", m.rows.rows[2].text)
		}
		if strings.Contains(got, longSubject) {
			t.Fatalf("the viewport did not cut the long row to the body width:\n%s", got)
		}
		if !strings.Contains(got, "|\\") {
			t.Fatalf("the raccord row is missing:\n%s", got)
		}
		// The regenerated fixture must not have lost a field. Every commit's
		// short hash is in the frame, and every subject is either whole (the
		// rows that fit) or the head of the pane's cut (the long row) — an
		// assertion on the bytes alone cannot tell a regeneration that dropped
		// a field from one that legitimately re-wrapped.
		for i, c := range goldenWindow().Commits {
			if !strings.Contains(got, c.ShortHash) {
				t.Fatalf("the regenerated fixture lost commit %d's short hash %q:\n%s", i, c.ShortHash, got)
			}
			if head := ansi.Cut(c.Subject, 0, 10); !strings.Contains(got, head) {
				t.Fatalf("the regenerated fixture lost commit %d's subject head %q:\n%s", i, head, got)
			}
		}
		// The pinned gutter carries the graph and the marker, and the row text
		// no longer wastes cells on the graph.
		if !strings.HasPrefix(firstRow(got), gutterMarker) {
			t.Fatalf("the cursor's row does not start with the selection marker:\n%s", got)
		}
		// LOG-06's counter zone is in the footer, at rest: offset 0, the
		// region's overflow, and the right-hand edge marker.
		if zone := m.counterZone(); !strings.Contains(got, zone) {
			t.Fatalf("the footer lost its counter zone %q:\n%s", zone, got)
		}
		if !strings.Contains(firstRow(got), "aaa1111 - (2 hours ago)") {
			t.Fatalf("the full tier lost the hash or the age label:\n%s", got)
		}
		if !strings.Contains(m.rows.rows[0].text, "Laurent Marques") {
			t.Fatalf("the author label was not assembled whole: %q", m.rows.rows[0].text)
		}
	})

	t.Run("24x4", func(t *testing.T) {
		got := goldenFrame(t, "live-log-24x4", goldenWindow(), 24, 4, render.Profile{})
		rows := strings.Split(got, "\n")
		if len(rows) != 4 {
			t.Fatalf("the 24x4 frame must be exactly four rows, got %d:\n%s", len(rows), got)
		}
		// Every row measures at most the pane, so the terminal never wraps one
		// and the frame's row count holds.
		for i, row := range rows {
			if w := ansi.StringWidth(row); w > 24 {
				t.Fatalf("row %d measures %d cells at the 24-cell floor: %q", i, w, row)
			}
		}
		// The footer is one unwrapped row: no row carries an embedded newline
		// (strings.Split would have shown it) and the footer fits the pane.
		footer := rows[len(rows)-1]
		if !strings.Contains(footer, "? help") {
			t.Fatalf("the last row is not the footer: %q", footer)
		}
		if !strings.Contains(footer, "0/") {
			t.Fatalf("the floor's footer lost its counter: %q", footer)
		}
		if !strings.HasPrefix(firstRow(got), gutterMarker) {
			t.Fatalf("the cursor's row does not start with the selection marker:\n%s", got)
		}
		// The pane is below the 45-cell boundary, so the rows render the
		// compact form: the short hash and the subject, and neither the
		// parenthesised age label nor the author. Asserted on the assembled row
		// as well as on the fixture, so a regeneration cannot silently change
		// the tier.
		m := newTestModel(render.Profile{})
		m.width, m.height = 24, 4
		m.setWindow(goldenWindow())
		if m.rowsTier != tierCompact {
			t.Fatalf("a 24-cell pane built the %v tier", m.rowsTier)
		}
		if !strings.Contains(m.rows.rows[2].text, longSubject) {
			t.Fatalf("the compact row was cut rather than built: %q", m.rows.rows[2].text)
		}
		for i, c := range goldenWindow().Commits {
			if !strings.Contains(got, c.ShortHash) {
				t.Fatalf("the regenerated fixture lost commit %d's short hash %q:\n%s", i, c.ShortHash, got)
			}
			if head := ansi.Cut(c.Subject, 0, 10); !strings.Contains(got, head) {
				t.Fatalf("the regenerated fixture lost commit %d's subject head %q:\n%s", i, head, got)
			}
		}
		if strings.Contains(got, "ago)") || strings.Contains(got, "Laurent Marques") {
			t.Fatalf("the compact tier rendered a full-tier field:\n%s", got)
		}
	})
}

// zeroMatchModel is the zero-match fixture's model: an empty window under an
// applied filter, the state a search that matched nothing leaves behind.
func zeroMatchModel(t *testing.T) *model {
	t.Helper()
	m, _ := withFollower(t)
	m.width, m.height = 80, 24
	// The query first, the filtered window second: the arrival is what re-syncs
	// the body, exactly as the real search's window would.
	spec := ParseQuery("path:internal/log fix")
	m.applyQuery(&spec)
	m.setWindow(log.Window{Commits: []log.Commit{}})
	return m
}

// TestGoldenZeroMatch freezes LOG-10's zero-match state at 80x24: the body's
// two lines, the `filter:` marker in the footer's state zone, the counter and
// the hints intact — and, logically, never the unfiltered `no commits yet`
// copy that would make a filtered view look unfiltered.
func TestGoldenZeroMatch(t *testing.T) {
	got := strings.TrimSuffix(zeroMatchModel(t).render(), "\n")
	goldenBytes(t, "search-zero-matches", got, render.Profile{})

	rows := strings.Split(got, "\n")
	if len(rows) != 24 {
		t.Fatalf("the zero-match frame is %d rows, want the pane's 24:\n%s", len(rows), got)
	}
	footer := rows[len(rows)-1]
	if !strings.Contains(footer, "? help") {
		t.Fatalf("the last row is not the footer: %q", footer)
	}
	// The ladder's widest rung now carries the switch (D-08), so the marker is
	// re-cut into the 15 cells the counter and that rung leave at 80: the head
	// of the query survives the same way the live frame's does.
	if want := truncateCells(filterPrefix+"path:internal/log fix", 15); !strings.Contains(footer, want) {
		t.Fatalf("the footer lost the filter marker %q: %q", want, footer)
	}
	if !strings.Contains(got, zeroMatchHeading) || !strings.Contains(got, zeroMatchHint) {
		t.Fatalf("the body lost the zero-match copy:\n%s", got)
	}
	if strings.Contains(got, emptyHeading) {
		t.Fatalf("the zero-match frame rendered the unfiltered empty state:\n%s", got)
	}
}

// TestGoldenTierFrames freezes the LOG-07 ladder at its three declared sizes.
// These are the `🧪 backstop` row's evidence: the tiers are asserted by
// construction on the model *and* by bytes on the frame, so a regeneration that
// silently swapped a field set for a truncation fails rather than passes.
func TestGoldenTierFrames(t *testing.T) {
	t.Run("45x24 is the full tier's lowest width", func(t *testing.T) {
		got := goldenFrame(t, "full-45x24", tierWindow(), 45, 24, render.Profile{})

		m := newTestModel(render.Profile{})
		m.width, m.height = 45, 24
		m.setWindow(tierWindow())
		if m.rowsTier != tierFull {
			t.Fatalf("a 45-cell pane built the %v tier, want the full one", m.rowsTier)
		}
		// The boundary is visible: the frame carries a whole full row, label
		// and author included, and no row was cut for it.
		if !strings.Contains(got, "(2 hours ago)") {
			t.Fatalf("the full fixture lost the age label:\n%s", got)
		}
		if !strings.Contains(got, "- Ada") {
			t.Fatalf("the full fixture lost the author:\n%s", got)
		}
		for _, row := range m.rows.rows {
			if w, body := ansi.StringWidth(row.text), m.vp.Width()-gutterWidth(m.vp.Width(), graphTextWidth(m.rows.rows)); w > body {
				t.Fatalf("a full row is %d cells wide against a %d-cell body: %q", w, body, row.text)
			}
		}
	})

	t.Run("44x20 and 30x10 are the compact tier", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			w, h int
		}{
			{"compact-44x20", 44, 20},
			{"compact-30x10", 30, 10},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got := goldenFrame(t, tc.name, tierWindow(), tc.w, tc.h, render.Profile{})

				m := newTestModel(render.Profile{})
				m.width, m.height = tc.w, tc.h
				m.setWindow(tierWindow())
				if m.rowsTier != tierCompact {
					t.Fatalf("a %d-cell pane built the %v tier, want the compact one", tc.w, m.rowsTier)
				}
				// Compact means hash and subject only — by construction, not by
				// a cut of the full row.
				for i, row := range m.rows.rows {
					if strings.Contains(row.text, "ago)") || strings.Contains(row.text, "- Ada") || strings.Contains(row.text, "- Bo") {
						t.Fatalf("compact row %d carries a full-tier field: %q", i, row.text)
					}
					c := tierWindow().Commits[i]
					if !strings.Contains(row.text, c.ShortHash) || !strings.Contains(row.text, c.Subject) {
						t.Fatalf("compact row %d lost its hash or subject: %q", i, row.text)
					}
				}
				if strings.Contains(got, "ago)") || strings.Contains(got, "- Ada") || strings.Contains(got, "- Bo") {
					t.Fatalf("the fixture renders a full-tier field:\n%s", got)
				}
				if !strings.Contains(got, "aaa1111") || !strings.Contains(got, "bbb2222") {
					t.Fatalf("the fixture lost its commit text:\n%s", got)
				}
			})
		}
	})
}

// assertFrameFits is the frame's grid contract, shared by the log fixtures and
// the help overlay's: the frame is exactly its pane's height and no row measures
// more than its pane's width — the two ways a frame can overflow the screen the
// renderer draws it into.
func assertFrameFits(t *testing.T, frame string, width, height int) {
	t.Helper()
	rows := strings.Split(strings.TrimSuffix(frame, "\n"), "\n")
	if len(rows) != height {
		t.Fatalf("the frame is %d rows, want the pane's %d:\n%s", len(rows), height, frame)
	}
	for i, row := range rows {
		if w := ansi.StringWidth(row); w > width {
			t.Fatalf("row %d measures %d cells against a %d-cell pane, so it wraps: %q", i, w, width, row)
		}
	}
}

// TestFooterFits is the frame-level totality assertion across the frozen log
// fixtures: every frame is exactly its pane's height, every row measures at most
// its pane's width, and the last row is the footer. Below-floor guard frames are
// excluded — they are 02-03's diagnostic, not the log's grid.
func TestFooterFits(t *testing.T) {
	for _, fx := range []struct {
		name string
		win  log.Window
		w, h int
	}{
		{"live-log-80x24", goldenWindow(), 80, 24},
		{"live-log-24x4", goldenWindow(), 24, 4},
		{"full-45x24", tierWindow(), 45, 24},
		{"compact-44x20", tierWindow(), 44, 20},
		{"compact-30x10", tierWindow(), 30, 10},
	} {
		t.Run(fx.name, func(t *testing.T) {
			got := renderFrame(fx.win, fx.w, fx.h, render.Profile{})
			rows := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
			if len(rows) != fx.h {
				t.Fatalf("the frame is %d rows, want the pane's %d:\n%s", len(rows), fx.h, got)
			}
			for i, row := range rows {
				if w := ansi.StringWidth(row); w > fx.w {
					t.Fatalf("row %d measures %d cells against a %d-cell pane, so it wraps: %q", i, w, fx.w, row)
				}
			}
			footer := rows[len(rows)-1]
			if !strings.Contains(footer, "? help") {
				t.Fatalf("the last row is not the footer: %q", footer)
			}
			if !strings.Contains(footer, "/") {
				t.Fatalf("the footer lost its counter zone: %q", footer)
			}
		})
	}
}

// TestGoldenColourOverlay asserts the design's colour contract in memory: with
// the profile enabled the frame gains only SGR bytes, and stripping them
// returns the committed monochrome fixture exactly.
func TestGoldenColourOverlay(t *testing.T) {
	mono := goldenFrame(t, "live-log-80x24", goldenWindow(), 80, 24, render.Profile{})
	coloured := renderFrame(goldenWindow(), 80, 24, render.Profile{Enabled: true})
	if !strings.ContainsRune(coloured, '\x1b') {
		t.Fatal("the colour-enabled frame carries no SGR byte")
	}
	if got := stripSGR(coloured); got != mono {
		t.Fatalf("colour changed the logical content:\n%s\n---\n%s", got, mono)
	}
}

// TestGuardView pins the below-floor guard: only the guard copy renders, the
// dim current-size row appears exactly when the height leaves room for it, and
// the log returns on a resize with no key pressed.
func TestGuardView(t *testing.T) {
	// The populated window is passed on purpose: below the floor the guard
	// ignores the window entirely.
	cases := []struct {
		name string
		w, h int
		want string
	}{
		{"20x3", 20, 3, guardCopy + "\n" + "current 20x3"},
		{"10x2", 10, 2, guardCopy + "\n" + "current 10x2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := goldenFrame(t, "guard-"+tc.name, goldenWindow(), tc.w, tc.h, render.Profile{})
			if got != tc.want {
				t.Fatalf("guard frame at %dx%d = %q, want %q", tc.w, tc.h, got, tc.want)
			}
			if strings.Contains(got, "aaa1111") || strings.Contains(got, "? help") {
				t.Fatalf("the guard frame drew content below the floor:\n%s", got)
			}
		})
	}

	t.Run("0x0 is one row", func(t *testing.T) {
		// W=0/H=0 is the size the model's first View() sees: a correct frame
		// with no second row, because H < 2 leaves no room for it.
		if got := renderFrame(goldenWindow(), 0, 0, render.Profile{}); got != guardCopy {
			t.Fatalf("0x0 frame = %q, want %q", got, guardCopy)
		}
	})

	t.Run("log returns after resize", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 20, 3
		m.setWindow(goldenWindow())
		if got := m.render(); got != guardCopy+"\ncurrent 20x3" {
			t.Fatalf("expected the guard before the resize, got:\n%s", got)
		}
		// No key press: the resize message alone must restore the log.
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		got := m.render()
		if !strings.Contains(got, "aaa1111") {
			t.Fatalf("the log did not return on resize:\n%s", got)
		}
	})

	t.Run("guard ignores followErr", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 0, 0
		m.followErr = errors.New("boom")
		if got := m.render(); got != guardCopy {
			t.Fatalf("the guard must win over the banner, got %q", got)
		}
	})
}
