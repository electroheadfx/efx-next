package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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
	headNotLoaded   = "HEAD not loaded - r refreshes"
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

// body is the body band: the loaded region's rows plus the trailing status
// row, cut and padded to the pane by the viewport. The status row is not a
// reserved band — it is one more content line, so when it appears it shifts
// the last commit row up by one. In help mode the overlay takes the region
// over instead.
func (m *model) body() []string {
	if m.mode == modeHelp {
		return strings.Split(m.helpBody(), "\n")
	}
	return strings.Split(m.vp.View(), "\n")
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

// stateZone is the footer's left zone: the UI-SPEC's copy literals only, and
// empty for D-14's quiet default. The `+N new` counter (LOG-08), the `filter:`
// marker (LOG-10) and the copy confirmation (LOG-11) are each added by their
// plan; `HEAD not loaded - r refreshes` is the one this plan contributes, and
// it is cleared by the next successful movement or arrival.
func (m *model) stateZone() string {
	return m.state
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
