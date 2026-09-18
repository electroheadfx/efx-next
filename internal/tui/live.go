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
	"sort"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/render"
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
//
// It is also the only thing in the program that moves a measured value's age.
// The Measured section's rows are stored strings for the reason the log's
// labels are: computed in a handler and read by the renderer, so View stays a
// pure function and two renders of an unchanged model are byte-identical. The
// two sets are refreshed together and reported as one answer, because both are
// answers to the same question — has any displayed age moved? — and a caller
// that had to ask twice would be a caller that could forget the second.
func (m *model) refreshLabels(now time.Time) bool {
	next := make([]string, len(m.win.Commits))
	labelsChanged := len(m.labels) != len(next)
	for i, c := range m.win.Commits {
		next[i] = render.AgeLabel(c.AuthorDate, now)
		if !labelsChanged && next[i] != m.labels[i] {
			labelsChanged = true
		}
	}
	measuredChanged := m.refreshMeasuredAges(now)
	if !labelsChanged && !measuredChanged {
		return false
	}
	if labelsChanged {
		m.labels = next
		m.rebuildRows()
	}
	return true
}

// refreshMeasuredAges recomposes the Measured section's two rows from the
// values the model holds and the instant the caller is working at, and reports
// whether either row actually changed.
//
// It is the single writer of measuredState's row pair, and the two callers are
// the two moments a row can change: a value being accepted (the update path,
// with the model's own clock) and the label tick (with the tick's). Both go
// through here so the "did anything actually change" guard is stated once — a
// tick that moves no age writes nothing and returns false, which is what leaves
// the frame byte-identical rather than merely equal after a rebuild.
//
// An unmeasured figure contributes the empty string, so a row is written the
// moment its value lands and cleared the moment it becomes unmeasurable. The
// comparison is against the stored strings, so the write above and the write
// from the tick cannot disagree about what the section looks like.
//
// A figure that was never measured still earns a row when its last traversal
// failed: the failure is a state of the section, and a reader who expects a
// figure must be told why there is none rather than left to read the band's
// silence as a clean result. The flags are deliberately not set by that case —
// haveGit and haveLoc go on meaning "a figure was measured", which a statement
// is not — so the statement and the figure stay distinguishable at every site
// that asks about either.
//
// The two commands' lines ride the same pass for the same reason they share one
// storage: their age is a function of the instant, and their staleness is a
// comparison of the result's stamp against the HEAD on screen — so a tick past
// the bound and a commit the reader has left both reach the frame through here,
// and neither is a second writer that could disagree with the other.
func (m *model) refreshMeasuredAges(now time.Time) bool {
	gitRow, locRow := "", ""
	if measuredRowDue(m.measured.haveGit, m.measured.err) {
		gitRow = m.measuredGitRow(now)
	}
	if measuredRowDue(m.measured.haveLoc, m.measured.locErr) {
		locRow = m.measuredLocRow(now)
	}
	buildRow, testRow := m.measuredRunRow(runBuild, now), m.measuredRunRow(runTest, now)
	if gitRow == m.measured.gitRow && locRow == m.measured.locRow &&
		buildRow == m.measured.buildRow && testRow == m.measured.testRow {
		return false
	}
	m.measured.gitRow, m.measured.locRow = gitRow, locRow
	m.measured.buildRow, m.measured.testRow = buildRow, testRow
	return true
}

// measuredRowDue reports whether a figure's row must be composed: a figure was
// measured, or the traversal that would have produced one failed. The rule is
// stated once for both figures for the reason the epoch guard and the clause
// helper are: it belongs to the model, not to either traversal, and a condition
// written twice is a second place for "a failure earns a row" to be forgotten —
// which is precisely the silence this plan repairs.
//
// The two facts are arguments rather than the state itself because the pair
// differs per figure: the flags go on meaning "a figure was measured", and the
// failure is the second half of the disjunction rather than a third state.
func measuredRowDue(measured bool, err error) bool { return measured || err != nil }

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
		// The recap's own state zone: the freshness pair, one at a time, then
		// the ascent announcement, and nothing else. The pair is gated on the
		// view as well as on the flags so a badge left set by a source the user
		// has just left can never follow them onto the log's footer. The pair
		// outranks the announcement for the reason it outranks everything else:
		// it describes the whole frame's currentness, and a transient
		// announcement must not be able to hide that the picture is behind.
		switch {
		case m.recapUpdating:
			return render.Style(updatingLabel, render.SGRBoldRed, m.profile.Enabled)
		case m.recapStale:
			return render.Style(staleLabel, render.SGRDim, m.profile.Enabled)
		case m.recap.vanished:
			// D-17's ascent statement, in the loud accent the other transient
			// states carry. It clears on the next key press (updateKey), never
			// on a timer: it reports what the last refresh did, and only the
			// reader can say when that has been read.
			return m.stateStyle(vanishedLabel)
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

// planningDegradedLabel is D-14's banner pair for a source that could not
// register its watch set: the wide form names the directory that is not being
// watched and the key that retries, and the narrow form still names the fact.
// It follows the banner literals' width-keyed convention (bannerLong and
// bannerShort), the boundary being the wide form's own width, and it is a
// fixed literal pair for the follower banner's reason: the registration error
// carries a path and a syscall code that reach stderr after exit, never this
// row (T-02-04, T-02-23).
var planningDegradedLabel = [2]string{
	"! .planning/ not watched - r to retry",
	"! no .planning watch - r",
}

// bothWatchersLabel is the band row for the frame whose follower and planning
// source are both degraded, when the pane is too narrow for a two-clause row.
// Neither fact may be dropped for width (D-12, T-04-18) — a frame showing one
// failure lets the other read as healthy — so the composition floors at one
// literal that names both watchers and the single retry key: `r` is the retry
// in both views, so one clause can honestly carry both remedies. It fits the
// UI-SPEC's 24-cell guard floor.
const bothWatchersLabel = "! watchers degraded - r"

// banner is the degradation band's single precedence list: the follower's
// clause (D-12) and the planning source's clause (D-14), composed so that when
// both watchers are degraded the row shows both facts rather than one
// overwriting the other. A healthy frame has no banner at all, and no error
// text can reach this row whichever clause it comes from.
//
// The red flag tells the frame which styling family to use: death is bold red,
// reduced coverage is dim (UI-SPEC: "dim error styling, not red"). A clause
// composed with the planning source's is red — its registration failed, which
// is an error and not a narrowing — and that is the register the whole row
// takes, because the frame styles the band row whole.
func (m *model) banner() (text string, red bool) {
	pair, followerRed, followerOK := m.followerPair()
	planning, planningOK := m.planningBanner()
	switch {
	case followerOK && planningOK:
		return m.bothBanners(pair)
	case followerOK:
		// The D-12 clause: death outranks reduced coverage — a stopped watcher
		// is a bigger lie than a narrowed one — and a healthy view has none.
		return pickWidth(m.width, pair), followerRed
	case planningOK:
		return planning, true
	}
	return "", false
}

// followerPair is the follower's width-keyed literal pair and its register:
// death is bold red, reduced coverage is dim (UI-SPEC: "dim error styling, not
// red").
func (m *model) followerPair() (pair [2]string, red bool, ok bool) {
	if m.degraded {
		return [2]string{bannerLong, bannerShort}, true, true
	}
	if m.reducedCoverage {
		return [2]string{coverageLong, coverageShort}, false, true
	}
	return [2]string{}, false, false
}

// planningBanner is the D-14 clause: a registration failure is loud, and it is
// loud only where the source exists to fail — the recap view. Outside it there
// is no planning watcher, so a banner naming one would describe something that
// is not running and that no key on the visible view could retry; the flag is
// kept rather than cleared so that re-entry, whose fresh registration publishes
// its own outcome, still tells the truth either way.
func (m *model) planningBanner() (text string, ok bool) {
	if !m.planningBannerVisible() {
		return "", false
	}
	return pickWidth(m.width, planningDegradedLabel), true
}

// planningBannerVisible reports whether the planning clause owns a row of the
// frame: the flag is up and the recap is the view being drawn.
func (m *model) planningBannerVisible() bool {
	return m.view == viewRecap && m.planningDegraded
}

// bothBanners composes one row from the two degraded watchers, widest form
// first: the follower's clause joined by the separator to the planning clause,
// tried at every form the two pairs declare and, when none fits, at the single
// floor literal that names both. The follower's own form is re-decided here and
// not read from the lone clause: a follower long form that fits the pane alone
// (35 cells) may not fit beside any planning clause, so the composition must be
// free to fall back to the follower's short form rather than to the floor.
//
// The candidates are ordered by their measured width rather than by the order
// they are built, so the widest-first policy holds whatever the literals are
// edited to say. The register is the planning clause's red for the reason
// banner() records.
func (m *model) bothBanners(follower [2]string) (string, bool) {
	separator := " · "
	candidates := make([]string, 0, 4)
	for _, form := range follower {
		for _, planning := range planningDegradedLabel {
			candidates = append(candidates, form+separator+planning)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return lipgloss.Width(candidates[i]) > lipgloss.Width(candidates[j])
	})
	for _, candidate := range candidates {
		if lipgloss.Width(candidate) <= m.width {
			return candidate, true
		}
	}
	return bothWatchersLabel, true
}

// pickWidth selects a literal pair's form for a frame width: the wide form when
// it fits the pane whole, the narrow one otherwise.
func pickWidth(width int, pair [2]string) string {
	if width >= lipgloss.Width(pair[0]) {
		return pair[0]
	}
	return pair[1]
}

// bannerVisible reports whether the banner row owns a row of the frame: the
// body band is then one row shorter (UI-SPEC Layout grid). The follower's pair
// decides its half; the planning source's decides its half only while the
// recap is drawn, exactly as planningBanner does.
func (m *model) bannerVisible() bool {
	_, _, followerOK := m.followerPair()
	return followerOK || m.planningBannerVisible()
}
