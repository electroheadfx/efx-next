---
phase: quick-261215-fkl
plan: 01
subsystem: gsd
tags: [roadmap, precedence, merge, recap, milestones, regression-test]

# Dependency graph
requires:
  - phase: v1.0.0 (phases 01-05)
    provides: "the GSD parser tier (internal/gsd) — readRoadmap, mergeInventory, and the roadmap regression fixture helpers"
provides:
  - "Root-outranks-archive ROADMAP precedence: root-declared phases keep their Name/Status/Goal/Mode/Requirements/Criteria from the live root document; archived .planning/milestones/*-ROADMAP.md only fill phases the root does not declare and fields the root leaves empty"
  - "End-to-end regression TestRootRoadmapOutranksMilestoneRoadmap pinning root Phase 65 name/status win, archive Goal/Mode fill, archive-only Phase 64 fill, root-only Phase 69 unchanged"
  - "Read-only live recap proof against /Users/lmarques/Dev/efx-motion-editor showing Phase 65 with its live root name"
affects: [internal/gsd, recap phase inventory, any plan touching readRoadmap or mergeInventory precedence]

# Actuals (#2632) — pairs with the plan's `estimate` to calibrate future estimates.
actuals:
  tokens: 2036
  tasks: 2
  commits: 2

# Tech tracking
tech-stack:
  added: []
  patterns: ["caller-ordered source precedence: archived milestone phases/rows appended before the root document so mergeInventory last-source-wins fillDisplay keeps the root declaration"]

key-files:
  created: []
  modified: [internal/gsd/roadmap_test.go, internal/gsd/gsd.go, internal/gsd/roadmap.go, internal/gsd/scan.go]

key-decisions:
  - "Flip only the source order in readRoadmap (out.Phases = append(ms.Phases, out.Phases...), rows likewise) — fillDisplay/fillIdentity/mergeInventory/scanRoadmapDocument mechanics untouched, no sort added, PhaseIDs loop untouched"
  - "Within one document a detail heading still outranks its one-line bullet; across documents the root ROADMAP is merged last"
  - "Live verification is read-only recap --json against the sibling repository only; nothing there was edited or git-invoked"

patterns-established:
  - "Precedence comments state the contract where the order is decided: readRoadmap, mergeInventory, readMilestoneRoadmaps all name root-outranks-archive and archived fill-only"

requirements-completed: [RECAP-01, KPI-01]

# Metrics
duration: 2min
completed: 2026-12-15
status: complete
plan_head_before: a43fe913376fec5959ed64d329af14944da8c562
plan_head_after: 0ffb883ba9ee8d6a9127f20697d068fa65fde24c
---

# Phase quick-261215-fkl Plan 01: Recap Phases Precedence — Root ROADMAP Outranks Archived Milestones Summary

**readRoadmap now merges archived per-milestone ROADMAP entries ahead of the live root document, so a root-declared Phase 65 keeps its live name and status while archived files only fill undeclared phases and empty fields — pinned by a RED-then-GREEN end-to-end regression test and a read-only live recap run against efx-motion-editor.**

## Performance

- **Duration:** 2 min
- **Started:** 2026-12-15T10:20:09Z
- **Completed:** 2026-12-15T10:22:30Z
- **Tasks:** 2
- **Files modified:** 4 (0 created, 4 modified)

## Accomplishments

- Task 1 wrote `TestRootRoadmapOutranksMilestoneRoadmap` (end-to-end through `Parse`) and confirmed it RED against unmodified production code: phase 65 `Name = "Studio API/MCP"` instead of the root's `Reference Source Import & Megascans Decal Conversion`, and `Status = "complete"` instead of the root checkbox's `planned`.
- Task 2 flipped the merge order in `internal/gsd/gsd.go` `readRoadmap` so the per-milestone entries come first and the root document's entries last for both phases and rows; the regression test went GREEN with zero assertion changes.
- Rewrote the stale precedence comments in `internal/gsd/gsd.go`, `internal/gsd/roadmap.go`, `internal/gsd/scan.go` and the two comments in `TestPhaseInventoryFromBothSources` to state the root-outranks-archive, archive-fill-only contract.
- Verified read-only live against `/Users/lmarques/Dev/efx-motion-editor`: before the fix phase 65 published `Studio API/MCP`; after the fix it publishes `Reference Source Import & Megascans Decal Conversion`, with phases 66-69 unchanged and nothing edited in that repository.

## The Exact Merge-Order Change

In `internal/gsd/gsd.go` `readRoadmap` (after `ms := readMilestoneRoadmaps(root)`):

```go
// before
out.Phases = append(out.Phases, ms.Phases...)
out.Rows = append(out.Rows, ms.Rows...)
// after
out.Phases = append(ms.Phases, out.Phases...)
out.Rows = append(ms.Rows, out.Rows...)
```

`out.Problems = append(out.Problems, ms.Problems...)` is unchanged. Because `mergeInventory` takes display fields from the LAST source (`fillDisplay`, which only overwrites non-empty source fields) and identity only fills empty fields, the root document's phases now win on Name/Status/Goal/Mode/Requirements/Success Criteria while archived milestone files fill only phases the root does not declare (e.g. Phase 64) and fields the root leaves empty. `fillDisplay`, `fillIdentity`, `mergeInventory`, `scanRoadmapDocument`, the `PhaseIDs` dedup loop and sorting were not changed.

## Before / After Live Read-Only Evidence

Command (cwd `/Users/lmarques/Dev/efx-motion-editor`, read-only `recap --json` only; no edits, no git commands there):

```bash
(cd /Users/lmarques/Dev/efx-motion-editor && /tmp/efx-next-261215-fkl recap --json)
```

**Before** (binary built from unmodified production code, `a43fe91`):

| Phase | Name | Status | Milestone |
|---|---|---|---|
| 65 | Studio API/MCP | planned | v2.1.0 |
| 66 | Reference Placement & Paint Stamp | planned | — |
| 67 | Projection Commit Integrity | planned | — |
| 68 | Decal Relief & Paper Grain | planned | — |
| 69 | Studio API/MCP | planned | — |

**After** (binary `/tmp/efx-next-261215-fkl` built from the fixed tree, `0ffb883`):

| Phase | Name | Status | Milestone |
|---|---|---|---|
| 65 | Reference Source Import & Megascans Decal Conversion | planned | v2.1.0 |
| 66 | Reference Placement & Paint Stamp | planned | — |
| 67 | Projection Commit Integrity | planned | — |
| 68 | Decal Relief & Paper Grain | planned | — |
| 69 | Studio API/MCP | planned | — |

The verify assertion printed `phases 65-69 match the live root ROADMAP`. Phase 65's Goal is filled from the live root's detail section (`The reference source becomes a real project asset: ...`) and its milestone label remains `v2.1.0` from the archive fill; archive-only phase 64 still inventoried as `Medium Engine` / `complete` / `v2.2.0`.

## Task Commits

Each task was committed atomically (code only; docs committed by the orchestrator):

1. **Task 1: Pin the root-over-archive precedence with a failing regression test** - `3795fed` (test)
2. **Task 2: Make the root ROADMAP outrank archived milestone files and verify read-only live** - `0ffb883` (fix)

Plan head before: `a43fe913376fec5959ed64d329af14944da8c562`, head after: `0ffb883ba9ee8d6a9127f20697d068fa65fde24c` (2 commits measured via `git rev-list --count`).

## Files Created/Modified

- `internal/gsd/roadmap_test.go` — added `TestRootRoadmapOutranksMilestoneRoadmap`; updated the two stale comments in `TestPhaseInventoryFromBothSources` (assertions untouched)
- `internal/gsd/gsd.go` — `readRoadmap` merges `ms.Phases`/`ms.Rows` before the root entries, plus rewritten precedence doc comment
- `internal/gsd/roadmap.go` — `mergeInventory` doc states root-outranks-archive and archived fill-only across documents
- `internal/gsd/scan.go` — `readMilestoneRoadmaps` doc notes archived-history fill-only precedence

## Verification Results

- Task 1 RED gate: `go test ./internal/gsd/ -run TestRootRoadmapOutranksMilestoneRoadmap -count=1` → **FAIL** on phase 65 `Name` and `Status` (the archive currently wins); `go vet ./internal/gsd/` clean; grep for the test function OK. Re-run after commit under the tracer feedback gate: same RED (automated-only verify, no checkpoint).
- Task 2 GREEN: `go build ./...` OK; `go test ./internal/gsd/ -run TestRootRoadmapOutranksMilestoneRoadmap -count=1` → **ok**; `go test ./internal/gsd/ -count=1` → ok; `gofmt -l internal/gsd` empty; `go build -o /tmp/efx-next-261215-fkl ./cmd/efx-next` OK.
- Full suite: `go test ./... -count=1` → **all packages ok** (`internal/follow` 11.3s, `internal/git` 7.1s, `internal/gsd` 0.26s, `internal/log` 0.18s, `internal/measured` 12.9s, `internal/render` 0.21s, `internal/tui` 18.1s, `internal/watch` 2.3s, `test` 76.0s).
- Live read-only check: `recap --json` with cwd `/Users/lmarques/Dev/efx-motion-editor` → phases 65-69 match the live root ROADMAP; nothing under that repository was edited, created, or deleted.

## Deviations from Plan

None - plan executed exactly as written.

## Threat Model Disposition

- **T-261215fkl-01 (precedence spoofing)** — mitigated: root document entries merged last; `TestRootRoadmapOutranksMilestoneRoadmap` pins root Name/Status win, archive-only Phase 64 fill, root-only Phase 69 unchanged.
- **T-261215fkl-02 (tampering in sibling repo)** — mitigated: only read-only `recap --json` was invoked with that cwd; no edits or git commands there.
- **T-261215fkl-03 / T-261215fkl-SC** — accepted as planned; no new dependency, no `go.mod` change.

No new security-relevant surface introduced (no Threat Flags).

## Known Stubs

None.

## Issues Encountered

None.

## Next Phase Readiness

- Recap phase inventory now shows the live root ROADMAP phase names/statuses; archived milestone ROADMAP files remain a fallback for undeclared phases/fields.

---

*Phase: quick-261215-fkl*
*Completed: 2026-12-15*

## Self-Check: PASSED

- FOUND: internal/gsd/roadmap_test.go, internal/gsd/gsd.go, internal/gsd/roadmap.go, internal/gsd/scan.go, this SUMMARY
- FOUND: commits 3795fed (task 1), 0ffb883 (task 2) are ancestors of HEAD
- Measured: 2 commits from ledger base a43fe913376fec5959ed64d329af14944da8c562; frontmatter `status: complete` present
