---
phase: quick-260916-rxc
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/tui/recap_layout.go
  - internal/tui/recap_test.go
  - internal/tui/testdata/golden-recap-plan-112x18.golden
autonomous: true
requirements: [RECAP-02]
estimate:
  tokens: 40000
  raw_tokens: 40000
  tasks: 2
  confidence: low
must_haves:
  truths:
    - "A plan page in a pane 18 rows tall draws the whole page: the Execution box (3/4) beside the Status box (1/4) on the first band, the Must haves box beside the Summary box (1/2 each) on the second — no single-block collapse, at 112 cells and every wider pane."
    - "The page degrades to single-block mode only when the bands' minimums genuinely cannot fit together: when the sum of every band's minimum (each band's block count times recapBlockMinRows) exceeds the leftover rows, the focused block alone fills the band; when the sum is at or under it, every band is seated at or above its own minimum and the weight split only decides the surplus."
    - "The weight split stays byte-identical at every size that already met every band's minimum: the root, phase, waves, KPI and build-output pages (one band, so the arithmetic cannot differ) and the plan page at 80x24, 45x24, 30x10 and 112x19 render exactly the frames they render today — pinned by the three digest tables rather than re-recorded."
    - "The regression is pinned at the size that failed: a frozen frame at 112x18 draws all four plan-page blocks, and the trade the fix makes is stated where it is read — 112x16 seats both bands at their minimum while 112x15 still degrades to the focused block alone."
    - "The cause is closed at its own layer and the ladder says so: the minimums are seated before the weight split, so a band's weight share is a preference and its minimum a requirement; recapAllocate and recapPlacePage state the rule they now run."
    - "Read-only and dependency-free stay true: the change is arithmetic and comments inside internal/tui, `internal/render`'s bytes and the text mode are untouched, and no `go.mod` line moves."
  artifacts:
    - "internal/tui/recap_layout.go — the band allocation that seats each band's minimum before the weight split, the page gate that degrades only when the minimums cannot fit, and the doc comments that state the rule"
    - "internal/tui/recap_test.go — the short-pane legs (all four blocks placed at 112x18, the exact-fit 112x16 / degrade 112x15 boundary pair, the 112x19 unchanged pin, the allocation table) and the digest entry for the new golden"
    - "internal/tui/testdata/golden-recap-plan-112x18.golden — the frozen whole-page frame at the size that collapsed"
  key_links:
    - "recapPlanPage's bands (recap.go:1723-1726) -> each band's minimum (len(layout.specs) * recapBlockMinRows) -> the allocation: the minimum is derived from the specs the band actually holds, so the degrade gate and the allocation cannot disagree about what a band needs"
    - "pl.bands -> recapBlockBand (recap_layout.go:834): the composer draws each band at exactly the rows the allocation gave it, so the seated minimums reach the frame with no second arithmetic between them"
    - "recapAllocateMin's repair -> recapAllocate's existing repair: one rule, one implementation — the column level keeps its recapBlockMinRows floor by construction, so its bytes cannot drift while the band level gains its own"
    - "golden-recap-plan-112x18.golden <- TestJoinedFrameIntegrity's frozen table (recap_test.go:1656): the digest is recorded at the bytes the fix leaves, beside the reason it exists, so a later regeneration cannot pass off a moved frame as this one's"
    - "the pre-existing digest tables (recap_test.go:1656, :1785, :3283) <- the fix: they are the proof that no frame which renders today moved, and a moved canary is a leak to find rather than a value to re-record"
---

<objective>
Fix the regression quick 260916-oil introduced: the plan page collapses to single-block mode in short panes. Reproduced byte-identically at pane 112x18 against HEAD ff36ee9 through the pty probe: opening any plan page draws ONLY the focused block (Execution) at full width over the whole leftover — a near-empty box — while Status, Must haves and Summary are hidden and Tab cycles them one at a time. At 112x19 the whole two-band page renders. Before 260916-oil the same 18-row pane rendered the whole page.

**Root cause.** `recapPlacePage` (recap_layout.go:547) divides the leftover rows between the page's bands by weight through `recapAllocate` (recap_layout.go:490) BEFORE checking any per-band minimum, then degrades the whole page when a band came out short (recap_layout.go:591-614). The plan page's bands are `{weight 2, ratio 3/4}` and `{weight 3, ratio 1/2}` (recap.go:1723-1726) and band 0 holds two blocks. At pane height 18: `paneRows(18)` = 17, `recapBodyRows` = 16, the head is 2 rows, so the leftover is 14; the weight split gives band 0 `max(3, floor(14*2/5)) = 5` against its minimum of `len(specs)*recapBlockMinRows = 2*3 = 6`, one row short — and the gate degrades the ENTIRE page even though everything fits (6 + 6 = 12 <= 14). The pre-oil gate was page-level (all blocks: 3*3 = 9), which is why 18-row panes used to render.

**Fix direction.** Seat each band's minimum before the weight split: raise any band below its minimum by taking rows from the currently largest band that can spare them (the mirror of `recapAllocate`'s existing block-level repair pass), and degrade to single-block mode only when the minimums genuinely cannot fit (the sum of the minimums exceeds the leftover). Where every band already met its minimum the allocation is byte-identical, so no frame that renders today moves — which is the property the three digest tables enforce.

Purpose: the plan page is the recap's reading surface for a plan's status, dependencies, must-haves and summary; a pane six rows shorter than the 24-row tier the frames are frozen at must not trade four blocks for one. The product exists for narrow panes.
Output: the minimum-seating allocation and its stated ladder in `internal/tui/recap_layout.go`; the short-pane legs and the allocation table in `internal/tui/recap_test.go`; the new frozen frame `golden-recap-plan-112x18.golden` with its digest recorded; `go test ./... -count=1` green.

Deliberately NOT in scope (do not "fix" while here): the band minimum stays `len(specs)*recapBlockMinRows` — the same quantity the shipped gate tests, so the fix moves WHERE the minimum is applied (before the split, not after) and WHEN the page degrades (only when the minimums cannot fit at all), never the threshold itself. A band whose blocks sit in two columns technically needs only one column's worth of rows, so `len(specs)*min` is conservative there; that refinement is a separate decision with its own frames and is refused here. Also out of scope: the recap root's 3/5 budget and its pinned digests, `internal/render`'s builders, the text mode, and WINDOWS.md (this regression was introduced and fixed by the same day's quicks, so there is no register entry to close).
</objective>

<execution_context>
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/workflows/execute-plan.md
@/Users/lmarques/Dev/efx-next/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@.claude/CLAUDE.md
@internal/tui/recap_layout.go
@internal/tui/recap.go
@internal/tui/recap_test.go

Read these regions rather than whole files; the anchors below were measured against the live tree at HEAD e7f8a3c.

**The allocation and the ladder (task 1):**
- `internal/tui/recap_layout.go:89-114` — the layout's constants: `recapBlockMinRows = 3` at :94 with the sentence that a band which cannot hold every block at that height degrades to single-block mode; `recapFactGap` at :113 (do not touch it).
- `:229-238` — `recapBandSpec{weight, num, den}` (one row of a page's block band); `:285-293` — `recapPage{head, cards, blocks, bands}` (nil bands = ONE band at the default `{weight: 1, num: 3, den: 5}`, :570-573).
- `:482-531` — `recapAllocate(weights []int, band int) []int`: the doc comment (:482-489, "every block's share floored at the minimum, the last block taking what the others left, and a repair pass that raises any block still under the minimum by moving a row at a time off the currently largest"), the `total <= 0` branch at :500-503, the floored shares at :504, the last-block-takes-the-remainder at :506-510, the repair pass at :512-529 (donor = the largest `out[j] > recapBlockMinRows`, `break` when no donor can spare).
- `:533-633` — `recapPlacePage`: the layout ladder doc comment at :540-546; the head wrap :552-559; the card band :560-563; `leftover := height - len(pl.head) - len(pl.cards)` at :565; the default bands at :570-573; `recapBandLayouts` at :574; `pl.order`/`pl.focus` at :575-583; the band weights and `pl.bands = recapAllocate(weights, leftover)` at :585-589; **the per-band gate and single-block mode at :591-614**; the placing loop at :616-631 (each column's `recapAllocate(weights, pl.bands[i])` at :623).
- `:834-860` — `recapBlockBand`: the composer takes `pl.bands` as given and draws each band at exactly those rows — it derives no height, so the placement's heights are the frame's.
- `:490`'s one caller for the band level is :589; the column level's is :623. `recapPlacePage`'s only production caller is `internal/tui/recap.go:784` (`recapPublish`).

**The plan page and the pane arithmetic (all tasks):**
- `internal/tui/recap.go:1720-1774` — `recapPlanPage`: `bands: []recapBandSpec{{weight: 2, num: 3, den: 4}, {weight: 3, num: 1, den: 2}}` at :1723-1726; the four blocks — Execution (`band: 0, column: 0, primary, pair`), Status (`band: 0, column: 1`), Must haves (`band: 1, column: 0`), Summary (`band: 1, column: 1`).
- `internal/tui/recap.go:944` — `recapBodyRows() = max(1, paneBodyRows()-1)` (the -1 is the breadcrumb band); `internal/tui/model.go:1273` — `paneBodyRows() = paneRows(m.height, m.bannerVisible())`; `internal/tui/layout.go:32-41` — `paneRows(height, banner) = height - 1 [- 1 when the banner is visible]`.
- The plan page is the ONLY page that declares bands: `grep -n 'bands:' internal/tui/recap.go` returns :1723 alone. The root, phase, waves, KPI, build-output and empty pages declare none, which is what makes them single-band and the fix's arithmetic identical for them.

**The measured arithmetic (the numbers the legs assert):** the fixture plan is `02-01` (its `file:` line makes the head 2 rows at every width), and `recapFixtureModel`'s model carries no banner (the walk at :6974 pins `placement.height == 8` for `paneRows(10) = 9`).
- 112x18: body 16, leftover 14. Today `recapAllocate([2,3], 14) = [5, 9]` and 5 < 6 → collapse. After the fix: `[6, 8]` and the whole page draws.
- 112x19: body 17, leftover 15 → `[6, 9]` both before and after (6 is the weight's share AND the minimum, so nothing is repaired) — the size the acceptance says must not move.
- 112x16: body 14, leftover 12 → today `[4, 8]` (collapse); after the fix `[6, 6]` — exactly the minimums, so the whole page still draws.
- 112x15: body 13, leftover 11 → `sum(mins) = 12 > 11` → single-block mode, before and after. This pair is the boundary the degrade law is pinned at.
- The same page at 80x24: body 22, leftover 20 → `[8, 12]`, every band above its minimum, so `golden-recap-plan-80x24.golden`'s bytes cannot move.

**The tests, the tables and the golden writers (both tasks):**
- `internal/tui/recap_test.go:5712` — `TestRecapPlanPage`: "every block of the fixture plan is on the page" (:5713-5767), "the whole page is reachable in the pane" (:5769-5815), "the plan frame is frozen at 80x24" (:5815-5849, its `goldenBytes(t, "golden-recap-plan-80x24", got, render.Profile{})` at :5817 and its `placedColumnCount == 3` pin at :5843-5848), then the pair/degrade/summary/absent/hostile legs. The new legs are new subtests after the frozen one.
- `:5068` — `TestRecapBandLayoutsClamp`, the table style and the place for the allocation table beside it.
- The three digest tables (there is no fourth): `:1656` (`TestJoinedFrameIntegrity`, carrying `golden-recap-plan-80x24.golden` at :1675), `:1785` (`TestRecapFoldBoundary`), `:3283` (`TestRecapKPIRules`). The new golden's entry goes in the FIRST only, per the acceptance; the other two keep proving that nothing moved.
- `internal/tui/golden_test.go:143-172` — `goldenBytes`: writes `got + "\n"` under `-update` (the flag is at :26) and otherwise compares byte-for-byte and refuses an ESC byte in a monochrome fixture. `golden_test.go:388` — `assertFrameFits`; `recap_test.go:600` — `renderRecapFrame` (resizes, renders one frame, asserts it fits the pane exactly).
- Helpers the legs read: `placedIDs` (:1173), `placedColumnCount` (:1184), `placedBlock`/`placedBlockOf` (:1148/:1156), `enterFixturePlan` (:5557), `recapFixtureModel` (:498), `assertRecapFits`.
- `-update`'s scope is the tests it selects, so each regeneration selects exactly the test that writes the frame and then audits `git status --porcelain -- internal/tui/testdata/`.

**The verification tooling (task 2's live check):** the frame is reproducible headlessly — `/tmp/ptyenv/bin/python3 /tmp/efx_probe.py <cols> <rows> "<key steps>"` drives the real binary in a pty under pyte and prints the screen (`NN|line`). Keys: Tab enters the recap from the log view, j/k move, Enter descends, tab cycles blocks, Esc up. Plan 04-01 in this repository's live tree is reached with `\t:2.5;j:0.4;j:0.4;j:0.4;\r:2.5;j:0.4;\r:2.5`. Rebuild first: `go build -o /tmp/efx-next-bin ./cmd/efx-next`.
</context>

<tasks>

<task type="tracer">
  <name>Task 1: Seat each band's minimum before the weight split — the plan page draws whole at 112x18</name>
  <files>internal/tui/recap_layout.go, internal/tui/recap_test.go</files>
  <action>
Wire the one path end to end — the plan page's bands through the allocation to the composed frame — and prove it at the pane size that collapsed. One rule, one implementation: the allocator's floor becomes a parameter so the band level can seat its own minimums while the column level keeps the constant it has today.

(1) `internal/tui/recap_layout.go` — the allocator's floor becomes a parameter:
   - Add `recapAllocateMin(weights, mins []int, band int) []int` directly beside `recapAllocate` (:490): the same body with `recapBlockMinRows` replaced by `mins[i]` at all three places it appears — the `total <= 0` branch (`out[i] = max(mins[i], band/len(weights))`), the floored shares (`out[i] = max(mins[i], band*max(0, weights[i])/total)`), and the repair pass's donor test (`out[j] <= mins[j]` is skipped, so a donor is only ever a band that is above its OWN minimum). The last-block-takes-the-remainder rule (:506-510) and the repair loop's shape (:512-529) are unchanged.
   - `recapAllocate(weights, band)` becomes a thin wrapper: build a `mins` slice of `recapBlockMinRows` (one per weight) and return `recapAllocateMin(weights, mins, band)`. Do it this way deliberately and say so in the comment: the column level's floor is the same constant at every element, so its output is byte-identical by construction and the two call sites (:623) cannot drift from the rule.
   - Guard shape, stated in the core's doc comment rather than invented in code: `mins` must fit within `band` (their sum must not exceed it) — a caller that violates it gets a short or negative last element, which is exactly the contract the shipped `recapAllocate` already carries and exactly what `recapPlacePage`'s gate exists to guarantee. Do NOT add a second clamp for it; the gate is the one guard.
   - Doc comments: `recapAllocateMin`'s states the rule — each element's floor is its own minimum, a minimum is a requirement while a weight is a preference, so the minimums are seated before the shares are split and the repair pass only ever moves rows off an element that is above its own floor. `recapAllocate`'s says it is the column level's entry (every block's floor is `recapBlockMinRows`) and points at the general rule. This is the acceptance's "state the minimums-before-weights rule" on the allocator half.

(2) `internal/tui/recap_layout.go` — `recapPlacePage` seats the minimums before the split and degrades only when they cannot fit:
   - After `layouts := recapBandLayouts(specs, width, bands)` (:574) and before the weights are computed, build the bands' minimums from the layout the band actually holds: `mins[i] = len(layouts[i].specs) * recapBlockMinRows`. Deriving them from `layouts` rather than from `page.blocks` is the point — the gate and the allocation must not be able to disagree about what a band needs.
   - Replace the post-hoc per-band gate at :591-614 with ONE upfront test on the sum: when `sum(mins) > leftover` the page degrades (the existing single-block branch, kept verbatim in behaviour — the focused block's spec copied with `band: 0`, `pl.bands = []int{leftover}`, `recapPlaceBlock(spec, 0, 0, width, leftover)`, `pl.order` and `pl.focus` already resolved above so the Tab cycle still walks the page); otherwise `pl.bands = recapAllocateMin(weights, mins, leftover)` and the placing loop (:616-631) runs unchanged. Note in the comment WHY the gate is the sum and not a per-band check: the repair seats every band whenever the minimums fit, so a band left under its minimum after the allocation is impossible unless the minimums did not fit — the two conditions are one.
   - `recapPlacePage`'s layout-ladder doc comment (:540-546) is rewritten to the rule it now runs, in the ladder's own order: the head and the card band are spent first; each band's minimum is its block count times `recapBlockMinRows` and those minimums are seated BEFORE the weight split — a band short of its minimum is raised a row at a time off the largest band that can spare one (ties to the earliest, the same repair the allocator runs per column); the page degrades to single-block mode only when the minimums cannot fit together at all (their sum exceeds the leftover), where only the focused block is drawn at the pane's full width over the whole leftover; otherwise the weight split decides the surplus and each band's blocks take their column's rows by weight, band after band, top to bottom. This is the acceptance's second doc half.
   - Re-aim the `recapBlockMinRows` sentence in the constants block (:89-92) if it now reads as a single band's law: the degrade happens when the page's bands cannot hold their blocks at that height — the minimums' sum is the test.

(3) `internal/tui/recap_test.go` — the end-to-end proof and the unit table:
   - New subtest in `TestRecapPlanPage`, after "the plan frame is frozen at 80x24" ends (:5849): "a short pane draws the whole plan page". Build the fixture (`m, _ := recapFixtureModel(t)`), `enterFixturePlan(t, m, "2", "02-01")`, then hold the frame: `got := renderRecapFrame(t, m, 112, 18)` (that helper asserts the frame measures exactly 112x18, so the fit is checked here too). Assert, off the placement rather than off a wish:
     - `placedIDs(m.recap.placement)` is the page's four blocks in reading order — `execution`, `status`, `must-haves`, `summary` — and `len(m.recap.placement.blocks) == 4`. The count is the regression's own statement: the pre-fix allocation drew the focused block alone.
     - `len(m.recap.placement.bands) == 2` and each band is at or above its own minimum (`>= 2*recapBlockMinRows`), with the arithmetic in the comment: leftover 14, the weight split alone gives 5 and 9, and band 0's minimum of 6 pulls a row off band 1 → 6 and 8. `placedColumnCount` is 3 (distinct cell origins 0, 57 and 84 — the two bands split at different ratios), the same shape the 80-cell leg pins.
     - The frame carries the four block titles (`Execution`, `Status`, `Must haves`, `Summary`) — read with `strings.Contains` on the monochrome frame, the way the frozen leg reads its wants.
   - The boundary pair, in the same subtest or a sibling one — it is the degrade law's proof, so it must be present: render the same page at 112x16 and assert all four blocks are still placed with bands `[6, 6]` (leftover 12 is exactly the minimums' sum: the page draws, and this is a size the pre-fix code collapsed at), then at 112x15 and assert the page degrades — `len(m.recap.placement.blocks) == 1` and the drawn block is `m.recap.placement.focus` — because leftover 11 is one row short of the minimums. The comment says which side of the line each size is and why 15 is the law's own case rather than a leftover of the fix.
   - The 112x19 pin in the same leg: the same page at 112x19 places the four blocks with bands `[6, 9]` — the weight split's own output, untouched by the repair — the size the acceptance names as unchanged. Assert the bands and note that the digest tables carry the byte-level half of that claim for the frozen tiers.
   - New table test beside `TestRecapBandLayoutsClamp` (:5068), named for the rule: it pins `recapAllocateMin`'s contract directly, at the cases the page cannot reach but the rule owns — (a) every element above its minimum → the table is the weight split's own output (e.g. weights `[2,3]`, mins `[3,3]`, band 20 → `[8,12]`); (b) a band below its minimum is raised off the largest band that can spare (weights `[2,3]`, mins `[6,6]`, band 14 → `[6,8]` — the plan page's own case); (c) the last element's remainder below its OWN minimum is repaired (weights `[5,1]`, mins `[3,9]`, band 14 → `[5,9]`); (d) the floor-first rule at the zero-weights branch (weights `[0,0]`, mins `[3,3]`, band 20 → `[3,17]`, the last taking the remainder). Each case asserts the sum equals `band`, because a repaired allocation that stopped summing to the band would draw a page one row short.
   </action>
  <verify>
    <automated>go build ./...</automated>
    <automated>go test ./internal/tui/ -run TestRecapPlanPage -count=1</automated>
    <automated>go test ./internal/tui/ -count=1</automated>
    <automated>go test ./test/ -count=1</automated>
    <automated>test -z "$(git diff --name-only -- internal/tui/testdata/)"</automated>
    <automated>test -z "$(git diff --name-only -- internal/render/)"</automated>
    <automated>grep -q 'recapAllocateMin' internal/tui/recap_layout.go && grep -q 'recapAllocateMin' internal/tui/recap_test.go</automated>
    <automated>test -z "$(gofmt -l internal/tui/recap_layout.go internal/tui/recap_test.go)"</automated>
  </verify>
  <done>At 112x18 the fixture plan page places all four blocks — Execution beside Status, Must haves beside Summary — with bands 6 and 8: each band at or above its own minimum, the row the weight split would have withheld taken off the band that could spare it. 112x16 (exactly the minimums) draws the whole page and 112x15 still degrades to the focused block alone, so the single-block law survives at the size it is genuinely needed. 112x19 and every frame that renders today is byte-identical: no golden moved and `internal/render` is untouched. The allocator's floor is one parameterized rule shared by both levels, the ladder's doc comments state the minimums-before-weights ordering, and the package, the tree tests, build and gofmt are green.</done>
</task>

<task type="auto" tdd="false">
  <name>Task 2: Freeze the short-pane frame — golden-recap-plan-112x18.golden, its digest, and the live pane</name>
  <files>internal/tui/recap_test.go, internal/tui/testdata/golden-recap-plan-112x18.golden</files>
  <action>
(1) `internal/tui/recap_test.go` — pin the bytes the fix leaves. In the short-pane leg task 1 added, put the frame it already holds through the package's golden writer: `goldenBytes(t, "golden-recap-plan-112x18", got, render.Profile{})` right after the frame is rendered, so the leg asserts the placement AND freezes the composed rows at once. Colour is not part of the fixture — every model here is built with `render.Profile{}` and `goldenBytes` refuses an ESC byte in a monochrome fixture.

(2) Generate the fixture with the writer's own switch: `go test ./internal/tui/ -run 'TestRecapPlanPage' -update`. Audit the run before going on: `git status --porcelain -- internal/tui/testdata/` must show exactly one entry, `?? internal/tui/testdata/golden-recap-plan-112x18.golden`. That same run rewrites `golden-recap-plan-80x24.golden` (the test's other writer, :5817); if that file shows as modified, task 1's promise is broken — the fix moved a frame that renders today — and the answer is to find the arithmetic that moved it, never to accept the new bytes. The digest tables are the second net: `TestJoinedFrameIntegrity` holds `golden-recap-plan-80x24.golden` at its recorded `9f3dda28...` (:1675), so a re-frozen frame fails the suite regardless of what is committed.

(3) Record the new frame's digest in `TestJoinedFrameIntegrity`'s `frozen` table (`recap_test.go:1656`) in the house style — the new key `"golden-recap-plan-112x18.golden"` with `shasum -a 256`'s value and a one-line reason above it, saying what the frame is: the plan page's short-pane frame at the size the pre-oil allocation collapsed to a single block, frozen at the whole page the minimum-seating repair draws. It goes in THAT table only: `TestRecapFoldBoundary` (:1785) and `TestRecapKPIRules` (:3283) carry the frames their own tests assert, and their entries must not move — a moved canary there is a leak to find, not a value to re-record.

(4) The live confirmation, against the real binary rather than the fixture: `go build -o /tmp/efx-next-bin ./cmd/efx-next`, then drive the pty probe at the failing size and read the screen it prints —
`/tmp/ptyenv/bin/python3 /tmp/efx_probe.py 112 18 "\t:2.5;j:0.4;j:0.4;j:0.4;\r:2.5;j:0.4;\r:2.5"` — and confirm the frame carries all four block titles (`Execution`, `Status`, `Must haves`, `Summary`) in one screen. That is the acceptance's own repro, run against the fixed binary; before this plan the same command showed the Execution block alone. If the tooling is absent the check is skipped, but its result is worth having in the SUMMARY either way: it is the one reading that comes from the real pane rather than from a test seam.
  </action>
  <verify>
    <automated>go test ./internal/tui/ -count=1</automated>
    <automated>go test ./... -count=1</automated>
    <automated>test -s internal/tui/testdata/golden-recap-plan-112x18.golden && grep -q 'golden-recap-plan-112x18.golden' internal/tui/recap_test.go</automated>
    <automated>test -z "$(git diff --name-only -- internal/tui/testdata/golden-recap-plan-80x24.golden internal/tui/testdata/golden-recap-phase-80x24.golden internal/tui/testdata/golden-recap-kpi-phase-45x24.golden internal/tui/testdata/golden-recap-measured-45x24.golden internal/tui/testdata/live-log-80x24.golden)"</automated>
    <automated>test -z "$(git diff --name-only -- internal/render/)"</automated>
    <automated>test -z "$(gofmt -l internal/tui/recap_test.go)"</automated>
    <automated>_p=/tmp/efx_probe.py; if [ -x /tmp/ptyenv/bin/python3 ] && [ -f "$_p" ]; then go build -o /tmp/efx-next-bin ./cmd/efx-next && _f=$(/tmp/ptyenv/bin/python3 "$_p" 112 18 "\t:2.5;j:0.4;j:0.4;j:0.4;\r:2.5;j:0.4;\r:2.5" 2>/dev/null) && for _t in Execution Status "Must haves" Summary; do printf '%s' "$_f" | grep -q "$_t" || { echo "the 112x18 live frame lacks $_t"; exit 1; }; done; fi</automated>
  </verify>
  <done>The plan page's short-pane frame is frozen at 112x18 as `golden-recap-plan-112x18.golden`, generated by the package's own `-update` and audited to be the only file the run added — the 80x24 plan frame came out byte-identical, which the three digest tables also assert. Its digest is recorded in `TestJoinedFrameIntegrity` beside the reason the frame exists, and no other table's entry moved. The rebuilt binary renders the whole plan page in a real 112x18 pty, with all four block titles on one screen. `go test ./... -count=1` is green and `internal/render` is untouched.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| pane geometry -> layout arithmetic | The pane's width and height are the only outside input this quick reads: the band minimums, the weight split and the repair are arithmetic over them and must never yield a negative, zero or over-tall band. |
| layout arithmetic -> the composed frame | `pl.bands` is what the composer draws with, so an allocation that stopped summing to the leftover would draw a band at the wrong height or leave the page one row short. |
| golden fixtures <-> digest tables | A regeneration that re-freezes a frame it did not mean to move erases the pin; the three tables are the record, and the new frame joins them rather than replacing anything. |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|-----------|-----------|----------|-------------|-----------------|
| T-260916rxc-01 | Tampering | `recapAllocateMin` and `recapPlacePage`'s band gate (a repair that starves a band that cannot spare a row, a minimum that cannot fit, a leftover smaller than the minimums) | low | mitigate | The donor test skips every element at or below its own minimum, so a band is only ever raised off one that is above its floor; the page gate runs the minimums' sum test BEFORE the allocation, so the core's "the minimums fit" precondition is guaranteed by its caller; the case where they cannot fit is not an arithmetic answer at all — the page degrades to the shipped single-block path, which is asserted at 112x15 beside the exact-fit 112x16. |
| T-260916rxc-02 | Tampering | golden fixtures and the three digest tables (a scoped `-update` re-freezing a frame outside this fix's intent) | medium | mitigate | The regeneration selects exactly the one test that writes both plan-page frames, the new golden is asserted to be the sole file the run added, the 80x24 frame coming out byte-identical is checked in the same audit, and its recorded digest (`9f3dda28...`) fails the suite if it moved — a moved canary is a leak to find, never a value to re-record. |
| T-260916rxc-03 | Tampering | comment prose that still promises the old ladder (the minimum applied after the split, the die-cast per-band gate) | low | mitigate | Both doc halves the acceptance names are rewritten in the task that changes the behaviour (`recapAllocateMin`/`recapAllocate`'s rule, `recapPlacePage`'s ladder), and the `recapBlockMinRows` sentence in the constants block is re-aimed to the page-level test; the SUMMARY records which comments were re-aimed. |
| T-260916rxc-04 | Denial of service | the pty confirmation (a probe sequence that no longer lands on the plan page in a changed live tree) | low | accept | The probe is a supplementary reading, guarded on its tooling's presence, and its failure names a navigation drift rather than a layout defect — the Go legs at 112x18/16/15 are the durable proof. |
| T-260916rxc-SC | Tampering | package installs | low | accept | No package-manager install in this quick: the work is integer arithmetic and comment prose inside `internal/tui`, and no dependency or `go.mod` line changes. |

No threat in this plan reaches the configured blocking threshold (`security_block_on=high`); none is rated high.
</threat_model>

<verification>
- `go build ./...` and `go test ./internal/tui/ -count=1` pass after every task; `go test ./... -count=1` is the plan's final gate (task 2's).
- `git diff --name-only -- internal/tui/testdata/` is EMPTY after task 1 — no frame that renders today moved — and after task 2 it names no tracked file at all (the only new path is the untracked new golden until it is committed).
- The three digest tables (`recap_test.go:1656`, `:1785`, `:3283`) carry exactly one change between them: the new entry in the first. `golden-recap-plan-80x24.golden`'s recorded `9f3dda28...` stands, as does every log-side digest.
- The sizes behave as the acceptance states: 112x18 draws the whole page (bands 6/8, four blocks), 112x16 is the exact-fit boundary that draws, 112x15 is the size that still degrades to the focused block, and 112x19 is the unchanged case the weight split already solved.
- Other pages are untouched by construction: the plan page is the only page declaring bands (`grep -n 'bands:' internal/tui/recap.go` returns :1723 alone), so a single-band page's allocation and gate are the same arithmetic they are today — asserted by the frozen frames and the three tables rather than by re-recording them.
- `internal/render`'s bytes are not this quick's to move, and the text mode is therefore untouched.
- The live reading: the pty probe at 112x18 against the rebuilt binary shows the four block titles in one frame (skipped only when `/tmp/ptyenv/bin/python3` or `/tmp/efx_probe.py` is absent).
</verification>

<success_criteria>
- The plan page draws whole at 112x18: Execution (3/4) beside Status (1/4), then Must haves | Summary (1/2 each), with each band seated at or above its own minimum.
- The page still degrades to single-block mode exactly when the minimums cannot fit — 112x16 draws, 112x15 degrades — so the law keeps its purpose rather than being weakened to reach the size.
- Every frame that renders today is byte-identical, proven by the three digest tables and the 80x24 plan golden's unchanged bytes, not by a claim.
- The regression is pinned: `golden-recap-plan-112x18.golden` freezes the fixed frame, its sha256 is recorded in `TestJoinedFrameIntegrity` with its reason, and the legs assert the four blocks, the bands and the boundary pair off the placement.
- The doc comments for `recapAllocate` and `recapPlacePage` state the minimums-before-weights rule and the sum-based degrade condition.
- `go test ./... -count=1` is green, `internal/render` is untouched, and no dependency changed.
</success_criteria>

<output>
Create `.planning/quick/260916-rxc-fix-the-plan-page-collapses-to-single-bl/260916-rxc-SUMMARY.md` when done.
</output>
