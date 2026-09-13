---
status: complete
phase: 01-headless-foundation
source: [01-01-SUMMARY.md, 01-02-SUMMARY.md, 01-03-SUMMARY.md, 01-04-SUMMARY.md, 01-05-SUMMARY.md]
started: 2026-09-13T08:14:14Z
updated: 2026-09-13T14:36:35Z
---

## Current Test

[testing complete]

## Tests

### 1. The text mirror reads like lg1 in a real narrow pane
expected: Run `efx-next log` in a real (narrow) herdr pane and compare it with your `lg1` alias. Same row shape, same graph column, same relative author dates, refs decorated inline; colour present on a TTY, absent under NO_COLOR. Automation proves the structure is exact and that the only escape bytes are SGR — what needs your eyes is whether the styling genuinely reads as the familiar lg1 look at pane width.
result: pass
coverage_id: D6
source_summary: 01-01-SUMMARY.md

### 2. TTY live repaint quality of `efx-next log --follow`
expected: Run `efx-next log --follow` in a real terminal pane (herdr) and, in another pane, commit, create a branch, and delete+recreate a namespaced branch. Each change repaints exactly once, promptly, with the new state at the top — no flicker, no cursor artefacts, no duplicated frames. With a degraded watch set (refs/heads absent, refs packed), the `watch diagnostic:` line on stderr stays readable after the opening paint.
result: pass
coverage_id: D4
source_summary: 01-02-SUMMARY.md

### 3. Confirm the plan 01-04 auto-covered set
expected: Confirm that these five namespace-coverage deliverables are adequately proven by their passing tests — no manual exercise required unless you disagree.
result: pass
source_summary: 01-04-SUMMARY.md
auto_covered:
  - id: D1
    deliverable: "Ref namespaces that exist before the follower starts are watched: `git branch feature/two` and `git tag rel/v2` each produce exactly one envelope carrying the new ref"
    covering: [test/follow_integration_test.go#TestFollowNestedRefNamespacesRefresh/pre-existing-branch-namespace, test/follow_integration_test.go#TestFollowNestedRefNamespacesRefresh/pre-existing-tag-namespace, internal/watch/watch_test.go#TestNamespaceCoverageAtRegistration, internal/watch/watch_test.go#TestBuildRecordsNamespaceDirectories]
  - id: D2
    deliverable: "A namespace created while the follower runs is covered from the next write onward, with no restart: `git branch hot/new` then `git branch hot/again` each produce exactly one envelope"
    covering: [test/follow_integration_test.go#TestFollowNestedRefNamespacesRefresh/runtime-created-namespace, internal/follow/follow_test.go#TestCoverageExtendsOnCreateEvent, internal/watch/watch_test.go#TestWatchDirExtendsCoverage]
  - id: D3
    deliverable: "A degraded watch set is visible: with refs/heads absent and refs packed, the stream still opens and stderr carries a `watch diagnostic:` line naming refs/heads"
    covering: [test/follow_integration_test.go#TestFollowDegradedWatchSetIsVisible, internal/follow/follow_test.go#TestDiagnosticsAreExposed]
  - id: D4
    deliverable: "A Chmod-co-flagged event keeps its other bits: Chmod alone is ignored, Chmod|Write arms the debounce timer (WR-04)"
    covering: [internal/follow/follow_test.go#TestChmodBitsDoNotSwallowOtherOps]
  - id: D5
    deliverable: "The structural guard admits only real directories beneath refs/ or logs/ (T-04-01): symlinks, files, `..` spellings and outside-gitDir paths are refused with a typed error"
    covering: [internal/watch/watch_test.go#TestNamespaceDirGuard, internal/watch/watch_test.go#TestWatchDirRefusesNonNamespacePaths, internal/watch/watch_test.go#TestWatchDirOnVanishedPathIsNotAnError, internal/watch/watch_test.go#TestWatchDirIsIdempotent]

### 4. Confirm the plan 01-05 auto-covered set
expected: Confirm that these six linked-worktree / common-dir deliverables are adequately proven by their passing tests — no manual exercise required unless you disagree.
result: pass
source_summary: 01-05-SUMMARY.md
auto_covered:
  - id: D1
    deliverable: "A follower started inside a linked worktree refreshes on refs written to the shared common dir: a new shared branch, a new branch inside a pre-existing shared namespace, and a commit made in the worktree each produce exactly one envelope"
    covering: [test/follow_integration_test.go#TestFollowLinkedWorktreeCoversCommonRefs, internal/follow/follow_test.go#TestFollowerOverWorktreeEmitsOnSharedRefChange]
  - id: D2
    deliverable: "The common dir is resolved exactly once per process, from runFollow, and an unresolvable or non-directory root is a loud stderr line plus exit 1 — never a silent single-root fallback"
    covering: [internal/git/discover_test.go#TestCommonDirAbsolutisesTheRelativeAnswer, internal/watch/watch_test.go#TestBuildRefusesNonDirectoryCommonDir, "grep -rn 'git.CommonDir' cmd/ internal/ -> one production call site, cmd/efx-next/main.go:202 inside runFollow"]
  - id: D3
    deliverable: "The containment guard is strictly stronger, not looser: nested roots are admitted for the paths they contain, while <common>/objects, <common>/hooks, <common>/info, <common>/worktrees, a sibling worktree and `..` escape spellings are refused with the exact expected reason"
    covering: [internal/watch/watch_test.go#TestUnsafeWatchPathRejectsForbiddenAndOutsidePathsUnderNestedRoots, internal/watch/watch_test.go#TestNamespaceDirGuardUnderTwoRoots]
  - id: D4
    deliverable: "One directory reached by a symlinked spelling and by its realpath registers once: Required/Optional/Namespaces contain no duplicate entry and no pre-canonicalisation spelling"
    covering: [internal/watch/watch_test.go#TestBuildRootsDedupeAfterSymlinkResolution]
  - id: D5
    deliverable: "Ordinary checkouts are unchanged: the one- and two-spelling forms produce identical Required, Optional, Namespaces and ProjectedDescriptors, and a live ordinary checkout refreshes on a nested-namespace branch with empty stderr"
    covering: [internal/watch/watch_test.go#TestBuildRootsFoldWhenCommonDirMatchesGitDir, "built binary in a fresh repo: `efx-next log --follow --json` -> 2 lines, `git branch feature/one` visible in refs, stderr empty"]
  - id: D6
    deliverable: "A legitimate linked-worktree layout produces no diagnostic and the end-to-end stream carries no `watch diagnostic:` line, while the read-only invariant still holds across a follow session"
    covering: [test/follow_integration_test.go#TestFollowLinkedWorktreeCoversCommonRefs, test/follow_integration_test.go#TestReadOnly/follow_session]

### 5. `efx-next log --json` prints one bounded envelope
expected: `efx-next log --json` prints one bounded envelope (schemaVersion, head or null, count == len(commits) <= limit) without loading the full history
result: pass
source: automated
coverage_id: D1
source_summary: 01-01-SUMMARY.md

### 6. Commit-unit paging with replay-from-root continuity
expected: Commit-unit paging with replay-from-root continuity: argv carries --max-count=skip+limit, --skip never reaches git, overlapping pages share identical graph prefixes
result: pass
source: automated
coverage_id: D2
source_summary: 01-01-SUMMARY.md

### 7. Untrusted commit data renders inert in both presenters
expected: Untrusted commit data renders inert in both presenters: no control rune survives sanitization, and the format string emits no git-derived escape byte
result: pass
source: automated
coverage_id: D3
source_summary: 01-01-SUMMARY.md

### 8. Every git invocation is read-only by construction
expected: Every git invocation is read-only by construction: GIT_OPTIONAL_LOCKS=0, GIT_PAGER=cat, GIT_TERMINAL_PROMPT=0 appended to the inherited environment at the single exec site
result: pass
source: automated
coverage_id: D4
source_summary: 01-01-SUMMARY.md

### 9. `efx-next log` prints the lg1-shaped mirror; colour decided once
expected: `efx-next log` prints the lg1-shaped mirror from sanitized fields; colour is decided once (never/always/auto x NO_COLOR x TTY) and --color=never output contains zero ESC bytes
result: pass
source: automated
coverage_id: D5
source_summary: 01-01-SUMMARY.md

### 10. Bounded directory-only watch set
expected: Bounded directory-only watch set (.git, refs, refs/heads required; refs/tags, refs/remotes, logs optional)
result: pass
source: automated
coverage_id: D1
source_summary: 01-02-SUMMARY.md

### 11. Debounce plus gc-invariant fingerprint gate
expected: Debounce plus gc-invariant fingerprint gate: exactly one refresh per observable change
result: pass
source: automated
coverage_id: D2
source_summary: 01-02-SUMMARY.md

### 12. Watcher-death contract: a dead follower is loud
expected: Watcher-death contract: a dead follower is loud (stderr, non-zero exit, final NDJSON error object)
result: pass
source: automated
coverage_id: D3
source_summary: 01-02-SUMMARY.md

### 13. Hostile commit subject and branch names stay inert
expected: Hostile commit subject and branch names stay inert in json, --color=never and --color=always
result: pass
source: automated
coverage_id: D1
source_summary: 01-03-SUMMARY.md

### 14. CLI edge cases and exit codes frozen as executable assertions
expected: CLI edge cases and exit codes frozen as executable assertions (outside repo, unborn HEAD, rejected window flags, non-TTY follow)
result: pass
source: automated
coverage_id: D2
source_summary: 01-03-SUMMARY.md

### 15. --color=never and SGR-stripped --color=always are byte-identical
expected: --color=never and SGR-stripped --color=always are byte-identical, including under NO_COLOR
result: pass
source: automated
coverage_id: D3
source_summary: 01-03-SUMMARY.md

### 16. No run leaves a lock file, writes .planning/, or moves the index
expected: No run (one-shot text, one-shot JSON, follow session) leaves a lock file, writes .planning/, or moves the index
result: pass
source: automated
coverage_id: D4
source_summary: 01-03-SUMMARY.md

### 17. CGO_ENABLED=0 build runs with an empty environment
expected: CGO_ENABLED=0 build runs with an empty environment and only the system git on PATH
result: pass
source: automated
coverage_id: D5
source_summary: 01-03-SUMMARY.md

## Summary

total: 17
passed: 17
issues: 0
pending: 0
skipped: 0
blocked: 0

## Gaps

[none yet]
