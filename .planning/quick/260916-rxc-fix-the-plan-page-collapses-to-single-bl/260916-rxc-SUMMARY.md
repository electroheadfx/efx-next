---
phase: quick-260916-rxc
plan: 01
subsystem: tui
tags: [recap, plan-page, band-allocation, degrade-law, short-pane, golden-fixture]

requires:
  - phase: quick-260916-bej
    provides: the block model — per-block viewports, the placement and its bands field — that the page's bands are allocated over
  - phase: quick-260916-oil
    provides: the plan page's two bands, each with its own ratio — the layout whose post-hoc per-band gate collapsed the page in short panes

provides:
  - "recapAllocateMin — the allocator's general rule: every element floored at its OWN minimum, the minimums seated before the shares are split, the repair moving a row only off an element above its own floor (with recapAllocate reduced to a thin wrapper over it)"
  - "recapPlacePage's upfront degrade gate — the page degrades to single-block mode only when the bands' minimums cannot fit together (their sum exceeds the leftover), so 112x18 draws the whole plan page"
  - "golden-recap-plan-112x18.golden — the plan page's short-pane frame at the size the pre-fix allocation collapsed to the focused block alone"

affects: [recap-ui, golden-fixtures]

actuals:
  tokens: 5382     # chars/4 over the realized diff (21,530 chars across the two commits' source and fixture)
  tasks: 2
  commits: 2       # measured: git rev-list --count 24d4799..HEAD
  plan_head_before: 24d4799b017be5b764b7b73297439b7c29a120e4

tech-stack:
  added: []
  patterns:
    - "One allocator, parameterized by its floor: recapAllocateMin takes the per-element minimums and recapAllocate hands it the column level's single constant, so the column level's bytes are identical by construction rather than by a second implementation kept in step"
    - "A minimum is derived from the layout the band actually holds — len(layouts[i].specs) * recapBlockMinRows — so the degrade gate and the allocation cannot disagree about what a band needs"
    - "The degrade gate is the minimums' SUM, not a per-band check: once the allocation seats the minimums, a band left under its minimum is impossible unless they did not fit at all, and the two conditions are one"

key-files:
  created:
    - internal/tui/testdata/golden-recap-plan-112x18.golden
  modified:
    - internal/tui/recap_layout.go
    - internal/tui/recap_test.go

key-decisions:
  - "recapAllocateMin's zero-weight branch keeps the equal share the column level has always run (band/len(weights)) floored at each element's own minimum, rather than seating only the minimums: that is what makes the wrapper byte-identical by construction, since substituting recapBlockMinRows back for mins[i] returns the shipped body exactly. The plan's allocation table stated [3 17] for that case; the arithmetic the plan's own code shape produces is [10 10], which is what the table pins — a fifth case was added so the zero-branch's floor is exercised by a minimum that actually bites (mins [12 4] at band 20 → [12 8])"
  - "The band minimum stays len(specs)*recapBlockMinRows, conservative for a band whose blocks sit in two columns — the plan refuses that refinement as a separate decision with its own frames"
  - "The new golden's digest went into TestJoinedFrameIntegrity only; TestRecapFoldBoundary and TestRecapKPIRules keep their entries untouched, so they keep proving nothing else moved"

requirements-completed: [RECAP-02]

duration: ~7m
completed: 2026-09-16
status: complete
---

# Quick 260916-rxc: Fix the plan page's short-pane collapse Summary

**The plan page's bands have their minimums seated before the weight split, so a 112x18 pane draws all four blocks — Execution beside Status, the must-haves beside the summary — and the page degrades to single-block mode only when the minimums genuinely cannot fit, with the short-pane frame frozen and no existing frame moved by a byte.**

## Performance

- **Duration:** ~7m across the two task commits (plan read 18:13 UTC, last task commit 18:18 UTC, local 2026-09-16)
- **Started:** 2026-09-16 18:13 (first read of `260916-rxc-PLAN.md`)
- **Completed:** 2026-09-16 18:20 (the last verification run)
- **Tasks:** 2
- **Files changed:** 3 unique across the two commits (276 insertions, 33 deletions), one of them a new golden

## Accomplishments

- **The cause is closed at the allocator (task 1).** `recapAllocateMin` is the table's general rule — every element floored at its own minimum, the minimums seated before the shares are split, the last element taking the remainder, and the repair pass moving a row only off an element that is above its own floor. `recapAllocate` is now a thin wrapper that hands it `recapBlockMinRows` at every element, so the column level's bytes cannot drift from the rule. `recapPlacePage` derives each band's minimum from the layout the band holds and replaces the post-hoc per-band gate with one upfront sum test: when `sum(mins) > leftover` the page degrades (the single-block branch kept verbatim), otherwise `recapAllocateMin(weights, mins, leftover)` seats every band at or above its minimum. The ladder comment and the `recapBlockMinRows` constants comment now state the minimums-before-weights rule and the sum-based degrade condition.
- **112x18 draws whole (task 1).** Body 16, the two-row head leaves 14; the weight split alone gives band 0 `floor(14*2/5) = 5` against its minimum of 6, and the repair takes the sixth row off band 1 — bands [6 8], four blocks, three column origins (0, 57, 84). The boundary pair is the repair's exact fit: 112x16 leaves 12, exactly the minimums' sum, and still draws whole at [6 6]; 112x15 leaves 11, one row short, and still degrades to the focused block alone. 112x19 seats the weight split's own [6 9] with no repair.
- **Nothing that rendered today moved (tasks 1-2).** The `-update` run selected exactly `TestRecapPlanPage` and left exactly one new path — `?? internal/tui/testdata/golden-recap-plan-112x18.golden` — and `golden-recap-plan-80x24.golden` came out byte-identical. `internal/render/`, the text mode and every other golden are untouched; the three digest tables carry exactly one change between them.
- **The regression is pinned (task 2).** The frame is frozen by the package's own writer from the leg that already asserts the placement, its sha256 is recorded in `TestJoinedFrameIntegrity` beside the reason it exists, and `TestRecapAllocateMin` pins the rule directly at five cases the page cannot reach.

## Task Commits

1. **Task 1: Seat each band's minimum before the weight split** — `4b2ce17` (fix; `recapAllocateMin`, the wrapper, the sum gate, the re-aimed comments, the short-pane leg and the allocation table)
2. **Task 2: Freeze the short-pane frame** — `91ecda0` (fix; the golden writer in the leg, `golden-recap-plan-112x18.golden`, its digest entry)

The plan file, this SUMMARY and `STATE.md` stay uncommitted by design: the orchestrator's docs commit carries them.

## Files Created/Modified

- `internal/tui/recap_layout.go` — `recapAllocateMin` added beside `recapAllocate` (now a wrapper); `recapPlacePage` derives the bands' minimums from `layouts`, gates on their sum, and allocates through `recapAllocateMin`; the ladder comment, the constants comment and the gate's own comment rewritten to the rule they now run.
- `internal/tui/recap_test.go` — the short-pane leg in `TestRecapPlanPage` ("a short pane draws the whole plan page": four blocks at 112x18 with bands [6 8], three column origins, the four titles, the 112x16 / 112x15 boundary pair, the 112x19 pin) plus the `goldenBytes` write; `TestRecapAllocateMin` with its five-case table; the new digest entry in `TestJoinedFrameIntegrity`.
- `internal/tui/testdata/golden-recap-plan-112x18.golden` — **created** (2,795 bytes, 18 rows): the whole plan page at the size that used to collapse.

## Measured Evidence

| Quantity | Value | Source |
|---|---|---|
| Bands at 112x18 | `[6 8]`, four blocks placed | the Task 1 leg, `m.recap.placement.bands` |
| Bands at 112x16 / 112x15 | `[6 6]` draws / one block (the focus) | the Task 1 leg, the boundary pair |
| Bands at 112x19 | `[6 9]`, four blocks — the split's own output, no repair | the Task 1 leg |
| Column origins at 112x18 | 3 (0, 57 and 84 — the two bands' different ratios) | `placedColumnCount` |
| New golden digest | `d083da9095b6b84dbb84a962032d1f442ad4d64d3e73d97c02cea2113d30d5d4` | `shasum -a 256`, recorded in `TestJoinedFrameIntegrity` |
| 80x24 plan digest (unchanged) | `9f3dda28c779dcf600379cd671fe51c1b10d257df3fbbe2c4cc699f7f665f85b` | the digest tables, no entry edited |
| Golden audit | exactly one entry, the new file (`?? …golden-recap-plan-112x18.golden`) | `git status --porcelain -- internal/tui/testdata/` after `-update` |
| Other goldens | unmoved (the five named in the plan's verify, and every other tracked frame) | `git diff --name-only -- internal/tui/testdata/` |
| `internal/render` | untouched (empty diff) | `git diff --name-only -- internal/render/` |
| Live pane, 112x18 | all four titles on one screen: `Execution`, `Status`, `Must haves`, `Summary` | `/tmp/ptyenv/bin/python3 /tmp/efx_probe.py 112 18 "…"` against the rebuilt binary (plan 04-01 in the live tree) |
| Full suite | `ok` for all 8 packages + `test` 70.751s (see the flake note) | `go test ./... -count=1` |
| `gofmt` | clean over both changed Go files | `gofmt -l` empty |

## Deviations from Plan

**1. [Plan-internal — Task 1] The allocation table's zero-weight case pins [10 10], not the plan's [3 17]**

- **Found during:** Task 1, writing `TestRecapAllocateMin`'s fourth case against the implementation the plan's own action specifies.
- **Issue:** The plan's action says `recapAllocateMin` is "the same body with `recapBlockMinRows` replaced by `mins[i]` at all three places it appears — the `total <= 0` branch (`out[i] = max(mins[i], band/len(weights))`)". Its table case (d) then expects weights `[0,0]`, mins `[3,3]`, band 20 → `[3,17]`, which is the *mins-only* reading (each element takes its floor, the last takes the whole remainder) and is not what that branch computes: `max(3, 20/2) = 10` for the first element, the last taking `20-10 = 10`. Mins-only seating would also make `recapAllocate`'s zero-weight output `[3 17]` where the shipped body answers `[10 10]`, contradicting the plan's own "the column level's bytes are byte-identical by construction".
- **Fix:** The code follows the plan's stated shape (the branch is `max(mins[i], band/len(weights))`), and the table pins the arithmetic that shape produces, with the case's comment stating it. A fifth case was added — weights `[0,0]`, mins `[12,4]`, band 20 → `[12 8]` — so the zero-weight branch's floor is still exercised by a minimum that actually bites, which is the coverage the plan's (d) intended. Every case asserts the sum equals the band and every element is at or above its own minimum.
- **Files modified:** `internal/tui/recap_test.go` (`TestRecapAllocateMin`); no implementation change.
- **Committed in:** `4b2ce17`

**2. [Note — run context, not a code deviation] The commits landed on `main` in the main checkout**

- **Found during:** the pre-commit HEAD assertion (step 0).
- **Issue:** `gsd_run query git.base-branch --is-protected main` answers `true` and no `git.allow_default_branch_commits` override is set. This quick ran in the main checkout (`.git` is a directory — not a worktree), on `main`, with `quick_branch_template: null`, which is this project's established in-place quick path: every prior `quick-*` task's task commits are on `main` (`feat(quick-260916-il5-03)`, `fix(quick-260916-oil)`, …). No git config was changed and no branch was renamed.
- **Fix:** None needed. Recorded here so the reading is explicit rather than implicit; the guard's false branch (#2924, #3819) is the worktree case, which this run is not.

## Windows Ledger

No entry appended. There is no stub, no skipped test and no unrun `<verify>`: both tasks' verify blocks ran, including the pty reading (its tooling was present). The two flakes below passed on re-run and are not defects this quick introduced.

## Notes

- **Two transient test failures, both outside this quick's reach.** `go test ./... -count=1` twice hit a timing-sensitive test in an untouched package — `internal/watch`'s `TestWatchDirExtendsCoverage` ("no event within 1s", kqueue) and `./test`'s `TestFollowWatcherDeathIsLoud` ("no output line within 3s"). Both packages passed in the other runs of this session (baseline `internal/tui` and `./test` at 72.133s ok before any edit; `internal/watch` ok on re-run at 2.160s; `./test` ok on re-run at 70.751s), and neither package is in this quick's diff — the three changed files are all under `internal/tui`.
- **The CLAUDE.md constraints held.** Read-only toward the repository (the quick edits only `internal/tui`), no dependency change (`go.mod` untouched), English UI labels unchanged (the golden's titles are the shipped ones), and the change is arithmetic plus comment prose inside the TUI.

## Self-Check

- `internal/tui/recap_layout.go` FOUND
- `internal/tui/recap_test.go` FOUND
- `internal/tui/testdata/golden-recap-plan-112x18.golden` FOUND
- `4b2ce17` FOUND
- `91ecda0` FOUND

## Self-Check: PASSED
