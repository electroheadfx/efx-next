package tui

import (
	"github.com/lmarques/efx-next/internal/log"
)

// maxFillAttempts caps consecutive fill requests that made no progress.
const maxFillAttempts = 3

// paneRows is the body band's row count for a frame height.
func paneRows(height int, banner bool) int { return 1 }

// initialBudget is the first extraction size for a body band of paneRows.
func initialBudget(paneRows int) int { return 1 }

// grownBudget is the next extraction size after an underfilled pane.
func grownBudget(current int) int { return 1 }

// needsFilling is the single load decision: resize refill and auto-load agree.
func needsFilling(loadedRows, paneRows int, rootReached, loading bool, attempts int) bool {
	return false
}

// prepended counts the commits next has at the front that prev did not.
func prepended(prev, next []log.Commit) int { return 0 }

// grownForPrepends raises budget by the number of newly prepended commits.
func grownForPrepends(budget, prependedCommits int) int { return budget }

// reanchor resolves a commit hash inside a region.
func reanchor(hash string, commits []log.Commit) (int, bool) { return -1, false }
