---
phase: 02-live-log-view
reviewed: 2026-09-13T19:10:09Z
depth: standard
files_reviewed: 37
files_reviewed_list:
  - cmd/efx-next/main.go
  - go.mod
  - go.sum
  - internal/follow/follow_test.go
  - internal/follow/follow.go
  - internal/git/search_test.go
  - internal/git/search.go
  - internal/log/parse_test.go
  - internal/log/parse.go
  - internal/render/text_test.go
  - internal/render/text.go
  - internal/tui/filter_test.go
  - internal/tui/filter.go
  - internal/tui/golden_test.go
  - internal/tui/gutter_test.go
  - internal/tui/gutter.go
  - internal/tui/keys.go
  - internal/tui/layout_test.go
  - internal/tui/layout.go
  - internal/tui/live_test.go
  - internal/tui/live.go
  - internal/tui/model_test.go
  - internal/tui/model.go
  - internal/tui/row_test.go
  - internal/tui/row.go
  - internal/tui/view_test.go
  - internal/tui/view.go
  - internal/tui/testdata/compact-30x10.golden
  - internal/tui/testdata/compact-44x20.golden
  - internal/tui/testdata/full-45x24.golden
  - internal/tui/testdata/guard-10x2.golden
  - internal/tui/testdata/guard-20x3.golden
  - internal/tui/testdata/live-log-24x4.golden
  - internal/tui/testdata/live-log-80x24.golden
  - internal/tui/testdata/search-zero-matches.golden
  - test/tui_pty_test.go
findings:
  critical: 2
  warning: 1
  info: 5
  total: 8
status: issues_found
---

# Phase 02: Code Review Report

**Reviewed:** 2026-09-13T19:10:09Z
**Depth:** standard
**Files Reviewed:** 37
**Status:** issues_found

## Summary

Phase 02's implementation is structurally strong: the liveness discipline (one watcher, debounce,
fingerprint gate, double-read guard, exactly two wake-ups) holds together; the parse boundary
sanitization and the git argv discipline (`--fixed-strings`, `--grep=`, `--author=`, `--` before the
path, no shell) are correct and were probed for injection/path-traversal escapes without finding any;
the guard frame, tier selection, pinned gutter math and footer ladder are consistent. `go build`,
`go vet` and `go test ./internal/tui/ -count=1` are all green.

Two defects nevertheless ship-visible incorrect behavior, and one race leaves the footer advertising
a filter the body does not have. Both blockers are invisible to the phase's own test suite: the
selection tests assert the cursor *index*, never the rendered marker, and no golden/test frame
exercises help mode above the 24x4 floor the UI-SPEC names. Evidence below was produced with
read-only overlay-injected adversarial tests (temporary files under `/tmp`, repository untouched).

## Narrative Findings (AI reviewer)

## Critical Issues

### CR-01: The selection marker never moves on plain cursor movement

**File:** `internal/tui/model.go:1044-1051` (`land`), `internal/tui/model.go:700` (`syncBody`), `internal/tui/gutter.go:85-102` (`makeGutter`)

**Issue:** Every movement key (`j`/`k`, arrows, `g`/`G`/`H`, page/half-page) funnels through
`land()`, which updates `m.cursor`, `m.anchor` and the viewport's Y offset — but never rebuilds the
viewport's `LeftGutterFunc`. That closure is created in exactly one place, `syncBody()`
(model.go:700), and it captures the cursor row **by value**:

```go
// model.go:700 (only assignment in the codebase)
m.vp.LeftGutterFunc = makeGutter(m.rows.rows, m.rows.rowForCommit(m.cursor), gw, m.profile)

// gutter.go:96 — cursorRow is a captured int, frozen at syncBody() time
if ctx.Index == cursorRow { cell = marker }
```

`syncBody()` is reached from `setWindow` (arrival), resize, pan and the label tick — every path
except the one the user drives: `land()` (verified by grep: no movement path calls `syncBody`). So
after `j`, the model's cursor is right, `YOffset` is right, but the rendered `>` still marks the
commit that was selected when the frame was last synced. `selectedCommit()` (used by `y`) reads
`m.cursor`, so `y` copies a commit the screen does not mark. The marker only snaps correct when an
unrelated event (a load, a resize, a 60 s tick, a pan) happens to call `syncBody`.

**Evidence (overlay-injected test, 80x24, golden window, single `j`):**

```
before j: cursor=0 row=0 row0=">*   aaa1111 - (2 hours ago) merge: wire the follower ..."
after  j: cursor=1 row=2
```

The frame is byte-identical before and after, and the marker is still on row 0 — the cursor's row
(2) carries no marker. `TestCursorSteps` and `TestGutterPinned` pass because they assert the cursor
index / pan-offset behavior, never the rendered marker after movement.

**Fix:** Sync the gutter from `land()` once the cursor is committed. The minimal change:

```go
func (m *model) land(i int) tea.Cmd {
	m.fillAttempts = 0
	m.state = ""
	m.cursor = m.rows.clampCommit(i, m.rows.commits())
	m.anchor = m.hashAt(m.cursor)
	m.syncBody() // marker must follow the cursor, not the last full resync
	m.followCursor()
	return m.maybeLoad()
}
```

If rebuilding the content on every keypress is unwanted, the structurally better fix is to stop
capturing the cursor row by value: pass the row through model state the closure reads at call time
(e.g. have `m` own the `GutterFunc` and read `m.rows.rowForCommit(m.cursor)` inside it, or capture a
pointer to the cursor row that `land()` updates). Either way, the invariant to restore is "exactly
one row carries the marker, and it is `m.rows.rowForCommit(m.cursor)`" as stated in the UI-SPEC
("Selection is the gutter marker `>` in column 1 ... Exactly one row carries it").

### CR-02: The help overlay is not viewport-backed; at the 24x4 floor the renderer drops its top groups

**File:** `internal/tui/view.go:145-150` (`body`), `internal/tui/view.go:337-356` (`helpBody`), `internal/tui/model.go:781-788` (help-mode key inertness)

**Issue:** The UI-SPEC's Help-mode table (02-UI-SPEC.md:224-230) requires the overlay to be
"viewport-backed so it works down to the 24×4 floor", with `j`/`k`, `space`/`b`, `ctrl+u`/`ctrl+d`,
`h`/`l` scrolling and panning "the help overlay's own viewport". The implementation instead returns
`helpBody()` split into lines and unclamped — `body()` (view.go:145-150) hands it straight to the
frame with no viewport and no cut, and `updateKey` swallows every help-mode key but `?`/`esc`/`q`
(and `ctrl+c`), so the spec'd scroll keys are inert.

At `W < 60` the single-column overlay is 19 lines (all seven binding groups plus the grammar line) —
more than the body band for any frame height under 20. bubbletea's renderer draws the view into a
fixed screen buffer and, when the frame is taller than the screen, **drops the top lines**
(`cursedRenderer.flush`, `cursed_renderer.go:347-351` in bubbletea v2.0.9:
`s.cellbuf.Lines = s.cellbuf.Lines[frameHeight-s.height:]`). The result at the declared floor is that
Move/Page/Pan — the first groups a user opens `?` to read — are the lines that get cut, and there is
no way to scroll to them.

**Evidence (overlay-injected test, 24x4, golden window, after `?`):**

```
help frame at 24x4: 20 rows
```

20 rows (19 content + footer) rendered into a 4-row pane; the renderer keeps only the last 4. A
second probe confirmed the frame is byte-identical after every spec'd scroll key, i.e. the overlay
cannot be scrolled at any size.

The existing tests miss this by construction: `TestHelpMode`'s "overlay at the 24x4 floor" only
asserts the grammar line is present and the footer is last (no height assertion); `TestMode` pins the
scroll keys as inert; `TestFooterFits` explicitly excludes help frames from its `len(rows) == h`
check.

**Fix:** Make help mode own a real viewport (or cut to the band) and route the spec'd keys to it:

```go
// help mode: size a viewport to the body band at setWindow/resize time
m.helpVp.SetWidth(m.width)
m.helpVp.SetHeight(m.paneRows() - footerHeight) // same band math as the body
m.helpVp.SetContent(m.helpBody())

// body()
if m.mode == modeHelp {
	return strings.Split(m.helpVp.View(), "\n")
}

// updateKey, modeHelp: forward j/k/space/b/ctrl+u/ctrl+d/h/l to m.helpVp
```

Then add a golden fixture for `?` at 24x4 (and, say, 24x8) asserting the frame height equals `H` and
that the first line is `?` overlay content, not a dropped-band artifact.

## Warnings

### WR-01: A filter applied during an in-flight refresh can leave the `filter:` marker over an unfiltered body

**File:** `internal/follow/follow.go:278-284` (`ForceRefresh`), `internal/tui/model.go:963-985` (`startSearch`), `internal/tui/model.go:534` (`setWindow`), `internal/follow/follow.go:379` (`onTick` gate)

**Issue:** `startSearch` sets `m.searching = true`, stores the spec via `SetQuery`, then calls
`f.ForceRefresh` on a goroutine. `ForceRefresh` silently returns `nil` when a debounced refresh
already holds `refreshMu`:

```go
// follow.go:278-284
func (f *Follower) ForceRefresh(ctx context.Context) error {
	if !f.refreshMu.TryLock() {
		return nil // silent no-op
	}
	...
}
```

The in-flight extraction snapshotted `query == nil` under `f.mu` before `SetQuery` ran, so the
window it emits is unfiltered. `setWindow` then clears `m.searching` (model.go:534) — "any arriving
window ends both in-flight states" — while `m.filterMarker` stays set, so the footer reads
`filter:...` over an unfiltered body. Recovery is blocked, not deferred: the in-flight refresh stores
`f.lastFP` for the current repository state, and `onTick`'s gate (`if fp == f.lastFP { return }`,
follow.go:379) refuses to re-extract until the repository actually changes. The `r` key can force a
retry, but the natural user response — pressing `/` again — clears the prompt value
(`openPrompt`), so the query must be retyped blind.

**Fix:** Make the skip observable and the query sticky, e.g.:

```go
// follow.go
var ErrRefreshBusy = errors.New("refresh in flight")

func (f *Follower) ForceRefresh(ctx context.Context) error {
	if !f.refreshMu.TryLock() {
		return ErrRefreshBusy
	}
	defer f.refreshMu.Unlock()
	return f.refresh(ctx)
}
```

and in `startSearch`, on `ErrRefreshBusy`, mark a pending-query flag that the refresh path honors
after it releases `refreshMu` (or leave `m.searching` set and retry once the in-flight window
arrives). Simplest alternative: have `SetQuery` set a `dirty` flag that `onTick`/`emitWindow`
consults so an unchanged fingerprint still re-extracts after a query change — this keeps the
correction inside the follower, where the state that races actually lives. Also worth an explicit
test: `fakeFollower.ForceRefresh` returning the busy sentinel followed by an unfiltered
`windowMsg` should not leave `searching == false` with a non-empty `filterMarker` and no retry.

## Info

### IN-01: Dead code — one exported-ish helper with zero callers and three test-only helpers

**File:** `internal/tui/model.go:731`, `internal/tui/row.go:70`, `internal/tui/row.go:175`, `internal/tui/row.go:194`

**Issue:** `model.bodyRows()` has no callers anywhere (test or non-test); `row.line()` (row.go:70),
`rowSet.commitAtRow` (row.go:175) and `rowSet.moveCursor` (row.go:194) are referenced only from
`row_test.go`. Test-only helpers in production files are acceptable when they keep an invariant
testable, but `bodyRows` is simply dead.
**Fix:** Delete `bodyRows`. For the other three, either keep them with a comment stating they exist
for the tests' invariant or move them into a `_test.go` helper (they cannot all live in `_test.go`
without exporting state; a one-line rationale comment is the cheaper option).

### IN-02: `follow.New` forks git with `context.Background()`

**File:** `internal/follow/follow.go:148`

**Issue:** The initial fingerprint call uses `context.Background()` rather than any caller-provided
context, so a `New` invoked after the caller has already cancelled still forks `git`. The window is
narrow and the caller (`startFollower`) passes no context to `New`, but the pattern is inconsistent
with the rest of the package's ctx discipline.
**Fix:** Either add a `ctx` parameter to `New` and use it for the initial fingerprint, or drop the
fingerprint from `New` entirely and let the first `Run` refresh establish it (Run already extracts
under the caller's ctx).

### IN-03: The `+N new` counter is the only state-zone literal rendered without its accent

**File:** `internal/tui/live.go:131`

**Issue:** `footerState()` wraps copy confirmation, `searching...` and the filter marker in
`stateStyle`, but returns `newCountLabel(m.newCount)` bare. The UI-SPEC's state zone treats the
counter as an announcement like the others. (Already recorded in the phase's `deferred-items.md` —
listed for completeness so the fixer does not re-litigate it.)
**Fix:** `return m.stateStyle(newCountLabel(m.newCount))` (the helper already returns `""` for an
empty string, so the empty case stays a quiet blank).

### IN-04: The guard frame relies on terminal wrapping for widths above its literal

**File:** `internal/tui/view.go:118-125`

**Issue:** `guardFrame` renders `need 24x4` plus the current size without cutting to `m.width`; at
widths below the literal's length the frame relies on the terminal's own wrap rather than an
ANSI-aware cut. Harmless on every tested terminal, but inconsistent with the rest of the view where
every row is width-disciplined. (Already recorded in `deferred-items.md`.)
**Fix:** Cut the literal with the same `truncateCells` helper the footer uses, or select between a
long and short form the way `banner()` does.

### IN-05: At the narrowest widths the filter marker degrades to a bare `...`

**File:** `internal/tui/view.go:127` (with `internal/tui/filter.go:94-104`)

**Issue:** `fitMarker` returns the empty string only below width 3; at exactly width 3 it returns the
bare ellipsis, and with tight budgets the fitted marker can be just `...` with the literal
`filter:` token already gone (`stateBudget` can drop to as little as the hint ladder leaves). The
state zone then shows an ellipsis with no indication of what it is a marker for.
**Fix:** Treat a fit that loses the `filter:` head as the empty string (i.e. require at least
`len("filter:") + len(ellipsis)` before keeping the head), or return a single-cell glyph that still
reads as "filtered" so the state is never anonymous.

---

_Reviewed: 2026-09-13T19:10:09Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
