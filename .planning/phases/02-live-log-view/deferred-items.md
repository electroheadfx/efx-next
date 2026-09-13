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
