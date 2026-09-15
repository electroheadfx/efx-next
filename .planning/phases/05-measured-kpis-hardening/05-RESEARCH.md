# Phase 5: Measured KPIs & Hardening - Research

**Researched:** 2026-09-15
**Domain:** Go TUI measured-value pipelines (git traversal, in-memory LOC counting, subprocess lifecycle) + soak hardening
**Confidence:** HIGH on the mechanics (every traversal, framing and kill pattern below was executed on this machine); MEDIUM on the design placement (a sibling package is recommended, not locked).

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Already locked upstream (do not re-litigate)
- Derivation happens once inside `internal/gsd`; presenters derive nothing (Phase 3 D-01, Phase 4 D-12). New measured values are published on the model and rendered, never computed in the view.
- Zero timer polling, ever. Read-only toward the repository and `.planning/` — every git invocation sets `GIT_OPTIONAL_LOCKS=0`. No mouse capture. English UI labels.
- The recap root IS the sectioned report (Position / Phases / Attention) and Phase 4 reserved the measured position after Attention (`recapMeasuredPosition()`, `internal/tui/recap.go:1315`) — it renders nothing today, guarded by a test asserting zero rows. Phase 5 fills it in the neighbours' section shape.
- Quiet-by-default state: the footer state zone appears only when abnormal and is always loud; cleared by state change, never by a timer (Phase 2 D-14).
- The recap's planning watcher lives only while the recap view is visible, is torn down on exit, and `r` is the universal "fix my view" escape hatch that forces an immediate re-parse (Phase 4 D-14, Phase 2 D-13).
- Published contracts grow by insertion only: the text mirror and JSON envelope stay byte-stable (Phase 4); measured values do **not** enter either (D-12 below).
- The HEAD fingerprint gate (sha256 of HEAD contents + refs, gc-invariant) is the established liveness primitive (Phase 1).

#### The project config file
- **D-01:** The per-project build/test command lives in **`.efx-next.yaml` at the repository root** — not `.planning/config.json` (GSD's own schema, off-limits under the read-only invariant), not JSON. YAML costs no new dependency: `go.yaml.in/yaml/v3` is already a direct `go.mod` entry. The file is the user's, committable, and read-only to the tool. — **Reversibility:** costly — the path and format are a user-facing contract; every existing config file, the docs and the loader break if it moves.
- **D-02:** The config declares **named commands**: `build:` and `test:`, each an **argv list with no shell** (KPI-05's letter). One key per command, one measured line per command. A single entry could not chain build+test without a shell, which the requirement forbids. — **Reversibility:** costly — the schema and the key bindings become muscle memory and a documented contract.
- **D-03:** **No config means no feature**: without `.efx-next.yaml` (or without a given command's entry) the build/test bindings do not exist at all — absent from the footer ladder, absent from the `?` overlay, absent from the measured section. The quiet-by-default philosophy taken to its conclusion: a repo without a config is a repo without the feature.
- **D-04:** A `timeout:` key (per command, or shared) overrides a **120 s default**. The default covers ordinary repos; the key exists so a slow project build is not killed by a number the user cannot change.
- **D-05:** The command value is **trusted, user-owned code execution** — the tool never sandboxes it, never infers it, and never runs anything the user did not write into their own config. This must be stated in the docs/copy (the ROADMAP's research flag names this explicitly); it is not a validation feature.

#### Error classification (KPI-05)
- **D-06:** Errors are counted by a **generic default rule** — diagnostic lines matching the common shapes (`file:line:col:` as emitted by gcc/clang/go/tsc, `error[` as emitted by rustc), deduplicated — with an **optional `error_pattern:` regex** in the YAML for projects whose output the default reads wrong. The binary carries no language table to maintain (the maintainability constraint), and the tree-of-parsers approach was rejected for exactly that churn. — **Reversibility:** costly — the rule defines the published meaning of the number; changing it later silently redefines every historical reading.
- **D-07:** The run keeps a **bounded head of the output** (the first N error lines, N fixed by planning) and the count; **Enter on the measured line opens a dedicated full-screen page** listing them, reusing Phase 4's level model (D-01: full-screen levels replace each other, Enter descends, Esc ascends). — **Reversibility:** costly — adding a member to the level model re-touches navigation, the key router, per-level state and the golden fixtures if it is ever removed or reshaped.
- **D-08:** A build/test result is invalidated by a **git event** (the Phase-1 HEAD fingerprint — a commit/checkout marks it stale) **and** by age. Uncommitted edits do not invalidate it (see D-10: there is no working-tree observation, and pretending otherwise would be a lie the tool cannot detect cheaply).
- **D-09:** The **classification method renders on the measured line itself** (`test: 3 errors · generic · 2m ago`) — KPI-05's "classification method visible" satisfied at the point of reading, not one Enter away. The recap wraps everywhere (Phase 4 D-04), so the extra width costs vertical space, not information.

#### Git state (KPI-04)
- **D-10:** The counts refresh on **git events (the HEAD fingerprint gate — index churn is already observed by the per-worktree git-dir watch), on entry into the recap view, and on `r`**. **No working-tree watcher is added**: on kqueue every watched directory costs one fd, a bounded watch would be silently partial, and a partial count is worse than an acknowledged-lagging one. Zero polling stays absolute. — **Reversibility:** costly — this fixes the liveness contract for working-tree facts (no second watcher class, no new fd budget, no new degraded state); reversing it re-opens the watcher architecture and its loudness rules.
- **D-11:** The three numbers mean: `modified` = **every path that differs from HEAD**, staged ∪ unstaged, deduplicated by path (the intuitive "files that moved since the last commit"); `untracked` = the count of `??` entries, one per entry (an untracked directory counts once); `conflicts` = the unmerged set. Not the raw porcelain buckets, and not `--untracked-files=all` (which would let an unignored `node_modules` explode the counter). — **Reversibility:** costly — the published meaning of three displayed numbers; a later reinterpretation re-teaches every reader.
- **D-12:** **Conflicts are loud**: the figure renders in the error register as soon as it is non-zero and stays quiet at zero — Phase 2 D-14's rule applied to a state that blocks the user. They are not promoted into the Attention section, which stays the domain of artifact-derived facts (mixing sources would blur KPI-06's provenance story).

#### Reach, LOC, and provenance (KPI-02, KPI-06)
- **D-13:** **The measured values are dashboard-only.** `efx-next recap --json` and the text mirror stay deterministic, cheap, git-free reads of `.planning/`; no measured field enters either. The five success criteria all say "the dashboard shows", and growing the JSON would make the agent-facing surface slow (reading and counting every tracked file) and working-tree-dependent. — **Reversibility:** costly — this fixes what `recap` promises (a planning-only read with a stable cost profile); reversing it changes a published surface's behaviour and cost.
- **D-14:** LOC counts the **blobs of HEAD** (`git cat-file --batch` fed by `git ls-files`), never the working tree: the number then describes exactly the commit it is cached against, coherent with KPI-02's "cached by HEAD sha" key, and it moves only when HEAD moves — which is exactly when our refresh fires (D-10). Counting the working tree would change the value without changing the cache key, and nothing in our liveness model would observe the edit. — **Reversibility:** costly — the cache contract and the meaning of the number are both fixed by this choice.
- **D-15:** The LOC figure is produced by **gocloc v0.7.0**, analyzing each blob in memory via `AnalyzeReader(filename, language, io.Reader, opts *ClocOptions) *ClocFile` (fields `Code`, `Comments`, `Blanks`), with the language resolved from the path through the package's exported `Exts` map / `NewDefinedLanguages()`. The KPI line carries the **three-column split**: `loc 8,000 code · 2,500 comment · 1,845 blank` — "lines of code" that includes comments would be the approximate number this phase exists to replace.
- **D-16:** Exclusions combine **built-in path defaults** (`vendor/`, `node_modules/`, `third_party/`, `dist/`), **filename suffixes** (`*.min.js`, `*.min.css`, `*.pb.go`, and the like), **content marker detection** (`Code generated … DO NOT EDIT`, `@generated`) — free because every blob is already streaming through — and an optional **`exclude:`** key in the YAML for what the defaults miss. This covers all three cases KPI-02 names (vendor by path, minified by suffix, generated by content).
- **D-17:** KPI-06's provenance rule: **derived and measured values are visibly distinguished on the sectioned report**, and every measured value carries its own age (the build/test line carries the last-run time, D-09; LOC is tied to the HEAD it was computed from; git state carries the age of its last refresh). The exact marker vocabulary is design/planning work, not a new mechanism.

#### Hardening (ROBUST-02)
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

### Deferred Ideas (OUT OF SCOPE)
- **Test / file coverage KPI** (the `1,248 / 1,248 files` card): explicitly deferred by Phase 4 to "Phase 5 beside KPI-05's on-demand command, or v2". No requirement in the current roadmap owns it, and it did not ride into this phase's scope. Still unowned — a candidate for a future phase or v2.
- Anything the soak surfaces as a real leak in an already-shipped surface (Phase 1/2/4 lifecycles) is a fix, not new scope — but a *new* watcher class was explicitly rejected (D-10), so working-tree liveness must not re-enter through the hardening door.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| KPI-02 | Dashboard shows lines of code computed from git-tracked files only (`git ls-files` semantics), excluding vendor/generated/minified, cached by HEAD sha, computed off the UI thread | **Finding 1 reconciles the requirement's parenthetical with D-14:** `git ls-files` reads the *index*, `git ls-tree -r HEAD` reads the commit — measured 5 paths vs 4 with one staged-but-uncommitted file. `ls-tree` also emits the blob OIDs `cat-file --batch` consumes, collapsing two traversals into one. See `## Standard Stack` (gocloc row), `## Architecture Patterns` Pattern 1 + the D-16 exclusion chain, Pitfalls 1–2, and the Code Example "Reading HEAD's blobs and analyzing them in memory" |
| KPI-04 | Dashboard shows git state (conflicts, modified/untracked file counts) | **Finding 2** (a `git status` needs the worktree root: `--show-toplevel`, never `filepath.Dir(gitDir)` — measured failure in a linked worktree) and **Finding 3** (`GIT_OPTIONAL_LOCKS=0` measurably suppresses the index rewrite `git status` otherwise performs, and the seam that sets it already exists at `internal/git/log.go:24-30`). See Pattern 1, Pitfalls 3/5/7, and D-10/D-11's semantics in User Constraints |
| KPI-05 | Build/test error count is computed on demand only: per-project configured command (argv, no shell), explicit key press, non-blocking, timeout + process-group kill on quit, bounded output, last-run time and classification method visible | The verified process-group runner Code Example (Setpgid + group SIGKILL + `cmd.WaitDelay`, measured on darwin/arm64) satisfies "kill on quit" with no orphan; Pattern 2 makes the runner a model-owned source like `planningWatcher`; Pattern 3 keeps the bindings conditional per D-03; the D-06 classifier and D-09 on-line rendering are specified in User Constraints; Pitfall 6 covers the `tea.Cmd` goroutine that outlives the model |
| KPI-06 | Every KPI carries provenance (derived vs measured); measured values display staleness | The sibling-package recommendation (Summary / `## Architecture Patterns`) is what makes the derived/measured split structural: the measured type never reaches `gsd.Model`, so the byte-stable mirror and JSON envelope (D-13) cannot carry it. Pitfall 8 covers the two failure modes (a label that never ages; a render that reads the clock and breaks frame-skip); D-17's marker vocabulary is Claude's Discretion per CONTEXT.md |
| ROBUST-02 | No goroutine or file-descriptor leaks under soak (watcher and subprocess lifecycles are clean across repeated commits/checkouts) | The verified soak-counting Code Example (`runtime.NumGoroutine()` + `os.ReadDir("/dev/fd")`, measured 5 → 15 → 5 on this macOS host); Pitfall 9 (measuring too early, or measuring the wrong thing); D-18's three-surface inventory; `## Environment Availability` confirms `/dev/fd`, `lsof` and the `script`-based PTY harness are all present |
</phase_requirements>

## Summary

Phase 5 fills the reserved measured slot in the recap with values that come from the repository rather than from `.planning/`. Research surfaced one structural recommendation and four hard findings that change how the plan should be written.

**Recommendation: the measured model lives in a new sibling package (`internal/measured`), never on `gsd.Model`.** D-13 forbids measured values from entering `recap --json` or the text mirror, and both are produced by `render.WriteRecapEnvelope(os.Stdout, m)` / `WriteRecapText(w, m, p)` taking a `gsd.Model`. Leaving the measured value type out of `gsd` makes D-13 unfalsifiable rather than merely intended: the byte-stable surfaces cannot marshal what they are not handed. The three git traversals stay in `internal/git` (the only package allowed to fork git); the config loader, the gocloc analysis, the exclusion rules, the classifier and the command runner go in `internal/measured`.

**Finding 1 — `git ls-files` is the wrong traversal for D-14's stated intent.** D-14 fixes the semantics as "the blobs of HEAD" cached by HEAD sha, and gives the reason: a value that changes without the cache key changing would be unobservable. `git ls-files` lists the **index**; a file added to the index but not committed appears there and would move the number without moving HEAD. Measured on this machine: with `sub/new.md` staged but uncommitted, `git ls-files` lists five paths while `git ls-tree -r HEAD` lists four. `git ls-tree -r HEAD` yields HEAD's paths *and* their blob OIDs in one traversal, which is also exactly the OID stream `git cat-file --batch` wants — no path→blob resolution step at all.

**Finding 2 — `git status` cannot run with `cmd.Dir = gitDir`, and the existing root derivation is wrong in a linked worktree.** Measured in a real linked worktree: `git rev-parse --absolute-git-dir` → `<main>/.git/worktrees/wt`, `filepath.Dir()` of that → `<main>/.git/worktrees`, and `git status` with cwd there fails with `fatal: this operation must be run in a work tree`. `git rev-parse --show-toplevel` is the command that answers the worktree root. KPI-04 needs it; `git log`/`for-each-ref`/`ls-tree`/`cat-file` do not (they were verified to work from the git dir).

**Finding 3 — `GIT_OPTIONAL_LOCKS=0` is load-bearing for `git status`, and the seam already exists.** Measured: two `git status --porcelain` runs 1.1 s apart without the variable advance `.git/index`'s mtime each time (git rewrites the stat cache); with `GIT_OPTIONAL_LOCKS=0` the mtime is unchanged and no lock file is created. ROBUST-04 therefore requires the new traversal to go through `internal/git`'s `gitEnv()` rather than a fresh `exec.Command`.

**Finding 4 — gocloc v0.7.0 is fit for in-memory blob analysis but has three traps.** `AnalyzeReader` panics on a nil `*Language` (verified: `runtime error: invalid memory address or nil pointer dereference`); its scanner caps a line at 1 MB and swallows the error; and its own `getFileType` reads the working tree, so it must not be used. The module builds with `CGO_ENABLED=0`, adds exactly six non-stdlib packages, and adds nothing beginning with `net`.

**Primary recommendation:** Add three read-only traversals to `internal/git` (`HeadTree`, `BlobBatch`, `StatusPorcelain`) that reuse `gitEnv()`/`runGitIn`; add `internal/measured` for the value model, the `.efx-next.yaml` loader, the gocloc analysis with the D-16 exclusion chain, the D-06 classifier and the process-group command runner; make `recapMeasuredPosition` a method; and prove ROBUST-02 with an in-process soak that counts `runtime.NumGoroutine()` and `len(os.ReadDir("/dev/fd"))` (both verified to work on this macOS host) around repeated commits, view switches and command runs.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| LOC traversal (HEAD paths + blob OIDs) | Adapter — `internal/git` | — | Only `internal/git` may fork git; the traversal is pure read-only git, no analysis |
| Blob streaming (`cat-file --batch`) | Adapter — `internal/git` | — | Same reason; emits an `io.Reader`-per-blob stream, decodes nothing |
| Git-state counting (modified/untracked/conflicts) | Adapter — `internal/git` | Derivation — `internal/measured` | The porcelain *parse* is git's output grammar, so it belongs with the traversal; the three D-11 numbers are the derivation |
| Language resolution + exclusion chain | Derivation — `internal/measured` | — | Pure function of (path, first-bytes, config); must not read the filesystem (D-14 forbids the working tree) |
| LOC counting (gocloc over blobs) | Derivation — `internal/measured` | — | Off the UI thread; cached by HEAD sha |
| `.efx-next.yaml` load + validate | Adapter — `internal/measured` config | — | Filesystem read at the discovered root; read-only |
| Command execution + classification | Adapter — `internal/measured` runner | TUI lifecycle (`tea.Cmd`, `Close`) | The runner owns the process group; the model owns when it starts and that it is killed |
| Provenance + staleness rendering | Render — `internal/render` + `internal/tui` | — | Pure function of the model, no clock reads outside the existing ticker |
| Build-output page | TUI — `internal/tui/recap.go` | — | A new member of the existing `recapLevel` model, not a new view |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/hhatto/gocloc` | **v0.7.0** | LOC counting over blobs | The stack table's chosen LOC library for this exact KPI. `AnalyzeReader(filename, language, io.Reader, opts)` takes an `io.Reader`, so HEAD blobs are analyzed without ever touching the working tree `[VERIFIED: gocloc v0.7.0 source, file.go:71-87 + module proxy @latest = v0.7.0, 2025-03-24]` |
| `go.yaml.in/yaml/v3` | **v3.0.4** (already a direct dep) | Decode `.efx-next.yaml` | Same decoder `internal/gsd/frontmatter.go:12` already uses; no new dependency `[VERIFIED: go.mod:12 + internal/gsd/frontmatter.go:12,215]` |
| `os/exec` + `syscall.SysProcAttr{Setpgid:true}` | stdlib | Process-group command runner | The only way to kill a build's whole process tree; `exec.CommandContext` alone signals only the direct child `[VERIFIED: measured on darwin/arm64 — see Code Examples]` |
| `context.WithTimeout` | stdlib | D-04's 120 s default | `exec.CommandContext` already wires cancellation; the group kill rides `cmd.Cancel` |
| `time.ParseDuration` | stdlib | `timeout:` parse (`120s`, `2m`) | Accepts both literals D-04 names without a new parser `[ASSUMED: The duration grammar is standard `time.ParseDuration` behaviour; the `120s`/`2m` acceptance was not executed this session]` |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `runtime.NumGoroutine()` | stdlib | ROBUST-02 goroutine count | The in-process soak's first dimension; pair with a bounded retry loop because goroutines exit asynchronously |
| `os.ReadDir("/dev/fd")` | stdlib | ROBUST-02 fd count on macOS | Verified working: 5 → 15 after ten `os.Open`, back to 5 after `Close` `[VERIFIED: measured on darwin/arm64]`. `/proc/self/fd` is the Linux spelling; a `runtime.GOOS` switch or a build-tagged helper picks one |
| `regexp` | stdlib | D-06's default rule + the optional `error_pattern:` | Compiled once at config load, never per line |
| `bufio.Scanner` | stdlib | Reading `cat-file --batch`'s framed stream | 1 MB buffer mirroring gocloc's own cap; see Pitfall 4 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `os.ReadDir("/dev/fd")` | `go.uber.org/goleak` + `wader/osleaktest` | Two new module dependencies for a test-only assertion; the project's "one fetch then `GOPROXY=off` must stay green" rule and single-maintainer constraint both favour stdlib. `goleak`'s filtered-snapshot reporting is genuinely better, so revisit if the stdlib counter proves noisy |
| `/dev/fd` count | `lsof -p <pid> \| wc -l` | An external binary; the tool's premise is "no runtime dependency beyond the system git", and `/dev/fd` needs none. Reserve `lsof` for the manual UAT row if needed |
| `git ls-tree -r HEAD` | `git ls-files` | Matches the requirement's literal wording but reads the index, breaking D-14's "moves only when HEAD moves" property. See Summary Finding 1 |
| `git ls-tree --format='%(objectname) %(path)'` | `git ls-tree`'s default `<mode> SP <type> SP <object> TAB <path>` | `--format` gives a cleaner line with no tab, and was verified working on git 2.50.1; its introduction version is not verified this session (`[ASSUMED]` ≥2.36). The default form has existed for far longer and is one `strings.Cut` away from the same data — recommend the default |
| `git status --porcelain=v2` | v1 | v2 is the richer format and is the docs' recommendation for machine parsing, but v1's `<xy> <path>` already carries everything D-11 needs, and v2's `1`/`2`/`u` line discriminators add a parse the same three counts do not require |
| `--untracked-files=all` | default (`normal`) | `all` would let an unignored `node_modules` explode the counter — D-11 explicitly rejects it, and the docs confirm `normal` lists an untracked directory as a single entry |

**Installation:**
```bash
go get github.com/hhatto/gocloc@v0.7.0
go mod tidy          # one-time network fetch; afterwards GOPROXY=off must stay green
```

**Version verification:** `https://proxy.golang.org/github.com/hhatto/gocloc/@latest` → `{"Version":"v0.7.0","Time":"2025-03-24T14:19:15Z","Origin":{"VCS":"git","URL":"https://github.com/hhatto/gocloc","Hash":"f593d501d5f19099bb92248a000ab07d971e1d93","Ref":"refs/tags/v0.7.0"}}`. Latest release is v0.7.0 (March 2025) — no newer version exists, so the stack table's pin is current, not stale. `go.yaml.in/yaml/v3` is already at v3.0.4 in `go.mod` (the stack table says v3.0.2; the lockfile is authoritative).

**Closure impact, measured:** baseline `GOPROXY=off go list -deps ./cmd/efx-next` = **176 packages** with exactly two net-prefixed members (`net/netip`, `net/url`) and `crypto/tls` absent — this reproduces `test/network_test.go`'s recorded measurement exactly. gocloc adds **6 non-stdlib packages** (`github.com/hhatto/gocloc`, `github.com/go-enry/go-enry/v2`, `.../data`, `.../data/rule`, `.../internal/tokenizer`, `.../regex`) plus ~64 stdlib packages (the `crypto/md5` → `crypto/internal/fips140/*` chain, from gocloc's `utils.go`). Verified in an isolated probe module: `CGO_ENABLED=0 go build` succeeds, **no** package begins with `net`, and `crypto/tls` is **absent** — so `test/network_test.go` and `test/static_binary_test.go` both keep passing, and only the logged package count changes. `go.sum` grows by the six hashes for gocloc/go-enry/go-oniguruma.

**go-enry's cgo question, resolved:** `go-enry/v2`'s `regex/oniguruma.go` is behind `// +build oniguruma` (opt-in) and `regex/standard.go` behind `// +build !oniguruma` (default, stdlib `regexp`). `go-oniguruma` stays an unused module requirement, not a build input. The static-binary promise is intact.

## Package Legitimacy Audit

> `gsd_run query package-legitimacy check --ecosystem go …` is rejected by the seam (`Usage: … --ecosystem <npm|pypi|crates>`), so Go modules were verified against the module proxy and by building them.

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| `github.com/hhatto/gocloc` | Go module proxy | latest tag v0.7.0, 2025-03-24; module predates that | n/a (Go proxy publishes no counters) | github.com/hhatto/gocloc (matches the proxy's `Origin.URL`) | OK | Approved |
| `github.com/go-enry/go-enry/v2` | Go module proxy | v2.8.0, transitively required by gocloc | n/a | github.com/go-enry/go-enry | OK | Approved (transitive; already in gocloc's go.mod) |
| `github.com/go-enry/go-oniguruma` | Go module proxy | v1.2.1 | n/a | github.com/go-enry/go-oniguruma | OK | Approved as a module-graph entry only — **not compiled** (`!oniguruma` build tag) |

**Packages removed due to [SLOP] verdict:** none.
**Packages flagged as suspicious [SUS]:** none.

Positive-control notes, because a registry lookup alone does not settle legitimacy: gocloc is named for this exact KPI in the project's own stack table; the proxy's `Origin.URL` names the upstream repository; the module's `go.mod` declares only three direct requirements (go-enry, jessevdk/go-flags, spf13/afero) and none of them is pulled into the import closure except go-enry; Go modules have **no** install-time script surface (no `postinstall` analogue), so the Node-side script check has no counterpart here; and a `CGO_ENABLED=0` build of an isolated probe importing gocloc was executed successfully, which is a stronger check than any metadata field.

## Architecture Patterns

### System Architecture Diagram

```
   git binary (read-only, GIT_OPTIONAL_LOCKS=0, argv only, never a shell)
      │
      ├── ls-tree -r -z HEAD ─────────► HeadTree(): []TrackedBlob{Path, OID}
      │                                        │
      ├── cat-file --batch ◄───────────────────┘  (OIDs on stdin)
      │        │  framed stream: "<oid> blob <size>\n<size bytes>\n"
      │        ▼
      │   BlobBatch(): per-blob io.Reader  ──┐
      │                                      │
      ├── status --porcelain [-z] ──► Status(): modified / untracked / conflicts (D-11)
      │                                      │
      ▼                                      ▼
  ┌──────────────────────────────────────────────────────────────┐
  │ internal/measured — derivation tier, no filesystem reads     │
  │                                                              │
  │  exclude(path) ──► languageOf(path) ──► gocloc.AnalyzeReader │
  │     (D-16 chain)      (Exts + basenames)   (nil-language guard)│
  │                          │                        │          │
  │                          └────► LocTotal{Code,Comments,Blanks}│
  │                                                              │
  │  Runner: exec.Command(argv[0], argv[1:]...)                  │
  │     SysProcAttr{Setpgid:true} · ctx timeout (D-04)           │
  │     head-of-output ring (D-07 N) · kill(-pgid, SIGKILL)      │
  │           │                                                  │
  │           └──► classify(head, cfg.error_pattern) ──► RunResult│
  └──────────────────────────────┬───────────────────────────────┘
                                 │  a value, posted as a tea.Msg
                                 ▼
  ┌──────────────────────────────────────────────────────────────┐
  │ internal/tui — model state + render                          │
  │                                                              │
  │  Measured state: loc · gitState · runResult · config         │
  │       │                                                      │
  │       ▼                                                      │
  │  recapMeasuredPosition(m) ──► rows appended after Attention  │
  │   D-17 markers: derived vs measured · age per measured value │
  │       │                                                      │
  │       ├── Enter on a build/test row ──► recapLevelBuild page │
  │       └── non-zero conflicts ──► error register (D-12)       │
  └──────────────────────────────────────────────────────────────┘
                                 │
  HEAD fingerprint gate (Phase 1, already recomputed on every refresh)
                                 ▼
     Invalidation (D-08): fingerprint changed  OR  result older than its age bound
                         (never a working-tree edit — D-10 has no such observation)
```

Trace of the primary use case — "user presses the test key":
1. Key press → `m.keys.RunTest` matched in the recap key table → a `tea.Cmd` is returned (Update stays pure, no I/O).
2. The `tea.Cmd` asks the runner for a fresh `ctx` derived from the model's lifetime context, spawns the process group, streams bounded output, classifies, and posts a `measuredRunMsg` with the epoch.
3. `Update` receives it on the event loop; a stale epoch (user left the recap, or `r` retired the run) is dropped exactly as `planningMsg` is.
4. `syncRecap` → `recapPublish` → the measured section re-renders with `n errors · generic · just now`.
5. Enter on that row descends into `recapLevelBuild`, which renders the retained head of output.
6. On quit, `model.Close()` cancels the runner's context; the runner's `cmd.Cancel` fires `kill(-pgid, SIGKILL)` and `cmd.WaitDelay` bounds the wait, so no orphan survives the process.

### Recommended Project Structure

```
internal/
├── git/
│   ├── head_tree.go     # HeadTree(ctx, gitDir) — ls-tree -r -z HEAD → []TrackedBlob{Path,OID}
│   ├── blobs.go         # BlobBatch(ctx, gitDir, oids, fn) — cat-file --batch framing
│   ├── status.go        # WorktreeRoot(ctx) + Status(ctx, wt, ...) → StatusCounts
│   └── log.go           # UNCHANGED — gitEnv()/runGitIn/runGit stay the only exec seam
├── measured/
│   ├── model.go         # LocTotal, GitState, RunResult, Provenance, Staleness (value types)
│   ├── config.go        # .efx-next.yaml load + validate (argv shape, durations, regex)
│   ├── exclude.go       # D-16 chain: path defaults · suffixes · content markers · cfg.Exclude
│   ├── language.go      # path → *gocloc.Language (Exts + basename table), nil-safe
│   ├── loc.go           # the head-blob walk, gocloc call, nil-language skip
│   ├── classify.go      # D-06 generic rule + cfg.ErrorPattern
│   └── runner.go        # process group, timeout, bounded head, kill-on-close
└── tui/
    ├── recap.go         # recapMeasuredPosition → method; recapLevelBuild; section builder
    ├── measuredstate.go # the model's measured state + tea.Msg plumbing + epochs
    └── keys.go          # conditional build/test bindings (D-03)
```

### Pattern 1: An adapter traversal that reuses the exec seam

**What:** every new git invocation is a function in `internal/git` calling `runGitIn`/`runGit`, never `exec.Command` at a call site.
**When to use:** all three new traversals.
**Why:** `gitEnv()` is what makes "no call site can forget `GIT_OPTIONAL_LOCKS=0`" true (`internal/git/log.go:24-30`), and Finding 3 shows `git status` breaks ROBUST-04 without it.

### Pattern 2: A cancellable subprocess whose lifetime is the model's

**What:** the runner takes a `context.Context` the model cancels in `Close()`, mirrors `planningWatcher`'s shape (one constructor, one `Run`-like entry, one idempotent `Close`, one epoch on every message).
**When to use:** D-07's on-demand command, D-18's third long-lived surface.
**Why:** `planningWatcher` (`internal/tui/recapsource.go`) is the project's own template for exactly this — "created on entry, torn down on exit, posts into the update loop". Copying it means the soak's three surfaces share one lifecycle discipline.

### Pattern 3: Conditional bindings built at config load, never at render

**What:** `KeyMap` gains `RunBuild`/`RunTest` bindings; D-03 makes their *existence* conditional. Build the active `KeyMap` once when the config loads and store it on the model, rather than filtering the ladder per frame.
**When to use:** the footer ladder, the `?` overlay, and the recap key table must agree on whether the bindings exist.
**Why:** `fullHelp`/`hintLadder` are pure functions of a `KeyMap` value (`internal/tui/keys.go:150-195`); a per-frame filter would be a second place the D-03 rule lives.

### Anti-Patterns to Avoid

- **Adding a `Measured` field to `gsd.Model`.** It would make D-13 a convention rather than a structural fact, and D-13's whole point is that `recap --json` must not grow a working-tree-dependent field.
- **Letting the runner write into the frame from its own goroutine.** `internal/tui/model.go`'s opening comment states the rule: Update and View are pure, the only goroutine `Init` starts is the follower, and everything else posts messages.
- **Calling gocloc's `getFileType`/`AnalyzeFile`.** Both call `os.Open`/`os.ReadFile` on the working tree (`language.go:373-436`, `file.go:60-69`), which is exactly what D-14 forbids and what would break the HEAD-sha coherence.
- **Splitting `git status --porcelain -z` output on NUL and counting.** A rename is two NUL-terminated fields for one entry (verified: `R  c.go\0b.go\0`, 2 fields, 1 entry). Renames must be consumed as a pair.
- **Starting a ticker for the measured section.** D-17's staleness ages must be re-derived the way LOG-09 does it (the existing label-only ticker, comparing before mutating so an unchanged frame stays byte-identical) or stamped at measurement time; a new ticker is a new wake-up class.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Counting code/comment/blank lines | A line-scanner with per-language comment tables | `gocloc.AnalyzeReader` | Comment/blank classification across 248 extensions plus multi-line nesting (`inComments` stack) and shebang handling is the whole library; a hand table is precisely the "language table to maintain" D-06 rejects |
| Killing a build's descendants | `cmd.Process.Kill()` | `SysProcAttr{Setpgid:true}` + `syscall.Kill(-pgid, SIGKILL)` | Verified: the grandchild `sleep` spawned by the child is only reachable through the group; the direct-child kill leaves it running and can leave `Wait` blocked on the inherited stdout pipe |
| Streaming many blobs | One `git show <sha>:<path>` per file | `git cat-file --batch` | `cat-file` reads objects from stdin one per line and prints `<oid> SP <type> SP <size> LF <contents> LF` (verified byte-for-byte with `od`), which is why it exists; N forks against one is the difference between a fresh LOC number and a visible stall |
| Decoding `.efx-next.yaml` | A hand-rolled line parser | `go.yaml.in/yaml/v3` | Already a direct dependency and already the project's decoder |
| Counting goroutines / fds in a soak | A new instrumented build or an `lsof` scrape | `runtime.NumGoroutine()` + `os.ReadDir("/dev/fd")` | Both stdlib, both verified working on this host |
| Reading `git status`'s porcelain | Splitting on `\n` and regexing | `git status --porcelain -z`, consume fields (renames take two) | The `-z` form is the docs' "recommended for machine parsing" form; it removes quoting and the `->` ambiguity at once |

**Key insight:** every problem in this phase has a library or a stdlib answer, and the two that do not (the D-11 count semantics and the D-16 exclusion chain) are *policy* the phase is chartered to define — not plumbing.

## Common Pitfalls

### Pitfall 1: `gocloc.AnalyzeReader` panics on a nil language, and returns garbage on a nil options

**What goes wrong:** `AnalyzeReader` dereferences `opts.Debug` (`file.go:73`) and `language.Name` (`file.go:79`) with no nil checks. Any tracked file whose extension resolves to no language — `go.sum`, `LICENSE`, `Makefile`, `Dockerfile`, `.gitignore` — is a nil `*Language` away from a panic on the LOC goroutine.
**Why it happens:** `Exts` is a bare `map[string]string` lookup with no fallback, and `go-enry`'s basename classifier is only reachable through `getFileType`, which reads the disk.
**How to avoid:** resolve the language behind a `(lang *gocloc.Language, ok bool)` helper; on `!ok`, count the blob as skipped (and publish a skipped count so a codebase that is 90% unrecognized says so rather than showing a small number as truth). Never pass a nil `*ClocOptions`; construct one per run via `gocloc.NewClocOptions()`.
**Warning signs:** any `Exts[...]` index used directly as a `Langs[...]` key; a `Langs` lookup whose `ok` is discarded.
`[VERIFIED: gocloc v0.7.0 source, file.go:71-87 + measured panic on a nil *Language]`

### Pitfall 2: gocloc's scanner silently truncates at 1 MB per line

**What goes wrong:** `scanner.Buffer(buf.Bytes(), 1024*1024)` caps a token at 1 MB and `AnalyzeReader` never checks `scanner.Err()`. A minified bundle on a single line, or a generated file with one enormous line, stops contributing at that point.
**Why it happens:** the error is never surfaced by the library.
**How to avoid:** the content-marker exclusion (D-16) already removes most such files. For the rest, cap the blob size fed to the analyzer at the read boundary — but do it as a *published decision* (e.g. skip blobs above a documented size and count them as skipped) rather than a silent truncation.
**Warning signs:** a LOC figure that moves oddly when one generated file changes.
`[VERIFIED: gocloc v0.7.0 source, file.go:86-87 + measured — a 2 MB single-line blob yields Code=1 with the rest uncounted and no error]`

### Pitfall 3: `git status` in the wrong directory, and the linked-worktree root

**What goes wrong:** `runGitIn(ctx, gitDir, "status", ...)` fails with `fatal: this operation must be run in a work tree`, and `filepath.Dir(gitDir)` — the derivation `cmd/efx-next/main.go:113` currently uses — is `<main>/.git/worktrees` in a linked worktree, not the worktree root.
**Why it happens:** `git log`, `for-each-ref`, `ls-tree` and `cat-file` all work fine from the git dir (verified), so the gitDir-as-cwd habit looks universal; it is not.
**How to avoid:** add `git.WorktreeRoot(ctx)` = `git rev-parse --show-toplevel` and run `git status` with that as `cmd.Dir`. This is also the correct root for `.efx-next.yaml` and — worth flagging to the planner — for the *already-shipped* `tui.Options.ProjectRoot`, which is currently `filepath.Dir(gitDir)`. Phase 1 explicitly built linked-worktree support (T-05-05, `CommonDir`), so the gap is real rather than hypothetical, but it is a pre-existing correctness issue that KPI-04 will surface rather than a Phase-5 requirement.
**Warning signs:** a `git status`-derived KPI that is always 0 in a worktree; a recap that reports "no .planning/ found" inside a worktree that has one.
`[VERIFIED: measured in a real linked worktree on git 2.50.1 — `--absolute-git-dir` → `<main>/.git/worktrees/wt`; `filepath.Dir` → `<main>/.git/worktrees`; `git status` there → `fatal: this operation must be run in a work tree`; `--show-toplevel` → the worktree root]`

### Pitfall 4: `cat-file --batch` framing read as lines

**What goes wrong:** the batch stream is not line-oriented: `<oid> SP <type> SP <size> LF`, then **exactly `objectsize` bytes**, then `LF`. A `bufio.Scanner` over the whole stream will split on newlines *inside* a blob's contents and desynchronize permanently.
**Why it happens:** the info line looks like the whole record.
**How to avoid:** parse the header with a line reader, then `io.CopyN(io.Discard, r, size)` (or hand `io.LimitReader(r, size)` to the analyzer) and consume exactly one trailing byte. Missing objects print `<object> SP missing LF` with no contents — handle that branch explicitly rather than assuming a type. A path containing a newline is safe here only because the framing is size-based, not line-based.
**Warning signs:** an analysis that works on small repos and produces nonsense on one file with a trailing partial line; `Code` totals that drift between runs on the same sha.
`[VERIFIED: git-cat-file docs, BATCH OUTPUT section + measured with `od -c`: `... blob 29\npackage a\n\n// c\n\nfunc a() {}\n\n6178... blob 2\nb\n\n`]`

### Pitfall 5: counting porcelain v1 without `-z` (and the `-u` trap)

**What goes wrong:** two separate traps. (a) Bare `-u` means `all`, not `normal` — the docs say "It is optional: it defaults to `all`" — so `git status --porcelain -u` lists individual files inside untracked directories and a stray `node_modules` explodes the count. Omitting the flag entirely gives `normal`, which is what D-11 wants. (b) Without `-z`, a rename renders as `R  old -> new`, and a path with a space is quoted.
**Why it happens:** `-u` reads like "enable untracked files" but is "set the mode, defaulting to `all`".
**How to avoid:** run `git status --porcelain -z` with **no** `-u` flag (or an explicit `--untracked-files=normal`), consume NUL-terminated fields, and treat a rename/copy entry as two fields. Then compute D-11's three numbers: `untracked` = count of `??` entries; `conflicts` = count of entries whose XY is one of DD/AU/UD/UA/DU/AA/UU (or, in v2, the `u` line type); `modified` = every entry whose XY is neither `??` nor `!!` and where at least one of X, Y is not a space.
**Warning signs:** an untracked-directory count that jumps by hundreds on a repo with a build output directory; a rename counted as two modified files.
`[CITED: git-scm.com/docs/git-status — short format, --untracked-files, -z] [VERIFIED: measured — `?? untrackeddir/` without -u, `?? untrackeddir/z.txt` with bare -u; `R  c.go\0b.go\0` for one rename]`

### Pitfall 6: a `tea.Cmd` goroutine that outlives the model

**What goes wrong:** the runner's `tea.Cmd` blocks in `cmd.Wait()`. Quit happens. `model.Close()` closes the follower and the planning source but nothing cancels the command's context, so the child keeps running with the terminal restored and the process does not exit cleanly.
**Why it happens:** `tea.Cmd` bodies are ordinary goroutines with no framework-level cancellation; `Close()` is the only teardown hook (`internal/tui/model.go:485-500`).
**How to avoid:** the runner holds the model's lifetime context (or a derived one cancelled in `Close()`); `cmd.Cancel` sends the group kill; `cmd.WaitDelay` bounds the wait after cancellation so `Wait` cannot hang on an inherited pipe. Verify in the soak: `kill(-pgid, 0)` must report `ESRCH` after the run.
**Warning signs:** a `git status`/`ps` showing a `go test ./...` still alive after the TUI exited; a `Wait` that only returns when the child finally finishes on its own.
`[VERIFIED: measured on darwin/arm64 — Setpgid child is its own group leader, group SIGKILL returns `Wait: signal: killed`, and a liveness probe reports `no such process`]`

### Pitfall 7: `GIT_OPTIONAL_LOCKS=0` forgotten on the new `git status`

**What goes wrong:** `git status` refreshes the index stat cache by default and rewrites `.git/index`, breaking ROBUST-04 and `test/readonly_test.go`.
**Why it happens:** a new traversal written with `exec.Command` directly, or with a locally-built env slice, instead of `gitEnv()`.
**How to avoid:** the traversal goes in `internal/git` and calls `runGitIn`. Nothing else may call `exec.Command("git", ...)`.
**Warning signs:** `.git/index` mtime advancing across a one-shot run; a `*.lock` file appearing.
`[VERIFIED: measured — without the variable, index mtime advanced on each of two runs 1.1 s apart; with it, mtime unchanged and 0 lock files; `ls-tree`/`cat-file` likewise leave the index untouched]`

### Pitfall 8: staleness labels that never age, or a render that reads the clock

**What goes wrong:** `render` and `View` are documented as pure and clock-free (`internal/tui/view.go:91-96`), and two consecutive calls on an unmodified model must return identical bytes. Naively formatting "2m ago" inside the render path either reads the clock (breaking the frame-skip) or freezes at the value stamped when the measurement landed (so "just now" stays forever).
**Why it happens:** LOG-09 solved this for the log's rows by recomputing labels into the *model* on a tick, only mutating on a real change.
**How to avoid:** stamp nothing in the render path. Either store the age label on the measured state and let the existing `labelTickMsg` branch (`internal/tui/model.go:560-571`) refresh the measured labels too — re-using `render.AgeLabel(iso, now)` (`internal/render/text.go:113`) whose ladder is minutes/hours/days — or store the measurement instant and derive the label in the same tick handler, mutating the model only when the label text actually changes. Do **not** add a new ticker.
**Warning signs:** a golden frame that changes between two renders of the same model; a "just now" that is still "just now" ten minutes later; a new `tea.Tick` call site.

### Pitfall 9: a soak that measures the wrong thing, or measures it too early

**What goes wrong:** `runtime.NumGoroutine()` sampled immediately after a view switch is still holding the source that `Close()` has already signalled but whose loop has not yet noticed. The soak then reports a leak that is a scheduling artifact, or a threshold loose enough to hide a real one.
**Why it happens:** goroutine and fd release is asynchronous even when deterministic in origin.
**How to avoid:** sample a baseline after a warm-up iteration, then require equality inside a bounded retry loop (the upstream `net/http` pattern retries with backoff before failing) rather than a single sample; count fds with `os.ReadDir("/dev/fd")` and allow the Go runtime's own lazy fds by taking the baseline after warm-up. Assert the *end state* too — the watcher must still fire after the last iteration, so a soak that passes by having killed the watcher fails.

## Code Examples

### Reading HEAD's blobs and analyzing them in memory

```go
// Source: git-scm.com/docs/git-ls-tree + git-scm.com/docs/git-cat-file; framing
// confirmed byte-for-byte with od -c on git 2.50.1. gocloc signatures from
// github.com/hhatto/gocloc@v0.7.0.
//
// internal/git/head_tree.go — one read-only traversal, gitEnv() only.
func HeadTree(ctx context.Context, gitDir string, fn func(path, oid string) error) error {
    // "100644 blob <oid>\t<path>" per line; -z terminates with NUL.
    stdout, stderr, err := runGitIn(ctx, gitDir, "ls-tree", "-r", "-z", "HEAD")
    if err != nil { /* wrap with stderr, as Extract does */ }
    for _, rec := range bytes.Split(stdout, []byte{0}) {
        if len(rec) == 0 { continue }
        meta, path, ok := bytes.Cut(rec, []byte{'\t'})
        if !ok { continue }
        fields := bytes.Fields(meta) // <mode> <type> <oid>
        if len(fields) != 3 || string(fields[1]) != "blob" { continue }
        if err := fn(string(path), string(fields[2])); err != nil { return err }
    }
    return nil
}

// internal/measured/loc.go — language resolution, nil-safe, then gocloc.
func analyzeBlob(path string, langs *gocloc.DefinedLanguages, opts *gocloc.ClocOptions, r io.Reader) (gocloc.ClocFile, bool) {
    lang, ok := languageFor(path, langs)
    if !ok {
        return gocloc.ClocFile{}, false // published as "skipped", never as zero lines
    }
    // AnalyzeReader panics on a nil *Language and on a nil *ClocOptions.
    cf := gocloc.AnalyzeReader(path, lang, r, opts)
    return *cf, true
}

// languageFor resolves a path without touching the filesystem. Exts is keyed by
// extension without the dot ("go" -> "Go"); basename languages gocloc resolves
// through getFileType are replicated here because that function reads the disk.
func languageFor(path string, langs *gocloc.DefinedLanguages) (*gocloc.Language, bool) {
    base := filepath.Base(path)
    ext := strings.TrimPrefix(filepath.Ext(base), ".")
    if name, ok := gocloc.Exts[ext]; ok {
        if lang, ok := langs.Langs[name]; ok { return lang, true }
    }
    if name, ok := gocloc.Exts[strings.ToLower(base)]; ok { // "makefile" -> "Makefile"
        if lang, ok := langs.Langs[name]; ok { return lang, true }
    }
    return nil, false
}
```

### Process-group command runner

```go
// Source: measured on darwin/arm64 — the pattern was executed and the group was
// confirmed gone via syscall.Kill(-pgid, 0) == ESRCH.
type Runner struct {
    timeout time.Duration // D-04, default 120s
    retain  int           // D-07's bound N
}

func (r *Runner) run(ctx context.Context, argv []string) (RunResult, error) {
    if len(argv) == 0 {
        return RunResult{}, errors.New("measured: empty command")
    }
    ctx, cancel := context.WithTimeout(ctx, r.timeout)
    defer cancel()

    cmd := exec.CommandContext(ctx, argv[0], argv[1:]...) // argv, never a shell
    cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
    cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
    // WaitDelay bounds the wait after Cancel: a descendant holding the stdout
    // pipe open would otherwise block Wait forever.
    cmd.WaitDelay = 5 * time.Second
    cmd.Stdout, cmd.Stderr = &boundedHead{n: r.retain}, &boundedHead{n: r.retain}
    err := cmd.Run()
    if errors.Is(err, syscall.ESRCH) { err = nil } // group already gone is success
    return RunResult{...}, err
}
```

### Counting goroutines and fds in the soak

```go
// Source: measured on darwin/arm64 — os.ReadDir("/dev/fd") reported 5, then 15
// after ten os.Open, then 5 after Close. The retry loop is the upstream
// net/http z_last_test.go discipline.
func assertNoLeak(t *testing.T, goroutines, fds func() int, wantG, wantF int) {
    t.Helper()
    for i := 0; i < 50; i++ {
        if goroutines() == wantG && fds() == wantF { return }
        time.Sleep(10 * time.Millisecond)
    }
    t.Fatalf("leak: goroutines %d (want %d), fds %d (want %d)", goroutines(), wantG, fds(), wantF)
}

func openFDs() int {
    entries, err := os.ReadDir("/dev/fd") // Linux spelling: /proc/self/fd
    if err != nil { return -1 }
    return len(entries)
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `git status` short format + `->` parsing | `git status --porcelain -z` | long-standing, docs' "recommended for machine parsing" | No quoting, no arrow ambiguity; renames become two NUL-separated fields |
| `exec.CommandContext` alone | `cmd.Cancel` + `cmd.WaitDelay` (Go 1.20+) | Go 1.20 | Termination wired into the `CommandContext` machinery, so no hand-rolled `ctx.Done()` goroutine is needed |
| `/proc/self/fd` for fd counting | `/dev/fd` on darwin | — | macOS has no `/proc`; `/dev/fd` is the working equivalent (verified) |
| Detecting goroutine leaks by hand | `go.uber.org/goleak` | — | Better stack traces, but a new dependency; not adopted here |

**Deprecated/outdated:**
- `git ls-files` as the "tracked files" traversal for a HEAD-keyed cache — it reads the index. `git ls-tree -r HEAD` is the HEAD-faithful form.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `git ls-tree --format=…` requires git ≥2.36 | Standard Stack (Alternatives) | Low — the recommendation is the default (untabbed) form anyway, so the plan does not depend on it. If the plan does adopt `--format`, an older git fails loudly and the fallback is a one-line change |
| A2 | `time.ParseDuration` accepts both `120s` and `2m` | Standard Stack (Core) | Low — this is documented Go stdlib behaviour; if a format like `120` (bare seconds) is wanted instead, that is a small config-parse decision |
| A3 | gocloc's `Exts` basename lookup (`Exts["makefile"]`) is how `getAllFiles` reaches `Makefile` | Architecture Patterns (code example) | Low — the fallback is simply "Makefile is a skipped language", which the skipped-count makes visible |
| A4 | The example `boundedHead` design (retain first N lines per stream) satisfies D-07's "bounded head of the output" | Code Examples | Medium — D-07 says "the first N error lines"; retaining the first N *output* lines and filtering is a different thing from retaining the first N *error* lines. The planner must pick N and decide whether the bound applies to bytes, raw lines, or classified lines. **Resolved (was flagged in Open Questions):** the example design is rejected as written; N is `RetainedErrorLines` (200) *classified* lines, the classification runs over the stream, and 05-03 Task 2 defines the constant once |
| A5 | The measured model belongs in a sibling package rather than on `gsd.Model` | Summary, Architecture | Medium — a design call, not a verified fact. The D-13 argument is strong but the choice is the planner's |

## Open Questions (RESOLVED)

1. **(RESOLVED) Where does the "trusted, user-owned code execution" copy actually live?**
   - What we know: D-05 requires it documented; the repository has **no README and no `docs/` directory** (verified: only `.claude/`, `.planning/`, `cmd/`, `internal/`, `test/`, `go.mod`, `go.sum`, `.gitignore`).
   - What's unclear: the only in-product copy surfaces are the `?` overlay (whose recap footnote is currently empty — `internal/tui/view.go:386-391`) and the build-output page's own header. Neither is a natural home for a security statement.
   - Recommendation: use the `?` overlay's recap footnote (currently unused and the one place a reader of the recap's keys looks) plus a README the phase creates. Confirm with the user before choosing; do not let it become an undocumented invariant.
   - **Resolution:** the recommendation is adopted — 05-06 Task 3 implements the statement in `helpFootnote` (present in the recap view only when a configuration is loaded) and creates the README section that carries it; the user was not consulted separately because this is the one surface a reader of the recap's keys already opens, and 05-VALIDATION.md routes its wording to the phase UAT.

2. **(RESOLVED) What is N (the retained output bound) and what exactly is bounded?**
   - What we know: D-07 says "a bounded head of the output (the first N error lines, N fixed by planning)" and Claude's discretion covers N.
   - What's unclear: if the head is the first N *raw* lines, a build whose first errors appear after 2000 lines of warnings retains nothing. If it is the first N *classified* lines, the classifier must run on the full stream while the buffer stays bounded.
   - Recommendation: bound the retained *classified* lines at N (e.g. 200) and also keep a small tail window, or document explicitly that the bound is a head of the raw stream. Whichever is chosen, the page must state the truncation, because a bounded list that does not say it was truncated reads as complete.
   - **Resolution:** the first form of the recommendation, without the tail window — D-07's words are the first N *error* lines, so the retained head is the first `RetainedErrorLines` (200) lines the classification rule accepts. The no-tail-window variant is safe only because classification runs over the stream as it arrives: the classifier sees every line of the run while the retained head stays bounded, so a diagnostic that follows long output is still counted, and only a *retained* list can be truncated. 05-03 Task 2 defines the constant and the streaming classifier; 05-03 Task 3 streams the sanitized output through it; the page states how many accepted lines were dropped, taken from the result rather than recomputed.

3. **(RESOLVED) Does the linked-worktree root gap get fixed in this phase?**
   - What we know: `cmd/efx-next/main.go:113` derives `root := filepath.Dir(gitDir)`, which is `<main>/.git/worktrees` inside a linked worktree (measured). `git.WorktreeRoot` (`rev-parse --show-toplevel`) is needed for KPI-04's `git status` regardless.
   - What's unclear: whether fixing the *existing* recap root derivation is in scope for a phase whose requirements are KPI-02/04/05/06 and ROBUST-02, or whether it belongs in a `/gsd-quick`.
   - Recommendation: add `git.WorktreeRoot` as part of the KPI-04 traversal (unavoidable), and route the measured side through it. Surface the pre-existing recap-root issue to the user as a finding rather than silently folding it into this phase's scope.
   - **Resolution:** `git.WorktreeRoot` lands in 05-01 Task 1 as part of the KPI-04 traversal, and 05-01 Task 3 routes *both* existing `main.go` derivations through it with a fallback to the previous derivation — the planning side reads the same root, so the measured side would describe one tree while the recap described another if it were left alone. The scope call is recorded rather than silent: the fix is in this phase because KPI-04's counts are wrong inside a linked worktree without it.

4. **(RESOLVED) Should the LOC computation run eagerly on recap entry or lazily on first render?**
   - What we know: Claude's discretion covers this. It is off the UI thread either way. D-10 refreshes on entry, so entering the recap is already a moment the measured values are refreshed.
   - What's unclear: whether an entry-triggered full HEAD walk is acceptable on a very large repository (the traversal is one `ls-tree` plus one `cat-file --batch` — two forks regardless of file count, but the *analysis* is O(total bytes)).
   - Recommendation: eagerly on recap entry, gated by the HEAD-sha cache (D-14), with the model publishing a "computing…" state through the existing `updating…` slot rather than blocking or rendering a zero. A cached hit costs nothing.
   - **Resolution:** eager on recap entry and on a commit change, never at startup — 05-05 Task 1 generalizes 05-01's refresh helper so the LOC command is dispatched from the same two sites the git state already uses, gated by the commit-keyed cache, with the in-flight state rendered through the existing `updating…` slot. The reason is recorded in that helper's doc comment, and the dispatch policy is a flagged (`costly`) reversibility call in 05-05.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|-------------|-----------|---------|----------|
| Go toolchain | everything | ✓ | go1.27.1 darwin/arm64 (`go.mod` declares `go 1.25.8`, `toolchain go1.27.1`) | — |
| `make`-style build, `golangci-lint` | none | — | — | Not used by this phase |
| git binary | all three traversals | ✓ | 2.50.1 (Apple Git-155) | — |
| gocloc v0.7.0 in the module cache | LOC | ✗ — **not cached** (verified: `$(go env GOMODCACHE)/github.com/hhatto/gocloc*` has no match) | — | One-time `go get` + `go mod tidy` (network verified working against `proxy.golang.org`); afterwards `GOPROXY=off` must stay green, which was exercised in an isolated probe |
| `/dev/fd` (fd counting) | ROBUST-02 soak | ✓ | — | `lsof -p <pid>` (`/usr/sbin/lsof` present) for a subprocess-level manual check |
| `script(1)` | PTY harness (existing) | ✓ | /usr/bin/script, already used by `test/tui_pty_test.go` | — |
| Network | the one-time gocloc fetch | ✓ | — | If it must be skipped, the phase cannot ship KPI-02; there is no stdlib LOC counter worth hand-rolling |

**Missing dependencies with no fallback:**
- none that block execution.

**Missing dependencies with fallback:**
- gocloc is absent from the local module cache — the plan must include the one-time fetch and then prove `GOPROXY=off` still builds, because `test/network_test.go` runs under `GOPROXY=off`.

## Validation Architecture

> `workflow.nyquist_validation` is `true` in `.planning/config.json`, so this section is required.

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go's `testing` (stdlib), no third-party assertion library — `go.mod` carries no test-only dependency |
| Config file | none — `go test ./...`; `test/` is a separate package driving the built binary as a subprocess (`test/harness_test.go:TestMain`) |
| Quick run command | `go test ./internal/git/... ./internal/measured/... ./internal/tui/...` |
| Full suite command | `go test ./...` (includes `test/`, which builds the binary and exercises PTY paths) |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|--------------|
| KPI-02 | LOC counts HEAD blobs, excludes vendor/generated/minified, cached by HEAD sha | unit + integration | `go test ./internal/measured/ -run TestLocExclusions -x` (temp repo fixture, HEAD-blob walk) | ❌ Wave 0 |
| KPI-02 | LOC runs off the UI thread and never blocks a frame | unit | `go test ./internal/tui/ -run TestMeasuredNeverBlocksUpdate -x` (assert `Update` performs no I/O via the runner/cache seams) | ❌ Wave 0 |
| KPI-04 | modified/untracked/conflicts follow D-11 exactly (dedup by path; a directory counts once; renames count once) | unit | `go test ./internal/git/ -run TestStatusCounts -x` against a temp repo with staged/unstaged/rename/untracked-dir/conflict fixtures | ❌ Wave 0 |
| KPI-04 | refresh on the HEAD fingerprint gate, on recap entry and on `r` — never on a timer | unit | `go test ./internal/tui/ -run TestGitStateRefreshTriggers -x` | ❌ Wave 0 |
| KPI-05 | absent config ⇒ bindings absent from the ladder, the overlay and the section (D-03) | unit | `go test ./internal/tui/ -run TestNoConfigNoFeature -x` | ❌ Wave 0 |
| KPI-05 | non-blocking, timeout, bounded output, group kill on quit | unit + integration | `go test ./internal/measured/ -run TestRunnerTimeoutKillsGroup -x` (spawns a shell that spawns a child; asserts `kill(-pgid,0)==ESRCH` after the run) | ❌ Wave 0 |
| KPI-05 | last-run time and classification method render on the measured line (D-09) | unit | `go test ./internal/tui/ -run TestMeasuredLineShape -x` + golden frame | ❌ Wave 0 |
| KPI-06 | derived vs measured are distinguishable; measured values carry an age | unit | `go test ./internal/tui/ -run TestProvenanceMarkers -x` | ❌ Wave 0 |
| KPI-06 | an age label never makes two consecutive renders of an unchanged model differ | unit | `go test ./internal/tui/ -run TestRecapRenderIsClockFree -x` | ❌ Wave 0 |
| KPI-06 | measured values stay out of `recap --json` and the text mirror (D-13) | contract | `go test ./test/ -run TestRecapJSONDivergence` (existing) + a new byte-stability assertion | partial — extend |
| ROBUST-02 | goroutines and fds return to baseline across commits, view switches and command runs, watcher still firing | soak (in-process) | `go test ./internal/tui/ -run TestSoakLeakFree -timeout 120s -x` | ❌ Wave 0 |
| ROBUST-02 | no orphan after quit | integration | `go test ./internal/measured/ -run TestRunnerNoOrphanOnClose -x` | ❌ Wave 0 |
| D-13/KPI-02 | the HEAD-blob walk is read-only (index untouched, no locks) | integration | `go test ./test/ -run TestReadOnly` (existing round) — extend with a build/test run and a measured refresh | partial — extend |
| all | reserved slot guard T-04-22 (`TestRecapMeasuredPositionRendersNothing`) | unit | `go test ./internal/tui/ -run TestRecapMeasuredPosition -x` | ✅ exists — **must be rewritten, not deleted** (CONTEXT code_context) |

### Sampling Rate

- **Per task commit:** `go test ./internal/git/... ./internal/measured/... ./internal/tui/...` (the quick run — no binary build, no PTY)
- **Per wave merge:** `go test ./...` (pulls in `test/`, the PTY paths and the read-only round)
- **Phase gate:** full suite green, plus the soak run explicitly (`-run TestSoakLeakFree -count=1`) so a cached PASS cannot stand in for a real one

### Wave 0 Gaps

- [ ] `internal/measured/` does not exist — the value types, config loader, exclusion chain, language resolver, LOC walk, classifier and runner all land fresh
- [ ] `internal/git/head_tree.go`, `internal/git/blobs.go`, `internal/git/status.go` — the three traversals and their fixtures
- [ ] `internal/tui/measuredstate.go` — measured state, epochs and `tea.Msg` plumbing
- [ ] `internal/tui/soak_test.go` — the ROBUST-02 instrumented soak (`runtime.NumGoroutine` + `os.ReadDir("/dev/fd")`)
- [ ] A test-repo fixture builder richer than `test/harness_test.go`'s `newTempRepo`: it needs staged/unstaged/rename/untracked-directory/conflict states and a `vendor/`+`*.min.js`+generated-marker tree
- [ ] `go.mod`/`go.sum` — the one-time gocloc fetch, followed by a `GOPROXY=off` build check
- [ ] Config fixtures for all three D-03 shapes: no file, a file with only `build`, a file with both
- [ ] No test framework install needed — stdlib `testing` throughout

## Security Domain

> `security_enforcement` is `true`, `security_asvs_level: 1`, `security_block_on: high` in `.planning/config.json`.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | — |
| V3 Session Management | no | — |
| V4 Access Control | no | — |
| V5 Input Validation | **yes** | The `.efx-next.yaml` argv list is validated as a shape before any exec: non-empty, `argv[0]` non-empty; `timeout:` through `time.ParseDuration` with a positive floor; `error_pattern:` through `regexp.Compile` with a compile error surfaced at load and the bindings treated as absent (the D-03 rule). Every git argument stays an argv element — there is never a shell (`internal/git/log.go:32-36`) |
| V6 Cryptography | no new | gocloc pulls `crypto/md5` transitively (`utils.go:checkMD5Sum`) but the in-memory path never calls it. No hand-rolled crypto enters |
| V5 Output Encoding | **yes** | Build/test output is untrusted terminal content: compiler output, test names, file paths. It must cross `internal/log`'s existing sanitize boundary before it reaches the build-output page, exactly as commit messages and `.planning/` text do (ROBUST-03). The measured *lines* are all tool-generated numbers and fixed literals, but `error_pattern:`-captured lines are not |
| V5/Terminal | **yes** | The classification method and last-run time render on the line; the captured output renders on the page. Neither may carry a raw escape byte |

### Known Threat Patterns for {Go TUI + shell-out to git}

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Terminal escape / OSC injection from captured build output | Tampering / Spoofing | Route every captured line through `internal/log`'s sanitizer at the parse boundary (the project's established single-site rule, `internal/log/sanitize.go`), never at the presenter |
| Command injection via the config's argv list | Elevation of Privilege | The config value is user-owned trusted code by design (D-05) — the mitigation is **not** sanitization but: no shell ever (`exec.Command(argv[0], argv[1:]...)`), no interpolation of any other config value into argv, and the trust statement documented where the user meets the feature (Open Question 1) |
| Orphaned build process left running after quit | Denial of Service (resource exhaustion) | `Setpgid` + group SIGKILL on `Close`, bounded by `WaitDelay`; proven in the soak by an ESRCH liveness probe |
| Unbounded memory growth from a runaway build | Denial of Service | D-07's bounded head: the reader stops retaining after N and discards the rest, so a build that prints gigabytes costs a fixed buffer |
| Symlink / path traversal in the `.efx-next.yaml` root resolution | Tampering | The config is read at the discovered worktree root only (`git rev-parse --show-toplevel`), never from a path a config file names. The existing `planningWatchSet` rule — symlinks are never followed — is the precedent |
| `git status` mutating the repository | Tampering (of the user's repo) | `GIT_OPTIONAL_LOCKS=0` via the single `gitEnv()` seam (measured load-bearing — Pitfall 7) |

## Sources

### Primary (HIGH confidence)

- **gocloc v0.7.0 source**, read directly from the module proxy zip (`proxy.golang.org/github.com/hhatto/gocloc/@v/v0.7.0.zip`, origin hash `f593d501d5f19099bb92248a000ab07d971e1d93`): `file.go` (ClocFile, AnalyzeFile, AnalyzeReader, the 1 MB scanner buffer), `option.go` (ClocOptions, NewClocOptions), `language.go` (Exts, DefinedLanguages, NewDefinedLanguages, getFileType, getFileTypeByShebang), `gocloc.go` (Processor, Result), `utils.go` (getAllFiles), `go.mod`.
- **go-enry v2.8.0 source**, from the proxy zip: `regex/oniguruma.go` (`// +build oniguruma`) and `regex/standard.go` (`// +build !oniguruma`) — the cgo question settled at the source.
- **Local empirical probes on this machine (darwin/arm64, git 2.50.1, go1.27.1)**: `cat-file --batch` byte framing via `od -c`; `ls-tree -r HEAD` vs `ls-files` with a staged-only file; the `-u` vs no-`-u` vs `-uall` untracked modes; rename in `-z` (two NUL fields); `GIT_OPTIONAL_LOCKS=0` index-mtime experiment; `/dev/fd` counting from Go (5→15→5); `Setpgid` + group SIGKILL with an ESRCH liveness check; the nil-`*Language` panic; the 2 MB single-line truncation; the linked-worktree git-dir/`filepath.Dir`/`--show-toplevel` comparison; the gocloc `CGO_ENABLED=0` build and its 6-package import delta with no `net` members and no `crypto/tls`.
- **In-repo source read this session** (cited inline by path and line range): `internal/tui/recap.go`, `internal/tui/model.go`, `internal/tui/keys.go`, `internal/tui/view.go`, `internal/tui/recapsource.go`, `internal/tui/live.go` (footerState), `internal/gsd/model.go`, `internal/gsd/metrics.go`, `internal/git/log.go`, `internal/git/discover.go`, `internal/git/refs.go`, `internal/log/window.go`, `internal/render/text.go`, `internal/render/recap_text.go`, `cmd/efx-next/main.go`, `test/network_test.go`, `test/static_binary_test.go`, `test/harness_test.go`, `test/readonly_test.go`, `test/tui_pty_test.go`, `go.mod`.

### Secondary (MEDIUM confidence)

- `git-scm.com/docs/git-status` — short format and XY codes, `--untracked-files` ("It is optional: it defaults to `all`"; absent flag = `normal`), `-z` semantics.
- `git-scm.com/docs/git-cat-file` — BATCH OUTPUT framing, missing/ambiguous object branches, `-Z`.
- `git-scm.com/docs/git-ls-tree` — `--format` presence in the current docs; the tab-separated default form.
- `gsd_run query classify-confidence --provider context7` → MEDIUM; `--provider websearch` → LOW (used to tier provider-sourced claims).

### Tertiary (LOW confidence)

- WebSearch sweeps on Go process-group kill and Go leak-testing tooling — corroborating only; every pattern adopted here was re-verified by direct execution rather than taken from these results.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — gocloc's API and its closure impact were read from source and built; every git command in the design was executed; the yaml dependency is already in `go.mod`.
- Architecture: MEDIUM — the tier split follows the project's own seams exactly (`internal/git` as the only exec site, `planningWatcher` as the lifecycle template), but the sibling-package placement (A5) is a design recommendation, and the build-output page's shape is D-07's to confirm.
- Pitfalls: HIGH — eight of the nine were reproduced on this machine (nil-language panic, 1 MB truncation, linked-worktree `git status` failure, batch framing, `-u` trap, group-kill orphan, index mutation, fd counting). The ninth (clock-free staleness rendering) is inferred from the project's own documented purity rule plus LOG-09's existing solution.

**Research date:** 2026-09-15
**Valid until:** 2026-10-15 (30 days — gocloc's latest release is 18 months old and git's formats are stable; the volatile parts are this repository's own in-flight decisions, not the ecosystem)
