# Phase 3: GSD Parser (Headless) - Research

**Researched:** 2026-09-14
**Domain:** Deterministic, tolerant parsing of GSD `.planning/` artifacts into a Go model (no AI, no network), exposed as `efx-next recap --json` + a text mirror
**Confidence:** HIGH on stack, corpus vocabularies and offline availability; MEDIUM on envelope field naming (deliberately planner's discretion)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

**Already locked upstream (do not re-litigate)**
- Two-valued exit contract: 0 = success (including empty states), 1 = every rejected flag, unknown invocation, outside-a-repository run and runtime failure (Phase 1 decision lock).
- JSON envelope with a schema-version field; rich, stable per-item fields; additive-only growth (Phase 1 D-06/D-07 — the `log` envelope is the published-contract precedent).
- Empty state is success: no `.planning/` → empty model + exit 0 (mirror of unborn HEAD, Phase 1 D-09); outside a git repository → stderr + exit 1.
- Strictly read-only toward the repository and `.planning/` (no locks, no writes; recursive `.planning/` digest byte-identical after every run path) (ROBUST-04).
- The parse boundary is the single sanitize site; `.planning/` text is untrusted input — escape/OSC injection is neutralized at parse (ROBUST-03, Phase 1 decision lock).
- No AI calls, no network access (RECAP-01); deterministic parsing only.
- glamour/glow rendering of recap artifact bodies is out of scope (Out of Scope table) — recap data is structured-rendered.
- Zero timer polling (cross-phase guardrail) — the headless parse is one-shot; nothing periodic.
- Research flag (ROADMAP + STATE blocker): sample 3–5 real `.planning/` trees BEFORE locking parse rules for VERIFICATION `status`/`score` shapes and UAT result vocabularies.

**Recap JSON contract**
- **D-01:** The model carries raw parsed fields AND roadmap-locked derived state — plan status from artifact existence, wave/depends_on/autonomous from plan frontmatter, phase completion — so `recap --json` headlessly answers "where is this project". Phase 4 renders this model and adds progress precedence + KPIs; it does not re-derive status. — **Reversibility:** costly — the parser/view derivation boundary defines where Phase 4 and every script/agent consumer reads status from; relocating derivation later re-touches the model, the JSON schema and the view together.
- **D-02:** Structured content decode, not prose: full `must_haves` (both shapes), VERIFICATION per-truth verdicts plus frontmatter `status`/`score`, UAT per-item results, SUMMARY metadata; no raw markdown bodies. — **Reversibility:** costly — the published JSON's decode depth is what consumers and the tolerance surface are built on; narrowing it later removes published fields.
- **D-03:** STATE.md contributes frontmatter (current_phase, status, progress counters as a raw source, stopped_at) + Current Position + Blockers/Concerns + Pending Todos + the resume pointer. Performance Metrics and Accumulated Context prose stay out.

**Tolerance & problems**
- **D-04:** Parse problems ride in the envelope: `problems[]` is always present (empty when clean), each entry naming file, kind and message; stderr stays reserved for fatal errors and usage. — **Reversibility:** costly — consumers will read `problems[]` in-band to detect degradation; moving diagnostics to a side channel later breaks them.
- **D-05:** A degraded parse never changes the exit code: any run that ran exits 0 (empty, torn, malformed), with the degradation described in `problems[]`; exit 1 stays reserved for rejected flags, outside-repo, and an unreadable `.planning/`. — **Reversibility:** one-way — the exit code is a published contract scripts branch on; flipping degraded parses from 0 to 1 later breaks every consumer that treats 0 as "ran".
- **D-06:** Unknown vocabulary values (older-vintage VERIFICATION statuses, unfamiliar UAT result words) are preserved raw and flagged with a low-severity problem entry; structural problems (torn file, malformed frontmatter, missing artifact) keep a higher severity, so vocabulary drift never drowns real damage.

**Text output**
- **D-07:** Phase 3 ships the text mirror: bare `efx-next recap` prints human-readable text; `--json` is the machine contract. This fulfills CLI-02's plain-text clause for the recap half of the subcommand seam and gives a usable static recap in a pane before Phase 4's live view exists (same reasoning as `--follow` shipping in Phase 1).
- **D-08:** Text shape is the sectioned report — Position / Phases / Attention (mockup in Specifics). Colors follow the same profile rules as `log`: SGR when stdout is a TTY and `NO_COLOR` is unset, `--color=always|never` override.
- **D-09:** The Phases section stays at phase granularity — one line per phase; per-plan detail is Phase 4's drill-down job.

**Target discovery & corpus**
- **D-10:** `recap` discovers the repo root from cwd via git (the same discovery `log`/`tui` use) and reads `.planning/` at that root; running from any subdirectory works; outside a git repository → exit 1. One discovery rule for the whole tool. — **Reversibility:** one-way — scripts and agents invoke recap from arbitrary cwds; flipping the discovery rule later silently changes which project a given command reports.
- **D-11:** Corpus = criterion set + diverse vintages: this repo (current GSD-core shapes) + efx-mux (older, milestone-grouped v0.1–v0.3 layouts and filename-convention variants) + 2–3 of the other local trees adding distinct vintages (candidates: efx-motion-editor, efx-kanba, yt-analyzer, efx-paint-rust). Research samples them read-only before locking vocabularies.
- **D-12:** Fixtures are hybrid: trimmed real snapshots of the two criterion trees committed to testdata/ (shape fidelity) plus synthesized minimal fixtures for what cannot be snapshotted — torn/truncated files, decimal phases, both `must_haves` shapes, hostile content.

**Derived-flags boundary**
- **D-13:** The model carries per-entity flags AND count roll-ups — per phase and per project: human checkpoints (`autonomous: false`), verification failures, blocked UAT items. These sums have a single source (the artifacts), so no precedence rule is at stake; Phase 4's KPI-03 becomes a render. Progress (STATE counters vs artifact-derived — the two-source case) and its documented precedence rule stay Phase 4 (KPI-01). — **Reversibility:** costly — the KPI numbers become published fields; relocating aggregation to Phase 4 later removes them from the contract.

### Claude's Discretion
- Exact envelope key names and nesting (phases with nested plans; how waves appear); the recap schema-version value and its relation to the `log` envelope version.
- Progress precedence rule (STATE counters vs artifact-derived) — deliberately left to Phase 4 (KPI-01).
- No `--path` flag in v1 (`cd` / `git -C` covers cross-repo invocations); additive later if needed.
- Snapshot trim rules (which files survive in testdata copies); problem-record fields beyond file/kind/message; severity naming.
- Torn-read handling mechanics (a double-read guard in Phase 1's spirit vs read-once-and-report) — for research/planning. RECAP-04's "keep last good" is Phase 4's live-view behavior; the one-shot's equivalent is the partial model + `problems[]`.
- Empty-state text wording; parse architecture (goldmark AST vs line-based, per CLAUDE.md guidance); package naming (`internal/gsd` vs `internal/recap`); exact JSON field names for flags/counts.

### Deferred Ideas (OUT OF SCOPE)
None — discussion stayed within phase scope.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| RECAP-01 | Recap view deterministically parses `.planning/` artifacts (ROADMAP.md, STATE.md, phase PLAN/SUMMARY/VERIFICATION/UAT files) — no AI, no network | Artifact grammar fully mapped from gsd-core templates + its own readers (plan-scan.cjs, roadmap.cjs, phase-id.cjs) and 6 real trees; the only dependency (`go.yaml.in/yaml/v3 v3.0.4`) proven to resolve offline (`GOPROXY=off` tidy+build, exit 0); no `net`/`net/http` package in the binary's dependency graph |
| RECAP-04 | Parsing is tolerant: torn/partial/malformed artifacts never blank the view; all ROADMAP sections optional; decimal phase ordering (`02.1`); both plan filename conventions; both `must_haves` shapes | Vocabulary-only-but-raw strategy (D-06) plus per-file error isolation; decimal ordering anchored to `comparePhaseNum` semantics (phase-id.cjs:646-700); both filename conventions anchored to `plan-scan.cjs:84-116` (flat root vs nested `plans/`); both `must_haves` shapes evidenced in-repo (01-01-PLAN.md:44-57 strings; 01-05-PLAN.md:34-46 maps) |
| CLI-02 | (plain-text clause only, per D-07) `efx-next recap` prints plain text usable outside a TTY | Text mirror rides `render.ProfileFrom`/`render.Style` (color.go:32-53, text.go:80-85); sectioned report per the CONTEXT mockup; section shape needs beyond JSON are enumerated in Architecture Patterns |
</phase_requirements>

## Summary

Phase 3 parses an own-format, agent-written markdown corpus. Every artifact kind has a published template (`.claude/gsd-core/templates/`), a first-party reader in the vendored GSD runtime (`.claude/gsd-core/bin/lib/*.cjs`), and six real trees on this machine to sample for vintage drift. The corpus study (below) closes the ROADMAP-mandated research flag: the VERIFICATION `status` union is `passed | human_needed | gaps_found | verified | failed_superseded`, the per-truth verdict column is wildly free-form (≈40 tokens), `score` is a near-free-text string with a dominant `N/M must-haves verified` kernel, and UAT results include bracket-annotated and free-text forms. All of it is decodable with one rule: normalize what is known, preserve everything else raw, and flag vocabulary drift at low severity so real structural damage stays visible.

Two dependency facts shape the plan. First, the only candidate new dependency is `go.yaml.in/yaml/v3` — the module cache holds **v3.0.4** with a complete zip, and a throwaway module proved `GOPROXY=off go mod tidy && GOPROXY=off go build` exit 0 against it. Second, goldmark (the CLAUDE.md stack's markdown suggestion) is **not** fully cached at v1.8.6 (only `.info`/`.mod`; no zip) — but v1.7.8 (glamour's own transitive version) is fully cached. Research recommends **not** adding goldmark at all: the artifact bodies are headings + bullets + tables only, gsd-core's own readers are line/regex-based at this exact grammar, and a scanner has no failure mode — which is what RECAP-04 needs. If a later phase wants goldmark, it must pin **v1.7.8**, never v1.8.6, or the offline build breaks.

The tolerance contract translates into a concrete architecture: a bounded read-only walk of `.planning/` (regular files only), per-file frontmatter split + `yaml.Unmarshal` into permissive intermediate types, line-anchored body scans, `log.Sanitize` on every string entering the model, and a tree-fingerprint double-read guard reusing the generic `log.GuardedExtract` — with the recap-specific twist that an exhausted guard parses the last snapshot, records a `torn` problem, and still exits 0 (D-05).

**Primary recommendation:** `internal/gsd` (model + scan + parse, mirroring `internal/log`), presenters added to `internal/render` (`recap.go` JSON envelope, `recap_text.go` sectioned report), `runRecap` in `cmd/efx-next/main.go` mirroring `runLog` — with `go.yaml.in/yaml/v3 v3.0.4` as the single new module dependency and a testdata fixture set of trimmed snapshots (this repo + efx-mux milestone-grouped) plus synthesized tolerance fixtures.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Subcommand dispatch, flag validation, exit mapping | CLI entry (`cmd/efx-next/main.go`) | — | Phase 1 lock: `main` is the only `os.Exit` site and validates parsed values before any work (main.go:131-134); `recap` lands in the `run()` switch beside `log` (main.go:47-54) |
| Repo-root discovery | Adapter (`internal/git.Discover`) | — | D-10 reuses the single discovery rule; `ErrNotARepo` → stderr + exit 1 (discover.go:25-34) |
| `.planning/` walk + artifact reads | Adapter boundary (fs, inside the parser package) | — | Only the parser package touches `.planning/`; read-only, bounded, regular-file-only (plan-scan.cjs:44-50 is the DoS precedent) |
| Frontmatter/bodies/vocabulary parsing, normalization | Domain (`internal/gsd`) | — | RECAP-01: the deterministic, testable headless core |
| Derived state: plan status, phase completion, per-phase/project flag roll-ups (D-01/D-13) | Domain (`internal/gsd`) | — | Locked: Phase 4 renders the model and never re-derives status |
| `problems[]` assembly, severities | Domain (`internal/gsd`) | — | D-04/D-06: problems are model data, not presenter warnings |
| Sanitization of `.planning/` strings | Domain, at the parse boundary | — | Phase 1 lock (ROBUST-03): sanitize on model entry so JSON/text/Phase-4-TUI inherit it for free (sanitize.go:17-22) |
| JSON envelope + text mirror | Presenter (`internal/render`) | — | Existing pattern: whole-object marshal, `SetEscapeHTML(false)`, one trailing newline (json.go:51-75); profile resolved once at the entry (color.go:32-38) |
| Live `.planning/` refresh | TUI tier (Phase 4) | watcher (Phase 1) | Out of scope; Phase 3 is one-shot (zero-polling guardrail) |

## Vocabulary Corpus Study (research-flag deliverable)

**Method (read-only).** Sampled all six local trees named by D-11 — this repo (current GSD-core vintage), `/Users/lmarques/Dev/efx-mux/.planning` (milestone-grouped v0.1–v0.3), and all four discretionary candidates `/Users/lmarques/Dev/efx-motion-editor/.planning`, `/Users/lmarques/Dev/efx-kanba/.planning`, `/Users/lmarques/Dev/yt-analyzer/.planning`, `/Users/lmarques/Dev/efx-paint-rust/.planning` (the flag asked for 3–5; six were available, so all four candidates were read). Evidence commands (all counted/verified this session):

```bash
grep -rhE '^status:[[:space:]]*\S' --include='*-VERIFICATION.md' <6 trees> | sort | uniq -c
grep -rhoE '^(\*\*Score\*\*|score):.*' --include='*-VERIFICATION.md' <5 trees> | sort | uniq -c
grep -rhE '^result:' --include='*-UAT*.md' <5 trees> | sort | uniq -c
grep -rhE '^\|[^|]*\|[^|]*\|[^|]*\|' --include='*-VERIFICATION.md' <5 trees> | awk -F'|' '{gsub(/^[ \t]+|[ \t]+$/,"",$4); print $4}' | sort | uniq -c
```

The template floor (what the current GSD templates declare) is cited so the union is visibly a superset: verification `status: passed | gaps_found | human_needed` [VERIFIED: .claude/gsd-core/templates/verification-report.md:13 — `status: passed | gaps_found | human_needed`], `score: N/M must-haves verified` [VERIFIED: verification-report.md:14 — `score: N/M must-haves verified`], per-truth `✓ VERIFIED | ✗ FAILED | ⚠️ PRESENT_BEHAVIOR_UNVERIFIED | ✓ VERIFIED (coincidental-reliance) | ? UNCERTAIN` [VERIFIED: verification-report.md:44-48], UAT `status: testing | partial | complete | diagnosed` [VERIFIED: .claude/gsd-core/templates/UAT.md:11 — `status: testing | partial | complete | diagnosed`] and UAT `result` values `[pending], pass, issue, skipped, blocked` [VERIFIED: UAT.md:97 — `- \`result\` values: [pending], pass, issue, skipped, blocked`].

### Observed union per vocabulary family, with classification

| # | Family | Observed values (union, with counts where harvested) | Source trees / file evidence | Classification |
|---|--------|------------------------------------------------------|------------------------------|----------------|
| V1 | VERIFICATION frontmatter `status` (114 files) | `passed` 70, `human_needed` 37, `gaps_found` 5, `verified` 1, `failed_superseded` 1 | 5 trees; `status: failed_superseded` verbatim at `/Users/lmarques/Dev/efx-motion-editor/.planning/milestones/v0.8.0-phases/36.2-.../36.2-VERIFICATION.md:2` (and same value in `36.2-UAT.md:2`); `verified` at efx-paint-rust v0.1.0/03 | KNOWN: `passed`, `gaps_found`, `human_needed` (template floor). PRESERVED-UNKNOWN (low severity): `verified`, `failed_superseded`. Failure-counting (D-13): `gaps_found` + `failed_superseded` count as verification failures; `verified`/unknown do not (additive later) |
| V2 | VERIFICATION `score` (string) | Dominant kernel `N/M must-haves verified` (150+; e.g. `5/5`, `9/11`, `0/7`); variants `N/M success criteria verified`; bare `N/M`; `20/20 decision contracts verified`; `10/10 UAT checks passed`; `administrative closure; 8/8 child evidence phases reviewed`; `9/9 must-haves verified (automated); 1 criterion requires human`; `5/5 must-haves verified (user approved 2026-04-02)`; non-fraction `"failed/superseded"` (quoted YAML) | 5 trees; in-repo canonical `score: 12/12 must-haves verified` [VERIFIED: .planning/phases/01-headless-foundation/01-VERIFICATION.md:5]; display line `**Score:** 12/12 truths verified (0 present, behavior-unverified; 0 overrides)` [VERIFIED: 01-VERIFICATION.md:97] | PRESERVE RAW (D-02 requires `score` in the model). Best-effort derived pair: leading `N/M` as integers when present, else null. No problem entry for an unusual score (it is free text by nature) |
| V3 | Per-truth verdict column (Observable-Truths tables) | `VERIFIED` 1240, `✓ VERIFIED` 470, `Verified` 58, `VERIFIED (code)` 17, `USER_VERIFIED` 14, `? HUMAN NEEDED` 14, `PASS` 9, `PARTIAL` 9, plus `✗ FAILED`, `✓ VERIFIED (coincidental-reliance)`, `⚠️ PRESENT_BEHAVIOR_UNVERIFIED`, `? UNCERTAIN`, `PASSED (override)`, `NEEDS_HUMAN`, `OK`, `not violated`, `SUPERSEDED by 03-10`, `◐ NOT SEPARATELY RECORDED`, compound forms (`VERIFIED (code) / ? (runtime)`); the harvest also contains non-truth tables (264x `Status`-style headers, dash rows) because markdown gives no typed table | 5 trees; `PASSED (override)` verbatim at `/Users/lmarques/Dev/efx-mux/.planning/milestones/v0.1.0-phases/07-server-pane-agent-support/07-VERIFICATION.md:90` (`| 1 | Main panel has a collapsible server pane (...) | PASSED (override) | ServerPane component in main-panel.tsx; ...`); in-repo `✓ VERIFIED` rows [VERIFIED: .planning/phases/01-headless-foundation/01-VERIFICATION.md:82-95] | Normalize by leading token only: success-shaped = value starts with `VERIFIED`/`Verified`/`PASSED`/`PASS`/`✓`; failure-shaped = starts with `✗`/`FAILED`/`FAIL`; human-shaped = contains `HUMAN`; everything else PRESERVED-UNKNOWN (low severity). Only failure-shaped verdicts feed the per-truth failure count; compound forms keep raw text |
| V4 | UAT item `result` | `pass` 381, `issue` 99, `[pending]` 58, `passed` 18, `pass (retest)` 9, `skipped` 8, `blocked` 4, bracket-annotated `[passed — native UAT 2026-07-26]` 3, `[blocked — needs ≥2 tracks; ...]` 2, `superseded_deferred` 1, bare `pending` 1, free text `passed — user did not report this firing as a bug; ...` 1 | 5 trees; in-repo canonical `result: pass` [VERIFIED: .planning/phases/02-live-log-view/02-UAT.md:17 — `result: pass`] | KNOWN set = `pass`, `passed`, `issue`, `skipped`, `blocked` (+ `[pending]`/`pending` as pending). Normalize by first word, optionally after stripping `[...]`/`⚠`; annotate-bracket forms keep the raw string. `pass (retest)`, `passed — ...` map to their head word. Blocked-counting (D-13): head word `blocked` (bracket form included); `superseded_deferred` is PRESERVED-UNKNOWN and does NOT count as blocked |
| V5 | UAT frontmatter `status` | `testing`, `partial`, `complete`, `diagnosed` (template), plus observed `resolved`, `passed`, `failed_superseded` | `status: failed_superseded` at `36.2-UAT.md:2`; in-repo `status: complete` [VERIFIED: .planning/phases/02-live-log-view/02-UAT.md:2] | KNOWN: the template four. PRESERVED-UNKNOWN: `resolved`, `passed`, `failed_superseded` (low severity) |
| V6 | UAT filename families | `NN-UAT.md` 65, `NN-HUMAN-UAT.md` 15, `NN-UAT-r2.md` 1, `NN-HUMAN-UAT-2.md` 1, quick-task UATs (`kgf-UAT.md`, `dby-UAT.md`), derivatives (`dby-POST-UAT-PLAN.md`) | `find <5 trees> -name '*-UAT*.md'`; in-repo `02-UAT.md`, `01-UAT.md` | Phase-dir UAT discovery pattern: `<prefix>-UAT*.md` and `<prefix>-HUMAN-UAT*.md`, case-insensitive stem, first match wins by canonical order (UAT > HUMAN-UAT > numbered variants); quick/ and debug/ UATs are out of scope |
| V7 | PLAN frontmatter | `wave`: ints 0–18; `depends_on`: `[]` / block list / `["01-01"]` / `[01-01]` (unquoted — YAML flow seq of strings) / `['01-01']`; `autonomous`: true 706 / false 150; `plan`: bare int; `type: execute`; `gap_closure: true`; `requirements: [CLI-02, LOG-01, ...]`; `status: superseded` (exclusion marker) | In-repo `wave: 1` [VERIFIED: .planning/phases/01-headless-foundation/01-01-PLAN.md:5], `depends_on: []` [VERIFIED: 01-01-PLAN.md:6] and `depends_on: [01-04]` [VERIFIED: .planning/phases/01-headless-foundation/01-05-PLAN.md:6], `autonomous: true` [VERIFIED: 01-01-PLAN.md:26], `requirements: [CLI-02, LOG-01, ROBUST-03, ROBUST-04]` [VERIFIED: 01-01-PLAN.md:27] | KNOWN (typed): wave, depends_on, autonomous, plan, type, requirements. `status: superseded` = the plan-scan exclusion marker (plan-scan.cjs:74-75); `status: halted` stays counted (#2830 per plan-scan.cjs:217-218). Unknown keys ignored silently (additive growth) |
| V8 | PLAN `must_haves` shapes (the "both shapes" clause) | Shape A (map items): `artifacts: - path: ... / provides: ...`; Shape B (plain strings): `artifacts: - "go.mod / go.sum — module ..."`. In-repo counts: **map=11, str=61** across our 9 plan files; both shapes also in the other trees (motion-editor/paint-rust have string artifacts; `- path:` maps in mux/kanba/motion-editor). `truths:` always a list of strings (854/854); `key_links:` map-shaped or inline strings/`[]` | Shape B verbatim [VERIFIED: .planning/phases/01-headless-foundation/01-01-PLAN.md:44-57 — `artifacts:` then `    - "go.mod / go.sum — module github.com/lmarques/efx-next, go directive 1.25.8, ..."`] and truth item `    - "\`efx-next log --json\` in any git repository exits 0 and prints one JSON envelope ..."` [VERIFIED: 01-01-PLAN.md:37]; Shape A verbatim [VERIFIED: .planning/phases/01-headless-foundation/01-05-PLAN.md:34-38 — `artifacts:` / `    - path: internal/git/discover.go` / `      provides: "func CommonDir(ctx) — \`git rev-parse --git-common-dir\`, absolutised"`] | Both KNOWN. Decode `artifacts[]` as a union: item is either `{path, provides, min_lines?, exports?, contains?}` or a bare string (wrap as `{path: <string>, provides: ""}` or a dedicated `raw` field). Same for `key_links[]`. A decode failure here must never fail the plan (RECAP-04) |
| V9 | SUMMARY frontmatter | `status: complete | halted | blocked`; `coverage[].verification[].status: pass | fail | unknown`; `human_judgment`; `actuals{tokens,tasks,commits}`; `key-files{created,modified}`; `requirements-completed` | Template floor [CITED: .claude/gsd-core/templates/summary.md]; plan-scan semantics: blocked summaries dropped from countable pairing (#3345, plan-scan.cjs:210-219), halted stays counted | KNOWN: status trio + coverage status trio. Note the count semantics are locked by plan-scan.cjs, not by us |
| V10 | ROADMAP layouts and phase bullets | Layout A (flat): `## Phases` bullet list + `## Phase Details` + `### Phase N:` sections + 4-column Progress table. Layout B (milestone-grouped): `## Milestones` + `<details>` blocks + `#### Phase N:` under milestone headings + per-milestone `vX.Y.Z-ROADMAP.md` files. Bullet grammar variants: `- [x] Phase 1: Scaffold + Entitlements (4/4 plans) -- completed 2026-04-06` (double-hyphen date separator) and `- [x] Phase 43.1: ... (12/12 plans) — completed 2026-08-10 (INSERTED)` (em-dash); `(INSERTED)` marker; `Phase 6.1` decimals | efx-mux `.planning/ROADMAP.md:15` and `:21` (`- [x] Phase 6.1: Migrate Arrow.js -> Preact (6/6 plans) -- completed 2026-04-08 (INSERTED)`) [VERIFIED: corpus read]; motion-editor `.planning/ROADMAP.md:25-33` (em-dash form) [VERIFIED: corpus read]; in-repo flat layout `.planning/ROADMAP.md:27-40` [VERIFIED: .planning/ROADMAP.md:36-40] | KNOWN: both layouts, both bullet variants. Every section optional (RECAP-04); a phase may exist as a bullet without a details section and vice versa — both are inventory sources |
| V11 | Phase-id grammar and ordering | Token: digits + optional letter suffix + dotted decimals (`12A`, `12.1`, `3.2.1`), optional project-code prefix, optional `(tag)`. Ordering: integer → letter suffix (absent sorts first) → decimal segments compared as ints with 0 for missing, so `2 < 2.1 < 2.1.1 < 2.2 < 3` | [VERIFIED: .claude/gsd-core/bin/lib/phase-id.cjs:61 — `const PHASE_NUMBER_TOKEN_SOURCE = '\\d+[A-Z]?(?:\\.\\d+)*';`]; sort core [VERIFIED: phase-id.cjs:674-698 — `const intDiff = parseInt(pa[1], 10) - parseInt(pb[1], 10);` … `if (aDecParts.length === 0 && bDecParts.length > 0) return -1;`]; continuation segment `\\d{2}(?!\\d)` [VERIFIED: phase-id.cjs:92] | KNOWN. Port the exact semantics (they are the producer's own ordering). Note the dir-name token may use `[.-]` separators in headings [VERIFIED: roadmap.cjs:364] |
| V12 | STATE.md frontmatter | `gsd_state_version: 1.0` (unquoted, 4 trees) vs `"1.0"` (quoted, 2 trees); `status`: `executing` 3, `planning` 2, `unknown` 1; `current_phase`: `3` (int), `02` (zero-padded), `"52.2"` (quoted decimal) | Union harvested across all 6 trees' STATE.md files; in-repo `gsd_state_version: "1.0"` and `current_phase: 3` [VERIFIED: .planning/STATE.md:2 and :4] | KNOWN: status set incl. `unknown` (semantically "not yet set"). All version/phase scalars decoded as RAW STRINGS (never typed as number) — see Pitfall 1 |

### What this changes for planning

- **No vocabulary value is allowed to fail the parse.** Every family above resolves to: typed what is known, raw string otherwise, `problems[]` entry at low severity for the unknown ones. The only high-severity problems are structural: unreadable file, unterminated frontmatter fence, YAML that errors, a torn snapshot (fingerprint moved), or an artifact that is not a regular file.
- **"Missing artifact" needs a distinction the CONTEXT does not spell out** (research finding): a phase with no VERIFICATION.md or no UAT.md is the *normal* pre-verification state (this repo's phases 3–5 have no dirs at all) and MUST NOT generate problems. A "missing artifact" problem is only for a *referenced-but-absent* artifact — e.g. a plan without its SUMMARY once the plan-set is closed is *state*, not damage (plan-status derivation, D-01), while a ROADMAP bullet referencing a phase with no directory anywhere is worth exactly one low/medium note, never a blank model.
- The `score` field, UAT `result` strings and the per-truth verdict cell are all **free text in the wild**; the model stores raw + a normalized head token, and no consumer may assume the normalized token exists.

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard | Conf |
|---------|---------|---------|--------------|------|
| Go stdlib only (plus the two existing direct deps) | go 1.27.1 toolchain | scanning, string work, JSON writer, hashing | The whole parse is `os.ReadFile` + line scans + `yaml.Unmarshal`; no other runtime is needed | HIGH |
| `go.yaml.in/yaml/v3` | **v3.0.4** | YAML frontmatter decode (`STATE.md`, `PLAN.md`, `VERIFICATION.md`, `UAT.md`, `SUMMARY.md`) | The maintained successor of `gopkg.in/yaml.v3` per CLAUDE.md; **verified fully cached and offline-resolvable at v3.0.4** (see Version verification). Do NOT hand-roll frontmatter decoding — `must_haves` is nested YAML | HIGH [VERIFIED: module cache + offline build] |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| (reuse) `internal/log.Sanitize` | repo | Strict rune-allowlist sanitizer at the parse boundary | Called on every string entering the `internal/gsd` model; it drops C0/C1/DEL, replaces TAB, substitutes U+FFFD for invalid UTF-8 [VERIFIED: internal/log/sanitize.go:23-35] |
| (reuse) `internal/log.GuardedExtract` | repo | Generic double-read race guard | Tree-level torn-write detection; `GuardedExtract[T any](attempts int, extract func() (T, error), fingerprint func() (string, error))` [VERIFIED: internal/log/window.go:65] |
| (reuse) `internal/render.ProfileFrom` / `Style` | repo | Colour profile + SGR wrapping for the text mirror | Same rules as `log` (D-08): `--color` modes x `NO_COLOR` x `term.IsTerminal`, resolved once [VERIFIED: internal/render/color.go:32-53], [VERIFIED: internal/render/text.go:80-85] |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| Line-anchored body scanning (recommended) | goldmark v1 (AST walk over headings/lists/tables) | CLAUDE.md lists goldmark v1.8.6 as MEDIUM-confidence for artifact bodies, and its Stack Pattern says "goldmark v1 (AST walk …) **or line-based if the structure proves fully regular**". The corpus proves the structure fully regular (headings/bullets/tables only), and gsd-core's own readers are line/regex-based against this exact grammar [VERIFIED: roadmap.cjs:364, :392, :484, :642, :1335, :1358]. **If goldmark is still wanted, it MUST be v1.7.8 — v1.8.6 does not resolve offline** (only `.info`/`.mod` cached, no zip) |
| `go.yaml.in/yaml/v3` v3.0.4 (recommended) | `go.yaml.in/yaml/v3` v3.0.2 (CLAUDE.md's listed version) | v3.0.2 is NOT in the local cache; only v3.0.4 is (info+mod+zip+ziphash). Pin v3.0.4 or the offline build breaks |
| `goccy/go-yaml` | — | Only if YAML 1.1 semantics/comments are needed; not cached; unnecessary |
| Hand-rolled `key: value` frontmatter split | `yaml.Unmarshal` | `must_haves` proved nested (maps, lists, maps-of-lists) — hand-rolling is a guaranteed outage; the only hand-rolled part may be the `---` fence split itself |

### Installation

```bash
# Offline-safe (module cached); from the repo root:
GOPROXY=off go get go.yaml.in/yaml/v3@v3.0.4
GOPROXY=off go mod tidy
GOPROXY=off go build ./...
# Goldmark, only if a later decision adds it — never v1.8.6 offline:
# GOPROXY=off go get github.com/yuin/goldmark@v1.7.8
```

### Version verification

```bash
ls "$(go env GOMODCACHE)/cache/download/go.yaml.in/yaml/v3/@v/"
#   list  v3.0.4.info  v3.0.4.lock  v3.0.4.mod  v3.0.4.zip  v3.0.4.ziphash   ← complete
ls "$(go env GOMODCACHE)/cache/download/github.com/yuin/goldmark/@v/"
#   v1.8.6.info  v1.8.6.mod            ← NO zip: v1.8.6 cannot build offline
#   v1.7.8.info  v1.7.8.mod  v1.7.8.zip  v1.7.8.ziphash   ← complete (glamour's version)
```

Positive offline proof (throwaway module, `mktemp -d`; exact output this session):

```text
=== tidy (GOPROXY=off) ===
tidy exit: 0
=== build (GOPROXY=off) ===
build exit: 0
=== resolved versions ===
github.com/yuin/goldmark v1.7.8
go.yaml.in/yaml/v3 v3.0.4
```

Also verified: `github.com/yuin/goldmark@v1.7.8` and `go.yaml.in/yaml/v3@v3.0.4` are both **extracted** under `/Users/lmarques/go/pkg/mod/` (not just download-cached), and `charm.land/glamour/v2@v2.0.1` has a complete zip (relevant only for a later phase).

## Package Legitimacy Audit

The seam's legitimacy check supports `npm|pypi|crates` only — `gsd_run query package-legitimacy check --ecosystem go go.yaml.in/yaml/v3` returns `Error: Usage: gsd-tools package-legitimacy check --ecosystem <npm|pypi|crates> <pkg1> ...`. For this Go module the equivalent evidence is used instead:

| Package | Registry | Signals | Source Repo | Verdict | Disposition |
|---------|----------|---------|-------------|---------|-------------|
| `go.yaml.in/yaml/v3` | Go module proxy (`go.yaml.in` — the YAML org's vanity domain, official successor import path of `gopkg.in/yaml.v3`; CLAUDE.md's own stack table lists the v3.0.2 line) | v3.0.4 fully cached (zip+ziphash), already extracted on this machine as `go.yaml.in/yaml/v3@v3.0.4`, resolves with `GOPROXY=off` (tidy+build exit 0) | `yaml/go-yaml` (the maintained fork consumed via the org domain) | OK (equivalent evidence) | Approved — pin `v3.0.4` |
| `github.com/yuin/goldmark` (only if a later decision adds it) | Go module proxy | v1.7.8 complete (zip+ziphash, extracted); v1.8.6 incomplete | `yuin/goldmark` | OK (equivalent evidence) | Approved only at **v1.7.8**; v1.8.6 does not resolve offline |

**Packages removed due to SLOP verdict:** none
**Packages flagged as suspicious:** none — both are well-known, pre-existing in this machine's module cache; no postinstall-script surface exists in Go modules.

## Architecture Patterns

### System Architecture Diagram

```
cwd
 │
 ▼
[cmd/efx-next main.run] ── "recap" ──► [runRecap]  (flag parse + validation FIRST, like runLog)
                                            │  profile := render.ProfileFrom(color, os.Stdout)
                                            ▼
                                  [internal/git.Discover] ── ErrNotARepo ──► stderr + exit 1 (D-10)
                                            │ gitDir → repoRoot = dir(gitDir)
                                            ▼
        ┌─────────────────────── internal/gsd.Parse(repoRoot) ───────────────────────┐
        │  scan: repoRoot/.planning/**  (bounded, regular files only, no symlink walk)│
        │    ├─ ROADMAP.md        → layout A or B → phases[] (bullets + detail heads) │
        │    ├─ STATE.md          → frontmatter + Position/Blockers/Todos/Resume      │
        │    ├─ phases/*/ and milestones/*-phases/*:                                  │
        │    │    PLAN-* / *-PLAN.md (+ plans/ nested)  → plan + must_haves           │
        │    │    SUMMARY-* / *-SUMMARY.md              → metadata + status           │
        │    │    *-VERIFICATION.md                     → status/score + verdicts     │
        │    │    *-UAT*.md                             → items + results             │
        │    │    (CONTEXT/RESEARCH/REVIEW/etc.: ignored, never problems)             │
        │    └─ per-file: frontmatter split → yaml decode → line scans → SANITIZE     │
        │  derive (D-01/D-13): plan status, phase completion, flag roll-ups           │
        │  problems[]: {file, kind, severity, message}   (always present, D-04)       │
        └───────────────────────────────────┬─────────────────────────────────────────┘
                                            │  Model (+ problems)  — torn guard: log.GuardedExtract
                                            ▼
             [internal/render]  ── recap --json ──► WriteRecapEnvelope  (one JSON object, 1 newline)
                                ── bare recap ────► WriteRecapText      (Position/Phases/Attention)
                                            │
                                            ▼
                                  stdout            exit 0 ALWAYS (even degraded/empty, D-05)
```

### Recommended Project Structure

```
internal/gsd/            # the domain: mirrors internal/log's role for .planning/
├── model.go             # Project, State, Roadmap, Phase, Plan, PlanFiles, Verification,
│                        #   VerificationTruth, UAT, UATItem, Problems, Flags, Totals
├── scan.go              # .planning/ discovery: bounded walk, regular-file guard, phase-dir filter
├── frontmatter.go       # `---` fence split (BOM/CRLF tolerant) + yaml.Unmarshal into permissive types
├── roadmap.go           # layouts A/B: heading scan `#{2,4} Phase …`, bullet scan, Progress table
├── state.go             # STATE frontmatter + the four body extracts (D-03)
├── phase.go             # per-phase dir: plans/summaries/verification/uat decode + status derivation
├── order.go             # phase token grammar + comparePhaseNum port (V11)
├── problems.go          # Problem kinds + severities
└── testdata/            # trimmed snapshots (this repo, efx-mux) + synthesized tolerance fixtures
internal/render/
├── recap.go             # WriteRecapEnvelope — mirrors json.go exactly (whole doc, SetEscapeHTML(false))
└── recap_text.go        # WriteRecapText — sectioned report, render.Style/Profile
cmd/efx-next/main.go     # run() switch gains "recap" → runRecap (mirrors runLog: main.go:114-221)
test/                    # cli_contract_test.go + readonly_test.go + hostile_test.go gain recap rounds
```

### Pattern 1: Whole-document JSON envelope (reuse, do not re-invent)

**What:** Marshal one envelope struct, empty slices constructed explicitly, `SetEscapeHTML(false)`, exactly one trailing newline.
**When to use:** `recap --json` — the machine contract.
**Example (the existing precedent, to mirror):**

```go
// Source: internal/render/json.go:51-75 (VERIFIED)
func WriteEnvelope(w io.Writer, win log.Window) error {
	out := jsonEnvelope{ ..., Commits: make([]jsonCommit, 0, len(win.Commits)) }
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}
```

Proposed recap envelope **shape** (planner locks the names; content is D-01/D-02/D-03/D-13-locked):

```json
{
  "schemaVersion": 1,
  "project":  { "root": "/abs/repo", "milestone": "v2.0.5", "hasPlanning": true },
  "state":    { "status": "planning", "currentPhase": "3", "stoppedAt": "...",
                "position": {...}, "blockers": [...], "pendingTodos": [...], "resume": {...},
                "progress": { "totalPhases": 5, "completedPhases": 2, "totalPlans": 11, "completedPlans": 11 } },
  "roadmap":  { "layout": "flat|milestone-grouped", "milestones": [...] },
  "phases": [ { "id": "3", "num": "03", "slug": "gsd-parser-headless", "name": "GSD Parser (Headless)",
                "status": "planned|in-progress|complete|verified",
                "wave": null, "dependsOn": [], "autonomous": true,
                "plans": [ { "id": "03-01", "wave": 1, "dependsOn": [], "autonomous": true,
                             "status": "planned|executed|complete|halted|superseded",
                             "mustHaves": {...}, "summary": {...} } ],
                "verification": { "status": "passed", "score": "12/12 must-haves verified",
                                  "scoreNum": 12, "scoreDen": 12, "truths": [{"text":"...","verdict":"✓ VERIFIED"}] },
                "uat": { "status": "complete", "items": [{"name":"...","expected":"...","result":"pass"}] },
                "flags": { "humanCheckpoints": 0, "verificationFailures": 0, "blockedUat": 0 } } ],
  "totals":   { "phases": 5, "plans": 11, "problems": 0, "flags": {...} },
  "problems": [ { "file": ".planning/ROADMAP.md", "kind": "vocabulary", "severity": "low", "message": "..." } ]
}
```

### Pattern 2: Line-anchored body scanning (the recommended parse architecture)

**What:** Read the file as lines; anchor on GSD's own grammar: headings `^ {0,3}#{2,4}\s+(Phase\s+)?<token>` (level-agnostic — that is exactly what gsd-core does), bullets `^-\s*\[[ x]\]\s*`, table rows `^\|`, fenced blocks `^````.
**When to use:** Every markdown body (ROADMAP, STATE sections, VERIFICATION truth tables, UAT tests).
**Why:** gsd-core's readers are regex/line-based against this grammar [VERIFIED: roadmap.cjs:364 — `const phasePattern = new RegExp('^ {0,3}#{2,4}\\s*${phaseHeadingPrefixSrcFor(PHASE_HEADING_BASELINE.ANY_BRACKET, convention, true)}([A-Za-z]?\\d+[A-Z]?(?:[.-]\\d+)*)(?:\\s*\\([^)\\n]{0,200}\\))?\\s*:\\s*([^\\n]+)', 'gim');`], and a scanner has no structural failure mode.

### Pattern 3: Permissive frontmatter decode

**What:** Split `---` (tolerate a BOM before it and CRLF), `yaml.Unmarshal` into a **permissive intermediate** (`map[string]any` or a struct with `yaml:",inline"` + explicit fields typed as `any`), then normalize field-by-field into the typed model. Scalars that look numeric but are identifiers (version strings, phase numbers) are re-read from `yaml.Node`/raw string to preserve `"52.2"`, `02`, `1.0`.
**When to use:** Every frontmatter. Never `yaml.Unmarshal` directly into a strict typed struct — the corpus proves 3+ type drifts (V7, V8, V12).

### Pattern 4: Torn-read guard with recap-specific failure handling

**What:** Reuse `log.GuardedExtract` with a `.planning/` fingerprint = sha256 over sorted `(relpath, size, mtimeNano, ino)` of every artifact (a stat walk; no content re-read). On `ErrTornRead` after the retry budget: parse the last snapshot anyway, record a `torn` problem, exit 0.
**When to use:** Around the whole scan+parse (mirrors `runLog`'s `log.GuardedExtract(4, extract, fingerprint)` [VERIFIED: cmd/efx-next/main.go:181-195]).
**Why the difference:** the log's guard *discards* a torn read and fails typed; D-05 forbids the recap from failing on degradation.

### Pattern 5: Phase token + ordering port

**What:** Port `comparePhaseNum` semantics exactly (V11). Key lines to port, verbatim: integer compare first; letter suffix with absent-first; decimals as int segments with 0 fill; `if (aDecParts.length === 0 && bDecParts.length > 0) return -1;` — the "2 sorts before 2.1" rule [VERIFIED: phase-id.cjs:670-698].
**When to use:** Sorting `phases[]` everywhere (model, JSON, text mirror).

### Pattern 6: Bounded, read-only artifact walk

**What:** Walk `.planning/`, `stat` first (refuse non-regular files — the `/dev/zero` DoS class), read frontmatter through a bounded prefix (64KB cap precedent: `const PLAN_FRONTMATTER_READ_CAP = 64 * 1024;` [VERIFIED: plan-scan.cjs:33]), follow no directory symlinks, never write.
**When to use:** The single read path in `scan.go`.

### Anti-Patterns to Avoid

- **Typed struct decode of frontmatter:** `yaml.Unmarshal(raw, &strictStruct)` — fails on `gsd_state_version: 1.0` (float), `current_phase: 02`, list-of-strings vs list-of-maps. This is the #1 way RECAP-04 dies.
- **Table column-count assumptions:** efx-mux's reference parser skipped Progress rows with `cells.length < 5` and thereby broke on the 4-column current table. Count-independent keyed parsing only.
- **Heading-level assumptions:** assuming `## Phase Details` + `### Phase N:` (the reference parser's H3-only scan missed milestone-grouped `####` under `<details>`). Level-agnostic phase-heading scan.
- **One-file-fails-all:** any `return err` that abandons the whole model because one artifact was malformed. Per-file isolation: problem + continue.
- **Sanitizing at render:** Phase 1 lock — sanitize on model entry; render-time stripping would remove the presenter's own SGR.
- **Reading `.planning/` files that are not artifacts:** CONTEXT.md, RESEARCH.md, PLAN-REVIEW.md, DISCUSS/UI-SPEC… are peers of real artifacts in the phase dir; they are ignored silently (never problems). Conversely `-OUTLINE.md`, `.pre-bounce.md`, `-PLAN-REVIEW.md` are excluded from plan counting by name [VERIFIED: plan-scan.cjs:25-27].

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| YAML frontmatter decode | A `key: value` line parser | `go.yaml.in/yaml/v3 v3.0.4` | `must_haves` is genuinely nested (list→map→list); hand-rolled parsing is a guaranteed outage on the first drift |
| JSON output | `fmt.Sprintf` JSON | `encoding/json` encoder with `SetEscapeHTML(false)` | The Phase 1 comment is policy: "hand-rolled JSON is how injection bugs ship" [VERIFIED: internal/render/json.go:45-47] |
| Control-byte neutralization | A new sanitizer, or regex-stripping ANSI | `log.Sanitize` (allowlist) | ROBUST-03's single sanitize site; a denylist leaves TAB/DEL/future sequences unaddressed [VERIFIED: internal/log/sanitize.go:8-22] |
| Torn-write detection | A bespoke read-twice loop | `log.GuardedExtract` (generic) | Already battle-tested in Phase 1 (4-attempt budget, typed `ErrTornRead`); same semantics, recap-specific error policy |
| Phase ordering | String sort, or float compare of `08.10` vs `08.2` | The `comparePhaseNum` port | Float compare breaks `02.10 < 02.2`; string sort breaks `2 < 10` |
| JSON escaping / envelope writing | A second writer implementation | Mirror `render.WriteEnvelope` | One contract shape, one marshalling style, one newline rule |
| Plan/summary discovery rules | Fresh heuristics | Port `plan-scan.cjs` predicates verbatim | The producer's own rules (superseded/halted/blocked semantics, delimited-PLAN fallback) are the pinned behavior |

**Key insight:** in this domain every "simple" custom solution is a place where GSD-core already has an authoritative rule. Port the rules, don't re-derive them.

## Common Pitfalls

### Pitfall 1: YAML type drift on scalars that look numeric
**What goes wrong:** `gsd_state_version: 1.0` decodes as float 1.0 (quoted `"1.0"` as string — both observed, V12); `current_phase: 02` (YAML 1.1-style octal-ish/leading-zero handling) and `current_phase: "52.2"` (string) coexist; a strict `string` field fails or silently re-formats.
**Why it happens:** agents write frontmatter by hand; the templates do not pin quoting.
**How to avoid:** decode to raw scalar (string) for these fields; if decoding via `yaml.Node`, take `.Value` verbatim.
**Warning signs:** a parse test whose fixture uses only quoted values; a `current_phase` that renders as `3` instead of `3` from `03`.

### Pitfall 2: `must_haves` shape drift
**What goes wrong:** `artifacts[]` holds maps in some plans and bare strings in others (in-repo: 11 map / 61 string; V8), and a strict `[]struct{Path string}` errors on both the wrong shapes and on string items.
**Why it happens:** the template evolved; older plans predate the map form.
**How to avoid:** union decode (map | string), never an error path; same for `key_links`.
**Warning signs:** a plan suddenly absent from `recap --json` because its frontmatter "failed".

### Pitfall 3: Heading-level and layout assumptions
**What goes wrong:** only flat layouts parse; milestone-grouped trees (efx-mux `#### Phase N:` under `### 🚧 vX.Y` / `<details>`) yield an empty phases list.
**Why it happens:** the template's flat example is the first thing one reads.
**How to avoid:** level-agnostic heading regex (`#{2,4}`), scan both `.planning/phases/*` and `.planning/milestones/*-phases/*`; treat every ROADMAP section as optional (RECAP-04).
**Warning signs:** criterion-4 inventory of efx-mux comes out short (its v0.1.0 phases 01–10 live only under `milestones/v0.1.0-phases/`).

### Pitfall 4: "Both plan filename conventions" mis-read as two name spellings
**What goes wrong:** implementing `01-01-PLAN.md` vs `01-01.md` and missing that the actual second convention is the **`plans/` subdirectory layout** (post-#3139 nested `PLAN-01-….md` / `SUMMARY-01-….md` beside the phase).
**Why it happens:** the phrase appears in RECAP-04 without context.
**How to avoid:** port `plan-scan.cjs`: root `fileName.endsWith('-PLAN.md') || fileName === 'PLAN.md'` plus the delimited fallback `/(^|-)PLAN(-\d+.*)?\.md$/i`, and nested `plans/PLAN-<NN>*.md` / `plans/SUMMARY-<NN>*.md` [VERIFIED: plan-scan.cjs:84-85, :102, :109, :115].
**Warning signs:** a phase with a `plans/` dir reports 0 plans.

### Pitfall 5: Decimal phases ordered by string or float
**What goes wrong:** `Phase 6.1` sorts after `Phase 6.10` or after `Phase 10`; `02.10` vs `02.2` mis-orders.
**Why it happens:** `sort.Strings` / `parseFloat`.
**How to avoid:** the V11 port; integer part first, then letter, then 0-filled decimal segments.
**Warning signs:** the text mirror's Phases list disagrees with this repo's ROADMAP order.

### Pitfall 6: Absence-as-damage vs absence-as-state
**What goes wrong:** every phase without a VERIFICATION/UAT file emits a problem, drowning real damage (phases 3–5 of this repo have no dirs; most phases have no UAT until verified).
**Why it happens:** reading D-06's "missing artifact" parenthetical literally.
**How to avoid:** problems only for *unreadable*, *malformed*, *torn* and *referenced-but-absent* artifacts; missing optional artifacts are normal states (plan status derivation, D-01).
**Warning signs:** `problems[]` on a healthy repo is non-empty.

### Pitfall 7: Plan-set semantics re-derived from scratch
**What goes wrong:** a phase with `status: superseded` plans reads incomplete forever; a `status: blocked` SUMMARY counts as completion; a `halted` SUMMARY stops counting.
**Why it happens:** the rules live in plan-scan.cjs, not in the templates.
**How to avoid:** port the pinned semantics: superseded plan excluded from both denominator and numerator [VERIFIED: plan-scan.cjs:193-201]; blocked summary dropped from the countable pairing (#3345) [VERIFIED: plan-scan.cjs:210-219]; `completed: allPlanFiles.length > 0 && summaryCount >= planCount` [VERIFIED: plan-scan.cjs:250].
**Warning signs:** a finished phase shows < 100%.

### Pitfall 8: Torn reads while an agent is writing
**What goes wrong:** the parse catches a half-written frontmatter fence, produces garbage or an error, and the whole run degrades.
**Why it happens:** Claude Code writes artifact files non-atomically while Phase 4's user watches.
**How to avoid:** fingerprint guard (Pattern 4) + structural detection (unterminated `---` fence, unterminated code fence) reported as a `torn`/`malformed-frontmatter` problem with the file's partial content used where decodable.
**Warning signs:** intermittent empty models re-running the same command.

### Pitfall 9: Table parsing by column count
**What goes wrong:** truth tables have 4+ columns but non-truth tables share the file; the Progress table is 4-column now and 5-column in older vintages.
**Why it happens:** the reference parser hard-required `cells.length >= 5`.
**How to avoid:** key by header names (`| # | Truth | Status | Evidence |` → find the Status column index), skip rows that don't match; never require a count.
**Warning signs:** zero truths extracted from a file that visibly has a truth table.

### Pitfall 10: Vocabulary drift treated as damage (or silently swallowed)
**What goes wrong:** `status: verified` or `result: superseded_deferred` either errors the file or vanishes from the model.
**Why it happens:** typed enums with an `unknown` bucket that is discarded.
**How to avoid:** D-06 mechanics — raw string always retained; low-severity problem naming the file and value; consumers branch on normalized token when present.
**Warning signs:** a VERIFICATION file parsed but reporting `status: ""`.

### Pitfall 11: Reading non-artifacts and derivative files
**What goes wrong:** `-OUTLINE.md` counts as a plan; `-PLAN-REVIEW.md` inflates plan counts; `PLAN-recommendations`-style files in `plans/` break pairing.
**Why it happens:** naive `*PLAN*.md` globs.
**How to avoid:** port the exclusion set and the delimited-PLAN anchoring [VERIFIED: plan-scan.cjs:25-27, :90-102].
**Warning signs:** a phase with 3 plans reports 5.

### Pitfall 12: Read-only violation by accident
**What goes wrong:** a `.planning/` write (even a cache) or a stray `.lock`; the recursive digest invariant (already tested in test/readonly_test.go) fails later in CI.
**Why it happens:** "cache the parse result" instincts.
**How to avoid:** no writes anywhere in the parse path; extend `test/readonly_test.go` with recap rounds this phase.
**Warning signs:** `git status --porcelain -- .planning` moves after a recap run.

## Code Examples

### Envelope writer entry (mirror of the log contract)

```go
// Pattern source: internal/render/json.go:35-40 (VERIFIED) — separate type + version constant
// per contract; do NOT share or bump the log envelope's constant.
type recapEnvelope struct {
	SchemaVersion int      `json:"schemaVersion"` // its own version, starts at 1
	Project       *project `json:"project"`
	Phases        []phase  `json:"phases"`   // constructed with make(...) — never nil → []
	Problems      []problem `json:"problems"` // ALWAYS present, possibly empty (D-04)
	Totals        totals   `json:"totals"`
}
```

### Sanitize at the parse boundary (every string)

```go
// Pattern source: internal/log/sanitize.go:23-35 + 01-01-PLAN.md:60 key_link
// "every text field ... passes through Sanitize the moment it enters the model" (VERIFIED)
p.Name = log.Sanitize(name)
p.Status = log.Sanitize(rawStatus)
// problems[].message is rendered too (Phase 4, JSON) — sanitize it as well.
```

### Torn guard around the whole parse (recap error policy)

```go
// Reuses internal/log/window.go:65 (VERIFIED):
//   func GuardedExtract[T any](attempts int, extract func() (T, error), fingerprint func() (string, error)) (T, error)
m, err := log.GuardedExtract(4, parseTree, fingerprintPlanningTree)
if errors.Is(err, log.ErrTornRead) {
	// D-05: never exit 1 on degradation — parse the last snapshot, record, continue.
	m = lastSnapshot
	m.Problems = append(m.Problems, problem{Kind: "torn", Severity: "high", /* file: tree root */})
}
```

### Phase ordering (semantics port targets)

```go
// Port target semantics, phase-id.cjs:670-698 (VERIFIED verbatim fragments):
//   const intDiff = parseInt(pa[1], 10) - parseInt(pb[1], 10);      // integer part
//   if (!la) return -1;                                             // absent letter sorts first
//   if (aDecParts.length === 0 && bDecParts.length > 0) return -1;  // 2 before 2.1
//   const av = Number.isFinite(aDecParts[i]) ? aDecParts[i] : 0;    // 0-fill missing segments
```

### Frontmatter split (the only hand-rolled piece)

```go
// Split on the FIRST --- ... --- block at byte 0 (tolerate BOM + CRLF); the rest is body.
// Unterminated fence → problem{kind:"malformed-frontmatter", severity:"high"} and body="" .
// Bounded prefix read (64KB cap precedent, plan-scan.cjs:33) for frontmatter-only inspection.
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Flat `NN-name` phase dirs only | Flat root layout + nested `plans/` subdirectory (both supported) | GSD-core #3139 | Both conventions must parse (RECAP-04 explicitly pins this) |
| H3-only phase headings (`### Phase N:`) | Level-agnostic `#{2,4}` headings; milestone-grouped layouts with `<details>` | GSD-core #3691/#3537 family | Plan the heading scan to accept `###` and `####` |
| `02-01-PLAN.md -- desc` bullet separators | `-PLAN.md`, `.md`, `:`, ` — ` all accepted | long-lived tolerance | Port the delimiter set, not one spelling |

**Deprecated/outdated:**
- `gopkg.in/yaml.v3` — superseded import path; use `go.yaml.in/yaml/v3` (CLAUDE.md What NOT to Use).
- goldmark v1.8.6 as an offline-pinnable version — only `.mod` is cached; v1.7.8 is the offline version if goldmark is added at all.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | The six sampled trees cover the vintage spread this project will see (all four discretionary candidates were sampled, exceeding the 3–5 requested) | Vocabulary study | A new vintage introduces values outside the union — mitigated structurally: unknown values are preserved raw + low-severity flagged, never fatal |
| A2 | Proposed classification boundaries (which observed values are "known" vs "preserved-unknown") are reasonable defaults for D-06 | Vocabulary study | Mis-bucketing changes problem noise level, not correctness; the raw values stay available |
| A3 | `.planning/state.json`, `MILESTONES.md`, `quick/`, `debug/`, `ui-reviews/`, `PROJECT.md` are out of Phase 3 scope (not named by D-01–D-03; LINK-01 is v2) | Open Questions | A consumer wanting milestone grouping must wait for v2 (LINK-01) — already the roadmap's stance |
| A4 | Severity taxonomy `low` (vocabulary) / `high` (structural) is sufficient; kinds as short strings (`torn`, `malformed-frontmatter`, `unreadable`, `vocabulary`, `referenced-but-absent`) | D-04/D-06 mechanics | Naming is Claude's discretion; additive growth later |
| A5 | `go.yaml.in/yaml/v3` legitimacy rests on offline resolution + pre-existing local cache use (the seam does not support the Go ecosystem) | Package Legitimacy Audit | Low: the module was already extracted on this machine before this session |
| A6 | The `test/` harness (binary-as-subprocess, TestMain build) is the intended vehicle for the recap CLI contract and read-only rounds | Validation Architecture | Low: it is the established pattern for every prior phase contract |
| A7 | `failed_superseded` counts as a verification failure for D-13; `superseded_deferred` does NOT count as blocked UAT | Vocabulary study | KPI numbers differ slightly from the producer's own semantics if wrong; both remain raw in the model, so the counting rule is one function away from change |

**If this table is empty:** it is not — A1–A7 above need (at least) a discuss-phase/orchestrator nod before being treated as locked.

## Open Questions (RESOLVED — closed by 03-01 … 03-05)

All four below were settled during planning; the resolutions are recorded here so a reader of this
research does not re-open them. See the per-question notes.

1. **Do artifacts under `.planning/milestones/` count toward the "full phase/plan inventory"?**
   - What we know: criterion 4 pins the efx-mux inventory, and efx-mux's phases 01–10 exist ONLY under `milestones/v0.1.0-phases/` (top-level `phases/` holds 15–22).
   - What's unclear: nothing — research resolves this: yes, discovery must cover both roots; per-milestone `vX.Y.Z-ROADMAP.md` files are optional inputs, phase dirs are mandatory inputs.
   - Recommendation: `scan.go` walks `.planning/phases/*` and `.planning/milestones/*-phases/*`; milestone metadata stays minimal (label + source dir) until v2's LINK-01.
   - **RESOLVED (03-01):** both roots are walked. The milestone-grouped layout `Layout` label is published on `Project`, and `test/live_tree_test.go` asserts an inventory spanning both roots in 03-05.

2. **`state.json` exists in `.planning/` (this repo, motion-editor) — is it an input?**
   - What we know: D-03 names STATE.md only.
   - Recommendation: ignore in v1; note in the parser's doc comment as an additive-later candidate.
   - **RESOLVED (03-01):** ignored by D-03. No plan reads it.

3. **Exact envelope key names / schema-version value.**
   - Recommendation: planner locks; suggestions in Pattern 1. Keep the recap schema constant independent of `render.SchemaVersion` (log's).
   - **RESOLVED (03-01):** the recap gets its own `recapSchemaVersion` constant and its own envelope type; key names are locked in 03-01's model spec and extended by 03-02/03-03/03-05.

4. **Progress counters `percent` (STATE has one in-tree; template floor lacks it) — model or Phase 4?**
   - What we know: D-03 includes progress counters as a *raw source*; the precedence rule is Phase 4 (KPI-01).
   - Recommendation: carry State.Progress raw (map or struct with optional percent); no derived percent in Phase 3.
   - **RESOLVED (03-01):** `State.Progress RawProgress` carries the counters raw. No percent is derived in Phase 3; the precedence rule stays Phase 4's KPI-01.

5. **Text mirror's Attention section content beyond the mockup** (parse-problem lines, blocker lines) — the mockup shows `parse problems: none`; when problems exist, list up to N with file+kind.
   - Recommendation: fix N=3 in Phase 3 (D-09's phase-granularity spirit); Phase 4 owns richer attention.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | build | ✓ | go1.27.1 darwin/arm64 (module `go 1.25.8` + `toolchain go1.27.1`) | — |
| system git | discovery (D-10) | ✓ | `git version 2.50.1 (Apple Git-155)` | — |
| `go.yaml.in/yaml/v3` module zip | frontmatter decode | ✓ | v3.0.4 (download cache + extracted) | hand-rolled frontmatter only if the module were unusable (NOT viable — nested YAML) |
| goldmark (optional, later) | only if a future decision adds AST parsing | partial | v1.7.8 complete; **v1.8.6 incomplete** | line-based scanning (this phase's recommendation) — no goldmark needed |
| 6 corpus trees | fixtures + live inventory run | ✓ | `/Users/lmarques/Dev/{efx-mux,efx-motion-editor,efx-kanba,yt-analyzer,efx-paint-rust}/.planning` + this repo | — |
| Network | never (RECAP-01) | n/a | — | n/a — all web providers are disabled in `.planning/config.json` and the binary's dep graph has no `net`/`net/http` (only `net/netip` + `net/url`, pure parsing packages) |

**Missing dependencies with no fallback:** none.
**Missing dependencies with fallback:** none blocking — goldmark v1.8.6 is the only version gap and it is out of the recommended path entirely.

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing`; integration harness `test/` builds the binary once in `TestMain` [VERIFIED: test/harness_test.go:24-42] |
| Config file | none — `go test ./...` (no Makefile; commands per CLAUDE.md) |
| Quick run command | `go test ./internal/gsd/... ./internal/render/... -count=1` |
| Full suite command | `go test ./... -count=1` |
| Offline gate | `GOPROXY=off go build ./... && GOPROXY=off go mod tidy && git diff --exit-code go.mod go.sum` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|--------------|
| RECAP-01 | Parse this repo's `.planning/` into a full model (phases 1–5 incl. phase 3's own dir; plan/summary/verification/uat counts) | unit + golden | `go test ./internal/gsd/... -run TestFixtureCurrentVintage -count=1` | ❌ Wave 0 |
| RECAP-01 | Parse a trimmed efx-mux snapshot (milestone-grouped layout) into the full 01–10 + 15–22 inventory | unit | `go test ./internal/gsd/... -run TestFixtureMilestoneGrouped -count=1` | ❌ Wave 0 |
| RECAP-01 | `recap --json` end-to-end: exactly one JSON object, `schemaVersion`, `problems: []`, exit 0 | CLI contract | `go test ./test/ -run TestCLIContract/recap -count=1` (extends cli_contract_test.go) | ❌ Wave 0 |
| RECAP-01 | No network: `go list -deps ./cmd/efx-next` contains no `net`/`net/http` | static check | `go test ./test/ -run TestBinaryHasNoNetworkDeps -count=1` (or a CI grep step) | ❌ Wave 0 |
| RECAP-04 | Torn fixture (truncated mid-frontmatter) → partial model + `problems[]` entry + exit 0 | unit | `go test ./internal/gsd/... -run TestTornFrontmatter -count=1` | ❌ Wave 0 |
| RECAP-04 | Malformed YAML / missing artifacts / empty `.planning/` → no blanking, exit 0 (D-05) | unit | `go test ./internal/gsd/... -run TestTolerance -count=1` | ❌ Wave 0 |
| RECAP-04 | Decimal ordering `2 < 2.1 < 2.1.1 < 2.2 < 3`, letter suffix absent-first | unit | `go test ./internal/gsd/... -run TestPhaseOrder -count=1` | ❌ Wave 0 |
| RECAP-04 | Both filename conventions (flat + nested `plans/`) and both `must_haves` shapes | unit | `go test ./internal/gsd/... -run TestPlans|TestMustHaves -count=1` | ❌ Wave 0 |
| RECAP-04 | Vocabulary drift: unknown status/result preserved raw + low severity, not fatal | unit | `go test ./internal/gsd/... -run TestVocabularyDrift -count=1` | ❌ Wave 0 |
| ROBUST-03 | Hostile `.planning/` fixture (ESC/OSC/C1/DEL/TAB in titles/statuses) → inert stdout in both modes | integration | extend `test/hostile_test.go` with a planningFixture variant | ❌ Wave 0 |
| ROBUST-04 | `recap` + `recap --json` leave the recursive `.planning/` digest byte-identical | integration | extend `test/readonly_test.go` (digestTree/assertOneShotUntouched already exist) | ❌ Wave 0 (helpers exist) |
| CLI-02 (text half) | Bare `recap` prints the sectioned text mirror; `--color=never|always` logical-equivalence | CLI contract | same TestCLIContract extension | ❌ Wave 0 |
| Criterion 4 (live trees) | Full inventory on this repo + efx-mux live trees | opt-in/UAT | env-gated test (`EFX_RECAP_LIVE_TREE=/Users/lmarques/Dev/efx-mux`) or the phase UAT row | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/gsd/... ./internal/render/... -count=1`
- **Per wave merge:** `go test ./... -count=1` (full suite; the prior phases' suites stay green)
- **Phase gate:** full suite + the live-tree inventory run + `GOPROXY=off` build/tidy gate before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `internal/gsd/testdata/` — trimmed snapshot of this repo's phases 01/02 artifacts (PLAN/SUMMARY/VERIFICATION/UAT/VALIDATION/CONTEXT set) + trimmed efx-mux milestone-grouped snapshot (one milestone's phases incl. a nested-comment-free `plans/` case if present) — plus synthesized fixtures: torn frontmatter, malformed YAML, decimal-phase dir, both must_haves shapes, hostile content, empty tree.
- [ ] `internal/gsd/*_test.go` — the unit suites above.
- [ ] `test/` extensions — CLI-contract recap subtests, readonly recap rounds, hostile recap fixture.
- [ ] `go.mod`/`go.sum` — add `go.yaml.in/yaml/v3 v3.0.4` offline (`GOPROXY=off go get`).
- [ ] Trim rule (D-12 discretion): snapshots keep artifact files only (drop CONTEXT/RESEARCH/REVIEW/etc. except one CONTEXT.md kept deliberately to pin ignore-behavior), and cap any file >64KB.

*(Existing infrastructure covers: subprocess harness, digest-based read-only proof, hostile-content matrix, colour-equivalence assertions, golden-file pattern from `internal/tui/testdata/`.)*

## Security Domain

`security_enforcement: true`, `security_asvs_level: 1` (`.planning/config.json:47-48`), `security_block_on: high`.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | Local read-only CLI; no auth surface |
| V3 Session Management | no | One-shot process |
| V4 Access Control | no | No privilege boundary crossed; reads under the discovered repo root only |
| V5 Input Validation | **yes** | `.planning/` text is untrusted (ROBUST-03): `log.Sanitize` allowlist at the parse boundary on every model string + problems; YAML decode errors isolated per file; table/heading parsing is key-anchored, never count/eval |
| V6 Cryptography | no | Only sha256 (via the existing Fingerprint/GuardedExtract), no secrets |
| (V12-class) File resources | yes (Level 1 hygiene) | Regular-file-only reads (stat before open — `/dev/zero` symlink DoS precedent, plan-scan.cjs:44-50); bounded frontmatter prefix (64KB cap); no symlink directory traversal; strictly no writes |

### Known Threat Patterns for this stack (Go CLI parsing local files)

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Terminal escape / OSC-52 / C1 injection via artifact titles, statuses, verdict cells, problem messages | Spoofing / Tampering | Single sanitize site at model entry (`log.Sanitize`); test: extend the hostile matrix to `.planning/` fixtures; presenters emit only their own SGR |
| Symlink/device-file read DoS (`foo-VERIFICATION.md` → `/dev/zero`, FIFOs) | DoS | `os.Lstat`/`Stat` + `Mode().IsRegular()` before open; treat non-regular as `unreadable` problem |
| Oversized artifacts / YAML alias bombs / deep nesting | DoS | Frontmatter cap (64KB precedent); body reads may be capped likewise; `yaml.v3` alias expansion limits (verify at implementation — [ASSUMED]) |
| Path traversal via crafted names (reading outside the tree) | Information disclosure | Discovered root is the only base; reject any artifact whose cleaned path escapes its phase dir; never follow directory symlinks during the walk |
| Injection into downstream shells/agents (an artifact value that a consumer interpolates) | Tampering | Values are published as JSON data only; no shell, no eval, no format-string interpolation in the program (the one `exec` site belongs to `internal/git`, argv-only, `GIT_TERMINAL_PROMPT=0`) |
| Reading a half-written file from a concurrent agent and presenting it as truth | Tampering | Fingerprint guard + structural torn detection → `problems[]`, exit 0 (D-05) |

## Sources

### Primary (HIGH confidence — all read this session; no web providers enabled in config, domain is entirely local)
- `.claude/gsd-core/bin/lib/plan-scan.cjs` (read in full, 265 lines) — plan/summary discovery, superseded/blocked/halted semantics, completion expression, 64KB frontmatter cap, regular-file guard rationale (lines 25-33, 44-50, 74-75, 77-116, 154-256).
- `.claude/gsd-core/bin/lib/phase-id.cjs` — phase token grammar (line 61), continuation segment (line 92), `comparePhaseNum` (lines 646-700).
- `.claude/gsd-core/bin/lib/roadmap.cjs` — canonical line/regex readers: phase heading pattern (line 364), next-header boundary (line 392), checkbox patterns (lines 484, 642), plans block (line 1335), plan-bullet id match (line 1358), Progress-table handling (line 821).
- `.claude/gsd-core/templates/verification-report.md` (lines 10-50, 181-199), `.claude/gsd-core/templates/UAT.md` (lines 9-77, 90-109), `.claude/gsd-core/templates/summary.md`, `.claude/gsd-core/templates/state.md`, `.claude/gsd-core/templates/roadmap.md`, `.claude/gsd-core/templates/phase-prompt.md` — the vocabulary floor and both layouts.
- Real corpus (6 trees, read-only): this repo `.planning/` (STATE.md, ROADMAP.md, REQUIREMENTS.md, phases/01–03 artifacts), `/Users/lmarques/Dev/efx-mux/.planning/` (ROADMAP.md, milestones/v0.1.0-phases/*, phases/15-22), `/Users/lmarques/Dev/efx-motion-editor/.planning/` (ROADMAP.md, milestones/*-phases incl. 36.2 `failed_superseded`, newest-vintage VERIFICATION), `/Users/lmarques/Dev/efx-kanba/.planning/`, `/Users/lmarques/Dev/yt-analyzer/.planning/`, `/Users/lmarques/Dev/efx-paint-rust/.planning/` — with the count/union commands printed in the corpus-study section.
- Repo code seams (read in full): `cmd/efx-next/main.go`, `internal/render/json.go`, `internal/render/color.go`, `internal/render/text.go`, `internal/git/discover.go`, `internal/log/sanitize.go`, `internal/log/window.go`, `test/harness_test.go`, `test/cli_contract_test.go`, `test/readonly_test.go`, `test/hostile_test.go`.
- Environment proofs: `go version` (go1.27.1 darwin/arm64), `git --version` (2.50.1), module cache listings, throwaway-module `GOPROXY=off go mod tidy && go build` (exit 0), `go list -deps ./cmd/efx-next` (no `net`/`net/http`).

### Secondary (MEDIUM confidence)
- `/Users/lmarques/Dev/efx-mux/src/services/gsd-parser.ts` — the predecessor TypeScript parser (read session-earlier): its failure modes are the anti-patterns this phase must not repeat (H3-only scan, `cells.length >= 5`, empty-data-on-error).
- `.claude/CLAUDE.md` — stack tables and Stack Patterns (goldmark "or line-based if the structure proves fully regular"; `go.yaml.in/yaml/v3`; no go-git).
- `.planning/ROADMAP.md` (lines 21-25 research flags), `.planning/REQUIREMENTS.md` (RECAP-01/04, CLI-02, Out of Scope), `.planning/STATE.md` (blockers).

### Tertiary (LOW confidence)
- `yaml.v3` alias-bomb limits (assumed present; verify at implementation).
- Semantics of `superseded_deferred` and compound verdict forms beyond their observed text (preserved raw, so risk is contained).

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — single new dependency, offline build proven with exact commands and exit codes; the goldmark v1.8.6 offline gap is directly observed.
- Architecture: HIGH — every pattern is anchored to an existing repo seam or a gsd-core reader read in full; the tolerance policy maps 1:1 onto D-04/D-05/D-06.
- Vocabulary corpus (the research flag): HIGH for the unions as observed (counts + file lines listed); MEDIUM for the proposed known/unknown classification boundaries (A2) — they are recommendations the planner locks.
- Pitfalls: HIGH — each pitfall cites a real failure in the corpus or a pinned upstream rule.

**Research date:** 2026-09-14
**Valid until:** 2026-10-14 (file formats are stable; re-sample the corpus if a newer GSD-core vintage lands in any sampled tree, and re-check the module cache before adding goldmark)
