package tui

// This file is the measured side's messages, its state and its epoch guard: two
// dated values derived by commands, the generation-stamped messages that carry
// them onto the model, and the one guard that makes a superseded delivery inert.
//
// It is deliberately not a source. recapsource.go owns a watcher, a debounce
// timer and a loop because `.planning/` changes without being asked to; a
// git-state count changes without being observed too, and D-10 answers that by
// deriving it only when one of three named events asks for it — never by
// watching the working tree. So there is no watcher here, no timer and nothing
// to close: one command per request, bounded by the model's lifetime. The
// lines-of-code figure has a narrower schedule still (startMeasuredRefresh) and
// the same absence of a clock.

import (
	"context"
	"errors"
	"time"

	"charm.land/bubbletea/v2"

	"github.com/lmarques/efx-next/internal/git"
	"github.com/lmarques/efx-next/internal/measured"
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
	// err is the last git-state refresh's failure, retained so a later plan can
	// state the shortfall. A failure never clears the counts: a figure the reader
	// is looking at is not blanked by a refresh that could not run, and it keeps
	// the age of the traversal that actually produced it (D-17).
	err error
	// locErr is the last lines-of-code walk's failure. It is kept apart from err
	// because the two figures fail independently — a cancelled walk must not make
	// the git counts read as failed, and a status read that timed out must not
	// make a perfectly good code figure read as one — and because the two
	// failures call for different remedies. Like err, it never clears the figure:
	// a result the reader is looking at survives a later walk that could not run.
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
func (m *model) measuredRefreshOnHead(head *string) tea.Cmd {
	if !m.measuredHeadMoved(head) {
		return nil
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
