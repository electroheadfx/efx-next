package tui

// This file is the loaded region's sizing and growth arithmetic (D-07, D-08,
// D-09, D-10). Two invariants live here and nowhere else:
//
//   - the budget is monotonically non-decreasing: a resize, an arrival or a
//     prepend may only ever grow it, so no refresh can discard a commit the
//     user could already see;
//   - skip stays 0. The region is the *newest* K commits of a replay-from-root
//     extraction, so growth is "raise K" and nothing else. Options.Skip remains
//     a headless-only field and --skip is never passed to git (decision lock).
//
// It is pure arithmetic over plain ints and log.Commit values: no tea types, no
// clock, no goroutine, no timer, no I/O. The load is triggered by the cursor
// landing on the last loaded commit or by a resize, never by a schedule.

import (
	"github.com/electroheadfx/efx-next/internal/log"
)

// maxFillAttempts caps *consecutive* fill requests that made no progress: the
// raccord density of a region is unknown before its first extraction, so a fill
// request may legitimately underfill, but a repository that always underfills
// must not re-extract without bound (T-02-12). The counter resets whenever an
// arrival changes the loaded commit count and on any explicit user action.
const maxFillAttempts = 3

// paneRows is the body band's row count for a frame height: the UI-SPEC's
// Layout grid band `H − 1 − (banner ? 1 : 0)`. It is clamped to a minimum of
// one, so the below-floor guard's H = 0 can never produce a zero or negative
// viewport (T-02-14).
func paneRows(height int, banner bool) int {
	n := height - 1
	if banner {
		n--
	}
	if n < 1 {
		return 1
	}
	return n
}

// initialBudget is the first extraction size for a body band of paneRows: half
// again the band, because the raccord rows a region will draw are unknown
// before its first extraction (RESEARCH Pattern 4's estimate-then-grow shape).
//
// It is always >= paneRows so a full window always fills the pane, and never
// below one: --max-count=0 would silently empty the log.
func initialBudget(paneRows int) int {
	if paneRows < 1 {
		paneRows = 1
	}
	return paneRows + paneRows/2
}

// grownBudget is the next extraction size after an underfilled pane: it doubles,
// so it is strictly greater than its input for every input, and a non-positive
// input lands on a sane minimum rather than zero (three independent guards keep
// a degenerate pane away from --max-count=0: this floor, paneRows' clamp and
// follow.SetLimit's own clamp).
func grownBudget(current int) int {
	if current < 1 {
		return 1
	}
	return current * 2
}

// needsFillRequest is the shared gate of every load request, the underfill
// question excluded: history continues, no load is in flight, and the attempt
// cap has room (T-02-12). The cursor-at-the-bottom auto-load consults it
// directly, because the cursor can legitimately reach the last loaded commit
// with the pane full; needsFilling adds the underfill question on top, so the
// two paths can never disagree about the cap or about liveness.
func needsFillRequest(rootReached, loading bool, attempts int) bool {
	if rootReached || loading {
		return false
	}
	return attempts < maxFillAttempts
}

// needsFilling is the resize/arrival refill decision: the pane is underfilled
// AND needsFillRequest holds. It is the shared half of the auto-load decision,
// so a resize refill and a bottom-of-region refill can never disagree.
func needsFilling(loadedRows, paneRows int, rootReached, loading bool, attempts int) bool {
	return needsFillRequest(rootReached, loading, attempts) && loadedRows < paneRows
}

// prepended counts the commits next holds at the front that prev did not: D-03's
// "every commit the --all window gains".
//
// The comparison is by Hash, over the leading sequence only. An unchanged head
// yields 0; a next region that no longer contains prev's head at all (a rewrite,
// or a shorter window) also yields 0, because nothing was prepended and growth
// would be a guess.
func prepended(prev, next []log.Commit) int {
	if len(prev) == 0 || len(next) == 0 {
		return 0
	}
	head := prev[0].Hash
	for i, c := range next {
		if c.Hash == head {
			return i
		}
	}
	return 0
}

// grownForPrepends raises the budget by the number of newly prepended commits:
// D-10's "the region's commit set is preserved" reduced to arithmetic, and the
// reason a prepend never silently drops the bottom-most loaded commit. It never
// returns a smaller budget than its input.
func grownForPrepends(budget, prependedCommits int) int {
	if prependedCommits <= 0 {
		return budget
	}
	return budget + prependedCommits
}

// reanchor resolves a commit hash inside the region, for D-10's identity
// anchor: across a window replacement the cursor stays on the same commit, and
// only a hash that genuinely left the region reports not-found so the caller
// clamps instead of jumping.
//
// The scan is linear because the region is bounded (memory is roughly 0.5 KB
// per commit, D-09) and a map per arrival would cost an allocation per window
// for a lookup that happens once per arrival.
func reanchor(hash string, commits []log.Commit) (int, bool) {
	if hash == "" {
		return -1, false
	}
	for i, c := range commits {
		if c.Hash == hash {
			return i, true
		}
	}
	return -1, false
}
