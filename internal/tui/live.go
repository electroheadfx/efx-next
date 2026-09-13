package tui

// This file is the view's liveness state machine: D-02's follow/freeze
// decision, D-03's cumulative `+N new` counter and the two precedence lists
// the frame is assembled from (the footer's state zone here, the banner row
// below). Everything here is a pure function of the model the update goroutine
// has written: no timer, no goroutine, no clock read, no process — so it is
// testable without a tea.Program.
//
// The discipline the whole file exists to keep is Pitfall 4's: a tick may
// mutate row strings, but frame assembly must never read the clock, or an
// idle program turns into a 60 fps write loop.

import (
	"fmt"

	"github.com/lmarques/efx-next/internal/log"
)

// atTop reports whether the body is looking at the top of the loaded region.
// The freeze state is not a separate flag: it *is* the offset (decision lock,
// D-02), so a counter saying "there is new history above" and an offset saying
// "the user is at the top" can never disagree.
func atTop(offset int) bool { return offset <= 0 }

// observeArrival folds one arriving window into the freeze decision. It must
// run before the model adopts the window: the count is the leading commits the
// arriving window has that the loaded one did not (02-03's `prepended`, reused
// — never a second comparison), and the frozen question is the offset the user
// is looking at right now.
//
// While the view sits at the top the counter is deliberately left at zero: the
// prepends ride the view — the cursor keeps *its* commit through the receipt
// path's identity anchor — so there is nothing to announce (D-02).
func (m *model) observeArrival(next log.Window) {
	if n := prepended(m.win.Commits, next.Commits); n > 0 && !atTop(m.vp.YOffset()) {
		m.newCount += n
	}
}

// clearNew resets the counter. It is called whenever the body reaches the top
// — by `g`, by any movement that lands there, or by a resize — so LOG-08's
// invariant ("a non-zero counter implies a non-zero offset") holds for every
// key sequence rather than only for the jump.
func (m *model) clearNew() { m.newCount = 0 }

// newCountLabel is the counter's string: `+N new` for a positive count and the
// empty string otherwise. There is no singular branch to get wrong — the label
// is plural-neutral by construction (UI-SPEC Copywriting Contract).
func newCountLabel(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf("+%d new", n)
}

// footerState is the state zone's single precedence list, written down once so
// no later plan invents a fourth ordering. In order:
//
//  1. the copy confirmation — LOG-11, plan 02-06;
//  2. the in-flight `searching...` literal — LOG-10, plan 02-06;
//  3. the `filter:` marker — LOG-10, plan 02-06;
//  4. the `HEAD not loaded - r refreshes` notice — this plan, held in m.state;
//  5. the `+N new` counter — LOG-08, this plan.
//
// Degradation is not in this list: watcher death and reduced coverage own the
// banner row above the body, never the footer (D-12).
func (m *model) footerState() string {
	if m.state != "" {
		return m.state
	}
	return newCountLabel(m.newCount)
}
