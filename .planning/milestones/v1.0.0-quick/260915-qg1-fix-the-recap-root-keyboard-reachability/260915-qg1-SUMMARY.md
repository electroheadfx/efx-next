---
phase: quick-260915-qg1
plan: 01
subsystem: tui
tags: [recap, viewport-scroll, keyboard-reachability, measured-kpis, golden-fixture]

requires:
  - phase: 04-recap-kpi-dashboard
    provides: the recap's cursor levels, the per-level stored offset (D-06) and recapPublish's single write path
  - phase: 05-measured-kpis-hardening
    provides: the Measured section's git figure (05-01/05-05) and the 45x24 measured golden that froze its unreachability

provides:
  - "At 45x24 in the default project no config, no build row - the root's movement keys reach the rows below the last selectable row: the scrolled frame carries the git figure"
  - "One owner per keypress stated as code: recapMove reports whether the selection changed and publishes only when it did; the caller scrolls the band when it did not"
  - "golden-recap-measured-45x24.golden re-frozen as the frame the reader reaches by scrolling, with the git row in the band"

affects: [05-measured-kpis-hardening, recap-keyboard-contracts, golden-fixtures]

actuals:
  tokens: 4716    # chars/4 over the realized diff at the code HEAD (18,865 chars across the 3 code/fixture files)
  tasks: 3
  commits: 3    # measured: git rev-list --count <plan_head_before>..HEAD
  plan_head_before: 7975c8e7eb7ed4d1d835ce693a08ac8636508114

tech-stack:
  added: []
  patterns:
    - "A cursor level's movement key falls through to the viewport exactly when the cursor cannot consume it, through the reader levels' own two calls (vp.Update, recapStore): the viewport is scrolled precisely when no cursor can take the key"
    - "recapMove reports whether the selection changed, and a false report publishes nothing: a key the cursor cannot consume must leave the frame untouched, because the caller owns the response"

key-files:
  created: []
  modified:
    - internal/tui/recap.go
    - internal/tui/recap_test.go
    - internal/tui/testdata/golden-recap-measured-45x24.golden
    - .planning/WINDOWS.md

key-decisions:
  - "The fall-through re-uses vp.Update so the viewport's own keymap decides the step for each of the six movement keys; no line count is hand-rolled"
  - "recapMove's false cases (no cursor path, zero delta, clamp left the cursor where it was) publish nothing, so the frame a reader sees is only ever written by recapPublish"
  - "TestRecapWrapFollow's first leg states the visibility contract only while the cursor can consume the press: past the path's end the reader is asking to see what lies beyond the cursor, and the band moves instead"

requirements-completed: [KPI-04]

coverage:
  - id: D1
    description: "At 45x24 in the measured fixture (no configuration, no build row), the movement key at the end of the root's cursor path scrolls the band and brings the git row into the frame"
    requirement: "KPI-04"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapRootReachability (leg 1)"
        status: pass
    human_judgment: false
  - id: D2
    description: "A movement keypress never both moves the cursor and scrolls the band, the scrolled offset is stored under the root's slot and survives a same-size re-publish, and a body with nothing below the path stays reversible and frame-identical"
    requirement: "KPI-04"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapRootReachability (legs 2-4), #TestRecapWrapFollow"
        status: pass
    human_judgment: false
  - id: D3
    description: "golden-recap-measured-45x24.golden freezes the scrolled frame with the git row in the band; the 80x24 measured frame and every other golden are byte-identical"
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestGoldenRecapMeasured"
        status: pass
    human_judgment: false
  - id: D4
    description: "05-UAT item 5, the pane read itself: whether the now-reachable measured rows read right in a real herdr pane at 45 cells"
    verification: []
    human_judgment: true
    rationale: "A UAT result is Laurent's own read of the pane; bringing the row into the frame proves the reach, not that the frame reads well"

duration: 18min
completed: 2026-09-15
status: complete
---

# Quick 260915-qg1: Fix the recap root's keyboard reachability Summary

**A movement key the cursor cannot consume now falls through to the recap's viewport, so at 45x24 the git figure enters the band — proven on the frame and frozen in the regenerated `golden-recap-measured-45x24.golden`.**

## Performance

- **Duration:** ~18 min
- **Started:** 2026-09-15T17:00Z (approximate; the run's first file edit)
- **Completed:** 2026-09-15T17:25Z
- **Tasks:** 3
- **Files modified:** 3 (2 sources + 1 fixture) plus the ledger

## Accomplishments

- **The defect is closed (WINDOWS #36, 05-UI-REVIEW B-1).** `recapMove` now returns whether the selection changed: `true` only when a different row was selected and the publish followed it, `false` when the level has no cursor path, when the delta is zero, or when the clamp left the cursor where it was. `recapKey`'s movement branch keeps every key the cursor can consume and hands the one it cannot to the reader branch's own two calls — `m.recap.vp.Update(msg)` then `m.recapStore()` — so the offset is stored under the level's own slot (D-06) and the next `recapPublish` re-applies it.
- **The reach is asserted on the frame, not on the offset.** `TestRecapRootReachability` (4 legs) proves: at 45x24 on the measured fixture the frame at the level's top lacks `git: 3 modified`, and one press at the end of the cursor path advances the offset 0 → 1 and puts the row in the frame; a press that moves the cursor leaves the offset alone and a press that cannot leaves the selection alone; the scrolled offset survives a same-size `WindowSizeMsg` re-publish; and on the rows-absent fixture eight down and eight up presses are reversible and leave the frame byte-identical.
- **The 45x24 measured golden is now the reader's own view.** `TestGoldenRecapMeasured` gained a `presses` field; the 45x24 case drives 12 down presses (the cursor's one step plus eleven scrolls, clamped at the content's end) after asserting the un-scrolled frame does not carry the git row. The frozen frame shows the section's heading, the code figure's last line and the git row's two lines.
- **One fixture moved, audited by diff.** `git diff --name-only -- internal/tui/testdata/` names exactly `golden-recap-measured-45x24.golden`; its diff is the scrolled view (three head lines off the top, the `>` cursor on phase 02, the git row and one blank line at the bottom) and nothing else.
- **The doc claim the fix falsifies is gone.** `recapKey`'s comment now states the fall-through rule, `recapMove` states its report contract, and `recapScrollsViewport` states the mirror rule — the viewport is scrolled exactly when no cursor can consume the key.

## Task Commits

1. **Task 1: Fall through to the band when the cursor has no move left** — `56ca59a` (fix; the reachability test, the two `recap.go` changes and the `TestRecapWrapFollow` amendment, green in one commit)
2. **Task 2: Freeze the reachable 45x24 measured frame** — `c3e1dc2` (test; the extended `TestGoldenRecapMeasured` and the regenerated fixture)
3. **Task 3: Verify the whole tree, close WINDOWS #36, write the SUMMARY** — `c7b57c7` (docs; the ledger closure in `.planning/WINDOWS.md`). This SUMMARY and the plan file stay uncommitted by design — the orchestrator's own docs commit carries them.

## Files Created/Modified

- `internal/tui/recap.go` — 47 insertions, 10 deletions: the movement branch's fall-through, `recapMove`'s bool return and non-publishing false cases, and the three doc comments (`recapKey`, `recapMove`, `recapScrollsViewport`).
- `internal/tui/recap_test.go` — 216 insertions, 13 deletions: `recapRootPath` + `TestRecapRootReachability` (new), `TestGoldenRecapMeasured`'s `presses` field and top-of-level premise, and `TestRecapWrapFollow`'s amended first leg.
- `internal/tui/testdata/golden-recap-measured-45x24.golden` — 5 insertions, 5 deletions: the scrolled frame.
- `.planning/WINDOWS.md` — entry 36 `open` → `fixed` with `resolved_at` set (written by `gsd-tools windows fixed 36`, never hand-edited).

## Measured Evidence

| Quantity | Value | Source |
|---|---|---|
| Frame at 45x24 before the walk | no `git: 3 modified` | `TestRecapRootReachability` leg 1's premise assertion (was the frozen defect) |
| Offset after one press at the end of the path | 0 → 1 | leg 1 (`m.recap.vp.YOffset()`) |
| Frame after that press | carries `git: 3 modified` | leg 1 (`m.render()`) |
| Offset after 12 presses (the golden's walk) | 3, the content's end | the regenerated fixture (three head lines scrolled off) |
| Offset after a same-size resize | unchanged | leg 3 |
| `git diff --name-only -- internal/tui/testdata/` | `internal/tui/testdata/golden-recap-measured-45x24.golden` | one-fixture audit after `-update` |
| Full suite | `ok` for all 8 packages + `test` 72.961s | `go test ./... -count=1` |
| WINDOWS ledger | `open_count` 34 → 33, entry 36 `"status": "fixed"` | `gsd-tools windows status` |

## Deviations from Plan

**1. [Rule 3 - Blocking] `presses` counts total down presses, not presses past the end**

- **Found during:** Task 2, writing the table's new field.
- **Issue:** The plan's Task 2 text names the field as "how many movement presses the case drives past the end of the cursor path" and then directs "press the down key the stated number of times" with 12 for the 45x24 case. The two readings differ by one press.
- **Fix:** Implemented as the presses driven from the level's opening cursor (12 = one cursor step to the end of the path plus eleven scrolls); the field's own comment states it. Both readings clamp at the content's end (offset 3), so the frozen frame is identical either way.
- **Files modified:** `internal/tui/recap_test.go`
- **Verification:** `TestGoldenRecapMeasured` passes at the un-scrolled premise and at the frozen frame; the audit shows one fixture moved.
- **Committed in:** `c3e1dc2`

**2. [Plan-internal] The mandated doc sentence and the grep gate forced one comment layout**

- **Found during:** Task 1, laying out `recapKey`'s new closing clause.
- **Issue:** The plan requires the new sentence verbatim and a `grep -q "falls through to the band only when the cursor has no move left"`, which matches within a single line. A comment wrapped at the usual width would split that fragment across two lines.
- **Fix:** The clause is wrapped so the fragment sits whole on one line; the sentence reads verbatim when joined. Every Task 1 gate passes.
- **Files modified:** `internal/tui/recap.go`
- **Committed in:** `56ca59a`

---

**Total deviations:** 2 (1 blocking, 1 plan-internal layout constraint)
**Impact on plan:** No scope change. No behaviour, API or file-set change beyond the plan's declared files.

## Issues Encountered

None. The full suite was green at the first run after the fix (`internal/tui` 18.7s, `test` 73.0s); no collateral failure appeared outside `internal/tui/`.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- **05-UAT item 5 remains `[pending]`** and is deliberately not filled by this task: it is Laurent's own read of the pane. What changed for that read is the premise — the rows it asks the reader to reach are now reachable, so the item can be evaluated instead of failing on the way in. The WINDOWS entry it named is now `fixed`.
- The fix is the audit's own prescription (05-UI-REVIEW B-1), so the review, the register (WINDOWS #36), the regenerated golden and the new test now agree.
- Out of scope and untouched: 05-UI-REVIEW B-2 (the mid-word wrap) and B-3 (the run row's provenance marker).
- The read-only invariant holds: no test writes the repository's tree (the fixture is copied out), and this plan touched no `.planning/` artifact other than the ledger and this SUMMARY.

---
*Quick task: 260915-qg1*
*Completed: 2026-09-15*

## Self-Check: PASSED

- `internal/tui/recap.go` — FOUND (modified; commit `56ca59a`)
- `internal/tui/recap_test.go` — FOUND (modified; commits `56ca59a`, `c3e1dc2`)
- `internal/tui/testdata/golden-recap-measured-45x24.golden` — FOUND (regenerated; commit `c3e1dc2`)
- `.planning/WINDOWS.md` — FOUND (entry 36 fixed; written by `gsd-tools windows fixed 36`)
- `.planning/quick/260915-qg1-fix-the-recap-root-keyboard-reachability/260915-qg1-SUMMARY.md` — FOUND
- Commits `56ca59a`, `c3e1dc2`, `c7b57c7` — FOUND in `git log --oneline --all`; `git rev-list --count 7975c8e..HEAD` = 3, matching `actuals.commits`
- `go test ./... -count=1` — PASS (all 8 packages plus `test` 72.961s)
- `go test ./test/ -count=1` — PASS after this SUMMARY landed (73.568s): the quick directory and its frontmatter do not perturb the live-tree literals or add a parse problem
- Task 1 gates — PASS (`TestRecapRootReachability|TestRecapWrapFollow|TestRecapCursorFollow|TestRecapRoundTrip|TestBuildPageNavigation`, the positive and negative doc greps, `gofmt -l` empty)
- Task 2 gates — PASS (`TestGoldenRecapMeasured`, the one-fixture diff scope, the `git: 3 modified` grep, the four sibling goldens)
- Task 3 gates — PASS (full suite, `windows status` id 36 `fixed`, the SUMMARY file and both greps)
- `git diff --diff-filter=D --name-only HEAD~1 HEAD` and `HEAD~2..HEAD~1` — both empty (no deletions)
- `git diff --diff-filter=D --name-only HEAD~1 HEAD` for the ledger commit — empty (no deletions)
- Plan file, `STATE.md` and this SUMMARY left uncommitted by design: the orchestrator's docs commit carries them
