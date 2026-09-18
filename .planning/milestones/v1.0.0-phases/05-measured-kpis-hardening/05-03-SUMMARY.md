---
phase: 05-measured-kpis-hardening
plan: 03
subsystem: process execution and output classification — the read-only configuration a user writes, the streaming rule that counts a run's errors, and the bounded runner that starts, stops and reads it
tags: [config, yaml, regexp, os-exec, syscall, process-group, timeout, sanitize, streaming, sentinels]
requires:
  - "05-01 — the `internal/measured` package and its package doc: no rendering, and nothing imported from `internal/tui`"
  - "05-02 — the settled module graph; this plan adds no dependency of its own and reuses `go.yaml.in/yaml/v3`, already in `go.mod`"
  - "01-* — `internal/log.Sanitize`, the rune-allowlist sanitizer applied at the parse boundary; the runner is the parse boundary for command output"
provides:
  - "`internal/measured.Config`, `Load`, `ConfigFileName` — the read-only `.efx-next.yaml` loader: `build`, `test`, `timeout`, `exclude` and `error_pattern` as argv lists and typed values, with absent / malformed / unreadable as three `errors.Is` sentinels over one `*ConfigError`"
  - "`internal/measured.Classifier`, `Classification`, `NewClassifier` — the streaming rule: a position matcher and a bracket matcher for the generic path, the user's compiled `error_pattern` when one is declared, dedup by the error's identity, and the two-value method vocabulary D-09 renders"
  - "`RetainedErrorLines` and `MaxLineBytes` — the package's two named bounds, each declared once beside the rule it bounds, neither of them a stopping condition for the reader"
  - "`internal/measured.Runner`, `Run`, `Result`, `NewRunner` — argv-only execution in a fresh process group, D-04's timeout, a group kill reachable from the caller's context, and a sanitized classified capture carrying the retained head, the dropped count and the truncation count"
affects:
  - "05-04 — `Config.Exclude` is already loaded and validated here, so the LOC walk consumes it rather than re-reading the file"
  - "05-05 — the measured line renders `Classification.Method`; that is why the method is a closed two-value vocabulary and not free text"
  - "05-06 — the key-press path calls `Runner.Run` and the output page reads `Result`; `Runner.Timeout()` is what the interface states before a run starts rather than after it is stopped"
  - "05-07 — the soak's orphan assertion is the one `TestRunnerNoOrphanOnClose` already makes at unit scale"
tech-stack:
  added: []
  patterns:
    - "one rule per run rather than one per runner: a `Classifier`'s count and dedup set belong to a run, so `NewRunner` validates the pattern once (before anything can execute) and `Run` builds the rule it will count with"
    - "three sentinels for three remedies: absence is state the caller hides a feature behind, malformed is a problem the user can edit, unreadable is one nothing inside the file can fix — all three over one typed `*ConfigError{Path, Key, Err}` that names the key at fault"
    - "a bound on retention, never on reading: the rule sees every line of the stream, so a diagnostic printed after long ordinary output is still counted and `DroppedErrors` is an honest count rather than a consequence of what was kept"
    - "the process group as the unit of death: `Setpgid` at start, `kill(-pid, SIGKILL)` from `cmd.Cancel`, and `WaitDelay` to bound the reaping of a descendant that inherited the output pipe"
    - "sanitization at the parse boundary exactly once: the runner calls `internal/log.Sanitize` before classification and before retention, so no second rule can disagree with it and no renderer is the last line of defence"
    - "falsifiability by mutation: the two group tests were checked against a leader-only kill and the sanitize test against a pass-through, and each was confirmed to fail before the mutation was reverted"
key-files:
  created:
    - internal/measured/classify.go
    - internal/measured/classify_test.go
    - internal/measured/runner.go
    - internal/measured/runner_test.go
    - internal/measured/testdata/config-none/README.md
    - internal/measured/testdata/config-build/.efx-next.yaml
    - internal/measured/testdata/config-both/.efx-next.yaml
    - internal/measured/testdata/config-malformed/.efx-next.yaml
  modified:
    - internal/measured/config.go
    - internal/measured/config_test.go

key-decisions:
  - "`error_pattern: \"\"` is malformed rather than an unset key. The empty regular expression matches every line, so accepting it would turn \"count my errors\" into \"count my output\" while looking like a key nobody set."
  - "The loader validates the pattern's shape only and the classifier compiles it. That keeps `regexp` out of `config.go` — which Task 1's grep gate requires — and puts the refusal where the rule lives, naming both the key and the pattern that failed."
  - "Dedup keys on the error's identity, never on the line: `path:line` with the column dropped for the position form (two toolchain stages reporting one line is one error), the header through the closing bracket for rustc's form, and the matched text for a user pattern — which makes the pattern the user's own granularity knob, documented as such."
  - "`looksLikePath` requires a separator or an extension, which is what keeps `See: 12:30 for details` and `Note: 12 items: skipped` from being counted as diagnostics."
  - "A cut line is still observed by the rule and the cut is recorded. `MaxLineBytes` bounds the reader, not the rule: a diagnostic whose message ran long is counted rather than dropped unclassified, and `Result.TruncatedLines` is what stops the cut from being invisible."
  - "`Result` carries three distinct endings rather than one: the command's own non-zero exit is a result (a broken build the pane states), the timeout is a result with `TimedOut` set (what the command said before it was stopped is still worth showing), and a cancellation returns the zero `Result` with an error — a figure from a stream cut short cannot say how much of its evidence is missing."
  - "`NewRunner` substitutes `DefaultTimeout` for a zero `Config.Timeout`: zero is not \"no bound\", it is a deadline that has already passed, which would stop every command the instant it started."
  - "`NewRunner` builds a classifier once to validate the pattern and discards it; `Run` builds its own. A `Runner` held classifier would carry the first run's count into the second, and the plan's own behaviour bullet — a clean run classifies to zero — would fail on the second run."

requirements-completed: []

coverage:
  - id: D1
    description: "A project's build and test commands are declared by the user in a file at the repository root as argument lists that never pass through a shell, with an optional timeout, an optional exclusion list and an optional error pattern (D-01, D-02, D-04, D-16)"
    requirement: KPI-05
    verification:
      - kind: unit
        ref: "internal/measured/config_test.go#TestConfigLoad (the absent, build-only, both, declared-empty, malformed-duration, unparseable-yaml, string-not-a-list, empty-file, malformed-exclude, error-pattern, malformed-error-pattern, empty-error-pattern, symlink, outside-root and guard subtests)"
        status: pass
      - kind: other
        ref: "`grep -c 'go.yaml.in/yaml/v3' internal/measured/config.go` prints 1; `grep -v '^[[:space:]]*//' internal/measured/config.go | grep -cE '\"(os/exec|gopkg.in/yaml)'` prints 0"
        status: pass
    human_judgment: false
  - id: D2
    description: "An absent configuration is reported as an absence the caller can hide the feature behind, distinct from a malformed one it must state and an unreadable one nothing in the file can fix (D-03)"
    requirement: KPI-05
    verification:
      - kind: unit
        ref: "internal/measured/config_test.go#TestConfigLoad/absent (errors.Is against ErrConfigAbsent, the negative assertions against the other two sentinels, and reflect.DeepEqual against the zero Config — a partially populated one would let a caller mistake absence for a configured project)"
        status: pass
      - kind: unit
        ref: "internal/measured/config_test.go#TestConfigLoad/empty-file (a present file declaring nothing is ErrConfigMalformed naming the keys the loader understands, not a silent absence)"
        status: pass
    human_judgment: false
  - id: D3
    description: "The whole run is classified as it streams, so a diagnostic that follows thousands of lines of ordinary output is still counted, and an optional user rule classifies the same output into the same shape (D-06, D-07)"
    requirement: KPI-05
    verification:
      - kind: unit
        ref: "internal/measured/classify_test.go#TestClassifyRules (several positions, duplicate position, bracket form, prose is not a position, over-long line, empty and whitespace, user pattern matches, user pattern dedups by its match, invalid pattern, late diagnostics after a long run)"
        status: pass
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerCountsADiagnosticAfterLongOutput (a diagnostic after 3×RetainedErrorLines ordinary lines: count 2, retained head 2 — a count taken from the retained head would report 0)"
        status: pass
      - kind: other
        ref: "`grep -v '^//' internal/measured/classify.go | grep -c 'regexp.MustCompile'` prints 0; an invalid pattern is a typed *ConfigError naming the key and the pattern (T-05-16)"
        status: pass
    human_judgment: false
  - id: D4
    description: "A configured command runs with the user's timeout, dies as a process group on timeout or on cancellation, and leaves nothing behind (D-04, ROBUST-02, T-05-13)"
    requirement: KPI-05
    verification:
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerTimeoutKillsGroup (a helper that starts a child and then sleeps past a 1s bound; asserts TimedOut, asserts the run returned well inside the 5s wait-delay, then probes `kill(-pgid, 0)` with a retry-and-backoff loop until ESRCH)"
        status: pass
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerNoOrphanOnClose (the context cancelled mid-run: an error wrapping context.Canceled, the zero Result, a prompt return, and the same group-absence probe)"
        status: pass
      - kind: integration
        ref: "mutation probe: replacing the group kill with a leader-only kill makes both tests FAIL at the liveness probe, so the assertion is about the group and not about the signal"
        status: pass
    human_judgment: false
  - id: D5
    description: "Output is sanitized at the parse boundary before classification and before retention, so a command that prints an escape sequence cannot inject one into the terminal (T-05-15)"
    requirement: KPI-05
    verification:
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerSanitizesOutput (a helper printing an SGR-wrapped diagnostic: it is still counted, and no retained line contains ESC)"
        status: pass
      - kind: integration
        ref: "mutation probe: passing the raw line through instead of `log.Sanitize(text)` makes the test FAIL with the sequence named in the message"
        status: pass
    human_judgment: false
  - id: D6
    description: "The retained head holds at most the bound, the number of accepted lines that did not fit is carried rather than swallowed, and one pathological line cannot become unbounded memory (D-07, T-05-14)"
    requirement: KPI-05
    verification:
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerRetainsAtMostTheBound (600 distinct diagnostics: count 600, retained exactly 200, dropped exactly 400)"
        status: pass
      - kind: unit
        ref: "internal/measured/runner_test.go#TestRunnerCapsAnOverLongLine (a line of MaxLineBytes+1024 bytes: still counted once, TruncatedLines 1, the retained line no longer than the cap)"
        status: pass
      - kind: other
        ref: "`grep -rn --include='*.go' -E 'RetainedErrorLines[[:space:]]*=' internal/ | wc -l` prints 1 — the bound is declared once in the whole package"
        status: pass
    human_judgment: false

# Metrics
duration: ~1h12min
completed: 2026-09-15
status: complete
actuals:
  tokens: 20994
  tasks: 3
  commits: 3
plan_head_before: 823eb53aa842a8c8a4cbfa8891f53b747f8c766e
---

# Phase 05 Plan 03: The Configuration Loader, the Streaming Rule, and the Bounded Runner Summary

**A read-only `.efx-next.yaml` the user writes as argv lists that never reach a shell, a rule that counts a run's distinct errors as the stream goes past while retaining only the first 200, and a runner that starts that command in its own process group, stops the whole group on timeout or quit, and hands back a sanitized count with an honest statement of what it did not show.**

## Performance

- **Duration:** ~1h12m (wall clock, and it includes an executor restart: the plan was begun by one executor and taken over mid-Task-2 by another)
- **Started:** 2026-09-15T11:16:06Z (the ledger base commit, recorded 13:16:06+02:00 — approximate; Task 1's first commit follows at 11:20:57Z)
- **Completed:** 2026-09-15T12:28:29Z
- **Tasks:** 3
- **Files modified:** 10 (6 Go files, 4 testdata fixtures; 2,009 insertions, 0 deletions)

## Accomplishments

- `internal/measured/config.go` reads exactly one file, `<root>/.efx-next.yaml`, through `internal/gsd`'s discipline: an `Lstat` first so a symlink is refused rather than followed, and a containment check applied where the join happens so a later reader adding a second join inherits the rule. Absence, malformation and unreadability are three sentinels over one `*ConfigError{Path, Key, Err}`, and the zero `Config` travels with the absent one so a caller that ignores the error cannot mistake a missing file for a configured project. Commands are argv lists or they are refused with a message that says why arguments have to be listed — the loader imports neither `os/exec` nor a second YAML library, which are the two gates that keep it a loader.
- `internal/measured/classify.go` is a streaming component rather than a function over a buffer: `Observe` takes one already-sanitized line and reports whether it is a new diagnostic, so the caller retains exactly what was accepted and D-07's "first N error lines" comes to mean the first N *distinct errors*. The generic rule matches the line's leading token by two shapes — a `path:line[:column]` position and rustc's `error[CODE]:` header — and deliberately not prose that contains a colon and a number. `RetainedErrorLines` and `MaxLineBytes` are declared once, beside the rule, and neither is a stopping condition for the reader.
- `internal/measured/runner.go` is the one place in efx-next that starts a process. `exec.CommandContext` with `SysProcAttr{Setpgid: true}` puts the command in its own group; `cmd.Cancel` signals the group with `SIGKILL` and treats `ESRCH` as "already gone" rather than as a failure; `cmd.WaitDelay` bounds the reaping of a descendant that inherited the output pipe. Both streams go to one `io.Pipe` the runner reads line by line, each line crossing `internal/log.Sanitize` before the rule sees it, and the read runs to the end of the stream even after the retained budget is spent — because the reader is the pipe's only consumer and stopping would leave the child blocked on a full pipe.
- The three endings are three facts rather than one: a non-zero exit is a `Result` the pane states, a timeout is a `Result` with `TimedOut` set and the classification the command had reached, and a cancellation returns the zero `Result` with an error wrapping `context.Canceled`. A renderer holding a `Result` can say "exited 2 after 4.1s, 7 errors under the generic rule, 2 listed and 5 dropped" without recomputing anything.
- The two group tests were checked against a mutation before they were trusted: with the group kill replaced by a leader-only kill, `TestRunnerTimeoutKillsGroup` and `TestRunnerNoOrphanOnClose` both fail at the liveness probe with the surviving group named. The sanitize test was checked the same way against a pass-through. Each mutation was reverted and the file re-verified clean afterwards.

## Task Commits

Each task was committed atomically:

1. **Task 1: Read what the user wrote — the configuration loader and its absences** - `26b3483` (feat)
2. **Task 2: Count what it said — the streaming rule, the user's pattern, and the one retained bound** - `8414959` (feat)
3. **Task 3: Run it bounded — the timeout, the group kill, and the classified capture** - `2210d67` (feat)

**Plan metadata:** committed after this SUMMARY (docs: complete plan)

**Checkpoint gate:** none — `grep -c 'type="checkpoint'` on the plan returns 0, and auto mode is off (`_auto_chain_active` and `auto_advance` both false, `human_verify_mode` = end-of-phase). Pattern A: all three tasks executed without a halt.

## Files Created/Modified

- `internal/measured/config.go` — `ConfigFileName`, `DefaultTimeout`, the `ErrConfigAbsent` / `ErrConfigMalformed` / `ErrConfigUnreadable` sentinels, `ConfigError`, `Config` with `BuildDeclared` / `TestDeclared`, `Load`, `configPath`, `insideDir`, `wireConfig`, `parseConfig`, `commandArgv`, `excludeList`, `timeoutValue`, `patternValue`
- `internal/measured/config_test.go` — `TestConfigLoad` with fifteen subtests over the four checked-in fixtures and the shapes that need no fixture
- `internal/measured/classify.go` — `RetainedErrorLines`, `MaxLineBytes`, `MethodGeneric` / `MethodPattern`, `Classification`, `Classifier`, `NewClassifier`, `Observe`, `Classification`, `diagnosticIdentity`, `bracketForm`, `positionForm`, `looksLikePath`, `digits`
- `internal/measured/classify_test.go` — `TestClassifyRules` with ten subtests and the `genericClassifier` helper
- `internal/measured/runner.go` — `groupWaitDelay`, `runError`, `Result`, `Runner`, `NewRunner`, `Timeout`, `Run`, `capture`, `captureStream`, `lineReader` and its `next`
- `internal/measured/runner_test.go` — the re-exec helper protocol (`helperArgv`, `helperArgs`, `TestRunnerHelperProcess`, `writePidfile`), `readGroupPid`, `assertGroupGone`, `groupAlive`, `newTestRunner`, and the ten runner tests
- `internal/measured/testdata/config-none/README.md`, `config-build/.efx-next.yaml`, `config-both/.efx-next.yaml`, `config-malformed/.efx-next.yaml` — the four loader shapes, the first of which carries no configuration at all and says so

## Decisions Made

- **The empty pattern is malformed.** `error_pattern: ""` matches every line, so accepting it would quietly turn "count my errors" into "count my output" while looking like a key nobody set. It is refused with the remedy in the message: remove the key instead.
- **The loader validates shape; the classifier compiles.** Splitting it that way keeps `regexp` out of `config.go` — Task 1's gate forbids `os/exec` and a second YAML library, and the same instinct keeps the regexp engine out too — and puts the refusal where the rule lives, as a typed `*ConfigError` naming both the key and the pattern.
- **Dedup is by the error's identity, not by the line.** `path:line` with the column dropped (two toolchain stages reporting one line is one error), the header through the closing bracket for rustc's form, and the matched text for a user pattern — which is worth knowing when writing one, because the pattern is the granularity knob.
- **Prose must not be counted.** `looksLikePath` requires a directory separator or an extension, which is what separates `main.go:12:` from `Note: 12 items: skipped` and `See: 12:30 for details`. A rule that counted prose would report errors that do not exist.
- **The cut line is still observed and the cut is recorded.** `MaxLineBytes` bounds the reader and not the rule, so a diagnostic whose message ran long is counted; `Result.TruncatedLines` is what stops that cut from being invisible.
- **A zero `Config.Timeout` becomes `DefaultTimeout` at the constructor.** Zero is not "no bound" — `context.WithTimeout(ctx, 0)` is a deadline that has already passed, and every command would be killed the instant it started.
- **The classifier is built per run, not held on the `Runner`.** The plan's prose says the runner holds the classifier; the plan's own behaviour bullet says a clean run classifies to zero. Both cannot hold across two runs with one classifier, because the count and the dedup set belong to a run. `NewRunner` therefore validates the pattern once — before anything can be executed, which is the ASVS V5 rule the plan asks for — and `Run` builds the rule it will count with.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `config.go` and `config_test.go` gained Task 2's `error_pattern` key**

- **Found during:** Task 2 (the streaming rule), taking over the interrupted executor's in-flight work
- **Issue:** The plan's Task 1 file set names `config.go` and `config_test.go`, and the classification task names only `classify.go` and `classify_test.go`. But D-06's pattern is configuration before it is a rule: `NewClassifier` reads `Config.ErrorPattern`, which Task 1's loader did not yet produce. Leaving the field unwired would have made Task 2's constructor a stub against a key nothing reads.
- **Fix:** `wireConfig` gained the `error_pattern` node, `parseConfig`'s "declares none of the keys" check now names all five keys, and a new `patternValue` validates the shape — a non-empty scalar or a refusal, with the empty case refused for the reason recorded above. Three subtests were added to `TestConfigLoad` (`error-pattern`, `malformed-error-pattern`, `empty-error-pattern`) so the key is covered by the gate that already covers the rest of the loader.
- **Files modified:** `internal/measured/config.go`, `internal/measured/config_test.go`
- **Verification:** `go test ./internal/measured/ -run TestConfig -count=1` green; the `go.yaml.in/yaml/v3` and `os/exec` grep gates still report 1 and 0
- **Committed in:** `8414959` (Task 2)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** No scope creep and no architectural change. The two files are in the plan's `files_modified` set already; they crossed between tasks because the key the second task reads belongs to the first task's file. Nothing outside the plan's declared file set was touched by any of the three commits.

## Issues Encountered

- **The plan was taken over mid-flight.** Task 1 was executed and committed by a previous executor which ended during Task 2, leaving an uncommitted `ErrorPattern` field on `Config`. It was reviewed rather than discarded or committed as a stub: the field was kept, the loader was wired to it, and the whole thing landed as Task 2 with the deviation above recording why. The resumed executor re-ran Task 1's tests before touching anything.
- **A mutation that broke the build instead of the test.** The first attempt at the sanitize probe replaced `log.Sanitize(text)` with `text`, which made `internal/log` an unused import and failed to compile — proving nothing. The probe was rewritten to keep the import referenced, and the test then failed with the ESC sequence named in the message, which is the failure the mutation was meant to produce.
- **Estimate against actuals.** The plan estimated 64,000 tokens for 3 tasks; the realized diff is 83,975 characters, i.e. 20,994 on the same instrument (chars/4 over `git diff 823eb53..HEAD -- internal/measured/`). The gap is roughly 3× and it is not rounded here: the instrument measures the artifact, and this plan's cost sat in reading `internal/gsd`'s loader discipline and `internal/tui`'s typed-error shape before writing, in the falsifiability probes, and in a restart.
- **Untracked `.planning/milestone.lock`:** the GSD runtime artifact already logged in this phase's `deferred-items.md`. Left alone and not committed. No other untracked file was produced, no stub or skipped test exists in this plan's output, and no `<verify>` command was left unrun, so `.planning/WINDOWS.md` gained no entries.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- 05-04 has `Config.Exclude` already loaded and validated, so the LOC walk can consume the exclusions without re-reading the configuration file or inventing a second loader rule.
- 05-05 renders `Classification.Method`, which is a closed two-value vocabulary (`generic` / `pattern`) precisely because D-09 makes that string a published fact; the tests assert it as a literal rather than as the constant that defines it, so a rename that changed what a reader sees fails there.
- 05-06 owns the half of KPI-05 that does not exist yet: the explicit key press onto `Runner.Run`, the non-blocking path, and the output page that renders `Result` — last-run time, the classification method, the retained head and the count of what was dropped. `Runner.Timeout()` is there for the interface to state the bound before a run starts.
- **KPI-05 is not marked complete.** It is claimed by 05-03 and 05-06, and `requirements ready-ids` returns it under `blocked`. Its text is about a count computed on demand from an explicit key press with the method visible — an interface this plan deliberately does not build. Marking it here would check a box for a view nothing renders yet.

---
*Phase: 05-measured-kpis-hardening*
*Completed: 2026-09-15*

## Self-Check: PASSED

- Files: all 10 files in the plan's `files_modified` set verified present on disk; `git status --short` shows no modified file, and the only untracked entries are this SUMMARY and the GSD runtime's `.planning/milestone.lock`, which is deliberately left alone.
- Commits: `26b3483`, `8414959` and `2210d67` all verified present in `git log --all`.
- Ledger: `git rev-list --count 823eb53..HEAD` = 3, matching the three task commits recorded above and the `commits: 3` in this file's frontmatter.
- Verification: `go build ./...`, `go vet ./...` and `gofmt -l` clean; `go test ./internal/measured/ -count=1 -race` ok; `go test ./internal/git/ ./internal/tui/ -count=1` ok; `go test ./test/ -run TestBinaryHasNoNetworkDeps -count=1` ok; `go test ./test/ -run TestRecapLiveTree -count=1` ok, so this file's frontmatter decodes in the real tree.
- Gates: `config.go` uses `go.yaml.in/yaml/v3` and imports neither `os/exec` nor any other YAML package (1 and 0); `classify.go` contains no `regexp.MustCompile` (0); `runner.go` builds its command only through the context-aware constructor (0) and buffers no whole stream (0); `RetainedErrorLines =` appears once across `internal/` (1).
