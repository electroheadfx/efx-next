---
phase: 02-live-log-view
plan: 02
subsystem: git-traversal
tags: [go, git, argv, search, mutex, tdd, log-parsing]

# Dependency graph
requires:
  - phase: 02-live-log-view (plan 01)
    provides: the bounded first-window extraction (`LogArgs`/`Extract`), the follower's fingerprint gate, and the render model this seam plugs into
  - phase: 01-headless-foundation
    provides: the shared read-only child environment (`runGitIn`, `GIT_OPTIONAL_LOCKS=0`) and the nine-field tformat this parser consumes
provides:
  - "`git.SearchSpec` / `git.SearchArgs` / `git.Search` — the argv-only filtered traversal, the only place a query becomes a child process's arguments"
  - "`follow.Options.Query`, `SetLimit` and `ForceRefresh` behind one mutex-guarded options snapshot and one emit mutex"
  - "the repaired graph alphabet (`-`, `.`) and the end-anchored field rejoin in `internal/log`"
affects: [02-03, 02-04, 02-05, 02-06, internal/tui, internal/follow]

# Actuals (#2632) — pairs with the plan's `estimate` (46000 tokens / 3 tasks) to calibrate future estimates.
actuals:
  tokens: 8955
  tasks: 3
  commits: 6

plan_head_before: 84b5328e0e8c2896a7120b3339fd32477205c775

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Query-to-argv adapter: a typed spec is the only conduit from user text to git; every value travels as `--flag=value` or after `--`, never as a bare positional"
    - "Live lens (D-06): a filter rides the options snapshot and is re-run by every refresh, never applied to a window already held"
    - "Nil pointer means unfiltered, keeping the unfiltered traversal byte-identical to Phase 1's for the `--follow` regression net"
    - "Forced work is a no-op when the same work is in flight (`TryLock`), not a queued duplicate"

key-files:
  created:
    - internal/git/search.go
    - internal/git/search_test.go
  modified:
    - internal/follow/follow.go
    - internal/follow/follow_test.go
    - internal/log/parse.go
    - internal/log/parse_test.go

key-decisions:
  - "`SearchArgs` delegates the budget to `LogArgs` (including `strconv.Itoa`) instead of re-formatting it, so the unfiltered traversal stays byte-identical for the `--follow` regression net"
  - "`SearchSpec.String()` renders `author:` → `path:` → subject text, so the 02-06 grammar and the footer marker round-trip from the parsed fields rather than the raw buffer"
  - "`--fixed-strings` is emitted only when a pattern is present and always precedes `--grep`/`--author` (Pitfall 5: git's patterns are POSIX basic regex by default, so a typed `.` matched everything and a typed `*` failed)"
  - "`ForceRefresh` uses `TryLock` and is a no-op while a debounced refresh is in flight: the escape hatch never queues a duplicate extraction"
  - "`SetLimit` clamps `n < 1` to 1; a zero budget must never become an unbounded traversal"
  - "`Options.Query` is a `*git.SearchSpec` and nil is how 'unfiltered' is expressed — a zero-valued struct cannot say it without an extra boolean"

patterns-established:
  - "The argv builder is a security-relevant adapter and lives beside `LogArgs` in `internal/git`; no other package may build search argv"
  - "A graph prefix outside git's own drawing alphabet is discarded but the commit's data is kept; the alphabet is never a general text filter"

requirements-completed: [LOG-10]

# Coverage metadata (#1602) — one entry per shipped deliverable.
coverage:
  - id: D1
    description: "A user query is routed to git in one traversal with literal semantics, through argv forms that cannot be re-parsed as flags, with the pathspec after `--`"
    requirement: "LOG-10"
    verification:
      - kind: unit
        ref: "internal/git/search_test.go#TestSearchArgs"
        status: pass
      - kind: integration
        ref: "internal/git/search_test.go#TestSearchLiteralSemantics"
        status: pass
      - kind: integration
        ref: "internal/git/search_test.go#TestSearchNonexistentPathIsNotAnError"
        status: pass
      - kind: integration
        ref: "internal/git/search_test.go#TestSearchPathAndAuthorCompose"
        status: pass
    human_judgment: false
  - id: D2
    description: "The follower accepts a query and a resizable budget from the update loop while it extracts on its own goroutine, and `ForceRefresh` bypasses the fingerprint gate"
    requirement: "LOG-10"
    verification:
      - kind: unit
        ref: "internal/follow/follow_test.go#TestSetLimitChangesBudget"
        status: pass
      - kind: unit
        ref: "internal/follow/follow_test.go#TestForceRefreshBypassesGate"
        status: pass
      - kind: integration
        ref: "internal/follow/follow_test.go#TestQuerySelectsTraversal"
        status: pass
      - kind: integration
        ref: "internal/follow/follow_test.go#TestEmptyFilterResultIsNotAnError"
        status: pass
      - kind: other
        ref: "go test ./internal/follow/ -race -count=1 (TestForceRefreshConcurrentWithRun; 0 data races)"
        status: pass
    human_judgment: false
  - id: D3
    description: "Wide-octopus graph rows keep their lane drawing and a subject containing the field separator cannot shift the author, hash or date fields"
    verification:
      - kind: unit
        ref: "internal/log/parse_test.go#TestGraphPrefixWideOctopus"
        status: pass
      - kind: unit
        ref: "internal/log/parse_test.go#TestParseWindowSubjectFieldSep"
        status: pass
      - kind: unit
        ref: "internal/log/parse_test.go#TestParseWindowFieldCounts"
        status: pass
    human_judgment: false

# Metrics
duration: 9min
completed: 2026-09-13
status: complete
---

# Phase 2 Plan 02: Search Seam and Graph-Alphabet Repair Summary

**`git.SearchSpec`/`SearchArgs`/`Search` as the argv-only filtered traversal, `follow`'s mutex-guarded query/limit/force-refresh seam, and the widened pure-drawing graph alphabet with an end-anchored field rejoin**

## Performance

- **Duration:** 9 min
- **Started:** 2026-09-13T17:22:42Z
- **Completed:** 2026-09-13T17:31:27Z
- **Tasks:** 3 (all TDD: RED then GREEN)
- **Files modified:** 6 (2 created, 4 modified)

## Accomplishments

- `internal/git/search.go` — the traversal twin of `Extract`: `SearchSpec` is a struct of three plain strings, `SearchArgs` builds `LogArgs`'s elements plus `--fixed-strings` / `--grep=<text>` / `--author=<text>` / `-- <path>`, and `Search` runs it through the shared read-only child environment. Locked element order makes a flag-shaped value (`--grep=--all`) inert, and the unfiltered path is asserted element-for-element equal to `LogArgs`.
- `internal/follow/follow.go` — `Options.Query *git.SearchSpec`, `SetLimit`, and `ForceRefresh`, with the mutable options read under one mutex at the top of `extractWindow`, emissions serialised by a second mutex, and `ForceRefresh`'s `TryLock` making it a no-op when a debounced refresh is in flight. `Run`'s opening emission and `onTick` now share one `refresh` body — no timer or ticker was added; the debounce timer stays the only timer and is still armed only by a filesystem event.
- `internal/log/parse.go` — `graphAlphabet` widened to git's own drawing set (`*|\/_ -.`), so wide octopus rows no longer lose their entire `GraphPrefix`; and the surplus-`fieldSep` rejoin is anchored from the END (four trailing fields named explicitly) instead of a hard-coded index.
- Zero new dependencies: the diff is stdlib (`context`, `fmt`, `strings`, `sync`) only.

## Task Commits

Each task was committed atomically (TDD tasks have a RED then a GREEN commit):

1. **Task 1: search argv builder and filtered traversal** — `895cdf2` (test), `f8a67b5` (feat)
2. **Task 2: the follower's mutable seam** — `68d3281` (test), `cfa0c2b` (feat)
3. **Task 3: wide-octopus prefix and end-anchored rejoin** — `c12886c` (test), `d2c4525` (feat)

**Plan metadata:** the docs commit that carries this SUMMARY.

## Files Created/Modified

- `internal/git/search.go` (created, 127 lines) — `SearchSpec`, `Empty`, `String`, `SearchArgs`, `Search`; the only package that may build search argv.
- `internal/git/search_test.go` (created, 308 lines) — element-by-element argv assertions including the forbidden forms, the regex-vs-literal integration probe, the flag-shaped-value case, and the zero-match/zero-exit case.
- `internal/follow/follow.go` (+131/-10) — `Options.Query`, the options/emit/refresh mutexes, `SetLimit`, `SetQuery`, `ForceRefresh`, and the shared `refresh`/`emitWindow` body.
- `internal/follow/follow_test.go` (+175) — budget clamping, gate bypass, query selection, empty-result-not-an-error, and the concurrent `-race` case.
- `internal/log/parse.go` (+40/-13) — the widened `graphAlphabet`, `fieldCount`/`trailingFields` constants, and the end-anchored rejoin.
- `internal/log/parse_test.go` (+132) — wide-octopus prefixes, a subject containing `fieldSep`, and the field-count matrix (9 intact, 10/11 rejoined, 8 dropped).

## Decisions Made

- `SearchArgs` starts from `LogArgs(token, maxCommits)` rather than re-formatting the budget itself. The plan's prose asked for both "start from `LogArgs`" and "use `strconv.Itoa` exactly as `LogArgs` does"; delegating satisfies both and is the only way to make the unfiltered path byte-identical, which the `--follow` regression net requires.
- `SearchSpec.String()` reconstructs the marker from the parsed fields, in the grammar's own order (`author:` → `path:` → subject), so a value the grammar dropped cannot re-enter through the footer.
- `ForceRefresh` returns nil when a refresh is already in flight rather than queueing one — the caller's intent ("be current now") is already satisfied by the in-flight pass.
- `SetLimit` clamps to a minimum of 1: a zero budget would otherwise become git's unbounded traversal.
- LOG-10 is declared by this plan and by plan 02-06; this plan delivers the routing half (server-side traversal, never an in-memory filter), and 02-06 delivers the user-visible prompt and marker. The checkbox is recorded here per the plan frontmatter contract and will be re-affirmed by 02-06.

## Deviations from Plan

None - plan executed exactly as written.

The only plan-prose ambiguity resolved was the `LogArgs`-vs-`strconv.Itoa` delegation above; it changed no behavior and no file beyond the plan's declared set. Rule 2 was considered for the threat register's five `flagged-unverified` prohibitions (bare positionals, in-memory filtering, timers, the shared child environment, headless surfaces) and every one was already satisfied by the implementation, so no auto-fix was needed.

## Issues Encountered

- `TestFollowWatcherDeathIsLoud` (Phase 1, `test/follow_integration_test.go:566`) failed once under a full `go test ./...` with `no output line within 3s`, then passed in isolation (0.68 s) and in a full re-run of `./test/` (65.9 s, exit 0). It is the same pre-existing flake plan 02-01 recorded in `deferred-items.md`; this second occurrence is appended there. It did not reproduce, and `go test ./...` is otherwise green.
- No other failures: `go build ./...`, `go vet ./...`, `go test ./internal/git/ ./internal/log/ ./internal/follow/ -count=1`, and `go test ./internal/follow/ -race -count=1` (0 data races) all exit 0; `./test/` passes end to end.

## TDD Gate Compliance

All three tasks ran RED then GREEN:

- RED commits `895cdf2`, `68d3281`, `c12886c` each add the failing tests plus the minimal compile shim the package needs to build (a `search.go` stub returning "not implemented"; no-op setters with an erroring `ForceRefresh`), so every commit builds while the target assertions genuinely fail.
- GREEN commits `f8a67b5`, `cfa0c2b`, `d2c4525` make those assertions pass; no assertion was weakened between phases.
- `workflow.tdd_mode` is not enabled in `.planning/config.json`, so no formal RED-evidence artifact is required; the RED states are evidenced by the commit sequence above.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- The seam plans 02-03 … 02-06 compose is proven: the TUI can build a `SearchSpec` from its grammar, hand it to `SetQuery`, and call `ForceRefresh` without touching `internal/follow` again. `SetLimit` is what plan 02-04's viewport-derived extraction size will call.
- `internal/tui` golden fixtures are unaffected by the widened alphabet: `go test ./internal/tui/` passes unchanged, so the pinned-gutter width contract holds.
- Two carry-overs from STATE.md are closed by this plan: the wide-octopus `GraphPrefix` loss and the field-separator rejoin.

---

*Phase: 02-live-log-view*
*Completed: 2026-09-13*

## Self-Check: PASSED

- All 6 plan files exist on disk (search.go, search_test.go, follow.go, follow_test.go, parse.go, parse_test.go), plus this SUMMARY and deferred-items.md.
- All 6 task commits exist: 895cdf2, f8a67b5, 68d3281, cfa0c2b, c12886c, d2c4525.
- Plan diff measured from the ledger base `84b5328e0e8c2896a7120b3339fd32477205c775`: 6 commits, 6 files, 913 insertions / 23 deletions.
- `go build ./...`, `go vet ./...`, `go test ./internal/git/ ./internal/log/ ./internal/follow/ -count=1` and `go test ./internal/follow/ -race -count=1` all exit 0.
