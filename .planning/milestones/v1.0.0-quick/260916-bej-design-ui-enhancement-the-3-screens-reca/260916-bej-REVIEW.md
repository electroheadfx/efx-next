---
phase: quick-260916-bej
reviewed: 2026-09-16T10:07:57Z
depth: quick
files_reviewed: 21
files_reviewed_list:
  - internal/render/box.go
  - internal/render/box_test.go
  - internal/render/recap_text.go
  - internal/render/recap_text_test.go
  - internal/render/text.go
  - internal/tui/buildpage.go
  - internal/tui/columns.go
  - internal/tui/columns_test.go
  - internal/tui/keys.go
  - internal/tui/measuredstate_test.go
  - internal/tui/model.go
  - internal/tui/model_test.go
  - internal/tui/recap.go
  - internal/tui/recap_layout.go
  - internal/tui/recap_test.go
  - internal/tui/soak_test.go
  - internal/tui/view.go
  - internal/tui/view_test.go
  - test/cli_contract_test.go
  - test/live_tree_test.go
findings:
  critical: 1
  warning: 1
  info: 1
  total: 3
status: issues_found
---

# Quick Task 260916-bej: Code Review Report

**Reviewed:** 2026-09-16T10:07:57Z
**Depth:** quick (pattern scan + targeted reads of the flagged arithmetic, key routing, SGR gate and marker paths)
**Files Reviewed:** 21
**Status:** issues_found

## Summary

The recap family was restructured from one global viewport into per-block titled viewports with a Tab-cycled focus model, the `Attention` heading was renamed to `Warming` end to end (constant, text mirror, CLI-contract and live-tree gates), KPI figures gained semantic tones, and the legacy `recapLines`/`joinColumns`/`columnGeometry` path was deleted. The mechanical checks came back clean: `go build ./...`, `go vet ./...` (which compiles the test files too) and `go test ./internal/render ./internal/tui` all pass, so no dangling reference to a deleted helper survives; no hardcoded secrets, `eval`/`exec`, TODO/FIXME/XXX/HACK, commented-out code or empty-catch patterns were found in the reviewed files; test helper shims are written under `t.TempDir()`.

The arithmetic was traced rather than eyeballed and is sound: `columnWidths`/`columnWidthsN` spend the body exactly (left + gap + right == body, remainder to the last column); `recapAllocate`'s "last takes the remainder" rule plus its repair pass provably yields shares >= `recapBlockMinRows` whenever the caller's band guard holds, and its `break` is unreachable; `recapCompose` pads/truncates to exactly `pl.height`; `boxTopRule`'s filler arithmetic measures exactly `width`; and every changed golden's body lines measure exactly the pane (only the breadcrumb and footer bands are unpadded, which the renderer pads). The SGR-gate discipline holds everywhere: every SGR constant, including the new `SGRBoldMagenta`, reaches the frame through `render.Style(..., profile.Enabled)`, the focus signal is a printable `◆` rune rather than colour, and the `NO_COLOR`/`--color` path resolves once in `render.ProfileFrom` and is threaded unchanged. Tab/Shift+Tab/Esc routing is consistent with the new model (`"shift+tab"` is the correct bubbletea v2 keystroke, mods before key), and Esc at the recap root leaves via `cycleView` so the footer's `esc back` is honest.

One real defect shipped: the cursor marker is suppressed for any block placed in a non-zero column, which makes the selection invisible in the phase page's right-hand wave block.

## Critical Issues

### CR-01: The cursor marker is never drawn in a right-hand column block, so the selection is invisible there

**Classification: BLOCKER**
**File:** `internal/tui/recap_layout.go:735` (guard), consequence at `internal/tui/recap_layout.go:726-741`

**Issue:** `recapBlockLines` bails out before the marker pass for any block whose `x` is not zero:

```go
if marked.block != block.spec.id || block.x != 0 {
    return lines
}
```

That condition is wrong, and it hides the cursor in half of the two-column phase page:

- `recapPhaseBody` splits a phase's wave groups across `recapBlockWavesLeft` (column 0) and `recapBlockWavesRight` (column 1, `internal/tui/recap.go:1508-1515`), and both carry the same kinds of selectable rows — wave headers keyed by `recapWaveKey` and plan rows keyed by `plan.ID` (`internal/tui/recap.go:1557-1570`).
- The focus cycle hands the keyboard to that right block: `pl.order` is built from every spec (`internal/tui/recap_layout.go:478-483`) and `recapFocus` walks it (`internal/tui/recap.go:905-923`); the cursor is then resolved inside the focused block's rows (`recapCursorRows`, `recapResolved`, `internal/tui/recap.go:684-735`), so `j`/`k` move a real selection in `waves-right` and Enter opens a plan from it.
- `recapMarkFor` correctly marks that selection (`internal/tui/recap.go:874-883`) — and then the guard above throws the mark away because the block's `x` is `widths[0] + len(columnGap) > 0`.

The comment above the guard justifies it with "the marker replaces a row's leading cells, which are the left column's own", but that is not how the code composes: `recapColumnRun` concatenates each block's own lines and `recapBlockBand` joins the per-column runs afterwards (`internal/tui/recap_layout.go:652-710`). The two cells `recapReplaceRail` rewrites in `lines[at]` are the *block's own* rail (`BoxRailPrefix`, the exact prefix `BoxTitled` writes, measured to the same two cells), so replacing them inside a right-column block cannot touch the left column's gutter. The guard suppresses a signal it has no reason to suppress, and no gate covers the case: the only test that focuses `recapBlockWavesRight` (`internal/tui/recap_test.go:6363-6391`) runs at 30 cells, where the layout stacks and every block's `x` is 0, so the two-column case is untested.

**Fix:** drop the column condition — the marker is local to the block's own lines:

```go
if marked.block != block.spec.id {
    return lines
}
if at := 1 + marked.line - block.vp.YOffset(); at >= 1 && at < len(lines)-1 {
    lines[at] = recapReplaceRail(lines[at], profile)
}
```

If the intent really is that the right column is never marked, then the keyboard must not be allowed to select rows there either (restrict `pl.order`/`recapResolved` to blocks in column 0), because today Enter acts on a selection the reader cannot see. Add a gate at >= 60 cells with two wave groups that asserts the marked line inside `waves-right`, which is what would have caught this.

## Warnings

### WR-01: The unboxed-block path is unreachable, untested, and documented as a live law

**File:** `internal/tui/recap_layout.go:530-533` and `internal/tui/recap_layout.go:728-731`

**Issue:** Both "a block under the minimum height renders unboxed" branches require `h < recapBlockMinRows`, and no caller can produce that height: `recapPlacePage` returns before placing when `band < recapBlockMinRows` (`internal/tui/recap_layout.go:474-476`), the single-block mode passes that same guarded `band` (`:499`), and `recapAllocate` floors every share at the minimum (`:411`, `:414`) and provably repairs any deficit afterwards — with `sum == band >= len(specs)*recapBlockMinRows`, an element below the minimum would force the sum below the band, so the `break` at `:433-435` is unreachable too. No test calls `recapPlaceBlock` with a small height, so the branch is exercised by nothing. The comments describe the unboxed form as a shipped degradation ("its viewport loses the title's one row rather than a border's two"), which invites a future reader to rely on a path that never runs; the branch also drops the cursor marker as a side effect, the same failure class as CR-01, so if a later change ever activates it the cursor silently disappears again.

**Fix:** delete the two branches and their doc sentences, or keep a single guarded degradation and cover it with a direct unit test (`recapPlaceBlock(spec, 0, 0, 20, 2)` plus `recapBlockLines(..., h=2, ...)`), stating in one place that the placement refuses a band under the minimum.

## Info

### IN-01: `recapFocus` silently treats "focus not in the order" as "first block"

**File:** `internal/tui/recap.go:910-918`

**Issue:**

```go
at := 0
for i, id := range order {
    if id == m.recap.focus {
        at = i
        break
    }
}
next := order[((at+delta)%len(order)+len(order))%len(order)]
```

If `m.recap.focus` is ever absent from `order`, `at` stays 0 and Tab walks to `order[1]` rather than the page's first block (Shift+Tab walks to the last) — an arbitrary result from an arbitrary default. The state is unreachable today because `recapPublish` resolves the focus against the same specs the order is built from (`:787`, `internal/tui/recap_layout.go:301-318`), so this is a latent trap rather than a live bug.

**Fix:** make the not-found case explicit:

```go
at := -1
for i, id := range order {
    if id == m.recap.focus {
        at = i
        break
    }
}
if at < 0 {
    at = 0
}
```

(and, if the state is worth keeping defensively, publish the corrected focus rather than only using the index).

---

_Reviewed: 2026-09-16T10:07:57Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: quick_
