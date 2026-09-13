package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/lmarques/efx-next/internal/follow"
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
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
				Hash:       "aaa111122223333444455556666777788889999a",
				ShortHash:  "aaa1111",
				Parents:    []string{"bbb2222", "ccc3333"},
				Refs:       []string{"HEAD -> main", "origin/main"},
				Subject:    "merge: wire the follower into the event loop",
				AuthorName: "Laurent Marques",
				AuthorDate: at(-2 * time.Hour),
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
	m := newModel(context.Background(), "/nonexistent/git", "/nonexistent/common", follow.Options{Limit: 100}, profile)
	m.now = func() time.Time { return fixedNow }
	m.send = func(tea.Msg) {}
	return m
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
		if !strings.Contains(frame, helpGrammarLine) {
			t.Fatalf("the overlay lacks the grammar line:\n%s", frame)
		}
		if strings.Contains(frame, "aaa1111") {
			t.Fatalf("the overlay must take the body region over:\n%s", frame)
		}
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
		m := open(t)
		m.width, m.height = 24, 4
		frame := m.render()
		rows := strings.Split(frame, "\n")
		if last := rows[len(rows)-1]; !strings.Contains(last, "? help") {
			t.Fatalf("the footer vanished in help mode: %q", last)
		}
		// The grammar line is wider than the pane and must render as-is: the
		// overlay never reflows the frame (UI-SPEC E4 long-text).
		if !strings.Contains(frame, helpGrammarLine) {
			t.Fatalf("the grammar line was reflowed:\n%s", frame)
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

// TestMode pins the precedence ladder's observable part in this plan: movement
// and pan keys are inert in help mode (Pitfall 8's one-owner rule) and in log
// mode nothing but the declared bindings acts.
func TestMode(t *testing.T) {
	inert := []tea.KeyPressMsg{
		{Code: 'j', Text: "j"},
		{Code: 'k', Text: "k"},
		{Code: 'g', Text: "g"},
		{Code: 'G', Text: "G"},
		{Code: 'h', Text: "h"},
		{Code: 'l', Text: "l"},
		{Code: '0', Text: "0"},
	}
	t.Run("movement is inert in help mode", func(t *testing.T) {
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
	})

	t.Run("movement is inert in log mode", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.width, m.height = 80, 24
		m.setWindow(goldenWindow())
		for _, msg := range inert {
			if cmd := pressKey(m, msg); cmd != nil {
				t.Fatalf("%q produced a command in log mode", msg.String())
			}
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
