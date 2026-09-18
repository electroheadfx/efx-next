package render

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/electroheadfx/efx-next/internal/gsd"
)

// The three phase glyphs, as agreed in the context session's mockup. They are
// characters, never escape sequences: the status they carry is present in the
// output whatever `--color` says (T-03-24), and Style only decorates them.
//
// They are exported because the dashboard's recap renders the same glyph set
// (D-10's one grammar): a second spelling of these characters would let the
// screen and the text mirror drift apart.
const (
	GlyphComplete = "✓"
	GlyphCurrent  = "▸"
	GlyphPending  = "○"
)

// The literal section headings, in the order the report emits them. Exported
// for the same reason as the glyphs: the recap's root level IS this sectioned
// report, made interactive (D-10).
const (
	RecapHeadingPosition = "Position"
	RecapHeadingPhases   = "Phases"
	// RecapHeadingWarming names the third section. The word is the user's own
	// and is deliberate: it is not a misspelling of "Warning", and the section
	// it titles carries the project's standing observations rather than an
	// alarm. It is the same constant on both surfaces (D-10).
	RecapHeadingWarming = "Warming"
)

// RecapIndent is the one indentation level of every body line, from the mockup.
const RecapIndent = "  "

// RecapBullet opens every Warming entry: the blocker lines and the three
// roll-ups alike. It replaces the dash the section used to carry — a list
// marker rather than punctuation — and it is a plain rune, so an entry is the
// same string on a colour terminal and in a pipe. Exported beside the headings
// because the two surfaces spell one grammar (D-10).
const RecapBullet = "•"

// WriteRecapText writes the sectioned text mirror of a parsed model: a header
// naming the tool (and the milestone, when the model carries one), then the
// Position, Phases and Warming sections in that order, each a bare heading
// line with its body lines indented beneath it.
//
// The mirror renders what the model derived and derives nothing itself (D-01,
// D-09): the current phase, the stopped-at phase, every glyph and every count
// arrive on the model, and this file recomputes none of them. The output is
// byte-oriented pipe output — no terminal-width query, no wrapping, no
// truncation, no horizontal offset — because narrow-pane presentation is the
// dashboard's viewport concern, not the CLI mirror's.
//
// Styling is applied only when p.Enabled and only through Style, so colour is a
// pure overlay on the logical content: `recap`, `recap --color=never` and
// `recap --color=always` carry identical bytes once the SGR is stripped (D-08).
// The glyphs are chosen before styling and never by it.
func WriteRecapText(w io.Writer, m gsd.Model, p Profile) error {
	// One width for the whole Phases section, so the counts form a column.
	countColumn := RecapCountColumn(m)

	lines := make([]string, 0, len(m.Phases)+len(m.State.Blockers)+13)
	lines = append(lines, Style(recapHeader(m), SGRBoldYellow, p.Enabled))
	lines = append(lines, "")
	lines = append(lines, Style(RecapHeadingPosition, SGRBoldYellow, p.Enabled))
	lines = append(lines, RecapPositionLines(m)...)
	lines = append(lines, "")
	lines = append(lines, Style(RecapHeadingPhases, SGRBoldYellow, p.Enabled))
	for i := range m.Phases {
		lines = append(lines, RecapPhaseLine(m, &m.Phases[i], countColumn, p))
	}
	lines = append(lines, "")
	lines = append(lines, Style(RecapHeadingWarming, SGRBoldYellow, p.Enabled))
	lines = append(lines, RecapWarmingLines(m)...)

	return writeRecapLines(w, lines)
}

// RecapPositionLines is the Position section's body: the derived position line,
// STATE.md's own status line and the plan-coverage line, each indented one
// level. It is exported because the dashboard's recap root renders the same
// Position body the mirror writes (D-10); a caller that also shows the derived
// progress figures appends them itself, so no figure here is ever substituted.
func RecapPositionLines(m gsd.Model) []string {
	return []string{
		RecapIndent + RecapPositionLine(m),
		RecapIndent + RecapStatusLine(m),
		RecapIndent + RecapCoverageLine(m),
	}
}

// RecapWarmingLines is the Warming section's body: one entry per blocker in
// model order, then the verification entry, the blocked-UAT entry and the
// parse-problems entry — the last one always rendered, `none` included, so the
// section can never be mistaken for an absent one (D-11). Exported for the same
// reason as the Position lines: one body, two surfaces.
//
// The three KPI-03 figures render in their fixed order — verification failures,
// human checkpoints, blocked UAT — and a zero figure is printed rather than
// omitted, so the section's shape is the same on every refresh.
//
// Each entry leads with the bullet marker in place of the old dash, and
// consecutive entries are separated by exactly one blank line: the section is a
// list of independent observations, and a wall of adjacent lines reads as one
// paragraph. The blank line is inserted between entries and never after the
// last one, so the last entry ends where the section does rather than leaving a
// row the reader cannot attribute.
func RecapWarmingLines(m gsd.Model) []string {
	entries := make([]string, 0, len(m.State.Blockers)+3)
	for _, blocker := range m.State.Blockers {
		entries = append(entries, RecapIndent+RecapBullet+" blocker: "+blocker)
	}
	entries = append(entries, RecapIndent+RecapBullet+" verification: "+RecapVerificationFigure(m.Totals.Flags))
	entries = append(entries, RecapIndent+RecapBullet+" blocked UAT: "+RecapBlockedUATFigure(m.Totals.Flags))
	entries = append(entries, RecapIndent+RecapBullet+" parse problems: "+recapProblemsLine(m))

	lines := make([]string, 0, len(entries)*2)
	for i, entry := range entries {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, entry)
	}
	return lines
}

// RecapCountColumn is the rune column the Phases section's counts line up at:
// the widest phase name plus the mockup's two-rune pad. It is a rune count
// rather than a terminal width measurement: the names are sanitized plain text,
// no SGR ever passes through them (they are styled as whole lines only), so
// there is nothing here for an ANSI-aware measurement to do. Exported beside
// RecapPhaseLine so a shared caller measures the column with the same rule
// instead of inventing its own.
func RecapCountColumn(m gsd.Model) int {
	nameWidth := 0
	for _, ph := range m.Phases {
		if n := utf8.RuneCountInString(ph.Name); n > nameWidth {
			nameWidth = n
		}
	}
	return nameWidth + 2
}

// writeRecapLines writes the assembled report, one newline per line — the last
// line included — and returns the first write error unshortened.
func writeRecapLines(w io.Writer, lines []string) error {
	for _, line := range lines {
		if _, err := io.WriteString(w, line+"\n"); err != nil {
			return err
		}
	}
	return nil
}

// recapHeader is the tool name, plus the milestone when the model carries one.
// The separator is a middle dot on the same line, so a flat tree (no milestone)
// renders the bare name rather than a dangling separator.
func recapHeader(m gsd.Model) string {
	header := "efx-next"
	if m.Project.Milestone != "" {
		header += " · milestone " + m.Project.Milestone
	}
	return header
}

// RecapPositionLine is the Position section's phase line. The three forms are
// exhaustive: a current phase, an inventory that is complete, and an inventory
// that is empty. "Phase" is the literal word from the mockup and the token is
// the model's own spelling — this line is derived data, not a re-parse of a
// phase name.
func RecapPositionLine(m gsd.Model) string {
	if len(m.Phases) == 0 {
		return "no phases"
	}
	if m.Project.Current == nil {
		return "all phases complete"
	}
	return "Phase " + m.Project.Current.Num + " — " + m.Project.Current.Name
}

// RecapCoverageLine is the Position section's plan-coverage line: D-11's card
// become a line — the derived percentage leading, the summaries-over-plans
// fraction it came from behind it in parentheses, so a reader scanning the left
// edge meets the figure first. Both numbers arrive on the model's Coverage,
// settled once by RecomputeTotals; this function divides nothing (D-12), and a
// project with no plans publishes the zero-plan figure of 100% over `(0/0
// plans)` rather than vanishing.
//
// It is the label plus the figure and nothing else, so the line and the phase
// band's Coverage card — which reads the figure alone — are one spelling of the
// same reading (the card cannot drift from the line it mirrors).
func RecapCoverageLine(m gsd.Model) string {
	return "coverage " + RecapCoverageFigure(m.Totals.Coverage)
}

// RecapCoverageFigure is the coverage reading as one figure: the derived
// percentage, the summaries-over-plans fraction it came from in parentheses,
// and no label — the caller supplies the label, so the Position line and the
// phase band's Coverage card compose the same bytes from the same numbers. A
// coverage with no plans publishes the zero-plan figure rather than vanishing
// (the model's Coverage is settled by RecomputeTotals, and this divides
// nothing, D-12).
func RecapCoverageFigure(c gsd.Coverage) string {
	return fmt.Sprintf("%d%% (%d/%d plans)", c.Percent, c.Summaries, c.Plans)
}

// RecapVerificationFigure is the verification roll-up as one figure: the gaps
// and the human checkpoints, both printed at zero when they are zero, so a
// figure that vanishes at zero can never be mistaken for a computation that
// failed (KPI-03). The separator is the comma the section has always carried, so
// the Warming line the mirror writes and the phase band's Verification card are
// byte-identical under the label.
func RecapVerificationFigure(f gsd.Flags) string {
	return fmt.Sprintf("%d gaps, %d human checkpoints", f.VerificationFailures, f.HumanCheckpoints)
}

// RecapBlockedUATFigure is the blocked-UAT roll-up as one figure: the count
// alone, printed at zero when it is zero, exactly as RecapVerificationFigure's
// two figures are (KPI-03). The bare count is what lets the card's label carry
// the noun.
func RecapBlockedUATFigure(f gsd.Flags) string {
	return fmt.Sprintf("%d", f.BlockedUAT)
}

// RecapStatusLine is the Position section's status line: STATE.md's own status
// (never the derived position, which is the line above), with `unknown` in
// place of an absent value so the line can never read as a dangling label, and
// the derived stopped-at clause appended only when a complete phase exists.
func RecapStatusLine(m gsd.Model) string {
	status := m.State.Status
	if status == "" {
		status = "unknown"
	}
	line := "status: " + status
	if m.Project.LastComplete != nil {
		line += " · stopped at: Phase " + m.Project.LastComplete.Num + " complete"
	}
	return line
}

// RecapPhaseLine is one Phases-section row: the glyph, the phase's token as the
// model spells it, its name padded so the counts form a column, and its plan
// count. The phase pointer is an element of m.Phases, which is what lets the
// current-phase test be a pointer comparison against the model's own derived
// pointer rather than a re-run of the derivation. Exported so the dashboard's
// phase rows are the mirror's rows (D-10), measured at RecapCountColumn.
func RecapPhaseLine(m gsd.Model, ph *gsd.Phase, countColumn int, p Profile) string {
	var b strings.Builder
	b.WriteString(RecapIndent)
	b.WriteString(recapGlyph(m, ph, p.Enabled))
	b.WriteString(" ")
	b.WriteString(ph.Num)
	b.WriteString(" ")
	b.WriteString(ph.Name)
	pad := countColumn - utf8.RuneCountInString(ph.Name)
	if pad < 2 {
		// A name wider than the measured column cannot happen while the width is
		// the maximum over the same slice; the floor keeps the two tokens from
		// ever being glued together should a caller pass its own width.
		pad = 2
	}
	b.WriteString(strings.Repeat(" ", pad))
	b.WriteString(recapCount(ph))
	return b.String()
}

// recapGlyph picks the phase's status character. Completion outranks currency
// (a complete current phase is not a state the derivation can produce, but the
// precedence is stated here rather than left implicit), and the pending glyph
// is everything else. The character never depends on p.Enabled.
func recapGlyph(m gsd.Model, ph *gsd.Phase, enabled bool) string {
	switch {
	case ph.Complete:
		return Style(GlyphComplete, SGRBoldGreen, enabled)
	case ph == m.Project.Current:
		return Style(GlyphCurrent, SGRBoldYellow, enabled)
	default:
		return Style(GlyphPending, SGRDimWhite, enabled)
	}
}

// recapCount is the phase's plan count: a fraction of summaries over plans when
// the phase has plans, and the bare zero form when it has none — the two forms
// the mockup fixes, so a planless phase never reads as "0/0 plans".
func recapCount(ph *gsd.Phase) string {
	if ph.PlanCount == 0 {
		return "0 plans"
	}
	return fmt.Sprintf("%d/%d plans", ph.SummaryCount, ph.PlanCount)
}

// recapProblemsLine is the figure the Warming section's parse-problems bullet
// leads with: `none` when the model reports nothing, otherwise the total with
// the severity ladder's counts in parentheses, worst first. The counts come off
// Totals, so a consumer reading the text and a consumer reading the envelope
// read one reduction.
func recapProblemsLine(m gsd.Model) string {
	if len(m.Problems) == 0 {
		return "none"
	}
	return fmt.Sprintf("%d (%d high, %d medium, %d low)",
		m.Totals.Problems, m.Totals.ProblemsHigh, m.Totals.ProblemsMedium, m.Totals.ProblemsLow)
}
