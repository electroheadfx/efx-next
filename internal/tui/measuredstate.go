package tui

// This file is the measured side's messages, its state and its epoch guard: two
// dated values derived by commands, the two configured commands the user can run
// on demand, the generation-stamped messages that carry all of it onto the
// model, and the one guard that makes a superseded delivery inert.
//
// It is deliberately not a source. recapsource.go owns a watcher, a debounce
// timer and a loop because `.planning/` changes without being asked to; a
// git-state count changes without being observed too, and D-10 answers that by
// deriving it only when one of three named events asks for it — never by
// watching the working tree. So there is no watcher here, no timer and nothing
// to close: one command per request, bounded by the model's lifetime. The
// lines-of-code figure has a narrower schedule still (startMeasuredRefresh) and
// the same absence of a clock.
//
// The two configured commands are the one place this package starts a process
// the user wrote. That makes this file the single call site of the runner
// (T-05-30): the runner is constructed in configureMeasured, dispatched from
// startMeasuredRun, and no other file in the package names either — so
// "what can this tool execute" has exactly one answer to read, and it is the
// argv the loader produced from the user's own file. Nothing here synthesizes
// an argument, and nothing runs except on the key press that asks for it: no
// timer, no startup path and no filesystem event dispatches a run.

import (
	"context"
	"errors"
	"time"

	"charm.land/bubbletea/v2"

	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/measured"
)

// gitDeriveFunc and locDeriveFunc are the measured side's two traversals as
// function values, so the commands below call a value rather than a name. The
// indirection exists for one assertion: T-05-27 says no measurement may run on
// the update path, and the only way to prove a computation was dispatched rather
// than performed is to substitute something countable behind the command and
// observe that its count is still zero when Update returns. The model holds the
// two values; their production settings are deriveGitState and deriveLoc.
type (
	gitDeriveFunc func(ctx context.Context, root string) (measured.GitState, error)
	locDeriveFunc func(ctx context.Context, root, commit string) (measured.LOCResult, error)
)

// measuredState is the measured side's slice of the model: the last two figures
// that were actually derived, whether each has ever been derived, the epoch of
// the most recent dispatch, each figure's last failure, and the HEAD the last
// dispatch was triggered by.
//
// gen is the dispatch epoch, not the value's age: it is incremented when a
// refresh starts and compared when a result lands, so two refreshes in flight
// cannot land out of order (A-05-01). Every field is written and read on the
// update goroutine alone — the command that produces a result never touches the
// model — so no lock guards them.
//
// The two figures share one epoch and one guard rather than carrying one each.
// The rule being enforced is the model's ("a result from a superseded refresh is
// dropped"), not either figure's, and two guards would be two places for it to
// drift — which is why measuredCurrent is a single method both message branches
// ask.
type measuredState struct {
	// git is the accepted measurement. Its zero value is a legitimate state
	// (counts of zero, measured at the zero instant), which is exactly why
	// haveGit exists beside it: only haveGit can tell "nothing measured yet"
	// from "measured, and the tree is clean".
	git measured.GitState
	// haveGit is true once a git state has landed. It is what the recap's
	// measured band tests before rendering anything: a heading over a figure
	// that was never computed would promise a measurement the model does not
	// hold (T-04-22's intent, preserved).
	haveGit bool
	// loc is the accepted lines-of-code result: the commit's three figures plus
	// the four lists that say what is missing from them (D-15, KPI-02). Its
	// Commit is the cache key, not a decoration — the figure is a pure function
	// of the commit (D-14), so a result computed at the commit the model is
	// showing is still the answer however much the working tree has changed
	// since (D-08).
	loc measured.LOCResult
	// haveLoc is true once a walk result has landed, for haveGit's reason: the
	// zero LOCResult is a legitimate answer (an empty commit) and cannot stand
	// for "nothing has been counted yet". The band renders no code figure until
	// this is true.
	haveLoc bool
	// gen is the epoch of the most recent dispatch. A result whose gen is not
	// this one has been superseded and is dropped unread.
	gen int
	// err is the last git-state refresh's failure, and this is where it is
	// stated: the git row carries the fixed `refresh failed` clause (via
	// measuredFailureClause), and a figure that was never measured still earns a
	// row when this is set, so a section that has nothing to show says why rather
	// than staying silent. The field is read for whether it is set and never for
	// what it says — the traversal's diagnostic reaches no frame (T-05-42).
	//
	// A failure never clears the counts: a figure the reader is looking at is not
	// blanked by a refresh that could not run, and it keeps the age of the
	// traversal that actually produced it (D-17).
	err error
	// locErr is the last lines-of-code walk's failure, stated on the loc row on
	// exactly err's terms. It is kept apart from err because the two figures fail
	// independently — a cancelled walk must not make the git counts read as
	// failed, and a status read that timed out must not make a perfectly good
	// code figure read as one — and because the two failures call for different
	// remedies. Like err, it never clears the figure: a result the reader is
	// looking at survives a later walk that could not run.
	locErr error
	// head is the HEAD the measured side last refreshed on, and haveHead says a
	// HEAD has been observed at all. The pair is D-10's third trigger's memory:
	// the model dispatches a measured refresh only when an arrival's HEAD
	// differs from this one, so a repository event that did not move HEAD — a
	// tag landing, a gc rewriting packed-refs, a branch created — costs no
	// subprocess. It carries haveHead for the reason haveGit does: the empty
	// string is a legitimate value (an unborn repository resolves no HEAD) and
	// cannot stand for "nothing observed yet".
	//
	// It is also the walk's cache key, which is why it is written by
	// measuredHeadMoved rather than derived at each dispatch: the model can then
	// hold only one opinion about which commit it is showing.
	head     string
	haveHead bool
	// locArmed is true once the recap has been entered, and is never cleared. It
	// is what keeps the walk off every path but the ones a reader can see: a
	// repository event that moves HEAD while the log is on screen refreshes the
	// git state, which the next recap entry will show immediately, and leaves the
	// walk alone until the recap is next entered. Arming rather than view-gating
	// the dispatch site is deliberate — the same helper serves three sites, and
	// only the entry site knows the user has asked to see the figure.
	locArmed bool
	// gitRow and locRow are the Measured section's two lines as the frame
	// renders them: the figures, their provenance mark and their age, composed
	// once when a value is accepted and recomposed whenever the label refresh
	// carries a new instant. They are strings rather than values because of what
	// a renderer must not do: formatting a count or reading a clock there would
	// make two consecutive renders of an unchanged model differ, which is the
	// byte-stability the golden frames exist to protect. Empty means "this figure
	// has never been measured" and is the only state the section renders as
	// nothing. The pair is written together, by refreshMeasuredAges alone.
	gitRow string
	locRow string
	// buildRow and testRow are the two commands' lines in the same section and
	// obey the same rule: composed when a result is accepted or a run is
	// dispatched, recomposed by the label refresh, and read by the renderer as
	// strings. A third empty state joins the two above: a command the
	// configuration never declared has no line at all, which is D-03 rendered
	// rather than guarded. They are also written together, by the same helper.
	buildRow string
	testRow  string
	// cfg is the project's declaration as the loader produced it, and runner is
	// its executable translation: the one runner this process holds, built once
	// by the constructor and shared by every run (T-05-30). Both are zero when
	// the project has no configuration — which is not a state to report, it is
	// D-03's whole point — and configErr is the opposite: a file that exists and
	// could not be understood. That failure never clears on its own, because
	// nothing about a running program changes what the file says; the remedy is
	// the user's edit, seen by the next launch.
	//
	// recapBody is where it is stated: recapConfigError, one fixed literal,
	// above whichever state the body is in. This field is read for whether it is
	// set and never for what it says, so the loader's own diagnostic reaches no
	// frame (T-05-41).
	cfg       measured.Config
	runner    *measured.Runner
	configErr error
	// running is true from the instant a run is dispatched to the instant its
	// result lands. It is what keeps the runner's single-flight contract: a
	// runner is not safe for concurrent use, so a second press of either key
	// while a command is in flight is ignored rather than queued — two
	// processes' output interleaved into one count would be a figure of unclear
	// meaning.
	running bool
	// runKind names the command the in-flight run is, so the section can mark
	// the line the run belongs to; it is zero when nothing is running.
	runKind measuredRunKind
	// runGen is the run epoch, and it is deliberately not gen. gen is bumped by
	// every refresh the model dispatches — a window arrival bumps it — while a
	// run's own answer must not be made inert by a refresh that merely happened
	// while it ran. It is bumped once per dispatch and compared when a result
	// lands, so the two epochs never answer each other's question.
	runGen int
	// build and test are the two commands' last accepted outcomes, kept apart
	// for the reason the two figures are: the two runs fail and age
	// independently, and one command's stale result must not mark the other's.
	build measuredRunResult
	test  measuredRunResult
}

// measuredRunKind names one of the two commands a project's configuration can
// declare. The zero value means "no run": neither command is selected, so a
// zero-valued state can never be read as "the build is running".
type measuredRunKind uint8

const (
	runBuild measuredRunKind = iota + 1
	runTest
)

// label is the word the interface uses for this command — the Measured
// section's row label and the id a page is keyed by — and it is empty for the
// zero kind.
func (k measuredRunKind) label() string {
	switch k {
	case runBuild:
		return "build"
	case runTest:
		return "test"
	}
	return ""
}

// measuredRunResult is one configured command's last accepted outcome: what the
// run did, whether one has ever been accepted, the HEAD it was dispatched at,
// and the last failure to run at all.
//
// The stamp is the whole of D-08's freshness rule for a run, and it is a string
// comparison rather than a stored boolean because a boolean would need a second
// writer to clear it — and every second writer is a place for the flag and the
// fact to disagree. The model holds exactly one opinion about which commit it
// is showing (measuredState.head), and the result is current exactly while its
// stamp equals it.
type measuredRunResult struct {
	// res is the run's outcome: its exit code, its duration, the retained
	// diagnostics and the count with the rule that produced it. Meaningful only
	// with held.
	res measured.Result
	// held is true once a result has landed, for the reason haveGit exists: the
	// zero Result is a legitimate outcome (a command that exited 0 and said
	// nothing) and cannot stand for "never run".
	held bool
	// head is the HEAD the run was dispatched at — the value the model was
	// showing when the key was pressed, including the empty string of an unborn
	// repository, which is a value like any other. A run dispatched before any
	// HEAD was observed carries the empty stamp and is therefore never current:
	// an unknown HEAD is not the same fact as the HEAD that was running.
	head string
	// err is the last dispatch's failure to run at all: a binary that is not
	// there, a directory that has gone, an argv the runner refuses. It is kept
	// beside the result rather than replacing it — D-17's keep-last-good
	// discipline — so a run that could not start never blanks the figure of a
	// run that did, and the section can state the failure without losing the
	// evidence.
	err error
	// at is the instant the result was accepted, taken from the model's own
	// clock seam so the line's age ladder and its staleness bound read the same
	// clock as every other measured figure. It is the acceptance instant and not
	// the dispatch instant: a command that took ten minutes produced an answer
	// ten minutes newer than its start, and a bound measured from the start would
	// mark a result stale the moment the reader received it. It is meaningful
	// only with held, exactly as res is.
	at time.Time
}

// measuredRunMsg carries one configured command's run onto the update
// goroutine.
//
// gen is the run epoch and kind is which command ran; head is the HEAD captured
// at dispatch, which is what the state stamps the result with. The message
// never carries the argv: the command that runs it was built from the
// configuration at dispatch, and a message that re-stated the argv would be a
// second answer to "what ran" that could drift from the first.
type measuredRunMsg struct {
	gen  int
	kind measuredRunKind
	head string
	res  measured.Result
	err  error
}

// measuredGitMsg carries one git-state measurement onto the update goroutine.
// gen is the dispatch epoch: the result of a refresh the model has since
// superseded is dropped rather than published, exactly as a retired follower's
// window is.
type measuredGitMsg struct {
	gen   int
	state measured.GitState
	err   error
}

// measuredLocMsg carries one lines-of-code measurement onto the update
// goroutine.
//
// gen is the dispatch epoch, and it is compared first. commit is the commit the
// walk actually measured, and it is compared second, because it can be stale for
// a reason the epoch cannot see: the walk was dispatched correctly and finished
// correctly, and the user checked out while it ran. A result computed at a
// commit the model is no longer showing describes a tree that is already gone,
// and the state must not adopt it (D-14's scope read as a freshness rule).
type measuredLocMsg struct {
	gen    int
	commit string
	result measured.LOCResult
	err    error
}

// configureMeasured installs one project's declared commands. It is the only
// place a runner is constructed in this package (T-05-30), and it is called
// once, by the model's constructor.
//
// A failure here is a configuration the runner refuses before any command could
// exist — a pattern that does not compile, a root that names no directory — and
// it is returned rather than stored, because the caller is the one holding the
// default key map and has to keep it. The one thing this function never does is
// invent a command: the argv it will be asked to run is the loader's, and the
// loader only ever hands back what the user's file spelled.
func (m *model) configureMeasured(root string, cfg measured.Config) error {
	runner, err := measured.NewRunner(root, cfg)
	if err != nil {
		return err
	}
	m.measured.cfg = cfg
	m.measured.runner = runner
	return nil
}

// measuredDeclaresCommands reports whether the project's configuration declares
// at least one command this interface can run, and it is what the disclosure
// asks rather than "is there a configuration file": a file that declares only
// exclusions configures the walk, not a command, and a sentence promising to
// run the user's commands would be a sentence about nothing.
func (m *model) measuredDeclaresCommands() bool {
	return m.measured.cfg.BuildDeclared() || m.measured.cfg.TestDeclared()
}

// startMeasuredRun dispatches one configured command, and it is the only way a
// run ever starts (T-05-31): no schedule, no startup path and no filesystem
// event reaches it, so a process the user declared exists only because the user
// pressed the key that runs it.
//
// Three things are captured at dispatch rather than read when the result lands:
// the epoch, so a superseded result is inert; the argv pair, so what runs is
// the configuration as it was when the user asked; and the HEAD the model is
// showing, which is the stamp D-08's freshness rule compares — a run is about
// the commit it started at, and a checkout while it ran does not move it.
//
// The context is the model's measured lifetime, cancelled in Close: quitting
// mid-build kills the process group, so the run cannot outlive the pane that
// asked for it (T-05-34). While a run is in flight a second press — of either
// key, because there is one runner — is ignored rather than queued.
func (m *model) startMeasuredRun(kind measuredRunKind) tea.Cmd {
	if m.measured.runner == nil || m.measured.running {
		return nil
	}
	argv := m.measured.cfg.Build
	if kind == runTest {
		argv = m.measured.cfg.Test
	}
	m.measured.running = true
	m.measured.runKind = kind
	m.measured.runGen++
	// The line is recomposed here rather than waiting for the result: a run the
	// reader has just started is a state of the section, and a frame that said
	// nothing for the length of a build would read as a key that did nothing.
	// The word it renders is the footer's own, not a second phrase for the same
	// fact.
	if m.refreshMeasuredAges(m.now()) {
		m.syncBody()
	}
	gen := m.measured.runGen
	stamp := m.measured.head
	ctx := m.measuredCtx
	runner := m.measured.runner
	return func() tea.Msg {
		res, err := runner.Run(ctx, argv)
		return measuredRunMsg{gen: gen, kind: kind, head: stamp, res: res, err: err}
	}
}

// acceptMeasuredRun folds one landed run into the state. The caller has already
// compared the message's epoch against the run epoch, so this is the answer to
// the most recent press and the single-flight flag can be cleared.
//
// A failed dispatch — the command could not be started at all — leaves the held
// result where it was and records the failure beside it. That is D-17's
// keep-last-good discipline applied to a command rather than a traversal: "we
// could not run your build" is not evidence about the build, and hiding the
// last figure the reader had would be replacing a fact with an absence.
func (m *model) acceptMeasuredRun(msg measuredRunMsg) {
	m.measured.running = false
	m.measured.runKind = 0
	if msg.err != nil {
		held := m.measuredRun(msg.kind)
		held.err = msg.err
		m.setMeasuredRun(msg.kind, held)
		return
	}
	m.setMeasuredRun(msg.kind, measuredRunResult{
		res: msg.res, held: true, head: msg.head, at: m.now(),
	})
}

// runRow is one command's stored line in the Measured section, or the empty
// string when the section says nothing about it. It is the read side of the pair
// refreshMeasuredAges writes, and a zero kind answers with the build's row for
// measuredRun's reason: no caller has a kind it did not take from a binding.
func (s measuredState) runRow(kind measuredRunKind) string {
	if kind == runTest {
		return s.testRow
	}
	return s.buildRow
}

// measuredRun reports the outcome held for one command. It is the read side of
// the two fields the section renders from, and a zero kind answers with the
// build's zero value rather than panicking: no caller has a kind it did not
// take from a binding.
func (m *model) measuredRun(kind measuredRunKind) measuredRunResult {
	if kind == runTest {
		return m.measured.test
	}
	return m.measured.build
}

// setMeasuredRun stores one command's outcome.
func (m *model) setMeasuredRun(kind measuredRunKind, r measuredRunResult) {
	if kind == runTest {
		m.measured.test = r
		return
	}
	m.measured.build = r
}

// measuredRunCurrent reports whether kind's held result still describes the HEAD
// the model is showing — the whole of D-08's staleness rule for a command.
//
// It is derived, never stored: there is no stale flag to set and no writer to
// remember to call, so the marker cannot disagree with the two facts it is made
// of. A result that was never held is not current, and neither is one whose
// stamp is empty because no HEAD had been observed when it was dispatched —
// "unknown" is not "the HEAD that was running".
func (m *model) measuredRunCurrent(kind measuredRunKind) bool {
	r := m.measuredRun(kind)
	return r.held && m.measured.haveHead && r.head == m.measured.head
}

// measuredCurrent reports whether gen is still the live measured epoch. Every
// measured message's first line asks it — both figures, one guard — exactly as
// every planning message asks planningCurrent. It takes no lock because only the
// update goroutine reads or writes the epoch.
func (m *model) measuredCurrent(gen int) bool {
	return m.measured.gen == gen
}

// locDue reports whether the lines-of-code walk has anything to do at head: it
// is not armed until the recap has been entered, and once armed it runs only
// when no result is held or the held one was computed at a different commit.
//
// The comparison is a string equality against the same field measuredHeadMoved
// writes, and it is the whole cache. It is correct rather than merely fast
// because internal/measured made the result a pure function of the commit: an
// unsaved edit cannot move the figure, so a result computed at this commit is
// still this commit's answer (D-08, D-14).
//
// head is the model's own observation and may be empty — a recap entered before
// any window has arrived. An empty head compares unequal to any held commit, so
// the walk runs and resolves HEAD for itself; that is the one case where the
// dispatch cannot answer the question, and it costs one rev-parse.
func (s measuredState) locDue(head string) bool {
	return s.locArmed && (!s.haveLoc || s.loc.Commit != head)
}

// startMeasuredRefresh begins one measured refresh: it takes the next epoch and
// returns the commands for whichever figures need recomputing — the git state
// always, the lines of code only when locDue says so. It is the only place a
// measured epoch is incremented, so a supersession can only ever be a second
// refresh actually starting — one helper, three call sites (D-10), and no way
// for a stale generation to arise by accident.
//
// The eager-versus-lazy question this helper settles, in favour of lazy: the
// walk is dispatched when the recap is entered and thereafter when the commit
// changes, and never at startup. Computing a figure nobody can see yet would
// spend the user's CPU on their behalf without their asking, and the whole
// product rests on an idle cost near zero — so a repository event while the log
// is on screen pays for no walk at all. The git state is the exception because
// its traversal is one cheap status read and because an unmeasured git state is
// not a state the recap has ever rendered: the section's first figure is the git
// state, where the walk's first figure is optional. The walk is bounded by
// nothing but the size of the repository, and that asymmetry is what the two
// schedules are for.
//
// No timer, ticker or debounce window is added here, and none may be. The walk
// can take a noticeable time on a large repository and the temptation is to
// coalesce it behind a delay; the generation guard already makes a superseded
// result harmless, and the triggers are event-driven and rare, so a delay would
// buy nothing and cost a clock — which the phase's zero-idle-cost promise
// forbids.
//
// The command's context is the model's measured lifetime, derived once by the
// constructor and cancelled in Close, never the lifetime of the message that
// triggered it: a traversal in flight when the user quits is cancelled rather
// than left to finish into a program that has gone.
func (m *model) startMeasuredRefresh() tea.Cmd {
	m.measured.gen++
	// At most two commands, and never zero: the git state is dispatched
	// unconditionally, so the returned command is never nil and a caller that
	// wants to know whether anything was scheduled need not ask.
	cmds := make([]tea.Cmd, 0, 2)
	cmds = append(cmds, measuredGitCmd(m.measuredCtx, m.projectRoot, m.measured.gen, m.gitDerive))
	if m.measured.locDue(m.measured.head) {
		cmds = append(cmds, measuredLocCmd(m.measuredCtx, m.projectRoot, m.measured.head, m.measured.gen, m.locDerive))
	}
	return tea.Batch(cmds...)
}

// measuredRefreshOnHead is D-10's git-event trigger, and the only caller of
// measuredHeadMoved. It dispatches a refresh when the arrival's HEAD differs
// from the one the measured side last saw, and nothing at all when it does not:
// the follower's own fingerprint gate has already established that something
// observable changed, and this narrows that to the change the counts are about.
//
// An unborn repository's nil HEAD is a HEAD like any other: the first arrival
// with one dispatches, because a tree with no commits still has untracked files
// to count.
//
// It is also the one moment a held run's freshness can change, and that is why
// the rows are recomposed here. The rule itself is derived (measuredRunCurrent)
// and needs no recomposition to be true; the strings the section renders are
// what need it, because they were composed on an earlier update and the
// renderer reads no clock and no state. Recomputing here — at the trigger,
// where the new HEAD has just been adopted — is what makes the marker appear
// with the arrival rather than with whatever event comes next.
func (m *model) measuredRefreshOnHead(head *string) tea.Cmd {
	if !m.measuredHeadMoved(head) {
		return nil
	}
	if m.refreshMeasuredAges(m.now()) {
		m.syncBody()
	}
	return m.startMeasuredRefresh()
}

// measuredHeadMoved adopts head as the last HEAD observed and reports whether
// it moved. It is the trigger's whole memory, and it is kept here rather than on
// the log side because nothing about the log's rendering depends on it — only
// the measured refresh does.
func (m *model) measuredHeadMoved(head *string) bool {
	next := ""
	if head != nil {
		next = *head
	}
	moved := !m.measured.haveHead || m.measured.head != next
	m.measured.head, m.measured.haveHead = next, true
	return moved
}

// measuredGitCmd derives one git-state measurement off the update goroutine.
//
// It performs no I/O until it runs, and it never touches the model: the epoch
// it carries was captured at dispatch, so the message it emits can be told from
// a superseded one without the model being involved. The traversal itself
// arrives as the derive argument rather than being called by name, so a test can
// substitute a counting stub and observe that the count is still zero when the
// key that requested it returns — which is the whole of T-05-27's assertion.
func measuredGitCmd(ctx context.Context, root string, gen int, derive gitDeriveFunc) tea.Cmd {
	return func() tea.Msg {
		state, err := derive(ctx, root)
		if err != nil {
			// A failed traversal carries no figure, not a zero one: a message
			// with both an error and counts could be read as a measurement of
			// nothing.
			return measuredGitMsg{gen: gen, err: err}
		}
		return measuredGitMsg{gen: gen, state: state}
	}
}

// measuredLocCmd derives one lines-of-code measurement off the update goroutine.
//
// The commit is passed in rather than resolved here because the model already
// knows which one it is showing, and asking git again would be adding a
// subprocess to answer a question the cache key depends on. It may be empty —
// the state a recap entered before any window arrived is in — and the traversal
// resolves it then; the message reports the commit that was actually measured,
// which is what the model compares against its own HEAD.
func measuredLocCmd(ctx context.Context, root, commit string, gen int, derive locDeriveFunc) tea.Cmd {
	return func() tea.Msg {
		result, err := derive(ctx, root, commit)
		if err != nil {
			return measuredLocMsg{gen: gen, commit: commit, err: err}
		}
		return measuredLocMsg{gen: gen, commit: result.Commit, result: result}
	}
}

// deriveGitState is the git-state traversal: the worktree root, then the status
// counts, then the instant.
//
// The root is resolved through git.WorktreeRoot rather than derived from the
// git directory, so a linked worktree measures itself instead of the main
// checkout's .git/worktrees. The instant is taken where the measurement happens
// and it travels with the counts: that is what lets the renderer date the figure
// while render() itself reads no clock (D-17).
func deriveGitState(ctx context.Context, root string) (measured.GitState, error) {
	worktree, err := git.WorktreeRoot(ctx, root)
	if err != nil {
		return measured.GitState{}, err
	}
	counts, err := git.Status(ctx, worktree)
	if err != nil {
		return measured.GitState{}, err
	}
	return measured.GitState{Counts: counts, MeasuredAt: time.Now()}, nil
}

// errMeasuredNoCommit reports a walk asked to measure a repository that has no
// commit yet. It is an error rather than an empty result because "this commit's
// lines of code" has no answer when there is no commit: a zero figure would read
// as a measurement of an empty tree, and every file in an unborn repository is
// untracked and therefore outside the commit scope D-14 fixes.
var errMeasuredNoCommit = errors.New("no commit to measure")

// deriveLoc is the lines-of-code walk: the commit it is measured at, the
// project's exclusions, and the walk itself.
//
// HEAD is resolved here when the caller has not observed one, which is the state
// a recap entered before any window arrived is in. Apart from that the walk is
// scoped to the commit's blobs and never to the working tree, which is what
// makes an unsaved edit unable to move the figure (D-14).
//
// A missing configuration is not a failure: D-03 makes no configuration mean no
// configured exclusions, so the walk runs with the built-in rules alone. A
// configuration that exists and cannot be understood is a failure — the user
// declared exclusions this walk cannot read, and a figure computed without them
// would silently include the vendored and generated code they asked to leave out
// (KPI-02's transparency rule). Leaving the previous figure in place is the
// honest answer to that.
func deriveLoc(ctx context.Context, root, commit string) (measured.LOCResult, error) {
	if commit == "" {
		sha, ok, err := git.HeadSHAIn(ctx, root)
		if err != nil {
			return measured.LOCResult{}, err
		}
		if !ok {
			return measured.LOCResult{}, errMeasuredNoCommit
		}
		commit = sha
	}
	cfg, err := measured.Load(root)
	if err != nil && !errors.Is(err, measured.ErrConfigAbsent) {
		return measured.LOCResult{}, err
	}
	return measured.Loc(ctx, root, commit, cfg)
}
