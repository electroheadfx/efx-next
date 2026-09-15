package tui

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/lmarques/efx-next/internal/git"
	"github.com/lmarques/efx-next/internal/log"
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
	m.refreshMeasuredAges(m.now())
	return m
}

// plantedLocResult is the lines-of-code figure the fixtures render: seven counted
// files splitting into three figures, one path excluded by rule and one whose
// language could not be resolved, measured a minute before the fixed clock the
// whole test package shares.
//
// Every figure is distinct so a rendered line can be traced back to the field it
// came from, and both shortfall lists are non-empty so the transparency
// requirement is exercised by every frame the harness renders rather than by one
// test that remembers to plant it. Files counts the seven that were counted and
// deliberately exceeds the sum of nothing — it is the count of files, not of
// lines.
//
// The value is planted rather than derived for plantedGitState's reason: the
// recap fixture is a copied `.planning/` tree with no repository around it, and
// the walk itself is pinned by internal/measured's own tests. Commit is the fake
// hash a fixture can carry; nothing at a level above the walk compares it.
func plantedLocResult() measured.LOCResult {
	return measured.LOCResult{
		Code:    1240,
		Comment: 318,
		Blank:   96,
		Files:   7,
		Excluded: []measured.Exclusion{
			{Path: "vendor/example/thing.go", Rule: "vendor/"},
		},
		Unresolved: []string{"assets/logo.svg"},
		Failed:     []measured.Failure{},
		Partial:    []string{},
		Commit:     "c0ffee1234567890abcdef1234567890abcdef12",
		MeasuredAt: fixedNow.Add(-time.Minute),
	}
}

// withMeasuredLoc plants that figure on a model the way a landed measuredLocMsg
// would, so a test can render the populated section without walking anything.
func withMeasuredLoc(m *model) *model {
	m.measured.loc = plantedLocResult()
	m.measured.haveLoc = true
	m.refreshMeasuredAges(m.now())
	return m
}

// countingGitDerive and countingLocDerive are the two traversals as instruments:
// they answer without touching a repository and count their own calls, which is
// the only way to tell a measurement that was dispatched from one that was also
// performed.
func countingGitDerive(calls *int) gitDeriveFunc {
	return func(context.Context, string) (measured.GitState, error) {
		*calls++
		return measured.GitState{}, nil
	}
}

func countingLocDerive(calls *int) locDeriveFunc {
	return func(_ context.Context, _, commit string) (measured.LOCResult, error) {
		*calls++
		result := plantedLocResult()
		result.Commit = commit
		return result, nil
	}
}

// driveMeasured evaluates a command the way the event loop does when the command
// is a batch, delivering every message it produces. It differs from runCmdTree
// in one respect: it returns nothing, because the measured side now has two
// figures and a caller that wanted the git messages would silently drop the
// lines-of-code ones. A count is kept by the stub behind the command instead,
// which is the instrument both dispatch assertions read.
func driveMeasured(m *model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			driveMeasured(m, c)
		}
	case nil:
		// A bare goroutine launch — the planning source, the follower — delivers
		// nothing, exactly as it does under the runtime.
	default:
		m.Update(msg)
	}
}

// measuredArrival is one git event as the model sees it: the follower emits a
// window only when its fingerprint moved, and the window carries the HEAD it
// moved to.
func measuredArrival(sha string) windowMsg {
	return windowMsg{gen: 0, win: log.Window{Head: &sha, Commits: []log.Commit{}}}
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
		msg, ok := measuredGitCmd(context.Background(), t.TempDir(), 9, deriveGitState)().(measuredGitMsg)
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

// TestMeasuredLocDispatch pins the walk's schedule: dispatched when the recap
// is entered and when the commit changes, and by nothing else.
//
// Every case is counted from a stub behind the traversal rather than from the
// commands, because a command that is returned and never executed must not
// count as a measurement. The four silences matter as much as the two
// dispatches: an uncommitted edit and a label tick are the two events that fire
// constantly, and a walk riding either of them would turn the phase's
// zero-idle-cost promise into a lie no other test would catch.
func TestMeasuredLocDispatch(t *testing.T) {
	const (
		first  = "1111111111111111111111111111111111111111"
		second = "2222222222222222222222222222222222222222"
	)

	// warm is where every "nothing to do" case starts: a recap that has been
	// entered, holds a figure computed at first, and knows it is showing first.
	// The traversals are stubs, so a case reads the walk's executions and never a
	// repository.
	warm := func(t *testing.T) (*model, *int) {
		t.Helper()
		m := switchTestModel(t, 24)
		enterRecapView(t, m)
		calls := 0
		m.locDerive = countingLocDerive(&calls)
		m.measured.loc = plantedLocResult()
		m.measured.loc.Commit = first
		m.measured.haveLoc = true
		m.measured.locArmed = true
		m.measured.head, m.measured.haveHead = first, true
		return m, &calls
	}

	t.Run("entering the recap dispatches one walk and adopts its result", func(t *testing.T) {
		m := switchTestModel(t, 24)
		calls := 0
		m.locDerive = countingLocDerive(&calls)
		// The recap was entered before any window arrived, which is the one state
		// the dispatch cannot answer for itself: an empty HEAD compares unequal to
		// every held commit, so the walk runs. A resolved HEAD is the fixture's
		// stand-in for what the walk would have resolved.
		m.measured.head, m.measured.haveHead = first, true

		driveMeasured(m, pressKey(m, tabMsg()))

		if calls != 1 {
			t.Fatalf("entering the recap ran the walk %d times, want exactly 1", calls)
		}
		if !m.measured.haveLoc {
			t.Fatal("the walk's result was not adopted, so the section would render no code figure")
		}
		if m.measured.loc.Commit != first {
			t.Errorf("the adopted result is at commit %q, want %q", m.measured.loc.Commit, first)
		}
	})

	t.Run("re-entering the recap dispatches none when the commit has not changed", func(t *testing.T) {
		m, calls := warm(t)

		driveMeasured(m, pressKey(m, tabMsg())) // leave: no command at all
		driveMeasured(m, pressKey(m, tabMsg())) // re-enter

		if *calls != 0 {
			t.Errorf("re-entering the recap ran the walk %d times at an unchanged commit, want none", *calls)
		}
		if m.measured.loc.Commit != first {
			t.Errorf("the held figure is at commit %q, want it still at %q", m.measured.loc.Commit, first)
		}
	})

	t.Run("a commit change dispatches one walk and adopts the newer result", func(t *testing.T) {
		m, calls := warm(t)

		_, cmd := m.Update(measuredArrival(second))
		driveMeasured(m, cmd)

		if *calls != 1 {
			t.Fatalf("a moved HEAD ran the walk %d times, want exactly 1", *calls)
		}
		if m.measured.loc.Commit != second {
			t.Errorf("the adopted figure is at commit %q, want the new %q", m.measured.loc.Commit, second)
		}
	})

	t.Run("an uncommitted edit dispatches none", func(t *testing.T) {
		// An edit to a tracked file is a repository event the follower reports —
		// its fingerprint moved — that moves no HEAD. The model sees exactly that:
		// a window arriving at the commit it already knows. The figure is a
		// function of the commit alone (D-14), so there is nothing to recompute.
		m, calls := warm(t)

		_, cmd := m.Update(measuredArrival(first))
		driveMeasured(m, cmd)

		if *calls != 0 {
			t.Errorf("an uncommitted edit ran the walk %d times, want none", *calls)
		}
	})

	t.Run("a label tick dispatches none", func(t *testing.T) {
		m, calls := warm(t)

		_, cmd := m.Update(labelTickMsg(fixedNow))
		if cmd == nil {
			t.Error("the label tick did not re-arm, so the chain would stop")
		}
		// The re-arm is deliberately not executed: it is the 60-second ticker, and
		// invoking it would park the test rather than prove anything the count
		// below has not already stated.
		if *calls != 0 {
			t.Errorf("the label tick ran the walk %d times, want none: the ticker is label-only", *calls)
		}
	})

	t.Run("nothing is dispatched before the recap has ever been entered", func(t *testing.T) {
		m := switchTestModel(t, 24)
		calls := 0
		m.locDerive = countingLocDerive(&calls)

		_, cmd := m.Update(measuredArrival(first))
		driveMeasured(m, cmd)

		if calls != 0 {
			t.Errorf("a repository event ran the walk %d times on the log view, want none", calls)
		}
		if m.measured.locArmed {
			t.Error("a log-view event armed the walk, so the figure would be computed for a view that cannot show it")
		}
	})

	t.Run("a result computed at another commit is not adopted", func(t *testing.T) {
		m, _ := warm(t)
		held := m.measured.loc

		// The walk was dispatched correctly and finished correctly; the user
		// checked out while it ran. The epoch cannot see that, which is why the
		// message carries its commit.
		stale := plantedLocResult()
		stale.Commit = second
		stale.Code = 4242
		m.Update(measuredLocMsg{gen: m.measured.gen, commit: second, result: stale})

		if m.measured.loc.Code == 4242 {
			t.Error("a figure computed at another commit was adopted")
		}
		if !reflect.DeepEqual(m.measured.loc, held) {
			t.Errorf("a stale figure replaced the held one: got %+v, want %+v", m.measured.loc, held)
		}
	})

	t.Run("a superseded generation is dropped", func(t *testing.T) {
		m, _ := warm(t)
		held := m.measured.loc

		newer := plantedLocResult()
		newer.Commit = first
		newer.Code = 9999
		m.Update(measuredLocMsg{gen: m.measured.gen - 1, commit: first, result: newer})

		if m.measured.loc.Code == 9999 {
			t.Error("a superseded generation was adopted")
		}
		if !reflect.DeepEqual(m.measured.loc, held) {
			t.Errorf("a superseded delivery changed the held figure: got %+v, want %+v", m.measured.loc, held)
		}
	})

	t.Run("a failed walk leaves the previous figure in place", func(t *testing.T) {
		m, _ := warm(t)
		held := m.measured.loc
		failure := errors.New("cat-file --batch: exit 128: fatal: not a git repository")

		m.Update(measuredLocMsg{gen: m.measured.gen, commit: first, err: failure})

		if !reflect.DeepEqual(m.measured.loc, held) {
			t.Errorf("a failed walk changed the held figure: got %+v, want %+v", m.measured.loc, held)
		}
		if !m.measured.haveLoc {
			t.Error("a failed walk cleared haveLoc, so the section would vanish rather than keep the figure")
		}
		if !errors.Is(m.measured.locErr, failure) {
			t.Errorf("the walk's failure was not retained: got %v, want %v", m.measured.locErr, failure)
		}
	})

	t.Run("a later success clears the retained walk failure", func(t *testing.T) {
		m, _ := warm(t)
		m.Update(measuredLocMsg{gen: m.measured.gen, commit: first, err: errors.New("cat-file: exit 128")})
		if m.measured.locErr == nil {
			t.Fatal("the failure was not retained, so this case proves nothing")
		}

		fresh := plantedLocResult()
		fresh.Commit = first
		m.Update(measuredLocMsg{gen: m.measured.gen, commit: first, result: fresh})

		if m.measured.locErr != nil {
			t.Errorf("a successful walk left the failure retained: %v", m.measured.locErr)
		}
	})
}

// TestMeasuredNeverBlocksUpdate is T-05-27's proof, and the assertion the
// delivery tests cannot make: a path may return a command and also perform the
// work, and only a traversal counted at the instant Update returns can tell the
// two apart.
//
// The instrument is the traversal behind the command rather than the command
// itself. A package-level function called directly from the command closure
// cannot be counted at all, which is why the model holds both traversals as
// fields. The three facts are read in order for each figure — the command is
// returned, the stub has not been called, and executing the command calls it —
// and both figures are asserted, because a rule stated for the newer one only is
// a rule that will be forgotten for the older.
func TestMeasuredNeverBlocksUpdate(t *testing.T) {
	t.Run("the lines-of-code walk is dispatched, not performed", func(t *testing.T) {
		m := switchTestModel(t, 24)
		calls := 0
		m.locDerive = countingLocDerive(&calls)

		cmd := pressKey(m, tabMsg())

		if cmd == nil {
			t.Fatal("entering the recap returned no command, so nothing would ever be measured")
		}
		if calls != 0 {
			t.Fatalf("the walk had run %d times by the time the entry key returned", calls)
		}
		driveMeasured(m, cmd)
		if calls != 1 {
			t.Fatalf("executing the returned command ran the walk %d times, want exactly 1", calls)
		}
	})

	t.Run("the git-state traversal is dispatched, not performed", func(t *testing.T) {
		m := switchTestModel(t, 24)
		enterRecapView(t, m)
		calls := 0
		m.gitDerive = countingGitDerive(&calls)

		cmd := pressKey(m, keyMsg('r'))

		if cmd == nil {
			t.Fatal("`r` returned no command, so nothing would ever be re-measured")
		}
		if calls != 0 {
			t.Fatalf("the status traversal had run %d times by the time `r` returned", calls)
		}
		driveMeasured(m, cmd)
		if calls != 1 {
			t.Fatalf("executing the returned command ran the traversal %d times, want exactly 1", calls)
		}
	})
}

// TestRunResultStaleOnHeadChange pins D-08's freshness rule for a configured
// command: a result describes the commit it ran against, the marker is the
// derived comparison between that stamp and the HEAD the model is showing — so
// a checkout marks it the moment the new HEAD arrives, with no flag for a
// writer to remember — and the arriving commit itself re-runs nothing.
//
// The result is planted rather than run for the reason the figures are planted:
// what this test owns is the rule, not the subprocess, and TestBuildKey already
// runs a real command through the same acceptance path.
func TestRunResultStaleOnHeadChange(t *testing.T) {
	m := configuredModel(t, "build: [\"sh\", \"-c\", \"exit 0\"]\n")
	m.measured.head, m.measured.haveHead = "aaaa111", true
	m.setMeasuredRun(runBuild, measuredRunResult{
		res:  measured.Result{ExitCode: 0},
		held: true,
		head: "aaaa111",
	})
	if !m.measuredRunCurrent(runBuild) {
		t.Fatal("a result stamped at the HEAD on screen is reported stale")
	}

	// The arrival is a commit: the follower emits a window only when its
	// fingerprint moved, and the window carries the HEAD it moved to.
	gen := m.measured.runGen
	m.Update(measuredArrival("bbbb222"))
	if m.measured.head != "bbbb222" {
		t.Fatalf("head = %q, want the arrival's commit", m.measured.head)
	}
	if m.measuredRunCurrent(runBuild) {
		t.Fatal("a result from the previous commit is still presented as current")
	}
	if m.measured.running || m.measured.runGen != gen {
		t.Fatal("a commit arrival started a run")
	}
	// The held result survives the marking: a stale figure is evidence with an
	// age, not a figure to erase.
	if held := m.measuredRun(runBuild); !held.held || held.res.ExitCode != 0 {
		t.Fatalf("the marked result was erased: %+v", held)
	}

	// A run dispatched at the new commit is current again — the rule compares
	// the stamp, and it is the only thing the two facts are made of.
	m.setMeasuredRun(runBuild, measuredRunResult{
		res:  measured.Result{ExitCode: 0},
		held: true,
		head: "bbbb222",
	})
	if !m.measuredRunCurrent(runBuild) {
		t.Fatal("a result stamped at the new HEAD is reported stale")
	}
}
