package tui

// This file is the measured side's message, its state and its epoch guard: one
// dated value derived by a command, one generation-stamped message carrying it
// onto the model, and the guard that makes a superseded delivery inert.
//
// It is deliberately not a source. recapsource.go owns a watcher, a debounce
// timer and a loop because `.planning/` changes without being asked to; a
// git-state count changes without being observed too, and D-10 answers that by
// deriving it only when one of three named events asks for it — never by
// watching the working tree. So there is no watcher here, no timer and nothing
// to close: one command per request, bounded by the model's lifetime.

import (
	"context"
	"time"

	"charm.land/bubbletea/v2"

	"github.com/lmarques/efx-next/internal/git"
	"github.com/lmarques/efx-next/internal/measured"
)

// measuredState is the measured side's slice of the model: the last git state
// that was actually derived, whether one has ever been derived, the epoch of
// the most recent dispatch, the last failure, and the HEAD the last dispatch
// was triggered by.
//
// gen is the dispatch epoch, not the value's age: it is incremented when a
// refresh starts and compared when a result lands, so two refreshes in flight
// cannot land out of order (A-05-01). Every field is written and read on the
// update goroutine alone — the command that produces a result never touches the
// model — so no lock guards them.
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
	// gen is the epoch of the most recent dispatch. A result whose gen is not
	// this one has been superseded and is dropped unread.
	gen int
	// err is the last refresh's failure, retained so a later plan can state the
	// shortfall. A failure never clears the counts: a figure the reader is
	// looking at is not blanked by a refresh that could not run, and it keeps
	// the age of the traversal that actually produced it (D-17).
	err error
	// head is the HEAD the measured side last refreshed on, and haveHead says a
	// HEAD has been observed at all. The pair is D-10's third trigger's memory:
	// the model dispatches a measured refresh only when an arrival's HEAD
	// differs from this one, so a repository event that did not move HEAD — a
	// tag landing, a gc rewriting packed-refs, a branch created — costs no
	// subprocess. It carries haveHead for the reason haveGit does: the empty
	// string is a legitimate value (an unborn repository resolves no HEAD) and
	// cannot stand for "nothing observed yet".
	head     string
	haveHead bool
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

// measuredCurrent reports whether gen is still the live measured epoch. Every
// measured message's first line asks it, exactly as every planning message asks
// planningCurrent. It takes no lock because only the update goroutine reads or
// writes the epoch.
func (m *model) measuredCurrent(gen int) bool {
	return m.measured.gen == gen
}

// startMeasuredGitRefresh begins one measured refresh: it takes the next epoch
// and returns the command that derives the git state under it. It is the only
// place a measured epoch is incremented, so a supersession can only ever be a
// second refresh actually starting — one helper, three call sites (D-10), and
// no way for a stale generation to arise by accident.
//
// The command's context is the model's measured lifetime, derived once by the
// constructor and cancelled in Close, never the lifetime of the message that
// triggered it: a traversal in flight when the user quits is cancelled rather
// than left to finish into a program that has gone.
func (m *model) startMeasuredGitRefresh() tea.Cmd {
	m.measured.gen++
	return measuredGitCmd(m.measuredCtx, m.projectRoot, m.measured.gen)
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
	return m.startMeasuredGitRefresh()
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
// a superseded one without the model being involved. The root is resolved first
// because it is an input to the status read — and resolved through
// git.WorktreeRoot rather than derived from the git directory, so a linked
// worktree measures itself instead of the main checkout's .git/worktrees.
//
// The instant is taken here, where the measurement happens, and it travels with
// the counts: that is what lets the renderer date the figure while render()
// itself reads no clock (D-17).
func measuredGitCmd(ctx context.Context, root string, gen int) tea.Cmd {
	return func() tea.Msg {
		worktree, err := git.WorktreeRoot(ctx, root)
		if err != nil {
			return measuredGitMsg{gen: gen, err: err}
		}
		counts, err := git.Status(ctx, worktree)
		if err != nil {
			return measuredGitMsg{gen: gen, err: err}
		}
		return measuredGitMsg{
			gen:   gen,
			state: measured.GitState{Counts: counts, MeasuredAt: time.Now()},
		}
	}
}
