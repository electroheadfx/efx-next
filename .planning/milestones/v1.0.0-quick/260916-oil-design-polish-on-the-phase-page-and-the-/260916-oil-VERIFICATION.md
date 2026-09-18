---
phase: quick-260916-oil
verified: 2026-09-16T17:49:17Z
status: human_needed
score: 7/7 must-haves verified
covered_files:
  - ".planning/REQUIREMENTS.md"
  - ".planning/quick/260916-oil-design-polish-on-the-phase-page-and-the-/260916-oil-CONTEXT.md"
  - ".planning/quick/260916-oil-design-polish-on-the-phase-page-and-the-/260916-oil-PLAN.md"
  - ".planning/quick/260916-oil-design-polish-on-the-phase-page-and-the-/260916-oil-REVIEW.md"
  - ".planning/quick/260916-oil-design-polish-on-the-phase-page-and-the-/260916-oil-SUMMARY.md"
  - "internal/tui/columns.go"
  - "internal/tui/columns_test.go"
  - "internal/tui/mouse_test.go"
  - "internal/tui/recap.go"
  - "internal/tui/recap_layout.go"
  - "internal/tui/recap_test.go"
  - "internal/tui/testdata/golden-recap-kpi-phase-45x24.golden"
  - "internal/tui/testdata/golden-recap-phase-80x24.golden"
  - "internal/tui/testdata/golden-recap-plan-80x24.golden"
covered_digest: "v1:sha256:6e595d596b1c83c4f943caf25202f60ec163ec869640d3ba0ef60eac1519a537"
behavior_unverified: 0
overrides_applied: 0
human_verification:
  - test: "Review the colour register system on a real colour terminal: open the recap at 80x24 on the root page, the waves page and a plan page, and read the tones (complete green, planned amber, blocked red, dim labels and counts, accented wave names, glyph beside each plan row's status word)."
    expected: "The three surfaces read as one product: hierarchy comes from colour and geometry, statuses are tone-coded without contradiction between a glyph and its colour word, labels/counts recede, and the whole page no longer reads as flat white text."
    why_human: "Colour is an SGR overlay that never reaches the monochrome goldens; a test can pin the selector ladder and the stripped plain text, but 'a graphic ui, lisible and not white text overall' is a visual judgment no grep can make."
  - test: "Read a plan page whose plan has a paired summary in the Summary box (80x24) and check whether the two `coverage:` readings at the same indent — the plan's own `coverage: N/M plan` figure and the summary's own coverage entry list — are confusable (review finding IN-02)."
    expected: "A reader can tell which `coverage:` belongs to the plan and which to the summary, or can confirm the collision is acceptable now that the bare `summary:` container line is gone."
    why_human: "A readability judgment on two labels that a paired fixture produces; the plan deliberately dropped the container line and kept the summary's own labels (Task 3), so this is a design call, not a defect the verifier can fail."
---

# Quick Task 260916-oil Verification Report

**Task Goal:** Design polish round 3 — re-cut the waves page's two wave boxes to 1/2–1/2, re-cut the plan page into `[Execution 3/4 | Status 1/4]` over `[Must haves 1/2 | Summary 1/2]`, drop the raw YAML keys in favour of human labels (with the word `autonomous` gone), and give all three recap surfaces one tone/label/glyph system, with `internal/render` byte-stable and the app still read-only.
**Verified:** 2026-09-16T17:49:17Z — at HEAD **ff36ee9** (the post-review fix commit), working tree clean, not at the summaries' claims.
**Status:** human_needed
**Re-verification:** No — initial verification (no prior VERIFICATION.md existed at Step 0).

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | The waves page's two wave boxes split the pane evenly: at 80 cells each is 39 cells beside the 2-cell gap, and below the shared 60-cell fold the page still stacks its blocks in one full-width column. | ✓ VERIFIED | `recapPhaseBody` sets `page.bands = []recapBandSpec{{weight: 1, num: 1, den: 2}}` (`internal/tui/recap.go:1500`); `columnWidthsRatio(80, columnGap, 1, 2)` → 39/39 is pinned in `columns_test.go`; the re-aimed grouping leg in `recap_test.go` places the phase page at 80 and asserts `lp.x/lp.w = 0/39`, `rp.x/rp.w = 41/39`, and at 45 cells a 1-column placement (`placedColumnCount == 1`). |
| 2 | The plan page's first row is the Execution box beside one Status box carrying status, wave and autonomy together; Execution takes three quarters of the row and keeps exactly two facts — `Depends on:` and `status:` — sharing one drawn line at 80 cells and one per line where the cells cannot seat them. | ✓ VERIFIED | `recapPlanPage` declares bands `{num:2,den:4→3/4}` and `{3,1,2}` with four blocks; the frozen 80x24 golden's row-3 corners are `[0,57,60,79]` (58/20), Execution interior 54 splits 31/22 with the right fact at interior cell 32 — exactly the drawn line `│ Depends on: 01-01, 01-02  status: planned │ │ status: planned │`; `TestRecapPlanPage/the framework... the execution facts lay two across the box` and `a pair the cells cannot seat draws one fact per line` (61 cells → 44/15 band, interior 40, 23/16 split against the 24-cell fact) both pass. |
| 3 | The word `autonomous` appears nowhere on the plan page: the autonomy fact is stated once, in the Status box, as the human label. | ✓ VERIFIED | `recapPlanExecution` (`internal/tui/recap.go`) returns only `Depends on:` + `status:`; the autonomy reading moved to `recapPlanStatusBlock` as `autonomy: <human\|absent>`; no golden contains the literal `autonomous`; `recapAutonomyFigure` renders `human`/`agent`. |
| 4 | The plan page's second row is Must haves beside Summary, each half the pane; neither box repeats its own title as a raw key, and the must-have lists render under human sub-headings with an empty list still reading its explicit `none`. | ✓ VERIFIED | Second band `{3,1,2}` → 39/39 at 80 (golden rows 11/22 corners `[0,38,41,79]`); `recapMustHaves` labels `Truths:`, `Artifacts:`, `Key links:`, `Prohibitions:` — no `must_haves:` line anywhere; `recapSummaryBlock` drops the bare `summary:` container while keeping `summary: none`; `TestRecapPlanPage` legs pin `"Truths:"` and `"Truths: " + recapNone`. |
| 5 | Statuses are tone-coded consistently with the recap root and the coverage map: complete green, planned/partial amber, blocked/error red, labels and counts dim, and every raw YAML key that surfaces is rendered as a human label on all three recap surfaces. | ✓ VERIFIED | One selector per ladder: `recapPlanStatusTone` (`""`→dim, complete→OK green, planned→WARN amber, else→BAD red), `recapPlanWaveTone`, `recapPlanCoverageTone`, `recapCoverageTone`, `recapVerificationTone`, `recapBlockedUATTone`, `recapDependenciesTone`; the wave header's tone is test-pinned (`stripSGR(coloured) == plain rows[0].text`) and the label dim ones route every call site through `render.Style(s, toneDim, on)`; tests pin the selectors and the stripped bytes, and the remaining call sites are single-hop static wiring. |
| 6 | A plan row carries a single-width status glyph beside its tone-coded status word and a wave header colours its name while its count stays gray — while the plain text of both rows stays byte-identical. | ✓ VERIFIED | `recapPlanRow` renders `text + " " + Style(glyph, tone, on) + " " + Style(status, tone, on)` where the glyph comes from the same partition as the tone (`✓` complete, `●` planned, `✗` halted, no glyph when status absent — all three pinned by test); `recapWaveHeader` styles the accented name and the dim count as separate runs; the strip-SGR comparison leg asserts the coloured header strips to the plain bytes, and the golden diffs show only the plan row gained the `●`. |
| 7 | Every frame still fits its pane at 80x24, at 61 cells and below the 45-cell fold, and the app stays read-only: no page writes, no new dependency, no change to the `internal/render` mirror's output. | ✓ VERIFIED | Fit legs at 80x24, 61x24 and the 45/30 tiers all pass; `git diff --name-only af9eaf1 -- internal/render/` is empty; `go.mod`/`go.sum` unchanged; `git diff --name-only af9eaf1 -- internal/tui/testdata/` is exactly the three goldens; the tree was clean after every test run (no write path). |

**Score:** 7/7 truths verified (0 present-behavior-unverified, 0 overrides)

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `internal/tui/columns.go` | the ratio split every band's columns are cut with, one implementation | ✓ VERIFIED | `columnWidthsRatio(body, gap, num, den)` with all guards (`gapCells <= 0 || body <= gapCells || num <= 0 || den <= 0`) before the division; floored left cell, right takes the remainder; `columnWidths`/`columnWidthsSplit`/`columnWidthsN` all route through it. |
| `internal/tui/columns_test.go` | pinned ratios (3/5 unchanged, 1/2, 3/4) and the fold | ✓ VERIFIED | `{80,1,2,39,39}`, `{80,3,4,58,20}`, `{61,3,4,44,15}`, the 80-cell 46/32 root pin, the below-60 stack, `columnWidthsN(80, columnGap, 2, 1, 2) == [39,39]`, and the degenerate-ratio `ok=false` legs. |
| `internal/tui/recap_layout.go` | band dimension, `recapBlockStatus` id, band-aware placement and composer | ✓ VERIFIED | `recapBandSpec`, `recapBlockSpec.band`, `recapPlacement.bands`, `recapColumns(specs, width, num, den)`, `recapPlaceBlock` default band, per-band degrade to single-block mode, and `recapBandBlocks` selecting `spec.band == band`. |
| `internal/tui/recap.go` | phase page 1/2 band, plan page two bands/four blocks, two-fact Execution + three-fact Status, humanized labels, toned rows | ✓ VERIFIED | All builders present and substantive; digest tables re-recorded at :1656, :1785, :3283. |
| `internal/tui/recap_test.go`, `internal/tui/mouse_test.go` | re-aimed legs and the re-aimed chrome-band click | ✓ VERIFIED | Grouping/glyph/tone/label/pair/degrade/no-defaults/hostile-frontmatter legs all pass; the mouse leg clicks `block.x + block.w` inside the real 2-cell gap, guarded so it would fail if the boxes touched; `TestRecapBandLayoutsClamp` (:5068, ff36ee9) pins both clamp arms. |
| `internal/tui/testdata/golden-recap-plan-80x24.golden`, `golden-recap-phase-80x24.golden`, `golden-recap-kpi-phase-45x24.golden` | regenerated frames pinned with one-line reasons | ✓ VERIFIED | Disk sha256 of each golden equals its digest-table entry; diff vs `af9eaf1` shows exactly one changed row (the plan row gaining `●`) in the phase and 45x24 KPI frames, and the plan frame's geometry matches the truth-2 arithmetic; each digest carries its one-line reason. |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `recapBandSpec.num/den` | each block's width and x | `recapColumns` → `columnWidthsRatio`, composer joins with the same `columnGap` | ✓ WIRED | Single ratio implementation; `columns.go`'s header forbids a second computation and none exists under the composer. |
| `recapPlacement.bands` | `recapBlockBand` | composer selects `block.spec.band == band` | ✓ WIRED | The ff36ee9 fix writes the clamp back onto `spec.band` so a clamped spec is both placed and drawn; `TestRecapBandLayoutsClamp` pins past-the-last and negative arms. |
| `recapPlanStatusTone` | the status word's tone AND the plan row's glyph | one selector, two readings | ✓ WIRED | Glyph ladder pinned by test (`✓`/`●`/`✗`/none); tone shares the partition, so glyph and colour cannot disagree. |
| the three goldens | the digest tables | each moved frame pinned at its new bytes, log-side canaries unmoved | ✓ WIRED | All three disk digests match; `git diff af9eaf1` shows the three goldens plus code files only — no canary moved. |
| the Status box's rows | `recapPlanStatusFigure` / `recapOptionalInt` / `recapPlanAutonomyFigure` | the merge keeps every reading the band carried | ✓ WIRED | Golden draws `status: planned`, `wave: 2`, `autonomy: human`; the `an absent wave and autonomy read as absent, not as defaults` leg passes. |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| Plan rows (glyph + status word) | `plan.Status` | GSD frontmatter parse (fixture round-trip and live tree) | Yes | ✓ FLOWING |
| Status box rows | `plan.Wave`, `plan.Autonomy`, status figure | same parse; `recapOptionalInt` distinguishes absent from zero | Yes | ✓ FLOWING |
| Waves page boxes | wave grouping from the roadmap parse | `recapWaveGroups` over the parsed phase set | Yes | ✓ FLOWING |
| Must haves / Summary boxes | `plan.MustHaves`, `plan.Summary` | same frontmatter parse; explicit `none` when empty | Yes | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Full TUI package (goldens, digest tables, geometry legs) | `go test ./internal/tui/ -count=1` | ok (19.8s) | ✓ PASS |
| Workspace-wide | `go test ./... -count=1` | ok, 8 packages + `test` (71.5s) | ✓ PASS |
| Band clamp write-back | `go test ./internal/tui/ -run 'TestRecapBandLayoutsClamp' -count=1 -v` | PASS — both subtests (past-the-last, negative) | ✓ PASS |
| Plan page geometry and goldens | `go test ./internal/tui/ -run 'TestRecapPlanPage$|TestGoldenRecapMeasured$|TestGoldenRecapRoot$' -count=1 -v` | PASS (9 subtests on TestRecapPlanPage) | ✓ PASS |
| Mirror frozen | `git diff --name-only af9eaf1 -- internal/render/` | empty | ✓ PASS |
| Only intended goldens moved | `git diff --name-only af9eaf1 -- internal/tui/testdata/` | exactly the three goldens | ✓ PASS |

### Probe Execution

SKIPPED — no probes declared in the plan and no `scripts/*/tests/probe-*.sh` in the repo; this is a TUI design phase, not a migration/tooling phase.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| RECAP-02 | 260916-oil-PLAN.md | Recap rendering of the planning state (waves/plan pages) | ✓ SATISFIED | All seven truths verified above; the pages render real parsed data, fit their panes at every tier, and the mirror's bytes are unchanged. |

No orphaned requirements: `RECAP-02` is the only ID the plan claims and no other ID maps to this quick.

### Anti-Patterns Found

None. `TBD|FIXME|XXX|TODO|HACK|PLACEHOLDER` grep over all six modified source files: no matches. No stub returns, no empty handlers, no hardcoded-empty rendering paths. Review finding IN-01 (dead `recapWaveLabel` plus its stale comment) was resolved at ff36ee9 — the function and the comment referencing it are gone. Review finding WR-01 (clamp never reached the spec) was resolved at ff36ee9 and is pinned by `TestRecapBandLayoutsClamp`. Review finding IN-02 (two `coverage:` readings at one indent inside the Summary box) remains open, is info-level, and is a plan-sanctioned design call (Task 3 keeps the summary's own labels) — routed to human verification below, not failed.

### Human Verification Required

#### 1. The colour register system on a real colour terminal

**Test:** Open the recap at 80x24 on the root page, the waves page and a plan page and read the tones: complete green, planned amber, blocked red, dim labels and counts, the accented wave names, and the single-width glyph beside each plan row's status word.
**Expected:** The three surfaces read as one product — hierarchy from colour and geometry, no glyph/colour contradiction, labels and counts receding, no flat white text.
**Why human:** Colour is an SGR overlay that never reaches the monochrome goldens; tests pin the selector ladder and the stripped plain bytes, but "a graphic ui, lisible and not white text overall" is a visual judgment.

#### 2. The paired-summary Summary box's doubled `coverage:` reading (review IN-02)

**Test:** Read a plan page whose plan has a paired summary and look at the Summary box: the plan's own `coverage: N/M plan` figure and the summary's own coverage entry list are both spelled `coverage:` at the same indent.
**Expected:** A reader can tell which one belongs to which source, or confirms the collision is acceptable now that the bare `summary:` container line is gone.
**Why human:** A readability judgment on a paired fixture; the plan deliberately dropped the container line and kept the summary's own labels, so this is a design choice a verifier cannot fail.

### Gaps Summary

No gaps. All seven must-have truths verified against the code as it stands at HEAD ff36ee9, all six artifacts pass exists/substantive/wired/data-flowing, all five key links wired, all requirements satisfied, no blockers or debt markers. The status is `human_needed` solely because the two items above — the colour system's visual read, and the IN-02 label collision — cannot be settled by grep, and the decision tree routes any human item to `human_needed` even with a clean 7/7.

Two review items were verified as already resolved at HEAD rather than summary-claimed: the band clamp write-back (`spec.band = at`, pinned by `TestRecapBandLayoutsClamp`) and the deletion of the orphaned `recapWaveLabel` together with the stale comment that cited it.

---

_Verified: 2026-09-16T17:49:17Z_
_Verifier: Claude (gsd-verifier)_
