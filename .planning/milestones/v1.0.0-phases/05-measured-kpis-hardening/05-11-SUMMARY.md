---
phase: 05-measured-kpis-hardening
plan: 11
subsystem: ui
tags: [go, tui, measured-kpis, gap-closure, kpi-surface, border-cards, ansi-safe, golden-frames, gap-G-05-1]

requires:
  - phase: 05-measured-kpis-hardening
    provides: "LOCResult and the git-state counts, the Result classification with its Method, and the ages D-09's rows are composed from — the figures, the rules and the instants the block renders (05-03, 05-06)"
  - phase: 05-measured-kpis-hardening
    provides: "The recap harness (measuredFixtureModel, runFixtureModel, measuredRowMatching, recapRootPath) and the measured rows' failure clauses — the fixtures and the helpers every re-anchored gate in this plan reads the cards through (05-08, 05-10)"
  - phase: 05-measured-kpis-hardening
    provides: "The stored-string discipline (rows composed on the update goroutine, refreshMeasuredAges) and the one styling gate render.Style — the two rules the block's cards obey unchanged (05-04, 05-05)"

provides:
  - "internal/render/box.go — the product's first block primitives beside render.Style: Box (bordered, padded, ANSI-aware wrap with a count-gap break refusal), BoxRail/BoxRailPrefix (the two cells the recap's cursor marker shares), BoxInset, boxMinWidth and BoxDrawn (the threshold Box itself branches on)"
  - "The card grammar in the Measured block: a stored row carrying a line break is a figure card — the figure alone and emphasised on the first content line, its qualifications beneath — while a stored row with no break is the figure-less failure statement, one plain indented row with no card, no marker and no age"
  - "measuredFigureRows and recapCardWidth — the block's one composer, which reports the figure's own row index so a selectable card's identity sits on the line the figure is read on"
  - "The run figures as cards: build and test compose figure + qualifier on the figure line (the count keeping its SGRBoldRed register) with the classification's own method and the age on the clause line beneath"
  - "A rail-aware cursor marker (recapMarkerText): a selected row's leading two cells are the card's rail or the row's indent, matched through render.BoxRailPrefix so the box and the marker cannot drift"
  - "assertKPIFrameFits extended to the body width: every block row within recapBodyWidth and every drawn rule measuring it exactly, at 80x24, 45x24 and 30x10"

affects: [05-VERIFICATION, 05-REVIEW, 05-12, 05-UAT, KPI-06]

actuals:
  tokens: 32530
  tasks: 3
  commits: 3
plan_head_before: f93f89205de30efdef5126478c17bcdefb9b9618

tech-stack:
  added: []
  patterns:
    - "A block primitive that owns its own threshold: BoxDrawn is the predicate Box branches on, so a caller that must know where a boxed block's content begins asks the primitive rather than counting lines and re-deriving a width it does not own"
    - "One composer per surface: the run figures are drawn by measuredFigureRows (the same function the loc and git figures go through) rather than by a second card builder, and the composer reports the figure's row so placement is not re-derived by the caller"
    - "The shape discriminator lives in the stored string: a line break means 'this figure has a value', its absence means 'the walk did not run' — read off the string the composer wrote rather than from a flag beside it, so the two shapes cannot disagree"
    - "A card's figure line carries no indent: the card's own rail is the gutter, and an extra indent would set a figure two cells right of its siblings in the same block"
    - "Emphasis is an overlay on composed content: the accent wraps the figure line after composition and every inner register (SGRBoldRed on a non-zero count) survives inside it; stripping SGR returns the monochrome bytes exactly"
    - "A selectable row's identity sits on the row the reader reads the value on, not on the block's decoration — the cursor's marker replaces the leading two cells of the row it lands on, so an identity on a rule would spend a border cell"

key-files:
  created:
    - internal/render/box.go
    - internal/render/box_test.go
  modified:
    - internal/tui/recap.go
    - internal/tui/recap_test.go
    - internal/tui/measuredstate_test.go
    - internal/tui/testdata/golden-recap-measured-80x24.golden
    - internal/tui/testdata/golden-recap-measured-45x24.golden
    - internal/tui/testdata/golden-recap-measured-build-80x24.golden
    - internal/tui/testdata/golden-recap-root-80x24.golden
    - internal/tui/testdata/golden-recap-stale-80x24.golden
    - internal/tui/testdata/golden-recap-updating-80x24.golden
    - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden

key-decisions:
  - "The Measured block leads the root, above Position — the UAT report (G-05-1, 05-UAT.md test 1, severity major) is the authority that supersedes the pinned 05-CONTEXT.md decision that reserved the band for after Attention, and 05-12 then pairs it beside Position in the two-column top band; the band-after-Attention arrangement is one revert away and the layout assertion was inverted rather than deleted"
  - "One band survives the move (K7/A-05-02, UAT test 3) with its internal order fixed: loc, then git, then the configured commands in the order the configuration declares them — a reader who learned the block's shape must not find it rearranged by whichever measurement landed first"
  - "The run figures keep the marker-less provenance UAT test 7 accepted: the run cards carry no 'counted' mark, because a run's count is not a reading of the repository taken behind the reader's back — it is the result of a key the reader pressed — and adding or dropping a marker would have been a silent provenance change"
  - "A non-zero run count keeps its SGRBoldRed error register inside the card: the count is composed with its own register and the card's emphasis is wrapped around it afterwards, so the red is intact; the one consequence is that a qualifier following the count (e.g. ' · exit 7') renders after the count's own reset and so loses the accent — accepted and recorded, matching the git card's identical construction, where the coloured conflicts clause is the figure line's last element"
  - "The run card's figure line is not indented: the card's rail is the gutter the loc and git figures are drawn behind, so an indent on top of it would put the run's figure two cells right of the figures it stands beside; only the figure-less arms (in flight, could not run) keep the plain row's indent, because they are rows outside any card"
  - "The identity of a selectable run row sits on the card's figure line, and the row index comes from the composer (measuredFigureRows) rather than from counting lines — the first attempt put it on the card's top rule, where the cursor's marker would have replaced two border cells"
  - "render.BoxDrawn is exported so the tui can ask where a box's content starts without re-deriving boxMinWidth; Box branches on the same predicate, so the answer and the drawing cannot disagree"
  - "Only golden-recap-measured-build-80x24 was regenerated: it is the one frozen frame that holds a run row (grep for 'build:' over testdata finds no other), so the plan's conditional regeneration of the stale, updating and kpi-clear goldens did not fire — their fixtures hold no run card and their bytes are unmoved from Task 1's regeneration"

patterns-established:
  - "Card grammar: a figure is isolated and emphasised on its own line inside a bordered, padded box, with its qualifications (provenance mark, shortfall, age, failure clause) on the line beneath — the shape is a property of the composer, not of any one figure"
  - "Block width is one value: recapCardWidth/recapBodyWidth is shared by the card, the viewport's soft wrap and the height table, so a card line is always exactly one wrapped row and the follow arithmetic is exact rather than approximate"
  - "Deliberate re-anchoring over preservation: when a planned reshape falsifies a gate, the gate is rewritten to the property it was keeping (count on the figure line, rule and marker on the clause line) and the rewrite is listed in the plan — never relaxed to make the new shape pass"

requirements-completed: [KPI-02, KPI-04, KPI-05, KPI-06]

coverage:
  - id: D1
    description: "The Measured block leads the recap root — its heading above the Position heading and above the parse-problems line — with the code card first and the git card after it, each figure isolated and emphasised inside a printed border"
    requirement: "KPI-06"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapMeasuredPosition (subtests: a measured model renders the heading, the code card and the git card, in that order; the frame carries both figures, each with its own age, and what the walk left out)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapMeasured (structural pins: heading first, a top rule under it, the code card before the git card, each card's figure and qualification surviving the frame)"
        status: pass
    human_judgment: false
  - id: D2
    description: "The run figures join the card grammar: a held build or test result renders a bordered card whose figure line states the count the rule accepted (with the outcome the count alone cannot state), and whose clause line beneath names the classification's own method and the age; the figure-less arms render one plain indented row with no card, no marker and no age"
    requirement: "KPI-05"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestMeasuredLineShape (subtests: the count, the rule and the age render on the card in that order; the rule is the classification's own value; a run whose commit has moved is marked stale and keeps its figures; a run past the age bound wears the same marker; a run stopped by its bound, or never started, says so instead of a count; each of the card's lines fits the narrow tier without wrapping)"
        status: pass
      - kind: integration
        ref: "go test ./test/... -run TestReadOnly (subtest: configured command run — waits on 'build: 0 errors')"
        status: pass
    human_judgment: false
  - id: D3
    description: "Keyboard reach and the marker's column contract hold with cards in the block: every selectable row (phase rows, and run rows exactly while a result is held) enters the 45x24 frame during the cursor walk, and a selected run row keeps its figure in the cell column it had"
    requirement: "KPI-06"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapRootReachability (subtest: the cursor's whole walk keeps every selectable row in the frame)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapMarkerKeepsColumn"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapMeasuredPosition (subtest: the block's cursor path is the one held run row, on the card's figure line)"
        status: pass
    human_judgment: false
  - id: D4
    description: "Every frame fits at 80x24, 45x24 and 30x10 — exactly the pane's rows, no row over the pane's width — and the card grammar holds inside the body: every block row at most recapBodyWidth, every drawn rule exactly it, zero ESC bytes under the monochrome profile"
    requirement: "KPI-06"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#assertKPIFrameFits (driven from TestRecapMeasuredPosition's fits-every-pane subtest and TestGoldenRecapMeasuredBuild)"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapNoPan, #TestRecapWrapFollow, #TestRecapCursorFollow"
        status: pass
    human_judgment: false
  - id: D5
    description: "The frames this plan did not move are byte-identical: the four band-free recap goldens and the TestRecapKPIRules digest table, with the seven band-bearing goldens regenerated deliberately"
    requirement: "KPI-06"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapKPIRules (subtest: the frames this plan did not move are byte-identical)"
        status: pass
      - kind: other
        ref: "git diff f93f892..HEAD --stat -- internal/tui/testdata/ (seven band-bearing goldens; empty, phase, plan and kpi-phase-45x24 absent)"
        status: pass
    human_judgment: false

duration: 38min
completed: 2026-09-15
status: complete
---

# Phase 5 Plan 11: The Measured block as the recap's KPI surface Summary

**The recap root now opens with a bordered, emphasised Measured block — code, git and the per-command run figures drawn as cards that lead the report above Position — closing UAT gap G-05-1.**

## Performance

- **Duration:** 38 min
- **Started:** 2026-09-15T20:11:03Z
- **Completed:** 2026-09-15T20:49:34Z
- **Tasks:** 3
- **Files modified:** 12 (2 created, 10 modified)

## Accomplishments

- The block leads the root: `recapRootRows` appends the Measured heading and its cards before the Position heading, so the frame's first painted content after the title row is the KPI surface — the UAT's request, and the supersede of the pinned after-Attention decision.
- Each figure is a card: a printed border (light box runes, so the structure survives monochrome), the figure alone and emphasised on its own line, its qualifications — provenance mark, shortfall, age, failure clause — on the line beneath. Colour is a pure overlay: stripping SGR returns the monochrome bytes exactly, and monochrome frames carry zero ESC bytes.
- The run figures joined the same grammar: `build: 3 errors` on the figure line with the classification's rule and the age beneath, drawn by the block's one composer rather than a second card builder, with the figure-less arms staying plain indented rows.
- Keyboard reach and the marker contract hold with cards in the block: the selected row's marker replaces the card's rail rather than being prepended, so a selected run card keeps its figure in its column; the 45x24 walk still lands on every selectable row.
- Every gate the reshape falsified was rewritten to the property it was keeping rather than relaxed — the reachability walk, the clock-free clause lines, the measuredstate frame legs, the exact-line leg and the two stored-string reads — and the seven band-bearing goldens were regenerated while the four band-free ones and the digest table stayed byte-identical.

## Task Commits

Each task was committed atomically:

1. **Task 1: Lead the recap root with a bordered Measured block** — `1d8470c` (feat)
2. **Task 2: Draw the run figures as cards** — `bab4b12` (feat)
3. **Task 3: Hold the card grammar to the body's own width at every tier** — `064a4de` (test)

_Measured from the plan-head ledger, not narrated: `git rev-list --count f93f892..HEAD` = 3._

## Files Created/Modified

- `internal/render/box.go` — created: the block primitives beside `render.Style` — `Box` (border, pad, ANSI-aware word/character wrap with a count-gap break refusal), `BoxRail`/`BoxRailPrefix`, `BoxInset`, `boxMinWidth`, `BoxDrawn`; every line measures exactly the requested width.
- `internal/render/box_test.go` — created: width exactness at 30/45/80, the frame's rules, rail-prefix parity, wrap behaviour, colour-overlay strip parity, a styled span surviving a wrap, zero ESC when disabled, degenerate widths, and the `BoxDrawn` predicate against the bytes Box actually drew.
- `internal/tui/recap.go` — the block moved to the head of the root; `measuredFigureRows` (one composer, reporting the figure's row), `recapCardWidth`, `measuredMarkerText` (rail-aware marker), `measuredLocRow`/`measuredGitRow`/`measuredRunRow` composing figure + qualifications, and `measuredRunLine` returning the card's rows with the identity on the figure's.
- `internal/tui/recap_test.go` — the re-anchored gates: `TestRecapMeasuredPosition` (order inverted, matcher by containment, selectability both ways), `TestGoldenRecapMeasured`'s structural pins, `TestRecapRootReachability`'s walk, `TestRecapRenderIsClockFree`'s clause lines, `TestProvenanceMarkers`'s clause-line anchors, `TestMeasuredLineShape` rewritten to the card bytes, `TestRecapMarkerKeepsColumn`, and `assertKPIFrameFits` extended to the body width.
- `internal/tui/measuredstate_test.go` — `measuredRowMatching` reads a card whole (figure line plus the clauses beneath it); the epoch-guard and loc-dispatch frame legs assert figures on the figure line and ages, markers and failure statements on the clause line, with the figure-less failure rows still plain.
- `internal/tui/testdata/*.golden` — seven band-bearing frames regenerated (measured 80x24 and 45x24, measured-build 80x24, root 80x24, stale 80x24, updating 80x24, kpi-clear 80x24); the four band-free frames untouched.
- `internal/render/text.go` — listed in the plan, unchanged: the SGR vocabulary it was read for already held every constant the cards spend (the accent, the dim chrome, the error register).
- `test/readonly_test.go` — listed in the plan, unchanged: the integration waits were verified compatible rather than edited (see Deviations).

## Decisions Made

- **The UAT supersedes the pinned context decision.** G-05-1 asked for the KPI surface to lead; 05-CONTEXT.md had pinned the band after Attention. The UAT report is the authority, so the band moved and the layout assertion was inverted (the Measured heading at-or-above Position, strictly above the parse-problems line) in the one form that holds on this plan's single-column frames and on 05-12's joined frame.
- **The runs keep their marker-less provenance.** UAT test 7 accepted the divergence as a recorded decision; the card reshape neither added nor dropped a marker. The run cards' clause line is `generic · 2 minutes ago`, no `counted`.
- **The non-zero count keeps its error register.** `measuredRunCount` still paints a non-zero count `SGRBoldRed`, and the card's accent is wrapped around the composed figure line, so the register is intact. A qualifier that follows the count renders after the count's own reset and so loses the accent — the same construction the git card already ships, where the coloured conflicts clause ends the figure line. Recorded rather than "fixed", because re-opening the accent at a second site would fork the register.
- **A card's figure line is unindented.** The rail is the gutter; an indent on top of it would set the run's figure two columns right of the code and git figures. The figure-less arms keep the plain row's indent because they are not cards.
- **The identity sits on the figure's line, by the composer's own answer.** `measuredFigureRows` returns the figure's row index (asked of `render.BoxDrawn`, not counted), and that is where `measuredRunLine` puts the identity — the first implementation put it on the top rule, which the marker column gate caught.
- **Only one golden was regenerated in Task 2.** `golden-recap-measured-build-80x24` is the only frozen frame holding a run row; the plan's conditional regeneration of stale/updating/kpi-clear did not fire because their fixtures hold no run card, and their bytes are the ones Task 1 wrote.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Exported `render.BoxDrawn` and made `measuredFigureRows` report the figure's row**
- **Found during:** Task 2 (the run figures join the card grammar)
- **Issue:** A selectable run card's identity has to sit on the line the figure is read on, but nothing could say where a drawn card's content begins: the first implementation put the identity on the returned rows' first row, which is the top rule — the cursor's marker then replaced two border cells, and the column gate (`TestRecapMarkerKeepsColumn`) failed on the marked frame.
- **Fix:** `render.BoxDrawn(width)` was exported as the predicate `Box` itself branches on (the branch now calls it, so the predicate and the drawing cannot disagree, asserted against Box's own bytes in `box_test.go`), the card width moved into `recapCardWidth` so the drawing and the question are asked at one width, and `measuredFigureRows` now returns the figure's row index alongside its rows.
- **Files modified:** `internal/render/box.go`, `internal/render/box_test.go`, `internal/tui/recap.go`
- **Verification:** `go test ./internal/render/ ./internal/tui/ -count=1` green; `TestRecapMarkerKeepsColumn` passes with the figure at the rail's two cells under both the unselected and selected frames.
- **Committed in:** `bab4b12` (Task 2 commit)

**Planned rewrites, not deviations** (all listed in the plan's deliberate-rewrite inventory and executed as such): `TestRecapRootReachability`'s walk, `TestRecapRenderIsClockFree`'s clause lines, `TestMeasuredLineShape`'s exact bytes, `TestGoldenRecapMeasured`'s structural pins, `TestRecapMeasuredPosition`'s order tail and card grammar, the measuredstate frame legs, and `TestRunResultStaleOnHeadChange`'s stored-string read.

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** The export is additive and one branch of `Box` now calls the predicate it already computed; the block composer's extra return value is what makes the identity placement single-sourced instead of re-derived. No scope creep.

## Issues Encountered

- **The integration token contract needed no edit.** The plan allowed editing `test/readonly_test.go:265-310` where a wait literal stopped appearing contiguously. Neither did: `counted` still leads each measured card's clause line, and `build: 0 errors` is now the run card's figure line, whole (`│ build: 0 errors …`). The integration package was run before the decision was recorded: `go test ./test/... -count=1 -timeout 600s` green, both rounds.
- **The 45x24 frame is no longer the level's top after a walk.** The reachability walk at 45x24 was re-expressed shape-independently (every selectable row enters the frame during the walk) rather than by asserting a particular opening frame, because the block now leads and the git figure — the old precondition — is in the opening frame. The plan anticipated exactly this inversion.
- **Tier-fragile assertions were replaced rather than patched.** Two assertions written in Task 1 assumed a card is always four lines (`len(rows) == 9`) and that every stored line appears whole in a frame (it wraps at 45 cells). Both were replaced by structure that holds at every tier: heading position and card order for the count, and wrap-normalized content reads (a card's interior lines joined) for the content.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- 05-12 (the two-column top band) can build directly on the block: `recapCardWidth`/`recapBodyWidth` is the single width the cards, the soft wrap and the height table agree on, and the layout assertion already takes the at-or-above form the joined frame needs.
- The KPI surface is now the root's first content; a reader opening the recap meets the figures before any prose, which is the UAT's request (G-05-1) and the shape 05-UAT's re-test should read.
- No blockers. `go test ./... -count=1`, `go test ./test/... -count=1 -timeout 600s` and `go vet ./...` are all green on the committed tree.

---
*Phase: 05-measured-kpis-hardening*
*Completed: 2026-09-15*

## Self-Check: PASSED

- All 12 changed files exist on disk (2 created, 10 modified), and this SUMMARY exists.
- All 3 task commits exist: `1d8470c`, `bab4b12`, `064a4de` (3 commits measured from the plan-head ledger `f93f892`).
- Test runs on the committed tree: `go test ./... -count=1` green, `go test ./test/... -count=1 -timeout 600s` green, `go vet ./...` clean.
