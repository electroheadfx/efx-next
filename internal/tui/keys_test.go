package tui

// This file is D-03 and D-05 as assertions a reader can falsify from the
// outside: the run keys do exactly what the project's configuration says and
// nothing else, a project that declared nothing has no run keys to find on any
// of the three surfaces, and the overlay that explains the keys also says what
// pressing one will execute and with whose authority. Everything is driven
// through the production constructor, so the file is read by the loader at the
// one place it is read and the map under test is the map the interface would
// have.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/electroheadfx/efx-next/internal/follow"
	"github.com/electroheadfx/efx-next/internal/measured"
	"github.com/electroheadfx/efx-next/internal/render"
	"github.com/electroheadfx/efx-next/internal/watch"
)

// runConfig is the configuration the run-key tests declare: two commands whose
// exit codes differ, so a test that runs them for real can tell which argv ran,
// and whose descriptions differ, so a test that does not run them can tell which
// key advertises which.
const runConfig = "build: [\"sh\", \"-c\", \"exit 7\"]\ntest: [\"sh\", \"-c\", \"exit 0\"]\n"

// configuredModelOver builds the in-process model over root, carrying body as
// the project's configuration. An empty body writes no file at all, which is
// D-03's absent case and must be indistinguishable from a project that never
// heard of the file. The view is left where the constructor put it, so a caller
// can either set it directly or enter the recap through Tab.
func configuredModelOver(t *testing.T, root, body string) *model {
	t.Helper()
	if body != "" {
		if err := os.WriteFile(filepath.Join(root, measured.ConfigFileName), []byte(body), 0o644); err != nil {
			t.Fatalf("writing the fixture configuration: %v", err)
		}
	}
	m := newModel(context.Background(),
		watch.Roots{GitDir: "/nonexistent/git", CommonDir: "/nonexistent/common"},
		follow.Options{Limit: 100},
		Options{Profile: render.Profile{}, ProjectRoot: root})
	m.now = func() time.Time { return fixedNow }
	m.send = func(tea.Msg) {}
	return m
}

// configuredModel is configuredModelOver over a fresh temporary directory, with
// the recap made the active view directly rather than through Tab: the run keys
// live on the recap's table, and Tab would start a planning source the test has
// no tree for. The field is the same one Tab's handler writes.
func configuredModel(t *testing.T, body string) *model {
	t.Helper()
	m := configuredModelOver(t, t.TempDir(), body)
	m.view = viewRecap
	return m
}

// configuredRunModel is configuredFixtureModel with the two planted figures and
// one command's accepted result attached: the state in which the measured
// section has all of its rows — the figures the warmed fixture freezes beside
// it, and the run's own line — and a page to open, which is the only state the
// section's surface can be asserted to carry the feature in.
//
// The figures are attached for the reason the measured golden holds them: the
// frame these tests render is the report a session would show, and a run line
// read on its own would not say where in the section it lands.
func configuredRunModel(t *testing.T, kind measuredRunKind, res measured.Result) *model {
	t.Helper()
	m := withMeasuredLoc(withMeasuredGit(configuredFixtureModel(t, runConfig)))
	m.measured.head, m.measured.haveHead = plantedRunHead, true
	m.setMeasuredRun(kind, measuredRunResult{
		res: res, held: true, head: plantedRunHead, at: fixedNow.Add(-2 * time.Minute),
	})
	m.refreshMeasuredAges(m.now())
	return m
}

// TestBuildKey pins the run keys' contract end to end: a declared command gets
// a key, pressing that key dispatches exactly the configured argv, the result
// lands stamped with the HEAD the model was showing, and a second press while a
// run is in flight starts nothing.
//
// The commands are real processes — `sh -c` with a chosen exit code — because
// "runs the user's command and nothing else" is a claim about a subprocess, and
// a stub behind a seam could not falsify it. The exit codes are what identify
// which argv ran: 7 is the build's, 0 is the test's, and a test that swapped
// them would read the wrong number.
func TestBuildKey(t *testing.T) {
	t.Run("the build key runs the configured build and accepts its result", func(t *testing.T) {
		m := configuredModel(t, runConfig)
		m.measured.head, m.measured.haveHead = "aaaa111", true

		cmd := pressKey(m, keyMsg('B'))
		if cmd == nil {
			t.Fatal("pressing B dispatched nothing")
		}
		msg := cmd()
		run, ok := msg.(measuredRunMsg)
		if !ok {
			t.Fatalf("the build key dispatched %T, want a run", msg)
		}
		if run.kind != runBuild {
			t.Fatalf("kind = %v, want the build", run.kind)
		}
		if run.err != nil {
			t.Fatalf("the configured build could not be run: %v", run.err)
		}
		if run.res.ExitCode != 7 {
			t.Fatalf("exit code = %d, want 7 — the process that ran was not the configured command", run.res.ExitCode)
		}
		if run.head != "aaaa111" {
			t.Fatalf("stamp = %q, want the HEAD the model was showing", run.head)
		}
		// The same message the event loop would deliver, so the acceptance
		// path under test is the production one.
		m.Update(run)
		held := m.measuredRun(runBuild)
		if !held.held || held.res.ExitCode != 7 {
			t.Fatalf("the result did not land: %+v", held)
		}
		if !m.measuredRunCurrent(runBuild) {
			t.Fatal("a result stamped at the HEAD on screen is reported stale")
		}
		if held.err != nil {
			t.Fatalf("an accepted result carries a failure: %v", held.err)
		}
	})

	t.Run("the test key runs the test command", func(t *testing.T) {
		m := configuredModel(t, runConfig)
		m.measured.head, m.measured.haveHead = "bbbb222", true

		cmd := pressKey(m, keyMsg('T'))
		if cmd == nil {
			t.Fatal("pressing T dispatched nothing")
		}
		msg := cmd()
		run, ok := msg.(measuredRunMsg)
		if !ok {
			t.Fatalf("the test key dispatched %T, want a run", msg)
		}
		if run.kind != runTest {
			t.Fatalf("kind = %v, want the test", run.kind)
		}
		if run.res.ExitCode != 0 {
			t.Fatalf("exit code = %d, want 0 — the test key ran the build's argv", run.res.ExitCode)
		}
		m.Update(run)
		if m.measuredRun(runBuild).held {
			t.Fatal("the test key's result landed on the build, not the test")
		}
		if !m.measuredRunCurrent(runTest) {
			t.Fatal("the test's result is not current at the HEAD it ran against")
		}
	})

	t.Run("a second press while a run is in flight starts nothing", func(t *testing.T) {
		m := configuredModel(t, runConfig)
		m.measured.head, m.measured.haveHead = "aaaa111", true

		first := pressKey(m, keyMsg('B'))
		if first == nil {
			t.Fatal("the first press dispatched nothing")
		}
		if second := pressKey(m, keyMsg('B')); second != nil {
			t.Fatal("a second press of the same key dispatched a second run")
		}
		if second := pressKey(m, keyMsg('T')); second != nil {
			t.Fatal("the other run key dispatched a second run while one was in flight")
		}
		if !m.measured.running {
			t.Fatal("the in-flight run is not marked, so the guard has nothing to test")
		}
		// The press that was accepted keeps its answer: ignoring the second
		// press must not cost the first its result, and the flag has to clear
		// when that result lands or no run could ever start again.
		m.Update(first().(measuredRunMsg))
		if m.measured.running {
			t.Fatal("the run is still marked in flight after its result landed")
		}
		if !m.measuredRun(runBuild).held {
			t.Fatal("the accepted press's result did not land")
		}
	})
}

// TestNoConfigNoFeature pins D-03 from the other side: with no configuration
// file the run keys do not exist on any surface and pressing one runs nothing,
// and a configuration that exists but cannot be read is a problem to state
// rather than a feature to invent. The last leg is the same rule read forwards
// — a configuration that declares a command puts it on all three surfaces — so
// an absence cannot be a test that would pass on a map that never carries
// anything.
//
// The three surfaces are asserted separately. A single read of a rendered frame
// cannot tell a genuinely absent binding from a binding that fell off the
// ladder's width budget at this pane, and the two are different facts about the
// program: one is D-03 and the other is a narrow terminal. Each leg keeps the
// frame read as well, because a frame is nevertheless what the reader sees.
func TestNoConfigNoFeature(t *testing.T) {
	t.Run("no configuration file leaves no trace", func(t *testing.T) {
		m := configuredFixtureModel(t, "")
		if m.measured.configErr != nil {
			t.Fatalf("an absent configuration is a state, not a problem: %v", m.measured.configErr)
		}
		if m.measured.runner != nil {
			t.Fatal("a model with no configuration holds a runner")
		}
		if m.measuredDeclaresCommands() {
			t.Fatal("a model with no configuration declares a command")
		}
		if len(m.keys.Build.Keys()) != 0 || len(m.keys.Test.Keys()) != 0 {
			t.Fatal("the run keys exist without a configuration that declares them")
		}
		assertNoRunBindings(t, "the recap hint ladder", m.keys.hintLadder(viewRecap))
		assertNoRunBindings(t, "the recap overlay", m.keys.fullHelp(viewRecap))
		assertSectionHidesRuns(t, m)
		if cmd := pressKey(m, keyMsg('B')); cmd != nil {
			t.Fatal("pressing B ran something in a project that configured nothing")
		}
		if cmd := pressKey(m, keyMsg('T')); cmd != nil {
			t.Fatal("pressing T ran something in a project that configured nothing")
		}
		frame := m.render()
		if strings.Contains(frame, "run build") || strings.Contains(frame, "run tests") {
			t.Fatalf("the recap advertises a command no configuration declares:\n%s", frame)
		}
		// The statement's other clear direction, asserted here so it cannot
		// become a permanent fixture of the frame: an absent file is D-03's
		// state with no trace, and the refused-configuration line is part of
		// that absence.
		if strings.Contains(frame, recapConfigError) {
			t.Fatalf("a project that never wrote a configuration is told its file was refused:\n%s", frame)
		}
	})

	t.Run("a malformed configuration is a problem, not a feature", func(t *testing.T) {
		// A command written as one string is the shape a shell would have
		// accepted and this tool refuses (D-02): the file exists, so the user
		// asked for the feature, and the loader says why it cannot have it.
		m := configuredFixtureModel(t, "build: go build ./...\n")
		if m.measured.configErr == nil {
			t.Fatal("a file the loader refused was treated as no file at all")
		}
		if m.measured.runner != nil {
			t.Fatal("a refused configuration still produced a runner")
		}
		if len(m.keys.Build.Keys()) != 0 || len(m.keys.Test.Keys()) != 0 {
			t.Fatal("a refused configuration still produced run keys")
		}
		assertNoRunBindings(t, "the recap hint ladder", m.keys.hintLadder(viewRecap))
		assertNoRunBindings(t, "the recap overlay", m.keys.fullHelp(viewRecap))
		assertSectionHidesRuns(t, m)
		if cmd := pressKey(m, keyMsg('B')); cmd != nil {
			t.Fatal("pressing B ran something in a project whose configuration was refused")
		}
		frame := m.render()
		if strings.Contains(frame, "run build") || strings.Contains(frame, "run tests") {
			t.Fatalf("the recap advertises a command from a refused configuration:\n%s", frame)
		}
		// The field being set is not the same fact as the reader being told
		// (05-VERIFICATION.md Gap 1): the statement is asserted on the rendered
		// frame, because the frame is the surface the reader actually sees.
		if !strings.Contains(frame, recapConfigError) {
			t.Fatalf("the file was refused and the recap says nothing about it:\n%s", frame)
		}
		// And it did not take the dashboard with it: a refused configuration
		// disables the feature, so the report renders beneath the statement
		// rather than being replaced by it.
		if !strings.Contains(frame, render.RecapHeadingPhases) {
			t.Fatalf("the statement blanked the report instead of riding above it:\n%s", frame)
		}
	})

	t.Run("the loader's own message never reaches the frame", func(t *testing.T) {
		// What recapConfigError's comment argues, asserted rather than argued: a
		// real loader message and a planted sentinel are the same thing to the
		// frame, and the sentinel keeps the assertion a test of the frame's
		// discipline rather than of the loader's current phrasing (T-05-41).
		m := configuredFixtureModel(t, "")
		m.measured.configErr = errors.New("sentinel: line 3: cannot unmarshal string into []string")
		// The publication seam the production paths use, so the frame under
		// test is the frame a landed measurement would have produced.
		m.syncBody()

		frame := m.render()
		if !strings.Contains(frame, recapConfigError) {
			t.Fatalf("a planted refusal raised no statement, so the absence below proves nothing:\n%s", frame)
		}
		if strings.Contains(frame, "sentinel") {
			t.Fatalf("the loader's own message reached the frame:\n%s", frame)
		}
	})

	t.Run("a declared command appears on all three surfaces", func(t *testing.T) {
		m := configuredRunModel(t, runBuild, plantedRunResult())
		if !m.measuredDeclaresCommands() {
			t.Fatal("a model whose configuration declares two commands declares none")
		}
		assertRunBindings(t, "the recap hint ladder", m.keys.hintLadder(viewRecap))
		assertRunBindings(t, "the recap overlay", m.keys.fullHelp(viewRecap))
		assertSectionShowsRun(t, m, runBuild)
		// The third direction: a configuration the loader accepted is never
		// announced as refused.
		if frame := m.render(); strings.Contains(frame, recapConfigError) {
			t.Fatalf("a usable configuration is announced as refused:\n%s", frame)
		}
	})
}

// runSurface is what one surface says about the run keys: the keys it binds and
// the descriptions it prints. Both halves are read because both are promises —
// a binding that kept its key and lost its description would advertise a command
// without saying which, and the pair is what a reader acts on.
type runSurface struct {
	keys  []string
	descs []string
}

// runSurfaces reads the run bindings out of a group list. The run keys are
// identified by their key letters and by their descriptions rather than by their
// identity, so a binding that appears where it should not is found whether it
// arrived with the declared map or was invented elsewhere.
func runSurfaces(groups [][]key.Binding) runSurface {
	var s runSurface
	for _, group := range groups {
		for _, b := range group {
			for _, r := range b.Keys() {
				if r == "B" || r == "T" {
					s.keys = append(s.keys, r)
				}
			}
			if desc := b.Help().Desc; strings.Contains(desc, "run build") || strings.Contains(desc, "run tests") {
				s.descs = append(s.descs, desc)
			}
		}
	}
	return s
}

// assertNoRunBindings fails when a surface carries a run key or a run
// description, naming the surface it read.
func assertNoRunBindings(t *testing.T, where string, groups [][]key.Binding) {
	t.Helper()
	if s := runSurfaces(groups); len(s.keys)+len(s.descs) > 0 {
		t.Fatalf("%s carries the keys %v and the descriptions %v with nothing to run", where, s.keys, s.descs)
	}
}

// assertRunBindings is the same read, inverted: a project that declared two
// commands must show both, each with its key and its description, wherever there
// is room to show them at all. It asks for presence rather than counts because a
// surface may show the same binding more than once — the ladder rides the run
// keys on its two widest rungs, which is the point of a ladder.
func assertRunBindings(t *testing.T, where string, groups [][]key.Binding) {
	t.Helper()
	s := runSurfaces(groups)
	found := append(append([]string{}, s.keys...), s.descs...)
	for _, want := range []string{"B", "T", "run build", "run tests"} {
		if !slices.Contains(found, want) {
			t.Fatalf("%s shows the keys %v and the descriptions %v, and %q is missing", where, s.keys, s.descs, want)
		}
	}
}

// assertSectionHidesRuns reads the measured section's own rows and the ids its
// cursor can reach, and fails on either promise of a run. It is the third
// surface and it is not redundant with the other two: the ladder and the overlay
// are built from the key map while this one is built from the measured state, so
// a section offering a page the key map does not have would pass both of those
// and fail here.
func assertSectionHidesRuns(t *testing.T, m *model) {
	t.Helper()
	rows := m.recapBody()
	for _, row := range rows {
		if row.kind == recapRowBuild {
			t.Fatalf("the measured section carries a run row with nothing declared: %q", row.text)
		}
	}
	for _, id := range m.recapSelectableIDs(rows) {
		if id == runBuild.label() || id == runTest.label() {
			t.Fatalf("the measured section's cursor can reach the %q page with no run behind it", id)
		}
	}
}

// assertSectionShowsRun is the section's presence leg: after the command ran,
// its line is in the section and the line carries the id the cursor reaches the
// page through, because a result the reader cannot open is a figure with no
// evidence behind it.
func assertSectionShowsRun(t *testing.T, m *model, kind measuredRunKind) {
	t.Helper()
	rows := m.recapBody()
	for _, row := range rows {
		if row.kind == recapRowBuild && row.run == kind && row.id == kind.label() {
			return
		}
	}
	t.Fatalf("the measured section carries no %s row after its run landed: %v", kind.label(), rowTexts(rows))
}

// TestConfigDisclosure is T-05-33's assertion at the surface the disclosure is
// written on: the `?` overlay a reader reaches from the recap states, when the
// project has declared commands, that those commands run as written and with the
// reader's own authority — and says nothing at all when there is nothing to
// execute, because a disclosure about nothing is how a disclosure stops being
// read.
//
// The assertion is a substring rather than a golden, and deliberately: the
// sentence is prose and will be edited, while the fact that has to hold is that
// it is present in the surface the reader can reach. A golden over prose would
// turn every wording improvement into a failure and prove nothing the substring
// does not. The width leg is the exception the sentence's own constraint earns:
// the overlay pans rather than wraps, so a sentence wider than the narrow tier
// would be met mid-word in exactly the pane this product exists to serve.
func TestConfigDisclosure(t *testing.T) {
	t.Run("the overlay states what a run key executes", func(t *testing.T) {
		m := configuredFixtureModel(t, runConfig)
		if body := m.helpBody(); !strings.Contains(body, helpConfigLine) {
			t.Fatalf("the overlay of a project that declared commands does not say what they will do:\n%s", body)
		}
	})

	t.Run("a project that declared nothing is not warned about it", func(t *testing.T) {
		m := configuredFixtureModel(t, "")
		if body := m.helpBody(); strings.Contains(body, helpConfigLine) {
			t.Fatalf("the overlay discloses code execution in a project that declared no command:\n%s", body)
		}
	})

	t.Run("the sentence is whole at the narrow tier", func(t *testing.T) {
		m := configuredFixtureModel(t, runConfig)
		m.Update(tea.WindowSizeMsg{Width: tierFullWidth, Height: 24})
		m.openHelp()
		frame := m.render()
		if !strings.Contains(frame, helpConfigLine) {
			t.Fatalf("the disclosure is not whole at %d cells — the pane the overlay must survive:\n%s",
				tierFullWidth, frame)
		}
	})
}
