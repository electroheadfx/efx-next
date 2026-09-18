---
phase: 02-live-log-view
plan: 04
subsystem: ui
tags: [bubbletea, bubbles, viewport, lipgloss, x-ansi, gutter, horizontal-pan, narrow-pane, tiers, footer-ladder, golden-frames, tui, tdd]

# Dependency graph
requires:
  - phase: 01-core-pipeline
    provides: the sanitized log.Commit/Window model, the render palette and its profile-gated Style mirror (so a monochrome frame carries no ESC byte), and the read-only child environment
  - phase: 02-live-log-view (plan 01)
    provides: the Log view scaffold with its guard branch and alternate screen, the golden-frame harness with the `-update` regen flag, and the help overlay the footer's last hint opens
  - phase: 02-live-log-view (plan 02)
    provides: the repaired graph alphabet (`-`, `.`) the gutter draws and the live-lens options snapshot a refresh re-runs
  - phase: 02-live-log-view (plan 03)
    provides: the commit-indexed row model (`rowSet`, `buildRows`, `rowForCommit`), the sizing arithmetic, the viewport-backed body and its trailing status row, and the one-owner key switch
provides:
  - "`internal/tui/gutter.go` — the pinning mechanism: `graphTextWidth`, the constant-width `gutterWidth` formula, `makeGutter` as a `viewport.GutterFunc`, `padContent`/`contentWidth`/`fitCells`, and `panStep`"
  - "the split row value (`graph` pinned, `text` pannable) plus the tier-aware `buildRows`, so the compact form is built rather than cut"
  - "the pan keys (`h`/`left`, `l`/`right`, `0`) with a per-frame re-clamp, and the truthful `[<]N/M[>]` counter derived from the same padded width the viewport pans over"
  - "the footer as one pure function of (width, counter, state, ladder) with the UI-SPEC's hint-drop order and `? help`/counter never dropped"
  - "three tier fixtures (45x24 full, 44x20 and 30x10 compact) plus logical-content assertions on the two regenerated pane fixtures"
affects: [02-05, 02-06, internal/tui]

# Actuals (#2632) — same estimateTokens scale (chars/4 over the realized diff) as the plan's estimate (54000 / 3 tasks).
actuals:
  tokens: 23475
  tasks: 3
  commits: 5
plan_head_before: f9b88090963d1c807b5b761bad0af860d4417461

# Tech tracking
tech-stack:
  added:
    - "github.com/charmbracelet/x/ansi v0.11.7 — promoted from an indirect to a direct require (already in the module graph); every width and every cut in the gutter, the footer and the fixtures' assertions goes through it"
  patterns:
    - "Pinned gutter: the graph and the selection marker render through `viewport.LeftGutterFunc`, so they are excluded from the horizontal cut by construction rather than by re-joining a column outside the component"
    - "Pad-to-pin: every content line is padded by exactly the gutter width before it enters the viewport, which makes the viewport's `maxXOffset = (L+g) − W = L − bodyWidth` the true body overflow and closes the upstream defect (fix B)"
    - "One width authority: `m.maxXOffset` is computed by `syncBody` from the same padded lines the viewport is given, so the counter's `M` cannot drift from what the pan reaches"
    - "Tier as a builder parameter, never a cut: `tier` selects which fields `buildRows` emits, and the tier is revisited on every resize so a rebuild from the same inputs still yields byte-identical frames"
    - "Drop-then-render for a one-row footer: hint groups are dropped as binding sets before `ShortHelpView` renders them, because a post-hoc cut of a rendered hint can sever an escape sequence at exactly the width the ladder exists for"
    - "Per-source-file tests: the footer's pure arithmetic lives in `view_test.go`, the gutter's in `gutter_test.go`, so a test file names the file it constrains"

key-files:
  created:
    - internal/tui/gutter.go
    - internal/tui/gutter_test.go
    - internal/tui/view_test.go
    - internal/tui/testdata/full-45x24.golden
    - internal/tui/testdata/compact-44x20.golden
    - internal/tui/testdata/compact-30x10.golden
  modified:
    - internal/tui/row.go
    - internal/tui/row_test.go
    - internal/tui/model.go
    - internal/tui/model_test.go
    - internal/tui/view.go
    - internal/tui/golden_test.go
    - internal/tui/testdata/live-log-80x24.golden
    - internal/tui/testdata/live-log-24x4.golden
    - go.mod

key-decisions:
  - "The counter's `N` is right-aligned to `M`'s digit count (`fmt.Sprintf(\"%*d\", len(mx), n)`). The UI-SPEC's copy is `[<]N/M[>]` and the plan requires the field's width to be identical with and without the edge cells; a left-aligned `N` changed the field from 10 to 11 cells as the offset crossed into two digits, which would have shifted the hint ladder beside it mid-pan. With the alignment the field's width is a function of `M` alone"
  - "`m.maxXOffset` is derived in `syncBody` from the same padded `[]string` handed to `SetContentLines`, and the pan is re-clamped against it after every rebuild, so a resize that shortens the region cannot leave the body panned past its own end (asserted by `TestTierBoundary`)"
  - "The tier is revisited on both paths that can change it — `setWindow` (`m.rowsTier != m.contentTier()`) and the `tea.WindowSizeMsg` arm — and a rebuild is O(loaded rows), gated on an actual change (T-02-21)"
  - "The gutter marker is `>` (ASCII, matching the UI-SPEC's copy) and is the only selection signal; the graph text is never styled, so no background is painted over a row (prohibition honoured)"
  - "The tier fixtures use a second, short-field window (`tierWindow()`): `goldenWindow()`'s rows are ~113 cells, so at 45 columns neither the label nor the author could be visible in the pane. The boundary test is therefore a width decision (45 → full, 44 → compact on the same window) and not an accident of fit"
  - "`TestFooterFits` covers the five log fixtures. The below-floor guard frames are excluded because the guard's second row is legitimately wider than its pane; recorded in `deferred-items.md` rather than fixed here"

patterns-established:
  - "Pin by construction: anything that must survive a horizontal pan is drawn by the viewport's gutter, never composed beside the viewport's output"
  - "Totality guard on a one-row band: `footerZones` cuts `ansi`-safely as a last resort, so no reachable width can wrap the frame and make its row count disagree with the pane height"

requirements-completed: [LOG-05, LOG-06, LOG-07]

# Coverage metadata (#1602) — one entry per shipped deliverable.
coverage:
  - id: D1
    description: "The pinned gutter: a constant 1 + min(maxGraphTextWidth, W − 1 − 4) cells wide for every row and every index including the zero context, with `>` on the cursor's commit row only and raccord lanes pinned with it"
    requirement: "LOG-05"
    verification:
      - kind: unit
        ref: "internal/tui/gutter_test.go#TestGutterWidth"
        status: pass
      - kind: unit
        ref: "internal/tui/gutter_test.go#TestGutterRaccordPinning"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestGutterPinned"
        status: pass
    human_judgment: false
  - id: D2
    description: "The `maxXOffset` repair (fix B): every content line padded by exactly the gutter width, so the tail of the longest line is reachable at maximum pan"
    requirement: "LOG-05"
    verification:
      - kind: unit
        ref: "internal/tui/gutter_test.go#TestPadContent"
        status: pass
      - kind: unit
        ref: "internal/tui/gutter_test.go#TestPanReachability"
        status: pass
    human_judgment: false
  - id: D3
    description: "Pan keys and the truthful `[<]N/M[>]` counter: 4-cell steps clamped at both ends, `0` resets, the gutter is byte-identical at every offset, and `M` equals the offset the pan actually reaches"
    requirement: "LOG-06"
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestPanKeys"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestPanCounter"
        status: pass
    human_judgment: false
  - id: D4
    description: "The narrow-pane tiers: full form at W >= 45, graph + short hash + subject at 24 <= W < 45, chosen by width and rebuilt rather than cut, with the pan re-clamped after the rebuild"
    requirement: "LOG-07"
    verification:
      - kind: unit
        ref: "internal/tui/row_test.go#TestTierRows"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestTierBoundary"
        status: pass
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGoldenTierFrames"
        status: pass
    human_judgment: false
  - id: D5
    description: "The one-row footer: hint groups drop in the UI-SPEC's order (j/k move, then y copy, then / search), `? help` and the counter never drop, the state tail-truncates with `...`, and every fixture's frame is exactly its pane height with the footer last"
    requirement: "LOG-07"
    verification:
      - kind: unit
        ref: "internal/tui/view_test.go#TestFooterZones"
        status: pass
      - kind: unit
        ref: "internal/tui/view_test.go#TestHintLadder"
        status: pass
      - kind: unit
        ref: "internal/tui/view_test.go#TestTruncateCells"
        status: pass
      - kind: unit
        ref: "internal/tui/golden_test.go#TestFooterFits"
        status: pass
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGoldenFrames"
        status: pass
    human_judgment: false
  - id: D6
    description: "Readability of the tiers and the pinned gutter at real terminal sizes (the UAT item recorded in 02-VALIDATION.md): the tiers switch where the UI-SPEC says, the gutter stays put while the body pans, the footer never wraps, and the compact rows are still readable"
    requirement: "LOG-07"
    verification:
      - kind: manual_procedural
        ref: "run efx-next in a herdr pane at roughly 80, 45, 30 and 24x4 columns; pan with l/h; confirm the graph is pinned and the footer is one row"
        status: unknown
    human_judgment: true
    rationale: "Golden frames prove the arithmetic and the field sets at fixed sizes; they cannot prove that a 24-cell compact row reads well or that the gutter genuinely appears pinned to a human eye across a live pan. This is the plan's declared human-check and 02-VALIDATION.md's manual-only item."

# Metrics
duration: 19min
completed: 2026-09-13
status: complete
---

# Phase 2 Plan 04: Pinned Gutter, Truthful Pan Counter, and the Narrow-Pane Tiers Summary

**A constant-width pinned gutter with the graph and the selection marker excluded from the horizontal cut, the `maxXOffset` padding repair (fix B) that makes the tail of the longest commit line reachable, a `[<]N/M[>]` counter derived from the same arithmetic the pan uses, and the 45/24-column tier ladder frozen in three new golden frames**

## Performance

- **Duration:** 19 min (measured from the plan's base commit to the last task commit)
- **Started:** 2026-09-13T19:52:29+02:00
- **Completed:** 2026-09-13T20:10:58+02:00
- **Tasks:** 3 (Task 1 TDD: RED then GREEN; Tasks 2-3 with tests in the task commit)
- **Files modified:** 15 (6 created, 9 modified)

## Accomplishments

- `internal/tui/gutter.go` (created) — the pinning mechanism and the phase's one verified upstream repair. `graphTextWidth(rows)` takes the widest graph text in the loaded region; `gutterWidth(w, maxGraphWidth)` returns `1 + min(maxGraphWidth, w − 1 − 4)` clamped to a minimum of 1, so the body can never be squeezed below `bodyFloor = 4` cells and no row's gutter jitters as the offset changes; `makeGutter(rows, cursorRow, width, profile)` returns the `viewport.GutterFunc`, emitting the `>` marker on the cursor's commit row and the row's graph text padded to `width − 1` cells, cut on the right when the graph exceeds it, and safe for the zero `GutterContext` the viewport passes when it measures the gutter. `padContent(lines, width)` appends exactly `width` trailing spaces to a copy of each line; `contentWidth(lines)` measures the result with `ansi.StringWidth`. All measurement and cutting goes through `ansi` — no byte length, no `go-runewidth` (prohibition honoured).
- `internal/tui/row.go` (modified) — the row value splits into a pinned `graph` field and a pannable `text` field, with `tierFull`/`tierCompact` selecting the field set at build time. A commit row's `text` is the short hash, then the label and the author and the refs in the full tier only; a raccord row keeps its lane drawing entirely in `graph` and has empty `text`, which is what keeps the lanes continuous vertically while the body pans.
- `internal/tui/model.go` (modified) — the tier decision (`contentTier`, `rebuildRows`), the pan keys, and the arithmetic. `syncBody` is the single place the horizontal numbers are computed: it installs the gutter, pads the content, hands the padded lines to the viewport, and derives `m.maxXOffset = max(0, contentWidth(padded) − m.vp.Width())` — the same padded width the viewport pans over, so the counter's `M` is by construction the offset the pan actually reaches. The offset is re-clamped against it on every rebuild.
- `internal/tui/view.go` (modified) — `footerZones` as a pure function of `(width, counter, state, ladder)`; `counterZone` with the blank-cell substitution and the right-aligned `N`; `truncateCells` and `joinZones`. Hint groups are dropped as binding sets before rendering, so no cut can sever an escape sequence; the counter and `? help` are never dropped, and the state truncates with `...` keeping its head.
- Five golden fixtures verified against the frame-totality contract: `live-log-80x24` and `live-log-24x4` regenerated (the body gained the pinned gutter and the padding) with per-field logical assertions beside the byte comparison, and `full-45x24`, `compact-44x20`, `compact-30x10` added for the tier ladder. `TestFooterFits` asserts every log fixture's frame row count equals its pane height, every row measures at most the pane width, and the footer is the last row.
- Zero new dependencies: the diff is stdlib plus the existing Charm v2 stack. `github.com/charmbracelet/x/ansi` moved from an indirect to a direct require because the gutter, the footer and the tests all measure through it.

## Task Commits

Each task was committed atomically (the TDD task has a RED then a GREEN commit):

1. **Task 1: the constant-width pinned gutter and the pan-reachability proof** — `121546c` (test), `44232f8` (feat), `ff09919` (test)
2. **Task 2: pan keys, the pinned-gutter wiring, and the truthful counter** — `893b2ce` (feat)
3. **Task 3: the narrow-pane tiers, the footer ladder, and the tier frames** — `9296916` (feat)

**Plan metadata:** the docs commit that carries this SUMMARY.

## Files Created/Modified

- `internal/tui/gutter.go` (created, 194 lines) — `panStep`, `bodyFloor`, `gutterMarker`, `graphTextWidth`, `gutterWidth`, `makeGutter`, `fitCells`, `contentWidth`, `padContent`.
- `internal/tui/gutter_test.go` (created, 373 lines) — width constancy across every index and the zero context, the cap at W=24 against a synthetic long graph, the marker on exactly one row, the raccord pinning, `padContent`'s non-mutation, and the reachability proof against a real `viewport.Model`.
- `internal/tui/view_test.go` (created, 163 lines) — the footer's zone arithmetic, the ladder's drop order at 24/30/44/80, and `truncateCells`' seven cases.
- `internal/tui/row.go` (+/-) — the `graph`/`text` split, `tier`, `tierFull`/`tierCompact`, the tier parameter on `buildRows`, and the tier-aware `commitText`.
- `internal/tui/row_test.go` — `TestTierRows`: a compact row carries the short hash and the subject and neither the label nor the author; a full row carries all of them; both tiers emit one row per commit plus one per raccord.
- `internal/tui/model.go` — `maxXOffset`, `contentTier`, `rebuildRows`, the rewritten `syncBody`, the pan arm of `updateKey`, and the resize arm's tier revisit.
- `internal/tui/model_test.go` — `panModel`, `TestPanKeys`, `TestPanCounter`, `TestGutterPinned`, `TestTierBoundary`.
- `internal/tui/view.go` — `tierFullWidth`, the footer constants, `counterZone`, `footerZones`, `joinZones`, `truncateCells`; `hintZone` deleted.
- `internal/tui/golden_test.go` — `firstRow`, `tierWindow`, the rewritten 80x24 and 24x4 subtests, `TestGoldenTierFrames`, `TestFooterFits`.
- `internal/tui/testdata/live-log-80x24.golden` (regenerated) — rows now carry the 3-cell pinned gutter and the pad; the footer reads `[ ] 0/69[>]  j/k move  / search  y copy  ? help`.
- `internal/tui/testdata/live-log-24x4.golden` (regenerated) — still exactly 4 rows, compact body rows, footer `[ ]0/93[>]  ? help`.
- `internal/tui/testdata/full-45x24.golden`, `compact-44x20.golden`, `compact-30x10.golden` (created) — the tier ladder's evidence, with per-fixture field-presence assertions.
- `go.mod` — `github.com/charmbracelet/x/ansi` promoted to a direct require.

## Decisions Made

- The counter's `N` is right-aligned to `M`'s digit count. See Deviations item 6.
- `m.maxXOffset` is a model field, not a footer-local recomputation: it is written only by `syncBody` from the padded lines the viewport received, which is what makes the counter incapable of claiming overflow the pan cannot reach (the plan's `key_link` guarded against a second independent width computation).
- The tier is revisited in `setWindow` and in the `WindowSizeMsg` arm, and the rebuild is gated on an actual change so an unchanged window still produces byte-identical frames (Pitfall 4).
- The tier fixtures use `tierWindow()`, a second short-field window. `goldenWindow()`'s rows are ~113 cells, so at 45 columns neither the label nor the author could appear inside the pane, and a fixture that cannot show a field cannot prove the full tier renders it. With the short window the boundary is a width decision: the same window renders full at 45 and compact at 44.
- The gutter marker is ASCII `>` and the graph text is never styled (no background, no re-parse), which keeps the marker the only selection signal and keeps the hostile-graph mitigation inherited from 02-02/02-03 intact.
- `TestFooterFits` is scoped to the five log fixtures; the guard frame's own width is not this plan's contract. Recorded in `deferred-items.md`.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Task 1 also touched `internal/tui/model.go`, which its `<files>` did not name**

- **Found during:** Task 1 (the row split)
- **Issue:** Splitting the row value into `graph` and `text` and changing `buildRows` to take a tier breaks every caller in `model.go`; the package does not compile until `syncBody` installs the gutter and pads the content. The plan's own Task 1 `<verify>` requires `go test ./internal/tui/...` to compile and pass.
- **Fix:** The minimal compile-forced edit to `model.go` — the gutter installation, the pad, and `m.maxXOffset` — landed with Task 1's GREEN commit; Task 2 then completed the wiring (the pan keys, the clamp, the tier gate).
- **Files modified:** internal/tui/model.go
- **Verification:** `go test ./internal/tui/... -count=1 -race`, `go vet ./...`, `go build ./...` all clean.
- **Committed in:** 44232f8 (Task 1 GREEN)

**2. [Rule 3 - Blocking] `makeGutter` gained a fourth `profile` parameter**

- **Found during:** Task 1 (styling the marker)
- **Issue:** The plan specifies `makeGutter(rows []row, cursorRow, width int)`. The marker and the graph must go through `render.Style(..., m.profile.Enabled)`, and without the profile the monochrome fixtures would carry an ESC byte — which `TestGoldenColourOverlay` and the colour-disabled contract forbid.
- **Fix:** `makeGutter(rows, cursorRow, width, profile)`, mirroring every other render call in the package.
- **Files modified:** internal/tui/gutter.go, internal/tui/model.go
- **Verification:** the monochrome fixtures assert no ESC byte; `TestGoldenColourOverlay` passes.
- **Committed in:** 44232f8 (Task 1 GREEN)

**3. [Rule 3 - Blocking] `go.mod`: `x/ansi` promoted from an indirect to a direct require, by hand**

- **Found during:** Task 1 (the gutter's first `ansi.StringWidth` call)
- **Issue:** `github.com/charmbracelet/x/ansi` was in the module graph but only as an indirect requirement, so importing it directly left `go.mod` inconsistent. `go mod tidy` cannot run in this environment: `GOPROXY=off` and the module cache does not hold `github.com/charmbracelet/x/exp/golden` (a test dependency of `bubbles/help`), so tidy fails on an unrelated package.
- **Fix:** hand-edited `go.mod` to add the direct require at the version already in the graph (v0.11.7), and verified with `GOPROXY=off go build ./... && go test ./... -count=1`.
- **Files modified:** go.mod
- **Verification:** `GOPROXY=off go build ./...`, `go vet ./...`, and the full suite pass with the module cache only.
- **Committed in:** 44232f8 (Task 1 GREEN)

**4. [Rule 3 - Blocking] Task 2's commit also carries the footer's zone assembly the plan assigns to Task 3**

- **Found during:** Task 2 (the counter zone)
- **Issue:** The plan splits the counter zone (Task 2) from the hint-drop ladder (Task 3), but both are the same pure function: `footerZones` must already drop ladder entries that do not fit beside the counter in Task 2, and splitting the function across two commits would have left a non-compiling intermediate state.
- **Fix:** `footerZones`, `joinZones` and `truncateCells` landed whole in Task 2's commit; Task 3 added the ladder cases that exercise the drop order at 24/30/44 and the fixtures that freeze them (`view_test.go`, `TestHintLadder`, `TestFooterFits`, the tier frames).
- **Files modified:** internal/tui/view.go
- **Verification:** all of Task 2's and Task 3's `<verify>` commands pass at both commits.
- **Committed in:** 893b2ce (Task 2)

**5. [Rule 3 - Blocking] New test file `internal/tui/view_test.go`**

- **Found during:** Task 3 (the ladder tests)
- **Issue:** The plan's Task 3 `<files>` names `golden_test.go` and the fixtures for the ladder test. Per-source-file test convention in this package (`gutter_test.go`, `row_test.go`, `layout_test.go`), a whole new file's worth of pure-arithmetic tests does not belong in `model_test.go` or in the golden harness.
- **Fix:** Added `view_test.go` for the footer arithmetic; `golden_test.go` kept the frame-level assertions.
- **Files modified:** internal/tui/view_test.go
- **Verification:** `go test ./internal/tui/ -run 'TestFooterZones|TestHintLadder|TestTruncateCells' -count=1 -v` reports all cases run and passing.
- **Committed in:** 9296916 (Task 3)

**6. [Rule 1 - Bug] The counter's `N` was not right-aligned, so the field changed width mid-pan**

- **Found during:** Task 2 (`TestPanCounter`)
- **Issue:** A left-aligned `N` made `[ ]0/69[>]` (10 cells) become `[<]12/69[>]` (11 cells) as soon as the offset reached two digits, shifting the hint ladder beside it. The plan's acceptance criterion requires the footer's width to be identical with and without the edge cells.
- **Fix:** `fmt.Sprintf("%*d", len(strconv.Itoa(max)), n)` — the field's width becomes a function of `M` alone, which also satisfies the UI-SPEC's "never jitters" rule for the absent edge cells.
- **Files modified:** internal/tui/view.go
- **Verification:** `TestPanCounter` asserts the field width at every pan step and that the footer's total width is constant at rest and at maximum pan.
- **Committed in:** 893b2ce (Task 2)

---

**Total deviations:** 6 auto-fixed (5 blocking, 1 bug)
**Impact on plan:** No scope creep. Items 1-3 were compile- and contract-forced; item 4 places Task 3's function with the task that must first make it exist; items 5-6 are the plan's own acceptance criteria expressed at the right granularity. No plan deliverable was dropped and no prohibition was violated.

## Issues Encountered

- **The verified upstream defect is now closed by construction.** `bubbles/v2@v2.2.1` computes `maxXOffset()` from the full width while it cuts at `maxWidth() = Width() − gutterSize`. With every content line padded by exactly the gutter width, `maxXOffset = (L+g) − W = L − bodyWidth`, the true body overflow. `TestPanReachability` reproduces the executed probe (24x6 viewport, 4-cell gutter, 40-cell line → `XOffset() == 20` and the visible cells are the line's last 20). The padding is the model's only mechanism for this; no hand-rolled pan was introduced.
- **The 24x4 footer at the counter's worst case.** `[ ]0/93[>]` is 10 cells in a 24-cell row; the ladder's narrowest entry (`? help`) is 6, leaving 4 for the state — exactly `minStateCells`. This is why the state zone drops rather than rendering a two-character stub at the floor, and why `TestHintLadder` pins the 24-column case explicitly.
- **`TestFollowWatcherDeathIsLoud`** (a Phase 1 integration test) flaked once more under a full `go test ./...` with its 3-second readiness deadline, then passed in isolation and on a full re-run. It does not touch this plan's code and is recorded in `deferred-items.md`.
- **The below-floor guard frame is not width-clamped** — `guard-10x2.golden` renders a 12-cell second row into a 10-cell pane. The guard branch returns before any tier or footer code, and the UI-SPEC fixes both literals verbatim, so neither the fix nor a spec change belongs to this plan. Recorded in `deferred-items.md`; `TestFooterFits` therefore covers the five log fixtures only.

## User Setup Required

None - no external service configuration required.

## Known Stubs

None. No placeholder literal, hardcoded empty value or unwired data source was introduced: the counter, the state zone and the tier rows all read live model state.

## Next Phase Readiness

- LOG-05, LOG-06 and LOG-07 are implemented and proven: the gutter is pinned by construction, the tail of the longest line is reachable, the counter's `M` is the pan's own ceiling, and the 45-column tier boundary is frozen in fixtures at 45/44/30/24.
- `internal/tui/gutter.go`'s `panStep`, `gutterWidth` and `makeGutter` are the seams 02-05 and 02-06 build on; the label rule (02-05's 30-day threshold) regenerates the two pane fixtures once more, and the logical-content assertions added here are what keep that regeneration from silently dropping a field.
- One item remains genuinely human: the manual readability pass in a real herdr pane at roughly 80, 45, 30 and 24x4 columns (`02-VALIDATION.md`'s manual-only item). Golden frames cover the arithmetic, not the readability.
- No blockers.

---

*Phase: 02-live-log-view*
*Completed: 2026-09-13*

## Self-Check: PASSED

- All six files created by this plan exist on disk: `internal/tui/gutter.go`, `internal/tui/gutter_test.go`, `internal/tui/view_test.go`, `internal/tui/testdata/full-45x24.golden`, `internal/tui/testdata/compact-44x20.golden`, `internal/tui/testdata/compact-30x10.golden`.
- All five task commits exist: `121546c`, `44232f8`, `ff09919`, `893b2ce`, `9296916`.
- `commits: 5` is measured from the ledger base `f9b88090963d1c807b5b761bad0af860d4417461` (`git rev-list --count` at SUMMARY write; the docs commit that carries this file is the sixth commit after the base and is not counted here, matching the 02-03 convention).
