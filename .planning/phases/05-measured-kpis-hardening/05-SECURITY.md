---
phase: "5"
slug: "measured-kpis-hardening"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-09-15"
---

# Phase 5 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
>
> Register authored at plan time — all ten PLAN files carry a `<threat_model>` block, so this
> audit verified existing mitigations rather than scanning retroactively for threats.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| repository working tree → `internal/git` | Path names and status codes produced by the user's tree enter through a subprocess pipe. They are data, never instructions: no shell, no interpolation, `-z` framing so a path containing a newline cannot forge an entry boundary. | path names, status codes |
| repository object database → `internal/git` | Object ids and blob contents arrive over a subprocess pipe. A blob's bytes are arbitrary and attacker-influenceable in the same sense any checked-in file is — opaque length-delimited data, never text to be scanned for structure. | object ids, blob bytes |
| repository object database → `internal/measured` | Blob contents are arbitrary committed bytes, including bytes crafted to look like the framing that carries them and bytes crafted to exhaust the counting library. | blob bytes |
| `internal/git` → `internal/measured` | Counts cross as integers in a typed struct; no raw subprocess output crosses, so no unsanitized byte can reach a renderer by this route. | typed structs |
| the counting library → the process | A third-party library parses attacker-influenceable content. Its documented panic conditions are reachable from a repository the user merely opens, which makes guarding them a security control rather than a robustness nicety. | third-party parse results |
| user's `.efx-next.yaml` → the loader | The user authors a command the tool will execute — a deliberate grant of code-execution authority, disclosed by D-05 and never inferred. A symlink or an escaping path is refused rather than followed. | argv, command strings, durations |
| the user's `.efx-next.yaml` → the loader → the frame | The loader's diagnostic about that file is untrusted text as far as the frame is concerned: it is a parser's message, it can quote a line of the file, and it carries no fact the reader acts on beyond the fix. | loader error text (read for presence only) |
| the user's `exclude:` list → the chain | The entries are scalars from a file the user authored and anything else on the machine may have edited. Each reduces to a matching rule, and a degenerate entry decides what the figure omits. | exclusion rule strings |
| the chain → the figure's meaning | Every file the chain excludes is a file the number does not count. An over-broad rule makes the figure smaller without making it wrong in any way the reader can see — the phase's central failure mode. | path-rule matches |
| user's key press → the runner | The single authorization point for executing code. | argv, context |
| configured command → host | The command runs with the user's privileges and can spawn children. The runner bounds its lifetime, bounds its output, and ensures it cannot outlive the program. | process group, stdout/stderr |
| command output → terminal | Captured bytes are attacker-influenceable (a dependency's build output, a test printing hostile text) and must cross the sanitization boundary before classification and before any render. | stdout/stderr bytes |
| the caller's context → the run | Two independent deadlines can end a subprocess. They are trusted to be distinguishable, and the tool's report of which one fired is a claim the reader acts on. | context cause |
| a run's output → the retained evidence → the page | The reader caps each line; the cap keeps one pathological line from becoming unbounded memory, and the count of caps is the only trace of its cost. | bounded line head, truncation count |
| a traversal's error → the measured rows | The error is produced by a subprocess that read a repository's contents. Its text is derived from data the tool did not author, and it reaches a row only if something formats it there. | error text (read for presence only) |
| `internal/measured` → `internal/tui` | A dated value type crosses; the TUI reads counts and an instant, never a string it will print verbatim. | typed values + instants |
| measurement result → the renderer | Paths are the one string class that crosses into rendering, and they are rendered as data within the existing row grammar. | repository-relative paths |
| model state → `recap --json` | The serialized artifact must remain a pure planning read (D-13). This boundary is crossed by types rather than by discipline. | published model (measured state never handed to it) |
| model state → frame | The renderer reads stored strings, performs no arithmetic on untrusted input and no clock read; the boundary is a pure function. | stored strings |
| configuration → the key ladder | The configuration decides which bindings exist, so the ladder is derived rather than guarded — a key that could run nothing cannot be pressed. | KeyMap |
| the model's phase/plan inventories → the recap's slice indices | Two lookups feed one index expression; the inventories are rebuilt on every planning refresh, so the expression's safety is a property of the code between the lookups. | slice index |
| the recap body → the viewport and the row arithmetic | Added statement rows must not break a body whose height and cursor arithmetic was fixed in 05-05/05-06. | row kinds, cursor ids |
| test fixtures → the checked-in tree | The soak builds repositories and worktrees; those must live outside the tree under test, or the round would be measuring the soak's own litter. | temp paths |
| the tool → the host over time | Every long-lived resource this phase added crosses here: watcher descriptors, the batch child and its pipes, the run's process group. The soak is the only control that observes this boundary. | goroutines, fds |
| the tool → the repository and the planning directory | A write would break the read-only invariant. The round asserts it by digest rather than by inspection. | write footprint |
| module proxy → `go.mod`/`go.sum` | The one network fetch of the phase. Its inputs are a version string and a checksum database's answer. | module version, checksums |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-05-01 | Tampering | 05-01 `internal/git/status.go` traversal | medium | mitigate | Root is a resolved absolute path passed positionally to `runGitIn`, never concatenated into a shell string; no user-supplied argument reaches the traversal | closed |
| T-05-02 | Information disclosure | 05-01 counts → frame | low | accept | Counts are integers rendered through `fmt.Sprintf` into the existing row grammar; no subprocess output is interpolated | closed (accepted) |
| T-05-03 | Denial of service | 05-01 porcelain parse | low | accept | Stream bounded by the number of changed paths; single-pass parse with no whole-tree buffering | closed (accepted) |
| T-05-04 | Elevation of privilege | 05-01 `runGitIn` environment | medium | mitigate | `gitEnv()` sets `GIT_TERMINAL_PROMPT=0`, `GIT_PAGER=cat`, `GIT_OPTIONAL_LOCKS=0` (`internal/git/log.go`) — no credential prompt, no pager outliving the process | closed |
| T-05-05 | Repudiation | 05-01 `GitState.MeasuredAt` | medium | mitigate | `MeasuredAt` is a field of the value by construction (`internal/measured/model.go:43`); no rendering path can produce a count without it | closed |
| T-05-SC | Tampering | 05-01 package installs | high | mitigate | No package installed; no `go get` in the plan | closed |
| T-05-06 | Tampering | 05-02 blob framing | high | mitigate | Content is length-delimited and read by exact byte count; the header is parsed from a delimited record and content is never scanned for structure. `TestBlobBatch` pins it | closed |
| T-05-07 | Denial of service | 05-02 traversal lifetime | medium | mitigate | Both traversals take the caller's `context.Context`; `BlobBatch.Close` bounds its wait on the same context | closed |
| T-05-08 | Tampering | 05-02 gocloc fetch | high | mitigate | The single fetch was gated on the RESEARCH package-legitimacy audit, pinned to the audited version, followed by a `GOPROXY=off` build check | closed |
| T-05-09 | Information disclosure | 05-02 batch object resolution | low | mitigate | Object ids come only from the commit's own tree walk; the batch process runs with `cmd.Dir` set to the repository | closed |
| T-05-10 | Elevation of privilege | 05-02 `startGitIn` seam | medium | mitigate | The seam is defined once and applies `gitEnv()` identically (`GIT_OPTIONAL_LOCKS=0`, `GIT_PAGER=cat`, `GIT_TERMINAL_PROMPT=0`) | closed |
| T-05-SC | Tampering | 05-02 package installs | high | mitigate | Fetched at the pinned audited version, not a range; `go mod tidy` produced the checksums | closed |
| T-05-11 | Elevation of privilege | 05-03 `Runner.Run` command construction | critical | mitigate | Argv list with no shell — `exec.CommandContext` in `internal/measured/runner.go`; `grep -c 'sh -c\|/bin/sh'` is 0. No argument is interpolated from another configuration value and no default command exists | closed |
| T-05-12 | Elevation of privilege | 05-03 a run triggered without the user's intent | high | mitigate | The runner has no scheduler; zero `time.Tick`/`time.NewTicker`/`time.AfterFunc` in non-test `internal/tui` | closed |
| T-05-13 | Denial of service | 05-03 a command that never exits | high | mitigate | Timeout enforced by the runtime; child placed in its own process group (`Setpgid`) and cancelled by `syscall.Kill(-pid, SIGKILL)`; `groupWaitDelay` bounds the reaping. Context cancelled in the model's `Close()` | closed |
| T-05-14 | Denial of service | 05-03 unbounded output | medium | mitigate | `RetainedErrorLines = 200` (`internal/measured/classify.go:19`) bounds the retained head, one line's length is capped by a second named constant, and raw output no rule accepted is never accumulated | closed |
| T-05-15 | Tampering / Information disclosure | 05-03 escape sequences in command output | high | mitigate | Captured output passes through `internal/log.Sanitize` inside the runner — the parse boundary — before the classifier sees it and before any renderer could (`runner.go:358`) | closed |
| T-05-16 | Tampering | 05-03 user-supplied classification pattern | medium | mitigate | Compiled with the non-panicking constructor — `regexp.Compile` (`classify.go:112`); `regexp.MustCompile` count in non-test `internal/measured` is 0 | closed |
| T-05-17 | Information disclosure | 05-03 reading a configuration outside the repository | low | mitigate | `Load` resolves the path against the root and refuses a symlink (`Lstat`, `config.go:155`) or a path escaping the root; `ConfigFileName` is a constant with no glob or include | closed |
| T-05-18 | Repudiation | 05-03 a count the user cannot attribute | medium | mitigate | The classification method travels with the count in one value, and `DroppedErrors` travels with the retained head; neither is recomputed in the renderer | closed |
| T-05-SC | Tampering | 05-03 package installs | high | mitigate | Only stdlib and the YAML library already in `go.mod`; no second YAML dependency | closed |
| T-05-19 | Denial of service | 05-04 language resolution panic | high | mitigate | Resolution checked before the counter is called; the options value is constructed once and never nil, both with comments naming the documented panic | closed |
| T-05-20 | Denial of service | 05-04 silent truncation | medium | mitigate | The blob's declared length is compared against what was counted and the path is recorded as partial rather than silently absorbed (`Unresolved`/partial lists, `loc.go:88-96`) | closed |
| T-05-21 | Denial of service | 05-04 unbounded walk | medium | mitigate | The walk streams, only files the exclusion chain admits cost a read, and the operation takes the caller's context — 05-05 runs it off the UI thread behind that context | closed |
| T-05-22 | Tampering | 05-04 invisible filtering | medium | mitigate | `LOCResult.Excluded` names every file the chain kept out *with the rule that kept it* (`loc.go:88-90`); the result also names every file it could not account for | closed |
| T-05-23 | Information disclosure | 05-04 paths in the frame | low | accept | Paths are repository-relative names from a NUL-framed listing, rendered inside the existing row grammar; no escape sequence can survive being a path in a git tree | closed (accepted) |
| T-05-24 | Repudiation | 05-04 a total without its material | high | mitigate | `LOCResult` carries the excluded, unresolved, failed and partial lists plus `Commit` (`loc.go:106`); the rendering layer cannot produce a total without holding them | closed |
| T-05-SC | Tampering | 05-04 package installs | high | mitigate | Consumes the version 05-02 fetched; no `go get`, no `go mod tidy`, no new import | closed |
| T-05-25 | Spoofing | 05-05 measured vs derived figures | high | mitigate | Each measured line carries a marker that survives monochrome rendering (`counted`, `recap.go:1489`); the test asserts it is present on measured and absent on derived lines | closed |
| T-05-26 | Repudiation | 05-05 stale figures | high | mitigate | Every measured value carries its instant; ages are computed in the label refresh from those instants; a value past its validity is marked | closed |
| T-05-27 | Denial of service | 05-05 measurement blocking a frame | high | mitigate | Measurement runs as a `tea.Cmd` (`measuredstate.go:493`) and is delivered as a message; `TestMeasuredNeverBlocksUpdate` asserts the command is returned before the seam is called | closed |
| T-05-28 | Information disclosure | 05-05 measured state leaking into `--json` | medium | mitigate | The measured state lives on the TUI model in a package the serializers are never handed — `grep 'internal/measured' internal/render/*.go internal/gsd/*.go` is 0; `TestRecapJSONDivergence` asserts byte-identity | closed |
| T-05-29 | Tampering | 05-05 strings crossing into rendering | low | accept | Only repository-relative paths cross, and they already crossed 05-02's framing and 05-04's lists, rendered inside the existing row grammar | closed (accepted) |
| T-05-SC | Tampering | 05-05 package installs | high | mitigate | No package installed | closed |
| T-05-30 | Elevation of privilege | 05-06 a run key reachable without a key press | critical | mitigate | Exactly one call site reaches the runner (`measuredstate.go:365`), in the message branch a key press produces; no scheduler exists in the package | closed |
| T-05-31 | Spoofing | 05-06 a binding that does nothing | high | mitigate | The ladder is a pure function of a `KeyMap` built from the configuration, so the binding's presence and the command's presence cannot disagree | closed |
| T-05-32 | Repudiation | 05-06 a count without its method | high | mitigate | The measured line renders the classification's own method value, read from the classification rather than recomposed | closed |
| T-05-33 | Information disclosure | 05-06 undisclosed command execution | high | mitigate | The disclosure is in the overlay the user already uses to learn keys, present exactly when a configuration is loaded, plus `README.md` | closed |
| T-05-34 | Denial of service | 05-06 a run outliving the model | medium | mitigate | The run's context derives from the model's lifetime context and is cancelled in `Close()`; the process-group discipline (05-03) makes cancellation complete | closed |
| T-05-35 | Tampering | 05-06 the page re-sanitizing | low | accept | The runner sanitized at the parse boundary and the page never sanitizes again (asserted by a gate); no second parse exists on the path from capture to display | closed (accepted) |
| T-05-36 | Repudiation | 05-06 a held figure presented as current | high | mitigate | The result carries the HEAD it was taken at; a commit or checkout flips the marker through the label refresh rather than silently re-labelling | closed |
| T-05-SC | Tampering | 05-06 package installs | high | mitigate | No package installed | closed |
| T-05-36 | Denial of service | 05-07 descriptor/goroutine accumulation | high | mitigate | The soak measures goroutines and descriptors after four repeated stressors and asserts a return to a settled baseline; the runner's package test measures accumulation separately | closed |
| T-05-37 | Denial of service | 05-07 orphaned process after quit | high | mitigate | The group kill is asserted per-run by 05-03; this plan adds accumulation, the stubborn-child case, and an end-to-end check that quitting mid-run orphans nothing | closed |
| T-05-38 | Repudiation | 05-07 a dead watcher that still looks alive | high | mitigate | The soak's final step asserts a further change still reaches the model — without it a dead watcher would pass every count assertion | closed |
| T-05-39 | Tampering | 05-07 the traversals mutating the repository | high | mitigate | The read-only round is extended to the new traversals and a command run, asserting by re-measured digests and lock-file absence rather than by inspection | closed |
| T-05-40 | Tampering | 05-07 fixtures polluting the tree under test | medium | mitigate | Fixtures are built in temporary directories outside the repository under test; the digest comparison would catch a soak's own write | closed |
| T-05-SC | Tampering | 05-07 package installs | high | mitigate | No package installed; stdlib and the existing harness only | closed |
| T-05-41 | Information disclosure | 05-08 loader message reaching the frame | medium | mitigate | The statement is a fixed literal; `m.measured.configErr` is read only for whether it is non-nil. `grep -v '^//' internal/tui/recap.go \| grep -c '\.Error()'` is 0 | closed |
| T-05-42 | Information disclosure | 05-08 traversal error reaching the rows | medium | mitigate | Same discipline on the two rows: the failure is a literal, the error value is read for presence only — no repository path or subprocess stderr lands in the frame | closed |
| T-05-43 | Repudiation | 05-08 a feature key that appears to exist and does nothing | high | mitigate | The defect this plan repaired: a refused configuration now states itself in one fixed line naming the file and the remedy | closed |
| T-05-44 | Denial of service | 05-08 statement rows breaking frame arithmetic | medium | mitigate | The statement is prepended in `recapBody` and the failure clause appended to an existing row, so the cursor and selectable-id arithmetic keep seeing the same row kinds | closed |
| T-05-SC | Tampering | 05-08 package installs | high | mitigate | No `go get`, no `go mod tidy`, no new import — work is entirely inside `internal/tui` against the stdlib and the pinned Charm modules | closed |
| T-05-45 | Tampering | 05-09 an entry matching more than it names | high | mitigate | The file reading anchors its leading components at the file's own directory and compares the basename exactly (`anchors`, `splitComponents`, `exclude.go:268/422`); a bare `*` and a trailing-slash entry have no file reading | closed |
| T-05-46 | Repudiation | 05-09 an unattributable exclusion | medium | mitigate | The reported rule is the user's own spelling, carried on `LOCResult.Excluded` for every path the chain kept out — machinery 05-04 built and this plan does not change | closed |
| T-05-47 | Tampering | 05-09 an entry that measures nothing | high | mitigate | `exclude: ["*"]` is the case: the degenerate-entry guard (`reduceEntry`, `exclude.go:334`) drops it rather than letting an empty-suffix match exclude every file | closed |
| T-05-48 | Denial of service | 05-09 exclusion cost | low | accept | Every reduction happens once at construction and matching is component comparison over a path the walk already holds — no glob engine, no backtracking, no per-file allocation | closed (accepted) |
| T-05-SC | Tampering | 05-09 package installs | high | mitigate | No `go get`, no `go mod tidy`, no new import — `strings` and existing package types only | closed |
| T-05-49 | Spoofing | 05-10 a caller's cancellation reported as the bound | medium | mitigate | The cause decides which arm fires: `context.WithTimeoutCause` + `context.Cause` (`runner.go:44/303`), and only the run's own sentinel may set `TimedOut`. The arms return different values | closed |
| T-05-50 | Denial of service | 05-10 a shortened line read as a whole one | medium | mitigate | The page states the count and the bound — `TruncatedLines` reaches `buildPageTruncation` (`buildpage.go:77-78`); the cap remains and the count remains | closed |
| T-05-51 | Denial of service | 05-10 an unguarded slice index | low | mitigate | The repair removes the index whose safety rested on the absence of intervening code and resolves the phase lookup once | closed |
| T-05-52 | Tampering | 05-10 truncation hidden from the reader | medium | mitigate | `TruncatedLines` is populated by the reader and reaches the page holding the run's evidence; the count is the run's own, never recomputed from the retained lines | closed |
| T-05-SC | Tampering | 05-10 package installs | high | mitigate | No `go get`; `context.WithTimeoutCause`/`context.Cause` are stdlib | closed |
| T-05-53 | Tampering | 05-11 golden regeneration | high | mitigate | Canary digests on the four band-free recap goldens and the TestRecapKPIRules digest table (`recap_test.go:1352-1383`, `:2549-2577`) | closed |
| T-05-54 | Information disclosure | 05-11 styling primitives | medium | mitigate | `box_test.go` strip parity (`:110-130`) and zero-ESC (`:155-163`); `TestGoldenColourOverlay`; frame-level zero-ESC checks | closed |
| T-05-55 | Denial of service | 05-11 card overflow | medium | mitigate | `assertKPIFrameFits` at 80/45/30 with per-row and card-width checks (`recap_test.go:3765-3794`); `padCells`/`WrapLine` clamp (`box.go`) | closed |
| T-05-56 | Tampering | 05-11 card grammar vs reach | low | mitigate | `walkKeepsRowsInFrame` asserts every selectable id enters the frame at 45x24 and 80x24; run-selectability rule held in `measuredRunLine` (`recap.go:1798-1810`) | closed |
| T-05-SC | Tampering | 05-11 package installs | high | mitigate | `go.mod`/`go.sum` untouched across the plan (diff `1d8470c~1..HEAD` empty); no install task ran | closed |
| T-05-57 | Tampering | 05-12 join | high | mitigate | Wrap-before-join (`columns.go:143-145`); per-row width, one-wrapped-row and band-alignment gates (`TestJoinedFrameIntegrity`, `TestRecapFoldBoundary`); boundary gate at the shared constant | closed |
| T-05-58 | Information disclosure | 05-12 SGR vs cells | medium | mitigate | ANSI-aware measurement (`ansi.StringWidth`) throughout `columns.go`; full-frame strip parity and unpainted-gap check at 80x24 (`recap_test.go:1224-1267`) | closed |
| T-05-59 | Denial of service | 05-12 narrow pane | medium | mitigate | Threshold gate renders at 60 and 59 (`recap_test.go:1402-1450`); `columnWidths` stacks below 60 by construction (`columns_test.go:239-244`); 30x10 no-fold assertion | closed |
| T-05-60 | Tampering | 05-12 threshold drift | low | mitigate | One constant `twoColumnWidth` (`view.go:83`) governs `helpBody` and the recap root; no other 60-literal boundary exists | closed |

*Status: open · closed · closed (accepted) — documented in the Accepted Risks Log below, and therefore not resurfacing in future audit runs*
*Severity: critical > high > medium > low — only open threats at or above `workflow.security_block_on` (`high`) count toward `threats_open`*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

**Register defect (recorded, non-blocking):** `T-05-36` is assigned twice — to 05-06 (Repudiation, a held figure presented as current) and to 05-07 (Denial of service, descriptor/goroutine accumulation). Both mitigations exist and both are verified closed; the collision is a numbering defect in the plan-time registers, not a coverage gap. Future phases should allocate threat IDs from a single per-phase counter.

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-05-01 | T-05-02 | Counts are integers formatted into a fixed row grammar; no subprocess output is interpolated into the frame, so no escape sequence can reach the terminal by this route | Laurent | 2026-09-15 |
| AR-05-02 | T-05-03 | The porcelain stream is bounded by the number of changed paths and parsed single-pass; a repository large enough to matter would show up as latency, not as a memory failure | Laurent | 2026-09-15 |
| AR-05-03 | T-05-23 | Paths are repository-relative names from a NUL-framed listing rendered as data; no escape sequence can survive being a path in a git tree | Laurent | 2026-09-15 |
| AR-05-04 | T-05-29 | Only repository-relative paths cross into rendering, and they already crossed 05-02's framing and 05-04's lists | Laurent | 2026-09-15 |
| AR-05-05 | T-05-35 | Sanitization happens once at the parse boundary and the page is a display surface, not a second parse boundary; re-sanitizing would remove the tool's own SGR styling | Laurent | 2026-09-15 |
| AR-05-06 | T-05-48 | Exclusion reduction happens once at construction; matching is component comparison with no glob engine, no backtracking and no per-file allocation | Laurent | 2026-09-15 |

*Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-09-15 | 64 | 64 | 0 | gsd-secure-phase (verification audit, ASVS L1) |
| 2026-09-15 | 74 | 74 | 0 | gsd-secure-phase (verification audit, ASVS L1, gap-closure plans 05-11/05-12) |

**Method.** State B — no SECURITY.md existed; the register was built from the ten PLAN files'
`<threat_model>` blocks (all ten authored one, so `register_authored_at_plan_time: true`) plus
SUMMARY threat flags (none raised). Each `mitigate` threat's named mechanism was verified by
grep against the shipped implementation; each `accept` threat's rationale was confirmed present
in its plan and is documented in the Accepted Risks Log above. At ASVS L1 with 0 open threats,
the L1 grep-depth classification is the terminal verification per the short-circuit rule — no
auditor dispatch was required. Corroborating evidence: the full test suite (including
`TestRunnerTimeoutKillsGroup`, `TestRunnerNoOrphanOnClose`, `TestBlobBatch`, `TestSoakLeakFree`,
`TestRecapJSONDivergence` and the extended `TestReadOnly` round) ran green after both
gap-closure waves.

**Method (05-11/05-12 addendum).** Both UAT gap-closure plans carry `<threat_model>` blocks
(register size delta: +10 rows, total 74). Each `mitigate` mechanism was verified by grep
against the shipped code cited in the register above. ASVS L1 at presence/placement depth.
Corroborating evidence: `go test ./internal/render/ ./internal/tui/ -count=1` green after both
plans, plus the full tree and integration package reported green by each plan's own run.
Nine of the ten new threats are medium/low severity (below the `high` blocking class);
T-05-53, T-05-57 and both T-05-SC rows are high and all are closed. No SUMMARY raised a
threat flag. One cosmetic deviation recorded: T-05-58's plan names `lipgloss.Width`; the
implementation measures with `ansi.StringWidth` — the same ANSI-aware ladder lipgloss wraps,
so the property (SGR bytes are never counted as cells) holds.

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-09-15
