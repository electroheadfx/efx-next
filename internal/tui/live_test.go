package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/electroheadfx/efx-next/internal/follow"
	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/gsd"
	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/render"
	"github.com/electroheadfx/efx-next/internal/watch"
)

// This file pins the liveness state machine live.go implements: D-02's
// follow-at-top rule, D-03's cumulative `+N new` counter and LOG-08's `g`
// jump. Everything here is terminal-free: the clock is fixed, no follower is
// created and no git process is forked (newTestModelLimit's seams).

// leadWindow prepends n synthetic commits to win, the way a live repository's
// window arrives with fresh commits at its head. The prefix keeps successive
// arrivals' hashes distinct, so an accumulation test cannot accidentally look
// like an unchanged head and count zero.
func leadWindow(win log.Window, prefix string, n int) log.Window {
	commits := make([]log.Commit, 0, n+len(win.Commits))
	for i := 0; i < n; i++ {
		commits = append(commits, log.Commit{
			Hash:        fmt.Sprintf("%s%d", prefix, i),
			ShortHash:   fmt.Sprintf("%s%d", prefix, i),
			Subject:     "a new commit",
			AuthorName:  "Laurent Marques",
			AuthorDate:  at(-time.Duration(n-i) * time.Minute),
			GraphPrefix: "* ",
		})
	}
	commits = append(commits, win.Commits...)
	head := commits[0].Hash
	return log.Window{Head: &head, Commits: commits}
}

// frozenWindow is the freeze fixture's region: twelve commits, enough that the
// cursor can sit at a non-zero offset with history on both sides of the band.
func frozenWindow() log.Window { return seqWindow(12, 0) }

// frozenModel is the fixture every freeze test starts from: a 6-row pane (a
// five-row band) holding frozenWindow, scrolled to offset 3 with the cursor on
// h0003 — the state D-02 calls "the user has scrolled away".
func frozenModel(t *testing.T) *model {
	t.Helper()
	m, _ := newTestModelLimit(render.Profile{}, 100)
	m.width, m.height = 80, 6
	m.setWindow(frozenWindow())
	for i := 0; i < 8; i++ {
		pressKey(m, keyMsg('j'))
	}
	for i := 0; i < 5; i++ {
		pressKey(m, keyMsg('k'))
	}
	if m.vp.YOffset() != 3 || m.cursor != 3 || m.anchor != "h0003" {
		t.Fatalf("the fixture drifted: offset %d cursor %d anchor %q, want 3/3/h0003",
			m.vp.YOffset(), m.cursor, m.anchor)
	}
	return m
}

// frozenWithNew folds one arrival of two leading commits into frozenModel:
// offset 3, counter 2.
func frozenWithNew(t *testing.T) *model {
	t.Helper()
	m := frozenModel(t)
	m.Update(windowMsg{gen: 0, win: leadWindow(frozenWindow(), "new", 2)})
	if m.newCount != 2 {
		t.Fatalf("the fixture's arrival set the counter to %d, want 2", m.newCount)
	}
	return m
}

// TestFollowTop pins D-02's follow-at-top half: while the offset is 0 the view
// rides the prepends — the offset stays put, the cursor keeps *its* commit and
// no counter appears.
func TestFollowTop(t *testing.T) {
	t.Run("atTop", func(t *testing.T) {
		if !atTop(0) || atTop(1) || atTop(3) {
			t.Fatal("atTop must be true at offset 0 and false below it")
		}
	})

	t.Run("an arrival at the top rides the view", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		base := seqWindow(10, 0)
		m.setWindow(base)
		if m.vp.YOffset() != 0 {
			t.Fatalf("the fixture is not at the top: offset %d", m.vp.YOffset())
		}

		m.Update(windowMsg{gen: 0, win: leadWindow(base, "new", 2)})

		if got := m.vp.YOffset(); got != 0 {
			t.Fatalf("the offset moved to %d under a follow-at-top arrival", got)
		}
		if m.anchor != "h0000" {
			t.Fatalf("the anchor left its commit: %q, want h0000", m.anchor)
		}
		if got, want := m.cursor, 2; got != want {
			t.Fatalf("the cursor's commit is at index %d, want %d (the marker drifts down)", got, want)
		}
		if m.newCount != 0 {
			t.Fatalf("an arrival at the top raised the counter to %d", m.newCount)
		}
		frame := m.render()
		if strings.Contains(frame, "+2 new") {
			t.Fatalf("the counter rendered at the top:\n%s", frame)
		}
		if first := firstRow(frame); !strings.Contains(first, "new0") {
			t.Fatalf("the newest commit did not ride into the first row: %q", first)
		}
	})
}

// TestFrozen pins D-02's frozen half and D-03's accumulation rule: once the
// user has scrolled away, an arrival changes nothing the reader can see — the
// rendered band stays byte-identical, the anchor and the cursor keep their
// commit — and every commit the region gains is counted exactly once.
//
// The offset is asserted too, but it is not the promise: it legitimately
// advances by the rows the prepended commits added, so the same rows stay on
// screen. Only the band can tell a compensated view from a shifted one.
func TestFrozen(t *testing.T) {
	t.Run("a frozen arrival leaves the band byte-identical", func(t *testing.T) {
		m := frozenModel(t)
		before := m.body()
		if len(before) == 0 || !strings.Contains(before[0], "h0003") {
			t.Fatalf("the fixture's band does not start on the cursor's commit: %q", before)
		}

		// Applied inline rather than through frozenWithNew: the band must be
		// captured before the arrival.
		m.Update(windowMsg{gen: 0, win: leadWindow(frozenWindow(), "new", 2)})

		if m.newCount != 2 {
			t.Fatalf("the arrival set the counter to %d, want 2", m.newCount)
		}
		// The frozen offset legitimately advances: the two prepended rows moved
		// the old head from row 0 to row 2, so 3 + 2 keeps rows 3-7
		// (h0003..h0007) on screen.
		if got, want := m.vp.YOffset(), 5; got != want {
			t.Fatalf("the compensated offset = %d, want %d (3 + the two prepended rows)", got, want)
		}
		if m.anchor != "h0003" {
			t.Fatalf("the anchor moved to %q, want the frozen h0003", m.anchor)
		}
		if got, want := m.hashAt(m.cursor), "h0003"; got != want {
			t.Fatalf("the cursor left its commit: %q, want %q", got, want)
		}
		if after := m.body(); !slices.Equal(before, after) {
			t.Fatalf("the frozen arrival moved the band:\nbefore:\n%s\nafter:\n%s",
				strings.Join(before, "\n"), strings.Join(after, "\n"))
		}
		if !strings.Contains(m.render(), "+2 new") {
			t.Fatalf("the frame does not carry the counter:\n%s", m.render())
		}
	})

	t.Run("successive arrivals accumulate", func(t *testing.T) {
		m := frozenWithNew(t)
		next := leadWindow(frozenWindow(), "new", 2)
		m.Update(windowMsg{gen: 0, win: leadWindow(next, "m", 1)})
		if got, want := m.newCount, 3; got != want {
			t.Fatalf("counter after a second arrival = %d, want %d", got, want)
		}
		if got, want := m.vp.YOffset(), 6; got != want {
			t.Fatalf("after a second prepended commit the offset = %d, want %d (5 + 1)", got, want)
		}
	})

	t.Run("a pure ref change adds nothing", func(t *testing.T) {
		m := frozenWithNew(t)
		// The same commits, one of them now carrying a ref: no leading commit
		// is new, so neither the counter nor the offset may move even though
		// the rows rebuild.
		withRef := leadWindow(frozenWindow(), "new", 2)
		withRef.Commits = append([]log.Commit(nil), withRef.Commits...)
		withRef.Commits[0].Refs = []string{"origin/main"}
		before := m.newCount
		offsetBefore := m.vp.YOffset()
		m.Update(windowMsg{gen: 0, win: withRef})
		if got := m.newCount; got != before {
			t.Fatalf("a pure ref change moved the counter from %d to %d", before, got)
		}
		if got := m.vp.YOffset(); got != offsetBefore {
			t.Fatalf("a ref-only arrival moved the offset from %d to %d", offsetBefore, got)
		}
	})

	t.Run("a prepend carrying a raccord row is compensated by rows", func(t *testing.T) {
		m := frozenModel(t)
		before := m.body()
		if len(before) == 0 || !strings.Contains(before[0], "h0003") {
			t.Fatalf("the fixture's band does not start on the cursor's commit: %q", before)
		}

		// A merge commit at HEAD renders one commit row plus its `|\` line, so
		// the band sits three rows lower: a compensation counting commits
		// instead of rows would leave the reader one row off.
		win := leadWindow(frozenWindow(), "new", 2)
		win.Commits[0].Raccord = []string{"|\\"}
		m.Update(windowMsg{gen: 0, win: win})

		if got, want := m.vp.YOffset(), 6; got != want {
			t.Fatalf("the offset = %d, want %d (3 + the merge commit's row + its raccord row + the second commit)", got, want)
		}
		if after := m.body(); !slices.Equal(before, after) {
			t.Fatalf("the raccord-carrying prepend moved the band:\nbefore:\n%s\nafter:\n%s",
				strings.Join(before, "\n"), strings.Join(after, "\n"))
		}
	})
}

// TestNewCount pins the counter's string and its effect on the frame: `+N new`
// for every positive N with no singular branch, absent at zero, and the frame
// differs when the counter is cleared.
func TestNewCount(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, ""},
		{-3, ""},
		{1, "+1 new"},
		{3, "+3 new"},
		{1234, "+1234 new"},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("label(%d)", tc.n), func(t *testing.T) {
			if got := newCountLabel(tc.n); got != tc.want {
				t.Fatalf("newCountLabel(%d) = %q, want %q", tc.n, got, tc.want)
			}
		})
	}

	t.Run("the counter reaches the frame and leaves it when cleared", func(t *testing.T) {
		m := frozenWithNew(t)
		with := m.render()
		if !strings.Contains(with, "+2 new") {
			t.Fatalf("the frame lacks the counter:\n%s", with)
		}
		m.clearNew()
		without := m.render()
		if strings.Contains(without, "+2 new") {
			t.Fatalf("the counter survived clearNew:\n%s", without)
		}
		if with == without {
			t.Fatal("clearing the counter did not change the frame")
		}
	})
}

// labelWindow is the ticker fixture: one commit whose age label sits on the
// minute boundary — so one tick changes it — and one beyond the 30-day
// threshold, whose absolute form no tick can change.
func labelWindow() log.Window {
	head := "aaa1111"
	return log.Window{
		Head: &head,
		Commits: []log.Commit{
			{
				Hash:        "aaa111122223333444455556666777788889999a",
				ShortHash:   "aaa1111",
				Subject:     "just landed",
				AuthorName:  "Ada",
				AuthorDate:  at(-90 * time.Second),
				GraphPrefix: "* ",
			},
			{
				Hash:        "bbb222233334444555566667777888899990000b",
				ShortHash:   "bbb2222",
				Subject:     "long ago",
				AuthorName:  "Bo",
				AuthorDate:  at(-40 * 24 * time.Hour),
				GraphPrefix: "* ",
			},
		},
	}
}

// TestLabelTick pins LOG-09's tick command: one call returns a command, and
// receiving its message re-arms the chain. The command itself is never
// evaluated here — tea.Tick sleeps for the interval — so only the synthetic
// message travels through Update.
func TestLabelTick(t *testing.T) {
	t.Run("labelTick returns a command", func(t *testing.T) {
		if labelTick() == nil {
			t.Fatal("labelTick returned no command")
		}
	})

	t.Run("receiving the message re-arms the chain", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		m.setWindow(labelWindow())
		if _, cmd := m.Update(labelTickMsg(fixedNow)); cmd == nil {
			t.Fatal("labelTickMsg did not re-arm the tick chain")
		}
	})

	t.Run("the chain re-arms while a load is in flight", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 3)
		m.width, m.height = 24, 4
		m.setWindow(seqWindow(3, 0))
		pressKey(m, keyMsg('G')) // one extraction in flight
		if !m.loading {
			t.Fatal("the fixture did not start a load")
		}
		if _, cmd := m.Update(labelTickMsg(fixedNow)); cmd == nil {
			t.Fatal("the tick chain stopped while a load was in flight")
		}
	})
}

// TestRefreshLabels pins LOG-09's mutate-only-on-change rule (Pitfall 4): a
// tick that changes no visible label must leave the frame byte-identical, a
// tick that does change one must move the frame, and neither may fork git or
// request an extraction.
func TestRefreshLabels(t *testing.T) {
	t.Run("an unchanged tick leaves the frame byte-identical", func(t *testing.T) {
		m, spy := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		m.setWindow(sampleWindow())
		before := m.render()
		labels := append([]string(nil), m.labels...)

		_, cmd := m.Update(labelTickMsg(fixedNow))
		if cmd == nil {
			t.Fatal("the tick did not re-arm")
		}
		if got := m.render(); got != before {
			t.Fatalf("an unchanged tick moved the frame:\n%s\n---\n%s", before, got)
		}
		if !slices.Equal(m.labels, labels) {
			t.Fatalf("an unchanged tick rewrote the labels: %v -> %v", labels, m.labels)
		}
		if got := spy.count(); got != 0 {
			t.Fatalf("a tick requested %d extractions", got)
		}
	})

	t.Run("a minute later changes a visible label and the frame", func(t *testing.T) {
		m, spy := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		m.setWindow(labelWindow())
		before := m.render()
		if !strings.Contains(before, "1 minute ago") {
			t.Fatalf("the fixture does not start on the minute boundary:\n%s", before)
		}

		_, cmd := m.Update(labelTickMsg(fixedNow.Add(time.Minute)))
		if cmd == nil {
			t.Fatal("the tick did not re-arm")
		}
		after := m.render()
		if after == before {
			t.Fatal("the frame did not follow the label change")
		}
		if !strings.Contains(after, "2 minutes ago") {
			t.Fatalf("the recomputed label is missing:\n%s", after)
		}
		if !strings.Contains(after, "(2026-08-04)") {
			t.Fatalf("the absolute form did not survive the tick:\n%s", after)
		}
		if got := spy.count(); got != 0 {
			t.Fatalf("the tick requested %d extractions", got)
		}
	})

	t.Run("several ticks extract nothing and never refresh", func(t *testing.T) {
		m, spy := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		m.setWindow(labelWindow())
		for i := 1; i <= 5; i++ {
			m.Update(labelTickMsg(fixedNow.Add(time.Duration(i) * time.Minute)))
		}
		if got := spy.count(); got != 0 {
			t.Fatalf("five ticks requested %d extractions", got)
		}
		if m.loading {
			t.Fatal("a tick put a load in flight")
		}
	})
}

// TestJumpToNew pins `g`: the single action that returns to the newest commits
// (LOG-08), clearing the counter and the footer's notice on the way.
func TestJumpToNew(t *testing.T) {
	t.Run("g returns to the newest commit and clears the counter", func(t *testing.T) {
		m := frozenWithNew(t)
		m.state = headNotLoaded // `g` is a movement: the notice clears with it
		pressKey(m, keyMsg('g'))
		if m.cursor != 0 || m.vp.YOffset() != 0 {
			t.Fatalf("g landed at cursor %d offset %d, want 0/0", m.cursor, m.vp.YOffset())
		}
		if m.anchor != "new0" {
			t.Fatalf("g anchored on %q, want the newest commit new0", m.anchor)
		}
		if m.newCount != 0 {
			t.Fatalf("g left the counter at %d", m.newCount)
		}
		if m.state != "" {
			t.Fatalf("g left the footer state %q", m.state)
		}
		frame := m.render()
		if strings.Contains(frame, "+2 new") {
			t.Fatalf("the counter survived the jump:\n%s", frame)
		}
		if first := firstRow(frame); !strings.Contains(first, "new0") {
			t.Fatalf("the newest commit is not the first row: %q", first)
		}
	})
}

// degradedModel is the D-12 fixture: a populated 80x24 frame whose watcher has
// just died. The error it carries is deliberately hostile — a path and a
// permission failure — so the "never enters the frame" assertions have
// something to find if the boundary is ever crossed.
func degradedModel(t *testing.T) (*model, error) {
	t.Helper()
	m, _ := newTestModelLimit(render.Profile{}, 100)
	m.width, m.height = 80, 24
	m.setWindow(seqWindow(12, 0))
	err := errors.New("fatal: /Users/secret/.ssh/id_ed25519: permission denied")
	m.Update(followErrMsg{gen: 0, err: err})
	return m, err
}

// TestBannerWidth pins D-12's two width-keyed forms for both degradation
// kinds, at every boundary the UI-SPEC's copywriting contract names: the long
// literal from its own width (35 for death, 41 for coverage) and the short one
// from the 24-cell floor up to it. The red flag is part of the same contract —
// death is red, narrowed coverage is dim — and it is asserted beside the width
// because both are decided by the same function.
func TestBannerWidth(t *testing.T) {
	cases := []struct {
		width    int
		death    string
		coverage string
	}{
		{minWidth, bannerShort, coverageShort},
		{34, bannerShort, coverageShort},
		{35, bannerLong, coverageShort},
		{40, bannerLong, coverageShort},
		{41, bannerLong, coverageLong},
		{80, bannerLong, coverageLong},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("W=%d", tc.width), func(t *testing.T) {
			m := newTestModel(render.Profile{})
			m.width = tc.width

			m.degraded = true
			if text, red := m.banner(); text != tc.death || !red {
				t.Fatalf("death at %d = %q (red %v), want %q red", tc.width, text, red, tc.death)
			}

			m.degraded = false
			m.reducedCoverage = true
			if text, red := m.banner(); text != tc.coverage || red {
				t.Fatalf("coverage at %d = %q (red %v), want %q dim", tc.width, text, red, tc.coverage)
			}
		})
	}

	t.Run("the short forms fit the guard floor and the long ones do not", func(t *testing.T) {
		// The widths are derived from the literals rather than stated twice, so
		// editing a literal cannot silently desync the 35/41 boundaries.
		if got := lipgloss.Width(bannerShort); got > minWidth {
			t.Fatalf("the short death form is %d cells, wider than the %d-cell floor", got, minWidth)
		}
		if got := lipgloss.Width(coverageShort); got > minWidth {
			t.Fatalf("the short coverage form is %d cells, wider than the %d-cell floor", got, minWidth)
		}
		if got := lipgloss.Width(bannerLong); got != 35 {
			t.Fatalf("the long death form is %d cells, want the 35 the table pins", got)
		}
		if got := lipgloss.Width(coverageLong); got != 41 {
			t.Fatalf("the long coverage form is %d cells, want the 41 the table pins", got)
		}
	})
}

// TestPlanningBanner pins D-14's loud registration failure: the planning source
// has its own width-keyed literal pair, it is red because a watcher that never
// registered is an error and not a narrowing, it is shown only where the source
// it describes exists to fail — the recap view — and a frame whose follower is
// degraded too composes both facts into one row rather than letting one clause
// overwrite the other.
func TestPlanningBanner(t *testing.T) {
	t.Run("the pair is width-keyed, red, and fits the guard floor", func(t *testing.T) {
		wide := lipgloss.Width(planningDegradedLabel[0])
		if got := lipgloss.Width(planningDegradedLabel[1]); got > minWidth {
			t.Fatalf("the short planning form is %d cells, wider than the %d-cell floor", got, minWidth)
		}
		for _, tc := range []struct {
			width int
			want  string
		}{
			{minWidth, planningDegradedLabel[1]},
			{wide - 1, planningDegradedLabel[1]},
			{wide, planningDegradedLabel[0]},
			{80, planningDegradedLabel[0]},
		} {
			m := newTestModel(render.Profile{})
			m.view, m.width = viewRecap, tc.width
			m.planningDegraded = true
			text, red := m.banner()
			if text != tc.want || !red {
				t.Fatalf("a failed registration at %d = %q (red %v), want %q red",
					tc.width, text, red, tc.want)
			}
			if !m.bannerVisible() {
				t.Fatalf("a failed registration at %d owns no banner row", tc.width)
			}
		}
	})

	t.Run("the clause is drawn only while the recap is", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.setWindow(seqWindow(3, 0))
		m.view = viewRecap
		m.planningDegraded = true

		frame := renderRecapFrame(t, m, 80, 24)
		if first := strings.Split(frame, "\n")[0]; !strings.Contains(first, planningDegradedLabel[0]) {
			t.Fatalf("the recap frame's banner row is %q, want the planning literal", first)
		}

		// The log view owns no planning source, so a banner naming one would be
		// a lie about a watcher that is not running — and `r` there rebuilds the
		// follower, never the planning source.
		m.view = viewLog
		if text, _ := m.banner(); text != "" {
			t.Fatalf("the log view drew the planning clause %q", text)
		}
		if m.bannerVisible() {
			t.Fatal("the log view reserved a banner row for a source it does not own")
		}
		frame = renderRecapFrame(t, m, 80, 24)
		if strings.Contains(frame, planningDegradedLabel[0]) || strings.Contains(frame, planningDegradedLabel[1]) {
			t.Fatalf("the planning literal leaked onto the log frame:\n%s", frame)
		}
		// The flag is not cleared by the view change: it is a fact about the
		// last registration, and re-entry's fresh registration publishes its own
		// outcome.
		if !m.planningDegraded {
			t.Fatal("the view switch cleared the registration verdict")
		}
	})

	t.Run("both watchers degraded compose one row, neither fact dropped", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			death   bool
			width   int
			wantAll []string
		}{
			{"death and planning, wide", true, 80, []string{bannerLong, planningDegradedLabel[0]}},
			{"death and planning, medium", true, 60, []string{bannerShort, planningDegradedLabel[1]}},
			{"coverage and planning, wide", false, 80, []string{coverageLong, planningDegradedLabel[1]}},
			{"coverage and planning, floor", false, minWidth, []string{bothWatchersLabel}},
			{"death and planning, floor", true, minWidth, []string{bothWatchersLabel}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				m := newTestModel(render.Profile{})
				m.setWindow(seqWindow(3, 0))
				m.view = viewRecap
				m.degraded, m.reducedCoverage, m.planningDegraded = tc.death, !tc.death, true

				text, red := m.banner()
				if !red {
					t.Fatalf("the composed row %q is not red", text)
				}
				if tc.width == minWidth && text != bothWatchersLabel {
					t.Fatalf("the floor row is %q, want %q", text, bothWatchersLabel)
				}
				if got := lipgloss.Width(bothWatchersLabel); got > minWidth {
					t.Fatalf("the floor literal is %d cells, wider than the %d-cell floor", got, minWidth)
				}

				// The frame is the assertion's subject: at the case's own width
				// its banner row carries every clause the two watchers owe, and
				// the band the banner takes is the body's, not the pane's.
				frame := renderRecapFrame(t, m, tc.width, 24)
				first := strings.Split(frame, "\n")[0]
				for _, want := range tc.wantAll {
					if !strings.Contains(first, want) {
						t.Fatalf("the banner row %q does not carry %q", first, want)
					}
				}
			})
		}

		t.Run("a narrowed follower is never dressed as a death", func(t *testing.T) {
			m := newTestModel(render.Profile{})
			m.width, m.height = 80, 24
			m.view = viewRecap
			m.reducedCoverage, m.planningDegraded = true, true
			text, red := m.banner()
			if red && strings.Contains(text, bannerLong) {
				t.Fatalf("the coverage clause was red and read as a death: %q (red %v)", text, red)
			}
			if strings.Contains(text, "live updates stopped") {
				t.Fatalf("the composed row claims the watcher died while it is only narrowed: %q", text)
			}
		})
	})

	t.Run("a registration failure is named in the body, not a parse that is not running", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(seqWindow(3, 0))
		m.newPlanningSource = func(root string, parse func() (gsd.Model, error), gen int, emit func(tea.Msg)) (planningSource, error) {
			return nil, errors.New("watch registration refused")
		}
		m.recapParse = func() (gsd.Model, error) { return switchFixture(), nil }

		// Entering the recap runs the source command; a registration that
		// fails returns the watch error rather than starting a loop, and no
		// model has landed, so no parse is in flight either.
		_, cmd := m.Update(tabMsg())
		if cmd == nil {
			t.Fatal("entering the recap returned no source command")
		}
		// The entry's batch carries the parse and the measurement: expanding it
		// is what delivers the failed registration's planningWatchErrMsg.
		runCmdTree(t, m, cmd)
		if !m.planningDegraded || m.recap.valid {
			t.Fatalf("the failed registration left degraded %v and valid %v, want true and false",
				m.planningDegraded, m.recap.valid)
		}
		body := strings.Join(rowTexts(m.recapBody()), "\n")
		if !strings.Contains(body, recapLoadError) {
			t.Errorf("the body does not name the failed registration:\n%s", body)
		}
		if strings.Contains(body, loadingLabel) {
			t.Errorf("the body claims a parse is running while none is:\n%s", body)
		}
		if frame := renderRecapFrame(t, m, 80, 24); !strings.Contains(frame, recapLoadError) {
			t.Errorf("the frame does not carry the failure line:\n%s", frame)
		}

		// `r` is the recovery the failure line advertises — a source that is
		// not running is started — and a registration that covers the set is
		// the only evidence that ends the failure state: the body returns to
		// `loading...`, which is true again now the opening parse is in
		// flight, and the banner clears.
		installStubSource(m)
		cmd = pressKey(m, keyMsg('r'))
		if cmd == nil {
			t.Fatal("the retry of a failed registration returned no source command")
		}
		runCmdTree(t, m, cmd)
		if m.planningDegraded {
			t.Error("the successful registration left the banner raised")
		}
		body = strings.Join(rowTexts(m.recapBody()), "\n")
		if strings.Contains(body, recapLoadError) {
			t.Errorf("the body still names the failure after a registration covered the set:\n%s", body)
		}
		if !strings.Contains(body, loadingLabel) {
			t.Errorf("the body did not return to the in-flight state:\n%s", body)
		}

		// The parse the registration promised ends the state by landing: the
		// failure line is not a latch the reader has to clear.
		landRecapParse(t, m)
		if !m.recap.valid {
			t.Fatal("the opening parse did not publish after the retry")
		}
	})
}

// TestDegraded pins D-12's watcher-death state: the banner row appears, the
// loaded history stays readable and navigable, the error value itself never
// reaches the frame, and the state clears on the one kind of evidence that
// counts — a window arriving from a live follower.
func TestDegraded(t *testing.T) {
	t.Run("a dead watcher shows the banner and keeps the history", func(t *testing.T) {
		m, hostile := degradedModel(t)
		if !m.degraded {
			t.Fatal("followErrMsg did not raise the degraded state")
		}
		if m.loading {
			t.Fatal("a dead watcher left a load in flight")
		}
		if m.followErr != hostile {
			t.Fatal("the error value was not retained for stderr")
		}
		if before, after := 24-1, m.vp.Height(); after != before-1 {
			t.Fatalf("the banner did not take a body row: vp.Height %d, want %d", after, before-1)
		}

		frame := m.render()
		rows := strings.Split(frame, "\n")
		if len(rows) != 24 {
			t.Fatalf("the degraded frame is %d rows, want the pane's 24", len(rows))
		}
		if rows[0] != bannerLong {
			t.Fatalf("the first row is not the death banner: %q", rows[0])
		}
		if footer := rows[len(rows)-1]; !strings.Contains(footer, "? help") || !strings.Contains(footer, "/") {
			t.Fatalf("the degraded frame lost its footer: %q", footer)
		}
		if !strings.Contains(frame, "h0000") || !strings.Contains(frame, "h0004") {
			t.Fatalf("the loaded history stopped rendering:\n%s", frame)
		}
		for _, leak := range []string{"id_ed25519", "permission denied", "fatal", hostile.Error()} {
			if strings.Contains(stripSGR(frame), leak) {
				t.Fatalf("the error text %q reached the frame:\n%s", leak, frame)
			}
		}
	})

	t.Run("the banner frame is exactly its pane at every width form", func(t *testing.T) {
		for _, tc := range []struct{ w, h int }{{24, 24}, {35, 10}, {41, 8}} {
			m, _ := newTestModelLimit(render.Profile{}, 100)
			m.width, m.height = tc.w, tc.h
			m.setWindow(seqWindow(12, 0))
			m.Update(followErrMsg{gen: 0, err: errors.New("boom")})

			rows := strings.Split(m.render(), "\n")
			if len(rows) != tc.h {
				t.Fatalf("the %dx%d degraded frame is %d rows", tc.w, tc.h, len(rows))
			}
			for i, row := range rows {
				if w := lipgloss.Width(row); w > tc.w {
					t.Fatalf("row %d measures %d cells against a %d-cell pane, so it wraps: %q", i, w, tc.w, row)
				}
			}
			if footer := rows[len(rows)-1]; !strings.Contains(footer, "? help") {
				t.Fatalf("the %d-cell degraded frame lost its footer: %q", tc.w, footer)
			}
			if !strings.Contains(m.render(), "h0000") {
				t.Fatalf("the %d-cell degraded frame lost its rows:\n%s", tc.w, m.render())
			}
		}
	})

	t.Run("the death row is bold red and the coverage row is dim", func(t *testing.T) {
		m, _ := degradedModel(t)
		m.profile = render.Profile{Enabled: true}
		if row := m.bannerRow(); !strings.HasPrefix(row, render.SGRBoldRed) {
			t.Fatalf("the death banner is not bold red: %q", row)
		}
		m.degraded, m.reducedCoverage = false, true
		if row := m.bannerRow(); !strings.HasPrefix(row, render.SGRDim) {
			t.Fatalf("the coverage banner is not dim: %q", row)
		}
	})

	t.Run("r alone does not clear it and an arrival does", func(t *testing.T) {
		m, hostile := degradedModel(t)
		if cmd := pressKey(m, keyMsg('r')); cmd == nil {
			t.Fatal("r produced no command")
		}
		if !m.degraded {
			t.Fatal("r cleared the banner without evidence the watcher works")
		}
		if m.followErr != hostile {
			t.Fatal("r discarded the error value before it reached stderr")
		}

		m.Update(windowMsg{gen: 0, win: seqWindow(12, 0)})

		if m.degraded {
			t.Fatal("an arrival did not clear the degraded state")
		}
		if m.bannerVisible() {
			t.Fatal("the banner row is still up after the arrival")
		}
		if got, want := m.vp.Height(), 24-1; got != want {
			t.Fatalf("the body band did not grow back: vp.Height %d, want %d", got, want)
		}
		if frame := m.render(); strings.Contains(frame, bannerLong) {
			t.Fatalf("the banner literal survived the recovery:\n%s", frame)
		}
	})

	t.Run("a superseded epoch cannot raise the banner", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(seqWindow(12, 0))
		m.followGen = 5
		m.Update(followErrMsg{gen: 4, err: errors.New("shutdown")})
		if m.degraded {
			t.Fatal("a superseded follower's error raised the banner")
		}
	})
}

// TestReducedCoverage pins the second degradation kind: a non-empty
// Diagnostics() is a narrowed watch set, announced dim on the same row, and it
// clears only when a re-captured list is empty. Death outranks it.
func TestReducedCoverage(t *testing.T) {
	t.Run("a non-empty capture raises the dim banner", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(seqWindow(12, 0))

		m.Update(diagnosticsMsg{gen: 0, diags: []string{"refs/heads: not watchable"}})

		if !m.reducedCoverage || !m.bannerVisible() {
			t.Fatal("a non-empty diagnostics list did not raise the coverage banner")
		}
		if text, red := m.banner(); text != coverageLong || red {
			t.Fatalf("the coverage banner = %q (red %v), want the long dim form", text, red)
		}
		frame := m.render()
		if !strings.Contains(frame, coverageLong) {
			t.Fatalf("the coverage literal is not in the frame:\n%s", frame)
		}
		if !strings.Contains(frame, "h0000") {
			t.Fatalf("the coverage banner swallowed the history:\n%s", frame)
		}
		if strings.Contains(stripSGR(frame), "not watchable") {
			t.Fatalf("a diagnostic string reached the frame:\n%s", frame)
		}
	})

	t.Run("an empty re-capture clears it", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(seqWindow(12, 0))
		m.Update(diagnosticsMsg{gen: 0, diags: []string{"refs/heads: not watchable"}})

		m.Update(diagnosticsMsg{gen: 0, diags: nil})

		if m.reducedCoverage {
			t.Fatal("an empty re-capture did not clear the coverage banner")
		}
		if frame := m.render(); strings.Contains(frame, coverageLong) {
			t.Fatalf("the coverage literal survived the re-capture:\n%s", frame)
		}
	})

	t.Run("death outranks coverage", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(seqWindow(12, 0))
		m.Update(diagnosticsMsg{gen: 0, diags: []string{"refs/heads: not watchable"}})
		m.Update(followErrMsg{gen: 0, err: errors.New("boom")})

		if text, red := m.banner(); text != bannerLong || !red {
			t.Fatalf("with both states set the banner = %q (red %v), want the death form", text, red)
		}
		frame := m.render()
		if !strings.Contains(frame, bannerLong) || strings.Contains(frame, coverageLong) {
			t.Fatalf("the frame does not show exactly the death form:\n%s", frame)
		}
	})
}

// fakeFollower is the follower double D-13's retry paths are driven through.
// It is the whole reason the model holds an interface: `r`'s two branches —
// force the live follower versus close it and build a replacement — are
// asserted here without forking git or creating a watcher.
//
// Run parks on release until Close, so a production-shaped startFollower call
// returns only when the test releases the follower; release and refreshed are
// closed/signalled exactly once per event.
type fakeFollower struct {
	mu        sync.Mutex
	limits    []int
	queries   []*git.SearchSpec
	refreshes int
	closed    bool
	diags     []string

	release   chan struct{}
	refreshed chan struct{}
	// hold, when non-nil, parks ForceRefresh until it is closed, so a test can
	// prove a traversal left the update goroutine while it is still running.
	hold chan struct{}
}

func newFakeFollower(diags []string) *fakeFollower {
	return &fakeFollower{
		diags:     diags,
		release:   make(chan struct{}),
		refreshed: make(chan struct{}, 8),
	}
}

func (f *fakeFollower) SetLimit(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.limits = append(f.limits, n)
}

func (f *fakeFollower) SetQuery(q *git.SearchSpec) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queries = append(f.queries, q)
}

// lastQuery is the lens the double is currently holding: nil for unfiltered,
// the most recent pointer otherwise. It reads the recorded slice, so a test can
// order a query change against a refresh without racing the follower.
func (f *fakeFollower) lastQuery() *git.SearchSpec {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.queries) == 0 {
		return nil
	}
	return f.queries[len(f.queries)-1]
}

func (f *fakeFollower) ForceRefresh(ctx context.Context) error {
	f.mu.Lock()
	f.refreshes++
	hold := f.hold
	f.mu.Unlock()
	select {
	case f.refreshed <- struct{}{}:
	default:
	}
	if hold != nil {
		select {
		case <-hold:
		case <-ctx.Done():
		}
	}
	return nil
}

func (f *fakeFollower) Diagnostics() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.diags...)
}

func (f *fakeFollower) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.closed {
		f.closed = true
		close(f.release)
	}
	return nil
}

func (f *fakeFollower) Run(ctx context.Context) error {
	select {
	case <-f.release:
	case <-ctx.Done():
	}
	return nil
}

func (f *fakeFollower) isClosed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}

func (f *fakeFollower) refreshCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.refreshes
}

// waitRefresh blocks until one ForceRefresh has been observed.
func (f *fakeFollower) waitRefresh(t *testing.T) {
	t.Helper()
	select {
	case <-f.refreshed:
	case <-time.After(5 * time.Second):
		t.Fatal("r never forced a refresh on the live follower")
	}
}

// followerFactory is the newFollower seam: it records every construction and
// hands each new follower a channel on which the test can wait, so the rebuild
// path needs no polling and no sleep.
type followerFactory struct {
	mu    sync.Mutex
	built []*fakeFollower
	ready chan *fakeFollower
	// diags is handed to each constructed follower in order, so a test can
	// assert that a rebuild re-captures the narrowed watch set.
	diags []string
}

func newFollowerFactory(diags []string) *followerFactory {
	return &followerFactory{ready: make(chan *fakeFollower, 8), diags: diags}
}

func (fa *followerFactory) new(roots watch.Roots, opts follow.Options, emit follow.EmitFunc) (follower, error) {
	f := newFakeFollower(fa.diags)
	fa.mu.Lock()
	fa.built = append(fa.built, f)
	fa.mu.Unlock()
	fa.ready <- f
	return f, nil
}

func (fa *followerFactory) count() int {
	fa.mu.Lock()
	defer fa.mu.Unlock()
	return len(fa.built)
}

// waitBuilt blocks until the next construction and returns it.
func (fa *followerFactory) waitBuilt(t *testing.T) *fakeFollower {
	t.Helper()
	select {
	case f := <-fa.ready:
		return f
	case <-time.After(5 * time.Second):
		t.Fatal("r degraded did not build a replacement follower")
		return nil
	}
}

// liveFollower reads the model's follower handle under its own lock.
func liveFollower(m *model) follower {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.follower
}

// installFollower puts a double behind the model's follower handle without
// running it, the state a healthy view is in after Init's follower started.
func installFollower(m *model, f *fakeFollower) {
	m.mu.Lock()
	m.follower = f
	m.mu.Unlock()
}

// TestRetryRebuild pins D-13's two `r` branches: healthy, it forces a refresh
// on the follower that is already live and builds nothing; degraded, it closes
// the dead follower before building a replacement, and the replacement's
// coverage diagnostics are captured and delivered under its own epoch.
func TestRetryRebuild(t *testing.T) {
	t.Run("r while healthy refreshes the same follower", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		m.setWindow(seqWindow(12, 0))
		live := newFakeFollower(nil)
		installFollower(m, live)
		factory := newFollowerFactory(nil)
		m.newFollower = factory.new

		cmd := pressKey(m, keyMsg('r'))
		if cmd == nil {
			t.Fatal("r produced no command")
		}
		if got := live.refreshCount(); got != 0 {
			t.Fatalf("r ran synchronously in Update: %d refreshes before the command", got)
		}
		runCmd(cmd) // the event loop's dispatch: the work is a goroutine
		live.waitRefresh(t)

		if got := factory.count(); got != 0 {
			t.Fatalf("a healthy r built %d replacement followers", got)
		}
		if got := liveFollower(m); got != follower(live) {
			t.Fatal("a healthy r replaced the live follower handle")
		}
		if m.degraded {
			t.Fatal("a healthy r raised the degraded state")
		}
		if frame := m.render(); strings.Contains(frame, bannerLong) || strings.Contains(frame, coverageLong) {
			t.Fatalf("a healthy r raised a banner:\n%s", frame)
		}
	})

	t.Run("r while degraded closes the dead follower and rebuilds", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		m.setWindow(seqWindow(12, 0))
		sent := make(chan tea.Msg, 8)
		m.send = func(msg tea.Msg) { sent <- msg }

		dead := newFakeFollower(nil)
		installFollower(m, dead)
		m.degraded = true
		factory := newFollowerFactory([]string{"refs/heads: not watchable"})
		m.newFollower = factory.new
		genBefore := m.followGen

		cmd := pressKey(m, keyMsg('r'))
		if cmd == nil {
			t.Fatal("r produced no command")
		}
		runCmd(cmd)
		rebuilt := factory.waitBuilt(t)

		if !dead.isClosed() {
			t.Fatal("r rebuilt without closing the dead follower")
		}
		if got := liveFollower(m); got != follower(rebuilt) {
			t.Fatal("the replacement follower is not the model's handle")
		}
		if m.followGen == genBefore {
			t.Fatal("r degraded did not retire the old epoch")
		}
		if !m.degraded {
			t.Fatal("the retry cleared the banner without evidence the watcher works")
		}

		// The replacement's own coverage diagnostics are re-captured and posted
		// under its epoch: a rebuild is the one place a narrowed watch set can
		// appear in a view that was previously healthy.
		select {
		case msg := <-sent:
			dm, ok := msg.(diagnosticsMsg)
			if !ok {
				t.Fatalf("the rebuild posted %T, want diagnosticsMsg", msg)
			}
			if dm.gen != m.followGen {
				t.Fatalf("the diagnostics carry epoch %d, want the rebuilt %d", dm.gen, m.followGen)
			}
			if len(dm.diags) != 1 {
				t.Fatalf("the rebuilt follower's diagnostics were not captured: %v", dm.diags)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the rebuilt follower's diagnostics were never posted")
		}

		m.Close() // release the parked Run goroutine and the watcher seams
		if !rebuilt.isClosed() {
			t.Fatal("Close did not release the rebuilt follower")
		}
	})
}
