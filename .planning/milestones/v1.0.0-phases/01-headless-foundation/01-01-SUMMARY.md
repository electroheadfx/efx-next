---
phase: 01-headless-foundation
plan: 01
subsystem: cli, domain-model, git-adapter, presenters
tags: [go, git-graph-log, json-envelope, sentinel-split, sanitization, colour-profile, sha256, read-only, tdd]

requires: []
provides:
  - "bounded `git --graph` extraction: NewToken/LogArgs/Extract with the per-run sentinel split"
  - "pure domain tier (internal/log): Commit/Window, ParseWindow, Sanitize, Slice, Fingerprint, GuardedExtract"
  - "frozen JSON contract: schemaVersion/head/count/commits[] (D-06/D-07), empty arrays never null"
  - "lg1 text mirror (WriteText) with one colour Profile resolved per invocation"
  - "gc-invariant repo fingerprint + double-read race guard (generalised gitlglive loop)"
  - "read-only git child environment applied by construction at the single exec site"
affects: [01-02, 01-03, 02, 03, 05]

actuals:
  tokens: 15173
  tasks: 3
  commits: 5
plan_head_before: 79ac1360f7340f5c24d94af7cd416d9d3c33d17f

tech-stack:
  added: ["golang.org/x/term v0.31.0 (the single direct dependency; x/sys v0.32.0 recorded indirect)"]
  patterns:
    - "Three-tier seam: cmd (I/O + exit codes) -> internal/log (pure domain) -> internal/git + internal/render (adapters/presenters)"
    - "Sentinel-token split: per-run crypto/rand token emitted by git immediately after the graph prefix; split on FIRST occurrence; token-less lines are raccords"
    - "Sanitize at the parse boundary (rune allowlist), never at render time"
    - "One shared child environment for every git invocation (gitEnv)"
    - "TDD per task: `test(...)` RED commit then `feat(...)` GREEN commit"

key-files:
  created:
    - cmd/efx-next/main.go
    - internal/git/discover.go
    - internal/git/format.go
    - internal/git/log.go
    - internal/git/refs.go
    - internal/log/model.go
    - internal/log/parse.go
    - internal/log/sanitize.go
    - internal/log/window.go
    - internal/render/json.go
    - internal/render/text.go
    - internal/render/color.go
    - internal/git/log_test.go
    - internal/git/refs_test.go
    - internal/log/window_test.go
    - internal/render/text_test.go
    - go.mod
    - go.sum
  modified: []

key-decisions:
  - "--limit/--skip count commits, not rendered rows; the extraction budget is always skip+limit"
  - "--skip is never delegated to git: replay-from-root keeps graph lane prefixes continuous across page boundaries (D-02)"
  - "Short hash pinned --abbrev=7 in both presenters, one model field feeds both"
  - "TTY probe = x/term.IsTerminal, called exactly once in internal/render/color.go; Profile.Terminal published independently of Enabled"
  - "Relative author date computed in Go over a documented unit ladder, never git's %ar frozen into the contract"
  - "Fingerprint = lowercase sha256(HEAD contents + 0x00 + for-each-ref output); guarded by a 4-attempt double-read with typed ErrTornRead"
  - "Extract and RefsList run with cmd.Dir = gitDir so they read exactly the discovered repository"
  - "go.mod carries exactly one direct dependency; no Phase 2+ module added"

patterns-established:
  - "Graph prefix validated against git's fixed alphabet; commits outside it keep their data but lose the prefix"
  - "Empty input is well defined at every boundary: %P and %D decode to empty slices, empty windows are non-nil slices"
  - "Both presenters are pure functions of the sanitized model; the presenter is the only stdout write path"

requirements-completed: [CLI-02, LOG-01, ROBUST-03, ROBUST-04]

coverage:
  - id: D1
    description: "`efx-next log --json` prints one bounded envelope (schemaVersion, head or null, count == len(commits) <= limit) without loading the full history"
    requirement: "CLI-02"
    verification:
      - kind: unit
        ref: "internal/git/log_test.go#TestExtractIsBoundedByTheCommitBudget"
        status: pass
      - kind: other
        ref: "cli: /tmp/efx-tracer log --json | python3 -c '<envelope assertions>' -> count 20 == len, <= 100"
        status: pass
    human_judgment: false
  - id: D2
    description: "Commit-unit paging with replay-from-root continuity: argv carries --max-count=skip+limit, --skip never reaches git, overlapping pages share identical graph prefixes"
    requirement: "LOG-01"
    verification:
      - kind: unit
        ref: "internal/git/log_test.go#TestLogArgs"
        status: pass
      - kind: unit
        ref: "internal/git/log_test.go#TestOverlappingPagesKeepGraphPrefixes"
        status: pass
      - kind: unit
        ref: "internal/log/window_test.go#TestSlice"
        status: pass
      - kind: other
        ref: "GIT_TRACE=<file> efx-next log --json --limit 10 --skip 5 -> '--max-count=15' present, 0 occurrences of ' --skip'"
        status: pass
    human_judgment: false
  - id: D3
    description: "Untrusted commit data renders inert in both presenters: no control rune survives sanitization, and the format string emits no git-derived escape byte"
    requirement: "ROBUST-03"
    verification:
      - kind: unit
        ref: "internal/render/text_test.go#TestText/hostile_fields_render_inert"
        status: pass
      - kind: other
        ref: "grep -c '%C(' internal/git/format.go internal/render/text.go -> 0"
        status: pass
      - kind: other
        ref: "cli spot check: hostile subject/refs in a scratch repo render with control bytes stripped in both --json and text"
        status: pass
    human_judgment: false
  - id: D4
    description: "Every git invocation is read-only by construction: GIT_OPTIONAL_LOCKS=0, GIT_PAGER=cat, GIT_TERMINAL_PROMPT=0 appended to the inherited environment at the single exec site"
    requirement: "ROBUST-04"
    verification:
      - kind: other
        ref: "shell: after log/log --json/--color runs, `find .git -name '*.lock'` is empty and .git/index mtime is unchanged"
        status: pass
    human_judgment: false
  - id: D5
    description: "`efx-next log` prints the lg1-shaped mirror from sanitized fields; colour is decided once (never/always/auto x NO_COLOR x TTY) and --color=never output contains zero ESC bytes"
    requirement: "CLI-02"
    verification:
      - kind: unit
        ref: "internal/render/text_test.go#TestText"
        status: pass
      - kind: unit
        ref: "internal/render/text_test.go#TestRelativeAuthorDate"
        status: pass
      - kind: unit
        ref: "internal/render/text_test.go#TestProfileFrom"
        status: pass
      - kind: e2e
        ref: "pty matrix via `script -q /dev/null`: auto on a TTY = ESC present, auto+NO_COLOR = none, never on a TTY = none, always in a pipe = SGR only"
        status: pass
    human_judgment: false
  - id: D6
    description: "The text mirror looks like the user's lg1 alias in a real (narrow) terminal pane"
    verification: []
    human_judgment: true
    rationale: "Automation proves structure (exact row equality) and that the only escape bytes are SGR; whether the styling reads as the familiar lg1 look in the user's herdr pane is an aesthetic judgment."

duration: 13min
completed: 2026-09-12
status: complete
---

# Phase 1 Plan 01: Headless Foundation Summary

**Bounded, read-only `efx-next log` / `log --json` over git's own `--graph` rendering: sentinel-token extraction, sanitized domain model, frozen JSON envelope, lg1 text mirror, and a gc-invariant double-read guard**

## Performance

- **Duration:** 13 min
- **Started:** 2026-09-12T16:52:47Z
- **Completed:** 2026-09-12T17:06:04Z
- **Tasks:** 3
- **Files modified:** 18 (all created)

## Accomplishments
- `efx-next log --json` exits 0 in any repository and prints one envelope — `schemaVersion` 1, `head` (SHA or null), `count` == `len(commits)` and never above `--limit` — from a bounded extraction (`--max-count=skip+limit`); the full history is never loaded.
- The one-shot read path is torn-read safe: `GuardedExtract` brackets the extraction with a gc-invariant `sha256(HEAD contents + 0x00 + for-each-ref)` fingerprint and retries up to 4 times, surfacing a typed `ErrTornRead` rather than a mid-write snapshot.
- The lg1 visual target is reproduced from the sanitized model in Go — graph prefix verbatim, pinned 7-char hash, Go-computed relative author date, subject, author, reconstructed decorations, then raccord lines — with colour resolved exactly once into a `Profile` and `--color=never` emitting zero ESC bytes.
- ROBUST-03/ROBUST-04 are discharged at their only cheap points: a strict rune allowlist applied at the parse boundary, a format string with no colour placeholder, and one shared child environment (`GIT_OPTIONAL_LOCKS=0`, `GIT_PAGER=cat`, `GIT_TERMINAL_PROMPT=0`) that every git invocation inherits.

## Task Commits

Each task was committed atomically; the two `tdd="true"` tasks were committed as RED then GREEN:

1. **Task 1: `efx-next log --json` emits one bounded envelope end to end** (tracer) - `1f47290` (feat)
2. **Task 2: Commit-unit window flags with replay-from-root continuity and the double-read guard**
   - `3a3cf07` (test — failing window/refs/paging tests)
   - `a1bb47e` (feat — Slice/Fingerprint/GuardedExtract, ReadHead/RefsList, skip+limit wiring)
3. **Task 3: lg1 text mirror with a single resolved colour profile**
   - `d349422` (test — failing text/colour-profile tests)
   - `56bdeac` (feat — WriteText/relativeAuthorDate/ProfileFrom, --color wiring, x/term)

**Plan metadata:** committed after this summary (docs).

_Note: TDD tasks have two commits each (test → feat). The RED commits fail on assertions, not compilation — the stubs return zero values._

## Files Created/Modified
- `go.mod`, `go.sum` - module `github.com/lmarques/efx-next`, go 1.25.8, toolchain go1.27.1, one direct dep (`golang.org/x/term` v0.31.0, its `x/sys` v0.32.0 indirect)
- `cmd/efx-next/main.go` - the only `os.Exit` site and exit-code mapping; `log` flags; Discover/HeadSHA; guarded extraction with `skip+limit`; `Slice` after parsing; JSON or text presenter; one `render.ProfileFrom`
- `internal/git/discover.go` - `Discover` (`rev-parse --absolute-git-dir`), `HeadSHA` (`rev-parse -q --verify HEAD`, unborn = ok:false), typed `ErrNotARepo`
- `internal/git/format.go` - `NewToken` (16 hex chars from crypto/rand), `LogArgs` (the exact bounded `tformat:` argv, `--abbrev=7`, no `%C`)
- `internal/git/log.go` - `gitEnv`, `runGit`/`runGitIn`, `Extract` (stdout → lines, `cmd.Dir = gitDir`)
- `internal/git/refs.go` - `ReadHead` (raw HEAD file), `RefsList` (`for-each-ref --format=%(refname) %(objectname)`)
- `internal/log/model.go` - `Commit`, `Window` (no I/O imports)
- `internal/log/parse.go` - `SplitLine` (first-occurrence split), `ParseWindow` (%P/%D decode, raccord attachment, graph-prefix alphabet assertion)
- `internal/log/sanitize.go` - `Sanitize` rune allowlist (TAB→space, `unicode.IsPrint` keeps, everything else dropped)
- `internal/log/window.go` - `Slice`, `Fingerprint`, `GuardedExtract`, `ErrTornRead`
- `internal/render/json.go` - `WriteEnvelope` with `SetEscapeHTML(false)`, empty slices never nil
- `internal/render/text.go` - `WriteText`, `textRow`, `style`, `relativeAuthorDate`
- `internal/render/color.go` - `Profile`, `ProfileFrom` (the only TTY probe / `NO_COLOR` reader), `colorEnabled`
- test files: `internal/git/log_test.go`, `internal/git/refs_test.go`, `internal/log/window_test.go`, `internal/render/text_test.go`

## Decisions Made
- Followed the plan's decision locks unchanged: commit-unit `--limit`/`--skip`, `--abbrev=7`, `golang.org/x/term.IsTerminal` probed once with `Profile.Terminal` published independently, Go-computed relative dates, one plan/three tasks.
- Extraction and refs listing run with `cmd.Dir` set to the discovered `gitDir` (see deviation 1) so the adapter reads exactly what discovery resolved.
- The colour matrix's `auto` branch (and any unrecognised `--color` value) disables when `NO_COLOR` is present and non-empty, otherwise follows the probe.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `Extract`/`RefsList` honored `gitDir` only in error messages**
- **Found during:** Task 2 (window flags and fingerprint inputs)
- **Issue:** `Extract` ran git in the process cwd. Against a temp repository this silently walked the host repository (the strengthened RED test caught it: "commit 0 does not come from the scratch repository"), and any cwd drift would have made the tool read the wrong repo.
- **Fix:** added `runGitIn(ctx, dir, args...)` setting `cmd.Dir`, used by `Extract` and `RefsList`. Verified empirically that `git log` and `git for-each-ref` run correctly with cwd inside a plain `.git` and inside a linked worktree's gitdir.
- **Files modified:** `internal/git/log.go`, `internal/git/refs.go`
- **Verification:** `TestExtractIsBoundedByTheCommitBudget`, `TestOverlappingPagesKeepGraphPrefixes`, `TestRefsList` (scratch-repo provenance asserted)
- **Committed in:** `a1bb47e`

**2. [Rule 1 - Bug] The format comment contained a literal colour placeholder**
- **Found during:** Task 1 (tracer acceptance criteria)
- **Issue:** `internal/git/format.go` must contain no `%C(` substring; an explanatory comment contained it verbatim.
- **Fix:** rewrote the comment as "no %C of any form"; re-grepped to 0 occurrences.
- **Files modified:** `internal/git/format.go`
- **Verification:** `grep -c '%C('` returns 0 (re-asserted in Task 3 for `text.go`)
- **Committed in:** `1f47290`

---

**Total deviations:** 2 auto-fixed (1 blocking, 1 bug)
**Impact on plan:** Both are necessary for correctness — neither expands scope. No architectural decisions were required.

## Issues Encountered
- The branchy test fixture initially held 13 reachable commits while the test asserted 14; fixed by adding one commit and asserting `git rev-list --count --all` == 14 in the fixture so a future edit fails with a precise message.
- `GIT_TRACE=1` was initially invisible because the child's stderr is captured by `runGitIn`; using `GIT_TRACE=<path>` (git writes the trace itself) proved `--max-count=15` for `--limit 10 --skip 5` and zero `--skip` occurrences.
- The TTY-dependent colour matrix cannot be exercised by an ordinary pipe test; `script -q /dev/null` allocates a pty and verified auto/never/always end to end, while the pure matrix is unit-tested via `colorEnabled`.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- Plan 01-02 (watcher + `--follow`) reuses `Extract`, `ParseWindow`, `Slice`, `GuardedExtract`, `Profile.Terminal` and the frozen `WriteEnvelope`/`WriteText` presenters unchanged.
- `--follow` is declared in the CLI and accepted, but intentionally inert until 01-02 wires it (documented in `main.go`).
- Remaining Phase 1 work: the parse-matrix edge-case tests (plan 01-03) re-assert the empty-`%D`, root-`%P` and hostile-subject cases against the parser directly.

---
*Phase: 01-headless-foundation*
*Completed: 2026-09-12*

## Self-Check: PASSED

- All 19 artifact paths exist (18 source/module files + this SUMMARY)
- All 5 task commits exist in history: `1f47290`, `3a3cf07`, `a1bb47e`, `d349422`, `56bdeac`
- `commits:` measured from the plan ledger: `git rev-list --count 79ac136..HEAD` = 5
