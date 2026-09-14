package tui

import (
	"os"
	"path/filepath"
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
		// The overlay lists the recap's own keys: the return switch is named,
		// and the log's search grammar — which documents a key the recap does
		// not honour — is not (D-08).
		if !strings.Contains(helpFrame, "tab log") {
			t.Errorf("the overlay did not render the recap's own groups:\n%s", helpFrame)
		}
		if strings.Contains(helpFrame, helpGrammarLine) {
			t.Errorf("the recap's overlay carries the log's search grammar:\n%s", helpFrame)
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

// assertRecapFits sweeps the pane sizes Task 3's acceptance names and asserts
// each frame is exactly its pane there. The resize goes through the model's own
// tea.WindowSizeMsg path rather than assigning width/height by hand, so the
// recap's viewport is re-cut the way a terminal re-cuts it.
func assertRecapFits(t *testing.T, m *model) {
	t.Helper()
	for _, size := range []struct{ w, h int }{{80, 24}, {45, 24}, {30, 10}} {
		m.Update(tea.WindowSizeMsg{Width: size.w, Height: size.h})
		assertFrameFits(t, m.render(), size.w, size.h)
	}
}

// TestRecapEmptyState is RECAP-05's in-process half (D-07): outside a GSD
// project the recap opens on its own deliberate state — not on a zero-phase
// report that would read as a broken project — and a `.planning/` that exists
// without artifacts still renders the ordinary report. The third edge this
// plan's assumptions flag — a directory outside any repository never reaches
// the recap at all, because the CLI's discovery guard refuses first — is the
// test package's assertion (TestTUINonTTYRefusal's guard-order subtest), never
// an in-process one: this package cannot reach the program before its guards.
func TestRecapEmptyState(t *testing.T) {
	t.Run("outside a project the recap names what it reads and stays usable", func(t *testing.T) {
		m := switchTestModel(t, 24)
		m.recapParse = func() (gsd.Model, error) {
			outside := gsd.Model{
				Project: gsd.Project{Root: "/tmp/nowhere", HasPlanning: false},
				State:   gsd.State{Status: "no state"},
			}
			outside.RecomputeTotals()
			return outside, nil
		}
		enterRecapView(t, m)

		// The state itself, unwrapped: the heading, then the body line whole.
		// This is the copy's own contract, independent of any pane width.
		if lines := m.recapEmptyState(); len(lines) != 2 || lines[0] != recapEmptyHeading || lines[1] != recapEmptyBody {
			t.Fatalf("the empty state is not the heading-plus-body pair: %q", lines)
		}

		frame := m.render()
		if !strings.Contains(frame, recapEmptyHeading) {
			t.Errorf("the frame lacks the %q heading:\n%s", recapEmptyHeading, frame)
		}
		// The body is one line of copy that the recap's viewport soft-wraps at
		// the pane (D-04), so the frame assertions are fragments that fit inside
		// a wrapped line: the artifacts read, then the commands that create them.
		for _, want := range []string{"reads .planning/ROADMAP.md", ".planning/STATE.md", "phase directories", "/gsd-new-project", "/gsd-plan-phase"} {
			if !strings.Contains(frame, want) {
				t.Errorf("the frame lacks the body fragment %q:\n%s", want, frame)
			}
		}
		for _, absent := range []string{render.RecapHeadingPosition, render.RecapHeadingPhases, render.RecapHeadingAttention} {
			if strings.Contains(frame, absent) {
				t.Errorf("the outside-a-project frame rendered the %q section:\n%s", absent, frame)
			}
		}
		// Every declared width, not just the fixture's: the empty state wraps
		// its body line and still measures exactly its pane at 80x24, 45x24 and
		// 30x10 (Task 3's acceptance). The key-handling block below then runs at
		// the smallest of them — a state, not a size, is what it asserts.
		assertRecapFits(t, m)

		// Key handling is the populated view's: the overlay opens over the
		// empty state and closes back into it, and Tab still returns to the log.
		m.Update(keyMsg('?'))
		if m.mode != modeHelp {
			t.Fatalf("`?` left the model in mode %v, want help", m.mode)
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
		if m.mode != modeLog || m.view != viewRecap {
			t.Fatalf("Esc closed the overlay into mode %v view %v, want the recap", m.mode, m.view)
		}
		if got := m.render(); !strings.Contains(got, recapEmptyHeading) {
			t.Errorf("the empty state did not come back after the overlay:\n%s", got)
		}
		m.Update(tabMsg())
		if m.view != viewLog {
			t.Fatalf("Tab left the model on view %v, want the log", m.view)
		}
	})

	t.Run("a zero-phase planning tree is not the empty state", func(t *testing.T) {
		m := switchTestModel(t, 24)
		m.recapParse = func() (gsd.Model, error) {
			// `.planning/` exists but declares nothing: the ordinary report
			// with zero phases, never the outside-a-project state.
			zero := gsd.Model{Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true}}
			zero.RecomputeTotals()
			return zero, nil
		}
		enterRecapView(t, m)

		frame := m.render()
		for _, want := range []string{render.RecapHeadingPosition, render.RecapHeadingPhases, render.RecapHeadingAttention} {
			if !strings.Contains(frame, want) {
				t.Errorf("the zero-phase frame lacks the %q heading:\n%s", want, frame)
			}
		}
		if strings.Contains(frame, recapEmptyHeading) {
			t.Errorf("a `.planning/` that exists rendered the outside-a-project state:\n%s", frame)
		}
		// The ordinary report is exactly its pane at every declared width too.
		assertRecapFits(t, m)
	})
}

// recapOutsideRoot returns a real, empty temporary directory that carries no
// `.planning/` at all: the outside-a-project state RECAP-05 names and the tree
// the empty golden is rendered over.
//
// It is created under a fixed directory name because the frame's breadcrumb
// band names the root the recap read, and a temp-directory accident there would
// make every golden rendered from it unstable between runs.
func recapOutsideRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "efx-next")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("create the outside root: %v", err)
	}
	return root
}

// recapFixtureRoot copies the repository's fixture tree — stored flat, because a
// second directory named `.planning/` inside this repository would be found by
// every tool that walks it for planning state — into a fresh temporary
// directory as `.planning/`, and returns that directory's path.
//
// The copy is what keeps the fixture read-only in the repository: the tree is
// only ever parsed where it was duplicated, so no test can write to package
// testdata.
func recapFixtureRoot(t *testing.T) string {
	t.Helper()
	root := recapOutsideRoot(t)
	if err := os.CopyFS(filepath.Join(root, ".planning"),
		os.DirFS(filepath.Join("testdata", "planning-fixture"))); err != nil {
		t.Fatalf("copy the recap fixture into %s: %v", root, err)
	}
	return root
}

// recapFixtureModel is the harness every recap golden in this phase is rendered
// through: the fixture is copied out of the repository and read by the real
// gsd.Parse, and the calling test fails if the parse errored or raised a single
// problem — "the fixture parses clean" is enforced here rather than by each
// caller remembering it, because a fixture that reports a problem is a wrong
// fixture and the fixture is what changes.
//
// The parse is installed as the model's own seam and lands through the same
// Update path the program uses, so the model on screen is the parsed one rather
// than a copy assembled beside it.
func recapFixtureModel(t *testing.T) (*model, gsd.Model) {
	t.Helper()
	parsed, err := gsd.Parse(recapFixtureRoot(t))
	if err != nil {
		t.Fatalf("parse the recap fixture: %v", err)
	}
	if len(parsed.Problems) != 0 {
		t.Fatalf("the recap fixture raised %d parse problems; the fixture is wrong and the fixture is what changes: %+v",
			len(parsed.Problems), parsed.Problems)
	}
	m := newTestModel(render.Profile{})
	m.width, m.height = 80, 24
	m.recapParse = func() (gsd.Model, error) { return parsed, nil }
	enterRecapView(t, m)
	return m, parsed
}

// renderRecapFrame is the single seam a recap golden's bytes come through: the
// model's window is set through the resize message a terminal sends, one frame
// is rendered, the frame is asserted to fit its pane exactly, and the frame is
// returned with its single trailing newline normalized away for goldenBytes to
// freeze.
func renderRecapFrame(t *testing.T, m *model, width, height int) string {
	t.Helper()
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	frame := strings.TrimSuffix(m.render(), "\n")
	assertFrameFits(t, frame, width, height)
	return frame
}

// TestRecapFixtureParses is the fixture's own proof: the tree is read by the
// real parser, carries exactly the two phases its ROADMAP names, and phase 1's
// declared counts come from its ROADMAP row while its artifact-derived counts
// come from the one plan file on disk — which is what makes the two sides
// disagree.
func TestRecapFixtureParses(t *testing.T) {
	_, parsed := recapFixtureModel(t)

	if got := len(parsed.Phases); got != 2 {
		t.Fatalf("the fixture parsed %d phases, want the two its ROADMAP names: %+v", got, parsed.Phases)
	}
	for i, want := range []string{"1", "2"} {
		if got := parsed.Phases[i].ID; got != want {
			t.Errorf("phase %d's canonical key is %q, want %q", i+1, got, want)
		}
	}

	// The declared side arrives through the ROADMAP's own Progress row…
	p1 := parsed.Phases[0]
	if p1.DeclaredComplete != 2 || p1.DeclaredPlans != 2 {
		t.Fatalf("phase 1's declared counts are %d/%d, want the 2/2 its Progress row writes",
			p1.DeclaredComplete, p1.DeclaredPlans)
	}
	// …and the derived side through the artifacts on disk, so the two pairs
	// really disagree (04-05's diverging case).
	if p1.PlanCount != 1 || p1.SummaryCount != 0 {
		t.Fatalf("phase 1's artifacts yield %d plans and %d summaries, want 1 and 0", p1.PlanCount, p1.SummaryCount)
	}
	if p1.Complete {
		t.Error("phase 1 reads complete, so its divergence would be vacuous")
	}
	// The helper refuses a fixture that raises a problem, so this line records
	// the rule rather than acting as a second guard.
	if parsed.Totals.Problems != 0 {
		t.Errorf("the parse reports %d problems: %+v", parsed.Totals.Problems, parsed.Problems)
	}
}

// TestGoldenRecapRoot freezes the populated root frame at 80x24: the sectioned
// report over the two-phase fixture, rendered from the real parse rather than
// from a hand-built model, and asserted to fit the narrower panes it soft-wraps
// into. The figure-level assertions stay out of this test on purpose — the
// fixture tree grows in Task 2, and the frozen bytes are where the figures
// live.
func TestGoldenRecapRoot(t *testing.T) {
	m, parsed := recapFixtureModel(t)
	got := renderRecapFrame(t, m, 80, 24)
	goldenBytes(t, "golden-recap-root-80x24", got, render.Profile{})

	// The frame is the report, not a placeholder: the three sections, both
	// phases, the fixture's breadcrumb and a problem-free parse clause.
	for _, want := range []string{
		render.RecapHeadingPosition,
		render.RecapHeadingPhases,
		render.RecapHeadingAttention,
		"Fixture Diverging",
		"Fixture Phase",
		"recap > efx-next",
		"parse problems: none",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the frozen root frame lacks %q:\n%s", want, got)
		}
	}
	if parsed.Project.Current == nil {
		t.Fatal("the fixture derives no current phase, so the root frame has no current glyph to pin")
	}
	// Every declared pane size, the two the golden is not frozen at included:
	// the body soft-wraps rather than being cut (D-04).
	assertRecapFits(t, m)
}

// TestGoldenRecapEmpty freezes RECAP-05's outside-a-project frame at 80x24: a
// root carrying no `.planning/` at all, read by the real parser, rendered
// through the same seam every other recap golden goes through. The in-process
// half of this state is TestRecapEmptyState's; the frozen bytes are what an
// in-process assertion cannot give — the frame's stability across runs.
func TestGoldenRecapEmpty(t *testing.T) {
	root := recapOutsideRoot(t)
	parsed, err := gsd.Parse(root)
	if err != nil {
		t.Fatalf("parse the outside root: %v", err)
	}
	if parsed.Project.HasPlanning {
		t.Fatal("the outside root reports a `.planning/`, so the empty state would never render")
	}
	if len(parsed.Problems) != 0 {
		t.Fatalf("the outside root raised %d problems: %+v", len(parsed.Problems), parsed.Problems)
	}
	m := newTestModel(render.Profile{})
	m.width, m.height = 80, 24
	m.recapParse = func() (gsd.Model, error) { return parsed, nil }
	enterRecapView(t, m)

	got := renderRecapFrame(t, m, 80, 24)
	goldenBytes(t, "golden-recap-empty-80x24", got, render.Profile{})
	if !strings.Contains(got, recapEmptyHeading) || !strings.Contains(got, "reads .planning/ROADMAP.md") {
		t.Errorf("the frozen frame is not the outside-a-project state:\n%s", got)
	}
	// Colour is the designed overlay, never the designed content: asserted here
	// as well as in goldenBytes, so a regeneration cannot write an escape byte
	// into the monochrome fixture unnoticed.
	if strings.ContainsRune(got, '\x1b') {
		t.Errorf("the frozen frame carries an ESC byte under the monochrome profile:\n%s", got)
	}
	// The same three pane sizes as every other recap frame: the body wraps.
	assertRecapFits(t, m)
}

// TestRecapFixtureFacts asserts the fixture's facts from the real parse — never
// from a hand-built model — so 04-02 and 04-05 inherit a tree whose claims are
// already proven rather than a tree they must re-check.
func TestRecapFixtureFacts(t *testing.T) {
	m, parsed := recapFixtureModel(t)

	if got := len(parsed.Phases); got != 2 {
		t.Fatalf("the fixture parsed %d phases, want the two its ROADMAP names", got)
	}
	p1, p2 := parsed.Phases[0], parsed.Phases[1]

	// The adjacency case (KPI-03): one phase carries all three attention facts
	// at once, asserted at the phase level — a project total alone could not
	// tell a real adjacency from three separate phases.
	if p2.Flags.HumanCheckpoints != 1 {
		t.Errorf("phase 2 counts %d human checkpoints, want 1 (its plan is autonomous: false)", p2.Flags.HumanCheckpoints)
	}
	if p2.Flags.VerificationFailures != 1 {
		t.Errorf("phase 2 counts %d verification failures, want 1 (its status is gaps_found)", p2.Flags.VerificationFailures)
	}
	if p2.Flags.BlockedUAT != 1 {
		t.Errorf("phase 2 counts %d blocked UAT items, want 1", p2.Flags.BlockedUAT)
	}
	if p2.Flags.UnknownValues != 0 {
		t.Errorf("phase 2 counts %d unrecognised values, want 0: the fixture is problem-free", p2.Flags.UnknownValues)
	}

	// The roll-up is the phases' figures summed, with no deduplication between
	// the three counts.
	var sum gsd.Flags
	for i := range parsed.Phases {
		sum.HumanCheckpoints += parsed.Phases[i].Flags.HumanCheckpoints
		sum.VerificationFailures += parsed.Phases[i].Flags.VerificationFailures
		sum.BlockedUAT += parsed.Phases[i].Flags.BlockedUAT
		sum.UnknownValues += parsed.Phases[i].Flags.UnknownValues
	}
	if parsed.Totals.Flags != sum {
		t.Errorf("the project roll-up %+v is not the phases' sum %+v", parsed.Totals.Flags, sum)
	}
	if parsed.Totals.Flags != p2.Flags {
		t.Errorf("the project roll-up is %+v, want phase 2's %+v: the fixture's other phase is quiet by design",
			parsed.Totals.Flags, p2.Flags)
	}

	// Both sides of the divergence rule live in this one tree (T-04-26). Phase 1
	// disagrees with its ROADMAP row, and the declared side arrives through the
	// ROADMAP's own Progress row rather than a hand-set field.
	if len(p1.Divergences) == 0 {
		t.Fatal("phase 1 reports no divergence, so the diverging side is missing from the fixture")
	}
	var counts *gsd.Divergence
	for i := range p1.Divergences {
		d := &p1.Divergences[i]
		if d.Source != ".planning/ROADMAP.md" {
			t.Errorf("phase 1's %s divergence names %q as its source, want the ROADMAP", d.Kind, d.Source)
		}
		if d.Subject != "1" {
			t.Errorf("phase 1's %s divergence is about %q, want the phase's own token", d.Kind, d.Subject)
		}
		if d.Kind == gsd.DivergenceCounts {
			counts = d
		}
	}
	if counts == nil {
		t.Fatalf("phase 1's divergences carry no counts entry: %+v", p1.Divergences)
	}
	if counts.DerivedDone != 0 || counts.DerivedTotal != 1 {
		t.Errorf("phase 1's derived pair is %d/%d, want the artifacts' 0/1", counts.DerivedDone, counts.DerivedTotal)
	}
	if counts.DeclaredDone != 2 || counts.DeclaredTotal != 2 {
		t.Errorf("phase 1's declared pair is %d/%d, want its ROADMAP row's 2/2", counts.DeclaredDone, counts.DeclaredTotal)
	}

	// Phase 2 is the agreeing side: its declared counts match its artifacts, so
	// the rule runs and reports nothing — a phase the rule never reached would
	// be unclassified rather than agreeing.
	if p2.DeclaredComplete != 0 || p2.DeclaredPlans != 1 {
		t.Fatalf("phase 2's declared counts are %d/%d, want the agreeing 0/1 its Progress row writes",
			p2.DeclaredComplete, p2.DeclaredPlans)
	}
	if p2.PlanCount != 1 || p2.SummaryCount != 0 {
		t.Fatalf("phase 2's artifacts yield %d plans and %d summaries, want 1 and 0", p2.PlanCount, p2.SummaryCount)
	}
	if len(p2.Divergences) != 0 {
		t.Errorf("phase 2 reports %d divergences, want none: its declared counts agree: %+v",
			len(p2.Divergences), p2.Divergences)
	}

	// The project-level divergence exists for the same reason phase 1's does:
	// STATE.md's declared counters disagree with the derived roll-up.
	subjects := map[string]bool{}
	for _, d := range parsed.Divergences {
		subjects[d.Subject] = true
		if d.Source != ".planning/STATE.md" {
			t.Errorf("the project %s divergence names %q as its source, want STATE.md", d.Subject, d.Source)
		}
	}
	for _, want := range []string{"phases", "plans"} {
		if !subjects[want] {
			t.Errorf("the fixture publishes no project-level %s divergence: %+v", want, parsed.Divergences)
		}
	}

	// Re-asserted after the second phase's artifacts: the whole fixture parses
	// with zero problems.
	if parsed.Totals.Problems != 0 {
		t.Errorf("the fixture reports %d problems: %+v", parsed.Totals.Problems, parsed.Problems)
	}

	// Provenance, the assertion that keeps this harness honest for the rest of
	// the phase: the frame a golden is frozen from must come from a real parse of
	// the fixture tree. A second parse, built here without the harness and read
	// through the same production seam, must render the same bytes — and those
	// bytes must be the ones on disk, so the chain runs from the frozen file back
	// to the parse.
	t.Run("the frozen root frame traces back to a real parse", func(t *testing.T) {
		harness := renderRecapFrame(t, m, 80, 24)

		parsedAgain, err := gsd.Parse(recapFixtureRoot(t))
		if err != nil {
			t.Fatalf("second parse of the fixture: %v", err)
		}
		if len(parsedAgain.Problems) != 0 {
			t.Fatalf("the second parse raised %d problems: %+v", len(parsedAgain.Problems), parsedAgain.Problems)
		}
		m2 := newTestModel(render.Profile{})
		m2.width, m2.height = 80, 24
		m2.recapParse = func() (gsd.Model, error) { return parsedAgain, nil }
		enterRecapView(t, m2)
		if again := renderRecapFrame(t, m2, 80, 24); again != harness {
			t.Fatalf("a second real parse of the fixture rendered different bytes, so the harness's model is not the parse:\n%s\n---\n%s",
				again, harness)
		}

		raw, err := os.ReadFile(filepath.Join("testdata", "golden-recap-root-80x24.golden"))
		if err != nil {
			t.Fatalf("read the root golden: %v", err)
		}
		if frozen := strings.TrimSuffix(string(raw), "\n"); frozen != harness {
			t.Fatalf("the frozen root frame is not what the fixture parses to:\n%s\n---\n%s", frozen, harness)
		}
	})
}
