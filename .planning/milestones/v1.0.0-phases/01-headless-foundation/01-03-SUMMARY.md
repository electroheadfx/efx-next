---
phase: 01-headless-foundation
plan: 03
subsystem: verification
tags: [hostile-content, sanitize, exit-codes, colour-equivalence, read-only, static-binary, cli-contract]
requires:
  - 01-01 # parse-boundary sanitizer, log model, JSON/text presenters, git.Extract/HeadSHA/RefsList, initial --limit/--skip validation
  - 01-02 # --follow surfaces and Profile.Terminal guard, subprocess harness (runEf, startChildEnv, shims)
provides:
  - adversarial hostile-content proof on every output path (T-03-01, ROBUST-03)
  - frozen CLI edge-case, exit-code and colour-equivalence contract (D-05, D-09, D-11)
  - state-based read-only proof with per-path attribution and a recursive .planning/ digest (T-03-02, ROBUST-04)
  - in-package child-environment assertion for gitEnv (T-01-04)
  - the CLI-03 promise asserted on the built artifact (static build, silent vet, empty-environment run)
affects:
  - cmd/efx-next # exit-code contract collapsed to 0/1; --limit >= 1 and --skip >= 0 enforced before any git spawn
  - test # hostile e2e, CLI contract and read-only suites added
  - internal/git # env_test.go added (in-package)
tech-stack:
  added: []
  patterns:
    - "test-only task edge: the behavior already existed, so Task 1 is one test commit and falsifiability comes from the plan's mutation check rather than a RED step"
    - git-shim sentinel proves "no process spawned" structurally instead of asserting an error message
    - content-derived recursive tree digest (relative path + content sha256) for the .planning/ invariant, with a readable listing for diagnostics
    - assertion ordering as a correctness rule — stat .git/index before the test's own `git status`, which is the operation that rewrites it
key-files:
  created:
    - internal/log/sanitize_test.go
    - internal/log/parse_test.go
    - internal/render/json_test.go
    - test/hostile_test.go
    - test/cli_contract_test.go
    - internal/git/env_test.go
    - test/readonly_test.go
  modified:
    - cmd/efx-next/main.go
key-decisions:
  - "--limit must be at least 1 and --skip at least 0, validated on the parsed integers before any git process is spawned; a rejected flag, unknown invocation and outside-a-repository run all exit 1, so the published contract is two-valued (0 success / 1 everything else)"
  - "The parse boundary remains the single sanitize site: a raw model value can still emit DEL through encoding/json (it escapes C0 but not 0x7F), and the test documents this rather than adding a presenter-level strip that would hide parse-boundary regressions"
  - "Read-only is proven on state, not intent: no *.lock anywhere under .git, unchanged .git/index mtime / status / HEAD after each one-shot run, and the recursive .planning/ digest reproduced after all three paths"
requirements-completed: [CLI-02, CLI-03, ROBUST-03, ROBUST-04]
coverage:
  - id: D1
    description: "Hostile commit subject and branch names stay inert in json, --color=never and --color=always"
    requirement: "ROBUST-03"
    verification:
      - kind: e2e
        ref: "test/hostile_test.go#TestHostileRepositoryContentStaysInert/json"
        status: pass
      - kind: e2e
        ref: "test/hostile_test.go#TestHostileRepositoryContentStaysInert/text color=never"
        status: pass
      - kind: e2e
        ref: "test/hostile_test.go#TestHostileRepositoryContentStaysInert/text color=always"
        status: pass
      - kind: unit
        ref: "internal/log/sanitize_test.go#TestSanitize"
        status: pass
      - kind: unit
        ref: "internal/log/sanitize_test.go#TestSanitizeInvalidUTF8"
        status: pass
    human_judgment: false
  - id: D2
    description: "CLI edge cases and exit codes frozen as executable assertions (outside repo, unborn HEAD, rejected window flags, non-TTY follow)"
    requirement: "CLI-02"
    verification:
      - kind: e2e
        ref: "test/cli_contract_test.go#TestCLIContract/outside a repository"
        status: pass
      - kind: e2e
        ref: "test/cli_contract_test.go#TestCLIContract/empty repository"
        status: pass
      - kind: e2e
        ref: "test/cli_contract_test.go#TestCLIContract/rejected window flags spawn no git process"
        status: pass
      - kind: e2e
        ref: "test/cli_contract_test.go#TestCLIContract/text follow without a terminal names --json"
        status: pass
      - kind: e2e
        ref: "test/follow_integration_test.go#TestFollowTextStreamsOnlyToATerminal"
        status: pass
    human_judgment: false
  - id: D3
    description: "--color=never and SGR-stripped --color=always are byte-identical, including under NO_COLOR"
    requirement: "CLI-02"
    verification:
      - kind: e2e
        ref: "test/cli_contract_test.go#TestCLIContract/colour modes carry identical logical content"
        status: pass
    human_judgment: false
  - id: D4
    description: "No run (one-shot text, one-shot JSON, follow session) leaves a lock file, writes .planning/, or moves the index"
    requirement: "ROBUST-04"
    verification:
      - kind: e2e
        ref: "test/readonly_test.go#TestReadOnly/one-shot text"
        status: pass
      - kind: e2e
        ref: "test/readonly_test.go#TestReadOnly/one-shot json"
        status: pass
      - kind: e2e
        ref: "test/readonly_test.go#TestReadOnly/follow session"
        status: pass
      - kind: unit
        ref: "internal/git/env_test.go#TestGitEnvAppendsReadOnlySuppressions"
        status: pass
    human_judgment: false
  - id: D5
    description: "CGO_ENABLED=0 build runs with an empty environment and only the system git on PATH"
    requirement: "CLI-03"
    verification:
      - kind: other
        ref: "CGO_ENABLED=0 go build -trimpath -o /tmp/efx-static ./cmd/efx-next && env -i PATH=/usr/bin:/bin HOME=/tmp /tmp/efx-static log --json -> schemaVersion 1, count == len(commits)"
        status: pass
    human_judgment: false
actuals:
  tokens: 13592
  tasks: 3
  commits: 4
plan_head_before: 4afbc2e12d279ee5939514be5cf42319a0bc5942
duration: 12min
completed: 2026-09-12
status: complete
---

# Phase 1 Plan 3: Contract, Invariant and Static-Binary Proofs Summary

**The phase's three published guarantees are now executable assertions: hostile repository content is inert on every output path, the CLI edge-case and colour contract is frozen against the built binary, and no run — one-shot or following — writes a lock file, an index byte or a byte of `.planning/`, while a `CGO_ENABLED=0` build runs with nothing but the system git on PATH.**

## Performance

- **Duration:** ~12 min (2026-09-12T19:24:05+02:00 → 19:36+02:00; the executor's own start stamp was not carried across a context compaction, so the clock runs from plan 01-02's close-out state update)
- **Tasks:** 3 (Task 1 test-only, single commit; Task 2 RED then GREEN; Task 3 single commit)
- **Commits:** 4 (measured: `git rev-list --count 4afbc2e..HEAD`)
- **Files changed:** 8 (7 created, 1 modified), +1400/−11 lines
- **Verification:** `go build ./...` OK; `go vet ./...` silent; `CGO_ENABLED=0 go build -trimpath` OK; `go test ./... -timeout 240s` — all packages pass (`test` 25.3 s, `internal/git` 4.2 s, `internal/follow`/`internal/log`/`internal/render`/`internal/watch` fast); static binary under `env -i PATH=/usr/bin:/bin HOME=/tmp` prints `static ok 32`; `log --json` on this repository parses with `count == len(commits)`

## Accomplishments

- **Task 1 — hostile content is inert on every output path** (`internal/log`, `internal/render`, `test`): the sanitizer's hostile-input matrix (CSI, OSC title, OSC 52 clipboard, OSC 8 hyperlink, TAB, DEL, C1, invalid UTF-8) runs through one shared `assertInert` helper, so a new case cannot be added without the assertion (ROBUST-03). The parser tests pin the injection-resistant split (a subject containing the sentinel token still splits at the injected position), raccord attribution, empty-vs-nil `parents`/`refs` slices, the graph-prefix alphabet, and malformed-row dropping. The presenter tests pin `"commits":[]` (never null), `head:null` for an unborn HEAD, and two consecutive NDJSON writes as exactly two parseable lines. The e2e test builds a real repository whose commit subject carries the four hostile shapes and whose branch names carry shell metacharacters, then asserts inert stdout in json and both text modes. **Mutation-checked:** with `Sanitize` temporarily bypassed, the e2e test failed in all three modes (json: DEL at byte 349; text: C0 U+001B/U+0007/U+0009 plus DEL) and three unit tests failed; the sanitizer was restored and the suite re-ran green. This is the plan's falsifiability requirement, discharged.
- **Task 2 — the CLI contract is frozen** (`test/cli_contract_test.go`, `cmd/efx-next/main.go`): one subtest per contract rule — outside a repository exits 1 with an empty stdout and a stderr message; an unborn HEAD exits 0 with `head:null`, `count` 0 and a non-nil empty `commits` array, and prints nothing in text mode; `--limit 0`, `--limit -1`, `--skip -1` and `--limit abc` each exit 1 with the flag named on stderr **and** leave the git shim's sentinel unwritten, proving no git process was spawned; `--color=never` and SGR-stripped `--color=always` are byte-equal (with the shim asserting the `--color=always` output really contains SGR, so the comparison cannot be vacuous), also under `NO_COLOR=1`; text `--follow` without a terminal exits 1 naming `--json` under both `--color=auto` and `--color=always`. The implementation collapses the exit-code contract to its two published values and tightens the validation to `--limit >= 1`, `--skip >= 0`, before any git invocation.
- **Task 3 — read-only and static-binary proofs** (`test/readonly_test.go`, `internal/git/env_test.go`): the in-package test asserts the child environment carries `GIT_OPTIONAL_LOCKS=0`, `GIT_PAGER=cat` and `GIT_TERMINAL_PROMPT=0`, still carries an inherited sentinel (append, not replace), and resolves each key to the appended value when an ambient decoy is set. The e2e test plants a recursive `.planning/` fixture, records a baseline (`.git/index` mtime, `git status --porcelain`, `HEAD`, `.planning/` digest and its git status), and after both one-shot runs asserts a `.lock`-suffix walk of the whole `.git` tree is empty, the index mtime did not move, status and HEAD reproduce exactly, and the `.planning/` digest and its status reproduce. The follow session asserts only the tool's own footprint after quiescence — the lock walk and the content-based digest — with the index/HEAD attribution written into the comment.

## Task Commits

| Task | Phase | Commit | Message |
|------|-------|--------|---------|
| 1 | — | `60655c2` | test(01-03): add adversarial hostile-content and parse-robustness suite |
| 2 | RED | `0b13590` | test(01-03): freeze the CLI edge-case, exit-code and colour contract |
| 2 | GREEN | `33ac174` | fix(01-03): tighten window-flag validation and the exit-code contract |
| 3 | — | `b19e2b1` | test(01-03): prove the read-only invariant against real repository state |

Measured against `plan_head_before: 4afbc2e12d279ee5939514be5cf42319a0bc5942` (`git rev-list --count` = 4, no deletions in any commit).

## Files Created/Modified

**Created**
- `internal/log/sanitize_test.go` — hostile matrix plus `assertInert` (C0, DEL, C1, UTF-8 validity), idempotence, invalid-UTF-8 cases
- `internal/log/parse_test.go` — split-at-injected-token, raccords, parents/refs shapes, boundary sanitization, graph alphabet, field-separator and malformed-row edges
- `internal/render/json_test.go` — hostile round-trip, empty-array-not-null, `head:null`, NDJSON one-line-per-emission
- `test/hostile_test.go` — end-to-end hostile repository in json and both text modes
- `test/cli_contract_test.go` — the frozen D-05/D-09/D-11 contract, the git-shim sentinel, colour equivalence
- `internal/git/env_test.go` — in-package `gitEnv` assertions (append, last-wins)
- `test/readonly_test.go` — baseline recording, per-path attribution, recursive digest, post-quiescence follow assertions

**Modified**
- `cmd/efx-next/main.go` — two-valued exit-code contract; `--limit >= 1` / `--skip >= 0` validated before any git spawn

## Decisions Made

- **Exit code 1 for every rejection.** The `exitUsage = 2` constant is gone; the published contract is 0 for success (including the unborn-HEAD case) and 1 for every rejected flag, unknown invocation, outside-a-repository run and runtime failure, so a script branches on one condition (01-03 decision lock).
- **`encoding/json` escapes C0 but leaves DEL (0x7F) raw** was confirmed by a genuine failing assertion during Task 1. The raw-model subtest was narrowed to the C0/ESC claim and the finding is documented in the test: the parse boundary stays the single sanitize site, because a presenter-level strip would both break the presenter's own SGR styling and hide a parse-boundary regression that this test exists to catch.
- **A shim on `PATH` is the sentinel for "no process spawned".** Asserting the sentinel file's absence proves the rejection happened before invocation, which is a structural claim about process creation rather than a claim about message wording.
- **The index-mtime assertion runs before the test's own `git status`.** The test's plain git calls are exactly the operation that rewrites `.git/index`, so measuring first and re-settling the baseline afterwards is what makes the assertion attribute the write to the tool and not to the test.
- **`--limit 0` is rejected, not treated as unlimited.** A zero limit would extract nothing while still paying for a git traversal, so the lock rejects it and the shim proves nothing was spawned.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] The raw-model JSON subtest asserted an invariant that cannot hold**
- **Found during:** Task 1
- **Issue:** `TestEnvelopeEscapesHostileContent`'s second subtest placed the hostile payload directly in the model and asserted the full no-control-rune invariant on stdout. It failed with `envelope: output carries DEL at byte 393`: `encoding/json` escapes every C0 rune as `\u00XX` but leaves DEL (0x7F) raw, so a deliberately unsanitized model value necessarily publishes its DEL.
- **Fix:** split the assertion helper (`assertNoC0Byte` for the raw-value path, `assertNoControlByteExceptNewline` for the sanitized path), narrow the raw-value subtest to the C0/ESC claim, and document in the test why the parse boundary must remain the single sanitize site. No production code changed — the finding confirms the architecture rather than contradicting it.
- **Files modified:** `internal/render/json_test.go`
- **Commit:** `60655c2`

### Process Notes (not deviations)

- **Task 1 has no RED commit.** The task's file list contains only test files and the behavior was built TDD in plan 01-01, so all assertions passed against existing code. The commit is a single `test(01-03)` commit; falsifiability comes from the plan-mandated mutation check (documented under Accomplishments), which was executed and passed before the commit.
- **Task 3's in-package test required `package git`.** The existing `internal/git` tests are external (`package git_test`) and cannot see the unexported `gitEnv`; `env_test.go` is `package git` so the assertion is on the real helper, not on a copy.

## Auth Gates

None — no authentication was required at any point.

## Known Stubs

None — no stub, placeholder or unwired data source was introduced; a `t.Skip`/`TODO`/`FIXME` scan of every new file is clean.

## Threat Flags

None — the plan's threat register (T-03-01 … T-03-05, T-03-SC) is fully implemented by the tests and build checks above, and no new surface was introduced beyond it.

## Verification Evidence

- `go test ./test/ -run 'TestCLIContract' -v -timeout 120s` — PASS (7 subtests; the RED run is recorded in `0b13590`)
- `/tmp/efx-contract log --limit 0` — `exit=1`, stderr `efx-next: --limit must be at least 1 and --skip must be at least 0`
- `go test ./test/ -run 'TestReadOnly' -v -timeout 180s` — PASS (one-shot text, one-shot JSON, follow session)
- `go test ./internal/git/ -run 'TestGitEnv' -v` — PASS (both tests)
- `CGO_ENABLED=0 go build -trimpath -o /tmp/efx-static ./cmd/efx-next && go vet ./...` — clean, no vet diagnostics
- `env -i PATH=/usr/bin:/bin HOME=/tmp /tmp/efx-static log --json` — `static ok 32`, i.e. `schemaVersion == 1` and `count == len(commits)`
- `go.mod` — direct requirements are exactly `github.com/fsnotify/fsnotify v1.10.1` and `golang.org/x/term v0.31.0`; the only indirect entry is `golang.org/x/sys v0.32.0`
- Mutation check (plan-level): sanitizer bypassed → `TestHostile` red in json, `--color=never` and `--color=always`, plus three unit tests red; restored → full suite green

## Self-Check: PASSED

- Files created: all 7 exist on disk and are committed
- Commits: `60655c2`, `0b13590`, `33ac174`, `b19e2b1` all present in `git log`
- Full suite: `go test ./... -timeout 240s` green
