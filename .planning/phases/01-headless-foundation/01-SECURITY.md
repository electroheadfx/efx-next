---
phase: "01"
slug: "headless-foundation"
status: verified
threats_open: 0
asvs_level: 1
created: "2026-09-13"
---

# Phase 01 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.

This phase is a strictly read-only, single-user local CLI. It has no authentication, no network surface, and no privilege boundary to cross: its security posture is that the tool cannot be made to write to the repository, cannot be made to give up filesystem paths outside the git directory it was pointed at, and cannot be made to emit attacker-controlled bytes to the terminal.

Register authored at plan time (all five plans carry a `<threat_model>` block), verified at ASVS level 1 (grep-depth control presence) with independent behavioural evidence from the phase verification. Because `threats_open: 0`, `register_authored_at_plan_time: true` and `asvs_level == 1`, the deep auditor pass was correctly short-circuited per the secure-phase workflow; the evidence cited below was re-derived directly from the implementation during this audit.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| git stdout → parser | Everything git returns is untrusted: commit subjects, author names and emails, decoded `%D` ref names, the graph prefix. Ref names bypass `check-ref-format` when written by a tool, and `;`/`$(whoami)` are accepted by git even when it does validate. | Untrusted repository content |
| CLI argv → git argv | `--limit`/`--skip` cross from user input into a subprocess argv. | User-controlled integers |
| our process → `.git` | Every git invocation is a potential write site unless the child environment suppresses optional locks. | Filesystem mutation risk |
| sanitized model → terminal | The presenter is the only code path emitting bytes to stdout; it emits both data and SGR. | Sanitized content + styling |
| kernel events → watch loop | kqueue delivers an untrusted, unordered event burst; a missing or dropped watch is indistinguishable from "nothing happened" without an explicit invariant. | Filesystem event names |
| `git rev-parse` path → watch registration | Watch roots derive from git-reported paths, never from ref data; with a linked worktree a second root (the common dir) may be an ancestor or be steered by the user's own `GIT_DIR`/`GIT_COMMON_DIR`. | Filesystem paths |
| repository-derived paths → forbidden directories | Namespace descent and `Create`-event extension must never enter `objects/`, `hooks/`, `info/`, `worktrees/` under any root, in any `..`-laden spelling. | Filesystem paths |
| watcher state → published stream | A degraded or dead watch set that is not announced is indistinguishable from a healthy idle repository. | Liveness signal |
| build → distributed artifact | A cgo or external-binary dependency is invisible in a normal build and only appears when the binary runs elsewhere. | Build provenance |
| dependency fetch → binary | Module fetch is a supply-chain boundary. | Third-party code |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-01-01 | Tampering / Information disclosure | `internal/log/sanitize.go`, parse boundary → both presenters | high | mitigate | Strict rune allowlist at model construction, not at render: `Sanitize()` applied to subject, author name, author email and every decoded ref name at `internal/log/parse.go:73–75`, plus raccord lines and graph prefixes. | closed |
| T-01-02 | Tampering | `internal/log/parse.go` → stdout | high | mitigate | `internal/git/format.go` contains zero `%C(` placeholders (verified: 0 occurrences), so git emits no escape byte derived from commit data. Exactly one code path writes to stdout and it is ours. | closed |
| T-01-03 | Tampering | `internal/git/format.go` argv construction | high | mitigate | `--limit`/`--skip` are parsed by `flag.Int` (`cmd/efx-next/main.go:56–57`) and range-checked at `:69` before any argv exists; `--max-count=` is built via `strconv.Itoa` at `internal/git/format.go:46`. Command names come from literals (`log`, `rev-parse`, `for-each-ref`) — zero `sh -c`/`bash -c` occurrences repo-wide. | closed |
| T-01-04 | Tampering | every `exec.Command` in `internal/git` | high | mitigate | One shared child environment at `internal/git/log.go:26–28`: `GIT_OPTIONAL_LOCKS=0`, `GIT_PAGER=cat`, `GIT_TERMINAL_PROMPT=0`. A single `exec.CommandContext` call site; only read subcommands exist in the codebase. | closed |
| T-01-05 | Spoofing / Information disclosure | OSC 8 hyperlink and OSC 52 clipboard sequences in commit data | high | mitigate | Both families begin with ESC and are removed by the same allowlist. Phase 1 emits no OSC sequence of its own — 0 OSC literals in non-test code — so no legitimate OSC exists to be confused with an injected one. | closed |
| T-01-06 | Denial of service | Unbounded extraction against a very large history | medium | mitigate | Every extraction carries `--max-count=(skip+limit)`; the extraction budget is always `*skip+*limit` at `cmd/efx-next/main.go:121` and memory is bounded by the window. Full history is never loaded. | closed |
| T-01-07 | Information disclosure | User git config injecting output into parsed stdout | low | mitigate | `--no-pager` (git-wide, positioned before the subcommand) and `--no-show-signature` at `internal/git/format.go:40,42`; every formatting decision supplied explicitly via argv. | closed |
| T-01-SC | Tampering | Go module fetch (`golang.org/x/term@v0.31.0`) | high | mitigate | `go.mod` direct requirements are exactly `github.com/fsnotify/fsnotify v1.10.1` and `golang.org/x/term v0.31.0`, with `golang.org/x/sys v0.32.0` indirect. Versions pinned exactly; default `GOSUMDB` verification retained. | closed |
| T-02-01 | Tampering | `internal/watch/watchset.go` path construction | high | mitigate | Watch paths derive only from `git rev-parse` output plus fixed literals; ref names are displayed only and never used as path components. Pinned by `TestBuildNeverReturnsForbiddenOrOutsidePaths` and `TestWatchListContainsOnlyDirectories`. | closed |
| T-02-02 | Denial of service | fd exhaustion from watch registration | high | mitigate | `forbiddenWatchDirs = {objects, hooks, info, worktrees}` (`watchset.go:25`) keeps the one-descriptor-per-loose-object bomb unreachable; `ProjectedDescriptors` records the projected cost at build time (`watchset.go:140,257`); `EMFILE`/`ENOSPC` map to the typed `ErrDescriptorBudget` (`watch.go:30,280–281`). Pinned by `TestClassifyAddErrorFlagsDescriptorExhaustion`. | closed |
| T-02-03 | Denial of service | Event storm on a rebase- or reflog-heavy workload | medium | mitigate | Debounce coalescing collapses the burst; a buffered watcher absorbs it; overflow is classified by `IsOverflow` (`watch.go:275`) and treated as refresh-now at `internal/follow/follow.go:176`. | closed |
| T-02-04 | Denial of service | Silent watcher death presenting a frozen view as live | high | mitigate | `WatchList()` compared against the expected set, `Remove`/`Rename` naming a registered directory triggers `ReAdd` (`follow.go:385`), the `Errors` channel is drained every iteration, and every failure path joins `ErrWatcherDeath` (`follow.go:160,168,242,386,389`) producing stderr, a final NDJSON error object and a non-zero exit. Pinned by `TestHealthDetectsLostWatchAndReAddRestoresIt` and `TestFollowWatcherDeathIsLoud`. | closed |
| T-02-05 | Tampering | Repository mutation via watch registration | high | mitigate | fsnotify registration is read-only and touches no ref file. The only git subcommands invoked anywhere are `rev-parse`, `for-each-ref` and `log` — all read-only. | closed |
| T-02-06 | Information disclosure | Terminal escape bytes reaching the terminal through the repaint path | medium | mitigate | The TTY repaint renders the same sanitized model through `internal/render/text.go`; the follow loop adds no new stdout writer and no raw git bytes, so it inherits the parse-boundary guarantee. | closed |
| T-02-SC | Tampering | fsnotify v1.10.1 module fetch | high | mitigate | Covered by the RESEARCH package-legitimacy audit (verdict OK); pinned exactly in `go.mod`; no module beyond the audited set was added. | closed |
| T-03-01 | Tampering / Information disclosure | Escape injection through either presenter | high | mitigate | Adversarial matrix driven end-to-end against a repository whose commit subject and branch name carry CSI, OSC title, OSC 52, OSC 8, TAB and C1 bytes, asserting no rune below 0x20, no 0x7F and no C1 in stdout for `--json`, `--color=never` and `--color=always`. Shared assertion helpers (`assertInert`, `assertNoControlByteExceptNewline`, `assertNoC0Byte` — 5 + 7 call sites) make a new case impossible to add without the check. Pinned by `TestHostileRepositoryContentStaysInert`. | closed |
| T-03-02 | Tampering | Repository mutation escaping the read-only invariant | high | mitigate | State-based proof, attributed per path: after each one-shot run walk `.git` for `*.lock`, assert `.git/index` mtime unchanged, assert `git status --porcelain` reproduces, assert the recorded `.planning/` digest unchanged; after the follow session assert the quiesced lock walk and the content-based `.planning/` digest. Pinned by `TestReadOnly` (one-shot text, one-shot JSON, follow session). | closed |
| T-03-03 | Tampering | Argument injection through a window flag | medium | mitigate | `--limit >= 1` and `--skip >= 0`, validated on the parsed integer before any git invocation. A `git` shim writing a sentinel file proves no process is spawned for a rejected value (`test/cli_contract_test.go:139–161`) — a structural claim about process creation, stronger than asserting a message. | closed |
| T-03-04 | Elevation / Spoofing | A non-static binary silently acquiring a runtime dependency | medium | mitigate | `CGO_ENABLED=0 go build -trimpath`, silent `go vet ./...`, and the artifact run under `env -i PATH=/usr/bin:/bin HOME=/tmp` — system git and nothing else. Asserted on the built product. | closed |
| T-03-05 | Denial of service | Unbounded memory in an all-capture contract test | low | mitigate | The harness uses bounded deadlines throughout: `nextLine` fails on its deadline and `noLineWithin` uses a bounded quiet timer (`test/harness_test.go:253,262,296,307`); contract tests assert exact rather than open-ended output sizes. | closed |
| T-03-SC | Tampering | Dependency surface growth during the verification pass | medium | mitigate | No module added by the verification plan; the fake `git` is a shell script written by the test itself. `go.mod` asserted to contain no direct requirement beyond the audited two. | closed |
| T-04-01 | Tampering / Elevation of Privilege | `internal/watch` `WatchDir`, `NamespaceDir` | high | mitigate | `NamespaceDir` is the single structural guard: absolute path, Lstat-confirmed real directory (symlinks and files rejected), relative location under a root with no `..` component and a first element in `namespaceRoots`. `WatchDir` re-runs the guard before `Add`. Pinned by `TestNamespaceDirGuard` and `TestWatchDirRefusesNonNamespacePaths`, both asserting a typed `*watch.Error` naming the path. | closed |
| T-04-02 | Denial of Service | `discoverNamespaces` descent | medium | mitigate | `maxNamespaceDepth = 8` (`watchset.go:40`) bounds descent from each namespace root; each admitted directory costs one descriptor and `EMFILE`/`ENOSPC` is `ErrDescriptorBudget` → fatal typed error, never a partially established watch. Truncation appends a diagnostic. Mutations check the guard directly, not a copy (`TestNamespaceDescendantsRespectDepthBound`). | closed |
| T-04-03 | Repudiation | `internal/follow/follow.go` `onEvent` | medium | mitigate | A failed coverage extension returns a typed error from `Run` (`follow.go:242`) which `runFollow` turns into stderr + a final NDJSON `{"error":...}` + exit 1. The follower never continues with a silently narrowed watch set. Pinned by `TestFollowDegradedWatchSetIsVisible` and `TestDiagnosticsAreExposed`. | closed |
| T-04-04 | Information Disclosure | `cmd/efx-next/main.go` diagnostics | low | **accept** | Accepted — see AR-01. | closed |
| T-04-05 | Tampering | `internal/watch` `Register` namespace loop | low | **accept** | Accepted — see AR-02. | closed |
| T-04-SC | Tampering | Dependency installs | high | mitigate | No package installed: the change uses the already-direct fsnotify v1.10.1 and the standard library; `git diff --exit-code go.mod go.sum` empty at plan end. Verified in `go.mod`. | closed |
| T-05-01 | Tampering / Elevation of Privilege | `unsafeWatchPath`, `NamespaceDir`, `discoverNamespaces` | high | mitigate | One containment predicate: a path is admitted only when some root contains it AND the root-relative path has no `..` AND is not under `forbiddenWatchDirs` AND (for namespace admission) its first element is in `namespaceRoots`, with `os.Lstat` confirming a real directory. Only the two roots from `git rev-parse` are exempt, never an event name. Pinned by `TestUnsafeWatchPathRejectsForbiddenAndOutsidePathsUnderNestedRoots` and `TestNamespaceDirGuardUnderTwoRoots`, both asserting exact refusal strings. | closed |
| T-05-02 | Denial of Service | `Build`, `projectDescriptors` | medium | mitigate | A second root adds only fixed literals plus bounded namespace descent; `objects/` stays forbidden under every root, so the loose-object descriptor bomb is unreachable through the new root. `ProjectedDescriptors` covers the union; any `Add` failure is `ErrDescriptorBudget` → fatal, never partial. | closed |
| T-05-03 | Repudiation | `Build`, `runFollow`, `CommonDir` | high | mitigate | An unresolvable or non-directory root is a typed `*watch.Error` naming the path (`Build`) or a mapped `ErrNotARepo` (`CommonDir`), and `runFollow` turns either into stderr + exit 1. `dirs()` folds an empty `CommonDir` (the documented single-root spelling) but never folds a root that failed validation — no code path narrows the watch set to one root. Pinned by `TestBuildRefusesNonDirectoryCommonDir` and `TestCommonDirAbsolutisesTheRelativeAnswer`. | closed |
| T-05-04 | Information Disclosure | `cmd/efx-next/main.go`, `internal/watch` diagnostics | low | **accept** | Accepted — see AR-03. | closed |
| T-05-05 | Tampering | `internal/git/discover.go` `CommonDir` | low | **accept** | Accepted — see AR-04. | closed |
| T-05-SC | Tampering | Dependency installs | high | mitigate | No package installed: already-direct fsnotify v1.10.1, unchanged `golang.org/x/term`, standard library. `go.mod`/`go.sum` unchanged by the plan. | closed |

*Status: open · closed · open — below {block_on} threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above `security_block_on` (high) count toward `threats_open`*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

**Totals:** 33 threats — 29 mitigated (all closed), 4 accepted (all low). Open at or above the `high` block threshold: **0**.

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-01 | T-04-04 | Diagnostics name paths inside the user's own `.git` and are written to stderr only, so the stdout machine contract stays pure. There is no cross-user boundary in a local single-user CLI. | Project owner (config `workflow.security_asvs_level: 1`, `security_block_on: high`) | 2026-09-13 |
| AR-02 | T-04-05 | A namespace directory that vanishes between `ReadDir` and `Add` is skipped; its refs are gone with it, so no coverage is lost. The `Remove`/`Rename` path still re-arms a refresh. | Project owner | 2026-09-13 |
| AR-03 | T-05-04 | Diagnostics and error messages name paths inside the user's own `.git` and go to stderr only; the NDJSON contract stays stdout-only. Residual control: a legitimate worktree layout must produce NO diagnostic, so it cannot become a recurring stderr leak. | Project owner | 2026-09-13 |
| AR-04 | T-05-05 | `--git-common-dir` honours the user's own `GIT_DIR`/`GIT_COMMON_DIR`, exactly as `--absolute-git-dir` already does: git is the declared authority on discovery and the environment is the same user's, so no privilege boundary is crossed. Residual control: whatever root is returned, the T-05-01/T-05-03 guard still bounds what may be watched beneath it. | Project owner | 2026-09-13 |

*Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-09-13 | 33 | 33 | 0 | Claude (orchestrator, ASVS L1 control-presence audit; behavioural evidence cross-checked against `01-VERIFICATION.md`) |
| 2026-09-13 (re-verification) | 33 | 33 | 0 | Claude (orchestrator, ASVS L1 re-audit at grep depth; register re-derived from all five PLAN `<threat_model>` blocks, controls and pinning tests re-confirmed in the implementation; no implementation delta since the prior audit — HEAD `ec61957`) |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-09-13
