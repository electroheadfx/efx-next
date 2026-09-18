# Deferred Items — Phase 02 (Live Log View)

Out-of-scope discoveries made while executing this phase. None of them is fixed
here; each is recorded for the plan that owns it.

## From plan 02-01

- `test/follow_integration_test.go` — `TestFollowWatcherDeathIsLoud` flaked once
  under `go test ./...` with `no output line within 3s` (its `noLineWithin`
  deadline), then passed in isolation and in a full re-run of `./test/`. It is a
  Phase 1 test with a 3-second window under real fsnotify watchers; the failure
  did not reproduce. Pre-existing, unrelated to plan 02-01's changes (nothing in
  this plan touches `internal/follow` or `internal/watch`).
  status: acknowledged

## From plan 02-02

- `test/follow_integration_test.go` — the same `TestFollowWatcherDeathIsLoud`
  flake, second occurrence: `no output line within 3s` under a full
  `go test ./...`, then pass in isolation (0.68 s) and in a full re-run of
  `./test/` (65.9 s, exit 0). Plan 02-02 does touch `internal/follow` (the
  options/emit/refresh mutexes), but the test drives a real fsnotify watcher
  through a real CLI process and the failure is a 3-second readiness deadline,
  not a data race: `go test ./internal/follow/ -race -count=1` reports 0 races
  and `./test/` is green on re-run. Still pre-existing, not yet reproduced on
  demand.
  status: acknowledged

## From plan 02-04

- `internal/tui/view.go` — the below-floor guard frame is not width-clamped:
  `guard-10x2.golden` renders `current 10x2` (12 cells) into a 10-cell pane, so
  the terminal wraps the guard's second row. Found while scoping plan 02-04's
  frame-totality test, which therefore covers the five log fixtures and excludes
  the guard fixtures. The guard branch returns before any tier or footer code
  (02-03's), and the UI-SPEC fixes both literals verbatim, so neither the fix
  (cutting the size row) nor the spec change belongs to 02-04. No log-level frame
  is affected: `TestFooterFits` asserts every log fixture's row count and width.
  status: acknowledged

## From the wave 5 post-merge gate (orchestrator)

- `internal/watch/watch_test.go` — `TestWatchDirExtendsCoverage` flaked once under
  the full `go test ./...` of the wave 5 gate: `no event within 1s for a ref
  written inside a namespace covered by WatchDir`. It passed 5/5 in isolation
  (0.03–0.05 s each), passed with `./internal/watch/ -count=2` alone, and the
  full suite re-ran green (exit 0). Another load-sensitive Phase-1 fsnotify
  deadline (1 s), not a regression: no Phase 2 plan touches `internal/watch`. Same
  family as the `TestFollowWatcherDeathIsLoud` flake recorded above.
  status: acknowledged

## From plan 02-06

- `internal/tui/live.go` — the `+N new` counter is not wrapped in the UI-SPEC's
  accent. The UI-SPEC's Color section reserves bold yellow (`render.SGRBoldYellow`)
  for the "loud" states, and names the counter among them; plan 02-06 applied the
  accent to the three literals it introduced (`copied <hash>`, `searching...`,
  the `filter:` marker — all via `stateStyle`) but left the counter as 02-05
  wrote it (`return newCountLabel(m.newCount)`), because the counter's string is
  not this plan's to restyle (scope boundary). Fix is one line in `footerState`'s
  fall-through — `return m.stateStyle(newCountLabel(m.newCount))`; `stateStyle`
  already swallows the empty string, so the quiet default stays byte-identical
  (D-14). No test pins the counter's colour today, so the change is unpinned
  either way.
  status: acknowledged
