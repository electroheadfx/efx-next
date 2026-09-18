---
phase: quick-260916-bej
verified: 2026-09-16T10:20:06Z
status: human_needed
score: 10/10 must-haves verified
covered_files:
  - .planning/REQUIREMENTS.md
  - .planning/quick/260916-bej-design-ui-enhancement-the-3-screens-reca/260916-bej-CONTEXT.md
  - .planning/quick/260916-bej-design-ui-enhancement-the-3-screens-reca/260916-bej-PLAN.md
  - .planning/quick/260916-bej-design-ui-enhancement-the-3-screens-reca/260916-bej-REVIEW.md
  - .planning/quick/260916-bej-design-ui-enhancement-the-3-screens-reca/260916-bej-SUMMARY.md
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
  - internal/tui/testdata/golden-buildoutput-80x24.golden
  - internal/tui/testdata/golden-recap-empty-80x24.golden
  - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden
  - internal/tui/testdata/golden-recap-kpi-phase-45x24.golden
  - internal/tui/testdata/golden-recap-measured-45x24.golden
  - internal/tui/testdata/golden-recap-measured-80x24.golden
  - internal/tui/testdata/golden-recap-measured-build-80x24.golden
  - internal/tui/testdata/golden-recap-phase-80x24.golden
  - internal/tui/testdata/golden-recap-plan-80x24.golden
  - internal/tui/testdata/golden-recap-root-80x24.golden
  - internal/tui/testdata/golden-recap-stale-80x24.golden
  - internal/tui/testdata/golden-recap-updating-80x24.golden
  - internal/tui/view.go
  - internal/tui/view_test.go
  - test/cli_contract_test.go
  - test/live_tree_test.go
covered_digest: "v1:sha256:ccdfec2b9d79d078e491793087843d6928eba9661a76e32bb078c094a3151232"
behavior_unverified: 0
overrides_applied: 0
human_verification:
  - test: "Open a real pane (80x24 or wider) on a repository with GSD artifacts and read the three surfaces: recap root, a phase page (Enter on a wave/phase), a plan page. Check borders and titles-in-the-rule, the KPI/Position/Phases/Warming blocks, the ◆ focus marker and the accent frame on the focused block, the card bands, and that nothing scrolls at page level."
    expected: "Every block is a bordered box whose title sits inside its top rule; the focused block carries ◆ before its title and the accent frame; figures carry the semantic tones (green ok/zero, amber in-progress, red blocked); the frame fills the pane exactly with only the footer below it."
    why_human: "The task's goal is a visual one (the screens 'look too textish'); the goldens prove the bytes and the tests prove the geometry, but whether the redesigned surfaces actually read as designed — colour balance, spacing, the pane's feel — is a judgment only the eye in the real terminal can make. SUMMARY coverage item D5 declares this human_judgment: true."
  - test: "Repeat the read at the user's usual narrow herdr width (the 45-cell tier, or narrower): check the stacked layout, the one-line KPI cards, the Tab/Shift+Tab cycle between blocks, per-block j/k scrolling and h/l panning, and that no key ever produces a page-level scroll."
    expected: "Below 60 cells the two-column pages stack; below 64 cells the cards render one line each; a pane too short for every block draws the focused block alone; Tab moves the ◆ and the accent frame; movement keys only ever move the focused block's own viewport."
    why_human: "Narrow-pane legibility and the focus/scroll feel under real key repeat are exactly what the frozen frames cannot attest; the geometry law is test-gated (TestRecapFoldBoundary, TestRecapRootBlocks 30x10) but the reading experience in the pane the tool exists to serve is human."
---

# Phase quick-260916-bej: Design UI enhancement — the 3 screens Verification Report

**Phase Goal:** Design UI enhancement — the 3 screens (recap, phase detail, plan detail) look too textish; make them properly designed with real layout.
**Verified:** 2026-09-16T10:20:06Z (tree at e8af04a, including the CR-01 fix b67b4b9 and the IN-01 fix e8af04a)
**Status:** human_needed
**Re-verification:** No — initial verification (no previous VERIFICATION.md; verified against the final tree, not the SUMMARY narrative)

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
| --- | ----- | ------ | -------- |
| 1 | Every block of every level is a bordered block with its title embedded in the top rule, and the blocks fit the pane exactly — only per-block scroll, never a page-level scroll | ✓ VERIFIED | `BoxTitled` (`internal/render/box.go:161`) with `boxTopRule` (`:193`) draws `┌─ Title ──…─┐` for every block; `recapCompose` pads each frame to exactly the placement's height/width; `body()` returns the cached composed frame (`internal/tui/view.go`); `assertRecapFits` asserts exact pane geometry at 80x24/45x24/30x10; frozen `golden-recap-root-80x24.golden` lines 2–23 show four bordered blocks (KPI/Position 8 rows, `◆ Phases`/Warming 14 rows) + footer |
| 2 | Tab cycles focus between drawn blocks (Shift+Tab backwards); the focused block is marked by ◆ before its title and by the accent frame, so focus survives a NO_COLOR pane | ✓ VERIFIED | `FocusPrev` bound to `shift+tab` (`internal/tui/keys.go:112`), recap overlay groups (`:230`); `model.go` Switch branch calls `m.recapFocus(1)` while the recap is drawn; `boxTopRule` prefixes `BoxFocusMarker` (`◆`, `box.go:126`) — a printable rune, so strip-SGR keeps the signal; `TestRecapRootBlocks` passes |
| 3 | j/k move the selection inside the focused block and only that block scrolls; end-of-path presses scroll the focused block; page/half-page step by the focused block's height; h/l pan the focused block and 0 resets; g/G jump inside it | ✓ VERIFIED | `recapKey` routes movement with fall-through to `recapViewportKey`; `recapPageDelta` uses the focused `vp.Height()`; Left/Right feed the focused viewport; `Zero` → `SetXOffset(0)`; `recapJump` for g/G; `TestRecapBlockPan` (only the focused block pans; 0 resets) and `TestRecapPlanPage` (per-block scroll reach; 45-cell pan clamp) pass |
| 4 | The primary block is focused on entry (root → Phases, phase page → left waves, plan page → Execution) and every level restores the place it was left at, focus included | ✓ VERIFIED | `primary` flags on the specs in `recapRootPage`/`recapPhaseBody`/`recapPlanPage`; `recapResolvedFocus`; `adoptLevel` restores `entry.cursor`/`entry.focus`; `recapPublish` restores per-block offsets and pans; `TestRecapRoundTrip` and `TestRecapRootBlocks` pass |
| 5 | Esc at the recap root returns to the log through the same teardown Tab used (planning source stopped); at deeper levels Esc still ascends; Tab from the log still opens the recap | ✓ VERIFIED | `recapKey` routes Esc-at-root to `cycleView`; `cycleView` (`internal/tui/model.go:1205`) calls `stopPlanningSource()` + `setView(viewLog)`; the model.go Switch branch from the log routes to `cycleView` → recap; `TestRecapRootBlocks` asserts Esc→viewLog and `planningRunning() == nil`; `TestRecapLifetime` passes |
| 6 | KPI / Warming renames; Warming entries marked • and separated by exactly one blank line; identical on the TUI and on the `efx-next text` mirror | ✓ VERIFIED | `recapMeasuredHeading = "KPI"` (`internal/tui/recap.go:2013`); `RecapHeadingWarming = "Warming"` (`internal/render/recap_text.go:35`), `RecapBullet = "•"` (`:46`), `RecapWarmingLines` (`:114`) with the byte-exact blank-line rule; `recapWarmingBody` delegates to `render.RecapWarmingLines` (one body, two surfaces); root golden lines 11–14 show `• blocker: …`; the one-grammar test (`TestRecapKPIRules`) and the e2e literals in `test/cli_contract_test.go` pass |
| 7 | Phase page carries the Coverage/Verification/Blocked UAT card band and two independently scrolling wave blocks; plan page carries its Status/Wave/Autonomy band over two independently scrolling columns | ✓ VERIFIED | `recapPhaseBody` / `recapPlanPage` build the pages; `recapCardSpec`/`recapBlockSpec` in `recap_layout.go`; `golden-recap-phase-80x24.golden` and `golden-recap-plan-80x24.golden` freeze the drawn pages; `TestRecapPhaseBody` (9 subtests) and `TestRecapPlanPage` (7 subtests) pass, including the frozen 80x24 frames |
| 8 | Colour is a pure overlay with semantic meaning, and stripping the SGR from any coloured frame returns the monochrome golden byte for byte; a monochrome pane loses no information | ✓ VERIFIED | All SGR flows through `render.Style` / the tone selectors in `recap_layout.go` (accent/ok/warn/bad/dim); `TestGoldenColourOverlay` (`internal/tui/golden_test.go:442`) strips SGR and compares to the monochrome golden; `TestJoinedFrameIntegrity` "colour is an overlay on the joined frame and the gap stays unpainted"; the ◆ focus marker is a printable cell, so focus survives NO_COLOR |
| 9 | Narrow panes degrade without ever producing a page scroll: below 60 cells stack, below 64 cells the cards render one line each, a pane too short for every block draws the focused block alone | ✓ VERIFIED | `recapColumns` folds at `twoColumnWidth` (60); `recapCardLines` goes across at ≥64; `recapPlacePage` enters single-block mode when `band < len(specs)*recapBlockMinRows`; `TestRecapFoldBoundary` (60 folds / 59 stacks, digest canaries), `TestRecapRootBlocks` (30x10 single-block law), `golden-recap-kpi-phase-45x24.golden` (one-line cards) pass |
| 10 | The pre-page states (loading, load error, outside-GSD, refused-configuration statement) render through the same frame path; each is exactly the pane at every tier; the statement still rides above the report | ✓ VERIFIED | The `recapPage` state arm composes head-only pages (no border, nothing focusable, movement keys inert); the statement is prepended as head rows; `TestRecapEmptyState` / `TestGoldenRecapEmpty` (the empty golden has no `┌` border — head-only) pass; `assertFrameFits` (`golden_test.go:388`) asserts the pane fit; the keys_test coexistence contract pins the statement above the report |

**Score:** 10/10 truths verified (0 present, behavior-unverified)

### Required Artifacts

| Artifact | Expected | Status | Details |
| -------- | -------- | ------ | ------- |
| `internal/render/box.go` | Titled block primitive, focus marker, accent-vs-dim at one gate | ✓ VERIFIED | `BoxTitle` struct, `BoxTitled` (:161), `BoxFocusMarker` (:126), `boxTopRule` (:193) owns the frame colour choice; all lines measure exactly `width` cells |
| `internal/render/text.go` | `SGRBoldMagenta`, the block chrome accent | ✓ VERIFIED | Declared at `:35`, documented as the titled-block accent; reuses the shipping palette only |
| `internal/render/recap_text.go` | `RecapHeadingWarming`, `RecapWarmingLines` with • and blank-line spacing, shared figure helpers | ✓ VERIFIED | `:35`, `:46`, `:114`; entries = blockers, verification roll-up, blocked-UAT roll-up, parse problems; one blank line between entries, none after the last |
| `internal/tui/recap_layout.go` | Page/block specs, vertical allocation, focus order, per-block viewports, frame cache | ✓ VERIFIED | 797 lines: `recapBlockSpec`/`recapCardSpec`/`recapPage`, `recapAllocate` (weights + last-takes-remainder + min-rows repair), `recapPlacePage` (single-block fallback), `recapCompose`, `recapBlockLines`, place/offset structures |
| `internal/tui/recap.go` | Three levels as block pages, per-block places, focus cycle, KPI rename, single-block degrade | ✓ VERIFIED | `recapRootPage`, `recapPhaseBody`, `recapPlanPage`, `recapBuildPage`, `recapPublish`/`recapStore`, `recapFocus`, `recapPageDelta`, `recapMeasuredHeading = "KPI"` (:2013) |
| `internal/tui/keys.go` | `FocusPrev` (shift+tab), `focusHint`, recap overlay groups, footer ladder around focus | ✓ VERIFIED | Binding at `:112`; `focusHint()` → ("tab","next block"), `escHint()` → ("esc","back"); `fullHelp(viewRecap)` groups and `hintLadder(viewRecap)` rungs include the focus keys |
| `internal/tui/model.go` | Tab routed to the focus cycle while the recap is drawn, Shift+Tab bound, Esc leave path, per-block sync | ✓ VERIFIED | Switch branch (`while viewRecap → recapFocus(1)`, else `cycleView`), FocusPrev branch, `cycleView` teardown (`stopPlanningSource` + `setView(viewLog)`) |
| `internal/tui/view.go` | `body()` returns the composed recap frame | ✓ VERIFIED | `body()` → `m.recapBodyLines()` returns a copy of `m.recap.frame`; no draw path composes anything else |
| `internal/tui/columns.go` | n-column width arithmetic the block widths are read from | ✓ VERIFIED | `columnWidths`/`columnWidthsN`/`columnPad` kept; the legacy `joinColumns`/`columnGeometry` deleted (101 lines total) |
| `internal/tui/testdata/` | The 12 recap-family goldens re-frozen as the designed frames | ✓ VERIFIED | Exactly 12 recap-family goldens changed by this task, 0 log-side goldens; the root golden shows the four bordered blocks with the `◆ Phases` marker |

### Key Link Verification

| From | To | Via | Status | Details |
| ---- | -- | --- | ------ | ------- |
| `recapPublish` | layout → per-block viewport → composed frame → `body()` | single write path | WIRED | `recapPublish` places → restores places → composes → stores `m.recap.frame`; `body()` is a slice of the cache; `View()` never composes (zero-idle-CPU promise kept) |
| `updateKey` Switch branch | recap focus cycle while drawn / `cycleView` teardown on leave | `recapFocus(1)` vs `cycleView` | WIRED | `model.go` branches on `viewRecap`; `cycleView` stops the planning source and returns to the log; `TestRecapRootBlocks` asserts `planningRunning() == nil` after Esc |
| `BoxTitled` rail | `render.BoxRailPrefix` → `recapMarkerText` | cursor marker replaces exactly the two rail cells | WIRED | CR-01 fixed in b67b4b9 (guard `if marked.block != block.spec.id { return lines }`); regression subtest "the cursor marker is drawn inside a right-hand column block" in `TestJoinedFrameIntegrity` passes |
| `render.RecapWarmingLines` | Warming block's rows | one body, two surfaces (D-10) | WIRED | `recapWarmingBody` delegates to the shared helper; the one-grammar test asserts on the block's rows, and the `efx-next text` mirror emits the same body |
| Block page | allocation ladder (weights, remainder, min-rows repair, single-block fallback) | one place a pane's height is divided | WIRED | `recapAllocate` + `recapPlacePage`; asserted numbers: 80x24 → [KPI 8, Phases 14] / [Position 8, Warming 14]; 45x24 stacked → 4/4/6/8; 30x10 → Phases alone |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| -------- | ------------- | ------ | ------------------ | ------ |
| Recap root / phase / plan pages | block rows (KPI figures, Position rows, phases, plans, Warming entries) | `gsd.Model` parsed from `.planning/` artifacts (totals, phases, plans, flags) | Yes — the frozen root golden renders the fixture's real values (`0% (0/2 plans)`, `0/1 plans`), not literals | ✓ FLOWING |
| Warming block | entries | `m.Totals.Flags` (blockers, gaps, human checkpoints, blocked UAT) via `render.RecapWarmingLines` | Yes | ✓ FLOWING |
| Card bands (Coverage / Verification / Blocked UAT, Status / Wave / Autonomy) | card figures | phase/plan frontmatter + derived totals through the shared figure helpers | Yes | ✓ FLOWING |
| Pre-page states | head rows | `recapStateRows` (load error, loading, outside-GSD) + the refused-configuration statement | Yes — state literals are the state's own strings, not placeholders | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| -------- | ------- | ------ | ------ |
| Focus cycle, primary focus, single-block law, Esc teardown (`planningRunning() == nil`) | `go test ./internal/tui/ -run '^TestRecapRootBlocks$' -count=1` | PASS (0.08s) | ✓ PASS |
| Only the focused block pans; 0 resets the pan | `-run '^TestRecapBlockPan$'` | PASS | ✓ PASS |
| Per-level place restore, focus included (state transition) | `-run '^TestRecapRoundTrip$'` | PASS | ✓ PASS |
| Fold boundary at 60/59 cells (state-dependent layout) | `-run '^TestRecapFoldBoundary$'` | PASS (0.18s) | ✓ PASS |
| Plan page per-block scroll reach + 45-cell pan clamp + frozen frame | `-run '^TestRecapPlanPage$'` | PASS (0.22s) | ✓ PASS |
| Phase page band, ascend/descend, frozen frame | `-run '^TestRecapPhaseBody$'` | PASS (0.28s) | ✓ PASS |
| CR-01 regression: cursor marker inside a right-hand column block; coloured overlay equality; recorded bytes | `-run '^TestJoinedFrameIntegrity$'` | PASS (0.48s) | ✓ PASS |
| Strip-SGR equivalence with the monochrome golden | `-run '^TestGoldenColourOverlay$'` | PASS | ✓ PASS |
| Whole workspace suite at the verified tree | `go test ./... -count=1` | exit 0 — follow, git, gsd, log, measured, render, tui, watch, test all `ok` | ✓ PASS |

### Probe Execution

| Probe | Command | Result | Status |
| ----- | ------- | ------ | ------ |
| (none) | `find scripts -path '*/tests/probe-*.sh'` | no `scripts/` tree and no probe declared in the PLAN/SUMMARY | n/a — feature task, no probes |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| ----------- | ----------- | ----------- | ------ | -------- |
| RECAP-02 | `260916-bej-PLAN.md` | Drill down waves → phases → plans (Enter/Esc), with wave/dependencies/status from frontmatter and artifact existence | ✓ SATISFIED | `TestRecapPhaseBody` "Enter opens the phase page and Esc returns to the root"; descent/ascent and wave grouping preserved under the new block pages; figures unchanged (D-12) |
| KPI-01 | `260916-bej-PLAN.md` | Dashboard shows phases/plans progress derived from artifacts with one documented precedence rule; divergences surface as diagnostics | ✓ SATISFIED | KPI block + Position block + card bands read the same derived model; `TestRecapKPIRules`, `TestRecapKPILevels`, `TestRecapMeasuredPosition` pass |
| KPI-03 | `260916-bej-PLAN.md` | Dashboard counts verification failures, human checkpoints (`autonomous: false`) and blocked UAT items from artifacts, auto-refreshed | ✓ SATISFIED | Verification / Blocked UAT cards and the Warming roll-up read `m.Totals.Flags`; `TestRecapMeasuredPosition` and the frozen goldens assert the counts |

No orphaned requirements for this task: the PLAN declares exactly RECAP-02, KPI-01, KPI-03. (REQUIREMENTS.md maps RECAP-02/03/05 + KPI-01/03 to milestone Phase 4, not to this quick task.)

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| ---- | ---- | ------- | -------- | ------ |
| `internal/tui/recap_layout.go` | 530-533, 728-731 | Unreachable "unboxed block" branches documented as a shipped degradation (REVIEW WR-01, left open) | ℹ️ Info | Dead defensive path; no must-have truth asserts it and no test reaches it (`recapPlacePage` returns before any block can be under `recapBlockMinRows`). Misleading comment for future readers; if ever activated it would drop the cursor marker (CR-01 class). Not a debt marker, not a goal violation |
| `internal/tui/testdata/planning-fixture/STATE.md`, `…/02-fixture-phase/02-UAT.md`, 7 goldens | — | "Attention" survives in fixture prose + the goldens rendering it (WINDOWS #41, disclosed) | ℹ️ Info | Confined to testdata: `grep -rn Attention --include="*.go" internal/ cmd/ \| grep -v _test.go` → 0. The task's audit reaches zero in product code; the plan forbade moving those goldens. Accepted ledger entry, not an undiscovered gap |
| all changed files | — | `TBD`/`FIXME`/`XXX` markers | none | Zero debt markers in any changed file |
| `internal/tui/*` | — | Mouse mode / read-only invariants | none | `MouseMode` unset; the task writes no repository state (goldens are test fixtures) |

### Human Verification Required

### 1. The three redesigned surfaces read as designed in a real pane

**Test:** Open a real pane (80x24 or wider) on a repository with GSD artifacts and read the recap root, a phase page (Enter on a wave/phase) and a plan page. Check borders and titles-in-the-rule, the KPI/Position/Phases/Warming blocks, the ◆ focus marker and accent frame, the card bands, the semantic colour of the figures, and that nothing scrolls at page level.
**Expected:** Every block is a bordered box whose title sits inside its top rule; the focused block carries ◆ before its title and the accent frame; figures carry the semantic tones (green ok/zero, amber in-progress, red blocked); the frame fills the pane exactly with only the footer below it.
**Why human:** The task's goal is a visual one (the screens "look too textish"). The goldens prove the bytes and the tests prove the geometry, but whether the surfaces actually read as designed — colour balance, spacing, the pane's feel — is a judgment only the eye in the real terminal can make. SUMMARY coverage D5 declares this `human_judgment: true`.

### 2. The narrow-pane tier stays legible and navigable in the real herdr pane

**Test:** Repeat the read at the user's usual narrow herdr width (the 45-cell tier, or narrower): check the stacked layout, the one-line KPI cards, the Tab/Shift+Tab cycle, per-block j/k scrolling and h/l panning, and that no key produces a page-level scroll.
**Expected:** Below 60 cells the pages stack; below 64 cells the cards render one line each; a pane too short for every block draws the focused block alone; Tab moves the ◆ and the accent frame; movement keys only move the focused block's own viewport.
**Why human:** Narrow-pane legibility and the focus/scroll feel under real key repeat cannot be attested by frozen frames. The geometry law is test-gated (`TestRecapFoldBoundary`, `TestRecapRootBlocks` 30x10) but the reading experience is human.

### Gaps Summary

No gaps. All 10 must-have truths and all 10 artifacts verify on the final tree (e8af04a), with the CR-01 fix (b67b4b9) and IN-01 fix present, all 5 key links wired, and the full workspace suite green at that exact commit. The two open items are explicitly non-blocking: REVIEW WR-01 is unreachable defensive code with a misleading comment (no must-have asserts it), and WINDOWS #41 is a disclosed ledger entry confined to testdata fixture prose and the goldens that render it, with zero occurrences in product code. The single outstanding item is the human read of the redesign in a real pane — the design goal's own success condition.

---

_Verified: 2026-09-16T10:20:06Z_
_Verifier: Claude (gsd-verifier)_
