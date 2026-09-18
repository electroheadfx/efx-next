package render

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/electroheadfx/efx-next/internal/log"
)

// fixedNow keeps every relative-date assertion independent of the wall clock.
var fixedNow = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

// at formats an offset from fixedNow as the ISO 8601 strict value git emits.
func at(offset time.Duration) string { return fixedNow.Add(offset).Format(time.RFC3339) }

func sampleWindow() log.Window {
	head := "0123456789abcdef0123456789abcdef01234567"
	return log.Window{
		Head: &head,
		Commits: []log.Commit{
			{
				Hash:          head,
				ShortHash:     "0123456",
				Parents:       []string{"1111111111111111111111111111111111111111"},
				Refs:          []string{"HEAD -> main", "tag: v1.0.0"},
				Subject:       "Add the widget",
				AuthorName:    "Ada Lovelace",
				AuthorEmail:   "ada@example.com",
				AuthorDate:    at(-2 * 24 * time.Hour),
				CommitterDate: at(-2 * 24 * time.Hour),
				GraphPrefix:   "* ",
				Raccord:       []string{`|\`},
			},
			{
				Hash:          "1111111111111111111111111111111111111111",
				ShortHash:     "1111111",
				Parents:       []string{},
				Refs:          []string{},
				Subject:       "Initial import",
				AuthorName:    "Ada Lovelace",
				AuthorEmail:   "ada@example.com",
				AuthorDate:    at(-30 * 24 * time.Hour),
				CommitterDate: at(-30 * 24 * time.Hour),
				GraphPrefix:   "* ",
				Raccord:       []string{},
			},
		},
	}
}

var sgrPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripSGR(s string) string { return sgrPattern.ReplaceAllString(s, "") }

func TestText(t *testing.T) {
	win := sampleWindow()
	plain := Profile{}

	t.Run("rows follow the lg1 shape", func(t *testing.T) {
		got := textRow(win.Commits[0], plain, fixedNow)
		want := "* 0123456 - (2 days ago) Add the widget - Ada Lovelace (HEAD -> main, tag: v1.0.0)"
		if got != want {
			t.Fatalf("textRow = %q, want %q", got, want)
		}

		// An undecorated commit carries no decoration suffix at all.
		got = textRow(win.Commits[1], plain, fixedNow)
		want = "* 1111111 - (1 month ago) Initial import - Ada Lovelace"
		if got != want {
			t.Fatalf("textRow = %q, want %q", got, want)
		}
	})

	t.Run("WriteText writes one line per commit plus its raccords", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteText(&buf, win, plain); err != nil {
			t.Fatalf("WriteText: %v", err)
		}
		out := buf.String()
		lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
		if len(lines) != 3 {
			t.Fatalf("WriteText wrote %d lines, want 3 (two commits and one raccord):\n%s", len(lines), out)
		}
		if !strings.HasPrefix(lines[0], "* 0123456 - (") {
			t.Fatalf("first row does not start with the graph prefix and short hash: %q", lines[0])
		}
		if !strings.Contains(lines[0], "Add the widget - Ada Lovelace (HEAD -> main, tag: v1.0.0)") {
			t.Fatalf("first row lost a field: %q", lines[0])
		}
		if lines[1] != `|\` {
			t.Fatalf("raccord line = %q, want the continuation row verbatim", lines[1])
		}
		if strings.Contains(out, "\x1b") {
			t.Fatalf("colour is disabled but an ESC byte was written: %q", out)
		}
	})

	t.Run("an empty window writes nothing", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteText(&buf, log.Window{Commits: []log.Commit{}}, plain); err != nil {
			t.Fatalf("WriteText: %v", err)
		}
		if buf.Len() != 0 {
			t.Fatalf("WriteText wrote %q for a zero-commit window, want nothing", buf.String())
		}
	})

	t.Run("colour toggles styling only, never content", func(t *testing.T) {
		on := Profile{Enabled: true}
		colored := textRow(win.Commits[0], on, fixedNow)
		if !strings.Contains(colored, "\x1b[") {
			t.Fatalf("colour is enabled but no SGR sequence was emitted: %q", colored)
		}
		if !strings.Contains(colored, "\x1b[0m") {
			t.Fatalf("colour is enabled but no reset was emitted: %q", colored)
		}
		if got, want := stripSGR(colored), textRow(win.Commits[0], plain, fixedNow); got != want {
			t.Fatalf("stripping SGR changed the logical content:\n got %q\nwant %q", got, want)
		}
	})

	t.Run("hostile fields render inert", func(t *testing.T) {
		token := "0123456789abcdef"
		hostile := "evil \x1b[31mred\x1b[0m \x07bell nel 31m\tend"
		fields := []string{
			"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			"aaaaaaa",
			"",
			"",
			hostile,
			hostile,
			"evil@example.com",
			at(-time.Hour),
			at(-time.Hour),
		}
		parsed := log.ParseWindow([]string{"* " + token + strings.Join(fields, "\x1f")}, token)
		if len(parsed.Commits) != 1 {
			t.Fatalf("ParseWindow produced %d commits, want 1", len(parsed.Commits))
		}
		row := textRow(parsed.Commits[0], plain, fixedNow)
		for _, r := range row {
			if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
				t.Fatalf("control rune %#U survived into the rendered row: %q", r, row)
			}
		}
		if !strings.Contains(row, "evil [31mred[0m bell nel 31m end") {
			t.Fatalf("sanitized fields did not render as inert text: %q", row)
		}
	})
}

func TestRelativeAuthorDate(t *testing.T) {
	cases := []struct {
		name string
		iso  string
		want string
	}{
		{"zero seconds", at(0), "0 seconds ago"},
		{"one second", at(-time.Second), "1 second ago"},
		{"seconds", at(-5 * time.Second), "5 seconds ago"},
		{"one minute", at(-time.Minute), "1 minute ago"},
		{"minutes", at(-3 * time.Minute), "3 minutes ago"},
		{"one hour", at(-time.Hour), "1 hour ago"},
		{"hours", at(-5 * time.Hour), "5 hours ago"},
		{"one day", at(-24 * time.Hour), "1 day ago"},
		{"days", at(-3 * 24 * time.Hour), "3 days ago"},
		{"one week", at(-7 * 24 * time.Hour), "1 week ago"},
		{"weeks", at(-20 * 24 * time.Hour), "2 weeks ago"},
		{"one month", at(-30 * 24 * time.Hour), "1 month ago"},
		{"months", at(-100 * 24 * time.Hour), "3 months ago"},
		{"one year", at(-365 * 24 * time.Hour), "1 year ago"},
		{"years", at(-800 * 24 * time.Hour), "2 years ago"},
		{"unparseable date", "not a date", ""},
		{"empty date", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := relativeAuthorDate(tc.iso, fixedNow); got != tc.want {
				t.Fatalf("relativeAuthorDate(%q, fixedNow) = %q, want %q", tc.iso, got, tc.want)
			}
		})
	}
}

// TestAgeLabel pins LOG-09's TUI presentation rule: the exported ladder below
// the 30-day boundary, the absolute date at and beyond it, and "?" for a date
// that cannot be read — never an empty pair of parentheses.
func TestAgeLabel(t *testing.T) {
	cases := []struct {
		name string
		iso  string
		want string
	}{
		{"minutes stay relative", at(-5 * time.Minute), "5 minutes ago"},
		{"29 days stay relative", at(-29 * 24 * time.Hour), "4 weeks ago"},
		{"30 days flip to absolute", at(-30 * 24 * time.Hour), "2026-05-02"},
		{"31 days are absolute", at(-31 * 24 * time.Hour), "2026-05-01"},
		{"a year is absolute", at(-365 * 24 * time.Hour), "2025-06-01"},
		{"empty is unknown", "", "?"},
		{"malformed is unknown", "not a date", "?"},
		{"a future date stays relative", at(2 * time.Hour), "0 seconds ago"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := AgeLabel(tc.iso, fixedNow); got != tc.want {
				t.Fatalf("AgeLabel(%q, fixedNow) = %q, want %q", tc.iso, got, tc.want)
			}
		})
	}

	t.Run("RelativeLabel keeps the ladder beyond the threshold", func(t *testing.T) {
		// The 30-day rule is the TUI's alone: the published one-shot text must
		// stay byte-identical to Phase 1's, so the ladder keeps its month form.
		if got, want := RelativeLabel(at(-31*24*time.Hour), fixedNow), "1 month ago"; got != want {
			t.Fatalf("RelativeLabel at 31 days = %q, want the ladder's %q", got, want)
		}
	})
}

func TestProfileFrom(t *testing.T) {
	notTTY, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}
	defer notTTY.Close()

	t.Run("never and always ignore the terminal", func(t *testing.T) {
		if p := ProfileFrom("never", notTTY); p.Enabled || p.Terminal {
			t.Fatalf("never on a non-terminal = %+v, want colour off", p)
		}
		if p := ProfileFrom("always", notTTY); !p.Enabled || p.Terminal {
			t.Fatalf("always on a non-terminal = %+v, want colour on", p)
		}
	})

	t.Run("auto follows the probe", func(t *testing.T) {
		// The null device is a character device but not a terminal: the case
		// the stdlib mode check misreports and the reason the terminal probe
		// is x/term's (decision lock).
		if p := ProfileFrom("auto", notTTY); p.Enabled || p.Terminal {
			t.Fatalf("auto on a non-terminal = %+v, want colour off", p)
		}
	})

	t.Run("Terminal is the probe result under every mode", func(t *testing.T) {
		base := ProfileFrom("never", notTTY).Terminal
		for _, mode := range []string{"never", "always", "auto"} {
			if got := ProfileFrom(mode, notTTY).Terminal; got != base {
				t.Fatalf("Terminal changed with the colour mode %q: %v != %v", mode, got, base)
			}
		}
	})

	t.Run("the colour matrix", func(t *testing.T) {
		cases := []struct {
			mode, noColor string
			terminal      bool
			want          bool
		}{
			{"never", "", true, false},
			{"never", "", false, false},
			{"never", "1", true, false},
			{"always", "", false, true},
			{"always", "1", false, true},
			{"auto", "", true, true},
			{"auto", "", false, false},
			{"auto", "1", true, false},
			{"auto", "1", false, false},
		}
		for _, tc := range cases {
			if got := colorEnabled(tc.mode, tc.terminal, tc.noColor); got != tc.want {
				t.Fatalf("colorEnabled(mode=%q, terminal=%v, noColor=%q) = %v, want %v",
					tc.mode, tc.terminal, tc.noColor, got, tc.want)
			}
		}
	})
}
