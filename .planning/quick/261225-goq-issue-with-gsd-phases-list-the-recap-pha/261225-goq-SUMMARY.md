---
phase: quick-261225-goq
plan: 01
subsystem: gsd
tags: [roadmap, backlog, recap, milestones, regression-test]

# Dependency graph
requires:
  - phase: quick-261215-fkl
    provides: "root-outranks-archive ROADMAP precedence (root ROADMAP merged last over archived milestones)"
  - phase: v1.0.0 (phases 01-05)
    provides: "the GSD parser tier (internal/gsd) — scanRoadmapDocument, sectionEndAt, sectionBounds, roadmap regression fixture helpers"
provides:
  - "Backlog-section masking in the roadmap scan: a ## Backlog body is blanked (heading kept as a section boundary) before phase bullets and detail headings are scanned, for both the root ROADMAP.md and archived .planning/milestones/*-ROADMAP.md"
  - "Regression TestBacklogSectionIsNotAPhase pinning 999.1/999.2/999.3 absent (heading and bullet paths, root and archived) while phases 70, 71 and archived 64 still inventory"
  - "Read-only live proof against /Users/lmarques/Dev/efx-motion-editor: 122 -> 121 phases, 999.1 removed, phases 65-68 present"
affects: [internal/gsd, recap phase inventory, any plan touching scanRoadmapDocument or backlog sections]

# Actuals (#2632) — pairs with the plan's `estimate` to calibrate future estimates.
actuals:
  tokens: 1416
  tasks: 2
  commits: 2

# Tech tracking
tech-stack:
  added: []
  patterns: ["mask a non-phase section body (index-aligned copies of raw and stripped lines) at the single scanRoadmapDocument chokepoint so root and archived callers inherit it"]

key-files:
  created: []
  modified: [internal/gsd/roadmap_test.go, internal/gsd/roadmap.go]

key-decisions:
  - "Masking lives in scanRoadmapDocument, so readRoadmap and readMilestoneRoadmaps inherit it through the one scan call; no caller changed"
  - "Only the backlog body is blanked; the ## Backlog heading line stays intact so it remains a section boundary for a preceding phase detail section (detailSectionEnd)"
  - "Every heading whose trimmed text equals Backlog case-insensitively is masked via sectionEndAt, not just the first; nested headings inside the range are blanked with it"
  - "Live verification is read-only recap --json against the sibling repository only; nothing there was edited, created, deleted, or git-invoked"

patterns-established:
  - "A role-based section exclusion (## Backlog = unsequenced 999.x parking lot) masks the body before the phase scanners, leaving the heading as structure"

requirements-completed: [RECAP-01, KPI-01]

# Metrics
duration: 4min
completed: 2026-12-25
status: complete
plan_head_before: 9c07e234291ccf90baa90c4d028f3c52d6b9b766
plan_head_after: b7335fbdca5dce43a818f7f53ab61c796c0faa52
---

# Phase quick-261225-goq Plan 01: Recap Phases — Backlog Sections Are Not Phases Summary

**`scanRoadmapDocument` now masks every `## Backlog` section body before scanning, so the archived `### Phase 999.1: Add Paint Layer Rotopaint (BACKLOG)` no longer leaks into the recap (live: 122 -> 121 phases, phases 65-68 intact) — pinned by a RED-then-GREEN regression test.**

## Performance

- **Duration:** 4 min
- **Started:** 2026-12-25T11:03:53Z
- **Completed:** 2026-12-25T11:07:55Z
- **Tasks:** 2
- **Files modified:** 2 (0 created, 2 modified)

## Accomplishments

- Task 1 wrote `TestBacklogSectionIsNotAPhase` (end-to-end through `Parse`) and confirmed it RED against unmodified production code: 6 phases inventoried (`64 70 71 999.1 999.2 999.3`) instead of 3. It pins both leak paths — the detail heading (`999.1`, `999.2`) and the checkbox bullet (`999.3`) — in the root ROADMAP and in an archived `milestones/v0.3.0-ROADMAP.md`, plus real phases before (70), after (71) and in the archive (64) still inventorying.
- Task 2 added `maskBacklogSections` beside `sectionEndAt` in `internal/gsd/roadmap.go` and called it from `scanRoadmapDocument` right after `stripEmphasisLines`, before the bullet and heading scans. The regression test went GREEN with zero assertion edits; `TestPhaseInventoryFromBothSources` and `TestRootRoadmapOutranksMilestoneRoadmap` stayed green.
- Extended the `scanRoadmapDocument` doc comment with the backlog-skip contract and documented `maskBacklogSections`.
- Verified read-only live against `/Users/lmarques/Dev/efx-motion-editor`: baseline (unmodified HEAD) 122 phases with 999.1 present; after the fix 121 phases, no `999.x` id, phases 65, 66, 67, 68 present (64 from the archive too); set diff confirms only `999.1` was removed. Nothing under that repository was edited.

## The Masking Helper

In `internal/gsd/roadmap.go` after `sectionEndAt`:

```go
func maskBacklogSections(raw, lines []string) ([]string, []string)
```

It returns index-aligned copies of `raw` and `lines` (same length) with every `## Backlog` section body blanked to the empty string: for each heading whose `strings.TrimSpace(headingText)` equals `backlog` case-insensitively (`strings.EqualFold`), it reads `lv := headingLevel` and `_, end := sectionEndAt(lines, i, lv)`, blanks `i+1 .. end-1` in both slices, and advances `i = end - 1` so every backlog heading is handled and a later same-or-shallower section resumes scanning. The heading line itself is left intact — it stays a section boundary for `detailSectionEnd` of a phase detail section that precedes it. The call is placed in `scanRoadmapDocument` right after `lines := stripEmphasisLines(raw)`:

```go
raw, lines = maskBacklogSections(raw, lines)
```

Both callers — `readRoadmap` (`internal/gsd/gsd.go:199`) for the root and `readMilestoneRoadmaps` (`internal/gsd/scan.go:275`) for archived milestone files — go through `scanRoadmapDocument`, so the one masking point covers both. No other function was changed.

## Before / After Live Read-Only Evidence

Command (cwd `/Users/lmarques/Dev/efx-motion-editor`, read-only `recap --json` only; no edits, no git commands there):

```bash
(cd /Users/lmarques/Dev/efx-motion-editor && /tmp/efx-next-261225-goq recap --json)
```

**Before** (baseline binary `/tmp/efx-next-261225-goq-baseline` from unmodified HEAD `9c07e23`):

| Measure | Value |
|---|---|
| Total phases | 122 |
| `999.x` ids | `999.1` — name `Add Paint Layer Rotopaint (BACKLOG)`, milestone `v0.3.0`, dir empty |
| Phases 65-68 | present |

**After** (fixed binary `/tmp/efx-next-261225-goq` from `b7335fb`):

| Measure | Value |
|---|---|
| Total phases | 121 |
| `999.x` ids | none |
| Phases 65-68 | present (`65 Reference Source Import & Megascans Decal Conversion`, `66 Reference Placement & Paint Stamp`, `67 Relief, Grain & Light Response`, `68 Studio API/MCP`) |
| Set diff | removed `['999.1']`, added `[]` |

The plan's verify one-liner printed `phases 65-68 present, no 999.x; total 121`.

## Task Commits

Each task was committed atomically (code only; docs committed by the orchestrator):

1. **Task 1: Pin the backlog-skip contract with a failing regression test** - `f51512c` (test)
2. **Task 2: Mask backlog bodies in the roadmap scan and verify read-only live** - `b7335fb` (fix)

Plan head before: `9c07e234291ccf90baa90c4d028f3c52d6b9b766`, head after: `b7335fbdca5dce43a818f7f53ab61c796c0faa52` (2 commits measured via `git rev-list --count`).

## Files Created/Modified

- `internal/gsd/roadmap_test.go` — appended `TestBacklogSectionIsNotAPhase` (73 lines) after `TestRootRoadmapOutranksMilestoneRoadmap`
- `internal/gsd/roadmap.go` — added `maskBacklogSections` beside `sectionEndAt`, called it in `scanRoadmapDocument`, extended the doc comment

## Verification Results

- Task 1 RED gate: `go test ./internal/gsd/ -run TestBacklogSectionIsNotAPhase -count=1` -> **FAIL** (`len(Phases) = 6, want 3 (64, 70, 71): [64 70 71 999.1 999.2 999.3]`); `go vet ./internal/gsd/` clean; grep for the test function OK. Tracer feedback gate: interactive, `end-of-phase`, automated-only verify -> re-ran end-to-end, passed (RED proof), continued with no checkpoint.
- Task 2 GREEN: `go build ./...` OK; `go test ./internal/gsd/ -run TestBacklogSectionIsNotAPhase -count=1` -> **ok**; `go test ./internal/gsd/ -run 'TestBacklogSectionIsNotAPhase|TestPhaseInventoryFromBothSources|TestRootRoadmapOutranksMilestoneRoadmap' -count=1` -> all PASS; `go test ./internal/gsd/ -count=1` -> ok; `gofmt -l internal/gsd` empty.
- Full suite: `go test ./... -count=1` -> first run hit the known pre-existing `TestWatchDirExtendsCoverage` timing flake in `internal/watch` (recorded in STATE.md deferred items); `go test ./internal/watch/ -count=1` passed standalone and the full re-run `go test ./... -count=1` -> **all packages ok** (exit 0).
- Live read-only check: `recap --json` with cwd `/Users/lmarques/Dev/efx-motion-editor` -> phases 65-68 present, no 999.x, total 121; set diff vs baseline removed only `999.1`. Nothing under that repository was edited, created, or deleted.

## Deviations from Plan

None - plan executed exactly as written.

## Threat Model Disposition

- **T-261225goq-01 (spoofing via backlog scan)** — mitigated: every `## Backlog` body is masked before bullets/headings scan (root and archived through the shared `scanRoadmapDocument` call); `TestBacklogSectionIsNotAPhase` pins 999.1/999.2/999.3 absent.
- **T-261225goq-02 (over-broad masking dropping real phases)** — mitigated: only the body of a heading whose trimmed text equals `Backlog` case-insensitively is blanked, through the next same-or-shallower heading; the regression asserts phases before (70), after (71) and an archived non-backlog phase (64) still inventory; `TestPhaseInventoryFromBothSources` unchanged and green.
- **T-261225goq-03 (tampering in sibling repo)** — mitigated: only read-only `recap --json` invoked with that cwd; no edits, processes, or git writes there.
- **T-261225goq-SC** — accepted: no new dependency, no `go.mod` change; stdlib string handling only.

No new security-relevant surface introduced (no Threat Flags).

## Known Stubs

None.

## Issues Encountered

- Full-suite first run hit the known pre-existing `internal/watch` `TestWatchDirExtendsCoverage` timing flake (`no event within 1s ... refs/heads/hot`); passed standalone (`go test ./internal/watch/ -count=1` -> ok) and the full re-run was green. Unrelated to the `internal/gsd` changes (recorded in STATE.md deferred items).

## Next Phase Readiness

- Recap phase inventory no longer shows the phantom backlog item 999.1 from archived milestone ROADMAP files; backlog sections remain visible as document structure but are never inventoried as phases.

---

*Phase: quick-261225-goq*
*Completed: 2026-12-25*

## Self-Check: PASSED

- FOUND: internal/gsd/roadmap_test.go, internal/gsd/roadmap.go, this SUMMARY
- FOUND: commits f51512c (task 1), b7335fb (task 2) are ancestors of HEAD
- Measured: 2 commits from ledger base 9c07e234291ccf90baa90c4d028f3c52d6b9b766; frontmatter `status: complete` present
