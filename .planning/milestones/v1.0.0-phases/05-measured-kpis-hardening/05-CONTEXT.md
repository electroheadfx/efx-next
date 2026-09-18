# Phase 5: Measured KPIs & Hardening - Context

**Gathered:** 2026-09-15
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 5 delivers the **measured half** of the recap's KPI surface, on top of the Phase-4 sectioned report and its reserved slot, plus the end-to-end hardening guarantee. In scope: KPI-02 (lines of code from git-tracked files, vendor/generated/minified excluded, cached by HEAD sha, computed off the UI thread), KPI-04 (git state — conflicts, modified/untracked counts, refreshed automatically without polling), KPI-05 (on-demand build/test error count: per-project configured command, argv with no shell, explicit key press, non-blocking, timeout + process-group kill on quit, bounded output, visible last-run time and classification method), KPI-06 (every KPI visibly sourced as derived or measured; measured values display staleness), ROBUST-02 (no goroutine or file-descriptor leaks under soak), the new read-only project config file `.efx-next.yaml`, and the **build/test output page** (the new navigation level that shows the bounded captured output). Out of scope: growing the headless surfaces with measured values (`recap --json` and the text mirror stay pure `.planning/` reads — a deliberate decision below), the test/file-coverage KPI carried over from Phase 4 (no requirement owns it; see Deferred), any v2 item (VIEW-*, ATTN-*, LINK-*, WRIT-*), and any new view beyond the build-output page.

</domain>

<decisions>
## Implementation Decisions

### Already locked upstream (do not re-litigate)
- Derivation happens once inside `internal/gsd`; presenters derive nothing (Phase 3 D-01, Phase 4 D-12). New measured values are published on the model and rendered, never computed in the view.
- Zero timer polling, ever. Read-only toward the repository and `.planning/` — every git invocation sets `GIT_OPTIONAL_LOCKS=0`. No mouse capture. English UI labels.
- The recap root IS the sectioned report (Position / Phases / Attention) and Phase 4 reserved the measured position after Attention (`recapMeasuredPosition()`, `internal/tui/recap.go:1315`) — it renders nothing today, guarded by a test asserting zero rows. Phase 5 fills it in the neighbours' section shape.
- Quiet-by-default state: the footer state zone appears only when abnormal and is always loud; cleared by state change, never by a timer (Phase 2 D-14).
- The recap's planning watcher lives only while the recap view is visible, is torn down on exit, and `r` is the universal "fix my view" escape hatch that forces an immediate re-parse (Phase 4 D-14, Phase 2 D-13).
- Published contracts grow by insertion only: the text mirror and JSON envelope stay byte-stable (Phase 4); measured values do **not** enter either (D-12 below).
- The HEAD fingerprint gate (sha256 of HEAD contents + refs, gc-invariant) is the established liveness primitive (Phase 1).

### The project config file
- **D-01:** The per-project build/test command lives in **`.efx-next.yaml` at the repository root** — not `.planning/config.json` (GSD's own schema, off-limits under the read-only invariant), not JSON. YAML costs no new dependency: `go.yaml.in/yaml/v3` is already a direct `go.mod` entry. The file is the user's, committable, and read-only to the tool. — **Reversibility:** costly — the path and format are a user-facing contract; every existing config file, the docs and the loader break if it moves.
- **D-02:** The config declares **named commands**: `build:` and `test:`, each an **argv list with no shell** (KPI-05's letter). One key per command, one measured line per command. A single entry could not chain build+test without a shell, which the requirement forbids. — **Reversibility:** costly — the schema and the key bindings become muscle memory and a documented contract.
- **D-03:** **No config means no feature**: without `.efx-next.yaml` (or without a given command's entry) the build/test bindings do not exist at all — absent from the footer ladder, absent from the `?` overlay, absent from the measured section. The quiet-by-default philosophy taken to its conclusion: a repo without a config is a repo without the feature.
- **D-04:** A `timeout:` key (per command, or shared) overrides a **120 s default**. The default covers ordinary repos; the key exists so a slow project build is not killed by a number the user cannot change.
- **D-05:** The command value is **trusted, user-owned code execution** — the tool never sandboxes it, never infers it, and never runs anything the user did not write into their own config. This must be stated in the docs/copy (the ROADMAP's research flag names this explicitly); it is not a validation feature.

### Error classification (KPI-05)
- **D-06:** Errors are counted by a **generic default rule** — diagnostic lines matching the common shapes (`file:line:col:` as emitted by gcc/clang/go/tsc, `error[` as emitted by rustc), deduplicated — with an **optional `error_pattern:` regex** in the YAML for projects whose output the default reads wrong. The binary carries no language table to maintain (the maintainability constraint), and the tree-of-parsers approach was rejected for exactly that churn. — **Reversibility:** costly — the rule defines the published meaning of the number; changing it later silently redefines every historical reading.
- **D-07:** The run keeps a **bounded head of the output** (the first N error lines, N fixed by planning) and the count; **Enter on the measured line opens a dedicated full-screen page** listing them, reusing Phase 4's level model (D-01: full-screen levels replace each other, Enter descends, Esc ascends). — **Reversibility:** costly — adding a member to the level model re-touches navigation, the key router, per-level state and the golden fixtures if it is ever removed or reshaped.
- **D-08:** A build/test result is invalidated by a **git event** (the Phase-1 HEAD fingerprint — a commit/checkout marks it stale) **and** by age. Uncommitted edits do not invalidate it (see D-10: there is no working-tree observation, and pretending otherwise would be a lie the tool cannot detect cheaply).
- **D-09:** The **classification method renders on the measured line itself** (`test: 3 errors · generic · 2m ago`) — KPI-05's "classification method visible" satisfied at the point of reading, not one Enter away. The recap wraps everywhere (Phase 4 D-04), so the extra width costs vertical space, not information.

### Git state (KPI-04)
- **D-10:** The counts refresh on **git events (the HEAD fingerprint gate — index churn is already observed by the per-worktree git-dir watch), on entry into the recap view, and on `r`**. **No working-tree watcher is added**: on kqueue every watched directory costs one fd, a bounded watch would be silently partial, and a partial count is worse than an acknowledged-lagging one. Zero polling stays absolute. — **Reversibility:** costly — this fixes the liveness contract for working-tree facts (no second watcher class, no new fd budget, no new degraded state); reversing it re-opens the watcher architecture and its loudness rules.
- **D-11:** The three numbers mean: `modified` = **every path that differs from HEAD**, staged ∪ unstaged, deduplicated by path (the intuitive "files that moved since the last commit"); `untracked` = the count of `??` entries, one per entry (an untracked directory counts once); `conflicts` = the unmerged set. Not the raw porcelain buckets, and not `--untracked-files=all` (which would let an unignored `node_modules` explode the counter). — **Reversibility:** costly — the published meaning of three displayed numbers; a later reinterpretation re-teaches every reader.
- **D-12:** **Conflicts are loud**: the figure renders in the error register as soon as it is non-zero and stays quiet at zero — Phase 2 D-14's rule applied to a state that blocks the user. They are not promoted into the Attention section, which stays the domain of artifact-derived facts (mixing sources would blur KPI-06's provenance story).

### Reach, LOC, and provenance (KPI-02, KPI-06)
- **D-13:** **The measured values are dashboard-only.** `efx-next recap --json` and the text mirror stay deterministic, cheap, git-free reads of `.planning/`; no measured field enters either. The five success criteria all say "the dashboard shows", and growing the JSON would make the agent-facing surface slow (reading and counting every tracked file) and working-tree-dependent. — **Reversibility:** costly — this fixes what `recap` promises (a planning-only read with a stable cost profile); reversing it changes a published surface's behaviour and cost.
- **D-14:** LOC counts the **blobs of HEAD** (`git cat-file --batch` fed by `git ls-files`), never the working tree: the number then describes exactly the commit it is cached against, coherent with KPI-02's "cached by HEAD sha" key, and it moves only when HEAD moves — which is exactly when our refresh fires (D-10). Counting the working tree would change the value without changing the cache key, and nothing in our liveness model would observe the edit. — **Reversibility:** costly — the cache contract and the meaning of the number are both fixed by this choice.
- **D-15:** The LOC figure is produced by **gocloc v0.7.0**, analyzing each blob in memory via `AnalyzeReader(filename, language, io.Reader, opts *ClocOptions) *ClocFile` (fields `Code`, `Comments`, `Blanks`), with the language resolved from the path through the package's exported `Exts` map / `NewDefinedLanguages()`. The KPI line carries the **three-column split**: `loc 8,000 code · 2,500 comment · 1,845 blank` — "lines of code" that includes comments would be the approximate number this phase exists to replace.
- **D-16:** Exclusions combine **built-in path defaults** (`vendor/`, `node_modules/`, `third_party/`, `dist/`), **filename suffixes** (`*.min.js`, `*.min.css`, `*.pb.go`, and the like), **content marker detection** (`Code generated … DO NOT EDIT`, `@generated`) — free because every blob is already streaming through — and an optional **`exclude:`** key in the YAML for what the defaults miss. This covers all three cases KPI-02 names (vendor by path, minified by suffix, generated by content).
- **D-17:** KPI-06's provenance rule: **derived and measured values are visibly distinguished on the sectioned report**, and every measured value carries its own age (the build/test line carries the last-run time, D-09; LOC is tied to the HEAD it was computed from; git state carries the age of its last refresh). The exact marker vocabulary is design/planning work, not a new mechanism.

### Hardening (ROBUST-02)
- **D-18:** The soak proof covers the three long-lived subprocess/watcher surfaces this project owns — the git follower, the planning watcher (created and destroyed per recap entry, Phase 4 D-14), and the on-demand command (process-group kill on quit, no orphan) — by observing goroutine and file-descriptor counts across repeated commits, checkouts, view switches and command runs with the watcher still firing at the end.

### Claude's Discretion
- The key letters for `build` and `test`, their placement in each view's hint ladder and in the `?` overlay; the exact measured-line wording, ordering within the section, and column widths.
- The bound N on retained output lines; the error-pattern set of the generic rule beyond the two named shapes; the dedup rule's exact predicate.
- The provenance marker vocabulary of D-17, the staleness literal, and the conflict register's exact styling.
- The mechanism of the config load (when `.efx-next.yaml` is read, how a changed file is noticed — a git event is not guaranteed), the argv shape validation, and the timeout's parse format (`120s`, `2m`).
- The soak's verification mechanics (an instrumented Go test versus a scripted UAT run) and its pass thresholds.
- The guard, if any, for a slow `git status` on a very large repository.
- Whether the LOC computation is scheduled eagerly on recap entry or lazily on first render, given it is off the UI thread either way.
- The measured section's exact heading and the phase/plan levels' treatment of repo-global measured values (root-only versus repeated).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Project & requirements
- `.planning/PROJECT.md` — constraints (read-only, zero polling, narrow panes, maintainability), Core Value, Key Decisions table.
- `.planning/REQUIREMENTS.md` — KPI-02, KPI-04, KPI-05, KPI-06, ROBUST-02 (this phase); the Out of Scope table (no timer-polling fallback, no mouse capture).
- `.planning/ROADMAP.md` — Phase 5 goal + the five success criteria; cross-phase guardrails (zero timer polling, watch directories never files, structured rendering); the Phase 5 research flag (config location + the trusted-command documentation duty).
- `.planning/STATE.md` — the recorded blocker this phase resolves (Phase 5 command config location) and the toolchain/module-cache notes.

### Prior phase decisions (inherit, don't re-litigate)
- `.planning/phases/04-recap-dashboard-derived-kpis/04-CONTEXT.md` — D-09 (the derived value is THE number), D-10 (the root IS the sectioned report), D-12 (derive once in `internal/gsd`), D-13 (the reserved measured slot), D-14 (planning watcher lifetime), D-15/D-16 (keep-last-good; `updating…`/`stale`), D-17 (identity-preserving refresh).
- `.planning/phases/02-live-log-view/02-CONTEXT.md` — D-12 (degraded banner), D-13 (`r` escape hatch), D-14 (quiet-by-default footer), D-11 (pan model, log-only).
- `.planning/phases/02-live-log-view/02-UI-SPEC.md` — the footer zones, tier ladder, help-overlay groups and state-zone literals the measured lines extend.
- `.planning/phases/01-headless-foundation/01-CONTEXT.md` — the fingerprint gate, the read-only invariant, the two-valued exit contract, the exec environment discipline.
- `.planning/phases/03-gsd-parser-headless/03-CONTEXT.md` — D-01 (derivation once), D-13 (flags roll-ups), the sectioned-report mockup.

### The code this phase extends
- `internal/tui/recap.go` — `recapMeasuredPosition()` (the reserved slot, line ~1315) and its call site in the root rows assembly (~line 849); `recapSectionHeader`, the per-level body builders.
- `internal/tui/recap_test.go` — the test asserting the reserved slot renders no rows (T-04-22); the golden-frame conventions.
- `internal/gsd/model.go`, `internal/gsd/flags.go`, `internal/gsd/metrics.go` — the published-model shapes a measured value type follows (value types, "never nil" slices, documented-for-copy semantics).
- `internal/tui/keys.go` — the single `KeyMap` binding source (footer ladder + help overlay); reserved-but-unwired bindings live here.
- `internal/tui/model.go`, `internal/tui/live.go`, `internal/tui/recapsource.go` — the update loop, the source lifecycle the on-demand command parallels, and the state zone.
- `internal/git/log.go` — the `exec.CommandContext` + `GIT_OPTIONAL_LOCKS=0`/`GIT_PAGER`/`GIT_TERMINAL_PROMPT` env pattern every new traversal reuses; `internal/git/discover.go`, `internal/git/refs.go` — discovery, `HeadSHA`, the fingerprint.
- `internal/watch/watchset.go` — the watch set (the per-worktree git dir's index churn is already observed; the working tree is deliberately not).
- `internal/render/recap_text.go`, `internal/render/recap.go` — the mirror grammar and JSON envelope that stay untouched this phase (D-13).
- `internal/log/window.go` — the `Slice` shape (`flags.go` mirrors it) as the precedent for a new model type.
- `cmd/efx-next/main.go` — `runTUI`, the subcommand switch, and the only `os.Exit` site.

### Tooling & dependencies
- `.claude/CLAUDE.md` — the stack table (gocloc v0.7.0 listed for exactly this KPI), the "What NOT to Use" table, the offline/toolchain constraints.
- `go.mod` — `go.yaml.in/yaml/v3` is already a direct dependency; **gocloc is not yet in the local module cache**, so the plan must account for a one-time fetch that keeps the offline build green afterwards.
- `.claude/gsd-core/references/planner-reversibility.md` — the reversibility taxonomy used above.

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/git` — `Discover`, `HeadSHA`/`HeadSHAIn`, `RefsList`, `CommonDir`, `Extract`, and the exec-env discipline: every new traversal (`ls-files`, `cat-file --batch`, `status --porcelain`) rides this seam rather than `os/exec` at a call site.
- The Phase-1 fingerprint gate — already recomputed on every refresh; D-08's "git event invalidates a measured result" needs no new detection.
- `internal/tui/recapsource.go` — the planning source's lifetime model (created on entry, torn down on exit, posts into the update loop) is the shape the on-demand command's lifecycle follows.
- `recapMeasuredPosition()` (`internal/tui/recap.go:1315`) — the reserved slot; its guard test (`TestRecapMeasuredPositionRendersNothing`-style, T-04-22) must be deliberately rewritten, not deleted, when the slot fills.
- `internal/render` — `Profile`/SGR constants and `Style` are what the measured lines, the loud conflict register and the provenance markers reuse; no new styling mechanism.
- `internal/gsd/flags.go` — the derivation-shape precedent (typed value, documented for copy semantics, computed from already-collected sets, count-of-what-exists never count-of-what-was-expected).
- The `test/` harness — CLI-contract rounds, PTY runs, the recursive read-only digest, golden frames: the soak (ROBUST-02) and the new page extend it.
- gocloc's in-memory API (verified): `AnalyzeReader(filename string, language *Language, file io.Reader, opts *ClocOptions) *ClocFile` returning `Code/Comments/Blanks`; `NewDefinedLanguages()`; the exported `Exts` extension→language map. `AnalyzeFile` internally calls `AnalyzeReader`, so nothing needs to touch the working tree.

### Established Patterns
- Presenters derive nothing; every published fact is computed once and stored (Phase 3 D-01, Phase 4 D-12) — the measured model lands in `internal/gsd` (or a sibling) as a value, and the view renders it.
- Render is a pure function of the model; frames are golden-tested for byte stability.
- Zero polling; the only periodic wake-up in the codebase is LOG-09's label-only ticker, which touches no I/O.
- Read-only is proven on state, not intent: the harness reproduces a recursive `.planning/` digest and a `git status --porcelain` snapshot after every run path — the new git invocations extend that round.
- Long-running work is a `tea.Cmd` posting messages back into the update loop; the TUI never blocks.
- Contracts (exit codes, JSON envelopes, mirror lines) grow by insertion only.
- New dependencies must resolve from the local module cache after one fetch (`GOPROXY=off` builds are exercised by the test suite).

### Integration Points
- `internal/tui/recap.go` — the root rows assembly call site (~line 849) where the measured section lands, after Attention.
- `internal/tui/keys.go` — `KeyMap` gains the build/test bindings (conditionally, per D-03) plus the page's Enter/Esc behaviour through the existing kind-routed row model.
- `internal/tui/model.go` / `live.go` / `recapsource.go` — the update loop, the state zone (transient literals), and the source composition where the command runner and the git-state refresher attach.
- `internal/git` — three new read-only traversals: tracked-file listing, blob streaming, and the porcelain status parse.
- Root discovery — `.efx-next.yaml` is resolved against `gsd.Project.Root` / the discovered repo root (one discovery rule for the whole tool).
- `go.mod` — the gocloc addition (network fetch once, then offline).

</code_context>

<specifics>
## Specific Ideas

- The measured lines' agreed shape (widths and glyphs still open): `loc 8,000 code · 2,500 comment · 1,845 blank`, `git: 3 modified · 2 untracked · 1 conflict`, `test: 3 errors · generic · 2m ago`, `build: 0 errors · generic · 12m ago`.
- Conflicts are the one measured value that is loud; every other measured line stays in the report's normal register.
- The build/test output page is a level like the plan page: Enter descends into it from the measured line, Esc ascends, and it owns the whole body (no split, no overlay).
- LOC's three columns are the moral equivalent of Phase 4's `coverage 100% (16/16 plans)`: the figure leads, the detail follows.
- The YAML shape sketched during discussion:
  ```yaml
  build: [go, build, ./...]
  test: [go, test, ./...]
  timeout: 120s          # optional
  error_pattern: "^FAIL" # optional
  exclude: ["some/dir/"] # optional
  ```
- gocloc is the stack's chosen LOC library (CLAUDE.md lists it for this exact KPI); the discussion only settled that it analyzes HEAD blobs in memory rather than working-tree files.

</specifics>

<deferred>
## Deferred Ideas

- **Test / file coverage KPI** (the `1,248 / 1,248 files` card): explicitly deferred by Phase 4 to "Phase 5 beside KPI-05's on-demand command, or v2". No requirement in the current roadmap owns it, and it did not ride into this phase's scope. Still unowned — a candidate for a future phase or v2.
- Anything the soak surfaces as a real leak in an already-shipped surface (Phase 1/2/4 lifecycles) is a fix, not new scope — but a *new* watcher class was explicitly rejected (D-10), so working-tree liveness must not re-enter through the hardening door.

</deferred>

---

*Phase: 5-Measured KPIs & Hardening*
*Context gathered: 2026-09-15*
