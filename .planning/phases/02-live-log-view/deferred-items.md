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
