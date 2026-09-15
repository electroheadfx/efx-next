---
phase: 05-measured-kpis-hardening
reviewed: 2026-09-15T21:32:39Z
depth: standard
files_reviewed: 15
files_reviewed_list:
  - internal/render/box.go
  - internal/render/box_test.go
  - internal/tui/columns.go
  - internal/tui/columns_test.go
  - internal/tui/measuredstate_test.go
  - internal/tui/recap.go
  - internal/tui/recap_test.go
  - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden
  - internal/tui/testdata/golden-recap-measured-45x24.golden
  - internal/tui/testdata/golden-recap-measured-80x24.golden
  - internal/tui/testdata/golden-recap-measured-build-80x24.golden
  - internal/tui/testdata/golden-recap-root-80x24.golden
  - internal/tui/testdata/golden-recap-stale-80x24.golden
  - internal/tui/testdata/golden-recap-updating-80x24.golden
  - internal/tui/view.go
findings:
  critical: 0
  warning: 1
  info: 6
  total: 7
status: issues_found
---

# Phase 05: Code Review Report

**Reviewed:** 2026-09-15T21:32:39Z
**Depth:** standard
**Files Reviewed:** 15
**Status:** issues_found

## Summary

Scope: the incremental diff since the phase's prior review (`9baa675`) — plan 05-11 (bordered KPI cards leading the recap root, rail-aware cursor marker, run cards) and plan 05-12 (two-column root at W >= 60, wrap-before-join), plus quick-fix `56ca59a` that hands a movement key to the band when the cursor cannot consume it. The diff adds two production files (`internal/render/box.go`, `internal/tui/columns.go`), rewrites the root composition in `internal/tui/recap.go`, renames the shared threshold constants in `internal/tui/view.go`, and re-freezes six goldens.

No critical issues found. The four product contracts this review was asked to attack were each checked and held:

- **Zero ESC bytes in monochrome.** `render.Box`, `recapMarkerText` and the marker path all gate styling through `Profile.Enabled`; `boxCells`/`boxLine` decode and re-emit SGR, and the strip-equality test plus the monochrome goldens confirm the styled and unstyled frames agree. No unconditional escape emission was found in the new code.
- **No frame row wider than the pane.** Joined rows cost exactly `geo.left + gap + geo.right == recapPaneWidth()`; left-only rows are emitted alone and right-only rows carry `span()` of padding, so no line reaches the viewport over-width. Cards are drawn at `recapCardWidth()`, which resolves to the same left column by construction. The viewport's soft wrap is a pure cell cut (bubbles v2.2.1 `viewport.go:429-441`), never word wrap, so the composer's pre-wrap is never reopened and `recapWrappedHeights`' ceiling matches it exactly. No overflow path found.
- **Every selectable row reachable by keyboard.** The fall-through at recap.go:352-365 scrolls the band through the reader branch's own two calls when `recapMove` reports no change, and every declared movement key (`k/up`, `j/down`, `space/f/pgdown`, `b/pgup`, `ctrl+d/d`, `ctrl+u/u`) exists in the viewport's default keymap (bubbles v2.2.1 `viewport/keymap.go`), so no declared key is dead at a cursor level.
- **Never pans horizontally.** Left/Right/h/l are matched nowhere in `recapKey`; they reach the final `return nil` and never `vp.Update`, so no horizontal offset can be produced.

`go build ./...`, `go vet ./internal/...` and `go test ./internal/render/... ./internal/tui/...` are clean at HEAD. The one WARNING is an unchecked index whose live trigger I could not demonstrate; the Info items record contract/doc mismatches and one duplication rather than defects that misbehave today. Each finding states its reachability rather than implying more.

## Narrative Findings (AI reviewer)

No structural pre-pass was supplied for this scope, so every finding below is narrative: one WARNING and six Info items, ordered by severity. No critical finding is recorded.

## Warnings

### WR-01: `measuredRunLine` indexes `rows[at]` without checking that the composer returned any rows

**File:** `internal/tui/recap.go:1803-1809`
**Issue:** `measuredFigureRows` returns whatever `render.Box` produced, and `render.Box` returns `nil` for `width <= 0` (`internal/render/box.go:90-92`). `measuredRunLine` takes the `at` index from that call and then writes through it unguarded:

```go
rows, at := m.measuredFigureRows(text)
if !m.measuredRun(kind).held {
    return rows, true
}
rows[at].kind = recapRowBuild   // index out of range when rows is empty
```

`at` is 1 when the box drew and 0 otherwise, so an empty `rows` is an index-out-of-range on the update goroutine — the path `recapPublish` runs on — which takes the whole TUI down rather than degrading one frame. Reachability, stated honestly: `recapCardWidth()` collapses to zero only when `recapBodyWidth(m.recap.vp)` and `m.width` are both <= 0, and `syncRecap` forces `vp.SetWidth(max(1, m.width))` before each publish, so the panic needs a held run rendered before the model has ever been sized. I could not construct that ordering through the production paths, which is why this is a WARNING and not a BLOCKER — but the invariant that saves the index lives in `syncRecap`, not here, and the code reads as though `rows` were guaranteed non-empty.
**Fix:** guard where the assumption is made, so the precondition is local:

```go
rows, at := m.measuredFigureRows(text)
if len(rows) == 0 {
	// The composer drew nothing (render.Box got width <= 0): there is no
	// line to carry the identity, so there is no selectable row to return.
	return nil, false
}
if !m.measuredRun(kind).held {
	return rows, true
}
rows[at].kind = recapRowBuild
```

Clamping `recapCardWidth()` to a floor of 1 also makes `render.Box` non-empty by construction, but the guard is the smaller change and states the invariant where it is needed.

## Info

### IN-01: `render.Box`'s width guarantee is documented universally and only holds on the drawn path

**File:** `internal/render/box.go:80-81` (claim), `internal/render/box.go:93-98` (degrade path)
**Issue:** The doc states "Every returned line measures exactly width cells", but the degrade branch (`0 < width < boxMinWidth`) returns `wrapCells(c, width)` with no padding: those lines measure at most `width`, never exactly. The drawn branch is exact because `padCells` spends the whole interior. No live caller is harmed — `columnWidths` refuses to split below 60 and `measuredFigureRows` tolerates short lines — but the promise as written is false for widths 1..5, and an exact-width contract is exactly what a column composer would want to lean on.
**Fix:** qualify the sentence, e.g. "Every returned line measures exactly `width` cells when the box is drawn (`BoxDrawn(width)`); below that the content is wrapped to `width` and left short." Padding the degrade branch to `width` would restore the claim literally; the doc-only fix is smaller.

### IN-02: `columnPad` duplicates `render.padCells` byte-for-byte

**File:** `internal/tui/columns.go:182-192` (duplicate), `internal/render/box.go:124-134` (original)
**Issue:** The two functions have identical bodies — `w <= 0` → "", wider → `ansi.Cut`, narrower → space padding — and their doc comments state the same rule ("refuses to emit an over-wide line") twice. `columns.go` already imports `render`, and the composer's whole guarantee is that one owner decides where a line is padded or cut; a change to one copy (a zero-width rune, a trailing-ANSI adjustment) leaves the other behind without a compile error.
**Fix:** export the primitive (`func PadCells(s string, w int) string` in `internal/render`) and have `columns.go` call it, deleting `columnPad` or leaving it as a one-line alias.

### IN-03: A selectable figure row in the card-degraded path has neither rail nor indent for the marker to replace

**File:** `internal/tui/recap.go:683-688` (`recapMarkerText`), reached from `internal/tui/recap.go:1803-1809` via `internal/render/box.go:93-98`
**Issue:** `recapMarkerText` strips either `render.BoxRailPrefix(profile)` (a drawn card's rail) or `render.RecapIndent` (a plain row's indent), and `recapLines` then prepends the 2-cell marker. At pane widths 1..5 the card is not drawn, so `render.Box` returns bare wrapped content whose figure line starts with `loc`/`git`/`build` and matches neither prefix: the marker *prepends* its two cells instead of replacing them, and the selected line becomes two cells wider than every other line. The viewport soft-wraps it (so the frame still fits the pane), but the selected row visibly re-flows as the cursor lands on it. Reachable only below `boxMinWidth` (6 cells), hence Info.
**Fix:** give the degraded path a stable 2-cell prefix so the marker always has cells to replace — e.g. in `measuredFigureRows`, when `!render.BoxDrawn(width)`, indent each line with `render.RecapIndent` before wrapping; or make `recapMarkerText` replace the first two cells unconditionally when neither prefix matches.

### IN-04: The "one number" two-column threshold is read from two different sources

**File:** `internal/tui/view.go:386` (`m.width < twoColumnWidth`), `internal/tui/recap.go:1126` (`columnWidths(m.recapPaneWidth(), columnGap)`)
**Issue:** The renamed constant's comment claims the boundary is "one number rather than one per surface — a pane that has room for two columns has room for both", but the help overlay measures the frame (`m.width`) while the recap root measures the viewport's own body (`recapBodyWidth`: viewport width minus frame and gutter). They agree today only because `syncRecap` sets the recap viewport's width to `max(1, m.width)` and its style adds no horizontal frame or gutter. The day a padding or gutter is added to the recap viewport, the overlay folds at 60 columns and the root at 62, silently, and the comment is the only warning.
**Fix:** have both surfaces ask one helper (e.g. `helpBody` consults a shared `m.twoColumnBody()` predicate), or add a gate that drives both surfaces across the 59/60/61 boundary and asserts they fold together.

### IN-05: The run card's cursor identity shares the phase-ID namespace with no prefix

**File:** `internal/tui/recap.go:1809` (`rows[at].id = kind.label()`), with `internal/gsd/order.go:261-264`
**Issue:** The function documents the identity as "the command's own name, in a namespace of its own beside the phase IDs it shares the root level with", but nothing enforces a namespace: `recapResolved` and `recapRowIndex` match identities by plain string equality over the level's rows, and the root level holds phase rows (`id: mdl.Phases[i].ID`) beside the run rows (`"build"`, `"test"`). Phase IDs are normally numeric — `canonicalPhaseKey` builds them from a parsed token — but an unparseable token is returned verbatim (`strings.TrimSpace(token)`), so a hand-written heading like `### Phase test: ...` yields the phase ID `test`, and the cursor would then resolve to whichever of the two rows comes first while Enter acts on that one.
**Fix:** give the run rows a prefixed identity (`rows[at].id = "run:" + kind.label()`) and translate back where the identity is read, or key the row lookup by (kind, id). The identity is only the cursor key — `descend` routes on `row.kind`/`row.run` — so the change is local.

### IN-06: `recapMove`'s not-moved path mutates the cursor before returning false

**File:** `internal/tui/recap.go:619` (write), `internal/tui/recap.go:632-633` (early return), `internal/tui/recap.go:362-364` (caller)
**Issue:** The contract added in `56ca59a` is stated precisely — "a key the cursor cannot consume must leave the frame untouched" — and the caller relies on it to hand the press to the band. But the function assigns `m.recap.selectedID = m.recapResolved(rows)` before it can know whether anything moved, and the `moved == m.recap.selectedID` return does not roll that assignment back; the fall-through then persists the resolved cursor through `recapStore()` while publishing nothing. I traced the effect and it is benign today — the write is idempotent with `recapPublish`'s own resolution, so the stored cursor equals the one the next publish shows — but it sits on the one path whose entire purpose is "no state change", and every future reader must re-derive that argument.
**Fix:** resolve into a local and assign only on the moved branch:

```go
selected := m.recapResolved(rows)
...
if moved == selected {
	return false
}
m.recap.selectedID = moved
m.recapPublish()
return true
```

(the `at` lookup loop compares against `selected` rather than `m.recap.selectedID`), or extend the doc to say explicitly that the field may be re-resolved on the false path.

---

_Reviewed: 2026-09-15T21:32:39Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
