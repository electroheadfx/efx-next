package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lmarques/efx-next/internal/git"
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/measured"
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

// measuredRowMatching returns the Measured section's card that carries want —
// the figure line and the clause lines beneath it, joined with line breaks — or
// false when the body holds no such row. It reads the body rather than the
// composed strings because the body is where the defect lives: a row that is
// written on the model and never reaches the report is exactly the state this
// plan repairs.
//
// The card comes back whole rather than line by line because a figure's clauses
// live on the line beneath its figure: a leg that read only the row the figure's
// text sits on would pass on half a card. A figure the walk never produced —
// the failure-only statement a failure arm composes — has no card and comes back
// as its one plain line, which is the shape the absences below are asserted on.
//
// The rows are matched by substring rather than by prefix because the two forms
// of a figure's row start differently — the measured form's card opens with the
// block's border, the failure-only form opens with the row's own indent — and
// both are the same figure's row.
func measuredRowMatching(m *model, want string) (string, bool) {
	// The rows the card is read out of: the frame's own, or — when the root folds
	// its sections into two columns at the shared threshold — their left column
	// alone. A card is drawn inside a column, and a joined row carries the
	// neighbouring section's words beside it; reading the whole row would put
	// them between the card's own lines.
	rows := m.recapBody()
	if geo, ok := m.recapColumnGeometry(); ok {
		cut := make([]recapRow, 0, len(rows))
		for _, row := range rows {
			plain := stripSGR(row.text)
			if ansi.StringWidth(plain) > geo.left {
				plain = ansi.Cut(plain, 0, geo.left)
			}
			cut = append(cut, recapRow{kind: row.kind, id: row.id, text: strings.TrimRight(plain, " ")})
		}
		rows = cut
	}
	for i, row := range rows {
		if strings.Contains(row.text, want) {
			return strings.Join(measuredCardContent(rows, i), "\n"), true
		}
	}
	return "", false
}

// measuredCardParts splits the value measuredRowMatching returns into the card's
// figure line and its clause, failing when the row is not a card: the
// figure-less statement is one plain line, and the break between the two is what
// tells the shapes apart (measuredFigureRows).
//
// The clause comes back at logical-line resolution: the lines beneath the figure
// are joined with the single space the block's wrap drops at a break, so the
// clauses are the sentence the model composed rather than the pieces the drawn
// width made of it. A card is drawn at recapCardWidth — the body in a stacked
// frame, the left column when the root folds — so the loc card's clause is one
// line at some tiers and two at others, and a gate asserting the age's place in
// the sentence would otherwise be asserting the wrap.
func measuredCardParts(t *testing.T, content, want string) (figure, clauses string) {
	t.Helper()
	figure, rest, ok := strings.Cut(content, "\n")
	if !ok {
		t.Fatalf("the row carrying %q is a plain row, want a card's figure line and its clauses: %q", want, content)
	}
	return figure, strings.Join(strings.Split(rest, "\n"), " ")
}

// epochModel is the model the retention subtests read the frame from: a recap
// that has landed a parsed fixture at its root level, so its body carries the
// Measured section the rows are read out of. The frame legs need a body that
// could carry the statement — on a model that had not entered the recap the
// section is absent entirely, and a leg asserted on it would pass by rendering
// nothing at all.
func epochModel(t *testing.T) *model {
	t.Helper()
	m := switchTestModel(t, 24)
	enterRecapView(t, m)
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
		m := epochModel(t)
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
		// The frame leg: the accepted figure is on its card and the superseded
		// failure raised no statement about it — the guard's purpose read at the
		// surface the reader actually sees.
		row, ok := measuredRowMatching(m, "git: ")
		if !ok {
			t.Fatalf("the accepted measurement left no git row behind:\n%s",
				strings.Join(rowTexts(m.recapBody()), "\n"))
		}
		if strings.Contains(row, measuredRefreshFailed) {
			t.Errorf("a superseded failure was stated on the card: %q", row)
		}
		figure, clauses := measuredCardParts(t, row, "git: ")
		if !strings.Contains(figure, "3 modified") {
			t.Errorf("the accepted counts are not on the card's figure line: %q", figure)
		}
		if !strings.Contains(clauses, measuredMarker) {
			t.Errorf("the measured card's clause line does not carry the provenance mark: %q", clauses)
		}
	})

	t.Run("a failed refresh keeps the counts on screen", func(t *testing.T) {
		m := epochModel(t)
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

		// The frame leg: retaining the counts is not the same as stating the
		// failure. The card carries the figure on its figure line, and the age of
		// the traversal that produced it with the fixed statement beside it on the
		// clause line beneath — appended, never substituted, and never in the
		// traversal's own words (A-05-20, T-05-42).
		row, ok := measuredRowMatching(m, "git: ")
		if !ok {
			t.Fatalf("a failed refresh left no git row in the body:\n%s",
				strings.Join(rowTexts(m.recapBody()), "\n"))
		}
		figure, clauses := measuredCardParts(t, row, "git: ")
		for _, want := range []string{"3 modified", "1 untracked"} {
			if !strings.Contains(figure, want) {
				t.Errorf("the retained git card's figure line lacks %q: %q", want, figure)
			}
		}
		for _, want := range []string{"2 minutes ago", measuredRefreshFailed} {
			if !strings.Contains(clauses, want) {
				t.Errorf("the retained git card's clause line lacks %q: %q", want, clauses)
			}
		}
		if at, failed := strings.Index(clauses, "2 minutes ago"), strings.Index(clauses, measuredRefreshFailed); at > failed {
			t.Errorf("the failure statement precedes the age it is appended to (A-05-20): %q", clauses)
		}
		if strings.Contains(row, failure.Error()) {
			t.Errorf("the traversal's own message reached the card: %q", row)
		}
	})

	t.Run("a later success clears the retained failure", func(t *testing.T) {
		m := epochModel(t)
		m.measured.gen = 1

		m.Update(measuredGitMsg{gen: 1, err: errors.New("git status: exit 128")})
		if m.measured.err == nil {
			t.Fatal("the failure was not retained, so this case proves nothing")
		}
		if m.measured.haveGit {
			t.Error("a first refresh that failed set haveGit, so the band would render a figure that was never measured")
		}

		// The frame leg's first half — the systematic case: nothing has ever been
		// measured, and the row still appears, stating the failure with no figure,
		// no provenance mark and no age. Silence here would be indistinguishable
		// from a section that has not loaded yet, and only one of those two states
		// is a problem the reader can act on (A-05-19).
		failureRow, ok := measuredRowMatching(m, "git: ")
		if !ok {
			t.Fatalf("a first refresh that failed left no git row in the body:\n%s",
				strings.Join(rowTexts(m.recapBody()), "\n"))
		}
		if !strings.Contains(failureRow, measuredRefreshFailed) {
			t.Errorf("the failure-only row does not state the failure: %q", failureRow)
		}
		for _, absent := range []string{measuredMarker, "ago"} {
			if strings.Contains(failureRow, absent) {
				t.Errorf("the failure-only row carries %q, which claims a measurement it does not have: %q",
					absent, failureRow)
			}
		}
		// It is one plain row, not a card: there is no figure to isolate and
		// nothing to qualify, and the block's border would draw an enclosure
		// around an absence.
		if strings.Contains(failureRow, "\n") {
			t.Errorf("the figure-less statement was drawn as a card: %q", failureRow)
		}

		m.Update(measuredGitMsg{gen: 1, state: accepted})
		if m.measured.err != nil {
			t.Errorf("a successful refresh left the failure retained: %v", m.measured.err)
		}
		if m.measured.git != accepted {
			t.Errorf("the accepted measurement is %+v, want %+v", m.measured.git, accepted)
		}

		// The second half: a success is a new fact about now, so the statement
		// goes — and the row that replaces it is the measured card, the mark on the
		// clause line beneath the figure.
		row, ok := measuredRowMatching(m, "git: ")
		if !ok {
			t.Fatal("a successful refresh left no git row behind")
		}
		if strings.Contains(row, measuredRefreshFailed) {
			t.Errorf("a successful refresh left the statement on the card: %q", row)
		}
		_, clauses := measuredCardParts(t, row, "git: ")
		if !strings.Contains(clauses, measuredMarker) {
			t.Errorf("the card a success wrote is not the measured form: %q", clauses)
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
		// The drop raises no statement: a figure the reader has left is not a
		// failure to report, and a row that said `refresh failed` here would name
		// the one case where the walk did exactly what it was asked.
		if row, ok := measuredRowMatching(m, "1,240 code"); ok && strings.Contains(row, measuredRefreshFailed) {
			t.Errorf("a dropped stale figure raised the failure statement: %q", row)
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

		// The frame leg: the card keeps the figure on its figure line, the
		// shortfall the walk recorded and the age of the walk that produced them on
		// the clause line beneath, and states the failure beside them — appended
		// after the age, never substituted for it (A-05-20).
		row, ok := measuredRowMatching(m, "1,240 code")
		if !ok {
			t.Fatalf("a failed walk left no loc row in the body:\n%s",
				strings.Join(rowTexts(m.recapBody()), "\n"))
		}
		figure, clauses := measuredCardParts(t, row, "1,240 code")
		if !strings.Contains(figure, "1,240 code") {
			t.Errorf("the retained loc card's figure line lost the figure: %q", figure)
		}
		for _, want := range []string{"1 excluded", "1 minute ago", measuredRefreshFailed} {
			if !strings.Contains(clauses, want) {
				t.Errorf("the retained loc card's clause line lacks %q: %q", want, clauses)
			}
		}
		if at, failed := strings.Index(clauses, "1 minute ago"), strings.Index(clauses, measuredRefreshFailed); at > failed {
			t.Errorf("the failure statement precedes the age it is appended to (A-05-20): %q", clauses)
		}
		if strings.Contains(row, failure.Error()) {
			t.Errorf("the walk's own message reached the card: %q", row)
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

		// The frame leg: a success is a new fact about now, so the statement goes
		// and the card that replaces it is the measured form.
		row, ok := measuredRowMatching(m, "1,240 code")
		if !ok {
			t.Fatalf("a successful walk left no loc row behind:\n%s",
				strings.Join(rowTexts(m.recapBody()), "\n"))
		}
		if strings.Contains(row, measuredRefreshFailed) {
			t.Errorf("a successful walk left the statement on the card: %q", row)
		}
		_, clauses := measuredCardParts(t, row, "1,240 code")
		if !strings.Contains(clauses, measuredMarker) {
			t.Errorf("the card a success wrote is not the measured form: %q", clauses)
		}
	})

	t.Run("a first walk that failed states itself with no figure", func(t *testing.T) {
		// The systematic case (A-05-19): nothing has ever been counted, so the
		// section's whole answer is the row that says why. It is built on a model
		// that has entered the recap, because a model that had not would carry no
		// section at all and the leg would pass by rendering nothing.
		m := epochModel(t)

		m.Update(measuredLocMsg{gen: m.measured.gen, commit: first, err: errors.New("cat-file: exit 128")})

		if m.measured.haveLoc {
			t.Fatal("a first walk that failed set haveLoc, so the row would claim a figure that was never counted")
		}
		row, ok := measuredRowMatching(m, "loc: ")
		if !ok {
			t.Fatalf("a first walk that failed left no loc row in the body:\n%s",
				strings.Join(rowTexts(m.recapBody()), "\n"))
		}
		if !strings.Contains(row, measuredRefreshFailed) {
			t.Errorf("the failure-only row does not state the failure: %q", row)
		}
		for _, absent := range []string{measuredMarker, "ago"} {
			if strings.Contains(row, absent) {
				t.Errorf("the failure-only row carries %q, which claims a measurement it does not have: %q",
					absent, row)
			}
		}
		if strings.Contains(row, "\n") {
			t.Errorf("the figure-less statement was drawn as a card: %q", row)
		}
	})

	t.Run("a shortfall and a failure are distinguishable on one row", func(t *testing.T) {
		m, _ := warm(t)

		// A walk that ran and left files out: the shortfall clause is the whole of
		// what the card's clause line says beyond the figure, and the failure
		// statement is absent — the walk did what it was asked and reported what it
		// could not count (KPI-02).
		fresh := plantedLocResult()
		fresh.Commit = first
		m.Update(measuredLocMsg{gen: m.measured.gen, commit: first, result: fresh})
		ran, ok := measuredRowMatching(m, "1,240 code")
		if !ok {
			t.Fatalf("a successful walk left no loc row in the body:\n%s",
				strings.Join(rowTexts(m.recapBody()), "\n"))
		}
		_, ranClauses := measuredCardParts(t, ran, "1,240 code")
		if !strings.Contains(ranClauses, "left out:") {
			t.Errorf("the successful walk's card dropped its shortfall: %q", ranClauses)
		}
		if strings.Contains(ran, measuredRefreshFailed) {
			t.Errorf("a walk that ran states that it failed: %q", ran)
		}

		// The same card after a walk that could not run: both facts are on its
		// clause line at once, and a reader can tell the omission from the failure.
		m.Update(measuredLocMsg{gen: m.measured.gen, commit: first, err: errors.New("cat-file: exit 128")})
		failed, ok := measuredRowMatching(m, "1,240 code")
		if !ok {
			t.Fatalf("a failed walk left no loc row in the body:\n%s",
				strings.Join(rowTexts(m.recapBody()), "\n"))
		}
		_, failedClauses := measuredCardParts(t, failed, "1,240 code")
		for _, want := range []string{"left out:", measuredRefreshFailed} {
			if !strings.Contains(failedClauses, want) {
				t.Errorf("the card after a failed walk lacks %q: %q", want, failedClauses)
			}
		}
		if failed == ran {
			t.Errorf("a failed walk changed nothing on the card: %q", failed)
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
// The three facts are asserted together at the one arrival that produces them,
// because separately each would be satisfiable by a wrong rule: the held result
// must read as no longer current, the line the section renders must carry the
// marker, and the update must have returned no command that could start a second
// run. A rule that recomputed the figure on the arrival would pass the first two
// and fail the third — and it is the third that keeps the key press the single
// authorization point (T-05-30).
//
// The key press and the acceptance are driven through Update, so the path under
// test is the path the user's press takes. The build's exit code is what proves
// the configured argv ran rather than a stub.
func TestRunResultStaleOnHeadChange(t *testing.T) {
	m := configuredModel(t, runConfig)
	m.measured.head, m.measured.haveHead = plantedRunHead, true

	cmd := pressKey(m, keyMsg('B'))
	if cmd == nil {
		t.Fatal("pressing the build key dispatched nothing")
	}
	m.Update(cmd())
	if !m.measuredRunCurrent(runBuild) {
		t.Fatal("a result stamped at the HEAD on screen is reported stale")
	}
	if line := m.measured.runRow(runBuild); strings.Contains(line, staleLabel) {
		t.Fatalf("a current result's own line already carries the marker: %q", line)
	}

	// The unchanged-HEAD counterpart first, because a marker that every arrival
	// sets is not a marker: an edit to a tracked file is a repository event the
	// follower reports and moves no HEAD, and the figure stands.
	gen := m.measured.runGen
	_, cmd = m.Update(measuredArrival(plantedRunHead))
	driveMeasured(m, cmd)
	if !m.measuredRunCurrent(runBuild) {
		t.Fatal("an arrival at the commit the run was stamped at invalidated the result")
	}
	if line := m.measured.runRow(runBuild); strings.Contains(line, staleLabel) {
		t.Fatalf("a result still at the HEAD on screen renders the marker: %q", line)
	}
	if m.measured.running || m.measured.runGen != gen {
		t.Fatal("an arrival at an unchanged HEAD dispatched a run")
	}

	// The arrival is a commit: the follower emits a window only when its
	// fingerprint moved, and the window carries the HEAD it moved to.
	_, cmd = m.Update(measuredArrival("bbbb222"))
	driveMeasured(m, cmd)
	if m.measured.head != "bbbb222" {
		t.Fatalf("head = %q, want the arrival's commit", m.measured.head)
	}
	if m.measuredRunCurrent(runBuild) {
		t.Fatal("a result from the previous commit is still presented as current")
	}
	line := m.measured.runRow(runBuild)
	if !strings.Contains(line, staleLabel) {
		t.Fatalf("the marked result's line does not render the marker: %q", line)
	}
	if m.measured.running || m.measured.runGen != gen {
		t.Fatal("a commit arrival started a run: the figure is marked, never recomputed")
	}
	// The held result survives the marking: a stale figure is evidence with an
	// age, not a figure to erase, and the marked card is still the run's own
	// count and rule rather than a placeholder — the count on the card's figure
	// line, the rule and the marker in the age's slot on the clause line beneath.
	if held := m.measuredRun(runBuild); !held.held || held.res.ExitCode != 7 {
		t.Fatalf("the marked result was erased: %+v", held)
	}
	figure, clauses, ok := strings.Cut(line, "\n")
	if !ok {
		t.Fatalf("the marked result's card is the plain row %q, want a figure with its clauses beneath", line)
	}
	if !strings.Contains(figure, "build: 0 errors") {
		t.Fatalf("the marked card's figure line lost the run's own count: %q", figure)
	}
	if !strings.Contains(clauses, measured.MethodGeneric) || !strings.Contains(clauses, staleLabel) {
		t.Fatalf("the marked card's clause line lost the rule or the marker: %q", clauses)
	}

	// A run dispatched at the new commit is current again — the rule compares
	// the stamp, and it is the only thing the two facts are made of.
	cmd = pressKey(m, keyMsg('B'))
	if cmd == nil {
		t.Fatal("pressing the build key at the new commit dispatched nothing")
	}
	m.Update(cmd())
	if !m.measuredRunCurrent(runBuild) {
		t.Fatal("a result stamped at the new HEAD is reported stale")
	}
	if line := m.measured.runRow(runBuild); strings.Contains(line, staleLabel) {
		t.Fatalf("the result of a run at the new commit renders the marker: %q", line)
	}
}

// dispatchCall is the helpers' name as the sources spell it, read by the test
// below to count call sites.
const dispatchCall = "startMeasuredRun("

// TestMeasuredRunSingleEntry is T-05-30 as two claims the suite keeps rather
// than two the plan asserted once in a shell.
//
// The first is structural and it is read from the sources, because the claim is
// about the absence of paths: a behavioural test can show that no path it
// thought of starts a run, and only a source read can show that no other path
// exists. The runner's type and constructor must be named in exactly one
// non-test file — so every path that could start a run is visible in one place —
// and the helper that dispatches one must be called only from the recap's single
// run-key branch.
//
// The second is behavioural: through a whole model's life up to and including
// every message that is not a run key, nothing has been dispatched. The run epoch
// is the instrument because the dispatch is its only writer, so a zero epoch
// after a resize, a commit arrival, a label tick, a parse landing and a refresh
// is the statement that none of them reached the runner.
func TestMeasuredRunSingleEntry(t *testing.T) {
	names, err := filepath.Glob("*.go")
	if err != nil || len(names) == 0 {
		t.Fatalf("listing the package's sources: %v (%d found)", err, len(names))
	}

	calls := map[string]int{}
	runner := map[string]bool{}
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		// Comments are dropped because the files discuss both names in prose, and
		// a count that kept them would measure the documentation.
		var code strings.Builder
		for _, line := range strings.Split(string(raw), "\n") {
			if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "//") {
				continue
			}
			code.WriteString(line)
			code.WriteByte('\n')
		}
		src := code.String()
		// The declaration names the helper too and only it is subtracted: Go
		// admits one definition, so whatever remains is a call.
		if n := strings.Count(src, dispatchCall) - strings.Count(src, "func (m *model) "+dispatchCall); n > 0 {
			calls[name] = n
		}
		if strings.Contains(src, "measured.NewRunner") || strings.Contains(src, "measured.Runner") {
			runner[name] = true
		}
	}

	if len(runner) != 1 || !runner["measuredstate.go"] {
		t.Fatalf("the runner is named in %v, want measuredstate.go alone: one file holding every path that could start a run",
			runner)
	}
	// Two calls, one per command, both hanging from the single branch that a run
	// key press produces — which the branch condition's one occurrence pins.
	if calls["recap.go"] != 2 || len(calls) != 1 {
		t.Fatalf("the dispatch helper is called from %v, want the two commands of recap.go's one key branch", calls)
	}
	raw, err := os.ReadFile("recap.go")
	if err != nil {
		t.Fatalf("read recap.go: %v", err)
	}
	if n := strings.Count(string(raw), "m.keys.Build, m.keys.Test"); n != 1 {
		t.Fatalf("recap.go tests the run keys in %d places, want the one branch both calls hang from", n)
	}

	// The behavioural leg: a configured model taken through the messages a
	// running program delivers, none of them a run key.
	m := configuredFixtureModel(t, runConfig)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(measuredArrival(plantedRunHead))
	m.Update(labelTickMsg(fixedNow))
	driveMeasured(m, m.startMeasuredRefresh())
	for _, press := range []tea.KeyPressMsg{keyMsg('j'), keyMsg('k'), keyMsg('?'), {Code: tea.KeyEsc}, keyMsg('r')} {
		driveMeasured(m, pressKey(m, press))
	}
	if m.measured.runGen != 0 || m.measured.running {
		t.Fatalf("a message that was not a run key reached the runner: epoch %d, in flight %v",
			m.measured.runGen, m.measured.running)
	}
	if cmd := pressKey(m, keyMsg('B')); cmd == nil {
		t.Fatal("the run key dispatched nothing, so the epoch above proves nothing")
	}
}

// TestMeasuredRunCancelledOnClose is T-05-34: a run still in flight when the
// program closes is cancelled rather than left to finish into a program that has
// gone.
//
// The command sleeps far longer than the test will wait, so a passing assertion
// can only mean the cancellation reached it: a run that had merely finished
// would be a command that never blocked. The result is read from the command's
// own message, which is what the model would have received, rather than from the
// process table.
func TestMeasuredRunCancelledOnClose(t *testing.T) {
	m := configuredModel(t, "build: [\"sh\", \"-c\", \"sleep 60\"]\n")
	m.measured.head, m.measured.haveHead = plantedRunHead, true

	cmd := pressKey(m, keyMsg('B'))
	if cmd == nil {
		t.Fatal("pressing the build key dispatched nothing")
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	// The close is the event under test. It reaches the run through the model's
	// lifetime context, which is the only reason the runner was given one.
	m.Close()

	select {
	case msg := <-done:
		run, ok := msg.(measuredRunMsg)
		if !ok {
			t.Fatalf("the cancelled run posted %T, want the run's message", msg)
		}
		if run.err == nil {
			t.Fatalf("the cancelled run reported no error, so nothing told the reader it was stopped: %+v", run.res)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("closing the model left a command sleeping for a minute still running")
	}
}
