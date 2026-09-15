---
phase: 05-measured-kpis-hardening
verified: 2026-09-15T14:50:32Z
status: gaps_found
score: 37/39 must-haves verified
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
  - "internal/watch/watch.go"
  - "test/cli_contract_test.go"
  - "test/harness_test.go"
  - "test/live_tree_test.go"
  - "test/network_test.go"
  - "test/orphan_test.go"
  - "test/readonly_test.go"
  - "test/worktree_root_test.go"
covered_digest: "v1:sha256:376d592aff7b0f2fc6cc6a6b5abbb1df77ecdc1054fae39e89dddaf2f72a7cad"
behavior_unverified: 0
overrides_applied: 0
gaps:
  - truth: "A configuration that exists and cannot be read is stated rather than treated as absent (05-06 SUMMARY D1 under KPI-05; 05-06 Task 1 acceptance criterion 'A malformed configuration is reported as a problem and does not crash or get ignored'; README:69-71)"
    status: failed
    reason: "configErr is written at internal/tui/model.go:448 and :455 and read by no production surface — a repo-wide grep names only keys_test.go:213/:244, which assert retention, never rendering. No footer, overlay, banner, recap row or page states it, so a typo'd .efx-next.yaml is user-visibly identical to no file at all. The same orphaning holds for m.measured.err and m.measured.locErr (WR-01): written at model.go:769/:778/:802/:816, read only by tests."
    artifacts:
      - path: "internal/tui/model.go"
        issue: "Writes configErr (448, 455) and err/locErr (769, 778, 802, 816); the comment at 440-444 claims 'the failure is retained for the recap's surface to state', and no surface states it."
      - path: "internal/tui/measuredstate.go"
        issue: "Declares configErr (154) and locErr (102) with docs that promise a statement the code never makes; locErr's doc does not record the deferral err's doc does."
      - path: "README.md"
        issue: "Lines 69-71 promise 'When the file is present but unusable, the problem is stated rather than silently ignored' — false as shipped."
      - path: "internal/tui/keys_test.go"
        issue: "The malformed case (236-260) asserts only that the field is set and no bindings follow; it never asserts anything is shown."
    missing:
      - "A row on the recap's existing problem surface (the recapLoadError precedent at recap.go:47-51 and :708) stating configErr when the file exists and cannot be read."
      - "A stated shortfall for a failed git-state refresh (measured.err) and a failed LOC walk (measured.locErr), or a doc comment on locErr recording the deferral the way err's does."
      - "A test asserting the rendered frame or row carries the problem, not merely that the field is set."
  - truth: "The exclude: contract the README and the loader's own error message advertise is honored — exclude: [\"*.pb.go\"] excludes protobuf files, or the tool says it could not (README:46 and :64-66; config.go:325 repeats the example)"
    status: failed
    reason: "Every configured entry is split by newPattern into path components (exclude.go:207-216) and matched against dirSegments(path) — the path's components minus the file's own name (exclude.go:281, :296-300) — so a configured entry can only ever name a directory. The README's own shipped example, \"*.pb.go\", matches nothing, ever, and nothing reports the no-op: the user's ask is silently ignored while the walk stays green. The suite cannot see it: exclude_test.go:160-179 exercises only directory-shaped configured entries, and the only \"*.pb.go\" case (exclude_test.go:113-121) is the built-in suffix group."
    artifacts:
      - path: "internal/measured/exclude.go"
        issue: "Configured stage matches dirSegments only (281, 296-300); strings.Contains(base, \"*\") is never consulted by Path."
      - path: "README.md"
        issue: "Line 46 ships the example exclude: [\"vendor/\", \"*.pb.go\"]; lines 64-66 state 'anything else matches path components or globs' — the glob half is unimplementable as built."
      - path: "internal/measured/config.go"
        issue: "Line 325's refusal message repeats the same example ('e.g. [vendor/, \"*.pb.go\"]'), teaching a shape the matcher cannot honor."
      - path: "internal/measured/exclude_test.go"
        issue: "The green gap: configured entries are only ever tested in directory shape."
    missing:
      - "Either honor file-shaped configured entries (glob or extension match against the basename, as README:64-66 promises) or refuse them with a stated reason at load time."
      - "A test for the README's own \"*.pb.go\" example in the configured group."
      - "Or, if directory-only matching is the intended contract: correct README:46, README:64-66 and config.go:325 to stop advertising the unimplemented shape."
human_verification:
  - test: "In a real herdr pane at 45 and 30 columns, open the recap with a warm measured cache and read the Measured section's lines."
    expected: "The wrapped figure, its 'counted' provenance marker, its age and its omissions clause read well rather than merely fitting."
    why_human: "The frozen bytes prove presence, marking and wrap-not-truncate; whether a person reads it well is a product call (05-05 D6 / A-05-12, 05-VALIDATION.md manual-only table)."
  - test: "Press the build key, let the command run, open the output page, and read the outcome line, the retained diagnostics and the omission notice at 45 cells."
    expected: "The bounded head, the truncation notice and the classification wording are self-describing in a herdr pane."
    why_human: "Wording and register are product judgment (05-06 D8 / A-05-14, 05-VALIDATION.md manual-only table)."
  - test: "Read the Measured section's row order and the one-band register on the recap root."
    expected: "git state first, the remaining measured lines after it, in the order their plans add them, reads as the intended register."
    why_human: "The order is asserted by TestRecapMeasuredPosition, but whether one band is enough for this state is the UAT's call (05-01 K7 / A-05-02)."
  - test: "Read the run row's register at 45 cells when the count is non-zero."
    expected: "The register the line takes on a non-zero count is the one the reader wants."
    why_human: "The frame gate proves it fits; it cannot say whether the register is right (05-06 D8)."
  - test: "Scroll the recap root at 45x24 and drive the cursor past the wrap to reach the measured rows."
    expected: "The measured rows are reachable by keyboard at the narrow tier."
    why_human: "Already registered in .planning/WINDOWS.md as entry #36 ('THE GIT ROW IS UNREACHABLE AT 45x24... Phase 5 UAT call', open) — restated here for UAT continuity, not charged as a new finding."
---

# Phase 5: Measured KPIs & Hardening Verification Report

**Phase Goal:** The dashboard's measured values — lines of code, git state, build/test errors — are trustworthy and clearly sourced, and the tool survives long-running real use without leaking, hanging, or corrupting the terminal.
**Verified:** 2026-09-15T14:50:32Z
**Status:** gaps_found
**Re-verification:** No — initial verification (no prior VERIFICATION.md in the phase directory)

**Mode note (ROADMAP drift, not a gap):** ROADMAP.md marks Phase 5 `Mode: mvp`, but the goal is not a User Story — `gsd_run query user-story.validate` on it returns `valid: false` ("Story must start with 'As a [user role],'..."). No User Flow Coverage section is therefore applicable, and this run verified against the phase goal plus the five roadmap success criteria, which is the contract the orchestrator supplied. If MVP-mode verification is intended, run `/gsd mvp-phase 5` to restate the goal as a User Story; until then the `Mode:` line and the goal disagree.

## Goal Achievement

### Observable Truths

The truth set is the five roadmap success criteria (rows 1-5), every PLAN frontmatter truth (rows 6-37, deduplicated against the roadmap SCs where a truth is a pure restatement, per the merge rule), and the two phase-declared behaviors whose absence the code review surfaced (rows 38-39) — those two are the basis of this report's `gaps`.

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | (SC1) Lines of code computed from git-tracked files only, vendor/generated/minified excluded, cached by HEAD sha, off the UI thread (KPI-02) | ✓ VERIFIED | `git.HeadTree` streams `ls-tree -r -z` at a commit (head_tree.go, 95 lines); `git.BlobBatch` reads oids via one `cat-file --batch` (blobs.go); `measured.Loc` counts blobs, never the working tree (loc.go:218, :248); `locDue(head)` is the cache — reuse exactly while `loc.Commit == head` (measuredstate.go:447-448); the walk is dispatched as a `tea.Cmd`, never on the update path (`TestMeasuredNeverBlocksUpdate`, `TestMeasuredLocDispatch`, `TestLocExclusions`, `TestLocDeterminism` all pass) |
| 2 | (SC2) Git state — conflicts and modified/untracked counts — refreshed automatically (KPI-04) | ✓ VERIFIED | `git.Status` runs `status --porcelain -z` under GIT_OPTIONAL_LOCKS=0 (status.go, 160 lines); `deriveGitState`/`parseStatus` implement D-11 (staged ∪ unstaged dedup, a directory counts once, 7 unmerged pairs = conflicts); refresh triggers are entering the recap, the HEAD fingerprint gate and `r`, never a timer (`TestStatusCounts`, `TestGitStateRefreshTriggers`, `TestMeasuredEpochGuard`) |
| 3 | (SC3) Build/test error count only on explicit key press; non-blocking; timeout + process-group kill on quit; bounded output; visible last-run time and classification method (KPI-05) | ✓ VERIFIED | One dispatch site (`recap.go:~296-310` key branch → `startMeasuredRun`); runner named in exactly one non-test file (gate prints `1`); `Setpgid` + `kill(-pid, SIGKILL)` + `WaitDelay` (runner.go); `TestRunnerTimeoutKillsGroup`, `TestRunnerNoOrphanOnClose`, `TestRunnerRetainsAtMostTheBound`, `TestMeasuredRunSingleEntry`, `TestMeasuredRunCancelledOnClose` pass; golden line reads `build: 3 errors · generic · 2 minutes ago` |
| 4 | (SC4) Every KPI visibly sourced as derived or measured; measured values display staleness (KPI-06) | ✓ VERIFIED | Goldens read verbatim: `counted  loc 1,240 code · 318 comment · 96 blank · left out: 1 excluded, 1 unresolved · 1 minute ago` / `counted  git: 3 modified · 2 untracked · 1 conflict · 2 minutes ago`; the `counted` marker is per-measured-line (`TestProvenanceMarkers`), ages ride the label tick and render byte-stable (`TestRecapRenderIsClockFree`, `TestLabelTick`), staleness has two causes — age (`measuredStaleAfter`, `TestGoldenRecapStale`) and a moved HEAD (`TestRunResultStaleOnHeadChange`) |
| 5 | (SC5) Soak: repeated commits, checkouts and command runs leave goroutine and fd counts stable, watcher still firing (ROBUST-02) | ✓ VERIFIED | `TestSoakLeakFree` PASS re-run this session: "settled baseline: 4 goroutines, 25 descriptors" (10.36 s); four sequenced stressors (8 commits, worktree churn, 8 view switches, 8 command runs) with `soakDescriptorSlack = 0`, `soakGoroutineSlack = 2`, a bounded settle that fails loudly, and a closing watcher-liveness commit |
| 6 | (05-01) The Measured section's first line carries modified, untracked and conflict counts from the working tree and HEAD | ✓ VERIFIED | golden-recap-measured-80x24.golden line 21 read verbatim; `measuredGitRow` |
| 7 | (05-01) Counts follow D-11 exactly: dedup by path, a directory counts once, conflicts = the unmerged set | ✓ VERIFIED | `parseStatus`/`deriveGitState`; `TestStatusCounts` (staged/unstaged/rename/untracked-dir/conflict fixtures) |
| 8 | (05-01) The section occupies the root's reserved position as rows in the existing row grammar (05-06 later made them selectable) | ✓ VERIFIED | `recapMeasuredPosition()` feeds `recapRows`; `TestRecapMeasuredPosition`; the not-yet-selectable half was superseded by 05-06's Enter pages (`recapLevelBuild`) |
| 9 | (05-01) Counts re-derived on a git event, on entering the recap and on `r` — never a timer, never a worktree watcher | ✓ VERIFIED | `TestGitStateRefreshTriggers`; clock gate over the measured files prints `0` |
| 10 | (05-01) A linked worktree shows the linked worktree's counts (worktree top level, not a path inside .git/worktrees) | ✓ VERIFIED | `git.WorktreeRoot` used at main.go:117/:285 and measuredstate.go:583; `test/worktree_root_test.go` |
| 11 | (05-02) The tracked-file set is enumerated at a named commit, without reading the index | ✓ VERIFIED | `HeadTree` issues `ls-tree -r -z` against the commit; commit-scoped by construction (head_tree.go) |
| 12 | (05-02) File contents read by object id in one long-lived subprocess; non-text bytes cannot desynchronize the stream | ✓ VERIFIED | `BlobBatch` over one `cat-file --batch` with size-delimited reads (blobs.go); `TestBlobBatch` |
| 13 | (05-02) A blob absent at the requested commit is reported as an absence, not a stream corruption | ✓ VERIFIED | `ErrObjectMissing` consumes nothing; `TestBlobBatch`'s miss case |
| 14 | (05-02) Exactly one new direct dependency, fetched once, build succeeds with downloads disabled | ✓ VERIFIED | gocloc in go.mod (1 direct entry); `GOPROXY=off go build ./...` exit 0; `TestBinaryHasNoNetworkDeps` |
| 15 | (05-03) Build/test commands declared by the user as argv lists that never pass through a shell | ✓ VERIFIED | `config.go` argv parsing; `exec.CommandContext` with no sh; `TestConfigLoad`'s string-not-a-list case; README's disclosure |
| 16 | (05-03) Absent configuration reported as an absence, distinct from a malformed one | ✓ VERIFIED | Three sentinels (`ErrConfigAbsent`/`ErrConfigMalformed`/`ErrConfigUnreadable`) over one typed `*ConfigError`; `TestConfigLoad` (absent/build-only/both/malformed-duration/unparseable-yaml/empty-file cases). The *caller's* use of the malformed branch is rows 38's defect — the loader-side distinction itself holds |
| 17 | (05-03) A long-running command is killed by its timeout, and its whole process group goes with it | ✓ VERIFIED | `TestRunnerTimeoutKillsGroup`, `TestRunnerStubbornChildKilled` |
| 18 | (05-03) A command run and abandoned because the user quit does not outlive the program | ✓ VERIFIED | `TestRunnerNoOrphanOnClose`, `TestMeasuredRunCancelledOnClose`, `test/orphan_test.go` (`TestNoOrphanOnQuitMidRun`, `TestNoOrphanAfterRepeatedRuns`) |
| 19 | (05-03) The run is classified as it streams; only the first N accepted lines retained, N one named constant | ✓ VERIFIED | `RetainedErrorLines = 200` declared once; `TestRunnerCountsADiagnosticAfterLongOutput`, `TestRunnerRetainsAtMostTheBound` |
| 20 | (05-03) The default rule and a user-supplied rule classify into the same shape and are deduplicated, not summed | ✓ VERIFIED | `TestClassifyRules` (method/pattern assertions incl. the two-stage dedup case) |
| 21 | (05-04) The figure counts a commit's blobs, never the working tree — an unsaved edit cannot move it | ✓ VERIFIED | `TestLocExclusions`' uncommitted-edit case; loc.go reads only via `BlobBatch` |
| 22 | (05-04) Vendored trees, minified files, protobuf-generated files and content-declared generated files are excluded, and exclusions are visible as a rule | ✓ VERIFIED | `DefaultExcludeDirs` + `DefaultExcludeSuffixes` (incl. `*.pb.go`) + content markers in a 4 KiB region; per-rule attribution; `TestExcludeChain`, `TestExcludeRulesAreStated`; the golden's `left out: 1 excluded, 1 unresolved`. (The *configured* entry path is rows 39's defect — the four built-in classes hold) |
| 23 | (05-04) The figure is three numbers — code, comment, blank | ✓ VERIFIED | Golden line 19 read verbatim |
| 24 | (05-04) A file not counted completely is reported as excluded-and-why, never folded into the total | ✓ VERIFIED | `LOCResult`'s four non-nil lists; `TestLocFailures`; `recapLocShortfall` renders `left out:` |
| 25 | (05-04) A file whose language cannot be resolved is reported as such, not counted as zero | ✓ VERIFIED | `Unresolved` list; `TestLanguageFor`, `TestLocFailures` |
| 26 | (05-05) LOC shown as three figures with their measured instant; recomputed when the commit changes, not when a file is edited | ✓ VERIFIED | `locDue` gates on commit (measuredstate.go:447-448); `TestMeasuredLocDispatch` |
| 27 | (05-05) A reader can tell a measured figure from a derived one at a glance, on the figure's own line | ✓ VERIFIED | `measuredMarker = "counted"` per measured row; `TestProvenanceMarkers` |
| 28 | (05-05) An old measured figure says so, and saying so changes no other byte of the frame | ✓ VERIFIED | Age composition in the label tick; `TestRecapRenderIsClockFree` (two renders byte-identical); `TestGoldenRecapStale` |
| 29 | (05-05) A measurement that could not be completed says what it left out, on the figure's line | ✓ VERIFIED | `recapLocShortfall` (`1 excluded, 1 unresolved` in the golden); partial-list clause |
| 30 | (05-06) No configuration: no binding, no overlay entry, no section line — absent, not present-and-broken | ✓ VERIFIED | `keyMapFor` returns the default map; `TestNoConfigNoFeature` asserts ladder, overlay and section separately |
| 31 | (05-06) With a configuration: bindings exist and pressing one runs the user's argv and nothing else | ✓ VERIFIED | `TestBuildKey`; single dispatch site gate (runner named in 1 non-test file) |
| 32 | (05-06) The measured line states count, method and age on the one line | ✓ VERIFIED | Golden line 22: `build: 3 errors · generic · 2 minutes ago`; `TestMeasuredLineShape` |
| 33 | (05-06) Retained diagnostics readable on the page, with the number that did not fit stated | ✓ VERIFIED | golden-buildoutput-80x24.golden read verbatim: `exit 1 · 3s · 3 errors · generic` + two lines + `1 more error not shown`; `TestBuildOutputPage` |
| 34 | (05-06) A user can find what code the tool will execute, in the overlay, without reading the source | ✓ VERIFIED | `helpConfigLine` in the recap footnote; `TestConfigDisclosure`; README's "What the tool executes" |
| 35 | (05-06) A result taken at a commit since left is marked no longer current; the arriving commit re-runs nothing | ✓ VERIFIED | `TestRunResultStaleOnHeadChange` (marker + unchanged epoch in one test) |
| 36 | (05-07) Quitting while a command runs leaves no process behind; many runs leave no accumulation | ✓ VERIFIED | `test/orphan_test.go` both tests; `TestRunnerRepeatedRunsLeaveNothing` |
| 37 | (05-07) Still no writes to the repository or .planning, now including the traversals and a command run | ✓ VERIFIED | `test/readonly_test.go` extended with the PTY-driven "recap measured" and "configured command run" rounds (digest + lock walk + index mtime); `TestReadOnly` green |
| 38 | A configuration that exists and cannot be read is stated rather than treated as absent (05-06 SUMMARY D1 / Task 1 acceptance criterion; README:69-71) | ✗ FAILED | `configErr` written at model.go:448/:455, read only by keys_test.go:213/:244 — no production surface renders it; same for `err`/`locErr` (model.go:769/778/802/816). See Gap 1 |
| 39 | The documented `exclude:` contract is honored — `exclude: ["*.pb.go"]` excludes protobuf files, or the tool says it could not (README:46, :64-66; config.go:325) | ✗ FAILED | Configured entries match `dirSegments` only (exclude.go:281, :296-300), so a file-shaped entry can never match and nothing reports the no-op. See Gap 2 |

**Score:** 37/39 truths verified (0 present, behavior-unverified)

Every truth whose correctness hinges on runtime behavior — the epoch guard (9), blob-batch framing (12-13), timeout/group-kill and cancellation (17-18), streaming classification (19), the soak's leak/return-to-baseline invariant (5), the HEAD-stamp invalidation (35) and the read-only rounds (37) — has a named test that exercises the transition or invariant, and each passed in this session's runs. No truth rests on symbol presence alone, so `behavior_unverified: 0`.

### Code Review Findings — Falsification Judgment (required)

The task asked for an explicit judgment on each of 05-REVIEW.md's findings: does it falsify a must-have? Judged by inspection of the shipped code, not by the review's own narration.

| Finding | Falsifies a must-have? | Judgment |
| --- | --- | --- |
| CR-01 (configured `exclude` entries can never match a file) | **No frontmatter must-have truth/artifact/key-link is literally falsified** — SC1's "vendor/generated/minified excluded" is carried by the built-in rules, which all work. **It falsifies the shipped README:46/:64-66 and config.go:325 contract the phase itself wrote**, silently. | **BLOCKER-class gap** (Gap 2): a documented feature no-ops with no signal. Confirmed independently: `dirSegments` strips the basename; the test suite's configured-entry cases are all directory-shaped. |
| CR-02 (malformed/unreadable `.efx-next.yaml` never stated) | **Falsifies the 05-06 Task 1 acceptance criterion** ("A malformed configuration is reported as a problem and does not crash or get ignored"), **the 05-06 SUMMARY's D1 claim under KPI-05** ("is stated rather than treated as absent" — listed `pass`), README:69-71, config.go:56-59's doc and model.go:440-444's own comment. Not a frontmatter must-have literally — but a claimed requirement behavior whose implementation is observably absent. | **BLOCKER-class gap** (Gap 1): observable absence of planned implementation → FAILED, not UNCERTAIN. Confirmed independently by repo-wide grep of `configErr`. |
| WR-01 (`err`/`locErr` never rendered) | No; incomplete wiring, same root cause family as CR-02 | WARNING — grouped into Gap 1's fix (the `err` deferral is documented in code; `locErr`'s is not) |
| WR-02 (caller's expired deadline reported as `TimedOut`) | No; latent — no in-tree caller passes a deadline (`measuredCtx` is `WithCancel`) | WARNING — worth fixing while the run path is open |
| WR-03 (`Phases[-1]` latent panic in `recapRows`) | No; latent — the two calls are adjacent and mutation-free today | WARNING — one-line capture fix |
| WR-04 (`Result.TruncatedLines` never stated) | No; the page's stated "number that did not fit" covers dropped lines, which is what truth 33 requires; this is per-line cut length, an internal contract (T-05-14) | WARNING — add the clause to `buildPageRows` in the same round |

So: **neither Critical falsifies a frontmatter must-have truth literally; both falsify behavior the phase itself declared and shipped** (a Task acceptance criterion + a SUMMARY coverage claim + README/loader text). The observable absence of implementation makes them FAILED rather than UNCERTAIN, and they carry this report's `gaps`.

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `internal/git/status.go` | Worktree root + read-only `status --porcelain -z` traversal, D-11 semantics | ✓ VERIFIED | 160 lines; `GIT_OPTIONAL_LOCKS=0`; `TestStatusCounts`, `TestWorktreeRoot` |
| `internal/git/head_tree.go` | Commit-scoped tracked-file enumeration | ✓ VERIFIED | 95 lines; `ls-tree -r -z`, first-tab split; `TestHeadTree`, `TestHeadTreeCoherence` |
| `internal/git/blobs.go` | One long-lived `cat-file --batch` reader | ✓ VERIFIED | 153 lines; size-delimited; `ErrObjectMissing`; `TestBlobBatch` |
| `internal/measured/model.go` | `Measurement`/`GitState` value types | ✓ VERIFIED | 51 lines; package doc corrected in 05-05 |
| `internal/measured/config.go` | `.efx-next.yaml` loader, argv-only, three sentinels | ✓ VERIFIED | 387 lines; `TestConfigLoad` (15 subtests). Line 325's example is Gap 2's artifact |
| `internal/measured/classify.go` | Generic + pattern rules, one bound | ✓ VERIFIED | 283 lines; `RetainedErrorLines = 200`, `MaxLineBytes = 64 KiB`; `TestClassifyRules` |
| `internal/measured/runner.go` | Bounded, group-killed, sanitizing runner | ✓ VERIFIED | 403 lines; `Setpgid`, `kill(-pid)`, `WaitDelay`; 12 runner tests green |
| `internal/measured/exclude.go` | Four-class exclusion chain, two stages | ✓ VERIFIED | 340 lines; built-ins correct; configured stage is Gap 2's artifact |
| `internal/measured/loc.go` | Commit-scoped count with full shortfall record | ✓ VERIFIED | 291 lines; `LOCResult` four lists; `TestLocExclusions`, `TestLocDeterminism`, `TestLocFailures` |
| `internal/tui/measuredstate.go` | Measured state, two epochs, dispatch and acceptance | ✓ VERIFIED | 632 lines; `locDue`, `startMeasuredRefresh`, `startMeasuredRun`, `acceptMeasuredRun` |
| `internal/tui/buildpage.go` | Output page as a recap level | ✓ VERIFIED | 115 lines; `TestBuildOutputPage`, `TestBuildPageNavigation` |
| `internal/tui/soak_test.go` | ROBUST-02 instrumented soak | ✓ VERIFIED | 574 lines; `TestSoakLeakFree` PASS, baseline 4 goroutines / 25 descriptors |
| `test/orphan_test.go` | Orphan proof for quit-mid-run and repetition | ✓ VERIFIED | 360 lines; both tests exist and pass in `./test/` |
| `internal/tui/testdata/golden-recap-measured-80x24.golden` | Frozen measured section | ✓ VERIFIED | 24 lines, read verbatim; figures match the fixture |
| `README.md` | Config contract + "What the tool executes" | ✓ VERIFIED (content defect) | 81 lines; the trust statement is accurate; lines 46/64-66 are Gap 2, lines 69-71 are Gap 1 |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `cmd/efx-next/main.go` | `git.WorktreeRoot` → `tui.Options.ProjectRoot` | root resolution | WIRED | main.go:117, :285; measuredstate.go:583 re-resolves for the measured side |
| `model.go` Update | `measuredGitMsg{gen}` → epoch guard | `TestMeasuredEpochGuard` | WIRED | stale delivery dropped before overwrite |
| `recapMeasuredPosition` | `recapRows` row grammar | `TestRecapMeasuredPosition` | WIRED | band participates in the grammar, not appended to a string |
| `log.go` stdin exec seam | `BlobBatch` | second entry point, not a bypass | WIRED | log.go:102 `StdinPipe`; blobs.go uses the same seam |
| `head_tree.go` | `blobs.go` | oids consumed by the batch reader | WIRED | loc.go:248 walks, loc.go:218 batch reads — same commit identity |
| `go.mod` | `test/network_test.go` | build-check test | WIRED | `TestBinaryHasNoNetworkDeps` |
| `measured.Config` | `KeyMap` at load | `keyMapFor` | WIRED | `TestBuildKey`, `TestNoConfigNoFeature` |
| `runner.go` stream | `log.Sanitize` before classification | runner.go:342 | WIRED | one crossing, at the parse boundary |
| `Classification.Method` | the measured line | golden line 22 | WIRED | `generic` rendered where the count is |
| `LOCResult.Commit` | the model's cache key | `locDue` | WIRED | reuse exactly while HEAD is unchanged |
| `refreshLabels` | every age in the frame | `TestLabelTick`, `TestRecapRenderIsClockFree` | WIRED | one writer; View stays pure |
| `measured.Result` | `buildpage` rows | `TestBuildOutputPage` | WIRED | page cannot understate what it omitted |
| dispatch stamp (HEAD) | held run result | `TestRunResultStaleOnHeadChange` | WIRED | one comparison, two enforcement sites |
| `configErr`/`err`/`locErr` | any user-visible surface | — | **NOT_WIRED** | Gap 1: written, never read in production |
| configured `exclude` entry | `Excluder.Path` decision | — | **PARTIAL** | Gap 2: directory-shaped entries wire; file-shaped ones can never match |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| `measuredGitRow` | modified/untracked/conflict counts | `git.Status` → `deriveGitState` | Yes | ✓ FLOWING |
| `measuredLocRow` | code/comment/blank + shortfall | `git.HeadTree` → `measured.Loc` | Yes | ✓ FLOWING |
| `measuredRunRow` | count/method/age | `measured.Runner` → `Classification` | Yes | ✓ FLOWING |
| `buildPageRows` | retained lines + dropped count | `Result.Retained`/`DroppedErrors` | Yes | ✓ FLOWING |
| `gitRow`/`locRow`/`buildRow` ages | instants | `Measurement.At` → label tick | Yes | ✓ FLOWING |
| configuration problem | `configErr` | `Load` → retained | **No** | ✗ DISCONNECTED — Gap 1 (never reaches a renderer) |
| configured exclude entry | `Excluder` decision | `Config.Exclude` → `newPattern` | **Partial** | ✗ DISCONNECTED for file-shaped entries — Gap 2 |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Build | `go build ./...` | exit 0 | ✓ PASS |
| Vet | `go vet ./...` | clean | ✓ PASS |
| Full suite | `go test ./...` (~2 min) | all packages ok | ✓ PASS |
| Soak (ROBUST-02) | `go test ./internal/tui/ -run TestSoakLeakFree -count=1 -v` | PASS 10.36 s; "settled baseline: 4 goroutines, 25 descriptors" | ✓ PASS |
| Offline build | `GOPROXY=off go build ./...` | exit 0 | ✓ PASS |
| No timer refresh | `grep -c 'time.Tick\|time.NewTicker\|time.AfterFunc\|time.Sleep'` over measured/update files (non-comment) | `0` | ✓ PASS |
| Single run dispatch site | `grep -rln 'measured\.Runner\|measured\.NewRunner' internal/tui/ \| grep -v _test \| wc -l` | `1` | ✓ PASS |
| Release matrix (PTY, contract, read-only, orphans) | `go test ./test/ -count=1` | ok (74 s in the prior run) | ✓ PASS |
| Named-test existence | `go test -list` per package | every test the plans commission exists (TestBuildKey, TestNoConfigNoFeature, TestConfigDisclosure, TestRunResultStaleOnHeadChange, TestMeasuredRunSingleEntry, TestMeasuredRunCancelledOnClose, TestMeasuredLineShape, TestBuildOutputPage, TestRecapRenderIsClockFree, TestProvenanceMarkers, TestGitStateRefreshTriggers, TestRecapMeasuredPosition, TestSoakLeakFree, …) | ✓ PASS |

### Probe Execution

| Probe | Command | Result | Status |
| --- | --- | --- | --- |
| — | — | No PLAN/SUMMARY declares a probe; `find scripts -path '*/tests/probe-*.sh'` returned nothing | N/A |

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
| --- | --- | --- | --- | --- | --- | --- |
| `internal/measured/runner_test.go` | KPI-05 | 12 | 1 helper-process skip (legitimate: re-exec guard) | No | Behavioral | OK |
| `internal/measured/loc_test.go` / `exclude_test.go` / `config_test.go` / `classify_test.go` / `language_test.go` | KPI-02, KPI-05 | all | 0 | No | Value + behavioral | OK |
| `internal/git/status_test.go`, `head_tree_test.go`, `blobs_test.go` | KPI-04, KPI-02 | all | 0 | No | Value + framing | OK |
| `internal/tui/soak_test.go` | ROBUST-02 | 1 | 1 helper-process skip (legitimate) | No | Behavioral (return-to-baseline) | OK |
| `internal/tui/keys_test.go`, `measuredstate_test.go`, `recap_test.go` | KPI-05, KPI-06 | all | 0 | No | Value + behavioral + goldens | Insufficient for the 05-06 malformed case — asserts retention only (Gap 1) |
| `test/readonly_test.go`, `orphan_test.go`, `worktree_root_test.go`, `cli_contract_test.go` | ROBUST-02/04, KPI-04, KPI-06 | all | 0 (live_tree skips only when EFX_RECAP_LIVE_TREE unset) | No | Behavioral/e2e | OK |

**Disabled tests on requirements:** 0 → no blocker. **Circular patterns detected:** 0 — goldens are frozen bytes and the LOC baseline is a hand-counted literal. **Insufficient assertions:** 1 → WARNING (recorded in Gap 1). Goldens are regenerated only via explicit `-update`.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| KPI-02 | 05-02, 05-04, 05-05 | LOC from git-tracked files only, vendor/generated/minified excluded, cached by HEAD sha, off the UI thread | ✓ SATISFIED | Rows 1, 11-14, 21-29; tree/blob seam, exclusion chain, commit-keyed cache |
| KPI-04 | 05-01 | Git state (conflicts, modified/untracked counts), auto-refreshed | ✓ SATISFIED | Rows 2, 6-10; `TestStatusCounts`, `TestGitStateRefreshTriggers` |
| KPI-05 | 05-03, 05-06 | On-demand build/test command: argv, explicit press, non-blocking, timeout + group kill, bounded output, last-run time + method visible | ✓ SATISFIED (one claimed sub-behavior unmet) | Rows 3, 15-20, 30-34; **the D1 sub-claim "a configuration that exists and cannot be read is stated" is not implemented — Gap 1** |
| KPI-06 | 05-05, 05-06 | Provenance (derived vs measured); measured values display staleness | ✓ SATISFIED | Rows 4, 26-29, 32, 35; markers, ages, two staleness causes |
| ROBUST-02 | 05-07 | No goroutine/fd leaks under soak; watcher still firing | ✓ SATISFIED | Row 5; `TestSoakLeakFree` PASS this session at baseline 4/25; orphans and read-only rounds green |

**Orphaned requirements:** none — REQUIREMENTS.md maps exactly KPI-02, KPI-04, KPI-05, KPI-06, ROBUST-02 to Phase 5, and every one is claimed by at least one plan's `requirements:` field. The v2 IDs are out of scope by design.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| — | — | No `TBD`/`FIXME`/`XXX` marker in any phase-modified file (debt-marker gate clean; the only `TBD` in the tree is prose in `internal/gsd/roadmap.go:364`, untouched by this phase) | — | — |
| — | — | No `TODO`/`HACK`/`PLACEHOLDER`, no empty-return stubs, no hardcoded-empty props outside fixtures | — | — |
| `internal/tui/model.go` | 448, 455 | `configErr` written, never read in production | 🛑 Blocker | Gap 1 |
| `internal/measured/exclude.go` | 281, 296-300 | Configured entries can only match directories | 🛑 Blocker | Gap 2 |
| `internal/tui/model.go` | 769, 778, 802, 816 | `err`/`locErr` written, never read in production | ⚠️ Warning | WR-01, folded into Gap 1 |
| `internal/measured/runner.go` | 284-288 | Caller's expired deadline reported as `TimedOut` (latent) | ⚠️ Warning | WR-02 |
| `internal/tui/recap.go` | 729-732 | `Phases[-1]` latent panic (not reachable today) | ⚠️ Warning | WR-03 |
| `internal/measured/runner.go` | 103-109 | `TruncatedLines` counted, carried, never stated | ⚠️ Warning | WR-04 |
| `.planning/phases/05-measured-kpis-hardening/05-VALIDATION.md` | 1-10 | Still `status: draft`, seed rows pending | ℹ️ Info | Task-level rows are `/gsd-validate-phase 05`'s job (named at 05-07-PLAN:292), not this verification's |
| `.planning/milestone.lock` | — | Untracked GSD runtime state | ℹ️ Info | Not the tool's write; the read-only proof compares tool-run-to-tool-run digests and `TestReadOnly` is green. Not charged as a finding |

### Decision Coverage

All trackable CONTEXT.md decisions are honored by shipped artifacts (gate: 18 total, 18 honored, `not_honored: []`, non-blocking).

### Prohibitions

All 18 planner-authored must-NOT statements hold in the code: no presented-live git figure without its instant (every row carries an age); no repository mutation to measure (read-only rounds green, index mtime untouched, no lock file); no index-based enumeration and no path-based blob reads (commit-scoped `ls-tree` + oid-based `cat-file`); no command not written verbatim in the configuration, no shell, no default command (argv-only; one dispatch site reachable only from the key branch — the single-file gate prints `1`); no run without an explicit press (epoch untouched by resize, arrival, tick, refresh and non-run keys, asserted behaviourally); no unsanitized output to the renderer (`log.Sanitize` at runner.go:342); no incomplete measurement presented as complete (four shortfall lists, `left out:` on the line); no unmeasurable file folded in as zero (the lists are disjoint from `Files`); no measured-as-derived or derived-as-measured (per-line `counted` marker); no stale-as-fresh (age + the commit marker); no measurement computed on the update or view path (clock gate `0`, `TestMeasuredNeverBlocksUpdate`); no result at a left-behind commit presented as current (`TestRunResultStaleOnHeadChange`); no command run started by anything but a key press; no process left running after exit (orphan tests); no write to the repository or `.planning/` to make the soak pass. The single caveat is Gap 2's *silent* configured-entry no-op — a must-say-it-did-nothing case that the prohibitions did not name and the review surfaced.

### Human Verification Required

### 1. The Measured section at 45/30 columns in a real herdr pane

**Test:** Open the recap with a warm measured cache in a real narrow pane and read the measured lines.
**Expected:** The wrapped figure, its `counted` marker, its age and its omissions clause read well rather than merely fitting.
**Why human:** Frozen bytes prove presence, marking and wrap-not-truncate; legibility is a product call (05-05 D6 / A-05-12; 05-VALIDATION.md manual-only table).

### 2. The build-output page's register

**Test:** Press the build key, let the run land, open the page and read the outcome line, retained lines and omission notice at 45 cells.
**Expected:** The bounded head, the truncation notice and the classification wording are self-describing.
**Why human:** Wording and register are product judgment (05-06 D8 / A-05-14; 05-VALIDATION.md manual-only table).

### 3. The Measured band's order and one-band call

**Test:** Read the section's row order (git state first, then the added lines) on the root frame.
**Expected:** The order reads as intended and one band is enough for this state.
**Why human:** Order is test-asserted; sufficiency is the UAT's call (05-01 K7 / A-05-02).

### 4. The run row's register on a non-zero count

**Test:** Read the run row at 45 cells with a non-zero count.
**Expected:** The register the line takes is the one the reader wants.
**Why human:** The frame gate proves fit, not register (05-06 D8).

### 5. Reachability of the measured rows at 45x24

**Test:** At 45x24, drive the cursor past the recap's wrap and try to bring the measured rows into view.
**Expected:** The measured rows are reachable by keyboard at the narrow tier.
**Why human:** Already registered in `.planning/WINDOWS.md` (entry #36, open, "Phase 5 UAT call") — restated for continuity, not charged as a new finding.

### Gaps Summary

Thirty-seven of thirty-nine truths hold, every requirement's core is satisfied, the soak returns to baseline, and no prohibition is violated. Two gaps block a clean pass, both confirmed by this verification's own inspection rather than by the review's narration alone:

1. **Gap 1 — retained failures are never stated** (CR-02 + WR-01). `configErr`, `measured.err` and `measured.locErr` are written and read by nothing outside tests, so a malformed configuration, a failing git-status refresh and a failing walk are all silent. This falsifies the 05-06 Task 1 acceptance criterion, the 05-06 SUMMARY's D1 coverage claim under KPI-05, README:69-71, and the code's own doc comments. The recap already has a problem surface to state it on (`recapLoadError`).
2. **Gap 2 — the documented `exclude:` contract no-ops for file-shaped entries** (CR-01). The README's own example `"*.pb.go"` and the loader's identical error-message example can never match, because configured entries are matched only against directory segments, and nothing says the entry did nothing. Either honor the advertised shape (a basename glob) or stop advertising it — and cover the README's own example in the configured group, which is the green hole the suite left.

The four Warnings (WR-02 deadline mislabel — latent; WR-03 `Phases[-1]` — latent; WR-04 truncation never stated; plus WR-01 folded into Gap 1) should be swept up in the same closure round: each is a small, local fix on files the gaps already touch.

No items are deferred to later phases — Phase 5 is the milestone's last phase. The `Mode: mvp` / non-User-Story mismatch noted at the top is ROADMAP drift, not a gap; fixing it is a one-line ROADMAP edit or `/gsd mvp-phase 5`.

---

_Verified: 2026-09-15T14:50:32Z_
_Verifier: Claude (gsd-verifier)_
