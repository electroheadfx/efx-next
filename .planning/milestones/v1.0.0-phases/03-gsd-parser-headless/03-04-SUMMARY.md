---
phase: 03-gsd-parser-headless
plan: 03-04
subsystem: gsd-parser
tags: [go, parser, tolerance, degradation, severity, sanitization, symlink-refusal, read-only]

# Dependency graph
requires:
  - phase: 03-gsd-parser-headless
    plan: 03-03
    provides: "the vocabulary classifier, severityRank and the severity ladder helper the degraded-corpus ordering assertion reuses, and the flags/severity counters the envelope's partition claim rides on"
  - phase: 03-gsd-parser-headless
    plan: 03-02
    provides: "the plan/summary decode and the pairing rule the valid-beside-damaged fixture exercises"
  - phase: 03-gsd-parser-headless
    plan: 03-01
    provides: "the bounded scan walk, SplitFrontmatter, the frontmatterReadCap bounded read, the fingerprintFn test seam, and internal/gsd's Problem kinds and severities"
provides:
  - "internal/gsd/testdata/degraded/: the hand-written five-file damage corpus — malformed ROADMAP frontmatter, an unterminated STATE fence, a valid PLAN/SUMMARY pair beside a VERIFICATION outside every known set, and a declared phase with no directory as the state case"
  - "internal/gsd/tolerance_test.go: the eight-row damage matrix, the corpus inventory, the severity partition, the torn fallback over the corpus, the unreadable-root boundary, the cap/truncation suite, the A7 alias measurement and the empty-tree shapes"
  - "internal/gsd/frontmatter.go: frontmatterState (fmNoRegion/fmRegion/fmUnterminated/fmTruncated), classifyFrontmatterHead and the explicit truncation contract — a region past the cap is malformed@high naming the file and the cap, never an empty decode"
  - "internal/gsd/scan.go: the hardened walk — unsafeEntryName, symlink refusal by entry type before any Stat, os.Lstat everywhere a mode or size is read, and underDir's raw-`..`-before-filepath.Rel containment with a separator boundary"
  - "internal/gsd/walk_test.go: the walk-hardening proof in t.TempDir() — symlinked phase directory and artefact, a traversal-named entry, the containment predicate table, the canonical-key phase lookup, and the unreadable-artifact rows (symlink, verification, FIFO)"
  - "test/hostile_test.go: TestHostilePlanningContentStaysInert — the ROBUST-03 end-to-end proof that a hostile .planning/ tree is inert in both recap output modes with the sanitized payload asserted present"
affects: [03-05, phase-04]

# Actuals (#2632) — same estimateTokens scale as the plan's estimate (chars/4 over the realized diff).
actuals:
  tokens: 23110
  tasks: 3
  commits: 3
plan_head_before: ebd4efb4c83c503d7672a55d372287c4cadcefea

tech-stack:
  added: []
  patterns:
    - "Refusal is a skip plus exactly one unreadable problem at high severity; absence is never a problem — the 03-01 LOCK carried into the walk's three refusal classes"
    - "Containment order is fixed and shared with the watch package: reject a raw `..` component, then filepath.Rel, then a path-separator boundary — os.Lstat (never Stat) wherever a mode or size is read"
    - "The read cap bounds the frontmatter region only; its truncation is damage (malformed@high, naming file and cap), never a silently empty decode"
    - "A damage class becomes an assertion only when its row names a specific problem kind and severity and an explicit surviving-entity count — a row a nil-error check alone would satisfy is not a row"
    - "Every hostile-byte fixture re-reads its own stored bytes before asserting, so a green run cannot be the accidental result of a fixture that lost its escapes on write"

key-files:
  created:
    - internal/gsd/tolerance_test.go
    - internal/gsd/walk_test.go
    - "internal/gsd/testdata/degraded/ (ROADMAP, STATE, and the 01-alpha PLAN/SUMMARY/VERIFICATION)"
  modified:
    - internal/gsd/frontmatter.go
    - internal/gsd/scan.go
    - internal/gsd/phase.go
    - internal/gsd/gsd.go
    - internal/gsd/state.go
    - internal/gsd/verify.go
    - internal/gsd/uat.go
    - internal/gsd/problems.go
    - internal/gsd/uat_test.go
    - test/hostile_test.go

key-decisions:
  - "The live tree publishes one pre-existing malformed-frontmatter problem (.planning/phases/02-live-log-view/02-06-SUMMARY.md), so the plan's verification bullet \"reports no problems on the live tree\" cannot pass; proven identical at the plan's base commit ebd4efb, logged to WINDOWS.md and deferred-items.md, and deliberately not fixed because rewriting a finished phase-2 artifact would perturb phase 2's coverage fingerprint"
  - "A zero-byte artifact is a readable empty file, not an unreadable one: the EOF a read of it reports folds into \"no frontmatter region\" so it owes no problem, which is what makes the zero-byte rows of the matrix state rather than damage"
  - "The shared bounded reader classifies ROADMAP.md's and STATE.md's frontmatter even though no field of either region is read, because a damaged region is damage to report; a damaged STATE degrades to the empty State rather than publishing a body that may sit inside an unterminated region"
  - "A7's outcome is recorded rather than assumed: the decoder rejected the billion-laughs document (one malformed@high naming the plan) in 0.01s under the 5-second watchdog — the alias guard holds, and the bomb costs the plan its fields, never its place in the inventory"
  - "The phase directory was already looked up by canonical key over the harvested listing; the plan's \"path construction\" rule is therefore pinned by test (TestPhaseLookupNeverBuildsAPathFromRoadmapText) rather than changed, and the walk stays on os.ReadDir rather than filepath.WalkDir — the refusal is expressed on the entry's own type, which WalkDir's d.Type() feeds"
  - "os.Stat is kept for the .planning/ root itself, deliberately: a linked planning directory is read rather than refused, because D-05 forbids turning a readable project into an error"
  - "Hostile planning payloads drop `*` and `|`: stripEmphasis removes emphasis markers from ROADMAP bullets before matching and `|` splits a table row into cells, so a payload carrying them could never reach the model and an assertion about it would prove nothing — the PLAN copy rides the body title because yaml.v3 rejects raw control bytes in any scalar"

requirements-completed: [RECAP-04, ROBUST-03]

coverage:
  - id: D1
    description: "Every damage class the parser recognises — malformed frontmatter, unterminated fence, zero-byte file, missing frontmatter, valid-beside-damaged sibling, plan-less phase, torn tree — produces a complete model, a nil error and a correctly ranked problem"
    requirement: RECAP-04
    verification:
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestToleranceOverDamageClasses"
        status: pass
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestDegradedCorpusInventoryIsComplete"
        status: pass
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestSeverityOrderingOnDegradedTree"
        status: pass
    human_judgment: false
  - id: D2
    description: "The exit-code boundary is proved from both sides: artefact damage cannot move the exit code off 0 (the torn branch still publishes the final parse), and an unreadable .planning/ root returns a non-nil error which runRecap maps to exit 1 with nothing on stdout"
    requirement: RECAP-04
    verification:
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestTornDegradedTreeStillPublishesBothProblems"
        status: pass
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestUnreadableRootStillFails"
        status: pass
      - kind: integration
        ref: "efx-next recap --json on a chmod-000 .planning/ root: exit 1, 0 stdout bytes, `efx-next: open ...: permission denied` on stderr"
        status: pass
    human_judgment: false
  - id: D3
    description: "The 64 KB cap classifies truncation as malformed at high severity naming the file and the cap — never an empty decode — while a body larger than the cap with a valid frontmatter block decodes with status and must_haves intact"
    requirement: RECAP-04
    verification:
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestFrontmatterCapTruncationIsMalformed"
        status: pass
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestTruncatedFrontmatterKeepsItsIdentity"
        status: pass
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestOversizedBodyDecodesIntact"
        status: pass
    human_judgment: false
  - id: D4
    description: "RESEARCH A7 is discharged as a measurement: the billion-laughs document fits inside the cap, Parse returns nil-errored and bounded under a five-second watchdog, and the observed discharge is recorded"
    verification:
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestAliasExpansionIsNonFatal"
        status: pass
    human_judgment: false
  - id: D5
    description: "The empty edge resolves without damage: an empty .planning/, a zero-byte ROADMAP.md and a phase directory holding no plans each yield a complete model with slices marshalling as [] rather than null"
    requirement: RECAP-04
    verification:
      - kind: unit
        ref: "internal/gsd/tolerance_test.go#TestEmptyPlanningTreeShapes"
        status: pass
    human_judgment: false
  - id: D6
    description: "The walk never leaves its root: a symlinked phase directory, a symlinked artefact and a traversal-named entry are each refused as one unreadable@high problem per entry without aborting the parse, and the phase-directory lookup matches canonical keys over the harvested listing rather than joining ROADMAP text into a path"
    requirement: ROBUST-03
    verification:
      - kind: unit
        ref: "internal/gsd/walk_test.go#TestWalkRefusesSymlinkedEntries"
        status: pass
      - kind: unit
        ref: "internal/gsd/walk_test.go#TestRootContainmentRefusesTraversalPaths"
        status: pass
      - kind: unit
        ref: "internal/gsd/walk_test.go#TestPhaseLookupNeverBuildsAPathFromRoadmapText"
        status: pass
      - kind: unit
        ref: "internal/gsd/walk_test.go#TestUnreadableArtifactIsReportedAndSkipped"
        status: pass
    human_judgment: false
  - id: D7
    description: "A hostile .planning/ tree — ESC, OSC, C1 and DEL bytes in the ROADMAP phase name, the STATE status and blocker, a VERIFICATION verdict cell and a UAT result cell — is inert on stdout in both recap output modes, with the sanitized payload asserted present so an empty model cannot turn the test green"
    requirement: ROBUST-03
    verification:
      - kind: e2e
        ref: "test/hostile_test.go#TestHostilePlanningContentStaysInert"
        status: pass
    human_judgment: false

# Metrics
duration: 21min
completed: 2026-09-14
status: complete
---

# Phase 3 Plan 4: Tolerance and Walk Hardening Summary

**Every damage class the parser recognises — malformed or truncated frontmatter, torn tree, zero-byte files, an alias bomb, symlinked artefacts, a traversal-named entry, a ROADMAP token with `..`, an empty tree — drives `recap` end to end and is proven non-fatal, correctly ranked, and inert on stdout, with the walk unable to read a byte outside its root.**

## Performance

- **Duration:** 21 min
- **Started:** 2026-09-14T11:05:46Z
- **Completed:** 2026-09-14T11:26:41Z
- **Tasks:** 3
- **Files modified:** 17

## Accomplishments

- The damage corpus and the degradation matrix land: `internal/gsd/testdata/degraded/` carries five hand-readable files whose damage is obvious to a reviewer, and `tolerance_test.go` drives eight named damage classes through `Parse`, each asserting a specific problem kind and severity plus an explicit surviving-entity count so a parser that stopped at the first failure is red.
- The exit-code boundary is proved from both sides: the torn branch publishes the final parse with both problems present rather than blanking, and an unreadable `.planning/` root returns a non-nil error — verified by hand against a `chmod 000` root as exit 1, zero stdout bytes, one stderr line.
- The 64 KB cap's truncation semantics are explicit: `frontmatterState` distinguishes no-region, closed-region, unterminated and truncated, and a region past the cap is `malformed` at high severity naming the file and the cap — never an empty decode that would strip a plan of its identity while leaving it inventoried.
- RESEARCH A7 stops being an assumption: the billion-laughs document fits inside the cap and `Parse` returns nil-errored within 0.01s of the 5-second watchdog — the decoder rejected it with one `malformed`@high problem, so the bomb costs the plan its fields and never its place.
- The walk is hardened and proved: `unsafeEntryName`, symlink refusal captured from the entry type before any `Stat`, `os.Lstat` everywhere a mode or size is read, and `underDir`'s raw-`..`-before-`filepath.Rel` containment with a separator boundary — every refusal a skip plus exactly one `unreadable`@high, and absence still contributing nothing.
- `TestHostilePlanningContentStaysInert` closes ROBUST-03 for `.planning/` content: the fixture re-reads its own stored bytes, both output modes assert no C0 rune other than newline / no DEL / no C1 rune survives, and the sanitized payload is asserted present in the decoded model so a fixture that never reached the parser turns the test red.

## Task Commits

Each task was committed atomically:

1. **Task 1: The damage corpus — every degradable class exits 0 with a complete model** - `0455ca0` (feat)
2. **Task 2: Boundary — the 64 KB cap, the truncation semantics, and the measured alias limit** - `673b258` (feat)
3. **Task 3: Walk hardening and the hostile `.planning/` proof** - `6fda422` (feat)

**Plan metadata:** the final `docs(03-04): complete plan 03-04` commit (this SUMMARY + STATE.md + ROADMAP.md + REQUIREMENTS.md + WINDOWS.md + deferred-items.md).

## Files Created/Modified

- `internal/gsd/testdata/degraded/` - the five-file damage corpus: malformed ROADMAP frontmatter with a declared phase owning no directory, an unterminated STATE fence, a valid PLAN/SUMMARY pair, and a VERIFICATION whose status is outside every known set
- `internal/gsd/tolerance_test.go` - the eight-row matrix, the corpus inventory, the severity partition (no `medium` anywhere, counters summing to the list length), the torn fallback, the unreadable-root boundary, the cap/truncation/oversized-body suite, the A7 measurement and the empty-tree shapes
- `internal/gsd/frontmatter.go` - `frontmatterReadCap`'s explicit contract: `frontmatterState`, `classifyFrontmatterHead`, the truncated-region problem and the decode-failure problem kept distinct
- `internal/gsd/scan.go` - `unsafeEntryName`, `refusedDirEntry`, `refuseEntry`, the hardened `underDir`, symlink refusals in `readPhaseRoot` and `readMilestones`, and the extended walk doc
- `internal/gsd/walk_test.go` - the four walk-hardening proofs, all fixture trees built in `t.TempDir()` with `os.Symlink` and `syscall.Mkfifo` rows guarded by platform skips
- `test/hostile_test.go` - `hostilePlanningPayload`/`inertPlanningPayload` and `TestHostilePlanningContentStaysInert`, a sibling of the git-content proof reusing `planningFixture`, `runEf` and `assertNoControlRune`
- `internal/gsd/phase.go`, `gsd.go`, `state.go`, `verify.go`, `uat.go`, `problems.go`, `uat_test.go` - the call-site threading: the shared bounded reader classified onto ROADMAP/STATE/plan frontmatter, the two-value file lookups accumulating refusals, the sanitized `Problem.File`, and the symlink/`unsafeEntryName` branches in the phase walk

## Decisions Made

- The live tree publishes exactly one high-severity problem (`02-06-SUMMARY.md`, whose frontmatter carries a plain scalar starting with a backtick and so fails yaml.v3 at region line 19). Proven pre-existing by building the plan's base commit `ebd4efb` and re-running it against the same tree — identical output. Not fixed: the file is a finished phase-2 artifact and rewriting it would change its content hash and perturb phase 2's coverage fingerprint. Logged to `WINDOWS.md` (id 17) and `deferred-items.md`.
- A zero-byte artifact is a state, not damage: the EOF a read of it reports folds into "no frontmatter region" rather than becoming an `unreadable` problem, which is what the matrix's three zero-byte rows assert.
- The shared bounded reader classifies ROADMAP.md's and STATE.md's frontmatter even though no field of either region is read — a damaged region is damage to report — and a damaged STATE degrades to the empty `State` with one problem rather than publishing a body that may sit inside an unterminated region.
- A7 is discharged by measurement: decoder rejection, one `malformed`@high naming the plan, 0.01s under the watchdog. Either outcome would have discharged it; which one obtained is now recorded on the run.
- The phase-directory lookup was already canonical-key based over the harvested listing, so the plan's "path construction" rule is pinned by test rather than changed; the walk keeps `os.ReadDir` (not `filepath.WalkDir`), expressing the refusal on the entry's own type.
- `os.Stat` stays for the `.planning/` root itself: a linked planning directory is read deliberately, because D-05 forbids turning a readable project into an error.
- The hostile planning payload drops `*` and `|` — `stripEmphasis` removes emphasis markers before a ROADMAP bullet matches and `|` splits a table row — because a payload carrying them could never reach the model, and its PLAN copy rides the (never-decoded) body title since yaml.v3 rejects raw control bytes in any scalar.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Task 1 extended the shared bounded reader onto ROADMAP.md and STATE.md, beyond its declared file set**
- **Found during:** Task 1 (the damage corpus)
- **Issue:** The corpus's two headline damage classes are a malformed ROADMAP frontmatter and an unterminated STATE fence, but only PLAN frontmatter went through the classification path — `readRoadmap` ignored its region entirely and `readState` read the body even when the region had not closed, so neither fixture row could produce the problem it exists to assert.
- **Fix:** `classifyFrontmatterRegion` is called from `readRoadmap` (no field of the region is read, but damage is reported) and from `readState`, where a damaged region degrades the extract to the empty `State` with exactly one problem. The zero-byte `io.EOF` fold lives in `readFrontmatter`.
- **Files modified:** `internal/gsd/gsd.go`, `internal/gsd/state.go`, `internal/gsd/scan.go`
- **Verification:** `TestToleranceOverDamageClasses`'s "malformed ROADMAP frontmatter" and "unterminated STATE fence" rows, plus the three zero-byte rows.
- **Committed in:** `0455ca0`

**2. [Rule 3 - Blocking] Task 2 moved the cap's classification into `frontmatter.go` and threaded it through every reader**
- **Found during:** Task 2 (the boundary suite)
- **Issue:** The plan names `frontmatter.go` as the cap's home, but the bounded read still lived in `scan.go` with no way to distinguish "the fence never closed inside the budget" from "the region decoded but the YAML did not" — the distinction the plan's `<done>` requires, and which `phase.go`, `uat.go` and `verify.go` all needed to classify consistently.
- **Fix:** `frontmatterState`, `classifyFrontmatterHead` and the two distinct problem constructors landed in `frontmatter.go`; `scan.go` slimmed to the walk; `phase.go`, `uat.go` and `verify.go` read their regions through the one classifier.
- **Files modified:** `internal/gsd/frontmatter.go`, `internal/gsd/scan.go`, `internal/gsd/phase.go`, `internal/gsd/uat.go`, `internal/gsd/verify.go`
- **Verification:** `TestFrontmatterCapTruncationIsMalformed`, `TestTruncatedFrontmatterKeepsItsIdentity`, `TestOversizedBodyDecodesIntact`, plus `go test ./internal/gsd/...` green.
- **Committed in:** `673b258`

**3. [Rule 3 - Blocking] Task 3 threaded the refusal returns through `phase.go`, `verify.go`, `uat.go`, `problems.go` and `uat_test.go`**
- **Found during:** Task 3 (walk hardening)
- **Issue:** A refused artefact is a skip plus a problem, but `findVerificationFile` and `findUAT` returned a bare path, `decodePhaseDir` had no way to say "refused rather than absent", and `newProblem` left `Problem.File` unsanitized although it reaches stdout through the JSON envelope.
- **Fix:** the two lookups return `(string, []Problem)`; `readPhaseEntries` reports `unsafeEntryName` refusals through `refuseEntry`; `newProblem` sanitizes `File` the way it already sanitized `Message`; three `findUAT` call sites gained the second return.
- **Files modified:** `internal/gsd/phase.go`, `internal/gsd/verify.go`, `internal/gsd/uat.go`, `internal/gsd/problems.go`, `internal/gsd/uat_test.go`
- **Verification:** `TestUnreadableArtifactIsReportedAndSkipped` (symlinked plan, symlinked verification and FIFO rows), `TestWalkRefusesSymlinkedEntries`, and the full `go test ./internal/gsd/... -count=1`.
- **Committed in:** `6fda422`

**4. [Rule 1 - Bug] The hostile planning fixture's first payload could not reach the model at two of its five carriers**
- **Found during:** Task 3 (`TestHostilePlanningContentStaysInert`)
- **Issue:** The first payload reused `hostileSubject`, whose ` * | \ / _` tail is markdown-significant: `stripEmphasis` removes `*` before a ROADMAP bullet can match, and `|` splits the VERIFICATION truth row into five cells against its four-column header, so the verdict row was silently skipped and the test failed on `verification = &{Truths:[]}` — an assertion about a carrier that could never hold, which the plan's prohibition forbids.
- **Fix:** the planning fixture uses its own `hostilePlanningPayload` (the same four byte shapes minus `*` and `|`), the inert expectation written out independently rather than computed with the sanitizer under test; the git-content test's constants are untouched. The PLAN copy rides the body title because `yaml.v3` rejects raw control bytes in any scalar.
- **Files modified:** `test/hostile_test.go`
- **Verification:** `TestHostilePlanningContentStaysInert` green in both modes, with the fixture self-check re-reading all five planted files.
- **Committed in:** `6fda422`

---

**Total deviations:** 4 auto-fixed (3 blocking, 1 bug). One further discovery was deferred rather than fixed — see Issues Encountered.
**Impact on plan:** All four were required to land the plan's own gates and acceptance criteria; no scope creep, no architectural change. Deviation 3 is also a small security-correctness gain (`Problem.File` now sanitized like `Problem.Message`).

## Issues Encountered

- **The plan's verification bullet "reports no problems on the live tree" cannot pass on this repository, for a pre-existing reason outside this plan's file set.** `recap --json` exits 0 with a complete model but publishes exactly one `malformed-frontmatter`@high problem for `.planning/phases/02-live-log-view/02-06-SUMMARY.md`: its frontmatter carries a plain scalar beginning with a backtick (`` provides: `footerState`'s precedence list … ``), which yaml.v3 cannot start a plain scalar with, so the region fails to decode at line 19. Proven pre-existing by building the plan's base commit `ebd4efb` and running that binary against the same tree — identical one-problem output — so 03-04 introduced nothing here. Deliberately not fixed: the file is a finished phase-2 artifact and rewriting it would change its content hash and perturb phase 2's coverage fingerprint. Recorded in `WINDOWS.md` (id 17) and `deferred-items.md`.
- `TestFollowWatcherDeathIsLoud` (`test/follow_integration_test.go`) remains flaky under full-suite load; the full `go test ./... -count=1` run for this plan was green (all packages ok, `./test` 66.8s) with no flake observed. Logged in `deferred-items.md` by 03-03, not touched here (scope boundary).

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- RECAP-04 and ROBUST-03 are discharged with named tests: every kind the parser can emit (`torn`, `malformed-frontmatter`, `unreadable`, `vocabulary`) now has a test at its declared severity, and `medium` is proven unemitted on a corpus built to try.
- The walk's refusals and the cap's truncation semantics are final; 03-05's text presenter can render `problems[]` without re-deriving rank, and the phase-4 TUI inherits the same sanitized model.
- The full gate was re-run after the last task: `go vet ./...` clean, `GOPROXY=off go build ./...` exit 0, `go test ./... -count=1` exit 0, and the built binary against a `chmod 000` `.planning/` root exits 1 with zero stdout bytes.
- Open item for whoever re-opens phase 2 documentation: the backtick-leading scalar in `02-06-SUMMARY.md` is the live tree's one published problem, and any edit to that file must quote it.

## Self-Check

- Every created file verified on disk: `internal/gsd/tolerance_test.go`, `internal/gsd/walk_test.go`, the five `internal/gsd/testdata/degraded/` artifacts — FOUND.
- Every task commit verified in `git log`: `0455ca0`, `673b258`, `6fda422`, measured from the ledger base `ebd4efb4c83c503d7672a55d372287c4cadcefea` — FOUND.

## Self-Check: PASSED

---
*Phase: 03-gsd-parser-headless*
*Completed: 2026-09-14*
