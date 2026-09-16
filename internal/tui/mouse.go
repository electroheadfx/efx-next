package tui

// This file owns the pointer: the one place a mouse message is read, the one
// place a terminal cell is turned into a block, a row or a commit, and the one
// place a synthesized double click becomes the Enter the keyboard would have
// sent.
//
// Three rules bind every path here.
//
// The pointer is additive. The keyboard stays authoritative: no gesture here
// removes a binding or moves a cursor the keys could not have moved, and a pane
// whose terminal never reports a pointer loses nothing. The mouse adds no
// selectable kind either — a click moves the selection exactly where the model's
// own identity-and-kind gate already allows a movement key to land, so the
// pointer cannot reach a row the keyboard could not.
//
// The geometry is read off the frame on screen. A click resolves against the
// standing placement — the very blocks the composer drew and the cursor's follow
// measured — never against a second build of the page, for the reason
// recapCursorRows states: a click resolved somewhere else would move a cursor
// the reader cannot see.
//
// Nothing here writes anything but the model's own frame, cursor and focus
// state. The product stays read-only, and no gesture is read while a frame is
// being drawn — the whole path runs on the update goroutine, in Update.

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// mouseDoubleClickWindow is how long a left click stays the first half of a
// double click. bubbletea reports no click count at any mouse mode, so the
// gesture's second half is synthesized here by comparing two clicks' cells and
// instants — and the instant comes from the model's own clock seam (m.now), so
// a test plants the window rather than sleeping through it.
//
// The number is a gesture's, not a tuning knob: half a second is the interval a
// double click is conventionally recognised within, and it is deliberately
// short because the second click commits an action the first click's selection
// chose — a long window would turn two unrelated clicks into a descent.
const mouseDoubleClickWindow = 500 * time.Millisecond

// mouseState is the synthesized double click's memory: the instant, the cell and
// the button of the last left click, plus whether that click is still eligible
// to pair. One gesture is remembered and the record is disarmed by the double
// click it produces, so a third click opens a fresh window rather than chaining
// into a second action.
type mouseState struct {
	at     time.Time
	x, y   int
	button tea.MouseButton
	armed  bool
}

// updateMouse is the pointer's single entry point, reached from Update's mouse
// case. A click is the gesture's first half; the wheel scrolls what is under the
// pointer; a release and a motion are nothing at all — the release is what the
// click already meant, and hover has no behavior anywhere in the product, which
// is why the app asks for cell-motion reporting and not all-motion
// (mouseDoubleClickWindow's neighbours in view.go record the decision).
func (m *model) updateMouse(msg tea.MouseMsg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		return m.updateMouseClick(tea.Mouse(msg))
	case tea.MouseWheelMsg:
		return m.updateMouseWheel(msg)
	}
	return nil
}

// bodyTop is the frame row the body band opens at: the bands render() draws
// above it — the banner row while it is visible, and the recap's breadcrumb on
// that view alone — and nothing else. It is the whole of the pointer's vertical
// offset arithmetic, and it is derived from the same two predicates render()
// branches on, so the two cannot disagree about where the body starts.
func (m *model) bodyTop() int {
	top := 0
	if m.bannerVisible() {
		top++
	}
	if m.view == viewRecap {
		top++
	}
	return top
}

// updateMouseClick is the left click's path: the focus and the selection the
// cell names, then — when the cell was already clicked inside the window — the
// Enter the current view would have sent.
//
// The guards are the whole of the hostile-input story, and every one of them is
// a bound rather than a heuristic (T-260916il5-01): below the frame's floor the
// body is the guard copy and no block stands; in the help overlay and in the
// prompt the band belongs to another surface, whose keys are its own; a click
// that names no block at all is a miss, handled where the rects are, while a
// click inside a block on a row of its chrome enters the block and selects
// nothing. A coordinate outside the terminal's own is inert by construction,
// because every rect test below is a containment test.
//
// The window's bounds are checked before the body is read, so a message from a
// terminal that has not resized yet — the 0x0 the model opens on — is nothing at
// all rather than a hit test against a frame that does not exist.
func (m *model) updateMouseClick(mouse tea.Mouse) tea.Cmd {
	if mouse.Button != tea.MouseLeft {
		// Only the left button acts. The right and the middle are deliberately
		// nothing: the product's grammar has one click and one wheel, and
		// inventing a second meaning for a button no surface documents would be a
		// binding the reader had no way to learn.
		return nil
	}
	if m.width < minWidth || m.height < minHeight {
		return nil
	}
	if m.mode == modeHelp || m.mode == modePrompt {
		return nil
	}
	double := m.mouseArmed(mouse)
	// A click is a user input like a keypress, so a stale copy confirmation dies
	// on it for the reason updateKey's first line records.
	m.clearCopy()

	var cmd tea.Cmd
	if m.view == viewRecap {
		m.recapClick(mouse.X, mouse.Y)
	} else {
		cmd = m.logClick(mouse.X, mouse.Y)
	}
	if double {
		// The view's own Enter, through the view's own handler — the recap
		// descends into a phase or a plan or folds a wave header, and the log,
		// whose only Enter belongs to the prompt, does nothing. Routing through
		// the key handler rather than calling descend is what keeps a future
		// Enter change moving both halves of the gesture.
		if _, enter := m.updateKey(tea.KeyPressMsg{Code: tea.KeyEnter}); enter != nil {
			cmd = tea.Batch(cmd, enter)
		}
	}
	return cmd
}

// mouseArmed reports whether this click is a double click's second half — the
// same cell, the same button, and an instant within the window of the last one —
// and records the click either way. The record is disarmed by the double click
// it produced and armed by every other click, so a third click in a row starts a
// fresh window instead of chaining into a second action.
//
// A clock that reads before the recorded instant (a seam a test may plant, a
// system clock that stepped) can only ever decline to pair: it is not a double
// click, and the record is rewritten. Nothing here can block input — the worst
// an absent or stray clock does is fail to pair two clicks (T-260916il5-02).
func (m *model) mouseArmed(mouse tea.Mouse) bool {
	now := m.now()
	double := m.mouse.armed &&
		mouse.X == m.mouse.x && mouse.Y == m.mouse.y &&
		mouse.Button == m.mouse.button &&
		!now.Before(m.mouse.at) && now.Sub(m.mouse.at) <= mouseDoubleClickWindow
	m.mouse = mouseState{at: now, x: mouse.X, y: mouse.Y, button: mouse.Button, armed: !double}
	return double
}

// logClick is the log's body click: the body line under the pointer, resolved
// through the rows' own row-to-commit mapping, then the cursor lands through the
// one landing path every movement key uses (land) — never a direct write of
// m.cursor, so the anchor, the follow and the load decision all move as one.
//
// A raccord row and the trailing status row are no-ops, and they are the row
// model's own answer rather than a condition here: commitAtRow reports a commit
// only for a line one stands on, and the status row is one more content line the
// row set does not contain at all (row.go, view.go's body).
func (m *model) logClick(x, y int) tea.Cmd {
	if x < 0 || x >= m.width {
		return nil
	}
	top := m.bodyTop()
	if y < top {
		return nil
	}
	commit, ok := m.rows.commitAtRow(m.vp.YOffset() + (y - top))
	if !ok {
		return nil
	}
	return m.land(commit)
}

// recapClick is the recap's body click: the block under the pointer takes the
// keyboard with the cursor it was left with, and the row the click landed on
// becomes the selection exactly when a movement key could have landed on it —
// the row's own identity and the level's own kind gate, together, which is the
// same two-part rule the cursor path is built from (recapSelectable,
// recapSelectableIDs). The click therefore introduces no selectable kind: on the
// KPI block's two figures, which carry no identity, it focuses and selects
// nothing, and on its command rows it selects exactly what a press of j would.
// A click on a block's own chrome — its rule, its title — is that block's hit
// with no row at all: the focus moves and the selection is the one the block was
// left with, which is what a reader who clicks a box's border asks for.
//
// One publish per click, because the publish is the frame's single write path:
// the focus, the selection, the placement and the marker are resolved against
// the page in one pass, and the block's place is stored from the very viewports
// the composer read.
func (m *model) recapClick(x, y int) {
	block, row, ok := m.recapHit(x, y)
	if !ok {
		return
	}
	m.recap.focus = block.spec.id
	m.recap.selectedID = m.recap.cursors[m.recapSlot()].places[block.spec.id].cursor
	if row.id != "" && m.recapSelectable(row.kind) {
		m.recap.selectedID = row.id
	}
	m.recapPublish()
}

// recapHit resolves a terminal cell to the recap block drawn under it and, when
// the cell lands on a line of that block's own content, the row that line
// carries. It reads the standing placement — the frame on screen — and it is
// the whole of the pointer's horizontal and in-band arithmetic; the vertical
// half is bodyTop above.
//
// The block and the row are two separate answers, and the difference is the
// whole of what the chrome does: a cell inside a block's rect is that block's
// hit even when its local row draws chrome rather than content — a boxed
// block's rules, an unboxed block's title, a line past the content's end — and
// such a cell enters the block with the cursor it was left with and selects
// nothing (the row comes back zero, whose empty identity no gate admits). A
// cell that holds no rect at all is no block: the page's head band, its card
// band, the gap between two columns, and anything outside the frame's own
// bounds. The caller then moves nothing, which is what keeps a click on the
// page's own chrome from becoming a selection.
func (m *model) recapHit(x, y int) (recapPlacedBlock, recapRow, bool) {
	band := m.recap.placement
	bandTop := len(band.head) + len(band.cards)
	local := y - m.bodyTop() - bandTop
	if local < 0 {
		return recapPlacedBlock{}, recapRow{}, false
	}
	for i := range band.blocks {
		block := band.blocks[i]
		if x < block.x || x >= block.x+block.w {
			continue
		}
		if local < block.y || local >= block.y+block.h {
			continue
		}
		line, ok := recapBlockContentLine(block, local-block.y)
		if !ok {
			// The pointer is inside the block but on its chrome: the block is
			// the hit and no row is.
			return block, recapRow{}, true
		}
		at, ok := recapRowAtLine(block.starts, line)
		if !ok || at >= len(block.spec.rows) {
			return block, recapRow{}, true
		}
		return block, block.spec.rows[at], true
	}
	return recapPlacedBlock{}, recapRow{}, false
}

// updateMouseWheel routes a wheel message to what is under the pointer: the
// log's viewport at the log level, the block under the pointer on the recap. It
// is the same two-layer shape the click has — one entry point, one owner per
// view — and neither layer moves the focus, the selection or the cursor.
func (m *model) updateMouseWheel(mouse tea.MouseWheelMsg) tea.Cmd {
	if m.width < minWidth || m.height < minHeight {
		return nil
	}
	if m.mode == modeHelp || m.mode == modePrompt {
		return nil
	}
	if m.view != viewRecap {
		return m.logWheel(mouse)
	}
	return m.recapWheel(mouse)
}

// logWheel is the log's first reader-owned scroll: the wheel is handed to the
// viewport's own handling, and the cursor stays where it was left. The log's
// motion is the cursor's (Pitfall 8) and the wheel does not move it — what the
// wheel moves is the offset, which is a second, independent position the reader
// may hold.
//
// Reaching the top is what clears the arrival counter, exactly as it does when
// a movement key lands there (D-02's freeze state is the offset itself, so a
// scroll to the top is the same event whichever hand produced it).
func (m *model) logWheel(mouse tea.MouseWheelMsg) tea.Cmd {
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(mouse)
	if atTop(m.vp.YOffset()) {
		m.clearNew()
	}
	return cmd
}

// recapWheel scrolls the block under the pointer and writes its place back the
// way every other mutation writes it: the viewport is the truth, recapRepaint
// re-composes the standing placement from it, and recapStore records the offset
// under the block's own place so a resize or a refresh returns the reader to it
// (D-06).
//
// The focus and the selection are deliberately untouched — the block the wheel
// scrolls need not be the focused one, and a scroll is not a way to change what
// is selected. Reads and mutations go through the standing placement's own
// block, whose viewport is a pointer, so the scroll lands on the block the
// composer drew.
func (m *model) recapWheel(mouse tea.MouseWheelMsg) tea.Cmd {
	block, _, ok := m.recapHit(mouse.X, mouse.Y)
	if !ok || block.vp == nil {
		return nil
	}
	var cmd tea.Cmd
	*block.vp, cmd = block.vp.Update(mouse)
	m.recapRepaint()
	m.recapStore()
	return cmd
}
