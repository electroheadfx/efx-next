---
phase: 04-recap-dashboard-derived-kpis
plan: 04-02
subsystem: tui
tags: [go, bubbletea, tui, recap, drill-down, wave-grouping, wrap-not-pan, per-level-state, plan-page, read-only]

# Dependency graph
requires:
  - phase: 04-recap-dashboard-derived-kpis
    plan: 04-01
    provides: "the recap view (recapState, its own soft-wrapped viewport, the parse seam), the view switch and the per-view ladders this plan extends into three levels"
  - phase: 04-recap-dashboard-derived-kpis
    plan: 04-06
    provides: "the copied fixture tree, recapFixtureModel/renderRecapFrame and the byte-stable recap goldens the two new level frames join"
provides:
  - "internal/tui/recap.go: the three-level page model (recapLevel + recapLevelRoot/Phase/Plan, recap.selectedID), the wave grouping over Plan.Wave (recapPhaseBody, recapWaveHeader, toggleWave), the complete plan page (recapPlanBody and its identity/execution/must_haves/summary blocks), the descend/ascend transitions, the wrapped-line height table and follow (recapWrappedHeights, recapBodyWidth, recapFollowCursor) and the per-level store (recapOffset, recap.cursors, recapSlot/recapStore/recapStored)"
  - "internal/tui/model.go: syncRecap publishes through recapPublish, so a resize re-applies the level's stored cursor and scroll instead of resetting it (D-06)"
  - "internal/tui/keys.go: enterHint/escHint — the recap's overlay words Enter `open` and Esc `back`, the one shared binding left untouched (D-08)"
  - "internal/tui/testdata/golden-recap-phase-80x24.golden, internal/tui/testdata/golden-recap-plan-80x24.golden: the two new byte-stable level frames"
  - "test/tui_pty_test.go: ptySession.mark/waitForOutputAfter — mark-scoped PTY waits, the harness the ascent leg needs"
affects: [04-03, 04-04, 04-05, 04-06]

# Actuals (#2632) — same estimateTokens scale as the plan's estimate (chars/4 over the realized diff).
actuals:
  tokens: 27550
  tasks: 3
  commits: 3
plan_head_before: 2d01f2eb54a2ccb568d96cd0244b7df55d6f025e

tech-stack:
  added: []
  patterns:
    - "Identity, never an offset: every level's selection is the entity's canonical key (Phase.ID, Plan.ID, a wave's `phaseID/wave:<key>`), re-resolved against the freshly rendered rows on each publish, so a refresh finds the selection again rather than trusting an index"
    - "Rows carry their kind: recapRow{kind, id, text} makes Enter act on what the row is — a phase, a wave header, a plan — never on where it sits"
    - "One write path for the body: recapPublish renders the rows, re-applies the level's stored cursor and scroll, follows the cursor and stores; a resize, a move, a toggle and an entry all go through the same path"
    - "The wrap unit is the viewport's own: recapWrappedHeights is integer ceil over ansi.StringWidth at recapBodyWidth(vp), computed from the same strings and the same width recapPublish hands the viewport, so the table and the viewport cannot disagree by a wrapped line"
    - "The follow corrects, never re-centres: the offset moves only when the selected row's head is above the band or its tail below it"
    - "Per-level state lives in map[string]recapOffset keyed by level slot (`root`, `phase:<id>`, `plan:<id>`), each slot holding its own cursor and its own offset — no shared global offset (D-06)"

key-files:
  created:
    - internal/tui/testdata/golden-recap-phase-80x24.golden
    - internal/tui/testdata/golden-recap-plan-80x24.golden
  modified:
    - internal/tui/recap.go
    - internal/tui/recap_test.go
    - internal/tui/model.go
    - internal/tui/view.go
    - internal/tui/keys.go
    - internal/tui/testdata/golden-recap-root-80x24.golden
    - test/recap_pty_test.go
    - test/tui_pty_test.go

key-decisions:
  - "Enter acts on the row's kind, not its position: recapRow.kind (text/phase/wave/plan) is the single discriminator, so a wave header toggles and a plan row descends even when they are adjacent — and the wave header's cursor never moves on a toggle, so a second Enter undoes the first"
  - "A collapsed wave header keeps its wave number and its plan count — collapsing hides the plans, never the magnitude (D-02); the header is a selectable row in the same cursor list, not a decoration between groups"
  - "recapPhaseBody and recapPlanBody return []recapRow, not the []string the plan's artifact table named: the key router needs each row's kind and the follow math needs each row's identity, and the strings are derived once in recapLines at the publish boundary"
  - "The body has exactly one writer: syncRecap now calls recapPublish instead of SetContentLines, so a resize re-applies the level's stored cursor and scroll rather than resetting the level the user walked to (D-06)"
  - "The wrap table and the viewport share one width: recapBodyWidth(vp) reproduces the viewport's own maxWidth (Width minus frame minus gutter) and recapWrappedHeights feeds on exactly the []string recapPublish hands the viewport — one shared arithmetic, never two parallel width computations"
  - "The per-level store is a map keyed by level slot rather than fields on the level: entering a phase reads the target slot's cursor before publishing, so a round trip restores rather than recomputes (proved by mutation: recomputing fails both ascents and all three stored slots)"
  - "The breadcrumb orders line + path + milestone and drops the milestone clause first when the row does not fit: the path is the information the band exists to carry, the milestone is decoration on the way back to the root"
  - "PageDown/PageUp stay row units at the root and phase levels (the cursor lands on a row); the plan page has no cursor list, so it is the one level whose page keys scroll the viewport directly (recapScrollsViewport)"
  - "The recap's overlay words Enter `open` and Esc `back` through per-view hint copies (enterHint/escHint): the log's Enter still runs the search prompt and its Esc still closes or clears, so the binding is shared and only its help wording is chosen at the render site"
  - "Task 3 shipped no production change: mutation probes proved the wrap-aware follow and the per-level store were already correct as written by Tasks 1-2, so the task's deliverable is the proof itself (the plan's declared file set for Task 3 was not touched)"

requirements-completed: [RECAP-02]

coverage:
  - id: D1
    description: "Enter on a phase row at the recap root opens that phase's own level; Esc returns to the root, and the breadcrumb's path grows on the descent and shortens on the ascent (D-01)"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPhaseBody/Enter opens the phase page and Esc returns to the root"
        status: pass
      - kind: e2e
        ref: "test/recap_pty_test.go#TestRecapPTY (built binary: Enter reaches `no plans in this phase`, Esc restores the root's Position heading past a mark, q exits 0)"
        status: pass
    human_judgment: false
  - id: D2
    description: "The phase level groups exactly that phase's plans by their frontmatter wave, ascending, keeping the model's canonical in-group order; a plan with no wave lands under the header that names the absence, and two renders of the same model are identical"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPhaseBody/the groups ascend by declared wave and keep the model's order"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPhaseBody/two renders of the same fixture are identical"
        status: pass
    human_judgment: false
  - id: D3
    description: "Enter on a wave header toggles it and leaves the cursor on the header; the collapsed header still carries its wave number and its plan count (D-02)"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPhaseBody/Enter folds a header and keeps its number and count"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPhaseBody/collapsing keeps the wave number and the plan count on screen"
        status: pass
    human_judgment: false
  - id: D4
    description: "Enter on a plan row opens the complete plan page: identity, status, wave, depends_on one entry per wrapped line, autonomous, all four must_haves lists, and the summary's status, coverage and key files; a nil wave and a nil autonomous render as absent, distinctly from 0 and false"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage/every block of the fixture plan is on the page"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage/an absent wave and autonomy read as absent, not as defaults"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage/a summary's status, coverage and key files are rendered"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage/hostile frontmatter reaches the page sanitized"
        status: pass
    human_judgment: false
  - id: D5
    description: "The round trip root -> phase -> plan -> phase -> root leaves the root's cursor and scroll unchanged, and the ascent puts the phase's cursor back on the plan row it descended from"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapRoundTrip/the walk leaves the root's cursor and scroll unchanged"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPhaseBody/Enter descends a plan row and the ascent keeps the plan row"
        status: pass
    human_judgment: false
  - id: D6
    description: "Every frame is exactly its pane (no over-wide or over-tall frame at 80x24, 45x24 or 30x10) and the two new level frames are byte-stable goldens"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPhaseBody/the phase frame is frozen at 80x24"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage/the plan frame is frozen at 80x24"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapPlanPage/the whole page is reachable in the pane"
        status: pass
    human_judgment: false
  - id: D7
    description: "The recap exposes no pan anywhere — no ladder, footer or help group names one and the recap's viewport never receives a horizontal offset — while the log's pan behaviour is untouched by the shared key-routing change (T-04-09)"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapNoPan"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestViewSwitchState (04-01's log-side regression net, unmodified and green)"
        status: pass
    human_judgment: false
  - id: D8
    description: "Cursor-follow is computed in wrapped-line units: at 80, 45 and 30 cells the selected row's first and last wrapped line both fall inside the band after every movement key, a row taller than the band is followed within itself, and the phase page opens past its own wrapped identity row rather than at offset zero"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapWrapFollow/the selected row stays inside the band at every tier width"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapWrapFollow/a row taller than the band is followed in wrapped lines"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapWrapFollow/the phase page opens with the offset past the wrapped identity row"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapWrapFollow/the cursor visits every selectable row of both levels"
        status: pass
    human_judgment: false
  - id: D9
    description: "Each level stores its own cursor and offset and restores rather than recomputes them: both ascents return the recorded slots, and the Tab cycle leaves the walked level exactly where it was (D-06)"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapCursorFollow/ascending restores each level rather than recomputing it"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapCursorFollow/the Tab cycle leaves the walked level untouched"
        status: pass
    human_judgment: false
  - id: D10
    description: "The drill-down reads correctly to the eye in a real pane: the wave headers and their fold state, the plan page's sectioned body at 80/45/30 columns, and the breadcrumb's growing path"
    verification: []
    human_judgment: true
    rationale: "On-screen legibility is not provable by bytes. The goldens and the wrapped-line assertions prove the geometry, the copy and the follow arithmetic; whether the folded wave groups and the plan page read well in a narrow herdr pane is a human look. No UI-SPEC exists for this phase, so the flagged assumptions in the plan (wave-header fold, no-wave header, zero-plan phase, Enter/Esc reach) remain unratified until the phase's UAT — 04-01 set this precedent for the switch."
---

# Phase 4 Plan 2: Wave-grouped phases, the complete plan page, and wrap instead of pan Summary

**Enter walks the recap from the project into a phase — whose plans group under their own frontmatter waves and fold on Enter — and then into a plan page that renders status, dependencies, autonomy and every must_haves list; Esc walks back up with every level's cursor and scroll restored, and every line wraps at 30 cells with no horizontal scroll anywhere.**

## Performance

- **Duration:** ~26 min (from the plan's ledger base commit at 16:38:47Z to this summary; no per-plan start timestamp is written to disk)
- **Started:** 2026-09-14T16:38:47Z (the `plan_head_before` commit's time, used as the proxy)
- **Completed:** 2026-09-14T17:05:00Z
- **Tasks:** 3
- **Files modified:** 10 (2 created, 8 modified)

## Accomplishments

- The drill-down ships end to end. `internal/tui/recap.go` grows the level enum (`recapLevelRoot/Phase/Plan`), the canonical selection identity (`recap.selectedID` — a `Phase.ID`, a `Plan.ID` or a wave's `phaseID/wave:<key>`, never a row index), and the two transitions: `descend` resolves the cursor against the freshly rendered rows and `ascend` walks back one level; `q` and Ctrl-C keep the only quit jobs. `TestRecapPTY` drives the whole path through the built binary under a real PTY — Enter reaches a phase-level literal no root frame carries, Esc brings the root's report back.
- Wave grouping reads `Plan.Wave`, the frontmatter-derived pointer, and nothing else: `recapPhaseBody` emits one selectable header per wave in ascending order, then its plan rows in the model's canonical order; a plan whose wave is absent (nil, never zero — Phase 3 keeps absence distinguishable) lands under a final header that names the absence. A collapsed header keeps its wave number and its plan count, and the cursor stays on the header it folded, so a second Enter undoes the first.
- The complete plan page renders what the model publishes and formats nothing into a claim: identity, status, wave, `depends_on` one entry per wrapped line, `autonomous` (a false value is the human-checkpoint signal, rendered as the fact it is), all four `must_haves` lists under their own subheadings with absent lists stated rather than omitted, and the summary's status, coverage entries and key files. Nil wave and nil autonomy render as absent, distinctly from `0` and `false` (T-04-07); hostile frontmatter reaches the page sanitized (T-04-06).
- The two disciplines the log could not be inherited from both land. First, the follow math speaks the viewport's own unit: `recapWrappedHeights` is integer ceil over `ansi.StringWidth` at `recapBodyWidth(vp)` — the same strings and the same width `recapPublish` hands the viewport, one shared arithmetic rather than two parallel width computations — and `recapFollowCursor` corrects the offset only when the selected row's head is above the band or its tail below it. Second, each level stores its own `recapOffset{cursor, offset}` under a slot key (`root`, `phase:<id>`, `plan:<id>`), and `recapEnter` reads the target slot's cursor before publishing, so ascending restores rather than recomputes.
- The body gained one writer. `syncRecap` now calls `recapPublish` instead of `SetContentLines`, so a resize re-applies the level's stored cursor and scroll instead of resetting the level the user walked to (D-06) — the same path every move, toggle and entry already used.
- The no-pan rule is pinned as an absence: `TestRecapNoPan` asserts no recap ladder, footer zone or help group names a pan binding and the recap's viewport never receives a horizontal offset, while `TestViewSwitchState` — 04-01's log-side regression net, unmodified — proves the shared key-routing change left the log's pan and state untouched (T-04-09).

## Task Commits

Each task was committed atomically:

1. **Task 1: Enter descends into a phase, whose plans group under togglable wave headers** - `fab15d2` (feat, 9 files)
2. **Task 2: The complete plan page, and the ascent back** - `45e392c` (feat, 3 files)
3. **Task 3: Wrapped-line cursor-follow, and state that survives every move** - `7658525` (test, 1 file)

**Plan metadata:** the `docs(04-02)` commit carrying this SUMMARY plus STATE.md, ROADMAP.md, REQUIREMENTS.md and WINDOWS.md.

## Files Created/Modified

- `internal/tui/recap.go` - the level enum and selection identity, `descend`/`ascend`/`recapEnter`/`toggleWave`, `recapPhaseBody` + `recapWaveHeader` (the wave groups), `recapPlanBody` with its four section renderers, `recapLines` (the marker splice), `recapWrappedHeights`/`recapBodyWidth`/`recapFollowCursor`, the per-level store (`recapOffset`, `cursors`, `recapSlot`/`recapStore`/`recapStored`), and `recapPublish` as the body's single writer
- `internal/tui/recap_test.go` - `TestRecapPhaseBody` (descent/ascent, group order, the fold, the plan-row descent, the zero-plan phase, render stability, the overlay, the 80x24 golden, the collapsed header), `TestRecapPlanPage` (every block, the pane sweep, the 80x24 golden, the summary block, absent-vs-default, hostile frontmatter), `TestRecapRoundTrip`, `TestRecapNoPan`, `TestRecapWrapFollow` and `TestRecapCursorFollow`
- `internal/tui/testdata/golden-recap-phase-80x24.golden` (new) - the phase level's byte-stable frame with its wave groups
- `internal/tui/testdata/golden-recap-plan-80x24.golden` (new) - the plan page's byte-stable frame
- `internal/tui/testdata/golden-recap-root-80x24.golden` - one line re-frozen: the root now marks its selected row with the `>` gutter (see Deviations)
- `internal/tui/model.go` - `syncRecap` publishes through `recapPublish`
- `internal/tui/keys.go` - `enterHint`/`escHint` and the recap's Enter/Esc group in `fullHelp`
- `internal/tui/view.go` - the help-overlay split's comment re-measured for the recap's new 6/6 group layout
- `test/recap_pty_test.go` - the drill-down leg (Enter to a phase-level literal, Esc back past a mark)
- `test/tui_pty_test.go` - `ptySession.mark`/`waitForOutputAfter`, the mark-scoped waits the ascent leg needs

## Decisions Made

- **Identity, never an offset, at every level.** `recapResolved` matches the stored key against the freshly rendered rows on each publish, so a refresh finds the selection again; `Enter` branches on the row's `kind` (text/phase/wave/plan), never on its index. This is the Phase-2 anchor (D-10) applied to two new levels.
- **`recapPhaseBody` and `recapPlanBody` return `[]recapRow`, not the `[]string` the plan's artifact table named.** The key router needs each row's kind and the follow math needs each row's identity, and the strings are derived once in `recapLines` — the same transformation the viewport receives, which is exactly the "one shared helper, never two parallel computations" the plan's Task 3 requires.
- **The body has one writer.** `recapPublish` renders, re-applies the stored cursor and scroll, follows, then stores; `syncRecap` calling it is what makes the D-06 guarantee hold across resizes rather than only across key presses.
- **The per-level store is a map keyed by slot**, not fields on the level or one global offset: `recapEnter` stores the current level, moves, reads the target slot's cursor and publishes. Mutation-probed — recomputing the cursor fails both ascents and all three stored slots with exact diagnostics.
- **A collapsed header keeps both its wave number and its plan count** (D-02), and the cursor stays on the header it folded, so folding is undoable with a second Enter.
- **The breadcrumb orders `line + path + milestone` and drops the milestone clause first** when the band does not fit: the path is what the band exists to carry (D-01), the milestone is decoration, and the row is chrome — it cuts rather than wraps.
- **Page keys stay row units at the root and phase levels** (the cursor lands on a row), while the plan page — which has no cursor list — is the one level whose page keys scroll the viewport directly (`recapScrollsViewport`).
- **The recap's overlay words Enter `open` and Esc `back` through per-view hint copies** (`enterHint`/`escHint`): the log's Enter still runs the search prompt and its Esc still closes the overlay or clears the filter, so the binding stays shared and only its help wording is chosen at the render site (D-08).
- **Task 3 shipped no production change.** Mutation probes (row-unit heights → 118 failures across the 30/45-cell tiers; an offset recompute → the plan page returns at 0 instead of 9; a cursor recompute → both ascents fail) proved the follow and the store were already correct as written by Tasks 1-2, so the task's deliverable is the proof: one test file, all four of the plan's Task 3 files untouched.
- **`m.recapStore()` at the top of `recapEnter` is redundant** — every path ends in `recapPublish`, which stores — and was kept as the explicit "store before leaving" statement after being mutation-probed: removing it changes no observable behaviour, so no artificial assertion was added to pin it.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing critical] `internal/tui/keys.go`: the recap's overlay must name the keys the drill-down adds**
- **Found during:** Task 1 (the help overlay's recap groups)
- **Issue:** D-08's rule is that the `?` overlay lists the keys the active view honours; the drill-down adds Enter and Esc meanings the overlay did not carry, so the recap's help would have documented a view that no longer exists. The two views share one Enter and one Esc binding, so the wording has to be chosen per view.
- **Fix:** added `enterHint()`/`escHint()` — copies of the shared bindings with the recap's help text (`enter` → `open`, `esc` → `back`) — and the recap's Enter/Esc group in `fullHelp`; no binding's behaviour changed. `view.go`'s two-column split comment was re-measured for the recap's new 6/6 group layout.
- **Files modified:** `internal/tui/keys.go`, `internal/tui/view.go`
- **Verification:** `internal/tui/recap_test.go#TestRecapPhaseBody/the recap's own overlay names the keys the drill-down adds`; `go test ./internal/tui/ -count=1`.
- **Committed in:** `fab15d2`

**2. [Rule 3 - Blocking] `test/tui_pty_test.go`: the PTY harness could not observe an ascent**
- **Found during:** Task 1 (the PTY drill-down leg)
- **Issue:** `waitForOutput` matches everything the session has ever written, which is exactly wrong for the ascent leg — the root's `Position` heading was in the buffer before the descent, so waiting for it after Esc would have passed on stale bytes and proved nothing.
- **Fix:** added `ptySession.mark()` and `waitForOutputAfter(t, mark, want, timeout)`: a position in the output stream, matched only past the mark (a pattern straddling the mark still counts — the match must *end* after it — so a frame split across two reads is not missed). No existing wait changed.
- **Files modified:** `test/tui_pty_test.go`
- **Verification:** `go test ./test/ -run TestRecapPTY -count=1`; the descent and ascent legs both fail if their mark is removed.
- **Committed in:** `fab15d2`

**3. [Rule 3 - Blocking] the root golden re-frozen for exactly one line**
- **Found during:** Task 1 (the root level's selection marker)
- **Issue:** `golden-recap-root-80x24.golden` (04-06's fixture) went red when the root level gained the selected-row gutter marker — the root now shows `>` on its current phase row, the same splice every level uses.
- **Fix:** re-frozen deliberately with `-update` and verified line-by-line: the one changed line is `  ▸ 01 Fixture Diverging  0/1 plans` → `> ▸ 01 Fixture Diverging  0/1 plans`; no other body or footer byte moved.
- **Files modified:** `internal/tui/testdata/golden-recap-root-80x24.golden`
- **Verification:** the golden diff is one line; `go test ./internal/tui/ -run TestGoldenRecapRoot -count=1`.
- **Committed in:** `fab15d2`

---

**Total deviations:** 3 auto-fixed (1 missing-critical, 2 blocking), plus the two plan-shape notes recorded as decisions: the body renderers return `[]recapRow` where the artifact table said `[]string`, and Task 3's declared production files needed no change because Tasks 1-2 had already written the follow and the store.

**Impact on plan:** All three auto-fixes were forced by the plan's own instructions (D-08's overlay rule, the PTY ascent's observability, the marker splice's introduction). No scope creep: no module added, no golden re-frozen beyond the one line the marker legitimately moved.

## Issues Encountered

- **Mutation B (removing `m.recapStore()` from `recapEnter`) failed no test.** Investigated rather than papered over: `recapPublish` — called at the end of every move, toggle, entry and resize — ends with `recapStore()`, so the call is behaviourally redundant. Kept as documentation of intent; no artificial assertion was added to pin an unobservable line.
- **No other failures.** `go build ./...`, `go vet ./...`, `GOPROXY=off go build ./...`, `go test ./internal/... -count=1`, `go test ./test/ -run TestRecapPTY -count=1` and the full `go test ./... -count=1` are all green; the two known load-flaky tests did not fire in this plan's runs and were not touched.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- 04-03's coverage and divergence figures reach the frame through the same published-model rule this plan followed: nothing on the phase or plan levels is re-derived, and a new figure lands as a new published field plus a line builder, never a presenter-side computation.
- 04-04 (refresh) builds on the identity anchor directly: `recapResolved` already re-resolves the selection against freshly rendered rows, and the per-level store already survives every publish — the refresh path is the remaining caller that must go through `recapPublish`.
- 04-05's human checkpoints can render from `Plan.MustHaves` and the summary block, whose section shapes are settled here.
- 04-06 owns the phase and plan goldens jointly with this plan: both frames are byte-stable at 80x24 now (`golden-recap-phase-80x24.golden`, `golden-recap-plan-80x24.golden`), and the root golden moved by one line under a deliberate re-freeze.
- One human look is owed and routed through the coverage block (D10): the folded wave groups, the plan page and the breadcrumb at 80/45/30 columns in a real herdr pane. The plan's five flagged assumptions (level edges, no-wave plans, the empty phase, wave ordering, the expanded fold default) remain unratified until the phase's UAT.

## Self-Check

- Created and modified files verified on disk: `internal/tui/testdata/golden-recap-phase-80x24.golden`, `internal/tui/testdata/golden-recap-plan-80x24.golden` — FOUND.
- Task commits verified in `git log`: `fab15d2`, `45e392c`, `7658525` — FOUND.
- `actuals.commits: 3` is the ledger measurement taken at SUMMARY-write time — `git rev-list --count 2d01f2eb54a2ccb568d96cd0244b7df55d6f025e..HEAD` over the three task commits, before the plan-metadata commit that carries this file.

## Self-Check: PASSED

---
*Phase: 04-recap-dashboard-derived-kpis*
*Completed: 2026-09-14*
