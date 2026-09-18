package tui

// This file proves the pointer at the boundary the program itself uses: every
// leg drives Update with the message a terminal sends and reads the model's own
// state back — the focus, the selection, the cursor, the standing placement and
// the rendered frame — so the assertions are about the program a user runs and
// not about the helpers it is built from.
//
// Nothing here opens a terminal or a pty. The mouse messages are values, and
// every aimpoint is derived from the standing placement the composer drew (the
// block's own rect, the band offsets, the draw's own local-row mapping), so a
// layout change moves the test's aim with it rather than breaking it — which is
// also what makes these legs a proof of the geometry the reader sees and not of
// a second copy of it.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/electroheadfx/efx-next/internal/render"
)

// mouseClick presses the left button at a terminal cell and returns the command
// the update produced. It is the message a terminal with cell-motion reporting
// on sends, built by hand: the gesture is a value here, so no terminal is
// involved and the leg is headless.
func mouseClick(m *model, x, y int) tea.Cmd {
	_, cmd := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	return cmd
}

// mouseWheel turns the wheel at a terminal cell, down or up.
func mouseWheel(m *model, x, y int, button tea.MouseButton) tea.Cmd {
	_, cmd := m.Update(tea.MouseWheelMsg{X: x, Y: y, Button: button})
	return cmd
}

// plantMouseClock replaces the model's clock with one the test holds. The double
// click's window is a duration, and a leg that slept through it would be slow
// and flaky both; a pointer to the standing instant comes back so a leg can step
// the clock past the window without planting a second seam.
func plantMouseClock(m *model, at time.Time) *time.Time {
	now := at
	m.now = func() time.Time { return now }
	return &now
}

// mouseRowCell is the terminal cell a recap block draws one of its own rows at:
// the block's rect, the band offsets the frame spends above the block, and the
// draw's own local-row mapping — every term read off the standing placement, so
// the cell is the one the reader sees the row on.
//
// It refuses a row drawn outside the block's content window rather than aiming
// anyway: a cell that lands on the block's chrome or on its neighbour would make
// the caller's assertion about a row the click never named.
func mouseRowCell(t *testing.T, m *model, id string, row int) (int, int) {
	t.Helper()
	block := placedBlock(t, m, id)
	if row < 0 || row >= len(block.spec.rows) {
		t.Fatalf("the %q block draws %d rows; row %d is not one", id, len(block.spec.rows), row)
	}
	local := block.starts[row] - block.vp.YOffset() + 1
	if local < 1 || local > block.vp.Height() {
		t.Fatalf("the %q block's row %d is drawn at local row %d, outside its content window [1,%d]",
			id, row, local, block.vp.Height())
	}
	return block.x, m.bodyTop() + bandRow(m.recap.placement, block.y) + local
}

// mouseRowIndex is the index, in a block's own row list, of the first row
// satisfying pred: the way a leg names "the phase row for 2" without restating
// the page's row order.
func mouseRowIndex(t *testing.T, m *model, id, what string, pred func(recapRow) bool) int {
	t.Helper()
	for i, row := range placedBlock(t, m, id).spec.rows {
		if pred(row) {
			return i
		}
	}
	t.Fatalf("the %q block carries no %s; its rows read %v", id, what, rowTexts(placedBlock(t, m, id).spec.rows))
	return -1
}

// mouseCommitCell is the terminal cell the log draws commit i on: the rows' own
// row-to-commit mapping and the viewport's offset, which is exactly the
// arithmetic logClick inverts. The cell is always column 0 — the click's x is
// only ever bounds-checked on the log — so a leg can read the pointer's column
// straight off the body.
func mouseCommitCell(t *testing.T, m *model, commit int) (int, int) {
	t.Helper()
	row := m.rows.rowForCommit(commit)
	if row < 0 {
		t.Fatalf("the loaded window carries no commit %d", commit)
	}
	at := row - m.vp.YOffset()
	if at < 0 || at >= m.vp.Height() {
		t.Fatalf("commit %d's row %d sits outside the drawn window [%d,%d)",
			commit, row, m.vp.YOffset(), m.vp.YOffset()+m.vp.Height())
	}
	return 0, m.bodyTop() + at
}

// mouseLogModel is the log-side fixture: a loaded window with a raccord row
// under every commit, so a leg can aim at a line no click may select.
func mouseLogModel(t *testing.T, commits, raccords int) *model {
	t.Helper()
	m := newTestModel(render.Profile{})
	m.width, m.height = 80, 24
	m.setWindow(seqWindow(commits, raccords))
	return m
}

// TestMouseReportsCellMotion pins the wire everything else in this file stands
// on: the composed view asks the terminal for press, release and wheel reports
// and deliberately not for motion. A mode left at its zero value would turn
// every truth here off silently, which is why the field and these proofs are one
// unit; all-motion reporting is refused because a report per cell the pointer
// crosses is traffic the product has no answer for (T-260916il5-03).
func TestMouseReportsCellMotion(t *testing.T) {
	m := switchTestModel(t, 24)
	if got := m.View().MouseMode; got != tea.MouseModeCellMotion {
		t.Fatalf("View().MouseMode = %v, want tea.MouseModeCellMotion", got)
	}
}

// TestMouseLogClick is the log's click: the body line under the pointer goes
// through the rows' own mapping to a commit, and the cursor lands through the
// one landing path the movement keys use. Every line that is not a commit — a
// raccord row, the trailing status row, a line below the frame — is the row
// model's own answer, and nothing moves.
func TestMouseLogClick(t *testing.T) {
	t.Run("a commit line lands the cursor on it", func(t *testing.T) {
		m := mouseLogModel(t, 6, 1)
		m.cursor = 0
		x, y := mouseCommitCell(t, m, 4)
		mouseClick(m, x, y)
		if m.cursor != 4 {
			t.Errorf("the click left the cursor on commit %d, want the clicked 4", m.cursor)
		}
		if m.anchor != m.hashAt(m.cursor) {
			t.Errorf("the click left the anchor %q, want the landed commit's own hash %q", m.anchor, m.hashAt(m.cursor))
		}
	})

	t.Run("a raccord line is a no-op", func(t *testing.T) {
		m := mouseLogModel(t, 6, 1)
		m.cursor = 0
		// The raccord row is the commit's own continuation line: the row after
		// the first commit, which the row set maps to no commit at all.
		row := m.rows.rowForCommit(0)
		x, y := 0, m.bodyTop()+row+1-m.vp.YOffset()
		if _, ok := m.rows.commitAtRow(row + 1); ok {
			t.Fatalf("row %d is a commit row, so the leg would assert nothing", row+1)
		}
		mouseClick(m, x, y)
		if m.cursor != 0 {
			t.Errorf("a click on a raccord line moved the cursor to %d", m.cursor)
		}
	})

	t.Run("the trailing line is a no-op", func(t *testing.T) {
		m := mouseLogModel(t, 6, 1)
		m.cursor = 0
		// One row past the last loaded line, whatever that line carries: the
		// status row when there is one, the pane's empty tail otherwise. Both
		// are lines the row set does not contain.
		x, y := 0, m.bodyTop()+len(m.rows.rows)-m.vp.YOffset()+1
		mouseClick(m, x, y)
		if m.cursor != 0 {
			t.Errorf("a click past the loaded rows moved the cursor to %d", m.cursor)
		}
	})
}

// TestMouseRecapClick is the recap click's proof at the root: the block under
// the pointer takes the keyboard with the cursor it was left with, and the row
// under the pointer becomes the selection exactly when the level's own gate
// admits it. The click introduces no selectable kind — the gate it reads is the
// one the cursor path is built from.
func TestMouseRecapClick(t *testing.T) {
	t.Run("a phase row takes the focus and the selection", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		ids := m.recapSelectableIDs(placedBlock(t, m, recapBlockPhases).spec.rows)
		if len(ids) < 2 {
			t.Fatalf("the fixture's Phases block carries %d selectable rows; the leg needs two: %v", len(ids), ids)
		}
		// Aimed away from the standing selection, so the frame's own marker is
		// the thing that has to move.
		target := ids[1]
		if m.recap.selectedID == target {
			target = ids[0]
		}
		row := mouseRowIndex(t, m, recapBlockPhases, "phase row", func(r recapRow) bool { return r.id == target })
		x, y := mouseRowCell(t, m, recapBlockPhases, row)
		before := m.render()
		mouseClick(m, x, y)
		if m.recap.focus != recapBlockPhases {
			t.Errorf("the click left the focus in %q, want the block under the pointer %q",
				m.recap.focus, recapBlockPhases)
		}
		if m.recap.selectedID != target {
			t.Errorf("the click selected %q, want the clicked row %q", m.recap.selectedID, target)
		}
		if after := m.render(); after == before {
			t.Error("the frame is byte-identical after the click, so the marker never moved")
		}
	})

	t.Run("a block's own chrome takes the focus and no row", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		if m.recap.focus != recapBlockPhases {
			focusBlock(t, m, recapBlockPhases)
		}
		selected := m.recap.selectedID
		if selected == "" {
			t.Fatal("the Phases block stands with no selection, so the leg would assert nothing")
		}
		block := placedBlock(t, m, recapBlockPhases)
		// The block's first local row is its top rule, which carries the title
		// and no content line at all: the block is the hit and no row is.
		x, y := block.x, m.bodyTop()+bandRow(m.recap.placement, block.y)
		mouseClick(m, x, y)
		if m.recap.focus != recapBlockPhases {
			t.Errorf("the click moved the focus out of %q, want it kept there", recapBlockPhases)
		}
		if m.recap.selectedID != selected {
			t.Errorf("a click on the block's rule moved the selection %q -> %q", selected, m.recap.selectedID)
		}
	})

	t.Run("the page's own bands move nothing", func(t *testing.T) {
		m := planPageModel(t, planPageFixture())
		block := placedBlock(t, m, recapBlockExecution)
		focus, selected := m.recap.focus, m.recap.selectedID
		if len(m.recap.placement.head) == 0 {
			t.Fatal("the plan page draws no head rows; the leg needs its head band")
		}
		// The row of cells between the first band's two boxes: the Execution box's
		// right edge opens the shared gap, and the Status box must start past it or
		// the click below would land on a block instead of on the gap.
		status := placedBlock(t, m, recapBlockStatus)
		if status.x <= block.x+block.w {
			t.Fatalf("the first row's boxes touch (%d+%d against the next at %d): the leg has no gap cell to click",
				block.x, block.w, status.x)
		}
		for _, band := range []struct {
			what string
			x, y int
		}{
			{"the head band", block.x, m.bodyTop()},
			{"the gap between the first row's boxes", block.x + block.w, m.bodyTop() + bandRow(m.recap.placement, block.y)},
		} {
			mouseClick(m, band.x, band.y)
			if m.recap.focus != focus || m.recap.selectedID != selected {
				t.Errorf("a click on %s moved the focus %q -> %q or the selection %q -> %q",
					band.what, focus, m.recap.focus, selected, m.recap.selectedID)
			}
		}
	})

	t.Run("a click outside every rect moves nothing", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		focus, selected := m.recap.focus, m.recap.selectedID
		// One cell past the frame's right edge: inert by construction, because
		// every rect test is a containment test.
		mouseClick(m, m.width, m.bodyTop())
		if m.recap.focus != focus || m.recap.selectedID != selected {
			t.Errorf("a click beyond the frame moved the focus %q -> %q or the selection %q -> %q",
				focus, m.recap.focus, selected, m.recap.selectedID)
		}
	})
}

// TestMouseRecapDoubleClick is the synthesized double click: bubbletea reports
// no click count at any mouse mode, so the second half of the gesture is the
// same cell and the same button inside the window — and what it dispatches is
// the view's own Enter, reached through the key handler rather than by a second
// call beside it.
func TestMouseRecapDoubleClick(t *testing.T) {
	t.Run("a second click descends, and one outside the window does not", func(t *testing.T) {
		// Two models driven by the same keys: the clock is the only difference
		// between the descend and the miss, so the pair isolates the window.
		descend, _ := recapFixtureModel(t)
		plantMouseClock(descend, fixedNow)
		enterFixturePhase(t, descend, "2")
		row := mouseRowIndex(t, descend, recapBlockWaves, "plan row",
			func(r recapRow) bool { return r.kind == recapRowPlan })
		x, y := mouseRowCell(t, descend, recapBlockWaves, row)
		mouseClick(descend, x, y)
		if descend.recap.selectedID == "" {
			t.Fatalf("the first click selected no plan row; the block reads %v",
				rowTexts(descend.recapCursorRows()))
		}
		planID := descend.recap.selectedID
		mouseClick(descend, x, y)
		if descend.recap.level != recapLevelPlan || descend.recap.planID != planID {
			t.Fatalf("the second click left the recap at level %v plan %q, want the page for %q",
				descend.recap.level, descend.recap.planID, planID)
		}

		miss, _ := recapFixtureModel(t)
		now := plantMouseClock(miss, fixedNow)
		enterFixturePhase(t, miss, "2")
		mouseClick(miss, x, y)
		selected := miss.recap.selectedID
		*now = fixedNow.Add(mouseDoubleClickWindow + time.Millisecond)
		mouseClick(miss, x, y)
		if miss.recap.level != recapLevelPhase {
			t.Errorf("a click past the window descended to level %v", miss.recap.level)
		}
		if miss.recap.selectedID != selected {
			t.Errorf("the late click moved the selection %q -> %q", selected, miss.recap.selectedID)
		}
	})

	t.Run("a double click on a phase row is Enter's own result", func(t *testing.T) {
		clicked, _ := recapFixtureModel(t)
		plantMouseClock(clicked, fixedNow)
		row := mouseRowIndex(t, clicked, recapBlockPhases, "phase row",
			func(r recapRow) bool { return r.kind == recapRowPhase })
		x, y := mouseRowCell(t, clicked, recapBlockPhases, row)
		mouseClick(clicked, x, y)
		phase := clicked.recap.selectedID
		mouseClick(clicked, x, y)

		pressed, _ := recapFixtureModel(t)
		stepTo(t, pressed, phase)
		pressKey(pressed, enterMsg())

		if clicked.recap.level != pressed.recap.level || clicked.recap.phaseID != pressed.recap.phaseID {
			t.Errorf("the double click reached level %v phase %q, want the key's own %v %q",
				clicked.recap.level, clicked.recap.phaseID, pressed.recap.level, pressed.recap.phaseID)
		}
	})

	t.Run("the log's double click is a no-op", func(t *testing.T) {
		m := mouseLogModel(t, 6, 1)
		plantMouseClock(m, fixedNow)
		m.cursor = 0
		x, y := mouseCommitCell(t, m, 3)
		mouseClick(m, x, y)
		if m.cursor != 3 {
			t.Fatalf("the first click landed the cursor on commit %d, want 3", m.cursor)
		}
		mouseClick(m, x, y)
		if m.view != viewLog || m.mode != modeLog {
			t.Errorf("the double click left view %v mode %v, want the log untouched", m.view, m.mode)
		}
		if m.cursor != 3 {
			t.Errorf("the second click moved the cursor to %d, want Enter's own no-op at 3", m.cursor)
		}
	})

	t.Run("a third click opens a fresh window", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		plantMouseClock(m, fixedNow)
		row := mouseRowIndex(t, m, recapBlockPhases, "phase row",
			func(r recapRow) bool { return r.kind == recapRowPhase })
		x, y := mouseRowCell(t, m, recapBlockPhases, row)
		mouseClick(m, x, y)
		mouseClick(m, x, y) // the pair: this one descends
		if m.recap.level != recapLevelPhase {
			t.Fatalf("the double click did not descend: level %v", m.recap.level)
		}
		// The record is disarmed by the double click it produced, so the next
		// click is a fresh window's first half: it selects from the phase page's
		// own rows and descends into nothing on its own.
		ascend := m.recap.level
		mouseClick(m, x, y)
		if m.recap.level != ascend {
			t.Errorf("the third click descended on its own: level %v -> %v", ascend, m.recap.level)
		}
	})
}

// TestMouseWheel is the wheel's proof on both surfaces: it scrolls what is under
// the pointer and it moves nothing else. On the log it is the reader's own
// scroll — the offset is a second position the wheel owns, and the cursor stays
// where it was left (Pitfall 8). On the recap it is the block under the pointer,
// written back through the same store every other mutation writes.
func TestMouseWheel(t *testing.T) {
	t.Run("the log scrolls without moving the cursor", func(t *testing.T) {
		m := mouseLogModel(t, 40, 1)
		m.cursor = 0
		x, y := 0, m.bodyTop()
		mouseWheel(m, x, y, tea.MouseWheelDown)
		if got := m.vp.YOffset(); got == 0 {
			t.Fatal("the wheel left the log at the top of the loaded region")
		} else if got != m.vp.MouseWheelDelta {
			t.Errorf("the wheel scrolled the log to offset %d, want the component's own step %d",
				got, m.vp.MouseWheelDelta)
		}
		if m.cursor != 0 {
			t.Errorf("the wheel moved the cursor to %d", m.cursor)
		}
	})

	t.Run("a block scrolls without moving the focus or the selection", func(t *testing.T) {
		m := measuredFixtureModel(t, render.Profile{})
		m.Update(tea.WindowSizeMsg{Width: 45, Height: 24})
		block := placedBlock(t, m, recapBlockKPI)
		if block.vp.TotalLineCount() <= block.vp.Height() {
			t.Fatalf("the 45x24 KPI block fits its window (%d lines in %d); the leg needs overflow",
				block.vp.TotalLineCount(), block.vp.Height())
		}
		focus, selected := m.recap.focus, m.recap.selectedID
		// A cell on the block's own body: the title row, which is the block's
		// hit even though it is not one of its content rows.
		x, y := block.x, m.bodyTop()+bandRow(m.recap.placement, block.y)
		mouseWheel(m, x, y, tea.MouseWheelDown)
		if got := blockOffset(m, recapBlockKPI); got == 0 {
			t.Error("the wheel left the block where it was")
		} else if got != block.vp.MouseWheelDelta {
			t.Errorf("the wheel scrolled the block to offset %d, want the component's own step %d",
				got, block.vp.MouseWheelDelta)
		}
		if m.recap.focus != focus || m.recap.selectedID != selected {
			t.Errorf("the wheel moved the focus %q -> %q or the selection %q -> %q",
				focus, m.recap.focus, selected, m.recap.selectedID)
		}
		// The place is written back the way every mutation writes it, so a
		// resize re-publishes the block where the wheel left it (D-06).
		if got := m.recap.cursors[m.recapSlot()].places[recapBlockKPI].offset; got == 0 {
			t.Error("the scroll was not stored under the block's own place")
		}
	})
}

// TestMouseStackedTier is the narrow tier's proof: at 45x24 the measured fixture
// stacks its blocks one per column, so each is the only rect on its rows and a
// click on a block's own first content row focuses exactly that block. It is the
// same hit test as the wide tier's — the rects are the placement's, never a
// second layout — which is what the leg is here to hold.
func TestMouseStackedTier(t *testing.T) {
	m := measuredFixtureModel(t, render.Profile{})
	m.Update(tea.WindowSizeMsg{Width: 45, Height: 24})
	if got := placedColumnCount(m.recap.placement); got != 1 {
		t.Fatalf("the 45x24 fixture drew %d columns; the leg needs the stacked tier", got)
	}
	// The blocks that draw a content row of their own: the KPI block's first row
	// is a figure and the Phases block's first row is a phase, so the two legs
	// cover both a block that selects nothing and one that does.
	for _, id := range []string{recapBlockKPI, recapBlockPosition, recapBlockPhases, recapBlockWarming} {
		block := placedBlock(t, m, id)
		if len(block.spec.rows) == 0 {
			t.Fatalf("the %q block drew no rows; the leg cannot aim at it", id)
		}
		x, y := mouseRowCell(t, m, id, 0)
		mouseClick(m, x, y)
		if m.recap.focus != id {
			t.Errorf("a click on the %q block's own first row left the focus in %q", id, m.recap.focus)
		}
	}
}

// TestMouseGuards is the hostile-input story: below the frame's floor no
// placement stands and the body is the guard copy, and in the help overlay and
// in the prompt the band belongs to another surface. Every one of those is inert
// and none of them panics.
func TestMouseGuards(t *testing.T) {
	t.Run("below the guard floor", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		m.Update(tea.WindowSizeMsg{Width: 20, Height: 3})
		focus, selected := m.recap.focus, m.recap.selectedID
		mouseClick(m, 3, 1)
		mouseWheel(m, 3, 1, tea.MouseWheelDown)
		if m.recap.focus != focus || m.recap.selectedID != selected {
			t.Errorf("a click below the floor moved the focus %q -> %q or the selection %q -> %q",
				focus, m.recap.focus, selected, m.recap.selectedID)
		}
	})

	t.Run("the help overlay", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		focus, selected := m.recap.focus, m.recap.selectedID
		block := placedBlock(t, m, recapBlockPhases)
		row := mouseRowIndex(t, m, recapBlockPhases, "phase row", func(r recapRow) bool { return r.id != "" })
		x, y := mouseRowCell(t, m, recapBlockPhases, row)
		pressKey(m, keyMsg('?'))
		if m.mode != modeHelp {
			t.Fatalf("`?` left the model in mode %v, want the help overlay", m.mode)
		}
		mouseClick(m, x, y)
		mouseWheel(m, block.x, m.bodyTop(), tea.MouseWheelDown)
		if m.recap.focus != focus || m.recap.selectedID != selected {
			t.Errorf("a click in the help overlay moved the focus %q -> %q or the selection %q -> %q",
				focus, m.recap.focus, selected, m.recap.selectedID)
		}
	})

	t.Run("the prompt", func(t *testing.T) {
		m := mouseLogModel(t, 6, 1)
		m.cursor = 0
		x, y := mouseCommitCell(t, m, 4)
		pressKey(m, keyMsg('/'))
		if m.mode != modePrompt {
			t.Fatalf("`/` left the model in mode %v, want the prompt", m.mode)
		}
		mouseClick(m, x, y)
		mouseWheel(m, x, y, tea.MouseWheelDown)
		if m.mode != modePrompt {
			t.Errorf("a click closed the prompt: mode %v", m.mode)
		}
		if m.cursor != 0 {
			t.Errorf("a click in the prompt moved the cursor to %d", m.cursor)
		}
	})

	t.Run("the other buttons are inert", func(t *testing.T) {
		m, _ := recapFixtureModel(t)
		focus, selected := m.recap.focus, m.recap.selectedID
		row := mouseRowIndex(t, m, recapBlockPhases, "phase row", func(r recapRow) bool { return r.id != "" })
		x, y := mouseRowCell(t, m, recapBlockPhases, row)
		for _, button := range []tea.MouseButton{tea.MouseRight, tea.MouseMiddle} {
			m.Update(tea.MouseClickMsg{X: x, Y: y, Button: button})
		}
		m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
		if m.recap.focus != focus || m.recap.selectedID != selected {
			t.Errorf("a right or middle click moved the focus %q -> %q or the selection %q -> %q",
				focus, m.recap.focus, selected, m.recap.selectedID)
		}
	})
}

// TestMouseLeavesTheTreeAlone is the read-only truth, asserted where it can be
// asserted cheaply: driving every gesture this file exercises at a model whose
// project root is a real directory leaves that directory byte-identical — no
// file created, none written, none removed — because no pointer path holds a
// writer of any kind.
func TestMouseLeavesTheTreeAlone(t *testing.T) {
	root, parsed := parseRecapFixture(t)
	before := fixtureTree(t, root)

	// The model over the very tree that was snapshotted, so the assertion is
	// about the directory the gestures were driven against.
	m := renderRecapModel(t, parsed)
	block := placedBlock(t, m, recapBlockPhases)
	row := mouseRowIndex(t, m, recapBlockPhases, "phase row", func(r recapRow) bool { return r.id != "" })
	x, y := mouseRowCell(t, m, recapBlockPhases, row)
	mouseClick(m, x, y)
	mouseClick(m, x, y)
	mouseWheel(m, block.x, m.bodyTop(), tea.MouseWheelDown)
	mouseClick(m, 0, m.bodyTop())

	if after := fixtureTree(t, root); after != before {
		t.Errorf("the pointer wrote to the tree it was reading:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// fixtureTree is a directory's whole contents — every path and every file's
// bytes — as one comparable string. It is the read-only legs' instrument: a
// snapshot a gesture must leave byte-identical, taken with the walk the shape of
// a real tree needs.
func fixtureTree(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		fmt.Fprintf(&b, "%s %v\n", rel, entry.IsDir())
		if entry.IsDir() {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		fmt.Fprintf(&b, "%s\n", data)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	return b.String()
}
