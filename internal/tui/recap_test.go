package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/lmarques/efx-next/internal/gsd"
	"github.com/lmarques/efx-next/internal/render"
)

// switchFixture is the parsed model the view-switch tests render: three phases
// (one complete, one current — the pointers set the way internal/gsd sets them,
// as aliases of the inventory elements), one blocker, and plan/summary counts
// that make the derived progress line a sum rather than a phase count. It is
// built by hand rather than read from a tree on purpose: a change to the
// repository's own `.planning/` must not be able to move a rendering
// expectation.
func switchFixture() gsd.Model {
	m := gsd.Model{
		Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true, Milestone: "v2.0.5"},
		State:   gsd.State{Status: "executing", Blockers: []string{"one blocker"}},
		Phases: []gsd.Phase{
			{ID: "1", Num: "01", Name: "Alpha", PlanCount: 2, SummaryCount: 2, Complete: true},
			{ID: "2", Num: "02", Name: "Bravo"},
			{ID: "3", Num: "03", Name: "Charlie", PlanCount: 2, SummaryCount: 1},
		},
	}
	m.Project.Current = &m.Phases[1]
	m.Project.LastComplete = &m.Phases[0]
	m.RecomputeTotals()
	return m
}

// tabMsg is the press a terminal sends for the tab byte.
func tabMsg() tea.KeyPressMsg { return tea.KeyPressMsg{Code: tea.KeyTab} }

// enterRecapView drives one Tab and runs the parse command it returns: the
// command's own message is fed back through Update, so the parse lands on the
// same goroutine the test is on and no channel is involved.
func enterRecapView(t *testing.T, m *model) {
	t.Helper()
	_, cmd := m.Update(tabMsg())
	if m.view != viewRecap {
		t.Fatalf("Tab left the model on view %v, want the recap", m.view)
	}
	if cmd == nil {
		t.Fatal("entering the recap returned no parse command")
	}
	m.Update(cmd())
	if !m.recap.valid {
		t.Fatal("the parse landed but the recap holds no model")
	}
}

// switchTestModel is the in-process fixture: a model whose parse seam is a stub
// (no filesystem tree is read) and whose log has been loaded, filtered and
// scrolled. The pane height is a parameter because the two legs need different
// bands: the report is asserted at a height that shows it whole, and the scroll
// position is established at a height the report overflows.
func switchTestModel(t *testing.T, height int) *model {
	t.Helper()
	m := newTestModel(render.Profile{})
	m.width, m.height = 80, height
	m.recapParse = func() (gsd.Model, error) { return switchFixture(), nil }

	m.setWindow(seqWindow(12, 0))
	spec := ParseQuery("author:laurent")
	m.applyQuery(&spec)
	m.Update(keyMsg('G')) // the cursor to the oldest loaded commit
	return m
}

// TestViewSwitchState is the in-process half of D-05 and D-06's proof, and the
// regression guard over the separation of the view dimension from the mode
// ladder: the help overlay's close branch restores the base mode and never
// writes m.view, so the overlay has to close back into whichever view opened
// it.
func TestViewSwitchState(t *testing.T) {
	t.Run("the recap root renders the report", func(t *testing.T) {
		m := switchTestModel(t, 24)
		wantCursor, wantMarker := m.cursor, m.filterMarker

		enterRecapView(t, m)

		frame := m.render()
		for _, want := range []string{render.RecapHeadingPosition, render.RecapHeadingPhases, render.RecapHeadingAttention} {
			if !strings.Contains(frame, want) {
				t.Errorf("the recap frame lacks the %q heading:\n%s", want, frame)
			}
		}
		// The progress line is the derived sum, phase by phase and plan by plan
		// — never STATE.md's declared counters (D-09).
		if !strings.Contains(frame, "phases 1/3 · plans 3/4") {
			t.Errorf("the Position section lost its derived progress line:\n%s", frame)
		}
		// Every glyph the model's own derivation implies, and both count forms
		// the mirror fixes.
		for _, want := range []string{
			render.GlyphComplete + " 01 Alpha",
			render.GlyphCurrent + " 02 Bravo",
			render.GlyphPending + " 03 Charlie",
			"2/2 plans",
			"0 plans",
			"1/2 plans",
			"- blocker: one blocker",
		} {
			if !strings.Contains(frame, want) {
				t.Errorf("the recap frame lacks %q:\n%s", want, frame)
			}
		}
		// The breadcrumb band names the view and the project; the log's pan
		// counter is nowhere in a view that cannot pan (D-04).
		if !strings.Contains(frame, "recap > efx-next") {
			t.Errorf("the recap frame lost its breadcrumb band:\n%s", frame)
		}
		if counter := m.counterZone(); strings.Contains(frame, counter) {
			t.Errorf("the recap frame carries the log's pan counter %q:\n%s", counter, frame)
		}
		assertFrameFits(t, frame, 80, 24)

		// The overlay opens over the recap and closes back into it: the
		// breadcrumb is the proof the view never moved while it was up.
		m.Update(keyMsg('?'))
		if m.mode != modeHelp {
			t.Fatalf("`?` left the model in mode %v, want help", m.mode)
		}
		helpFrame := m.render()
		if !strings.Contains(helpFrame, "recap > efx-next") {
			t.Errorf("the overlay left the recap view:\n%s", helpFrame)
		}
		if !strings.Contains(helpFrame, "search  /") {
			t.Errorf("the overlay did not render its help body:\n%s", helpFrame)
		}
		assertFrameFits(t, helpFrame, 80, 24)

		m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
		if m.mode != modeLog || m.view != viewRecap {
			t.Fatalf("Esc closed the overlay into mode %v view %v, want the recap", m.mode, m.view)
		}
		if got := m.render(); !strings.Contains(got, render.RecapHeadingPosition) {
			t.Errorf("the recap body did not come back after the overlay:\n%s", got)
		}

		// Back to the log: the counter returns and neither the cursor nor the
		// applied filter moved; and back again into the recap's report, not its
		// loading line.
		if _, cmd := m.Update(tabMsg()); cmd != nil {
			t.Error("returning to the log started a parse")
		}
		if m.view != viewLog {
			t.Fatalf("the second Tab left the model on view %v, want the log", m.view)
		}
		if m.cursor != wantCursor || m.filterMarker != wantMarker {
			t.Errorf("the log changed across the switch: cursor %d->%d, filter %q->%q",
				wantCursor, m.cursor, wantMarker, m.filterMarker)
		}
		if logFrame := m.render(); !strings.Contains(logFrame, m.counterZone()) {
			t.Errorf("the log's footer lost its counter zone:\n%s", logFrame)
		}
		m.Update(tabMsg())
		if m.view != viewRecap {
			t.Fatalf("the third Tab left the model on view %v, want the recap", m.view)
		}
		if got := m.render(); !strings.Contains(got, render.RecapHeadingPosition) || strings.Contains(got, loadingLabel) {
			t.Errorf("the recap did not come back as it was:\n%s", got)
		}
	})

	t.Run("the switch preserves both views' scroll", func(t *testing.T) {
		m := switchTestModel(t, 8)
		wantCursor, wantOffset, wantMarker := m.cursor, m.vp.YOffset(), m.filterMarker
		if wantOffset == 0 {
			t.Fatal("the log sits at offset 0, so the switch assertions would be vacuous")
		}

		enterRecapView(t, m)

		// The report does not fit an eight-row pane, so it has a scroll position
		// of its own — the state a re-entry must find again rather than reset to
		// the root (D-06).
		m.Update(keyMsg('j'))
		wantRecapOffset := m.recap.vp.YOffset()
		if wantRecapOffset == 0 {
			t.Fatal("the recap body did not scroll, so the re-entry assertion would be vacuous")
		}
		assertFrameFits(t, m.render(), 80, 8)

		m.Update(tabMsg())
		if m.view != viewLog {
			t.Fatalf("the second Tab left the model on view %v, want the log", m.view)
		}
		if m.cursor != wantCursor || m.vp.YOffset() != wantOffset || m.filterMarker != wantMarker {
			t.Errorf("the log changed across the switch: cursor %d->%d, offset %d->%d, filter %q->%q",
				wantCursor, m.cursor, wantOffset, m.vp.YOffset(), wantMarker, m.filterMarker)
		}

		m.Update(tabMsg())
		if m.view != viewRecap {
			t.Fatalf("the third Tab left the model on view %v, want the recap", m.view)
		}
		if got := m.recap.vp.YOffset(); got != wantRecapOffset {
			t.Errorf("the recap was reset on re-entry: offset %d, want %d", got, wantRecapOffset)
		}
	})
}
