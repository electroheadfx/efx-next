# Walking Skeleton — efx-next

**Phase:** 1
**Generated:** 2026-09-12

## Capability Proven End-to-End

> One sentence: the smallest user-visible capability that exercises the full stack.

A developer runs `efx-next log --follow` against a real repository and watches the commit graph refresh, unbidden, the instant `git commit` lands — with nothing in the process polling on a timer.

## Architectural Decisions

| Decision | Choice | Rationale |
|---|---|---|
| Language / toolchain | Go 1.27.1, `go 1.25.8` + `toolchain go1.27.1` in `go.mod` | Single static binary is the maintainability answer to the retired Tauri/Rust predecessor. The toolchain floor is not arbitrary: `glamour` v2.0.1 declares `go 1.25.8` in its own `go.mod`, so any weaker floor breaks `go mod tidy` the moment Phase 2 adds markdown rendering. Pinning it now means Phase 2 never touches the build contract. |
| Process architecture | One binary, `cmd/efx-next/main.go` as the only `package main`, domain logic under `internal/`, subcommands via stdlib `flag` | One `main` keeps the "single self-contained binary" promise (success criterion 4) mechanically checkable. stdlib `flag` over cobra/urfave until the command tree earns a framework — at two subcommands the framework is pure boilerplate. |
| Layering seam | `cmd` (composition + I/O) → `internal/log` (pure domain) → `internal/git` + `internal/watch` (adapters) | The tier boundary is enforced by an import rule, not by convention: `internal/log` must never import `os`, `os/exec`, or `fsnotify` outside tests. That is what makes the bounded-window model, the sanitizer, and the parse boundary unit-testable without a filesystem or a git binary — and it is the seam Phase 2's TUI plugs into unchanged. |
| Data layer | No database. Bounded in-memory window (`[]log.Commit`) over shell-out to the system `git` binary | The data is a repository that is already on disk and already indexed by git. A store would be a cache with a correctness problem. `--max-count = skip + limit` with a replay-from-root tail slice is the whole persistence strategy. |
| Git access | Shell-out to the system `git`, never go-git; every invocation through `exec.CommandContext` with an explicit `[]string` argv | Identical semantics to the user's existing `gitlglive` script and aliases, and it drops an enormous dependency surface. Read-only is enforced by child environment (`GIT_OPTIONAL_LOCKS=0`, `GIT_PAGER=cat`, `GIT_TERMINAL_PROMPT=0`), not by hoping. No shell is ever involved, so an argument can never be re-parsed. |
| Liveness model | fsnotify v1.10.1, one goroutine, directory watches only, ~100 ms debounce, gc-invariant fingerprint gate | Zero timer polling is the core value (the `gitlglive` promise). The debounce timer is *event-armed*, never free-running, so idle CPU is genuinely zero. The fingerprint (`gitdir/HEAD` contents + `git for-each-ref`) is verified byte-identical across `git gc --prune=now`, so packing refs cannot silently kill the watcher. Directories only because kqueue drops a file watch on rename with no error — and git renames on every commit. |
| Output contract | `--json` = single envelope / NDJSON under `--follow`; plain text otherwise; `encoding/json` with `SetEscapeHTML(false)`; empty slice, never `nil` | The headless surface is the product of Phase 1 (reqs CLI-02, CLI-03), so it is specified as a contract with frozen exit codes, not as debug output. `SetEscapeHTML(false)` keeps hostile-but-legal commit text readable while the sanitizer keeps it inert. |
| Sanitization boundary | Strict rune allowlist at the parse boundary (~20 lines, stdlib only) | Untrusted commit messages and branch names reach a terminal. Stripping C0/C1/DEL and mapping TAB to space at the single point where git output becomes typed data means no downstream renderer can ever reintroduce the hole (ROBUST-03). |
| Read-only invariant | No writes to the repository or `.planning/`, asserted by a test that walks `.git` for `*.lock` and checks `.git/index` mtime | This is a product constraint, so it gets an executable proof rather than a promise. |
| Distribution | `CGO_ENABLED=0 go build -trimpath` → one static binary, no runtime dependency beyond system `git` | Verified by running the artifact under `env -i` with a minimal `PATH`. |
| Directory layout | `cmd/efx-next/`, `internal/{git,log,watch,follow,render}/`, `test/` for process-level integration tests | Standard Go layout. `test/` holds the subprocess-level black-box tests precisely because a `test`-package `_test.go` cannot be imported by `internal/` package tests — the split is forced, and it keeps the fast unit suites free of process spawning. |

## Stack Touched in Phase 1

Adapted to a headless CLI/TUI binary: there is no database, no HTTP route, and no UI in Phase 1 by design. The equivalent end-to-end proofs are:

- [x] Project scaffold — `go.mod` at the 1.25.8 floor with `toolchain go1.27.1`, module `github.com/lmarques/efx-next`, `go vet` clean, `go test ./...` the single test entry point
- [x] Real end-to-end entry point — `efx-next log` / `--json` / `--follow` against a genuine repository, driven as a subprocess by `test/cli_contract_test.go`
- [x] Real read path — bounded `git log` window through the replay-from-root slice, the double-read guard, and the typed `log.Commit` model
- [x] Real live path — fsnotify event → debounce → gc-invariant fingerprint → exactly one refresh, proven by counting NDJSON lines emitted per commit in `test/follow_integration_test.go`
- [x] Real external dependency wired — system `git` binary, invoked with the read-only child env; fsnotify v1.10.1, the only external Go module
- [x] Deployment target — `CGO_ENABLED=0 go build -trimpath` produces a static binary that runs under `env -i` (no shell, no user config, no cgo)
- [x] Security boundary exercised — hostile commit messages and branch names (CSI, OSC 4/8/52, TAB, DEL, C1, graph corruption) run through the real binary and prove inert on every output path
- [x] Read-only invariant proven — `.git` walked for lock files, `.git/index` mtime unchanged after every run

## Out of Scope (Deferred to Later Slices)

> Anything that is *not* in the skeleton. Be explicit — this list prevents future phases from re-litigating Phase 1's minimalism.

**Deliberately deferred to Phase 2 (Live Log View):**
- Any TUI: bubbletea, lipgloss, bubbles, glamour, chroma enter the binary in Phase 2, not before
- Interactive navigation (single steps, page jumps, `g`/`G`, return-to-HEAD), horizontal panning, search/filter, commit selection, OSC 52 copy
- The "N new commits" counter and relative-timestamp freshness without a git event
- Terminal restoration on quit/crash (CLI-01)

**Deliberately deferred to Phases 3–5:**
- The `.planning/` parser and `efx-next recap --json` (Phase 3)
- The recap dashboard, wave/phase/plan drill-down, artifact-derived KPIs (Phase 4)
- Lines-of-code, git-state and on-demand build/test KPIs (Phase 5)
- The end-to-end soak and leak guarantees (ROBUST-02, Phase 5)

**Explicitly out of scope for v1, in any phase:**
- Word-wrap in the log view — horizontal scroll is the answer, and wrapping is in the Out of Scope table in `REQUIREMENTS.md`
- Timer polling as a "safety net" — forbidden at every phase; watcher health is made visible and manual refresh is the escape hatch
- Mouse capture — it would break herdr drag-select-to-copy
- go-git, and any write to the repository or `.planning/`
- FSEvents — the cgo dependency is refused; kqueue through fsnotify is sufficient and the question is settled by the watch-set design (required `<gitdir>`, `<gitdir>/refs`, `<gitdir>/refs/heads`; optional `refs/tags`, `refs/remotes`, `logs`), never by polling

## Subsequent Slice Plan

Each later phase adds one vertical slice on top of this skeleton without altering its architectural decisions:

- **Phase 2: Live Log View** — the bubbletea TUI over the *unchanged* `internal/log` + `internal/watch` pipeline: keyboard navigation, narrow-pane horizontal panning with pinned graph, search, OSC 52 copy, terminal restoration. Adds the presentation stack; touches no Phase 1 decision.
- **Phase 3: GSD Parser (Headless)** — a second domain package (`internal/gsd` or equivalent) parsed tolerantly against real `.planning/` trees, exposed as `efx-next recap --json`, with the same sanitize-at-the-boundary rule and the same read-only invariant this skeleton established.
- **Phase 4: Recap Dashboard & Derived KPIs** — the TUI recap view over Phase 3's model, reusing Phase 1's watcher for a second watched root (`.planning/`) and Phase 2's viewport/navigation conventions.
- **Phase 5: Measured KPIs & Hardening** — LOC, git state, and the on-demand build/test command, plus the long-running soak that closes ROBUST-02 on the process lifecycle built in Phases 1–2.

**Invariant across all slices:** the four cross-phase guardrails in `ROADMAP.md` — zero timer polling, watch directories never files, no custom horizontal scroller, and strictly read-only — are properties of this skeleton. Later phases extend them; they never renegotiate them.
