---
phase: quick-260916-bej
plan: 01
subsystem: tui
tags: [recap, block-layout, focus-cycle, per-block-viewport, plan-page, build-page, legacy-path-deletion, golden-fixture]

requires:
  - phase: 04-recap-dashboard-derived-kpis
    provides: the sectioned root, the derived model and the recap's single publish path
  - phase: 05-measured-kpis-hardening
    provides: the measured KPI rows, the UAT's order supersede and the 45x24 fold contract
  - phase: quick-260915-qg1
    provides: the one-owner-per-keypress rule the block model preserves

provides:
  - "One drawing path for every recap surface: every level and every pre-page state is a page of titled blocks composed by recapCompose into m.recap.frame; the shared viewport, the flat-body arms and the wrap-height table are deleted"
  - "A focus cycle over the drawn blocks (Tab/Shift+Tab) with the focused block marked by the monochrome diamond and the accent frame; j/k, page keys, g/G, h/l and 0 all address the focused block alone"
  - "The plan page: identity head, a Status/Wave/Autonomy card band and two columns (Execution + Must haves | Summary), each block scrolling on its own"
  - "The build page: one block titled Build or Tests, its body the retained run"
  - "columnWidthsN, the n-column width helper the placement reads; the composer enforces the marker's left-block identity rule"
  - "The 12 recap-family goldens re-frozen as designed frames; the log canaries untouched"

affects: [recap-ui, golden-fixtures, windows-ledger]

actuals:
  tokens: 115801   # chars/4 over the realized diff (463,205 chars across the three commits' code and fixtures)
  tasks: 3
  commits: 3    # measured: git rev-list --count 5159b7b..HEAD
  plan_head_before: 5159b7b9033a8882bf97d9f80288fbbe9ff7b756

tech-stack:
  added: []
  patterns:
    - "A page is head + cards + blocks; recapPlacePage divides the band (weights, last takes the remainder, min-3-row repair, single-block fallback for the focused block when the band cannot hold them all), recapCompose draws each block with render.BoxTitled and joins the row's runs with the reserved gap"
    - "A block is the scroll unit: each placed block owns a viewport (SoftWrap off, panStep 4) and its stored place; the follow moves a block's offset only when the selected row is outside its window, in line indices off the block's own wrap table"
    - "The composer wraps every row to the block's interior before the box draws it, so a block's content is never wider than the block and the follow table and the component cannot disagree by a line"
    - "One write path: recapPublish composes the frame into m.recap.frame; recapRepaint recomposes after a viewport mutation; View() slices the cache (the zero-idle-CPU promise holds)"

key-files:
  created:
    - internal/tui/recap_layout.go
    - internal/render/box_test.go
  modified:
    - internal/render/box.go
    - internal/render/recap_text.go
    - internal/render/text.go
    - internal/tui/recap.go
    - internal/tui/columns.go
    - internal/tui/buildpage.go
    - internal/tui/keys.go
    - internal/tui/model.go
    - internal/tui/view.go
    - internal/tui/recap_test.go
    - internal/tui/columns_test.go
    - internal/tui/measuredstate_test.go
    - internal/tui/model_test.go
    - internal/tui/keys_test.go
    - internal/tui/view_test.go
    - internal/tui/soak_test.go
    - test/cli_contract_test.go
    - test/live_tree_test.go
    - internal/tui/testdata (12 recap-family goldens)
    - .planning/WINDOWS.md

key-decisions:
  - "The verification figure's separator is the comma the mirror always carried (`0 gaps, 0 human checkpoints`): the plan's sketch showed a middle dot, and the exact-wording clause plus the byte-identity between the Warming line and the phase card settle it for the comma"
  - "recapBody/recapRows/recapMarkerText live in recap_test.go as test methods: the production symbols they named were deleted, and flattening a page back into rows is test vocabulary now"
  - "The plan page's and build page's heading rows and blank separators are gone: the title in the top rule and the block's border do that work"
  - "The composer enforces the marker's identity rule rather than assuming it: a marked line must be the left block of its row, so a right-column block's rows carry no marker"
  - "The old section name survives only where it cannot be edited away: the fixture's own prose (a blocker sentence and a UAT heading) and the goldens that render it (WINDOWS #41)"

requirements-completed: [RECAP-02, KPI-01, KPI-03]

coverage:
  - id: D1
    description: "The root is four boxed blocks with the focused one marked, Tab/Shift+Tab cycle the focus, Esc leaves to the log and the planning source stops; the 80x24/45x24/30x10 frames fit exactly"
    requirement: "RECAP-02"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapRootBlocks, #TestGoldenRecapRoot, #TestRecapFoldBoundary"
        status: pass
    human_judgment: false
  - id: D2
    description: "The phase page is its identity row, the Coverage/Verification/Blocked UAT card band in the colour map's tones, and the wave groups split across two independently scrolling blocks"
    requirement: "RECAP-02"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPhaseBody, #TestRecapKPIRules, #TestRecapKPILevels"
        status: pass
    human_judgment: false
  - id: D3
    description: "The plan page is its identity head, the Status/Wave/Autonomy band and two columns (Execution + Must haves | Summary), reachable and pannable block by block"
    requirement: "RECAP-02"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage, #TestRecapPlanPageFallsBack"
        status: pass
    human_judgment: false
  - id: D4
    description: "The one drawing path: no m.recap.vp, no recapScrollsViewport/recapWrappedHeights/recapBodyWidth, no legacy publish or flat-body arm survives; every pre-page state draws through the composer"
    requirement: "RECAP-02"
    verification:
      - kind: unit
        ref: "the Task 3 deletion greps + internal/tui/recap_test.go#TestRecapEmptyState, #TestGoldenRecapEmpty"
        status: pass
    human_judgment: false
  - id: D5
    description: "How the three redesigned surfaces read in a real herdr pane — the designed frames are frozen and gated, but the pane read itself is Laurent's"
    requirement: "RECAP-02"
    verification: []
    human_judgment: true
    rationale: "A UAT-style read of the pane; the goldens prove the bytes, not that the design reads well in the pane it serves"

duration: 2h16m
completed: 2026-09-16
status: complete
---

# Quick 260916-bej: Design UI enhancement — recap, phase & plan screens Summary

**Every recap surface is now a page of titled, focused blocks drawn through one composer — the root's four blocks, the phase's KPI band over two wave columns, the plan's identity head over two scrolling columns, and the build page's single Build/Tests block — with the shared viewport, the flat-body path and their helpers deleted.**

## Performance

- **Duration:** ~2h16m (plan file written 09:43, last commit 11:59, local 2026-09-16; the run's own start predates the compaction that split this session)
- **Started:** 2026-09-16 ~09:43 (approximately; the plan handoff)
- **Completed:** 2026-09-16 ~11:59
- **Tasks:** 3
- **Files changed:** 32 across the three commits (4,655 insertions, 2,227 deletions), 12 of them the recap-family goldens

## Accomplishments

- **The root is four titled, focused blocks (task 1).** `render.BoxTitled` embeds a block's title in its top rule and prefixes the focused block's title with `◆`; `recap_layout.go` (new; 682 lines in task 1, 796 at the end) owns the page/block specs, `recapPlacePage`'s allocation ladder, the per-block viewports, the focus order and `recapCompose`. The state pages (loading, load error, outside-a-project, refused configuration) ride the same frame path from this task on, which is what later let the legacy viewport be deleted without leaving a state undrawn. The overlay, the footer ladder and the key map were rewritten around the focus cycle.
- **The phase page is its KPI band over two wave columns (task 2).** `RecapCoverageFigure`/`RecapVerificationFigure`/`RecapBlockedUATFigure` are exposed in the mirror and the lines compose from them, so the Coverage card and the Position line spell one figure; the wave groups split `ceil(g/2)` across two titled blocks (`Waves 1–2` | `Waves 3–…`), and a planless or single-group phase gets one full-width `Waves` block. `recapAttentionLine` and the phase-local coverage spelling are deleted.
- **The plan page and the build page, and the legacy path deleted (task 3).** The plan page is identity head + `Status`/`Wave`/`Autonomy` cards + `Execution` and `Must haves` | `Summary`; the build page is one block titled `Build` or `Tests` (the run kind's own label). `recapOffset.offset` and `recapState.vp` go, `recapPublishLegacy`/`recapStored`/`recapFramed`/`recapLines`/`recapWrappedHeights`/`recapBodyWidth`/`recapFollowCursor`/`recapFlatPage` and the flat-body arms go, `recapBodyLines()` returns `m.recap.frame` on every level, and `columns.go` gains `columnWidthsN` while the dead join machinery (`joinColumns`, `columnGeometry`, the span arithmetic) is deleted. The composer now enforces the marker's left-block identity rule rather than assuming it.
- **One write path, one frame cache.** `recapPublish` builds the page, places it, publishes each block's content and composes `m.recap.frame`; `recapRepaint` recomposes after a viewport mutation; `View()` slices the cache. The block viewports are sized from the placement, so a resize re-places once.
- **The 12 recap-family goldens are the designed frames; the log canaries did not move.** Task 1 moved 12 fixtures (four footer-only, the empty state page, the six root-bearing frames and the 45x24 stacked root), task 2 exactly the two phase frames, task 3 exactly the plan and build frames. The three digest sites re-recorded each moved entry with a named reason; the log-side entries (`compact-30x10`, `compact-44x20`, …) still hash to their pre-plan digests.
- **The `Attention` name is gone from the code.** `RecapHeadingAttention` → `RecapHeadingWarming` propagated through the mirror, the overlay, the footer and the e2e literals (`test/cli_contract_test.go`, `test/live_tree_test.go`), and the two doc comments that still said "Attention" were rewritten.

## Task Commits

1. **Task 1: The recap root as focused, titled blocks — the band's slice through every layer** — `e519cba` (feat; the block primitive, the layout engine, the root page, the state pages, the key/footer rewrite, 12 goldens re-frozen, three digest sites re-recorded)
2. **Task 2: The phase page — KPI band + two wave columns, with the shared figure helpers** — `c10a85b` (feat; the figure helpers, `recapPhaseBody`, the phase view arm off the shared viewport, the test re-aims, the two phase goldens)
3. **Task 3: The plan page and the build page, the legacy path deleted, and the whole-surface audit** — `070df5d` (feat; the two pages, the deletion, `columnWidthsN`, the pan assertion, the plan and build goldens, the final audit)

The plan file, this SUMMARY and `STATE.md` stay uncommitted by design: the orchestrator's docs commit carries them.

## Files Created/Modified

- `internal/tui/recap_layout.go` — **created** (task 1: 682 lines; task 3: +110): the block/page/card specs, the placement, the composer, the frame cache, the plan-page tone selectors, the marker's left-block rule.
- `internal/render/box.go` + `box_test.go` — **the titled primitive** (task 1): `BoxTitled`, `BoxTitle`, `BoxFocusMarker`, the accent-vs-dim gate; the doc comments naming the consumer of the rails now cite `recapReplaceRail`.
- `internal/tui/recap.go` — the three levels as pages, the focus cycle, the per-block places; 516 lines changed in task 3 alone, net −500 for the whole task.
- `internal/tui/columns.go` + `columns_test.go` — `columnWidthsN` added; `columnGeometry`, `span`, `columnRowLines`, `columnLines`, `joinColumns`, `recapRowAt` deleted (−181 net).
- `internal/tui/buildpage.go` — the heading row dropped; the block's title names the command now.
- `internal/tui/view.go` — `recapBodyLines()` returns the frame cache on every level; the per-level branches are gone.
- `internal/tui/model.go`, `keys.go`, `view.go` — Tab routed to the focus cycle while the recap is drawn, Shift+Tab bound, Esc's leave path, the overlay and ladder rewritten.
- `internal/tui/recap_test.go` — the whole-surface re-aim: `TestRecapRootBlocks` and `TestRecapPositionBlock` (new), `TestRecapPlanPage` (three subtests), `TestRecapBlockPan` (inverted from `TestRecapNoPan`), the phase/root legs of `TestRecapKPIRules`/`TestRecapFoldBoundary`/`TestRecapWrapFollow`, and the three digest tables.
- `internal/tui/testdata/` — the 12 recap-family goldens; the log fixtures byte-identical.
- `.planning/WINDOWS.md` — entry 41 appended (`deviation`, the residual fixture prose).

## Measured Evidence

| Quantity | Value | Source |
|---|---|---|
| Golden audit, task 1 | 12 recap-family fixtures, the four footer-only frames verified by `git show` + `sed '$d'` (body hashes equal) | `git show e519cba --stat -- internal/tui/testdata/` |
| Golden audit, task 2 | `golden-recap-phase-80x24.golden`, `golden-recap-kpi-phase-45x24.golden` — nothing else | the Task 2 verify block |
| Golden audit, task 3 | `golden-recap-plan-80x24.golden`, `golden-buildoutput-80x24.golden` — nothing else | the Task 3 verify block |
| Plan digest (tables 1 and 2) | `9d52205b233048cb11e46259db8c53d18ac3a998f9505235300b21d630419580` | `recap_test.go:1549`, `:3159` |
| Build digest (table 1) | `aefdc1cb773ced5a17126aaa4cc9920393a468316290dda04ef59552d40e0b62` | `recap_test.go:1553` |
| Log canary (untouched) | `compact-30x10.golden` `4cdc4161…`, `compact-44x20.golden` `ed53473c…` | `recap_test.go:1662`, `:3145` |
| Frame cache at every level | `recapBodyLines()` returns `m.recap.frame`; `! grep -q "m.recap.vp\b" recap.go view.go model.go` | the Task 3 verify greps |
| Deleted symbols | `! grep -rn "recapScrollsViewport\|recapWrappedHeights\|recapBodyWidth" internal/tui/recap.go` | the Task 3 verify grep |
| Plan-frame shape | `Execution`, `Must haves`, `Summary`, `Status`, one `◆`, no ESC, two placed columns at 80x24 | the Task 3 verify greps + `placedColumnCount` |
| 45-cell plan page | one placed column; each block's pan ceiling 0; one `l` lands on `min(panStep, ceiling)`; frame fits | `TestRecapPlanPage`'s 45-cell subtest |
| Attention audit | 9 matches, all under `internal/tui/testdata/` (2 fixture files + 7 goldens rendering the fixture's blocker prose); zero in code | `grep -rn "Attention" internal/ test/` |
| Full suite | `ok` for all 8 packages + `test` 70.371s | `go test ./... -count=1` |
| `gofmt` | clean over `internal/tui/` and `internal/render/` | `gofmt -l` empty |

## Deviations from Plan

**1. [Plan-internal — Task 2] `RecapVerificationFigure` spells the comma, not the sketch's middle dot**

- **Found during:** Task 2, implementing the figure helpers.
- **Issue:** The plan's sketch showed `"0 gaps · 0 human checkpoints"`, while Task 1's mandated exact wording was `verification: %d gaps, %d human checkpoints` — the two clauses contradict each other, and the mirror's line is asserted byte-for-byte.
- **Fix:** The comma wins: `RecapVerificationFigure(f)` = `"%d gaps, %d human checkpoints"`, so the Warming line keeps its bytes and the phase card and the line remain one spelling. The helper's doc states the choice.
- **Files modified:** `internal/render/recap_text.go`
- **Committed in:** `c10a85b`

**2. [Design-consistent — Task 3] The build page's rows no longer lead with a heading row**

- **Found during:** Task 3, composing `recapBuildPage`.
- **Issue:** The plan says the build page's body is "today's content, unchanged", but today's rows began with `recapSectionHeader(<kind>)` — and the design's own rule (task 1: heading rows are excluded; the title lives in the border) puts that name in the block's title.
- **Fix:** `buildPageRows` emits the outcome first and the block's title carries `Build`/`Tests` (`recapBuildTitle`); `TestBuildOutputPage`, `TestBuildPageNavigation` and `TestGoldenRecapMeasuredBuild` assert the title on the block spec.
- **Files modified:** `internal/tui/buildpage.go`, `internal/tui/recap_test.go`
- **Committed in:** `070df5d`

**3. [Design-consistent — Task 3] The plan page's blank separator rows are gone**

- **Found during:** Task 3, regrouping the plan body into blocks.
- **Issue:** The old flat body spent a blank row between its four groups (`recapPlanBody`: identity, execution, must haves, summary). The blocks drop those rows: the identity is the page head and each group's border separates it.
- **Fix:** The rows are the groups' own lines, verbatim, with no separator rows; the head is drawn unboxed above the band.
- **Files modified:** `internal/tui/recap.go`
- **Committed in:** `070df5d`

**4. [Fixture reality — Task 3] The plan page's pan leg asserts the clamp, not a full step**

- **Found during:** Task 3, rewriting the old 45-cell no-pan assertion as the pan assertion.
- **Issue:** The plan says "a block's own content pans inside the block when `l` is pressed"; because the composer wraps every row to the block's interior, at 45 cells each block's content is no wider than the block and `l` lands on the clamp — a full `panStep` would be a claim the fixture cannot produce.
- **Fix:** The leg asserts `blockPan == min(panStep, blockPanCeiling(...))` (0 at 45 cells), the cursor does not move, and the frame still fits; `TestRecapBlockPan` keeps the full-step case at 80x24.
- **Files modified:** `internal/tui/recap_test.go`
- **Committed in:** `070df5d`

**5. [Test re-aims — Task 2] The follow fixture widened to nine phases and `TestRecapCursorFollow` re-based**

- **Found during:** Task 2, moving the phase page off the shared viewport.
- **Issue:** The phase legs of the wrap/follow tests drove the shared viewport the phase page no longer uses, and the fixture's six phases no longer overflow the composer's band at the legs' heights.
- **Fix:** `followFixture` carries nine phases, the height-10 legs re-baseline on the block's own six interior rows, and the helpers read the focused block's place. Properties unchanged.
- **Files modified:** `internal/tui/recap_test.go`
- **Committed in:** `c10a85b`

**6. [Placement — Task 2] The phase band's tone selectors and the wave-block ids live in `recap_layout.go`**

- **Found during:** Task 2.
- **Issue:** The plan named the selectors but not their home.
- **Fix:** They sit in `recap_layout.go` beside the layout vocabulary and the card spec, the file task 1 established for the coverage selector the Position row and the Coverage card share.
- **Files modified:** `internal/tui/recap_layout.go`
- **Committed in:** `c10a85b`

**7. [Audit exception — Task 3] The `Attention` audit reaches zero in code, not zero in `testdata/`**

- **Found during:** Task 3's whole-surface audit.
- **Issue:** The plan's audit asks that no `Attention`-named symbol or literal survive anywhere in `internal/` and `test/`. Symbol and literal are gone (`RecapHeadingWarming`; the four test comments re-aimed; the e2e literals renamed), but the fixture's own prose still carries the name — `planning-fixture/STATE.md:33` (a recorded blocker sentence) and `02-fixture-phase/02-UAT.md:21` (a UAT heading) — and the blocker sentence renders into seven goldens.
- **Why it stands:** The fixture stands in for a user's `.planning/` artifact, and the recap's contract is to render artifacts as they are, never to rewrite them; moving the prose would also move seven goldens and their digests, which the plan's own rule forbids in this task ("the 10 already-redesigned recap goldens must NOT move again").
- **Fix:** The four in-code comments now say Warming; the residual is recorded as WINDOWS #41 (kind `deviation`, open) so a ship-time reader meets it.
- **Files modified:** `.planning/WINDOWS.md`
- **Committed in:** uncommitted (ledger entry; the SUMMARY carries the explanation)

**8. [Repo hygiene — uncommitted] `05-VERIFICATION.md` frontmatter repaired**

- **Found during:** Task 1, reading the phase's own artifacts.
- **Issue:** `.planning/phases/05-measured-kpis-hardening/05-VERIFICATION.md` opened with `------` (six dashes), which the frontmatter parser reads as a broken block.
- **Fix:** Repaired to `---`. Left uncommitted with the other docs artifacts — the orchestrator's docs commit carries it.
- **Files modified:** `.planning/phases/05-measured-kpis-hardening/05-VERIFICATION.md`

---

**Total deviations:** 8 (1 plan-internal contradiction, 2 design-consistent re-expressions, 1 fixture reality, 1 test re-aim, 1 placement choice, 1 audit exception, 1 repo-hygiene repair)
**Impact on plan:** No behaviour, API or file-set change beyond the plan's declared files; the two goldens tasks 1 and 2 re-froze did not move again, and the log fixtures never moved.

## Issues Encountered

- The redesign deliberately moved frames the digest tables froze; the three sites were re-recorded with named reasons, and the log-side entries were left at their 260915-qg1 values as the leak probe. No collision appeared.
- `gofmt` flagged one alignment in `recap.go`'s plan-page spec after the final comment edits; fixed before commit.
- No package was installed and no dependency changed.

## User Setup Required

None — no external service configuration required.

## Next Phase Readiness

- The three surfaces the quick task redesigned (root, phase, plan) plus the build page are frozen as designed frames; the 45x24 and 30x10 tiers are gated (`assertFrameFits`, the fold boundary, the single-block law), so the next change to the layout fails on a named gate rather than on a screenshot.
- WINDOWS #41 is open: the fixture prose carrying the old section name. It is cosmetic (testdata only) and its closure means editing the fixture and re-freezing the seven goldens it renders — a deliberate follow-up, not a leak.
- The design feedback loop stays as established: remaining UI polish is routed through `/gsd-quick`, not gap closure.
- The read-only invariant holds: nothing in this quick task writes the repository or `.planning/`, and no test writes the live tree.

---
*Quick task: 260916-bej*
*Completed: 2026-09-16*

## Self-Check: PASSED

- `internal/tui/recap_layout.go` — FOUND (created in `e519cba`; extended in `070df5d`)
- `internal/render/box_test.go` — FOUND (created in `e519cba`)
- `internal/tui/testdata/golden-recap-plan-80x24.golden` — FOUND (regenerated in `070df5d`)
- `internal/tui/testdata/golden-buildoutput-80x24.golden` — FOUND (regenerated in `070df5d`)
- `.planning/quick/260916-bej-design-ui-enhancement-the-3-screens-reca/260916-bej-SUMMARY.md` — FOUND; frontmatter parses (`status: complete`)
- Commits `e519cba`, `c10a85b`, `070df5d` — FOUND in `git log --oneline --all`; `git rev-list --count 5159b7b..HEAD` = 3, matching `actuals.commits`
- `go test ./... -count=1` — PASS (all 8 packages; `internal/tui` 18.966s, `test` 70.371s)
- Task 1 gates — PASS (`TestRecapRootBlocks`, `TestRecapBlockPan`, `TestGoldenRecapRoot`, the four footer-only frame audits, the three digest sites re-recorded)
- Task 2 gates — PASS (the two phase goldens only, the three `Recap*Figure` greps, `! grep "recapAttentionLine\|recapCoverageLine"`, gofmt clean)
- Task 3 gates — PASS (full suite, the two-fixture diff scope, `! grep "m.recap.vp\b"`, `! grep "recapScrollsViewport\|recapWrappedHeights\|recapBodyWidth"`, `Execution`/`Status`/`◆` in the plan golden, gofmt clean)
- Attention audit — RUN; code clean, 9 matches all under `internal/tui/testdata/` (WINDOWS #41, accepted exception)
- `git diff --diff-filter=D --name-only HEAD~1 HEAD` — empty (no deletions)
- Plan file, `STATE.md`, `05-VERIFICATION.md` and this SUMMARY left uncommitted by design: the orchestrator's docs commit carries them
