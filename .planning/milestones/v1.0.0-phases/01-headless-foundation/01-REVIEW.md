---
phase: 01-headless-foundation
reviewed: 2026-09-13T07:29:55Z
depth: standard
files_reviewed: 9
files_reviewed_list:
  - cmd/efx-next/main.go
  - internal/follow/follow.go
  - internal/follow/follow_test.go
  - internal/git/discover.go
  - internal/git/discover_test.go
  - internal/watch/watch.go
  - internal/watch/watch_test.go
  - internal/watch/watchset.go
  - test/follow_integration_test.go
findings:
  critical: 2
  warning: 3
  info: 2
  total: 7
status: issues_found
---

# Phase 1: Code Review Report

**Reviewed:** 2026-09-13T07:29:55Z
**Depth:** standard
**Files Reviewed:** 9
**Status:** issues_found

## Summary

This is the incremental review of the LOG-02 gap-closure increment (plans 01-04 and 01-05) against base commit 1c99173: namespace discovery and runtime `WatchDir` extension, watch diagnostics on stderr, and the two-root linked-worktree model (`git.CommonDir`, `watch.Roots`, per-root containment guard). The already-reviewed phase work (01-01..01-03) was treated as context only; the previously reported CR-01 (nested ref namespaces / remote refs / worktrees silently stale) and WR-04 (Chmod bit-set) are not re-reported except where the fix is incomplete.

The two-root model and the containment guard are structurally sound. `Roots.dirs()` canonicalises, dedupes and sorts before anything is derived; every root is validated with a loud typed error before any path is built (no silent one-root fallback); `refs`/`refs/heads` are asserted on the common root and silent-Optional on a distinct per-worktree root, which is exactly what makes a legitimate worktree produce zero diagnostics; and `unsafeWatchPath`/`NamespaceDir` evaluated against every root correctly admits the per-worktree root nested inside `<common>/worktrees/` while refusing every sibling and every `objects`/`hooks`/`info`/`worktrees` path. `go vet ./...` is clean and `go test ./internal/watch/ ./internal/follow/ ./internal/git/` plus `go test ./test/ -run TestFollow` all pass.

The increment does not, however, close the LOG-02 silent stall. Two coverage holes were reproduced end-to-end against the built binary with real repositories (probes in /tmp, details below): a namespace directory that is deleted and then recreated is never re-covered for the rest of the session (CR-01), and a namespace directory created together with its children in a single git command is covered only one level deep, so every later write below that level is invisible (CR-02 — this includes the `refs/remotes/origin` case the previous review named). Both are silent stalls in mainstream workflows and both are invisible to the current suite, which only ever exercises namespaces one level deep and never deletes one.

Three warnings and two info items follow. The warning with the widest practical impact is WR-03: in the default TTY mode the new watch diagnostics are erased by the first full repaint, so the degraded-watch visibility rule holds only for NDJSON consumers.

## Narrative Findings (AI reviewer)

No structural (fallow) findings block was provided for this increment, so every item below is a narrative finding from direct code review plus empirical probes of the built binary.

## Critical Issues

### CR-01: A namespace directory that is deleted and recreated is never re-covered — the follower goes permanently stale

**File:** `internal/watch/watch.go:164-168` (idempotence guard), `internal/watch/watch.go:118-131` (Register populates `w.namespaces`), `internal/follow/follow.go:240-244` (Create → WatchDir)

**Issue:**
`WatchDir` refuses to touch a path already present in the in-memory `w.namespaces` slice (`for _, p := range w.namespaces { if p == path { return nil } }`). That slice is a static record — `Register` fills it with the build-time declaration and `WatchDir` appends to it — but fsnotify drops the *kernel* registration as soon as the directory is deleted or renamed (`backend_kqueue.go` readEvents: `if event.Has(Rename) || event.Has(Remove) { w.remove(event.Name, false) }`). When git later recreates the namespace (`git branch -d hot/one` removes the now-empty `refs/heads/hot/`, a later `git branch hot/two` recreates it with a Create event), `onEvent` calls `WatchDir`, the stale list short-circuits, and the recreated directory is never added: fsnotify's internal discovery registers it with NOTE_DELETE|NOTE_RENAME only, so not one later write inside it produces an event.

Reproduced against the built binary (`/tmp/efx-next-probe`, repo in /tmp, NDJSON stdout):

- `refs/heads/feature` existed at startup; `git branch -D feature/one` → refresh 2; `git branch feature/two` → refresh 3 (the Create event arms the debounce and the fingerprint catches the ref). Then `git branch feature/three` and `git branch feature/four` → **zero further lines**: the last snapshot does not carry those refs, and nothing ever triggers a tick again.
- Same shape for a runtime-added namespace: `git branch hot/new` → coverage added; `git branch hot/again` refresh (3); delete both, `git branch hot/other` refreshes (5, via the Create event); `git branch hot/third` → **no refresh** (stream stays at 5).

This is the D-12 / LOG-02 silent stall the increment exists to remove, and the plan's own accepted risk T-04-05 ("its refs are gone with it, so no coverage is lost") is invalidated by exactly this sequence. The suite cannot see it: no test deletes a namespace, and `TestWatchDirIsIdempotent` asserts only the WatchList count, which duplicate-`Add` semantics would satisfy anyway.

**Fix:**
Stop trusting the in-memory list — the kernel's watch list is the only authority on whether a path is covered:

```go
// internal/watch/watch.go — WatchDir
if !w.set.NamespaceDir(path) { /* unchanged gone-path / refusal handling */ }
// No in-memory idempotence shortcut: w.namespaces is stale the moment git
// removes the directory. Add is idempotent where it matters (kqueue's
// addWatch returns nil for an already-watched path; inotify's register
// merges flags with IN_MASK_ADD), and it is the only way to upgrade a
// delete/rename-only registration to a write registration.
if err := w.raw.Add(path); err != nil { return watchError("watchdir", path, err) }
```

Keep `w.namespaces` only if it is reconciled against `w.raw.WatchList()` on every use (or delete it entirely). Add the missing regression test: cover a namespace, delete its last ref (git removes the directory), recreate it, then write inside it and assert exactly one more refresh — both for a namespace declared at Build time and for one added at runtime.

### CR-02: Runtime coverage extension reaches one directory level only, so refs created together with their parent namespace stay invisible afterwards

**File:** `internal/watch/watch.go:157-174` (`WatchDir` adds exactly one path), `internal/watch/watchset.go:319-375` (the recursive build-time walk that `WatchDir` never reuses)

**Issue:**
`WatchDir` adds the single directory named by the Create event and nothing beneath it. The kqueue backend's enumeration of a directory (`watchDirectoryFiles` → `internalWatch`) registers each discovered child directory with `dirFlags|NOTE_DELETE|NOTE_RENAME` only; `addWatch`'s `watchDir` condition requires NOTE_WRITE, so the children of the just-added directory are neither write-watched nor enumerated. A namespace created *together with* its descendants in one git operation therefore leaves every descendant directory write-invisible from then on: no event names them (their parent was enumerated before they existed, or the parent's own NOTE_WRITE watch did not exist at creation time) and nothing ever adds them.

Reproduced against the built binary:

- `git branch hot/sub/one` (one command: creates `refs/heads/hot`, `refs/heads/hot/sub` and the ref) → 1 refresh (the Create event plus the fingerprint); `git branch hot/sub/two` → **no refresh**; `git branch hot/sub/three` → **no refresh** (stream stays at 2 lines for the rest of the session).
- The remote-tracking case the previous review named is only half-fixed: `git update-ref refs/remotes/origin/main` while the follower runs (creates `refs/remotes`, `refs/remotes/origin` and the ref in one command) → 1 refresh; `refs/remotes/origin/dev` and `refs/remotes/origin/next` → **zero further refreshes**, i.e. after the first fetch/update in a session, every subsequent remote-tracking update is invisible until an unrelated commit happens to tick the gate. (When `refs/remotes/origin` predates the follower the build-time walk covers it, which is why the integration suite passes.)
- Isolating control: with `hot2` (level 1) present before startup, `git branch hot2/sub/one` produces a Create event for `hot2/sub` (its parent has a live NOTE_WRITE watch) and the subsequent `hot2/sub/two`, `hot2/sub/three` writes DO refresh — proving the hole is precisely "directory created in the same burst as its own children, under a parent that only just obtained a write watch".

**Fix:**
Make the runtime path cover a subtree the way `Register`/`discoverNamespaces` cover the Build-time tree; one shared helper is the natural shape:

```go
// after the Add above, cover descendants the same explicit way Register does
for _, child := range w.set.DescendantNamespaces(path, maxNamespaceDepth) { // bounded walk, same NamespaceDir/unsafeWatchPath filter
    if err := w.raw.Add(child); err != nil {
        return watchError("watchdir", child, err)
    }
}
```

The bound is load-bearing: an unbounded recursive Add on the runtime path would hand the fd-bomb the `maxNamespaceDepth` bound exists to prevent (T-04-02) back to a repository that can create many nested ref directories at once. Add the missing regression tests: create `hot/sub/one` in one command while the follower runs, then write `hot/sub/two` and assert a refresh; and the `refs/remotes/origin` twin.

## Warnings

### WR-01: A namespace directory that vanishes between the guard's Lstat and fsnotify's Lstat is reported as watcher death

**File:** `internal/watch/watch.go:157-163`, `internal/follow/follow.go:240-244`

**Issue:**
`WatchDir` handles the "Create event raced the directory's own removal" case only in the branch where `NamespaceDir` already returned false. When `NamespaceDir` succeeds (its `os.Lstat` confirmed a real directory) and the directory is removed before `w.raw.Add` performs its own `os.Lstat` (`backend_kqueue.go` addWatch), `Add` returns the raw ENOENT, `watchError` wraps it unclassified, and `onEvent` joins it with `ErrWatcherDeath`. `Run` then returns the error, `runFollow` writes the final NDJSON error object and exits 1: a `git branch hot/x && git branch -d hot/x` sequence (or any fast ref churn under a new namespace) can kill the follower instead of being the documented benign race. The window is two syscalls wide, so it is narrow, but the code explicitly designates this situation benign and then makes it the loudest possible failure.

**Fix:**
In `WatchDir`, map the vanished-directory error from `Add` to the same nil answer:

```go
if err := w.raw.Add(path); err != nil {
    if errors.Is(err, os.ErrNotExist) {
        return nil // the Create event raced the directory's removal
    }
    return watchError("watchdir", path, err)
}
```

### WR-02: `Register`'s namespace loop registers any existing path — a file or symlink that replaced a namespace directory between Build and Register is `Add`-ed, and fsnotify follows symlinks on a user `Add`

**File:** `internal/watch/watch.go:118-131`

**Issue:**
The loop checks only `if _, err := os.Lstat(p); err != nil { continue }` before `w.raw.Add(p)`; it never asserts `fi.IsDir()`. The invariant stated all over this increment — `NamespaceDir`'s "Lstat, not Stat: a symlink is a non-directory here, so a link pointing out of the git directory can never extend the watch set to its target", and the scope's "no registered path may be a file" — is therefore not enforced on this path. `raw.Add` → kqueue `addWatch(name, noteAllEvents, listDir=false)` *does* follow a symlink (`!listDir && fi.Mode()&os.ModeSymlink` branch) and registers the target, so a namespace path swapped for a symlink is a watch outside the git dir; a swapped file is registered as a file watch. The window is the gap between `discoverNamespaces`' `ReadDir` walk and `Register` (both inside `New`), i.e. microseconds, hence a warning rather than a blocker — but it is a one-line, fail-closed fix on the guard the plan rates high (T-04-01 / T-05-01), and `TestWatchListContainsOnlyDirectories` only proves the static case.

**Fix:**
```go
fi, err := os.Lstat(p)
if err != nil || !fi.IsDir() {
    continue // absent, or no longer a real directory: nothing to cover
}
```

### WR-03: In the default TTY mode the watch diagnostics are erased by the first repaint, so a degraded watch set still looks healthy

**File:** `cmd/efx-next/main.go:220-224` (diagnostics loop before `f.Run`), `cmd/efx-next/main.go:241-246` (`repaint` clears the screen)

**Issue:**
`runFollow` writes every diagnostic to stderr and then calls `f.Run`, whose first action is the initial emit; in text mode that emit is `repaint`, which begins with `"\x1b[2J\x1b[H"`. stderr and stdout are normally the same terminal, so the diagnostic is wiped before it can be read: in the primary herdr-pane use case — the only mode where the user is not consuming NDJSON — a degraded watch set is indistinguishable from a healthy idle log, which is exactly what D-12/T-04-04 say must never happen. `TestFollowDegradedWatchSetIsVisible` cannot catch this because it captures stderr through a pipe and never repaints; `TestFollowTextStreamsOnlyToATerminal` never reaches `repaint` either.

**Fix:**
Report after the first frame instead of before it, e.g. have the TTY emit wrapper print the diagnostics once, immediately after the first `repaint` returns; or carry them into the painted frame (footer line). Keep the current pre-`Run` ordering for the JSON path, where stderr and stdout do not share a screen.

## Info

### IN-01: `WatchDir`'s "path is gone → nil" answer is not limited to namespace-shaped paths

**File:** `internal/watch/watch.go:158-163`

**Issue:**
The doc comment says "A refusal is loud: a path that is not a directory under the ref or log trees returns a typed error rather than being ignored", but the nil branch is taken whenever `NamespaceDir` returned false **and** Lstat reports ENOENT — including a path entirely outside the roots (`/etc/nope`, `<gitdir>/objects/nope`). It is unreachable from production (`onEvent` pre-filters with the same predicate) and from the current tests, which materialise every refused path, so this is a contract/documentation mismatch rather than a live defect. `TestWatchDirOnVanishedPathIsNotAnError` only pins the namespace-shaped case.

**Fix:** separate the lexical shape test (absolute, under some root, first component `refs`/`logs`) from the existence test, so only a vanished namespace-shaped path returns nil; or state the actual behaviour in the comment.

### IN-02: the descriptor-exhaustion classification is duplicated inline in `Register`'s namespace loop

**File:** `internal/watch/watch.go:123-125` (compare `watchError` at `internal/watch/watch.go:245-250`)

**Issue:**
`if errors.Is(err, syscall.EMFILE) || errors.Is(err, syscall.ENOSPC) { return classifyAddError(p, err) }` re-implements the body of `watchError`. A future change to the classifier (an added errno, a changed wrapping) would silently apply to the Required, Optional and `ReAdd` paths but not to the namespace path, which is the one the fd-budget policy is most concerned with.

**Fix:** call the helper and test its result:
```go
added := watchError("register", p, err)
if errors.Is(added, ErrDescriptorBudget) {
    return added
}
```

---

_Reviewed: 2026-09-13T07:29:55Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
