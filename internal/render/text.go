package render

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/electroheadfx/efx-next/internal/log"
)

// SGR sequences reproducing the lg1 look. These constants are the only escape
// bytes this binary writes to a terminal, and they only ever wrap the
// sanitized model fields — the presenter is the single write path and it
// reconstructs the styling in Go instead of forwarding git-produced coloured
// output (T-01-01, Anti-Pattern 6).
//
// They are exported because the phase-2 TUI renders the same fields from the
// same sanitized model and re-implementing the palette would fork the single
// source of truth (UI-SPEC "Palette origin").
const (
	SGRReset      = "\x1b[0m"
	SGRBoldBlue   = "\x1b[1;34m" // %h in lg1
	SGRBoldGreen  = "\x1b[1;32m" // (%ar)
	SGRWhite      = "\x1b[37m"   // %s
	SGRDimWhite   = "\x1b[2;37m" // - %an, and the TUI's dim chrome
	SGRBoldYellow = "\x1b[1;33m" // %d, and the TUI's accent
	// SGRBoldRed is the UI-SPEC's error state: the watcher-death banner row.
	SGRBoldRed = "\x1b[1;31m"
	// SGRBoldMagenta is the block chrome's accent: the hue of a titled block's
	// title and of the frame around the focused one, so the focus ring and the
	// section it belongs to are the same colour on every surface. It is a member
	// of the same exported family and goes through the same Style gate, so
	// colour remains a pure overlay on whatever it wraps.
	SGRBoldMagenta = "\x1b[1;35m"
	// SGRDim is the UI-SPEC's plain dim chrome: the footer, the trailing
	// status row and the raccord rows (SGR 2, no colour).
	SGRDim = "\x1b[2m"
)

// WriteText writes the lg1-shaped text mirror (D-04): one line per commit —
// graph prefix, short hash, relative author date, subject, author,
// decorations — followed by that commit's raccord lines. Commit lines are
// never word-wrapped; horizontal scrolling is the answer. A zero-commit
// window writes nothing.
//
// Styling is applied only when p.Enabled, so colour is a pure overlay on the
// logical content and a pipe receives the same structure as a TTY (D-05).
func WriteText(w io.Writer, win log.Window, p Profile) error {
	now := time.Now()
	for _, c := range win.Commits {
		if _, err := fmt.Fprintln(w, textRow(c, p, now)); err != nil {
			return err
		}
		for _, r := range c.Raccord {
			if _, err := fmt.Fprintln(w, r); err != nil {
				return err
			}
		}
	}
	return nil
}

// textRow renders one commit row, applying SGR only when p.Enabled. Every
// styled value comes from the sanitized model; the graph prefix and the
// raccord lines are git's own lane drawing and are emitted verbatim.
func textRow(c log.Commit, p Profile, now time.Time) string {
	var b strings.Builder
	b.WriteString(c.GraphPrefix)
	b.WriteString(Style(c.ShortHash, SGRBoldBlue, p.Enabled))
	b.WriteString(" - ")
	b.WriteString(Style("("+RelativeLabel(c.AuthorDate, now)+")", SGRBoldGreen, p.Enabled))
	b.WriteString(" ")
	b.WriteString(Style(c.Subject, SGRWhite, p.Enabled))
	b.WriteString(" ")
	b.WriteString(Style("- "+c.AuthorName, SGRDimWhite, p.Enabled))
	if len(c.Refs) > 0 {
		b.WriteString(Style(" ("+strings.Join(c.Refs, ", ")+")", SGRBoldYellow, p.Enabled))
	}
	return b.String()
}

// Style wraps s in the SGR sequence when colour is enabled and returns it
// untouched otherwise, so toggling colour never changes the logical content.
// Exported so the TUI applies the exact same gate with the same palette.
func Style(s, sgr string, enabled bool) string {
	if !enabled {
		return s
	}
	return sgr + s + SGRReset
}

// RelativeLabel is the exported entry point to the single relative-date
// implementation: the LOG-09 ticker, the TUI row builder and the text mirror
// must all render one ladder, never a second formatter.
func RelativeLabel(iso string, now time.Time) string {
	return relativeAuthorDate(iso, now)
}

// absAgeThreshold is LOG-09's fixed boundary: at and beyond 30 days the age is
// rendered as an absolute date instead of the ladder's relative form. It is 30
// days — the ladder's own month unit — and deliberately not a tunable.
const absAgeThreshold = 30 * 24 * time.Hour

// dateLayout is the absolute form's shape: the plain ISO date portion, so a
// commit older than a month answers "when" exactly instead of approximately.
// It fits the UI-SPEC Typography table's 16-cell date budget.
const dateLayout = "2006-01-02"

// AgeLabel is the TUI's LOG-09 presentation rule layered on the exported
// ladder: an unreadable or empty date returns "?" so a row can never show an
// empty pair of parentheses, a date at or beyond absAgeThreshold returns the
// absolute YYYY-MM-DD form, and everything else returns the ladder's own
// output — never a second formatter.
//
// The 30-day rule is the TUI's alone: the one-shot presenter keeps
// RelativeLabel, so `efx-next log`'s published text stays byte-identical to
// Phase 1's (decision lock).
func AgeLabel(iso string, now time.Time) string {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return "?"
	}
	if now.Sub(t) >= absAgeThreshold {
		return t.Format(dateLayout)
	}
	return RelativeLabel(iso, now)
}

// relativeAuthorDate computes the "N units ago" label in Go from the ISO
// authorDate, rather than freezing a git-rendered %ar into the machine
// contract (D-07, decision lock). The ladder is years (365 days), months
// (30 days), weeks (7 days), days, hours, minutes, seconds — asserted against
// our own fixed clock and not byte-compared to git, whose thresholds are not
// a stable interface. An unparseable or empty value yields the empty string,
// and a date in the future clamps to zero.
func relativeAuthorDate(iso string, now time.Time) string {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return ""
	}
	d := now.Sub(t)
	if d < 0 {
		d = 0
	}
	units := [...]struct {
		name string
		size time.Duration
	}{
		{"year", 365 * 24 * time.Hour},
		{"month", 30 * 24 * time.Hour},
		{"week", 7 * 24 * time.Hour},
		{"day", 24 * time.Hour},
		{"hour", time.Hour},
		{"minute", time.Minute},
		{"second", time.Second},
	}
	for _, u := range units {
		if d >= u.size {
			if n := int(d / u.size); n > 1 {
				return fmt.Sprintf("%d %ss ago", n, u.name)
			}
			return "1 " + u.name + " ago"
		}
	}
	return "0 seconds ago"
}
