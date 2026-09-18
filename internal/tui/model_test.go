package tui

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/electroheadfx/efx-next/internal/follow"
	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/render"
	"github.com/electroheadfx/efx-next/internal/watch"
)

// fixedNow is the clock the fixture labels are computed against, so a relative
// label is never a function of the wall clock (the render package's fixture kit
// pins the same instant).
var fixedNow = time.Date(2026, 9, 13, 12, 0, 0, 0, time.UTC)

// at returns an ISO author date offset from fixedNow.
func at(d time.Duration) string {
	return fixedNow.Add(d).Format(time.RFC3339)
}

// sampleWindow is the populated fixture: a merge commit carrying raccord lines
// and refs, a plain commit, and a root commit (so rootLoaded is true when the
// window is not sliced).
func sampleWindow() log.Window {
	head := "aaa1111"
	return log.Window{
		Head: &head,
		Commits: []log.Commit{
			{
				Hash:        "aaa111122223333444455556666777788889999a",
				ShortHash:   "aaa1111",
				Parents:     []string{"bbb2222", "ccc3333"},
				Refs:        []string{"HEAD -> main", "origin/main"},
				Subject:     "merge: wire the follower into the event loop",
				AuthorName:  "Laurent Marques",
				AuthorDate:  at(-2 * time.Hour),
				GraphPrefix: "*   ",
				Raccord:     []string{"|\\"},
			},
			{
				Hash:        "bbb222233334444555566667777888899990000b",
				ShortHash:   "bbb2222",
				Parents:     []string{"ddd4444"},
				Subject:     "feat: add the Log view frame assembly",
				AuthorName:  "Laurent Marques",
				AuthorDate:  at(-26 * time.Hour),
				GraphPrefix: "| * ",
			},
			{
				Hash:        "ddd444455556666777788889999000011112222d",
				ShortHash:   "ddd4444",
				Subject:     "chore: initial commit",
				AuthorName:  "Laurent Marques",
				AuthorDate:  at(-40 * 24 * time.Hour),
				GraphPrefix: "* ",
			},
		},
	}
}

// newTestModel is the terminal-free constructor every test in this file uses:
// no follower is created, the clock is fixed, and the send seam is a collector
// that is never triggered unless a test calls it.
func newTestModel(profile render.Profile) *model {
	m, _ := newTestModelLimit(profile, 100)
	return m
}

// loadSpy is the launchLoad seam: it records every requested budget, so a test
// can assert how many extractions were asked for and at what size. It stands
// in for the follower — no git process is ever forked — and requestLoad calls
// it on the update goroutine, so it needs no lock.
type loadSpy struct{ budgets []int }

func (s *loadSpy) launch(budget int) { s.budgets = append(s.budgets, budget) }
func (s *loadSpy) count() int        { return len(s.budgets) }

// testProjectRoot is the project root every in-process model is built over: a
// path that does not exist, so the measured refresh's traversal fails on the
// chdir before it can fork anything. A model built over the empty string would
// run its traversal in whatever directory the test binary was started from —
// the developer's own checkout — which is the one dependency a unit test must
// not have. The models that need a real root (the production planning source)
// assign m.projectRoot themselves.
const testProjectRoot = "/nonexistent/gsd-test-project-root"

// newTestModelLimit is newTestModel with a caller-chosen follower budget, for
// the load-lifecycle tests whose assertions are about the budget boundary.
func newTestModelLimit(profile render.Profile, limit int) (*model, *loadSpy) {
	spy := &loadSpy{}
	m := newModel(context.Background(), watch.Roots{GitDir: "/nonexistent/git", CommonDir: "/nonexistent/common"}, follow.Options{Limit: limit}, Options{Profile: profile, ProjectRoot: testProjectRoot})
	m.now = func() time.Time { return fixedNow }
	m.send = func(tea.Msg) {}
	m.launchLoad = spy.launch
	return m, spy
}

// keyMsg builds the message a terminal sends for one rune key.
func keyMsg(r rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: r, Text: string(r)} }

// shiftTabMsg builds the one keystroke the focus cycle adds that has no rune
// form: Shift+Tab is the tab code carrying the shift modifier, whose keystroke
// string is the literal the binding is declared with — so a test presses the
// key the keymap matches rather than a message assembled beside it.
func shiftTabMsg() tea.KeyPressMsg { return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift} }

// seqWindow is the paging/load fixture: n commits whose hashes count up from
// h0000 (the newest) and whose identities are unmistakable in an assertion.
// Each commit carries `raccords` graph-continuation lines.
func seqWindow(n, raccords int) log.Window {
	commits := make([]log.Commit, n)
	for i := range commits {
		c := log.Commit{
			Hash:        fmt.Sprintf("h%04d", i),
			ShortHash:   fmt.Sprintf("h%04d", i),
			Subject:     fmt.Sprintf("commit %d", i),
			AuthorName:  "Laurent Marques",
			AuthorDate:  at(-time.Duration(i+1) * time.Hour),
			GraphPrefix: "* ",
		}
		for r := 0; r < raccords; r++ {
			c.Raccord = append(c.Raccord, "|")
		}
		commits[i] = c
	}
	head := commits[0].Hash
	return log.Window{Head: &head, Commits: commits}
}

// prependWindow returns win with n newer commits in front of the same commits,
// the way a live repository's window arrives with fresh commits at its head.
func prependWindow(win log.Window, n int) log.Window {
	commits := make([]log.Commit, 0, n+len(win.Commits))
	for i := 0; i < n; i++ {
		commits = append(commits, log.Commit{
			Hash:        fmt.Sprintf("new%d", i),
			ShortHash:   fmt.Sprintf("new%d", i),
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

// headWindow truncates a window to its first n commits, the way a bounded
// extraction returns only the newest n.
func headWindow(win log.Window, n int) log.Window {
	commits := win.Commits[:n]
	head := commits[0].Hash
	return log.Window{Head: &head, Commits: commits}
}

// TestTUIExitMapping pins the two-valued exit contract: 0 for a clean quit and
// for a user interrupt, 1 for a recovered panic and for everything else. The
// panic case is matched before the interrupt case because bubbletea builds the
// panic error as ErrProgramKilled wrapping ErrProgramPanic.
func TestTUIExitMapping(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"clean quit", nil, 0},
		{"interrupted", tea.ErrInterrupted, 0},
		{"panic", errors.New("boom"), 1},
		{"panic wrapped as killed", wrapKilled(tea.ErrProgramPanic), 1},
		{"other", errors.New("something else"), 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ExitCode(tc.err); got != tc.want {
				t.Fatalf("ExitCode(%v) = %d, want %d", tc.err, got, tc.want)
			}
		})
	}
}

// wrapKilled reproduces bubbletea's own construction at tea.go:1037, so the
// test asserts against the real shape and not a simplified one.
func wrapKilled(err error) error {
	return fmt.Errorf("%w: %w", tea.ErrProgramKilled, err)
}

// TestTUIGuardAtZeroSize asserts the guard branch precedes every other branch:
// the size the model's first View() sees, before any resize message arrives, is
// a correct frame rather than a panic.
func TestTUIGuardAtZeroSize(t *testing.T) {
	m := newTestModel(render.Profile{})
	m.width, m.height = 0, 0
	got := m.render()
	if got != guardCopy {
		t.Fatalf("render at 0x0 = %q, want %q", got, guardCopy)
	}
}

// TestTUIByteStableRender is the Pitfall 4 assertion: two consecutive renders
// on an unmodified model return identical bytes, so the renderer's
// viewEquals early-return can hold and an idle program writes nothing.
func TestTUIByteStableRender(t *testing.T) {
	t.Run("guard frames", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 20, 3
		m.setWindow(goldenWindow())
		if a, b := m.render(), m.render(); a != b {
			t.Fatalf("guard render() is not byte-stable:\n%q\n%q", a, b)
		}
	})

	t.Run("empty window", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		// A zero-commit window is what clears loading and lands the empty
		// state; the model's pre-window state is the loading row.
		m.setWindow(log.Window{Commits: []log.Commit{}})
		first := m.render()
		second := m.render()
		if first != second {
			t.Fatalf("render() is not byte-stable:\nfirst:  %q\nsecond: %q", first, second)
		}
		if !strings.Contains(first, emptyHeading) {
			t.Fatalf("empty window frame lacks %q:\n%s", emptyHeading, first)
		}
	})

	t.Run("populated window", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(sampleWindow())
		first := m.render()
		second := m.render()
		if first != second {
			t.Fatalf("render() is not byte-stable:\nfirst:  %q\nsecond: %q", first, second)
		}
	})

	t.Run("two models same window", func(t *testing.T) {
		m1 := newTestModel(render.Profile{})
		m1.width, m1.height = 80, 24
		m1.setWindow(sampleWindow())
		m2 := newTestModel(render.Profile{})
		m2.width, m2.height = 80, 24
		m2.setWindow(sampleWindow())
		if a, b := m1.render(), m2.render(); a != b {
			t.Fatalf("two models built from the same window differ:\n%s\n---\n%s", a, b)
		}
	})
}

// TestWindowMsgReceipt drives the window-receipt path through Update, the way
// the follower does: a zero-commit window is the empty state, a populated one
// clears the loading row, and a superseded epoch is dropped.
func TestWindowMsgReceipt(t *testing.T) {
	t.Run("zero commits is a state, not an error", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.Update(windowMsg{gen: 0, win: log.Window{Commits: []log.Commit{}}})
		frame := m.render()
		if m.loading {
			t.Fatal("a received window must clear loading")
		}
		if !strings.Contains(frame, emptyHeading) || !strings.Contains(frame, emptyBody) {
			t.Fatalf("empty window frame lacks the empty state:\n%s", frame)
		}
		rows := strings.Split(frame, "\n")
		if last := rows[len(rows)-1]; !strings.Contains(last, "? help") {
			t.Fatalf("the footer hints vanished in the empty state: %q", last)
		}
	})

	t.Run("commits clear the loading row", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		if !m.loading {
			t.Fatal("the model must start loading")
		}
		m.Update(windowMsg{gen: 0, win: goldenWindow()})
		frame := m.render()
		if strings.Contains(frame, loadingLabel) {
			t.Fatalf("the loading row survived a window:\n%s", frame)
		}
		if !strings.Contains(frame, "aaa1111") {
			t.Fatalf("the window rows are missing:\n%s", frame)
		}
	})

	t.Run("superseded epoch is dropped", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.followGen = 7 // as if a refresh had retired the old follower
		m.Update(windowMsg{gen: 6, win: goldenWindow()})
		if strings.Contains(m.render(), "aaa1111") {
			t.Fatal("a superseded follower's window was applied")
		}
	})
}

// pressKey drives one key through Update and returns the command it produced.
func pressKey(m *model, msg tea.KeyPressMsg) tea.Cmd {
	_, cmd := m.Update(msg)
	return cmd
}

// runCmd evaluates a tea.Cmd the way the event loop would.
func runCmd(cmd tea.Cmd) tea.Msg { return cmd() }

// runCmdTree evaluates a command the way the event loop does when the command
// is a batch: a tea.BatchMsg is not a message the model ever sees, it is the
// runtime's instruction to evaluate each command it carries, so a test that
// called cmd() once would hand Update the batch itself and drop every message
// inside it. Entering the recap and pressing `r` in it both carry two
// independent commands (a parse and a measurement), which is why a test that
// drives those paths has to expand the batch rather than deliver it.
//
// A command that returns nothing — a bare goroutine launch, which is how the
// follower and the planning source are started — delivers nothing, exactly as
// it does under the runtime.
//
// Every measured message the tree produced is returned, in the order it was
// delivered, so a test can count dispatches by reading the commands a message
// returned rather than by inventorying goroutines.
func runCmdTree(t *testing.T, m *model, cmd tea.Cmd) []measuredGitMsg {
	t.Helper()
	if cmd == nil {
		return nil
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		var all []measuredGitMsg
		for _, c := range msg {
			all = append(all, runCmdTree(t, m, c)...)
		}
		return all
	case measuredGitMsg:
		m.Update(msg)
		return []measuredGitMsg{msg}
	case nil:
		return nil
	default:
		m.Update(msg)
		return nil
	}
}

// TestHelpMode pins the help overlay's mode ladder: `?` opens it, `?`, `Esc`
// and `q` close it, and the overlay takes the body region over while the log
// rows stay out of the frame.
func TestHelpMode(t *testing.T) {
	open := func(t *testing.T) *model {
		t.Helper()
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(goldenWindow())
		pressKey(m, tea.KeyPressMsg{Code: '?', Text: "?"})
		return m
	}

	t.Run("? opens", func(t *testing.T) {
		m := open(t)
		if m.mode != modeHelp {
			t.Fatalf("mode = %d, want modeHelp", m.mode)
		}
		frame := m.render()
		if !strings.Contains(frame, "/ search") {
			t.Fatalf("the overlay lacks its binding groups:\n%s", frame)
		}
		if strings.Contains(frame, "aaa1111") {
			t.Fatalf("the overlay must take the body region over:\n%s", frame)
		}
		assertFrameFits(t, frame, 80, 24)
	})

	t.Run("? closes", func(t *testing.T) {
		m := open(t)
		pressKey(m, tea.KeyPressMsg{Code: '?', Text: "?"})
		if m.mode != modeLog {
			t.Fatal("? did not close the overlay")
		}
		if !strings.Contains(m.render(), "aaa1111") {
			t.Fatal("the log did not return")
		}
	})

	t.Run("esc closes", func(t *testing.T) {
		m := open(t)
		pressKey(m, tea.KeyPressMsg{Code: tea.KeyEsc})
		if m.mode != modeLog {
			t.Fatal("esc did not close the overlay")
		}
	})

	t.Run("q closes without quitting", func(t *testing.T) {
		m := open(t)
		if cmd := pressKey(m, tea.KeyPressMsg{Code: 'q', Text: "q"}); cmd != nil {
			t.Fatalf("q in help mode returned a command: %v", runCmd(cmd))
		}
		if m.mode != modeLog {
			t.Fatal("q did not close the overlay")
		}
	})

	t.Run("overlay at the 24x4 floor", func(t *testing.T) {
		// The model is built at the floor rather than resized into it: the
		// overlay's window is sized from the model's dimensions, and a test that
		// assigned them without a resize message would render the frame the
		// previous size had produced.
		m := newTestModel(render.Profile{})
		m.width, m.height = 24, 4
		m.setWindow(goldenWindow())
		pressKey(m, tea.KeyPressMsg{Code: '?', Text: "?"})

		frame := m.render()
		rows := strings.Split(frame, "\n")
		if last := rows[len(rows)-1]; !strings.Contains(last, "? help") {
			t.Fatalf("the footer vanished in help mode: %q", last)
		}
		// The whole frame fits: the single-column overlay is nineteen lines tall
		// and the band is three, so the overlay must scroll rather than push the
		// frame past the pane — a frame taller than the screen has its top rows
		// dropped by the renderer (CR-02).
		assertFrameFits(t, frame, 24, 4)
		if !strings.Contains(rows[0], "move up") {
			t.Fatalf("the overlay's first row is %q, want its first group: the top of the overlay must be the top of the band", rows[0])
		}

		// The rest of the overlay is reachable: the UI-SPEC's page key scrolls
		// the window down to the grammar line, which is past the band at 24x4.
		for i := 0; i < 7; i++ {
			pressKey(m, tea.KeyPressMsg{Code: ' ', Text: " "})
		}
		scrolled := m.render()
		assertFrameFits(t, scrolled, 24, 4)
		if !strings.Contains(scrolled, "search  /") {
			t.Fatalf("a page down did not reach the grammar line:\n%s", scrolled)
		}
	})
}

// TestHelpOverlayColumns pins the UI-SPEC's overlay layout rule: two columns at
// W >= 60, one below.
func TestHelpOverlayColumns(t *testing.T) {
	cases := []struct {
		name    string
		width   int
		twoCols bool
	}{
		{"two columns at 60", 60, true},
		{"one column at 59", 59, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel(render.Profile{})
			m.width, m.height = tc.width, 24
			m.setWindow(goldenWindow())
			pressKey(m, tea.KeyPressMsg{Code: '?', Text: "?"})

			body := m.helpBody()
			// The navigation groups share the left column and the action
			// groups the right one (the UI-SPEC's declared order), so the two
			// columns are only side by side when a single line carries a
			// binding from each: Move's first row and Search's row.
			sameLine := false
			for _, line := range strings.Split(body, "\n") {
				if strings.Contains(line, "move up") && strings.Contains(line, "/ search") {
					sameLine = true
				}
			}
			if sameLine != tc.twoCols {
				t.Fatalf("two columns = %v, want %v:\n%s", sameLine, tc.twoCols, body)
			}
			if !strings.Contains(body, helpGrammarLine) {
				t.Fatalf("the overlay lacks the grammar line:\n%s", body)
			}
		})
	}
}

// TestQuit pins the quit contract: `q` quits from log mode and `ctrl+c` quits
// from every mode, both by returning the QuitMsg command.
func TestQuit(t *testing.T) {
	quitCmd := func(t *testing.T, m *model, msg tea.KeyPressMsg) {
		t.Helper()
		cmd := pressKey(m, msg)
		if cmd == nil {
			t.Fatal("no command returned")
		}
		if _, ok := runCmd(cmd).(tea.QuitMsg); !ok {
			t.Fatalf("the command did not produce QuitMsg: %v", runCmd(cmd))
		}
	}

	t.Run("q quits from log mode", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		quitCmd(t, m, tea.KeyPressMsg{Code: 'q', Text: "q"})
	})

	t.Run("ctrl+c quits from log mode", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		quitCmd(t, m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	})

	t.Run("ctrl+c quits from help mode", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		pressKey(m, tea.KeyPressMsg{Code: '?', Text: "?"})
		quitCmd(t, m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	})
}

// TestMode pins the precedence ladder's observable part: the UI-SPEC's help
// scroll keys move the overlay and leave the log's cursor alone, the keys the
// help table does not name stay inert there, the pan keys stay inert in log
// mode, and the keys the cursor owns act on the cursor alone.
func TestMode(t *testing.T) {
	// The keys the help table does not reserve for the overlay: they reach no
	// action, and none of them may leave help mode or move the log's cursor.
	inert := []tea.KeyPressMsg{
		keyMsg('g'), keyMsg('G'), keyMsg('0'), keyMsg('y'), keyMsg('r'),
	}
	t.Run("unlisted movement is inert in help mode", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(goldenWindow())
		pressKey(m, tea.KeyPressMsg{Code: '?', Text: "?"})
		for _, msg := range inert {
			if cmd := pressKey(m, msg); cmd != nil {
				t.Fatalf("%q produced a command in help mode", msg.String())
			}
			if m.mode != modeHelp {
				t.Fatalf("%q left help mode", msg.String())
			}
		}
		if m.cursor != 0 {
			t.Fatalf("a help-mode key moved the log's cursor to %d", m.cursor)
		}
	})

	t.Run("the help scroll keys move the overlay, not the cursor", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 24, 6
		m.setWindow(goldenWindow())
		pressKey(m, tea.KeyPressMsg{Code: '?', Text: "?"})
		y, x := m.helpVp.YOffset(), m.helpVp.XOffset()
		pressKey(m, keyMsg('j'))
		if m.helpVp.YOffset() <= y {
			t.Fatal("j did not scroll the help overlay")
		}
		pressKey(m, keyMsg('l'))
		if m.helpVp.XOffset() <= x {
			t.Fatal("l did not pan the help overlay")
		}
		if m.cursor != 0 || m.vp.YOffset() != 0 {
			t.Fatalf("a help-mode key moved the log: cursor %d, offset %d", m.cursor, m.vp.YOffset())
		}
		if m.mode != modeHelp {
			t.Fatal("a help scroll key left help mode")
		}
	})

	t.Run("pan is inert in log mode", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(goldenWindow())
		for _, msg := range []tea.KeyPressMsg{keyMsg('h'), keyMsg('l'), keyMsg('0')} {
			if cmd := pressKey(m, msg); cmd != nil {
				t.Fatalf("%q produced a command in log mode", msg.String())
			}
		}
	})

	t.Run("movement moves the cursor in log mode", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(goldenWindow())
		pressKey(m, keyMsg('j'))
		if got, want := m.cursor, 1; got != want {
			t.Fatalf("cursor after j = %d, want %d", got, want)
		}
	})

	t.Run("esc is inert in log mode", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		if cmd := pressKey(m, tea.KeyPressMsg{Code: tea.KeyEsc}); cmd != nil {
			t.Fatal("esc produced a command in log mode")
		}
	})
}

// TestMarkerFollowsCursor is CR-01's regression net. The selection marker is a
// property of the *rendered frame*, and the cursor tests around it assert only
// the index: a movement lands without re-syncing the body (land updates the
// cursor and the offset; syncBody owns the gutter closure), so a gutter that
// captured the cursor's row at sync time kept the marker on the commit selected
// when the frame was last synced while `y` would copy the commit under the
// cursor. The invariant asserted here is the UI-SPEC's: exactly one row carries
// the marker, and it is the cursor's row.
func TestMarkerFollowsCursor(t *testing.T) {
	// markerRows are the frame's rows whose first cell is the marker. Nothing
	// else in the frame starts with it: the counter zone opens with `[` and the
	// gutter's blank cells and graphs are ` `/`*`/`|`.
	markerRows := func(frame string) []int {
		var marked []int
		for i, line := range strings.Split(frame, "\n") {
			if strings.HasPrefix(line, gutterMarker) {
				marked = append(marked, i)
			}
		}
		return marked
	}
	assertMarkerAt := func(t *testing.T, m *model, wantRow int) {
		t.Helper()
		got := markerRows(m.render())
		if len(got) != 1 || got[0] != wantRow {
			t.Fatalf("the marker is on rows %v, want exactly [%d]", got, wantRow)
		}
	}

	m := newTestModel(render.Profile{})
	m.width, m.height = 80, 24
	m.setWindow(goldenWindow())
	assertMarkerAt(t, m, 0)

	// One step is one commit, not one row: goldenWindow's first commit carries a
	// raccord row, so the second commit is drawn two rows down.
	pressKey(m, keyMsg('j'))
	if want := m.rows.rowForCommit(m.cursor); want != 2 {
		t.Fatalf("the fixture moved the cursor to row %d, want 2", want)
	}
	// The movement must not have gone through a body re-sync: a load request
	// calls syncBody, and a test that let one happen would pass even with the
	// bug (the gutter would be rebuilt with the new row for an unrelated
	// reason).
	if m.loading {
		t.Fatal("the movement started a load, so the marker assertion no longer proves the gutter reads the cursor")
	}
	assertMarkerAt(t, m, 2)

	// Every mutation of the cursor moves it back: the invariant holds for the
	// jump to the top as much as for the step.
	pressKey(m, keyMsg('g'))
	assertMarkerAt(t, m, 0)
}

// TestRefresh pins D-13's `r`: a fire-and-forget command whose work runs off
// the update goroutine, with the cursor anchor preserved across it.
func TestRefresh(t *testing.T) {
	t.Run("r returns a command", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(goldenWindow())
		m.anchor = "bbb2222"
		cmd := pressKey(m, tea.KeyPressMsg{Code: 'r', Text: "r"})
		if cmd == nil {
			t.Fatal("r returned no command, so the re-extract would run inline in Update")
		}
		if msg := runCmd(cmd); msg != nil {
			t.Fatalf("the refresh command must be fire-and-forget, got %v", msg)
		}
		if m.anchor != "bbb2222" {
			t.Fatalf("the refresh changed the anchor to %q", m.anchor)
		}
	})

	t.Run("r is inert in help mode", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		pressKey(m, tea.KeyPressMsg{Code: '?', Text: "?"})
		if cmd := pressKey(m, tea.KeyPressMsg{Code: 'r', Text: "r"}); cmd != nil {
			t.Fatal("r produced a command in help mode")
		}
	})
}

// TestBannerWidths pins the D-12 degraded state: a fixed literal, two
// width-keyed forms, and never the error's own text in the frame (T-02-04).
func TestBannerWidths(t *testing.T) {
	cases := []struct {
		name string
		w    int
		want string
	}{
		{"short at 30", 30, bannerShort},
		{"long at 35", 35, bannerLong},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel(render.Profile{})
			m.width, m.height = tc.w, 24
			m.setWindow(goldenWindow())
			m.Update(followErrMsg{gen: 0, err: errors.New("boom: /tmp/secret/path")})
			frame := m.render()
			rows := strings.Split(frame, "\n")
			if rows[0] != tc.want {
				t.Fatalf("banner row = %q, want %q", rows[0], tc.want)
			}
			if strings.Contains(frame, "secret") || strings.Contains(frame, "boom") {
				t.Fatalf("the underlying error reached the frame:\n%s", frame)
			}
			if !strings.Contains(frame, "aaa1111") {
				t.Fatalf("the loaded history must stay readable under the banner:\n%s", frame)
			}
		})
	}
}

// TestCursorSteps pins D-01: one `j` crosses any number of raccord rows to
// land on the next commit, and the cursor never lands on a raccord row.
func TestCursorSteps(t *testing.T) {
	build := func(t *testing.T) *model {
		t.Helper()
		m, _ := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		m.setWindow(raccordWindow()) // rows: [commit0, commit1, raccord, raccord, commit2]
		return m
	}

	t.Run("j lands on the next commit, not the next row", func(t *testing.T) {
		m := build(t)
		pressKey(m, keyMsg('j'))
		if got, want := m.cursor, 1; got != want {
			t.Fatalf("cursor after j = %d, want %d", got, want)
		}
		pressKey(m, keyMsg('j'))
		// Commit 2 sits on row 4: both raccord rows are crossed in one press.
		if got, want := m.cursor, 2; got != want {
			t.Fatalf("cursor after a second j = %d, want %d", got, want)
		}
		if got, want := m.rows.rowForCommit(m.cursor), 4; got != want {
			t.Fatalf("commit 2's row = %d, want %d", got, want)
		}
	})

	t.Run("the cursor's row is always a commit row", func(t *testing.T) {
		m := build(t)
		for i := 0; i < 4; i++ {
			pressKey(m, keyMsg('j'))
			if _, ok := m.rows.commitAtRow(m.rows.rowForCommit(m.cursor)); !ok {
				t.Fatalf("the cursor landed on a raccord row (commit %d)", m.cursor)
			}
		}
		if got, want := m.cursor, 2; got != want {
			t.Fatalf("cursor after four j presses = %d, want the last commit %d", got, want)
		}
	})

	t.Run("the viewport follows the cursor and never moves on its own", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 5 // the body band is four rows
		m.setWindow(seqWindow(10, 0))

		if got := m.vp.YOffset(); got != 0 {
			t.Fatalf("the viewport started at offset %d, want 0", got)
		}
		// Three steps stay inside the four-row band: the offset does not move.
		for i := 0; i < 3; i++ {
			pressKey(m, keyMsg('j'))
		}
		if got := m.vp.YOffset(); got != 0 {
			t.Fatalf("offset after three steps = %d, want the unchanged 0", got)
		}
		// The fourth step leaves the band: the offset moves by exactly one.
		pressKey(m, keyMsg('j'))
		if got, want := m.vp.YOffset(), 1; got != want {
			t.Fatalf("offset after the cursor left the band = %d, want %d", got, want)
		}
		if got, want := m.cursor, 4; got != want {
			t.Fatalf("cursor = %d, want %d", got, want)
		}
		row := m.rows.rowForCommit(m.cursor)
		if row < m.vp.YOffset() || row >= m.vp.YOffset()+m.vp.Height() {
			t.Fatalf("the cursor's row %d is outside the band [%d, %d)",
				row, m.vp.YOffset(), m.vp.YOffset()+m.vp.Height())
		}
	})

	t.Run("it clamps at both ends", func(t *testing.T) {
		m := build(t)
		pressKey(m, keyMsg('k'))
		if got := m.cursor; got != 0 {
			t.Fatalf("cursor after k on the top commit = %d, want 0", got)
		}
		pressKey(m, keyMsg('G'))
		pressKey(m, keyMsg('j'))
		if got := m.cursor; got != 2 {
			t.Fatalf("cursor after j on the last commit = %d, want 2", got)
		}
	})
}

// TestPageMovesByCommitCount pins commit-aware paging: a pane carrying raccord
// rows still advances by the commits it shows, not by its row count.
func TestPageMovesByCommitCount(t *testing.T) {
	build := func(t *testing.T) *model {
		t.Helper()
		m, _ := newTestModelLimit(render.Profile{}, 5)
		m.width, m.height = 80, 24 // the body band is 23 rows
		m.setWindow(seqWindow(20, 2))
		return m
	}

	t.Run("the page is the visible commit count", func(t *testing.T) {
		m := build(t)
		// Each commit draws three rows, so the 23-row band holds eight commits
		// (commit rows 0, 3, ... 21) — not 23.
		if got, want := m.pageDelta(false), 8; got != want {
			t.Fatalf("pageDelta = %d, want %d commits", got, want)
		}
		if got, want := m.pageDelta(true), 4; got != want {
			t.Fatalf("half pageDelta = %d, want %d commits", got, want)
		}
	})

	t.Run("the page keys move the cursor", func(t *testing.T) {
		m := build(t)
		pressKey(m, keyMsg('f'))
		if got, want := m.cursor, 8; got != want {
			t.Fatalf("cursor after a page down = %d, want %d", got, want)
		}
		pressKey(m, keyMsg('d'))
		if got, want := m.cursor, 12; got != want {
			t.Fatalf("cursor after a half page down = %d, want %d", got, want)
		}
		pressKey(m, keyMsg('u'))
		if got, want := m.cursor, 8; got != want {
			t.Fatalf("cursor after a half page up = %d, want %d", got, want)
		}
		pressKey(m, keyMsg('b'))
		if got, want := m.cursor, 0; got != want {
			t.Fatalf("cursor after a page up = %d, want %d", got, want)
		}
	})

	t.Run("a page larger than the region clamps to the last commit", func(t *testing.T) {
		m := build(t)
		m.setWindow(seqWindow(2, 0)) // both commits are visible in a 23-row band
		if got, want := m.pageDelta(false), 2; got != want {
			t.Fatalf("pageDelta over a two-commit region = %d, want %d", got, want)
		}
		pressKey(m, keyMsg('f'))
		if got, want := m.cursor, 1; got != want {
			t.Fatalf("cursor after a page over a two-commit region = %d, want the clamp to %d", got, want)
		}
	})
}

// TestRootReached pins the decision lock: with skip == 0 a window shorter than
// the requested budget is the root, a window exactly the budget is not, and an
// unborn repository is short.
func TestRootReached(t *testing.T) {
	newModelAt := func(t *testing.T, win log.Window) *model {
		t.Helper()
		m, _ := newTestModelLimit(render.Profile{}, 3)
		m.width, m.height = 24, 4
		m.setWindow(win)
		return m
	}

	t.Run("a short window is the root", func(t *testing.T) {
		m := newModelAt(t, seqWindow(2, 0))
		if !m.rootReached {
			t.Fatal("a two-commit window under a budget of three is the root")
		}
		if !strings.Contains(m.vp.GetContent(), endOfHistory) {
			t.Fatalf("the end-of-history row is missing:\n%s", m.vp.GetContent())
		}
	})

	t.Run("a window exactly the budget is not", func(t *testing.T) {
		m := newModelAt(t, seqWindow(3, 0))
		if m.rootReached {
			t.Fatal("a window exactly the budget must not report the root")
		}
		if strings.Contains(m.vp.GetContent(), endOfHistory) {
			t.Fatalf("the end-of-history row appeared before the root:\n%s", m.vp.GetContent())
		}
	})

	t.Run("an unborn repository is the root", func(t *testing.T) {
		m := newModelAt(t, log.Window{Commits: []log.Commit{}})
		if !m.rootReached {
			t.Fatal("an unborn repository has no history left to load")
		}
		if !strings.Contains(m.render(), emptyHeading) {
			t.Fatalf("the empty state is missing:\n%s", m.render())
		}
	})
}

// TestAutoLoadAtBottom pins D-07: reaching the last loaded commit requests
// exactly one extraction, with a strictly larger budget.
func TestAutoLoadAtBottom(t *testing.T) {
	m, spy := newTestModelLimit(render.Profile{}, 3)
	m.width, m.height = 24, 4    // the body band is three rows
	m.setWindow(seqWindow(3, 0)) // == the budget: history continues

	if m.rootReached {
		t.Fatal("a window exactly the budget is not the root")
	}
	if spy.count() != 0 {
		t.Fatalf("an arrival requested %v with nothing at the bottom", spy.budgets)
	}

	pressKey(m, keyMsg('j'))
	if spy.count() != 0 {
		t.Fatal("a step inside the region requested a load")
	}
	if cmd := pressKey(m, keyMsg('j')); cmd == nil {
		t.Fatal("landing on the last loaded commit did not start a load")
	}
	if got, want := spy.count(), 1; got != want {
		t.Fatalf("load requests = %d, want %d", got, want)
	}
	if got, want := spy.budgets[0], 6; got != want { // grownBudget(3)
		t.Fatalf("load budget = %d, want %d", got, want)
	}
	if !m.loading {
		t.Fatal("the request did not put a load in flight")
	}
}

// TestLoadInFlight pins D-07 and T-02-13: at most one load is in flight, and
// Update never blocks on the refresh it starts (a synchronous refresh would
// deadlock against the unbuffered emit channel).
func TestLoadInFlight(t *testing.T) {
	m, spy := newTestModelLimit(render.Profile{}, 3)
	m.width, m.height = 24, 4
	m.setWindow(seqWindow(3, 0))

	pressKey(m, keyMsg('G'))
	if !m.loading || spy.count() != 1 {
		t.Fatalf("G on a full window: loading = %v, requests = %d, want true and 1", m.loading, spy.count())
	}

	t.Run("a second request is a no-op", func(t *testing.T) {
		pressKey(m, keyMsg('g'))
		pressKey(m, keyMsg('G'))
		if got, want := spy.count(), 1; got != want {
			t.Fatalf("load requests while one was in flight = %d, want %d", got, want)
		}
	})

	t.Run("a resize refill is a no-op while loading", func(t *testing.T) {
		m.Update(tea.WindowSizeMsg{Width: 24, Height: 60})
		if got, want := spy.count(), 1; got != want {
			t.Fatalf("load requests after a resize while loading = %d, want %d", got, want)
		}
	})

	t.Run("Update returns without blocking", func(t *testing.T) {
		// The load is launched off the update goroutine, so this call returns
		// and the test completes; a synchronous refresh would hang here.
		done := make(chan struct{})
		go func() {
			defer close(done)
			pressKey(m, keyMsg('j'))
		}()
		<-done
	})
}

// TestResizeRefill pins D-08: a taller pane re-extracts to fill itself with no
// key press, and exactly one extraction is requested.
func TestResizeRefill(t *testing.T) {
	m, spy := newTestModelLimit(render.Profile{}, 4)
	m.width, m.height = 80, 5 // the body band is four rows, exactly filled
	m.setWindow(seqWindow(4, 0))

	if spy.count() != 0 {
		t.Fatalf("a filled pane requested %v", spy.budgets)
	}

	m.Update(tea.WindowSizeMsg{Width: 80, Height: 60})
	if got, want := spy.count(), 1; got != want {
		t.Fatalf("load requests after the resize = %d, want %d", got, want)
	}
	// The new budget covers the 59-row pane (initialBudget(59) = 88), which is
	// larger than one growth step from 4.
	if got, want := spy.budgets[0], 88; got != want {
		t.Fatalf("resize budget = %d, want %d", got, want)
	}
	if got := spy.budgets[0]; got <= 4 {
		t.Fatalf("the resize requested a budget of %d, which is not larger than the current 4", got)
	}

	// The request itself must not queue a second one.
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 60})
	if got, want := spy.count(), 1; got != want {
		t.Fatalf("load requests after a second resize = %d, want %d", got, want)
	}
}

// TestCursorAnchor pins D-10: the cursor is anchored by commit identity across
// a window replacement, and only clamps when its commit has left the region.
func TestCursorAnchor(t *testing.T) {
	m, _ := newTestModelLimit(render.Profile{}, 100)
	m.width, m.height = 80, 24
	m.setWindow(seqWindow(3, 0))
	pressKey(m, keyMsg('j'))
	pressKey(m, keyMsg('j'))

	anchor := m.win.Commits[2].Hash
	if got := m.anchor; got != anchor {
		t.Fatalf("anchor = %q, want the cursor's commit %q", got, anchor)
	}

	t.Run("the anchor survives two commits arriving at the head", func(t *testing.T) {
		m.Update(windowMsg{gen: 0, win: prependWindow(seqWindow(3, 0), 2)})
		if got, want := m.cursor, 4; got != want {
			t.Fatalf("cursor after an arrival = %d, want the anchored commit at %d", got, want)
		}
		if got := m.hashAt(m.cursor); got != anchor {
			t.Fatalf("the cursor moved to %q, want the anchored %q", got, anchor)
		}
	})

	t.Run("a commit that left the region clamps", func(t *testing.T) {
		m.Update(windowMsg{gen: 0, win: seqWindow(2, 0)})
		if got, want := m.cursor, 1; got != want {
			t.Fatalf("cursor after the region shrank = %d, want the clamp to %d", got, want)
		}
		if got := m.anchor; got != m.hashAt(m.cursor) {
			t.Fatalf("anchor = %q, want the cursor's new commit %q", got, m.hashAt(m.cursor))
		}
		if m.cursor < 0 || m.cursor >= m.rows.commits() {
			t.Fatalf("cursor %d is outside the region (%d commits)", m.cursor, m.rows.commits())
		}
	})
}

// TestPrependGrowth pins D-09/D-10: a window that arrives with N new leading
// commits raises the budget by N and re-extracts, so the previously-loaded
// bottom commit is still loaded.
func TestPrependGrowth(t *testing.T) {
	base := seqWindow(3, 0)
	full := prependWindow(base, 2) // new0, new1, h0000, h0001, h0002

	m, spy := newTestModelLimit(render.Profile{}, 3)
	m.width, m.height = 24, 4
	m.setWindow(base)
	bottom := m.win.Commits[2].Hash // h0002, the bottom-most loaded commit

	// Two commits land at the head and the limit-3 extraction returns three
	// commits again: the region must grow by two.
	m.Update(windowMsg{gen: 0, win: headWindow(full, 3)})
	if got, want := m.budget, 5; got != want {
		t.Fatalf("budget after a two-commit prepend = %d, want %d", got, want)
	}
	if spy.count() != 1 || spy.budgets[0] != 5 {
		t.Fatalf("load requests = %v, want exactly one at 5", spy.budgets)
	}

	// The re-extraction at the new budget brings the old bottom commit back.
	m.Update(windowMsg{gen: 0, win: full})
	if _, ok := reanchor(bottom, m.win.Commits); !ok {
		t.Fatalf("the previously-loaded bottom commit %q left the region", bottom)
	}
	if got, want := m.rows.commits(), 5; got != want {
		t.Fatalf("region commits = %d, want %d", got, want)
	}
}

// TestHeadJump pins `H`: HEAD's commit when the extraction resolved it, the
// top plus the footer state when it did not, and nothing at all when HEAD is
// unborn.
func TestHeadJump(t *testing.T) {
	t.Run("HEAD loaded", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		m.setWindow(seqWindow(3, 0))
		pressKey(m, keyMsg('j'))
		pressKey(m, keyMsg('j'))
		pressKey(m, keyMsg('H'))
		if got, want := m.cursor, 0; got != want {
			t.Fatalf("cursor after H = %d, want HEAD at %d", got, want)
		}
		if m.state != "" {
			t.Fatalf("H on a loaded HEAD set the footer state to %q", m.state)
		}
	})

	t.Run("HEAD not loaded", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		win := seqWindow(3, 0)
		missing := "ffffffffffffffffffffffffffffffffffffffff"
		win.Head = &missing
		m.setWindow(win)
		pressKey(m, keyMsg('j'))
		pressKey(m, keyMsg('H'))

		if got, want := m.cursor, 0; got != want {
			t.Fatalf("cursor after H = %d, want the top %d", got, want)
		}
		if got, want := m.state, headNotLoaded; got != want {
			t.Fatalf("footer state = %q, want %q", got, want)
		}
		// The 80-cell footer spends 52 cells on the ladder's widest rung (which
		// now carries the switch, D-08) and 9 on the counter, so the state
		// tail-truncates into the 15 cells between them — the state zone is what
		// gives way, never the counter or the hints.
		if want := truncateCells(headNotLoaded, 15); !strings.Contains(m.render(), want) {
			t.Fatalf("the footer does not show the truncated state %q:\n%s", want, m.render())
		}

		// The next movement clears it (D-14's quiet default).
		pressKey(m, keyMsg('j'))
		if m.state != "" {
			t.Fatalf("the state survived a movement: %q", m.state)
		}
	})

	t.Run("unborn HEAD is a no-op", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 100)
		m.width, m.height = 80, 24
		m.setWindow(log.Window{Commits: []log.Commit{}})
		if cmd := pressKey(m, keyMsg('H')); cmd != nil {
			t.Fatal("H in an unborn repository produced a command")
		}
		if m.cursor != 0 || m.state != "" {
			t.Fatalf("H in an unborn repository moved the cursor to %d and set the state to %q", m.cursor, m.state)
		}
	})
}

// TestClearCounter pins LOG-08's clearing rule on the movement route: returning
// to the top by stepping clears the counter, so a non-zero counter always
// implies a non-zero offset no matter which key produced the state.
func TestClearCounter(t *testing.T) {
	t.Run("stepping back to the top clears it", func(t *testing.T) {
		m := frozenWithNew(t)
		// The arrival prepended two commits, so the anchored cursor sits at
		// index 5 on its way to the top.
		for i := 0; i < 5; i++ {
			pressKey(m, keyMsg('k'))
		}
		if m.cursor != 0 || m.vp.YOffset() != 0 {
			t.Fatalf("after stepping back: cursor %d offset %d, want 0/0", m.cursor, m.vp.YOffset())
		}
		if m.newCount != 0 {
			t.Fatalf("the counter survived the return to the top: %d", m.newCount)
		}
	})

	t.Run("no key sequence leaves a non-zero counter at offset 0", func(t *testing.T) {
		m := frozenWithNew(t)
		for i, key := range []rune{'k', 'k', 'k', 'g', 'j', 'G', '0'} {
			pressKey(m, keyMsg(key))
			if m.newCount != 0 && atTop(m.vp.YOffset()) {
				t.Fatalf("step %d (%q) left counter %d at offset %d", i, key, m.newCount, m.vp.YOffset())
			}
		}
	})

	t.Run("moving away from the top keeps it", func(t *testing.T) {
		m := frozenWithNew(t)
		pressKey(m, keyMsg('G'))
		if m.newCount != 2 {
			t.Fatalf("the counter dropped to %d after moving away from the top", m.newCount)
		}
	})
}

// TestStatusRow pins the trailing status row: the accent loading label plus a
// spinner frame while a load is in flight, the dim end-of-history literal once
// the root is loaded, and absent otherwise. It is content, not a reserved
// band: when it appears it adds one line to the region.
func TestStatusRow(t *testing.T) {
	t.Run("loading while a load is in flight", func(t *testing.T) {
		m, spy := newTestModelLimit(render.Profile{}, 3)
		m.width, m.height = 24, 4
		m.setWindow(seqWindow(3, 0))
		pressKey(m, keyMsg('G'))
		if spy.count() != 1 || !m.loading {
			t.Fatalf("the load did not start (requests %v, loading %v)", spy.budgets, m.loading)
		}

		content := m.vp.GetContent()
		if !strings.Contains(content, loadingLabel) {
			t.Fatalf("the loading row is missing:\n%s", content)
		}
		if !strings.Contains(content, m.spin.View()) {
			t.Fatalf("the spinner frame is missing from the loading row:\n%s", content)
		}
		if strings.Contains(content, endOfHistory) {
			t.Fatalf("the end-of-history row appeared while loading:\n%s", content)
		}
		if got, want := len(strings.Split(content, "\n")), 4; got != want {
			t.Fatalf("content lines = %d, want the three commits plus the status row (%d)", got, want)
		}
	})

	t.Run("end of history once the root is loaded", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 3)
		m.width, m.height = 24, 4
		m.setWindow(seqWindow(2, 0))

		content := m.vp.GetContent()
		if !strings.Contains(content, endOfHistory) {
			t.Fatalf("the end-of-history row is missing:\n%s", content)
		}
		if strings.Contains(content, loadingLabel) {
			t.Fatalf("the loading row survived the arrival:\n%s", content)
		}
	})

	t.Run("absent while more history exists", func(t *testing.T) {
		m, _ := newTestModelLimit(render.Profile{}, 3)
		m.width, m.height = 24, 4
		m.setWindow(seqWindow(3, 0)) // == the budget, nothing in flight

		content := m.vp.GetContent()
		if strings.Contains(content, loadingLabel) || strings.Contains(content, endOfHistory) {
			t.Fatalf("a status row appeared with more history to load:\n%s", content)
		}
		if got, want := len(strings.Split(content, "\n")), 3; got != want {
			t.Fatalf("content lines = %d, want the three commit rows only (%d)", got, want)
		}
	})
}

// TestSpinner pins the UI-SPEC's wake-up rule: the tick chain is armed when a
// load begins, advances the frame while the load is in flight, and is never
// re-armed once the load has landed — an idle view produces no wake-up.
func TestSpinner(t *testing.T) {
	m, _ := newTestModelLimit(render.Profile{}, 3)
	m.width, m.height = 24, 4
	m.setWindow(seqWindow(3, 0))

	cmd := pressKey(m, keyMsg('G'))
	if cmd == nil {
		t.Fatal("the load did not arm the spinner tick chain")
	}
	if _, ok := runCmd(cmd).(spinner.TickMsg); !ok {
		t.Fatalf("the load's command is not a spinner tick: %T", runCmd(cmd))
	}

	before := m.spin.View()
	if _, tick := m.Update(spinner.TickMsg{}); tick == nil {
		t.Fatal("a tick while loading did not re-arm the chain")
	}
	if m.spin.View() == before {
		t.Fatalf("the spinner frame did not advance: %q", m.spin.View())
	}

	// The load lands: the tick chain must die with it.
	m.Update(windowMsg{gen: 0, win: seqWindow(6, 0)})
	if m.loading {
		t.Fatal("the arrival did not clear the load")
	}
	if strings.Contains(m.vp.GetContent(), loadingLabel) {
		t.Fatalf("the loading row survived the arrival:\n%s", m.vp.GetContent())
	}
	if _, tick := m.Update(spinner.TickMsg{}); tick != nil {
		t.Fatal("an idle view re-armed the spinner tick chain")
	}
}

// panModel builds a model at (width, height) holding the golden window, whose
// longest content line overflows every supported pane width — so `M` has a
// non-zero value and every pan assertion has room to move.
func panModel(t *testing.T, width, height int) *model {
	t.Helper()
	m := newTestModel(render.Profile{})
	m.width, m.height = width, height
	m.setWindow(goldenWindow())
	if m.maxXOffset <= 0 {
		t.Fatalf("the fixture does not overflow a %d-cell pane: M = %d", width, m.maxXOffset)
	}
	return m
}

// TestPanKeys pins the LOG-05/LOG-06 key contract: `l`/`right` and `h`/`left`
// move the body by exactly the four-cell step and clamp at the two ends, `0`
// resets the offset, and no pan touches the cursor, the anchor or the vertical
// offset — horizontal motion is the body's alone (D-11, Pitfall 8).
func TestPanKeys(t *testing.T) {
	t.Run("one press is the four-cell step, and only the body moves", func(t *testing.T) {
		m := panModel(t, 80, 24)
		cursor, anchor, yoff := m.cursor, m.anchor, m.vp.YOffset()

		m.Update(keyMsg('l'))
		if got := m.vp.XOffset(); got != panStep {
			t.Fatalf("one `l` moved the body to %d, want the %d-cell step", got, panStep)
		}
		m.Update(keyMsg('l'))
		if got := m.vp.XOffset(); got != 2*panStep {
			t.Fatalf("two `l` moved the body to %d, want %d", got, 2*panStep)
		}
		m.Update(keyMsg('h'))
		if got := m.vp.XOffset(); got != panStep {
			t.Fatalf("one `h` moved the body to %d, want %d", got, panStep)
		}
		m.Update(keyMsg('0'))
		if got := m.vp.XOffset(); got != 0 {
			t.Fatalf("`0` left the body at %d, want the reset 0", got)
		}

		if m.cursor != cursor || m.anchor != anchor || m.vp.YOffset() != yoff {
			t.Fatalf("a pan moved the cursor (%d), the anchor (%q) or the vertical offset (%d)",
				m.cursor, m.anchor, m.vp.YOffset())
		}
	})

	t.Run("the arrows are the same binding", func(t *testing.T) {
		m := panModel(t, 80, 24)
		m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
		if got := m.vp.XOffset(); got != panStep {
			t.Fatalf("`right` moved the body to %d, want %d", got, panStep)
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
		if got := m.vp.XOffset(); got != 0 {
			t.Fatalf("`left` left the body at %d, want 0", got)
		}
	})

	t.Run("the two ends clamp", func(t *testing.T) {
		m := panModel(t, 24, 6)
		// A long run right stops exactly at M, not one step past it.
		for i := 0; i < 200; i++ {
			m.Update(keyMsg('l'))
		}
		if got, want := m.vp.XOffset(), m.maxXOffset; got != want {
			t.Fatalf("the pan stopped at %d, want the region's maximum %d", got, want)
		}
		if m.vp.XOffset()%panStep == 0 {
			// The maximum is not required to be a multiple of the step; when it
			// is, one more press must not move past it.
			m.Update(keyMsg('l'))
			if got := m.vp.XOffset(); got != m.maxXOffset {
				t.Fatalf("a press at the maximum moved the body to %d", got)
			}
		}
		for i := 0; i < 200; i++ {
			m.Update(keyMsg('h'))
		}
		if got := m.vp.XOffset(); got != 0 {
			t.Fatalf("the pan left the body at %d, want 0", got)
		}
	})
}

// TestPanCounter pins the footer's `[<]N/M[>]` arithmetic: N is the offset the
// viewport reports, M is the offset the pan actually reaches, and the edge cells
// appear only at the ends they describe — with the field's width constant, so it
// never jitters (LOG-06).
func TestPanCounter(t *testing.T) {
	t.Run("N and M track the pan at every step", func(t *testing.T) {
		m := panModel(t, 80, 24)
		digits := len(strconv.Itoa(m.maxXOffset))
		wantW := 7 + 2*digits // [c]N/M[c], N right-aligned to M
		for {
			zone := m.counterZone()
			if w := lipgloss.Width(zone); w != wantW {
				t.Fatalf("the counter field measured %d cells, want the constant %d: %q", w, wantW, zone)
			}
			n, max := m.vp.XOffset(), m.maxXOffset
			// The edge cells are the pan's own ends and nothing else, and the
			// numbers are the offset and the region's overflow.
			less, more := " ", " "
			if n > 0 {
				less = "<"
			}
			if n < max {
				more = ">"
			}
			want := "[" + less + "]" + fmt.Sprintf("%*d", digits, n) + "/" + strconv.Itoa(max) + "[" + more + "]"
			if zone != want {
				t.Fatalf("counter = %q, want %q", zone, want)
			}
			before := n
			m.Update(keyMsg('l'))
			if m.vp.XOffset() == before {
				break
			}
		}
		if m.vp.XOffset() != m.maxXOffset {
			t.Fatalf("the counter's M = %d but the pan stopped at %d", m.maxXOffset, m.vp.XOffset())
		}
	})

	t.Run("the edge cells never change the footer's width", func(t *testing.T) {
		m := panModel(t, 80, 24)
		atRest, footerAtRest := m.counterZone(), m.footer()
		for i := 0; i < 200; i++ {
			m.Update(keyMsg('l'))
		}
		atEnd, footerAtEnd := m.counterZone(), m.footer()

		if w, want := lipgloss.Width(atRest), lipgloss.Width(atEnd); w != want {
			t.Fatalf("the counter's width changed across the pan: %d vs %d (%q / %q)", w, want, atRest, atEnd)
		}
		if w, want := lipgloss.Width(footerAtRest), lipgloss.Width(footerAtEnd); w != want {
			t.Fatalf("the footer's width changed across the pan: %d vs %d (%q / %q)",
				w, want, footerAtRest, footerAtEnd)
		}
		if atRest[1] != ' ' || atEnd[1] != '<' {
			t.Fatalf("the `<` cell: at rest %q, at the end %q", atRest, atEnd)
		}
		if atRest[len(atRest)-2] != '>' || atEnd[len(atEnd)-2] != ' ' {
			t.Fatalf("the `>` cell: at rest %q, at the end %q", atRest, atEnd)
		}
	})

	t.Run("a region that fits reports no overflow", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(seqWindow(1, 0))
		if m.maxXOffset != 0 {
			t.Fatalf("a short region reported an overflow of %d", m.maxXOffset)
		}
		if got, want := m.counterZone(), "[ ]0/0[ ]"; got != want {
			t.Fatalf("counterZone = %q, want %q", got, want)
		}
		if strings.ContainsAny(m.counterZone(), "<>") {
			t.Fatalf("a fitting region still drew an edge marker: %q", m.counterZone())
		}
		// No edge cell, and no pan: the body cannot move.
		m.Update(keyMsg('l'))
		if got := m.vp.XOffset(); got != 0 {
			t.Fatalf("a fitting region panned to %d", got)
		}
	})
}

// TestTierBoundary pins LOG-07's 45-cell boundary with one window at two widths:
// the same rows render the full form at 45 and the compact form at 44, the
// gutter's width is identical for the same graph content, and a tier change
// re-clamps the pan against the content it produced.
func TestTierBoundary(t *testing.T) {
	at := func(width, height int) *model {
		t.Helper()
		m := newTestModel(render.Profile{})
		m.width, m.height = width, height
		m.setWindow(tierWindow())
		return m
	}

	t.Run("the width decides the tier, not the content's fit", func(t *testing.T) {
		full, compact := at(tierFullWidth, 24), at(tierFullWidth-1, 24)
		if full.rowsTier != tierFull {
			t.Fatalf("a %d-cell pane built the %v tier", tierFullWidth, full.rowsTier)
		}
		if compact.rowsTier != tierCompact {
			t.Fatalf("a %d-cell pane built the %v tier", tierFullWidth-1, compact.rowsTier)
		}
		// The full row carries the label and the author...
		fullRow := full.rows.rows[0].text
		if !strings.Contains(fullRow, "(2 hours ago)") || !strings.Contains(fullRow, "- Ada") {
			t.Fatalf("the full tier lost the label or the author: %q", fullRow)
		}
		// ...and it still would at 44 cells: the compact form at 44 is chosen
		// by the width, not forced by an overflow. That is what makes the
		// boundary a design decision rather than a truncation.
		body44 := (tierFullWidth - 1) - gutterWidth(tierFullWidth-1, graphTextWidth(full.rows.rows))
		if w := ansi.StringWidth(fullRow); w > body44 {
			t.Fatalf("the fixture's full row (%d cells) would not fit a %d-cell body", w, body44)
		}
		compactRow := compact.rows.rows[0].text
		if !strings.Contains(compactRow, "aaa1111") || !strings.Contains(compactRow, "wire tui") {
			t.Fatalf("the compact tier lost the hash or the subject: %q", compactRow)
		}
		if strings.Contains(compactRow, "ago)") || strings.Contains(compactRow, "- Ada") {
			t.Fatalf("the compact tier kept a full-tier field: %q", compactRow)
		}
	})

	t.Run("the gutter is the same width for the same graph", func(t *testing.T) {
		full, compact := at(tierFullWidth, 24), at(tierFullWidth-1, 24)
		gwFull := gutterWidth(full.vp.Width(), graphTextWidth(full.rows.rows))
		gwCompact := gutterWidth(compact.vp.Width(), graphTextWidth(compact.rows.rows))
		if gwFull != gwCompact {
			t.Fatalf("the gutter measured %d cells at %d and %d at %d",
				gwFull, tierFullWidth, gwCompact, tierFullWidth-1)
		}
	})

	t.Run("a resize re-clamps the pan against the new ceiling", func(t *testing.T) {
		// A 45-cell pane holding a long window: pan to the end, then widen the
		// pane. The row text is unchanged (full tier at both widths), so the
		// ceiling drops by exactly the cells the pane gained and the offset must
		// come back with it — a body panned past the end of its own content
		// would report a lie in the counter.
		m := newTestModel(render.Profile{})
		m.width, m.height = tierFullWidth, 24
		m.setWindow(goldenWindow())
		for i := 0; i < 200; i++ {
			m.Update(keyMsg('l'))
		}
		atEnd := m.vp.XOffset()
		if atEnd == 0 {
			t.Fatal("the fixture never panned at 45 cells")
		}
		const grown = 80 - tierFullWidth
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		if want := atEnd - grown; m.maxXOffset != want {
			t.Fatalf("the ceiling after the resize = %d, want %d", m.maxXOffset, want)
		}
		if got := m.vp.XOffset(); got != m.maxXOffset {
			t.Fatalf("the offset after the resize = %d, want the clamped ceiling %d", got, m.maxXOffset)
		}
	})
}

// TestGutterPinned is LOG-05's pan proof at the frame level: the gutter columns
// of every rendered row are byte-identical at rest and at the maximum offset,
// while the body's columns differ — the graph, the raccord lanes and the marker
// do not move when the body pans.
func TestGutterPinned(t *testing.T) {
	for _, size := range []struct{ w, h int }{{24, 6}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.w, size.h), func(t *testing.T) {
			m := panModel(t, size.w, size.h)
			gw := gutterWidth(m.vp.Width(), graphTextWidth(m.rows.rows))
			if gw < 1 {
				t.Fatalf("the gutter measured %d cells", gw)
			}
			columns := func() (gutter, body []string) {
				lines := strings.Split(m.vp.View(), "\n")
				gutter = make([]string, len(lines))
				body = make([]string, len(lines))
				for i, line := range lines {
					gutter[i] = ansi.Cut(line, 0, gw)
					body[i] = ansi.Cut(line, gw, gw+m.vp.Width())
				}
				return gutter, body
			}

			gutterAtRest, bodyAtRest := columns()
			for i := 0; i < 200; i++ {
				m.Update(keyMsg('l'))
			}
			pan := m.vp.XOffset()
			if pan == 0 {
				t.Fatal("the fixture never panned")
			}
			gutterAtMax, bodyAtMax := columns()

			for i := range gutterAtRest {
				if gutterAtMax[i] != gutterAtRest[i] {
					t.Fatalf("row %d's gutter moved with the pan:\n at rest %q\n at max   %q",
						i, gutterAtRest[i], gutterAtMax[i])
				}
			}
			same := true
			for i := range bodyAtRest {
				if bodyAtMax[i] != bodyAtRest[i] {
					same = false
				}
			}
			if same {
				t.Fatalf("the body did not pan at all:\n%s", strings.Join(bodyAtMax, "\n"))
			}
			// The marker is a gutter property: the cursor's row carries it at
			// every offset, and only that row does.
			for i := range gutterAtRest {
				want := " "
				if i == m.rows.rowForCommit(m.cursor) {
					want = gutterMarker
				}
				if got := stripSGR(ansi.Cut(gutterAtMax[i], 0, 1)); got != want {
					t.Fatalf("row %d's marker cell = %q at maximum pan, want %q", i, got, want)
				}
			}
		})
	}
}

// withFollower builds the model every filter test drives: a loaded window, a
// fake follower behind the handle, and no terminal. It is the state a healthy
// view is in once startup has landed.
func withFollower(t *testing.T) (*model, *fakeFollower) {
	t.Helper()
	m, _ := newTestModelLimit(render.Profile{}, 100)
	m.width, m.height = 80, 24
	m.setWindow(seqWindow(12, 0))
	live := newFakeFollower(nil)
	installFollower(m, live)
	return m, live
}

// applyFilter drives the prompt the way a user does — `/`, the query, Enter —
// and lands the traversal so the search state is over when the helper returns.
func applyFilter(t *testing.T, m *model, live *fakeFollower, query string) {
	t.Helper()
	pressKey(m, keyMsg('/'))
	m.prompt.SetValue(query)
	pressKey(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	live.waitRefresh(t)
	m.Update(windowMsg{gen: m.followGen, win: m.win})
}

// TestPrompt pins the prompt's own table: `/` opens it and every printable key
// is text (never a cursor motion, never a quit), Enter is the one trigger that
// turns the buffer into a traversal, and an empty buffer clears the filter.
func TestPrompt(t *testing.T) {
	t.Run("/ enters prompt mode and captures printable keys", func(t *testing.T) {
		m, live := withFollower(t)
		pressKey(m, keyMsg('/'))
		if m.mode != modePrompt {
			t.Fatalf("mode after / = %v, want modePrompt", m.mode)
		}
		for _, r := range []rune{'j', 'k', 'q'} {
			if cmd := pressKey(m, keyMsg(r)); cmd != nil {
				t.Fatalf("%q produced a command in prompt mode: %v", r, cmd)
			}
			if m.mode != modePrompt {
				t.Fatalf("%q left prompt mode", r)
			}
			if m.cursor != 0 {
				t.Fatalf("%q moved the cursor to %d", r, m.cursor)
			}
		}
		if got, want := m.prompt.Value(), "jkq"; got != want {
			t.Fatalf("the prompt captured %q, want %q", got, want)
		}
		if got := live.refreshCount(); got != 0 {
			t.Fatalf("typing ran %d traversals: as-you-type filtering must not exist", got)
		}
	})

	t.Run("ctrl+c quits from prompt mode", func(t *testing.T) {
		m, _ := withFollower(t)
		pressKey(m, keyMsg('/'))
		cmd := pressKey(m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
		if cmd == nil {
			t.Fatal("ctrl+c produced no command in prompt mode")
		}
		if _, ok := runCmd(cmd).(tea.QuitMsg); !ok {
			t.Fatalf("ctrl+c in prompt mode produced %T, want QuitMsg", runCmd(cmd))
		}
	})

	t.Run("Enter applies the parsed query and searches off the update goroutine", func(t *testing.T) {
		m, live := withFollower(t)
		gate := make(chan struct{})
		live.hold = gate
		defer close(gate)

		pressKey(m, keyMsg('/'))
		m.prompt.SetValue("path:internal/log fix")

		// Update must return while the traversal is parked on the other
		// goroutine: a synchronous refresh would deadlock here (the emit
		// closure sends on an unbuffered channel) and the watchdog turns that
		// deadlock into a readable failure.
		done := make(chan tea.Cmd, 1)
		go func() { done <- pressKey(m, tea.KeyPressMsg{Code: tea.KeyEnter}) }()
		var cmd tea.Cmd
		select {
		case cmd = <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Update blocked on the traversal: the search ran on the update goroutine")
		}

		if m.mode != modeLog {
			t.Fatalf("mode after Enter = %v, want modeLog", m.mode)
		}
		if !m.searching {
			t.Fatal("searching was not set before the traversal left Update")
		}
		if got, want := m.filterMarker, "path:internal/log fix"; got != want {
			t.Fatalf("marker = %q, want %q", got, want)
		}
		if q := live.lastQuery(); q == nil || q.Path != "internal/log" || q.Grep != "fix" || q.Author != "" {
			t.Fatalf("follower query = %+v, want path=internal/log grep=fix", q)
		}
		if cmd == nil {
			t.Fatal("Enter armed no command: the spinner chain was not started")
		}
		if frame := m.render(); !strings.Contains(frame, searchingLabel) {
			t.Fatalf("the first frame after Enter lacks %q:\n%s", searchingLabel, frame)
		}
		live.waitRefresh(t) // the traversal ran, on its own goroutine

		// The arrival ends the search and keeps the lens.
		m.Update(windowMsg{gen: m.followGen, win: m.win})
		if m.searching {
			t.Fatal("the arriving window did not end the search state")
		}
		if got, want := m.filterMarker, "path:internal/log fix"; got != want {
			t.Fatalf("the arrival changed the marker to %q", got)
		}
		// At 80 cells the ladder's widest rung (the one carrying the switch,
		// D-08) leaves the state zone 15 cells, so the marker shows its head and
		// the lens stays legible — the settled frame proves the filter is on.
		if want := truncateCells(filterPrefix+"path:internal/log fix", 15); !strings.Contains(m.render(), want) {
			t.Fatalf("the settled frame lacks the filter marker %q:\n%s", want, m.render())
		}
	})

	t.Run("Enter on an empty prompt clears the filter", func(t *testing.T) {
		m, live := withFollower(t)
		applyFilter(t, m, live, "path:internal/log fix")
		if m.query == nil {
			t.Fatal("the fixture never applied a filter")
		}

		refreshBefore := live.refreshCount()
		pressKey(m, keyMsg('/'))
		cmd := pressKey(m, tea.KeyPressMsg{Code: tea.KeyEnter})
		if m.query != nil || m.filterMarker != "" {
			t.Fatalf("an empty query left query=%+v marker=%q", m.query, m.filterMarker)
		}
		if q := live.lastQuery(); q != nil {
			t.Fatalf("an empty query left the follower lens at %+v", q)
		}
		if cmd == nil {
			t.Fatal("clearing the filter launched no traversal command")
		}
		live.waitRefresh(t)
		if got := live.refreshCount(); got <= refreshBefore {
			t.Fatalf("clearing the filter performed no traversal (refreshes %d, was %d)", got, refreshBefore)
		}
	})
}

// TestFilterMarker pins the footer's live-lens marker: the applied query is
// visible while a filter is on, it is truncated before the counter or `? help`
// ever are, and the row never exceeds the pane.
func TestFilterMarker(t *testing.T) {
	const long = "path:internal/log/dir/with/a/long/path fix"

	t.Run("the applied query is the marker", func(t *testing.T) {
		m, live := withFollower(t)
		applyFilter(t, m, live, long)
		frame := m.render()
		// The marker is fitted twice on purpose: fitMarker bounds it to the
		// state zone's budget, then footerZones' own zone algebra (02-04) re-cuts
		// it into whatever the widest surviving hint ladder leaves. Since D-08
		// that widest rung carries the switch, so 15 cells remain at 80 and the
		// surviving head is the prefix plus the query's first characters. What
		// must survive is the prefix and the head, so the view never looks
		// unfiltered.
		if want := truncateCells(filterPrefix+long, 15); !strings.Contains(frame, want) {
			t.Fatalf("the frame lacks the marker's head %q:\n%s", want, frame)
		}
		if !strings.Contains(frame, "? help") {
			t.Fatalf("the marker cost `? help`:\n%s", frame)
		}
	})

	t.Run("the marker renders in the accent", func(t *testing.T) {
		m, live := withFollower(t)
		m.profile = render.Profile{Enabled: true}
		applyFilter(t, m, live, "fix")

		want := render.SGRBoldYellow + filterPrefix + "fix" + render.SGRReset
		if frame := m.render(); !strings.Contains(frame, want) {
			t.Fatalf("the marker is not in the accent %q:\n%q", want, frame)
		}
	})

	t.Run("a long marker truncates before the counter or ? help", func(t *testing.T) {
		m, live := withFollower(t)
		applyFilter(t, m, live, long)

		for _, width := range []int{24, 40} {
			m.width = width
			m.syncBody()
			frame := m.render()
			rows := strings.Split(frame, "\n")
			row := rows[len(rows)-1]
			if !strings.HasPrefix(row, "[") {
				t.Fatalf("at %d cells the counter zone is gone: %q", width, row)
			}
			if !strings.Contains(row, "? help") {
				t.Fatalf("at %d cells `? help` was dropped: %q", width, row)
			}
			if w := ansi.StringWidth(row); w != width {
				t.Fatalf("at %d cells the footer measured %d: %q", width, w, row)
			}
			if width == 24 && strings.Contains(row, "internal/log") {
				t.Fatalf("at 24 cells the marker was not truncated: %q", row)
			}
		}

		m.width = 24
		m.syncBody()
		if row := lastRow(m.render()); !strings.Contains(row, ellipsis) {
			t.Fatalf("the truncated marker carries no ellipsis at 24 cells: %q", row)
		}
	})
}

// TestZeroMatch pins LOG-10's zero-match state: a filtered window with no
// matching commits is a state with its own copy — never the unfiltered empty
// state — and the marker stays so the view never looks unfiltered.
func TestZeroMatch(t *testing.T) {
	t.Run("a filtered empty window renders its own state", func(t *testing.T) {
		m, _ := withFollower(t)
		spec := ParseQuery("path:internal/log fix")
		m.applyQuery(&spec)
		m.setWindow(log.Window{Commits: []log.Commit{}})

		frame := m.render()
		if !strings.Contains(frame, zeroMatchHeading) {
			t.Fatalf("the zero-match frame lacks %q:\n%s", zeroMatchHeading, frame)
		}
		if !strings.Contains(frame, zeroMatchHint) {
			t.Fatalf("the zero-match frame lacks the hint %q:\n%s", zeroMatchHint, frame)
		}
		if strings.Contains(frame, emptyHeading) {
			t.Fatalf("the zero-match frame rendered the unfiltered empty state:\n%s", frame)
		}
		if !strings.Contains(frame, filterPrefix) {
			t.Fatalf("the zero-match frame lost its filter marker:\n%s", frame)
		}
	})

	t.Run("an unfiltered empty window keeps the empty state", func(t *testing.T) {
		m, _ := withFollower(t)
		m.setWindow(log.Window{Commits: []log.Commit{}})
		frame := m.render()
		if !strings.Contains(frame, emptyHeading) {
			t.Fatalf("the empty frame lacks %q:\n%s", emptyHeading, frame)
		}
		if strings.Contains(frame, zeroMatchHeading) {
			t.Fatalf("the unfiltered empty frame rendered the zero-match state:\n%s", frame)
		}
	})
}

// TestEscSemantics pins the decision lock's two Esc meanings: in prompt mode
// Esc cancels the edit and the applied filter survives; in log mode Esc clears
// the filter, its marker and the follower's lens, and re-runs the traversal.
func TestEscSemantics(t *testing.T) {
	esc := tea.KeyPressMsg{Code: tea.KeyEsc}

	t.Run("prompt Esc keeps the applied filter", func(t *testing.T) {
		m, live := withFollower(t)
		applyFilter(t, m, live, "path:internal/log fix")
		refreshes := live.refreshCount()

		pressKey(m, keyMsg('/'))
		m.prompt.SetValue("author:ada")
		pressKey(m, esc)

		if m.mode != modeLog {
			t.Fatalf("mode after prompt Esc = %v, want modeLog", m.mode)
		}
		if m.prompt.Value() != "" {
			t.Fatalf("prompt Esc kept the abandoned edit %q", m.prompt.Value())
		}
		if got, want := m.filterMarker, "path:internal/log fix"; got != want {
			t.Fatalf("prompt Esc changed the marker to %q, want %q", got, want)
		}
		if q := live.lastQuery(); q == nil || q.Path != "internal/log" {
			t.Fatalf("prompt Esc changed the follower lens: %+v", q)
		}
		if got := live.refreshCount(); got != refreshes {
			t.Fatalf("prompt Esc ran a traversal (%d, was %d)", got, refreshes)
		}
	})

	t.Run("log Esc clears the filter and the lens", func(t *testing.T) {
		m, live := withFollower(t)
		applyFilter(t, m, live, "path:internal/log fix")

		cmd := pressKey(m, esc)
		if m.query != nil || m.filterMarker != "" {
			t.Fatalf("log Esc left query=%+v marker=%q", m.query, m.filterMarker)
		}
		if q := live.lastQuery(); q != nil {
			t.Fatalf("log Esc left the follower lens at %+v", q)
		}
		if cmd == nil {
			t.Fatal("log Esc launched no traversal back to the unfiltered log")
		}
		live.waitRefresh(t)
		if strings.Contains(m.render(), filterPrefix) {
			t.Fatal("the marker survived log Esc in the frame")
		}
	})
}

// TestSearchInFlight pins D-04's one-traversal-per-run rule and the live-lens
// contract: a second Enter while a traversal is parked is a no-op, the
// `searching...` label is in the first frame, and the filter keeps working on
// every later refresh (the lens lives on the follower, not on the model).
func TestSearchInFlight(t *testing.T) {
	t.Run("a second Enter starts no second traversal", func(t *testing.T) {
		m, live := withFollower(t)
		gate := make(chan struct{})
		live.hold = gate
		defer close(gate)

		pressKey(m, keyMsg('/'))
		m.prompt.SetValue("fix")
		pressKey(m, tea.KeyPressMsg{Code: tea.KeyEnter})
		live.waitRefresh(t) // the first traversal ran and is parked

		pressKey(m, keyMsg('/'))
		m.prompt.SetValue("other")
		cmd := pressKey(m, tea.KeyPressMsg{Code: tea.KeyEnter})

		if cmd != nil {
			t.Fatal("the second Enter returned a command while a search was in flight")
		}
		if got, want := m.filterMarker, "fix"; got != want {
			t.Fatalf("the second Enter changed the marker to %q, want the in-flight %q", got, want)
		}
		if got := live.refreshCount(); got != 1 {
			t.Fatalf("the second Enter started another traversal: %d refreshes, want 1", got)
		}
		if frame := m.render(); !strings.Contains(frame, searchingLabel) {
			t.Fatalf("the in-flight frame lacks %q:\n%s", searchingLabel, frame)
		}
	})

	t.Run("the tick chain dies with the search", func(t *testing.T) {
		m, live := withFollower(t)
		pressKey(m, keyMsg('/'))
		m.prompt.SetValue("fix")
		cmd := pressKey(m, tea.KeyPressMsg{Code: tea.KeyEnter})
		if cmd == nil {
			t.Fatal("the search did not arm the spinner tick chain")
		}
		if _, ok := runCmd(cmd).(spinner.TickMsg); !ok {
			t.Fatalf("the search's command is not a spinner tick: %T", runCmd(cmd))
		}
		if _, tick := m.Update(spinner.TickMsg{}); tick == nil {
			t.Fatal("a tick while searching did not re-arm the chain")
		}
		live.waitRefresh(t)

		m.Update(windowMsg{gen: m.followGen, win: m.win})
		if m.searching {
			t.Fatal("the arrival did not end the search")
		}
		if _, tick := m.Update(spinner.TickMsg{}); tick != nil {
			t.Fatal("a landed search re-armed the spinner tick chain")
		}
	})

	t.Run("the counter keeps counting inside a filtered view", func(t *testing.T) {
		m, live := withFollower(t)
		m.setWindow(seqWindow(40, 0)) // taller than the pane: the bottom freezes
		pressKey(m, keyMsg('G'))
		if atTop(m.vp.YOffset()) {
			t.Fatal("the fixture never left the top")
		}
		applyFilter(t, m, live, "fix")

		arrived := prependWindow(m.win, 2)
		m.Update(windowMsg{gen: m.followGen, win: arrived})

		if m.searching {
			t.Fatal("the arrival did not end the search state")
		}
		if got, want := m.newCount, 2; got != want {
			t.Fatalf("+N new inside the filtered view = %d, want %d", got, want)
		}
		if got, want := m.filterMarker, "fix"; got != want {
			t.Fatalf("the marker after a filtered arrival = %q, want %q", got, want)
		}
	})
}

// lastRow is the frame's final row — the footer, which is always last.
func lastRow(frame string) string {
	rows := strings.Split(frame, "\n")
	return rows[len(rows)-1]
}

// copyModel is the copy fixtures' model: the golden window's merge commit
// carries a real 40-character object name and its 7-character short form, so
// the test can tell the two apart; seqWindow's synthetic `h0000` hashes cannot.
func copyModel(t *testing.T) *model {
	t.Helper()
	m := newTestModel(render.Profile{})
	m.width, m.height = 80, 24
	m.setWindow(goldenWindow())
	return m
}

// TestCopyHash pins LOG-11's command: `y` emits the selected commit's full
// 40-character hash through tea.SetClipboard and shows the 7-character short
// form in the footer; with no selected commit the key is inert.
//
// The assertion is on the emitted sequence, never on delivery: OSC 52 is
// environment-dependent (tmux's allow-passthrough, terminal support) and
// unverifiable from inside the process, so the real-pane paste is the manual
// UAT item in 02-VALIDATION.md (Pitfall 3).
func TestCopyHash(t *testing.T) {
	t.Run("y emits the full hash and confirms with the short one", func(t *testing.T) {
		m := copyModel(t)
		c := m.win.Commits[0]
		if len(c.Hash) != 40 || len(c.ShortHash) != 7 {
			t.Fatalf("the fixture is not the real hash pair: %q / %q", c.Hash, c.ShortHash)
		}

		cmd := pressKey(m, keyMsg('y'))
		if cmd == nil {
			t.Fatal("y returned no command: nothing would reach the clipboard")
		}
		msg := runCmd(cmd)
		if want := runCmd(tea.SetClipboard(c.Hash)); !reflect.DeepEqual(msg, want) {
			t.Fatalf("y emitted %#v, want the clipboard message for %q", msg, c.Hash)
		}
		if got := fmt.Sprintf("%v", msg); got != c.Hash || len(got) != 40 {
			t.Fatalf("the emitted hash is %q (%d characters), want the full 40-character object name", got, len(got))
		}
		if _, tick := msg.(spinner.TickMsg); tick {
			t.Fatal("y armed a tick: the confirmation must never be timer-driven")
		}
		if got, want := m.copyConfirm, c.ShortHash; got != want {
			t.Fatalf("confirmation = %q, want the short hash %q", got, want)
		}
		// The confirmation is the state zone's own literal, so it pays the same
		// budget the filter marker does: at 80 cells the widest rung (52 with the
		// switch's `tab OpenGSD-core`, 260916-vj2) leaves 13 cells beside this
		// frame's 11-cell counter, and the 14-cell confirmation truncates into
		// them — the whole short hash no longer fits at this width.
		if want := truncateCells(copiedPrefix+c.ShortHash, 13); !strings.Contains(m.render(), want) {
			t.Fatalf("the frame lacks the confirmation %q:\n%s", want, m.render())
		}
	})

	t.Run("the confirmation renders in the accent", func(t *testing.T) {
		m := newTestModel(render.Profile{Enabled: true})
		m.width, m.height = 80, 24
		m.setWindow(goldenWindow())
		c := m.win.Commits[0]
		pressKey(m, keyMsg('y'))

		// Same measurement as the subtest above, with the accent style on: the
		// marker is cut ANSI-aware, so the reset closes the styled head before the
		// ellipsis rather than being severed.
		want := truncateCells(m.stateStyle(copiedPrefix+c.ShortHash), 13)
		if frame := m.render(); !strings.Contains(frame, want) {
			t.Fatalf("the frame lacks the accent confirmation %q:\n%q", want, frame)
		}
	})

	t.Run("y is inert without a selected commit", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(log.Window{Commits: []log.Commit{}})

		if cmd := pressKey(m, keyMsg('y')); cmd != nil {
			t.Fatalf("y on an empty window produced %T", cmd)
		}
		if m.copyConfirm != "" {
			t.Fatalf("y on an empty window confirmed %q", m.copyConfirm)
		}
	})
}

// TestCopyCleared pins the confirmation's lifetime: the next keypress and every
// state change clear it, and nothing else does — in particular no timer, so a
// confirmation survives an arbitrarily long idle stretch.
func TestCopyCleared(t *testing.T) {
	copied := func(t *testing.T) *model {
		t.Helper()
		m := copyModel(t)
		if cmd := pressKey(m, keyMsg('y')); cmd == nil {
			t.Fatal("the fixture's y produced no command")
		}
		if m.copyConfirm == "" {
			t.Fatal("the fixture's y set no confirmation")
		}
		return m
	}

	t.Run("the next keypress clears it", func(t *testing.T) {
		m := copied(t)
		pressKey(m, keyMsg('j'))
		if m.copyConfirm != "" {
			t.Fatalf("the next keypress left the confirmation %q", m.copyConfirm)
		}
	})

	t.Run("a window arrival clears it", func(t *testing.T) {
		m := copied(t)
		m.Update(windowMsg{gen: m.followGen, win: m.win})
		if m.copyConfirm != "" {
			t.Fatalf("the arrival left the confirmation %q", m.copyConfirm)
		}
	})

	t.Run("a filter change clears it", func(t *testing.T) {
		m := copied(t)
		spec := ParseQuery("fix")
		m.applyQuery(&spec)
		if m.copyConfirm != "" {
			t.Fatalf("the filter change left the confirmation %q", m.copyConfirm)
		}
	})

	t.Run("a banner state change clears it", func(t *testing.T) {
		m := copied(t)
		m.Update(followErrMsg{gen: m.followGen, err: errors.New("boom")})
		if m.copyConfirm != "" {
			t.Fatalf("the degraded banner left the confirmation %q", m.copyConfirm)
		}
	})

	t.Run("a load start clears it", func(t *testing.T) {
		m := copied(t)
		m.requestLoad(m.budget + 10)
		if m.copyConfirm != "" {
			t.Fatalf("the load start left the confirmation %q", m.copyConfirm)
		}
	})

	t.Run("an idle view keeps it", func(t *testing.T) {
		m := copied(t)
		// Non-key messages only: the label tick, the spinner tick with nothing in
		// flight, and repeat renders. No clock and no timer may expire it.
		m.Update(labelTickMsg(fixedNow))
		m.Update(spinner.TickMsg{})
		m.render()
		m.render()
		if m.copyConfirm == "" {
			t.Fatal("an idle view cleared the confirmation: clearing is event-based, never timed")
		}
	})
}
