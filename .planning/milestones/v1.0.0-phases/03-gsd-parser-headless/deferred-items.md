# Deferred Items — Phase 03 (gsd-parser-headless)

Out-of-scope discoveries logged during execution. Not fixed here.

## Found during 03-04

- **The live tree carries one genuinely unparseable SUMMARY frontmatter** (`.planning/phases/02-live-log-view/02-06-SUMMARY.md`). yaml.v3 fails at region line 19 — a plain scalar whose value starts with a backtick: `` provides: `footerState`'s precedence list … `` — because a backtick cannot start a plain scalar. The phase plan's verification bullet "reports no problems on the live tree" therefore cannot pass: `recap --json` publishes exactly one `malformed-frontmatter` problem at high severity for it. Verified pre-existing by building the plan's base commit `ebd4efb` and running it against the same tree — identical one-problem output — so 03-04 introduced nothing here. Deliberately not fixed: the file is a finished phase-2 artifact, and rewriting it would change its content hash and perturb phase 2's coverage fingerprint (see the repo memory note on the stale `covered_digest` loop). Whoever re-opens phase 2 documentation should quote that scalar.
  status: acknowledged

## Found during 03-03

- **The ROADMAP bullet's checkbox status overrides the artifact-derived phase status for a phase both sources name** (`internal/gsd/roadmap.go` `fillDisplay`, pre-existing 03-02 merge precedence, not touched here). 03-03 adds the `verified` rung to `derivePhaseStatus` (the research's declared union is `planned|in-progress|complete|verified`); for a phase with a ROADMAP bullet, `statusFromCheckbox` (`[x]` → `complete`, `[ ]` → `planned`) is the value published, so the real repository's phases 1 and 2 — both `status: passed` with every plan complete — publish `complete` rather than `verified`, and phase 3 publishes `planned` although two of its five plans are complete. `derivePhaseStatus`'s rule is pinned directly by `TestDerivePhaseStatusVerificationRung`; whether the roadmap's declared status should keep outranking the artifact-derived one (or whether the two should be published as separate fields) is a decision for a later plan, since `roadmap.go` is outside every 03-03 task's file set.

- **`TestFollowWatcherDeathIsLoud` is flaky under full-suite load** (`test/follow_integration_test.go:566`, "no output line within 3s"). It passes in isolation (`go test ./test/ -run TestFollowWatcherDeathIsLoud` → ok, 1.3s) but intermittently fails under `go test ./...` when the whole repository's packages run concurrently, because its 3-second output window is tight when the machine is loaded. The test and its package were last touched in phase 01 and have no relationship to 03-03's files (`internal/gsd`, `internal/render`). Out of scope per the executor's scope boundary; the plan's own gates (`go test ./internal/gsd/... ./internal/render/...`) and `go vet ./...` are clean. Possible fix later: widen the window or poll instead of sleeping.
  status: acknowledged
