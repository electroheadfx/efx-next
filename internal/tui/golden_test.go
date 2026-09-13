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
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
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

	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got+"\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
		return got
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
	return got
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
