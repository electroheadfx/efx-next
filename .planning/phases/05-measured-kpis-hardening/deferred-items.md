# Deferred Items — Phase 05 (measured-kpis-hardening)

Out-of-scope discoveries logged during execution. Not fixed here.

## Found during 05-01

- **`TestFollowWatcherDeathIsLoud` (`test/follow_integration_test.go:566`) is flaky under full-suite load.** Observed once during 05-01's full-module run (the 3-second output window, 3.16s) and green in isolation (`go test ./test/ -run TestFollowWatcherDeathIsLoud` → ok, 0.74s) and on the `./test/` re-run (69.456s). Pre-existing phase-01 `--follow` timing; no file 05-01 touched. Already recorded in `02-`/`03-`/`04-deferred-items.md`. Not fixed (scope boundary). Possible fix later: widen the 3-second output window or poll instead of sleeping.

- **`.planning/milestone.lock` appears untracked at the repository root of `.planning/`.** A GSD runtime artifact (session id + pid), the same class as `.planning/state.json`. Left uncommitted throughout 05-01; nothing in the plan's tests reads it.

## Found during 05-04

- **`internal/measured/model.go`'s package doc still says "nothing here performs I/O".** It has been false since 05-03 (whose `config.go` calls `os.ReadFile` and whose `runner.go` spawns processes) and is false again for `loc.go`, which runs `git cat-file --batch` and reads a commit's blobs through it. The sentence was written when the package held only value types. Not fixed here: `model.go` is not in 05-04's `files_modified` set and the divergence predates this plan. The doc's other claim — "nothing here is imported by internal/gsd" — is still true, and is the structural one the package exists for. Worth a one-line correction in whichever plan next touches that file; 05-05 adds the model's measured state and is the natural candidate.

## Found during the 05 code review (INFO — no gap plan claims either)

- **IN-01 — `internal/measured/loc.go:157`: `hasOverlongLine`'s parameter `cap` shadows the predeclared builtin.** Nothing is wrong today — the function is short and never calls it — and the `>=` boundary is deliberate and documented (`loc.go:143-156`). Not fixed in the gap-closure round: no gap plan touches `loc.go` and the finding is INFO. Cheap fix when that file is next opened: rename the parameter to `limit` at `loc.go:157` and its call sites `:161`, `:163`, `:191`.

- **IN-02 — a tracked symlink (mode `120000`) or gitlink (mode `160000`, a submodule) leaves the figure with no record, against `LOCResult`'s own exhaustiveness claim.** `git.HeadTree` yields only `100644`/`100755` and documents that choice; the claim on the other side is `loc.go:208-211` ("Every way a file can fall out of the totals is recorded in the result…") and `loc.go:66-70`, where the four lists are presented as the transparency requirement made structural. A submodule path falls out in a fifth way that appears in none of the four lists, so the measured line's `left out:` clause is not the complete account it reads as. The numbers are right — the impact is transparency only, and 05-VERIFICATION row 22 did not falsify on it. Not fixed in the gap-closure round: no gap plan touches `loc.go` or `head_tree.go`. Cheap fix when either file is next opened: widen the `loc.go:208-211` claim (a symlink or gitlink is not a regular file and is not offered as one — see `git.HeadTree`), or record the omission as a fifth value the way the other four are.
