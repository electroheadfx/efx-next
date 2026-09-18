package tui

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/electroheadfx/efx-next/internal/gsd"
	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/measured"
	"github.com/electroheadfx/efx-next/internal/render"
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

// stubPlanningSource is the in-process planning source: it registers nothing,
// parses nothing and posts nothing — Run, Force and Close only record that the
// model drove them — so a test controls the lifetime's shape and lands every
// parse message itself. The source's real behaviour is covered against a real
// tree by TestRecapSource and end to end by TestRecapPTY; the newFollower seam
// is the precedent for stubbing this one.
type stubPlanningSource struct {
	parse func() (gsd.Model, error)
	gen   int
	emit  func(tea.Msg)

	mu     sync.Mutex
	runs   int
	forces int
	closes int
}

func (s *stubPlanningSource) Run() {
	s.mu.Lock()
	s.runs++
	s.mu.Unlock()
}

func (s *stubPlanningSource) Force() {
	s.mu.Lock()
	s.forces++
	s.mu.Unlock()
}

func (s *stubPlanningSource) Close() error {
	s.mu.Lock()
	s.closes++
	s.mu.Unlock()
	return nil
}

// counts reports the three calls the model has driven the stub through.
func (s *stubPlanningSource) counts() (runs, forces, closes int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runs, s.forces, s.closes
}

// installStubSource replaces the model's source constructor with the stub, so
// entering the recap drives a source that touches no filesystem. The parse seam
// the model hands it is still the model's own, so landRecapParse lands exactly
// what the production source would have parsed.
func installStubSource(m *model) *stubPlanningSource {
	stub := &stubPlanningSource{}
	m.newPlanningSource = func(root string, parse func() (gsd.Model, error), gen int, emit func(tea.Msg)) (planningSource, error) {
		stub.parse, stub.gen, stub.emit = parse, gen, emit
		return stub, nil
	}
	return stub
}

// enterRecapView drives one Tab and runs the source command it returns, then
// lands the parse that source's opening read would have produced. Both halves
// stay on the test's own goroutine — the command's message is fed back through
// Update and the parse is delivered through the model's own seam — so no
// channel and no second goroutine is involved.
func enterRecapView(t *testing.T, m *model) {
	t.Helper()
	_, cmd := m.Update(tabMsg())
	if m.view != viewRecap {
		t.Fatalf("Tab left the model on view %v, want the recap", m.view)
	}
	if cmd == nil {
		t.Fatal("entering the recap returned no source command")
	}
	// The entry carries two commands — the parse and the measured refresh — so
	// the batch is expanded the way the runtime expands it. A failed
	// registration surfaces from inside it as a planningWatchErrMsg, which is
	// landed like any other message.
	runCmdTree(t, m, cmd)
	// The refresh's artifact is dropped before the parse lands, never after: the
	// parse's own publish is the one that composes the fixture's body, and the
	// measured rows are strings the composer has already written by then.
	discardRefreshArtifact(t, m)
	landRecapParse(t, m)
}

// discardRefreshArtifact drops the measured failure the entry's own refresh
// leaves on every harness model, and it exists because of one fact about the
// fixture: its root is either a path that does not exist (testProjectRoot) or a
// copied `.planning/` tree with no repository around it, so both traversals the
// entry dispatches fail by construction. Before the failure was stated on a row
// that artifact was invisible; now it would put the harness's own root into
// every golden — the cold ones would render `git: refresh failed` where A-05-11's
// pre-measurement shape is what they freeze, and the measured ones would carry a
// clause no test planted.
//
// The failure rendering is not left untested by the drop: those tests plant the
// error on the model and assert the row, which is the shape the rows' contracts
// deserve anyway — a fixture that failed to reach a repository would be asserting
// the harness, not the rule. Dropping it here is what keeps every other test
// reading the state it actually built, and the recompose makes the section's rows
// the ones a cold model has.
func discardRefreshArtifact(t *testing.T, m *model) {
	t.Helper()
	m.measured.err, m.measured.locErr = nil, nil
	// The rows are recomposed and the body is deliberately not rebuilt: the
	// landing parse republishes the body a moment later, and a second publish
	// after the cursor has been placed would re-follow a row taller than the band
	// back to its head — the follow's two rules are mutually unsatisfiable for
	// such a row (recapFollowFocused), so a republish is not idempotent there.
	m.refreshMeasuredAges(m.now())
}

// landRecapParse delivers one parse through the model's parse seam — the
// planningMsg a running source would post when its parse lands, stamped with
// the current epoch so the epoch guard lets it through.
func landRecapParse(t *testing.T, m *model) {
	t.Helper()
	if m.recapParse == nil {
		t.Fatal("the model carries no recap parse seam")
	}
	fixture, err := m.recapParse()
	m.Update(planningMsg{gen: m.planningGen, model: fixture, err: err})
	if !m.recap.valid && err == nil {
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
	installStubSource(m)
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
		for _, want := range []string{render.RecapHeadingPosition, render.RecapHeadingPhases, render.RecapHeadingWarming} {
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
			render.RecapBullet + " blocker: one blocker",
		} {
			if !strings.Contains(frame, want) {
				t.Errorf("the recap frame lacks %q:\n%s", want, frame)
			}
		}
		// The breadcrumb band names the view and the project; the log's pan
		// counter is nowhere in a view that cannot pan (D-04).
		if !strings.Contains(frame, "OpenGSD-core > efx-next") {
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
		if !strings.Contains(helpFrame, "OpenGSD-core > efx-next") {
			t.Errorf("the overlay left the recap view:\n%s", helpFrame)
		}
		// The overlay lists the recap's own keys: the focus cycle and the way out
		// are named — Tab walks the blocks now, so Esc is the recap's leaving key
		// and the ladder's own words are the overlay's — and the log's search
		// grammar, which documents a key the recap does not honour, is not
		// (D-08).
		for _, want := range []string{"tab", "next block", "esc", "back"} {
			if !strings.Contains(helpFrame, want) {
				t.Errorf("the overlay did not render the recap's own groups, missing %q:\n%s", want, helpFrame)
			}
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

		// Back to the log: Esc is the leaving key now — Tab walks the focus cycle
		// inside the recap — and it runs the view's own teardown, so the counter
		// returns and neither the cursor nor the applied filter moved; and back
		// again into the recap's report, not its loading line.
		if _, cmd := m.Update(escMsg()); cmd != nil {
			t.Error("returning to the log started a parse")
		}
		if m.view != viewLog {
			t.Fatalf("Esc left the model on view %v, want the log", m.view)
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
			t.Fatalf("re-entering left the model on view %v, want the recap", m.view)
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
		// the root (D-06). The band is a block's now, so the walk hands the
		// keyboard to the block that overflows and takes the movement key's
		// documented path past that block's cursor path (B-1, WINDOWS #36);
		// which block it is is the layout's business, so the place is read from
		// the block that scrolled.
		wantRecapOffset := scrollRecapBand(t, m)
		scrolled := m.recap.focus
		if wantRecapOffset == 0 {
			t.Fatal("the recap body did not scroll, so the re-entry assertion would be vacuous")
		}
		assertFrameFits(t, m.render(), 80, 8)

		m.Update(escMsg())
		if m.view != viewLog {
			t.Fatalf("Esc left the model on view %v, want the log", m.view)
		}
		if m.cursor != wantCursor || m.vp.YOffset() != wantOffset || m.filterMarker != wantMarker {
			t.Errorf("the log changed across the switch: cursor %d->%d, offset %d->%d, filter %q->%q",
				wantCursor, m.cursor, wantOffset, m.vp.YOffset(), wantMarker, m.filterMarker)
		}

		m.Update(tabMsg())
		if m.view != viewRecap {
			t.Fatalf("the re-entry left the model on view %v, want the recap", m.view)
		}
		if got := blockOffset(m, scrolled); got != wantRecapOffset {
			t.Errorf("the %q block was reset on re-entry: offset %d, want %d", scrolled, got, wantRecapOffset)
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
		for _, absent := range []string{render.RecapHeadingPosition, render.RecapHeadingPhases, render.RecapHeadingWarming} {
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
		// empty state and closes back into it. The focus cycle is inert here — a
		// state page draws no block, so there is nothing for Tab to move — and
		// Esc is the way out, exactly as it is on a populated root (rule 11).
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
		if m.view != viewRecap {
			t.Fatalf("Tab left the model on view %v, want the recap: a state page has no block to focus", m.view)
		}
		m.Update(escMsg())
		if m.view != viewLog {
			t.Fatalf("Esc left the model on view %v, want the log", m.view)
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
		for _, want := range []string{render.RecapHeadingPosition, render.RecapHeadingPhases, render.RecapHeadingWarming} {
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
	_, parsed := parseRecapFixture(t)
	return renderRecapModel(t, parsed), parsed
}

// parseRecapFixture is the fixture's one read: the copy is made and parsed, and
// the test fails if the parse errored or raised a single problem. The root comes
// back with the parse so a caller that has to put something beside the tree —
// the configuration the run keys are derived from — puts it in the copy that was
// read, and the two cannot end up describing different projects.
func parseRecapFixture(t *testing.T) (string, gsd.Model) {
	t.Helper()
	root := recapFixtureRoot(t)
	parsed, err := gsd.Parse(root)
	if err != nil {
		t.Fatalf("parse the recap fixture: %v", err)
	}
	if len(parsed.Problems) != 0 {
		t.Fatalf("the recap fixture raised %d parse problems; the fixture is wrong and the fixture is what changes: %+v",
			len(parsed.Problems), parsed.Problems)
	}
	return root, parsed
}

// renderRecapModel is the harness's model over an already-parsed tree: the same
// wiring recapFixtureModel uses, without the parse, so a test can render a
// variant of the parse beside it — the model seam through which the annotation
// pair and the zero-total case are produced.
//
// The models built here carry no measured state: a measurement is not a parse,
// it has not landed in this model, and the fixture is a copied `.planning/`
// tree with no repository around it to measure. Every figure the frame derives
// from planning files is therefore present and the Measured section is exactly
// its heading — which is A-05-11's pre-measurement shape, and the shape the
// root golden freezes. A test that needs the other shape asks for it by name,
// through measuredFixtureModel, so the two frames can be read as a pair and the
// difference between them is the whole of what a measurement adds.
func renderRecapModel(t *testing.T, mdl gsd.Model) *model {
	t.Helper()
	return renderRecapModelProfile(t, mdl, render.Profile{})
}

// renderRecapModelProfile is renderRecapModel at a caller-chosen colour
// profile. The profile is a seam rather than a constant because the measured
// section's provenance mark has to survive both paths: the monochrome one,
// where the mark cannot spend colour, and the coloured one, where an escape
// sequence must not become the mark.
func renderRecapModelProfile(t *testing.T, mdl gsd.Model, profile render.Profile) *model {
	t.Helper()
	m := newTestModel(profile)
	m.width, m.height = 80, 24
	installStubSource(m)
	m.recapParse = func() (gsd.Model, error) { return mdl, nil }
	enterRecapView(t, m)
	return m
}

// measuredFixtureModel is the warmed fixture: the fixture tree, read by the real
// parser under the harness's own guard, rendered through the harness's model at
// a caller-chosen profile, with both measured figures attached.
//
// It is the same fixture with a measured state attached rather than a second
// fixture, so the difference between the measured frames and the cold ones is
// exactly the Measured section. That is what makes the pair reviewable: the
// figures are planted — for the reason plantedGitState documents — and
// everything around them is the parse the root golden already freezes. The two
// figures are attached together, at the one place, so no frame the section is
// asserted on can carry one figure and not the other.
func measuredFixtureModel(t *testing.T, profile render.Profile) *model {
	t.Helper()
	_, parsed := recapFixtureModel(t)
	return withMeasuredLoc(withMeasuredGit(renderRecapModelProfile(t, parsed, profile)))
}

// configuredFixtureModel is the fixture tree carrying a configuration: the
// model whose recap is a parsed report and whose key map was derived from a
// file. It is what the three-surface assertions need, because an absence can
// only be asserted on a surface that could have carried the entry — the ladder
// and the overlay are functions of the key map and the measured section is a
// page of a parsed recap.
//
// The configuration is written into the copy the parse read, so the commands the
// model would run and the project it reports on are one directory; the model
// itself is built by the production constructor, so the map under test is the
// map the interface would have.
func configuredFixtureModel(t *testing.T, body string) *model {
	t.Helper()
	root, parsed := parseRecapFixture(t)
	m := configuredModelOver(t, root, body)
	m.width, m.height = 80, 24
	installStubSource(m)
	m.recapParse = func() (gsd.Model, error) { return parsed, nil }
	enterRecapView(t, m)
	return m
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
// frozen bytes are where the figures live.
//
// The frame is the pre-measurement one, and freezes A-05-11's shape: the
// Measured section is present as its heading with nothing under it, because a
// section that appeared and vanished as measurements landed would make the
// report's layout depend on timing. The measured shape is frozen beside it, at
// the same pane size, by TestGoldenRecapMeasured — so the diff between the two
// goldens is the whole of what a measurement adds to the frame.
func TestGoldenRecapRoot(t *testing.T) {
	m, parsed := recapFixtureModel(t)
	got := renderRecapFrame(t, m, 80, 24)
	goldenBytes(t, "golden-recap-root-80x24", got, render.Profile{})

	// The frame is the report, not a placeholder: the three sections, both
	// phases, the fixture's breadcrumb and a problem-free parse clause.
	for _, want := range []string{
		render.RecapHeadingPosition,
		render.RecapHeadingPhases,
		render.RecapHeadingWarming,
		"Fixture Diverging",
		"Fixture Phase",
		"OpenGSD-core > efx-next",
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

// TestGoldenRecapMeasured freezes the populated Measured section at the two
// tiers the phase's frames are held at: the same fixture parse the root golden
// renders, warmed with both measured figures, so the pair of goldens is a pair
// of states of one frame and the diff between them is the whole of what a
// measurement adds (T-05-25's assertion, read at byte resolution rather than
// through a substring).
//
// The 45x24 tier is the one that earns its bytes: it is the narrow pane where
// the figures, the provenance mark and the omissions clause have to coexist, and
// it is where a phrase that reads well at 80 columns becomes a sentence broken
// over two lines. Both frames must satisfy the three-tier fit contract and carry
// no ESC byte under the monochrome profile, which is what makes the marker's
// legibility without colour a frozen fact rather than a claim.
//
// The narrow tier's window is shorter than the block: the 22-row band gives the
// KPI block the design's four rows, so the frame the level opens on carries the
// code figure and the head of its clause while the git figure sits below inside
// the same block, reached by the block's own scroll. That reach is the block
// grammar's own — the band that runs out of room scrolls under the reader's key
// rather than dropping its rows — and it is asserted here where it is exercised,
// with B-1's shape-independent proof living in TestRecapRootReachability. Both
// cases freeze what the level opens on.
//
// The 45x24 bytes are the same frame before and after the separator the figure
// groups used to spend between them: the block's window is its first two drawn
// lines and the separator was the fourth, so design round 2's abutment left this
// tier's golden byte-identical while it moved the 80x24 pair. The case keeps
// freezing the frame it froze, because the window is the frame's and not the
// block's.
func TestGoldenRecapMeasured(t *testing.T) {
	// The two figures are planted rather than measured for plantedGitState's
	// reason — the fixture is a copied `.planning/` tree with no repository
	// around it — and the instants are the shared fixed clock's, so the ages in
	// the frozen bytes are stable across runs and across machines.
	for _, tc := range []struct {
		name string
		w, h int
		// presses is how many down presses the case drives from the level's
		// opening cursor. Both cases freeze the opening frame, so it is zero for
		// both; the plumbing stays because a case that needs a walk to reach its
		// frame is a case this table can express without a second loop.
		presses int
		want    []string
		// scrollTo is a fragment the block's own scroll has to bring into the
		// frame when the tier's window is shorter than the block, or "" when the
		// opening window already carries everything the case names.
		scrollTo string
	}{
		{
			name: "golden-recap-measured-80x24", w: 80, h: 24,
			want: []string{
				recapMeasuredHeading,
				"loc 1,240 code · 318 comment · 96 blank",
				"git: 3 modified · 2 untracked · 1 conflict",
				// The mark is on the figure's clause, under the figure it belongs
				// to. The clause is wider than the block's interior at this tier,
				// so the frame carries it as the two lines the wrap made of it —
				// the sentence itself is asserted joined, below.
				measuredMarker + " · left out: 1 excluded,",
				"1 unresolved · 1 minute ago",
			},
		},
		{
			name: "golden-recap-measured-45x24", w: 45, h: 24,
			want: []string{
				recapMeasuredHeading,
				// The block grammar at the narrow tier: the figure on a line of
				// its own, wrapped where the pane ends, and the mark on the clause
				// line beneath it — which is as far as the block's four rows reach.
				"loc 1,240 code · 318 comment · 96 blank",
				measuredMarker + " · left out: 1 excluded,",
			},
			// The figure the window ends above, reached inside the block: the
			// walk below brings it up rather than the assertion dropping it.
			scrollTo: "git: 3 modified",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := measuredFixtureModel(t, render.Profile{})
			for range tc.presses {
				pressKey(m, keyMsg('j'))
			}
			got := renderRecapFrame(t, m, tc.w, tc.h)
			goldenBytes(t, tc.name, got, render.Profile{})

			// The block is in the frozen frame and it leads it: a golden of a
			// frame the block had scrolled off, or of one with the planning
			// sections above it, would freeze the very thing this test exists to
			// prove the opposite of.
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("the frozen frame lacks %q:\n%s", want, got)
				}
			}
			if strings.ContainsRune(got, '\x1b') {
				t.Errorf("the measured frame carries an ESC byte under the monochrome profile:\n%s", got)
			}
			// A tier whose window ends above a figure the case names: the reader
			// Tabs to the block and presses a down key, and the fragment arrives in
			// the frame — the fall-through that scrolls the focused block rather
			// than the cursor (B-1, WINDOWS #36). The walk is bounded by the block's
			// own row count, so a scroll that never arrives fails here.
			if tc.scrollTo != "" {
				focusBlock(t, m, recapBlockKPI)
				reached := strings.Contains(got, tc.scrollTo)
				for range len(m.recapKPIRows()) + 1 {
					if reached {
						break
					}
					pressKey(m, keyMsg('j'))
					reached = strings.Contains(strings.TrimSuffix(m.render(), "\n"), tc.scrollTo)
				}
				if !reached {
					t.Errorf("the %q block never scrolled %q into the %dx%d frame:\n%s",
						recapBlockKPI, tc.scrollTo, tc.w, tc.h, strings.TrimSuffix(m.render(), "\n"))
				}
			}
			// The block opens on its first figure: the heading is the block's own
			// title now, drawn in its top rule and never among its rows, so nothing
			// above the code figure spends a line on a word the border already
			// carries (recapRootPage).
			rows := m.recapKPIRows()
			if first := stripSGR(rowTexts(rows)[0]); !strings.Contains(first, "loc 1,240 code") {
				t.Errorf("the block opens on %q, want the code figure at its head", first)
			}

			// The block's shape, pinned as structure rather than as a line count:
			// one group per figure, loc before git, and the groups abutting —
			// design round 2 reclaimed the blank row the block used to spend
			// between them, so the row above the git figure is the code figure's
			// own last line and no group is separated from its predecessor by an
			// unspent row. How many lines a group takes is the pane's business —
			// at 45 cells both clauses wrap — so the pins are the groups' order
			// and their adjacency, never the block's height.
			locAt, gitAt := measuredCardAt(t, rows, "loc 1,240 code"), measuredCardAt(t, rows, "git: 3 modified")
			if locAt >= gitAt {
				t.Errorf("the git figure opens before the code figure, want the code figure first:\n%q", rowTexts(rows))
			}
			if gap := strings.TrimSpace(stripSGR(rowTexts(rows)[gitAt-1])); gap == "" {
				t.Errorf("the row above the git figure is blank, want the code group's own last line abutting it:\n%q", rowTexts(rows))
			}
			// And the reason it abuts: the block's rows are exactly its groups
			// concatenated, so there is no row anywhere in the block that no
			// group owns. The grouping is the boundary and the composer adds
			// nothing to draw it.
			owned := 0
			for _, group := range m.recapKPIGroups() {
				owned += len(group)
			}
			if owned != len(rows) {
				t.Errorf("the block drew %d rows where its groups hold %d: %d row(s) belong to no group",
					len(rows), owned, len(rows)-owned)
			}
			// The block is borderless inside: the block's own rule is the one
			// border, and a row opening a second one would draw the card the
			// design removed back inside the titled block.
			for i, text := range rowTexts(rows) {
				if plain := stripSGR(text); strings.HasPrefix(plain, render.BoxTopLeft) || strings.HasPrefix(plain, render.BoxVertical) {
					t.Errorf("the block's row %d opens a border of its own: %q", i, plain)
				}
			}

			// The figures and their qualifications survive the block whole. The
			// group's lines are read joined with the single space the wrap broke them
			// at, so the property is "the figure and its clause are all there" rather
			// than "the wrap fell where this test guessed": at 80 cells each clause is
			// one line, at 45 each is two, and both tiers carry the same words.
			locCard := strings.Join(measuredCardLines(t, m, rows, "loc 1,240 code"), " ")
			gitCard := strings.Join(measuredCardLines(t, m, rows, "git: 3 modified"), " ")
			for _, want := range []struct {
				card string
				text string
				line string
			}{
				{locCard, "loc 1,240 code · 318 comment · 96 blank", "the code card's figure"},
				{locCard, "left out: 1 excluded, 1 unresolved", "the code card's shortfall"},
				{locCard, measuredMarker, "the code card's provenance mark"},
				{gitCard, "git: 3 modified · 2 untracked · 1 conflict", "the git card's figure"},
				{gitCard, measuredMarker, "the git card's provenance mark"},
			} {
				if !strings.Contains(want.card, want.text) {
					t.Errorf("%s does not survive the card whole: %q", want.line, want.card)
				}
			}

			// The block is built from the stored rows, and the split the card draws is
			// theirs: the figure alone on the first line, its qualifications beneath —
			// the one shape that holds at every width, since the wrap moves the drawn
			// lines and never the stored ones (measuredFigureRows).
			for _, want := range []struct{ stored, figure, name string }{
				{m.measured.locRow, "loc 1,240 code · 318 comment · 96 blank", "the code card"},
				{m.measured.gitRow, "git: 3 modified · 2 untracked · 1 conflict", "the git card"},
			} {
				figure, clauses, ok := strings.Cut(want.stored, "\n")
				if !ok || figure != want.figure {
					t.Fatalf("%s's stored row is %q, want the figure %q alone on its first line",
						want.name, want.stored, want.figure)
				}
				if !strings.Contains(clauses, measuredMarker) {
					t.Errorf("%s's stored qualifications lost the provenance mark: %q", want.name, clauses)
				}
			}

			// Every declared tier, the two the frame is not frozen at included.
			assertKPIFrameFits(t, m)
		})
	}
}

// recapRootPath is the premise every reachability leg shares: the measured
// fixture carries no configuration, so the root's cursor path is exactly its
// phases — nothing selectable sits beside the measured rows, and the movement
// key's fall-through to the band is the only path past them. It fails the test
// rather than returning a shorter path, because a path of another shape means
// the fixture moved, not the rule.
func recapRootPath(t *testing.T, m *model) []string {
	t.Helper()
	ids := m.recapSelectableIDs(m.recapBody())
	phases := m.recap.model.Phases
	if len(ids) != len(phases) {
		t.Fatalf("the root's cursor path is %q, want the fixture's %d phases: a configured command row would make this walk prove something else",
			ids, len(phases))
	}
	for i := range phases {
		if ids[i] != phases[i].ID {
			t.Fatalf("the root's cursor path is %q, want the fixture's phase ids", ids)
		}
	}
	return ids
}

// frameCarriesRow reports whether the frame the model renders right now shows
// the row that carries id.
//
// The needle is the row's own text with the two cells the cursor marker replaces
// removed — so it reads the same whether the row is selected or not — cut to the
// cells that fit on the row's first wrapped line: the viewport wraps by cells,
// so a row's opening cells are on screen whenever any of the row is, and the
// fragment cannot be split by the wrap the way an arbitrarily placed substring
// could. It is read against the frame rather than against the offset because the
// frame is what the reader sees, and because a containment the row's own text
// earns cannot be satisfied by a neighbouring row that merely looks like it.
func frameCarriesRow(t *testing.T, m *model, frame, id string) bool {
	t.Helper()
	block, ok := m.recapFocusedBlock()
	if !ok {
		t.Fatalf("no drawn block carries the keyboard, so there is no row list to read %q from", id)
	}
	index := recapRowIndex(block.spec.rows, id)
	if index < 0 {
		t.Fatalf("the focused %q block carries no row with id %q", block.spec.id, id)
	}
	// The block's wrap is a cell count, so the first `interior` cells of the row
	// are the row's first wrapped line; the marker takes its two opening cells.
	body := m.recapMarkerText(block.spec.rows[index].text)
	if cut := max(1, block.w-render.BoxInset) - 2; cut > 0 && ansi.StringWidth(body) > cut {
		body = ansi.Cut(body, 0, cut)
	}
	body = strings.TrimRight(body, " ")
	if body == "" {
		return false
	}
	return strings.Contains(frame, body)
}

// walkKeepsRowsInFrame is the walk's own leg, run at a caller's pane: the level
// opens on the first row of its path, each movement key steps to the next one,
// and every selectable row is inside the frame the walk passed through. It is
// B-1's reach, asserted at the pane the caller is asserting it for — 45x24,
// where the single column stacks, and 80x24, where the root folds.
//
// The assertions are on the frame rather than on the offset alone, because the
// frame is what the reader sees and the offset is only the mechanism that gets
// them there.
func walkKeepsRowsInFrame(t *testing.T, m *model, width, height int) {
	t.Helper()
	ids := recapRootPath(t, m)

	seen := make(map[string]bool, len(ids))
	record := func() {
		frame := renderRecapFrame(t, m, width, height)
		for _, id := range ids {
			if frameCarriesRow(t, m, frame, id) {
				seen[id] = true
			}
		}
	}

	// The walk is the user's: the level opens on the first row of the path and
	// the movement key steps to each next one, the frame read after every press.
	if got := m.recapResolved(m.recapBody()); got != ids[0] {
		t.Fatalf("the root opens on %q, want the first row of the path %q", got, ids[0])
	}
	record()
	for _, id := range ids[1:] {
		pressKey(m, keyMsg('j'))
		if got := m.recapResolved(m.recapBody()); got != id {
			t.Fatalf("the press left the cursor on %q, want %q", got, id)
		}
		record()
	}

	for _, id := range ids {
		if !seen[id] {
			t.Errorf("the row %q never entered the frame during the walk:\n%s", id, m.render())
		}
	}
}

// TestRecapRootReachability is B-1's proof at the surface the defect names: at
// 45x24, in the measured fixture with no configuration — so no command row sits
// beside the measured rows and the cursor's path is the level's own — the walk
// down that path keeps every selectable row in the frame, and the movement key
// past the path's end scrolls the band (WINDOWS #36). The assertions are written
// on the frame rather than on the offset alone, because the frame is what the
// reader sees and the offset is only the mechanism that gets them there.
//
// The reach is asserted shape-independently — the walk and the frame, never a
// row index — because the section's shape is the reader's question, not the
// fixture's: where the measured figures sit may move, while a selectable row the
// reader can put the cursor on and not see is a defect at any shape.
//
// Its four legs pin the whole rule rather than the one direction the defect
// names: the walk's reach, the one-owner split (a press either moves the cursor
// or scrolls the band, never both — Pitfall 8), the stored offset that survives
// a re-publish (D-06), and the degenerate body with nothing below the path at
// all, where every press must stay reversible and leave the frame untouched.
func TestRecapRootReachability(t *testing.T) {
	const (
		width  = 45
		height = 24
		// The fragment the fall-through assertions read: short enough to survive
		// the 45-cell wrap, so it is present whichever wrapped line of the row the
		// band happens to show.
		gitFragment = "git: 3 modified"
	)

	t.Run("the cursor's whole walk keeps every selectable row in the frame", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		walkKeepsRowsInFrame(t, m, width, height)
	})

	// The walk re-run on the joined frame: the reach is the defect's own
	// property, so the folded root has to keep it — the cursor's path is the
	// left column's phase rows and the band is where the reader meets them, with
	// the right column's cells sharing every row they land on.
	t.Run("the same walk holds on the joined frame at 80x24", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		walkKeepsRowsInFrame(t, m, 80, 24)
	})

	t.Run("a press either moves the cursor or scrolls the band, never both", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		ids := recapRootPath(t, m)
		renderRecapFrame(t, m, width, height)

		// The cursor's own press: the selection moves and no block's band does.
		// The keyboard opens in the Phases block, which is the block the cursor's
		// path belongs to.
		stepTo(t, m, ids[0])
		offsets := blockOffsets(m)
		pressKey(m, keyMsg('j'))
		if got := m.recapResolved(m.recapCursorRows()); got != ids[1] {
			t.Fatalf("the press left the selection on %q, want %q", got, ids[1])
		}
		assertOffsetsUnmoved(t, m, offsets)

		// The press the cursor cannot consume: the keyboard walks to the block
		// that carries no selectable row, so there is nothing for the cursor to
		// move to and the focused block's own band takes the key instead — the
		// block and not its neighbour, which is what the snapshot around it says
		// (B-1, WINDOWS #36).
		focusBlock(t, m, recapBlockKPI)
		if inBlock := m.recapSelectableIDs(m.recapCursorRows()); len(inBlock) > 0 {
			t.Fatalf("the %q block carries the cursor path %q, so the fall-through leg would be testing the cursor",
				recapBlockKPI, inBlock)
		}
		offsets = blockOffsets(m)
		pressKey(m, keyMsg('j'))
		if got := blockOffset(m, recapBlockKPI); got != offsets[recapBlockKPI]+1 {
			t.Errorf("the press inside the %q block left its offset at %d, want %d",
				recapBlockKPI, got, offsets[recapBlockKPI]+1)
		}
		for id, off := range offsets {
			if id == recapBlockKPI {
				continue
			}
			if got := blockOffset(m, id); got != off {
				t.Errorf("the press scrolled the %q block as well: offset %d -> %d", id, off, got)
			}
		}
	})

	t.Run("the scrolled offset survives a re-publish", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		renderRecapFrame(t, m, width, height)
		scrolled := scrollRecapBand(t, m)
		id := m.recap.focus
		if scrolled == 0 {
			t.Fatalf("the fall-through left the block at its top, so there is no scroll to preserve")
		}
		frame := strings.TrimSuffix(m.render(), "\n")

		// The same window message a terminal sends on a resize reaches syncBody,
		// which re-publishes the page and re-applies every block's stored place:
		// the fall-through stores its block's scroll exactly as a level stores
		// its own, so the reader keeps their place (D-06).
		m.Update(tea.WindowSizeMsg{Width: width, Height: height})
		if got := blockOffset(m, id); got != scrolled {
			t.Errorf("the re-publish left the %q block at %d, want the scrolled %d", id, got, scrolled)
		}
		if after := strings.TrimSuffix(m.render(), "\n"); after != frame {
			t.Errorf("the re-publish changed the frame; a same-size window message must redraw it unaltered:\nbefore:\n%s\nafter:\n%s", frame, after)
		}
	})

	t.Run("a body with nothing below the path is reversible and frame-identical", func(t *testing.T) {
		// The same fixture with no measured figure planted: the section is its
		// heading alone, so the keys have nothing below the cursor's path to
		// scroll to. The presses must still be reversible — the ring of eight
		// down keys past the end and eight up keys returns cursor and offset to
		// where they started — and the frame must come back byte-identical.
		m, _ := recapFixtureModel(t)
		before := renderRecapFrame(t, m, width, height)
		offset := levelOffset(m)
		for range 8 {
			pressKey(m, keyMsg('j'))
		}
		for range 8 {
			pressKey(m, keyMsg('k'))
		}
		if got := levelOffset(m); got != offset {
			t.Errorf("the walk left the offset at %d, want the %d it started from", got, offset)
		}
		if after := strings.TrimSuffix(m.render(), "\n"); after != before {
			t.Errorf("the walk changed the frame; equal down and up presses must be reversible:\nbefore:\n%s\nafter:\n%s", before, after)
		}
	})
}

// cellOf is the frame row that carries needle and the cell column needle opens
// at: the reader's own question — where does this start — read back out of the
// frame's own bytes, so a column's alignment is asserted where it is drawn. The
// needle is matched against the SGR-stripped row, so the same call reads the
// frame under either profile. It fails the test rather than returning a default,
// because a frame that lost the needle is not a frame whose columns line up.
func cellOf(t *testing.T, frame, needle string) (row, cell int) {
	t.Helper()
	for i, line := range strings.Split(frame, "\n") {
		plain := stripSGR(line)
		if at := strings.Index(plain, needle); at >= 0 {
			return i, ansi.StringWidth(plain[:at])
		}
	}
	t.Fatalf("the frame carries no row with %q:\n%s", needle, frame)
	return -1, -1
}

// placedBlock returns the block the standing placement draws under id, failing
// the test when the page drew none: every leg that reads a block's geometry is
// asserting something about a block the reader can see, and a leg that silently
// read the zero block would assert it about nothing.
func placedBlock(t *testing.T, m *model, id string) recapPlacedBlock {
	t.Helper()
	return placedBlockOf(t, m.recap.placement, id)
}

// placedBlockOf is placedBlock against a placement a leg holds itself rather
// than the standing one: a test that places a page at a size the model does not
// stand at reads the geometry off the placement it asked for.
func placedBlockOf(t *testing.T, pl recapPlacement, id string) recapPlacedBlock {
	t.Helper()
	for i := range pl.blocks {
		if pl.blocks[i].spec.id == id {
			return pl.blocks[i]
		}
	}
	t.Fatalf("the page draws no %q block; it draws %v", id, placedIDs(pl))
	return recapPlacedBlock{}
}

// placedIDs names the blocks a placement draws, in the placement's own order.
func placedIDs(pl recapPlacement) []string {
	ids := make([]string, 0, len(pl.blocks))
	for i := range pl.blocks {
		ids = append(ids, pl.blocks[i].spec.id)
	}
	return ids
}

// placedColumnCount is the number of columns a placement joined: the distinct
// cells its drawn blocks start at, which is the composer's own reading of the
// layout rather than a second copy of the fold rule.
func placedColumnCount(pl recapPlacement) int {
	return len(recapPlacedColumns(pl.blocks))
}

// bandRow is the composed-frame row a placement's y lands on: the page's head
// rows and its card lines are drawn above the block band, so a block's y counts
// inside the band and the frame's own row is that offset below.
func bandRow(pl recapPlacement, y int) int { return len(pl.head) + len(pl.cards) + y }

// blockMarkerCells counts the cursor markers a drawn block's own lines carry:
// the two cells the marker spends, read at the block's own first cell from the
// composed frame — the exact cells recapReplaceRail rewrites — so the count
// reports on the drawn line rather than on a second marker pass written beside
// it. It counts over the block's whole box, rules included, because the claim
// is “on the selected row and nowhere else”, not “somewhere in the block”.
func blockMarkerCells(m *model, block recapPlacedBlock) int {
	marked := 0
	for line := 0; line < block.h; line++ {
		row := bandRow(m.recap.placement, block.y+line)
		if row < 0 || row >= len(m.recap.frame) {
			continue
		}
		if stripSGR(ansi.Cut(m.recap.frame[row], block.x, block.x+2)) == gutterMarker+" " {
			marked++
		}
	}
	return marked
}

// titleInset is the cells a block spends before its title's first glyph: the
// corner, the rule cell and the space BoxTitled opens the text with. A block's
// title is inside its top rule, so a test asking where a title opens is asking
// for the block's own cell plus this inset — and asking it this way keeps the
// two from drifting when the rule's shape changes.
func titleInset() int { return ansi.StringWidth(render.BoxTopLeft + render.BoxHorizontal + " ") }

// blockOffset is the offset a drawn block rests at, or -1 when the standing page
// draws no block under id. It is the per-block reading of the place a level is
// left at, beside levelOffset's reading of the focused one.
func blockOffset(m *model, id string) int {
	for i := range m.recap.placement.blocks {
		if m.recap.placement.blocks[i].spec.id == id {
			return m.recap.placement.blocks[i].vp.YOffset()
		}
	}
	return -1
}

// blockOffsets is every drawn block's offset, keyed by its id: the snapshot a
// one-owner assertion compares against, taken before the press it is about.
func blockOffsets(m *model) map[string]int {
	out := make(map[string]int, len(m.recap.placement.blocks))
	for i := range m.recap.placement.blocks {
		out[m.recap.placement.blocks[i].spec.id] = m.recap.placement.blocks[i].vp.YOffset()
	}
	return out
}

// assertOffsetsUnmoved fails when any drawn block's offset differs from the
// snapshot: a press the cursor consumed must leave every band where it was.
func assertOffsetsUnmoved(t *testing.T, m *model, want map[string]int) {
	t.Helper()
	for id, off := range want {
		if got := blockOffset(m, id); got != off {
			t.Errorf("the press scrolled the %q block: offset %d -> %d", id, off, got)
		}
	}
}

// focusBlock walks the Tab cycle onto the block under id, the way a reader
// reaches it: the cycle's own key, pressed until the block is the one the
// keyboard is in. The walk is bounded by one full lap of the level's blocks plus
// one press, so an id the cycle never reaches fails here rather than looping.
func focusBlock(t *testing.T, m *model, id string) {
	t.Helper()
	for range len(m.recapLevelPage().blocks) + 1 {
		if m.recap.focus == id {
			return
		}
		pressKey(m, tabMsg())
	}
	t.Fatalf("the Tab cycle never focused the %q block; it left the keyboard in %q", id, m.recap.focus)
}

// focusedBlock is the drawn block the keyboard is in, failing the test when no
// block has it: a leg that reads the focused block's place has to know there is
// one.
func focusedBlock(t *testing.T, m *model) recapPlacedBlock {
	t.Helper()
	block, ok := m.recapFocusedBlock()
	if !ok {
		t.Fatalf("no drawn block carries the focus %q; the page draws %v", m.recap.focus, placedIDs(m.recap.placement))
	}
	return block
}

// sgrPaintsBackground returns the first sequence in s that sets a background
// attribute, or the empty string: the parameter families that would paint the
// cells a style spans (40-49, 100-107, and the extended 48). The palette emits
// foreground and attribute codes only, so this is a canary for a style entering
// a frame from outside it — which is what the no-floating-box rule forbids —
// rather than a re-implementation of the palette.
func sgrPaintsBackground(s string) string {
	for _, seq := range sgrPattern.FindAllString(s, -1) {
		params := strings.TrimSuffix(strings.TrimPrefix(seq, "\x1b["), "m")
		for _, param := range strings.Split(params, ";") {
			n, err := strconv.Atoi(param)
			if err != nil {
				continue
			}
			if n == 48 || (n >= 40 && n <= 49) || (n >= 100 && n <= 107) {
				return seq
			}
		}
	}
	return ""
}

// headOrder is the row each root heading first appears at, in the order the
// caller lists them. The stacked report's order is a fact about a body whose
// sections are one run of rows each, so it is read off the rows rather than off
// a frame, where the band may have scrolled a section away.
func headOrder(t *testing.T, rows []recapRow) []int {
	t.Helper()
	texts := rowTexts(rows)
	heads := []string{recapMeasuredHeading, render.RecapHeadingPosition, render.RecapHeadingPhases, render.RecapHeadingWarming}
	at := make([]int, len(heads))
	for i, head := range heads {
		at[i] = -1
		for j, text := range texts {
			if strings.Contains(stripSGR(text), head) {
				at[i] = j
				break
			}
		}
		if at[i] < 0 {
			t.Fatalf("the body carries no %q heading:\n%q", head, texts)
		}
	}
	return at
}

// TestJoinedFrameIntegrity is this plan's gate on the frame the composer draws:
// the grid contract on the composed rows, each block's cells in its own block
// with the gap never spent, colour as an overlay rather than as content, the
// cursor's marker keeping a composed row's body where it was, the run card's
// selectable row still reachable through the focus cycle, and the canaries
// outside the redesign's reach unmoved.
//
// The properties are asserted on the composed frame — the composer's own
// output, the very lines the reader meets — and on the placement for the
// geometry, which is where "the block begins where the layout placed it" is a
// statement a reader can make. Every row is wrapped to its block's interior
// before the box draws it, so a composed line cannot re-wrap into two screen
// rows and the columns cannot interleave; that is the property the old
// wrapped-height table used to carry.
func TestJoinedFrameIntegrity(t *testing.T) {
	const (
		width  = 80
		height = 24
	)
	// paneOf is the two tiers every joined-frame leg is run at.
	paneOf := []struct {
		name string
		w, h int
	}{
		{"80x24", width, height},
		{"45x24", 45, 24},
	}

	t.Run("every composed block line is inside the pane and exactly its block's width", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		frame := renderRecapFrame(t, m, width, height)
		if got := placedColumnCount(m.recap.placement); got != 2 {
			t.Fatalf("the %d-cell root drew %d columns, want the two-column layout: %v",
				width, got, placedIDs(m.recap.placement))
		}

		// The grid contract at the join's surface: the frame is its pane's height
		// and no row is wider than it. renderRecapFrame already asserts this
		// through assertFrameFits; the restatement is deliberate, so a joined
		// frame's failure names the composer rather than the pane.
		for i, line := range strings.Split(frame, "\n") {
			if w := ansi.StringWidth(line); w > width {
				t.Errorf("frame row %d measures %d cells against the %d-cell pane, so the terminal wraps it:\n%q",
					i, w, width, line)
			}
		}

		// The one-row-per-line contract, asserted where it is now earned: every row
		// is wrapped to its block's interior before the box draws it and soft wrap
		// is off, so a composed block line measures exactly the block's width. A
		// line that measured more would be re-wrapped by the pane and would
		// interleave the right column's bytes between the left column's.
		pl := m.recap.placement
		if got := len(m.recap.frame); got != pl.height {
			t.Fatalf("the composed band measures %d rows against the %d the placement was given", got, pl.height)
		}
		for _, block := range pl.blocks {
			for row := block.y; row < block.y+block.h; row++ {
				line := m.recap.frame[bandRow(pl, row)]
				if got := ansi.StringWidth(ansi.Cut(line, block.x, block.x+block.w)); got != block.w {
					t.Errorf("the %q block's row %d spends %d cells in its %d-cell block, so the pane re-wraps it:\n%q",
						block.spec.id, row, got, block.w, line)
				}
			}
		}
	})

	t.Run("each block's title opens at its own block's cell column", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		frame := renderRecapFrame(t, m, width, height)
		kpi := placedBlock(t, m, recapBlockKPI)
		position := placedBlock(t, m, recapBlockPosition)

		// The titles are the frame's own claim about its columns: the left block's
		// opens at the pane's first cell, the right block's at the cell its own
		// placement starts at. And the top band pairs them, which is the layout
		// reading G-05-1 is closed against — a block that wandered into the other
		// column fails here, where the reader would see it.
		kpiAt, kpiCell := cellOf(t, frame, recapMeasuredHeading)
		positionAt, positionCell := cellOf(t, frame, render.RecapHeadingPosition)
		if want := kpi.x + titleInset(); kpiCell != want {
			t.Errorf("the %q title opens at cell %d, want its block's cell %d", recapMeasuredHeading, kpiCell, want)
		}
		if want := position.x + titleInset(); positionCell != want {
			t.Errorf("the %q title opens at cell %d, want its block's cell %d (the %d-cell left block and the %d-cell gap)",
				render.RecapHeadingPosition, positionCell, want, kpi.w, position.x-kpi.x-kpi.w)
		}
		if kpiAt != positionAt {
			t.Errorf("the %q title is on frame row %d and %q on row %d, want the two to open the band side by side",
				recapMeasuredHeading, kpiAt, render.RecapHeadingPosition, positionAt)
		}

		// The gap is a gap: no composed row spends a cell between the columns, so
		// no content crosses from one into the other and nothing is painted behind
		// the span (view.go's no-floating-box rule).
		for i, line := range m.recap.frame {
			gap := stripSGR(ansi.Cut(line, kpi.x+kpi.w, position.x))
			if strings.TrimRight(gap, " ") != "" {
				t.Errorf("composed row %d spends %q between the columns, want the %d-cell gap:\n%q",
					i, gap, position.x-kpi.x-kpi.w, line)
			}
		}
	})

	t.Run("colour is an overlay on the joined frame and the gap stays unpainted", func(t *testing.T) {
		mono := renderRecapFrame(t, measuredFixtureModel(t, render.Profile{}), width, height)
		colouredModel := measuredFixtureModel(t, render.Profile{Enabled: true})
		coloured := renderRecapFrame(t, colouredModel, width, height)

		if strings.ContainsRune(mono, '\x1b') {
			t.Errorf("the monochrome joined frame carries an ESC byte:\n%s", mono)
		}
		if !strings.ContainsRune(coloured, '\x1b') {
			t.Fatal("the colour-enabled joined frame carries no SGR byte")
		}
		if got := stripSGR(coloured); got != mono {
			t.Fatalf("colour changed the joined frame's logical content:\n%s\n---\n%s", got, mono)
		}

		// The join's own risk, which the strip comparison cannot see: a background
		// opened before the gap and closed after it would paint the span and the
		// cell the right column opens at, changing no stripped byte. So the gap is
		// read in the coloured frame twice — the cells it spends have to be the
		// gap's own two spaces, and no sequence across it may set a background
		// attribute. The cut legitimately carries the zero-width register pairs of
		// the cells it borders, which is why the visible cells are compared
		// stripped and the escapes are read for their parameters rather than for
		// their presence.
		kpi := placedBlock(t, colouredModel, recapBlockKPI)
		position := placedBlock(t, colouredModel, recapBlockPosition)
		for i, line := range colouredModel.recap.frame {
			gap := ansi.Cut(line, kpi.x+kpi.w, position.x)
			if got := stripSGR(gap); strings.TrimRight(got, " ") != "" {
				t.Errorf("the coloured composed row %d spends %q between the columns, want the gap blank:\n%q",
					i, got, line)
				continue
			}
			if seq := sgrPaintsBackground(gap); seq != "" {
				t.Errorf("the coloured composed row %d paints a background (%q) behind the gap, which the design forbids:\n%q",
					i, seq, line)
			}
		}
	})

	t.Run("selecting a composed row keeps its body column and its identity", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		ids := recapRootPath(t, m)
		id := ids[len(ids)-1]
		block := focusedBlock(t, m)
		index := recapRowIndex(block.spec.rows, id)
		if index < 0 {
			t.Fatalf("the focused %q block carries no row with the phase's id %q:\n%q",
				block.spec.id, id, rowTexts(block.spec.rows))
		}
		// The row's body as the marker leaves it: the row's own text with the two
		// cells the marker spends removed, so the same needle reads the row whether
		// it is selected or not.
		body := strings.TrimRight(stripSGR(m.recapMarkerText(block.spec.rows[index].text)), " ")

		// The premise the alignment rests on, asserted rather than assumed: the
		// marker and the indent it replaces are the same two cells.
		if got, want := ansi.StringWidth(gutterMarker+" "), ansi.StringWidth(render.RecapIndent); got != want {
			t.Fatalf("the marker spends %d cells and the row's indent spends %d, so a selected row cannot keep its column", got, want)
		}

		before := renderRecapFrame(t, m, width, height)
		if got := m.recapResolved(m.recapCursorRows()); got == id {
			t.Fatalf("the cursor opens on %q, so the unselected frame would prove nothing", got)
		}
		_, unselected := cellOf(t, before, body)
		if unselected < block.x || unselected >= block.x+block.w {
			t.Errorf("the selectable row's body opens at cell %d, want it inside the %d-cell %q block from cell %d:\n%s",
				unselected, block.w, block.spec.id, block.x, before)
		}

		stepTo(t, m, id)
		if got := m.recapResolved(m.recapCursorRows()); got != id {
			t.Fatalf("the cursor landed on %q, want the phase's own id %q: the identity has to survive the composition", got, id)
		}
		after := renderRecapFrame(t, m, width, height)
		row, selected := cellOf(t, after, body)
		if selected != unselected {
			t.Errorf("selecting the composed row moved its body from cell %d to cell %d:\n%s", unselected, selected, after)
		}
		// The marker replaces the block's leading rail cells, so the row opens with
		// the gauge at exactly the cell the border's corner starts at.
		if cell := stripSGR(ansi.Cut(strings.Split(after, "\n")[row], block.x, block.x+2)); cell != gutterMarker+" " {
			t.Errorf("the selected composed row carries %q at its block's first cell, want the marker %q: %q",
				cell, gutterMarker+" ", strings.Split(after, "\n")[row])
		}
	})

	t.Run("the cursor marker is drawn inside a right-hand column block", func(t *testing.T) {
		// The phase page splits its wave groups across the left and right wave
		// blocks above the shared two-column threshold, and the Tab cycle hands
		// the keyboard to both: the right block's rows are selectable exactly as
		// the left's are, its cursor walks them, and Enter opens a plan from one.
		// The marker is therefore as much a signal inside the right column as
		// inside the left, and this leg pins that pair — the marker on the
		// cursor's own row, read at the block's own cells of the composed frame,
		// and on that row only. It runs at 80 cells because below the threshold
		// the page stacks and every block's x is zero, where a marker hidden by a
		// column test is indistinguishable from a marker drawn (the wrapped
		// follow's right-block leg is the stacked case and cannot gate this).
		m := wrapModel(t, wrapFixture("Two"), width, height)
		enterFixturePhase(t, m, "2")
		focusBlock(t, m, recapBlockWavesRight)

		// The premise, asserted rather than assumed: the right block drew in a
		// column of its own, so the case under test is the one the gate is for.
		right := focusedBlock(t, m)
		left := placedBlock(t, m, recapBlockWavesLeft)
		if right.spec.id != recapBlockWavesRight || right.x == 0 || left.x != 0 {
			t.Fatalf("the page drew %q at cell %d and %q at cell %d, want the right block in a non-zero column",
				left.spec.id, left.x, right.spec.id, right.x)
		}

		ids := m.recapSelectableIDs(m.recapCursorRows())
		if len(ids) < 2 {
			t.Fatalf("the right block carries %d selectable rows (%q), so no cursor move can be made in it", len(ids), ids)
		}
		if got := m.recap.selectedID; got != ids[0] {
			t.Fatalf("the keyboard entered the block on %q, want the block's first selectable row %q", got, ids[0])
		}

		// The move the marker has to keep up with, and the property a marker
		// suppressed by the block's column fails: after it, the selected row's own
		// drawn line carries the cursor in the block's leading cells, and no other
		// line of the box does.
		pressKey(m, keyMsg('j'))
		if got := m.recap.selectedID; got != ids[1] {
			t.Fatalf("j left the cursor on %q, want the next selectable row %q", got, ids[1])
		}
		block := focusedBlock(t, m)
		index := recapRowIndex(block.spec.rows, m.recap.selectedID)
		if index < 0 {
			t.Fatalf("the cursor sits on no row of the %q block: %q", block.spec.id, rowTexts(block.spec.rows))
		}
		// The line the marker pass derives, stated the way the pass derives it:
		// the row's first wrapped line, one row below the box's top rule, in the
		// block's own window arithmetic.
		at := 1 + block.starts[index] - block.vp.YOffset()
		if at < 1 || at >= block.h-1 {
			t.Fatalf("the selected row's line %d falls outside the %q block's %d drawn rows, so the marker has no line to replace",
				at, block.spec.id, block.h)
		}
		row := bandRow(m.recap.placement, block.y+at)
		if cell := stripSGR(ansi.Cut(m.recap.frame[row], block.x, block.x+2)); cell != gutterMarker+" " {
			t.Errorf("the selected row of the %q block (composed row %d, the block's cells %d..%d) carries %q, want the cursor marker %q:\n%q",
				block.spec.id, row, block.x, block.x+2, cell, gutterMarker+" ", m.recap.frame[row])
		}
		if marked := blockMarkerCells(m, block); marked != 1 {
			t.Errorf("the %q block's drawn lines carry %d cursor markers, want exactly the selected row's",
				block.spec.id, marked)
		}
		// The neighbouring column draws the same kinds of selectable rows and
		// must not borrow the focused block's cursor: one keyboard, one mark.
		if marked := blockMarkerCells(m, placedBlock(t, m, recapBlockWavesLeft)); marked != 0 {
			t.Errorf("the unfocused %q block carries %d cursor markers, want the focused block's mark only",
				recapBlockWavesLeft, marked)
		}
	})

	t.Run("the run card's selectable row enters the frame during the walk at both tiers", func(t *testing.T) {
		run := runBuild.label()
		for _, pane := range paneOf {
			t.Run(pane.name, func(t *testing.T) {
				m := configuredRunModel(t, runBuild, plantedRunResult())
				// The run row is the KPI block's: the focus cycle is what puts the
				// reader's cursor on the path that carries it, so the leg walks the
				// cycle to that block with the reader's own key — and exercises the
				// cycle's other direction on the way, once, as its inverse: at this
				// tier the two blocks are not adjacent, and a leg that named the
				// neighbour would be asserting the layout rather than the key.
				renderRecapFrame(t, m, pane.w, pane.h)
				focusBlock(t, m, recapBlockKPI)
				back := m.recap.focus
				pressKey(m, shiftTabMsg())
				if m.recap.focus == back {
					t.Fatalf("Shift+Tab left the keyboard on the %q block, want the cycle's previous block", back)
				}
				pressKey(m, tabMsg())
				if m.recap.focus != back {
					t.Errorf("Tab after Shift+Tab landed on %q, want the %q block it started from", m.recap.focus, back)
				}
				ids := m.recapSelectableIDs(m.recapCursorRows())
				onPath := false
				for _, id := range ids {
					if id == run {
						onPath = true
					}
				}
				if !onPath {
					t.Fatalf("the run's accepted result earns no selectable row on the %s root: %q", pane.name, ids)
				}

				stepTo(t, m, ids[0])
				seen := false
				for i := range ids {
					if got := m.recapResolved(m.recapCursorRows()); got != ids[i] {
						t.Fatalf("the walk is on %q at step %d, want %q", got, i, ids[i])
					}
					if frameCarriesRow(t, m, renderRecapFrame(t, m, pane.w, pane.h), run) {
						seen = true
					}
					if i+1 < len(ids) {
						pressKey(m, keyMsg('j'))
					}
				}
				if !seen {
					t.Errorf("the run card's selectable row %q never entered the %s frame during the walk:\n%s",
						run, pane.name, m.render())
				}
			})
		}
	})

	t.Run("the recap family's frames carry this task's recorded bytes", func(t *testing.T) {
		// The recap family's frames all moved in this task — the footer ladder
		// was rewired for the block pages, and the root's own frames moved with
		// the design — so their digests are recorded at the bytes this task
		// leaves, each beside the reason it moved. Asserting them by digest
		// rather than by re-rendering is what keeps the record honest: a
		// regeneration cannot make a moved frame agree with a moved render, which
		// is the failure a digest exists for. The four band-free pages the design
		// did not touch moved in their last row alone (their bodies are
		// byte-identical, diffed row by row when the goldens were regenerated);
		// the empty frame names the state page and that ladder; the 45x24 band
		// frame names the stacked root and that ladder.
		//
		// The log-side canaries — the frames this plan promised NOT to move —
		// live in TestRecapKPIRules' "the frames this plan did not move are
		// byte-identical" subtest: the eight log frames and its two recap entries
		// are hashed there, and a second copy of those digests here would only
		// give the two tables a way to disagree.
		frozen := map[string]string{
			// The state page and the new ladder: the heading opens the body of a
			// root with no blocks to draw, and `? help` is the ladder's whole
			// tail at that width. Re-recorded 260916-vj2: the breadcrumb crumb
			// reads OpenGSD-core.
			"golden-recap-empty-80x24.golden": "6d9f48a3e590b3741575476cb402779cbb6ee8566f35f694d4cfcc3e9dc11a81",
			// Second reason (task 2 moved the body, not just the footer): the
			// 80x24 phase page is the identity row, the three-card band and the
			// wave blocks now — the flat report's rows are gone, and the page's
			// footer is task 1's ladder. Third reason (this quick's task 3): the
			// plan row under its wave header carries the status's own glyph, so the
			// one plan row this fixture draws moved.
			// Eighth (260916-vj2): the breadcrumb crumb reads OpenGSD-core.
			"golden-recap-phase-80x24.golden": "bcd384480de875fca856106e422d94f65d4d14a74000a00bfbfdda7ff5b4f49a",
			// Third reason (task 3 placed the page), fourth (round 2), fifth (this
			// quick's task 2): the 80x24 plan frame is two bands — the Execution pair
			// beside the merged Status box on the first, the must-haves beside the
			// summary on the second — so the card band and the four-fact grid of the
			// reasons above are gone. Sixth (this quick's task 3): the must-haves
			// sub-headings are the human words now and the dropped container line
			// lets the list draw one further wrapped line inside the same window.
			// Seventh (this quick's task 1): the first band splits in half like the
			// second, so the Execution box is 39 cells beside the Status box rather
			// than 58 beside 20 — and the Execution pair no longer seats in the
			// narrower box, drawing one fact per line where it drew one line.
			// Eighth (260916-vj2): the breadcrumb crumb reads OpenGSD-core.
			"golden-recap-plan-80x24.golden": "7550858e2fb19f3cc996f796d60488421d146901da4d6735f2e6eec4ba9c1a5c",
			// The plan page's short-pane frame: 112x18 is the pane the pre-fix
			// allocation collapsed to the focused block alone, frozen at the whole
			// page the minimum-seating repair draws — Execution beside the Status
			// box on the first band, the must-haves beside the summary on the
			// second, seated at 6 and 8 rows. This one enters without a prior
			// digest because the size it pins had no frame before it moved. Its
			// second reason (this quick's task 1): the first band's 3/4 became 1/2,
			// so the Execution box matches the Status box at 55 cells each and the
			// frame's band-0 rows moved. Third (260916-vj2): the breadcrumb crumb
			// reads OpenGSD-core.
			"golden-recap-plan-112x18.golden": "d2054a2761bbecc8e80251b698936ab9505a4f8973036f1d2cdebf6af8e31fe5",
			// Third reason (task 3 placed the page): the 80x24 output frame is one
			// boxed block titled from its command now, its heading row lifted into
			// the box's top rule, with the footer's ladder beneath it. Fourth
			// (260916-vj2): the breadcrumb crumb reads OpenGSD-core.
			"golden-buildoutput-80x24.golden": "95a4dd81efe4a8b968f62c1102f8948493286b6912f9d58426382f7d58c740c5",
			// The stacked root and the new ladder: the blocks stack in the
			// design's order with the KPI block's window at the band's head.
			// Round 2's reason (kept, not moved): the figure groups abut now,
			// but this tier's KPI window is the block's first two drawn lines
			// and the separator was its fourth, so the grouping change never
			// reached these bytes — the digest stands rather than being
			// re-recorded. Third (260916-vj2): the breadcrumb crumb reads
			// OpenGSD-core.
			"golden-recap-measured-45x24.golden": "83c51607d3f2781bfeb869be0681e3669f3932efb34c3f9eb2373c453c8da42d",
			// Second reason (task 2 moved the body): the 45-cell phase frame is
			// the stacked card band and its wave blocks now, so it leaves the
			// legacy path's bytes behind rather than keeping them under a new
			// last row. Third (this quick's task 3): the one plan row this tier
			// draws carries the status glyph its status earns. Fourth
			// (260916-vj2): the breadcrumb crumb reads OpenGSD-core.
			"golden-recap-kpi-phase-45x24.golden": "bb5699af808b74917c8d153bee51dac5e04614e42a1f0a2df0cfc2afd1c92433",
		}
		for name, want := range frozen {
			raw, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != want {
				t.Errorf("%s moved: digest %s, want this task's recorded %s", name, got, want)
			}
		}
	})
}

// TestRecapFoldBoundary pins the one boundary the fold shares with the help
// overlay: at the threshold width the root lays out in two columns, one cell
// under it the shipped single-column order returns — KPI, Position, Phases,
// Warming — and both frames fit their panes. The edge is asserted at the shared
// constant rather than at a literal, because a boundary written twice is the
// drift this gate exists to catch.
//
// The stacked tiers' bytes are pinned beside it: the 45x24 band frames and the
// log's 30x10 frame by the digests they carried into this plan, and the recap's
// own 30x10 frame — which carries no golden — by the design's single-block law
// at that width: the focused block alone fills a band that cannot hold every
// block at the minimum height, Tab still cycles, and the frame fits. The reach
// walk at 45x24 is re-run by TestRecapRootReachability, in this task's -run set.
func TestRecapFoldBoundary(t *testing.T) {
	const height = 24

	t.Run("at the threshold the root folds", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		frame := renderRecapFrame(t, m, twoColumnWidth, height)
		pl := m.recap.placement
		if got := placedColumnCount(pl); got != 2 {
			t.Fatalf("the %d-cell root drew %d columns, want the two-column layout at the threshold: %v",
				twoColumnWidth, got, placedIDs(pl))
		}
		kpi := placedBlock(t, m, recapBlockKPI)
		position := placedBlock(t, m, recapBlockPosition)
		if _, cell := cellOf(t, frame, recapMeasuredHeading); cell != kpi.x+titleInset() {
			t.Errorf("the %q title opens at cell %d, want its block's cell %d", recapMeasuredHeading, cell, kpi.x+titleInset())
		}
		if _, cell := cellOf(t, frame, render.RecapHeadingPosition); cell != position.x+titleInset() {
			t.Errorf("the %q title opens at cell %d, want its block's cell %d", render.RecapHeadingPosition, cell, position.x+titleInset())
		}
		for i, line := range m.recap.frame {
			if w := ansi.StringWidth(line); w > twoColumnWidth {
				t.Errorf("composed row %d measures %d cells against the %d-cell pane:\n%q", i, w, twoColumnWidth, line)
			}
		}
	})

	t.Run("one cell under the threshold the blocks stack in the shipped order", func(t *testing.T) {
		const width = twoColumnWidth - 1
		m := measuredFixtureModel(t, render.Profile{})
		frame := renderRecapFrame(t, m, width, height)
		pl := m.recap.placement
		if got := placedColumnCount(pl); got != 1 {
			t.Fatalf("the %d-cell root drew %d columns, want the stacked layout below the %d-cell threshold: %v",
				width, got, twoColumnWidth, placedIDs(pl))
		}
		// The stacked order is the placement's own: one column, the blocks one
		// above the next, in the design's shipped single-column order.
		want := []string{recapBlockKPI, recapBlockPosition, recapBlockPhases, recapBlockWarming}
		if len(pl.blocks) != len(want) {
			t.Fatalf("the %d-cell root drew %d blocks, want the four: %v", width, len(pl.blocks), placedIDs(pl))
		}
		for i, id := range want {
			if pl.blocks[i].spec.id != id {
				t.Fatalf("the %d-cell root's block %d is %q, want the shipped order %v",
					width, i, pl.blocks[i].spec.id, want)
			}
			if i > 0 && pl.blocks[i].y <= pl.blocks[i-1].y {
				t.Errorf("the %q block sits at row %d, want it below the %q block's row %d",
					id, pl.blocks[i].y, pl.blocks[i-1].spec.id, pl.blocks[i-1].y)
			}
			if pl.blocks[i].x != 0 {
				t.Errorf("the %q block opens at cell %d, want the stacked column's first cell", id, pl.blocks[i].x)
			}
		}
		if _, cell := cellOf(t, frame, recapMeasuredHeading); cell != titleInset() {
			t.Errorf("the %q title opens at cell %d, want the stacked column's first block", recapMeasuredHeading, cell)
		}
	})

	t.Run("the stacked tiers keep their recorded bytes", func(t *testing.T) {
		// The recap's two narrow band frames moved in task 1 (the stacked root
		// and the ladder, in that order of size), and the phase frame moved a
		// second time in task 2 when its body left the legacy path; the log's own
		// 30x10 frame is the canary beside them and keeps the digest it carried
		// into the plan — anything it says is a leak.
		frozen := map[string]string{
			// Task 1's reason stands alone: the stacked root and the ladder moved
			// these bytes, and the phase page's redesign reaches none of them.
			// Round 2's reason (kept, not moved): the figure groups abut now, but
			// this tier's KPI window is the block's first two drawn lines and the
			// separator was its fourth, so the grouping change never reached
			// these bytes — the digest stands, and re-recording it would only
			// claim a move that did not happen. Third (260916-vj2): the breadcrumb
			// crumb reads OpenGSD-core.
			"golden-recap-measured-45x24.golden": "83c51607d3f2781bfeb869be0681e3669f3932efb34c3f9eb2373c453c8da42d",
			// Second reason (task 2 moved the body): the 45-cell phase frame's
			// cards stack and its wave blocks draw now, so it no longer carries
			// the legacy path's bytes under a new last row. Third (this quick's
			// task 3): its one drawn plan row is marked with the status glyph now,
			// and nothing else on this frame moved. Fourth (260916-vj2): the
			// breadcrumb crumb reads OpenGSD-core.
			"golden-recap-kpi-phase-45x24.golden": "bb5699af808b74917c8d153bee51dac5e04614e42a1f0a2df0cfc2afd1c92433",
			// The canary: the log's own frame, untouched by both tasks.
			"compact-30x10.golden": "4cdc4161feabaf06d6242c844efd9a07b98ff5ddc7600e2528f1b1f583238ac7",
		}
		for name, want := range frozen {
			raw, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != want {
				t.Errorf("%s moved: digest %s, want the recorded %s", name, got, want)
			}
		}

		m := measuredFixtureModel(t, render.Profile{})
		frame := renderRecapFrame(t, m, 30, 10)
		pl := m.recap.placement
		// The design's single-block law: a band too short for every block at the
		// minimum height draws the focused block alone, filling the band. The
		// focus cycle still walks the whole page's order, so Tab re-publishes into
		// the next block rather than being stopped by the pane.
		if len(pl.blocks) != 1 {
			t.Fatalf("the 30x10 root drew %d blocks, want the focused one alone: %v", len(pl.blocks), placedIDs(pl))
		}
		if pl.blocks[0].spec.id != pl.focus {
			t.Errorf("the 30x10 root drew the %q block while the focus is %q, want the focused block alone",
				pl.blocks[0].spec.id, pl.focus)
		}
		if pl.blocks[0].h != pl.height {
			t.Errorf("the 30x10 root drew its block %d rows tall in a %d-row band, want the whole band",
				pl.blocks[0].h, pl.height)
		}
		if strings.ContainsRune(frame, '\x1b') {
			t.Errorf("the monochrome 30x10 frame carries an ESC byte:\n%s", frame)
		}
		// Tab still cycles: the page's reading order is whole even where one block
		// is drawn, so the next press moves the focus and re-places the band.
		pressKey(m, tabMsg())
		if m.recap.focus == pl.focus {
			t.Errorf("Tab left the 30x10 root focused on %q, want the cycle to move", m.recap.focus)
		}
		next := m.recap.placement
		if len(next.blocks) != 1 || next.blocks[0].spec.id != next.focus {
			t.Errorf("the 30x10 page after Tab draws %v with the focus %q, want the focused block alone",
				placedIDs(next), next.focus)
		}
		assertFrameFits(t, strings.TrimSuffix(m.render(), "\n"), 30, 10)
	})
}

// TestRecapRootBlocks is the root's designed picture, read off the placement
// rather than the frame: the four blocks of rule 7 — KPI, Phases, Position,
// Warming — in the focus cycle's order, boxed with their titles inside their
// top rules, the focused one signalled by the monochrome marker before its
// title, and the allocation the design fixes — KPI 8 / Phases 14 beside
// Position 8 / Warming 14 out of the 22-row band a 24-row pane leaves below the
// footer and the breadcrumb row, and KPI 4 / Position 4 / Phases 6 / Warming 8
// stacked at 45. The two degradations are the design's as well: stacked below
// the fold, and the focused block alone when the band cannot hold four blocks
// at the minimum height. The way out is Esc through the view's own teardown —
// Tab walks the blocks now — so the last leg asserts the source retires with
// the view it fed (D-14).
func TestRecapRootBlocks(t *testing.T) {
	m := measuredFixtureModel(t, render.Profile{})
	renderRecapFrame(t, m, 80, 24)
	pl := m.recap.placement
	// The rows are read out of the composed band rather than the whole frame:
	// a block's y counts inside the band, and the pane frame draws the
	// breadcrumb row above it.
	band := strings.Join(m.recap.frame, "\n")

	// The reading order — the wide layout's columns left to right, the blocks
	// inside one column top to bottom — and, under each, the rows the design
	// allocates it.
	want := []struct {
		id string
		y  int
		h  int
	}{
		{recapBlockKPI, 0, 8},
		{recapBlockPhases, 8, 14},
		{recapBlockPosition, 0, 8},
		{recapBlockWarming, 8, 14},
	}
	if len(pl.blocks) != len(want) {
		t.Fatalf("the 80x24 root drew %d blocks, want the four: %v", len(pl.blocks), placedIDs(pl))
	}
	for i, w := range want {
		block := pl.blocks[i]
		if block.spec.id != w.id {
			t.Fatalf("the 80x24 root's block %d is %q, want %q (the order %v)", i, block.spec.id, w.id, placedIDs(pl))
		}
		if block.y != w.y || block.h != w.h {
			t.Errorf("the %q block sits at row %d, %d rows tall, want row %d, %d rows — the design's allocation",
				w.id, block.y, block.h, w.y, w.h)
		}
	}
	// The two columns are the shared fold's: the 3/5–2/5 split every two-column
	// page in this package uses, joined by the gap, the KPI/Phases pair left and
	// the Position/Warming pair right.
	kpi, position := placedBlock(t, m, recapBlockKPI), placedBlock(t, m, recapBlockPosition)
	if kpi.x != 0 {
		t.Errorf("the wide root opens KPI at cell %d, want the pane's first cell", kpi.x)
	}
	if want := kpi.x + kpi.w + ansi.StringWidth(columnGap); position.x != want {
		t.Errorf("the Position column starts at cell %d, want %d (the left column's end plus the gap)", position.x, want)
	}
	left, right, ok := columnWidths(m.recapPaneWidth(), columnGap)
	if !ok {
		t.Fatalf("the shared fold refuses the %d-cell pane, so the boundaries above are unreadable", m.recapPaneWidth())
	}
	if kpi.w != left || position.w != right {
		t.Errorf("the columns are %d and %d cells wide, want the fold's %d and %d — the same split every two-column page draws",
			kpi.w, position.w, left, right)
	}

	// Every block is boxed with its title inside the top rule: the title's first
	// glyph opens at the block's own cell plus the corner, rule cell and space
	// the frame spends before it, on the block's top row. The focused block's
	// title is led by the monochrome marker, which is why its inset is two cells
	// wider.
	focus := focusedBlock(t, m)
	if focus.spec.id != recapBlockPhases {
		t.Fatalf("the root opens focused on %q, want the page's primary block", focus.spec.id)
	}
	for _, block := range pl.blocks {
		inset := titleInset()
		if block.spec.id == focus.spec.id {
			inset += ansi.StringWidth(render.BoxFocusMarker + " ")
		}
		row, cell := cellOf(t, band, block.spec.title)
		if want := bandRow(pl, block.y); row != want {
			t.Errorf("the %q title is on frame row %d, want its top rule at row %d", block.spec.id, row, want)
		}
		if want := block.x + inset; cell != want {
			t.Errorf("the %q title opens at cell %d, want %d inside its block's rule", block.spec.id, cell, want)
		}
	}
	if line := m.recap.frame[bandRow(pl, focus.y)]; !strings.Contains(line, render.BoxFocusMarker+" "+focus.spec.title) {
		t.Errorf("the focused %q block's rule carries no focus marker:\n%q", focus.spec.id, line)
	}

	// Tab hands the keyboard on and Shift+Tab hands it back: the cycle's two
	// directions are one lap apart on a four-block page.
	pressKey(m, tabMsg())
	moved := m.recap.focus
	if moved == focus.spec.id {
		t.Fatalf("Tab left the focus in %q, want the cycle to move it", focus.spec.id)
	}
	pressKey(m, shiftTabMsg())
	if got := m.recap.focus; got != focus.spec.id {
		t.Errorf("Shift+Tab left the focus in %q, want it back in %q", got, focus.spec.id)
	}

	// Below the fold the four blocks stack in the design's single-column order,
	// one above the next, with the allocation the same weights give a 22-row
	// band: no two blocks share a row.
	renderRecapFrame(t, m, 45, 24)
	if got := placedColumnCount(m.recap.placement); got != 1 {
		t.Fatalf("the 45x24 root drew %d columns, want the stacked layout", got)
	}
	stacked := []struct {
		id string
		h  int
	}{
		{recapBlockKPI, 4},
		{recapBlockPosition, 4},
		{recapBlockPhases, 6},
		{recapBlockWarming, 8},
	}
	floor := -1
	for _, w := range stacked {
		block := placedBlock(t, m, w.id)
		if block.h != w.h {
			t.Errorf("the stacked %q block is %d rows tall, want %d — the design's allocation", w.id, block.h, w.h)
		}
		if block.y < floor {
			t.Errorf("the stacked %q block starts at row %d, above the row %d the block before it ended on", w.id, block.y, floor)
		}
		if block.x != 0 {
			t.Errorf("the stacked %q block opens at cell %d, want the column's first cell", w.id, block.x)
		}
		floor = block.y + block.h
	}

	// A band too short for four blocks at the minimum height draws the focused
	// one alone, filling the band; the focus cycle still walks the whole page.
	renderRecapFrame(t, m, 30, 10)
	if drawn := m.recap.placement; len(drawn.blocks) != 1 || drawn.blocks[0].spec.id != drawn.focus {
		t.Fatalf("the 30x10 root draws %v with the focus %q, want the focused block alone", placedIDs(drawn), drawn.focus)
	}
	pressKey(m, tabMsg())
	if drawn := m.recap.placement; len(drawn.blocks) != 1 || drawn.blocks[0].spec.id != drawn.focus {
		t.Errorf("the 30x10 page after Tab draws %v with the focus %q, want the focused block alone", placedIDs(drawn), drawn.focus)
	}
	assertRecapFits(t, m)

	// The way out, through the model that owns a source: Esc leaves for the log
	// and retires the watcher with the view it fed.
	esc := switchTestModel(t, 24)
	enterRecapView(t, esc)
	if esc.planningRunning() == nil {
		t.Fatal("the recap is on screen but no planning source is registered")
	}
	pressKey(esc, escMsg())
	if esc.view != viewLog {
		t.Fatalf("Esc left the model on view %v, want the log", esc.view)
	}
	if esc.planningRunning() != nil {
		t.Fatal("the planning source outlived the view that owned it")
	}
}

// TestRecapPositionBlock is rule 10's proof: the Position block's rows are the
// mirror's own three lines — render.RecapPositionLines, byte for byte under the
// colour — followed by the TUI's derived progress line, in that order, which is
// the one-body-two-surfaces equality extended to the block. The presentation
// the block adds is the split, not a second spelling: every row's label tokens
// stay dim and each value takes the register its reading earns, read through
// the one selector the phase page's coverage figure reads too.
func TestRecapPositionBlock(t *testing.T) {
	m, parsed := recapFixtureModel(t)
	renderRecapFrame(t, m, 80, 24)

	position := placedBlock(t, m, recapBlockPosition)
	want := render.RecapPositionLines(parsed)
	// The fourth row is the derived progress line: the fixture's declared
	// counters disagree with its artifacts, so each pair is followed by D-09's
	// inline annotation — built here by the model's own helper, so the expected
	// row cannot drift from the bytes the row appends while the pair's
	// derivation and order are the row's own spelling.
	annotation := func(subject string) string {
		var b strings.Builder
		for _, d := range parsed.Divergences {
			if d.Subject == subject {
				b.WriteString(stripSGR(m.recapDivergenceAnnotation(d)))
			}
		}
		return b.String()
	}
	want = append(want, render.RecapIndent+
		fmt.Sprintf("phases %d/%d", parsed.Totals.CompletePhases, parsed.Totals.Phases)+annotation("phases")+
		fmt.Sprintf(" · plans %d/%d", parsed.Totals.Summaries, parsed.Totals.Plans)+annotation("plans"))
	got := strippedRowTexts(position.spec.rows)
	if len(got) != len(want) {
		t.Fatalf("the Position block carries %d rows, want the mirror's three lines and the progress line:\n%q", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("the Position block's row %d is %q, want the mirror's %q", i, got[i], want[i])
		}
	}

	// The tones, read through the one coverage selector. The fixture's plans are
	// not all paired, so its figure is amber — the reading a reader scanning for
	// trouble meets first — while a project whose plans are all paired reads
	// green.
	_, parsedColour := recapFixtureModel(t)
	coloured := renderRecapModelProfile(t, parsedColour, render.Profile{Enabled: true})
	coloured.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	row := strings.Join(rowTexts(placedBlock(t, coloured, recapBlockPosition).spec.rows), "\n")
	coverage := renderedCoverageFigure(parsedColour)
	if want := render.Style(coverage, recapCoverageTone(parsedColour.Totals.Coverage), true); !strings.Contains(row, want) {
		t.Errorf("the coverage figure %q is not drawn in its reading's register %q:\n%q", coverage, want, row)
	}
	if want := render.Style("coverage", toneDim, true); !strings.Contains(row, want) {
		t.Errorf("the coverage label is not dim:\n%q", row)
	}

	done := reanchorFixture(gsd.Phase{ID: "1", Num: "01", Name: "Alpha", PlanCount: 2, SummaryCount: 2, Complete: true})
	if got := done.Totals.Coverage; got.Percent != 100 {
		t.Fatalf("the complete fixture reads %d%% coverage, want the all-complete reading", got.Percent)
	}
	green := renderRecapModelProfile(t, done, render.Profile{Enabled: true})
	green.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	row = strings.Join(rowTexts(placedBlock(t, green, recapBlockPosition).spec.rows), "\n")
	if want := render.Style(renderedCoverageFigure(done), toneOK, true); !strings.Contains(row, want) {
		t.Errorf("the 100%% coverage figure is not drawn green:\n%q", row)
	}
	if want := render.Style(fmt.Sprintf("%d/%d", done.Totals.CompletePhases, done.Totals.Phases), toneOK, true); !strings.Contains(row, want) {
		t.Errorf("the all-complete progress pair is not drawn green:\n%q", row)
	}
}

// renderedCoverageFigure is the coverage figure as the mirror spells it: the
// percentage and the fraction it came from, one string, so the tone legs assert
// against the value the one builder produced rather than a second format.
func renderedCoverageFigure(m gsd.Model) string {
	return strings.TrimPrefix(render.RecapCoverageLine(m), "coverage ")
}

// TestGoldenRecapMeasuredBuild freezes the two frames a configured command adds
// to the picture: the root with its result line in the Measured section, and the
// page that line opens.
//
// The root half is frozen because the line has a position as well as a shape:
// the section is the KPI block's last position and the run row is the block's
// last group, so the card a reader reaches by scrolling the block to its end is
// where the result lands — the golden records the block that carries it and the
// rows, read beside the frame, record the card. The figures are planted for
// plantedGitState's reason and the instants are the shared fixed clock's, so the
// frozen ages are stable across runs and machines.
//
// The page half is driven rather than constructed — Enter is pressed through the
// model's update function and the level is asserted before the frame is rendered
// — because a golden of a page state written into the model by hand would prove
// the page renders and not that the reader can open it. Every diagnostic the run
// retained is in the frozen bytes, which is what makes the page a page rather
// than a heading.
func TestGoldenRecapMeasuredBuild(t *testing.T) {
	m := configuredRunModel(t, runBuild, plantedRunResult())

	got := renderRecapFrame(t, m, 80, 24)
	goldenBytes(t, "golden-recap-measured-build-80x24", got, render.Profile{})

	// The frozen frame carries the block: its title leads it and its opening
	// window holds the planted figures. The run's card is one of the rows the
	// window scrolls over rather than one it opens on, so the card is read off
	// the block's own rows — the stored row is the card's content, its figure
	// line first and the clause line beneath it — and "2 minutes ago" is asserted
	// on the clause rather than anywhere in the rows: the age is what says the
	// figure was measured rather than read from the run that produced it.
	if !strings.Contains(got, recapMeasuredHeading) {
		t.Errorf("the frozen frame lacks the block title %q:\n%s", recapMeasuredHeading, got)
	}
	card := strings.Split(m.measured.runRow(runBuild), "\n")
	if len(card) < 2 {
		t.Fatalf("the run's stored row %q is a plain line, want a card", m.measured.runRow(runBuild))
	}
	rows := placedBlock(t, m, recapBlockKPI).spec.rows
	figure, clause := measuredCardClause(t, m, rows, card[0])
	if figure != card[0] {
		t.Errorf("the block's run-card figure is %q, want the run's stored figure %q", figure, card[0])
	}
	if !strings.Contains(clause, "2 minutes ago") {
		t.Errorf("the run card's clause is %q, want the run's age on it", clause)
	}
	// The card's position survives the redesign as the block's own last group:
	// the result is the section's final word, so the rows below its clause are
	// the composer's padding and nothing else.
	at := measuredCardAt(t, rows, card[0])
	for _, tail := range strippedRowTexts(rows)[at+len(measuredCardContent(m, rows, at)):] {
		if strings.TrimSpace(tail) != "" {
			t.Errorf("the run card is not the block's last group: %q follows its clause", tail)
		}
	}
	if strings.ContainsRune(got, '\x1b') {
		t.Errorf("the frozen frame carries an ESC byte under the monochrome profile:\n%s", got)
	}
	assertKPIFrameFits(t, m)

	// The page, reached by the key a reader presses on the row the frame above
	// just froze.
	enterFixtureBuild(t, m, runBuild)
	if !m.measuredRun(runBuild).held {
		t.Fatal("the page was entered with no result behind it, so the frame below is not a run's")
	}
	page := renderRecapFrame(t, m, 80, 24)
	goldenBytes(t, "golden-buildoutput-80x24", page, render.Profile{})
	for _, want := range []string{
		recapBuildTitle(runBuild),
		m.buildPageOutcome(plantedRunResult()),
		plantedRunResult().Errors[0],
		plantedRunResult().Errors[1],
		buildPageOmission(plantedRunResult().DroppedErrors),
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the frozen page lacks %q:\n%s", want, page)
		}
	}
	if strings.ContainsRune(page, '\x1b') {
		t.Errorf("the frozen page carries an ESC byte under the monochrome profile:\n%s", page)
	}
	assertKPIFrameFits(t, m)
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
	installStubSource(m)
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

// footerRow is the frame's trailing row: the one band the freshness literals
// live on, and the band a badge is asserted against rather than the whole frame
// (a literal that leaked into the body would be a different defect).
func footerRow(frame string) string {
	lines := strings.Split(frame, "\n")
	return lines[len(lines)-1]
}

// frameWithoutFooter is the frame minus that row: a freshness badge may change
// the footer and not one byte above it.
func frameWithoutFooter(frame string) string {
	lines := strings.Split(frame, "\n")
	if len(lines) < 2 {
		return frame
	}
	return strings.Join(lines[:len(lines)-1], "\n")
}

// tornFixture is a torn read in the shape internal/gsd publishes one: a settled
// snapshot carrying the Torn flag and the high `torn` problem beside it, with a
// phase name no other fixture uses — so a frame that displaced a good model
// would show the displacement in its own words.
func tornFixture() gsd.Model {
	m := gsd.Model{
		Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true, Torn: true},
		Phases:  []gsd.Phase{{ID: "9", Num: "09", Name: "Torn Snapshot", PlanCount: 2}},
		Problems: []gsd.Problem{{
			File:     ".planning",
			Kind:     gsd.KindTorn,
			Severity: gsd.SeverityHigh,
			Message:  "the tree never settled",
		}},
	}
	m.RecomputeTotals()
	return m
}

// problemFixture is a well-formed parse carrying a structural problem: the
// vocabulary-drift case D-15 keeps out of the freshness badges, because it rode
// the ordinary parse and belongs to the Warming section.
func problemFixture() gsd.Model {
	m := gsd.Model{
		Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true},
		Phases:  []gsd.Phase{{ID: "8", Num: "08", Name: "Drifted", PlanCount: 1}},
		Problems: []gsd.Problem{{
			File:     ".planning/phases/08-drifted/08-01-PLAN.md",
			Kind:     gsd.KindVocabulary,
			Severity: gsd.SeverityLow,
			Message:  "state outside the known set",
		}},
	}
	m.RecomputeTotals()
	return m
}

// TestGoldenRecapStale freezes D-15's held-back frame at 80x24: the same
// fixture parse the root golden is rendered from, with the badge driven
// directly through the model-level seam 04-VALIDATION.md prescribes — a real
// torn read needs a writer racing every fingerprint, which belongs to
// internal/gsd's own test, not to a frozen frame.
func TestGoldenRecapStale(t *testing.T) {
	m, _ := recapFixtureModel(t)
	m.recapStale = true
	got := renderRecapFrame(t, m, 80, 24)
	goldenBytes(t, "golden-recap-stale-80x24", got, render.Profile{})

	if !strings.Contains(footerRow(got), staleLabel) {
		t.Errorf("the frozen frame does not carry the %q badge:\n%s", staleLabel, got)
	}
	if strings.Contains(got, updatingLabel) {
		t.Errorf("the stale frame carries `updating…` too:\n%s", got)
	}
	assertRecapFits(t, m)
}

// TestGoldenRecapUpdating freezes D-16's in-flight frame at 80x24: the fixture
// with the burst window open — a write has been observed and no parse has
// published since. The badge is the loud register, so it is frozen beside the
// quiet one to make the difference between the two frames a byte-level fact.
func TestGoldenRecapUpdating(t *testing.T) {
	m, _ := recapFixtureModel(t)
	m.recapUpdating = true
	got := renderRecapFrame(t, m, 80, 24)
	goldenBytes(t, "golden-recap-updating-80x24", got, render.Profile{})

	if !strings.Contains(footerRow(got), updatingLabel) {
		t.Errorf("the frozen frame does not carry the `updating…` literal:\n%s", got)
	}
	if strings.Contains(footerRow(got), staleLabel) {
		t.Errorf("the in-flight frame carries the stale badge too:\n%s", got)
	}
	assertRecapFits(t, m)
}

// TestTornKeepsLastGood is D-15's proof at the model level: a torn or failed
// read never displaces the model on screen, never blanks it and never passes
// unnoticed — the badge discloses the lag and only a clean publication clears
// it. The structural-problem leg pins the decision's other half: trouble inside
// a well-formed parse is the Warming section's business, not the badge's.
func TestTornKeepsLastGood(t *testing.T) {
	t.Run("a torn parse keeps the good model's frame and raises the badge", func(t *testing.T) {
		m := switchTestModel(t, 24)
		enterRecapView(t, m)
		good := m.render()

		m.Update(planningMsg{gen: m.planningGen, model: tornFixture()})

		after := m.render()
		if frameWithoutFooter(after) != frameWithoutFooter(good) {
			t.Errorf("the torn parse moved the body:\n got:\n%s\n want:\n%s",
				frameWithoutFooter(after), frameWithoutFooter(good))
		}
		if strings.Contains(after, "Torn Snapshot") {
			t.Errorf("the torn snapshot's figures reached the frame:\n%s", after)
		}
		if !m.recapStale {
			t.Error("recapStale = false after a torn parse over a good model")
		}
		if !strings.Contains(footerRow(after), staleLabel) {
			t.Errorf("the footer does not carry %q after a torn parse:\n%s", staleLabel, footerRow(after))
		}

		// Only a clean publication clears it, and it restores the frame exactly:
		// the badge was the only byte the torn read added.
		m.Update(planningMsg{gen: m.planningGen, model: switchFixture()})
		if m.recapStale {
			t.Error("recapStale = true after a clean parse")
		}
		if again := m.render(); again != good {
			t.Errorf("a clean parse did not restore the frame byte for byte:\n got:\n%s\n want:\n%s", again, good)
		}
	})

	t.Run("a failed parse keeps the last good model too, and discloses it", func(t *testing.T) {
		m := switchTestModel(t, 24)
		enterRecapView(t, m)
		good := m.render()

		m.Update(planningMsg{gen: m.planningGen, err: errors.New("the root vanished")})

		after := m.render()
		if frameWithoutFooter(after) != frameWithoutFooter(good) {
			t.Errorf("a failed parse moved the body:\n%s", after)
		}
		if strings.Contains(after, recapLoadError) {
			t.Errorf("a failed re-parse rendered the no-model retry line over a good model:\n%s", after)
		}
		if !m.recapStale {
			t.Error("recapStale = false after a failed parse over a good model")
		}
		if !strings.Contains(footerRow(after), staleLabel) {
			t.Errorf("the failed parse is not disclosed in the state zone:\n%s", footerRow(after))
		}
	})

	t.Run("a torn first parse publishes with the badge rather than a blank body", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		installStubSource(m)
		m.recapParse = func() (gsd.Model, error) { return tornFixture(), nil }
		enterRecapView(t, m)

		frame := m.render()
		if !m.recap.valid {
			t.Fatal("the torn first parse published no model at all")
		}
		if !strings.Contains(frame, "Torn Snapshot") {
			t.Errorf("the first torn read left the body blank instead of showing the settled snapshot:\n%s", frame)
		}
		if !strings.Contains(footerRow(frame), staleLabel) {
			t.Errorf("the first torn read carries no %q badge:\n%s", staleLabel, footerRow(frame))
		}
	})

	t.Run("a structural problem inside a well-formed parse raises no badge", func(t *testing.T) {
		m := switchTestModel(t, 24)
		enterRecapView(t, m)

		m.Update(planningMsg{gen: m.planningGen, model: problemFixture()})

		frame := m.render()
		if m.recapStale || m.recapUpdating {
			t.Errorf("a vocabulary problem raised a freshness badge (stale=%v, updating=%v)",
				m.recapStale, m.recapUpdating)
		}
		if zone := footerRow(frame); strings.Contains(zone, staleLabel) || strings.Contains(zone, updatingLabel) {
			t.Errorf("the frame's state zone carries a freshness literal over a well-formed parse:\n%s", zone)
		}
		// The Warming block is the root's second column, and the statement is
		// wider than that column at 80 cells: it is asserted at logical-line
		// resolution, where the frame's own cells stitched back give the line the
		// model composed. The no-badge assertion above stands on the frame's bytes.
		_, right := foldColumns(t, m)
		if !strings.Contains(strings.Join(right, "\n"), "parse problems: 1 (0 high, 0 medium, 1 low)") {
			t.Errorf("the structural problem did not render in the Warming section:\n%s", strings.Join(right, "\n"))
		}
	})
}

// TestRecapFreshness is D-16's proof: at most one freshness literal is ever in
// the frame and `updating…` outranks `stale`; the two registers differ; nothing
// but a publication clears either one — not time, not a tick, not a retired
// source; and a frame with neither flag set carries not one byte the frozen
// goldens did not already carry.
func TestRecapFreshness(t *testing.T) {
	t.Run("one literal at a time, updating first", func(t *testing.T) {
		m := switchTestModel(t, 24)
		enterRecapView(t, m)

		m.recapStale = true
		stale := m.render()
		if !strings.Contains(footerRow(stale), staleLabel) {
			t.Errorf("the footer lacks %q while the stale flag is set:\n%s", staleLabel, footerRow(stale))
		}
		if strings.Contains(footerRow(stale), updatingLabel) {
			t.Errorf("`updating…` is present while only the stale flag is set:\n%s", footerRow(stale))
		}

		m.recapUpdating = true
		both := m.render()
		if !strings.Contains(footerRow(both), updatingLabel) {
			t.Errorf("the footer lacks `updating…` while both flags are set:\n%s", footerRow(both))
		}
		if strings.Contains(footerRow(both), staleLabel) {
			t.Errorf("both freshness literals are in one frame:\n%s", footerRow(both))
		}
	})

	t.Run("an unflagged frame carries not one byte more than the frozen one", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		plain := renderRecapFrame(t, m, 80, 24)

		m.recapStale = true
		stale := renderRecapFrame(t, m, 80, 24)
		if frameWithoutFooter(stale) != frameWithoutFooter(plain) {
			t.Errorf("the stale badge moved a body byte:\n got:\n%s\n want:\n%s",
				frameWithoutFooter(stale), frameWithoutFooter(plain))
		}
		if want := staleLabel + zoneGap + footerRow(plain); footerRow(stale) != want {
			t.Errorf("the stale footer is %q, want %q", footerRow(stale), want)
		}

		// Time passes and the flag stays: both literals clear on a publication
		// and on nothing else.
		for range 3 {
			m.Update(labelTickMsg(time.Now()))
		}
		if !m.recapStale || !strings.Contains(footerRow(m.render()), staleLabel) {
			t.Error("a label tick cleared the stale badge")
		}

		m.recapUpdating = true
		updating := renderRecapFrame(t, m, 80, 24)
		if want := updatingLabel + zoneGap + footerRow(plain); footerRow(updating) != want {
			t.Errorf("the in-flight footer is %q, want %q", footerRow(updating), want)
		}
		if strings.Contains(footerRow(updating), staleLabel) {
			t.Errorf("the in-flight frame carries the stale badge too:\n%s", footerRow(updating))
		}
		for range 3 {
			m.Update(labelTickMsg(time.Now()))
		}
		if !m.recapUpdating || !strings.Contains(footerRow(m.render()), updatingLabel) {
			t.Error("a label tick cleared the in-flight literal")
		}
	})

	t.Run("the registers differ: bold red for updating, dim for stale", func(t *testing.T) {
		m := newTestModel(render.Profile{Enabled: true})
		m.width, m.height = 80, 24
		installStubSource(m)
		m.recapParse = func() (gsd.Model, error) { return switchFixture(), nil }
		enterRecapView(t, m)

		m.recapUpdating = true
		got := m.render()
		if !strings.Contains(got, render.SGRBoldRed+updatingLabel+render.SGRReset) {
			t.Error("`updating…` is not rendered in the bold red register")
		}

		m.recapUpdating, m.recapStale = false, true
		got = m.render()
		if !strings.Contains(got, render.SGRDim+staleLabel+render.SGRReset) {
			t.Error("`stale` is not rendered in the dim register")
		}
		if strings.Contains(got, render.SGRBoldRed) {
			t.Error("a stale frame carries the bold red register")
		}
	})

	t.Run("the in-flight flag cannot be set or stuck without a live source", func(t *testing.T) {
		m := switchTestModel(t, 24)
		enterRecapView(t, m)
		if m.recapUpdating {
			t.Fatal("the updating flag is set on a quiet frame")
		}

		// A retired epoch's announcement is dropped on the guard, so a source the
		// user has left cannot reopen the window...
		m.Update(planningBusyMsg{gen: m.planningGen - 1})
		if m.recapUpdating {
			t.Error("a retired source's busy announcement set the updating flag")
		}
		// ...and the live source's does, until that source publishes.
		m.Update(planningBusyMsg{gen: m.planningGen})
		if !m.recapUpdating {
			t.Fatal("a live busy announcement did not set the updating flag")
		}
		m.Update(planningMsg{gen: m.planningGen, err: errors.New("mid-write")})
		if m.recapUpdating {
			t.Error("the updating flag survived a publication")
		}

		// Nothing in the frame's time can set it either: only a source can.
		for range 3 {
			m.Update(labelTickMsg(time.Now()))
		}
		if m.recapUpdating {
			t.Error("a label tick set the updating flag")
		}
	})

	t.Run("the badge cannot follow the user onto the log's footer", func(t *testing.T) {
		m := switchTestModel(t, 24)
		enterRecapView(t, m)
		m.recapUpdating = true

		// Esc is the way out of the recap now: Tab walks the blocks' focus cycle
		// inside it (rule 4).
		m.Update(escMsg())
		if m.view != viewLog {
			t.Fatalf("Esc left the model on view %v, want the log", m.view)
		}
		if got := m.render(); strings.Contains(got, updatingLabel) || strings.Contains(got, staleLabel) {
			t.Errorf("a freshness literal reached the log view's frame:\n%s", got)
		}
	})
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
		// The same source wiring the harness uses, so the parse is the only
		// difference between the two models: a second model whose production
		// source also registered a watch set would be comparing two wirings as
		// well as two parses, and the banner its failed registration raises would
		// be a difference this test claims to be about the fixture's contents.
		installStubSource(m2)
		m2.recapParse = func() (gsd.Model, error) { return parsedAgain, nil }
		enterRecapView(t, m2)
		// A measurement is not part of the parse, and so is not part of the
		// provenance this test proves: neither model carries measured figures,
		// because a comparison of two frames that differed only in a planted
		// figure would prove nothing about the parse. The bytes compared here are
		// the bytes on disk.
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

// clearDivergences is the model seam the annotation's other side is rendered
// from: 04-06's real fixture parse with the project's and every phase's
// divergence lists emptied. It is deliberately not a second fixture tree — a
// tree whose counts agree declares different numbers, so the two frames would
// differ in the figures themselves — and not a hand-built model, which would
// break the provenance rule the phase's goldens hold to. The only other fields
// touched are the derived pointers, re-aliased into the copied inventory so the
// glyphs resolve against the copy (gsd publishes them as aliases of the
// inventory's own elements).
func clearDivergences(parsed gsd.Model) gsd.Model {
	clear := parsed
	clear.Divergences = []gsd.Divergence{}
	clear.Phases = append([]gsd.Phase(nil), parsed.Phases...)
	for i := range clear.Phases {
		clear.Phases[i].Divergences = []gsd.Divergence{}
	}
	reanchor := func(pointer *gsd.Phase) *gsd.Phase {
		for i := range parsed.Phases {
			if &parsed.Phases[i] == pointer {
				return &clear.Phases[i]
			}
		}
		return pointer
	}
	clear.Project.Current = reanchor(parsed.Project.Current)
	clear.Project.LastComplete = reanchor(parsed.Project.LastComplete)
	return clear
}

// TestRecapKPIAnnotation is D-09's visibility proof, both directions of T-04-21:
// an annotation shown where the sources agree, or hidden where they differ,
// would invert the phase's central claim about which number to trust. The
// diverging frame is the fixture's real parse; the agreeing frame is that same
// parse with its divergence lists emptied (the model seam), and the two are
// required to differ in exactly the annotation's cells — asserted by removing
// the annotation bytes from the diverging frame and requiring the agreeing
// frame back exactly, row by row, which also covers the cells the inline
// annotation shifts.
func TestRecapKPIAnnotation(t *testing.T) {
	m, parsed := recapFixtureModel(t)
	if len(parsed.Divergences) == 0 {
		t.Fatal("the fixture publishes no project-level divergence, so the annotation assertion would be vacuous")
	}

	diverging := renderRecapFrame(t, m, 80, 24)

	// The annotations the model's own helper produces, in the model's order:
	// the frame must carry each one, so "present where the sources differ" is
	// asserted rather than left to the frozen bytes.
	annotations := make([]string, 0, len(parsed.Divergences))
	for _, d := range parsed.Divergences {
		annotation := m.recapDivergenceAnnotation(d)
		if annotation == "" {
			t.Fatalf("the divergence %+v produced no annotation text", d)
		}
		annotations = append(annotations, annotation)
		if !strings.Contains(diverging, annotation) {
			t.Errorf("the diverging frame lacks the annotation %q for %+v:\n%s", annotation, d, diverging)
		}
	}

	// The figures on the line are the published ones — the derived pair in
	// front, the declaring source's pair behind, both read from the model and
	// never recomputed here.
	bySubject := map[string]gsd.Divergence{}
	for _, d := range parsed.Divergences {
		bySubject[d.Subject] = d
	}
	phases, plans := bySubject["phases"], bySubject["plans"]
	wantLine := fmt.Sprintf("%sphases %d/%d (state: %d/%d) · plans %d/%d (state: %d/%d)",
		render.RecapIndent,
		parsed.Totals.CompletePhases, parsed.Totals.Phases, phases.DeclaredDone, phases.DeclaredTotal,
		parsed.Totals.Summaries, parsed.Totals.Plans, plans.DeclaredDone, plans.DeclaredTotal)
	// The progress line is read at logical-line resolution: the pair of
	// annotations is what makes the line wider than the root's second column at
	// 80 cells, so the frame carries it as the two lines the column's width made
	// of it and the sentence is what the stitch restores.
	divergingLeft, divergingRight := foldColumns(t, m)
	if joined := strings.Join(divergingRight, "\n"); !strings.Contains(joined, wantLine) {
		t.Errorf("the progress line is not the published pairs in D-09's shape:\n got: %s\nwant: %s", joined, wantLine)
	}

	// The other direction: the same parse with its divergence lists emptied.
	clear := clearDivergences(parsed)
	if len(clear.Divergences) != 0 {
		t.Fatalf("the cleared model still publishes %d project divergences", len(clear.Divergences))
	}
	agreeingModel := renderRecapModel(t, clear)
	agreeing := renderRecapFrame(t, agreeingModel, 80, 24)

	if diverging == agreeing {
		t.Fatal("the two frames are byte-identical, so the annotation's visibility is unproven")
	}
	for _, annotation := range annotations {
		if strings.Contains(agreeing, annotation) {
			t.Errorf("the agreeing frame carries the annotation %q:\n%s", annotation, agreeing)
		}
	}
	// The assertion stated as copy, not only as the annotation's own bytes: a
	// project whose sources agree carries no annotation text at all.
	for _, absent := range []string{"(state: ", "(ROADMAP: "} {
		if strings.Contains(agreeing, absent) {
			t.Errorf("the agreeing frame carries annotation copy %q:\n%s", absent, agreeing)
		}
	}

	// Exactly the annotation's cells, read at logical-line resolution: removing
	// the annotation bytes from the diverging frame's own columns must restore
	// the agreeing frame's content, and exactly one logical line may carry them.
	// The unit is the line and not the frame's row because the annotation is what
	// makes the annotated line wider than the root's second column: the diverging
	// frame wraps it where the agreeing one does not, and every row beneath it
	// shifts by one. That shift is the column's layout, not content — the
	// content is what the two columns' own lines say. The comparison drops
	// trailing padding on both sides for the same reason: the frame pads every
	// row to the pane, and a logical line's wrapped pieces are read back padded.
	agreeingLeft, agreeingRight := foldColumns(t, agreeingModel)
	if got, want := strings.Join(divergingLeft, "\n"), strings.Join(agreeingLeft, "\n"); got != want {
		t.Errorf("the annotation moved the left column:\n got: %q\nwant: %q", got, want)
	}
	if len(divergingRight) != len(agreeingRight) {
		t.Fatalf("the columns hold %d and %d logical lines, want the same:\n got: %q\nwant: %q",
			len(divergingRight), len(agreeingRight), divergingRight, agreeingRight)
	}
	moved := 0
	for i := range divergingRight {
		if divergingRight[i] == agreeingRight[i] {
			continue
		}
		moved++
		restored := divergingRight[i]
		for _, annotation := range annotations {
			restored = strings.ReplaceAll(restored, annotation, "")
		}
		if restored, want := strings.TrimRight(restored, " "), strings.TrimRight(agreeingRight[i], " "); restored != want {
			t.Errorf("logical line %d differs outside the annotation:\n got: %q\nwant: %q", i, restored, want)
		}
	}
	// One line carries both project annotations: the progress line is where the
	// pair attaches, and nothing else in the column moved.
	if moved != 1 {
		t.Errorf("%d logical lines differ between the frames, want the one progress line they belong on", moved)
	}

	t.Run("the annotation is dim and the figure it annotates is not", func(t *testing.T) {
		coloured := newTestModel(render.Profile{Enabled: true})
		coloured.width, coloured.height = 80, 24
		installStubSource(coloured)
		coloured.recapParse = func() (gsd.Model, error) { return parsed, nil }
		enterRecapView(t, coloured)

		frame := coloured.render()
		for _, d := range parsed.Divergences {
			// The plain spelling from the monochrome model — same production
			// helper, same divergence, styling off — so the register is asserted
			// as the wrap around the known plain text rather than as the
			// helper's own output compared with itself.
			plain := m.recapDivergenceAnnotation(d)
			if !strings.Contains(frame, render.SGRDim+plain) {
				t.Errorf("the annotation %q is not in the dim register:\n%q", plain, frame)
			}
			// The other half of the register rule: the annotation is never drawn
			// in the figure's own tone. The span's reset is not asserted inside
			// the annotation's bytes because the block wraps the row: the drawn
			// piece the annotation starts on closes the register where the piece
			// ends, and pinning the reset's cell would be pinning the wrap.
			if strings.Contains(frame, render.SGRBoldYellow+plain) {
				t.Errorf("the annotation %q is drawn in the figures' register:\n%q", plain, frame)
			}
		}
		// The derived figure stays the authoritative number, drawn in its own
		// tone: the annotation's leading space lives inside the dim span, so the
		// figure runs straight from its tone into the dim register with no
		// unstyled cells between them.
		if !strings.Contains(frame, render.SGRBoldYellow+"0/2"+render.SGRDim) {
			t.Errorf("the derived figure does not run into the dim annotation:\n%q", frame)
		}
	})

	t.Run("the no-annotation frame is frozen at 80x24", func(t *testing.T) {
		clearModel := renderRecapModel(t, clearDivergences(parsed))
		got := renderRecapFrame(t, clearModel, 80, 24)
		goldenBytes(t, "golden-recap-kpi-clear-80x24", got, render.Profile{})

		for _, absent := range []string{"(state: ", "(ROADMAP: "} {
			if strings.Contains(got, absent) {
				t.Errorf("the frozen frame carries annotation copy %q:\n%s", absent, got)
			}
		}
		// The frame is the report, not a placeholder: the figures are all still
		// there — the annotation's absence is a visibility fact, never a missing
		// number. The figures live in the root's second column, so they are read
		// at logical-line resolution: the column's width wraps the verification
		// clause mid-sentence and the sentence is what the stitch restores.
		_, right := foldColumns(t, clearModel)
		report := strings.Join(right, "\n")
		for _, want := range []string{
			"phases 0/2 · plans 0/2",
			"coverage 0% (0/2 plans)",
			render.RecapBullet + " verification: 1 gaps, 1 human checkpoints",
			render.RecapBullet + " blocked UAT: 1",
			render.RecapBullet + " parse problems: none",
		} {
			if !strings.Contains(report, want) {
				t.Errorf("the frozen no-annotation frame's report lacks %q:\n%s", want, report)
			}
		}
	})

}

// TestRecapKPILevels is D-09's level rule: a divergence is annotated at the
// level whose figure it contradicts, and a phase's own figures are its own. The
// fixture's phase 1 declares counts its artifacts do not match, so its page
// carries the annotation naming the ROADMAP as the declaring source; phase 2's
// declared counts agree, so its page carries no annotation — both read from the
// real parse, never from the rendered bytes alone.
func TestRecapKPILevels(t *testing.T) {
	t.Run("the phase's divergences annotate its own row, naming the declaring source", func(t *testing.T) {
		m, parsed := recapFixtureModel(t)
		if len(parsed.Phases[0].Divergences) == 0 {
			t.Fatal("the fixture's diverging phase publishes no divergence, so the assertion would be vacuous")
		}
		enterFixturePhase(t, m, "1")
		// The annotations ride the page's head — the identity row, unboxed chrome
		// above the band — which is where the mirror's row went.
		head := strings.Join(rowTexts(m.recapPage().head), "\n")

		for _, d := range parsed.Phases[0].Divergences {
			if annotation := m.recapDivergenceAnnotation(d); !strings.Contains(head, annotation) {
				t.Errorf("the phase's page lacks the annotation %q for %+v:\n%s", annotation, d, head)
			}
		}
		// The declaring source is named, and both of the phase's divergences are
		// the ROADMAP's: the phase-level half of the rule the project level proves
		// against STATE.md.
		for _, want := range []string{"(ROADMAP: 2/2)", "(ROADMAP: 1/1)"} {
			if !strings.Contains(head, want) {
				t.Errorf("the phase's page lacks the ROADMAP-sourced annotation %q:\n%s", want, head)
			}
		}
		if strings.Contains(head, "(state: ") {
			t.Errorf("the phase's page names STATE.md, which publishes no phase-level divergence:\n%s", head)
		}

		// The agreeing phase: same tree, no annotation anywhere on its page.
		agreeing, agreeingModel := recapFixtureModel(t)
		if len(agreeingModel.Phases[1].Divergences) != 0 {
			t.Fatalf("the fixture's agreeing phase publishes %d divergences", len(agreeingModel.Phases[1].Divergences))
		}
		enterFixturePhase(t, agreeing, "2")
		agreeingHead := strings.Join(rowTexts(agreeing.recapPage().head), "\n")
		for _, absent := range []string{"(ROADMAP: ", "(state: "} {
			if strings.Contains(agreeingHead, absent) {
				t.Errorf("the agreeing phase's page carries annotation copy %q:\n%s", absent, agreeingHead)
			}
		}
	})

	t.Run("the phase's own figures, zeros included, render on its page", func(t *testing.T) {
		m, parsed := recapFixtureModel(t)
		flags := parsed.Phases[1].Flags
		if flags.HumanCheckpoints == 0 || flags.VerificationFailures == 0 || flags.BlockedUAT == 0 {
			t.Fatalf("the fixture's phase 2 no longer carries all three facts: %+v", flags)
		}
		enterFixturePhase(t, m, "2")

		// The band's cards carry the phase's own figures, each through the helper
		// the mirror's line composes from: the phase-level figures are read from
		// Phase.Coverage and Phase.Flags, so a phase can be in trouble while the
		// project total reads zero.
		for _, want := range []struct{ title, figure string }{
			{recapCardCoverage, render.RecapCoverageFigure(parsed.Phases[1].Coverage)},
			{recapCardVerification, render.RecapVerificationFigure(flags)},
			{recapCardBlockedUAT, render.RecapBlockedUATFigure(flags)},
		} {
			if card := pageCard(t, m, want.title); card.figure != want.figure {
				t.Errorf("the %q card reads %q, want the phase's own figure %q", want.title, card.figure, want.figure)
			}
		}

		// The other direction: the fixture's phase 1 carries no facts at all, and
		// its page prints all three zeros rather than an empty band.
		zero, zeroModel := recapFixtureModel(t)
		if zf := zeroModel.Phases[0].Flags; zf != (gsd.Flags{}) {
			t.Fatalf("the fixture's zero phase no longer carries zero flags: %+v", zf)
		}
		enterFixturePhase(t, zero, "1")
		for _, want := range []struct{ title, figure string }{
			{recapCardCoverage, render.RecapCoverageFigure(zeroModel.Phases[0].Coverage)},
			{recapCardVerification, render.RecapVerificationFigure(gsd.Flags{})},
			{recapCardBlockedUAT, render.RecapBlockedUATFigure(gsd.Flags{})},
		} {
			if card := pageCard(t, zero, want.title); card.figure != want.figure {
				t.Errorf("the zero phase's %q card reads %q, want %q", want.title, card.figure, want.figure)
			}
		}
	})

	t.Run("a phase's figures are visible where the project total reads zero", func(t *testing.T) {
		// The literal case is inexpressible in one fixture tree — the project
		// total is the phase-wise sum — so it is exercised through the model seam,
		// the mechanism the annotation's agreeing frame established: a real parse
		// with Totals.Flags zeroed and nothing else touched. RecomputeTotals is
		// deliberately not called afterwards; it refills the field from the
		// phases, and the un-refilled state is the case.
		_, parsed := recapFixtureModel(t)
		if parsed.Totals.Flags == (gsd.Flags{}) {
			t.Fatal("the fixture's project total is already zero, so the case would be vacuous")
		}
		seam := parsed
		seam.Totals.Flags = gsd.Flags{}

		root := renderRecapModel(t, seam)
		// The root's figures live in its second column, so they are read at
		// logical-line resolution: the column's width wraps this clause at 80
		// cells and the line the model composed is what the stitch restores.
		_, rootRight := foldColumns(t, root)
		if !strings.Contains(strings.Join(rootRight, "\n"), render.RecapBullet+" verification: 0 gaps, 0 human checkpoints") {
			t.Errorf("the zeroed project total did not render its zeros:\n%s", strings.Join(rootRight, "\n"))
		}

		phase := renderRecapModel(t, seam)
		enterFixturePhase(t, phase, "2")
		for _, want := range []struct{ title, figure string }{
			{recapCardVerification, render.RecapVerificationFigure(parsed.Phases[1].Flags)},
			{recapCardBlockedUAT, render.RecapBlockedUATFigure(parsed.Phases[1].Flags)},
		} {
			if card := pageCard(t, phase, want.title); card.figure != want.figure {
				t.Errorf("the phase's page lost its own %q figure behind the zeroed project total: %q, want %q",
					want.title, card.figure, want.figure)
			}
		}
	})
}

// TestRecapKPIRules holds the three flagged rules this plan committed to as
// tests rather than paragraphs: one phase can be counted in all three figures
// at once, every figure prints its zero, and the figures hold their fixed
// order. The units are the model's own — a phase's verification, the plans that
// declared `autonomous: false` and the blocked UAT items — and a verification
// failure attaches to a phase and never to a plan (flags.go), so no assertion
// here is phrased as a plan carrying one. It also holds the frames the rules
// live in: the narrow-tier phase golden and the digest table of every golden
// this plan did not move.
func TestRecapKPIRules(t *testing.T) {
	t.Run("adjacency: one phase is counted in all three figures at once", func(t *testing.T) {
		m, parsed := recapFixtureModel(t)
		flags := parsed.Phases[1].Flags
		if flags.VerificationFailures == 0 || flags.HumanCheckpoints == 0 || flags.BlockedUAT == 0 {
			t.Fatalf("the fixture's phase 2 does not carry all three facts at once: %+v", flags)
		}

		// The same entity, on its own page: the phase's band carries all three
		// figures, so the adjacency is visible at the level where a single entity
		// holding all three can be told from three separate phases.
		enterFixturePhase(t, m, "2")
		for _, want := range []struct{ title, figure string }{
			{recapCardVerification, render.RecapVerificationFigure(flags)},
			{recapCardBlockedUAT, render.RecapBlockedUATFigure(flags)},
		} {
			if card := pageCard(t, m, want.title); card.figure != want.figure {
				t.Errorf("the phase's %q card reads %q, want %q", want.title, card.figure, want.figure)
			}
		}
		// And on the frame the reader has, not only on the page model: one entity,
		// both readings on its own page at once. The band's cards wrap a figure
		// wider than their interior, so the reading tolerates the wrap.
		frame := renderRecapFrame(t, m, 80, 24)
		for _, want := range []string{
			render.RecapVerificationFigure(flags),
			render.RecapBlockedUATFigure(flags),
		} {
			if !frameCarriesText(frame, want) {
				t.Errorf("the phase's frame lacks %q:\n%s", want, frame)
			}
		}
	})

	t.Run("empty: every figure prints its zero", func(t *testing.T) {
		// Asserted on a frame, not on the model: the guarantee is about what a
		// reader meets, and a card that vanished at zero would be
		// indistinguishable from a computation that never ran. The fixture's
		// phase 1 carries no facts at all.
		m, parsed := recapFixtureModel(t)
		if flags := parsed.Phases[0].Flags; flags != (gsd.Flags{}) {
			t.Fatalf("the fixture's phase 1 no longer carries zero facts: %+v", flags)
		}
		enterFixturePhase(t, m, "1")
		for _, want := range []struct{ title, figure string }{
			{recapCardCoverage, render.RecapCoverageFigure(parsed.Phases[0].Coverage)},
			{recapCardVerification, render.RecapVerificationFigure(gsd.Flags{})},
			{recapCardBlockedUAT, render.RecapBlockedUATFigure(gsd.Flags{})},
		} {
			if card := pageCard(t, m, want.title); card.figure != want.figure {
				t.Errorf("the zero phase's %q card reads %q, want %q", want.title, card.figure, want.figure)
			}
		}
		frame := renderRecapFrame(t, m, 80, 24)
		for _, want := range []string{
			render.RecapCoverageFigure(parsed.Phases[0].Coverage),
			render.RecapVerificationFigure(gsd.Flags{}),
			render.RecapBlockedUATFigure(gsd.Flags{}),
		} {
			if !frameCarriesText(frame, want) {
				t.Errorf("the zero frame lacks %q:\n%s", want, frame)
			}
		}
	})

	t.Run("ordering: the figures hold their fixed order on every frame", func(t *testing.T) {
		// The band's order is fixed at the page level — Coverage, then
		// Verification, then Blocked UAT — so a reader learns where each figure
		// lives; the root's Warming entries are asserted by position in the body,
		// which is the same claim on the other surface.
		ordered := func(t *testing.T, name, body string) {
			t.Helper()
			verification := strings.Index(body, "verification:")
			checkpoints := strings.Index(body, "human checkpoints")
			blocked := strings.Index(body, "blocked UAT:")
			if verification < 0 || checkpoints < 0 || blocked < 0 {
				t.Fatalf("%s: not all three figures are present:\n%s", name, body)
			}
			if !(verification < checkpoints && checkpoints < blocked) {
				t.Errorf("%s: the figures are out of order (verification %d, checkpoints %d, blocked UAT %d):\n%s",
					name, verification, checkpoints, blocked, body)
			}
		}

		root, _ := recapFixtureModel(t)
		ordered(t, "the project frame", strings.Join(rowTexts(root.recapBody()), "\n"))

		for _, tc := range []struct{ name, phase string }{{"the phase page", "2"}, {"the zero phase page", "1"}} {
			m, _ := recapFixtureModel(t)
			enterFixturePhase(t, m, tc.phase)
			coverage := pageCardIndex(m, recapCardCoverage)
			verification := pageCardIndex(m, recapCardVerification)
			blocked := pageCardIndex(m, recapCardBlockedUAT)
			if coverage < 0 || verification < 0 || blocked < 0 {
				t.Fatalf("%s: the band is missing a card (%d, %d, %d)", tc.name, coverage, verification, blocked)
			}
			if !(coverage < verification && verification < blocked) {
				t.Errorf("%s: the cards are out of order (coverage %d, verification %d, blocked UAT %d)",
					tc.name, coverage, verification, blocked)
			}
			// The order is what the reader sees, so it is asserted on the frame
			// too: the three labels are met in the band's fixed order, left to
			// right when the cards sit across and top to bottom when they stack.
			body := stripSGR(renderRecapFrame(t, m, 80, 24))
			labels := []int{
				strings.Index(body, recapCardCoverage),
				strings.Index(body, recapCardVerification),
				strings.Index(body, recapCardBlockedUAT),
			}
			if labels[0] < 0 || labels[1] < 0 || labels[2] < 0 {
				t.Fatalf("%s: the frame is missing a card label (%v):\n%s", tc.name, labels, body)
			}
			if !(labels[0] < labels[1] && labels[1] < labels[2]) {
				t.Errorf("%s: the frame's cards are out of order (coverage %d, verification %d, blocked UAT %d):\n%s",
					tc.name, labels[0], labels[1], labels[2], body)
			}
		}
	})

	t.Run("one grammar, two surfaces: the block's rows are the mirror's own lines", func(t *testing.T) {
		m, parsed := recapFixtureModel(t)
		warming := placedBlock(t, m, recapBlockWarming)
		if got, want := strings.Join(rowTexts(warming.spec.rows), "\n"), strings.Join(render.RecapWarmingLines(parsed), "\n"); got != want {
			t.Errorf("the Warming block's rows have drifted from the mirror's:\n got: %q\nwant: %q", got, want)
		}
		// The block's body is the shared builder's output and nothing else, so a
		// second spelling written beside it cannot appear in the frame.
		if got, want := strings.Join(m.recapWarmingBody(parsed), "\n"), strings.Join(render.RecapWarmingLines(parsed), "\n"); got != want {
			t.Errorf("the recap's Warming body has drifted from the mirror's:\n got: %q\nwant: %q", got, want)
		}
		// The coverage figure has one spelling too: the root's Position block
		// renders the mirror's line (render.RecapPositionLines), so the two
		// surfaces name the same reading. The row's styling is the presentation's
		// split of the mirror's line into a dim label and a toned figure, so the
		// comparison is made against the SGR-stripped rows: the bytes under the
		// colour are the mirror's own, unchanged.
		position := placedBlock(t, m, recapBlockPosition)
		coverage := render.RecapIndent + render.RecapCoverageLine(parsed)
		if !containsLine(strippedRowTexts(position.spec.rows), coverage) {
			t.Errorf("the Position block lacks the mirror's coverage line %q:\n%q",
				coverage, strippedRowTexts(position.spec.rows))
		}
		// The phase band's three cards are the same grammar on the other
		// level: each figure is the mirror's own helper applied to the phase's
		// numbers, never a second Sprintf written beside it, so a reader who
		// learned the mirror's line reads the band without relearning a
		// figure (D-10). The mirror's own lines end with the same helpers'
		// bytes — the figure is the helper's output on both surfaces.
		enterFixturePhase(t, m, "2")
		phase := parsed.Phases[1]
		for _, want := range []struct{ title, figure string }{
			{recapCardCoverage, render.RecapCoverageFigure(phase.Coverage)},
			{recapCardVerification, render.RecapVerificationFigure(phase.Flags)},
			{recapCardBlockedUAT, render.RecapBlockedUATFigure(phase.Flags)},
		} {
			if got := pageCard(t, m, want.title).figure; got != want.figure {
				t.Errorf("the phase band's %q card spells %q; the mirror's helper spells %q for the same phase",
					want.title, got, want.figure)
			}
		}
		for _, want := range []struct{ prefix, figure string }{
			{"verification: ", render.RecapVerificationFigure(parsed.Totals.Flags)},
			{"blocked UAT: ", render.RecapBlockedUATFigure(parsed.Totals.Flags)},
		} {
			line := ""
			for _, entry := range render.RecapWarmingLines(parsed) {
				if strings.HasSuffix(entry, want.prefix+want.figure) {
					line = entry
					break
				}
			}
			if line == "" {
				t.Errorf("the mirror's Warming lines carry no %q ending in %q:\n%q",
					want.prefix, want.figure, render.RecapWarmingLines(parsed))
			}
		}
	})

	t.Run("the narrow-tier phase frame is frozen at 45x24", func(t *testing.T) {
		m, parsed := recapFixtureModel(t)
		enterFixturePhase(t, m, "2")

		got := renderRecapFrame(t, m, 45, 24)
		goldenBytes(t, "golden-recap-kpi-phase-45x24", got, render.Profile{})

		// The width a herdr pane actually is, and the figures are all readable in
		// it: nothing was cut to fit (T-04-25). The band stacks at this tier, so
		// each card is its label and figure on one line and both are read off the
		// frame the reader has; the labels and figures are the page's own, so a
		// respelling in the composer would fail here.
		for _, title := range []string{recapCardCoverage, recapCardVerification, recapCardBlockedUAT} {
			card := pageCard(t, m, title)
			if want := card.title + "  " + card.figure; !strings.Contains(got, want) {
				t.Errorf("the 45-cell phase frame lacks the %q card's line %q:\n%s", title, want, got)
			}
		}
		if flags := parsed.Phases[1].Flags; !strings.Contains(got, render.RecapVerificationFigure(flags)) {
			t.Errorf("the 45-cell phase frame lacks the phase's own verification figure %q:\n%s",
				render.RecapVerificationFigure(flags), got)
		}
		if strings.ContainsRune(got, '\x1b') {
			t.Errorf("the frozen 45-cell frame carries an ESC byte under the monochrome profile:\n%s", got)
		}
	})

	t.Run("every KPI frame fits its pane at all three tiers, with no ESC byte", func(t *testing.T) {
		root, parsed := recapFixtureModel(t)
		assertKPIFrameFits(t, root)

		phase, _ := recapFixtureModel(t)
		enterFixturePhase(t, phase, "2")
		assertKPIFrameFits(t, phase)

		plan, _ := recapFixtureModel(t)
		enterFixturePlan(t, plan, "2", "02-01")
		assertKPIFrameFits(t, plan)

		// The no-annotation frame is a KPI frame too: its absence of annotation is
		// a visibility fact, not an absence of figures.
		clear := renderRecapModel(t, clearDivergences(parsed))
		assertKPIFrameFits(t, clear)
	})

	t.Run("the frames this plan did not move are byte-identical", func(t *testing.T) {
		// The log view's frames are the phase's regression net: each is asserted
		// against a recorded digest rather than regenerated, so a stray byte
		// anywhere in this plan's reach fails here. The six canaries above the
		// exception list keep the digests they carried into the plan; the
		// exceptions are recorded at the bytes they leave so a later regeneration
		// cannot pass off a second move as this one's. Two log frames are
		// exceptions now (260916-vj2): the switch's help text widened the log
		// hint ladder by seven cells, so `live-log-80x24` and
		// `search-zero-matches` move by design — the latter in its marker's
		// truncation as well as the hint. The two recap entries are the plan's
		// own exception list — the state page and the plan page, whose frames an
		// earlier task moved on purpose.
		frozen := map[string]string{
			"compact-30x10.golden":       "4cdc4161feabaf06d6242c844efd9a07b98ff5ddc7600e2528f1b1f583238ac7",
			"compact-44x20.golden":       "ed53473c6fb28f27addd12f7628e5cf17d8abbb92747faa24ec437b4c067425b",
			"full-45x24.golden":          "627da40c7d4559f4fc881c84efcf06851ae3bbbc861ee8b506bd4641a8b0c85c",
			"guard-10x2.golden":          "89f9bbad27230982251287585a96e5bcf90e63fccd5e82b537a60f66063f038e",
			"guard-20x3.golden":          "eb22deec2e85fd4c9ba20eb47c9f3972c931c6909991714b020b5c977e0c8dda",
			"live-log-24x4.golden":       "a7da2368456fdcc81b073ad9217b493bf4e93a37450b85453479eab5300650af",
			"live-log-80x24.golden":      "07e7da6b8a1dceb08ab992910f15303f5b1c925ab8c080c7fe006344b9c984ce",
			"search-zero-matches.golden": "6d76ea2ce35148d997482b4ed394f153e916ba6201b608f30f624d83c629dd6e",
			// The state page: the heading opens the frame's body and the ladder
			// is its own. Re-recorded 260916-vj2: the breadcrumb crumb reads
			// OpenGSD-core.
			"golden-recap-empty-80x24.golden": "6d9f48a3e590b3741575476cb402779cbb6ee8566f35f694d4cfcc3e9dc11a81",
			// The plan page: a second, distinct reason — task 3 placed the page, so
			// its body is the identity head, the card band and the two columns of
			// blocks rather than the legacy path's flat rows. Round 2's reason
			// (moved, unlike the measured frame's): the Execution block's facts lay
			// two across, which is a change inside the window these bytes carry.
			// This quick's task 2 (moved again): the page is two bands — the
			// Execution pair beside the merged Status box, the must-haves beside
			// the summary — so both rows and every column origin moved. This
			// quick's task 3 (moved again): the must-haves sub-headings are the
			// human words — `Truths`, `Artifacts`, `Key links`, `Prohibitions` —
			// and dropping the container line lets the list draw one further
			// wrapped line in the same window. This quick's task 1 (moved again):
			// the first band's 3/4 became 1/2, so the Execution box is as wide as
			// the Status box beside it and its pair — 40 cells against the box's
			// 35-cell content column — draws one fact per line. This quick's
			// rename (moved again): the breadcrumb crumb reads OpenGSD-core.
			"golden-recap-plan-80x24.golden": "7550858e2fb19f3cc996f796d60488421d146901da4d6735f2e6eec4ba9c1a5c",
		}
		for name, want := range frozen {
			raw, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != want {
				t.Errorf("%s moved: digest %s, want the recorded %s", name, got, want)
			}
		}
	})
}

// TestRecapMeasuredPosition is T-04-22's guard rewritten rather than deleted:
// the reserved position is no longer empty, so the test that asserted its
// emptiness asserts its shape instead.
//
// What the old subtest was protecting is kept, in the form the block now has.
// The title is derived text and renders whether or not anything has been
// measured (A-05-11), so the unmeasured case asserts the title in the block's
// top rule and the absence of figure rows inside it — a zero standing where a
// measurement should be would read as a measurement, and a placeholder would
// read as a figure the model does not hold. That is what keeps haveGit and
// haveLoc load-bearing rather than decorative: a row appears exactly when its
// value has landed.
//
// The order inside the block is contractual (A-05-10), and it is asserted on
// the rows rather than on the frame's text: the two figures arrive from two
// independent traversals, so the order they land in is genuinely arbitrary,
// while a frame-level substring check would pass on either arrangement once the
// rows wrap. A reader who has learned the block's shape must not find it
// rearranged by whichever measurement happened to finish first.
func TestRecapMeasuredPosition(t *testing.T) {
	const band = "KPI"

	t.Run("a model that has measured nothing renders the block's title and no figure", func(t *testing.T) {
		// The zero state is asserted on a model that is otherwise fully wired —
		// a landed parse, the recap entered — so it cannot be an artefact of a
		// model that failed to construct.
		m, _ := recapFixtureModel(t)
		m.measured = measuredState{}

		rows := m.recapKPIRows()
		if len(rows) != 0 {
			t.Fatalf("the unmeasured block renders %d rows, want the title alone:\n%q",
				len(rows), rowTexts(rows))
		}
		frame := renderRecapFrame(t, m, 80, 24)
		// The title is drawn, and it is drawn where a title belongs: inside the
		// block's own top rule, at the cells BoxTitled opens the text at. The
		// heading-alone guarantee is the empty block's now — there is no heading
		// row to find, and a frame that lost the title would fail here.
		kpi := placedBlock(t, m, recapBlockKPI)
		row, cell := cellOf(t, strings.Join(m.recap.frame, "\n"), band)
		if want := bandRow(m.recap.placement, kpi.y); row != want {
			t.Errorf("the %q title is drawn at band row %d, want the block's top rule at %d", band, row, want)
		}
		if want := kpi.x + titleInset(); cell != want {
			t.Errorf("the %q title opens at cell %d, want the block's rule at %d", band, cell, want)
		}
		// Neither figure is promised by an empty block: no label, no count
		// and no provenance mark, because a reader meeting any of them would be
		// reading a measurement the model does not hold.
		for _, absent := range []string{"git:", "loc ", measuredMarker} {
			if strings.Contains(frame, absent) {
				t.Errorf("the frame renders %q over an unmeasured position:\n%s", absent, frame)
			}
		}
	})

	t.Run("a measured model renders the code figure and the git figure, in that order", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		rows := m.recapKPIRows()
		// The block's shape is pinned as structure and not as a line count: one
		// group per figure and the groups abutting, the blank row they used to
		// be separated by reclaimed in design round 2. How tall a group is is the
		// width its column has to draw it in — at 80 cells the code figure's
		// clause is wider than the left column's interior and takes two lines
		// where the git figure's takes one — so a count written here would be a
		// count of the wrap.
		locAt, gitAt := measuredCardAt(t, rows, "loc 1,240 code"), measuredCardAt(t, rows, "git: 3 modified")
		if locAt != 0 {
			t.Errorf("the block opens on row %d, want the code figure as its first row:\n%q", locAt, rowTexts(rows))
		}
		if got := strings.TrimSpace(stripSGR(rowTexts(rows)[gitAt-1])); got == "" {
			t.Errorf("the row above the git figure is blank, want the code group's own last line abutting it:\n%q", rowTexts(rows))
		}
		// The boundary the blank row used to draw is the model's own now: the
		// figure's card ends exactly where its group does, which is what keeps
		// every reader of a card's extent from swallowing the next figure.
		if card, group := len(measuredCardLines(t, m, rows, "loc 1,240 code")), len(m.recapKPIGroups()[0]); card != group {
			t.Errorf("the code card reads %d lines where its group holds %d", card, group)
		}

		// A-05-10: the code figure first, the git state after it, each the first
		// row of its own group and each qualified beneath it. The clause is
		// read joined at logical-line resolution: it is a sentence, and the drawn
		// width is what splits it.
		locFigure, locClause := measuredCardClause(t, m, rows, "loc 1,240 code")
		if !strings.Contains(locFigure, "loc 1,240 code · 318 comment · 96 blank") {
			t.Errorf("the code card's figure line is %q, want the three D-15 figures in their order", locFigure)
		}
		gitFigure, gitClause := measuredCardClause(t, m, rows, "git: 3 modified")
		if !strings.Contains(gitFigure, "git: 3 modified · 2 untracked · 1 conflict") {
			t.Errorf("the git card's figure line is %q, want the three D-11 figures", gitFigure)
		}
		if locAt, gitAt := measuredCardAt(t, rows, "loc 1,240 code"), measuredCardAt(t, rows, "git: 3 modified"); locAt >= gitAt {
			t.Errorf("the code card opens at line %d and the git card at %d, want the code figure first", locAt, gitAt)
		}

		// Both figures carry the provenance mark on the line that qualifies them,
		// and it leads that line: a reader scanning the left edge of the clause
		// meets the mark before the age it belongs to.
		for _, clause := range []string{locClause, gitClause} {
			if !strings.HasPrefix(clause, measuredMarker+" ") {
				t.Errorf("the card's clause is %q, want it to lead with the %q mark", clause, measuredMarker)
			}
		}

		// Nothing in this block is selectable: the two figures are readings of
		// the repository rather than runs, so they carry no entity identity and
		// Enter has nothing to open behind them. The command rows are the one
		// selectable kind the block has, and they are selectable exactly while
		// a result stands behind them — this model holds none, so none is
		// rendered.
		for i, row := range rows {
			if row.kind != recapRowText {
				t.Errorf("the block's row %d has kind %v, want a plain text row", i, row.kind)
			}
			if row.id != "" {
				t.Errorf("the block's row %d carries identity %q, so it would be selectable", i, row.id)
			}
		}

		// The other half of the rule: the same block with a held result earns
		// exactly one identity — the command's own name — and it sits on the run's
		// figure line, the line the count is read on and the marker replaces, with
		// the qualifications beneath it read rather than stepped onto. The code
		// and git figures are readings of the repository and stay identity-free
		// beside it.
		run := runFixtureModel(t, runBuild, plantedRunResult())
		runRows := run.recapKPIRows()
		if ids := run.recapSelectableIDs(runRows); len(ids) != 1 || ids[0] != runBuild.label() {
			t.Fatalf("the block with a held %s result carries the cursor path %q, want the one selectable run row",
				runBuild.label(), ids)
		}
		at := -1
		for i, row := range runRows {
			if row.id != "" {
				at = i
			}
		}
		if at < 0 || runRows[at].kind != recapRowBuild || runRows[at].run != runBuild {
			t.Fatalf("the block holds no %s figure line on its cursor path: %q", runBuild.label(), rowTexts(runRows))
		}
		if !strings.Contains(runRows[at].text, "build: 3 errors") {
			t.Errorf("the selectable row is %q, want the run's figure line", runRows[at].text)
		}
		if at+1 >= len(runRows) {
			t.Fatalf("the run's figure line is the block's last row, want the group's clause line beneath it")
		}
		if clause := runRows[at+1]; clause.id != "" || strings.Contains(clause.text, "build: 3 errors") {
			t.Errorf("the line beneath the run's figure is %+v, want the group's unselectable clause line", clause)
		}
	})

	t.Run("the frame carries both figures, each with its own age, and what the walk left out", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		frame := renderRecapFrame(t, m, 80, 24)

		for _, want := range []string{
			band,
			"loc 1,240 code · 318 comment · 96 blank",
			// KPI-02: the omissions are on the figure's own line, so a reader
			// can qualify the number without opening anything. The clause is
			// asserted whole on the row below rather than here — it is longer
			// than the root frame is wide, so a frame-level substring would be
			// a test of where the wrap happened to fall.
			"left out:",
			"git: 3 modified · 2 untracked · 1 conflict",
			// D-17: each figure carries its own age, taken from its own instant
			// and the model's clock seam, never from a clock read at render
			// time — the code figure was walked a minute before the git state,
			// and the two ages say so.
			"1 minute ago",
			"2 minutes ago",
		} {
			if !strings.Contains(frame, want) {
				t.Errorf("the root frame lacks %q:\n%s", want, frame)
			}
		}

		// The omissions clause, whole, on the code figure's clause — the line that
		// qualifies the figure rather than the figure line itself, read joined at
		// logical-line resolution so the assertion is about the sentence and not
		// about where the block's width broke it.
		rows := m.recapKPIRows()
		if _, clause := measuredCardClause(t, m, rows, "loc 1,240 code"); !strings.Contains(clause, "left out: 1 excluded, 1 unresolved") {
			t.Errorf("the code figure's clause does not state what the walk left out:\n%q", rowTexts(rows))
		}

		// The one phrase the block must never spend: "lines of code" is prose
		// about the figure, and the figure's own line already carries the three
		// numbers that say what it is.
		if strings.Contains(frame, "lines of code") {
			t.Errorf("the root frame describes the figure instead of rendering it:\n%s", frame)
		}

		// The block leads the report: its title is drawn in the band's top row,
		// where the Position block's title is drawn too — the two columns open
		// together — and the parse-problems line, which the Warming block carries,
		// stands below them. The titles are read off the frame at the cells the
		// rule puts them in rather than off the rows, because the titles are no
		// longer rows: a frame that lost the rule would fail here.
		kpi := placedBlock(t, m, recapBlockKPI)
		band3 := strings.Join(m.recap.frame, "\n")
		kpiRow, _ := cellOf(t, band3, band)
		positionRow, _ := cellOf(t, band3, render.RecapHeadingPosition)
		problemsRow, _ := cellOf(t, band3, "parse problems: ")
		if want := bandRow(m.recap.placement, kpi.y); kpiRow != want {
			t.Errorf("the %q title is at band row %d, want the band's top row %d", band, kpiRow, want)
		}
		if positionRow != kpiRow {
			t.Errorf("the Position title is at band row %d and the %q title at %d, want the two columns' first blocks to open together",
				positionRow, band, kpiRow)
		}
		if problemsRow <= kpiRow {
			t.Errorf("the parse-problems line is at band row %d, at or above the %q title at %d", problemsRow, band, kpiRow)
		}
	})

	t.Run("colour is an overlay on the block: stripping the coloured frame returns the monochrome bytes", func(t *testing.T) {
		// T-05-54: the new styling primitives are the risk, and the frame is the
		// surface they can leak onto. The monochrome bytes are the content; colour
		// adds escapes and nothing else.
		mono := renderRecapFrame(t, measuredFixtureModel(t, render.Profile{}), 80, 24)
		coloured := renderRecapFrame(t, measuredFixtureModel(t, render.Profile{Enabled: true}), 80, 24)
		if !strings.ContainsRune(coloured, '\x1b') {
			t.Fatal("the colour-enabled KPI frame carries no SGR byte")
		}
		if got := stripSGR(coloured); got != mono {
			t.Fatalf("colour changed the KPI frame's logical content:\n%s\n---\n%s", got, mono)
		}
		// The figure is emphasised inside its block: the accent register opens on
		// the figure line and not on the clause line beneath it. The row carries
		// no rail of its own now — the block's border is the only one — so the
		// assertion is about the register, not about what precedes it.
		if want := render.SGRBoldYellow + "loc 1,240 code"; !strings.Contains(coloured, want) {
			t.Errorf("the coloured frame does not open the code figure in the accent register (%q):\n%s", want, coloured)
		}
	})

	t.Run("the populated section fits every pane the KPI frames are held at", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		assertKPIFrameFits(t, m)
	})
}

// measuredRowClause splits a measured row into the part that carries the figure
// and the trailing clause that carries its age. The measured rows are composed
// with ` · ` between every clause, so the last separator is the one the age
// sits behind; a row with no separator is its own prefix and carries no clause,
// which is what lets the assertions below distinguish "the figure moved" from
// "the figure's age moved".
func measuredRowClause(row string) (prefix, clause string) {
	if at := strings.LastIndex(row, " · "); at >= 0 {
		return row[:at], row[at+len(" · "):]
	}
	return row, ""
}

// plantedRunHead is the commit every planted run was dispatched at: the value
// the model is showing in the fixtures below, and therefore the stamp a result
// carries when it is meant to read as current.
const plantedRunHead = "aaaa111"

// plantedRunResult is one accepted run as the fixtures build it: a command that
// exited 1 after three seconds, with two diagnostics retained and one more that
// did not fit the head, counted under the built-in rule.
//
// The three numbers are deliberately distinct. A page that counted its own
// retained lines would say two where the run said three, and an omission notice
// that recomputed itself could not agree with the dropped count while the three
// figures disagree — so each of them can be traced from a rendered line back to
// the field it came from, which is what makes the assertions about them evidence
// rather than restatement.
func plantedRunResult() measured.Result {
	return measured.Result{
		ExitCode: 1,
		Duration: 3 * time.Second,
		Errors: []string{
			"internal/tui/recap.go:412:3: undefined: missingHelper",
			"internal/tui/live.go:88:7: declared and not used: staleRow",
		},
		DroppedErrors:  1,
		Classification: measured.Classification{Count: 3, Method: measured.MethodGeneric},
	}
}

// runFixtureModel is the measured fixture with one command's accepted result
// attached through the same setter the acceptance path uses: the model every
// line-shape and page assertion below is made on, with the rest of the frame
// exactly the one the measured golden already freezes.
//
// The result is stamped with the HEAD on screen and accepted two minutes before
// the shared fixed clock, so a current run's age clause is the same "2 minutes
// ago" the git row renders and a run can be read against the figures beside it.
func runFixtureModel(t *testing.T, kind measuredRunKind, res measured.Result) *model {
	t.Helper()
	m := measuredFixtureModel(t, render.Profile{})
	m.measured.head, m.measured.haveHead = plantedRunHead, true
	m.setMeasuredRun(kind, measuredRunResult{
		res: res, held: true, head: plantedRunHead, at: fixedNow.Add(-2 * time.Minute),
	})
	m.refreshMeasuredAges(m.now())
	return m
}

// TestMeasuredLineShape is T-05-32's assertion at the resolution a reader meets:
// the counted card on the section's command block states the count the rule
// accepted on its figure line, with the rule that produced it and how long ago
// the run was accepted on the clause line beneath — and the rule is the
// classification's own value rather than a second derivation from the
// configuration that could name a rule the count did not come from.
//
// The card's two lines are what the legs read, rather than the whole row as one
// string: the figure is alone above its qualifications so the count is the thing
// the reader scans, and a leg that kept reading one flat line would assert the
// old shape back onto the new one. The prose above each leg names the property
// it keeps, because the split moved the bytes it used to compare.
//
// The last leg is the one the golden frames cannot make: a line long enough to
// wrap is still a correct line, so "it fits the narrow tier" has to be asserted
// against the viewport's own wrapped-line arithmetic rather than against the
// frame's shape — and it is asserted per card line, since the card is two lines
// by construction.
func TestMeasuredLineShape(t *testing.T) {
	t.Run("the count, the rule and the age render on the card in that order", func(t *testing.T) {
		m := runFixtureModel(t, runBuild, plantedRunResult())
		line := m.measured.buildRow
		if want := "build: 3 errors\ngeneric · 2 minutes ago"; line != want {
			t.Fatalf("the build's card is %q, want %q", line, want)
		}
		// The order is the contract and not the exact string: the three facts
		// are asserted to appear in it, so a change that kept them all and moved
		// one is still caught by the equality above and explained here. The order
		// now crosses the card's own break, which is what makes the figure the
		// count alone: everything that qualifies it is beneath it.
		count, rule, age := strings.Index(line, "3 errors"), strings.Index(line, "generic"), strings.Index(line, "2 minutes ago")
		if count < 0 || rule < 0 || age < 0 || !(count < rule && rule < age) {
			t.Fatalf("the card %q does not state the count, the rule and the age in that order", line)
		}
		figure, clauses, ok := strings.Cut(line, "\n")
		if !ok {
			t.Fatalf("the build's card is one line %q, want the figure with its clauses beneath", line)
		}
		if figure != "build: 3 errors" {
			t.Errorf("the card's figure line is %q, want the count alone, under the command's own name and inside the card's own gutter", figure)
		}
		if clauses != "generic · 2 minutes ago" {
			t.Errorf("the card's clause line is %q, want the rule and the age", clauses)
		}
	})

	t.Run("the rule is the classification's own value", func(t *testing.T) {
		res := plantedRunResult()
		res.Classification.Method = measured.MethodPattern
		m := runFixtureModel(t, runTest, res)

		line := m.measured.testRow
		_, clauses, ok := strings.Cut(line, "\n")
		if !ok || !strings.HasPrefix(clauses, measured.MethodPattern+" · ") {
			t.Fatalf("a run classified by the user's own pattern renders %q, want the classification's value on its clause line", line)
		}
		if strings.Contains(line, measured.MethodGeneric) {
			t.Fatalf("the card %q names the default rule for a run that did not use it", line)
		}
		// And the build holds nothing: the two commands' cards are kept apart,
		// so one run cannot appear under the other's name.
		if got := m.measured.buildRow; got != "" {
			t.Errorf("the test's run put a card in the build's slot: %q", got)
		}
	})

	t.Run("a run whose commit has moved is marked stale and keeps its figures", func(t *testing.T) {
		m := runFixtureModel(t, runBuild, plantedRunResult())
		current := m.measured.buildRow
		if strings.Contains(current, staleLabel) {
			t.Fatalf("a run stamped at the HEAD on screen is marked stale: %q", current)
		}

		// The arrival is a commit: the follower emits a window only when its
		// fingerprint moved, and the window carries the HEAD it moved to. It is
		// delivered through Update rather than composed here, so the marking
		// under test is the one the production path performs.
		m.Update(measuredArrival("bbbb222"))

		marked := m.measured.buildRow
		// The mark lands in the age's slot — the end of the clause line — rather
		// than beside the count, so the figure a reader scans is untouched by a
		// judgement about whether it can still be stood behind (measuredRunAge).
		if !strings.HasSuffix(marked, staleLabel) {
			t.Fatalf("the card after the commit moved is %q, want it to end with the %q marker", marked, staleLabel)
		}
		prefix, _ := measuredRowClause(current)
		after, _ := measuredRowClause(marked)
		if after != prefix {
			t.Errorf("the commitment moved and the card changed with it beyond the marker:\n was: %s\nnow: %s",
				current, marked)
		}
		if got := m.measuredRun(runBuild); !got.held {
			t.Error("the marked result was discarded, want the evidence kept with its marker")
		}
	})

	t.Run("a run past the age bound wears the same marker", func(t *testing.T) {
		m := runFixtureModel(t, runBuild, plantedRunResult())
		if strings.Contains(m.measured.buildRow, staleLabel) {
			t.Fatalf("the run is marked before its bound: %q", m.measured.buildRow)
		}

		// The tick is what carries the instant and the only thing that
		// recomposes an age: the renderer reads the string, never a clock, which
		// is why the marker has to arrive through this path rather than one of
		// its own.
		m.Update(labelTickMsg(fixedNow.Add(measuredStaleAfter)))

		marked := m.measured.buildRow
		if !strings.HasSuffix(marked, staleLabel) {
			t.Fatalf("the run at its age bound is %q, want the %q marker", marked, staleLabel)
		}
		figure, clauses, ok := strings.Cut(marked, "\n")
		if !ok || !strings.Contains(figure, "3 errors") || !strings.Contains(clauses, measured.MethodGeneric) {
			t.Errorf("the marked card %q no longer states its count on the figure line and its rule beneath", marked)
		}
	})

	t.Run("a run stopped by its bound, or never started, says so instead of a count", func(t *testing.T) {
		stopped := plantedRunResult()
		stopped.TimedOut = true
		stopped.ExitCode = -1
		stopped.Errors = nil
		stopped.DroppedErrors = 0
		stopped.Classification = measured.Classification{Count: 0, Method: measured.MethodGeneric}
		m := runFixtureModel(t, runBuild, stopped)

		line := m.measured.buildRow
		if !strings.Contains(line, runTimedOut) {
			t.Fatalf("a run stopped by its bound renders %q, want the %q clause", line, runTimedOut)
		}
		// The bound is one of the outcomes the count alone cannot state, so it
		// rides the figure line with the count rather than waiting beneath it: a
		// zero on its own reads as a clean run (measuredRunQualifier).
		if figure, _, _ := strings.Cut(line, "\n"); !strings.Contains(figure, runTimedOut) {
			t.Errorf("the stopped run's figure line is %q, want the %q clause beside the count", figure, runTimedOut)
		}
		if strings.Contains(line, "exit -1") {
			t.Errorf("the card %q states a signalled process's status as one a reader can act on", line)
		}

		// The dispatch that never produced a result at all, driven through the
		// run's own message path so the row is the one the acceptance composes.
		// Without the clause the section would render nothing for a key press the
		// reader made, which reads as a key that did nothing.
		failed := measuredFixtureModel(t, render.Profile{})
		failed.measured.head, failed.measured.haveHead = plantedRunHead, true
		failed.Update(measuredRunMsg{
			kind: runBuild, head: plantedRunHead,
			err: errors.New("exec: \"absent\": executable file not found in $PATH"),
		})

		failedLine := failed.measured.buildRow
		if !strings.Contains(failedLine, runCouldNotRun) {
			t.Fatalf("a command that could not be started renders %q, want the %q clause", failedLine, runCouldNotRun)
		}
		// There is no count behind the statement, so it is one plain row rather
		// than a card: nothing to isolate, nothing to qualify.
		if strings.Contains(failedLine, "\n") {
			t.Errorf("the figure-less statement was drawn as a card: %q", failedLine)
		}
		// And it is a statement, not a page: nothing ran, so there is no output to
		// open and the row carries no identity for the cursor to land on.
		if rows, ok := failed.measuredRunLine(runBuild); !ok || rows[0].id != "" {
			t.Fatalf("the failure row is %+v, want a row with no page behind it", rows)
		}
	})

	t.Run("each of the run's lines fits the narrow tier without wrapping", func(t *testing.T) {
		const width, height = 45, 24
		m := runFixtureModel(t, runBuild, plantedRunResult())
		renderRecapFrame(t, m, width, height)

		if got := m.measured.buildRow; !strings.Contains(got, "2 minutes ago") {
			t.Fatalf("the run under test is %q, want a plain current run", got)
		}
		// The block's own interior is the width the composer wrapped the rows to:
		// the arithmetic is read there rather than from a width computed beside
		// it, and a line inside that interior is "this line did not wrap", measured
		// the way the wrapping ladder measures it.
		kpi := placedBlock(t, m, recapBlockKPI)
		interior := kpi.w - render.BoxInset
		for _, line := range strings.Split(m.measured.buildRow, "\n") {
			if got := ansi.StringWidth(line); got > interior {
				t.Fatalf("the run's line %q measures %d cells at the %d-cell interior, want the one row it states its facts on",
					line, got, interior)
			}
			if got := lipglossWidth(line); got > width {
				t.Errorf("the run's line is %d cells wide, want it inside the %d-cell tier", got, width)
			}
		}
		// And the group is drawn in the block, its lines one above the other. The
		// block's own content is the surface the composer wrapped, so the band
		// having scrolled the group below the fold at this tier — the block is
		// the height the layout gave it, and the run is its last group — cannot
		// make this assertion vacuous.
		content := stripSGR(kpi.vp.GetContent())
		for _, want := range []string{"build: 3 errors", "generic · 2 minutes ago"} {
			if !strings.Contains(content, want) {
				t.Errorf("the narrow block's content lacks %q:\n%s", want, content)
			}
		}
	})
}

// TestBuildOutputPage is D-07's page asserted on its own composition: the
// retained diagnostics, the exit status with the timeout stated in place of it,
// the omission notice taken from the run's own dropped count, the two empty
// states, and the frame's fit at every tier the other frames are held at.
//
// Every case is driven through the level handler — Enter on the row, not a
// direct write of the level — where a row exists to press, so the page under
// test is the page the reader reaches. The two empty states are the exception,
// and the exception is the point: no run means no row to press, so the no-run
// body is reached only by opening the level, and the test says so.
func TestBuildOutputPage(t *testing.T) {
	t.Run("the page carries the run's outcome, its diagnostics and what was dropped", func(t *testing.T) {
		m := runFixtureModel(t, runBuild, plantedRunResult())
		enterFixtureBuild(t, m, runBuild)

		texts := rowTexts(m.recapBody())
		want := []string{
			"exit 1 · 3s · 3 errors · generic",
			render.RecapIndent + "internal/tui/recap.go:412:3: undefined: missingHelper",
			render.RecapIndent + "internal/tui/live.go:88:7: declared and not used: staleRow",
			"1 more error not shown",
		}
		for _, w := range want {
			if !containsLine(texts, w) {
				t.Errorf("the page does not carry %q:\n%q", w, texts)
			}
		}
		// The command's own heading is the block's title now, so the rows open on
		// the outcome rather than repeating it: a row reading "build" here would be
		// the page naming its command twice.
		if got := texts[0]; got != "exit 1 · 3s · 3 errors · generic" {
			t.Errorf("the page's first row is %q, want the run's outcome", got)
		}
		if got := placedBlock(t, m, recapBlockBuild).spec.title; got != recapBuildTitle(runBuild) {
			t.Errorf("the page's block is titled %q, want the command's own heading %q", got, recapBuildTitle(runBuild))
		}
		// The count and the retained lines disagree on purpose: three counted,
		// two held, one dropped. A page that derived either from the other would
		// state one of these numbers twice.
		if strings.Contains(strings.Join(texts, "\n"), "2 errors") {
			t.Errorf("the page restates the retained count as the run's count:\n%q", texts)
		}
	})

	t.Run("a run stopped by its timeout says so instead of its exit status", func(t *testing.T) {
		res := plantedRunResult()
		res.TimedOut, res.ExitCode = true, -1
		m := runFixtureModel(t, runBuild, res)
		enterFixtureBuild(t, m, runBuild)

		texts := rowTexts(m.recapBody())
		if !containsLine(texts, "timed out · 3s · 3 errors · generic") {
			t.Fatalf("a timed-out run's page renders:\n%q", texts)
		}
		if line := strings.Join(texts, "\n"); strings.Contains(line, "exit -1") {
			t.Errorf("the page names a signalled process's status as its outcome:\n%s", line)
		}
	})

	t.Run("a run whose evidence was cut short says so with its own count", func(t *testing.T) {
		res := plantedRunResult()
		res.TruncatedLines = 3
		m := runFixtureModel(t, runBuild, res)
		enterFixtureBuild(t, m, runBuild)

		texts := rowTexts(m.recapBody())
		notice := fmt.Sprintf("%d lines shortened to %d bytes", res.TruncatedLines, measured.MaxLineBytes)
		if !containsLine(texts, notice) {
			t.Fatalf("a run with %d shortened lines renders:\n%q", res.TruncatedLines, texts)
		}
		// The count is the result's own and not a comparison against the retained
		// lines: the fixture is three cut against two held, so a page that
		// recomputed the figure would state 2 and be caught by this.
		if containsLine(texts, fmt.Sprintf("%d lines shortened to %d bytes", len(res.Errors), measured.MaxLineBytes)) {
			t.Errorf("the notice recomputed the count from the retained lines:\n%q", texts)
		}
		// What the reader is looking at comes before what they are not: the cut
		// qualifies the lines above it, the omission accounts for the absent ones.
		cut, dropped := lineIndex(texts, notice), lineIndex(texts, buildPageOmission(res.DroppedErrors))
		if cut < 0 || dropped < 0 || cut > dropped {
			t.Errorf("the notices are met at %d and %d, want the shortened-lines notice before the omission notice:\n%q", cut, dropped, texts)
		}
		// A sentence with a count in it has to read as one at the count of one.
		if got, want := buildPageTruncation(1), fmt.Sprintf("1 line shortened to %d bytes", measured.MaxLineBytes); got != want {
			t.Errorf("the notice at one shortened line is %q, want %q", got, want)
		}

		// The same result leaves the measured row alone, and the pair of
		// assertions is what pins the surface choice rather than describing it:
		// the row is one line at the narrow tier's width and already carries the
		// figure, the shortfall and the age, while a shortened line is a fact
		// about the evidence — and the evidence is the page's.
		clean := runFixtureModel(t, runBuild, plantedRunResult())
		if m.measured.buildRow != clean.measured.buildRow {
			t.Errorf("the shortened-line count changed the measured row:\n got %q\nwant %q", m.measured.buildRow, clean.measured.buildRow)
		}
		if strings.Contains(m.measured.buildRow, "shortened") {
			t.Errorf("the measured row carries the page's truncation notice: %q", m.measured.buildRow)
		}
		// And a run that cut nothing renders none of it: the notice follows the
		// count rather than being composed unconditionally.
		enterFixtureBuild(t, clean, runBuild)
		for _, text := range rowTexts(clean.recapBody()) {
			if strings.Contains(text, "shortened") {
				t.Errorf("a run that cut nothing renders a truncation notice: %q", text)
			}
		}
	})

	t.Run("a run with nothing to show says that rather than rendering empty", func(t *testing.T) {
		res := plantedRunResult()
		res.ExitCode, res.Errors, res.DroppedErrors = 0, nil, 0
		res.Classification.Count = 0
		m := runFixtureModel(t, runTest, res)
		enterFixtureBuild(t, m, runTest)

		texts := rowTexts(m.recapBody())
		if !containsLine(texts, buildPageNoOutput) {
			t.Fatalf("a run that counted nothing renders:\n%q", texts)
		}
		if !containsLine(texts, "exit 0 · 3s · 0 errors · generic") {
			t.Errorf("the empty run's page states no outcome:\n%q", texts)
		}
		if containsLine(texts, buildPageNoRun) {
			t.Errorf("a run that was made is reported as never made:\n%q", texts)
		}
	})

	t.Run("a page opened with no run behind it says so rather than rendering empty", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		// The row carries no identity while nothing stands behind it, so Enter
		// can never open this page; the level is opened directly here because
		// the sentence under test is precisely the one the reader would meet if
		// anything ever did.
		m.recapEnterRun(runBuild)

		texts := rowTexts(m.recapBody())
		if !containsLine(texts, buildPageNoRun) {
			t.Fatalf("a page with no run renders:\n%q", texts)
		}
		if containsLine(texts, buildPageNoOutput) {
			t.Errorf("an unmade run is reported as a silent one:\n%q", texts)
		}
	})

	t.Run("the page's frame fits every tier the other frames are held at", func(t *testing.T) {
		m := runFixtureModel(t, runBuild, plantedRunResult())
		enterFixtureBuild(t, m, runBuild)
		assertKPIFrameFits(t, m)

		// A diagnostic long enough to overflow the narrowest tier: the page must
		// wrap it rather than cut it, which is D-04's rule applied to arbitrary
		// captured text.
		long := plantedRunResult()
		long.Errors = []string{strings.Repeat("a diagnostic that runs on ", 8) + "end"}
		m = runFixtureModel(t, runBuild, long)
		enterFixtureBuild(t, m, runBuild)
		assertKPIFrameFits(t, m)
		texts := rowTexts(m.recapBody())
		if !containsLine(texts, render.RecapIndent+long.Errors[0]) {
			t.Fatal("the long diagnostic is not on the page whole, so it was cut rather than wrapped")
		}
	})
}

// TestBuildPageNavigation is D-07's way in and out, driven through the model's
// own update function: Enter on the command row descends into the page, Escape
// ascends back to the report it was opened from with the report's scroll
// restored, and the row is not on the cursor path at all while no run stands
// behind it.
func TestBuildPageNavigation(t *testing.T) {
	t.Run("Enter descends into the page and Escape restores the report", func(t *testing.T) {
		// The pane is short on purpose: the root's band is then smaller than the
		// KPI block's content, so following the cursor onto the run's row scrolls
		// the block and the round trip has a place to restore.
		const height = 8
		m := runFixtureModel(t, runBuild, plantedRunResult())
		m.width, m.height = 80, height
		m.syncBody()

		stepTo(t, m, runBuild.label())
		// The report is scrolled by the walk itself: the block the keyboard is in
		// follows the cursor to the row the walk reached. The place read here is
		// the one the level is left at, and it is asserted non-zero because a
		// round trip that restored a default would otherwise pass.
		scrolled := m.recap.focus
		before := blockOffset(m, scrolled)
		if before == 0 {
			t.Fatalf("the %q block did not scroll to follow the cursor, so the round trip would restore nothing", scrolled)
		}

		if cmd := pressKey(m, enterMsg()); cmd != nil {
			t.Fatalf("descending dispatched %v, want no command", cmd)
		}
		if m.recap.level != recapLevelBuild || m.recap.run != runBuild {
			t.Fatalf("Enter left the recap at level %v run %v, want the build's page",
				m.recap.level, m.recap.run)
		}
		// The page is one placed block, which is what makes its movement keys
		// scroll: they reach this block's viewport and no cursor, because the
		// block carries no selectable row for a cursor to walk.
		if block, ok := m.recapFocusedBlock(); !ok || block.spec.id != recapBlockBuild {
			t.Fatalf("the output page's focused block is %+v, want the page's one output block", block.spec)
		}
		if !strings.Contains(m.recapBreadcrumb(), runBuild.label()) {
			t.Errorf("the breadcrumb %q does not name the page while it is open", m.recapBreadcrumb())
		}
		// The page is a reader: the movement keys scroll it and select nothing.
		pressKey(m, keyMsg('j'))
		if m.recap.selectedID != "" {
			t.Errorf("a movement key put the cursor on %q at a level that has no rows to select", m.recap.selectedID)
		}

		if cmd := pressKey(m, escMsg()); cmd != nil {
			t.Fatalf("ascending dispatched %v, want no command", cmd)
		}
		if m.recap.level != recapLevelRoot {
			t.Fatalf("Escape left the recap at level %v, want the report", m.recap.level)
		}
		if got := blockOffset(m, scrolled); got != before {
			t.Errorf("the report's scroll is %d after the round trip, want the %d it was left at", got, before)
		}
	})

	t.Run("the rows are not on the cursor path while no run stands behind them", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		if m.measured.buildRow != "" || m.measured.testRow != "" {
			t.Fatalf("a model with no run carries command lines: %q, %q", m.measured.buildRow, m.measured.testRow)
		}
		for _, kind := range []measuredRunKind{runBuild, runTest} {
			rows, ok := m.measuredRunLine(kind)
			if ok {
				t.Errorf("the section renders a line for the %s with no run behind it: %q", kind.label(), rowTexts(rows))
			}
			if ids := m.recapSelectableIDs(m.recapBody()); containsString(ids, kind.label()) {
				t.Errorf("the %s is on the cursor path with nothing to open: %q", kind.label(), ids)
			}
		}
		// Enter on the report's default selection therefore opens the phase it
		// is on — the ordinary behavior of the root level — and never a command's
		// page, because there is no such row to be selected.
		pressKey(m, enterMsg())
		if m.recap.level == recapLevelBuild {
			t.Fatal("Enter opened an output page with no command row on the cursor path")
		}
	})
}

// enterFixtureBuild walks the recap's cursor onto the command's row with the real
// movement key and presses Enter, so the page under test is the page the reader
// reaches. It fails when the row is not on the cursor path, which is what keeps
// a page assertion from passing on a page nothing can open.
func enterFixtureBuild(t *testing.T, m *model, kind measuredRunKind) {
	t.Helper()
	m.width, m.height = 80, 24
	m.syncBody()
	stepTo(t, m, kind.label())
	pressKey(m, enterMsg())
	if m.recap.level != recapLevelBuild {
		t.Fatalf("Enter on the %s's row left the recap at level %v, want its page", kind.label(), m.recap.level)
	}
}

// containsLine reports whether any rendered row is exactly want. It is the row
// comparison the page's assertions need: a diagnostic that appears as a prefix
// of a longer line is not the line the run captured.
func containsLine(texts []string, want string) bool {
	for _, text := range texts {
		if text == want {
			return true
		}
	}
	return false
}

// frameCarriesText reports whether a frame carries want's words in order,
// allowing the frame's own line breaks and padding between them. A figure wider
// than its card's interior wraps at a word boundary inside the band (T-04-25
// tolerates the wrap and forbids only a cut), so a figure's presence in a frame
// is the words in order rather than one contiguous run. The frame's own glyphs
// are ignored — the reading is the words, not the column they landed in.
func frameCarriesText(frame, want string) bool {
	words := strings.Fields(want)
	rest := strings.Join(strings.Fields(stripSGR(frame)), " ")
	for _, word := range words {
		at := strings.Index(rest, word)
		if at < 0 {
			return false
		}
		rest = rest[at+len(word):]
	}
	return true
}

// lineIndex is containsLine's positional sibling, for the assertion that is about
// the order two rows are met in rather than about their presence.
func lineIndex(texts []string, want string) int {
	for i, text := range texts {
		if text == want {
			return i
		}
	}
	return -1
}

// containsString reports whether a slice of cursor identities carries one.
func containsString(haystack []string, needle string) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}

// TestRecapRenderIsClockFree is the plan's central structural obligation, tested
// rather than asserted: the frame is a pure function of the model, so nothing on
// the render path may read a clock, and every age is a string the label tick
// wrote. Three things follow from that, and each is asserted here.
//
// Two renders with no intervening message are byte-identical — the property the
// golden tests depend on, and the one a `time.Since` in the renderer would
// quietly destroy.
//
// A tick at the instant the figures were measured moves nothing. This is the
// half that a rewrite-with-an-equal-value would still pass and a `did anything
// actually change` guard is what makes true: the guard's own answer is asserted
// directly, because a frame-level comparison alone cannot tell a tick that wrote
// nothing from one that wrote the same bytes back.
//
// A tick that crosses a validity boundary changes the marker and nothing else.
// That last clause cannot be asserted at frame resolution — both figures carry a
// relative age, so a tick three minutes later necessarily moves the code
// figure's age too, and a frame-level "nothing else changed" would be asserting
// something false. It is asserted at row resolution instead: the same rows in
// the same order, every row's pre-age-clause prefix byte-identical, exactly the
// two age-bearing clause lines moved, the git card's clause now exactly the
// staleness literal, and the code figure's still an age — because the figure is
// a pure function of the commit it names and does not expire (D-08,
// measuredAge's asymmetry).
func TestRecapRenderIsClockFree(t *testing.T) {
	t.Run("two renders of an unchanged warmed model are byte-identical", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		first := renderRecapFrame(t, m, 80, 24)
		if second := strings.TrimSuffix(m.render(), "\n"); second != first {
			t.Errorf("two renders of one model differ, so the frame is not a pure function of it:\n%s\n---\n%s",
				first, second)
		}
	})

	t.Run("a tick at the measured instant writes nothing", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		frame := renderRecapFrame(t, m, 80, 24)

		// The guard itself, before any tick is driven. A false here is the claim
		// that the rows are already the rows this instant composes, which is what
		// makes the byte-identity below a fact about the guard rather than about
		// two equal writes.
		if m.refreshMeasuredAges(fixedNow) {
			t.Error("refreshMeasuredAges reports a change at the instant the figures were measured")
		}
		if m.refreshLabels(fixedNow) {
			t.Error("refreshLabels reports a change at the instant the figures were measured")
		}
		if after := strings.TrimSuffix(m.render(), "\n"); after != frame {
			t.Errorf("the guard's own tick moved the frame:\n%s\n---\n%s", frame, after)
		}

		m.Update(labelTickMsg(fixedNow))
		if after := strings.TrimSuffix(m.render(), "\n"); after != frame {
			t.Errorf("a label tick at the measured instant moved the frame:\n%s\n---\n%s", frame, after)
		}
	})

	t.Run("a tick that crosses the validity boundary changes the marker and nothing else", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		frame := renderRecapFrame(t, m, 80, 24)
		before := m.recapKPIRows()

		// The git state was measured two minutes before the fixed clock, so three
		// minutes of tick put it exactly at measuredStaleAfter — the boundary is
		// crossed by the tick rather than approached by it.
		m.Update(labelTickMsg(fixedNow.Add(3 * time.Minute)))
		after := m.recapKPIRows()

		if after := strings.TrimSuffix(m.render(), "\n"); after == frame {
			t.Fatal("the crossing tick left the frame unchanged, so the marker is never reached")
		}
		if len(after) != len(before) {
			t.Fatalf("the crossing tick changed the row count from %d to %d, want the section's rows to be kept",
				len(before), len(after))
		}

		moved := 0
		for i := range before {
			bp, bc := measuredRowClause(before[i].text)
			ap, ac := measuredRowClause(after[i].text)
			if bp != ap {
				t.Errorf("row %d's figure moved, want only its age clause to:\n was: %s\nnow: %s", i, bp, ap)
			}
			if bc != ac {
				moved++
			}
		}
		if moved != 2 {
			t.Errorf("%d rows moved, want exactly the section's two age-bearing clause lines", moved)
		}

		// The block's order is its contract (A-05-10): the code card, then the git
		// card. The heading that used to lead the order is the block's own top
		// rule now, so it is not a row the tick could have moved and there is
		// nothing to place. Each figure's own line is the one that carries the
		// figure, so the line beneath it is the qualification the age sits on — and
		// that is where the tick landed: the git card's clause has crossed the
		// boundary and is exactly the staleness literal, while the code card's is
		// still an age, because the figure is a pure function of the commit it names
		// and does not expire (D-08, measuredAge's asymmetry).
		loc, git := measuredCardAt(t, after, "loc 1,240 code"), measuredCardAt(t, after, "git: 3 modified")
		if loc >= git {
			t.Fatalf("the block meets its code card and git card at %d, %d, want that order", loc, git)
		}
		_, gitClause := measuredRowClause(measuredCardLines(t, m, after, "git: 3 modified")[1])
		if gitClause != staleLabel {
			t.Errorf("the git card's clause is %q, want the %q literal once its age has outlived its validity",
				gitClause, staleLabel)
		}
		_, locClause := measuredRowClause(measuredCardLines(t, m, after, "loc 1,240 code")[1])
		if locClause == staleLabel {
			t.Errorf("the code card's clause is the %q literal, want an age: the figure is a pure function of the "+
				"commit it names and does not expire", staleLabel)
		} else if locClause == "" {
			t.Error("the code card carries no age clause at all")
		}
	})
}

// TestProvenanceMarkers is T-05-25's assertion: a reader can tell a counted
// figure from an inferred one from the frame alone, on the line the figure
// appears on.
//
// The marker is checked where the threat is. It is not enough that it exists
// somewhere in the section — a reader scrolled past the heading, or sitting in a
// pane too narrow to have rendered it, must still meet the mark on the figure's
// own line — so each measured row is asserted to lead with it. It is not enough
// that it distinguishes the two kinds in colour either, so the whole assertion
// is run twice, under the monochrome profile and the coloured one: a marker that
// survives only in colour does not survive the narrow-pane case this phase is
// built for.
//
// The negative half is what makes the positive half mean anything. Every block
// but the measured one — the position, the phases, the warming roll-ups — is
// derived, and none of its rows may carry the mark; and the mark's occurrences in
// the whole frame must equal the number of measured figures rendered, so a
// derived row cannot acquire one without this test noticing. The head of the
// block is no longer among the candidates: the KPI title lives in the block's
// top rule, not in a row, so the "a reader who scrolled the heading away" case is
// covered by the clause lines themselves rather than by scanning for a heading
// row that no longer exists.
func TestProvenanceMarkers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		profile render.Profile
	}{
		{"monochrome", render.Profile{}},
		{"colour", render.Profile{Enabled: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := measuredFixtureModel(t, tc.profile)
			frame := renderRecapFrame(t, m, 80, 24)

			// The block's figures, in their fixed order: each names its figure on
			// the first line of its card and leads with the mark on the clause
			// line beneath it, so a reader whose pane shows only the block still
			// meets the mark with the figure it belongs to.
			figures := []string{"loc 1,240 code", "git: 3 modified"}
			for _, want := range figures {
				card := measuredCardLines(t, m, m.recapBody(), want)
				if len(card) < 2 {
					t.Errorf("%s: %q's card carries %d interior lines, want the figure line and its clause",
						tc.name, want, len(card))
					continue
				}
				if !strings.Contains(card[0], want) {
					t.Errorf("%s: the figure line %q does not carry %q", tc.name, card[0], want)
				}
				if !strings.HasPrefix(card[1], measuredMarker+" ") {
					t.Errorf("%s: the clause line %q does not lead with %q", tc.name, card[1], measuredMarker)
				}
			}

			// The derived half: every other block on the page. A measured mark
			// anywhere here would be a derived figure claiming to have been
			// counted.
			for _, spec := range m.recapLevelPage().blocks {
				if spec.id == recapBlockKPI {
					continue
				}
				for _, row := range rowTexts(spec.rows) {
					if strings.Contains(row, measuredMarker) {
						t.Errorf("%s: a derived row of %q carries the measured mark: %q", tc.name, spec.id, row)
					}
				}
			}
			if got := strings.Count(frame, measuredMarker); got != len(figures) {
				t.Errorf("%s: the frame carries %q %d times, want once per measured figure (%d):\n%s",
					tc.name, measuredMarker, got, len(figures), frame)
			}
		})
	}
}

// TestRecapMarkerKeepsColumn is the marker's column contract at the surface the
// block creates: a selectable row inside the measured block — the run card a
// held result earns — keeps its figure in the same cell column whether the
// cursor is on it or not.
//
// The marker is the log's own gutter cell, and it replaces the row's leading two
// cells rather than being prepended to them: the rail of the block the row sits
// in is what it spends. The run's row is now a row of the measured block, so the
// cells it spends are the block's own border rail — which is what makes this the
// gate that would catch a marker written against a plain indent while the row is
// drawn behind a border. The assertion is about the cell column rather than
// about the bytes because "the text did not move" is the property a reader has —
// a marker that displaced its row by two cells would be a page that jumps every
// time the cursor steps onto a row.
//
// The pane is taller than the frame's other tiers on purpose: the measured block
// shows its figures first and the run's row last, and it scrolls rather than
// shrinking them, so at 24 rows the row under test is below the block's fold and
// proving the contract against a frame that does not draw it would prove
// nothing. 28 rows is the measured threshold at which the block is tall enough
// to draw every row it holds.
func TestRecapMarkerKeepsColumn(t *testing.T) {
	m := configuredRunModel(t, runBuild, plantedRunResult())
	rows, ok := m.measuredRunLine(runBuild)
	if !ok {
		t.Fatal("a held run result renders no row at all")
	}
	at := -1
	for i, row := range rows {
		if row.id != "" {
			at = i
		}
	}
	if at < 0 {
		t.Fatalf("a held run result earns no selectable row: %v", rowTexts(rows))
	}
	// The needle is the figure text as it was composed, and the column it must
	// keep is the one behind the card's rail. The row under test is the one the
	// identity sits on, which is the card's figure line: the selection marks the
	// line a reader reads the count on, not the rule above it.
	figure, _, ok := strings.Cut(m.measured.buildRow, "\n")
	if !ok {
		t.Fatalf("the run's stored row %q is not a card", m.measured.buildRow)
	}
	if !strings.Contains(rows[at].text, figure) {
		t.Fatalf("the selectable row %q does not carry the figure %q", rows[at].text, figure)
	}
	rail := ansi.StringWidth(render.BoxRailPrefix(m.profile))

	// The line carrying the figure, read off the frame rather than rebuilt: the
	// assertion is about what the reader sees.
	find := func(frame string) string {
		t.Helper()
		for _, line := range strings.Split(frame, "\n") {
			if strings.Contains(line, figure) {
				return line
			}
		}
		t.Fatalf("the frame carries no line with the run figure's text %q:\n%s", figure, frame)
		return ""
	}

	const width, height = 80, 28
	frame := renderRecapFrame(t, m, width, height)
	if got := m.recapResolved(m.recapBody()); got == rows[at].id {
		t.Fatalf("the cursor opens on the run row %q, so the unselected frame would prove nothing", got)
	}
	if at := strings.Index(find(frame), figure); at < 0 || ansi.StringWidth(find(frame)[:at]) != rail {
		t.Errorf("with the cursor elsewhere the run figure sits at cell %v, want the rail's %d:\n%s",
			ansi.StringWidth(find(frame)[:max(at, 0)]), rail, find(frame))
	}

	stepTo(t, m, rows[at].id)
	selected := find(renderRecapFrame(t, m, width, height))
	if !strings.HasPrefix(selected, gutterMarker+" ") {
		t.Errorf("the selected run row does not open with the gutter marker %q: %q", gutterMarker, selected)
	}
	if at := strings.Index(selected, figure); at < 0 || ansi.StringWidth(selected[:at]) != rail {
		t.Errorf("selecting the run row moved its figure to cell %v, want the %d it had:\n%s",
			ansi.StringWidth(selected[:max(at, 0)]), rail, selected)
	}
}

// TestGitStateRefreshTriggers pins D-10's triggers and the two silences that
// make them a rule rather than an aspiration: the measured git state is
// re-derived on entering the recap, on `r` in it, and on a repository event that
// moved HEAD — and on nothing else, which is what keeps a git event that did not
// move HEAD free and the label ticker label-only.
//
// Each case is counted twice, from two instruments that cannot agree by
// accident. The returned commands are expanded the way the event loop expands
// them and the measured messages they produce are counted directly; beside that,
// the epoch is read across the message, and it is a faithful dispatch counter
// because startMeasuredGitRefresh is the only place that increments it. The
// label tick's command is deliberately not evaluated: it is the 60-second
// re-arm, and invoking it would park the test rather than prove anything the
// epoch has not already stated.
func TestGitStateRefreshTriggers(t *testing.T) {
	// head is the pointer a log.Window carries: nil in an unborn repository, and
	// otherwise the commit the window was extracted at.
	head := func(sha string) *string { return &sha }
	// arrival is one git event: the follower emits a window only when its
	// fingerprint moved, and the window carries the HEAD it moved to.
	arrival := func(sha string) windowMsg {
		return windowMsg{gen: 0, win: log.Window{Head: head(sha), Commits: []log.Commit{}}}
	}

	t.Run("entering the recap dispatches exactly one measurement", func(t *testing.T) {
		m := switchTestModel(t, 24)

		before := m.measured.gen
		cmd := pressKey(m, tabMsg())
		if got := m.measured.gen - before; got != 1 {
			t.Fatalf("entering the recap advanced the epoch by %d, want exactly 1", got)
		}
		if got := runCmdTree(t, m, cmd); len(got) != 1 {
			t.Fatalf("entering the recap returned %d measured commands, want exactly 1", len(got))
		}
	})

	t.Run("r dispatches exactly one measurement and builds no second source", func(t *testing.T) {
		m := switchTestModel(t, 24)
		enterRecapView(t, m)

		before := m.measured.gen
		cmd := pressKey(m, keyMsg('r'))
		if got := m.measured.gen - before; got != 1 {
			t.Fatalf("`r` advanced the epoch by %d, want exactly 1", got)
		}
		if got := runCmdTree(t, m, cmd); len(got) != 1 {
			t.Fatalf("`r` returned %d measured commands, want exactly 1", len(got))
		}
	})

	t.Run("a git event that moved HEAD dispatches exactly one measurement", func(t *testing.T) {
		m := switchTestModel(t, 24)
		// The first arrival teaches the measured side which HEAD it is looking
		// at. It dispatches too — a tree with no commits still has untracked
		// files to count — and that dispatch is consumed here so the case below
		// measures the move rather than the first sight.
		m.Update(arrival("first"))

		before := m.measured.gen
		_, cmd := m.Update(arrival("second"))
		if got := m.measured.gen - before; got != 1 {
			t.Fatalf("a moved HEAD advanced the epoch by %d, want exactly 1", got)
		}
		if got := runCmdTree(t, m, cmd); len(got) != 1 {
			t.Fatalf("a moved HEAD returned %d measured commands, want exactly 1", len(got))
		}
	})

	t.Run("a git event that did not move HEAD dispatches none", func(t *testing.T) {
		m := switchTestModel(t, 24)
		m.Update(arrival("same"))

		before := m.measured.gen
		_, cmd := m.Update(arrival("same"))
		if got := m.measured.gen - before; got != 0 {
			t.Fatalf("an unchanged HEAD advanced the epoch by %d, want none", got)
		}
		if got := runCmdTree(t, m, cmd); len(got) != 0 {
			t.Fatalf("an unchanged HEAD returned %d measured commands, want none", len(got))
		}
	})

	t.Run("the label tick dispatches none", func(t *testing.T) {
		m := switchTestModel(t, 24)

		before := m.measured.gen
		_, cmd := m.Update(labelTickMsg(fixedNow))
		if got := m.measured.gen - before; got != 0 {
			t.Fatalf("the label tick advanced the epoch by %d, want none: the ticker is label-only", got)
		}
		// The tick always re-arms, and what it re-arms is the ticker: a command
		// that is nil here would mean the chain had stopped, which is a
		// different defect from a measurement riding it.
		if cmd == nil {
			t.Error("the label tick did not re-arm, so the chain would stop")
		}
	})
}

// assertKPIFrameFits is the KPI frames' shared contract: each frame fits its
// pane exactly at every tier this phase's frames are held at, and none carries
// an ESC byte under the monochrome profile. The frame is rendered at the tier
// being asserted rather than rendered once and measured against three sizes.
// assertKPIFrameFits holds every KPI frame at the three tiers the product draws
// at — the 80-cell pane, the 45-cell herdr pane and the 30-cell floor — to the
// grid: exactly the pane's rows, no row over the pane's width, and no escape
// byte under the monochrome profile.
//
// It also asserts the block grammar's own width contract inside the frame, which
// is the arithmetic the frame-level check cannot see: every line of a drawn
// block is written into exactly the block's width, so a line that spent one cell
// more would be the row that wraps its column and one that spent fewer would
// leave the block's right edge ragged against its neighbour. The assertion is
// stated against the placement's own widths, which is the pane's split at the
// tier under test rather than a second computation of it.
func assertKPIFrameFits(t *testing.T, m *model) {
	t.Helper()
	for _, size := range []struct{ w, h int }{{80, 24}, {45, 24}, {30, 10}} {
		frame := renderRecapFrame(t, m, size.w, size.h)
		assertFrameFits(t, frame, size.w, size.h)
		if strings.ContainsRune(frame, '\x1b') {
			t.Errorf("%dx%d: the KPI frame carries an ESC byte under the monochrome profile:\n%s", size.w, size.h, frame)
		}

		// The block grammar's own width contract inside the frame, which the
		// frame-level check cannot see: every line of every drawn block measures
		// exactly the block's width, so no row re-wraps into a second screen row
		// and no block's right edge is ragged against its column. The blocks'
		// widths are the placement's — the pane's own split at the tier under
		// test — so the assertion is stated at the tier it was rendered at.
		pl := m.recap.placement
		for _, block := range pl.blocks {
			for row := block.y; row < block.y+block.h; row++ {
				at := bandRow(pl, row)
				if at < 0 || at >= len(m.recap.frame) {
					t.Errorf("%dx%d: the %q block's row %d lands outside the %d-row frame",
						size.w, size.h, block.spec.id, row, len(m.recap.frame))
					continue
				}
				line := m.recap.frame[at]
				if got := ansi.StringWidth(ansi.Cut(line, block.x, block.x+block.w)); got != block.w {
					t.Errorf("%dx%d: the %q block's row %d spends %d cells in its %d-cell block:\n%q",
						size.w, size.h, block.spec.id, row, got, block.w, line)
				}
			}
		}
	}
}

// foldColumns is the two-column root read back at logical-line resolution: each
// column's blocks, each block's rows as the model composed them — one logical
// line per row — with the frame's own cells stitched back from the wrapped lines
// the composer emitted for them. The cells are read out of the composed frame,
// so a gate that finds a sentence through this helper is asserting the frame the
// reader has and not a recomposition written beside it.
//
// The stitch is the wrap's own inverse: the block's ladder drops the space a
// break lands on, so joining a logical line's wrapped pieces with a single space
// returns the line, which is what makes a sentence wider than its block findable
// at all. A break inside a word has no space to put back, and the gates that
// read a stitched line assert on prose whose breaks fall at spaces.
//
// It fails the test on a pane below the shared threshold: a stacked frame has no
// columns to read, and every one of its rows is already a logical line.
func foldColumns(t *testing.T, m *model) (left, right []string) {
	t.Helper()
	pl := m.recap.placement
	columns := recapPlacedColumns(pl.blocks)
	if len(columns) != 2 {
		t.Fatalf("the %d-cell pane draws %d columns, so there is no fold to read:\n%q",
			m.recapPaneWidth(), len(columns), m.recap.frame)
	}

	// line reads one drawn content line of a block out of the frame: the block's
	// own window, SGR-stripped, with the rail the border spends taken back off.
	line := func(block recapPlacedBlock, content int) (string, bool) {
		drawn := content - block.vp.YOffset()
		if drawn < 0 || drawn >= block.h-2 {
			return "", false
		}
		row := bandRow(pl, block.y) + 1 + drawn
		if row < 0 || row >= len(m.recap.frame) {
			return "", false
		}
		cell := stripSGR(ansi.Cut(m.recap.frame[row], block.x, block.x+block.w))
		cell = strings.TrimPrefix(cell, render.BoxRail)
		cell = strings.TrimSuffix(cell, " "+render.BoxVertical)
		return strings.TrimRight(cell, " "), true
	}
	logical := func(column []recapPlacedBlock) []string {
		var out []string
		for _, block := range column {
			for i := range block.spec.rows {
				if i+1 >= len(block.starts) {
					break
				}
				parts := make([]string, 0, block.starts[i+1]-block.starts[i])
				for at := block.starts[i]; at < block.starts[i+1]; at++ {
					cell, ok := line(block, at)
					if !ok {
						continue
					}
					parts = append(parts, cell)
				}
				out = append(out, strings.Join(parts, " "))
			}
		}
		return out
	}
	return logical(columns[0]), logical(columns[1])
}

// measuredCardClause splits a card's interior into its figure line and its
// clause at logical-line resolution: the interior lines beneath the figure are
// joined with the single space the block's wrap drops at a break, so the clause
// is the sentence the model composed rather than the pieces the drawn width made
// of it. The card is drawn across the card band — three across when the band
// opens, stacked below it — so a clause that reads as one line in one pane is
// two in another, and a gate asserting the drawn lines would be asserting the
// wrap.
//
// It fails when the row is not a card: the figure-less statement a failure arm
// composes is one plain line, which is the shape measuredCardContent keeps apart.
func measuredCardClause(t *testing.T, m *model, rows []recapRow, want string) (figure, clause string) {
	t.Helper()
	lines := measuredCardLines(t, m, rows, want)
	if len(lines) < 2 {
		t.Fatalf("the row carrying %q is a plain line, want a card's figure line and its clause: %q", want, lines)
	}
	return lines[0], strings.Join(lines[1:], " ")
}

// enterMsg and escMsg are the presses a terminal sends for the two keys the
// drill-down is made of.
func enterMsg() tea.KeyPressMsg { return tea.KeyPressMsg{Code: tea.KeyEnter} }
func escMsg() tea.KeyPressMsg   { return tea.KeyPressMsg{Code: tea.KeyEsc} }

// cursorOwner names the page block whose rows carry id, or "" when no block
// does. The cursor walks one block's path — the focused block's — so a leg that
// reaches for an id outside it has to know which block to hand the keyboard to;
// the walk between blocks is the Tab cycle, never a jump.
func cursorOwner(m *model, id string) string {
	for _, spec := range m.recapLevelPage().blocks {
		if recapRowIndex(spec.rows, id) >= 0 {
			return spec.id
		}
	}
	return ""
}

// stepTo walks the current level's cursor onto the row carrying id with the real
// movement key — the user's path, never a direct write of recap.selectedID — and
// fails the test when id is not on the level's cursor path.
//
// The id's block is focused first, because the path a movement key walks is the
// focused block's own: a leg that reaches for a row of another block would
// otherwise press j inside the block the keyboard is in and land on a row of
// that block, which is a walk the reader could not make either.
func stepTo(t *testing.T, m *model, id string) {
	t.Helper()
	if owner := cursorOwner(m, id); owner != "" && owner != m.recap.focus {
		focusBlock(t, m, owner)
	}
	rows := m.recapCursorRows()
	ids := m.recapSelectableIDs(rows)
	selected := m.recapResolved(rows)
	at, target := -1, -1
	for i, candidate := range ids {
		if candidate == selected {
			at = i
		}
		if candidate == id {
			target = i
		}
	}
	if at < 0 {
		t.Fatalf("the level's cursor is on no selectable row: %q", ids)
	}
	if target < 0 {
		t.Fatalf("%q is not on the level's cursor path: %q", id, ids)
	}
	for i := at; i != target; {
		if target > i {
			pressKey(m, keyMsg('j'))
			i++
			continue
		}
		pressKey(m, keyMsg('k'))
		i--
	}
	if row, ok := m.recapSelectedRow(); !ok || row.id != id {
		t.Fatalf("the cursor landed on %+v, want %q", row, id)
	}
}

// scrollRecapBand gives the current level's band a scroll position of its own
// with a press the cursor cannot consume: the cursor is walked onto the last
// selectable row of the block the keyboard is in, and one more movement key
// falls through to that block's own viewport and scrolls it a line (B-1,
// WINDOWS #36). It is the documented path past the cursor path, so a level whose
// sections all fit inside the band still has a scroll position to lose and to
// restore — the property the D-06 gates assert.
//
// The band is the focused block's now, so the walk visits the focus cycle: a
// block whose rows fit the height it was given has nothing below the cursor's
// path to scroll, and the press falls through to a viewport that cannot move —
// the next Tab hands the keyboard to the next block, and the first block that
// overflows takes the press. The lap is bounded by the level's own block count,
// so a page nothing can scroll fails here rather than looping, and a leg built
// on the helper can never pass vacuously.
//
// It leaves the keyboard in the block that scrolled and returns that block's
// offset: a caller that needs the walk's place must read the block's, not the
// focused block's — the two are the same only by accident.
func scrollRecapBand(t *testing.T, m *model) int {
	t.Helper()
	for range len(m.recapLevelPage().blocks) + 1 {
		if ids := m.recapSelectableIDs(m.recapCursorRows()); len(ids) > 0 {
			stepTo(t, m, ids[len(ids)-1])
		}
		before := levelOffset(m)
		pressKey(m, keyMsg('j'))
		if after := levelOffset(m); after != before {
			return after
		}
		pressKey(m, tabMsg())
	}
	t.Fatalf("the band did not scroll: no block took the fall-through past the cursor's path; the path is drawn as %v",
		placedIDs(m.recap.placement))
	return 0
}

// enterFixturePhase drives the fixture model into the phase page for id: the
// keys a user presses, so the level, the cursor and the scroll are the ones the
// program reaches rather than an assembled state.
func enterFixturePhase(t *testing.T, m *model, id string) {
	t.Helper()
	stepTo(t, m, id)
	pressKey(m, enterMsg())
	if m.recap.level != recapLevelPhase || m.recap.phaseID != id {
		t.Fatalf("Enter left the recap at level %v phase %q, want the page for %q",
			m.recap.level, m.recap.phaseID, id)
	}
}

// rowTexts is a row list's text, for failure messages.
func rowTexts(rows []recapRow) []string {
	texts := make([]string, 0, len(rows))
	for _, row := range rows {
		texts = append(texts, row.text)
	}
	return texts
}

// recapBody is a gate's reader of a level's content rows: the current level's
// page flattened — every block's rows in stack order, which is exactly what the
// composer draws inside the band — with the refused configuration's statement
// above them. The page's head and card band are chrome the composer spends above
// the band, so they are not rows and are not flattened here.
//
// It is a test-side reader and not a production path: production draws the
// composed frame (recapPublish, recapBodyLines), and this flattens the very page
// that frame was placed from, so a gate that reads it reads the page's content
// without measuring the frame's boxes.
//
// A state the reader can be in before any model lands — a failed registration, a
// parse still running, a directory that is not a GSD project — is the view's
// state and not a level's, so it is answered here as recapPage answers it
// (rule 11). Without that arm a gate reading a pre-page state would read a
// report out of a model that never landed.
//
// The statement is prepended rather than substituted, and it rides above the rows
// rather than replacing them: a configuration the loader refused is a fact about
// the project, not about the page the reader happens to be on, and it disables
// the feature rather than the dashboard — blanking a working report would trade
// one silence for another (A-05-18, T-05-43).
func (m *model) recapBody() []recapRow {
	var rows []recapRow
	if m.recapPrePage() {
		rows = m.recapPrePageRows()
	} else {
		rows = m.recapRows()
	}
	if m.measured.configErr != nil {
		rows = append(m.recapStatementRows(), rows...)
	}
	return rows
}

// recapRows is the current level's rows, flat: the level page's blocks
// concatenated in stack order. It is deliberately the flattening of the very
// page the placement placed, so a gate that reads it reads the page's own rows
// rather than a second build of them.
func (m *model) recapRows() []recapRow {
	blocks := m.recapLevelPage().blocks
	rows := make([]recapRow, 0, len(blocks)*4)
	for i := range blocks {
		rows = append(rows, blocks[i].rows...)
	}
	return rows
}

// recapMarkerText is a selected row's text with its leading two cells removed:
// the row's own indent, or the rail of the block it sits inside — the same two
// cells the marker spends, so the body text keeps its column whichever of the
// two the row is drawn with. The rail is matched through render.BoxRailPrefix,
// the exact prefix the block primitive writes, so the two cannot drift.
//
// It is the production rule read from the test side: the composer applies it
// through recapReplaceRail, and the gates compare the drawn line with the text
// this returns.
func (m *model) recapMarkerText(text string) string {
	if body, ok := strings.CutPrefix(text, render.BoxRailPrefix(m.profile)); ok {
		return body
	}
	return strings.TrimPrefix(text, render.RecapIndent)
}

// strippedRowTexts is a row list's text with the SGR taken back off: the
// reading a gate uses when it compares the block's rows with the mirror's own
// lines, where the presentation's styling is an overlay and the bytes beneath
// it are the content (D-08, D-10).
func strippedRowTexts(rows []recapRow) []string {
	texts := rowTexts(rows)
	for i := range texts {
		texts[i] = stripSGR(texts[i])
	}
	return texts
}

// pageCard returns the current page's band card carrying a title, failing when
// the page carries none. The phase band's cards are read by their title rather
// than by their index, so a leg asserting a figure says which reading it is
// about and the band's order is asserted where the order is the claim.
func pageCard(t *testing.T, m *model, title string) recapCardSpec {
	t.Helper()
	page := m.recapPage()
	for _, card := range page.cards {
		if card.title == title {
			return card
		}
	}
	titles := make([]string, 0, len(page.cards))
	for _, card := range page.cards {
		titles = append(titles, card.title)
	}
	t.Fatalf("the page carries no %q card; it carries %v", title, titles)
	return recapCardSpec{}
}

// blockRow returns the page's row carrying an id — a wave header, a plan row —
// failing when no block draws one. Which block a row landed in is not the claim
// under test, so the lookup spans the page's blocks: an assertion phrased on a
// row's identity reads the same whether the split put it on the left or the
// right.
func blockRow(t *testing.T, m *model, id string) recapRow {
	t.Helper()
	page := m.recapPage()
	for _, row := range page.head {
		if row.id == id {
			return row
		}
	}
	for _, block := range page.blocks {
		for _, row := range block.rows {
			if row.id == id {
				return row
			}
		}
	}
	t.Fatalf("the page draws no row with id %q", id)
	return recapRow{}
}

// pageCardIndex is a card's place in the band, or -1: the band's fixed order —
// Coverage, then Verification, then Blocked UAT — is asserted through it.
func pageCardIndex(m *model, title string) int {
	for i, card := range m.recapPage().cards {
		if card.title == title {
			return i
		}
	}
	return -1
}

// measuredCardLines returns the interior lines of the card carrying want, found
// by that text: it is how the gates read a measured figure that is no longer a
// row of its own — the figure line is what the reader scans for, the clause line
// beneath it is what qualifies it (measuredCardContent does the expansion).
//
// It carries the model because the card's extent is the model's own fact: the
// expansion ends where the block's grouping ends the figure (recapKPIGroups),
// and the grouping is a method on the model rather than a shape the rows draw.
func measuredCardLines(t *testing.T, m *model, rows []recapRow, want string) []string {
	t.Helper()
	texts := rowTexts(rows)
	for i, text := range texts {
		if strings.Contains(stripSGR(text), want) {
			return measuredCardContent(m, rows, i)
		}
	}
	t.Fatalf("no row carries %q:\n%q", want, texts)
	return nil
}

// measuredCardContent is the expansion measuredCardLines and the measuredstate
// frame legs share: the rows of the figure the row at index at belongs to — the
// figure line first, then the clause lines beneath it, ending where the block's
// own grouping ends that figure's group.
//
// The boundary comes from recapKPIGroups and never from the rows' shape. The
// block drew a blank row between two groups until design round 2; the round
// reclaimed it, and the figures abut now, so a reader that expanded while the
// next row was non-blank would swallow the following figure. The grouping the
// block flattens is the one thing that says where a card stops, and reading it
// here is what keeps the boundary a single owner.
//
// A figure the walk never produced — the figure-less statement a failure arm
// composes — is a group of one plain line, which is what lets a gate assert the
// two shapes apart. The lines come back as the figure's own content,
// SGR-stripped and padding trimmed, so a gate reads the figure and its clause
// rather than the drawing. There is no border to walk: a figure's rows are the
// KPI block's own now, and the line beneath the figure is its clause with
// nothing between them.
func measuredCardContent(m *model, rows []recapRow, at int) []string {
	end, ok := measuredCardEnd(m, at)
	if !ok {
		return nil
	}
	texts := rowTexts(rows)
	if end > len(texts) {
		end = len(texts)
	}
	lines := make([]string, 0, end-at)
	for _, text := range texts[at:end] {
		lines = append(lines, strings.TrimRight(stripSGR(text), " "))
	}
	return lines
}

// measuredCardEnd is the index one past the last row of the KPI group holding
// the block row at index at: the boundary read off the model's own grouping, and
// false when no group holds it — which is the caller's signal that the row it
// found is not a measured figure's at all.
func measuredCardEnd(m *model, at int) (int, bool) {
	end := 0
	for _, group := range m.recapKPIGroups() {
		end += len(group)
		if at < end {
			return end, true
		}
	}
	return 0, false
}

// measuredCardAt is the index of the row opening the card that carries want, or
// -1: the block's cards are read in order with it, so a gate can assert that
// the code figure precedes the git state without knowing how many lines either
// card takes at the width under test.
func measuredCardAt(t *testing.T, rows []recapRow, want string) int {
	t.Helper()
	for i, text := range rowTexts(rows) {
		if strings.Contains(stripSGR(text), want) {
			return i
		}
	}
	t.Fatalf("no row carries %q:\n%q", want, rowTexts(rows))
	return -1
}

// phaseLevelFixture is the in-process phase the grouping rules are asserted
// against: five plans, four of them declaring three different waves and one
// declaring none, listed out of wave order and with wave 1's two plans out of
// canonical order on purpose. Wave 1's order is the claim "the view keeps the
// model's order and never re-sorts a group" — a sorted input could not tell the
// two apart — and the scattered wave numbers make the header order provably the
// declared number's and not the list position's.
func phaseLevelFixture() gsd.Model {
	first, second, third := 1, 2, 3
	autonomous := false
	m := gsd.Model{
		Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true},
		Phases: []gsd.Phase{{
			ID: "1", Num: "01", Name: "Waves", PlanCount: 5,
			Plans: []gsd.Plan{
				{ID: "01-02", Wave: &first, Status: "planned"},
				{ID: "01-01", Wave: &first, Status: "complete"},
				{ID: "01-03", Wave: &third, Status: "planned"},
				{ID: "01-04", Status: "planned", Autonomous: &autonomous},
				{ID: "01-05", Wave: &second, Status: "planned"},
			},
		}},
	}
	m.Project.Current = &m.Phases[0]
	m.RecomputeTotals()
	return m
}

// phaseLevelModel is the in-process half of the grouping assertions: a model
// whose parse seam is the fixture above, already standing on its single phase's
// page with the cursor on the first wave header.
func phaseLevelModel(t *testing.T) *model {
	t.Helper()
	m := switchTestModel(t, 24)
	m.recapParse = func() (gsd.Model, error) { return phaseLevelFixture(), nil }
	enterRecapView(t, m)
	pressKey(m, enterMsg())
	if m.recap.level != recapLevelPhase || m.recap.phaseID != "1" {
		t.Fatalf("Enter left the recap at level %v phase %q, want the fixture phase's page",
			m.recap.level, m.recap.phaseID)
	}
	return m
}

// wantRow is one expected row of a level's page, in the order it is drawn.
type wantRow struct {
	kind recapRowKind
	id   string
}

// assertRows pins a level's rows — their kinds, their identities and their
// order — one row per entry, which is what makes a grouping claim checkable
// rather than eyeballed.
func assertRows(t *testing.T, rows []recapRow, want []wantRow) {
	t.Helper()
	if len(rows) != len(want) {
		t.Fatalf("the page holds %d rows, want %d:\n%q", len(rows), len(want), rowTexts(rows))
	}
	for i, w := range want {
		if rows[i].kind != w.kind || rows[i].id != w.id {
			t.Errorf("row %d is (kind %v, id %q), want (kind %v, id %q):\n%q",
				i, rows[i].kind, rows[i].id, w.kind, w.id, rowTexts(rows))
		}
	}
}

// TestRecapBandLayoutsClamp pins the out-of-range clamp's write-back: a spec
// naming a band the page does not declare is placed in the nearest declared
// band AND its own band field is corrected, because the composer selects a
// band's drawn blocks by that field — a clamped copy still naming the missing
// band would be placed and never drawn.
func TestRecapBandLayoutsClamp(t *testing.T) {
	bands := []recapBandSpec{
		{weight: 1, num: 3, den: 5},
		{weight: 1, num: 1, den: 2},
	}
	cases := []struct {
		name   string
		band   int
		wantAt int
	}{
		{"past the last band clamps to the last", 5, 1},
		{"a negative band clamps to the first", -1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			specs := []recapBlockSpec{{id: "a", band: tc.band}}
			layouts := recapBandLayouts(specs, 80, bands)
			for i, layout := range layouts {
				if i == tc.wantAt {
					if got := len(layout.specs); got != 1 {
						t.Fatalf("band %d holds %d specs, want the clamped one", i, got)
					}
					if got := layout.specs[0].band; got != tc.wantAt {
						t.Fatalf("the clamped spec still names band %d, want %d — the composer would skip it", got, tc.wantAt)
					}
					continue
				}
				if got := len(layout.specs); got != 0 {
					t.Fatalf("band %d holds %d specs, want none", i, got)
				}
			}
		})
	}
}

// TestRecapAllocateMin pins the allocator's general rule directly — every
// element floored at its OWN minimum, the minimums seated before the shares are
// split, and the repair moving a row only off an element that is above its own
// floor — at the cases the plan page cannot reach but the rule owns. Every case
// asserts the sum equals the band, because an allocation that stopped summing to
// its band would draw a page one row short.
func TestRecapAllocateMin(t *testing.T) {
	cases := []struct {
		name    string
		weights []int
		mins    []int
		band    int
		want    []int
	}{
		{
			// Nothing needs repair: the split's own shares already clear every floor,
			// so the general rule answers exactly what recapAllocate would.
			name:    "every element above its minimum is the weight split's own output",
			weights: []int{2, 3},
			mins:    []int{3, 3},
			band:    20,
			want:    []int{8, 12},
		},
		{
			// The plan page's own case at 112x18: the split leaves band 0 at
			// floor(14*2/5) = 5, one short of its minimum of 6, and the floor seats it
			// out of the remainder band 1 would have taken.
			name:    "a band below its minimum is raised off the band that can spare",
			weights: []int{2, 3},
			mins:    []int{6, 6},
			band:    14,
			want:    []int{6, 8},
		},
		{
			// The remainder lands below ITS OWN minimum, so the repair walks rows off
			// the larger element until the last is seated: 11 and 9 become 5 and 9, and
			// no row is ever taken off an element that is at its own floor.
			name:    "the last element's remainder below its own minimum is repaired",
			weights: []int{5, 1},
			mins:    []int{3, 9},
			band:    14,
			want:    []int{5, 9},
		},
		{
			// Zero weights state no preference, so the branch the column level has
			// always run — an equal share, parameterized to each element's own floor —
			// decides: both elements are raised to 10, and the last takes the band's
			// remainder over the first's share.
			name:    "zero weights share equally, each raised to its own minimum",
			weights: []int{0, 0},
			mins:    []int{3, 3},
			band:    20,
			want:    []int{10, 10},
		},
		{
			// A floor that bites at the zero-weight branch: the equal share of 10 is
			// below the first element's minimum of 12, so it is seated there and the
			// last takes what the band has left.
			name:    "a zero-weight element's own minimum floors its equal share",
			weights: []int{0, 0},
			mins:    []int{12, 4},
			band:    20,
			want:    []int{12, 8},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := recapAllocateMin(tc.weights, tc.mins, tc.band)
			if len(got) != len(tc.want) {
				t.Fatalf("recapAllocateMin(%v, %v, %d) = %v, want %v", tc.weights, tc.mins, tc.band, got, tc.want)
			}
			sum := 0
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("recapAllocateMin(%v, %v, %d) = %v, want %v", tc.weights, tc.mins, tc.band, got, tc.want)
					break
				}
				if got[i] < tc.mins[i] {
					t.Errorf("element %d is seated at %d, below its own minimum of %d: %v", i, got[i], tc.mins[i], got)
				}
				sum += got[i]
			}
			if sum != tc.band {
				t.Errorf("the allocation sums to %d, want the band's %d: %v — a short sum draws the page one row short", sum, tc.band, got)
			}
		})
	}
}

// TestRecapPhaseBody is D-01 and D-02's in-process proof at the second level:
// Enter on a phase row opens that phase's own full-body page — the mirror's phase
// row, then its plans grouped under the wave headers their own frontmatter
// declares — Enter on a header folds it without losing its number or its count,
// Enter on a plan row descends, and Esc walks back up without ever quitting. The
// grouping claims are asserted on the level's own rows, which is the structure
// the viewport receives; the frame literals and the frozen golden are the
// user-visible half.
func TestRecapPhaseBody(t *testing.T) {
	t.Run("Enter opens the phase page and Esc returns to the root", func(t *testing.T) {
		m, parsed := recapFixtureModel(t)

		// The root cursor opens on the model's own current phase, so the fixture's
		// two-phase tree is walked rather than defaulted into.
		row, ok := m.recapSelectedRow()
		if !ok || row.kind != recapRowPhase {
			t.Fatalf("the root cursor is not on a phase row: %+v", row)
		}
		if parsed.Project.Current == nil || row.id != parsed.Project.Current.ID {
			t.Fatalf("the root cursor is on phase %q, want the model's current phase", row.id)
		}
		defaultRoot := row.id
		// Walk to the page's subject before descending, so "the root came back
		// where it was left" is a claim about the walk and not about the default.
		stepTo(t, m, "2")
		wantRoot := "2"
		if wantRoot == defaultRoot {
			t.Fatal("the page's subject is the model's current phase, so the restore assertion would be vacuous")
		}

		enterFixturePhase(t, m, "2")
		// The breadcrumb names the path, and the body is the phase's own page: the
		// root's sections are gone (D-01's level replacement).
		if frame := m.render(); !strings.Contains(frame, "OpenGSD-core > efx-next > 02 Fixture Phase") {
			t.Errorf("the phase frame's breadcrumb does not name the path:\n%s", frame)
		} else if strings.Contains(frame, render.RecapHeadingPosition) {
			t.Errorf("the root report is still on screen below the phase page:\n%s", frame)
		}

		// Esc ascends exactly one level, and returns the root to the phase its
		// cursor was on rather than to the first row.
		if cmd := pressKey(m, escMsg()); cmd != nil {
			t.Error("Esc at the phase level returned a command, so it is not purely an ascent")
		}
		if m.recap.level != recapLevelRoot || m.recap.phaseID != "" {
			t.Fatalf("Esc left the recap at level %v phase %q, want the root", m.recap.level, m.recap.phaseID)
		}
		if got, ok := m.recapSelectedRow(); !ok || got.id != wantRoot {
			t.Errorf("the root cursor came back on %+v, want %q", got, wantRoot)
		}
		// Esc at the root is a no-op: `q` and ctrl+c keep the only quit jobs.
		if cmd := pressKey(m, escMsg()); cmd != nil {
			t.Error("Esc at the root returned a command, so it is not inert")
		}
		if m.recap.level != recapLevelRoot {
			t.Fatalf("Esc at the root moved the recap to level %v", m.recap.level)
		}
	})

	t.Run("the groups ascend by declared wave and keep the model's order", func(t *testing.T) {
		m := phaseLevelModel(t)
		page := m.recapPage()

		// The head is the mirror's phase row, glyph and all, so the page opens on
		// the line the root showed.
		if len(page.head) != 1 || !strings.Contains(page.head[0].text, render.GlyphCurrent+" 01 Waves") {
			t.Errorf("the page's identity row is not the mirror's phase row: %q", rowTexts(page.head))
		}
		// The band's three cards read the phase's own fields. This hand-built
		// fixture sets no per-phase Flags and derives no coverage (the parse path
		// writes it; this model skips the parse), so the figures read the zero
		// forms here — the non-zero phase-level figures are asserted against the
		// real fixture parse in TestRecapKPILevels.
		for _, want := range []struct{ title, figure string }{
			{recapCardCoverage, "0% (0/5 plans)"},
			{recapCardVerification, "0 gaps, 0 human checkpoints"},
			{recapCardBlockedUAT, "0"},
		} {
			if got := pageCard(t, m, want.title).figure; got != want.figure {
				t.Errorf("the %q card reads %q, want %q", want.title, got, want.figure)
			}
		}

		// Four wave groups split into two blocks — the first half on the left, the
		// rest beside it — each keeping the model's own order, the waves ascending
		// within the block and the plans in the order the model lists them.
		if len(page.blocks) != 2 {
			t.Fatalf("the phase page holds %d blocks, want the two the split makes", len(page.blocks))
		}
		left, right := page.blocks[0], page.blocks[1]
		if left.id != recapBlockWavesLeft || right.id != recapBlockWavesRight {
			t.Fatalf("the phase page's blocks are %q and %q, want the wave halves", left.id, right.id)
		}
		assertRows(t, left.rows, []wantRow{
			{recapRowWave, "1/wave:1"},
			{recapRowPlan, "01-02"},
			{recapRowPlan, "01-01"},
			{recapRowWave, "1/wave:2"},
			{recapRowPlan, "01-05"},
		})
		assertRows(t, right.rows, []wantRow{
			{recapRowWave, "1/wave:3"},
			{recapRowPlan, "01-03"},
			{recapRowWave, "1/wave:none"},
			{recapRowPlan, "01-04"},
		})
		// Each header states its own wave and its own magnitude, and the plans that
		// declared no wave are named rather than folded into wave 0 or wave 1.
		for i, want := range map[int]string{
			0: "Wave 1 · 2 plans",
			3: "Wave 2 · 1 plan",
		} {
			if text := left.rows[i].text; !strings.Contains(text, want) {
				t.Errorf("the left block's header at row %d reads %q, want it to state %q", i, text, want)
			}
		}
		for i, want := range map[int]string{
			0: "Wave 3 · 1 plan",
			2: "Wave not declared · 1 plan",
		} {
			if text := right.rows[i].text; !strings.Contains(text, want) {
				t.Errorf("the right block's header at row %d reads %q, want it to state %q", i, text, want)
			}
		}
		// The header's two runs read in their own registers: the name — the wave the
		// row is — takes the accent the block chrome is drawn in, and the count
		// clause dims. Colour is an overlay on the one plain header, so the coloured
		// row strips back to the bytes the monochrome page draws.
		coloured := phaseLevelModel(t)
		coloured.profile = render.Profile{Enabled: true}
		chead := coloured.recapPage().blocks[0].rows[0].text
		header, clause := render.Style("Wave 1", toneAccent, true), render.Style("· 2 plans", toneDim, true)
		if !strings.Contains(chead, header) || !strings.Contains(chead, clause) {
			t.Errorf("the coloured header %q does not carry the wave's name in the accent and its count dim", chead)
		} else if strings.Index(chead, header) > strings.Index(chead, clause) {
			t.Errorf("the coloured header reads its count before its name: %q", chead)
		}
		if got := stripSGR(chead); got != left.rows[0].text {
			t.Errorf("the coloured header strips to %q, want the plain header's bytes %q", got, left.rows[0].text)
		}
		// The plan rows carry the status the model derived and the ID the model
		// published, in the order the model lists them.
		if text := left.rows[1].text; !strings.Contains(text, "01-02") {
			t.Errorf("wave 1's first plan row reads %q", text)
		}
		// The titles name the runs the split made, and the run that reaches the
		// undeclared group is named rather than numbered.
		if left.title != "Waves 1–2" {
			t.Errorf("the left block is titled %q, want the run it holds", left.title)
		}
		if right.title != "Waves 3–?" {
			t.Errorf("the right block is titled %q, want the run it holds with the undeclared group flagged", right.title)
		}

		// The page's band is its own: the two boxes split the 80-cell body evenly
		// — 39 cells each, the second opening past the 2-cell gap — where the
		// shared three fifths a page that declares no band takes would draw 46
		// and 32. The expectation is the band's own ratio read through the helper
		// the placement reads it through, so the leg cannot pin a width the
		// arithmetic does not produce.
		half, _, ok := columnWidthsRatio(80, columnGap, 1, 2)
		if !ok {
			t.Fatalf("the 80-cell body did not split at the phase page's half")
		}
		placed := recapPlacePage(page, 80, 24, render.Profile{}, "")
		if got := placedColumnCount(placed); got != 2 {
			t.Fatalf("the 80-cell phase page drew %d columns, want the two wave boxes side by side: %v",
				got, placedIDs(placed))
		}
		lp, rp := placedBlockOf(t, placed, recapBlockWavesLeft), placedBlockOf(t, placed, recapBlockWavesRight)
		rightX := half + ansi.StringWidth(columnGap)
		if lp.x != 0 || lp.w != half || rp.x != rightX || rp.w != half {
			t.Errorf("the 80-cell phase page draws its wave boxes at %d+%d and %d+%d, want the even halves 0+%d and %d+%d",
				lp.x, lp.w, rp.x, rp.w, half, rightX, half)
		}
		if lp.h != rp.h {
			t.Errorf("the two wave boxes draw %d and %d rows tall, want the band's even split", lp.h, rp.h)
		}

		// One cell under the shared threshold the band folds: the page is one
		// full-width column and the two boxes stack in reading order.
		folded := recapPlacePage(page, 45, 24, render.Profile{}, "")
		if got := placedColumnCount(folded); got != 1 {
			t.Fatalf("the 45-cell phase page drew %d columns, want the folded one: %v", got, placedIDs(folded))
		}
		fl, fr := placedBlockOf(t, folded, recapBlockWavesLeft), placedBlockOf(t, folded, recapBlockWavesRight)
		if fl.x != 0 || fl.w != 45 || fr.x != 0 || fr.w != 45 {
			t.Errorf("the 45-cell phase page draws its wave boxes at %d+%d and %d+%d, want both full width at 0+45",
				fl.x, fl.w, fr.x, fr.w)
		}
		if fr.y <= fl.y {
			t.Errorf("the folded right box sits at row %d, want it below the left box's row %d", fr.y, fl.y)
		}
	})

	t.Run("a plan row carries its status glyph, and none when the status is absent", func(t *testing.T) {
		m := phaseLevelModel(t)
		page := m.recapPage()

		// The mark is read off the rows the page builds — one per plan, keyed by the
		// plan's own id — never off a frame: the glyph and the word come from the one
		// status the model published, so the two cannot disagree.
		rows := map[string]string{}
		for _, block := range page.blocks {
			for _, row := range block.rows {
				if row.kind == recapRowPlan {
					rows[row.id] = row.text
				}
			}
		}
		for _, leg := range []struct{ id, glyph string }{
			{"01-01", "✓"}, // complete
			{"01-02", "●"}, // planned
		} {
			text, ok := rows[leg.id]
			if !ok {
				t.Fatalf("the phase page builds no row for plan %s: %q", leg.id, rowTexts(page.blocks[0].rows))
			}
			if !strings.Contains(text, leg.glyph+" ") {
				t.Errorf("plan %s's row reads %q, want the %q its status earns", leg.id, text, leg.glyph)
			}
		}
		// The rest of the ladder, read through the same builder on the same model:
		// the loud mark for the halted state the model can yield, and nothing at all
		// — no glyph, no word — for a plan whose status is absent.
		if got := m.recapPlanRow(gsd.Plan{ID: "01-06", Status: "halted"}); !strings.Contains(got, "✗ ") {
			t.Errorf("a halted plan's row reads %q, want the loud mark", got)
		}
		if got := m.recapPlanRow(gsd.Plan{ID: "01-06"}); strings.ContainsAny(got, "✓●✗") {
			t.Errorf("a plan with no status reads %q, want no mark at all", got)
		}
	})

	t.Run("Enter folds a header and keeps its number and count", func(t *testing.T) {
		m := phaseLevelModel(t)
		header, ok := m.recapSelectedRow()
		if !ok || header.kind != recapRowWave || header.id != "1/wave:1" {
			t.Fatalf("the page's cursor opens on %+v, want the first wave header", header)
		}
		before := m.recapBody()

		pressKey(m, enterMsg())
		after := m.recapBody()
		// The two plans under wave 1 are gone and nothing else moved, the
		// header's own block included.
		if len(after) != len(before)-2 {
			t.Fatalf("folding wave 1 left %d rows, want %d:\n%q", len(after), len(before)-2, rowTexts(after))
		}
		folded := blockRow(t, m, header.id)
		if !strings.Contains(folded.text, recapFoldClosed) {
			t.Errorf("the folded header does not show the closed fold glyph: %q", folded.text)
		}
		for _, want := range []string{"Wave 1", "2 plans"} {
			if !strings.Contains(folded.text, want) {
				t.Errorf("the folded header lost %q: %q", want, folded.text)
			}
		}
		// The cursor never left the header it toggled, so a second Enter undoes
		// the first.
		if row, ok := m.recapSelectedRow(); !ok || row.id != header.id {
			t.Fatalf("the cursor moved off the header it folded: %+v", row)
		}
		pressKey(m, enterMsg())
		if got := rowTexts(m.recapBody()); strings.Join(got, "\n") != strings.Join(rowTexts(before), "\n") {
			t.Errorf("a second Enter did not restore the group:\n%q", got)
		}
	})

	t.Run("Enter descends a plan row and the ascent keeps the plan row", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		enterFixturePhase(t, m, "2")

		stepTo(t, m, "02-01")
		pressKey(m, enterMsg())
		if m.recap.level != recapLevelPlan || m.recap.planID != "02-01" || m.recap.phaseID != "2" {
			t.Fatalf("Enter on the plan row left the recap at level %v phase %q plan %q",
				m.recap.level, m.recap.phaseID, m.recap.planID)
		}
		if frame := m.render(); !strings.Contains(frame, "OpenGSD-core > efx-next > 02 Fixture Phase > 02-01") {
			t.Errorf("the plan frame's breadcrumb does not name the whole path:\n%s", frame)
		}

		// Enter on the plan page is a no-op: the page restates itself, unchanged.
		before := strings.Join(rowTexts(m.recapBody()), "\n")
		if cmd := pressKey(m, enterMsg()); cmd != nil {
			t.Error("Enter on the plan page returned a command")
		}
		if m.recap.level != recapLevelPlan {
			t.Fatalf("Enter on the plan page moved the recap to level %v", m.recap.level)
		}
		if after := strings.Join(rowTexts(m.recapBody()), "\n"); after != before {
			t.Errorf("Enter on the plan page changed the page:\n%s\n---\n%s", after, before)
		}

		// One Esc per level, and the phase page comes back with its cursor still on
		// the plan row it descended from (D-06).
		pressKey(m, escMsg())
		if m.recap.level != recapLevelPhase || m.recap.phaseID != "2" || m.recap.planID != "" {
			t.Fatalf("the first Esc left the recap at level %v phase %q plan %q",
				m.recap.level, m.recap.phaseID, m.recap.planID)
		}
		if got := m.recapResolved(m.recapBody()); got != "02-01" {
			t.Errorf("the phase page came back with its cursor on %q, want the plan it left", got)
		}
		pressKey(m, escMsg())
		if m.recap.level != recapLevelRoot {
			t.Fatalf("the second Esc left the recap at level %v, want the root", m.recap.level)
		}
	})

	t.Run("a phase with no plans descends and states the zero", func(t *testing.T) {
		m := switchTestModel(t, 24)
		enterRecapView(t, m)
		// The fixture's current phase carries no plans at all.
		pressKey(m, enterMsg())
		if m.recap.level != recapLevelPhase || m.recap.phaseID != "2" {
			t.Fatalf("Enter left the recap at level %v phase %q, want the empty phase's page",
				m.recap.level, m.recap.phaseID)
		}
		// The page is the identity row, the band and one full-width block: a
		// phase with no plans has no waves to split, so it states the zero under
		// the wave heading rather than under a wave number it does not have.
		page := m.recapPage()
		if len(page.head) != 1 || !strings.Contains(page.head[0].text, render.GlyphCurrent+" 02") {
			t.Errorf("the empty phase's head is %q, want the mirror's phase row", rowTexts(page.head))
		}
		if len(page.blocks) != 1 {
			t.Fatalf("the empty phase's page draws %d blocks, want the one the zero lives in", len(page.blocks))
		}
		block := page.blocks[0]
		if block.title != recapWavesHeading {
			t.Errorf("the empty phase's block is titled %q, want %q", block.title, recapWavesHeading)
		}
		if len(block.rows) != 1 || block.rows[0].text != recapNoPlans {
			t.Fatalf("the empty phase's block is %q, want the zero in one line", rowTexts(block.rows))
		}
		if frame := m.render(); !strings.Contains(frame, recapNoPlans) {
			t.Errorf("the empty phase's frame does not state the zero:\n%s", frame)
		}
	})

	t.Run("two renders of the same fixture are identical", func(t *testing.T) {
		first, _ := recapFixtureModel(t)
		enterFixturePhase(t, first, "2")
		after := renderRecapFrame(t, first, 80, 24)

		// A second, independent parse of the fixture drives a second model through
		// the same keys: the group order is the model's order, so nothing about the
		// page may depend on the walk that reached it.
		second, _ := recapFixtureModel(t)
		enterFixturePhase(t, second, "2")
		again := renderRecapFrame(t, second, 80, 24)
		if again != after {
			t.Fatalf("two renders of the fixture's phase page differ:\n%s\n---\n%s", again, after)
		}
	})

	t.Run("the recap's own overlay names the keys the drill-down adds", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		enterFixturePhase(t, m, "2")
		pressKey(m, keyMsg('?'))

		body := m.helpBody()
		if !strings.Contains(body, "enter") || !strings.Contains(body, "open") {
			t.Errorf("the recap's overlay does not name the descent's Enter:\n%s", body)
		}
		if !strings.Contains(body, "esc") || !strings.Contains(body, "back") {
			t.Errorf("the recap's overlay does not name the ascent's Esc:\n%s", body)
		}
	})

	t.Run("the phase frame is frozen at 80x24", func(t *testing.T) {
		m, parsed := recapFixtureModel(t)
		enterFixturePhase(t, m, "2")
		plan := parsed.Phases[1].Plans[0]

		got := renderRecapFrame(t, m, 80, 24)
		goldenBytes(t, "golden-recap-phase-80x24", got, render.Profile{})

		// The page is the phase's own: the mirror's row, the wave header the plan's
		// own frontmatter declares and the plan row under it.
		wave := "unknown"
		if plan.Wave != nil {
			wave = strconv.Itoa(*plan.Wave)
		}
		// The identity row is the mirror's own line over the same model, spelled
		// once and rendered by both surfaces — not a second layout of it.
		identity := render.RecapPhaseLine(parsed, &parsed.Phases[1], render.RecapCountColumn(parsed), render.Profile{})
		for _, want := range []string{
			"OpenGSD-core > efx-next > 02 Fixture Phase",
			identity,
			gutterMarker + "   " + recapFoldOpen + " Wave " + wave,
			"1 plan",
			plan.ID,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("the frozen phase frame lacks %q:\n%s", want, got)
			}
		}
		if strings.Contains(got, render.RecapHeadingWarming) {
			t.Errorf("the frozen phase frame carries the root's Warming section:\n%s", got)
		}
		// Colour is the designed overlay, never the designed content: a
		// regeneration cannot write an escape byte into the monochrome fixture
		// unnoticed (T-04-06).
		if strings.ContainsRune(got, '\x1b') {
			t.Errorf("the frozen frame carries an ESC byte under the monochrome profile:\n%s", got)
		}
		// Every declared pane size: the page wraps rather than being cut (D-04).
		assertRecapFits(t, m)
	})

	t.Run("collapsing keeps the wave number and the plan count on screen", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		enterFixturePhase(t, m, "2")

		expanded := m.render()
		header, ok := m.recapSelectedRow() // the wave header the page opens on
		if !ok || header.kind != recapRowWave {
			t.Fatalf("the page's cursor does not open on the wave header: %+v", header)
		}
		pressKey(m, enterMsg())
		collapsed := m.render()

		// D-02's rule, both ways round: the folded header still states the wave and
		// how much the wave holds, so collapsing never hides the magnitude.
		for name, frame := range map[string]string{"expanded": expanded, "collapsed": collapsed} {
			for _, want := range []string{"Wave 2", "1 plan"} {
				if !strings.Contains(frame, want) {
					t.Errorf("the %s phase frame lost %q:\n%s", name, want, frame)
				}
			}
		}
		// The header the user folded is the row the marker sits on in both frames,
		// so the fold is visible as the same row folding rather than a row moving.
		// Inside a box the marker replaces the rail's two cells, so the marked row
		// is the marker and a space over the row's own text — the row keeps the
		// column it had whether the block is boxed or not.
		marked := gutterMarker + " " + header.text
		if !strings.Contains(expanded, marked) {
			t.Errorf("the expanded phase frame does not mark the wave header:\n%s", expanded)
		}
		if !strings.Contains(collapsed, strings.Replace(marked, recapFoldOpen, recapFoldClosed, 1)) {
			t.Errorf("the collapsed phase frame does not mark the folded header:\n%s", collapsed)
		}
		// Collapsing hides the plans and nothing else.
		if strings.Contains(collapsed, "02-01") {
			t.Errorf("the collapsed frame still shows the plan row:\n%s", collapsed)
		}
	})
}

// enterFixturePlan drives the fixture model onto a plan's page: the root, the
// phase and then the plan row, each with the key a user presses.
func enterFixturePlan(t *testing.T, m *model, phaseID, planID string) {
	t.Helper()
	enterFixturePhase(t, m, phaseID)
	stepTo(t, m, planID)
	pressKey(m, enterMsg())
	if m.recap.level != recapLevelPlan || m.recap.phaseID != phaseID || m.recap.planID != planID {
		t.Fatalf("Enter left the recap at level %v phase %q plan %q, want the page for %s/%s",
			m.recap.level, m.recap.phaseID, m.recap.planID, phaseID, planID)
	}
}

// planPageFixture is the in-process plan the page's blocks are asserted against
// field by field: all four must_haves lists populated, a two-entry dependency
// list whose entries are long enough to wrap in a narrow pane, an explicit
// `autonomous: false` — the human-checkpoint signal the page must state as a
// fact — and a summary whose status, coverage and key files are all present.
func planPageFixture() gsd.Model {
	wave, autonomous := 2, false
	m := gsd.Model{
		Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true},
		Phases: []gsd.Phase{{
			ID: "1", Num: "01", Name: "Page", PlanCount: 1,
			Plans: []gsd.Plan{{
				ID:         "01-01",
				File:       "01-01-PLAN.md",
				Wave:       &wave,
				Autonomous: &autonomous,
				DependsOn:  []string{"internal/tui/recap.go", "internal/very/long/and/quite/deep/path/to/a/package/file.go"},
				Status:     "complete",
				MustHaves: gsd.MustHaves{
					Truths: []string{"the page renders every published field"},
					Artifacts: []gsd.MustHaveItem{
						{Path: "internal/tui/recap.go", Provides: "the plan page"},
					},
					KeyLinks: []gsd.MustHaveItem{
						{From: "Plan.MustHaves", To: "the page's blocks", Via: "recapMustHaves"},
					},
					Prohibitions: []string{"the page never evaluates a prohibition"},
				},
				Summary: &gsd.Summary{
					Status: "complete",
					Coverage: []gsd.SummaryCoverage{
						{ID: "T1", Description: "the page renders"},
					},
					KeyFiles: gsd.SummaryKeyFiles{
						Created:  []string{"internal/tui/recap.go"},
						Modified: []string{"internal/tui/model.go"},
					},
				},
				// The counting half of the pairing, published by the parse: a
				// hand-built pair must carry it too, or the page would read a
				// complete summary as uncounted.
				SummaryCounted: true,
			}},
		}},
	}
	m.Project.Current = &m.Phases[0]
	m.RecomputeTotals()
	return m
}

// planAbsentFixture is the other half of T-04-07: a plan that declares no wave,
// no autonomy, no must_haves and no summary. Every one of those absences must
// read as an absence — never as 0, false or an empty list that would tell the
// reader the artifact says something it does not.
func planAbsentFixture() gsd.Model {
	m := gsd.Model{
		Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true},
		Phases: []gsd.Phase{{
			ID: "1", Num: "01", Name: "Bare", PlanCount: 1,
			Plans: []gsd.Plan{{ID: "01-01", File: "01-01-PLAN.md"}},
		}},
	}
	m.Project.Current = &m.Phases[0]
	m.RecomputeTotals()
	return m
}

// planPageModel drives an in-process model onto its single phase's single plan's
// page, through the keys rather than by writing the level.
func planPageModel(t *testing.T, fixture gsd.Model) *model {
	t.Helper()
	if len(fixture.Phases) != 1 || len(fixture.Phases[0].Plans) != 1 {
		t.Fatalf("the fixture must carry exactly one phase with one plan")
	}
	m := switchTestModel(t, 24)
	m.recapParse = func() (gsd.Model, error) { return fixture, nil }
	enterRecapView(t, m)
	pressKey(m, enterMsg())
	if m.recap.level != recapLevelPhase {
		t.Fatalf("Enter left the recap at level %v, want the phase page", m.recap.level)
	}
	stepTo(t, m, fixture.Phases[0].Plans[0].ID)
	pressKey(m, enterMsg())
	if m.recap.level != recapLevelPlan {
		t.Fatalf("Enter left the recap at level %v, want the plan page", m.recap.level)
	}
	return m
}

// drawnBlockLines is one block's content as the reader sees it: the lines the
// composed band draws inside the block's own rect. They are cut from the drawn
// frame rather than read from the presenter's rows, so a gate asserting the
// block's shape asserts the bytes on screen — the box's rails and their padding
// are cut away and what remains is the block's content, trailing padding
// trimmed.
//
// The rect is the placement's, so the cut follows the same geometry the hit test
// and the composer follow; the content rows are the box's interior at the block
// heights the placement draws boxed, and the block's whole height otherwise
// (the unboxed form spends its first row on the title). Trailing blank rows are
// trailing blanks: a block is as tall as its weight earns and its content is the
// lines it fills, so the returned slice ends at the last line the block drew.
func drawnBlockLines(t *testing.T, m *model, id string) []string {
	t.Helper()
	block := placedBlock(t, m, id)
	band := m.recapBodyLines()
	first, last, inset := 0, block.h, 0
	if block.h >= recapBlockMinRows {
		// render.BoxRail is the rail prefix the box primitive writes: the
		// vertical rule and its one cell of padding, either side.
		first, last = 1, block.h-1
		inset = ansi.StringWidth(render.BoxRail)
	}
	lines := make([]string, 0, max(0, last-first))
	for local := first; local < last; local++ {
		at := bandRow(m.recap.placement, block.y) + local
		if at < 0 || at >= len(band) {
			t.Fatalf("the %q block's drawn row %d is outside the body band", id, local)
		}
		line := ansi.Cut(stripSGR(band[at]), block.x+inset, block.x+block.w-inset)
		lines = append(lines, strings.TrimRight(line, " "))
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// drawnCellColumn is the cell the drawn line holds want at, or a failure when
// the line does not carry it. It is how a gate states a column: a cell offset
// read off the drawn bytes, never a count of spaces the test derived.
func drawnCellColumn(t *testing.T, line, want string) int {
	t.Helper()
	at := strings.Index(line, want)
	if at < 0 {
		t.Fatalf("the drawn line lacks %q:\n%s", want, line)
	}
	return ansi.StringWidth(line[:at])
}

// TestRecapPlanPage is D-03's in-process proof: the third level renders the
// complete plan — identity, execution, must_haves and summary — from published
// fields alone, an absent optional as an absence rather than a default, and
// nothing the parse boundary did not sanitize.
func TestRecapPlanPage(t *testing.T) {
	t.Run("every block of the fixture plan is on the page", func(t *testing.T) {
		m, parsed := recapFixtureModel(t)
		enterFixturePlan(t, m, "2", "02-01")

		// The page's blocks, whole: the frame at 24 rows shows the band's head of a
		// page this long, so the blocks are asserted where they are all present.
		body := strings.Join(rowTexts(m.recapBody()), "\n")
		for _, want := range []string{
			"status: ",
			"wave: 2",
			// The dependency list is one fact now: it joins on its own row behind
			// the human label rather than becoming a label plus a bullet per entry.
			"Depends on: 01-01, 01-02",
			"autonomy: human",
			// The must-haves sub-headings are the human words, not the frontmatter's
			// own keys: the box's title already names the section, so the page reads
			// the plan rather than restating its frontmatter.
			"Truths:",
			"Artifacts:",
			"Key links:",
			"Prohibitions:",
			"coverage: 0/1 plan",
			"summary: " + recapNone,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("the plan page lacks %q:\n%s", want, body)
			}
		}
		// The status is the model's derived one, never a re-derived spelling.
		plan := parsed.Phases[1].Plans[0]
		if !strings.Contains(body, "status: "+plan.Status) {
			t.Errorf("the page does not carry the model's derived status %q:\n%s", plan.Status, body)
		}
		// The identity is the page's head — the rows drawn above the band, unboxed.
		head := strings.Join(rowTexts(m.recapLevelPage().head), "\n")
		for _, want := range []string{"Plan 02-01", "file: 02-01-PLAN.md"} {
			if !strings.Contains(head, want) {
				t.Errorf("the plan page's head lacks %q:\n%s", want, head)
			}
		}
		// The three figures the old band showed as cards are the Status block's own
		// facts now — the model's derived status, the wave and the autonomy — read
		// off the block the page draws rather than off a band it no longer has.
		page := m.recapLevelPage()
		status := strings.Join(rowTexts(recapBlockRows(page.blocks, recapBlockStatus)), "\n")
		for _, want := range []string{"status: " + plan.Status, "wave: 2", "autonomy: human"} {
			if !strings.Contains(status, want) {
				t.Errorf("the Status block reads %q, want the figure the model publishes: %q", status, want)
			}
		}
		// The page restates the root's sections nowhere.
		if strings.Contains(body, render.RecapHeadingPosition) {
			t.Errorf("the plan page carries the root's Position section:\n%s", body)
		}
	})

	t.Run("the whole page is reachable in the pane", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		enterFixturePlan(t, m, "2", "02-01")

		// The page is a band of blocks, each scrolled on its own: the tail of every
		// block is reached by walking the focus cycle onto it and pressing a
		// movement key the cursor cannot consume, which is the block's own key. The
		// page has no selectable row at all, so every movement key is that key.
		for _, id := range m.recap.placement.order {
			focusBlock(t, m, id)
			vp := m.recapFocusedVP()
			for i := 0; i < 40 && !vp.AtBottom(); i++ {
				pressKey(m, tea.KeyPressMsg{Code: tea.KeyPgDown})
			}
			if !vp.AtBottom() {
				t.Fatalf("the %q block never reached its bottom in a 24-row pane", id)
			}
		}
		// What the frame shows is the block the walk left focused, scrolled to its
		// own bottom: its last content line is drawn, so the pane carries the tail
		// the reader asked for. The want is read off that block's viewport rather
		// than listed per page, because a four-block page in a 20-row band cannot
		// hold every block's tail at once — the pane states one window, and the one
		// that must be whole is the focused block's.
		focused := placedBlock(t, m, m.recap.placement.focus)
		frame := m.render()
		content := strings.Split(focused.vp.GetContent(), "\n")
		last := strings.TrimRight(content[len(content)-1], " ")
		if last == "" {
			t.Fatalf("the focused %q block's content ends on a blank line:\n%q", focused.spec.id, content)
		}
		if !strings.Contains(frame, last) {
			t.Errorf("the focused %q block's last content line %q is not in the frame:\n%s", focused.spec.id, last, frame)
		}
		// The scrolls went through the blocks' own viewports and nowhere else (D-04):
		// no block carries a horizontal offset after them.
		for _, block := range m.recap.placement.blocks {
			if block.vp.XOffset() != 0 {
				t.Errorf("the %q block carries a horizontal offset %d", block.spec.id, block.vp.XOffset())
			}
		}
	})

	t.Run("the plan frame is frozen at 80x24", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		enterFixturePlan(t, m, "2", "02-01")

		got := renderRecapFrame(t, m, 80, 24)
		goldenBytes(t, "golden-recap-plan-80x24", got, render.Profile{})

		// The page's own shape: the identity head and the two band rows — the
		// Execution facts beside the Status box on the first, the must-haves beside
		// the summary on the second.
		for _, want := range []string{
			"OpenGSD-core > efx-next > 02 Fixture Phase > 02-01",
			"Plan 02-01",
			"file: 02-01-PLAN.md",
			"Status",
			"Execution",
			"Must haves",
			"Summary",
			"status: ",
			"wave: 2",
			"autonomy: human",
			// `Depends on:` opens the joined row that reads whole in the frame at
			// 80 cells — the fixture's own two short ids, 24 cells inside the box's
			// 35-cell content column — and it is read on the pair's first line now
			// that the two facts no longer share one.
			"Depends on: 01-01, 01-02",
			"Truths:",
			"coverage: 0/1 plan",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("the frozen plan frame lacks %q:\n%s", want, got)
			}
		}
		if strings.ContainsRune(got, '\x1b') {
			t.Errorf("the frozen frame carries an ESC byte under the monochrome profile:\n%s", got)
		}
		// The two column origins are the page's own layout, not a wrap artifact: the
		// composer joined two runs, which the placement's drawn blocks state. Both
		// rows split in half now, so the page's drawn blocks start at two distinct
		// cells — 0 and 41, a 39-cell box plus the two-cell gap — where the 3/4 band
		// used to put a third origin at 60.
		if got := placedColumnCount(m.recap.placement); got != 2 {
			t.Errorf("the plan page joined %d columns at 80 cells, want the two its blocks' halves declare", got)
		}
		// The trade this ratio makes at 80 cells, stated rather than left to be
		// inferred from the frame's bytes: the pair needs 24 + 1 + 15 = 40 cells of
		// content column and the 1/2 box gives 35, so the grid's right cell — the 14
		// cells left of the split's 20 — cannot take the 15-cell status fact and the
		// block draws one fact per line. No ratio seats the pair here; at 112 cells
		// it does, which the two-across leg below asserts.
		if lines := drawnBlockLines(t, m, recapBlockExecution); len(lines) != 2 {
			t.Errorf("the Execution block draws %d content lines at 80x24, want the two its unseated pair takes:\n%s",
				len(lines), strings.Join(lines, "\n"))
		}
		assertRecapFits(t, m)
	})

	t.Run("a short pane draws the whole plan page", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		enterFixturePlan(t, m, "2", "02-01")

		// The pane the pre-fix allocation collapsed: 18 rows leave the page 14 below
		// its two-row head, and the weight split alone gives band 0 floor(14*2/5) = 5
		// against the six its two blocks need. The row comes off band 1, which the
		// same split left at nine, so the bands seat at 6 and 8 and the page draws
		// whole rather than trading four blocks for one.
		got := renderRecapFrame(t, m, 112, 18)
		goldenBytes(t, "golden-recap-plan-112x18", got, render.Profile{})

		// The page's four blocks, in reading order. The count is the regression's own
		// statement: the allocation that withheld band 0's sixth row drew the focused
		// block alone.
		wantIDs := []string{recapBlockExecution, recapBlockStatus, recapBlockMustHaves, recapBlockSummary}
		ids := placedIDs(m.recap.placement)
		if len(ids) != len(wantIDs) {
			t.Fatalf("the 112x18 pane places %v, want the page's four blocks %v", ids, wantIDs)
		}
		for i := range wantIDs {
			if ids[i] != wantIDs[i] {
				t.Errorf("the 112x18 pane places %v, want %v", ids, wantIDs)
				break
			}
		}
		// Each band is seated at or above its own minimum — the two blocks it holds at
		// recapBlockMinRows each — and the split is the weight's own: 14 leftover rows
		// over weights 2 and 3 gives 5 and 9, and band 0's minimum of 6 pulls one row
		// off band 1.
		bands := m.recap.placement.bands
		if len(bands) != 2 {
			t.Fatalf("the 112x18 pane seats %d bands, want the page's two", len(bands))
		}
		for i, h := range bands {
			if h < 2*recapBlockMinRows {
				t.Errorf("the 112x18 band %d holds %d rows, below its own minimum of %d", i, h, 2*recapBlockMinRows)
			}
		}
		if bands[0] != 6 || bands[1] != 8 {
			t.Errorf("the 112x18 pane seats bands %v, want [6 8]: the weight split alone gives 5 and 9, and band 0's minimum of 6 takes the sixth row off band 1",
				bands)
		}
		// Both rows split in half, so the page's drawn blocks start at two distinct
		// cells — 0 and 57, a 55-cell box plus the two-cell gap — the same shape the
		// 80-cell leg pins.
		if got := placedColumnCount(m.recap.placement); got != 2 {
			t.Errorf("the 112x18 page joined %d columns, want the two its blocks' halves declare", got)
		}
		for _, want := range []string{recapExecutionHeading, recapStatusHeading, recapMustHavesHeading, recapSummaryHeading} {
			if !strings.Contains(got, want) {
				t.Errorf("the 112x18 frame lacks the %q block:\n%s", want, got)
			}
		}

		// The boundary pair, which is the degrade law's own proof. 112x16 leaves 12
		// rows below the head — exactly the minimums' sum of 2*3 + 2*3 — so the page
		// still draws whole, seated at its minimums; 112x15 leaves 11, one row short
		// of them, so the page degrades to the focused block alone. Both sizes
		// collapsed before the fix, which is why 16 is the law's exact fit rather than
		// a leftover of the repair.
		renderRecapFrame(t, m, 112, 16)
		if ids := placedIDs(m.recap.placement); len(ids) != 4 {
			t.Fatalf("the 112x16 pane places %v, want the whole page: 12 leftover rows are exactly the four blocks' minimums", ids)
		}
		if bands := m.recap.placement.bands; bands[0] != 6 || bands[1] != 6 {
			t.Errorf("the 112x16 pane seats bands %v, want [6 6]: the minimums' sum is the whole leftover", bands)
		}

		renderRecapFrame(t, m, 112, 15)
		blocks := m.recap.placement.blocks
		if len(blocks) != 1 {
			t.Fatalf("the 112x15 pane places %v, want the focused block alone: 11 leftover rows are one short of the minimums' 12",
				placedIDs(m.recap.placement))
		}
		if blocks[0].spec.id != m.recap.placement.focus {
			t.Errorf("the 112x15 pane draws %q, want the focused %q", blocks[0].spec.id, m.recap.placement.focus)
		}

		// The size the acceptance names as unchanged: at 112x19 the leftover is 15 and
		// the weight split's own 6 and 9 already clear every minimum, so the repair
		// moves nothing. The digest tables carry the byte-level half of that claim for
		// the frozen tiers.
		renderRecapFrame(t, m, 112, 19)
		if bands := m.recap.placement.bands; bands[0] != 6 || bands[1] != 9 {
			t.Errorf("the 112x19 pane seats bands %v, want the weight split's own [6 9]", bands)
		}
		if ids := placedIDs(m.recap.placement); len(ids) != 4 {
			t.Errorf("the 112x19 pane places %v, want the whole page", ids)
		}
	})

	t.Run("the execution facts lay two across the box", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		enterFixturePlan(t, m, "2", "02-01")
		renderRecapFrame(t, m, 112, 24)

		// The grid's arithmetic, read off the drawn band rather than from the
		// presenter's rows: the Execution box is 55 cells at 112 — half the body
		// beside the two-cell gap — so its content column is 51, the split spends
		// 30 and 20 either side of the grid's one-cell gap, and both of the
		// fixture's facts seat — the 24-cell dependency fact in the left cell, the
		// 15-cell status in the right one — so the pair is one drawn line. The leg
		// is asked for at 112 rather than at 80 because the pair needs 40 cells of
		// content column and the 80-cell box's half gives 35, so the pair cannot
		// seat there; the frozen 80x24 leg asserts that side.
		lines := drawnBlockLines(t, m, recapBlockExecution)
		if len(lines) != 1 {
			t.Fatalf("the Execution block draws %d content lines at 112x24, want the one its pair takes:\n%s",
				len(lines), strings.Join(lines, "\n"))
		}
		if !strings.Contains(lines[0], "Depends on: 01-01, 01-02") || !strings.Contains(lines[0], "status: planned") {
			t.Errorf("the Execution block's drawn line is not %q beside %q:\n%s",
				"Depends on: 01-01, 01-02", "status: planned", lines[0])
		}
		// The two-across form is a table: the right fact starts at the split's own
		// cell — the left cell's 30 plus the grid's one-cell gap.
		if want := 30 + ansi.StringWidth(recapFactGap); drawnCellColumn(t, lines[0], "status: planned") != want {
			t.Errorf("the right fact starts at cell %d, want the split's %d",
				drawnCellColumn(t, lines[0], "status: planned"), want)
		}
	})

	t.Run("a pair the cells cannot seat draws one fact per line", func(t *testing.T) {
		// The same facts in a narrower frame: at 61 cells the 1/2 band leaves the
		// Execution box 29 wide, its content column 25, and the split's cells 14 and
		// 10, so the 24-cell dependency fact no longer seats and the pair degrades to
		// one fact per line. The law the numbers obey: the pair needs 40 cells of
		// content column, so no frame narrower than 92 cells seats it at 1/2 — this
		// tier and the 80-cell one are both under it. The degrade is content-driven,
		// never a mode the block drops into.
		m, _ := recapFixtureModel(t)
		enterFixturePlan(t, m, "2", "02-01")
		renderRecapFrame(t, m, 61, 24)

		lines := drawnBlockLines(t, m, recapBlockExecution)
		if len(lines) != 2 {
			t.Fatalf("the Execution block draws %d content lines at 61x24, want the degraded pair's two:\n%s",
				len(lines), strings.Join(lines, "\n"))
		}
		// The degraded pair is one fact per line, the second starting at the
		// interior's first cell — its own row, not the right cell of a grid.
		if !strings.Contains(lines[0], "Depends on: 01-01, 01-02") {
			t.Errorf("the dependency fact is not on its own drawn line:\n%s", lines[0])
		}
		if !strings.Contains(lines[1], "status: planned") {
			t.Errorf("the status fact is not on its own drawn line:\n%s", lines[1])
		}
		if got := drawnCellColumn(t, lines[1], "status: planned"); got != 0 {
			t.Errorf("the degraded pair's second fact starts at cell %d, want the interior's first cell", got)
		}
	})

	t.Run("a summary's status, coverage and key files are rendered", func(t *testing.T) {
		m := planPageModel(t, planPageFixture())
		body := strings.Join(rowTexts(m.recapBody()), "\n")

		for _, want := range []string{
			"coverage: 1/1 plan",
			"status: complete",
			"coverage:",
			"T1 — the page renders",
			"key files created:",
			"- internal/tui/recap.go",
			"key files modified:",
			"- internal/tui/model.go",
			"Truths:",
			"- the page renders every published field",
			"Artifacts:",
			"internal/tui/recap.go — the plan page",
			"Key links:",
			"Plan.MustHaves -> the page's blocks via recapMustHaves",
			"Prohibitions:",
			"- the page never evaluates a prohibition",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("the plan page lacks %q:\n%s", want, body)
			}
		}
	})

	t.Run("a blocked summary pairs but is not counted", func(t *testing.T) {
		// The producer state the corpus really writes when an executor stops: a
		// plan whose only summary of its stem carries `status: blocked`. It must
		// pair — a nil Summary is exactly and only "no summary file anywhere",
		// and the page names it — and it must not count, so the plan page's
		// coverage line, the phase page one level up and the project totals all
		// name the same zero. The copy of the fixture gains the one file; the
		// shared fixture on disk is untouched.
		root := recapFixtureRoot(t)
		summary := filepath.Join(root, ".planning", "phases", "02-fixture-phase", "02-01-SUMMARY.md")
		if err := os.WriteFile(summary, []byte("---\nstatus: blocked\n---\n\nBlocked.\n"), 0o644); err != nil {
			t.Fatalf("write the blocked summary: %v", err)
		}
		parsed, err := gsd.Parse(root)
		if err != nil {
			t.Fatalf("parse the blocked tree: %v", err)
		}
		if len(parsed.Problems) != 0 {
			t.Fatalf("the blocked tree raised %d problems: %+v", len(parsed.Problems), parsed.Problems)
		}
		plan := parsed.Phases[1].Plans[0]
		if plan.Summary == nil {
			t.Fatal("the blocked summary did not pair, so the page would read `summary: none`")
		}
		if plan.SummaryCounted {
			t.Fatal("the blocked summary counts, so the page's coverage line would contradict the phase's")
		}
		if plan.Status != "planned" {
			t.Fatalf("the blocked plan's derived status is %q, want planned", plan.Status)
		}
		if parsed.Phases[1].SummaryCount != 0 || parsed.Totals.Summaries != 0 {
			t.Fatalf("the blocked summary entered the counts: phase %d, project %d",
				parsed.Phases[1].SummaryCount, parsed.Totals.Summaries)
		}

		m := renderRecapModel(t, parsed)
		enterFixturePlan(t, m, "2", "02-01")
		body := strings.Join(rowTexts(m.recapBody()), "\n")
		for _, want := range []string{
			"status: planned",
			"coverage: 0/1 plan",
			"status: blocked",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("the blocked plan's page lacks %q:\n%s", want, body)
			}
		}
		if strings.Contains(body, "coverage: 1/1 plan") {
			t.Errorf("the page counts an uncountable summary:\n%s", body)
		}

		// The figure one level up is the same zero: the two adjacent pages
		// cannot name different numerators for the same plan.
		pressKey(m, escMsg())
		if m.recap.level != recapLevelPhase {
			t.Fatalf("Esc left the recap at level %v, want the phase page", m.recap.level)
		}
		// The band reads the same zero the plan page's own coverage line stated,
		// so the two adjacent pages cannot name different numerators.
		if got, want := pageCard(t, m, recapCardCoverage).figure, "0% (0/1 plans)"; got != want {
			t.Errorf("the phase band reads %q, want the zero the plan page below it stated: %q", got, want)
		}
	})

	t.Run("an absent wave and autonomy read as absent, not as defaults", func(t *testing.T) {
		m := planPageModel(t, planAbsentFixture())
		body := strings.Join(rowTexts(m.recapBody()), "\n")

		for _, want := range []string{
			"status: " + recapAbsent,
			"wave: " + recapAbsent,
			"autonomy: " + recapAbsent,
			"Depends on: " + recapNone,
			"coverage: 0/1 plan",
			"summary: " + recapNone,
			"Truths: " + recapNone,
			"Artifacts: " + recapNone,
			"Key links: " + recapNone,
			"Prohibitions: " + recapNone,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("the bare plan's page lacks %q:\n%s", want, body)
			}
		}
		// The other side of T-04-07: an unknown must not render as the value a
		// default would have produced.
		for _, absent := range []string{"wave: 0", "autonomy: true", "autonomy: false"} {
			if strings.Contains(body, absent) {
				t.Errorf("the bare plan's page reads %q, which claims what the artifact does not say:\n%s", absent, body)
			}
		}
		// The Execution block's two facts do not seat at 80 cells: `Depends on: none`
		// is 16 cells in the split's 20-cell left cell, but `status: not declared` is
		// 20 where the box's 35-cell content column leaves the right cell 14, so the
		// pair draws one fact per line and the absence spellings are read off the two.
		renderRecapFrame(t, m, 80, 24)
		lines := drawnBlockLines(t, m, recapBlockExecution)
		if len(lines) != 2 {
			t.Fatalf("the bare plan's Execution block draws %d content lines, want the two its unseated facts take:\n%s",
				len(lines), strings.Join(lines, "\n"))
		}
		for i, want := range []string{"Depends on: " + recapNone, "status: " + recapAbsent} {
			if !strings.Contains(lines[i], want) {
				t.Errorf("the bare plan's drawn Execution line %d lacks %q:\n%s", i, want, lines[i])
			}
		}
		// The Status box's own facts fit its 35-cell content column whole at 80
		// cells now; the spellings are read from the block's content, which is the
		// bytes the model published.
		status := strings.Join(strings.Fields(stripSGR(placedBlock(t, m, recapBlockStatus).vp.GetContent())), " ")
		for _, want := range []string{"status: " + recapAbsent, "wave: " + recapAbsent, "autonomy: " + recapAbsent} {
			if !strings.Contains(status, want) {
				t.Errorf("the bare plan's Status block lacks %q:\n%s", want, status)
			}
		}
		// An explicit false is the human checkpoint and renders as the fact it is.
		withFalse := strings.Join(rowTexts(planPageModel(t, planPageFixture()).recapBody()), "\n")
		if !strings.Contains(withFalse, "autonomy: human") {
			t.Errorf("a declared false autonomy does not render its human checkpoint:\n%s", withFalse)
		}
	})

	t.Run("hostile frontmatter reaches the page sanitized", func(t *testing.T) {
		root := recapOutsideRoot(t)
		writeHostilePlan(t, root)
		parsed, err := gsd.Parse(root)
		if err != nil {
			t.Fatalf("parse the hostile tree: %v", err)
		}
		if len(parsed.Phases) != 1 || len(parsed.Phases[0].Plans) != 1 {
			t.Fatalf("the hostile tree parsed %d phases, want one phase with one plan", len(parsed.Phases))
		}
		m := newTestModel(render.Profile{})
		m.width, m.height = 112, 24
		installStubSource(m)
		m.recapParse = func() (gsd.Model, error) { return parsed, nil }
		enterRecapView(t, m)
		enterFixturePlan(t, m, parsed.Phases[0].ID, parsed.Phases[0].Plans[0].ID)

		frame := m.render()
		// T-04-06: the parse boundary is the sanitizer, so what reaches the frame is
		// already inert. The escape's *text* survives — it is printable, and dropping
		// it would be an invention — but the byte that would drive the terminal does
		// not.
		if strings.ContainsRune(frame, '\x1b') {
			t.Errorf("a hostile plan put an ESC byte in the frame:\n%q", frame)
		}
		if strings.ContainsRune(frame, '\x07') {
			t.Errorf("a hostile plan put a BEL byte in the frame:\n%q", frame)
		}
		if !strings.Contains(frame, "[31m") {
			t.Errorf("the hostile dependency did not reach the page as text:\n%q", frame)
		}
		// The joined dependency list is one fact and sits on the block's first
		// content line beside its label, so the tab's replacement is read from the
		// block's own content — the lines the composer wrapped — with the label the
		// fragment opens on. The frame is asked for at 112 cells because the joined
		// row is 44 cells and the 80-cell box's 35-cell content column wraps it, so
		// this leg would read a prefix there; at 112 the row reaches the frame
		// intact inside the 51-cell column.
		content := placedBlock(t, m, recapBlockExecution).vp.GetContent()
		if !strings.Contains(content, "Depends on: [31mred[0m, tab separated") {
			t.Errorf("the hostile dependency's tab did not become a space on the fact's own line:\n%q", content)
		}
	})
}

// TestRecapPlanPageFallsBack is the guard the plan level's single phase lookup
// exists for: a plan page whose phase has left the model renders the root's rows
// rather than indexing an inventory that no longer carries its subject.
//
// The state is constructed rather than reached, and it is worth saying so: the
// two lookups the repair removed were adjacent and mutation-free, so the index
// cannot differ today and no reader has been able to trigger this. The test pins
// the guard, not a reproduced failure — a later edit that reintroduced an
// unguarded index fails here instead of on a key press (A-05-29, T-05-51).
func TestRecapPlanPageFallsBack(t *testing.T) {
	// rootRows is the root page's whole body, block by block in stack order —
	// the rows the fallback has to be, read off the page rather than off the
	// flattening the current level would answer with.
	rootRows := func(m *model) string {
		blocks := m.recapRootPage().blocks
		texts := make([]string, 0, len(blocks)*4)
		for i := range blocks {
			texts = append(texts, rowTexts(blocks[i].rows)...)
		}
		return strings.Join(texts, "\n")
	}

	// The body against the root's own rows, compared as text. The fallback IS the
	// root's page, so any other body would be a page the reader did not ask for
	// under a breadcrumb naming one they did.
	assertRootRows := func(t *testing.T, m *model) {
		t.Helper()
		if got, want := strings.Join(rowTexts(m.recapBody()), "\n"), rootRows(m); got != want {
			t.Errorf("the plan level fell back to something that is not the root's rows:\n%s", got)
		}
	}

	t.Run("a plan level whose phase has left renders the root", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		m.recap.level = recapLevelPlan
		m.recap.phaseID = "99"
		m.recap.planID = "99-01"

		assertRootRows(t, m)
	})

	t.Run("a plan level whose plan has left renders the root", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		m.recap.level = recapLevelPlan
		m.recap.phaseID = "2"
		m.recap.planID = "02-99"

		assertRootRows(t, m)
	})

	t.Run("a plan level whose subject is present still renders the plan", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		enterFixturePlan(t, m, "2", "02-01")

		// The identity is the page's head — the rows drawn above the band — and the
		// blocks are the plan's own sections.
		head := strings.Join(rowTexts(m.recapLevelPage().head), "\n")
		if !strings.Contains(head, "Plan 02-01") {
			t.Errorf("the plan page stopped naming the plan it is on:\n%s", head)
		}
		body := strings.Join(rowTexts(m.recapBody()), "\n")
		if !strings.Contains(body, "Truths:") {
			t.Errorf("the plan page stopped rendering the plan it is on:\n%s", body)
		}
		if body == rootRows(m) {
			t.Error("the plan level rendered the root's rows with its subject present, so the guard swallows the page it is meant to protect")
		}
	})
}

// writeHostilePlan writes the smallest planning tree whose one plan carries an
// escape sequence, a bell and a tab in the fields the page renders. It is a real
// tree read by the real gsd.Parse on purpose: the sanitizing boundary under test
// is the parser's, so a hand-built model would test nothing.
func writeHostilePlan(t *testing.T, root string) {
	t.Helper()
	phase := filepath.Join(root, ".planning", "phases", "01-hostile")
	if err := os.MkdirAll(phase, 0o755); err != nil {
		t.Fatalf("create %s: %v", phase, err)
	}
	roadmap := "# Roadmap\n\n- [ ] **Phase 1: Hostile**\n"
	if err := os.WriteFile(filepath.Join(root, ".planning", "ROADMAP.md"), []byte(roadmap), 0o644); err != nil {
		t.Fatalf("write ROADMAP.md: %v", err)
	}
	// The escapes are YAML's own (ESC, BEL, TAB), so the frontmatter decodes and
	// the hostile bytes are what the parser hands on: a file YAML refused would
	// test the decoder's tolerance instead of the sanitizer's.
	plan := "---\nphase: 01-hostile\nplan: 01\nwave: 1\n" +
		`depends_on: ["\x1b[31mred\x1b[0m", "tab\tseparated", "\x07bell"]` + "\n" +
		"autonomous: false\n---\n\n<objective>\nHostile.\n</objective>\n"
	if err := os.WriteFile(filepath.Join(phase, "01-01-PLAN.md"), []byte(plan), 0o644); err != nil {
		t.Fatalf("write the hostile plan: %v", err)
	}
}

// TestRecapRoundTrip is D-06's proof at the walk's full depth: root -> phase ->
// plan -> phase -> root leaves the root's place exactly where it was — the
// keyboard in the same block, its cursor on the same row and its band scrolled
// to the same line, the frame byte for byte the one the reader left — so the
// ascent restores a level rather than recomputing it. The narrow-pane leg is
// D-04's: the plan page's longest lines wrap at 45 cells, and a fragment only a
// wrapped tail can carry is what proves it.
func TestRecapRoundTrip(t *testing.T) {
	t.Run("the walk leaves the root's cursor and scroll unchanged", func(t *testing.T) {
		m, _ := recapFixtureModel(t)

		// Establish a root the walk has something to lose from. The root is a page
		// of blocks now, so its place is per block and both halves are read off the
		// block the reader is in (D-06's per-block place). Five rows is the tier
		// that makes the Phases block overflow — the band is three rows and the
		// block's interior one, against the two phase rows the fixture carries —
		// so the cursor walking onto the fixture's last phase already leaves the
		// block scrolled: the follow brings the selected row into view, and the
		// offset it lands on is not the top.
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 5})
		stepTo(t, m, "2")
		wantCursor := m.recapResolved(m.recapCursorRows())
		if wantCursor != "2" {
			t.Fatalf("the root cursor is on %q, want the second phase", wantCursor)
		}
		wantFocus := m.recap.focus
		wantOffset := blockOffset(m, wantFocus)
		if wantOffset == 0 {
			t.Fatal("the root sits at offset 0, so the restore assertion would be vacuous")
		}
		wantFrame := strings.TrimSuffix(m.render(), "\n")

		// The descent needs a taller pane than the walk's own tier: at five rows
		// the phase page spends five on its head and card band and cannot draw a
		// block at all, so the plan row would be unreachable. The window is put
		// back before the ascent, which is what makes the restore a claim about
		// the place the store kept (D-06) rather than about a frame the resize
		// would have had to recompose anyway.
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 10})
		enterFixturePlan(t, m, "2", "02-01")
		assertFrameFits(t, m.render(), 80, 10)

		pressKey(m, escMsg())
		pressKey(m, escMsg())
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 5})
		if m.recap.level != recapLevelRoot {
			t.Fatalf("the ascent left the recap at level %v, want the root", m.recap.level)
		}
		if got := m.recap.focus; got != wantFocus {
			t.Errorf("the root's keyboard came back in %q, want %q", got, wantFocus)
		}
		if got := blockOffset(m, wantFocus); got != wantOffset {
			t.Errorf("the root's scroll came back at %d, want %d", got, wantOffset)
		}
		if got := m.recapResolved(m.recapCursorRows()); got != wantCursor {
			t.Errorf("the root's cursor came back on %q, want %q", got, wantCursor)
		}
		if got := strings.TrimSuffix(m.render(), "\n"); got != wantFrame {
			t.Errorf("the ascent did not restore the root's frame:\nwas:\n%s\nnow:\n%s", wantFrame, got)
		}
	})

	t.Run("the plan page wraps rather than cutting at 45 cells", func(t *testing.T) {
		m := planPageModel(t, planPageFixture())
		// A window resize goes through the model's own path, the way a terminal
		// re-cuts the frame.
		m.Update(tea.WindowSizeMsg{Width: 45, Height: 24})
		frame := m.render()
		assertFrameFits(t, frame, 45, 24)

		// Below the shared fold the page stacks its blocks in one column, and the
		// placement says so rather than a second copy of the rule.
		if got := placedColumnCount(m.recap.placement); got != 1 {
			t.Errorf("the plan page joined %d columns at 45 cells, want the one the fold leaves", got)
		}

		// The tails: fragments that only survive if the line wrapped rather than being
		// cut. Each is read from the block that carries it, with the wrap the composer
		// drew squeezed back out, so the assertion is about the text surviving and not
		// about where the pane's fold happens to fall.
		for _, want := range []struct{ block, text string }{
			{recapBlockExecution, "package/file.go"},
			{recapBlockMustHaves, "the page renders every published field"},
		} {
			block := placedBlock(t, m, want.block)
			content := strings.Join(strings.Fields(stripSGR(block.vp.GetContent())), " ")
			if !strings.Contains(content, want.text) {
				t.Errorf("the %q block cut %q at 45 cells:\n%s", want.block, want.text, block.vp.GetContent())
			}
			// The tail sits on a wrapped line and not on a line the block lets through
			// wide: a row wider than the block's own interior would pan rather than
			// wrap, and the ceiling is how that shows.
			if ceiling := blockPanCeiling(t, m, want.block); ceiling != 0 {
				t.Errorf("the %q block has a %d-cell pan ceiling at 45 cells, want its content wrapped inside it",
					want.block, ceiling)
			}
		}
		// The pan key addresses the focused block alone and moves nothing but it:
		// the composer wraps each row to its block's own interior, so the block's
		// content is no wider than the block and `l` lands exactly on the clamp —
		// while the cursor, which the page has none of, stays where it was.
		focus := m.recap.focus
		before := m.recap.selectedID
		ceiling := min(panStep, blockPanCeiling(t, m, focus))
		pressKey(m, keyMsg('l'))
		if got := blockPan(m, focus); got != ceiling {
			t.Errorf("one `l` panned the %q block to %d, want the cell its own content allows: %d", focus, got, ceiling)
		}
		if m.recap.selectedID != before {
			t.Errorf("the pan key moved the cursor from %q to %q, want the reader's key to move no selection",
				before, m.recap.selectedID)
		}
		assertFrameFits(t, m.render(), 45, 24)
	})
}

// blockPan is the cells a drawn block's viewport is panned by, or -1 when the
// standing page draws no block under id. It is the horizontal twin of
// blockOffset: the per-block reading of the pan half of a level's place.
func blockPan(m *model, id string) int {
	for i := range m.recap.placement.blocks {
		if m.recap.placement.blocks[i].spec.id == id {
			return m.recap.placement.blocks[i].vp.XOffset()
		}
	}
	return -1
}

// blockPanCeiling is the furthest the given block may pan, derived the way the
// component derives it: the widest line of the block's own content minus the
// interior it is shown in, floored at zero. The number is read from the block's
// published content — never assumed — so a leg that asserts against it is
// asserting the clamp rather than a constant.
func blockPanCeiling(t *testing.T, m *model, id string) int {
	t.Helper()
	for i := range m.recap.placement.blocks {
		block := m.recap.placement.blocks[i]
		if block.spec.id != id {
			continue
		}
		widest := 0
		for _, line := range strings.Split(block.vp.GetContent(), "\n") {
			widest = max(widest, ansi.StringWidth(line))
		}
		return max(0, widest-block.vp.Width())
	}
	t.Fatalf("no drawn block carries the id %q; the page draws %v", id, placedIDs(m.recap.placement))
	return 0
}

// TestRecapBlockPan is the pan rule's audit, the inverse of the D-04
// prohibition TestRecapNoPan used to hold: h/l and 0 act on the focused block
// now, so the recap's own overlay names them while the log's still does (the
// contrast survives, inverted), and the keys address the focused block alone.
//
// The composer wraps every row to its block's interior before the box draws it,
// so a block's content never exceeds the width it is shown in and the ceiling
// the legs assert against is zero at every tier the product ships. The legs
// therefore hold the clamp as an equality with the block's own content — the
// number a pan may not exceed — rather than a movement the shipped wrap cannot
// produce: a leg that moved a block past its content would fail here, and a
// press that reached another block's viewport would too.
func TestRecapBlockPan(t *testing.T) {
	km := defaultKeyMap()
	panKeys := map[string]bool{"h": true, "left": true, "l": true, "right": true, "0": true}

	// (a) The recap's groups name the pan keys — the movement keys are shared
	// with the log, so this audit is what keeps the recap's claim about them
	// honest (T-260916bej-02) — and the log's still do, so a routing change that
	// stripped one view's pan fails here rather than passing by omission.
	named := func(help [][]key.Binding) map[string]bool {
		out := map[string]bool{}
		for _, group := range help {
			for _, binding := range group {
				for _, k := range binding.Keys() {
					if panKeys[k] {
						out[k] = true
					}
				}
			}
		}
		return out
	}
	recapPans, logPans := named(km.fullHelp(viewRecap)), named(km.fullHelp(viewLog))
	for _, key := range []string{"h", "left", "l", "right", "0"} {
		if !recapPans[key] {
			t.Errorf("the recap's overlay does not name the pan key %q", key)
		}
		if !logPans[key] {
			t.Errorf("the log's overlay lost the pan key %q, so the recap's naming is not a contrast", key)
		}
	}

	m, _ := recapFixtureModel(t)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	focus := focusedBlock(t, m)
	if focus.spec.id != recapBlockPhases {
		t.Fatalf("the root opens focused on %q, want the primary block", focus.spec.id)
	}

	// (b) A pan key moves the focused block's XOffset and no other block's: the
	// page holds four blocks and the presses go to one.
	others := map[string]int{}
	for i := range m.recap.placement.blocks {
		id := m.recap.placement.blocks[i].spec.id
		if id != focus.spec.id {
			others[id] = blockPan(m, id)
		}
	}
	for _, key := range []rune{'l', 'l', 'h', 'l'} {
		pressKey(m, keyMsg(key))
	}
	ceiling := blockPanCeiling(t, m, focus.spec.id)
	if got := blockPan(m, focus.spec.id); got != min(panStep, ceiling) {
		t.Errorf("the focused block panned to %d after the presses, want %d (its content's ceiling)", got, min(panStep, ceiling))
	}
	for id, pan := range others {
		if got := blockPan(m, id); got != pan {
			t.Errorf("a pan key moved the %q block: %d -> %d", id, pan, got)
		}
	}
	// `0` is the log's own reset, read inside the block: the focused block goes
	// back to the left edge and nothing else moves.
	pressKey(m, keyMsg('0'))
	if got := blockPan(m, focus.spec.id); got != 0 {
		t.Errorf("0 left the focused block panned at %d, want 0", got)
	}
	for id, pan := range others {
		if got := blockPan(m, id); got != pan {
			t.Errorf("0 moved the %q block: %d -> %d", id, pan, got)
		}
	}

	// (c) The pan outlives a re-publish: a same-size window message goes through
	// the model's own sync, which re-places the page and re-applies every
	// block's stored place. The store must therefore have taken the pan, and the
	// publish must give it back.
	pressKey(m, keyMsg('l'))
	want := blockPan(m, focus.spec.id)
	if place := m.recap.cursors[m.recapSlot()].places[focus.spec.id]; place.pan != want {
		t.Errorf("the store kept the focused block's pan at %d, want the viewport's %d", place.pan, want)
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if got := blockPan(m, focus.spec.id); got != want {
		t.Errorf("the re-publish moved the focused block's pan from %d to %d", want, got)
	}
	for id, pan := range others {
		if got := blockPan(m, id); got != pan {
			t.Errorf("the re-publish moved the %q block: %d -> %d", id, pan, got)
		}
	}

	// (d) At 80x24 the pan is clamped to the block's own content: a burst of the
	// key cannot walk the block past what it holds, and every tier holds the
	// same clamp.
	for _, key := range []rune{'l', 'l', 'l', 'l', 'l', 'l'} {
		pressKey(m, keyMsg(key))
	}
	if got := blockPan(m, focus.spec.id); got != blockPanCeiling(t, m, focus.spec.id) {
		t.Errorf("the pan burst left the focused block at %d, past its content's ceiling %d",
			got, blockPanCeiling(t, m, focus.spec.id))
	}
	for _, size := range []struct{ w, h int }{{45, 24}, {30, 10}} {
		m.Update(tea.WindowSizeMsg{Width: size.w, Height: size.h})
		block := focusedBlock(t, m)
		pressKey(m, keyMsg('l'))
		if got, want := blockPan(m, block.spec.id), blockPanCeiling(t, m, block.spec.id); got != want {
			t.Errorf("%dx%d: the focused block panned to %d, past its content's ceiling %d", size.w, size.h, got, want)
		}
	}
}

// --- Wrapped-line cursor-follow, and the state that survives every move ------

// wrappedName is a phase name `repeats` words long: the raw material both wrap
// fixtures are cut from. Its width is what makes a phase row wrap, and the
// mirror's count column pads every row of the model to the widest name, so one
// long name wraps the whole Phases section rather than one row of it.
func wrappedName(repeats int) string { return strings.Repeat("wrapped ", repeats) }

// wrapFixture is the cursor-follow fixture: three phases whose rows all wrap
// because the second one's name is as wide as the widest, a blocker whose prose
// wraps too, and a second phase carrying eight plans across three wave groups so
// the phase page overflows a ten-line band as well. The current phase is the
// long-named one, so both levels open with the cursor behind wrapped rows.
func wrapFixture(name string) gsd.Model {
	one, two := 1, 2
	m := gsd.Model{
		Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true},
		State:   gsd.State{Status: "executing", Blockers: []string{wrappedName(6)}},
		Phases: []gsd.Phase{
			{ID: "1", Num: "01", Name: "Alpha", PlanCount: 2, SummaryCount: 1},
			{ID: "2", Num: "02", Name: name},
			{ID: "3", Num: "03", Name: "Charlie"},
		},
	}
	m.Project.Current = &m.Phases[1]
	m.Phases[1].Plans = []gsd.Plan{
		{ID: "02-01", Wave: &one, Status: "complete"},
		{ID: "02-02", Wave: &one, Status: "planned"},
		{ID: "02-03", Wave: &one, Status: "planned"},
		{ID: "02-04", Wave: &two, Status: "planned"},
		{ID: "02-05", Wave: &two, Status: "planned"},
		{ID: "02-06", Wave: &two, Status: "planned"},
		{ID: "02-07", Status: "planned"},
		{ID: "02-08", Status: "planned"},
	}
	m.Phases[1].PlanCount = len(m.Phases[1].Plans)
	m.RecomputeTotals()
	return m
}

// wrapModel drives a wrap fixture onto the recap at one pane size, through the
// resize message a terminal sends. The band the assertions are written against
// is therefore the model's own arithmetic — the pane less the breadcrumb and the
// footer — rather than a number the test computed beside it.
func wrapModel(t *testing.T, fixture gsd.Model, width, height int) *model {
	t.Helper()
	m := switchTestModel(t, height)
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	m.recapParse = func() (gsd.Model, error) { return fixture, nil }
	enterRecapView(t, m)
	return m
}

// levelRows is the rows the current level's cursor walks: the focused block's
// own. At a pre-page state the page draws no block and the answer is the state's
// rows, which is what a leg driving a state page reads.
func levelRows(m *model) []recapRow {
	if block, ok := m.recapFocusedBlock(); ok {
		return block.spec.rows
	}
	return m.recapBody()
}

// levelBand is the current level's band height in the layout's sense: the band
// the page divided among its blocks. At a pre-page state no block is drawn and
// the answer is the body band the state's head is padded to.
func levelBand(m *model) int {
	if _, ok := m.recapFocusedBlock(); ok {
		return m.recap.placement.height
	}
	return m.recapBodyRows()
}

// selectedSpan is the selected row's place in the block viewport's own unit: the
// lines it covers, the band the viewport is showing and the offset in between.
// It is measured with the very table the follow uses — the composer's own
// row-to-line table, read as the follow reads it: the row's first line is its
// start entry and its last the entry before the next — so the assertion reports
// on what the follow measured rather than on a second arithmetic written beside
// it.
//
// It fails the test when the level has no selectable row: a vacuous span would
// make every assertion below pass for the wrong reason.
func selectedSpan(t *testing.T, m *model) (top, bottom, offset, band int) {
	t.Helper()
	rows := levelRows(m)
	index := recapRowIndex(rows, m.recap.selectedID)
	if index < 0 {
		t.Fatalf("the cursor sits on no row of the level (selected %q):\n%q", m.recap.selectedID, rowTexts(rows))
	}
	block, ok := m.recapFocusedBlock()
	if !ok {
		t.Fatalf("the level draws no block for the cursor to be in (selected %q):\n%q", m.recap.selectedID, rowTexts(rows))
	}
	top = block.starts[index]
	return top, block.starts[index+1] - 1, block.vp.YOffset(), block.vp.Height()
}

// assertSelectedVisible is D-04's contract at the cursor levels: the selected
// row's first and last wrapped line both fall inside the visible band. It is the
// assertion a follow that counted rows would fail — a row that occupies three
// wrapped lines is three lines of the band, not one.
func assertSelectedVisible(t *testing.T, m *model, label string) {
	t.Helper()
	top, bottom, offset, band := selectedSpan(t, m)
	if top < offset {
		t.Errorf("%s: the selected row starts at wrapped line %d, above the band's first line %d", label, top, offset)
	}
	if bottom >= offset+band {
		t.Errorf("%s: the selected row ends at wrapped line %d, below the band's last line %d (band %d..%d)",
			label, bottom, offset+band-1, offset, offset+band-1)
	}
}

// assertRowFollowed is assertSelectedVisible for a walk that can meet a row
// taller than the window it is scrolled through: a row the window can hold is
// asserted inside it as before, and one taller than the window — the wide
// undeclared header in a one-line window at the narrow tier — is asserted
// tail-aligned, which is the end a follower can promise and the one it chooses
// on a downward walk.
func assertRowFollowed(t *testing.T, m *model, label string) {
	t.Helper()
	top, bottom, offset, band := selectedSpan(t, m)
	if bottom-top+1 <= band {
		assertSelectedVisible(t, m, label)
		return
	}
	if bottom != offset+band-1 {
		t.Errorf("%s: the row ends at wrapped line %d, want the window's last line %d (row %d..%d, window %d..%d): the tail is the aligned end",
			label, bottom, offset+band-1, top, bottom, offset, offset+band-1)
	}
}

// keyStep is one movement press with the name it is reported under.
type keyStep struct {
	name string
	msg  tea.KeyPressMsg
}

// movementSteps is the sequence the wrap assertions run over: every movement
// binding once — both step keys, both page keys and both half-page keys — then a
// walk past the end of the level's cursor path and back, so each press is
// asserted rather than only the endpoints of a walk. The walking legs go through
// `j` and `k`, which move one row at a time; the page keys' two aliases (`f`/`b`
// and `d`/`u`) reach the same bindings as their letters, so the six presses
// cover the whole vocabulary.
func movementSteps() []keyStep {
	steps := []keyStep{
		{"j", keyMsg('j')},
		{"k", keyMsg('k')},
		{"space", keyMsg(' ')},
		{"b", keyMsg('b')},
		{"ctrl+d", tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}},
		{"ctrl+u", tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}},
	}
	for i := range 12 {
		steps = append(steps, keyStep{fmt.Sprintf("j walk %d", i+1), keyMsg('j')})
	}
	for i := range 14 {
		steps = append(steps, keyStep{fmt.Sprintf("k walk %d", i+1), keyMsg('k')})
	}
	return steps
}

// TestRecapWrapFollow is D-04's proof at the cursor levels: the selection stays
// inside the viewport's band at every tier width, after every movement key, and
// the offset that keeps it there is measured in the viewport's own unit —
// wrapped lines — rather than in the rows the follow was handed.
func TestRecapWrapFollow(t *testing.T) {
	// The band the assertions are written against, at the pane height the table
	// uses: the recap's frame is the breadcrumb band, the body and the footer, so
	// a 12-row pane leaves ten body rows.
	const height = 12

	t.Run("the selected row stays inside the band at every tier width", func(t *testing.T) {
		for _, width := range []int{80, 45, 30} {
			for _, level := range []string{"root", "phase"} {
				// The phase page spends its head and card band above the blocks,
				// and the long-named fixture's identity row wraps to more lines
				// than that leaves at the narrow tiers — a page whose band holds
				// no block has no cursor path at all. So the phase level takes a
				// short-named fixture: the rows under test there are the blocks'
				// own, and the wrapped rows' claims are the root's, which still
				// runs over the long name.
				fixture := wrapFixture(wrappedName(20))
				if level == "phase" {
					fixture = wrapFixture("Two")
				}
				m := wrapModel(t, fixture, width, height)
				if got := levelBand(m); got != 10 {
					t.Fatalf("%dx%d: the %s level's band is %d rows, want 10", width, height, level, got)
				}
				if level == "phase" {
					enterFixturePhase(t, m, "2")
					// The page must draw a block: a band with no block in it has
					// no cursor path, and every assertion below would be vacuous.
					focusedBlock(t, m)
				}
				// The visibility contract holds while the cursor can consume the
				// press. Past the end of its path the reader is asking to see
				// what lies beyond the cursor, and the band scrolls instead
				// (B-1, WINDOWS #36) — so a press that moved the selection is
				// asserted visible as before, and a press that did not must
				// instead have found the cursor at that very end of the path and
				// moved the band with the key, never against it.
				for _, step := range movementSteps() {
					label := fmt.Sprintf("%d cells, %s level, %s", width, level, step.name)
					before := m.recapResolved(levelRows(m))
					offset := levelOffset(m)
					pressKey(m, step.msg)
					after := m.recapResolved(levelRows(m))
					if after != before {
						assertSelectedVisible(t, m, label)
						continue
					}
					ids := m.recapSelectableIDs(levelRows(m))
					if len(ids) == 0 {
						t.Fatalf("%s: the press moved no cursor because the level has no path at all", label)
					}
					delta := m.recapMoveDelta(step.msg)
					want := ids[len(ids)-1]
					if delta < 0 {
						want = ids[0]
					}
					if after != want {
						t.Errorf("%s: the press moved no cursor and left it on %q, want the end of the path (%q)", label, after, want)
					}
					scrolled := levelOffset(m)
					if delta > 0 && scrolled < offset {
						t.Errorf("%s: the down key moved the offset backwards, %d -> %d", label, offset, scrolled)
					}
					if delta < 0 && scrolled > offset {
						t.Errorf("%s: the up key moved the offset forwards, %d -> %d", label, offset, scrolled)
					}
				}
				// The walk really moved: a level whose cursor never left its first
				// row would satisfy every assertion above vacuously.
				if got := m.recapResolved(levelRows(m)); got == "" {
					t.Errorf("%d cells, %s level: the walk left no selection at all", width, level)
				}
			}
		}
	})

	t.Run("the cursor visits every selectable row of both levels", func(t *testing.T) {
		// The table above asserts visibility after presses; this leg asserts the
		// presses reached everything, which is what makes them a sweep of the
		// level rather than a repetition on one row.
		for _, width := range []int{80, 45, 30} {
			m := wrapModel(t, wrapFixture(wrappedName(20)), width, height)
			rootIDs := m.recapSelectableIDs(levelRows(m))
			if len(rootIDs) != 3 {
				t.Fatalf("%d cells: the root carries %d selectable rows, want the fixture's three phases", width, len(rootIDs))
			}
			seen := map[string]bool{}
			for _, id := range rootIDs {
				stepTo(t, m, id)
				assertSelectedVisible(t, m, fmt.Sprintf("%d cells, root, %s", width, id))
				seen[m.recapResolved(levelRows(m))] = true
			}
			if len(seen) != len(rootIDs) {
				t.Errorf("%d cells: the root walk reached %d of %d phases: %v", width, len(seen), len(rootIDs), seen)
			}

			// The phase page is walked over the short-named fixture for the same
			// reason as above: its page has to draw its blocks for the rows under
			// test to exist at all.
			phaseModel := wrapModel(t, wrapFixture("Two"), width, height)
			enterFixturePhase(t, phaseModel, "2")
			// The page's blocks are walked whole: every block's own rows are on
			// the level's path, the wave headers and the plans under them alike,
			// and the walk crosses from one to the next with the Tab cycle.
			for _, id := range selectableIDs(phaseModel.recapLevelPage().blocks) {
				stepTo(t, phaseModel, id)
				assertRowFollowed(t, phaseModel, fmt.Sprintf("%d cells, phase, %s", width, id))
			}
		}
	})

	t.Run("a row taller than the band is followed in wrapped lines", func(t *testing.T) {
		// The long name makes every phase row taller than a four-row band, so the
		// offset has to advance *within* one row: the row's head is scrolled off
		// above and its tail is the band's last line. A follow that counted rows
		// would leave the offset at the row's index and the tail off screen.
		//
		// The 80-cell pane is deliberately not in this loop. Above the shared
		// threshold the root folds its sections into two columns and the composer
		// wraps each side to its own width before the lines are paired
		// (columns.go), so no row emitted into the band is more than one wrapped
		// line: the taller-than-the-band case is a stacked-tier case, and the
		// fold's own property — one joined line per logical row — is asserted
		// where it lives, in columns_test.go.
		for _, width := range []int{45, 30} {
			m := wrapModel(t, wrapFixture(wrappedName(120)), width, 6)
			if band := levelBand(m); band != 4 {
				t.Fatalf("%dx6: the recap's band is %d rows, want 4", width, band)
			}
			// The band the row has to fit inside is the drawn block's own: the
			// border's two rules are not rows the follow can scroll a row through.
			band := focusedBlock(t, m).vp.Height()
			if band != 2 {
				t.Fatalf("%dx6: the focused block's interior is %d rows, want 2", width, band)
			}

			top, bottom, offset, _ := selectedSpan(t, m)
			if lines := bottom - top + 1; lines <= band {
				t.Fatalf("%dx6: the selected row is %d wrapped lines, so the taller-than-the-band case is not exercised", width, lines)
			}
			if bottom != offset+band-1 {
				t.Errorf("%dx6: the tall row ends at wrapped line %d, want the band's last line %d: the tail is the aligned end",
					width, bottom, offset+band-1)
			}
			if top >= offset {
				t.Errorf("%dx6: the tall row starts at wrapped line %d, at or below the band's first line %d: the offset never advanced within the row",
					width, top, offset)
			}

			// Up onto the tall row from below: the head is what the band aligns to
			// when the movement comes from below, and its own offset is a
			// wrapped-line sum the row index could not produce. The walk is stated
			// rather than assumed — the fixture's last phase stands below the tall
			// one, and stepping onto it first is what makes the press a move from
			// below.
			stepTo(t, m, "3")
			pressKey(m, keyMsg('k'))
			top, bottom, offset, band = selectedSpan(t, m)
			if top != offset {
				t.Errorf("%dx6: moving up onto a tall row left the offset at %d, want the row's first wrapped line %d", width, offset, top)
			}
			if bottom < offset+band {
				t.Errorf("%dx6: moving up lands on a row %d lines tall inside a %d-row band, so the case is not taller than the band",
					width, bottom-top+1, band)
			}

			// Down onto the same row from above: the tail comes back into the band.
			stepTo(t, m, "1")
			pressKey(m, keyMsg('j'))
			top, bottom, offset, band = selectedSpan(t, m)
			if bottom != offset+band-1 || top >= offset {
				t.Errorf("%dx6: moving down onto the tall row left the offset at %d with the row spanning %d..%d and a %d-row band",
					width, offset, top, bottom, band)
			}
		}
	})

	t.Run("the wrapped undeclared header is followed in wrapped lines", func(t *testing.T) {
		// The exact arithmetic, at the narrowest tier: the page's second block —
		// the one the plans that declared no wave landed in — opens on a header
		// wider than the block's interior, so the header occupies two wrapped
		// lines of a one-line window and the follow has to choose the line to
		// show. It aligns the row's tail, and the offset that does it is the
		// header's second line: a follow that counted rows would have computed
		// the header's row index — the block's own first row, zero — and left
		// the offset there, with the row's tail off screen.
		m := wrapModel(t, wrapFixture("Two"), 30, height)
		enterFixturePhase(t, m, "2")
		focusBlock(t, m, recapBlockWavesRight)

		rows := levelRows(m)
		if index := recapRowIndex(rows, m.recap.selectedID); index != 0 {
			t.Fatalf("the right block's cursor is on row %d, want its first row, the undeclared header", index)
		}
		block := focusedBlock(t, m)
		top, bottom := block.starts[0], block.starts[1]-1
		if lines := bottom - top + 1; lines <= block.vp.Height() {
			t.Fatalf("the header is %d wrapped lines in a %d-line window, so the wrapped arithmetic is unobservable",
				lines, block.vp.Height())
		}
		want := bottom - block.vp.Height() + 1
		if got := block.vp.YOffset(); got != want {
			t.Errorf("the block opened at offset %d, want %d: the header's tail is the line a row taller than the window aligns",
				got, want)
		}
		// The discriminator, stated: the row's own index is zero, so an offset of
		// zero is exactly what a follow counting rows would have produced.
		if want == 0 {
			t.Fatalf("the wrapped arithmetic yields offset 0, which a row count could also produce: the case is not discriminating")
		}
		if bottom != block.vp.YOffset()+block.vp.Height()-1 {
			t.Errorf("the header's tail ends at wrapped line %d, want the window's last line %d: the tail is the aligned end",
				bottom, block.vp.YOffset()+block.vp.Height()-1)
		}
	})
}

// selectableIDs is every block's selectable rows in page order: the ids the
// level's cursor can reach — block by block, the order the Tab cycle hands the
// keyboard to them in — which is what makes a walk over it a sweep of the whole
// page rather than of the block the keyboard happens to open in.
func selectableIDs(blocks []recapBlockSpec) []string {
	ids := make([]string, 0, len(blocks)*4)
	for _, block := range blocks {
		for _, row := range block.rows {
			if row.id != "" {
				ids = append(ids, row.id)
			}
		}
	}
	return ids
}

// followFixture is the per-level-state fixture: three phases and no current one,
// so the root's default cursor is the first phase and a walk onto the second is
// a state a recompute could not produce; the second phase carries eight plans
// across three wave groups, so its page overflows a six-row band; and every name
// is short, so the two cursor levels' rows are one line each and the offsets
// under test are the levels' own rather than the wrap arithmetic's.
//
// The walk's plan `09-06` carries a short must-haves list of its own — two
// one-line truths — because the plan page's blocks are the walk's last stop: the
// block must overflow the tier's window at every width for the level's offset to
// be a real place, and a page of absences would draw exactly the window's rows.
func followFixture() gsd.Model {
	one, two := 1, 2
	m := gsd.Model{
		Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true},
		State:   gsd.State{Status: "executing"},
		Phases: []gsd.Phase{
			{ID: "1", Num: "01", Name: "Alpha", PlanCount: 2, SummaryCount: 2, Complete: true},
			{ID: "2", Num: "02", Name: "Bravo"},
			{ID: "3", Num: "03", Name: "Charlie"},
			{ID: "4", Num: "04", Name: "Delta"},
			{ID: "5", Num: "05", Name: "Echo"},
			{ID: "6", Num: "06", Name: "Foxtrot"},
			{ID: "7", Num: "07", Name: "Golf"},
			{ID: "8", Num: "08", Name: "Hotel"},
			{ID: "9", Num: "09", Name: "India", PlanCount: 8},
		},
	}
	m.Phases[8].Plans = []gsd.Plan{
		{ID: "09-01", Wave: &one, Status: "complete"},
		{ID: "09-02", Wave: &one, Status: "planned"},
		{ID: "09-03", Wave: &one, Status: "planned"},
		{ID: "09-04", Wave: &two, Status: "planned"},
		{ID: "09-05", Wave: &two, Status: "planned"},
		{
			ID: "09-06", Wave: &two, Status: "planned",
			MustHaves: gsd.MustHaves{Truths: []string{"the page scrolls", "the walk stays put"}},
		},
		{ID: "09-07", Status: "planned"},
		{ID: "09-08", Status: "planned"},
	}
	m.RecomputeTotals()
	return m
}

// levelState is one level's state as the frame holds it: where the level is, the
// cursor identity resolved on its own rows and the viewport's offset.
type levelState struct {
	level  recapLevel
	phase  string
	plan   string
	cursor string
	offset int
	slot   string
}

// levelOffset is the offset the level's body is scrolled to right now: the
// focused block's own place. It fails the test at a pre-page state, where the
// page draws no block and there is no offset for the snapshot to hold.
func levelOffset(m *model) int {
	if block, ok := m.recapFocusedBlock(); ok {
		return block.vp.YOffset()
	}
	return 0
}

// storedOffset is the offset a slot holds: the focused block's place, which is
// where every level's scroll now lives.
func storedOffset(entry recapOffset) int {
	return entry.places[entry.focus].offset
}

// snapshotLevel reads the current level's state the way a restore would: the
// cursor as the level resolves it against the rows it walks, and the offset as
// the drawing path it is on holds it.
func snapshotLevel(m *model) levelState {
	return levelState{
		level:  m.recap.level,
		phase:  m.recap.phaseID,
		plan:   m.recap.planID,
		cursor: m.recapResolved(m.recapCursorRows()),
		offset: levelOffset(m),
		slot:   m.recapSlot(),
	}
}

// assertLevel asserts the recap stands on exactly the state a snapshot recorded.
func assertLevel(t *testing.T, m *model, want levelState, label string) {
	t.Helper()
	got := snapshotLevel(m)
	if got != want {
		t.Errorf("%s: the level came back as %+v, want %+v", label, got, want)
	}
}

// TestRecapCursorFollow is D-06's proof: the three levels' offsets and cursors
// are stored under their own slots, so ascending restores the level above rather
// than recomputing it, re-entering a page finds the reader's place, and the Tab
// cycle touches nothing.
func TestRecapCursorFollow(t *testing.T) {
	// The walk both legs are made over: the root moved onto its last phase, that
	// phase's page walked into its second wave, and that plan's page scrolled
	// into its own body. Every level is left at a state its own default is not.
	walk := func(t *testing.T, width int) (m *model, root, phase, plan levelState) {
		t.Helper()
		// Ten rows is the tier the walk needs now: the phase page spends its head
		// and card band above the blocks, and a pane shorter than this cannot draw
		// one at all. The fixture is sized to overflow at it — nine phases against
		// the root band's six interior rows, and eight plans against the phase
		// block's — so both levels are left scrolled rather than at their defaults.
		m = wrapModel(t, followFixture(), width, 10)
		// Every level's band is the placement's now: a page is placed at the pane's
		// body band whatever level it is, so one reading covers the walk below.
		if got := m.recap.placement.height; got != 8 {
			t.Fatalf("%dx10: the root's band is %d rows, want 8", width, got)
		}
		// The default cursor is the fixture's first phase; the walk moves off it so
		// a recompute and a restore cannot coincide, and at this tier the move is
		// itself what gives the root a scroll: the band's eight rows leave the
		// Phases block six interior rows against the fixture's nine phase rows, so
		// the follow carries the block's band off its top. Both halves of the place
		// are the focused block's now (D-06's per-block place).
		if got := m.recapResolved(m.recapCursorRows()); got != "1" {
			t.Fatalf("%dx10: the root opens on %q, want the fixture's first phase", width, got)
		}
		stepTo(t, m, "9")
		root = snapshotLevel(m)
		if root.offset == 0 {
			t.Fatalf("%dx10: the root sits at offset 0, so its restore assertion would be vacuous", width)
		}

		enterFixturePhase(t, m, "9")
		stepTo(t, m, "09-06")
		phase = snapshotLevel(m)
		if phase.offset == 0 {
			t.Fatalf("%dx10: the phase page sits at offset 0, so its restore assertion would be vacuous", width)
		}
		if root.offset == phase.offset {
			t.Fatalf("%dx10: both levels sit at offset %d, so a shared offset could not be told from separate ones", width, root.offset)
		}

		pressKey(m, enterMsg())
		// The page opens on its Execution block, whose two facts the two-across grid
		// keeps short enough to fit this tier's band at every width — so the walk
		// moves the focus, through the Tab cycle, onto the must-haves block, whose
		// rows (the fixture's own list, not a page of absences) overflow the window
		// at all three widths. The level is left scrolled either way; the block it
		// is scrolled in is the one the tier cannot show whole.
		focusBlock(t, m, recapBlockMustHaves)
		for range 2 {
			pressKey(m, keyMsg(' '))
		}
		plan = snapshotLevel(m)
		if plan.offset == 0 {
			t.Fatalf("%dx10: the plan page sits at offset 0, so its restore assertion would be vacuous", width)
		}
		if plan.cursor != "" || plan.level != recapLevelPlan {
			t.Fatalf("%dx10: the plan page came back as %+v, want the reader's level with no cursor", width, plan)
		}
		return m, root, phase, plan
	}

	t.Run("ascending restores each level rather than recomputing it", func(t *testing.T) {
		for _, width := range []int{80, 45, 30} {
			m, root, phase, plan := walk(t, width)

			pressKey(m, escMsg())
			assertLevel(t, m, phase, fmt.Sprintf("%dx5: after the first Esc", width))
			pressKey(m, escMsg())
			assertLevel(t, m, root, fmt.Sprintf("%dx5: after the second Esc", width))

			// The three levels' states live under three slots: the root's, the
			// phase's and the plan page's.
			for slot, want := range map[string]levelState{"root": root, "phase:9": phase, "plan:09-06": plan} {
				got, ok := m.recap.cursors[slot]
				if !ok {
					t.Fatalf("%dx5: the recap stored no %q slot: %+v", width, slot, m.recap.cursors)
				}
				if got.cursor != want.cursor || storedOffset(got) != want.offset {
					t.Errorf("%dx5: the %q slot holds cursor %q at offset %d, want cursor %q at offset %d",
						width, slot, got.cursor, storedOffset(got), want.cursor, want.offset)
				}
			}

			// Descending again finds the plan page where the reader left it: the
			// level with no cursor is the one a recompute could only reset.
			pressKey(m, enterMsg())
			assertLevel(t, m, phase, fmt.Sprintf("%dx5: descending into the phase again", width))
			pressKey(m, enterMsg())
			got := snapshotLevel(m)
			if got.level != recapLevelPlan || got.offset != plan.offset {
				t.Errorf("%dx5: the plan page came back as %+v, want offset %d", width, got, plan.offset)
			}
		}
	})

	t.Run("the view cycle leaves the walked level untouched", func(t *testing.T) {
		for _, width := range []int{80, 45, 30} {
			m, root, phase, _ := walk(t, width)
			// The way out of the recap is the root's Esc — below the root the key
			// ascends, and Tab cycles the blocks rather than the views — so the walk
			// climbs back up first and the level the switch must preserve is the
			// root's, the one place the reader can leave from.
			pressKey(m, escMsg())
			assertLevel(t, m, phase, fmt.Sprintf("%dx5: after the first Esc", width))
			pressKey(m, escMsg())
			assertLevel(t, m, root, fmt.Sprintf("%dx5: after the second Esc", width))

			pressKey(m, escMsg())
			if m.view != viewLog {
				t.Fatalf("%dx5: the root's Esc left the model on view %v, want the log", width, m.view)
			}
			pressKey(m, tabMsg())
			if m.view != viewRecap {
				t.Fatalf("%dx5: the log's Tab left the model on view %v, want the recap", width, m.view)
			}
			assertLevel(t, m, root, fmt.Sprintf("%dx5: after the view cycle", width))
			if root.offset == 0 || root.cursor == "" {
				t.Fatalf("%dx5: the walk left the root at its default, so the cycle assertion is vacuous: %+v", width, root)
			}
		}
	})
}

// TestRecapLifetime is D-14's proof at the model level: the planning source is
// created when the recap becomes visible and closed when it stops being so; a
// message a retired source had already posted — a parse, a busy announcement or
// a registration verdict — lands nowhere; the log view constructs no source and
// performs no planning parse; re-entry reads the tree afresh; and a
// registration failure is loud in the banner band, kept by a retry that fails
// again, cleared only by one that registers.
//
// The first two legs drive the constructor seam with the in-process stub, so
// lifetime is asserted without a kernel watcher; the third drives the
// production source over a real fixture tree, so "a fresh parse" is the real
// gsd.Parse running, never a message the test fed itself.
func TestRecapLifetime(t *testing.T) {
	t.Run("the source lives exactly as long as the view and a retired epoch lands nowhere", func(t *testing.T) {
		m := switchTestModel(t, 24)
		stub := &stubPlanningSource{}
		built := 0
		m.newPlanningSource = func(root string, parse func() (gsd.Model, error), gen int, emit func(tea.Msg)) (planningSource, error) {
			built++
			stub.parse, stub.gen, stub.emit = parse, gen, emit
			return stub, nil
		}

		// The log view pays nothing: a frame is composed, a key is handled, and
		// still no source has been constructed.
		strings.TrimSuffix(m.render(), "\n")
		pressKey(m, keyMsg('j'))
		if built != 0 {
			t.Fatalf("the log view built %d planning sources, want none", built)
		}

		enterRecapView(t, m)
		if built != 1 {
			t.Fatalf("the first entry built %d planning sources, want 1", built)
		}
		if runs, _, closes := stub.counts(); runs != 1 || closes != 0 {
			t.Fatalf("after entry: run %d times, closed %d, want 1 and 0", runs, closes)
		}
		if m.planningRunning() == nil {
			t.Fatal("the recap is on screen but no source is registered")
		}
		retired := stub.gen

		// `r` on a running source is the immediate re-parse and nothing more: it
		// is the same key the log view uses, and here it reaches the source that
		// already exists rather than building a second one — the debounce is what
		// is bypassed, never the serialization or the source's identity.
		//
		// The command the key returns is D-10's measured refresh riding the same
		// press, and nothing else: the source is forced in place, so the
		// assertion below is that no second one was constructed, not that no
		// command came back.
		pressKey(m, keyMsg('r'))
		if runs, forces, closes := stub.counts(); forces != 1 {
			t.Fatalf("the retry forced %d parses, want 1 (run %d, closed %d)", forces, runs, closes)
		}
		if built != 1 {
			t.Fatalf("the retry built %d planning sources in all, want the running one reused", built)
		}

		// The recap's own Tab walks the block focus now; the key that leaves the
		// view is the root's Esc, through the same teardown.
		pressKey(m, escMsg())
		if m.view != viewLog {
			t.Fatalf("Esc left the model on view %v, want the log", m.view)
		}
		if _, _, closes := stub.counts(); closes != 1 {
			t.Fatalf("leaving the recap closed the source %d times, want 1", closes)
		}
		if m.planningRunning() != nil {
			t.Fatal("the source outlived the view that owned it")
		}

		// Everything a closed source had already posted is dropped on its epoch
		// — the parse result, the busy announcement and the registration verdict
		// alike — so none of them can move the frame the log now shows.
		before := m.render()
		m.Update(planningBusyMsg{gen: retired})
		m.Update(planningMsg{gen: retired, model: tornFixture()})
		m.Update(planningWatchErrMsg{gen: retired})
		m.Update(planningWatchErrMsg{gen: retired, err: errors.New("stale registration")})
		if after := m.render(); after != before {
			t.Fatalf("a retired source's messages moved the log frame:\n%s", after)
		}
		if m.recapStale || m.recapUpdating || m.planningDegraded {
			t.Fatalf("a retired source moved the model: stale %v updating %v degraded %v",
				m.recapStale, m.recapUpdating, m.planningDegraded)
		}
		if m.recap.model.Phases[0].Name == tornFixture().Phases[0].Name {
			t.Fatal("the retired parse displaced the model on screen")
		}

		// Re-entry constructs a fresh source under a fresh epoch.
		enterRecapView(t, m)
		if built != 2 {
			t.Fatalf("re-entry built %d planning sources in all, want 2", built)
		}
		if runs, _, closes := stub.counts(); runs != 2 || closes != 1 {
			t.Fatalf("after re-entry: run %d times, closed %d, want 2 and 1", runs, closes)
		}
		if stub.gen == retired {
			t.Fatal("re-entry reused the retired epoch")
		}
	})

	t.Run("the production source parses on entry and afresh on re-entry, never for the log", func(t *testing.T) {
		root := recapFixtureRoot(t)
		m := switchTestModel(t, 24)
		t.Cleanup(m.Close)
		m.newPlanningSource = newPlanningSource

		msgs := make(chan tea.Msg, 16)
		var mu sync.Mutex
		parses := 0
		m.send = func(msg tea.Msg) { msgs <- msg }
		m.projectRoot = root
		m.recapParse = func() (gsd.Model, error) {
			mu.Lock()
			parses++
			mu.Unlock()
			return gsd.Parse(root)
		}
		count := func() int {
			mu.Lock()
			defer mu.Unlock()
			return parses
		}

		if got := count(); got != 0 {
			t.Fatalf("the log view performed %d planning parses, want none", got)
		}

		enter := func(leg string) {
			t.Helper()
			cmd := pressKey(m, tabMsg())
			if cmd == nil {
				t.Fatalf("[%s] entering the recap returned no source command", leg)
			}
			runCmdTree(t, m, cmd)
			// The opening parse is the first thing the entry promises: wait for
			// it on the source's own emit seam and land it as the loop would.
			_, pm := awaitParse(t, msgs, 5*time.Second)
			if pm.gen != m.planningGen {
				t.Fatalf("[%s] the opening parse carries gen %d, want the live %d", leg, pm.gen, m.planningGen)
			}
			if pm.err != nil {
				t.Fatalf("[%s] the opening parse failed: %v", leg, pm.err)
			}
			m.Update(pm)
			if !m.recap.valid {
				t.Fatalf("[%s] the opening parse did not populate the recap", leg)
			}
		}

		enter("first entry")
		if got := count(); got != 1 {
			t.Fatalf("the first entry performed %d parses, want 1", got)
		}

		// Leaving closes the source: the log view reads nothing, and the tree it
		// is no longer watching says nothing.
		pressKey(m, escMsg())
		if m.view != viewLog {
			t.Fatalf("Esc left the model on view %v, want the log", m.view)
		}
		if m.planningRunning() != nil {
			t.Fatal("the planning source outlived the view that owned it")
		}
		assertSilent(t, msgs, 150*time.Millisecond)
		if got := count(); got != 1 {
			t.Fatalf("the log view performed %d planning parses after leaving, want 1 in all", got)
		}

		enter("re-entry")
		if got := count(); got != 2 {
			t.Fatalf("re-entry performed %d parses in all, want 2: the model is re-read, never cached", got)
		}
	})

	t.Run("a registration failure is loud, kept by a failed retry and cleared by a real one", func(t *testing.T) {
		m := switchTestModel(t, 24)
		hostile := errors.New("permission denied: /Users/secret/.planning")
		failing := func(root string, parse func() (gsd.Model, error), gen int, emit func(tea.Msg)) (planningSource, error) {
			return nil, &planningWatchError{Op: "register", Path: filepath.Join(root, ".planning"), Err: hostile}
		}
		m.newPlanningSource = failing

		cmd := pressKey(m, tabMsg())
		if cmd == nil {
			t.Fatal("entering the recap returned no source command")
		}
		// The entry's batch carries the parse and the measurement: expanding it
		// is what delivers the failed registration's planningWatchErrMsg.
		runCmdTree(t, m, cmd)
		if !m.planningDegraded || m.planningErr == nil {
			t.Fatalf("the failed registration left degraded=%v err=%v, want the banner up with the error kept",
				m.planningDegraded, m.planningErr)
		}

		frame := renderRecapFrame(t, m, 80, 24)
		if first := strings.Split(frame, "\n")[0]; !strings.Contains(first, planningDegradedLabel[0]) {
			t.Fatalf("the recap's banner row is %q, want %q", first, planningDegradedLabel[0])
		}
		if strings.Contains(frame, "permission denied") || strings.Contains(frame, "secret") {
			t.Fatalf("the registration error's text reached the frame:\n%s", frame)
		}

		// A retry that fails again keeps the banner up: the verdict is the
		// registration's, never the key's.
		cmd = pressKey(m, keyMsg('r'))
		if cmd == nil {
			t.Fatal("the retry returned no source command")
		}
		runCmdTree(t, m, cmd)
		if !m.planningDegraded {
			t.Fatal("a failed retry cleared the banner")
		}
		frame = renderRecapFrame(t, m, 80, 24)
		if !strings.Contains(frame, planningDegradedLabel[0]) {
			t.Fatalf("the banner left the frame after a failed retry:\n%s", frame)
		}

		// The verdict survives the leave — it is a fact about the last
		// registration — while the log frame, which owns no planning source,
		// draws no planning banner at all. Esc is the leaving key now: Tab
		// walks the recap's blocks instead.
		pressKey(m, escMsg())
		if !m.planningDegraded {
			t.Fatal("the leave cleared the registration verdict")
		}
		logFrame := strings.TrimSuffix(m.render(), "\n")
		assertFrameFits(t, logFrame, 80, 24)
		if strings.Contains(logFrame, "not watched") {
			t.Fatalf("the planning banner followed the user onto the log:\n%s", logFrame)
		}

		// Re-entry attempts registration again — still failing, still loud — and
		// then a retry that actually registers is what clears the banner. The
		// key press itself clears nothing.
		cmd = pressKey(m, tabMsg())
		if cmd == nil {
			t.Fatal("re-entry returned no source command")
		}
		runCmdTree(t, m, cmd)
		if !m.planningDegraded {
			t.Fatal("the second failed registration did not raise the banner")
		}

		stub := &stubPlanningSource{}
		m.newPlanningSource = func(root string, parse func() (gsd.Model, error), gen int, emit func(tea.Msg)) (planningSource, error) {
			stub.parse, stub.gen, stub.emit = parse, gen, emit
			return stub, nil
		}
		cmd = pressKey(m, keyMsg('r'))
		if !m.planningDegraded {
			t.Fatal("the retry key alone cleared the banner")
		}
		if cmd == nil {
			t.Fatal("the retry returned no source command")
		}
		runCmdTree(t, m, cmd)
		if m.planningDegraded {
			t.Fatal("a registration that succeeded did not clear the banner")
		}
		if m.planningErr != nil {
			t.Fatalf("the retired failure is still kept for stderr: %v", m.planningErr)
		}
		frame = renderRecapFrame(t, m, 80, 24)
		if strings.Contains(frame, "not watched") {
			t.Fatalf("the cleared banner is still on the frame:\n%s", frame)
		}
	})
}

// reanchorFixture builds a minimal project from the given phases: the first
// phase is the current one (the root cursor's default), and the totals are the
// ones the rendered progress line reads. It is assembled by hand so a change to
// the repository's own `.planning/` can never move an expectation.
func reanchorFixture(phases ...gsd.Phase) gsd.Model {
	mdl := gsd.Model{
		Project: gsd.Project{Root: "/tmp/efx-next", HasPlanning: true},
		State:   gsd.State{Status: "executing"},
		Phases:  phases,
	}
	if len(mdl.Phases) > 0 {
		mdl.Project.Current = &mdl.Phases[0]
	}
	mdl.RecomputeTotals()
	return mdl
}

// reanchorPlanFixture is the single-phase project whose page overflows the
// band: one phase carrying one plan per id, in the order given.
func reanchorPlanFixture(ids ...string) gsd.Model {
	plans := make([]gsd.Plan, 0, len(ids))
	for _, id := range ids {
		plans = append(plans, gsd.Plan{ID: id, File: id + "-PLAN.md", Status: "complete"})
	}
	return reanchorFixture(gsd.Phase{ID: "1", Num: "01", Name: "Alpha", PlanCount: len(plans), Plans: plans})
}

// reanchorModel drives an in-process model onto the given fixture's recap,
// through the entry the program performs.
func reanchorModel(t *testing.T, fixture gsd.Model) *model {
	t.Helper()
	m := switchTestModel(t, 24)
	m.recapParse = func() (gsd.Model, error) { return fixture, nil }
	enterRecapView(t, m)
	return m
}

// publish lands one refresh the way a source would, on the live epoch.
func publish(t *testing.T, m *model, next gsd.Model) {
	t.Helper()
	m.Update(planningMsg{gen: m.planningGen, model: next})
}

// TestRecapReanchor is D-17's proof: a refresh preserves the level, the
// selected entity's identity and the scroll as long as the entity still exists
// — matched by identity, never by index — and a level whose subject the new
// model no longer carries ascends to its nearest existing parent and says so
// in the footer, a statement that clears on the next key press and not on a
// timer.
func TestRecapReanchor(t *testing.T) {
	t.Run("a kept entity keeps its identity across a re-indexing refresh", func(t *testing.T) {
		m := reanchorModel(t, reanchorFixture(
			gsd.Phase{ID: "1", Num: "01", Name: "Alpha"},
			gsd.Phase{ID: "2", Num: "02", Name: "Bravo"},
			gsd.Phase{ID: "3", Num: "03", Name: "Charlie"},
		))
		stepTo(t, m, "3")
		at := recapRowIndex(m.recapBody(), "3")

		// The refresh inserts a phase above the selection: every row below it
		// moves down one index, which is exactly the re-index a positional
		// cursor would follow into the wrong entity.
		inserted := append([]gsd.Phase{{ID: "0", Num: "00", Name: "Zero"}},
			reanchorFixture(
				gsd.Phase{ID: "1", Num: "01", Name: "Alpha"},
				gsd.Phase{ID: "2", Num: "02", Name: "Bravo"},
				gsd.Phase{ID: "3", Num: "03", Name: "Charlie"},
			).Phases...)
		publish(t, m, reanchorFixture(inserted...))

		if m.recap.selectedID != "3" {
			t.Fatalf("the refresh moved the selection to %q, want the phase it was on", m.recap.selectedID)
		}
		if row, ok := m.recapSelectedRow(); !ok || row.id != "3" {
			t.Fatalf("the cursor resolved to %+v, want phase 3's row", row)
		}
		if after := recapRowIndex(m.recapBody(), "3"); after != at+1 {
			t.Fatalf("the fixture did not re-index the selection: was row %d, now %d", at, after)
		}
		if m.recap.vanished {
			t.Fatal("a kept entity announced an ascent")
		}
		frame := renderRecapFrame(t, m, 80, 24)
		if strings.Contains(footerRow(frame), vanishedLabel) {
			t.Fatalf("a kept entity's refresh announced an ascent:\n%s", frame)
		}
	})

	t.Run("a kept entity keeps its scroll offset", func(t *testing.T) {
		ids := make([]string, 0, 24)
		for i := 1; i <= 24; i++ {
			ids = append(ids, fmt.Sprintf("01-%02d", i))
		}
		m := reanchorModel(t, reanchorPlanFixture(ids...))
		enterFixturePhase(t, m, "1")
		stepTo(t, m, ids[len(ids)-1])
		// The phase page draws through the block path now, so the scroll under
		// test is the focused block's own (D-06's per-block place) — the shared
		// viewport belongs to the levels that still ride it.
		focus := m.recap.focus
		offset := blockOffset(m, focus)
		if offset <= 0 {
			t.Fatalf("the fixture does not overflow the band (offset %d), so the preservation assertion has no teeth", offset)
		}

		// The refresh appends one plan below the selection: every row above it
		// keeps its place, so a preserved offset is the very number the level
		// was left at — a recompute would reset it.
		next := reanchorPlanFixture(append(ids, "01-25")...)
		publish(t, m, next)

		if m.recap.selectedID != ids[len(ids)-1] {
			t.Fatalf("the refresh moved the selection to %q, want %q", m.recap.selectedID, ids[len(ids)-1])
		}
		if got := blockOffset(m, focus); got != offset {
			t.Fatalf("the kept level's scroll moved from %d to %d", offset, got)
		}
		assertSelectedVisible(t, m, "after an appending refresh")
	})

	t.Run("a vanished plan ascends to its phase and announces it", func(t *testing.T) {
		m := reanchorModel(t, reanchorPlanFixture("01-01", "01-02"))
		enterFixturePlan(t, m, "1", "01-02")

		publish(t, m, reanchorPlanFixture("01-01"))

		if m.recap.level != recapLevelPhase || m.recap.phaseID != "1" || m.recap.planID != "" {
			t.Fatalf("the refresh left the recap at level %v phase %q plan %q, want the phase page",
				m.recap.level, m.recap.phaseID, m.recap.planID)
		}
		if !m.recap.vanished {
			t.Fatal("the ascent was silent")
		}
		frame := renderRecapFrame(t, m, 80, 24)
		if !strings.Contains(footerRow(frame), vanishedLabel) {
			t.Fatalf("the footer does not state the ascent:\n%s", frame)
		}

		// The statement is a state literal: the passage of time never retires
		// it, the user's next key press does.
		m.Update(labelTickMsg(m.now()))
		if !m.recap.vanished {
			t.Fatal("a label tick cleared the ascent statement")
		}
		pressKey(m, keyMsg('j'))
		if m.recap.vanished {
			t.Fatal("the next key press did not clear the ascent statement")
		}
		frame = renderRecapFrame(t, m, 80, 24)
		if strings.Contains(footerRow(frame), vanishedLabel) {
			t.Fatalf("the cleared statement is still on the footer:\n%s", frame)
		}
	})

	t.Run("a vanished phase ascends to the root and announces it", func(t *testing.T) {
		m := reanchorModel(t, reanchorFixture(
			gsd.Phase{ID: "1", Num: "01", Name: "Alpha", PlanCount: 1,
				Plans: []gsd.Plan{{ID: "01-01", File: "01-01-PLAN.md", Status: "complete"}}},
			gsd.Phase{ID: "2", Num: "02", Name: "Bravo"},
		))
		enterFixturePhase(t, m, "1")

		publish(t, m, reanchorFixture(gsd.Phase{ID: "2", Num: "02", Name: "Bravo"}))

		if m.recap.level != recapLevelRoot || m.recap.phaseID != "" {
			t.Fatalf("the refresh left the recap at level %v phase %q, want the root", m.recap.level, m.recap.phaseID)
		}
		if !m.recap.vanished {
			t.Fatal("the ascent was silent")
		}
		frame := renderRecapFrame(t, m, 80, 24)
		if !strings.Contains(footerRow(frame), vanishedLabel) {
			t.Fatalf("the footer does not state the ascent:\n%s", frame)
		}
	})

	t.Run("a plan whose phase vanished too ascends straight to the root", func(t *testing.T) {
		m := reanchorModel(t, reanchorFixture(
			gsd.Phase{ID: "1", Num: "01", Name: "Alpha", PlanCount: 1,
				Plans: []gsd.Plan{{ID: "01-01", File: "01-01-PLAN.md", Status: "complete"}}},
			gsd.Phase{ID: "2", Num: "02", Name: "Bravo"},
		))
		enterFixturePlan(t, m, "1", "01-01")

		publish(t, m, reanchorFixture(gsd.Phase{ID: "2", Num: "02", Name: "Bravo"}))

		if m.recap.level != recapLevelRoot {
			t.Fatalf("the refresh left the recap at level %v, want the root: a phase page for an absent phase would draw the root under the phase's breadcrumb", m.recap.level)
		}
		if !m.recap.vanished {
			t.Fatal("the ascent was silent")
		}
	})
}
