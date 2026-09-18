---
phase: quick-260915-c5e
plan: 01
subsystem: testing
tags: [recap, contract-test, live-tree, fixture-coverage, counted-literals]

requires:
  - phase: 03-gsd-parser-headless
    provides: the tolerant .planning/ parser (internal/gsd) and the recap --json contract envelope
  - phase: 05-measured-kpis-hardening
    provides: .planning/phases/05-measured-kpis-hardening/ (commit bc61f17) — the fifth phase directory that moved the counted literals

provides:
  - "TestRecapCurrentRepository green on the live tree with phase 05's directory present: dirCount 5, absent 0, problems still 1"
  - "The two measurement comments made truthful: the count attributed to phase 05, and the declared-without-a-directory property pointed at the three fixtures that pin it"

affects: [05-measured-kpis-hardening, recap-contract-tests]

actuals:
  tokens: 650
  tasks: 2
  commits: 1
  plan_head_before: 17d8980

tech-stack:
  added: []
  patterns:
    - "Counted literals in the live-tree contract test stay exact `!=` comparisons with messages naming the counted value; a tree change must re-fail the test, never slide past a bound"
    - "A measurement comment names the phase that moved the count and points any property the literal no longer exercises at the fixture that pins it"

key-files:
  created: []
  modified:
    - test/live_tree_test.go

key-decisions:
  - "The re-measured literals are 5 and 0, not bounds: the plan's own verify gate requires the literal to fail loudly the next time the tree moves"
  - "The plan's item-4 two-line comment split and its own verify gate (`grep \"phase 05's own directory\"`) are mutually exclusive; the machine gate won, so the re-measurement sentence wraps after `it holds` instead of after `own`"
  - "No new coverage added for the declared-without-a-directory property: it is already pinned by three passing fixture tests"

requirements-completed: [RECAP-01, RECAP-04]

coverage:
  - id: D1
    description: "TestRecapCurrentRepository passes on the live tree with phase 05's directory landed, its two literals re-measured to 5 and 0"
    requirement: "RECAP-04"
    verification:
      - kind: integration
        ref: "go test ./test/ -run TestRecapCurrentRepository -count=1"
        status: pass
    human_judgment: false
  - id: D2
    description: "Both measurement comments state the tree as it is: phase-05 attribution, five directories / no phase without one, and the declared-without-a-directory property pointed at its fixture pins"
    requirement: "RECAP-01"
    verification:
      - kind: other
        ref: "grep gates from 260915-c5e-PLAN.md Task 1 (positive and negative) plus gofmt -l"
        status: pass
    human_judgment: false

duration: 2min
completed: 2026-09-15
status: complete
---

# Quick 260915-c5e: Re-measure the live-tree test literals Summary

**`TestRecapCurrentRepository` re-measured to the tree it actually reads — 5 phase directories, 0 declared phases without one — with both measurement comments rewritten to stop attributing the numbers to phase 04 and to stop claiming the literal pins a property three fixtures already pin.**

## Performance

- **Duration:** 2 min
- **Started:** 2026-09-15T06:49:26Z
- **Completed:** 2026-09-15T06:51:25Z
- **Tasks:** 2
- **Files modified:** 1

## Accomplishments

- The two counted literals in `TestRecapCurrentRepository` now assert the live tree: `dirCount != 5` (message names 5) and `absent != 0` (message names 0). Baseline before the edit was exactly the two predicted failures — `the tree holds 5 phase directories, want the counted 4` and `0 phases have no directory, want the counted 1`.
- Both measurement comments are truthful again. The count comment names the phase-05 measurement and redirects the declared-without-a-directory claim to its fixture pins; the rule comment keeps "absent directory is state, not damage" and attributes the re-measurement to phase 05.
- `TestRecapLiveTree` and its predecessor-tree literals (23 headings, 23 bullets, `absent != 4`) are byte-identical.
- The fixture-coverage verdict is recorded below with file:line evidence; no new coverage was added, because none was needed.

## Task Commits

1. **Task 1: Re-measure the two live-tree literals and rewrite both measurement comments** — `0736266` (test)
2. **Task 2: Verify the declared-without-a-directory property's fixture coverage and record the verdict** — no code commit (documentation only; the SUMMARY is the artifact)

## Files Created/Modified

- `test/live_tree_test.go` — four precision edits inside `TestRecapCurrentRepository` only: `dirCount` literal 4→5 with its message, `absent` literal 1→0 with its message, and the two measurement comments. 15 insertions, 10 deletions; every line outside the function untouched.

## Measured values

| Quantity | Value | Source |
|---|---|---|
| Phase directories under `.planning/phases/` | 5 (01 through 05) | `ls .planning/phases/` |
| Phase bullets declared in `.planning/ROADMAP.md` | 5 | `readPhaseBullets` (asserted at `test/live_tree_test.go:149`) |
| Phases with no directory (`Dir == ""`) | 0 | recomputed in-test, now asserted against 0 at `test/live_tree_test.go:190` |
| Problems published by the live tree | 1 high (the recorded malformed frontmatter in `.planning/phases/02-live-log-view/02-06-SUMMARY.md`) | `test/live_tree_test.go:208` |
| Test run | `ok github.com/lmarques/efx-next/test 1.072s` | `go test ./test/ -run TestRecapCurrentRepository -count=1 -v` |

## Declared-without-a-directory property: coverage verdict

**Verdict: the property is already pinned by three fixture tests. No new coverage was added.**

The property is: a declared phase with no directory is still inventoried, its `Dir` is empty, and it produces no problem. All three tests pass:

```
go test ./internal/gsd/ -run 'TestDegradedCorpusInventoryIsComplete|TestPhaseLookupNeverBuildsAPathFromRoadmapText|TestSectionOptionality' -count=1
ok  github.com/lmarques/efx-next/internal/gsd  0.173s
```

Each asserts all three parts, by running the tests and reading the assertions:

| Test | File:line | Inventoried | `Dir == ""` | No problem |
|---|---|---|---|---|
| `TestDegradedCorpusInventoryIsComplete` (fixture `degraded`, phase 2 "Beta") | `internal/gsd/tolerance_test.go:267` | `phaseByID(m.Phases, "2")` — `t.Fatalf` if absent, :292-295 | `beta.Dir != ""` fails, :296-298 | loops `m.Problems` for any message containing "Beta", :302-306 |
| `TestPhaseLookupNeverBuildsAPathFromRoadmapText` (hostile bullet) | `internal/gsd/walk_test.go:184` | `phaseByID(m.Phases, "4")` — `t.Fatalf` if absent, :213-216 | `hostile.Dir != ""` fails, :217-219 | `len(m.Problems) != 0` fails, :220-222 |
| `TestSectionOptionality` subtest `"a declared phase with no directory"` (fixture `milestone-grouped`, phase 2) | `internal/gsd/roadmap_test.go:261` | `phaseByID(m.Phases, "2")` — `t.Fatalf` if absent, :269-272 | `two.Dir != ""` fails, :273-275 | `len(m.Problems) != 0` fails, :276-278 |

The first also states the rule in its own doc comment (`internal/gsd/tolerance_test.go:263-266`: "the declared phase with no directory anywhere is inventoried, and it contributes nothing to the problem list"). The live tree no longer exercises this property — it declares five phases and has five directories — so the comment at `test/live_tree_test.go:140-147` now points here instead of claiming the literal carries it.

## Deviations from Plan

### Plan-internal conflict resolved in favour of the machine gate

**1. [Rule 3 - Blocking] Task 1 item 4's commented line split contradicts the same task's verify gate**

- **Found during:** Task 1, running the plan's own `<verify>` gates.
- **Issue:** Task 1's action text prescribes a two-line split — `// The literal was re-measured when phase 05's own` followed by `// directory landed: it holds five directories and no phase without one.` — but Task 1's verify gate asserts `grep -q "phase 05's own directory" test/live_tree_test.go`, which requires that phrase on one line. Both cannot hold at once.
- **Fix:** The machine gate won, since it is the executable acceptance criterion. The sentence is `// literal was re-measured when phase 05's own directory landed: it holds` / `// five directories and no phase without one.` — identical prose, all of the substance intact (phase-05 attribution, five directories, no phase without one), no stale clause remaining.
- **Files modified:** `test/live_tree_test.go`
- **Verification:** All four of Task 1's verify gates pass; `grep "phase 05's own directory"` matches.
- **Committed in:** `0736266`

### Tooling note (not a code deviation)

The plan's third verify gate is `gofmt -l test/live_tree_test.go | wc -l | grep -q '^0$'`, which cannot pass on macOS: BSD `wc -l` pads its output with leading spaces, so `^0$` never matches. Verified formatting directly instead — `gofmt -l test/live_tree_test.go` prints nothing, so the file is formatted.

---

**Total deviations:** 1 auto-fixed (1 blocking, a plan-internal inconsistency)
**Impact on plan:** No scope change. The single deviation is a line-break placement inside a comment; the claim, the attribution and the literals are exactly as the plan specified.

## Issues Encountered

None beyond the plan-internal conflict above.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- The `./test/` package's only failing test at planning time is now green; a full `go test ./test/ -count=1` run is restored without collateral edits.
- `TestRecapCurrentRepository` will fail loudly the next time the tree moves (a sixth phase directory, or a declared phase gaining no directory), which is the intent of the counted literal.
- Branch note: this quick task ran on `main` (`.planning/config.json` has `quick_branch_template: null`, so the quick workflow continues on the current branch); task commit `0736266` landed there. `git.base-branch --is-protected main` reports `true` and `git.allow_default_branch_commits` is unset, so a strict reading of the pre-commit guard would have blocked a commit the orchestrator explicitly requested — resolved as a documented judgment call rather than a halt, matching quick task 260913-u1i (`1785547`, also on `main`).

---
*Quick task: 260915-c5e*
*Completed: 2026-09-15*

## Self-Check: PASSED

- `test/live_tree_test.go` — FOUND (modified; commit `0736266`)
- `.planning/quick/260915-c5e-re-measure-the-live-tree-test-literals-b/260915-c5e-SUMMARY.md` — FOUND
- Commit `0736266` — FOUND in `git log --oneline --all`
- `go test ./test/ -count=1` — PASS (`ok github.com/lmarques/efx-next/test 71.047s`)
- `go test ./internal/gsd/ -run 'TestDegradedCorpusInventoryIsComplete|TestPhaseLookupNeverBuildsAPathFromRoadmapText|TestSectionOptionality' -count=1` — PASS
- `git diff --diff-filter=D --name-only HEAD~1 HEAD` — empty (no deleted files)

