---
phase: 03-gsd-parser-headless
plan: 03-01
subsystem: gsd-parser
tags: [go, parser, roadmap, json-envelope, tracer, yaml, read-only]

# Dependency graph
requires:
  - phase: 01-headless-foundation
    provides: "internal/log's bounded window, GuardedExtract/ErrTornRead and the parse-boundary Sanitize filter"
  - phase: 02-live-log-view
    provides: "internal/git.Discover + ErrNotARepo, and internal/render's ProfileFrom and envelope conventions"
provides:
  - "internal/gsd.Parse(root): the model, the bounded read-only walk, the canonical phase inventory over both ROADMAP layouts and the D-03 STATE extract"
  - "render.WriteRecapEnvelope + recapSchemaVersion 1: the recap JSON contract with its always-present problems array"
  - "efx-next recap --json, the two-valued exit contract, the torn-read publish-with-problem policy and the comparePhaseNum port"
affects: [03-02, 03-03, 03-04, 03-05]

# Actuals (#2632) — same estimateTokens scale as the plan's estimate (chars/4 over the realized diff).
actuals:
  tokens: 33156
  tasks: 3
  commits: 2
plan_head_before: 624be5a2f78dd898d456abc30a580a0f82944816

tech-stack:
  added: ["go.yaml.in/yaml/v3 v3.0.4 (permissive frontmatter decode only; identifiers are re-read raw)"]
  patterns:
    - "Single sanitize site: every artifact string passes log.Sanitize at model entry, never at render time"
    - "Degradation never changes the exit code: a torn tree is published with a problem, not an error"
    - "Whole-object JSON marshalling with SetEscapeHTML(false) and make()-built slices so every empty collection is []"
    - "Header-keyed markdown table parsing: a row's shape is read through its header, never assumed"
    - "Canonical-key merge: bullets, detail headings, per-milestone files and phase directories feed one map"

key-files:
  created:
    - internal/gsd/model.go
    - internal/gsd/problems.go
    - internal/gsd/frontmatter.go
    - internal/gsd/order.go
    - internal/gsd/scan.go
    - internal/gsd/roadmap.go
    - internal/gsd/state.go
    - internal/render/recap.go
    - "internal/gsd/testdata/current/ (trimmed flat-layout snapshot)"
    - "internal/gsd/testdata/empty/ROADMAP.md"
    - "internal/gsd/testdata/milestone-grouped/ (layout-B shape pin)"
  modified:
    - cmd/efx-next/main.go
    - go.mod
    - go.sum

key-decisions:
  - "Task 1 checkpoint resolved by the user as 'Approve both as specified': D-05's two-valued exit contract and D-10's git-dir-derived discovery ship as planned"
  - "State.Position is a struct (phase, plan, status, lastActivity), matching 03-RESEARCH Pattern 1's shape rather than a bare list"
  - "DeclaredPlans/DeclaredComplete (what the ROADMAP claims) stay separate from PlanCount/SummaryCount (what the artifacts prove)"
  - "Phase/Plan fields land forward-compatibly: no Plan.Summary string (03-02 adds it), no Totals.Flags (03-03) and no Phase.Complete (03-02)"
  - "Per-milestone ROADMAP files are re-listed from disk rather than opened through the sanitized MilestoneRef.File, so a hostile filename is never turned into a path"
  - "The placeholder text listing lives in cmd/efx-next/main.go (writeRecapList) because 03-05's file list owns main.go: the sectioned mirror replaces it in place"
  - "Two spellings of one canonical phase compare equal (02 == 2); the raw-string tiebreak is confined to the both-unparseable branch"
  - "Checkbox bullets only count as phases when the token is followed by ':' or end-of-line, so a `- [x] 01-01-PLAN.md` checklist entry can never mint a phantom phase"
  - "Detail sections are matched on the emphasis-stripped lines but read from the raw ones, because the `**Goal**:` labels carry their own emphasis"

patterns-established:
  - "Bounded read-only walk: os.ReadDir on fixed roots, os.Lstat before every read, no symlink followed, no os.Getwd"
  - "Test seam by package variable (fingerprintFn) so the production call site stays a direct call"
  - "Fixture discipline: testdata carries artifact files only, copied into a temp project root by fixtureRoot"

requirements-completed: [RECAP-01]

coverage:
  - id: D1
    description: "`efx-next recap --json` prints one JSON envelope: schemaVersion 1, an always-present problems array, the phase inventory, exit 0 inside a repository and exit 1 with `not a git repository` outside one"
    requirement: RECAP-01
    verification:
      - kind: unit
        ref: "internal/render/recap_test.go#TestWriteRecapEnvelopeEmptyModel"
        status: pass
      - kind: unit
        ref: "internal/render/recap_test.go#TestWriteRecapEnvelopeKeepsHostileTextReadable"
        status: pass
      - kind: e2e
        ref: "go build -o /tmp/efx-recap ./cmd/efx-next && /tmp/efx-recap recap --json | python3 -c 'assert m[\"schemaVersion\"]==1; assert len(m[\"phases\"])>=5; assert m[\"problems\"]==[]'"
        status: pass
      - kind: e2e
        ref: "cd /tmp && /tmp/efx-recap recap --json  # exit 1, empty stdout, `efx-next: not a git repository`"
        status: pass
    human_judgment: false
  - id: D2
    description: "The `.planning/` parser: both ROADMAP layouts, the three bullet spellings, section optionality, the D-03 STATE extract and the torn-read publish policy"
    requirement: RECAP-01
    verification:
      - kind: unit
        ref: "internal/gsd/gsd_test.go#TestParseCurrentFixture, TestParseMilestoneGroupedFixture, TestParseEmptyPlanning, TestTornTreeIsPublishedWithAProblem"
        status: pass
      - kind: unit
        ref: "internal/gsd/roadmap_test.go#TestRoadmapLayoutDetection, TestPhaseInventoryFromBothSources, TestBulletVariants, TestCanonicalKeyCollapsesZeroPadding, TestSectionOptionality, TestProgressTableIsColumnCountIndependent, TestPhaseHeadingLevels"
        status: pass
      - kind: unit
        ref: "internal/gsd/state_test.go#TestStateExtractFromCurrentFixture, TestStateAbsentIsNotADamage"
        status: pass
    human_judgment: false

duration: 11min
completed: 2026-09-14
status: complete
---

# Phase 3 Plan 1: `recap --json` prints one model end to end Summary

**A read-only `.planning/` parser (both ROADMAP layouts, canonical phase inventory, D-03 STATE extract) published as one `recap --json` envelope with its own schemaVersion and an always-present `problems` array.**

## Performance

- **Duration:** 11 min (measured from the first artifact write; the pre-compaction start timestamp was lost to the session boundary)
- **Started:** 2026-09-14T10:06:00Z
- **Completed:** 2026-09-14T10:17:46Z
- **Tasks:** 3 (Task 1 resolved by the user's checkpoint decision, Tasks 2 and 3 executed)
- **Files modified:** 26 (24 created, 3 modified; `go.mod`/`go.sum` counted once)

## Accomplishments

- `internal/gsd` exists as the recap's domain tier: `Parse(root)` walks `.planning/` with a bounded, symlink-refusing, read-only traversal, sanitizes every string once at model entry, and never calls `os.Getwd`.
- The phase inventory is canonical-key keyed, so ROADMAP bullets, detail headings, per-milestone `milestones/*-ROADMAP.md` files and phase directories under both `.planning/phases/` and `.planning/milestones/*-phases/` merge into one entry — proven on a shape pin of the predecessor's milestone-grouped tree.
- The two-valued exit contract holds: 0 for every read that ran (clean, empty, torn, malformed, missing artifacts, all surfaced in `problems[]`) and 1 only for a rejected invocation or an unreadable `.planning/` root; outside a repository the copy exits 1 with `efx-next: not a git repository` and zero bytes on stdout.
- A tree whose fingerprint never settles is published with a `torn` problem at high severity rather than failing, and the model still carries its parsed phases.

## Task Commits

Each task was committed atomically:

1. **Task 1: Confirm the two one-way doors this phase publishes** - no commit (checkpoint:decision, resolved by the user before dispatch: "Approve both as specified")
2. **Task 2: `efx-next recap --json` prints one model end to end** - `f2c67e2` (feat)
3. **Task 3: Layout B, per-milestone ROADMAPs, and section optionality** - `5b2ee9b` (feat)

**Plan metadata:** (this SUMMARY's commit, below)

_Measured from the plan ledger `$(git rev-parse --git-dir)/gsd-plan-head-before-03-01` = `624be5a2f78dd898d456abc30a580a0f82944816`: `git rev-list --count` = 2._

## Files Created/Modified

- `internal/gsd/gsd.go` - Package invariants, `Parse` with the torn-read publish policy, the ROADMAP read wiring, the stat-only `fingerprintTree`
- `internal/gsd/model.go` - `Model`, `Project`, `Phase`, `Plan`, `State`, `Position`, `RawProgress`, `Roadmap`, `Totals`, `RecomputeTotals`
- `internal/gsd/problems.go` - Problem kinds and severities (with `medium` declared and emitted by no rule), `newProblem`, `Model.AddProblem`
- `internal/gsd/frontmatter.go` - BOM/CRLF-tolerant `SplitFrontmatter`, the permissive `decodeFrontmatter`, and `rawScalar` (which is what preserves `1.0`, `02` and `"52.2"` as written)
- `internal/gsd/order.go` - The pinned phase-token grammar, `ParsePhaseToken`, `Compare` (the `comparePhaseNum` port), `canonicalPhaseKey`, `SortPhases`
- `internal/gsd/scan.go` - The bounded walk over `.planning/`, `phases/`, `milestones/*-phases/` and `milestones/*-ROADMAP.md`, plus per-artifact reads
- `internal/gsd/roadmap.go` - Layout detection, the bullet/heading/detail-section scanners, the header-keyed progress table and the canonical merge
- `internal/gsd/state.go` - The D-03 STATE extract: frontmatter scalars, Current Position, Blockers/Concerns, Pending Todos, resume pointer
- `internal/gsd/*_test.go` - `gsd`, `order`, `frontmatter`, `state` and `roadmap` suites (26 test functions), including the torn-seam test
- `internal/gsd/testdata/current/` - Flat-layout shape pin: ROADMAP, STATE, one phase directory with a plan and its summary
- `internal/gsd/testdata/empty/ROADMAP.md` - A ROADMAP with no phase content
- `internal/gsd/testdata/milestone-grouped/` - Layout-B shape pin: a `## Milestones` root, one `v0.1.0-ROADMAP.md` with two detail headings (one decimal + INSERTED) and a matching phase directory
- `internal/render/recap.go` - `recapSchemaVersion = 1`, the envelope mirror types and `WriteRecapEnvelope`
- `internal/render/recap_test.go` - The empty-model `[]`-not-`null` contract and the `SetEscapeHTML(false)` proof
- `cmd/efx-next/main.go` - `recap` subcommand: flag parsing, `render.ProfileFrom`, `git.Discover` → `root := filepath.Dir(gitDir)`, `gsd.Parse`, envelope or placeholder listing
- `go.mod` / `go.sum` - The single new direct requirement `go.yaml.in/yaml/v3 v3.0.4`

## Decisions Made

- **Task 1's decision, as approved by the user:** D-05's two-valued exit contract (0 = the read ran, 1 = the invocation or `.planning/` root was unusable) and D-10's rule that the project root is derived from `git rev-parse --absolute-git-dir`, never `os.Getwd`, and that no `--path` flag exists. Both shipped as specified; `runRecap` derives `filepath.Dir(gitDir)` and the parity of a run from a subdirectory was verified end to end.
- **`State.Position` is a struct**, not a `[]string`: 03-RESEARCH Pattern 1 publishes `"position": {...}` and the D-03 extract names four labelled lines.
- **Declared vs derived counts stay apart:** `DeclaredPlans`/`DeclaredComplete` carry what the ROADMAP or its progress table claims; `PlanCount`/`SummaryCount` carry what the artifacts prove. Neither replaces the other.
- **Forward-compatible shape:** `Plan` carries no summary field and `Totals` carries no flags yet, because 03-02 (plan inventory) and 03-03 (flags sweep) own those additions; adding them now would publish a field no rule fills.
- **The placeholder text listing lives in `main.go`** (`writeRecapList`), not in `recap.go`: 03-05's file list owns `main.go`, so the sectioned mirror replaces the placeholder in place instead of leaving dead code behind.
- **`Compare` treats two spellings of one canonical phase as equal** (`02` == `2`): every distinguishing component is already compared, and the raw-string tiebreak exists only in the both-unparseable branch, where a tie can actually occur.
- **The checkbox-bullet regex requires the token to be followed by `:` or end-of-line**, mirroring gsd-core's own `[:\s]` boundary. Without it, a `Plans:` checklist (`- [x] 01-01-PLAN.md — ...`) would mint a phantom phase per plan file.
- **Detail sections are matched on the emphasis-stripped lines and read from the raw lines.** Headings must match through `**bold**`, but the detail labels *are* bold, so stripping them would hide `**Goal**:` from the reader.
- **Per-milestone files are re-listed from disk** in `readMilestoneRoadmaps` rather than opened through `MilestoneRef.File`: that field is sanitized (it is published), and a path must never be derived from sanitized text.
- **`Roadmap.Layout` is upgraded to `milestone-grouped` whenever a `milestones/*-ROADMAP.md` exists**, whatever the root document's own heading shape.
- **No shared usage text was added** for the new subcommand: none exists (only the flag package's auto-usage and the unknown-command message), and Task 2's acceptance criteria freeze `runLog`, `runFollow` and `runTUI`. The subcommand is discoverable through the unknown-command message's existing wording.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] The detail-section reader never saw the detail labels**

- **Found during:** Task 3 (Layout B and section optionality)
- **Issue:** `scanRoadmapDocument` matched headings *and* read section bodies from the same emphasis-stripped line set, so `**Goal**:` became `Goal:` and every detail label failed its pattern. `Goal`, `Mode`, `Requirements` and `Success Criteria` were silently empty on both fixtures — invisible in Task 2 because no test asserted them.
- **Fix:** Headings are matched on the stripped lines; the section bodies are read from the raw lines. Both are passed to `scanPhaseHeadings`, and the emphasis helper became a copy-returning `stripEmphasisLines`.
- **Files modified:** `internal/gsd/roadmap.go`
- **Verification:** `TestPhaseInventoryFromBothSources` and the new `Goal`/`Mode`/`SuccessCriteria` assertions in `TestParseCurrentFixture`; the milestone-grouped fixture probe returned goal `User launches the app...`, mode `mvp`, 2 requirements, 2 criteria.
- **Committed in:** `5b2ee9b`

**2. [Rule 1 - Bug] `Compare` broke its own zero-padding contract**

- **Found during:** Task 2 (writing `order_test.go`)
- **Issue:** The final branch returned `strings.Compare(a, b)`, so `Compare("02", "2")` returned `-1` where the ported `comparePhaseNum` semantics require `0` — two spellings of one phase would not be equal, and the required table assertion failed.
- **Fix:** The final branch returns `0`; the raw-string tiebreak stays in the both-unparseable branch and the doc comment says why.
- **Files modified:** `internal/gsd/order.go`
- **Verification:** `TestComparePhaseOrder` asserts `02` == `2`, `02.1` == `2.1`, `02.10` == `2.10` plus antisymmetry across the whole table.
- **Committed in:** `f2c67e2`

**3. [Rule 3 - Blocking] Wired the per-milestone read in a file Task 3 did not list**

- **Found during:** Task 3
- **Issue:** Task 3's `<files>` list names `roadmap.go` and `scan.go` but not `gsd.go`, which owns `readRoadmap` — the only place the root document and the per-milestone documents can be merged into one inventory.
- **Fix:** The merge (milestone read, layout upgrade, deduplicated `PhaseIDs`) landed in `readRoadmap` in `internal/gsd/gsd.go`, and the file is committed as part of Task 3. Moving the function to dodge the file list would have made a larger, noisier diff for no behavioural gain.
- **Files modified:** `internal/gsd/gsd.go`
- **Verification:** `TestRoadmapLayoutDetection`, `TestPhaseInventoryFromBothSources` and `TestParseMilestoneGroupedFixture`; `go vet ./...` clean.
- **Committed in:** `5b2ee9b`

---

**Total deviations:** 3 auto-fixed (2 Rule 1 bugs, 1 Rule 3 blocking).
**Impact on plan:** All three were necessary for correctness — two silent empties and one file-list gap. No scope creep: no feature, endpoint or artifact beyond the plan's 26 files was added.

## Issues Encountered

- The fixture layout question (does a fixture contain `.planning/` or *is* it `.planning/`?) was resolved by storing fixtures as the `.planning` tree itself and having `fixtureRoot` copy them into `<tmp>/.planning`, so no fixture carries a second level and nothing is ever written into `testdata/`.
- `GOPROXY=off go mod tidy` was required to prove the single new module resolves from the local cache: `go.yaml.in/yaml/v3 v3.0.4` (v3.0.2, the version CLAUDE.md names, is not in the cache).
- One test-writing error was corrected in place: `TestWriteRecapEnvelopeEmptyModel` first asserted `requirements`/`successCriteria` keys on a zero model, which has no phase object to carry them; the assertions moved to the phase-carrying test.

## Known Stubs

| Stub | File | Reason |
|------|------|--------|
| `writeRecapList` prints one line per phase instead of the designed text mirror | `cmd/efx-next/main.go` | Intentional and named by the plan: 03-05 replaces this listing with `render.WriteRecapText`'s sectioned mirror. The `--json` path is complete; only the human-readable rendering is provisional. |

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- Ready for 03-02 (the plan inventory): `internal/gsd/scan.go` already discovers plan files shallowly and `Phase.Plans` is a `[]Plan` with `ID`/`File` set; 03-02 deepens the element (frontmatter wave/depends_on/autonomous) and owns `Summary` and `Phase.Complete`.
- Ready for 03-03 (the flags sweep): `Totals` is the place to add `Flags`; `writeRecapList` is the only presenter to revisit.
- Ready for 03-04 (problem rules): every problem already carries `file`/`kind`/`severity`/`message`, `SeverityMedium` is declared and emitted by no rule, and `ErrFrontmatterUnclosed` is exported and deliberately unclaimed.
- Ready for 03-05 (the text recap): `runRecap`'s non-JSON branch is the single call site to replace.
- No blockers. One caveat for later phases: the per-milestone merge is proven against one committed fixture; a project with a milestone file whose label carries no `v` prefix (`1.0-phases`) still resolves but has no fixture.

---
*Phase: 03-gsd-parser-headless*
*Completed: 2026-09-14*

## Self-Check: PASSED

- Files verified present: `internal/gsd/model.go`, `internal/gsd/scan.go`, `internal/gsd/roadmap.go`, `internal/render/recap.go`, `internal/render/recap_test.go`, `internal/gsd/roadmap_test.go`, all three `internal/gsd/testdata/milestone-grouped/` files, this SUMMARY.
- Commits verified present: `f2c67e2` (Task 2), `5b2ee9b` (Task 3).
- Commits measured from the ledger, not narrated: `git rev-list --count 624be5a2f78dd898d456abc30a580a0f82944816..HEAD` = 2.
