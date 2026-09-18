# Phase 1: Headless Foundation - Research

**Researched:** 2026-09-12
**Domain:** Event-driven git repository observation in Go (shell-out git + fsnotify on macOS/kqueue), bounded commit-graph extraction, untrusted-content sanitization
**Confidence:** HIGH on the mechanisms (all load-bearing claims were re-derived from first-party source, man pages, or a live 30 s kqueue spike run this session); MEDIUM on tuning constants (debounce window, fd budget) which are judgment calls.

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions (copied verbatim from CONTEXT.md)

#### Already locked upstream (do not re-litigate)
- Zero timer polling, ever; redraws only on filesystem events.
- Watch directories, never files (kqueue silently drops file watches on rename); watch `.git` internals only — never the working tree.
- Strictly read-only: no writes to the repository; every git invocation sets `GIT_OPTIONAL_LOCKS=0`.
- Git access is a shell-out to the system `git` binary — identical semantics to the user's aliases and gitlglive; no go-git.
- Untrusted content (commit messages, branch names) is sanitized at parse boundaries (ROBUST-03).
- Committing, checking out, or branching must each trigger exactly one refresh within ~1 s; saving a file in the working tree triggers none (ROADMAP success criteria).
- Single self-contained binary; no runtime dependency beyond the system `git` (CLI-03).

#### Graph (source & continuity)
- **D-01:** Graph source of truth = git's own `--graph` ASCII rendering. Each output line is split into `{graph prefix, body}` at ingestion; no lane-computation algorithm in Go. — **Reversibility:** costly — the split model feeds the text renderer, the JSON schema and the Phase 2 pinned-graph view; switching to computed lanes later would touch ingestion, serialization and rendering together.
- **D-02:** Graph continuity beyond the first window is preserved by replay from the root: run `git log --graph -n (offset + window)` and keep the tail slice. Background lanes keep their columns; no horizontal shifting at scroll boundaries. (The paging UI itself stays in Phase 2.)
- **D-03:** Default scope is `--all` (every ref, like lg1/lg2/gitlglive); a restriction flag (current branch only) may come later.

#### Text output format
- **D-04:** `efx-next log` text output is a visual mirror of the user's `lg1` alias: `%h - (%ar) %s - %an %d` with `--graph --abbrev-commit --decorate --all`.
- **D-05:** Colors: auto — ANSI when stdout is a TTY and `NO_COLOR` is unset; plain when piped; overridable with `--color=always|never`. Same logical content either way, so scripts always receive the same structure.

#### JSON contract (`efx-next log --json`)
- **D-06:** Output is an envelope: `{head, count, commits: [...]}` with a schema version field; extensible (watcher state, diagnostics) without breaking consumers. — **Reversibility:** one-way — this is the published machine contract (CLI-02): the user's scripts and agents consume it directly, so a shape change after publication is a breaking migration for them; the schema version field is the documented escape hatch.
- **D-07:** Per-commit fields are rich and stable: full hash, short hash, `parents[]`, decoded `refs[]` (decorations), subject, author `{name, email}`, `authorDate`, `committerDate`, plus the graph prefix and raccord (continuation) lines — a full mirror of the model, so an agent could even redraw the graph from JSON alone. Dates are ISO 8601 strict (`--date=iso-strict`), one field per date. — **Reversibility:** costly — removing or reshaping published fields breaks consumers and touches the model struct, serializer and tests together (additive growth stays cheap).
- **D-08:** Window flags from day one: `--limit N` (default 100) and `--skip M`. The continuous-replay contract already implies offsetting in the model, and headless paging stays testable before the Phase 2 UI.
- **D-09:** Edge cases: empty repository (unborn HEAD) → `--json` prints the envelope with `head: null` and `commits: []`, exit 0; text mode prints nothing, exit 0. Outside a git repository → message on stderr, exit 1.

#### Liveness surface (`--follow`)
- **D-10:** Phase 1 ships `efx-next log --follow`: the only way to verify "commit → exactly one refresh ≤ 1 s" by hand, and a usable pane primitive before the Phase 2 TUI exists.
- **D-11:** Stream shape: in a TTY, full repaint on each change (clear + redraw, gitlglive-style). With `--json --follow`: NDJSON — one envelope object per refresh, pipe-friendly for scripts and agents. Text `--follow` without a TTY → clear error telling the user to use `--json`. — **Reversibility:** costly — the NDJSON event shape is a machine contract consumed by scripts and agents; changing it after publication breaks them.
- **D-12:** Watcher death (fd exhaustion, deleted refs directory, kqueue error) → stderr message + non-zero exit; in NDJSON mode, a final error object before the stream closes. Renaming a watched directory triggers a transparent resubscribe (normal, invisible). No silent degraded mode, no silent infinite retry.

### Claude's Discretion

- No explicit "you decide" was given during discussion. Deliberately left to research/planning, all subject to the decisions above: the exact split-robustness mechanism (e.g. an invisible separator token injected via our own `--format` so the prefix/body split is exact and immune to hostile subjects), fsnotify burst coalescing/debounce mechanics, and execution of the ROADMAP research flags (~30 s `watch --verbose` observation spike, FSEvents fallback question, real `.git/HEAD.lock` create + HEAD rename event sequence).

### Deferred Ideas (OUT OF SCOPE)

None — discussion stayed within phase scope.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| CLI-02 | User can run scriptable subcommands (`efx-next log`, `efx-next recap`) with plain-text and JSON output usable outside a TTY | Envelope + schema-version shape settled (D-06); TTY detection mechanism resolved (x/term `IsTerminal`, or stdlib `ModeCharDevice` fallback); `--no-pager` + `GIT_OPTIONAL_LOCKS=0` child-env recipe verified; exit-code contract for outside-a-repo verified (git exit 128 → our exit 1) |
| CLI-03 | Tool ships as a single self-contained binary with no runtime dependency beyond the system `git` | Exactly one external Go module needed in this phase (`fsnotify` v1.10.1, pure Go, no cgo); no `fswatch`/cgo FSEvents; git resolved via `exec.LookPath` with a clear error |
| LOG-01 | Log renders the commit graph from a bounded first window (never loads full history) | `git log --graph --all --max-count=N` measured at 20 ms for N=100; sentinel-token split mechanism verified against real branchy/merge output; raccord lines identified as token-less lines; `tformat:` trailing-newline requirement established |
| LOG-02 | Refreshes within ~1 s of commit/checkout/branch change — zero polling, exactly one redraw per change, ~0 idle CPU | kqueue spike measured 30–55 ms marker→first-event latency; watch set derived from observed events per operation; repo-state fingerprint (gc-invariant, verified) collapses 6–15 raw events into exactly one refresh; debounce mechanics specified |
| ROBUST-03 | Untrusted content is sanitized at parse boundaries — terminal escape/OSC injection neutralized | Hostile commit subject carrying `ESC[31m`, an OSC title sequence, TAB and graph characters passes through git byte-for-byte (observed); sanitize-at-parse (never the rendered line) specified; strict allowlist filter recommended over ANSI-sequence stripping |
| ROBUST-04 | Strictly read-only toward the repository (never creates locks; sets `GIT_OPTIONAL_LOCKS=0`) | Plain `git status` was observed rewriting `.git/index` and creating `index.lock`; `GIT_OPTIONAL_LOCKS=0` suppressed both (measured, mtime unchanged); `git log --graph` verified lock-free; pre-flight/post-run "no lock files, no writes" assertion specified |
</phase_requirements>

## Summary

Phase 1 is a greenfield Go CLI whose entire risk lives in two places: *what exactly to watch* under `.git`, and *when to decide a refresh is warranted*. Both were settled empirically this session by running a faithful kqueue spike (a Python emulation of fsnotify's actual macOS algorithm, driven against real git repositories) plus a second round of format/edge-case spikes. The roadmap's three carried research flags are resolved below with observed data rather than inference.

The single most consequential finding is that **git's raw `.git` event stream is extremely noisy and must never be wired one-event-to-one-refresh**: a single empty commit emits roughly 40 raw kernel events across `.git`, `index`, `objects/`, `refs/heads` and `logs`, and `git gc` emitted ~155. Coalescing by debounce collapses the burst; a **repo-state fingerprint compared before/after** collapses it to exactly one refresh and is what makes success criterion 2 achievable rather than aspirational. The recommended fingerprint (`.git/HEAD` contents + `git for-each-ref --format='%(refname) %(objectname)'`) was verified byte-identical across `git gc --prune=now`, which moves every loose ref into `packed-refs` — so `git gc` correctly produces **zero** refreshes while the watcher survives, exactly as success criterion 3 demands.

Three corroborating discoveries change the shape of the plan. First, **git's own `--skip` corrupts `--graph` lane prefixes** (demonstrated: `| * t5` becomes `* t5` when the preceding commits are skipped), which makes D-02's replay-from-root-plus-tail-slice not a preference but a correctness requirement, and means `--skip` must never be delegated to git. Second, **a watch set limited to `.git` + `refs/heads` is blind to tags and remotes** — `git tag v0.0.1` produced literally zero events — so D-03's `--all` scope requires `refs/tags` and `refs/remotes` in the watch set. Third, **fsnotify's macOS backend opens one file descriptor per file inside every directory you add** (measured: 301 fds for a directory holding 300 tags), which bounds the watch set and rules out ever watching `.git/objects`.

For the `--format` split mechanism (Claude's Discretion), a **per-run random sentinel token injected via our own `tformat:` string** is verified to work exactly as hoped: git emits the graph prefix, then the token, then the fields; raccord lines carry no token at all and are trivially identified; and splitting on the *first* token occurrence is immune to a hostile subject that contains the token itself. The companion decision, also verified, is that **no git-produced colored text may ever reach the terminal** — git passes `ESC`, OSC and TAB through raw from commit messages, so the text renderer must be reconstructed from sanitized model fields and styled in Go.

**Primary recommendation:** one external dependency (`fsnotify` v1.10.1), a bounded directory-only watch set, a debounced gc-invariant fingerprint as the refresh gate, `tformat:` + random sentinel for ingestion, and sanitize-at-parse with a strict rune allowlist.

## Research Flag Resolutions (from ROADMAP.md)

| Flag | Resolution | Evidence |
|------|-----------|----------|
| Run the ~30 s `watch --verbose` observation spike (macOS kqueue event behavior for a real git repository) | **Done — superseded by a stronger spike.** A faithful emulation of fsnotify's kqueue algorithm was driven against real repositories for ~30 s across 9 operations (commit, branch, checkout, worktree save, commit -a, tag, gc, detached checkout, checkout back), producing 516 annotated events. Cross-checked against `fswatch -v -l 0.2` (FSEvents) on the same operations. | Spike artefacts: `/tmp/efx-spike/watch.py`, `/tmp/efx-spike/events.log`, `/tmp/efx-spike/round2.sh` [VERIFIED: run this session] |
| Settle the FSEvents fallback question (contained inside `internal/watch`) | **Settled: there is no viable FSEvents fallback inside the locked constraints.** fsnotify implements FSEvents only via a separate cgo wrapper (`github.com/fsnotify/fsevents`), which CLAUDE.md forbids (breaks the static single-binary target); shelling out to `fswatch`/`entr` is also explicitly forbidden. The kqueue weaknesses are real but are already mitigated by the locked architecture (directory watches + fingerprint + watcher-death visibility). Recommendation: **do not build a fallback**; instead make `internal/watch` report health explicitly (D-12) and document the residual risk. | CLAUDE.md "What NOT to Use" table; [CITED: github.com/fsnotify/fsnotify issue #54/#129 discussions]; independent cross-check: `fswatch 1.22.0` (FSEvents) reported the same logical file set as the kqueue spike |
| Observe the real `.git/HEAD.lock` create + HEAD rename event sequence | **Observed.** Sequence per HEAD rewrite (checkout / checkout --detach / checkout back): `.git` dir `WRITE` → `HEAD.lock` created → `HEAD.lock` `WRITE` → `HEAD.lock` deleted → **old `.git/HEAD` vnode fires `NOTE_DELETE`** → rename → `HEAD` re-created (dir scan) → `.git` dir `WRITE`. The `NOTE_DELETE` on the old HEAD vnode is the mechanism that kills any file watch on `HEAD`. | `/tmp/efx-spike/events.log` lines 151–161 (OP3), 454–462 (OP8), 487–495 (OP9) [VERIFIED: run this session] |

## Summary of the Discretion Calls Research Must Make

| Discretion item | Recommendation | Confidence |
|---|---|---|
| Split-robustness mechanism | Per-run random sentinel token via our own `--format` (e.g. 16 chars from `crypto/rand`), split on **first** occurrence. Raccord lines = no token. | HIGH — mechanism verified end-to-end including a hostile subject containing the token |
| fsnotify burst coalescing/debounce | Single `time.Timer` reset per event, ~100 ms window, then fingerprint-gate. A debounce timer is event-driven, not polling, so the zero-polling invariant holds. | MEDIUM — window is a judgment call; mechanism is straightforward |
| FSEvents fallback | None. Reinforce `internal/watch` health reporting instead. | HIGH |
| `.git/HEAD.lock` sequence | Already handled by directory-watch discipline; no special case needed. | HIGH |

## Architectural Responsibility Map

The roadmap fixes the seam as `tui -> domain -> adapters`. Phase 1 populates the first three tiers (no `tui` yet) plus a presenter tier where the CLI's output formats differ.

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Repo discovery (`--absolute-git-dir`, outside-repo detection) | Adapters (`internal/git`) | CLI entry | Only the adapter knows about the git binary; the CLI just consumes a typed error |
| Bounded commit extraction (`git log --graph --all --max-count`) | Adapters (`internal/git`) | — | Process invocation, argv construction, child env (`GIT_OPTIONAL_LOCKS=0`) all live here |
| Sentinel-token ingestion & prefix/body split | Adapters (`internal/git`) → Domain handoff | — | The token is a wire detail of our own `--format`; the split happens at the boundary so the domain never sees raw git lines |
| Commit/graph data model (`Commit`, `Row`, `Window`) | Domain (`internal/log`) | — | Pure structs; no OS, no `exec`, no fsnotify imports |
| Terminal-escape sanitization | Domain boundary (`internal/log` or `internal/sanitize`) | — | ROBUST-03 says "parse boundaries"; sanitizing the model at construction means every presenter inherits the guarantee |
| Change detection (fingerprint) | Domain/application (`internal/log`) | Adapters (`internal/git` provides the refs list) | The fingerprint is a domain concept (what counts as "the repo changed"); only the ref enumeration is adapter work |
| Debounce / refresh orchestration | Application (`internal/follow`) | — | Owns the timer and the event→fingerprint→emit loop; the only long-lived stateful piece |
| Filesystem watching | Adapters (`internal/watch`) | — | fsnotify, kqueue specifics, watch-set construction, health reporting; the one platform-aware package |
| Text rendering (lg1 mirror, colors) | Presenter (`internal/render`) | — | Pure function over the model + a `color.Profile`; the only place SGR codes are emitted |
| JSON / NDJSON serialization | Presenter (`internal/render`) | — | Same model, `encoding/json` |
| TTY / color-profile decision | CLI entry | — | `--color` flag × `NO_COLOR` × `IsTerminal(stdout)`, decided once at startup |
| CLI parsing & dispatch (`log` subcommand, `--limit/--skip/--json/--follow/--color`) | CLI entry (`cmd/efx-next`) | — | stdlib `flag`; validates `--limit`/`--skip` as non-negative ints before they touch argv |

**Tier-boundary rule the planner should enforce:** `internal/log` (domain) must not import `os/exec`, `fsnotify`, or `os` for anything but tests. If a domain type needs to parse a date or join a path, that's a signal the boundary leaked.

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Go toolchain | **1.27.1 recommended, min 1.25.8** | Toolchain | `charm.land/glamour/v2` v2.0.1 declares `go 1.25.8` in its go.mod (Phase 2+ constraint); local toolchain is `go1.25.6 darwin/arm64` and must be upgraded before `go mod tidy` is clean. Phase 1's own code needs nothing newer, but the toolchain bump is a hard prerequisite for the project's chosen stack. |
| `github.com/fsnotify/fsnotify` | **v1.10.1** | Filesystem event watching over `.git` internals | Locked by CLAUDE.md and proven by gitlglive. Pure Go, no cgo, static-binary safe. **v1.10.x matters specifically for macOS**: v1.10.0 fixed "kqueue: skip dangling symlinks (ENOENT) in watchDirectoryFiles, so a bad entry no longer aborts Watcher.Add for the whole directory" (#748) and "kqueue: drop watches directly in Close() to fix a file descriptor leak when recycling watchers" (#740). Verify with `go list -m github.com/fsnotify/fsnotify@latest` → `v1.10.1`. |
| system `git` binary | **2.50.1 (Apple Git-155) present** | The single data source | Locked: shell-out, never go-git. Identical semantics to the user's `lg1` alias and `gitlglive`. |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `golang.org/x/term` | v0.31.0 (in local module cache) | `IsTerminal(fd)` for `--color=auto` and the `--follow` TTY guard (D-05, D-11) | Recommended. Go-team module, pure Go, tiny. The stdlib-only alternative is `os.Stdout.Stat()` + `fi.Mode()&os.ModeCharDevice != 0`, which is nearly free but misreports `/dev/null` as a terminal — an easy false positive in `efx-next log > /dev/null`. |
| stdlib `flag` | — | CLI parsing (`log`, `--limit`, `--skip`, `--json`, `--follow`, `--color`) | Locked by CLAUDE.md; the command surface is one subcommand and six flags. |
| stdlib `encoding/json` | — | Envelope + NDJSON serialization | D-06/D-11. `json.Encoder` with `SetEscapeHTML(false)` for one-object-per-line output. |
| stdlib `os/exec` | — | git subprocess invocation | Use `exec.CommandContext` with an explicit `[]string` argv (never a shell) and an explicit `Env`. |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `golang.org/x/term` | stdlib `os.ModeCharDevice` | Zero new dependency, but treats `/dev/null` and some pseudodevices as terminals. Pick stdlib only if the plan explicitly wants the dependency count at exactly one. |
| `fsnotify.NewWatcher()` | `fsnotify.NewBufferedWatcher(n)` | Buffered variant raises the event-channel buffer; documented for callers "hitting 'queue or buffer overflow' errors". Our bursts are large (~155 events for `git gc`), so a buffered watcher (e.g. 4096) plus "overflow ⇒ refresh now" handling is cheap insurance. kqueue does not itself emit `ErrEventOverflow` (only `readEvents` and error paths call `sendError`), so this is belt-and-braces. |
| `charmbracelet/x/ansi` `Strip()` | a hand-rolled rune allowlist | `ansi.Strip` is a real ANSI state machine and would be correct for stripping escape *sequences*, but it does not address TAB (column corruption in a pinned-graph view) or every stray C0/C1 byte. For a one-row-per-commit renderer, a strict allowlist is the stronger and more testable control. See Don't Hand-Roll for the exact split of responsibilities. |
| `urfave/cli` v3 / `cobra` | stdlib `flag` | Locked by CLAUDE.md: unnecessary boilerplate at one subcommand. |
| `github.com/fsnotify/fsevents` | fsnotify kqueue | cgo — breaks the static single-binary target. **Excluded.** |

### Installation

```bash
# Prerequisite: upgrade the Go toolchain to >= 1.25.8 (1.27.1 recommended).
# Local toolchain is currently go1.25.6 darwin/arm64.
go mod init github.com/lmarques/efx-next
go get github.com/fsnotify/fsnotify@v1.10.1
go get golang.org/x/term@v0.31.0   # only if the x/term option is chosen
```

**Version verification (run this session):**

```bash
go version                                        # go1.25.6 darwin/arm64  ← must be upgraded
go list -m github.com/fsnotify/fsnotify@latest    # github.com/fsnotify/fsnotify v1.10.1
go list -m -versions github.com/fsnotify/fsnotify # ... v1.9.0 v1.10.0 v1.10.1
git --version                                     # git version 2.50.1 (Apple Git-155)
```

**Network requirement:** the local module cache contains `fsnotify@v1.9.0` but **not** v1.10.1, and contains `golang.org/x/term@v0.22.0` and `@v0.31.0`. The first `go get` of fsnotify v1.10.1 therefore needs network access (`GOPROXY=https://proxy.golang.org,direct`, verified reachable by the `go list -m` calls above). `charm.land/*/v2` modules are absent from the cache; they are Phase 2 and not needed here.

## Package Legitimacy Audit

> **Gate limitation, stated plainly:** the mandated gate (`gsd-tools query package-legitimacy check --ecosystem <npm|pypi|crates>`) **does not support the Go ecosystem** — invoking it with `--ecosystem go` returns a usage error. There is no seam-supported legitimacy verdict for Go modules. The verification below therefore uses the authoritative Go registry-equivalents directly (the module proxy is the Go module registry) plus first-party repository metadata, and is tagged accordingly rather than implying a gate that did not run.

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| `github.com/fsnotify/fsnotify` v1.10.1 | Go module proxy (proxy.golang.org) | First release 2012; v1.10.1 published 2026-05-04 | Not published by the Go proxy; ~10.5k GitHub stars, dependency of Hugo, Docker, Kubernetes-era tooling | github.com/fsnotify/fsnotify | OK | Approved |
| `golang.org/x/term` v0.31.0 | Go module proxy | Go project (x/ repo), long-standing | n/a (Go team module) | go.googlesource.com/term (mirrored at github.com/golang/term) | OK | Approved (optional) |

**Packages removed due to [SLOP] verdict:** none.
**Packages flagged as suspicious [SUS]:** none.

*Provenance note: `fsnotify` is named in the project's own locked stack (CLAUDE.md) and was additionally confirmed this session by three independent channels — the Go module proxy (`go list -m ...@latest` → v1.10.1), the GitHub Releases API (v1.10.0/v1.10.1 release notes read directly), and first-party source read out of the local module cache. `golang.org/x/term` is a Go-team module. Neither is tagged `[ASSUMED]`; no WebSearch- or training-discovered package name enters this phase.*

**Packages NOT needed in Phase 1** (despite appearing in the project stack): `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, `charm.land/bubbles/v2`, `charm.land/glamour/v2`, `goldmark`, `yaml`, `gocloc`, `chroma`. All are Phase 2+. Adding any of them in Phase 1 increases the dependency surface for zero phase value.

## Architecture Patterns

### System Architecture Diagram

```
                       ┌──────────────────────────────────────────┐
   argv ──────────────▶│ cmd/efx-next                             │
                       │  flag: log | --json | --follow |         │
                       │        --limit | --skip | --color        │
                       └──────────┬───────────────────────────────┘
                                  │ validated options
                                  ▼
   ┌──────────────────────────────────────────────────────────────┐
   │ internal/git  (adapter)                                      │
   │   Discover()   → git rev-parse --absolute-git-dir            │
   │                  (fail ⇒ stderr + exit 1)                    │
   │   RefsList()   → git for-each-ref --format=…   ──┐           │
   │   HeadState()  → read <gitdir>/HEAD              │ fingerprint
   │   Window(n)    → git log --graph --all …         │ inputs    │
   └───────────┬──────────────────────────────────────┼───────────┘
               │ raw stdout lines (tformat: + sentinel)│
               ▼                                      │
   ┌───────────────────────────────┐                  │
   │ internal/log  (domain)        │                  │
   │   split on FIRST sentinel     │                  │
   │   ├─ token present → Commit   │                  │
   │   └─ token absent  → Raccord   │                  │
   │   Sanitize every text field    │                 │
   │   Build Window{Head, Rows, …}  │                 │
   └───────────┬───────────────────┘                  │
               │                                       │
               ▼                                       ▼
   ┌───────────────────────────┐        ┌───────────────────────────┐
   │ internal/render           │        │ internal/follow           │
   │   Text (lg1 mirror + SGR) │        │  event ch ─▶ debounce     │
   │   JSON envelope           │        │  ─▶ fingerprint compare   │
   │   NDJSON one-per-refresh  │◀───────│  ─▶ emit | drop           │
   └───────────┬───────────────┘        └───────────▲───────────────┘
               │                                    │ events / errors
               ▼                                    │
        stdout / pipe                     ┌─────────┴─────────────────┐
                                          │ internal/watch (adapter)  │
                                          │  fsnotify over a BOUNDED  │
                                          │  set of .git directories  │
                                          │  WatchList() health check │
                                          └─────────▲─────────────────┘
                                                    │ kevent / kqueue
                                          ┌─────────┴─────────────────┐
                                          │  .git  (read-only)        │
                                          │  HEAD, refs/, logs/       │
                                          └───────────────────────────┘
```

Reading the diagram for the primary use case: argv → options → `internal/git` shells out → raw lines → domain splits/sanitizes → presenter prints. In `--follow` mode the watch tier sits in the loopback path: kernel events → debounce → fingerprint → only then does the whole extract/render path run again. Nothing in the loop ever writes to `.git`.

### Recommended Project Structure

```
cmd/efx-next/
└── main.go                 # flag parsing, color/TTY decision, exit codes
internal/
├── git/                    # adapter: the ONLY package that runs git
│   ├── discover.go         #   absolute-git-dir, unborn-HEAD/outside-repo classification
│   ├── format.go           #   the sentinel-token --format string; argv assembly
│   ├── log.go              #   bounded window extraction
│   └── refs.go             #   for-each-ref + HEAD read for the fingerprint
├── log/                    # domain: model + parsing + paging
│   ├── model.go            #   Commit, Raccord, Row, Window, Head
│   ├── parse.go            #   sentinel split, field decode, parents[], refs[]
│   └── sanitize.go         #   ROBUST-03 strict allowlist
├── watch/                  # adapter: fsnotify, watch-set construction, health
│   ├── watch.go            #   bounded watch set + re-subscribe + WatchList() health
│   └── watchset.go         #   which dirs, why, fd budget
├── follow/                 # application: debounce + fingerprint gate + emit loop
│   └── follow.go
└── render/                 # presenters
    ├── text.go             #   lg1 visual mirror, SGR when enabled
    ├── json.go             #   envelope + NDJSON
    └── color.go            #   --color × NO_COLOR × IsTerminal
```

### Pattern 1: Bounded directory-only watch set

**What:** Register exactly the `.git` directories that git actually mutates for ref/HEAD changes, and nothing else.

**When to use:** Always — this is the single registration site in `internal/watch`.

**Why this set (each entry justified by observed events):**

| Path | Observed event that justifies it | Notes |
|------|----------------------------------|-------|
| `<gitdir>` | `WRITE` on every commit (index.lock churn, COMMIT_EDITMSG), every checkout (HEAD.lock), `git gc` (`gc.pid.lock`, `packed-refs.lock`, `packed-refs`) | Required |
| `<gitdir>/refs` | catches creation/removal of ref *namespaces* | Required, cheap |
| `<gitdir>/refs/heads` | `WRITE` on commit and on branch create | Required |
| `<gitdir>/refs/tags` | **needed for `git tag`** — a tag produced zero events without it | Required for D-03 `--all` |
| `<gitdir>/refs/remotes` | needed for `--all` when remotes exist | Add if present |
| `<gitdir>/logs` | `WRITE` on `logs/HEAD` at commit and checkout | Optional redundancy — `refs/heads` already fires |

**Never watch:** `<gitdir>/objects` (measured 301 fds for a 300-entry directory; a real repo has thousands of loose objects); `<gitdir>/hooks`, `<gitdir>/info`, `<gitdir>/worktrees` (not relevant, and `worktrees/` scales with linked worktrees); **any file** (`HEAD`, `logs/HEAD`, `refs/heads/<branch>`) — see Anti-Pattern 1; **anything in the working tree or `.planning/`**.

**Registration must tolerate missing paths:** `Add` calls `os.Lstat` and returns the raw error for a nonexistent path, so the loop must skip absent optional directories (`refs/remotes`, `refs/tags` in older repos, `logs` before the first commit) rather than failing startup. In a fresh `git init`, `.git`, `.git/refs`, `.git/refs/heads`, `.git/objects`, `.git/logs`, `.git/hooks` and `.git/info` all already exist [VERIFIED: `ls -la` on a fresh `git init -b main` repo, run this session].

### Pattern 2: gc-invariant repo-state fingerprint as the refresh gate

**What:** A single hash over *logical* repository state, recomputed after each debounced burst and compared to the previous value. Refresh only when it differs.

**When to use:** Every event-driven refresh, and once before the first render.

**Recommended construction:**

```
fp = sha256( contents of <gitdir>/HEAD          // symref text, or the raw sha when detached
           + "\n" + "\x00"
           + stdout of: git for-each-ref --format='%(refname) %(objectname)' )
```

**Why each part:**
- **`.git/HEAD` contents, not `git rev-parse HEAD`** — a checkout between two branches that point at the *same* commit leaves the SHA unchanged but changes the symref target, which changes the `HEAD -> branch` decoration on the first row. Reading the file also avoids a second fork, and the file is replaced by an atomic rename so a read is never torn.
- **`for-each-ref` over *all* refs** — this is what makes **branch creation** visible (creating a branch does not change any SHA, which is precisely the gap CONTEXT.md flags against gitlglive's SHA-only comparison). It also covers tags and remotes, and its output is deterministically sorted.
- **Deliberately excludes mtimes, object counts, and index state** — so `git gc --prune=now` (which deletes every loose ref and moves it into `packed-refs`) yields an **identical** fingerprint. Verified: SHA-256 identical before and after `git gc --prune=now`, three repeats of the raw command identical.

**Verification performed this session:**

```
fingerprint before gc: d6746311b04aed217269a3117f410b2664cbf9225708ebb35a6f834f971fee30
fingerprint after  gc: d6746311b04aed217269a3117f410b2664cbf9225708ebb35a6f834f971fee30
loose refs after gc: .git/refs/heads:  .git/refs/tags:      ← both emptied by gc
packed-refs exists: YES   log still works: 3 commits
```

**Double-read race guard (inherited from gitlglive, generalised):** compute `fp₁` → extract + render → compute `fp₂`; if `fp₁ != fp₂`, discard the render and retry (bounded, e.g. 4 attempts) so a mid-operation snapshot can never be displayed as final.

### Pattern 3: Debounce produces the burst; fingerprint produces the "exactly one"

**What:** Every event (any op, any watched path) resets one `time.Timer`. When it fires, recompute the fingerprint; refresh only on change.

**Why both are needed:** a single empty commit produced ~40 raw event lines and `git gc` produced ~155 across `.git`, `refs/heads` and `logs/refs/heads`; a naive one-event-one-refresh coupling would violate "exactly one redraw per change" by an order of magnitude. The debounce collapses the *burst*; the fingerprint collapses *unobservable* changes (index touches, `Chmod`/`ATTRIB` events, lock-file churn, `git gc` rewrites) to nothing.

**Tuning:** ~100 ms is a judgment call with wide margin — observed bursts complete within ~30 ms of each other and the budget is 1 s. **Critically, a debounce timer is not polling**: it is armed only by an event and never fires on its own, so the zero-polling invariant is preserved. The plan should state this explicitly so a reviewer does not mistake `time.Timer` for a ticker.

**Chmod filtering:** fsnotify maps `NOTE_ATTRIB` to `Chmod`, and its own doc comment warns "It's generally not recommended to take action on this event, as it may get triggered very frequently by some software. For example, Spotlight indexing on macOS…". `.git/index` was observed emitting bare `ATTRIB` events. The debounce+fingerprint design tolerates them either way, but filtering `Chmod` out of the "arm the timer" condition is a free reduction.

### Pattern 4: Sentinel-token ingestion (the split mechanism)

**What:** Inject a per-run random token at the head of our own format string; split each output line on the token's **first** occurrence.

**Verified output shape** (real branchy/merge repository, token `q7Xk9ZmP2vBn`):

```
prefix=[* ]    rest=[q7Xk9ZmP2vBn3e20936]
prefix=[*   ]  rest=[q7Xk9ZmP2vBna9c64da]      ← merge commit, wider prefix
prefix=[| * ]  rest=[q7Xk9ZmP2vBna8c814c]
prefix=[* | ]  rest=[q7Xk9ZmP2vBn63dc542]
NO-TOKEN-LINE=[|\  ]                            ← raccord line, no body
NO-TOKEN-LINE=[|/  ]
```

**Four properties that make this safe:**
1. The token precedes all user-controlled content, so splitting on the *first* occurrence is exact even when a hostile subject contains the token — verified with a commit whose subject was literally `subject that contains q7Xk9ZmP2vBn literally`; the split still landed at the injected position.
2. The graph prefix is drawn by git from a fixed alphabet (`*`, `|`, `\`, `/`, `_`, space) and is not user-influenced; it can also be validated against that alphabet as a cheap assertion.
3. Raccord/continuation lines are identified structurally as *token-less lines* — no heuristic, no column counting.
4. A per-run random token (16 hex chars from `crypto/rand`) makes an accidental collision cryptographically negligible, unlike a fixed `\x1f` which a commit could contain.

**Use `tformat:`, never `format:`.** The git 2.50.1 man page documents it verbatim: *"The `tformat:` format works exactly like `format:`, except that it provides "terminator" semantics instead of "separator" semantics. In other words, each commit has the message terminator character (usually a newline) appended, rather than a separator placed between entries. This means that the final entry of a single-line format will be properly terminated with a new line, just as the "oneline" format does."* Measured byte counts: `format:%h` for 2 commits = 15 bytes (no trailing `\n`, last byte `0x62`); `tformat:%h` = 16 bytes (trailing `0x0a`). The `lg1` alias itself uses `format:` — harmless for display, wrong for line-oriented parsing.

**Field format (one `tformat:` line per commit), all git-native, no Go-side date formatting:**

```
<TOKEN>%H\x1f%h\x1f%P\x1f%D\x1f%s\x1f%an\x1f%ae\x1f%aI\x1f%cI
```

- `%H` full hash, `%h` abbreviated (`--abbrev=7` to pin; see Pitfall 12), `%P` space-separated parents (**empty string for a root commit** — verified — so decode to `[]` not `[""]`), `%D` ref names, `%s` subject, `%an`/`%ae` author, `%aI`/`%cI` author/committer date in strict ISO 8601.
- `%D` works **without** `--decorate` (verified) and yields three decoration shapes to decode: `HEAD -> main`, a bare `HEAD` (detached), and `tag: v1.0.0`, comma-and-space separated. Observed examples: `HEAD -> main, tag: v1.0.0, topic-two`; `HEAD, main` (detached); `HEAD -> main, semi;colon, $(whoami)`.
- `%aI`/`%cI` are config-independent — verified immune to `log.date=rfc2822`.

### Pattern 5: Sanitize at the parse boundary, never at render time

**What:** Every user-controlled string (`%s`, `%an`, `%ae`, and each decoded ref name from `%D`, plus any future path-derived field) passes through one allowlist filter the moment it enters the model.

**Why at parse, not at render:** the text presenter emits its *own* SGR codes for the lg1 colour mirror. Sanitizing the rendered line would strip our own styling. Sanitizing on entry means the JSON presenter, the text presenter and the Phase 2 TUI all inherit the guarantee for free. This matches ROBUST-03's wording ("sanitized at parse boundaries") exactly.

**What git actually passes through (verified):** a commit whose subject was `evil \033[31mRED\033[0m \033]0;title\007 * | \\ \t tab` came back byte-for-byte with the CSI sequence, the **OSC window-title sequence**, a TAB and the graph characters intact. Git performs no sanitization.

**Corollary — the format decision this forces:** because git emits our chosen fields *and* the subject on the same line, "trust git's colour codes, sanitize the data" is not separable after the fact. The resolution is to **never ask git for colour at all**: our format string contains no `%C()` placeholders, and the lg1 *look* (D-04) is reproduced in Go by styling the decoded fields. This makes `--color=never` a no-op switch, guarantees D-05's "same logical content either way", and removes any path by which an ESC byte from commit data could reach stdout.

**Branch names are not an escape vector, but treat them as one anyway.** Git's `check-ref-format` rejects control characters — verified: a branch name containing ESC was rejected (`fatal: 'evil?[31mRED?[0mevil' is not a valid branch name`) and so was a space. But `;` and `$(whoami)` were **accepted**, and a ref file could in principle be written by a tool that bypasses `check-ref-format` (or arrive via `refs/remotes`). Run the sanitizer over `%D`'s output too; it costs nothing.

### Anti-Patterns to Avoid

1. **Watching a file.** Empirically fatal: on checkout, the old `.git/HEAD` vnode fires `NOTE_DELETE`, fsnotify's readEvents does `if event.Has(Rename) || event.Has(Remove) { w.remove(...) }`, and the watch is dropped. The naive file-watch configuration (`HEAD`, `logs/HEAD`, `refs/heads/<branch>`) in the spike recorded a `DELETE` on `.git/HEAD` and then never saw the replacement. Worse, a **file watch on `HEAD` never fires on a plain commit at all** — HEAD's content is unchanged by committing; only the reflog and the branch ref move.
2. **Watching `.git/objects`.** `Add(dir)` opens one fd per file in the directory; a repository's object store is unbounded. The fsnotify changelog states plainly: *"kqueue requires a file descriptor for every file in a directory"*.
3. **Trusting `git log --skip` to page a graph.** Demonstrated corruption — skipping 5 commits into a merge region rewrote `| * t5` / `* | cm` as `* t5` / `| * cm`. Lane derivation restarts at the skip point. Always replay from the root and slice the tail.
4. **Using `format:` for parsed output.** No trailing newline on the final line; a naive line scanner either drops it or produces a torn record.
5. **Comparing HEAD SHA only.** Misses branch creation (identical SHAs), misses tag creation, and fires spuriously on `git gc` if any storage detail leaks into the comparison.
6. **Passing git's coloured output through to the terminal.** Hostile commit data reaches stdout unfiltered.
7. **Watching the working tree.** Unnecessary (a working-tree file save produced **zero** `.git` events — verified over a 2.2 s window) and it would break success criterion 2.
8. **Treating watcher errors or a `Remove` event on a watched directory as non-events.** fsnotify will not re-add a user-created directory's children after the directory is recreated, so a silent stall is the default outcome. See Pitfall 14.
9. **`git rev-parse --verify HEAD` as the unborn-HEAD probe.** It writes `fatal: Needed a single revision` to stderr with exit 128. Use `git rev-parse -q --verify HEAD` (exit 1, silent — verified).

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Commit-graph lane drawing | A lane-computation algorithm in Go | `git log --graph` (D-01) | Git's renderer already handles merges, octopus merges, `--topo-order`, and the exact `lg1` look. Any reimplementation will disagree with the user's aliases. |
| Graph-prefix vs body separation | Column arithmetic or regex over the graph alphabet | Random sentinel token + split-on-first (Pattern 4) | Column counting breaks on hostile or Unicode subject text; the token is exact and O(1). |
| Date formatting | `time.Format` with a layout string | `%aI` / `%cI` from git | One field per date, strict ISO 8601, immune to the user's `log.date` config (verified). |
| Ref enumeration | Reading `.git/refs/**` and `packed-refs` yourself | `git for-each-ref --format='%(refname) %(objectname)'` | Handles loose refs, packed-refs, worktrees, and future ref backends in one call; the alternative is a permanent compatibility liability. |
| Repository discovery | Walking up from `os.Getwd()` looking for `.git` | `git rev-parse --absolute-git-dir` | Handles `GIT_DIR`, worktrees, submodules, bare repos, and `core.worktree`. Exit 128 already distinguishes "outside a repo" (D-09). |
| ANSI escape-sequence parsing | A hand-written CSI/OSC/DCS state machine | `charmbracelet/x/ansi` `Strip()` (Phase 2+, when it arrives transitively with lipgloss) | A correct ANSI parser is a state machine with many edge cases. **But note the division of labour:** `Strip` is a *defence-in-depth pre-pass*; the primary ROBUST-03 control is still the strict allowlist below, because `Strip` does not address TAB or every stray control byte. |
| Debouncing / timer management | A goroutine with `time.Sleep` in a loop | `time.Timer` reset on each event (one timer, one goroutine) | A sleep loop is polling — it violates the core invariant. `Timer.Reset` is event-driven. |
| Terminal detection | `isatty` via syscall or cgo | `golang.org/x/term.IsTerminal(fd)` (or stdlib `ModeCharDevice` with its `/dev/null` caveat) | Cross-platform, pure Go, no cgo. |
| JSON / NDJSON writing | Manual string concatenation or `fmt.Sprintf` | `encoding/json` `json.Encoder` with `SetEscapeHTML(false)` | Correct escaping of hostile content is exactly the point; hand-rolled JSON is how injection bugs ship. |
| Subprocess environment | Inheriting `os.Environ()` unmodified | Explicit `Env` append: `GIT_OPTIONAL_LOCKS=0`, `GIT_PAGER=cat`, `LC_ALL=C` (see below) | Inherited env is how a pager or a locale-dependent format leaks into parsed output. |

**Key insight for this phase:** almost every "hard" thing here already exists as a git plumbing primitive or a stdlib facility. The bespoke code that *is* warranted — the sentinel split, the fingerprint, the allowlist sanitizer, the debounce gate — is bespoke because it is *policy*, not because it is *mechanism*, and each of those four is small enough to unit-test exhaustively against a string or a struct. That is the test of a correct boundary.

**One deliberate hand-roll, and why it is right:** the ROBUST-03 sanitizer should be a **strict allowlist over runes** (roughly 20 lines: iterate runes, keep printable Unicode, replace TAB with a space, drop everything in C0 `0x00–0x1F` and C1 `0x80–0x9F` and `0x7F`). Allowlists are the correct posture for untrusted input precisely because they do not require enumerating the attack. Denylist ANSI-stripping leaves TAB (column corruption in a pinned-graph view) and any future sequence form unaddressed.

## Common Pitfalls

### Pitfall 1: Assuming any single event means "something changed"
**What goes wrong:** Forty refreshes for one commit; the "exactly one redraw" criterion fails on the first manual test.
**Why it happens:** Git's ref update is a create-write-rename *transaction* touching many files, and our watch set deliberately covers several directories.
**How to avoid:** Debounce + fingerprint (Patterns 2 and 3). Never wire an event directly to a render.
**Warning signs:** A test that counts renders after one `git commit` returns a number above 1.

### Pitfall 2: Losing the watcher on `git gc`
**What goes wrong:** After `git gc`, refs are packed and every loose ref file is deleted; a file-watch-based design goes permanently deaf, and success criterion 3 fails.
**Why it happens:** `git gc --prune=now` deleted both `refs/heads` and `refs/tags` contents entirely in the spike and created `packed-refs` instead.
**How to avoid:** Directory watches only; the ref *directories* keep firing (verified during gc). The fingerprint then correctly reports "no logical change".
**Warning signs:** A soak test where the watcher stops firing after gc but the process is still alive.

### Pitfall 3: Trusting fsnotify to re-watch a recreated directory
**What goes wrong:** A watched directory is deleted and recreated (e.g. an aggressive tool removing `refs/heads`); fsnotify's internal handling re-adds *only the directory itself* — not the user-added status, and not its children — so the watch becomes silently partial.
**Why it happens:** `internalWatch` for a directory passes `info.dirFlags|NOTE_DELETE|NOTE_RENAME` where `info` is the zero value for a fresh path, so the `NOTE_WRITE` bit that triggers `watchDirectoryFiles` is absent.
**How to avoid:** Treat a `Remove`/`Rename` event whose `Name` is one of our registered directories as a health event: re-`Add` it (directory watches self-heal their children via the next `dirChange`), and if `Add` fails, follow D-12 (visible error, non-zero exit, error object in NDJSON).
**Warning signs:** `watcher.WatchList()` no longer containing a required path.

### Pitfall 4: Silent watcher death
**What goes wrong:** The watcher stops delivering events and the UI simply freezes — the "silent degraded mode" D-12 forbids.
**Why it happens:** A removed directory fires one `Remove` event and then nothing; there is no heartbeat by design (adding one would be polling).
**How to avoid:** Maintain the expected watch-set invariant and compare against `watcher.WatchList()` (documented to return the paths added with `Add`) after every `Remove`/`Rename` event that names a registered directory. Also drain the `Errors` channel on every loop iteration and treat any non-recoverable error per D-12.
**Warning signs:** Any code path that reads from `Events` but never from `Errors`.

### Pitfall 5: File-descriptor exhaustion on a ref-heavy repository
**What goes wrong:** `Add(<gitdir>/refs/tags)` fails or the process hits `EMFILE` on a repository with tens of thousands of tags.
**Why it happens:** Measured this session — `Add` of a directory holding 300 tags opened **301** fds; 200 branches → 202 fds. The fsnotify changelog states the rule outright. `ulimit -n` soft limit measured 1048576 on this machine, `kern.maxfilesperproc` 245760, but these vary by shell, terminal, and how the process is launched.
**How to avoid:** Never watch `objects`; keep the watch set to the short list in Pattern 1; record the ref counts at registration and fail *visibly* (D-12) rather than silently if `Add` returns `EMFILE`/`ENOSPC`. Consider a documented soft cap that degrades to watching only the ref *namespace* directories with a diagnostic.
**Warning signs:** `Add` returning an error only on the user's biggest repos.

### Pitfall 6: `--skip` passed through to git
**What goes wrong:** Lane prefixes change at the page boundary — the graph "jumps" horizontally, which is exactly what D-02 exists to prevent.
**Why it happens:** Git re-derives the graph from wherever the traversal starts.
**How to avoid:** Implement `--skip`/`--limit` as a slice of a replay-from-root extraction (`--max-count = offset + limit` then take the tail). Note also that `--max-count` counts *commits*, not rendered lines — raccord lines are extra.
**Warning signs:** A test that pages from offset 0 to offset N and compares overlapping line prefixes fails.

### Pitfall 7: `--max-count` truncating the last commit's raccord block
**What goes wrong:** The bottom of the window ends without the `|/` that closes a lane, so a caret-length or alignment assumption breaks.
**Why it happens:** Git stops emitting once the commit budget is spent, so trailing raccords for the final commit may not be printed (observed: `-n 6` ended at `| * a8c814c` with no closing `|/`).
**How to avoid:** Do not assume every commit row is followed by its raccords at the window edge; treat the last block as possibly incomplete. Phase 2 will need `--max-count = limit + 1` plus a truncation of the extra block, or accept the ragged edge explicitly.
**Warning signs:** A renderer that indexes `rows[i+1]` unconditionally.

### Pitfall 8: Assuming `refs/heads/<branch>` exists
**What goes wrong:** A branch-detection helper returns "no current branch" after gc packed the refs.
**Why it happens:** The loose ref file is deleted by `git gc`; the ref still exists but only inside `packed-refs`.
**How to avoid:** Never stat ref files. Use `git symbolic-ref -q HEAD` for the branch name (exit 1 when detached — verified) and `git for-each-ref` for the full ref list.
**Warning signs:** Code that builds a path like `filepath.Join(gitdir, "refs/heads", branch)`.

### Pitfall 9: Probing HEAD with `--verify` in an unborn repository
**What goes wrong:** `fatal: Needed a single revision` on stderr (exit 128) pollutes the output that scripts consume, and a naive `err != nil ⇒ fatal` turns D-09's "empty repository is a valid state, exit 0" into a failure.
**Why it happens:** `git rev-parse --verify HEAD` is the obvious spelling.
**How to avoid:** Use `git rev-parse -q --verify HEAD` (exit 1, silent — verified) and treat non-zero as `head: null`. Use `git rev-parse --absolute-git-dir` (exit 0 even in an empty repo — verified) for discovery. Reserve exit 1 for "outside a git repository", which is the same command returning exit 128 with `fatal: not a git repository` (verified).
**Warning signs:** `--json` output with git's fatal message on stderr in a fresh repo.

### Pitfall 10: `core.abbrev` changing the published short hash
**What goes wrong:** The JSON `short hash` field width changes with user config, quietly breaking consumers that assume a fixed length.
**Why it happens:** `%h` honours `core.abbrev` — verified: with `core.abbrev=4` set, `%h` returned `3f24`.
**How to avoid:** Pin `--abbrev=7` (or document the field as variable-width and tell consumers to use the full hash). Note the tradeoff: pinning deviates from a user who has customised `core.abbrev`, since `lg1` uses `--abbrev-commit` which honours it. Recommend pinning for the JSON contract and accepting the textual difference, or negotiating this in the plan.
**Warning signs:** A schema test that asserts `len(shortHash) == 7` passing locally and failing on a contributor's machine.

### Pitfall 11: Extra output injected by user git config
**What goes wrong:** A line appears between commit lines and the parser mis-attributes it.
**Why it happens:** `log.showSignature=true` makes git log run `gpg --verify` and print its verdict (documented: *"Check the validity of a signed commit object by passing the signature to gpg --verify and show the output."*). Other candidates in the same class: `format.pretty`, `log.date`, `core.pager`, `i18n.logOutputEncoding`.
**How to avoid:** Pass `--no-show-signature` explicitly (accepted by git 2.50.1 — verified) **as a `git log` option, after the subcommand** — as a git-wide option it is rejected with exit 129 — and `--no-pager` (a git-wide option, before the subcommand); supply every formatting decision via explicit argv rather than relying on defaults. Consider `LC_ALL=C`/`GIT_CONFIG_NOSYSTEM` only if a concrete need appears — do **not** set `GIT_CONFIG_NOSYSTEM` by default, since the user's aliases and config are part of the "identical semantics" promise.
**Warning signs:** A repository with signed commits as the only failing fixture.

### Pitfall 12: Passing user input into argv as a flag
**What goes wrong:** A value beginning with `-` is parsed by git as an option (argument injection).
**Why it happens:** `--limit`/`--skip` are integers and the plan may be tempted to interpolate them into the format string or a `--max-count=N` construction without validation.
**How to avoid:** Parse `--limit`/`--skip` with `strconv.Atoi`, reject negatives, and build `--max-count=<int>` from the parsed integer. Phase 1 passes no user-controlled revisions (scope is `--all`), so `--` separators are not yet needed; **if** a path/rev argument is added later, pass it after `--`. Note: `--end-of-options` must come *after* all options (`git log --end-of-options --all` fails with `fatal: option '--all' must come before non-option arguments` — verified).
**Warning signs:** Any `fmt.Sprintf("--max-count=%s", userValue)`.

### Pitfall 13: Trusting a single directory scan
**What goes wrong:** A stat or listing taken while git is mid-transaction yields a half-written picture.
**Why it happens:** Git writes nine-plus files per commit in an unspecified interleaving.
**How to avoid:** The double-read fingerprint guard (Pattern 2), plus a bounded retry.
**Warning signs:** Intermittent test failures that only reproduce under parallel git activity.

### Pitfall 14: A `Chmod` event storm
**What goes wrong:** Baseline idle CPU rises on machines with Spotlight, antivirus, or backup software.
**Why it happens:** fsnotify's own documentation for `Chmod` warns it "may get triggered very frequently by some software. For example, Spotlight indexing on macOS…". `.git/index` was observed emitting bare `ATTRIB` events.
**How to avoid:** Filter `Chmod` out of the arm-the-timer condition (the fingerprint would reject the refresh anyway, but the fork is wasted).
**Warning signs:** Idle CPU above ~0 with no git activity, correlated with Spotlight indexing.

## Code Examples

All values below are drawn from the verbatim quotes given in each block's source tag.

### Bounded watch-set registration with health tracking

```go
// Source: fsnotify v1.9.0 fsnotify.go:177-199 (Op constants, verbatim):
//   const (
//       // A new pathname was created.
//       Create Op = 1 << iota
//       // The pathname was written to; this does *not* mean the write has finished,
//       // and a write can be followed by more writes.
//       Write
//       // The path was removed; any watches on it will be removed. Some "remove"
//       // operations may trigger a Rename if the file is actually moved (for
//       // example "remove to trash" is often a rename).
//       Remove
//       // The path was renamed to something else; any watches on it will be
//       // removed.
//       Rename
//       // File attributes were changed.
//       // ... It's generally not recommended to take action on this event, as it may
//       // get triggered very frequently by some software. For example, Spotlight
//       // indexing on macOS, anti-virus software, backup software, etc.
//       Chmod
//   )
// Source: fsnotify v1.9.0 fsnotify.go:252,269,314,336,343
//   func NewWatcher() (*Watcher, error)
//   func NewBufferedWatcher(sz uint) (*Watcher, error)
//   func (w *Watcher) Add(path string) error
//   func (w *Watcher) Close() error
//   func (w *Watcher) WatchList() []string
type WatchSet struct {
    required []string // must remain registered; loss is a watcher-death event
    optional []string // absent paths are skipped, not fatal
}

func Register(w *fsnotify.Watcher, gitdir string) (*WatchSet, error) {
    ws := &WatchSet{
        // Every one of these was observed to fire for at least one of
        // commit / branch / checkout / tag.
        required: []string{
            gitdir,
            filepath.Join(gitdir, "refs"),
            filepath.Join(gitdir, "refs", "heads"),
        },
        optional: []string{
            filepath.Join(gitdir, "refs", "tags"),    // git tag: zero events without it
            filepath.Join(gitdir, "refs", "remotes"),
            filepath.Join(gitdir, "logs"),            // redundant with refs/heads, cheap
        },
    }
    for _, p := range ws.required {
        if err := w.Add(p); err != nil {
            return nil, fmt.Errorf("watch %s: %w", p, err)
        }
    }
    for _, p := range ws.optional {
        // Add() returns the raw os.Lstat error for a nonexistent path
        // (backend_kqueue.go:342-345) — absence is normal, not fatal.
        if _, err := os.Lstat(p); err == nil {
            _ = w.Add(p)
        }
    }
    return ws, nil
}
```

### The extraction command

```go
// Source: git 2.50.1 man git-log, PRETTY FORMATS (verbatim):
//   "The tformat: format works exactly like format:, except that it provides
//    "terminator" semantics instead of "separator" semantics. In other words,
//    each commit has the message terminator character (usually a newline)
//    appended, rather than a separator placed between entries. This means that
//    the final entry of a single-line format will be properly terminated with a
//    new line, just as the "oneline" format does."
// Source: git 2.50.1 man git-log, --graph (verbatim):
//   "--graph  Draw a text-based graphical representation of the commit history
//    on the left hand side of the output. This may cause extra lines to be
//    printed in between commits, in order for the graph history to be drawn
//    properly. Cannot be combined with --no-walk."
func LogArgs(token string, maxCommits int) []string {
    return []string{
        "--no-pager",  // git-wide option: must precede the subcommand
        "log",
        "--no-show-signature", // git-log option: MUST follow the subcommand. Verified
                               // on git 2.50.1: a top-level `git --no-show-signature`
                               // exits 129 "unknown option" and prints no stdout.
                               // Defeats log.showSignature=true injecting gpg output.
        "--graph",
        "--all",
        "--abbrev=7",                       // pin: core.abbrev otherwise changes %h
        "--max-count=" + strconv.Itoa(maxCommits), // count COMMITS, not lines
        "--format=tformat:" + token + "%H\x1f%h\x1f%P\x1f%D\x1f%s\x1f%an\x1f%ae\x1f%aI\x1f%cI",
    }
}

// Child environment — every git invocation, no exceptions (ROBUST-04).
// Source: https://git-scm.com/docs/git — GIT_OPTIONAL_LOCKS (verbatim):
//   "If this Boolean environment variable is set to false, Git will complete
//    any requested operation without performing any optional sub-operations
//    that require taking a lock. For example, this will prevent `git status`
//    from refreshing the index as a side effect. This is useful for processes
//    running in the background which do not want to cause lock contention"
func gitEnv() []string {
    return append(os.Environ(),
        "GIT_OPTIONAL_LOCKS=0",
        "GIT_PAGER=cat",
        "GIT_TERMINAL_PROMPT=0", // never block on a credential prompt
    )
}
```

### Sentinel split

```go
// Split on the FIRST token occurrence. The token is emitted by git immediately
// after the graph prefix and before any user-controlled field, so a subject
// that itself contains the token cannot move the split point.
// Verified: a commit whose subject was
//   "subject that contains q7Xk9ZmP2vBn literally"
// still split at the injected position.
func SplitLine(line, token string) (prefix, body string, isCommit bool) {
    i := strings.Index(line, token)
    if i < 0 {
        return line, "", false // raccord line: "|\  ", "|/  ", etc.
    }
    return line[:i], line[i+len(token):], true
}
```

### Fingerprint

```go
// gc-invariant: verified identical before/after `git gc --prune=now`.
// Deterministic: verified identical across three consecutive runs.
func Fingerprint(gitdir string, run func(args ...string) ([]byte, error)) (string, error) {
    head, err := os.ReadFile(filepath.Join(gitdir, "HEAD")) // atomic under rename
    if err != nil {
        return "", err
    }
    refs, err := run("for-each-ref", "--format=%(refname) %(objectname)")
    if err != nil {
        return "", err
    }
    h := sha256.New()
    h.Write(head)
    h.Write([]byte{0})
    h.Write(refs)
    return hex.EncodeToString(h.Sum(nil)), nil
}
```

### Refresh gate

```go
// A debounce timer is event-driven, never periodic: it is armed only by an
// event and cannot fire on its own, so the zero-polling invariant holds.
func (f *Follower) onEvent(ev fsnotify.Event) {
    if ev.Op.Has(fsnotify.Chmod) { // Spotlight et al.; fingerprint would reject anyway
        return
    }
    if ev.Op.Has(fsnotify.Remove) || ev.Op.Has(fsnotify.Rename) {
        f.checkHealth(ev.Name) // Pitfalls 3 and 4
    }
    f.timer.Reset(debounceWindow) // ~100ms
}

func (f *Follower) onTick() {
    fp, err := f.fingerprint()
    if err != nil { return f.watcherDeath(err) }
    if fp == f.lastFP { return } // exactly-one-refresh: nothing observable changed
    win, err := f.extract()      // double-read guard inside
    if err != nil { return f.watcherDeath(err) }
    f.lastFP = fp
    f.emit(win)                  // full repaint (TTY) or one NDJSON envelope
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `fsnotify` v1.9.0 kqueue | **v1.10.1** | v1.10.0 (2026-04-29) / v1.10.1 (2026-05-04) | Two kqueue fixes land in the macOS path we depend on: a dangling symlink no longer aborts `Add` for the whole directory (#748), and an fd leak on watcher recycling is fixed (#740). Pin ≥v1.10.0. |
| `fsnotify` kqueue checking for events every 100 ms | Edge-triggered `kevent` wait | v1.6.0 (2022) | Historical note: fsnotify's macOS backend used to poll. It does not now, so the zero-idle-CPU promise is genuinely met by the library rather than by us. |
| gitlglive: `fswatch` + SHA-change gate | fsnotify + repo-state fingerprint | this phase | `fswatch` is an external binary (forbidden); SHA-only comparison misses branch/tag creation and mis-fires on gc. |
| `format:` for scripted output | `tformat:` | — | Trailing newline on the final record. |
| `git log --skip` for paging | `--max-count = offset+limit` + tail slice | this phase | `--skip` restarts lane derivation and corrupts the graph prefix. |

**Deprecated/outdated:**
- `%d` for machine-readable decorations — `%d` is the *human* decoration form (` (HEAD -> main)` with surrounding parentheses and SGR placeholders); `%D` is the raw comma-separated ref list and works without `--decorate`. Use `%D` (D-07 says "decoded refs[]").
- Any design that hands git's coloured output to the terminal — hostile commit data bypasses filtering entirely.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | A ~100 ms debounce window is the right coalescing constant | Pattern 3 | Too short → more fingerprint evaluations (each ~2 forks); too long → worst-case refresh latency approaches the 1 s budget. Low risk: 100 ms leaves ~900 ms of headroom against observed 30–55 ms event latency. Tune against a real test. |
| A2 | `golang.org/x/term` is the preferred TTY probe over the stdlib `ModeCharDevice` check | Standard Stack | If the team prefers a one-dependency phase, the stdlib check works except for `> /dev/null`. Either choice is cheap to reverse. |
| A3 | Pinning `--abbrev=7` is the right call vs. honouring `core.abbrev` | Pitfall 10 | A user with a customised `core.abbrev` sees a different short-hash width than their `lg1` alias produces. Purely cosmetic; the full hash is present in the JSON. |
| A4 | The measured `ulimit -n` (1048576 soft) is representative of the user's shells | Pitfall 5 | If the user's terminal grants only 256 fds, a repo with a few hundred tags could fail `Add`. Mitigated by surfacing the error per D-12 rather than degrading silently; consider reading the limit at startup. |
| A5 | `--limit`/`--skip` count commits, not rendered rows | Pitfall 6 | If the intended semantics is "rows", the extraction budget must be larger and the tail slice must be row-indexed. Worth one explicit confirmation, since it is a published contract (D-08) and reversing it later is user-visible. |
| A6 | No user-controlled revisions or paths are passed to git in Phase 1 (`--all` only) | Pitfall 12 | If a `--branch`/path flag is added, argv hardening (`--` after options) becomes mandatory. |
| A7 | Git 2.50.1 (Apple Git-155) behaviour generalises to the user's other machines | whole document | Minor version differences in ref transactions are conceivable. The fingerprint approach is robust to them by construction; the watch set could need a new directory on an exotic git. |

## Open Questions (RESOLVED)

All four questions below were settled in the phase plans' Decision Locks; the resolutions are recorded inline so a reader of this document alone does not see them as still open.

1. **Do `--limit`/`--skip` count commits or rendered rows?** — RESOLVED: **commits.** Settled in 01-01's Decision Locks ("LOCK `--limit`/`--skip` unit = commits, not rendered rows"), which the recommendation below matches: raccord lines attach to their commit and are never counted, and the extraction budget is `--max-count=(skip+limit)`.
   - What we know: `--max-count=N` counts commits and raccord lines are extra; D-08 calls them "window flags" without specifying the unit.
   - What's unclear: which unit the user means when paging in Phase 2.
   - Recommendation: commits (matches `git log -n` intuition and the D-02 formula `-n (offset + window)`), with rows derived. Flag for confirmation in discuss/plan since it is a published contract.

2. **Should the short-hash width be pinned?** — RESOLVED: **pinned at `--abbrev=7`** for both text and JSON. Settled in 01-01's Decision Locks ("LOCK short-hash width = pinned `--abbrev=7`"), which records the deliberate deviation from `lg1`'s `core.abbrev`-honouring width.
   - What we know: `%h` honours `core.abbrev` (verified).
   - What's unclear: whether stable width or alias-fidelity matters more to the user.
   - Recommendation: pin at 7 for the JSON contract; note the deviation.

3. **What is the fd-budget policy for extreme repositories?** — RESOLVED: **keep the full bounded set and fail loudly on exhaustion** (typed error, stderr message, non-zero exit — never a silent downgrade). Settled in 01-02's Decision Locks ("LOCK fd-budget policy = keep the full bounded set, fail loudly on exhaustion"), backed by the measured 1048576 soft limit; `.git/objects` stays out of the set.
   - What we know: one fd per file in each watched ref directory; measured 301 fds for 300 tags; the soft limit is 1048576 here.
   - What's unclear: the user's largest real repository's tag/remote count.
   - Recommendation: measure the ref count during discovery, log the projected watch cost, and fail visibly (never silently) if `Add` reports a descriptor error.

4. **Should a debounce window be user-tunable from day one?** — RESOLVED: **no — 100 ms as an unexported constant.** Settled in 01-02's Decision Locks ("LOCK debounce window = 100 ms, an unexported constant, not user-tunable in Phase 1"), with the 1 s budget leaving ~900 ms of headroom against observed 30–55 ms bursts.
   - What we know: it is a tuning constant with wide margin.
   - What's unclear: whether exposing it invites misconfiguration.
   - Recommendation: keep it internal in Phase 1; revisit if a real repo needs a different value.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|-------------|-----------|---------|----------|
| Go toolchain | Everything | ✓ but **too old** | go1.25.6 darwin/arm64 (need ≥1.25.8) | Upgrade the toolchain before `go mod tidy`; no code path avoids it once glamour enters in Phase 2 |
| system `git` | All data | ✓ | 2.50.1 (Apple Git-155) | — |
| macOS | kqueue backend | ✓ | 15.7.7 (24G720), arm64 | — |
| `github.com/fsnotify/fsnotify` v1.10.1 | Watching | ✗ (cache has v1.9.0 only) | — | First `go get` needs network; verified reachable via `go list -m` |
| `golang.org/x/term` v0.31.0 | TTY detection | ✓ in module cache | v0.31.0 (also v0.22.0) | stdlib `os.ModeCharDevice` (with the `/dev/null` caveat) |
| Go module proxy | Dependency fetch | ✓ | `https://proxy.golang.org,direct` | `direct` VCS fetch |
| File-descriptor limit | Watch set | ✓ | `ulimit -Sn` = 1048576, `ulimit -Hn` = unlimited, `kern.maxfilesperproc` = 245760 | Visibly fail per D-12 on `EMFILE` |
| `fswatch` | Not used (forbidden) | ✓ 1.22.0 | used only for the FSEvents cross-check in this research | n/a |
| Python 3.12.8 | Spike tooling only | ✓ | 3.12.8 | n/a — not a runtime dependency |

**Missing dependencies with no fallback:**
- Go toolchain ≥ 1.25.8. This blocks a clean `go mod tidy` for the project's chosen stack. Phase 1's own code compiles on 1.25.6, but the bump should happen first so the toolchain work is not discovered mid-Phase-2.

**Missing dependencies with fallback:**
- `github.com/fsnotify/fsnotify` v1.10.1 is not in the local module cache (v1.9.0 is). Requires network for the first fetch. No code-level fallback is desirable — v1.9.0 lacks the `Add`-abort fix for dangling symlinks (#748) and the fd-leak fix (#740), both relevant here.
- `golang.org/x/term` — stdlib `ModeCharDevice` works if the dependency must stay at exactly one.

## Security Domain

`security_enforcement` is enabled (`security_asvs_level: 1`, `security_block_on: high`); this section is required.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | The tool has no identities, sessions, or credentials. |
| V3 Session Management | no | No sessions. |
| V4 Access Control | no | Read-only local file access with the invoking user's own permissions; there is no privilege boundary to enforce. |
| V5 Input Validation | **yes** | The primary control. Untrusted input is *repository content* (commit subjects, author names/emails, ref names) — it is validated at the parse boundary by a strict rune allowlist (`internal/log/sanitize.go`) before it can enter the model. `--limit`/`--skip` are validated as non-negative integers before reaching argv. |
| V6 Cryptography | no — but one use noted | `crypto/rand` for the per-run sentinel token. This is **not** a security control (it prevents accidental collision and keeps the split exact); it must not be presented as one. No hand-rolled crypto anywhere in this phase. |

### Known Threat Patterns for `shell-out git + terminal renderer`

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| **Terminal escape injection** — a commit message or ref name carrying CSI/OSC sequences executes against the user's terminal (title changes, colour bleed, screen clears) | Tampering / Information disclosure | Strict allowlist filter at parse: drop C0 `0x00–0x1F` (this includes `ESC`), C1 `0x80–0x9F` and `0x7F`; replace TAB with space. Verified that git passes such bytes through raw. |
| **OSC 52 clipboard hijack** — a commit message writes the user's clipboard | Information disclosure | Covered by the same allowlist (the sequence begins with `ESC ]`). |
| **OSC 8 hyperlink spoofing** — a fake link rendered as a trusted URL | Spoofing | Same allowlist. Also: never emit `ESC ]8;;` ourselves in Phase 1 (OSC 52 copy is a Phase 2 feature, LOG-11). |
| **Argument injection into the git subprocess** — a leading `-` in a user-supplied value is read as a flag | Tampering | Never interpolate strings into argv. `--limit`/`--skip` via `strconv.Atoi` + `strconv.Itoa`; `--max-count=<int>`. When revisions/paths are added, place them after `--` or after all options (`--end-of-options` cannot precede `--all` — verified). |
| **Path traversal into the watch set** — a crafted ref name escapes the repository | Tampering | Watch paths are derived only from `git rev-parse --absolute-git-dir` output and fixed literals, never from ref-name data. Ref names are only ever *displayed*, never used as paths. |
| **Repository mutation** — the tool writes `.git` (locks, index refresh, config) | Tampering | `GIT_OPTIONAL_LOCKS=0` on every invocation (verified to suppress the `git status` index refresh); `--no-pager` (verified to defeat `PAGER`/`GIT_PAGER`); no git subcommand that writes is ever invoked; a phase test asserts no `*.lock` files exist and that `.git/index` mtime is unchanged after a run. |
| **Credential-prompt hang** — git blocks waiting for credentials on a network-aware operation | Denial of service | `GIT_TERMINAL_PROMPT=0` in the child env. Phase 1 issues no network operations, so this is defence in depth. |
| **Event-storm resource exhaustion** — a reflog-heavy or rebase-heavy workload floods the watcher | Denial of service | Debounce coalescing; buffered watcher; bounded memory in the model (window is capped by `--max-count`). |
| **fd exhaustion as a silent failure** | Denial of service | Bounded watch set; surface `Add` failures per D-12 rather than degrading silently. |

**Security posture note for the planner:** the highest-value security work in this phase is *not* validating our own flags — it is recognising that **everything git returns is untrusted data**, including fields that appear structural (`%D` ref names) and including the graph prefix (validate it against the fixed alphabet as a cheap assertion). The one architectural decision that makes ROBUST-03 tractable is refusing git's coloured output entirely: no `%C()` in our format means there is exactly one code path that emits bytes to stdout, and it is ours.

## Sources

### Primary (HIGH confidence — first-party, read this session)
- `~/go/pkg/mod/github.com/fsnotify/fsnotify@v1.9.0/backend_kqueue.go` — l.336 `noteAllEvents`, l.337-345 `Add`/`os.Lstat`, l.342-345 missing-path error, l.486-495 watch removal on Rename/Remove, l.620-680 `dirChange`/`sendCreateIfNew`/`internalWatch` [VERIFIED: read this session]
- `~/go/pkg/mod/github.com/fsnotify/fsnotify@v1.9.0/fsnotify.go` — l.177-199 `Op` constants (Create/Write/Remove/Rename/Chmod) with their doc comments, l.233 `ErrClosed`, l.243 `ErrEventOverflow`, l.252/269/314/336/343 `NewWatcher`/`NewBufferedWatcher`/`Add`/`Close`/`WatchList` [VERIFIED: read this session]
- `~/go/pkg/mod/github.com/fsnotify/fsnotify@v1.9.0/CHANGELOG.md` — l.197 "kqueue requires a file descriptor for every file in a directory" and I.480/475/479 (macOS EINTR retry, unreadable-file skip) [VERIFIED: read this session]
- fsnotify GitHub Releases API, checked this session — v1.10.1 (2026-05-04), v1.10.0 (2026-04-29) with the #748 dangling-symlink `Add` fix and #740 fd-leak fix [VERIFIED: fetched this session]
- `go list -m github.com/fsnotify/fsnotify@latest` → `v1.10.1`; `go list -m -versions` → `… v1.9.0 v1.10.0 v1.10.1` [VERIFIED: run this session]
- git 2.50.1 man pages on this machine: `git-log` (`--graph` verbatim; PRETTY FORMATS `tformat:` verbatim; `--show-signature` verbatim), `gitrepository-layout` (`packed-refs`, `HEAD` symref), `git-update-ref`, `git(1)` [VERIFIED: read this session]
- Live kqueue spike, run this session: `/tmp/efx-spike/watch.py` + `/tmp/efx-spike/events.log` (516 events, 9 git operations, faithful emulation of fsnotify's macOS algorithm) and `/tmp/efx-spike/round2.sh` (format/split/edge-case/fd-scaling) [VERIFIED: run this session]
- `charmbracelet/x/ansi` v0.11.7 `width.go:10 Strip` and the `parser` package (ANSI state machine) — read to characterise the alternative sanitizer [VERIFIED: read this session]

### Secondary (MEDIUM confidence — referenced from official documentation)
- `https://git-scm.com/docs/git` (documents git 2.55.0) — `GIT_OPTIONAL_LOCKS` verbatim; `--no-optional-locks` as its CLI equivalent [CITED]
- `https://no-color.org/` — "Command-line software which adds ANSI colour to its output by default should check for a `NO_COLOR` environment variable that, when present and not an empty string (regardless of its value), prevents the addition of ANSI colour", and "User-level configuration files and per-instance command-line arguments should override the `NO_COLOR` environment variable", and that `NO_COLOR` does **not** disable bold/underline/italic [CITED]
- github.com/fsnotify/fsnotify issue #129 and the Hugo discourse thread — kqueue fd-per-file behaviour; fsnotify issue #54 — why FSEvents needs cgo and is not implemented [CITED via WebSearch]

### Tertiary (LOW confidence — WebSearch only, flagged for validation)
- Vendor-blog performance comparisons of FSEvents-cgo bindings vs fsnotify on macOS (latency/throughput figures). Not relied upon for any decision here; recorded only because they were encountered. The decision to forgo FSEvents rests on the cgo/static-binary constraint, not on these numbers.

## Metadata

**Confidence breakdown:**
- **Standard stack: HIGH** — one dependency, verified on the Go module proxy, with first-party source read; the git and toolchain version constraints are measured facts.
- **Architecture: HIGH on mechanisms, MEDIUM on constants** — the watch set, the fingerprint, the sentinel split, the split-on-first rule and the `tformat:` requirement were all demonstrated against real repositories this session. The debounce window (~100 ms) and the fd-budget policy are judgment calls with wide margins, flagged in the Assumptions Log.
- **Pitfalls: HIGH** — every pitfall in the numbered list is either a source-level fact with a file/line citation, a documented git behaviour quoted verbatim, or an observation recorded in the spike log. Pitfalls 6, 7, 10, 11 and 12 are the ones a plan most plausibly omits.
- **FSEvents fallback: HIGH** — settled negatively by the project's own locked constraints, independently corroborated.

**What might I have missed (self-review):**
- Repositories using the newer `reftable` ref backend were not available to test. The `for-each-ref` fingerprint should be backend-agnostic (it is a plumbing command, deliberately chosen for that reason), but the *watch set* may need a different directory under `reftable/`. The plan should include one discovery-time assertion that the expected ref directories exist and a diagnostic if they do not.
- Linked worktrees (`git worktree add`) put refs in the common dir. `git rev-parse --git-common-dir` exists (gitlglive uses it) but this phase's watch-set derivation was only exercised on ordinary repositories. If worktree support matters, the watch set must be built from `--absolute-git-dir` **and** `--git-common-dir`, as gitlglive does.
- Windows and Linux were not considered; this phase targets macOS (the user's environment) and the design degrades sanely on Linux (inotify semantics are *better* here), but the plan should not assume macOS behaviour is universal.

**Research date:** 2026-09-12
**Valid until:** ~2026-10-12 (30 days). Stable domain; the two items that could move are an fsnotify release touching the kqueue backend and a git release changing ref transaction behaviour. Re-check only if either is bumped.
