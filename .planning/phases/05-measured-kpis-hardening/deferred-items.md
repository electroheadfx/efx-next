# Deferred Items — Phase 05 (measured-kpis-hardening)

Out-of-scope discoveries logged during execution. Not fixed here.

## Found during 05-01

- **`TestFollowWatcherDeathIsLoud` (`test/follow_integration_test.go:566`) is flaky under full-suite load.** Observed once during 05-01's full-module run (the 3-second output window, 3.16s) and green in isolation (`go test ./test/ -run TestFollowWatcherDeathIsLoud` → ok, 0.74s) and on the `./test/` re-run (69.456s). Pre-existing phase-01 `--follow` timing; no file 05-01 touched. Already recorded in `02-`/`03-`/`04-deferred-items.md`. Not fixed (scope boundary). Possible fix later: widen the 3-second output window or poll instead of sleeping.

- **`.planning/milestone.lock` appears untracked at the repository root of `.planning/`.** A GSD runtime artifact (session id + pid), the same class as `.planning/state.json`. Left uncommitted throughout 05-01; nothing in the plan's tests reads it.

## Found during 05-04

- **`internal/measured/model.go`'s package doc still says "nothing here performs I/O".** It has been false since 05-03 (whose `config.go` calls `os.ReadFile` and whose `runner.go` spawns processes) and is false again for `loc.go`, which runs `git cat-file --batch` and reads a commit's blobs through it. The sentence was written when the package held only value types. Not fixed here: `model.go` is not in 05-04's `files_modified` set and the divergence predates this plan. The doc's other claim — "nothing here is imported by internal/gsd" — is still true, and is the structural one the package exists for. Worth a one-line correction in whichever plan next touches that file; 05-05 adds the model's measured state and is the natural candidate.
