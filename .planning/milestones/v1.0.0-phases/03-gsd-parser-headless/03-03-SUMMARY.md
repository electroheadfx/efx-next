---
phase: 03-gsd-parser-headless
plan: 03-03
subsystem: gsd-parser
tags: [go, parser, vocabulary, classification, severity, flags, json-envelope, read-only]

# Dependency graph
requires:
  - phase: 03-gsd-parser-headless
    plan: 03-02
    provides: "the plan/summary decode, the pairing rule, derivePhaseStatus's verification extension point and Summary.StatusClass left deliberately empty for this plan to fill"
  - phase: 03-gsd-parser-headless
    plan: 03-01
    provides: "the bounded scan walk, the frontmatter splitter, rawScalar/the permissive decode, log.Sanitize at model entry and internal/render's envelope writer"
provides:
  - "internal/gsd/vocabulary.go: the one vocabulary classifier — four known sets each documented with the template it comes from, verdictClass's worst-signal ordering, resultHead's bracket normalisation, isBlockedResult, severityRank and the exactly-one vocabularyProblem"
  - "The three class fields 03-02 left empty are filled at one site each: Verification.StatusClass, VerificationTruth.VerdictClass, UAT.StatusClass, UATItem.ResultClass and Summary.StatusClass (the cross-plan contract 03-02 declared)"
  - "internal/gsd/flags.go: the D-13 roll-ups — phaseFlags (human checkpoints, verification failures, blocked UAT, unknown values), projectFlags as the field-wise sum, and severityCounts"
  - "the `verified` rung of derivePhaseStatus: every plan complete AND the raw verification status is the template's `passed`"
  - "the envelope's per-phase `flags`, `totals.flags` and the three severity counters (`problemsLow`/`problemsMedium`/`problemsHigh`)"
  - "internal/gsd/testdata/vocabulary-drift/: a two-phase tree written entirely outside the known sets, including the plan-with-no-summary absence case"
affects: [03-04, 03-05]

# Actuals (#2632) — same estimateTokens scale as the plan's estimate (chars/4 over the realized diff).
actuals:
  tokens: 33060
  tasks: 3
  commits: 3
plan_head_before: c3c07e614f53c3a19bdceccac21c4505b07dd011

tech-stack:
  added: []
  patterns:
    - "One classification site per answer: every status, verdict and result is judged by vocabulary.go and by nothing else, so no caller re-tests a raw value"
    - "Severity is a property of the rule, never of the value: an unknown is always one low problem, structural damage keeps the high rung, and SeverityMedium is declared and ranked but emitted by no rule in this phase"
    - "Absence is a state: an empty value is unclassified and owes no problem, while a present-but-unrecognised value is preserved raw and flagged exactly once"
    - "Counts read the classifier's decisions, never the raw strings: a count and its classification cannot diverge"
    - "Roll-ups are derived once into stored fields (Phase.Flags) and only summed afterwards (projectFlags, Totals.Flags) — never a second derivation over the artifacts"

key-files:
  created:
    - internal/gsd/vocabulary.go
    - internal/gsd/vocabulary_test.go
    - internal/gsd/flags.go
    - internal/gsd/flags_test.go
    - "internal/gsd/testdata/vocabulary-drift/ (ROADMAP + 7 phase artifact files)"
  modified:
    - internal/gsd/model.go
    - internal/gsd/phase.go
    - internal/gsd/phase_test.go
    - internal/gsd/verify.go
    - internal/gsd/verify_test.go
    - internal/gsd/uat.go
    - internal/gsd/uat_test.go
    - internal/render/recap.go
    - internal/render/recap_test.go
    - "internal/gsd/testdata/current/phases/01-headless-foundation/01-VERIFICATION.md"
    - "internal/gsd/testdata/current/phases/02-live-log-view/02-VERIFICATION.md"
    - "internal/gsd/testdata/current/phases/02-live-log-view/02-UAT.md"
    - "internal/gsd/testdata/current/phases/02-live-log-view/02-HUMAN-UAT.md"

key-decisions:
  - "Every unknown value at every classification site owes exactly one low-severity problem — statuses and summary statuses alike, but also truth verdicts and UAT results, because D-06 names the unfamiliar result word and RESEARCH V3 records the unknown verdict as PRESERVED-UNKNOWN"
  - "An absent value is never drift: a missing or whitespace-only status/verdict/result is unclassified (`\"\"`) with no problem, which is what keeps an unsummarized plan and a surplus truth row problem-free"
  - "The `verified` phase rung reads the raw status `passed` alone; the older `verified` spelling is drift and does not promote, since 03-03 explicitly rules `verified` is not moved into the known set"
  - "Membership is case-insensitive and trimmed (normalizedValue), so the corpus's casing is never the difference between known and drift"
  - "`phaseFlags` takes the phase's own problem slice as a second parameter because Phase carries no problem list; the plan's `phaseFlags(p Phase)` signature could not count 'the phase's vocabulary problems'"
  - "The current fixture's 02-01-SUMMARY.md deliberately writes no `status:` key: the repository's own summaries carry none, so the fixture pins the absence case beside the written-`complete` case"
  - "SeverityMedium stays declared-and-unemitted: reserved for 03-01's future dangling-reference rule, asserted by TestSeverityLadder rather than left to a grep"

requirements-completed: [RECAP-01, RECAP-04]

coverage:
  - id: D1
    description: "VERIFICATION.md decodes into structured model data whose raw values survive verbatim — status, score pair, and truth rows with their raw verdict cells beside a derived class"
    requirement: RECAP-01
    verification:
      - kind: unit
        ref: "internal/gsd/verify_test.go#TestVerificationFrontmatterDecode"
        status: pass
      - kind: unit
        ref: "internal/gsd/verify_test.go#TestCompoundVerdictKeepsRawText"
        status: pass
      - kind: unit
        ref: "internal/render/recap_test.go#TestRecapEnvelopeProjectsVerification"
        status: pass
    human_judgment: false
  - id: D2
    description: "UAT.md decodes into structured items by header name and cell content, never by column count — the table form and the heading-block form both land with the raw result preserved"
    requirement: RECAP-01
    verification:
      - kind: unit
        ref: "internal/gsd/uat_test.go#TestUATItemDecode"
        status: pass
      - kind: unit
        ref: "internal/gsd/uat_test.go#TestUATHeadingBlockDecode"
        status: pass
      - kind: unit
        ref: "internal/render/recap_test.go#TestRecapEnvelopeProjectsUAT"
        status: pass
    human_judgment: false
  - id: D3
    description: "Unknown vocabulary is preserved raw and flagged once at low severity, structural damage outranks it, and the drift never costs a phase, plan or UAT item its place in the model"
    requirement: RECAP-04
    verification:
      - kind: unit
        ref: "internal/gsd/vocabulary_test.go#TestVocabularyDriftIsLowSeverityAndNonFatal"
        status: pass
      - kind: unit
        ref: "internal/gsd/vocabulary_test.go#TestSeverityLadder"
        status: pass
      - kind: unit
        ref: "internal/gsd/vocabulary_test.go#TestResultHeadStripsBrackets"
        status: pass
    human_judgment: false
  - id: D4
    description: "The D-13 counts — human checkpoints, verification failures, blocked UAT items and unknown values — are derived once from the classifier's decisions and published per phase and per project, beside three severity counters that always add up to `problems`"
    verification:
      - kind: unit
        ref: "internal/gsd/flags_test.go#TestProjectFlagTotals"
        status: pass
      - kind: unit
        ref: "internal/gsd/flags_test.go#TestFailureAndBlockedSets"
        status: pass
      - kind: unit
        ref: "internal/render/recap_test.go#TestRecapEnvelopeProjectsFlags"
        status: pass
      - kind: integration
        ref: "efx-next recap --json | python3: totals.flags carries the four counters, totals.problems == len(problems)"
        status: pass
    human_judgment: false

# Metrics
duration: 19min
completed: 2026-09-14
status: complete
---

# Phase 3 Plan 3: Vocabulary Classifier and D-13 Roll-ups Summary

**One classifier judges every decoded value against its known set — unknown values survive raw with exactly one low-severity problem while structural damage keeps the high rung — and the human-checkpoint, verification-failure, blocked-UAT and unknown-value counts are derived from those decisions and published per phase and per project.**

## Performance

- **Duration:** 19 min
- **Started:** 2026-09-14T10:45:28Z
- **Completed:** 2026-09-14T11:03:55Z
- **Tasks:** 3
- **Files modified:** 24

## Accomplishments

- VERIFICATION.md and UAT.md decode end to end: the frontmatter status, the truth table (found by header name, width-independent, list-and-table disagreements resolved) and the UAT item tables and heading blocks all reach the model, with every raw cell preserved beside the class derived from it.
- `internal/gsd/vocabulary.go` is the single vocabulary authority: four known sets each documented with the template it comes from, `verdictClass` ordered failure → success → human → unknown, `resultHead` normalising `[blocked — …]`, `⚠ blocked` and `blocked` to one head, and `severityRank` making the ladder assertable.
- The three class fields 03-02 declared and deliberately left empty are filled at one site each — VERIFICATION status, truth verdicts, UAT status and results, and the SUMMARY status that crosses into `plans[].summary.statusClass` — so no published status field is blank for a value that was read.
- D-13 roll-ups land in the envelope: per-phase `flags`, `totals.flags` and the three severity counters, each derived once in the model and only summed afterwards.
- The `vocabulary-drift` fixture parses with a nil error and keeps every phase, plan and UAT item, proving drift costs the classification and never the data; its plan-with-no-summary is the absence case, and it produces no problem at all.

## Task Commits

Each task was committed atomically:

1. **Task 1: Decode VERIFICATION into the recap model** - `ba52197` (feat)
2. **Task 2: Decode UAT and rank the filename family** - `0bd65f4` (feat)
3. **Task 3: The vocabulary classifier, D-06 severities, and the D-13 roll-ups** - `2559cb0` (feat)

**Plan metadata:** the final `docs(03-03): complete plan 03-03` commit (this SUMMARY + STATE.md + ROADMAP.md + REQUIREMENTS.md).

## Files Created/Modified

- `internal/gsd/verify.go` / `verify_test.go` - VERIFICATION.md decode: status and score through `rawScalar`, the score pair via `parseScore`, the truth table by header name with the list fallback, verdict preservation
- `internal/gsd/uat.go` / `uat_test.go` - UAT filename-family ranking and decode: the table form plus the heading-block form, results preserved raw
- `internal/gsd/vocabulary.go` / `vocabulary_test.go` - the classifier and its four sets, the verdict ordering, the head normalisation, the severity ladder and the exactly-one problem per unknown
- `internal/gsd/flags.go` / `flags_test.go` - `Flags`, `phaseFlags`, `projectFlags`, `severityCounts`, and the failure-set / blocked-set assertions
- `internal/gsd/model.go` - `Phase.Verification`, `Phase.UAT`, `Phase.Flags`, the VERIFICATION/UAT element types, and `Totals`' three severity counters plus `Flags`
- `internal/gsd/phase.go` / `phase_test.go` - decode wiring, the summary status classification, `verificationStatusOf`, the `verified` rung and the phase-level flags
- `internal/render/recap.go` / `recap_test.go` - the `verification`, `uat` and `flags` projections and the severity counters in `totals`
- `internal/gsd/testdata/vocabulary-drift/` - the two-phase drift tree (7 files)
- `internal/gsd/testdata/current/phases/…` - the current-vintage VERIFICATION, UAT and HUMAN-UAT artifacts the decode tests read

## Decisions Made

- Every value classified `unknown` appends exactly one `Problem{Kind: "vocabulary", Severity: "low"}` naming the file and quoting the raw value — at all four classification sites, not only the statuses. D-06 names the unfamiliar UAT result word, RESEARCH V3 records unknown verdicts as PRESERVED-UNKNOWN, and the plan's `<done>` says "an unknown value is always preserved raw with exactly one low-severity problem".
- An absent value is unclassified and owes nothing: `classifyValue`, `classifyVerdict` and `classifyResult` answer `("", nil)` for a missing or whitespace-only value. This is what keeps the surplus truth rows in `TestTruthListAndTableDisagree` and the unsummarized plan in the drift fixture problem-free.
- The `verified` phase rung is gated on the raw status `passed` alone; the older `verified` spelling stays drift, because 03-03 rules explicitly that `verified` is not moved into the known set and must not be treated as success-shaped.
- The current fixture's `02-01-SUMMARY.md` writing no `status:` key is faithful, not a defect: the repository's own phase summaries carry no status key, so the fixture pins a written status (`complete` → known) beside an absent one (`""`, no problem).
- `phaseFlags` takes the phase's own problem slice as a second argument, since `Phase` carries no problem list and `UnknownValues` must count the phase's drift, not the project's.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `phaseFlags`'s signature widened by the phase's problem slice**
- **Found during:** Task 3 (the D-13 roll-ups)
- **Issue:** The plan writes `phaseFlags(p Phase) Flags` and asks it to count "one per `vocabulary` problem on the phase", but `Phase` carries no problem list — the problems are a project-level slice. The stated signature cannot count its own fourth field.
- **Fix:** `phaseFlags(p Phase, problems []Problem) Flags`; `decodePhaseDir` passes the slice it accumulated for that directory (so a project-level problem is never counted as a phase's drift).
- **Files modified:** `internal/gsd/flags.go`, `internal/gsd/phase.go`
- **Verification:** `TestPhaseFlags` and `TestProjectFlagTotals` (the drift fixture's 1/0/1/7 totals).
- **Committed in:** `2559cb0`

**2. [Rule 3 - Blocking] Task 3 updates three Task-1/2 test files whose assertions pinned the deliberately-empty class fields**
- **Found during:** Task 3 (wiring the classifier)
- **Issue:** `phase_test.go`, `verify_test.go` and `uat_test.go` asserted `StatusClass`/`ResultClass` were empty "because classification is 03-03's" — the extension points 03-01/03-02 left behind. Filling them turned five assertions red.
- **Fix:** the assertions now expect the classified values and the problem counts (a `verified` status or `resolved` UAT status is `unknown` with exactly one low problem; every other case is `known` with none).
- **Files modified:** `internal/gsd/phase_test.go`, `internal/gsd/verify_test.go`, `internal/gsd/uat_test.go`
- **Verification:** full `go test ./internal/gsd/... ./internal/render/...` green.
- **Committed in:** `2559cb0`

**3. [Rule 3 - Blocking] The UAT decode grew the heading-block form beyond the plan's table-only spec**
- **Found during:** Task 2 (the UAT decode)
- **Issue:** The plan describes the UAT item table only, but the plan's own verify gate and fixture require the fixture's UAT — written with `### N. name` / `expected:` / `result:` blocks — to decode its two items.
- **Fix:** `decodeUAT` reads the heading-block form beside the table form, both through the same item type, with the raw result preserved.
- **Files modified:** `internal/gsd/uat.go`, `internal/gsd/uat_test.go`
- **Verification:** `TestUATHeadingBlockDecode`, `TestUATNonTableYieldsNoItems`, `TestVocabularyDriftIsLowSeverityAndNonFatal`.
- **Committed in:** `0bd65f4`

---

**Total deviations:** 3 auto-fixed (3 blocking).
**Impact on plan:** All three were required to land the plan's own gates and acceptance criteria; no scope creep, no architectural change. One further discovery was deferred rather than fixed — see Issues Encountered.

## Issues Encountered

- **The ROADMAP bullet's checkbox status overrides the artifact-derived phase status, so the new `verified` rung is not what the real repository publishes for phases 1 and 2.** `mergeInventory` runs disk phases first and ROADMAP phases second, and `fillDisplay` takes `Status` from the later source, so `[x]` → `complete` wins over "every plan complete and verification passed" → `verified` (and phase 3 publishes `planned` although two of its five plans are complete). Pre-existing 03-02 merge precedence in `internal/gsd/roadmap.go`, which is outside every 03-03 task's file set, so it was not changed; the derivation itself is pinned by `TestDerivePhaseStatusVerificationRung`. Logged in `deferred-items.md` for a later plan to decide whether the declared status should keep outranking the derived one.
- **`TestFollowWatcherDeathIsLoud` (`test/follow_integration_test.go`) is flaky under full-suite load** — its 3-second output window is tight when `go test ./...` runs every package concurrently; it passes in isolation and is unrelated to this plan's files. Logged in `deferred-items.md`, not fixed (scope boundary).

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- 03-04 and 03-05 can read `Phase.Flags`, `Totals.Flags` and the three severity counters as final; the classifier's vocabulary questions have exactly one answer each and are asserted.
- The envelope now carries, per phase, `verification`, `uat` and `flags`, and project-wide `totals.flags` with `problemsLow`/`problemsMedium`/`problemsHigh`; 03-05's text presenter can render them without re-deriving anything.
- Drift is visible as data and as numbers: the drift fixture yields 7 unknown values (5 in phase 01 across the verification status, three verdicts and one result; 2 in phase 02 across the summary and UAT statuses) with no null or blank class for any value that was read.
- Open item for a later plan: the ROADMAP-versus-artifact phase-status precedence recorded in `deferred-items.md`.

## Self-Check

- Every created file verified on disk: `internal/gsd/vocabulary.go`, `internal/gsd/vocabulary_test.go`, `internal/gsd/flags.go`, `internal/gsd/flags_test.go`, the seven `internal/gsd/testdata/vocabulary-drift/` artifacts — FOUND.
- Every task commit verified in `git log`: `ba52197`, `0bd65f4`, `2559cb0` — FOUND.

## Self-Check: PASSED

---
*Phase: 03-gsd-parser-headless*
*Completed: 2026-09-14*
