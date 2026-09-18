// Package measured holds the values efx-next derives by looking at the machine
// rather than at `.planning/` — the working tree's shape, the lines of code in
// HEAD, the last build's error count — each together with the instant it was
// derived.
//
// It is a package of its own for one structural reason. D-13 makes measured
// values dashboard-only: they must never reach `recap --json` or the text
// mirror. Those surfaces serialize gsd.Model, so a value gsd.Model can never
// hold is a value they cannot serialize — the separation is enforced by the
// import graph rather than by a convention someone has to remember. Nothing
// here is imported by internal/gsd.
//
// The separation is the whole claim; the package reads what it measures. It
// reads the project configuration (config.go), walks a commit's blobs
// (loc.go) and runs the user's build and test commands (runner.go), and every
// one of those is a read of a thing the user owns rather than a write of a
// thing the tool does. What the separate package buys is that none of it can
// reach a serializer: the values travel to the dashboard's own model, and the
// import graph is what keeps them there.
package measured

import (
	"time"

	"github.com/electroheadfx/efx-next/internal/git"
)

// Measurement is a value's provenance: the instant it was derived.
//
// It is carried with the value rather than with the display because KPI-06
// requires every measured figure to show its own age, and D-17 requires that
// age to be the figure's own. A renderer handed a value that carries no instant
// can only render it as if it were timeless, and a figure the display cannot
// date is a figure the display must not show.
type Measurement struct {
	At time.Time
}

// GitState is the working tree's shape relative to HEAD — the three figures
// D-11 defines, as git.StatusCounts — together with the instant the traversal
// that produced it returned.
//
// MeasuredAt is a field of the value rather than of the frame, so the type
// itself is the guarantee T-05-05 asks for: no rendering path can produce a
// count without an instant to date it by. The counts are integers, never the
// porcelain's own bytes, so nothing a repository wrote can reach a renderer by
// this route.
type GitState struct {
	Counts     git.StatusCounts
	MeasuredAt time.Time
}
