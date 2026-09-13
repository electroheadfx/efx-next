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
