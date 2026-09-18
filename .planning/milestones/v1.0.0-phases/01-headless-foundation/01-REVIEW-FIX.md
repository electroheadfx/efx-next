---
phase: 01
fixed_at: 2026-09-13T07:44:25Z
review_path: /Users/lmarques/Dev/efx-next/.planning/phases/01-headless-foundation/01-REVIEW.md
iteration: 1
findings_in_scope: 5
fixed: 5
skipped: 0
status: all_fixed
---

# Phase 1: Code Review Fix Report

**Fixed at:** 2026-09-13T07:44:25Z
**Source review:** /Users/lmarques/Dev/efx-next/.planning/phases/01-headless-foundation/01-REVIEW.md
**Iteration:** 1

**Summary:**
- Findings in scope: 5 (2 Critical, 3 Warning; Info findings are out of `critical_warning` scope)
- Fixed: 5
- Skipped: 0

## Fixed Issues

### CR-01: A namespace directory that is deleted and recreated is never re-covered

**Files modified:** `internal/watch/watch.go`, `internal/watch/watch_test.go`, `test/follow_integration_test.go`
**Commit:** `7a950d6`
**Applied fix:** Removed the in-memory `w.namespaces` idempotence shortcut and the field itself; `WatchDir` now always calls Add, which is idempotent on both backends (kqueue returns early for an already-watched path and upgrades a delete/rename-only registration, inotify merges with `IN_MASK_ADD`) and is the only authority on whether the kernel still holds the registration. Adding a small `addNamespaceDir` helper kept the runtime registration path single-sourced ahead of the CR-02 walk.
**Regression tests added:** `TestWatchDirReCoversRemovedNamespaceDirectory` (unit: cover a namespace, remove the directory, recreate, write, assert the event) and two end-to-end subtests — `TestFollowNestedRefNamespacesRefresh/recreated-namespace` (Build-time declared namespace) and `.../recreated-runtime-namespace` (runtime-added namespace). Both were run against the unmodified code first and failed exactly as the review's probe described (`no output line within 3s` after the recreation).
**Verification:** Tier 1 re-read; `go build ./...`; `go vet ./...`; `go test ./internal/watch/ ./internal/follow/ -count=1`; `go test ./test/ -run 'TestFollowNestedRefNamespacesRefresh' -count=1` (all 5 subtests pass, including the 3 pre-existing ones).

### CR-02: Runtime coverage extension reaches one directory level only

**Files modified:** `internal/watch/watch.go`, `internal/watch/watchset.go`, `internal/watch/watch_test.go`, `test/follow_integration_test.go`
**Commit:** `4f9f160`
**Applied fix:** Added `Set.NamespaceDescendants` — a bounded walk over the subtree named by a Create event — and made `WatchDir` add every descendant through the same `addNamespaceDir` path. The walk reuses the build-time machinery (`walkNamespaces`, `rootLiteralSet`, `unsafeWatchPath`, symlinks never followed, `maxNamespaceDepth`) with a new `namespaceRootDepth` helper so build-time and runtime coverage cannot drift apart, and the runtime path cannot become the fd bomb T-04-02 forbids. Truncation at the bound is silent at runtime by design (Build owns that diagnostic, and a runtime Create event has no diagnostic channel left).
**Regression tests added:** `TestWatchDirCoversDescendantsCreatedInTheSameBurst` and `TestNamespaceDescendantsRespectDepthBound` (unit), plus `TestFollowNamespaceCreatedWithItsChildrenRefresh` with subtests `branch-namespace` (`git branch hot/sub/one` in one command) and `remote-tracking-namespace` (first-fetch `refs/remotes/origin` twin). Both end-to-end subtests were run against the unmodified code first and failed on the second write at the deeper level, as the review proved.
**Verification:** Tier 1 re-read; `go build ./...`; `go vet ./...`; `go test ./internal/watch/ ./internal/follow/ -count=1`; `go test ./test/ -run 'TestFollowNamespaceCreatedWithItsChildrenRefresh|TestFollowNestedRefNamespacesRefresh' -count=1` (all pass, existing one-level assertions included).

### WR-01: A namespace directory that vanishes between the guard's Lstat and fsnotify's Lstat

**Files modified:** `internal/watch/watch.go`, `internal/watch/watch_test.go`
**Commit:** `a52c062`
**Applied fix:** `addNamespaceDir` now maps `os.ErrNotExist` from Add to nil (the documented benign Create-vs-removal race) while every other failure keeps going through `watchError` — this is what stops a fast `git branch hot/x && git branch -d hot/x` from being joined with `ErrWatcherDeath`.
**Regression test added:** `TestAddNamespaceDirVanishedPathIsBenignAndOtherErrorsStayLoud`. It was confirmed falsifiable by stashing only `watch.go`: without the fix it fails with the raw `lstat ... no such file or directory` typed error. The test also pins a control (a path through a regular file fails ENOTDIR and must stay typed), so the mapping cannot pass by swallowing every error.
**Verification:** Tier 1 re-read; `go build ./...`; `go vet ./...`; `go test ./internal/watch/ ./internal/follow/ -count=1`.

### WR-02: `Register`'s namespace loop registers any existing path

**Files modified:** `internal/watch/watch.go`, `internal/watch/watch_test.go`
**Commit:** `c40ce66`
**Applied fix:** The namespace loop now Lstats once and continues unless `fi.IsDir()`, applying to this path the same fail-closed rule `NamespaceDir` already applies. A file or symlink swapped in between Build's ReadDir walk and Register is skipped instead of being `Add`-ed (kqueue follows symlinks on a user Add).
**Regression test added:** `TestRegisterSkipsNamespacePathsThatAreNoLongerDirectories` forges both swapped shapes into the declared list and asserts no registered path fails a `Lstat`-based `IsDir` check. Confirmed falsifiable by stashing only `watch.go`: without the fix it reports both the regular file and the symlink as registered non-directories.
**Verification:** Tier 1 re-read; `go build ./...`; `go vet ./...`; `go test ./internal/watch/ -count=1`.

### WR-03: In TTY mode the watch diagnostics are erased by the first repaint

**Files modified:** `cmd/efx-next/main.go`
**Commit:** `b0a6efb`
**Applied fix:** The diagnostics are now written from the emit wrapper, once, immediately after the first `repaint` returns, so the opening clear-screen cannot erase them; the JSON path keeps the original pre-`Run` ordering (stderr and stdout do not share a screen there), and a failure before the first frame still reports them before the error. No automated test was added: the suite has no pty harness and `script(1)` is not usable from the test environment.
**Verification:** Tier 1 re-read; `go build ./...`; `go vet ./...`; `go test ./test/ -run 'TestFollowDegradedWatchSetIsVisible|TestFollowTextStreamsOnlyToATerminal' -count=1`. Additionally verified end-to-end under a real pty (Python stdlib `pty`, throwaway repository with `refs/heads` removed to force a diagnostic): without the fix the diagnostic was at byte 10 and the clear-screen escape at byte 205 (erased); with the fix the escape is at byte 0 and the diagnostic at byte 126, after the painted frame.

## Skipped Issues

None.

## Verification

All gates ran in the **main checkout** (`/Users/lmarques/Dev/efx-next`, branch `gsd/phase-01-headless-foundation`) — this run was explicitly not worktree-isolated.

Final full-suite run after all five commits:

```
go build ./...                          # clean
go vet ./...                            # clean
go test ./... -count=1                  # all packages pass
  internal/follow   ok
  internal/git      ok
  internal/log      ok
  internal/render   ok
  internal/watch    ok
  test              ok  (62.2s, built binary driven as a subprocess)
```

`./test/` was always run with `-count=1` so the integration results cannot come from the Go test cache.

Out of scope by `fix_scope: critical_warning`: IN-01 and IN-02 were not addressed.

---

_Fixed: 2026-09-13T07:44:25Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_
