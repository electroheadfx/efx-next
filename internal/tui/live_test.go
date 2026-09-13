package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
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
// user has scrolled away, an arrival changes neither the offset nor the
// anchor, and every commit the region gains is counted exactly once.
func TestFrozen(t *testing.T) {
	t.Run("a prepend at a non-zero offset counts but does not move", func(t *testing.T) {
		m := frozenWithNew(t)
		if got := m.vp.YOffset(); got != 3 {
			t.Fatalf("the offset moved to %d, want the frozen 3", got)
		}
		if m.anchor != "h0003" {
			t.Fatalf("the anchor moved to %q, want the frozen h0003", m.anchor)
		}
		if got, want := m.hashAt(m.cursor), "h0003"; got != want {
			t.Fatalf("the cursor left its commit: %q, want %q", got, want)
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
		if got := m.vp.YOffset(); got != 3 {
			t.Fatalf("the second arrival moved the offset to %d", got)
		}
	})

	t.Run("a pure ref change adds nothing", func(t *testing.T) {
		m := frozenWithNew(t)
		// The same commits, one of them now carrying a ref: no leading commit
		// is new, so the counter must not move even though the rows rebuild.
		withRef := leadWindow(frozenWindow(), "new", 2)
		withRef.Commits = append([]log.Commit(nil), withRef.Commits...)
		withRef.Commits[0].Refs = []string{"origin/main"}
		before := m.newCount
		m.Update(windowMsg{gen: 0, win: withRef})
		if got := m.newCount; got != before {
			t.Fatalf("a pure ref change moved the counter from %d to %d", before, got)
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
