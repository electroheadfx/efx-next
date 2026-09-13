---
phase: 02-live-log-view
plan: 01
subsystem: ui
tags: [bubbletea, lipgloss, bubbles, tui, golden-frames, pty, script, help-overlay, alt-screen]

# Dependency graph
requires:
  - phase: 01-core-pipeline
    provides: the bounded window pipeline (git.Extract, log.ParseWindow, log.Slice), the sanitized log.Commit/Window model, the internal/render palette and WriteText mirror, internal/follow's snapshot-on-event Follower, and the two-valued exit contract in cmd/efx-next
provides:
  - the interactive tier: a bare `efx-next` enters the Log view on the alternate screen, renders the loading row and then the follower's bounded window
  - the terminal-lifecycle contract (guard before discovery, alt-screen restore on q and SIGINT) proven under a real PTY
  - the golden-frame harness with a `-update` regen flag and four committed fixtures
  - the `?` help overlay with its two-column rule at W >= 60 and the verbatim search grammar line
affects: [02-02, 02-03, 02-04, 02-05, 02-06]

# Actuals (#2632) — same estimateTokens scale (chars/4 over the realized diff) as the plan's estimate.
actuals:
  tokens: 17427
  tasks: 3
  commits: 6
plan_head_before: ef43d6b802a6bb333667bb7aacde53bf26b77798

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Clock seam: relative labels are computed when a window arrives and stored in row strings, so render() reads no clock and two consecutive frames are byte-identical"
    - "Per-group help rendering: the frame owns the column split because FullHelpView lays the groups it is handed side by side"
    - "PTY testing through BSD /usr/bin/script with `stty rows 24 cols 80` before exec, and a pidfile written by the wrapping shell so a signal reaches the binary without a process lookup race"

key-files:
  created:
    - internal/tui/model.go
    - internal/tui/view.go
    - internal/tui/keys.go
    - internal/tui/model_test.go
    - internal/tui/golden_test.go
    - internal/tui/testdata/live-log-80x24.golden
    - internal/tui/testdata/live-log-24x4.golden
    - internal/tui/testdata/guard-20x3.golden
    - internal/tui/testdata/guard-10x2.golden
    - test/tui_pty_test.go
  modified:
    - cmd/efx-next/main.go
    - internal/render/text.go
    - internal/render/text_test.go
    - go.mod
    - go.sum

key-decisions:
  - "The help body is split into two macro-columns by the frame (mid = len(groups)/2), keeping Move/Page/Pan in the left column and Search/View/Copy/Quit in the right; the component's FullHelpView renders what it is handed side by side and would never stack groups itself"
  - "The PTY tests use /usr/bin/script, never github.com/creack/pty, and the pidfile the shell payload writes before exec is what makes the SIGINT case race-free"
  - "colour and terminal-ness stay independent: --color=never on a TTY still repaints, --color=always into a pipe still refuses"

patterns-established:
  - "Guard branch first: the below-floor branch precedes every other branch in render(), so the model's first View() at 0x0 is a correct frame"
  - "Epoch-guarded follower: every window and failure carries the follower generation, and a superseded generation's message is dropped rather than applied"
  - "Fire-and-forget refresh: `r` returns a tea.Cmd that starts a goroutine, never inline work in Update — the emit closure calls Program.Send on an unbuffered channel"

requirements-completed: [CLI-01, ROBUST-01]

coverage:
  - id: D1
    description: "A bare `efx-next` on a terminal enters the Log view on the alternate screen, never blank at launch, with the follower started from Init()"
    requirement: CLI-01
    verification:
      - kind: integration
        ref: "test/tui_pty_test.go#TestTerminalRestore"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestWindowMsgReceipt"
        status: pass
    human_judgment: false
  - id: D2
    description: "A non-terminal stdout refuses with the fixed copy, exit 1, empty stdout and no partial alt-screen state; the guard fires before repository discovery"
    requirement: CLI-01
    verification:
      - kind: integration
        ref: "test/tui_pty_test.go#TestTUINonTTYRefusal"
        status: pass
    human_judgment: false
  - id: D3
    description: "The two-valued exit contract: clean quit and interrupt exit 0, a recovered panic exits 1; the terminal is restored after q and after SIGINT"
    requirement: ROBUST-01
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestTUIExitMapping"
        status: pass
      - kind: integration
        ref: "test/tui_pty_test.go#TestTerminalRestore"
        status: pass
    human_judgment: false
  - id: D4
    description: "The frame is total at every size: the guard view below 24x4 (with the dim current-size row when H >= 2), and the log returns on a resize with no key press"
    requirement: ROBUST-01
    verification:
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGuardView"
        status: pass
      - kind: unit
        ref: "internal/tui/testdata/guard-20x3.golden, internal/tui/testdata/guard-10x2.golden"
        status: pass
    human_judgment: false
  - id: D5
    description: "render() is byte-stable across consecutive calls on an unmodified model, for the guard, empty and populated frames; colour adds SGR bytes only and stripping them restores the monochrome fixture"
    requirement: ROBUST-01
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestTUIByteStableRender"
        status: pass
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGoldenColourOverlay"
        status: pass
    human_judgment: false
  - id: D6
    description: "The `?` overlay takes the body region over, closes on ?/Esc/q, renders two columns at W >= 60 and one at 59, and carries the verbatim search grammar line unreflowed"
    requirement: CLI-01
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestHelpMode, internal/tui/model_test.go#TestHelpOverlayColumns"
        status: pass
    human_judgment: false
  - id: D7
    description: "`r` re-extracts off the update goroutine and preserves the cursor anchor"
    requirement: CLI-01
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestRefresh"
        status: pass
    human_judgment: false
  - id: D8
    description: "Real-pane legibility at ~80, ~45, ~30 and 24x4 columns"
    verification: []
    human_judgment: true
    rationale: "Whether the layout reads well in an actual herdr pane is an aesthetic judgement the golden frames cannot make; the plan records it as the manual UAT item in 02-VALIDATION.md."

# Metrics
duration: 19min
completed: 2026-09-13
status: complete
---

# Phase 2 Plan 01: Live Log View Summary

**A bare `efx-next` now opens the alternate screen on a live git log — follower-driven, guard-total down to 0x0, byte-stable when idle, with a two-column `?` overlay and a PTY-proven terminal restore on both `q` and SIGINT**

## Performance

- **Duration:** 19 min
- **Started:** 2026-09-13T17:01:43Z
- **Completed:** 2026-09-13T17:21:01Z
- **Tasks:** 3
- **Files modified:** 14

## Accomplishments

- The interactive tier exists: `cmd/efx-next/main.go` dispatches a no-argument (or `--color`) invocation to `tui.Run`, with the terminal probe before repository discovery so a redirected run is refused before any git fork.
- The model follows the Phase-1 pipeline without forking git itself: the follower is started from `Init()` under a generation epoch, so a superseded follower's last window is dropped and a refresh's intentional close is never mistaken for watcher death.
- The frame is total and stable: the guard branch precedes everything (0x0 is a correct frame), no clock is read during assembly, and the four committed golden fixtures pin 80x24, 24x4 and both guard sizes.
- The terminal-lifecycle contract is proven against a real PTY: alt-screen enter and leave on `q` and on a real SIGINT, both exit 0, with the refusal path asserted verbatim.
- `?` opens the overlay in the body region — two columns at 60 cells, one at 59 — with the search grammar line rendered as-is.

## Task Commits

Each task was committed atomically:

1. **Task 1: The TUI opens the Log view end-to-end (tracer)** - `a15623a` (feat)
2. **Task 2: The golden-frame harness and the guard/byte-stability contract** - `d7513dc` (test)
3. **Task 3: Help overlay, manual refresh, PTY/pipe terminal lifecycle (tdd)** - `9123eb0` (test, RED) → `1b2fe66` (test, assertion refinement) → `51b1415` (feat, GREEN) → `1f8e0ae` (test, verbatim refusal + event-driven PTY wait)

**Plan metadata:** the docs commit that carries this SUMMARY.

_Note: TDD tasks may have multiple commits (test → feat → refactor)._

## Files Created/Modified

- `cmd/efx-next/main.go` - the no-argument dispatch, `runTUI`'s guard order (terminal probe, then `git.Discover`, then `git.CommonDir`), and the `tui.Run` call site
- `internal/tui/model.go` - the tea.Model, the follower epoch, `Run`/`Init`/`Close`, the refresh command, and `ExitCode`
- `internal/tui/view.go` - `render()`'s branch order, the guard frame, the banner row, the body (log, empty, loading, help), the footer ladder, and the help overlay's column split
- `internal/tui/keys.go` - the KeyMap, the declared group order the overlay renders, and the footer hint ladder
- `internal/tui/model_test.go` - the terminal-free model tests: exit mapping, guard at 0x0, byte stability, window receipt, help mode, columns, quit, key inertness, refresh, banner widths
- `internal/tui/golden_test.go` - the stdlib `-update` harness and the guard/colour assertions
- `internal/tui/testdata/*.golden` - the four committed fixtures
- `test/tui_pty_test.go` - the refusal and terminal-restore integration tests under `/usr/bin/script`
- `internal/render/text.go`, `internal/render/text_test.go` - the exported SGR palette, `Style`, and `RelativeLabel` the model reconstructs from
- `go.mod`, `go.sum` - the four pinned modules

## Decisions Made

- **Two-column split by declared order** (mid = len(groups)/2): Move/Page/Pan stay together in the left column, Search/View/Copy/Quit take the right. The component's `FullHelpView` lays the groups it is handed side by side, so stacking groups into exactly two macro-columns is the frame's job.
- **The overlay is not a floating box**: it takes the body region over, which is why the grammar line renders as-is rather than being reflowed into a bordered panel.
- **`--color` and terminal-ness stay independent**: the guard reads `Profile.Terminal`, never `Profile.Enabled`.
- **PTY via `/usr/bin/script`**, never `creack/pty`, with the child PID written to a pidfile before `exec` so the SIGINT case needs no process lookup.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `go mod tidy` cannot complete offline: `bubbles` declares a test-only dep absent from the module cache**
- **Found during:** Task 1 (the tracer's offline verification)
- **Issue:** `GOPROXY=off go mod tidy` fails with `module lookup disabled by GOPROXY=off` for `github.com/charmbracelet/x/exp/golden v0.0.0-20250806222409-83e3a29d542f`, a test-only dependency of `charm.land/bubbles/v2` (only a `.lock` file is cached). A plain (networked) tidy would add that module to `go.mod`, which the plan's prohibitions forbid; the plan's `fails_when` explicitly rejects the non-fatal-complaint reading.
- **Fix:** used `go mod tidy -e` (the documented "proceed despite errors loading packages" path). It exits 0 offline, leaves `x/exp/golden` at count 0 in both `go.mod` and `go.sum`, and `GOPROXY=off go build ./...` succeeds.
- **Files modified:** go.mod, go.sum
- **Verification:** `grep -c 'x/exp/golden' go.mod go.sum` → 0 and 0; `GOPROXY=off go build ./...` exits 0.
- **Committed in:** a15623a (Task 1 commit)

**2. [Rule 2 - Missing critical functionality] Test fixtures must carry no path by which git text reaches the frame un-reconstructed**
- **Found during:** Task 1 (the tracer's threat-model check, T-02-01/T-02-05)
- **Issue:** the task's own code was already palette-reconstructed, but the new test fixture surface had to hold the same line — a fixture that rendered a raw field would have made the golden bytes prove the wrong contract.
- **Fix:** every fixture field goes through `commitRow`/`raccordRow`/`render.Style`; the golden `-update` path refuses to write an ESC byte into a monochrome fixture.
- **Files modified:** internal/tui/golden_test.go, internal/tui/testdata/*
- **Verification:** `TestGoldenColourOverlay` (strip SGR → byte-identical to the monochrome fixture); the ESC guard in `goldenFrame`.
- **Committed in:** d7513dc (Task 2 commit)

**3. [Rule 1 - Bug] The window-receipt path needed an explicit empty state rather than a loading fallthrough**
- **Found during:** Task 2 (the byte-stability test)
- **Issue:** a zero-commit window rendered `loading...` because `newModel` starts with `loading: true`; the empty state (an unborn HEAD's honest frame) was unreachable from a test and from a real unborn repo.
- **Fix:** `setWindow` clears `loading` on every received window, so a zero-commit window lands the empty state while the pre-window frame stays the loading row.
- **Files modified:** internal/tui/model.go, internal/tui/model_test.go
- **Verification:** `TestWindowMsgReceipt/zero commits is a state, not an error` and `TestTUIByteStableRender/empty window`.
- **Committed in:** a15623a (Task 1) / d7513dc (Task 2, the fixture assertion)

### Documented plan-prose conflict (no code deviation)

**`guard-10x2.golden` carries two rows.** Task 2's action prose says the 10x2 guard frame renders only `need 24x4` "because H < 2", but the plan's own must-have truth is `H >= 2` for the dim current-size row (and 10x2 has H = 2). The fixture therefore contains both `need 24x4` and `current 10x2`; the task's acceptance criteria (`need 24x4` present, no commit/footer text) and its verify greps are satisfied. The must-have truth was treated as authoritative.

**Dependency-count wording.** The plan's prohibition speaks of "four new direct dependencies"; after `tidy -e` the three modules the code imports (bubbletea, bubbles, lipgloss) are direct and `x/ansi` (imported only by the test's `lipgloss.Width` path via lipgloss) stays `// indirect`. The plan's verify checks module versions, which pass: bubbletea v2.0.9, bubbles v2.2.1, lipgloss v2.0.5, x/ansi v0.11.7.

### TDD note (Task 3)

RED `9123eb0` fails on exactly one assertion — `TestHelpOverlayColumns/two_columns_at_60`, "two columns = false, want true" — while the rest of the new tests characterize behavior Task 1 had already landed. GREEN `51b1415` turns it green. The intermediate `1b2fe66` refines the assertion's needle pair: the original pairing (Move with Pan on one line) assumed a column split that the UI-SPEC's declared group order does not imply, since Move/Page/Pan are all navigation; the refined pair is Move's first row against Search's. `1f8e0ae` tightens the refusal assertion to the exact stderr line the acceptance criteria name and replaces the PTY wait's timer poll with a write-notified channel. `workflow.tdd_mode` is not set in `.planning/config.json`, so no formal RED-evidence gate applies.

---

**Total deviations:** 3 auto-fixed (1 blocking, 1 missing-critical, 1 bug), plus 2 documented prose conflicts and 2 TDD test refinements.
**Impact on plan:** All auto-fixes were required for a correct offline build and for the frame's threat-model contract. No scope creep: no file outside the plan's list was touched for production behavior.

## Issues Encountered

- `GOPROXY=off go list -m all` cannot complete for the same missing test-only dependency, so the offline proof is `GOPROXY=off go build ./...` and `go test` rather than a full module listing.
- The PTY probe initially produced an empty capture: `script`'s PTY reports 0x0, so the renderer clipped every frame. `stty rows 24 cols 80` inside the wrapping shell before `exec` fixes it, and the tests wait for the alt-screen enter sequence before writing input rather than sleeping.
- `TestFollowWatcherDeathIsLoud` (Phase 1, `test/follow_integration_test.go`) flaked once with `no output line within 3s` under a full `go test ./...`, then passed in isolation and in a re-run of the whole package; it did not reproduce. Recorded in `deferred-items.md`; unrelated to this plan's changes.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- The Log view is live and the four known consumers are wired for the later plans: `modePrompt` is reserved, the viewport seam is the body region, `rootReached` is the honest single-window signal plan 02-03 will replace with real paging, and `r`'s coarse follower restart is what plan 02-02's `ForceRefresh`/`SetLimit` and plan 02-05's rewiring will sharpen.
- Known follow-ups for the next plans, recorded but not fixed here: the overlay is not yet scrollable (plan 02-04 makes it viewport-backed), the cursor/anchor is stored but nothing sets it yet (plan 02-03), and the footer's state zone is deliberately empty until the counter, filter marker and copy confirmation land.

---

*Phase: 02-live-log-view*
*Completed: 2026-09-13*

## Self-Check: PASSED

- All 10 created files exist on disk (model.go, view.go, keys.go, model_test.go, golden_test.go, the four fixtures, test/tui_pty_test.go), plus this SUMMARY and deferred-items.md.
- All 6 task commits exist: a15623a, d7513dc, 9123eb0, 1b2fe66, 51b1415, 1f8e0ae.
- `go test ./... -count=1` exits 0 and `go vet ./...` reports nothing.
