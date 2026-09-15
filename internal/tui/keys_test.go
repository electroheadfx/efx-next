package tui

// This file is D-03 as two assertions a reader can falsify from the outside:
// the run keys do exactly what the project's configuration says and nothing
// else, and a project that declared nothing has no run keys to find on any
// surface. Both are driven through the production constructor, so the file is
// read by the loader at the one place it is read and the map under test is the
// map the interface would have.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/lmarques/efx-next/internal/follow"
	"github.com/lmarques/efx-next/internal/measured"
	"github.com/lmarques/efx-next/internal/render"
	"github.com/lmarques/efx-next/internal/watch"
)

// configuredModel builds the in-process model over a temporary project root
// carrying body as its configuration. An empty body writes no file at all,
// which is D-03's absent case and must be indistinguishable from a project
// that never heard of the file.
//
// The view is set to the recap directly rather than through Tab: the run keys
// live on the recap's table, and Tab would start a planning source the test has
// no tree for. The field is the same one Tab's handler writes.
func configuredModel(t *testing.T, body string) *model {
	t.Helper()
	dir := t.TempDir()
	if body != "" {
		if err := os.WriteFile(filepath.Join(dir, measured.ConfigFileName), []byte(body), 0o644); err != nil {
			t.Fatalf("writing the fixture configuration: %v", err)
		}
	}
	m := newModel(context.Background(),
		watch.Roots{GitDir: "/nonexistent/git", CommonDir: "/nonexistent/common"},
		follow.Options{Limit: 100},
		Options{Profile: render.Profile{}, ProjectRoot: dir})
	m.now = func() time.Time { return fixedNow }
	m.send = func(tea.Msg) {}
	m.view = viewRecap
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
	const cfg = "build: [\"sh\", \"-c\", \"exit 7\"]\ntest: [\"sh\", \"-c\", \"exit 0\"]\n"

	t.Run("the build key runs the configured build and accepts its result", func(t *testing.T) {
		m := configuredModel(t, cfg)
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
		m := configuredModel(t, cfg)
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
		m := configuredModel(t, cfg)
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
// rather than a feature to invent.
//
// Both legs assert on the bindings and on a rendered recap frame: the ladder and
// the overlay are built from exactly those binding slices, and a binding absent
// from both cannot be rendered by either — while the frame is what a reader
// actually sees, footer included.
func TestNoConfigNoFeature(t *testing.T) {
	t.Run("no configuration file leaves no trace", func(t *testing.T) {
		m := configuredModel(t, "")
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
		assertNoRunKeys(t, m)
		if cmd := pressKey(m, keyMsg('B')); cmd != nil {
			t.Fatal("pressing B ran something in a project that configured nothing")
		}
		if cmd := pressKey(m, keyMsg('T')); cmd != nil {
			t.Fatal("pressing T ran something in a project that configured nothing")
		}
		m.width, m.height = 80, 24
		if frame := m.render(); strings.Contains(frame, "run build") || strings.Contains(frame, "run tests") {
			t.Fatalf("the recap advertises a command no configuration declares:\n%s", frame)
		}
	})

	t.Run("a malformed configuration is a problem, not a feature", func(t *testing.T) {
		// A command written as one string is the shape a shell would have
		// accepted and this tool refuses (D-02): the file exists, so the user
		// asked for the feature, and the loader says why it cannot have it.
		m := configuredModel(t, "build: go build ./...\n")
		if m.measured.configErr == nil {
			t.Fatal("a file the loader refused was treated as no file at all")
		}
		if m.measured.runner != nil {
			t.Fatal("a refused configuration still produced a runner")
		}
		if len(m.keys.Build.Keys()) != 0 || len(m.keys.Test.Keys()) != 0 {
			t.Fatal("a refused configuration still produced run keys")
		}
		assertNoRunKeys(t, m)
		if cmd := pressKey(m, keyMsg('B')); cmd != nil {
			t.Fatal("pressing B ran something in a project whose configuration was refused")
		}
		m.width, m.height = 80, 24
		if frame := m.render(); strings.Contains(frame, "run build") || strings.Contains(frame, "run tests") {
			t.Fatalf("the recap advertises a command from a refused configuration:\n%s", frame)
		}
	})
}

// assertNoRunKeys walks both recap surfaces — the footer's ladder and the `?`
// overlay's groups — and fails on any binding whose keys or description name a
// run.
func assertNoRunKeys(t *testing.T, m *model) {
	t.Helper()
	check := func(where string, groups [][]key.Binding) {
		for _, group := range groups {
			for _, b := range group {
				for _, r := range b.Keys() {
					if r == "B" || r == "T" {
						t.Fatalf("%s carries the run key %q with nothing to run", where, r)
					}
				}
				if desc := b.Help().Desc; strings.Contains(desc, "run build") || strings.Contains(desc, "run tests") {
					t.Fatalf("%s describes a command no configuration declares: %q", where, desc)
				}
			}
		}
	}
	check("the recap hint ladder", m.keys.hintLadder(viewRecap))
	check("the recap overlay", m.keys.fullHelp(viewRecap))
}
