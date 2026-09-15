---
phase: 05-measured-kpis-hardening
verified: 2026-09-15T16:47:12Z
status: human_needed
score: 52/52 must-haves verified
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
  - ".planning/phases/05-measured-kpis-hardening/05-CONTEXT.md"
  - ".planning/phases/05-measured-kpis-hardening/05-PATTERNS.md"
  - ".planning/phases/05-measured-kpis-hardening/05-RESEARCH.md"
  - ".planning/phases/05-measured-kpis-hardening/05-REVIEW.md"
  - ".planning/phases/05-measured-kpis-hardening/05-SECURITY.md"
  - ".planning/phases/05-measured-kpis-hardening/05-UI-REVIEW.md"
  - ".planning/phases/05-measured-kpis-hardening/05-VALIDATION.md"
  - ".planning/phases/05-measured-kpis-hardening/deferred-items.md"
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
  - "internal/tui/buildpage.go"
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
  - "test/cli_contract_test.go"
  - "test/harness_test.go"
  - "test/live_tree_test.go"
  - "test/network_test.go"
  - "test/orphan_test.go"
  - "test/readonly_test.go"
  - "test/worktree_root_test.go"
covered_digest: "v1:sha256:5e07898f0e695658e596467662795d18ee56d103c75bdaea33107ccf3f9461f2"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 37/39
  gaps_closed:
    - "A `.efx-next.yaml` the loader refused is stated on the recap, and the report renders beneath it (prior Gap 1 / CR-02)"
    - "A failed git-state refresh and a failed LOC walk are stated on their own rows, with a figure and without one (prior Gap 1 / WR-01)"
    - "The documented `exclude:` contract is honored for file-shaped entries, and the README's own example is a tested example (prior Gap 2 / CR-01)"
    - "A caller-ended run is reported as abandoned rather than as the configured timeout (prior WR-02)"
    - "The plan level's slice index is the value it guarded (prior WR-03)"
    - "Result.TruncatedLines reaches the run's output page (prior WR-04)"
  gaps_remaining: []
  regressions: []
human_verification:
  - test: "In a real herdr pane at 45 and 30 columns, open the recap with a warm measured cache and read the Measured section's lines."
    expected: "The wrapped figure, its `counted` provenance marker, its age and its omissions clause read well rather than merely fitting — including the mid-word breaks the character-based wrap produces (`unr`/`esolved`)."
    why_human: "The frozen bytes prove presence, marking and wrap-not-truncate; whether a person reads it well is a product call (05-05 D6 / A-05-12; 05-VALIDATION.md manual-only table; UA-02 in deferred-items.md)."
  - test: "Press the build key, let the command run, open the output page, and read the outcome line, the retained diagnostics and the two closing notices at 45 cells."
    expected: "The bounded head, the omission notice, the shortened-lines notice and the classification wording are self-describing in a herdr pane."
    why_human: "Wording and register are product judgment (05-06 D8 / A-05-14, 05-VALIDATION.md manual-only table)."
  - test: "Read the Measured section's row order and the one-band register on the recap root."
    expected: "git state first, the remaining measured lines after it, in the order their plans add them, reads as the intended register."
    why_human: "The order is asserted by TestRecapMeasuredPosition, but whether one band is enough for this state is the UAT's call (05-01 K7 / A-05-02)."
  - test: "Read the run row's register at 45 cells when the count is non-zero."
    expected: "The register the line takes on a non-zero count is the one the reader wants."
    why_human: "The frame gate proves it fits; it cannot say whether the register is right (05-06 D8)."
  - test: "Scroll the recap root at 45x24 and drive the cursor past the wrap to reach the measured rows."
    expected: "The measured rows are reachable by keyboard at the narrow tier."
    why_human: "Registered in .planning/WINDOWS.md as entry #36 ('THE GIT ROW IS UNREACHABLE AT 45x24... Phase 5 UAT call', open) — restated for UAT continuity, deliberately not charged as a new finding."
  - test: "Decision: read README.md:64-68 against internal/measured/exclude.go:478-507 and decide whether the `exclude` paragraph is complete as shipped."
    expected: "Either the paragraph gains the two missing clauses — every entry is also read as a directory name at any depth, and a `*` with nothing behind it (`*`, `dir/*`) names nothing — or the omission is accepted as intended."
    why_human: "The code honors every shape the paragraph states; what is missing is a reading the code also applies (silent over-exclusion for `exclude: [\"vendor\"]`) and a degenerate spelling the paragraph implies works and does not. Wording/policy call, not a code fix (Warning W-1)."
  - test: "Decision: compare the run row's frozen line (`  build: 3 errors · generic · 2 minutes ago`, golden-recap-measured-build-80x24.golden:22) with its two siblings' `counted` prefix."
    expected: "Either the run row leads with `measuredMarker`, as measuredMarker's own doc requires ('The mark sits on each measured line'), or the divergence is recorded as a decision."
    why_human: "KPI-06's provenance rule is satisfied at the band level (the row is under the `Measured` heading and carries its method and age), but 05-06-SUMMARY.md:253 claims 'the run's own figure carries the same provenance marker' and it does not. Product call (UA-01 in deferred-items.md)."
  - test: "Decision: judge the runner's non-zero-exit race (05-REVIEW.md WR-02, internal/measured/runner.go:305-336)."
    expected: "Either the process's own ending is discriminated before the cause arms (ExitCode() >= 0 ⇒ a result whatever the context did), or the narrow window is accepted as documented behaviour."
    why_human: "A command that exits non-zero in the window before context.Cause is read is reported as `timed out` or as abandoned. The window is narrow and no in-tree caller passes a deadline today (measuredCtx is WithCancel), so this is a latent correctness call rather than a reached defect (Warning W-2)."
gaps: []
---

# Phase 5: Measured KPIs & Hardening Verification Report

**Phase Goal:** The dashboard's measured values — lines of code, git state, build/test errors — are trustworthy and clearly sourced, and the tool survives long-running real use without leaking, hanging, or corrupting the terminal.
**Verified:** 2026-09-15T16:47:12Z
**Status:** human_needed
**Re-verification:** Yes — after the gap-closure round (05-08, 05-09, 05-10)

## Re-verification Summary

The prior report (`05-VERIFICATION.md`, 37/39, gaps_found) named two gaps and four warnings. Every
one of them was re-tested here from the code, not from the summaries.

| Prior finding | Disposition this run | Evidence |
| --- | --- | --- |
| Gap 1 — `configErr`/`err`/`locErr` written and never stated (CR-02 + WR-01) | **CLOSED** | `recapConfigError` (recap.go:73) is prepended in `recapBody` above *every* body state (recap.go:737-744), and each measured row carries `measuredFailureClause` (recap.go:1670) — appended to a retained figure, or as a figure-less row via `measuredRowDue` (live.go:135). Both `measuredGitMsg`/`measuredLocMsg` failure arms recompose and rebuild the body (model.go:779-781, 822-824). The malformed case is driven from a real refused file and asserted on the rendered frame (keys_test.go:248-284); `TestNoConfigNoFeature` (4 subtests) and `TestMeasuredEpochGuard` (4 subtests) pass this run. |
| Gap 2 — file-shaped `exclude:` entries can never match (CR-01) | **CLOSED** | `reduceEntry` (exclude.go:334) reads every entry both ways; `fileRule.matches` + `anchors` (exclude.go:397, :422) implement the anchored file reading; `Path` tries it as a fourth stage (exclude.go:500-504), additive after `e.configured` (exclude.go:494-498) so no previously-excluded path changes its reported rule. `TestExcludeChain` (17 subtests), `TestLocExclusions` (8), and `TestLocREADMEExample` all pass. |
| WR-02 — caller's deadline reported as `TimedOut` | **CLOSED** | `errRunTimeout` sentinel + `context.WithTimeoutCause` (runner.go:52, :238); the outcome switch decides on `context.Cause` (runner.go:303-336); only the sentinel arm sets `TimedOut`, the abandoned arm returns the caller's cause with the zero Result. `TestRunnerCallersDeadlineIsNotTheRunnersTimeout` and `TestRunnerCallersCancellationIsNotTheRunnersTimeout` pass (0.50 s each); `TestRunnerTimeoutKillsGroup` still passes unchanged. |
| WR-03 — `Phases[-1]` latent panic in `recapRows` | **CLOSED** | The plan arm resolves `pi := m.recapPhaseIndex()` once, guards it, and indexes `Phases[pi]` (recap.go:790-794). The gate `grep -c 'Phases\[m\.recapPhaseIndex()\]' internal/tui/recap.go` prints `0`; `TestRecapPlanPageFallsBack` (3 subtests) passes. |
| WR-04 — `Result.TruncatedLines` never stated | **CLOSED** | `buildPageRows` composes `buildPageTruncation(r.res.TruncatedLines)` above the omission notice (buildpage.go:77-78, :145), the count taken from the result rather than recomputed. `TestBuildOutputPage`'s truncation subtest passes. |

**Regressions:** none found. The 37 previously-verified rows were regression-checked (existence,
key-file reads, the full `./internal/...` suite green, the 20 committed goldens byte-exact by test).
Two new non-blocking warnings were raised (W-1, W-2 below) and one pre-existing flake was
reproduced (INFO-1); none of them falsifies a must-have.

## Goal Achievement

### Observable Truths

Rows 1-37 carry the prior report's truth set, regression-checked. Rows 38-43 are 05-08's truths
(prior row 38, the refused-configuration behaviour, folded in as its first), rows 44-48 are 05-09's
(row 39 folds in as its first), rows 49-52 are 05-10's.

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | (SC1) Lines of code from git-tracked files only, vendor/generated/minified excluded, cached by HEAD sha, off the UI thread (KPI-02) | ✓ VERIFIED | `git.HeadTree` streams `ls-tree -r -z` at a commit (head_tree.go:43); `measured.Loc` counts blobs via one `cat-file --batch` (loc.go:218, :248); `locDue(head)` is the cache; `TestMeasuredNeverBlocksUpdate`, `TestLocDeterminism`, `TestLocExclusions` pass |
| 2 | (SC2) Git state — conflicts, modified/untracked counts — refreshed automatically (KPI-04) | ✓ VERIFIED | `git.Status` under `GIT_OPTIONAL_LOCKS=0`; refresh triggers are entry / the HEAD fingerprint gate / `r`, never a timer (clock gate prints `0`); `TestStatusCounts`, `TestGitStateRefreshTriggers` pass |
| 3 | (SC3) Build/test count only on explicit key press, non-blocking, timeout + process-group kill on quit, bounded output, visible last-run time and classification method (KPI-05) | ✓ VERIFIED | One dispatch site (recap.go:329/:331), runner named in exactly one non-test file (`TestMeasuredRunSingleEntry` gate), `Setpgid` + `kill(-pid, SIGKILL)` + `WaitDelay` (runner.go:245-258); frozen line `build: 3 errors · generic · 2 minutes ago` |
| 4 | (SC4) Every KPI visibly sourced as derived or measured; measured values display staleness (KPI-06) | ✓ VERIFIED | `counted` per loc/git row; ages ride the label tick (`TestRecapRenderIsClockFree`, `TestLabelTick`); staleness has two causes — age (`measuredStaleAfter = 5 * time.Minute`, recap.go:1543) and a moved HEAD (`TestRunResultStaleOnHeadChange`). Caveat recorded as W-1: the run row carries no `counted` mark (see Warnings) |
| 5 | (SC5) Soak: repeated commits, checkouts and command runs leave goroutine and fd counts stable, watcher still firing (ROBUST-02) | ✓ VERIFIED | `TestSoakLeakFree` re-run this session: PASS 10.59 s, "settled baseline: 4 goroutines, 25 descriptors", `soakDescriptorSlack = 0` |
| 6 | (05-01) The Measured section's first line carries modified, untracked and conflict counts | ✓ VERIFIED | golden-recap-measured-80x24.golden:21 read verbatim; `measuredGitRow` |
| 7 | (05-01) Counts follow D-11 exactly (dedup by path, a directory counts once, conflicts = the unmerged set) | ✓ VERIFIED | `parseStatus`/`deriveGitState`; `TestStatusCounts` |
| 8 | (05-01) The section occupies the root's reserved position as rows in the existing row grammar | ✓ VERIFIED | `recapRows`/`TestRecapMeasuredPosition`; superseded-selectability resolved by 05-06's Enter pages |
| 9 | (05-01) Counts re-derived on a git event, on entering the recap and on `r` — never a timer | ✓ VERIFIED | `TestGitStateRefreshTriggers`; non-comment timer scan over the measured files prints `0` |
| 10 | (05-01) A linked worktree shows the linked worktree's counts | ✓ VERIFIED | `git.WorktreeRoot` at main.go:117/:285 and measuredstate.go:595; `test/worktree_root_test.go` |
| 11 | (05-02) The tracked-file set is enumerated at a named commit, without reading the index | ✓ VERIFIED | `HeadTree` commit-scoped `ls-tree -r -z` (head_tree.go) |
| 12 | (05-02) File contents read by object id in one long-lived subprocess; non-text bytes cannot desynchronize the stream | ✓ VERIFIED | `BlobBatch` size-delimited framing; `TestBlobBatch` |
| 13 | (05-02) A blob absent at the commit is an absence, not a stream corruption | ✓ VERIFIED | `ErrObjectMissing` consumes nothing; `TestBlobBatch` miss case |
| 14 | (05-02) Exactly one new direct dependency; build succeeds with downloads disabled | ✓ VERIFIED | gocloc in go.mod; offline build below; `TestBinaryHasNoNetworkDeps` |
| 15 | (05-03) Build/test commands declared as argv lists that never pass through a shell | ✓ VERIFIED | `config.go` argv parsing; `exec.CommandContext` with no sh; `TestConfigLoad` |
| 16 | (05-03) Absent configuration reported as an absence, distinct from a malformed one | ✓ VERIFIED | Three sentinels over one typed `*ConfigError`; `TestConfigLoad` (15 subtests). The caller's use of the malformed branch is now row 38 |
| 17 | (05-03) A long-running command is killed by its timeout, with its process group | ✓ VERIFIED | `TestRunnerTimeoutKillsGroup` PASS this run (1.00 s) |
| 18 | (05-03) A command abandoned because the user quit does not outlive the program | ✓ VERIFIED | `TestRunnerNoOrphanOnClose`, `TestMeasuredRunCancelledOnClose`, `test/orphan_test.go` |
| 19 | (05-03) The run is classified as it streams; only the first N accepted lines retained, N one constant | ✓ VERIFIED | `RetainedErrorLines = 200` declared once; `TestRunnerCountsADiagnosticAfterLongOutput`, `TestRunnerRetainsAtMostTheBound` |
| 20 | (05-03) The default rule and a user rule classify into the same shape and are deduplicated | ✓ VERIFIED | `TestClassifyRules` |
| 21 | (05-04) The figure counts a commit's blobs, never the working tree | ✓ VERIFIED | `TestLocExclusions` uncommitted-edit case; loc.go reads only via `BlobBatch` |
| 22 | (05-04) Vendored, minified, protobuf-generated and content-declared generated files are excluded, visibly as a rule | ✓ VERIFIED | `DefaultExcludeDirs` + `DefaultExcludeSuffixes` + content markers; `TestExcludeChain`, `TestExcludeRulesAreStated` |
| 23 | (05-04) The figure is three numbers — code, comment, blank | ✓ VERIFIED | golden-recap-measured-80x24.golden:19 read verbatim |
| 24 | (05-04) A file not counted completely is reported as excluded-and-why, never folded into the total | ✓ VERIFIED | `LOCResult`'s four lists; `recapLocShortfall` renders `left out:` |
| 25 | (05-04) A file whose language cannot be resolved is reported as such, not counted as zero | ✓ VERIFIED | `Unresolved` list; `TestLanguageFor`, `TestLocFailures` |
| 26 | (05-05) LOC shown as three figures with their measured instant; recomputed on commit change, not on an edit | ✓ VERIFIED | `locDue` gated on commit (measuredstate.go:447-448); `TestMeasuredLocDispatch` |
| 27 | (05-05) A reader can tell a measured figure from a derived one on the figure's own line | ✓ VERIFIED | `measuredMarker = "counted"` (recap.go:1494); `TestProvenanceMarkers` (loc + git) |
| 28 | (05-05) An old measured figure says so, and saying so changes no other byte | ✓ VERIFIED | `TestRecapRenderIsClockFree` (two renders byte-identical); `TestGoldenRecapStale` |
| 29 | (05-05) A measurement that could not be completed says what it left out, on the figure's line | ✓ VERIFIED | `recapLocShortfall` (`1 excluded, 1 unresolved` in the golden) |
| 30 | (05-06) No configuration: no binding, no overlay entry, no section line | ✓ VERIFIED | `TestNoConfigNoFeature/no_configuration_file_leaves_no_trace` PASS this run |
| 31 | (05-06) With a configuration: bindings exist and pressing one runs the user's argv and nothing else | ✓ VERIFIED | `TestBuildKey`; single-dispatch-site gate |
| 32 | (05-06) The measured line states count, method and age on the one line | ✓ VERIFIED | golden line 22; `TestMeasuredLineShape` (exact-string assertion) |
| 33 | (05-06) Retained diagnostics readable on the page, with the number that did not fit stated | ✓ VERIFIED | golden-buildoutput-80x24.golden read verbatim; `TestBuildOutputPage` |
| 34 | (05-06) A user can find what code the tool will execute, in the overlay | ✓ VERIFIED | `helpConfigLine`; `TestConfigDisclosure` |
| 35 | (05-06) A result taken at a commit since left is marked no longer current; the arriving commit re-runs nothing | ✓ VERIFIED | `TestRunResultStaleOnHeadChange` (marker + unchanged epoch in one test) |
| 36 | (05-07) Quitting while a command runs leaves no process behind; many runs leave no accumulation | ✓ VERIFIED | `test/orphan_test.go` both tests |
| 37 | (05-07) Still no writes to the repository or .planning, including the traversals and a command run | ✓ VERIFIED | `test/readonly_test.go` measured and command-run rounds (readonly_test.go:265-317) |
| 38 | (05-08) A `.efx-next.yaml` the loader refused is stated on the recap in one fixed line naming the file and the consequence, and the report still renders beneath it | ✓ VERIFIED | `recapConfigError` (recap.go:73) prepended in `recapBody` above every state including `!valid` (recap.go:737-744); keys_test.go:248-284 drives a real refused file and asserts both the statement and `RecapHeadingPhases` beneath it |
| 39 | (05-08) A git-state refresh that failed is stated on the git row; the row keeps its counts and their age and adds the failure | ✓ VERIFIED | `measuredGitRow` appends `measuredFailureClause` (recap.go:1696, :1725-1728); measuredstate_test.go:270 asserts `refresh failed` + `3 modified` + `1 untracked` + `2 minutes ago` together |
| 40 | (05-08) A walk that failed is stated on the loc row on exactly those terms | ✓ VERIFIED | `measuredLocRow` (recap.go:1631, :1652-1654); measuredstate_test.go:553 asserts the clause beside `left out:` and the age |
| 41 | (05-08) A first refresh that fails still says so, on a row that carries no figure and claims no age | ✓ VERIFIED | `measuredRowDue(measured, err) = measured \|\| err != nil` (live.go:135) + the `!haveGit`/`!haveLoc` arms (recap.go:1632-1642, :1697-1710); the systematic case is real — `deriveLoc` re-loads the configuration and returns its error, so every walk fails when the file is refused (measuredstate.go:639-642) |
| 42 | (05-08) A later success clears the statement | ✓ VERIFIED | `err = nil` / `locErr = nil` on the success arms (model.go:790, :838) plus the recompose; `TestMeasuredEpochGuard/a_later_success_clears_the_retained_failure` PASS |
| 43 | (05-08) Neither the loader's message nor a traversal's error text ever reaches the frame | ✓ VERIFIED | Both statements are fixed literals read for presence only; `grep -v '^//' internal/tui/recap.go \| grep -c '\.Error()'` prints `0`; the planted-sentinel subtest asserts the sentinel's absence from the frame |
| 44 | (05-09) An `exclude:` entry naming a file is honoured (`*.pb.go` leaves protobuf files out; `main.go` leaves files called `main.go` out) | ✓ VERIFIED | `fileRule` + `anchors` + `Path`'s fourth stage (exclude.go:397, :422, :500-504); `TestExcludeChain` subtests for the `*`-leading, exact-name and path-qualified forms PASS; the configured cases use `.gen.go` so the built-in suffix cannot mask the configured rule |
| 45 | (05-09) The entry the user wrote is the rule `LOCResult.Excluded` carries for every path it kept out | ✓ VERIFIED | `fileRule.name = name` (exclude.go:348) and `pattern.name` for both readings; `TestLocExclusions/a_file_the_user's_own_entry_names...` PASS |
| 46 | (05-09) Every path the chain excludes today is still excluded, and reports the rule it reports today | ✓ VERIFIED | The file reading is a fourth stage *after* `e.configured`; `TestExcludeChain/a_configured_entry_is_outranked_by_the_built-in_rule_that_also_matches` and `the_first_rule_to_match_is_the_one_reported` PASS |
| 47 | (05-09) The contract the README states is the contract the code keeps, in both readings, and the README's own example is the tested example | ✓ VERIFIED | `TestLocREADMEExample` loads `exclude: ["vendor/", "*.pb.go"]` from a real `.efx-next.yaml` and walks a real commit PASS. Caveat recorded as W-1: the paragraph omits the any-entry-as-directory reading and the empty-wildcard guard |
| 48 | (05-09) An entry that names nothing — including a bare `*` — stays a no-op rather than silently measuring nothing | ✓ VERIFIED | The three guards in `reduceEntry` (exclude.go:338-345, :350-353); `TestExcludeChain/a_degenerate_entry_keeps_no_file_reading...` PASS |
| 49 | (05-10) A run abandoned because the caller's own context ended is reported as abandoned, not as a timeout | ✓ VERIFIED | `context.Cause` + `errRunTimeout` sentinel (runner.go:238, :303-323); both caller tests PASS (0.50 s each), each asserting the error unwraps to the caller's cause, `TimedOut` false, the zero Result, and the process group gone |
| 50 | (05-10) A run the configured bound stopped is still reported as stopped by the bound, with its classification | ✓ VERIFIED | `TestRunnerTimeoutKillsGroup` PASS unchanged this run |
| 51 | (05-10) The plan page resolves its phase once and falls back to the root when its subject has left | ✓ VERIFIED | recap.go:790-794; gate `grep -c 'Phases\[m\.recapPhaseIndex()\]'` prints `0`; `TestRecapPlanPageFallsBack` (3 subtests) PASS |
| 52 | (05-10) A run whose reader had to cut a line says so on the run's page, with the run's own count | ✓ VERIFIED | `buildPageTruncation` reads `r.res.TruncatedLines` (buildpage.go:77-78, :145); the test plants 3 cut against 2 retained so a recomputed figure would state 2 |

**Score:** 52/52 truths verified (0 present, behavior-unverified)

Every behavior-dependent truth carries a named test that exercises the transition or invariant and
passed in this session: the epoch guards (9, 42), blob-batch framing (12-13), timeout/group-kill and
cancellation (17-18, 49-50), streaming classification (19), the soak's return-to-baseline (5), the
HEAD-stamp invalidation (35), the abandoned-vs-timed-out cause (49) and the read-only rounds (37).

### Warnings (non-blocking, human decision requested)

**W-1 — the rewritten `exclude` paragraph is incomplete in two places (README.md:64-68).** Confirmed
independently, and matching 05-REVIEW.md's WR-01 and IN-03. The code applies **four** readings
(exclude.go:478-507): built-in directories, built-in suffixes, every configured entry as a directory
run at any depth, then every configured entry as a file rule. The paragraph states three shapes and
reads as a file-only grammar, so `exclude: ["vendor"]` (no trailing slash) excludes the whole `vendor`
tree at any depth while the paragraph says it names a directory-less file — over-exclusion that no
clause in the figure discloses. Separately, "an entry whose last component begins with `*` names files
whose name ends with the text after the `*`" implies `dir/*` names everything under `dir`, while
`reduceEntry`'s empty-suffix guard (exclude.go:350-353) makes it name nothing. The second case is the
safe direction and documented in code (T-05-47), and nothing the README advertises fails to happen, so
this does not fail truth 47 — but the paragraph is less accurate than the one it replaced
("anything else matches path components or globs" covered the directory reading).

**W-2 — a completed non-zero exit racing the bound is reported as `timed out` (runner.go:305-336).**
Confirmed by reading the switch, matching 05-REVIEW.md's WR-02. The first arm is `waitErr == nil`;
a process that exits non-zero at the instant `r.timeout` elapses yields an `*exec.ExitError` with a
live `errRunTimeout` cause, so the second arm sets `TimedOut` for a run that had finished, and the
caller-cancel arm discards a Result that describes a completed run. The window is the interval between
the process exiting and `context.Cause` being read; it is the same window 05-10 repaired from the other
side. No in-tree caller passes a deadline today (`measuredCtx` is `WithCancel`), so nothing reachable is
misreported, and the two truth-49 directions are asserted from both sides and hold.

### Deferred Items

None. Phase 5 is the milestone's last phase (ROADMAP.md lists no phase 6), so Step 9b found no later
phase to defer to.

`.planning/WINDOWS.md` entry #36 (the git row unreachable at 45x24) is an **open, deliberately-deferred
Phase 5 UAT call** and is carried into human verification above rather than charged as a gap.
`deferred-items.md`'s UA-01 (run-row marker), UA-02 (character-based wrap), IN-01 (`cap` shadowing) and
IN-02 (symlinks/gitlinks unrecorded) remain out of scope by the phase's own disposition; UA-01 and UA-02
are surfaced as human decisions.

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `internal/git/status.go` | Worktree root + read-only status traversal | ✓ VERIFIED | 160 lines; `GIT_OPTIONAL_LOCKS=0`; `TestStatusCounts` |
| `internal/git/head_tree.go` | Commit-scoped tracked-file enumeration | ✓ VERIFIED | 95 lines; `ls-tree -r -z`, first-tab split |
| `internal/git/blobs.go` | One long-lived `cat-file --batch` reader | ✓ VERIFIED | 153 lines; size-delimited; `ErrObjectMissing` |
| `internal/measured/config.go` | `.efx-next.yaml` loader, argv-only, three sentinels | ✓ VERIFIED | 387 lines; `TestConfigLoad` |
| `internal/measured/exclude.go` | Four-stage exclusion chain (built-in dirs, built-in suffixes, configured dirs, configured files) | ✓ VERIFIED | 550+ lines; `reduceEntry`/`splitComponents`/`fileRule.matches`/`anchors`; the configured-file stage is the Gap-2 repair |
| `internal/measured/runner.go` | Bounded, group-killed, cause-discriminating runner | ✓ VERIFIED | `errRunTimeout` + `WithTimeoutCause` + the cause switch |
| `internal/measured/loc.go` | Commit-scoped count with full shortfall record | ✓ VERIFIED | `LOCResult` four lists; `TestLocExclusions`, `TestLocFailures` |
| `internal/tui/measuredstate.go` | Measured state, two epochs, dispatch and acceptance | ✓ VERIFIED | 640+ lines; `locDue`, `startMeasuredRun`, `measuredRowDue` |
| `internal/tui/recap.go` | The measured band, the failure statements, the failure-clause composer | ✓ VERIFIED | `recapConfigError`:73, `recapBody`:737, `measuredFailureClause`:1670, the row composers:1629/:1693 |
| `internal/tui/buildpage.go` | Output page with both closing notices | ✓ VERIFIED | `buildPageTruncation`:145 (WR-04's reader) + `buildPageOmission`:123 |
| `internal/tui/live.go` | The single writer of the measured row pair | ✓ VERIFIED | `refreshMeasuredAges`:107, `measuredRowDue`:135 |
| `internal/tui/soak_test.go` | ROBUST-02 instrumented soak | ✓ VERIFIED | `TestSoakLeakFree` PASS 10.59 s at baseline 4/25 |
| `test/orphan_test.go`, `test/readonly_test.go` | Orphan and read-only proofs | ✓ VERIFIED | Both suites' legs pass; read-only extended with the measured and command-run rounds |
| `internal/tui/testdata/golden-recap-measured-80x24.golden` | Frozen measured section | ✓ VERIFIED | 24 lines, read verbatim this run |
| `README.md` | Config contract + trust statement | ✓ VERIFIED (content warning W-1) | The "present but unusable" promise at :70-74 is now true of the code; :64-68 is W-1 |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `cmd/efx-next/main.go` | `git.WorktreeRoot` → `tui.Options.ProjectRoot` | root resolution | WIRED | main.go:117, :285; measuredstate.go:595 |
| `measured.Load` refusal | `measured.configErr` → `recapBody` | `recapConfigError` prepend | **WIRED** (was NOT_WIRED) | recap.go:739-742, above every body state |
| `measuredGitMsg`/`measuredLocMsg` failure arm | `refreshMeasuredAges` → the row strings → `syncBody` | the same composer as the success arms | **WIRED** (was NOT_WIRED) | model.go:779-781, :822-824 |
| `exclude:` list | `Excluder.files` → `Path` decision → `LOCResult.Excluded` | `reduceEntry` → `fileRule.matches` | **WIRED** (was PARTIAL) | exclude.go:225-233, :397, :500-504 |
| `Result.TruncatedLines` | `buildPageRows` → the page's closing notice | `buildPageTruncation` | **WIRED** (was unwired) | buildpage.go:77-78, :145 |
| `context.Cause(runCtx)` | the reported cause and `TimedOut` | `errRunTimeout` sentinel | WIRED | runner.go:238, :303-323 |
| `recapPhaseIndex()` | `Phases[pi]` | the one guarded resolution | WIRED | recap.go:790-794; gate prints `0` |
| `model.go` Update | `measuredGitMsg{gen}` → epoch guard | `TestMeasuredEpochGuard` | WIRED | guard is the first line of all three measured arms (model.go:761, :806, :852) |
| `head_tree.go` | `blobs.go` | oids consumed by the batch reader | WIRED | loc.go:218, :248 |
| `go.mod` | `test/network_test.go` | build-check test | WIRED | `TestBinaryHasNoNetworkDeps` |
| `Classification.Method` | the measured line | golden line 22 | WIRED | `generic` rendered where the count is |
| dispatch stamp (HEAD) | held run result | `TestRunResultStaleOnHeadChange` | WIRED | one comparison, two enforcement sites |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| `measuredGitRow` | modified/untracked/conflict counts | `git.Status` → `deriveGitState` | Yes | ✓ FLOWING |
| `measuredLocRow` | code/comment/blank + shortfall | `git.HeadTree` → `measured.Loc` | Yes | ✓ FLOWING |
| `measuredRunRow` | count/method/age | `measured.Runner` → `Classification` | Yes | ✓ FLOWING |
| `buildPageRows` | retained lines, dropped count, shortened count | `Result.Retained`/`DroppedErrors`/`TruncatedLines` | Yes | ✓ FLOWING (TruncatedLines now terminates in a renderer) |
| `gitRow`/`locRow`/`buildRow` ages | instants | `Measurement.At` → label tick | Yes | ✓ FLOWING |
| configuration problem | `configErr` | `measured.Load` refusal → `recapConfigError` | Yes | ✓ FLOWING (was ✗ DISCONNECTED) |
| configured exclude entry | `Excluder` decision | `Config.Exclude` → `reduceEntry` → `Path` | Yes, both readings | ✓ FLOWING (was ✗ for file-shaped entries) |
| git/loc refresh failure | `measured.err`/`locErr` | the failure arms → `measuredFailureClause` | Yes | ✓ FLOWING (was ✗ DISCONNECTED) |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Build | `go build ./...` | exit 0 | ✓ PASS |
| Vet | `go vet ./...` | clean | ✓ PASS |
| Internal suite (8 packages) | `go test ./internal/... -count=1` | all ok (18.4 s for `internal/tui`) | ✓ PASS |
| Exclude chain + README example | `go test ./internal/measured/ -run 'TestExcludeChain\|TestLocREADMEExample\|TestLocExclusions' -count=1 -v` | 17 + 1 + 8 subtests PASS | ✓ PASS |
| Both deadline causes | `go test ./internal/measured/ -run 'TestRunnerCallers' -count=1 -v` | PASS 0.50 s each; `TestRunnerTimeoutKillsGroup` PASS | ✓ PASS |
| Failure statements on the frame | `go test ./internal/tui/ -run 'TestNoConfigNoFeature\|TestMeasuredEpochGuard' -count=1 -v` | 4 + 4 subtests PASS | ✓ PASS |
| Soak (ROBUST-02) | `go test ./internal/tui/ -run TestSoakLeakFree -count=1 -v` | PASS 10.59 s; "settled baseline: 4 goroutines, 25 descriptors" | ✓ PASS |
| Release matrix | `go test ./test/ -count=1` | FAIL 74.9 s — `TestFollowWatcherDeathIsLoud` only (see INFO-1) | ⚠️ known flake |
| Known flake in isolation | `go test ./test/ -run TestFollowWatcherDeathIsLoud -count=1` | PASS 0.79 s | ✓ PASS |
| No timer refresh | non-comment `time.Tick\|NewTicker\|AfterFunc` over the measured paths | `0` | ✓ PASS |
| Single run dispatch site | `grep -rln 'measured\.Runner\|measured\.NewRunner' internal/tui/ cmd/ \| grep -v _test \| wc -l` | `1` | ✓ PASS |
| No error text in the frame | `grep -v '^//' internal/tui/recap.go \| grep -c '\.Error()'` | `0` | ✓ PASS |
| Guarded plan index | `grep -c 'Phases\[m\.recapPhaseIndex()\]' internal/tui/recap.go` | `0` | ✓ PASS |
| Golden frames byte-exact | 20 files under `internal/tui/testdata/` | asserted byte-for-byte by the golden tests, which pass | ✓ PASS |
| Debt-marker gate | `grep -rn 'TBD\|FIXME\|XXX'` over the phase's production files | none (the only `TBD` in the tree is prose in `internal/gsd/roadmap.go:364`, untouched) | ✓ PASS |

**INFO-1 — pre-existing flake, not a phase defect.** `TestFollowWatcherDeathIsLoud`
(`test/follow_integration_test.go:566`) failed at 3.21 s under full-suite load (its output window is
3 s) and passed at 0.79 s in isolation. It is Phase 1's `--follow` timing test, recorded as flaky in
`02-`/`03-`/`04-05-deferred-items.md` and again in this phase's own `deferred-items.md`; `git diff`
confirms no file under `test/` was touched by the gap-closure delta.

### Probe Execution

| Probe | Command | Result | Status |
| --- | --- | --- | --- |
| — | — | No PLAN/SUMMARY declares a probe; `find scripts -path '*/tests/probe-*.sh'` returns nothing | N/A |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| KPI-02 | 05-02, 05-04, 05-05, 05-09 | LOC from git-tracked files only, vendor/generated/minified excluded, cached by HEAD sha, off the UI thread | ✓ SATISFIED | Rows 1, 11-14, 21-29, 44-48; the configured-entry reading the prior round found missing is now implemented and tested end to end |
| KPI-04 | 05-01, 05-08 | Git state (conflicts, modified/untracked counts), auto-refreshed | ✓ SATISFIED | Rows 2, 6-10, 39; row 41's figure-less failure row is the state the prior round lacked |
| KPI-05 | 05-03, 05-06, 05-08, 05-10 | On-demand command: argv, explicit press, non-blocking, timeout + group kill, bounded output, last-run time + method visible | ✓ SATISFIED | Rows 3, 15-20, 30-34, 38-43, 49-52; the D1 sub-claim "a configuration that exists and cannot be read is stated" is now implemented |
| KPI-06 | 05-05, 05-06 | Provenance (derived vs measured); measured values display staleness | ✓ SATISFIED | Rows 4, 26-29, 32, 35; caveat W-1 recorded for the run row's marker |
| ROBUST-02 | 05-07 | No goroutine/fd leaks under soak; watcher still firing | ✓ SATISFIED | Row 5; `TestSoakLeakFree` PASS this session at baseline 4/25; orphan and read-only rounds green |

**Orphaned requirements:** none — REQUIREMENTS.md maps exactly KPI-02, KPI-04, KPI-05, KPI-06 and
ROBUST-02 to Phase 5, and every one of the ten plans' `requirements:` fields falls inside that set.
The v2 IDs are out of scope by design. (REQUIREMENTS.md's own status column still reads
`KPI-06 = Gaps Found` / `ROBUST-02 = Gaps Found`; that tracking text predates this run and is the
orchestrator's to update.)

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| `.planning/phases/05-measured-kpis-hardening/05-VALIDATION.md` | 1-10 | Still `status: draft`, seed rows pending | ℹ️ Info | Task-level rows are `/gsd-validate-phase 05`'s job (05-07-PLAN:292) |
| `.planning/milestone.lock` | — | Untracked GSD runtime state | ℹ️ Info | Not the tool's write; `TestReadOnly` green; not charged |
| `README.md` | 64-68 | The `exclude` paragraph states three shapes while the chain applies four, and implies `dir/*` names files | ⚠️ Warning | W-1: silent over-exclusion for a directory-shaped entry; one sentence's fix |
| `internal/measured/runner.go` | 305-336 | The cause arms precede the process's own ending, so a non-zero exit racing the bound reports `timed out` | ⚠️ Warning | W-2: latent, nothing reachable misreported today |
| `internal/tui/recap.go` | 1764 | The run row carries no `counted` marker where its two siblings do | ⚠️ Warning | UA-01, already on `deferred-items.md`; contradicts `05-06-SUMMARY.md:253` |
| `internal/tui/recap.go` | 818-830 | `recapPlanIndex` re-runs `recapPhaseIndex`, so the phase is resolved twice | ℹ️ Info | 05-REVIEW IN-04; nothing mutates between the calls; the guarded `pi` is still what indexes |
| `internal/tui/recap.go` | 1719-1728 / 1643-1654 | The `refresh failed` clause sits before the age on the git row and after it on the loc row | ℹ️ Info | 05-REVIEW IN-01; presence is asserted, order is not |
| — | — | No `TBD`/`FIXME`/`XXX`, no `TODO`/`HACK`/`PLACEHOLDER`, no empty-return stubs outside fixtures | — | Debt-marker gate clean |
| `internal/measured/loc.go` | 157 | `hasOverlongLine`'s `cap` parameter shadows the builtin | ℹ️ Info | Pre-existing; `deferred-items.md` IN-01 |

### Human Verification Required

#### 1. The Measured section at 45/30 columns in a real herdr pane

**Test:** Open the recap with a warm measured cache in a real narrow pane and read the measured lines.
**Expected:** The wrapped figure, its `counted` marker, its age and its omissions clause read well rather than merely fitting.
**Why human:** The frozen bytes prove presence, marking and wrap-not-truncate; legibility is a product call (05-05 D6 / A-05-12). UA-02 records that the character-based wrap breaks mid-word (`unr`/`esolved` in the frozen frame).

#### 2. The build-output page's register

**Test:** Press the build key, let the run land, open the page and read the outcome line, the retained lines and the two closing notices at 45 cells.
**Expected:** The bounded head, the omission notice, the shortened-lines notice and the classification wording are self-describing.
**Why human:** Wording and register are product judgment (05-06 D8 / A-05-14).

#### 3. The Measured band's order and one-band call

**Test:** Read the section's row order (git state first, then the added lines) on the root frame.
**Expected:** The order reads as intended and one band is enough for this state.
**Why human:** Order is test-asserted; sufficiency is the UAT's call (05-01 K7 / A-05-02).

#### 4. The run row's register on a non-zero count

**Test:** Read the run row at 45 cells with a non-zero count.
**Expected:** The register the line takes is the one the reader wants.
**Why human:** The frame gate proves fit, not register (05-06 D8).

#### 5. Reachability of the measured rows at 45x24

**Test:** At 45x24, drive the cursor past the recap's wrap and try to bring the measured rows into view.
**Expected:** The measured rows are reachable by keyboard at the narrow tier.
**Why human:** Already registered in `.planning/WINDOWS.md` (entry #36, open, "Phase 5 UAT call") — restated for continuity, deliberately not charged as a new finding (0/6 UI pillar).

#### 6. Decision — the `exclude` paragraph's completeness (W-1)

**Test:** Read `README.md:64-68` against `internal/measured/exclude.go:478-507`.
**Expected:** Either the paragraph gains the two missing clauses, or the omission is accepted.
**Why human:** Every shape the paragraph states works; what is missing is a reading the code also applies and the guard behind a degenerate spelling the paragraph implies works.

#### 7. Decision — the run row's provenance marker (UA-01)

**Test:** Compare the frozen run line with its two `counted`-prefixed siblings.
**Expected:** Either the run row leads with `measuredMarker`, or the divergence is recorded.
**Why human:** KPI-06 holds at the band level, but `measuredMarker`'s own doc says the mark sits on each measured line and `05-06-SUMMARY.md:253` claims it does.

#### 8. Decision — the runner's non-zero-exit race (W-2)

**Test:** Judge `internal/measured/runner.go:305-336` (05-REVIEW.md WR-02).
**Expected:** Either the process's own ending is discriminated before the cause arms, or the window is accepted.
**Why human:** Narrow and unreachable from the TUI today (`measuredCtx` is `WithCancel`), so it is a correctness call rather than a reached defect.

### Gaps Summary

No gaps. Both prior gaps are closed by code that exists, is wired, is covered by tests that
passed in this session, and is stated to the reader on a surface they are already reading:

1. **Gap 1 (retained failures stated)** — `recapConfigError` rides above every recap body state and
   each measured row carries `measuredFailureClause`, with a figure-less row for the systematic
   first-refresh-failure case; the loader's and the traversals' own text is kept out of the frame by
   assertion, not by convention.
2. **Gap 2 (file-shaped `exclude:` entries)** — the fourth chain stage honors them, the README's own
   example is loaded from a real file and walked in a test, and the stage is additive so no existing
   path's reported rule changed.

The four prior warnings are likewise closed, each with a test that constructs the state the defect
lived in. Two new non-blocking warnings (W-1 README completeness, W-2 the runner's exit/cause race)
and one pre-existing flake (INFO-1) are recorded above; none falsifies a must-have, and all three are
routed to human verification.

The phase is complete on the code side. What remains is a human sitting in a herdr pane: the five UAT
calls this phase has always owed (legibility at 45/30, the page's register, the band's order, the run
row's register, and WINDOWS #36's 45x24 reachability) plus the three decisions above.

---

_Verified: 2026-09-15T16:47:12Z_
_Verifier: Claude (gsd-verifier)_
