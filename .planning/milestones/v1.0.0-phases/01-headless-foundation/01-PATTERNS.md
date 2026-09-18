# Phase 1: Headless Foundation - Pattern Map

**Mapped:** 2026-09-12
**Files analyzed:** 19 (16 new Go files + 2 module files + 1 test helper)
**In-repo analogs found:** 0 / 19

## Greenfield Notice

This repository contains **zero Go source files** — no `go.mod`, no `cmd/`, no `internal/`. `git ls-files` returns no `*.go`, `*.mod` or `*.sum` entries, and `find . -name '*.go'` returns nothing. There is no in-repo code to copy from for any file in this phase, and no in-repo analogs are named below. (The only tracked "code-like" files are `.claude/agents/*.md` and `.claude/commands/*.md` — GSD workflow definitions, not source.)

Accordingly, this map assigns **external pattern sources** to each planned file:

| Source | Path | Nature | How to use |
|--------|------|--------|-----------|
| **gitlglive** | `/Users/lmarques/.config/efx/scripts/gitlglive` (zsh, 188 lines, read entirely this session) | The founding watch/redraw model. Gitlglive is the *behavioural* reference — concepts are inherited, code is not reusable (zsh, `fswatch`, file watches, SHA-only gate). | Cite the concept; the Go rewrite deliberately replaces three of its mechanisms (fswatch→fsnotify, file watches→directory watches, SHA gate→fingerprint). |
| **RESEARCH.md** | `/Users/lmarques/Dev/efx-next/.planning/phases/01-headless-foundation/01-RESEARCH.md` | Verified Go code snippets, command argv, sentinel split, fingerprint, watch set. All were derived from first-party source or run against real repositories this session. | The primary *implementation* reference for every file — copy the snippets, then adapt. |
| **CLAUDE.md** | `/Users/lmarques/Dev/efx-next/.claude/CLAUDE.md` | Locked stack choices, "What NOT to Use" table, module paths. | Stack/import confirmation. |

Where RESEARCH.md already contains a verified snippet for a planned file, this map points at it rather than restating it (no re-derivation for the planner, no duplication for the executor).

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `go.mod` / `go.sum` | config | — | none | no analog — greenfield |
| `cmd/efx-next/main.go` | entry / controller | request-response | none (gitlglive entry block, lines 96–125, conceptually) | no analog |
| `internal/git/discover.go` | adapter | request-response | none (gitlglive lines 15–20, conceptually) | no analog |
| `internal/git/format.go` | adapter | transform | none | no analog |
| `internal/git/log.go` | adapter | batch | none | no analog |
| `internal/git/refs.go` | adapter | batch | none | no analog |
| `internal/log/model.go` | model (domain) | — | none | no analog |
| `internal/log/parse.go` | parser (domain) | transform | none | no analog |
| `internal/log/sanitize.go` | utility (domain) | transform | none | no analog |
| `internal/log/window.go` | service (domain) | batch / transform | none (gitlglive lines 72–76, conceptually) | no analog |
| `internal/watch/watch.go` | adapter | event-driven | none (gitlglive lines 113–119, 163–172) | no analog |
| `internal/watch/watchset.go` | adapter | event-driven | none (gitlglive lines 22–45, conceptually — superseded) | no analog |
| `internal/follow/follow.go` | service (application) | event-driven | none (gitlglive lines 55–77, 130–173) | no analog |
| `internal/render/text.go` | presenter | transform | none (gitlglive line 52 `FMT`, lines 80–93) | no analog |
| `internal/render/json.go` | presenter | transform | none | no analog |
| `internal/render/color.go` | utility / presenter | request-response | none | no analog |
| `internal/log/*_test.go` | test | — | none | no analog |
| `internal/watch/*_test.go` | test | — | none | no analog |
| `test/*_test.go` (integration + harness) | test | — | none | no analog |

## Pattern Assignments

Because every file is greenfield, each assignment below names its **authoritative reference location** (RESEARCH.md section or gitlglive lines) and the load-bearing rule to carry forward. RESEARCH.md snippets are not reproduced — they are already verified, in the planner's context, and would be duplicated.

---

### `go.mod` / `go.sum` (config)

**No in-repo analog.** Greenfield module init.
**Reference:** RESEARCH.md "Installation" (module path `github.com/lmarques/efx-next`, `go get github.com/fsnotify/fsnotify@v1.10.1`; add `golang.org/x/term@v0.31.0` only if the x/term option is chosen).
**Hard prerequisites the planner must sequence first:**
- Go toolchain ≥ 1.25.8 (1.27.1 recommended). Local toolchain is go1.25.6 — the bump is a blocking task, not a nice-to-have, and must be reflected in the plan as its own step.
- Network access required: fsnotify v1.10.1 is not in the local module cache (v1.9.0 is). Do not pin v1.9.0 as a fallback — it lacks the #748 and #740 kqueue fixes this phase depends on.
- Nothing else may be added: Charm/glamour/goldmark/yaml/gocloc/chroma are all Phase 2+ (RESEARCH.md "Packages NOT needed in Phase 1").

---

### `cmd/efx-next/main.go` (entry, request-response)

**No in-repo analog.**
**Reference:** RESEARCH.md "Architectural Responsibility Map" (CLI entry rows: TTY/color decision, CLI parsing & dispatch) and "Code Examples → The extraction command" (child-env recipe).
**Patterns to establish here:**
- stdlib `flag` only (CLAUDE.md: no cobra/urfave at one subcommand + six flags). Subcommand dispatch on `os.Args[1] == "log"`; `--limit`/`--skip` parsed with `strconv.Atoi` and rejected if negative **before** any argv construction (RESEARCH.md Pitfall 12).
- Exit-code contract (D-09): outside a git repository → stderr message + exit 1; empty repository → exit 0 (`head: null`, `commits: []`). Git's exit 128 maps to our exit 1.
- TTY/color decided exactly once at startup, then passed down — see `internal/render/color.go`.
- `--follow` + text + non-TTY → clear error telling the user to use `--json` (D-11).
- The only place `os.Exit` is called; all packages below return typed errors.

---

### `internal/git/discover.go` (adapter, request-response)

**No in-repo analog.** Conceptual ancestor: gitlglive lines 15–20 (gitdir/commondir resolution).
**Reference:** RESEARCH.md "Don't Hand-Roll" (repository discovery row) and Pitfall 9.
**Load-bearing rules:**
- `git rev-parse --absolute-git-dir` for discovery — never walk up from `os.Getwd()`.
- Unborn HEAD probe must be `git rev-parse -q --verify HEAD` (exit 1, silent). **Never** `--verify` without `-q`: it writes `fatal: Needed a single revision` to stderr and exits 128, which would corrupt `--json` output in a fresh repo.
- Outside-a-repo classification comes from the same command returning exit 128 with `fatal: not a git repository`.
- gitlglive also resolves `--git-common-dir` (line 19) for linked worktrees; RESEARCH.md "What might I have missed" flags worktree support as an open gap. Keep the discovery signature able to return both dirs even if Phase 1 only registers the absolute git dir.

---

### `internal/git/format.go` (adapter, transform)

**No in-repo analog.**
**Reference:** RESEARCH.md "Code Examples → The extraction command" (verbatim `LogArgs`) and Pattern 4 (sentinel token); RESEARCH.md Pattern 4 field-format block.
**Load-bearing rules:**
- Sentinel token: 16 chars from `crypto/rand`, generated per run, injected at the head of our own `tformat:` string. Must be re-generated per invocation, not a constant.
- `tformat:`, never `format:` — `format:` omits the trailing newline on the final record (verified byte counts in RESEARCH.md Pattern 4).
- Field order is the published contract (D-07): `%H\x1f%h\x1f%P\x1f%D\x1f%s\x1f%an\x1f%ae\x1f%aI\x1f%cI`.
- `--abbrev=7` pins the short hash (`%h` otherwise honours `core.abbrev` — Pitfall 10).
- `--no-show-signature` — defeats `log.showSignature=true` gpg output (Pitfall 11) — is a **`git log` option and must follow the `log` subcommand**; passed before it, git exits 129 `unknown option`. `--no-pager` is git-wide and precedes the subcommand.
- **No `%C()` placeholders, ever.** This is the single decision that makes ROBUST-03 tractable: the text presenter reconstructs the `lg1` look in Go from sanitized fields, so no git-produced ESC byte can reach stdout.
- All argv is `[]string` literals; multiple spaces between fields are deliberate and removed by the sender-side split, so the JSON parser must tolerate them.

---

### `internal/git/log.go` (adapter, batch)

**No in-repo analog.**
**Reference:** RESEARCH.md "Code Examples → The extraction command", Pattern 1's rationale, Pitfall 6.
**Load-bearing rules:**
- Bounded extraction only: `--max-count=<n>` where `n = skip + limit` (replay-from-root, D-02). `--skip` must **never** be passed to git — it restarts lane derivation and silently rewrites graph prefixes (demonstrated corruption).
- `--max-count` counts **commits**, not rendered lines; raccord lines are extra (Pitfall 7). The last commit's raccord block may be truncated at the window edge — do not assume `rows[i+1]` exists.
- Child env on every invocation (ROBUST-04): `GIT_OPTIONAL_LOCKS=0`, `GIT_PAGER=cat`, `GIT_TERMINAL_PROMPT=0`, appended to `os.Environ()`. Use `exec.CommandContext` with explicit argv — never a shell.

---

### `internal/git/refs.go` (adapter, batch)

**No in-repo analog.**
**Reference:** RESEARCH.md Pattern 2 ("Fingerprint") and Pitfall 8.
**Load-bearing rules:**
- Ref enumeration is `git for-each-ref --format='%(refname) %(objectname)'` — never read `.git/refs/**` or `packed-refs` by hand (gc moves refs between the two).
- Current-branch lookup, if needed, is `git symbolic-ref -q HEAD` (exit 1 when detached). Never build a path like `filepath.Join(gitdir, "refs/heads", branch)` — after gc that file does not exist.
- This file supplies the two fingerprint inputs (HEAD file contents + for-each-ref stdout); it must expose them separately so the fingerprint can be recomputed cheaply without re-reading unrelated state.

---

### `internal/log/model.go` (model, domain)

**No in-repo analog.**
**Reference:** RESEARCH.md "Architectural Responsibility Map" (tier-boundary rule) and D-07.
**Load-bearing rules:**
- Field mirror of D-07: full hash, short hash, `parents[]`, decoded `refs[]`, subject, author `{name, email}`, `authorDate`, `committerDate`, graph prefix, raccord lines.
- **Tier-boundary rule (enforce in review):** `internal/log` must not import `os/exec`, `fsnotify`, or `os` for anything but tests. `%P` decodes to `[]string{}` for a root commit — git emits an empty string, not `[""]` (verified).
- Decoded `refs[]` shape matters for the published contract (D-06/D-07): decode the three observed `%D` forms — `HEAD -> main`, bare `HEAD` (detached), `tag: v1.0.0`, comma-and-space separated.

---

### `internal/log/parse.go` (parser, domain, transform)

**No in-repo analog.**
**Reference:** RESEARCH.md "Code Examples → Sentinel split" (`SplitLine` verbatim) and Pattern 4's four safety properties.
**Load-bearing rules:**
- Split on the **first** token occurrence only — verified exact even against a commit subject that literally contains the token.
- Token-less line ⇒ raccord, identified structurally (no column counting, no heuristics).
- Graph prefix comes from a fixed alphabet (`*`, `|`, `\`, `/`, `_`, space); validating it against that alphabet is a cheap assertion and doubles as a parser sanity check.
- Every text field passes through `sanitize.go` the moment it enters the model — not at render time.

---

### `internal/log/sanitize.go` (utility, domain, transform)

**No in-repo analog.**
**Reference:** RESEARCH.md "Don't Hand-Roll" (the one deliberate hand-roll paragraph) and the V5 threat rows.
**Load-bearing rules:**
- Strict rune **allowlist**, ~20 lines: keep printable Unicode, replace TAB with a space, drop C0 `0x00–0x1F` (includes ESC), C1 `0x80–0x9F`, and `0x7F`.
- Correct at *parse* boundary, not render: the text presenter emits its own SGR codes, so a render-time strip would remove our own styling. Sanitizing on entry means the JSON presenter, text presenter, and the Phase 2 TUI inherit the guarantee for free (ROBUST-03).
- Run it over `%D`'s decoded ref names too, even though `check-ref-format` rejects control characters — `;` and `$(whoami)` are accepted, and a ref file can be written bypassing git (RESEARCH.md Pattern 5).
- This function is the highest-value unit test in the phase: hostile commit subject with CSI + OSC title + TAB + graph characters must come out inert.

---

### `internal/log/window.go` (service, domain, batch)

**No in-repo analog.** Conceptual ancestor: gitlglive lines 72–76 (dedupe + tail slice), extended by D-02.
**Reference:** RESEARCH.md Pattern 2 "Double-read race guard" and Pitfall 6.
**Load-bearing rules:**
- Replay-from-root then tail slice: extract `skip + limit` commits, keep the tail. This is a correctness requirement, not a preference — git's `--skip` corrupts lane prefixes.
- `--limit`/`--skip` count **commits** (RESEARCH.md Open Question 1 / Assumption A5), rows are derived. Worth one explicit confirmation with the user before it is frozen as a published contract.
- Double-read fingerprint guard: `fp₁` → extract → `fp₂`; if they differ, discard and retry, bounded at ~4 attempts (gitlglive uses the same shape at line 62 — `while (( ++attempt <= 4 ))`).

---

### `internal/watch/watch.go` (adapter, event-driven)

**No in-repo analog.** Conceptual ancestor: gitlglive lines 113–119 (watcher lifecycle) and 163–172 (event drain + death detection) — but both mechanisms are superseded.
**Reference:** RESEARCH.md Pattern 1 (including the `Register` snippet), Anti-Patterns 1–2, Pitfalls 3–5, the "bounded watch-set registration with health tracking" code block.
**Load-bearing rules:**
- Directory watches only, never files. On checkout the old `HEAD` vnode fires `NOTE_DELETE` and fsnotify drops the watch (observed); a file watch on `HEAD` never fires on a plain commit at all.
- Never watch `.git/objects` — one fd per file (measured 301 fds for 300 tags).
- Required set: `<gitdir>`, `<gitdir>/refs`, `<gitdir>/refs/heads`. Optional (skip silently if absent): `refs/tags` (needed for `git tag` — zero events without it), `refs/remotes`, `logs`.
- `Add` returns the raw `os.Lstat` error for a nonexistent path → Lstat-guard optional entries rather than failing startup.
- `Remove`/`Rename` on a registered directory is a **health event**, not a no-op: re-`Add`; if `Add` fails, surface per D-12 (visible stderr + non-zero exit; final error object in NDJSON). Never silently degrade, never silently retry forever.
- Compare `watcher.WatchList()` against the expected set to detect a partially-lost watch; drain the `Errors` channel on every loop iteration — any code path that reads `Events` but never `Errors` is the Pitfall 4 signature.
- Consider `NewBufferedWatcher(4096)` given ~155 events for one `git gc`, plus overflow ⇒ refresh-now handling.

---

### `internal/watch/watchset.go` (adapter, event-driven)

**No in-repo analog.** Conceptual ancestor: gitlglive lines 22–45 (watched-path construction) — explicitly **not** inherited: gitlglive watches files, Phase 1 watches directories.
**Reference:** RESEARCH.md Pattern 1 table (per-path justification), Pitfall 5 (fd budget).
**Load-bearing rules:**
- Every entry in the set must have a named observed event justifying it. This file is where that justification lives as comments.
- Watch paths derive **only** from `git rev-parse --absolute-git-dir` output + fixed literals — never from ref-name data (path-traversal row in the security table).
- Record ref counts at registration and fail visibly on `EMFILE`/`ENOSPC` (D-12), never silently.
- Discovery-time assertion that the expected ref directories exist, with a diagnostic if not — this is the reftable-backend / exotic-git hedge from RESEARCH.md's self-review.

---

### `internal/follow/follow.go` (service, application, event-driven)

**No in-repo analog.** Conceptual ancestor: gitlglive lines 55–77 (render with double-read guard), 130–173 (main loop: event → SHA compare → redraw), 165–167 (watcher-death visibility).
**Reference:** RESEARCH.md Pattern 2 (fingerprint), Pattern 3 (debounce), "Code Examples → Refresh gate" (`onEvent`/`onTick` verbatim), Pitfall 1.
**Load-bearing rules:**
- One `time.Timer`, reset on each event, ~100 ms (A1: judgment call, wide margin). **State explicitly in code comments and in the plan that a debounce timer is not polling** — it is armed only by an event and cannot fire on its own, so the zero-polling invariant holds. A reviewer must not mistake it for a ticker.
- Fingerprint gate: recompute `sha256(<gitdir>/HEAD contents + "\x00" + for-each-ref stdout)` after each debounced burst; refresh only on change. This is what turns "exactly one redraw per change" from aspirational into achievable — one empty commit emits ~40 raw events, one `git gc` ~155.
- The fingerprint is gc-invariant by construction (verified byte-identical before/after `git gc --prune=now`) — gc must produce **zero** refreshes while the watcher survives (success criterion 3).
- Filter `Chmod` out of the arm-the-timer condition (Spotlight/ATTRIB storms — Pitfall 14); the fingerprint would reject the refresh anyway but the fork is wasted.
- Watch `.git` internals only. A working-tree file save must produce zero refreshes (verified: zero `.git` events over a 2.2 s window).
- Watcher death → stderr + non-zero exit; NDJSON mode emits a final error object before closing (D-12).
- **Deliberate divergence from gitlglive:** gitlglive gates on HEAD SHA only (line 169–170). That misses branch creation (identical SHAs) and tag creation. The fingerprint must cover all refs, not the SHA.

---

### `internal/render/text.go` (presenter, transform)

**No in-repo analog.** Conceptual ancestor: gitlglive line 52 (`FMT` string) and lines 80–93 (row-by-row redraw).
**Reference:** CONTEXT.md D-04/D-05 for the exact target; RESEARCH.md Pattern 5 corollary (why we style in Go).
**Load-bearing rules:**
- Visual mirror of `lg1`: `%h - (%ar) %s - %an %d` with graph + decorate + all. Note gitlglive's own `FMT` (line 52) is the coloured variant of the same rendering — it is the *visual* target, but its `%C(...)` codes must **not** be copied into our format string.
- Reconstruct the look by styling sanitized model fields in Go — never pass git's colored output through (RESEARCH.md Anti-Pattern 6).
- `--color=never` must be a no-op switch on logical content: same structure, no SGR (D-05).
- Full repaint on each `--follow` change in a TTY (clear + redraw, gitlglive-style, D-11); text `--follow` in a non-TTY is a clear error, not a degraded mode.

---

### `internal/render/json.go` (presenter, transform)

**No in-repo analog.**
**Reference:** RESEARCH.md Standard Stack (stdlib `encoding/json` row) and "Don't Hand-Roll" (JSON writing row).
**Load-bearing rules:**
- Envelope `{schemaVersion, head, count, commits: [...]}` (D-06) — schema version from day one; it is the documented escape hatch for a one-way contract.
- One-shot = a single envelope object; `--follow --json` = NDJSON, one envelope per refresh (D-11).
- `json.Encoder` with `SetEscapeHTML(false)` — hand-rolled JSON string building is how injection bugs ship, and correct escaping of hostile content is exactly the point.
- Empty repository: `head: null`, `commits: []`, exit 0 (D-09). Empty slice, not `null` — a nil Go slice marshals to `null` and would break consumers.

---

### `internal/render/color.go` (utility/presenter, request-response)

**No in-repo analog.**
**Reference:** RESEARCH.md Standard Stack (`golang.org/x/term` row) + Alternatives (stdlib `ModeCharDevice`).
**Load-bearing rules:**
- Decision matrix: `--color` flag × `NO_COLOR` (present and non-empty) × `IsTerminal(stdout)`, resolved once at startup.
- Prefer `golang.org/x/term.IsTerminal`; the stdlib `ModeCharDevice` alternative misreports `/dev/null` as a terminal — an easy false positive in `efx-next log > /dev/null`.
- This is the only package that decides colour; renderers receive a resolved profile and never inspect the environment themselves.
- Phase 1 emits no OSC 8 hyperlinks and no OSC 52 (Phase 2 feature) — do not introduce an escape-emitting code path here.

---

### Test files — `internal/log/*_test.go`, `internal/watch/*_test.go`, `test/*_test.go`

**No in-repo analog.** No test framework or harness exists; this phase establishes the convention.
**Reference:** RESEARCH.md Pitfalls 1–14 (each pitfall names its warning sign, which is directly a test assertion) and the phase requirements table.
**Highest-value tests, in priority order:**
1. **Exactly-one-refresh integration test** — create a temp repo, run a commit/branch/checkout/tag, assert the follower emits exactly 1 refresh within ~1 s (Pitfall 1's warning sign: "a test that counts renders after one `git commit` returns a number above 1"). Must also assert `git gc` produces **zero** refreshes and the watcher survives (success criterion 3).
2. **Double-read guard** — interleave a git write mid-extraction, assert the torn render is discarded and retried, bounded at 4 (Pitfall 13).
3. **Fingerprint gc-invariance** — assert identical fingerprint before/after `git gc --prune=now` on a real temp repo (verified deterministically 3× in research).
4. **Sanitization** — hostile subject with CSI, OSC title sequence, TAB, and graph characters; assert inert output in both text and JSON presenters (ROBUST-03).
5. **CLI exit codes** — outside a repo (git exit 128 → our 1), empty repo (exit 0, `head: null`, `commits: []`), `--limit`/`--skip` negative rejection before argv (D-09, Pitfall 12).
6. **Split robustness** — commit whose subject literally contains the sentinel token; assert the split still lands at the injected position (verified in research).
7. **Paging continuity** — page from offset 0 to offset N, compare overlapping line prefixes (Pitfall 6's warning sign); asserts that `--skip` is never delegated to git.
8. **Read-only assertion (ROBUST-04)** — after a run, no `*.lock` files exist and `.git/index` mtime is unchanged.
- Harness: real `git` in a temp dir via `t.TempDir()`; the phase's whole risk surface is git/kqueue behaviour, so mocking git would test the mock. Note the boundary rule: `internal/log` tests may use `os` (domain code may not).

## Shared Patterns

These apply across multiple files; the planner should reference them once rather than per-plan.

### Git invocation (applies to: `internal/git/*`, and any future shell-out)
**Source:** RESEARCH.md "Code Examples → The extraction command" (`gitEnv`), ROBUST-04.
Every invocation: explicit `[]string` argv, `exec.CommandContext`, and `Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_PAGER=cat", "GIT_TERMINAL_PROMPT=0")`. Plain `git status` was observed rewriting `.git/index` and creating `index.lock`; `GIT_OPTIONAL_LOCKS=0` suppressed both. Do **not** set `GIT_CONFIG_NOSYSTEM` by default — the user's config and aliases are part of the "identical semantics" promise.

### Read-only invariant (applies to: all packages)
**Source:** CONTEXT.md "Already locked upstream", ROBUST-04, security table "Repository mutation" row.
`internal/git` is the only package that executes git, and the only package that touches `.git` at all. No git subcommand that writes is ever invoked. `internal/watch` only registers watches (which do not open the watched files). `internal/render` does no I/O on `.git`. Neither does `internal/log`: the HEAD read lives in `internal/git/refs.go` (`ReadHead`, reading an atomically-replaced file) alongside the `for-each-ref` invocation, and `internal/log/window.go`'s `Fingerprint(head, refs []byte)` is a pure function over bytes its caller supplies — that is what keeps the no-`os` tier boundary on the domain package. The phase test asserts no lock files, unchanged `.git/index` mtime, and an unchanged `.planning/` digest.

### Sanitization at parse boundary (applies to: every field entering the model)
**Source:** RESEARCH.md Pattern 5, ROBUST-03.
One allowlist filter, applied once, at model construction — never at render. Both presenters and the future Phase 2 TUI inherit the guarantee.

### Error surfacing / exit codes (applies to: `cmd/`, `internal/follow`, `internal/watch`)
**Source:** CONTEXT.md D-09 + D-12.
Typed errors from packages; `cmd/efx-next` is the only place that maps them to exit codes. Outside-a-repo → stderr + exit 1; empty repo → exit 0; watcher death → stderr + non-zero exit, plus a final error object in NDJSON. No silent degraded mode.

### Tier boundary (applies to: `internal/log` vs everything else)
**Source:** RESEARCH.md "Tier-boundary rule the planner should enforce".
`internal/log` must not import `os/exec`, `fsnotify`, or `os` for anything but tests. If a domain type needs to parse a date or join a path, the boundary has leaked. This is a review criterion the planner should put in the plan's verification section.

## No Analog Found

Every planned file in this phase:

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| all 19 files listed in File Classification | — | — | Repository contains no Go source and no `go.mod` — this phase creates the first code in the project. Gitlglive (zsh) is a behavioural reference only; its code is not reusable (different language, different watcher, file watches, SHA-only gate). |

## Metadata

**Analog search scope:** whole repository (`/Users/lmarques/Dev/efx-next`) — `git ls-files`, `find . -name '*.go'`, root directory listing. External references read: `/Users/lmarques/.config/efx/scripts/gitlglive` (188 lines, read in full), `01-RESEARCH.md` (read in full), `.claude/CLAUDE.md` (in context).
**Files scanned:** 0 in-repo source files (none exist). 3 external reference documents.
**Tracked-source gate:** no analog path emitted here lives in a gitignored mirror — all three reference paths are outside the repo (absolute user paths) or are planning artifacts inside `.planning/`.
**Pattern extraction date:** 2026-09-12
