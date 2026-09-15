package tui

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lmarques/efx-next/internal/git"
	"github.com/lmarques/efx-next/internal/measured"
	"github.com/lmarques/efx-next/internal/render"
)

// plantedGitState is the git state the recap fixture renders: three modified
// paths, two untracked and one conflict, measured two minutes before the fixed
// clock the whole test package shares. The figures are chosen so the band
// exercises all three clauses at once, and so the age is stable across runs —
// it is derived from the model's own clock seam, never from time.Now.
//
// The value is planted rather than derived. The recap fixture is a copied
// `.planning/` tree with no repository around it, and the derivation itself is
// pinned by internal/git's TestStatusCounts; what the recap tests own is the
// rendering of a measured value, not its measurement.
func plantedGitState() measured.GitState {
	return measured.GitState{
		Counts:     git.StatusCounts{Modified: 3, Untracked: 2, Conflicts: 1},
		MeasuredAt: fixedNow.Add(-2 * time.Minute),
	}
}

// withMeasuredGit plants that state on a model the way a landed measuredGitMsg
// would, so a test can render the populated band without forking git.
func withMeasuredGit(m *model) *model {
	m.measured.git = plantedGitState()
	m.measured.haveGit = true
	return m
}

// TestMeasuredEpochGuard proves the two things a refresh must never do to a
// figure already on screen: overwrite a newer measurement with a superseded
// one, and blank the counts because a later traversal failed (A-05-01).
//
// Both cases are delivered as messages rather than driven through Update's
// callers, because the guard is what is under test: the message's own first
// line, on a model whose epoch the test sets, is the whole contract.
func TestMeasuredEpochGuard(t *testing.T) {
	accepted := measured.GitState{
		Counts:     git.StatusCounts{Modified: 3, Untracked: 1, Conflicts: 1},
		MeasuredAt: fixedNow.Add(-2 * time.Minute),
	}
	superseded := measured.GitState{
		Counts:     git.StatusCounts{Modified: 99},
		MeasuredAt: fixedNow.Add(-time.Hour),
	}

	t.Run("a superseded generation is dropped before it can overwrite the state", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.measured.gen = 4

		m.Update(measuredGitMsg{gen: 4, state: accepted})
		if m.measured.git != accepted {
			t.Fatalf("the accepted measurement is %+v, want %+v", m.measured.git, accepted)
		}
		if !m.measured.haveGit {
			t.Fatal("an accepted measurement did not set haveGit, so the band would never render")
		}

		// The older dispatch's result, arriving after the newer one landed: it
		// must be dropped unread, exactly as a retired follower's window is.
		m.Update(measuredGitMsg{gen: 3, state: superseded})
		if m.measured.git != accepted {
			t.Errorf("a superseded delivery overwrote the state: got %+v, want %+v", m.measured.git, accepted)
		}
		if m.measured.haveGit != true {
			t.Error("a superseded delivery cleared haveGit")
		}

		// A superseded message is dropped whole: its error must not be retained
		// either, or a refresh the user already replaced would raise a failure
		// for the current one.
		m.Update(measuredGitMsg{gen: 3, err: errors.New("git status: exit 128")})
		if m.measured.err != nil {
			t.Errorf("a superseded failure was retained: %v", m.measured.err)
		}
		if m.measured.git != accepted {
			t.Errorf("a superseded failure changed the counts: got %+v, want %+v", m.measured.git, accepted)
		}
	})

	t.Run("a failed refresh keeps the counts on screen", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.measured.gen = 2

		m.Update(measuredGitMsg{gen: 2, state: accepted})
		if m.measured.git != accepted {
			t.Fatalf("the accepted measurement is %+v, want %+v", m.measured.git, accepted)
		}

		failure := errors.New("git status --porcelain: exit 128: fatal: not a git repository")
		m.Update(measuredGitMsg{gen: 2, err: failure})

		// The figure the reader is looking at survives the failure, and it is
		// the same value: a refresh that could not run is no reason to blank a
		// count that was measured, still less to replace it with a zero that
		// would read as "clean".
		if m.measured.git != accepted {
			t.Errorf("a failed refresh changed the counts: got %+v, want %+v", m.measured.git, accepted)
		}
		if !m.measured.haveGit {
			t.Error("a failed refresh cleared haveGit, so the band would vanish")
		}
		if !errors.Is(m.measured.err, failure) {
			t.Errorf("the failure was not retained: got %v, want %v", m.measured.err, failure)
		}
	})

	t.Run("a later success clears the retained failure", func(t *testing.T) {
		m := newTestModel(render.Profile{})
		m.measured.gen = 1

		m.Update(measuredGitMsg{gen: 1, err: errors.New("git status: exit 128")})
		if m.measured.err == nil {
			t.Fatal("the failure was not retained, so this case proves nothing")
		}
		if m.measured.haveGit {
			t.Error("a first refresh that failed set haveGit, so the band would render a figure that was never measured")
		}

		m.Update(measuredGitMsg{gen: 1, state: accepted})
		if m.measured.err != nil {
			t.Errorf("a successful refresh left the failure retained: %v", m.measured.err)
		}
		if m.measured.git != accepted {
			t.Errorf("the accepted measurement is %+v, want %+v", m.measured.git, accepted)
		}
	})

	t.Run("the command emits the epoch it was dispatched with", func(t *testing.T) {
		// A directory that is not a repository: the command is hermetic — no
		// part of the developer's own working tree enters an assertion — and the
		// error path it takes is the one whose epoch must survive, so a
		// superseded failure can still be told from a live one.
		msg, ok := measuredGitCmd(context.Background(), t.TempDir(), 9)().(measuredGitMsg)
		if !ok {
			t.Fatalf("measuredGitCmd emitted %T, want a measuredGitMsg", msg)
		}
		if msg.gen != 9 {
			t.Errorf("the emitted message carries gen %d, want the dispatched 9", msg.gen)
		}
		if msg.err == nil {
			t.Error("a traversal outside a repository returned no error")
		}
		if msg.state != (measured.GitState{}) {
			t.Errorf("a failed traversal carried state %+v, want the zero value", msg.state)
		}
	})
}
