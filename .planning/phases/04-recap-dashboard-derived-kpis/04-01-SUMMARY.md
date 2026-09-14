---
phase: 04-recap-dashboard-derived-kpis
plan: 04-01
subsystem: tui
tags: [go, bubbletea, tui, recap, view-switch, hint-ladders, empty-state, read-only, wrap-not-pan]

# Dependency graph
requires:
  - phase: 03-gsd-parser-headless
    plan: 03-05
    provides: "the published gsd.Model (Project.Root/HasPlanning, Phases, State.Blockers, Totals, Problems) and internal/render's text mirror, whose grammar this plan's recap renders"
provides:
  - "internal/tui/model.go: tui.Options (profile + ProjectRoot) replacing Run's trailing profile parameter, the view dimension (viewKind, viewLog/viewRecap, model.view), cycleView's Tab switch above the mode ladder and below it the untouched help-close branch, and model.recap"
  - "internal/tui/recap.go: the recapState (parsed model, valid/loading/failed, its own soft-wrapped viewport), the settable recapParse seam defaulting to gsd.Parse(Options.ProjectRoot), the epoch guard, the breadcrumb band, the root level as the mirror's sectioned report, and D-07's empty state"
  - "internal/tui/keys.go: per-view hint ladders and help groups (D-08) — the log's gains `tab recap`, the recap's names its own keys and `tab log`, both end every rung in `? help`"
  - "internal/render/recap_text.go: the exported report grammar both surfaces render — the three heading constants, GlyphComplete/GlyphCurrent/GlyphPending, RecapIndent, RecapPositionLines, RecapAttentionLines, RecapCountColumn, RecapPhaseLine"
  - "internal/gsd/model.go: Totals.CompletePhases, accumulated in RecomputeTotals's existing phase loop"
  - "test/recap_pty_test.go: the end-to-end PTY proof that Tab reaches a populated recap through the built binary"
affects: [04-02, 04-03, 04-04, 04-05, 04-06]

# Actuals (#2632) — same estimateTokens scale as the plan's estimate (chars/4 over the realized diff).
actuals:
  tokens: 19686
  tasks: 3
  commits: 4
plan_head_before: 7faaf47c79ac12282dc298c4f22ada14284c244a

tech-stack:
  added: []
  patterns:
    - "One parse per entry, off the update goroutine: entering the recap starts a single gsd.Parse through the settable seam, and a generation counter drops a result a retry has superseded"
    - "Two viewports, one owner each: no recap path writes the log's viewport and no log path writes the recap's (Pitfall 8); the recap's is created with SoftWrap on for its whole life, which is the whole of D-04's wrap-not-pan rule"
    - "Presenters derive nothing: every glyph, count and clause the recap renders is a published gsd.Model field (D-12), and the one figure the mirror omits — the progress line — is read from Totals, never from STATE.md's declared counters (D-09)"
    - "One vocabulary for the screen and the mirror: the recap renders internal/render's exported headings, glyphs, count column and line builders rather than a second spelling of them (D-10)"
    - "A ladder per view: each ends in `? help` and names the switch to the other view, so the rung the width ladder keeps is the one that names its own view's way out"
    - "The view dimension is orthogonal to the mode ladder: prompt and help behave identically in both views, and the help-close branch restores the base mode without ever writing m.view"

key-files:
  created:
    - internal/tui/recap.go
    - internal/tui/recap_test.go
    - test/recap_pty_test.go
  modified:
    - cmd/efx-next/main.go
    - internal/gsd/model.go
    - internal/render/recap_text.go
    - internal/render/recap_text_test.go
    - internal/tui/keys.go
    - internal/tui/model.go
    - internal/tui/model_test.go
    - internal/tui/view.go
    - internal/tui/view_test.go
    - internal/tui/golden_test.go
    - internal/tui/testdata/live-log-80x24.golden
    - internal/tui/testdata/search-zero-matches.golden
    - test/live_tree_test.go
    - .planning/phases/04-recap-dashboard-derived-kpis/deferred-items.md

key-decisions:
  - "The log's ladder gains the switch in a NEW widest rung rather than inside an existing one, so every rung the UI-SPEC pinned — and every width it was pinned at — renders byte-identically; the switch is the first group dropped, and `? help` still ends every rung"
  - "The state zone yields before the hints: at 80 cells with a state literal showing, footerZones' documented precedence (the ladder outranks the state; the counter and `? help` outrank everything) keeps the rung carrying `tab recap` and tail-truncates the state into the 21-22 cells left — the filter marker keeps its prefix and the head of its query"
  - "fullHelp and hintLadder take a view; ShortHelp/FullHelp stay the key.Binding interface entry points and delegate to the log's tables, because the help component's interface takes no view argument"
  - "The recap's `?` overlay documents the recap's own keys only: no search grammar, no pan or copy groups — the overlay lists the keys the active view honours (D-04, D-08)"
  - "The empty state branches on Project.HasPlanning, so a `.planning/` that exists with zero phases renders the ordinary report and never the outside-a-project copy (D-07, RECAP-05)"
  - "The recap's body band is the log's less the breadcrumb row, floored at one, so the frame is exactly its pane at 80x24, 45x24 and 30x10 and the guard frame still takes over below 24x4"
  - "Task 3's acceptance named three pane sizes; the empty-state test asserts all three by driving the model's own WindowSizeMsg path, so the viewport is re-cut the way a terminal re-cuts it"

requirements-completed: [RECAP-02, RECAP-05]

coverage:
  - id: D1
    description: "Tab in the log opens a recap rendered from one gsd.Parse of the CLI-resolved project root: the mirror's three section headings, each phase's derived glyph, its plan/summary counts, and the Position section's derived `phases N/M · plans N/M` read from Totals"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestViewSwitchState/the recap root renders the report"
        status: pass
      - kind: e2e
        ref: "test/recap_pty_test.go#TestRecapPTY (the built binary under /usr/bin/script: Tab reaches Position, q exits 0, alt screen restored)"
        status: pass
    human_judgment: false
  - id: D2
    description: "The switch is lossless both ways: the log comes back with its cursor, its scroll offset and its applied filter intact, and the recap keeps its own scroll position instead of resetting to its root"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestViewSwitchState/the recap root renders the report"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestViewSwitchState/the switch preserves both views' scroll"
        status: pass
    human_judgment: false
  - id: D3
    description: "Outside a GSD project the recap opens on `no .planning/ found` plus the body line naming the artifacts it reads and the GSD commands that create them, stays fully usable (overlay, Tab back), and a `.planning/` with zero phases renders the ordinary report instead"
    requirement: RECAP-05
    verification:
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapEmptyState/outside a project the recap names what it reads and stays usable"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapEmptyState/a zero-phase planning tree is not the empty state"
        status: pass
    human_judgment: false
  - id: D4
    description: "Both views' hint ladders carry the switch entry naming the other view and end in `? help`, and the `?` overlay lists the switch group in each view while the log's search grammar stays the log's alone"
    requirement: RECAP-02
    verification:
      - kind: unit
        ref: "internal/tui/view_test.go#TestHintLadder/each ladder names its own switch and keeps help last"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestViewSwitchState/the recap root renders the report (overlay `tab log`, no grammar line)"
        status: pass
    human_judgment: false
  - id: D5
    description: "Every frame is exactly its pane: the log's goldens carry the new footer, the recap's empty and zero-phase frames measure their pane at 80x24, 45x24 and 30x10, and no frame carries an ESC byte in the monochrome profile"
    verification:
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGoldenFrames, TestGoldenColourOverlay, TestGoldenZeroMatch, TestFooterFits"
        status: pass
      - kind: unit
        ref: "internal/tui/recap_test.go#TestRecapEmptyState (assertRecapFits: 80x24, 45x24, 30x10)"
        status: pass
    human_judgment: false
  - id: D6
    description: "The recap and the switched footer read correctly to the eye in a real pane — the breadcrumb band, the report at 80/45/30 columns, and the footer's new state-zone truncation at 80 cells when a state literal is showing"
    verification: []
    human_judgment: true
    rationale: "On-screen legibility is not provable by bytes. The in-process assertions and goldens prove the geometry and the copy; whether the truncated state zone (`HEAD not loaded - r...`) and the recap's bands read well in a herdr pane is a human look. 04-06 owns the byte-level recap goldens; this row is the human pass over the switch and the footer."
  - id: D7
    description: "The Wave 0 live-tree literals are re-measured against the tree as it stands (four phase directories, one ROADMAP phase without one), so the phase starts on a green suite"
    verification:
      - kind: unit
        ref: "test/live_tree_test.go#TestRecapCurrentRepository"
        status: pass
    human_judgment: false

# Metrics
duration: 39min
completed: 2026-09-14
status: complete
---

# Phase 4 Plan 1: Tab-switched recap root, the derived progress line and the empty state Summary

**Tab opens a recap that renders the mirror's own report — the derived `phases 1/3 · plans 3/4` progress, each phase's glyph and counts, the blockers — from one `gsd.Parse` of the CLI-resolved root, returns to a log with its cursor, scroll and filter intact, and opens outside a project on a deliberate `no .planning/ found` state.**

## Performance

- **Duration:** ~39 min (from the phase-04 execution start recorded in STATE.md, 15:33:33Z, to this summary; no per-plan start timestamp is written to disk)
- **Started:** 2026-09-14T15:33:33Z
- **Completed:** 2026-09-14T16:12:00Z
- **Tasks:** 3
- **Files modified:** 16 (plus the phase's `deferred-items.md`)

## Accomplishments

- The phase's tracer is shipped end to end: `cmd/efx-next` resolves the working-tree root, hands it to `tui.Run` through `Options.ProjectRoot`, and the recap parses exactly that root — `internal/tui` never calls `os.Getwd`. `TestRecapPTY` proves the path through the built binary under a real PTY: Tab reaches a populated Position section and `q` exits 0 with the alt screen restored.
- The view dimension lands beside the existing mode ladder: `viewKind`/`viewLog`/`viewRecap`, one `Switch` binding, `cycleView` bound once and routed identically in both views. The help-close branch was left untouched, which is what closes the overlay back into whichever view opened it — asserted by `TestViewSwitchState` (overlay over the recap, Esc back into the recap, then a lossless return to the log with cursor, offset and filter unchanged, and the recap's own scroll kept on re-entry).
- The recap's root is the mirror's report, not a second rendering of it: `internal/render` exports the three heading constants, the three glyphs, the indent, the count column and the line builders (`RecapPositionLines`, `RecapAttentionLines`, `RecapPhaseLine`), and `internal/tui/recap.go` composes them over the parsed model. The one line the mirror does not carry — the Position section's `phases N/M · plans N/M` — is read from `Totals`, so the screen can disagree with STATE.md's declared counters and shows the derived number (D-09).
- `gsd.Totals.CompletePhases` is published by the model, accumulated in `RecomputeTotals`'s existing phase loop rather than re-walked in the presenter.
- D-08's per-view ladders land: the log's footer shows `j/k move  / search  y copy  tab recap  ? help` at 80 cells, the recap's shows `j/k move  tab log  ? help` and no pan counter, both end every rung in `? help`, and the `?` overlay lists the switch group in both views while the search grammar stays the log's alone.
- RECAP-05's empty state lands as a state, not an error: `no .planning/ found` plus one body line naming `ROADMAP.md`, `STATE.md`, the phase directories and the two GSD commands that create them; frame composition, key handling and exit code are the populated case's, and `TestRecapEmptyState` pins both it and the zero-phase `.planning/` that must **not** render it — at 80x24, 45x24 and 30x10.
- The Wave 0 breakage is repaired: the live-tree literals were re-measured against the tree as it stands (four phase directories; one ROADMAP phase without one), so `go test ./... -count=1` is green.

## Task Commits

Each task was committed atomically:

1. **Task 1: Tab reaches a recap rendered from the parsed project root** - `6dd23d8` (feat, 11 files)
2. **Task 2: Repair the Wave 0 live-tree literals** - `17131a9` (test, 1 file)
3. **Task 3: The intentional empty state, the per-view ladders, the help groups** - `4ffc022` (feat, 9 files) and `20cd339` (test, the three-size frame sweep Task 3's acceptance names)

**Plan metadata:** `d7d4c65` (docs: this SUMMARY + STATE.md + ROADMAP.md + REQUIREMENTS.md + WINDOWS.md + deferred-items.md)

_Note: Task 3 spans two commits by design: the feature commit and the follow-up test commit that completed the acceptance sweep (the feature commit's test asserted only 80x24)._

## Files Created/Modified

- `internal/tui/recap.go` (new) - the recap view: `recapState` with its own soft-wrapped viewport, the settable parse seam and its generation guard, the loading/failed states, the breadcrumb band (sanitized root basename + milestone), the root level as the mirror's sectioned report, and the D-07 empty state
- `internal/tui/recap_test.go` (new) - `TestViewSwitchState` (report content, overlay into and out of the recap, lossless switch both ways, both views' scroll preserved) and `TestRecapEmptyState` (the outside-a-project state, the zero-phase `.planning/`, the three-pane-size sweep)
- `test/recap_pty_test.go` (new) - `writeMinimalPlanningTree` and `TestRecapPTY`: the built binary under `/usr/bin/script`, Tab → Position, `q` → exit 0, alt-screen enter/leave in the transcript
- `internal/tui/model.go` - `Options`, `Options.ProjectRoot`, `viewKind`/`viewLog`/`viewRecap`, `model.view`/`model.recap`, `setView`, `cycleView`, `syncRecap`, the resize path resizing the recap viewport
- `internal/tui/view.go` - the breadcrumb band in `render`, body/footer dispatch on the view, `helpBody`/`helpFootnote` reading the active view's groups, `narrowestHint`/`stateBudget` reading the active view's ladder
- `internal/tui/keys.go` - `KeyMap.Switch` (tab), `switchHint(to)`, `fullHelp(view)`, `hintLadder(view)`, and `ShortHelp`/`FullHelp` delegating to the log's tables
- `internal/render/recap_text.go` / `recap_text_test.go` - the shared grammar exported (headings, glyphs, `RecapIndent`, `RecapPositionLines`, `RecapAttentionLines`, `RecapCountColumn`, `RecapPhaseLine`)
- `internal/gsd/model.go` - `Totals.CompletePhases`
- `cmd/efx-next/main.go` - `runTUI` passes the resolved root through `tui.Options`
- `test/live_tree_test.go` - the re-measured literals
- `internal/tui/model_test.go`, `internal/tui/view_test.go`, `internal/tui/golden_test.go`, `internal/tui/testdata/live-log-80x24.golden`, `internal/tui/testdata/search-zero-matches.golden` - the Phase-2 expectations re-measured against the new footer bytes (see Deviations)
- `.planning/phases/04-recap-dashboard-derived-kpis/deferred-items.md` (new) - the envelope gap and the two load flakes

## Decisions Made

- **The switch rides a new widest rung, and the state zone pays for it at 80 cells.** The alternative — putting `tab recap` inside the UI-SPEC's existing widest rung — would have made every one of the UI-SPEC's pinned widths render a different footer. Instead the log's ladder is `[down+search+copy+switch+help (45), down+search+copy+help (34), …]`: every UI-SPEC rung and width renders identically, the switch is the first group dropped, and `? help` ends every rung. The cost is that at 80 cells, when a state literal is showing, `footerZones`' documented precedence (the ladder outranks the state) keeps the switch-bearing rung and tail-truncates the state into 21-22 cells: `HEAD not loaded - r...`, `filter:path:interna...`. The counter and `? help` are never at risk. This is pinned by `TestFooterZones`' new subtest, `TestHeadJump`, `TestPrompt`, `TestFilterMarker` and the two regenerated goldens rather than left implicit, and flagged for a human look in the coverage block (D6).
- **`ShortHelp`/`FullHelp` keep their signatures** and delegate to the log's tables, because the `help` component's interface takes no view argument; the frame reads the active view's tables through `hintLadder`/`fullHelp`.
- **The recap's overlay documents the recap's own keys.** D-04 leaves the recap no filter, no commit selection and no horizontal pan, so listing the log's search/copy/pan bindings there would document keys the view does not honour; the grammar footnote is the log's alone.
- **The empty state branches on `Project.HasPlanning`**, so a `.planning/` that exists but declares nothing renders the ordinary zero-phase report — the distinction the plan's must_haves and D-07 both draw.
- **The recap band is the log's less one row** (`recapBodyRows() = max(1, paneBodyRows()-1)`) for the breadcrumb, floored at one so a 4-row pane still composes a frame of exactly its height and the guard frame takes over below 24x4.
- **The parse seam stays settable** (`model.recapParse`, default `gsd.Parse(options.ProjectRoot)`): it is what let this plan assert the empty state, the zero-phase case and the switch without a filesystem tree in-process, and it is the extension point 04-06's fixture harness builds on.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing critical] `internal/render` exports the report grammar instead of the TUI re-spelling it**
- **Found during:** Task 1 (the recap root renderer)
- **Issue:** The plan's Task 1 requires the root level to be "the mirror's sectioned report" and its prohibitions require presenters to derive nothing, but `internal/render`'s headings, glyphs, indent and line builders were unexported (the package's own private helpers), so `internal/tui` could only have duplicated them — the competing-spelling failure D-10 and T-04-03 exist to prevent.
- **Fix:** exported the three heading constants, `GlyphComplete`/`GlyphCurrent`/`GlyphPending`, `RecapIndent`, `RecapPositionLines`, `RecapAttentionLines`, `RecapCountColumn` and `RecapPhaseLine`, leaving the mirror's own output byte-identical (its tests pass unchanged apart from the referenced names).
- **Files modified:** `internal/render/recap_text.go`, `internal/render/recap_text_test.go`
- **Verification:** `go test ./internal/render/ -count=1`; the mirror's output is unchanged and the TUI's frame is asserted against the same constants.
- **Committed in:** `6dd23d8`

**2. [Rule 3 - Blocking] `tui.Run`'s signature change rippled into `model_test.go`**
- **Found during:** Task 1
- **Issue:** Replacing `Run`'s trailing `Profile` parameter with `Options` broke every in-process call site in `internal/tui/model_test.go` (a file the plan's `files_modified` does not name).
- **Fix:** the call sites now pass `Options{Profile: …}`; no assertion changed.
- **Files modified:** `internal/tui/model_test.go`
- **Verification:** `go build ./... && go test ./internal/tui/ -count=1`.
- **Committed in:** `6dd23d8`

**3. [Rule 3 - Blocking] Task 3's ladder change re-measured the Phase-2 footer expectations and two goldens**
- **Found during:** Task 3 (the per-view ladders)
- **Issue:** Adding `tab recap` to the log's footer legitimately changed the bytes of every 80-cell log frame with a state literal showing, turning five Phase-2 assertions and two byte goldens red: `TestFooterZones`' wide-pane case, `TestHeadJump`, `TestPrompt`, `TestFilterMarker`, `TestGoldenZeroMatch`'s marker assertion, `live-log-80x24.golden` and `search-zero-matches.golden`.
- **Fix:** each expectation was re-measured against the rendered frame rather than loosened — the state expectations now build their truncated form with the same `truncateCells` helper the frame uses, `TestFooterZones` gained an explicit subtest pinning the truncation (the switch and `? help` survive; the state gives way), and the two goldens were regenerated with `-update` and verified line-by-line: only the footer row changed in each, no body byte moved. `internal/tui/view_test.go`'s `hintLadder()` call sites (and its extended `TestHintLadder`, which Task 3's spec requires by name) were updated in the same commit.
- **Files modified:** `internal/tui/view_test.go`, `internal/tui/model_test.go`, `internal/tui/golden_test.go`, `internal/tui/testdata/live-log-80x24.golden`, `internal/tui/testdata/search-zero-matches.golden`
- **Verification:** `go test ./internal/tui/ -count=1`; the golden diff shows one line per fixture, footer-only; `go test ./... -count=1` green.
- **Committed in:** `4ffc022`

---

**Total deviations:** 3 auto-fixed (1 missing-critical, 2 blocking).
**Impact on plan:** All three were forced by the plan's own instructions (D-10's one-grammar rule, Task 1's signature change, D-08's ladder). No scope creep. The one visible behaviour change — the footer's state zone truncating at 80 cells — is the deliberate consequence of D-08 under `footerZones`' unchanged precedence, pinned by assertions and recorded in `.planning/WINDOWS.md` and the phase's `deferred-items.md` neighbours.

## Issues Encountered

- **`TestFollowWatcherDeathIsLoud` (`test/follow_integration_test.go`) failed once under full-suite load** ("no output line within 3s"); it passed in isolation (1.2s) and in the next two full runs (66.6s, green). Pre-existing phase-01 code already recorded in `03-deferred-items.md`; logged in the phase's `deferred-items.md`, not fixed (scope boundary).
- **`TestWatchDirReCoversRemovedNamespaceDirectory` (`internal/watch`) failed once under full-suite load**, then passed standalone and on the package's re-run. Pre-existing watcher-recovery timing; logged, not fixed.
- **`gsd.Totals.CompletePhases` is not in the JSON envelope** (`internal/render/recap.go`'s `jsonRecapTotals`), so `recap --json` cannot show the `phases N/M` figure the screen derives. The envelope's totals shape is 04-03's file (KPI-01), so the field is deferred, not added here — recorded in the phase's `deferred-items.md`.
- **The envelope-vs-screen parity check this plan was expected to give is partial:** T-04-03's mitigation ("the recap rendering the same fixture the envelope test uses") becomes fully exercisable in 04-06, which owns the shared fixture and the recap goldens.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- 04-02 can build the phase level on `recapState` (its fields and viewport), `cycleView`, the `Switch` binding and the ladder/overlay tables; the recap's level is the root today, and no competing state was introduced.
- 04-03 owns the envelope's totals shape: `Totals.CompletePhases` exists on the model and reaches the frame, and the `jsonRecapTotals` field is the one addition that would bring `recap --json` to parity.
- 04-06 owns the fixture tree, the golden harness and the byte-level recap fixtures (`golden-recap-*-80x24`), plus the monochrome ESC assertion over the empty state; this plan asserts those states in-process only.
- The full suite is green: `go build ./...`, `go vet ./...`, `GOPROXY=off go build ./...`, `go test ./internal/tui/ ./internal/gsd/ -count=1`, `go test ./test/ -count=1` (69.6s), `go test ./... -count=1` (66.6s). The recap's frames are deterministic across re-runs (`-count=2`).
- One human look is owed and routed through the coverage block (D6): the switch and the footer's state-zone truncation in a real herdr pane.

## Self-Check

- Created files verified on disk: `internal/tui/recap.go`, `internal/tui/recap_test.go`, `test/recap_pty_test.go` — FOUND.
- Task commits verified in `git log`: `6dd23d8`, `17131a9`, `4ffc022`, `20cd339` — FOUND.
- `actuals.commits: 4` is the ledger measurement taken at SUMMARY-write time — `git rev-list --count 7faaf47c79ac12282dc298c4f22ada14284c244a..HEAD` over the four task commits (`6dd23d8`, `17131a9`, `4ffc022`, `20cd339`), before the plan-metadata commit `d7d4c65` that carries this file.

## Self-Check: PASSED

---
*Phase: 04-recap-dashboard-derived-kpis*
*Completed: 2026-09-14*
