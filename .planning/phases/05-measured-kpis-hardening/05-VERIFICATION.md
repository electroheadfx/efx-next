---
phase: 05-measured-kpis-hardening
verified: 2026-09-15T21:50:23Z
status: human_needed
score: 62/62 must-haves verified
covered_files:
  - ".planning/REQUIREMENTS.md"
  - ".planning/phases/05-measured-kpis-hardening/05-01-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-01-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-02-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-02-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-03-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-03-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-04-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-04-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-05-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-05-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-06-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-06-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-07-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-07-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-08-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-08-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-09-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-09-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-10-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-10-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-11-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-11-SUMMARY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-12-PLAN.md"
  - ".planning/phases/05-measured-kpis-hardening/05-12-SUMMARY.md"
  - "README.md"
  - "cmd/efx-next/main.go"
  - "go.mod"
  - "go.sum"
  - "internal/follow/follow.go"
  - "internal/git/blobs.go"
  - "internal/git/blobs_test.go"
  - "internal/git/head_tree.go"
  - "internal/git/head_tree_test.go"
  - "internal/git/log.go"
  - "internal/git/status.go"
  - "internal/git/status_test.go"
  - "internal/measured/classify.go"
  - "internal/measured/classify_test.go"
  - "internal/measured/config.go"
  - "internal/measured/config_test.go"
  - "internal/measured/exclude.go"
  - "internal/measured/exclude_test.go"
  - "internal/measured/language.go"
  - "internal/measured/language_test.go"
  - "internal/measured/loc.go"
  - "internal/measured/loc_test.go"
  - "internal/measured/model.go"
  - "internal/measured/runner.go"
  - "internal/measured/runner_test.go"
  - "internal/measured/testdata/config-both/.efx-next.yaml"
  - "internal/measured/testdata/config-build/.efx-next.yaml"
  - "internal/measured/testdata/config-malformed/.efx-next.yaml"
  - "internal/measured/testdata/config-none/README.md"
  - "internal/measured/testdata/locfix/README.md"
  - "internal/render/box.go"
  - "internal/render/box_test.go"
  - "internal/tui/buildpage.go"
  - "internal/tui/columns.go"
  - "internal/tui/columns_test.go"
  - "internal/tui/keys.go"
  - "internal/tui/keys_test.go"
  - "internal/tui/live.go"
  - "internal/tui/live_test.go"
  - "internal/tui/measuredstate.go"
  - "internal/tui/measuredstate_test.go"
  - "internal/tui/model.go"
  - "internal/tui/model_test.go"
  - "internal/tui/recap.go"
  - "internal/tui/recap_test.go"
  - "internal/tui/soak_test.go"
  - "internal/tui/testdata/golden-buildoutput-80x24.golden"
  - "internal/tui/testdata/golden-recap-kpi-clear-80x24.golden"
  - "internal/tui/testdata/golden-recap-measured-45x24.golden"
  - "internal/tui/testdata/golden-recap-measured-80x24.golden"
  - "internal/tui/testdata/golden-recap-measured-build-80x24.golden"
  - "internal/tui/testdata/golden-recap-root-80x24.golden"
  - "internal/tui/testdata/golden-recap-stale-80x24.golden"
  - "internal/tui/testdata/golden-recap-updating-80x24.golden"
  - "internal/tui/view.go"
  - "internal/watch/watch.go"
  - "test/cli_contract_test.go"
  - "test/harness_test.go"
  - "test/network_test.go"
  - "test/orphan_test.go"
  - "test/readonly_test.go"
  - "test/worktree_root_test.go"
covered_digest: "v1:sha256:6998fbd478052eb7f12851b271a10b1d14532e3a260497b15f586a79e7541c03"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: human_needed
  previous_score: 52/52
  gaps_closed:
    - "G-05-1's placement clause: the Measured block now leads the root, paired beside Position in the folded top band (recapRootSections :1072-1075, recapRootRows :1043-1059)"
    - "G-05-1's design clause: each measured figure is a bordered card in the bold-yellow accent register, gated for monochrome (render.Box, measuredFigureRows :1745-1760); no painted background was added (deliberate, see the G-05-1 assessment)"
    - "G-05-1's layout clause: the root folds to two columns at >= 60 cells with each column wrapped before joining (columnWidths :61-72, joinColumns), and stacks below it (recapRootFold :1106-1119)"
    - "G-05-1's reachability clause (WINDOWS.md #36): selectable run cards enter the frame during the cursor walk at 45x24 (quick task 260915-qg1, 56ca59a; gates in TestJoinedFrameIntegrity and TestRecapRootReachability)"
  gaps_remaining: []
  regressions: []
advisory:
  - finding: "W-10 — the fold's column ratio is not a floor: at 60-78 cells both columns fall below the width their figures need, so the two-column frame reads worse than the 59-cell stacked one (cards wrap their figures, prose collapses to a 22-30-cell ribbon)."
    category: other
    reason: "Post-gap-closure UI audit finding. No test or reproducible artifact shows a must-have failing — assertFrameFits, the parity gates and the fold-boundary gates pass at every tier. Resolution is a judgment on the fold threshold, i.e. a product call."
    evidence_status: "none provided"
  - finding: "W-11 — at 45x24 the stacked band is consumed by Measured+Position+Phases, so Attention sits off-frame with no scrollbar and no footer offset saying there is more below."
    category: other
    reason: "UI audit finding; the walk/reach gates pass (the rows remain keyboard-reachable), so nothing programmatic fails. Whether an affordance is owed is a product call."
    evidence_status: "none provided"
  - finding: "W-12 — folded continuations drop the wrapped row's own 2-cell indent, so bullets are ragged (cell 48 against cell 50 at 80 wide)."
    category: other
    reason: "UI audit finding; no frozen frame or gate asserts continuation indent, and no must-have names it."
    evidence_status: "none provided"
  - finding: "W-13 — the rail-aware cursor marker replaces a card's left rail on the selected run card, opening the box where the cursor sits; no golden freezes a selected run card."
    category: other
    reason: "UI audit finding; the marker/identity gates assert the text column and identity, not the rail, so nothing fails. Visual call."
    evidence_status: "none provided"
  - finding: "W-14 / UA-01 — measuredMarker's doc comment (:1618-1632) and 05-06-SUMMARY.md:253 still assert the run row carries the same provenance marker the loc and git rows do; the shipped run card does not (golden-recap-measured-build-80x24.golden:13)."
    category: other
    reason: "The divergence itself was accepted by UAT test 7 and recorded by 05-11 as a decision; what remains is two stale prose statements, a documentation call with no code impact."
    evidence_status: "none provided"
  - finding: "WR-01 (05-REVIEW) — measuredRunLine (:1798-1811) writes through rows[at] without checking that render.Box returned any rows; an empty rows is an index-out-of-range on the update goroutine."
    category: other
    reason: "Reachability could not be constructed through production orderings (syncRecap forces vp.SetWidth(max(1, m.width)) before each publish, and recapCardWidth falls back to m.width), so the precondition holds today without the code stating it. Failure to demonstrate makes it advisory under the evidence gate, not blocking."
    evidence_status: "none provided"
  - finding: "IN-01..IN-06 (05-REVIEW) — Box's exact-width doc claim holds only on the drawn path; columnPad duplicates render.padCells; the degraded card path (width < 6) leaves the marker no prefix to replace; the two-column threshold is read from m.width and from recapPaneWidth(); run-row ids share the phase-ID namespace; recapMove re-resolves selectedID on the not-moved path."
    category: other
    reason: "Code-review Info items: contract/doc mismatches and one duplication. Each states its own reachability; none has a reproducing artifact, and none falsifies a must-have."
    evidence_status: "none provided"
human_verification:
  - test: "UAT re-test of G-05-1: in a real herdr pane, open the recap at a wide pane (>= 60 cells) and at 45/30 cells with a warm measured cache, and judge the reworked KPI surface against the original complaint."
    expected: "The Measured block leads at the top beside Position, its figures are bordered and accented cards, the root folds to two columns and stacks below 60 cells, and the design reads as a designed KPI surface rather than dead text."
    why_human: "This is the UAT's own re-test. Three clauses of G-05-1 were deliberately reinterpreted, not delivered literally — see the G-05-1 assessment below. If any reading is rejected, the phase returns to gaps_found."
  - test: "Decision — the fold at 60-78 cells (W-10): resize the pane from 59 to 60 and up through 78 and compare the stacked frame with the folded one."
    expected: "Either the folded frame reads better than the stacked one it replaces at every width over the threshold, or the threshold becomes a floor (raised until the left column fits its widest card whole)."
    why_human: "assertFrameFits and the wrap gates prove the frame is legal at those widths, not that it reads well. Product call."
  - test: "Decision — Attention at 45x24 (W-11): at 45x24, try to tell from the frame that the Attention section exists below the band."
    expected: "Either the absence of an affordance is accepted for the narrowest tier, or the root gains a footer offset / fold affordance."
    why_human: "The rows are reachable by keyboard (gates pass); visibility of the fact that there is more below is a human judgment."
  - test: "Decision — the selected run card's rail (W-13): open the recap with a held run, move the cursor onto the run card, and look at the card's left edge."
    expected: "Either the marker-over-the-rail treatment is accepted, or the marker is composed beside the card (and the selected frame is frozen as a golden so it cannot regress unseen)."
    why_human: "No golden freezes a selected run card; the effect is unfrozen and easy to regress, and its acceptability is visual."
  - test: "Decision — the run row's provenance and the two stale prose statements (W-14 / UA-01): compare the run card line (golden-recap-measured-build-80x24.golden:13, 'build: 3 errors') with the loc and git cards' 'counted' lead."
    expected: "Either the accepted divergence is recorded in measuredMarker's doc comment (:1618-1632) and 05-06-SUMMARY.md:253, or the run card gains the marker."
    why_human: "KPI-06 holds at the band level and the UAT accepted the divergence (test 7); the two prose statements that assert the opposite are a documentation decision."
  - test: "Decision — folded continuation indent (W-12): at 80 cells read a wrapped bullet in the folded root."
    expected: "Either ragged continuations are accepted, or continuation lines carry the row's own indent."
    why_human: "No must-have names continuation indent; whether the fold reads as intended is a product call."
  - test: "Decision — the latent unguarded index in measuredRunLine (WR-01, internal/tui/recap.go:1803-1809)."
    expected: "Either the guard (return nil, false when len(rows) == 0) is added, or the unreachability argument is accepted as the contract."
    why_human: "Unreachable through the traced production orderings today; the invariant that saves it lives in syncRecap, so it is a code-quality decision rather than a reached defect."
gaps: []
---

# Phase 5: Measured KPIs & Hardening Verification Report

**Phase Goal:** The dashboard's measured values — lines of code, git state, build/test errors — are trustworthy and clearly sourced, and the tool survives long-running real use without leaking, hanging, or corrupting the terminal.
**Verified:** 2026-09-15T21:50:23Z
**Status:** human_needed
**Re-verification:** Yes — after the UAT gap-closure round (05-11, 05-12) and the reachability quick task (260915-qg1)

## Re-verification Summary

The previous report (`05-VERIFICATION.md`, `human_needed`, 52/52, `gaps: []`) covered the
ten-plan state. Since it was written, three things landed:

1. **The quick task 260915-qg1** (`56ca59a`) made the band reachable at 45x24 when the cursor cannot
   consume a movement key: `recapKey` now asks `m.recapMoveDelta(msg)`, and on `recapMove`'s false the
   press falls through to `m.recap.vp.Update(msg)`.
2. **Plan 05-11** moved the Measured block to the head of the root and drew each figure as a bordered
   card (`internal/render/box.go`, new).
3. **Plan 05-12** folded the root into two columns at the shared 60-cell threshold
   (`internal/tui/columns.go`, new), leaving everything below it stacked.

This report therefore carries the prior 52 truths, **re-checked rather than assumed**, and adds the
ten new must-haves from 05-11 and 05-12 as rows 53-62.

| Item | Disposition this run | Evidence |
| --- | --- | --- |
| Prior 52 truths (rows 1-52) | **REGRESSION-CLEAN** | `go build ./...` clean; `go vet ./internal/...` clean; `go test ./internal/... -count=1` green across all 8 packages (this session); `go test ./test/ -count=1` green (69.3 s); every named gate from the prior report re-run |
| Prior human items 2-8 (the UAT's tests 2-8) | **ANSWERED — pass** | `05-UAT.md` records tests 2, 3, 4, 5, 6, 7, 8 as `pass`; 7 of 8 tests passed. W-1 (README exclude paragraph) and W-2 (runner race) were closed as accepted decisions by tests 6 and 8 |
| Prior human item 1 (the Measured section's design) | **SUPERSEDED by G-05-1** | `05-UAT.md` test 1 → issue, severity major; the report became G-05-1 and plans 05-11/05-12 are its closure plans |
| G-05-1 | **REFORMULATED, NOT LITERAL — human re-test required** | See the clause-by-clause assessment below. No must-have fails; three clauses are documented reinterpretations |
| Blast radius of the reshape | **CONTAINED** | `git diff --stat 9ee3d73..HEAD -- internal/tui/testdata/` moves exactly the six 80x24 band frames; the 45x24 band frame is byte-identical to 05-11's shape; the ten digests in `TestRecapKPIRules`' frozen table (recap_test.go:2556-2567) are asserted unmoved and the test passes |

**Regressions:** none found. The 45x24 golden is byte-identical between the pre-05-12 revision and
HEAD (same sha256, `c0d0fc20…`), and the four band-free recap goldens plus the six log-view frames
are pinned by digest rather than regenerated.

**Fresh evidence this session** (commands actually run, output observed): `go build ./...` → exit 0;
`go vet ./internal/...` → clean; `go test ./internal/... -count=1` → all 8 packages ok; the new gates
(`TestJoinedFrameIntegrity`, `TestRecapFoldBoundary`, `TestRecapMarkerKeepsColumn`, `TestColumnWidths`,
`TestJoinColumns`, `TestBox`, `TestPadCells`, `TestWrapCells`, `TestRecapKPIRules`,
`TestRecapMeasuredPosition`) → ok (render 0.234 s, tui 1.462 s); `TestSoakLeakFree` → PASS 10.20 s,
"settled baseline: 4 goroutines, 25 descriptors"; the four band-bearing goldens → 24 rows each, max
width 80/45/80/80 cells, zero ESC bytes.

## G-05-1 Closure Assessment — the UAT's own terms

The UAT gap's truth, verbatim (`05-UAT.md:65`): *"The Measured band is the recap's KPI surface: it
sits with Position at the top of the root, is visually designed (colour, borders, background) with
large figures for its numbers, and lays out in two columns — the KPIs in the first column, Position on
the second row of the other, the remaining sections distributed across both — rather than as plain dim
rows at the bottom"*.

| Clause | Shipped? | Where it stands |
| --- | --- | --- |
| "sits with Position at the top of the root" | **YES** | `recapRootSections` builds Measured first (recap.go:1072-1075) and `recapRootRows` (:1043-1059) folds or stacks it first. At 80 cells `Measured` and `Position` share row 2 of the frozen frame; at 45 cells `Measured` is rows 2-12 and `Position` opens at row 14 |
| "visually designed (borders …)" | **YES** | Every figure is a card: `render.Box` draws `┌ ─ ┐ │ └ ┘` gated through the profile; frozen in every band frame |
| "… colour …" | **PARTIAL, as designed** | The figure line carries `render.SGRBoldYellow` (`measuredFigureRows` :1753); the rules and rail carry `SGRDim`. Colour is present under a colour profile and absent by design in monochrome (zero ESC bytes asserted) |
| "… background …" | **NO — deliberately refused** | No painted background exists in the cards or behind the join. The refusal is explicit and gated: 05-12's prohibition "no painted background behind the inter-column gap or the root", the `view.go:374-376` no-floating-box rule, and the test that reads the coloured gap for a background SGR (`sgrPaintsBackground`, recap_test.go:1064, :1262). **This clause is not delivered as literally asked** |
| "large figures for its numbers" | **NO — deliberately refused** | 05-11's prohibition: "No multi-row block-digit font for 'big numbers' — largeness is the figure isolated on its own line in the accent register inside its card." The figure is isolated on the card's first line and accented; it is not typographically large, and monochrome in particular gives structure rather than a size difference. **Not delivered as literally asked** |
| "lays out in two columns" | **YES** | `columnWidths` (columns.go:61-72) folds at >= 60 cells; `TestRecapFoldBoundary` asserts both sides of the boundary |
| "the KPIs in the first column" | **YES** | `recapRootFold` (:1106-1119) puts Measured and Phases left; measured's card width is `recapCardWidth` = the left column (recap.go:1772-1777) |
| "Position on the second row of the other" | **NO, literal — reinterpreted** | Read as *Position opening the second column*: Position's heading is the right column's first line (`TestRecapFoldBoundary` asserts `RecapHeadingPosition` opens at `geo.span()`). The reading is recorded as 05-12's own assumption and as coverage item D5 marked `human_judgment: true` |
| "the remaining sections distributed across both" | **YES** | Phases left with Measured; Attention right below Position |
| "rather than as plain dim rows at the bottom" | **YES** | The band no longer closes the root, and its figures are drawn as cards |

**Plain answer:** the shipped code does **not** close G-05-1 on the literal terms of the UAT
complaint. Three of its clauses — painted background, typographically large figures, and "Position on
the second row of the other" — are deliberate reinterpretations recorded in the plans' prohibitions
and assumptions, not implementations. Everything else, including the two clauses the user cared most
about (top placement beside Position, and cards with borders and colour), is delivered and frozen in
goldens. The UAT is the authority that raised the gap, so its re-test is the only thing that can
accept or reject those three readings — it is the first human-verification item below. If any reading
is rejected, this phase is `gaps_found`, not done.

## Mode Note

`ROADMAP.md:202` marks Phase 5 `Mode: mvp`, but the phase goal is an outcome statement, not a User
Story: `query user-story.validate` returns `valid: false` with all three slot errors. Every phase in
this milestone carries the same marker with the same goal shape, and phases 1-4 were verified on their
outcome goals. This report therefore performs the established goal-backward verification and does not
emit a User Flow Coverage table, which a non-story goal cannot support. If MVP-mode verification is
wanted for this milestone, the goals need rewriting first (`/gsd mvp-phase 05`). Recorded as Info, not
as a gap.

## Goal Achievement

### Observable Truths

Rows 1-52 carry the prior report's truth set, regression-checked this session. Rows 53-57 are 05-11's
five must-haves; rows 58-62 are 05-12's.

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | (SC1) Lines of code from git-tracked files only, vendor/generated/minified excluded, cached by HEAD sha, off the UI thread (KPI-02) | ✓ VERIFIED | `git.HeadTree` streams `ls-tree -r -z` at a commit; `measured.Loc` counts blobs through one `cat-file --batch`; `locDue(head)` is the cache; `TestMeasuredNeverBlocksUpdate`, `TestLocDeterminism`, `TestLocExclusions` pass this session |
| 2 | (SC2) Git state — conflicts, modified/untracked counts — refreshed automatically (KPI-04) | ✓ VERIFIED | `git.Status` under `GIT_OPTIONAL_LOCKS=0`; triggers are entry / the HEAD fingerprint gate / `r`; non-comment timer scan over the measured paths prints `0`; `TestStatusCounts`, `TestGitStateRefreshTriggers` pass |
| 3 | (SC3) Build/test count only on explicit key press, non-blocking, timeout + process-group kill on quit, bounded output, visible last-run time and classification method (KPI-05) | ✓ VERIFIED | One dispatch site (grep prints `1`); `Setpgid` + group kill + `WaitDelay`; the frozen run card carries `build: 3 errors` / `generic · 2 minutes ago` |
| 4 | (SC4) Every KPI visibly sourced as derived or measured; measured values display staleness (KPI-06) | ✓ VERIFIED | `counted` leads the loc and git cards; ages ride the label tick; two staleness causes (age and a moved HEAD). Caveat carried as UA-01/W-14: the run card carries no marker |
| 5 | (SC5) Soak: repeated commits, checkouts and command runs leave goroutine and fd counts stable, watcher still firing (ROBUST-02) | ✓ VERIFIED | `TestSoakLeakFree` re-run this session: PASS 10.20 s, "settled baseline: 4 goroutines, 25 descriptors" |
| 6 | (05-01) The Measured section's first line carries modified, untracked and conflict counts | ✓ VERIFIED | golden-recap-measured-80x24.golden read verbatim; `measuredGitRow` |
| 7 | (05-01) Counts follow D-11 exactly (dedup by path, a directory counts once, conflicts = the unmerged set) | ✓ VERIFIED | `parseStatus`/`deriveGitState`; `TestStatusCounts` |
| 8 | (05-01) The section occupies the root's reserved position as rows in the existing row grammar | ✓ VERIFIED | superseded-in-place by 05-11 (the reserved slot became the leading KPI block); `TestRecapMeasuredPosition` re-pinned |
| 9 | (05-01) Counts re-derived on a git event, on entering the recap and on `r` — never a timer | ✓ VERIFIED | `TestGitStateRefreshTriggers`; timer scan prints `0` |
| 10 | (05-01) A linked worktree shows the linked worktree's counts | ✓ VERIFIED | `git.WorktreeRoot` in main.go and measuredstate.go; `test/worktree_root_test.go` |
| 11 | (05-02) The tracked-file set is enumerated at a named commit, without reading the index | ✓ VERIFIED | `HeadTree` commit-scoped `ls-tree -r -z` |
| 12 | (05-02) File contents read by object id in one long-lived subprocess; non-text bytes cannot desynchronize the stream | ✓ VERIFIED | `BlobBatch` size-delimited framing; `TestBlobBatch` |
| 13 | (05-02) A blob absent at the commit is an absence, not a stream corruption | ✓ VERIFIED | `ErrObjectMissing` consumes nothing; `TestBlobBatch` miss case |
| 14 | (05-02) Exactly one new direct dependency; build succeeds with downloads disabled | ✓ VERIFIED | gocloc in go.mod; `TestBinaryHasNoNetworkDeps` |
| 15 | (05-03) Build/test commands declared as argv lists that never pass through a shell | ✓ VERIFIED | `config.go` argv parsing; `exec.CommandContext`, no shell; `TestConfigLoad` |
| 16 | (05-03) Absent configuration reported as an absence, distinct from a malformed one | ✓ VERIFIED | Three sentinels over one typed `*ConfigError`; `TestConfigLoad` (15 subtests) |
| 17 | (05-03) A long-running command is killed by its timeout, with its process group | ✓ VERIFIED | `TestRunnerTimeoutKillsGroup` passes |
| 18 | (05-03) A command abandoned because the user quit does not outlive the program | ✓ VERIFIED | `TestRunnerNoOrphanOnClose`, `TestMeasuredRunCancelledOnClose`, `test/orphan_test.go` |
| 19 | (05-03) The run is classified as it streams; only the first N accepted lines retained, N one constant | ✓ VERIFIED | `RetainedErrorLines = 200` declared once; the bound tests pass |
| 20 | (05-03) The default rule and a user rule classify into the same shape and are deduplicated | ✓ VERIFIED | `TestClassifyRules` |
| 21 | (05-04) The figure counts a commit's blobs, never the working tree | ✓ VERIFIED | `TestLocExclusions` uncommitted-edit case; loc.go reads only via `BlobBatch` |
| 22 | (05-04) Vendored, minified, protobuf-generated and content-declared generated files are excluded, visibly as a rule | ✓ VERIFIED | `DefaultExcludeDirs` + suffixes + content markers; `TestExcludeChain`, `TestExcludeRulesAreStated` |
| 23 | (05-04) The figure is three numbers — code, comment, blank | ✓ VERIFIED | frozen card line `loc 1,240 code · 318 comment · 96 blank` |
| 24 | (05-04) A file not counted completely is reported as excluded-and-why, never folded into the total | ✓ VERIFIED | `LOCResult`'s four lists; `recapLocShortfall` renders `left out:` |
| 25 | (05-04) A file whose language cannot be resolved is reported as such, not counted as zero | ✓ VERIFIED | `Unresolved` list; `TestLanguageFor`, `TestLocFailures` |
| 26 | (05-05) LOC shown as three figures with their measured instant; recomputed on commit change, not on an edit | ✓ VERIFIED | `locDue` gated on the commit; `TestMeasuredLocDispatch` |
| 27 | (05-05) A reader can tell a measured figure from a derived one on the figure's own line | ✓ VERIFIED | `measuredMarker = "counted"` (:1632); `TestProvenanceMarkers` |
| 28 | (05-05) An old measured figure says so, and saying so changes no other byte | ✓ VERIFIED | `TestRecapRenderIsClockFree`; `TestGoldenRecapStale` |
| 29 | (05-05) A measurement that could not be completed says what it left out, on the figure's line | ✓ VERIFIED | frozen card carries `counted · left out: 1 excluded, 1 unresolved · 1 minute ago` |
| 30 | (05-06) No configuration: no binding, no overlay entry, no section line | ✓ VERIFIED | `TestNoConfigNoFeature` passes |
| 31 | (05-06) With a configuration: bindings exist and pressing one runs the user's argv and nothing else | ✓ VERIFIED | `TestBuildKey`; single-dispatch-site gate |
| 32 | (05-06) The measured line states count, method and age on the one line | ✓ VERIFIED | `build: 3 errors · generic · 2 minutes ago`; `TestMeasuredLineShape` |
| 33 | (05-06) Retained diagnostics readable on the page, with the number that did not fit stated | ✓ VERIFIED | golden-buildoutput-80x24.golden; `TestBuildOutputPage` |
| 34 | (05-06) A user can find what code the tool will execute, in the overlay | ✓ VERIFIED | `helpConfigLine`; `TestConfigDisclosure` |
| 35 | (05-06) A result taken at a commit since left is marked no longer current; the arriving commit re-runs nothing | ✓ VERIFIED | `TestRunResultStaleOnHeadChange` |
| 36 | (05-07) Quitting while a command runs leaves no process behind; many runs leave no accumulation | ✓ VERIFIED | `test/orphan_test.go` |
| 37 | (05-07) Still no writes to the repository or .planning, including the traversals and a command run | ✓ VERIFIED | `test/readonly_test.go` measured and command-run rounds |
| 38 | (05-08) A refused `.efx-next.yaml` is stated on the recap in one fixed line naming the file and the consequence, and the report still renders beneath it | ✓ VERIFIED | `recapConfigError`; keys_test.go drives a real refused file and asserts both the statement and the Phases heading beneath it |
| 39 | (05-08) A failed git-state refresh is stated on the git row; the row keeps its counts and their age and adds the failure | ✓ VERIFIED | `measuredFailureClause` appended by `measuredGitRow`; measuredstate_test.go asserts `refresh failed` + counts + age together |
| 40 | (05-08) A failed walk is stated on the loc row on exactly those terms | ✓ VERIFIED | `measuredLocRow` asserts the clause beside `left out:` and the age |
| 41 | (05-08) A first refresh that fails still says so, on a row that carries no figure and claims no age | ✓ VERIFIED | `measuredRowDue(measured, err)` + the `!haveGit`/`!haveLoc` arms; the systematic case is real (a refused config fails every walk) |
| 42 | (05-08) A later success clears the statement | ✓ VERIFIED | `TestMeasuredEpochGuard` subtest passes |
| 43 | (05-08) Neither the loader's message nor a traversal's error text ever reaches the frame | ✓ VERIFIED | non-comment `.Error()` count in recap.go prints `0`; the planted-sentinel subtest asserts absence |
| 44 | (05-09) An `exclude:` entry naming a file is honoured | ✓ VERIFIED | `fileRule` + `anchors` + the fourth `Path` stage; `TestExcludeChain` subtests pass |
| 45 | (05-09) The entry the user wrote is the rule `LOCResult.Excluded` carries for every path it kept out | ✓ VERIFIED | `fileRule.name = name`; `TestLocExclusions` subtest passes |
| 46 | (05-09) Every path the chain excludes today is still excluded, and reports the rule it reports today | ✓ VERIFIED | the file reading is additive after `e.configured`; the two `TestExcludeChain` subtests pass |
| 47 | (05-09) The contract the README states is the contract the code keeps, in both readings, and the README's own example is the tested example | ✓ VERIFIED | `TestLocREADMEExample` PASS. Caveat W-1 was closed as an accepted decision by UAT test 6 |
| 48 | (05-09) An entry that names nothing — including a bare `*` — stays a no-op rather than silently measuring nothing | ✓ VERIFIED | `reduceEntry` guards; the degenerate-entry subtest passes |
| 49 | (05-10) A run abandoned because the caller's own context ended is reported as abandoned, not as a timeout | ✓ VERIFIED | both caller tests pass; `context.Cause` + `errRunTimeout` |
| 50 | (05-10) A run the configured bound stopped is still reported as stopped by the bound, with its classification | ✓ VERIFIED | `TestRunnerTimeoutKillsGroup` unchanged and passing |
| 51 | (05-10) The plan page resolves its phase once and falls back to the root when its subject has left | ✓ VERIFIED | guarded `pi`; `grep -c 'Phases\[m\.recapPhaseIndex()\]'` prints `0`; `TestRecapPlanPageFallsBack` passes |
| 52 | (05-10) A run whose reader had to cut a line says so on the run's page, with the run's own count | ✓ VERIFIED | `buildPageTruncation` reads `r.res.TruncatedLines`; the test plants 3 cut against 2 retained |
| 53 | (05-11) The recap root leads with a designed KPI surface: the Measured block renders first, above Position, Phases and Attention | ✓ VERIFIED | `recapRootSections` composes Measured first (:1072-1075, comment names G-05-1); `recapRootRows` (:1043-1059) folds or stacks it first; at 80 cells `Measured` and `Position` share the frame's row 2, at 45 cells Measured is rows 2-12 and Position opens at row 14; `TestRecapFoldBoundary`'s order leg asserts the stacked order Measured, Position, Phases, Attention |
| 54 | (05-11) Each measured figure renders as a bordered, padded card: isolated and emphasised (accent register under colour; box characters in monochrome); SGR stripping returns the monochrome bytes exactly and monochrome frames carry zero ESC bytes | ✓ VERIFIED | `measuredFigureRows` (:1745-1760) styles the figure line `SGRBoldYellow` and wraps it through `render.Box`; `Box` gates every rule/rail through `Profile.Enabled` (box.go:89-118, zero ESC assertion in tests); the four band goldens measured at 0 ESC bytes this session; `TestJoinedFrameIntegrity`'s parity leg compares stripped colour with monochrome |
| 55 | (05-11) One band, internal order loc then git then build then test, with the per-figure `counted` markers surviving; the run rows keep the marker divergence the UAT accepted | ✓ VERIFIED | `recapMeasuredPosition` (:1710-1724) iterates `[locRow, gitRow]` then `[runBuild, runTest]`; the 80x24 golden reads loc card, git card, run card in that order; `counted` leads the loc and git cards (`measuredMarker`, :1632); the run card reads `build: 3 errors` with no marker — the divergence UAT test 7 accepted |
| 56 | (05-11) Keyboard reach holds at every tier: every selectable row (phase rows; run rows when a result is held) enters the frame during the cursor walk at 45x24 | ✓ VERIFIED | `TestJoinedFrameIntegrity` subtest "the run card's selectable row enters the frame during the walk at both tiers" passes; `TestRecapRootReachability` (:945) and its "the cursor's whole walk keeps every selectable row in the frame" leg pass |
| 57 | (05-11) Every frame fits — exactly the pane's rows, no row over the pane's width — at 80x24, 45x24 and 30x10; the four band-free recap goldens and the TestRecapKPIRules digest table stay byte-identical | ✓ VERIFIED | `assertKPIFrameFits` at three tiers passes; the ten digests frozen at recap_test.go:2556-2567 pass; `TestJoinedFrameIntegrity`'s "the canaries outside the fold's reach are unmoved" leg passes |
| 58 | (05-12) At >= 60 cells the root lays out in two columns — KPI block and Phases left, Position and Attention right — each column wrapped to its own width before joining, so no emitted line exceeds the pane | ✓ VERIFIED | `recapColumnGeometry` (:1125-1136) + `columnWidths` (columns.go:61-72, 3/5 split) + `joinColumns`; `TestRecapFoldBoundary` asserts the fold at exactly 60 and `RecapHeadingPosition` opening at `geo.span()`; `TestJoinColumns` and the "every joined row is inside the pane and one wrapped row tall" leg pass |
| 59 | (05-12) Below the threshold, 45x24 and 30x10 stack to one column in the order Measured, Position, Phases, Attention — those frames byte-identical to the 05-11 shapes | ✓ VERIFIED | `recapRootRows`' stacked branch (:1050-1059); `TestRecapFoldBoundary`'s 59-cell leg asserts the heading order; the 45x24 golden is byte-identical to its 05-11 revision (`git diff` shows only the six 80x24 frames moved) |
| 60 | (05-12) Keyboard reach, the rail-aware cursor marker and row selectability hold on the joined frame: selectable rows stay in the first column and every one enters the frame during the walk | ✓ VERIFIED | `TestJoinedFrameIntegrity` legs "the same walk holds on the joined frame at 80x24" and "selecting a joined row keeps its body column and its identity" pass; `TestRecapMarkerKeepsColumn` (:3585) passes |
| 61 | (05-12) Colour and monochrome parity holds on joined frames: stripping SGR returns the monochrome bytes exactly, and monochrome frames carry zero ESC bytes | ✓ VERIFIED | the parity leg cuts the coloured gap at `geo.left..span()` and compares stripped cells with `geo.gap`, and asserts no SGR in it paints a background (:1252-1266); monochrome goldens measured at 0 ESC bytes |
| 62 | (05-12) The four band-free recap goldens, the 45x24 band frame and the TestRecapKPIRules digest table stay byte-identical | ✓ VERIFIED | the digest table (recap_test.go:2556-2567) passes; `git diff --stat 9ee3d73..HEAD -- internal/tui/testdata/` moves exactly six 80x24 frames |

**Score:** 62/62 truths verified (0 present, behavior-unverified)

Every behavior-dependent truth carries a named test that exercises the transition or invariant and
passed in this session: the epoch guards (9, 42), blob-batch framing (12-13), timeout/group-kill and
cancellation (17-18, 49-50), streaming classification (19), the soak's return-to-baseline (5), the
HEAD-stamp invalidation (35), the abandoned-vs-timed-out cause (49), the read-only rounds (37), and
the fold's boundary, walk, marker and parity invariants (56, 58-61).

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `internal/render/box.go` | Gated, monochrome-strip-safe block primitives | ✓ VERIFIED | 150+ lines; `Box` (:89-118) gates every rule through `Profile.Enabled`; `BoxDrawn` (:75) exported for the identity line; `padCells` (:124-134) refuses over-wide lines; `TestBox`, `TestPadCells`, `TestWrapCells` pass |
| `internal/tui/columns.go` | Per-column wrap-then-join composer | ✓ VERIFIED | `columnGeometry`, `columnWidths` (:61-72), `columnRowLines`, `joinColumns`; `TestColumnWidths`, `TestJoinColumns` pass |
| `internal/tui/recap.go` | Root composition, KPI card composers, rail-aware marker | ✓ VERIFIED | `recapRootRows` :1043, `recapRootSections` :1068, `recapRootFold` :1106, `recapColumnGeometry` :1125, `recapMeasuredPosition` :1710, `measuredFigureRows` :1745, `recapCardWidth` :1772, `measuredRunLine` :1798 |
| `internal/git/status.go`, `head_tree.go`, `blobs.go` | Read-only traversals and the batch reader | ✓ VERIFIED | `GIT_OPTIONAL_LOCKS=0`; `ls-tree -r -z`; size-delimited `cat-file --batch` |
| `internal/measured/config.go`, `exclude.go`, `runner.go`, `loc.go` | Loader, four-stage chain, bounded runner, commit-scoped count | ✓ VERIFIED | `reduceEntry`/`fileRule`; `errRunTimeout` + `WithTimeoutCause`; `LOCResult`'s four lists |
| `internal/tui/measuredstate.go`, `live.go`, `buildpage.go` | Measured state, epochs, the single row writer, the output page | ✓ VERIFIED | `locDue`, `measuredRowDue`, `buildPageTruncation` |
| `internal/tui/soak_test.go` | ROBUST-02 instrumented soak | ✓ VERIFIED | PASS 10.20 s at baseline 4/25 this session |
| `test/orphan_test.go`, `test/readonly_test.go`, `test/worktree_root_test.go` | Orphan, read-only and worktree-root proofs | ✓ VERIFIED | all green in the `./test/` run |
| `internal/tui/testdata/*.golden` (20 files) | Frozen frames, four band-free canaries by digest | ✓ VERIFIED | read at 24 rows, exact widths, 0 ESC bytes; the digest table asserts the unmoved ten |
| `README.md` | Config contract + trust statement | ✓ VERIFIED | the "present but unusable" promise holds; W-1 closed as accepted by UAT test 6 |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `recapRootRows` :1043 | the fold or the stack | `recapColumnGeometry` → `recapRootFold` → `joinColumns` | WIRED | one composition site; both branches read the same four section lists |
| `recapRootSections` :1072 | the KPI block's placement | Measured composed first | WIRED | `recapMeasuredPosition` (:1075); G-05-1 named in the comment |
| card lines | `render/box` gating → strip parity and zero-ESC checks | `Profile.Enabled` at every span | WIRED | box.go:107-116; the parity legs and the 0-ESC measurement |
| the shared threshold | `helpBody` and the recap root | `twoColumnWidth = 60` (view.go:83) | WIRED | view.go:385 (`m.width < twoColumnWidth`) and columns.go:63 (`body < twoColumnWidth`). Caveat IN-04: the two surfaces read different measurements that agree only because the recap viewport carries no frame or gutter |
| `measuredFigureRows` :1745 | `measuredRunLine`'s identity line | the returned `at` index | WIRED (caveat WR-01) | the identity is set on the figure's line; `rows[at]` is unguarded (advisory) |
| `recapKey` fall-through | the band's own scroll | `recapMove` false → `vp.Update(msg)` | WIRED | 56ca59a; the walk gates pass at every tier |
| `git.HeadTree` → `blobs.go` | the LOC walk | oids consumed by the batch reader | WIRED | `loc.go` |
| dispatch stamp (HEAD) | the held run result | `TestRunResultStaleOnHeadChange` | WIRED | one comparison, two enforcement sites |
| `configErr` / `err` / `locErr` | the recap frame | `recapConfigError` + `measuredFailureClause` | WIRED | fixed literals; error text never reaches the frame (grep prints `0`) |
| `measured.Load` → `Excluder` | the configured `exclude:` readings | `reduceEntry` → `fileRule.matches` | WIRED | `TestLocREADMEExample` |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| `measuredLocRow` → card | code/comment/blank + shortfall | `git.HeadTree` → `measured.Loc` → `BlobBatch` | Yes | ✓ FLOWING |
| `measuredGitRow` → card | modified/untracked/conflict | `git.Status` → `deriveGitState` | Yes | ✓ FLOWING |
| `measuredRunRow` → card | count / method / age | `measured.Runner` → `Classification` | Yes | ✓ FLOWING |
| `measuredFigureRows` | rendered card lines | the stored row string → `render.Box` | Yes | ✓ FLOWING (geometry only; no clock, no formatting at render) |
| `recapRootFold` / `joinColumns` | joined row pairs | `recapRootSections`' four lists | Yes | ✓ FLOWING |
| `buildPageRows` | retained / dropped / shortened | `Result.Retained`/`DroppedErrors`/`TruncatedLines` | Yes | ✓ FLOWING |
| `recapConfigError` | configuration problem | `measured.Load` refusal | Yes | ✓ FLOWING (was ✗ DISCONNECTED) |
| configured exclude entry | `Excluder` decision | `Config.Exclude` → `reduceEntry` → `Path` | Yes, both readings | ✓ FLOWING (was ✗ for file-shaped entries) |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Build | `go build ./...` | exit 0 | ✓ PASS |
| Vet | `go vet ./internal/...` | clean | ✓ PASS |
| Internal suite (8 packages) | `go test ./internal/... -count=1` | all ok (tui 18.7 s, measured 13.5 s) | ✓ PASS |
| New fold/card/marker gates | `go test ./internal/render/... ./internal/tui/... -run 'TestJoinedFrameIntegrity\|TestRecapFoldBoundary\|…' -count=1` | render ok 0.234 s; tui ok 1.462 s | ✓ PASS |
| Integration / release matrix | `go test ./test/ -count=1` | ok 69.3 s (the known `TestFollowWatcherDeathIsLoud` flake did not reproduce) | ✓ PASS |
| Soak (ROBUST-02) | `go test ./internal/tui/ -run TestSoakLeakFree -count=1 -v` | PASS 10.20 s; "settled baseline: 4 goroutines, 25 descriptors" | ✓ PASS |
| Golden shape | python cell-count over the four band goldens | 24 rows each; max 80/45/80/80 cells; 0 ESC bytes | ✓ PASS |
| Single run dispatch site | `grep -rln 'measured\.Runner\|measured\.NewRunner' internal/tui/ cmd/ \| grep -v _test \| wc -l` | `1` | ✓ PASS |
| No timer refresh | non-comment `time.Tick\|NewTicker\|AfterFunc` over the measured paths | `0` | ✓ PASS |
| No error text in the frame | `grep -v '^//' internal/tui/recap.go \| grep -c '\.Error()'` | `0` | ✓ PASS |
| Guarded plan index | `grep -c 'Phases\[m\.recapPhaseIndex()\]' internal/tui/recap.go` | `0` | ✓ PASS |
| Debt-marker gate | `grep -rn 'TBD\|FIXME\|XXX' internal/ cmd/ test/` | 1 hit, prose in `internal/gsd/roadmap.go:364` (untouched by this phase) | ✓ PASS |

### Probe Execution

| Probe | Command | Result | Status |
| --- | --- | --- | --- |
| — | — | No PLAN/SUMMARY declares a probe; `find scripts -path '*/tests/probe-*.sh'` returns nothing | N/A |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| KPI-02 | 05-02, 05-04, 05-05, 05-09, 05-11, 05-12 | LOC from git-tracked files only, vendor/generated/minified excluded, cached by HEAD sha, off the UI thread | ✓ SATISFIED | Rows 1, 11-14, 21-29, 44-48, 53, 58-62 |
| KPI-04 | 05-01, 05-08, 05-11, 05-12 | Git state (conflicts, modified/untracked counts), auto-refreshed | ✓ SATISFIED | Rows 2, 6-10, 39, 41, 53-55 |
| KPI-05 | 05-03, 05-06, 05-08, 05-10, 05-11, 05-12 | On-demand command: argv, explicit press, non-blocking, timeout + group kill, bounded output, last-run time + method visible | ✓ SATISFIED | Rows 3, 15-20, 30-34, 38-43, 49-52, 55 |
| KPI-06 | 05-05, 05-06, 05-11, 05-12 | Provenance (derived vs measured); measured values display staleness | ✓ SATISFIED | Rows 4, 26-29, 32, 35, 55; caveat UA-01/W-14 for the run row's missing marker |
| ROBUST-02 | 05-07 | No goroutine/fd leaks under soak; watcher still firing | ✓ SATISFIED | Row 5; `TestSoakLeakFree` PASS this session at baseline 4/25 |

**Orphaned requirements:** none. REQUIREMENTS.md maps exactly KPI-02, KPI-04, KPI-05, KPI-06 and
ROBUST-02 to Phase 5, and all twelve plans' `requirements:` fields fall inside that set (05-11 and
05-12 both declare `[KPI-02, KPI-04, KPI-05, KPI-06]`).

**Tracking-text note (Info, orchestrator's to fix):** REQUIREMENTS.md still carries
`- [ ] **ROBUST-02**` and a tracking row reading `Gaps Found` while KPI-02/04/05/06 read
`Complete`/`[x]`. The soak passes and the requirement is satisfied; the checkbox and the tracking row
are stale text, not a gap.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| `internal/tui/recap.go` | 1798-1811 | `rows[at]` written without a `len(rows) == 0` guard | ⚠️ Warning → advisory | WR-01: reachability not constructible through production orderings; the invariant that saves it lives in `syncRecap` |
| `internal/render/box.go` | 80-81 vs 93-98 | The doc claims "Every returned line measures exactly width cells" while the degrade path returns short lines | ℹ️ Info | IN-01: false for widths 1-5; no live caller harmed (`columnWidths` refuses below 60) |
| `internal/tui/columns.go` | 182-192 | `columnPad` duplicates `render.padCells` byte-for-byte | ℹ️ Info | IN-02: one primitive owned twice; no compile error if they drift |
| `internal/tui/recap.go` | 683-688 via box.go:93-98 | Below `boxMinWidth` the degraded card path leaves the marker no prefix to replace | ℹ️ Info | IN-03: reachable only under 6 cells; the selected line re-flows two cells wider |
| `internal/tui/view.go` / `recap.go` | 386 / 1126 | The two-column threshold is read from `m.width` and from `recapPaneWidth()` | ℹ️ Info | IN-04: they agree only while the recap viewport carries no frame or gutter |
| `internal/tui/recap.go` | 1809 / gsd order.go | Run-row identities (`"build"`, `"test"`) share the phase-ID namespace | ℹ️ Info | IN-05: an unparseable ROADMAP heading could collide; local fix |
| `internal/tui/recap.go` | 619, 632-633 | `recapMove` re-resolves `selectedID` on the not-moved path | ℹ️ Info | IN-06: idempotent today, but the no-state-change path writes state |
| `internal/tui/testdata/golden-recap-measured-build-80x24.golden` | 13 | The run card carries no `counted` marker where its siblings do | ⚠️ Warning → accepted | UA-01/W-14: the divergence was accepted by UAT test 7; the two prose statements asserting otherwise are stale |
| `.planning/phases/05-…/05-VALIDATION.md` | 1-10 | Still `status: draft`, seed rows pending | ℹ️ Info | `/gsd-validate-phase 05`'s job (05-07-PLAN:292) |
| `.planning/milestone.lock` | — | Untracked GSD runtime state | ℹ️ Info | Not the tool's write; `TestReadOnly` green |
| — | — | No `TBD`/`FIXME`/`XXX` in any file this phase modified; no `TODO`/`HACK`/`PLACEHOLDER`; no empty-return stubs outside fixtures | — | Debt-marker gate clean |

### Test Quality Audit

| Check | Result |
| --- | --- |
| Disabled / skipped tests | Clean — the only `t.Skip`s are the two legitimate "helper process" guards (`soak_test.go:284`, `runner_test.go:55`) |
| Circular tests | None — the goldens are frozen bytes, not re-derived values, and the canary table pins digests computed over committed files |
| Assertion strength | Strong where it matters: exact-string assertions for the measured lines, digest equality for unmoved frames, cell-exact width assertions, and strip-equality for colour/monochrome parity |
| Frozen-frame drift risk | Mitigated: six regenerated 80x24 frames are deliberately moved; the ten unmoved frames are asserted by sha256 rather than regenerated |

### Human Verification Required

#### 1. UAT re-test of G-05-1 in a real herdr pane

**Test:** Open the recap at >= 60 cells and at 45/30 cells with a warm measured cache; read the KPI surface against the original complaint.
**Expected:** The Measured block leads beside Position, the figures are bordered and accented cards, the root folds at 60 and stacks below, and the design no longer reads as dead text.
**Why human:** This is the UAT's own re-test of the gap it raised, and three clauses were reinterpreted rather than delivered (see the assessment above).

#### 2. Decision — the fold at 60-78 cells (W-10)

**Test:** Resize from 59 to 60 and up through 78; compare the stacked frame with the folded one.
**Expected:** Either the folded frame reads better everywhere over the threshold, or the threshold becomes a floor.
**Why human:** The frame is legal at those widths; whether it reads well is a product call.

#### 3. Decision — Attention at 45x24 (W-11)

**Test:** At 45x24, try to tell from the frame that Attention exists below the band.
**Expected:** Either the absence of an affordance is accepted, or the root gains a footer offset / fold affordance.
**Why human:** Reachability passes; discoverability is visual.

#### 4. Decision — the selected run card's rail (W-13)

**Test:** With a held run, move the cursor onto the run card and look at its left edge.
**Expected:** Either the marker-over-rail treatment is accepted, or the marker composes beside the card and the selected frame is frozen.
**Why human:** No golden freezes a selected run card, so the effect is unfrozen and easy to regress.

#### 5. Decision — the run row's provenance and the two stale prose statements (W-14 / UA-01)

**Test:** Compare the run card line (`build: 3 errors`, golden-recap-measured-build-80x24.golden:13) with the `counted` lead of the loc and git cards.
**Expected:** Either the accepted divergence is written into `measuredMarker`'s doc (:1618-1632) and 05-06-SUMMARY.md:253, or the run card gains the marker.
**Why human:** KPI-06 holds at the band level and the UAT accepted the divergence; what is left is a documentation decision.

#### 6. Decision — folded continuation indent (W-12)

**Test:** At 80 cells read a wrapped bullet in the folded root.
**Expected:** Either ragged continuations are accepted, or continuation lines carry the row's indent.
**Why human:** No must-have names continuation indent.

#### 7. Decision — the latent unguarded index (WR-01)

**Test:** Judge `internal/tui/recap.go:1803-1809`.
**Expected:** Either add the `len(rows) == 0` guard, or record the unreachability argument as the contract.
**Why human:** Unreachable through the traced production orderings today; a code-quality decision.

### Gaps Summary

No gaps. All 62 must-haves across twelve plans are verified in the codebase, the two UAT
gap-closure plans landed their changes, and the whole test corpus (internal suite, integration
suite, soak, goldens) passes in this session.

What remains is genuinely human: the UAT's re-test of G-05-1 — whose three reinterpreted clauses
(painted background, block-digit "big numbers", and the literal "Position on the second row") the
shipped code deliberately does not deliver — and six smaller product/code-quality decisions carried
from the post-gap-closure UI audit and the phase code review. If the UAT accepts the reinterpretations
and the decisions are recorded, this phase is complete; if any is rejected, the phase returns to
`gaps_found` with a focused scope.

---

_Verified: 2026-09-15T21:50:23Z_
_Verifier: Claude (gsd-verifier)_
