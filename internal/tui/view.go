package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	tea "charm.land/bubbletea/v2"
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
)

// The UI-SPEC's hard floor. Below it the frame is the guard view and nothing
// else; at or above it the log renders.
const (
	minWidth  = 24
	minHeight = 4
)

// Copy fixed by the UI-SPEC's Copywriting Contract. No string in this file is
// invented at execution time.
const (
	guardCopy       = "need 24x4"
	emptyHeading    = "no commits yet"
	emptyBody       = "make a commit and it will appear here without relaunching"
	loadingLabel    = "loading..."
	endOfHistory    = "end of history"
	bannerLong      = "! live updates stopped - r to retry"
	bannerShort     = "! stopped - r to retry"
	helpGrammarLine = "search  /   text = subject | author:<text> | path:<text> | Enter runs, Esc clears"
)

// The UI-SPEC's overlay layout rule: two columns at W >= 60, one below. The
// gap is plain spaces — the overlay paints no background and styles nothing of
// its own.
const (
	helpTwoColumnWidth = 60
	helpColumnGap      = "  "
)

// View returns the frame. AltScreen is a View field in bubbletea v2, not a
// program option, so no code path can render a frame outside the alternate
// screen. MouseMode is deliberately left at its zero value (MouseModeNone):
// mouse reporting would break herdr's drag-select-to-copy.
func (m *model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

// render assembles the frame: guard first, then the optional banner row, the
// body, the trailing status row and the footer. It reads no clock — every
// relative label was stamped into a row string when the window arrived — so
// two consecutive calls on an unmodified model return identical bytes and the
// renderer's frame-skip holds (Pitfall 4, T-02-05).
func (m *model) render() string {
	// The guard is branch one, so W=0/H=0 — the size the model's first View()
	// sees before the resize message arrives — is a correct frame, not a
	// panic (Pitfall 7).
	if m.width < minWidth || m.height < minHeight {
		return m.guardFrame()
	}

	bands := make([]string, 0, 4)
	if m.followErr != nil {
		bands = append(bands, m.bannerRow())
	}
	bands = append(bands, m.body()...)
	bands = append(bands, m.footer())
	return strings.Join(bands, "\n")
}

// guardFrame is the below-floor view: the requirement, then the current size
// when the pane has room for a second row. The size uses ASCII `x` because
// U+00D7 is width-ambiguous in a narrow pane. Nothing else is drawn and the
// program keeps watching: the log returns on the next resize with no key
// press, because this is a View branch and no quit message is produced.
func (m *model) guardFrame() string {
	rows := []string{guardCopy}
	if m.height >= 2 {
		rows = append(rows, render.Style(
			fmt.Sprintf("current %dx%d", m.width, m.height), render.SGRDim, m.profile.Enabled))
	}
	return strings.Join(rows, "\n")
}

// bannerRow is the D-12 degraded state: one row, a fixed literal, two
// width-keyed forms. The underlying error is never rendered — it reaches the
// user through stderr only (T-02-04).
func (m *model) bannerRow() string {
	copy := bannerShort
	if m.width >= lipgloss.Width(bannerLong) {
		copy = bannerLong
	}
	return render.Style(copy, render.SGRBoldRed, m.profile.Enabled)
}

// body is the commit rows plus the trailing status row. The status row is not
// a reserved band: when it appears it shifts the last commit row up by one.
// In help mode the overlay takes the region over instead.
func (m *model) body() []string {
	if m.mode == modeHelp {
		return strings.Split(m.helpBody(), "\n")
	}
	if len(m.rows) == 0 {
		if m.loading {
			return []string{loadingLabel}
		}
		// An empty window is a state, not an error: an unborn HEAD lands here
		// and the dim body line says what to do about it.
		return []string{emptyHeading, render.Style(emptyBody, render.SGRDim, m.profile.Enabled)}
	}
	out := make([]string, 0, len(m.rows)+1)
	out = append(out, m.rows...)
	switch {
	case m.loading:
		out = append(out, loadingLabel)
	case m.rootReached:
		out = append(out, render.Style(endOfHistory, render.SGRDim, m.profile.Enabled))
	}
	return out
}

// footer is exactly one row, always last: the state zone then the hints. The
// state zone is empty in this plan — D-14's quiet-by-default means state
// appears only when abnormal, and the counter, filter marker and copy
// confirmation arrive with the plans that own them.
func (m *model) footer() string {
	state := m.stateZone()
	hints := m.hintZone(m.width - lipgloss.Width(state))
	if state == "" {
		return hints
	}
	if hints == "" {
		return state
	}
	return state + "  " + hints
}

// stateZone is the footer's left zone. It is empty until a state exists: the
// `+N new` counter (LOG-08), the `filter:` marker (LOG-10), the copy
// confirmation (LOG-11) and the in-flight labels are each added by their plan.
func (m *model) stateZone() string {
	return ""
}

// hintZone picks the widest hint group that fits the room the state zone left.
// Truncation is the ladder's job, not the help component's, so the measurement
// runs at an unbounded width and the fitted set is rendered whole — this is
// what keeps `? help` from being the group that silently disappears.
func (m *model) hintZone(width int) string {
	h := m.help
	h.SetWidth(1 << 20)
	for _, set := range m.keys.hintLadder() {
		out := h.ShortHelpView(set)
		if lipgloss.Width(out) <= width {
			return out
		}
	}
	return ""
}

// commitRow renders one commit from the sanitized model, in the lg1 shape the
// text mirror uses. The graph prefix is the only verbatim git text and it
// passed the graph-alphabet assertion at the parse boundary; every other field
// is styled by reconstruction, never forwarded (T-02-01).
func commitRow(c log.Commit, p render.Profile, now time.Time) string {
	var b strings.Builder
	b.WriteString(c.GraphPrefix)
	b.WriteString(render.Style(c.ShortHash, render.SGRBoldBlue, p.Enabled))
	b.WriteString(" - ")
	b.WriteString(render.Style(dateLabel(c.AuthorDate, now), render.SGRBoldGreen, p.Enabled))
	b.WriteString(" ")
	b.WriteString(c.Subject) // terminal default foreground: the dominant tier
	b.WriteString(" ")
	b.WriteString(render.Style("- "+c.AuthorName, render.SGRDimWhite, p.Enabled))
	if len(c.Refs) > 0 {
		b.WriteString(render.Style(" ("+strings.Join(c.Refs, ", ")+")", render.SGRBoldYellow, p.Enabled))
	}
	return b.String()
}

// dateLabel brackets the relative author date. An empty or unparseable date
// renders `(?)` — never `()`.
func dateLabel(iso string, now time.Time) string {
	label := render.RelativeLabel(iso, now)
	if label == "" {
		label = "?"
	}
	return "(" + label + ")"
}

// raccordRow renders a graph-continuation row dim and verbatim: it is part of
// the 2D drawing, and it is never selectable (D-01).
func raccordRow(r string, p render.Profile) string {
	return render.Style(r, render.SGRDim, p.Enabled)
}

// helpBody is the `?` overlay's content: the binding groups plus the search
// grammar line, in the body region (no floating box — a box would need a
// painted background). The 2-column/1-column split is decided here, on the
// frame's width, because the component's own FullHelpView places the groups it
// is handed side by side and would never stack them: the split is the frame's
// decision, not the component's (UI-SPEC Help mode).
func (m *model) helpBody() string {
	groups := m.keys.FullHelp()
	h := m.help
	h.SetWidth(1 << 20) // the frame, not the component, owns the column split

	if m.width < helpTwoColumnWidth {
		return strings.Join(helpColumn(groups, h), "\n") + "\n" + helpGrammarLine
	}
	// The halves keep the declared order: Move, Page and Pan are the
	// viewport's keys and stay in the left column, Search, View, Copy and
	// Quit are actions and take the right one. At seven groups that is 9
	// lines against 9, so the two columns read as a block.
	mid := len(groups) / 2
	left := strings.Join(helpColumn(groups[:mid], h), "\n")
	right := strings.Join(helpColumn(groups[mid:], h), "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top, left, helpColumnGap, right) +
		"\n" + helpGrammarLine
}

// helpColumn stacks one set of binding groups vertically: each group is
// rendered on its own — one binding per line, the component's per-group
// layout — and the blocks follow in declaration order.
func helpColumn(groups [][]key.Binding, h help.Model) []string {
	parts := make([]string, 0, len(groups))
	for _, g := range groups {
		parts = append(parts, h.FullHelpView([][]key.Binding{g}))
	}
	return parts
}
