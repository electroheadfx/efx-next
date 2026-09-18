# Milestone v1.0.0 — Project Summary

**Generated:** 2026-09-18
**Purpose:** Team onboarding and project review

---

## 1. Project Overview

**efx-next** is a single Go binary providing a keyboard-driven TUI that runs in a terminal pane (typically a herdr pane). It keeps a developer's view of a repository continuously current: a live-updating git log, and a deterministic dashboard/recap of the project's GSD planning state (`.planning/`).

It succeeds an earlier Tauri/Rust desktop app (**efx-mux**, ~22k LOC, ~14 GB with dependencies) that became too expensive to maintain, and inherits the event-driven, zero-cost liveness model proven by the **gitlglive** zsh script.

**Core Value:** The project's state — live commits and GSD progress — is always visible and current in a narrow pane, without ever relaunching anything.

The recap answers the question *"where is this project and what's next?"* — wave-by-wave status, plan details, human checkpoints — rendered from GSD artifacts **without an AI call**.

### What v1.0.0 delivers

| | |
|---|---|
| **`efx-next`** | Interactive TUI: Log view by default, `Tab` switches to the recap, `?` help, `q` quits |
| **`efx-next log`** | Scriptable one-shot: bounded commit window as text, or `--json` for the machine contract |
| **`efx-next recap`** | Scriptable one-shot: parsed `.planning/` state as text, or `--json` |
| **Invariants** | Strictly read-only · zero polling · near-zero idle CPU · single static binary (no runtime dependency beyond system `git`) |

Five hard invariants were enforced holistically rather than pooled in a hardening phase: read-only git in Phase 1, sanitization at parse boundaries in Phases 1 and 3, terminal restoration in Phase 2, and the end-to-end soak in Phase 5.

---

## 2. Architecture & Technical Decisions

### The layering

```
cmd/efx-next          CLI: flag parsing, exit contract, mode dispatch
  ├─ internal/log     pure domain: bounded window, commit model       ┐
  ├─ internal/gsd     pure domain: .planning/ parse, derived state    │ no I/O beyond
  ├─ internal/measured pure domain: KPI values, exclusion chain       │ the declared seams
  ├─ internal/git     adapter: the only place a git process is spawned┘
  ├─ internal/render  ANSI/text presentation vocabulary
  ├─ internal/tui     bubbletea model, per-view ladders, golden harness
  ├─ internal/watch   fsnotify roots, bounded directory set, debounce
  └─ internal/follow  event loop: fingerprint gate → refresh
```

**The seam is `tui → domain → adapters`.** `internal/log`, `internal/gsd` and `internal/measured` are pure value packages that perform no I/O; `internal/git` owns every `exec.Command`; `internal/tui` derives nothing. This is what lets the JSON envelope, the text mirror and the screen agree — one derivation site, three consumers.

### Core technology choices

| Decision | Why |
|---|---|
| **Go single binary** (1.25.8 min, 1.27.1 toolchain) | Small static binary, low upkeep vs Tauri/Rust; `CGO_ENABLED=0` proven |
| **bubbletea / lipgloss / bubbles / glamour v2** (`charm.land/*/v2`) | v2 GA 2026-02-24; pure-value styles suit a zero-idle-CPU redraw model. All Charm modules locked to the v2 major together |
| **Shell-out to `git`, never go-git** | Identical semantics to the user's own aliases; drops a large dependency surface. `GIT_OPTIONAL_LOCKS=0` on every invocation |
| **fsnotify, directory watches only** | kqueue waits on `kevent` — no polling. Watch *directories*: kqueue drops a file watch on rename with no error, and git renames on every commit |
| **`bubbles/viewport`** | The one component giving both scroll axes with ANSI-aware cutting. Pan is `SetHorizontalStep` + `ansi.Cut`; no custom scroller |

### Architectural decisions that shaped the codebase

- **Zero timer polling, ever.** A 1 s "safety net" tick would break the core value and mask watcher bugs. Watcher health is made visible (degraded banner) and the manual refresh key `r` is the escape hatch.
- **Liveness gate = gc-invariant fingerprint:** `sha256(HEAD contents + 0x00 + for-each-ref)`. `git gc`/`pack-refs` rewrite the refs directory without changing observable state, so gating on the fingerprint makes those non-events instead of spurious refreshes. The same `HEAD`-fingerprint comparison carries the measured-KPI refresh trigger.
- **Read-only is proven on state, not intent.** Asserting absence of intent is unfalsifiable; lock-file walks, index/HEAD before-after comparison, and a recursive `.planning/` digest are checkable — and are asserted on every run path.
- **The parse boundary is the single sanitize site.** `encoding/json` escapes C0 but leaves DEL raw, so a presenter-level strip would remove the tool's own SGR styling and hide parse-boundary regressions.
- **Two-root watch set for linked worktrees.** Git writes a worktree's refs into the shared common dir, so a single-root watch silently misses them — discovered by code review in Phase 1, fixed by plan 01-05. `watch.Roots{GitDir, CommonDir}` validates every root before anything derives from it; an unusable root is a typed error, never a silently narrowed watch set.
- **Derived state is computed exactly once.** Phase/completion/position live in `internal/gsd`; presenters derive nothing. The recap UI renders the published model's exported grammar.
- **Additive growth:** the recap text mirror and JSON envelope grow by insertion only — no existing line's bytes change as new KPIs land. Golden frames and scripted consumers stay byte-stable.
- **Measured vs derived is a visible distinction.** A `counted` marker (a word, not a colour — the monochrome golden path must still distinguish them), a staleness age, and bordered KPI cards.
- **Configured commands are argv lists, never shell strings.** `.efx-next.yaml` at the worktree root (a separate read-only project file — `.planning/` is off-limits by contract). `build: go build ./...` is *refused* rather than passed to `/bin/sh`.
- **A refused configuration is stated, not dropped.** A binding is a promise to run something, so a config the loader rejected is a fact about the project — displayed above every recap body state, including `!valid`.

### Verification discipline

Every phase ran the full GSD gate set before completion:

| Phase | Verification | Security | UAT | Code review | UI audit |
|---|---|---|---|---|---|
| 01 Headless Foundation | ✅ passed 12/12 | ✅ 0 open | ✅ 2/2 | ✅ | — |
| 02 Live Log View | ✅ passed 33/33 | ✅ 0 open | ✅ 2/2 | ✅ | ✅ |
| 03 GSD Parser | ✅ passed 33/33 | ✅ 0 open | ✅ 1/1 | ✅ | — |
| 04 Recap Dashboard | ✅ passed 12/12 | ✅ 0 open | ✅ 6/6 | ✅ | — |
| 05 Measured KPIs | ✅ passed 62/62 | ✅ 0 open | ✅ 14/14 | ✅ | ✅ |

**152 must-have truths verified across the milestone, 0 open threats, 23/23 UAT items passed.** Two phases (01, 05) went through a `human_needed → passed` re-verification cycle; Phase 05 closed a UAT-reported layout reversal (G-05-1) with two dedicated gap-closure plans.

---

## 3. Phases Delivered

| Phase | Name | Status | One-Liner |
|---|---|---|---|
| 1 | Headless Foundation | ✅ Complete 2026-09-13 | Git seam, bounded-window data model and event-driven watcher, exposed as a scriptable `efx-next log` |
| 2 | Live Log View | ✅ Complete 2026-09-14 | Keyboard-driven, narrow-pane commit log that keeps itself current without relaunching |
| 3 | GSD Parser (Headless) | ✅ Complete 2026-09-14 | Deterministic, tolerant parser for `.planning/` artifacts, exposed as `efx-next recap --json` |
| 4 | Recap Dashboard & Derived KPIs | ✅ Complete 2026-09-15 | Waves → phases → plans drill-down, live `.planning/` refresh, progress and error KPIs from artifacts |
| 5 | Measured KPIs & Hardening | ✅ Complete 2026-09-16 | Lines of code, git state, on-demand build/test command with provenance, plus soak/leak guarantees |

### Phase 1 — Headless Foundation (5 plans)

Sequenced risk-first: the two dangerous unknowns (kqueue watcher semantics on `.git`, reading `.planning/` mid-agent-write) were retired headlessly before any UI could make them hard to debug.

- **01-01** — Bounded `log --json` envelope; torn-read-safe `GuardedExtract` (sha256 fingerprint, 4 attempts); lg1 text mirror; sanitize-at-parse; pinned git env. `--limit`/`--skip` count *commits*, not rendered rows, and `--skip` never reaches git (replay-from-root then window).
- **01-02** — Bounded directory-only watch set; 100 ms debounce + fingerprint gate (exactly one refresh per observable change); `--follow` surfaces (NDJSON / TTY / loud watcher-death). The debounce is an unexported constant, deliberately not a flag or env override.
- **01-03** — Adversarial proof: hostile-content matrix, frozen CLI/exit-code contract, read-only invariant, static single-binary promise.
- **01-04** *(gap closure)* — Watch coverage for nested ref namespaces; `Create`-time extension; `watch.Diagnostics()` on stderr.
- **01-05** *(gap closure)* — Linked-worktree common-dir coverage: two-root watch set, canonicalised roots, containment guard.

### Phase 2 — Live Log View (6 plans)

- **02-01** — TUI skeleton end to end: offline Charm v2 dependency set, AltScreen Log view, terminal restore on `q`/SIGINT, `?` help, golden-frame harness, below-floor guard. PTY tests use `/usr/bin/script` only — no `creack/pty` dependency enters `go.mod`.
- **02-02** — Search seam: argv-only `git.SearchSpec` with `--fixed-strings`; `SearchArgs` delegates its budget to `LogArgs` so the unfiltered traversal stays byte-identical to Phase 1's.
- **02-03** — Commit-indexed cursor, page/half-page jumps, viewport-derived load sizing, root detection, one-load-in-flight.
- **02-04** — Pinned gutter and horizontal pan: graph and selection stay pinned while only the line body pans; `[<]N/M[>]` counter; full/compact tiers down to the 24×4 floor.
- **02-05** — Freeze while reading old history, `+N new` counter with single-action jump, 60 s label-only ticker, degraded / reduced-coverage banners with `r` as rebuild path.
- **02-06** — `/` filter prompt with `author:`/`path:` prefix grammar over one git traversal, live filter lens, zero-match state, OSC 52 copy.

### Phase 3 — GSD Parser (5 plans)

- **03-01** — `internal/gsd` domain tier; canonical-key inventory across both ROADMAP layouts and per-milestone files; the bounded read-only walk.
- **03-02** — Plan/summary predicates ported from efx-mux's `plan-scan.cjs`; pairing by canonical stem; full frontmatter decode with both `must_haves` shapes; superseded/blocked semantics.
- **03-03** — VERIFICATION/UAT decode; `vocabulary.go` as the single classification authority; per-phase and project flag roll-ups.
- **03-04** — Degradation matrix over every damage class; the 64 KB frontmatter cap; symlink refusal; the billion-laughs alias-bomb assumption retired by *measurement*.
- **03-05** — Sectioned text mirror with derived position; CLI-contract and read-only rounds for the new subcommand; offline dependency-graph check; real-tree inventory runs against this repo and the efx-mux predecessor.

### Phase 4 — Recap Dashboard & Derived KPIs (6 plans)

- **04-01** — `Tab` view switch; per-view hint ladders; empty state as a state (an existing `.planning/` with zero phases renders the ordinary report).
- **04-02** — Enter/Esc drill-down across root → phase → plan levels; collapsible wave groups; per-level cursor and scroll state.
- **04-03** — Metrics tier: `Coverage`, zero-plan answer, three-valued declared-counter parse, project and per-phase divergence rules.
- **04-04** — The planning watcher: debounced, poll-free, keep-last-good on torn parse.
- **04-05** — KPI lines on every recap level with inline dim divergence annotations and attention roll-ups.
- **04-06** — Test substrate: the real `.planning/` fixture tree and the recap golden harness.

### Phase 5 — Measured KPIs & Hardening (12 plans + 5 gap-closure plans)

- **05-01** … **05-07** — Git state, commit-scoped tree walk with batch blob reader, the `.efx-next.yaml` command runner, the lines-of-code figure, the Measured section, build/test keys and the output page, and the soak/orphan/read-only rounds. The soak found a real leak (`.git/packed-refs.lock`).
- **05-08** *(gap)* — State the retained failures: refused configuration and failed refreshes.
- **05-09** *(gap)* — The `exclude:` contract: file-shaped entries honored, README example tested end to end.
- **05-10** *(gap)* — Three warnings: caller deadline vs runner timeout (`WithTimeoutCause`/`context.Cause`), plan-level index resolution, truncated-line reporting.
- **05-11** *(UAT gap)* — The Measured block becomes the KPI surface: bordered cards, isolated figures, regenerated frames.
- **05-12** *(UAT gap)* — The two-column root: KPI block beside Position, remaining sections distributed.

---

## 4. Requirements Coverage

**29/29 v1 requirements complete.** No partial, no unmet.

### CLI (3/3)
- ✅ **CLI-01** — `efx-next` opens the interactive TUI with the Log view by default, `?` help and manual refresh
- ✅ **CLI-02** — Scriptable `efx-next log` / `efx-next recap` with text and JSON usable outside a TTY
- ✅ **CLI-03** — Single self-contained binary, no runtime dependency beyond system `git`

### LOG (11/11)
- ✅ **LOG-01** Bounded first window (never loads full history) · **LOG-02** Auto-refresh within ~1 s, zero polling, ~0 idle CPU
- ✅ **LOG-03** Incremental paging through full history · **LOG-04** Cursor: steps, page/half-page, `g`/`G`, return-to-HEAD
- ✅ **LOG-05** Horizontal scroll with graph and selection pinned · **LOG-06** Explicit edge markers + position counter
- ✅ **LOG-07** Narrow-pane tiers with a 24×4 floor and guard message · **LOG-08** Live arrivals never move the view, `+N new` counter
- ✅ **LOG-09** Relative timestamps stay fresh without git events · **LOG-10** Server-side search/filter over all history
- ✅ **LOG-11** OSC 52 copy of the hash with in-frame confirmation

### RECAP (5/5)
- ✅ **RECAP-01** Deterministic `.planning/` parse, no AI, no network · **RECAP-02** Wave → phase → plan drill-down
- ✅ **RECAP-03** Debounced auto-refresh on `.planning/` changes · **RECAP-04** Tolerant parsing (torn/malformed never blanks the view)
- ✅ **RECAP-05** Graceful degradation outside GSD projects

### KPI (6/6)
- ✅ **KPI-01** Progress with one documented precedence rule, divergences as diagnostics · **KPI-02** Lines of code from git-tracked files, cached by commit
- ✅ **KPI-03** Verification failures / human checkpoints / blocked UAT auto-refreshed · **KPI-04** Git state (conflicts, modified/untracked)
- ✅ **KPI-05** On-demand build/test command, argv-only, timeout + process-group kill, bounded output · **KPI-06** Provenance and staleness on every KPI

### ROBUST (4/4)
- ✅ **ROBUST-01** Terminal state always restored (quit and crash) · **ROBUST-02** No goroutine/fd leaks under soak
- ✅ **ROBUST-03** Untrusted content sanitized at parse boundaries · **ROBUST-04** Strictly read-only toward repo and `.planning/`

### Deliberately deferred to v2

`ATTN-01/02` attention queue & next-action · `VIEW-01/02/03` commit detail, working-tree diff, code viewer · `LINK-01/02` milestone grouping, commit↔plan links · `HIST-01` path-scoped history · `WRIT-01` write-back from the TUI.

### One requirement still open

- ⚠️ **Log follower inside a linked worktree** (emerged in Phase 1, tracked in PROJECT.md § Active). The two-root watch layout and its containment rules landed in 01-05 and the CLI worktree-root routing is closed; the remaining gap is the interactive follower path in a linked worktree. Not a v1 blocker; carried forward.

### No milestone audit exists

This milestone was never run through `/gsd-audit-milestone` — no `v1.0.0-MILESTONE-AUDIT.md` exists. Coverage above is read from `.planning/REQUIREMENTS.md`'s traceability table (all 29 rows `Complete`) and the five `VERIFICATION.md` reports (all `passed`).

---

## 5. Key Decisions Log

The canonical log lives in `.planning/PROJECT.md` § Key Decisions (34 rows). The highest-leverage ones, by phase:

### Foundational (Phase 1)

| Decision | Rationale |
|---|---|
| Two-valued exit contract: 0 success (incl. unborn HEAD), 1 for every rejection | A script branches on one condition; rejected-flag paths are proven to spawn no `git` process at all |
| Liveness gate is a gc-invariant fingerprint `sha256(HEAD + 0x00 + for-each-ref)` | `git gc`/`pack-refs` become non-events instead of spurious refreshes |
| A failed watch-set extension is watcher death, never a silently narrowed set | Degrading quietly would make the tool look live while it had stopped observing |
| Watch coverage is repository-derived and bounded (`maxNamespaceDepth=8`) | Build-time-only coverage missed namespaces created at runtime |
| Watch the git common dir as a second root | A single-root watch silently misses refs written into the shared common dir |

### Log view (Phase 2)

| Decision | Rationale |
|---|---|
| lipgloss pinned to **v2.0.5** (not v2.0.6) | The local module cache holds only the `.mod` of v2.0.6 — the pin keeps `go get` offline-safe |
| New commits never move a scrolled-away view; the `+N new` invariant is enforced on *every* route back to the top | Without compensation a prepend shifts the band; without the invariant the counter lies after a non-`g` return |
| The filter is a **lens, not a snapshot** | A snapshot would silently diverge from the live log the moment a commit arrives |
| Pan is pad-to-pin: every content line padded by exactly the gutter width | The counter's `M` and the pan clamp derive from the same lines and cannot disagree |
| OSC 52 confirmation asserts **emission**, not delivery; clears on state change, never on a timer | Clipboard delivery is environment-dependent; a timer would make the confirmation stateful for no gain |

### Parser (Phase 3)

| Decision | Rationale |
|---|---|
| The recap publishes its own `recapSchemaVersion 1`, never derived from `render.SchemaVersion`; collections marshal `[]`, never `null` | A scripted consumer needs a stable envelope independent of the renderer |
| Every unknown value owes exactly one low-severity vocabulary problem; **an absent value owes none** | Drift must be visible but never fatal — and absence is state, not damage |
| The walk refuses symlinked entries and caps artifacts at 64 KB | The parser reads untrusted trees; refusing symlinks keeps every read inside the planning root |
| Declared (ROADMAP) vs proven (artifacts) counts stay separate | A phase whose only plans are superseded reports incomplete, not vacuously complete |

### Dashboard (Phase 4)

| Decision | Rationale |
|---|---|
| The recap UI derives nothing: the root renders the published model's exported grammar | One derivation site means the JSON envelope, the text mirror and the screen cannot disagree |
| A collapsed wave header keeps its wave number and plan count | Folding hides the plans, never the magnitude |
| Divergences are counts-based and one shape: `DeclaredPlans <= 0` means unclassified; the completion claim publishes both sides as `X/1` | Keeps the presenter free of comparison logic and the zero case honest instead of noisy |
| The planning watcher keeps-last-good; `planningErr` retires only on a successful registration | A torn write during agent work must degrade the badge, not blank the view |

### Measured KPIs (Phase 5)

| Decision | Rationale |
|---|---|
| Measured block **leads the recap root** as bordered KPI cards; the root folds to two columns at ≥60 cells | The user's UAT (G-05-1) superseded the pinned "reserve the band for after Attention" decision: measured KPIs are the headline, not a footnote |
| The fold threshold is one shared constant governing both the help overlay and the recap root; colour is never the only signal | One boundary cannot drift from itself; the monochrome golden path must still distinguish measured from derived |
| Below the threshold the root stacks Measured, Position, Phases, Attention, and narrow frames stay byte-identical | The narrow herdr pane is the primary environment; a fold that changed the narrow tier would be a regression dressed as a feature |
| The measured command lives in a separate read-only `.efx-next.yaml`, never `.planning/config.json`; it is read once and never re-read | `.planning/` is read-only by contract; a binding is a promise to run something |
| A non-zero exit and a timeout are **results, not errors** | Only a cancelled context returns an error — a figure from a stream cut short cannot say how much of its evidence is missing |
| A file the counter could not read in full contributes nothing to any total | A truncated count is not a smaller count, it is a wrong one |
| The provenance marker is the word `counted`, not a colour | The monochrome golden path must distinguish measured from derived figures |

---

## 6. Tech Debt & Deferred Items

### Accepted, documented, not fixed

| Item | Detail |
|---|---|
| **Dates bypass sanitization** (Phase 1) | Parse-side data quality. Measured: 0 ESC bytes present. Accepted rather than fixed — two of the three sibling issues in this family were fixed in Phase 2. |
| **Recap fold default is expanded** (Phase 4) | The user prefers waves collapsed by default. Routed as a `## Deferred Follow-Ups` entry in `04-UAT.md`; flip via `/gsd-quick`, not a phase-04 gap. |
| **`measuredRunLine` unguarded write** (Phase 5, WR-01) | `internal/tui/recap.go:1803-1809` writes through `rows[at]` while `render.Box` returns nil for width ≤ 0. Unreachable today (the saving invariant lives in `syncRecap`), accepted in UAT test 14. A one-line guard is the cheap hardening for whichever plan next touches `recap.go`. |
| **One recorded malformed frontmatter** (Phase 3) | `.planning/phases/02-live-log-view/02-06-SUMMARY.md` — a backtick-leading plain scalar. Published as a `malformed-frontmatter@high` problem, proven identical at the phase's base commit, deliberately not fixed so Phase 2's coverage fingerprint is not perturbed. |
| **`SeverityMedium` declared but unused** (Phase 3) | Ranked and asserted by `TestSeverityLadder`, reserved for a future dangling-reference rule; emitted by no rule in v1. |

### Open follow-ups from the post-gap-closure UI audit (Phase 5)

Five layout findings recorded in `05-measured-kpis-hardening/deferred-items.md` as W-10…W-14 — all routed through `/gsd-quick` as design feedback, **not** phase gaps:

- The 60–78-cell fold's ratio is not a floor (both columns narrower than the git figure needs)
- Attention sits below the 45×24 band with no affordance
- Folded continuations drop the row indent
- The cue marker replaces a selected run card's left rail
- `measuredMarker`'s doc plus `05-06-SUMMARY.md:253` still contradict the UAT-accepted marker-less run row

### Notable in-flight findings worth knowing

- Three design-polish quicks (260916-bej / -il5 / -oil) plus two fix quicks (-rxc / -sex) reshaped the three recap surfaces **after** Phase 5's verification: per-block dashboards with Tab focus, end-to-end mouse support, and band ratios re-cut. The tests and goldens were regenerated deliberately in each.
- The soak (05-07) found and closed a real descriptor leak (`.git/packed-refs.lock`) that no unit test had caught — the argument for keeping the soak in the milestone.

---

## 7. Getting Started

### Run it

```sh
go build ./cmd/efx-next     # produces ./efx-next
```

Then, from anywhere inside a git repository:

```sh
./efx-next                  # the interactive view
./efx-next log              # the log, once, as text (--json for the machine contract)
./efx-next recap            # the planning recap, once, as text
```

`Tab` switches between the log and the recap, `?` opens the key overlay, `q` quits. Mouse capture is deliberately left off so the terminal's own select-and-copy keeps working (cell-motion reporting only: click focuses and selects, wheel scrolls, no hover). `--color auto|always|never` overrides the colour decision.

**Requires Go 1.25.8 or newer** (glamour v2's own requirement; 1.27.1 recommended).

### Key directories

| Path | What lives there |
|---|---|
| `cmd/efx-next/main.go` | The whole CLI: flags, exit contract, mode dispatch |
| `internal/log/` | Pure domain — bounded commit window, model, sentinel-token ingestion |
| `internal/gsd/` | Pure domain — `.planning/` parse, classification, derived state, KPIs |
| `internal/measured/` | Pure domain — KPI values, exclusion chain, language resolver |
| `internal/git/` | **The only place a git process is spawned** (plus the batch blob reader) |
| `internal/watch/` | fsnotify roots, bounded directory set, containment guards |
| `internal/follow/` | The event loop: debounce → fingerprint gate → refresh |
| `internal/tui/` | bubbletea model, per-view ladders, `testdata/*.golden` frames |
| `internal/render/` | The ANSI/text vocabulary (`Style`, the 7 SGR constants, box drawing) |
| `test/` | Cross-cutting e2e: CLI contract, hostile content, read-only, soak, PTY, worktree root |

### Tests

```sh
go test ./...                                    # unit + golden frames
go vet ./...
```

65 test files, ~33.6k lines. Test categories worth knowing:

- **Golden frames** (`internal/tui/testdata/*.golden`) — byte-exact frames at 80×24, 45×24, 30×10, 24×4. Regenerate deliberately with `-update`; never casually.
- **PTY tests** — use `/usr/bin/script` with a pidfile, never a PTY library dependency.
- **`test/live_tree_test.go`** — parses **this repository's own `.planning/`** and asserts specific known literals. It will fail when the planning tree changes shape; that is by design (it is the canary that proved several parse regressions).
- **`test/readonly_test.go`, `test/static_binary_test.go`, `test/network_test.go`** — the three invariants, asserted rather than asserted-by-intent.

### Where to look first

1. **`README.md`** — the user-facing contract, including the `.efx-next.yaml` semantics and the "what the tool executes" trust statement.
2. **`.planning/PROJECT.md` § Key Decisions** — the canonical decision log (34 rows with rationale and phase attribution).
3. **`.planning/ROADMAP.md`** — phase goals, success criteria and plan listings.
4. **`internal/follow/`** — the liveness heart of the tool; understanding this first makes the rest obvious.
5. **`05-VERIFICATION.md`** — the deepest of the five verification reports (62 must-haves) and the best single sample of the project's verification standard.

---

## Stats

- **Timeline:** 2026-09-12 → 2026-09-16 (5 days)
- **Phases:** 5 / 5 complete · **Plans:** 34 / 34 executed (29 planned + 5 gap-closure)
- **Commits:** 376 (single contributor: Laurent Marques)
- **Files changed:** 588 (+116,494 / −4,692) — *this includes the vendored `.claude/gsd-core/` workflow tree (326 md, 71 cjs, 27 js) alongside product code*
- **Product code:** 124 `.go` files, ~54.7k lines total (`cmd/` + `internal/` + `test/`)
  - of which **tests: 65 files, ~33.6k lines**
- **Packages:** 1 command + 8 `internal/` packages + 1 test package
- **Verification:** 152 must-have truths verified · 0 open security threats (ASVS L1) · 23/23 UAT items passed
- **Quick tasks:** 9 completed (1 in Phase 2, 1 re-measurement, 7 UI design/polish rounds)
- **Dependencies:** 8 direct (`bubbletea`, `bubbles`, `lipgloss`, `x/ansi`, `fsnotify`, `yaml/v3`, `x/term`, `gocloc`) — **no glamour, no chroma**: the recap structured-renders artifact data, and glamour is reserved for the v2 file viewer; `CGO_ENABLED=0` static binary, offline `GOPROXY=off` build verified

---

*Generated from `.planning/` artifacts: PROJECT.md, ROADMAP.md, REQUIREMENTS.md, STATE.md, and all phase CONTEXT/VERIFICATION/UAT/SECURITY/SUMMARY files.*
