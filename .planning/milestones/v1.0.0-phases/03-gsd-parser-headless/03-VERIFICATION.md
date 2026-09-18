---
phase: 03-gsd-parser-headless
verified: 2026-09-14T12:08:00Z
status: passed
score: 33/33 must-haves verified
covered_files:

  - .planning/REQUIREMENTS.md
  - .planning/ROADMAP.md
  - .planning/phases/03-gsd-parser-headless/03-01-PLAN.md
  - .planning/phases/03-gsd-parser-headless/03-01-SUMMARY.md
  - .planning/phases/03-gsd-parser-headless/03-02-PLAN.md
  - .planning/phases/03-gsd-parser-headless/03-02-SUMMARY.md
  - .planning/phases/03-gsd-parser-headless/03-03-PLAN.md
  - .planning/phases/03-gsd-parser-headless/03-03-SUMMARY.md
  - .planning/phases/03-gsd-parser-headless/03-04-PLAN.md
  - .planning/phases/03-gsd-parser-headless/03-04-SUMMARY.md
  - .planning/phases/03-gsd-parser-headless/03-05-PLAN.md
  - .planning/phases/03-gsd-parser-headless/03-05-SUMMARY.md
  - .planning/phases/03-gsd-parser-headless/03-CONTEXT.md
  - .planning/phases/03-gsd-parser-headless/03-REVIEW.md
  - .planning/phases/03-gsd-parser-headless/03-SECURITY.md
  - .planning/phases/03-gsd-parser-headless/03-VALIDATION.md
  - .planning/phases/03-gsd-parser-headless/deferred-items.md
  - cmd/efx-next/main.go
  - go.mod
  - go.sum
  - internal/gsd/flags.go
  - internal/gsd/flags_test.go
  - internal/gsd/frontmatter.go
  - internal/gsd/frontmatter_test.go
  - internal/gsd/gsd.go
  - internal/gsd/gsd_test.go
  - internal/gsd/model.go
  - internal/gsd/order.go
  - internal/gsd/order_test.go
  - internal/gsd/phase.go
  - internal/gsd/phase_test.go
  - internal/gsd/position.go
  - internal/gsd/position_test.go
  - internal/gsd/problems.go
  - internal/gsd/roadmap.go
  - internal/gsd/roadmap_test.go
  - internal/gsd/scan.go
  - internal/gsd/state.go
  - internal/gsd/state_test.go
  - internal/gsd/testdata/current/ROADMAP.md
  - internal/gsd/testdata/current/STATE.md
  - internal/gsd/testdata/current/phases/01-headless-foundation/01-01-PLAN.md
  - internal/gsd/testdata/current/phases/01-headless-foundation/01-01-SUMMARY.md
  - internal/gsd/testdata/current/phases/01-headless-foundation/01-VERIFICATION.md
  - internal/gsd/testdata/current/phases/02-live-log-view/02-01-PLAN.md
  - internal/gsd/testdata/current/phases/02-live-log-view/02-01-SUMMARY.md
  - internal/gsd/testdata/current/phases/02-live-log-view/02-HUMAN-UAT.md
  - internal/gsd/testdata/current/phases/02-live-log-view/02-UAT.md
  - internal/gsd/testdata/current/phases/02-live-log-view/02-VERIFICATION.md
  - internal/gsd/testdata/degraded/ROADMAP.md
  - internal/gsd/testdata/degraded/STATE.md
  - internal/gsd/testdata/degraded/phases/01-alpha/01-01-PLAN.md
  - internal/gsd/testdata/degraded/phases/01-alpha/01-01-SUMMARY.md
  - internal/gsd/testdata/degraded/phases/01-alpha/01-VERIFICATION.md
  - internal/gsd/testdata/empty/ROADMAP.md
  - internal/gsd/testdata/milestone-grouped/ROADMAP.md
  - internal/gsd/testdata/milestone-grouped/milestones/v0.1.0-ROADMAP.md
  - internal/gsd/testdata/milestone-grouped/milestones/v0.1.0-phases/01-scaffold/01-01-PLAN.md
  - internal/gsd/testdata/nested-plans/ROADMAP.md
  - internal/gsd/testdata/nested-plans/phases/01-flat-convention/01-01-PLAN.md
  - internal/gsd/testdata/nested-plans/phases/01-flat-convention/01-02-SUMMARY.md
  - internal/gsd/testdata/nested-plans/phases/01-flat-convention/plans/01-01-SUMMARY.md
  - internal/gsd/testdata/nested-plans/phases/01-flat-convention/plans/01-02-PLAN.md
  - internal/gsd/testdata/nested-plans/phases/02-decimal-parent/02-01-PLAN.md
  - internal/gsd/testdata/nested-plans/phases/02.1-decimal-child/02.1-01-PLAN.md
  - internal/gsd/testdata/nested-plans/phases/02.2-decimal-sibling/02.2-01-PLAN.md
  - internal/gsd/testdata/nested-plans/phases/02A-letter-suffix/02A-01-PLAN.md
  - internal/gsd/testdata/nested-plans/phases/03-next-integer/03-01-PLAN.md
  - internal/gsd/testdata/vocabulary-drift/ROADMAP.md
  - internal/gsd/testdata/vocabulary-drift/phases/01-drift/01-01-PLAN.md
  - internal/gsd/testdata/vocabulary-drift/phases/01-drift/01-UAT.md
  - internal/gsd/testdata/vocabulary-drift/phases/01-drift/01-VERIFICATION.md
  - internal/gsd/testdata/vocabulary-drift/phases/02-older-vintage/02-01-PLAN.md
  - internal/gsd/testdata/vocabulary-drift/phases/02-older-vintage/02-01-SUMMARY.md
  - internal/gsd/testdata/vocabulary-drift/phases/02-older-vintage/02-HUMAN-UAT.md
  - internal/gsd/tolerance_test.go
  - internal/gsd/uat.go
  - internal/gsd/uat_test.go
  - internal/gsd/verify.go
  - internal/gsd/verify_test.go
  - internal/gsd/vocabulary.go
  - internal/gsd/vocabulary_test.go
  - internal/gsd/walk_test.go
  - internal/render/recap.go
  - internal/render/recap_test.go
  - internal/render/recap_text.go
  - internal/render/recap_text_test.go
  - test/cli_contract_test.go
  - test/hostile_test.go
  - test/live_tree_test.go
  - test/network_test.go
  - test/readonly_test.go

covered_digest: "v1:sha256:1eacc4842bf46494afbbb5b6891f583687c026ea2809ede676322df1386b4e28"
behavior_unverified: 0
overrides_applied: 0
flagged_prohibitions: 28 # plan prohibition statements across five plans, every one `status: flagged-unverified` with no `verification:` tier in any plan. Non-authoritative LLM-judge verdicts in the Prohibitions Review below; per ADR-550 they are NOT absorbed into a `passed` verdict and require a human ratification, which is this report's one open human item.
human_verification:

  - test: "Ratify the 28 flagged prohibition statements (five families per plan) listed in the Prohibitions Review"
    expected: "Each family's verdict is confirmed (or a violation is reported). All 28 carry `status: flagged-unverified` with no `verification:` tier, so no deterministic enforcement exists and the verdicts below are non-authoritative LLM-judge results backed by the named tests, greps and code reads."
    why_human: "ADR-550 routes untiered/flagged prohibitions to an explicit human resolution rather than silent absorption into `passed`. The evidence is documented and reproducible, but ratification is a human act; 03-SECURITY.md covers the overlapping threat families (29 threats, 0 open) and does not itself ratify the must-NOT statements."
---

# Phase 03: GSD Parser (Headless) Verification Report

**Phase Goal:** The tool can deterministically read a project's `.planning/` artifacts into a complete, tolerant data model — no AI, no network — and expose it as `efx-next recap --json`.
**Verified:** 2026-09-14T12:08:00Z
**Status:** human_needed (all 33 truths verified; one human item open — the flagged-prohibition ratification)
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | `recap --json` at the repository root exits 0 and prints exactly one JSON object with a trailing newline: `schemaVersion` 1, `project.root` absolute, `phases[]` carrying the five ROADMAP-declared phases inventoried exactly once | ✓ VERIFIED | Built `/tmp/efx-next-verify`; run: exit 0, 215133 bytes, 1 newline, parses as one object; `phases` = `1,2,3,4,5` once each; `project.root=/Users/lmarques/Dev/efx-next`; `TestRecapCurrentRepository` passes |
| 2 | `recap` discovers its target through `git.Discover` from cwd; a run from any subdirectory reads the same tree; outside a repository it writes `efx-next: not a git repository` to stderr and exits 1 with no stdout | ✓ VERIFIED | Ran from `/Users/lmarques/Dev/efx-next/internal/gsd`: exit 0, stdout byte-identical to the root run; ran in `/tmp/outside-repo-check`: exit 1, 0 stdout bytes, that exact stderr line; `main.go:252-265` derives `root` from the discovered git dir |
| 3 | An unreadable `.planning/` root is the one non-flag input failure: `efx-next: <err>` on stderr, exit 1, nothing on stdout | ✓ VERIFIED | `scanTree` returns the error only for a missing-permission/non-directory root (`scan.go:120-135`); `TestUnreadableRootStillFails` passes (tolerance_test.go:456) |
| 4 | The ROADMAP scan is level- and layout-agnostic: headings at `##`/`###`/`####`, the flat layout, the milestone-grouped layout, and all three checkbox-bullet spellings parse | ✓ VERIFIED | `TestPhaseHeadingLevels`, `TestBulletVariants` (bold short-dash, dated double-dash, em-dash + `(INSERTED)`), `TestRoadmapLayoutDetection`, `TestParseMilestoneGroupedFixture` all pass; the efx-mux live run parsed a real milestone-grouped tree |
| 5 | Every ROADMAP section is optional: bullet-only, heading-only, neither, and declared-phase-with-no-directory each yield the right inventory and no problem entry | ✓ VERIFIED | `TestSectionOptionality` (four subtests) passes; the live tree's two directory-less phases produce no problem |
| 6 | Every string entering the model from `.planning/` passes `log.Sanitize` at parse time; no second sanitizer exists; a hostile tree is inert end to end in both output modes | ✓ VERIFIED | 79 `log.Sanitize` call sites across `roadmap.go`, `phase.go`, `state.go`, `verify.go`, `uat.go`, `vocabulary.go`, `problems.go`, `scan.go`; no strip/ANSI regex in `internal/render/recap*.go`; `TestHostilePlanningContentStaysInert` (json, text never, text always) passes and asserts both control-rune absence and sanitized-payload presence; `TestDecodedStringsAreSanitized` passes |
| 7 | Identifier scalars decode as raw strings: `1.0` stays `1.0`, `02` stays `02`, `"52.2"` stays `52.2` | ✓ VERIFIED | `TestRawScalarPreservesIdentifiers` passes; live envelope carries `"currentPhase": "03"` with the leading zero intact and `gsd_state_version`-derived `"1.0"` semantics |
| 8 | A tree that changes between fingerprint reads is never published as truth: 4-attempt budget, last snapshot parsed once more, `torn` problem at high severity, exit 0 with a complete model | ✓ VERIFIED | `gsd.go:55-75`; `TestTornTreeIsPublishedWithAProblem` (injected always-moving fingerprint) passes; direct observation: 40/40 `recap --json` runs returned complete valid JSON while a writer mutated `STATE.md` in a temp repo |
| 9 | STATE.md decodes into the D-03 extract (frontmatter scalars, Current Position, Blockers/Concerns, Pending Todos, resume pointer) with real values | ✓ VERIFIED | Live envelope `state` block matches `.planning/STATE.md` field-for-field (status `verifying`, position/phase/plan/status, 4 blockers, 0 todos, 4 progress counters); `TestStateExtractFromCurrentFixture`, `TestStateAbsentIsNotADamage` pass |
| 10 | Plan/summary discovery ports the producer predicates: root `<phase>-<nn>-PLAN.md`, nested `plans/`, delimited `PLAN.md`/`PLAN-<digits>.md` fallbacks; `-OUTLINE.md`, `.pre-bounce.md`, `-PLAN-REVIEW.md` excluded; canonical-stem pairing across conventions | ✓ VERIFIED | `phase.go:66-150` names each `plan-scan.cjs` rule; `TestPlanFilePredicates`, `TestPairingAcrossConventions`, `TestNestedConventionPairing` pass; live tree pairs 16/16 |
| 11 | `superseded` plans are excluded from the count and the denominator; a `blocked` summary is not countable; `halted` stays counted | ✓ VERIFIED | `isSupersededStatus`/`isCountableSummary` (`phase.go:425-446`); `TestSupersededIsExcludedFromBothCounts`, `TestBlockedSummaryIsNotCountable` pass |
| 12 | A phase is complete exactly when it has ≥1 recognised plan and its countable summaries ≥ plans — never the vacuous `0 >= 0` | ✓ VERIFIED | `TestZeroPlansIsNotVacuouslyComplete` passes; live text mirror prints `0 plans` for the two planless phases |
| 13 | Both `must_haves` shapes decode without failing the plan: map items (`path`/`provides`, `from`/`to`/`via`) and plain-string items both populate the model, a bare string is wrapped as a path, and neither shape produces a problem or changes the plan's status | ✓ VERIFIED | `TestMustHavesBothShapes`, `TestMustHaveItemUnion`, `TestNonMapMustHavesIsLowSeverity` pass; the live envelope carries the real 5 plans' truths/artifacts/keyLinks/prohibitions decoded from this phase's own plans |
| 14 | Plan frontmatter decodes permissively (`wave` int, `depends_on` in four spellings, `autonomous` bool); a decode failure keeps the plan in the inventory with one `malformed-frontmatter` problem | ✓ VERIFIED | `TestPlanFrontmatterDecode`, `TestMalformedPlanKeepsItsIdentity`, `TestMalformedSummaryKeepsItsPlace` pass; the live envelope's one problem is exactly the recorded `02-06-SUMMARY.md` case |
| 15 | The phase inventory is adjacency-correct on the ordered `phases[]` array: `02.1` between `02` and `02.2`, `02A` after `02` before `03` | ✓ VERIFIED | `TestComparePhaseOrder`, `TestCompareCorpusEdgeCases`, `TestNestedPlansFixtureOrder`, `TestSortPhasesCanonicalOrder` pass; the efx-mux live run shows `6.1` between `6` and `7` |
| 16 | A SUMMARY decodes at the full V9 shape (status, coverage[].verification[], human_judgment, the three actuals counters, key-files, requirements-completed) and every field is projected into the envelope with `wave`/`autonomous`/`summary` present-and-null | ✓ VERIFIED | `TestSummaryFrontmatterDecode`, `TestRecapEnvelopeProjectsPlans` pass; live envelope carries 16 plans each with a non-nil summary |
| 17 | VERIFICATION decodes status and score raw plus a best-effort `N/M` integer pair; the verdict table is key-anchored by header and tolerant of the four- and five-column forms; compound cells keep their raw text and success head; truth list and table are independent inputs | ✓ VERIFIED | `TestVerificationFrontmatterDecode`, `TestTruthTableColumnCountIndependent`, `TestTruthTableIsFoundByHeaderNotPosition`, `TestCompoundVerdictKeepsRawText`, `TestTruthListAndTableDisagree` pass; live phase 2 shows `score 33/33` → `scoreNum 33`, 29 truths |
| 18 | UAT decodes status and per-item results raw; the filename family is `<prefix>-UAT*.md` / `<prefix>-HUMAN-UAT*.md` case-insensitively with `UAT` before `HUMAN-UAT` before numbered variants; `quick/` and `debug/` are not searched | ✓ VERIFIED | `uat.go:49-115`; `TestUATFileFamilyRanking`, `TestUATFileFamilyLookup`, `TestUATItemDecode`, `TestFindUATNeverOpensATreeEntry` pass; live phase 2's UAT decodes with 2 items, `pass` classified `known` |
| 19 | Vocabulary classification is three-way — known, preserved-unknown, unreadable — and only the middle produces a problem, at low severity; the known sets are the four documented ones | ✓ VERIFIED | `vocabulary.go` known sets with their template citations; `TestKnownSetsClassify`, `TestVerdictClassOrdering`, `TestResultHeadStripsBrackets` pass |
| 20 | Structural damage always outranks vocabulary drift: `medium` is emitted by no rule, high is structural, low is drift, and the three severity counters sum to `totals.problems` | ✓ VERIFIED | `severityRank`; `TestSeverityLadder`, `TestSeverityOrderingOnDegradedTree`, `TestVocabularyDriftIsLowSeverityAndNonFatal` pass; live envelope: `problems 1 = low 0 + medium 0 + high 1` |
| 21 | The model carries per-phase and per-project roll-ups: `humanCheckpoints` (plans with `autonomous: false`), `verificationFailures` ({`gaps_found`,`failed_superseded`} only), `blockedUat` (`blocked` head incl. bracket forms), project totals the field-wise sum | ✓ VERIFIED | `flags.go`; `TestPhaseFlags`, `TestProjectFlagTotals`, `TestFailureAndBlockedSets` pass; live: phase 1 carries `humanCheckpoints: 1` (03-01 declares `autonomous: false`) and `totals.flags` matches the sum |
| 22 | Every recognised damage class is survivable and non-fatal: torn tree, malformed YAML in ROADMAP/STATE, unterminated fence, zero-byte artifact, no-frontmatter plan, >64 KB frontmatter, alias bomb — each exits 0 with one complete JSON object whose damage appears only in `problems[]` | ✓ VERIFIED | `TestToleranceOverDamageClasses` (8-row matrix), `TestDegradedCorpusInventoryIsComplete`, `TestFrontmatterCapTruncationIsMalformed`, `TestTruncatedFrontmatterKeepsItsIdentity`, `TestOversizedBodyDecodesIntact` all pass |
| 23 | The exit-code boundary is proved from both sides: artifact damage cannot move the exit code off 0, and an unreadable root still exits 1 with stderr and empty stdout | ✓ VERIFIED | `TestToleranceOverDamageClasses` asserts parse success for every damage row; `TestUnreadableRootStillFails` asserts the exit-1 path; observed outside-repo and unreadable-root behavior |
| 24 | The walk never leaves the discovered root: symlinked artifact, symlinked phase directory and root-escaping entry names are refused without following, without reading outside, without aborting; the phase lookup matches canonical keys harvested from the listing and never assembles a path from ROADMAP text | ✓ VERIFIED | `refusedDirEntry`/`readArtifact` Lstat-before-open (`scan.go:42-53,316-325`); `underDir` containment (`scan.go:343-354`); `TestWalkRefusesSymlinkedEntries`, `TestRootContainmentRefusesTraversalPaths`, `TestPhaseLookupNeverBuildsAPathFromRoadmapText`, `TestUnreadableArtifactIsReportedAndSkipped` pass |
| 25 | RESEARCH A7 stops being an assumption: the YAML alias-expansion limit is measured by a watchdog-bounded test and the document is non-fatal either way | ✓ VERIFIED | `TestAliasExpansionIsNonFatal` passes under its watchdog; the discharge (decoder rejection at high severity or clean completion) is logged by the test |
| 26 | The `empty` edge resolves without damage: empty `.planning/`, zero-byte ROADMAP.md, and a planless phase directory each yield a complete model with exit 0 and lists marshalling `[]` not `null` | ✓ VERIFIED | `TestEmptyPlanningTreeShapes`, `TestParseEmptyPlanning`, `TestRoadmapSections`-family pass; the `empty` fixture marshals `"Phases":[]`, `"Problems":[]` |
| 27 | Bare `recap` prints the designed sectioned report: header, then `Position`, `Phases`, `Attention` in that order with indented bodies; one line per phase with glyph, token, name and count; `0 plans` versus `N/M plans` | ✓ VERIFIED | Observed text output has the three literal headings in order, one line per phase with `✓`/`▸`/`○`, `5/5 plans` and `0 plans` forms; `TestRecapTextSectionsAndOrder`, `TestRecapTextHeaderForms`, `TestRecapTextGlyphs`, `TestRecapTextCounts`, `TestRecapTextAttentionLines` pass |
| 28 | The `Position` section is derived from the inventory, never the artifact's claim; STATE's own position stays on the model beside it; the rule is computed once in `internal/gsd` | ✓ VERIFIED | `position.go` (38 lines, one rule); `Project.Current`/`LastComplete` are pointers aliasing the inventory; `TestPositionDerivation`, `TestPositionPointersAliasTheInventory`, `TestPositionIgnoresStateCurrentPhase` pass; observed live output names Phase 4 current while STATE.md's own `current_phase: 03` stays published in the JSON |
| 29 | Colour is styling, never content: `recap`, `--color=never`, `--color=always` carry identical logical content after SGR stripping and the glyphs survive in all three | ✓ VERIFIED | Ran all three: stripped bytes identical, SGR present only in `always`, glyphs `✓ ▸ ○` present after stripping; `TestRecapTextColourEquivalence` passes |
| 30 | `recap` never wraps and never truncates; the report is pipe-friendly byte output with no terminal-width query, offset or TTY requirement | ✓ VERIFIED | `recap_text.go` uses rune counts and literal lines only; `TestRecapTextLongNameNeverTruncated` passes; the piped runs above produced the full report |
| 31 | `recap` and `recap --json` are strictly read-only on a real `.planning/` tree: `.planning/` digest byte-identical, no `.git` locks, index mtime and HEAD unmoved, `git status --porcelain` reproduced | ✓ VERIFIED | `TestReadOnly` subtests `recap` and `recap json` pass (digest before/after with nothing intervening); no write-mode open exists anywhere in `internal/gsd` |
| 32 | No network surface enters the binary's dependency graph: every `net`-prefixed member of the import closure is one of the two recorded pure-computation packages and `crypto/tls` is absent | ✓ VERIFIED | `TestBinaryHasNoNetworkDeps` passes against the real module graph under `GOPROXY=off` (176 packages, `net/netip` + `net/url` only, no `crypto/tls`); `GOPROXY=off go build ./...` exits 0; no `net`/`os/exec` import in `internal/gsd` |
| 33 | Running the parser against the two real artifact trees yields each tree's full inventory (criterion 4) | ✓ VERIFIED | This repository: `TestRecapCurrentRepository` passes (5 declared phases, 3 directories, 2 absent, 16 plans) and the manual run matches; efx-mux predecessor: `EFX_RECAP_LIVE_TREE=/Users/lmarques/Dev/efx-mux go test ./test/ -run TestRecapLiveTree` PASSES — 23 phases, 112 plans, 111 summaries, milestone-grouped, decimal `6.1` between `6` and `7`, both phase-directory roots (8 + 12 dirs) covered |

**Score:** 33/33 truths verified (0 present-but-behavior-unverified)

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `go.mod` / `go.sum` | Exactly one new direct dependency, `go.yaml.in/yaml/v3 v3.0.4`, resolvable `GOPROXY=off` | ✓ VERIFIED | Present as the only new direct require; no goldmark, no go-git, no second YAML module; offline build passes |
| `internal/gsd/gsd.go` | Package doc, `Parse(root) (Model, error)`, `fingerprintTree` | ✓ VERIFIED | 281 lines; guarded extract + torn publish + stat-only fingerprint |
| `internal/gsd/model.go` | `Model`, `Project`, `State`, `Roadmap`, `Phase`, `Totals`; slices `make`-built | ✓ VERIFIED | 391 lines; `TestEmptyPlanningTreeShapes` pins `[]`-not-`null` |
| `internal/gsd/problems.go` | `Problem` type, kind/severity vocabulary as constants | ✓ VERIFIED | 74 lines |
| `internal/gsd/frontmatter.go` | `SplitFrontmatter`, BOM/CRLF-tolerant, permissive decode preserving identifiers, 64 KB cap | ✓ VERIFIED | 303 lines |
| `internal/gsd/order.go` | `Compare`, `comparePhaseNum` port, phase-token grammar | ✓ VERIFIED | 289 lines incl. the milestone-form branch |
| `internal/gsd/scan.go` | Bounded walk, phase-dir filter, regular-file-only, symlink-refusing | ✓ VERIFIED | 369 lines with `underDir`/`readArtifact` |
| `internal/gsd/roadmap.go` | Heading/bullet/table scanners, layout A/B assembly | ✓ VERIFIED | 576 lines |
| `internal/gsd/state.go` | D-03 STATE extract only | ✓ VERIFIED | 206 lines; Performance Metrics/Accumulated Context excluded |
| `internal/gsd/phase.go` | Plan/summary predicates, pairing, status derivation, phase `complete` | ✓ VERIFIED | 989 lines; the largest decode unit |
| `internal/gsd/verify.go`, `uat.go`, `vocabulary.go`, `flags.go`, `position.go` | Verification/UAT decode, classifier, roll-ups, derived position | ✓ VERIFIED | 390 / 381 / 256 / 102 / 38 lines respectively |
| `internal/render/recap.go` | `recapSchemaVersion`, `WriteRecapEnvelope` independent of the log envelope | ✓ VERIFIED | 513 lines; `SetEscapeHTML(false)`; every slice `make`-built |
| `internal/render/recap_text.go` | `WriteRecapText(w, m, p)` sectioned mirror | ✓ VERIFIED | 197 lines; no derivation, no width query |
| `cmd/efx-next/main.go` | `runRecap` + `case "recap"` mirroring `runLog`'s order | ✓ VERIFIED | `main.go:52-53, 231-288`; placeholder listing removed |
| `internal/gsd/testdata/` | Current-vintage, milestone-grouped, nested-plans, vocabulary-drift, degraded, empty fixtures | ✓ VERIFIED | 36 fixture files, none over 64 KB |
| `test/hostile_test.go`, `cli_contract_test.go`, `readonly_test.go`, `network_test.go`, `live_tree_test.go` | The end-to-end acceptance surface | ✓ VERIFIED | All present; the named phase-3 tests pass |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `cmd/efx-next/main.go` runRecap | `git.Discover` → `gsd.Parse(root)` | `root := filepath.Dir(gitDir)` | WIRED | Code at `main.go:252-266`; observed: subdirectory run byte-identical to root run |
| `gsd.Parse` | `log.GuardedExtract` → `fingerprintFn` → `fingerprintTree` | stat-only walk (relpath, size, mtime, inode) | WIRED | `hashTree` reads no contents; `fingerprintFn` seam only in tests |
| `internal/gsd/*` | `log.Sanitize` | 79 call sites at model entry | WIRED | Grep-confirmed; no render-time stripping exists |
| `internal/render/recap.go` | `encoding/json` Encoder | `SetEscapeHTML(false)` | WIRED | `recap.go:345-347`; `TestWriteRecapEnvelopeKeepsHostileTextReadable` |
| `internal/gsd/position.go` | `internal/render/recap_text.go` | pointer identity against the model's own slice element | WIRED | `recapGlyph` compares `ph == m.Project.Current`; renderer derives nothing |
| `verify.go` / `uat.go` | `flags.go` | classifier decisions, never re-tested raw values | WIRED | `phaseFlags` reads `Verification.Status`, `UAT.Items[].Result` through `resultHead` |
| `vocabulary.go` | `problems[]` | the single `vocabulary` problem producer | WIRED | `vocabularyProblem` only call site; low severity fixed |
| `test/live_tree_test.go` | the two real trees | counted literals measured from the trees | WIRED | Both tests pass; the efx-mux one was executed by this verification |
| `test/hostile_test.go` | `log.Sanitize` at model entry | end-to-end inertness in both output modes | WIRED | Fixture self-check re-reads stored escapes before asserting |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| `recap --json` `phases[].plans[]` | plan frontmatter fields | real `*-PLAN.md` files under `.planning/phases/` | Yes — 16/16 plans and 16 summaries match `find` on disk; the five phase plan counts match the directories (5/6/5/0/0) | ✓ FLOWING |
| `recap --json` `phases[].verification` | `Verification` | real `*-VERIFICATION.md` | Yes — phase 2 reports `status: passed`, `score: 33/33 must-haves verified`, `scoreNum: 33`, 29 truths; phases 3-5 are correctly `null` | ✓ FLOWING |
| `recap --json` `phases[].uat` | `UAT` | real `*-UAT.md` / `*-HUMAN-UAT.md` | Yes — phase 2's two items decode with `pass` classified `known`; phases 3-5 `null` | ✓ FLOWING |
| `recap --json` `state` | `State` | real `STATE.md` | Yes — every scalar matches the file (status `verifying`, `03`, 4 blockers, 4 progress counters) | ✓ FLOWING |
| `recap --json` `roadmap` | `Roadmap` | real `ROADMAP.md` + `milestones/*-ROADMAP.md` | Yes — 5 phase ids from the real document; milestone list populated on the efx-mux tree | ✓ FLOWING |
| `recap --json` `problems[]` | `Problem` | artifact decode | Yes — the single entry is the recorded pre-existing `02-06-SUMMARY.md` malformed frontmatter, with a real message | ✓ FLOWING |
| `recap` text sections | model fields | the same model as the JSON arm | Yes — one arm parses, both presenters render; observed sections and counts match the envelope | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Build the deliverable | `go build -o /tmp/efx-next-verify ./cmd/efx-next` | exit 0 | ✓ PASS |
| `recap --json` on this repository | `/tmp/efx-next-verify recap --json` | exit 0, 1 line, valid JSON, 5 phases, 1 problem | ✓ PASS |
| Subdirectory parity | run from `internal/gsd` | byte-identical to the root run | ✓ PASS |
| Outside a repository | run in `/tmp/outside-repo-check` | exit 1, empty stdout, `efx-next: not a git repository` | ✓ PASS |
| Text mirror | `/tmp/efx-next-verify recap` | Position/Phases/Attention, glyphs, counts | ✓ PASS |
| Colour equivalence | `--color=never` vs `--color=always` vs default | identical after SGR strip; SGR only under `always` | ✓ PASS |
| Parse under a concurrent writer | 40 runs against a temp repo with a mutating `STATE.md` | 40/40 exit 0 with complete valid JSON, 0 failures | ✓ PASS |
| Phase unit + render suites | `go test ./internal/gsd/... ./internal/render/... -count=1` | ok (0.274 s / 0.299 s) | ✓ PASS |
| Full repository suite (once) | `go test ./... -count=1` | all 8 packages ok (0 failures) | ✓ PASS |
| Vet | `go vet ./...` | exit 0 | ✓ PASS |
| Offline build | `GOPROXY=off go build ./...` | exit 0 | ✓ PASS |
| Real-tree inventory (predecessor) | `EFX_RECAP_LIVE_TREE=/Users/lmarques/Dev/efx-mux go test ./test/ -run TestRecapLiveTree -count=1` | PASS: 23 phases, 112 plans, 111 summaries, 6.1 between 6 and 7 | ✓ PASS |
| Phase integration batch | `go test ./test/ -run 'TestCLIContract\|TestHostilePlanningContentStaysInert\|TestRecapCurrentRepository\|TestBinaryHasNoNetworkDeps\|TestReadOnly' -count=1` | all PASS | ✓ PASS |

### Probe Execution

| Probe | Command | Result | Status |
| ----- | ------- | ------ | ------ |
| (none declared) | `find scripts -path '*/tests/probe-*.sh'`; phase docs grep | No probe files exist and no plan/summary declares one | SKIPPED — no probes in this phase |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| RECAP-01 | 03-01, 03-02, 03-03, 03-05 | Recap deterministically parses `.planning/` artifacts (ROADMAP, STATE, phase PLAN/SUMMARY/VERIFICATION/UAT) — no AI, no network | ✓ SATISFIED | All artifact families decode and are projected (truths 1, 9, 16-18); `TestBinaryHasNoNetworkDeps` and `GOPROXY=off go build` prove no network surface; the two real-tree runs prove the deterministic read (criterion 4) |
| RECAP-04 | 03-02, 03-03, 03-04 | Tolerant parsing: torn/partial/malformed never blank; all ROADMAP sections optional; decimal ordering; both plan filename conventions; both `must_haves` shapes | ✓ SATISFIED | Truths 5, 8, 10, 13, 15, 22-24; the degradation matrix and the live-tree run at 40/40 under a concurrent writer |
| ROBUST-03 | 03-04 | Untrusted content sanitized at parse boundaries — terminal escape/OSC injection neutralized | ✓ SATISFIED | Truth 6; `TestHostilePlanningContentStaysInert` in both recap output modes; `TestDecodedStringsAreSanitized` |
| ROBUST-04 | 03-05 | Strictly read-only toward the repository and `.planning/` | ✓ SATISFIED | Truth 31; `TestReadOnly` recap/recap-json rounds; zero write-mode opens in `internal/gsd` |
| CLI-02 | 03-05 | Scriptable subcommands with plain-text and JSON output usable outside a TTY | ✓ SATISFIED | Truths 27-30; `TestCLIContract` recap subtests; observed piped text + JSON runs |

**Orphaned requirements:** none. `ROADMAP.md` maps exactly RECAP-01 and RECAP-04 to Phase 3 and both are claimed by plans; the three extra IDs the plans declare (ROBUST-03, ROBUST-04, CLI-02) are Phase-1-mapped and already Complete, re-exercised on the recap surface as their plan frontmatter says.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| `internal/gsd/roadmap.go` | 364 | `TBD` inside a quoted example (`"0/TBD"`) in a doc comment | ℹ️ Info | Not a debt marker: it documents how `ratioFromCells` treats a non-numeric denominator. No unreferenced TBD/FIXME/XXX exists in any phase file |
| `internal/gsd/roadmap.go` | 518-520 + `phase.go:308` | `phases[].status` is written as the derived rung then overwritten by the ROADMAP checkbox claim for bullet-named phases | ℹ️ Info (known, pre-recorded) | `03-REVIEW.md` CR-01 and `deferred-items.md` record this exactly; it does not contradict a phase success criterion (SC1's inventory and completion facts remain correct: `planCount`/`summaryCount` and the text mirror agree), and it was explicitly deferred by the wave-3 executor. Not re-raised as a gap |
| `internal/gsd/scan.go` | 199-204 | `*-ROADMAP.md` entries are appended to `roadmap.milestones[]` without the regular-file refusal its sibling branch applies | ℹ️ Info (known, pre-recorded) | `03-REVIEW.md` WR-01. A directory with that name is listed but contributes no phases; no byte outside the tree is ever read (`readArtifact` Lstat-refuses symlinks, `underDir` contains the path), so no must-have truth or prohibition is contradicted. Not re-raised as a gap |

No stubs, no placeholder prose, no empty implementations found in the 39 changed implementation/test files.

### Prohibitions Review (must-NOT checks)

**unverified-prohibition — human review recommended.** All 28 prohibition statements across the five plans (8 + 5 + 6 + 4 + 5) carry `status: flagged-unverified` and **no `verification:` field in any plan frontmatter** — there is no test-tier item and no wired deterministic enforcement for any of them, so under the ADR-550 fail-closed default every one stays *flagged*, never green. The verdicts below are non-authoritative LLM-judge results backed by the greps, code reads and test runs named. They require the ratification listed in Human Verification Required.

| # | Family (plans) | Verdict | Evidence |
| --- | --- | --- | --- |
| 1 | Never write to the repository or `.planning/` (03-01-1, 03-02-4, 03-03-6, 03-05-4) | not violated | Zero `os.Create`/`os.OpenFile`/`WriteFile`/`Mkdir` matches in `internal/gsd`; `TestReadOnly` recap rounds compare the recursive digest with nothing intervening; no write path exists in `main.go`'s `runRecap` |
| 2 | No AI call, no network, no subprocess output in the parse path (03-01-2) | not violated | No `net`/`os/exec` import under `internal/gsd`; `os/exec` appears only in `internal/git` (the argv-only discovery/log seam); `TestBinaryHasNoNetworkDeps` passes (no `crypto/tls`) |
| 3 | No second sanitizer in `internal/gsd` (03-01-3, 03-02-5) | not violated | 79 `log.Sanitize` call sites at model entry; no strip/ANSI-removal regex in any `internal/render/recap*` file |
| 4 | Unknown vocabulary never dropped, coerced, or reported as damage (03-01-4, 03-03-1) | not violated | `classifyValue` preserves the raw string and emits exactly one low `vocabulary` problem; `TestKnownSetsClassify`, `TestVocabularyDriftIsLowSeverityAndNonFatal` |
| 5 | Artifact-level failure never reaches `main` as a non-zero exit (03-01-5, 03-04-3) | not violated | `Parse` returns an error only for an unreadable root/scan failure; every damage row of `TestToleranceOverDamageClasses` parses clean; `TestUnreadableRootStillFails` proves the reserved exit-1 path |
| 6 | Derived state computed exactly once inside `internal/gsd` (03-01-6, 03-05-1) | not violated | `derivePlanStatus`/`derivePhaseStatus`/`derivePosition` live only in `internal/gsd`; `recap_text.go` formats model fields and compares pointers, deriving nothing. (The CR-01 field-overwrite is a published-value ambiguity inside `internal/gsd` itself, not a presenter re-derivation) |
| 7 | `recap` must not grow a `--path` flag (03-01-7) | not violated | `runRecap` defines only `--json` and `--color`; discovery is the single `git.Discover` rule |
| 8 | goldmark must not enter `go.mod` (03-01-8) | not violated | `go.mod` has no goldmark; the only new direct requirement is `go.yaml.in/yaml/v3 v3.0.4` |
| 9 | Plan/summary predicates are ports; excluded-name set stays the producer's (03-02-1) | not violated | `excludedPlanName` is exactly `-OUTLINE.md` / `.pre-bounce.md` / `-PLAN-REVIEW.md`; each predicate names its `plan-scan.cjs` rule; `TestPlanFilePredicates` |
| 10 | `superseded` never counted; `blocked` summary never countable (03-02-2) | not violated | `isSupersededStatus`/`isCountableSummary`; `TestSupersededIsExcludedFromBothCounts`, `TestBlockedSummaryIsNotCountable` |
| 11 | A decode failure never removes a plan from its phase (03-02-3) | not violated | `TestMalformedPlanKeepsItsIdentity`, `TestMalformedSummaryKeepsItsPlace` (identity, pairing and inventory position kept) |
| 12 | No table parsed by column count (03-03-3) | not violated | `decodeTruthTable`/`scanProgressTable` are header-keyed; `TestTruthTableColumnCountIndependent`, `TestTruthTableIsFoundByHeaderNotPosition`, `TestProgressTableIsColumnCountIndependent` |
| 13 | `score` never re-serialised from its derived integers (03-03-4) | not violated | `jsonRecapVerification` publishes `Score` raw beside the additive `ScoreNum`/`ScoreDen`; live phase 2 shows both |
| 14 | kind/severity never inferred from a value's position in a known set (03-03-5) | not violated | Every classification is a `map[string]bool` lookup; `severityRank` is a separate explicit ladder |
| 15 | Walk never follows a symlink out of `.planning/`; no unchecked path from untrusted text (03-04-1) | not violated | `refusedDirEntry` reads the symlink bit off the listing before any stat; `readArtifact` Lstat-refuses non-regular files; `underDir` runs before every read; `TestWalkRefusesSymlinkedEntries`, `TestRootContainmentRefusesTraversalPaths` |
| 16 | No committed fixture exceeds 64 KB (03-04-2) | not violated | `find internal/gsd/testdata -type f -size +64k` returns nothing |
| 17 | Hostile-content test never satisfiable by an empty model (03-04-4) | not violated | The test re-reads each planted file and fails if the escape bytes were lost, and asserts the sanitized payload's presence alongside control-rune absence |
| 18 | `recap` never acquires a terminal-width query, pager, horizontal offset or truncation (03-05-2) | not violated | `recap_text.go` writes literal lines and rune-counted padding only; no lipgloss width call, no pager |
| 19 | Colour never carries meaning; no glyph delivered as an escape (03-05-3) | not violated | Glyph constants are characters styled through `render.Style`; `TestRecapTextColourEquivalence` and the observed stripped-byte identity |
| 20 | The live-tree test is never silently skipped (03-05-5) | not violated | The skip message names `EFX_RECAP_LIVE_TREE` and what the skip costs; `TestRecapCurrentRepository` is unconditional and was observed to run |

No family was found in violation.

### Human Verification Required

#### 1. Ratify the flagged prohibition statements

**Test:** Review the 28 prohibition statements (20 families) in the Prohibitions Review above and confirm each family's verdict, or report a violation.
**Expected:** Every family confirmed not violated, or a deviation accepted/reported explicitly.
**Why human:** ADR-550 routes untiered/flagged prohibitions to an explicit human resolution rather than silent absorption into a `passed` verdict. All 28 statements carry `status: flagged-unverified` and none carries a `verification:` tier, so the verdicts above are non-authoritative LLM-judge results; the ratification itself is a human act. (`03-SECURITY.md` covers the overlapping threat families — 29 threats, `threats_open: 0` — but does not itself ratify the must-NOT statements.)

### Gaps Summary

No gaps. Every truth resolved to VERIFIED; every artifact exists, is substantive, is wired, and carries data flowing from the real `.planning/` files; every key link is wired; no blocker anti-patterns and no debt markers exist. The two pre-recorded review findings (CR-01, WR-01) were re-examined against the codebase and do not contradict any success criterion, truth, artifact or prohibition; they remain recorded in `03-REVIEW.md` and `deferred-items.md` for Phase 4 or a follow-up.

The one open item is procedural: the 28 flagged prohibitions require the human ratification above, which is why the status is `human_needed` rather than `passed`.

---

_Verified: 2026-09-14T12:08:00Z_
_Verifier: Claude (gsd-verifier)_
