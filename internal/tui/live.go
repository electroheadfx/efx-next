package tui

// This file is the view's liveness state machine: D-02's follow/freeze
// decision, D-03's cumulative `+N new` counter and the two precedence lists
// the frame is assembled from (the footer's state zone here, the banner row
// below). Everything here is a pure function of the model the update goroutine
// has written: no timer, no goroutine, no clock read, no process — so it is
// testable without a tea.Program.
//
// The discipline the whole file exists to keep is Pitfall 4's: a tick may
// mutate row strings, but frame assembly must never read the clock, or an
// idle program turns into a 60 fps write loop.

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
)

// labelTickInterval is LOG-09's tick period. It is a named constant so the
// interval and the 30-day threshold stay trivially tunable (Claude's
// Discretion) and so the one unconditional wake-up in the program has a single
// place to be reasoned about: 60 s, and it writes no frame unless a visible
// label actually changed.
const labelTickInterval = 60 * time.Second

// labelTickMsg is the label-only ticker's message: the time it was taken, so a
// test can drive the tick with a fixed clock and never wait.
type labelTickMsg time.Time

// labelTick arms exactly one tick. One message per call is bubbletea's Tick
// contract, so the chain is re-armed by the receiver — no timer is created in
// this file and the model's only unconditional wake-up is this one.
func labelTick() tea.Cmd {
	return tea.Tick(labelTickInterval, func(t time.Time) tea.Msg { return labelTickMsg(t) })
}

// refreshLabels recomputes every loaded row's age label from the *already
// loaded* data and reports whether anything a reader can see changed. It forks
// no git, requests no extraction and never gates a refresh: the tick's only job
// is to keep `2 minutes ago` from becoming a lie while the user reads it
// (LOG-09). The model is mutated only on a real change, so an unchanged tick
// leaves render() byte-identical and the renderer writes nothing (Pitfall 4,
// T-02-22).
func (m *model) refreshLabels(now time.Time) bool {
	next := make([]string, len(m.win.Commits))
	changed := len(m.labels) != len(next)
	for i, c := range m.win.Commits {
		next[i] = render.AgeLabel(c.AuthorDate, now)
		if !changed && next[i] != m.labels[i] {
			changed = true
		}
	}
	if !changed {
		return false
	}
	m.labels = next
	m.rebuildRows()
	return true
}

// atTop reports whether the body is looking at the top of the loaded region.
// The freeze state is not a separate flag: it *is* the offset (decision lock,
// D-02), so a counter saying "there is new history above" and an offset saying
// "the user is at the top" can never disagree.
func atTop(offset int) bool { return offset <= 0 }

// observeArrival folds one arriving window into the freeze decision. It must
// run before the model adopts the window: the count is the leading commits the
// arriving window has that the loaded one did not (02-03's `prepended`, reused
// — never a second comparison), and the frozen question is the offset the user
// is looking at right now.
//
// While the view sits at the top the counter is deliberately left at zero: the
// prepends ride the view — the cursor keeps *its* commit through the receipt
// path's identity anchor — so there is nothing to announce (D-02).
func (m *model) observeArrival(next log.Window) {
	if n := prepended(m.win.Commits, next.Commits); n > 0 && !atTop(m.vp.YOffset()) {
		m.newCount += n
	}
}

// clearNew resets the counter. It is called whenever the body reaches the top
// — by `g`, by any movement that lands there, or by a resize — so LOG-08's
// invariant ("a non-zero counter implies a non-zero offset") holds for every
// key sequence rather than only for the jump.
func (m *model) clearNew() { m.newCount = 0 }

// newCountLabel is the counter's string: `+N new` for a positive count and the
// empty string otherwise. There is no singular branch to get wrong — the label
// is plural-neutral by construction (UI-SPEC Copywriting Contract).
func newCountLabel(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf("+%d new", n)
}

// The two freshness literals (D-16), spelled exactly as the decision does:
// `updating…` carries the single ellipsis character rather than three periods,
// and neither is ever rendered beside the other. They are the recap's own
// vocabulary — `stale` is deliberately the dim register and `updating…` the
// bold red one, so a frame that is merely behind and a frame whose writes are
// evidently in flight never read alike.
const (
	updatingLabel = "updating…"
	staleLabel    = "stale"
)

// footerState is the state zone's single precedence list, written down once so
// no later plan invents a fourth ordering. In order:
//
//  1. the recap's freshness pair — D-16, plan 04-04: `updating…` while a write
//     has been observed and no parse has published since, `stale` while the
//     last good model is held after a torn or failed parse. The pair is
//     one-at-a-time with `updating…` first, and in the recap view it is the
//     whole list — the entries below describe the log's filter, search, copy and
//     load states, none of which exists in the recap;
//  2. the copy confirmation — LOG-11, plan 02-06;
//  3. the in-flight `searching...` literal — LOG-10, plan 02-06;
//  4. the `filter:` marker — LOG-10, plan 02-06;
//  5. the `HEAD not loaded - r refreshes` notice — plan 02-05, held in m.state;
//  6. the `+N new` counter — LOG-08, plan 02-05.
//
// The pair's placement is a deliberate departure from RESEARCH A6, which put the
// freshness literals below the copy confirmation and the search prompt. D-16
// leaves the position to discretion and fixes only that `updating…` outranks
// `stale`; the pair describes the whole frame's currentness, so a transient
// `copied` or a view-local search state must not be able to hide that the
// picture is behind. That is the loud register D-16 asked for, and the choice is
// recorded here so the next reader does not have to rediscover the reasoning.
//
// Degradation is not in this list: watcher death and reduced coverage own the
// banner row above the body, never the footer (D-12), and a planning source that
// cannot register is D-14's banner case for the same reason.
//
// The marker is the list's only growable string, so it alone is fitted — by
// filter.go's marker rule, to the room the zone has after the counter and
// `? help` — and the frozen literals above it are rendered whole. The loud
// literals are wrapped in their register after fitting, so no cut ever lands
// inside an escape sequence.
func (m *model) footerState() string {
	if m.view == viewRecap {
		// The recap's own state zone: the freshness pair, one at a time, and
		// nothing else. The pair is gated on the view as well as on the flags so
		// a badge left set by a source the user has just left can never follow
		// them onto the log's footer.
		switch {
		case m.recapUpdating:
			return render.Style(updatingLabel, render.SGRBoldRed, m.profile.Enabled)
		case m.recapStale:
			return render.Style(staleLabel, render.SGRDim, m.profile.Enabled)
		}
		return ""
	}
	switch {
	case m.copyConfirm != "":
		return m.stateStyle(copiedPrefix + m.copyConfirm)
	case m.searching:
		return m.stateStyle(searchingLabel) + " " + m.spin.View()
	case m.filterMarker != "":
		return m.stateStyle(fitMarker(filterPrefix+m.filterMarker, m.stateBudget()))
	case m.state != "":
		return m.state
	}
	return newCountLabel(m.newCount)
}

// stateStyle wraps a state-zone literal in the accent the UI-SPEC reserves for
// the loud states, emitting nothing for an empty string: an empty state zone is
// D-14's quiet default, not a styled blank.
func (m *model) stateStyle(s string) string {
	if s == "" {
		return ""
	}
	return render.Style(s, render.SGRBoldYellow, m.profile.Enabled)
}

// banner is the D-12 degradation state's single precedence list: death
// outranks reduced coverage — a stopped watcher is a bigger lie than a
// narrowed one — and a healthy view has no banner at all. Both literals are
// fixed and width-keyed; no error text can reach this row, which is why the
// error itself is stored and written to stderr after exit (T-02-04, T-02-23).
//
// The red flag tells the frame which styling family to use: death is bold red,
// reduced coverage is dim (UI-SPEC: "dim error styling, not red").
func (m *model) banner() (text string, red bool) {
	if m.degraded {
		if m.width >= lipgloss.Width(bannerLong) {
			return bannerLong, true
		}
		return bannerShort, true
	}
	if m.reducedCoverage {
		if m.width >= lipgloss.Width(coverageLong) {
			return coverageLong, false
		}
		return coverageShort, false
	}
	return "", false
}

// bannerVisible reports whether the banner row owns a row of the frame: the
// body band is then one row shorter (UI-SPEC Layout grid).
func (m *model) bannerVisible() bool { return m.degraded || m.reducedCoverage }
