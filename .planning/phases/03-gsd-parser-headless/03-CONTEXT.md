# Phase 3: GSD Parser (Headless) - Context

**Gathered:** 2026-09-14
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 3 delivers the deterministic, tolerant GSD parser: read a project's `.planning/` (ROADMAP.md, STATE.md, and phase PLAN/SUMMARY/VERIFICATION/UAT artifacts) into a complete Go data model — no AI, no network — and expose it headlessly as `efx-next recap --json` (machine contract) plus bare `efx-next recap` (human-readable text mirror), riding the same `tui -> domain -> adapters` seam as `efx-next log`. In scope: RECAP-01 (deterministic parse of all artifact types), RECAP-04 (torn/partial/malformed never blanks output; every ROADMAP section optional including milestone-grouped layouts; decimal phase ordering; both plan filename conventions; both `must_haves` shapes), the recap JSON contract, the text mirror, and validation against real trees (this repo, the efx-mux predecessor, plus 2–3 additional local vintages). Out of scope: the recap view and drill-down UI (Phase 4), live `.planning/` refresh (Phase 4/RECAP-03), progress precedence and divergence diagnostics (Phase 4/KPI-01), measured KPIs (Phase 5), glamour rendering of artifact bodies (v2), any write-back, and `--follow` for recap (Phase 4's live view is the refresh story).

</domain>

<decisions>
## Implementation Decisions

### Already locked upstream (do not re-litigate)
- Two-valued exit contract: 0 = success (including empty states), 1 = every rejected flag, unknown invocation, outside-a-repository run and runtime failure (Phase 1 decision lock).
- JSON envelope with a schema-version field; rich, stable per-item fields; additive-only growth (Phase 1 D-06/D-07 — the `log` envelope is the published-contract precedent).
- Empty state is success: no `.planning/` → empty model + exit 0 (mirror of unborn HEAD, Phase 1 D-09); outside a git repository → stderr + exit 1.
- Strictly read-only toward the repository and `.planning/` (no locks, no writes; recursive `.planning/` digest byte-identical after every run path) (ROBUST-04).
- The parse boundary is the single sanitize site; `.planning/` text is untrusted input — escape/OSC injection is neutralized at parse (ROBUST-03, Phase 1 decision lock).
- No AI calls, no network access (RECAP-01); deterministic parsing only.
- glamour/glow rendering of recap artifact bodies is out of scope (Out of Scope table) — recap data is structured-rendered.
- Zero timer polling (cross-phase guardrail) — the headless parse is one-shot; nothing periodic.
- Research flag (ROADMAP + STATE blocker): sample 3–5 real `.planning/` trees BEFORE locking parse rules for VERIFICATION `status`/`score` shapes and UAT result vocabularies.

### Recap JSON contract
- **D-01:** The model carries raw parsed fields AND roadmap-locked derived state — plan status from artifact existence, wave/depends_on/autonomous from plan frontmatter, phase completion — so `recap --json` headlessly answers "where is this project". Phase 4 renders this model and adds progress precedence + KPIs; it does not re-derive status. — **Reversibility:** costly — the parser/view derivation boundary defines where Phase 4 and every script/agent consumer reads status from; relocating derivation later re-touches the model, the JSON schema and the view together.
- **D-02:** Structured content decode, not prose: full `must_haves` (both shapes), VERIFICATION per-truth verdicts plus frontmatter `status`/`score`, UAT per-item results, SUMMARY metadata; no raw markdown bodies. — **Reversibility:** costly — the published JSON's decode depth is what consumers and the tolerance surface are built on; narrowing it later removes published fields.
- **D-03:** STATE.md contributes frontmatter (current_phase, status, progress counters as a raw source, stopped_at) + Current Position + Blockers/Concerns + Pending Todos + the resume pointer. Performance Metrics and Accumulated Context prose stay out.

### Tolerance & problems
- **D-04:** Parse problems ride in the envelope: `problems[]` is always present (empty when clean), each entry naming file, kind and message; stderr stays reserved for fatal errors and usage. — **Reversibility:** costly — consumers will read `problems[]` in-band to detect degradation; moving diagnostics to a side channel later breaks them.
- **D-05:** A degraded parse never changes the exit code: any run that ran exits 0 (empty, torn, malformed), with the degradation described in `problems[]`; exit 1 stays reserved for rejected flags, outside-repo, and an unreadable `.planning/`. — **Reversibility:** one-way — the exit code is a published contract scripts branch on; flipping degraded parses from 0 to 1 later breaks every consumer that treats 0 as "ran".
- **D-06:** Unknown vocabulary values (older-vintage VERIFICATION statuses, unfamiliar UAT result words) are preserved raw and flagged with a low-severity problem entry; structural problems (torn file, malformed frontmatter, missing artifact) keep a higher severity, so vocabulary drift never drowns real damage.

### Text output
- **D-07:** Phase 3 ships the text mirror: bare `efx-next recap` prints human-readable text; `--json` is the machine contract. This fulfills CLI-02's plain-text clause for the recap half of the subcommand seam and gives a usable static recap in a pane before Phase 4's live view exists (same reasoning as `--follow` shipping in Phase 1).
- **D-08:** Text shape is the sectioned report — Position / Phases / Attention (mockup in Specifics). Colors follow the same profile rules as `log`: SGR when stdout is a TTY and `NO_COLOR` is unset, `--color=always|never` override.
- **D-09:** The Phases section stays at phase granularity — one line per phase; per-plan detail is Phase 4's drill-down job.

### Target discovery & corpus
- **D-10:** `recap` discovers the repo root from cwd via git (the same discovery `log`/`tui` use) and reads `.planning/` at that root; running from any subdirectory works; outside a git repository → exit 1. One discovery rule for the whole tool. — **Reversibility:** one-way — scripts and agents invoke recap from arbitrary cwds; flipping the discovery rule later silently changes which project a given command reports.
- **D-11:** Corpus = criterion set + diverse vintages: this repo (current GSD-core shapes) + efx-mux (older, milestone-grouped v0.1–v0.3 layouts and filename-convention variants) + 2–3 of the other local trees adding distinct vintages (candidates: efx-motion-editor, efx-kanba, yt-analyzer, efx-paint-rust). Research samples them read-only before locking vocabularies.
- **D-12:** Fixtures are hybrid: trimmed real snapshots of the two criterion trees committed to testdata/ (shape fidelity) plus synthesized minimal fixtures for what cannot be snapshotted — torn/truncated files, decimal phases, both `must_haves` shapes, hostile content.

### Derived-flags boundary
- **D-13:** The model carries per-entity flags AND count roll-ups — per phase and per project: human checkpoints (`autonomous: false`), verification failures, blocked UAT items. These sums have a single source (the artifacts), so no precedence rule is at stake; Phase 4's KPI-03 becomes a render. Progress (STATE counters vs artifact-derived — the two-source case) and its documented precedence rule stay Phase 4 (KPI-01). — **Reversibility:** costly — the KPI numbers become published fields; relocating aggregation to Phase 4 later removes them from the contract.

### Claude's Discretion
- Exact envelope key names and nesting (phases with nested plans; how waves appear); the recap schema-version value and its relation to the `log` envelope version.
- Progress precedence rule (STATE counters vs artifact-derived) — deliberately left to Phase 4 (KPI-01).
- No `--path` flag in v1 (`cd` / `git -C` covers cross-repo invocations); additive later if needed.
- Snapshot trim rules (which files survive in testdata copies); problem-record fields beyond file/kind/message; severity naming.
- Torn-read handling mechanics (a double-read guard in Phase 1's spirit vs read-once-and-report) — for research/planning. RECAP-04's "keep last good" is Phase 4's live-view behavior; the one-shot's equivalent is the partial model + `problems[]`.
- Empty-state text wording; parse architecture (goldmark AST vs line-based, per CLAUDE.md guidance); package naming (`internal/gsd` vs `internal/recap`); exact JSON field names for flags/counts.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Project & requirements
- `.planning/PROJECT.md` — constraints (read-only, zero polling, narrow panes), Core Value, Key Decisions table.
- `.planning/REQUIREMENTS.md` — RECAP-01 and RECAP-04 (this phase); CLI-02's plain-text clause for `efx-next recap`; the Out of Scope table (no glamour-rendered artifact bodies, no AI recap).
- `.planning/ROADMAP.md` — Phase 3 goal + success criteria; research flag (sample 3–5 real trees before locking VERIFICATION/UAT vocabularies); cross-phase guardrails.
- `.planning/STATE.md` — carried blockers (the VERIFICATION status/score sampling requirement; Phase 5 config-location note for context).

### Prior phase decisions (inherit, don't re-litigate)
- `.planning/phases/01-headless-foundation/01-CONTEXT.md` — D-06/D-07 (envelope + rich stable fields; one-way published contract), D-09 (empty states), exit-contract context.
- `.planning/phases/02-live-log-view/02-CONTEXT.md` — the TUI composition this parser's model will feed in Phase 4.

### Artifact formats (authoritative for current shapes)
- `.claude/gsd-core/templates/roadmap.md` — ROADMAP structure (wave groupings; milestone-grouped layouts).
- `.claude/gsd-core/templates/state.md` — STATE frontmatter schema + body sections.
- `.claude/gsd-core/templates/planner-subagent-prompt.md` — PLAN frontmatter template (`wave`, `depends_on`, `autonomous`, `must_haves`).
- `.claude/gsd-core/templates/phase-prompt.md` — PLAN generation prompt including both `must_haves` shapes.
- `.claude/gsd-core/templates/summary.md` (+ `summary-minimal.md`, `summary-standard.md`, `summary-complex.md`) — SUMMARY metadata shapes.
- `.claude/gsd-core/templates/verification-report.md` — VERIFICATION vocabulary: status (`passed | gaps_found | human_needed`), score (`N/M must-haves verified`), per-truth verdict tokens, `behavior_unverified_items` / `coincidental_reliance_items`.
- `.claude/gsd-core/templates/UAT.md` — UAT item result vocabularies.
- `.claude/gsd-core/templates/VALIDATION.md` — Nyquist validation artifact shape.

### Reference parser & real trees (predecessor / samples)
- `/Users/lmarques/Dev/efx-mux/src/services/gsd-parser.ts` (+ `gsd-parser.test.ts`) — efx-mux's TypeScript/remark reference parser: what it parsed, how it handled state.
- `/Users/lmarques/Dev/efx-mux/.planning/` — real older-vintage tree: milestone-grouped layouts (`v0.1.0-phases/`, `v0.1.0-ROADMAP.md`, …) — the critical second shape for tolerance.
- `/Users/lmarques/Dev/efx-mux/src/components/gsd-pane.tsx` — efx-mux's GSD pane (Phase 4 view reference; listed because its data needs shaped the old parser).
- Local sampling candidates: `/Users/lmarques/Dev/efx-motion-editor/.planning/`, `/Users/lmarques/Dev/efx-kanba/.planning/`, `/Users/lmarques/Dev/yt-analyzer/.planning/`, `/Users/lmarques/Dev/efx-paint-rust/.planning/` — research picks 2–3 for vintage diversity.

### Codebase seam
- `cmd/efx-next/main.go` — the `run()` switch where `recap` dispatches beside `runLog`; runLog/runFollow are the sibling patterns (flag validation before any work, one profile resolution, exit mapping).
- `internal/render/json.go` — `WriteEnvelope` (whole-object marshal, one trailing newline, `SetEscapeHTML(false)`) — the recap JSON writer pattern.
- `internal/render/color.go`, `internal/render/text.go` — `ProfileFrom`/`Profile` and SGR constants the text mirror reuses.
- `internal/git/discover.go` — `Discover`/`ErrNotARepo` (+ `CommonDir`) — the discovery D-10 reuses.
- `internal/log/sanitize.go` — the sanitize-at-parse-boundary precedent the recap parser mirrors.
- `test/harness_test.go`, `test/cli_contract_test.go`, `test/readonly_test.go` — the CLI-contract / read-only harness the recap contract tests extend.
- `.claude/CLAUDE.md` — stack constraints (goldmark v1 vs line-based; `go.yaml.in/yaml/v3`; no go-git).

### Fixture sources (current vintage)
- `.planning/phases/01-headless-foundation/`, `.planning/phases/02-live-log-view/` — real artifact sets (PLAN/SUMMARY/VERIFICATION/UAT/VALIDATION/CONTEXT) = this repo's snapshot material.

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/render`: `WriteEnvelope` + `Profile`/SGR conventions — recap JSON and text ride the same presenter seam as `log`.
- `internal/git.Discover` / `ErrNotARepo` — target discovery for D-10.
- `cmd/efx-next/main.go` `run()` switch + `runLog` — the subcommand pattern recap follows.
- `test/` harness — CLI contract, hostile-content and read-only invariant suites to extend with recap rounds.
- Toolchain note: goldmark and `go.yaml.in/yaml/v3` enter `go.mod` only if research shows the artifacts need them (line-based parsing is the documented alternative in CLAUDE.md).

### Established Patterns
- Typed errors per package; `main` is the only `os.Exit` site; flag validation happens on parsed values before any work.
- Sanitize at the parse boundary; presenters rebuild styling from the sanitized model and never forward raw input.
- JSON: marshal the whole document, one trailing newline, `SetEscapeHTML(false)`.
- Two-valued exit contract; empty state is success.
- Test harness: golden fixtures, PTY tests, CLI contract tests, recursive `.planning/` digest for read-only proof.

### Integration Points
- `cmd/efx-next/main.go:47` `run()` switch — `recap` lands here beside `log`.
- `internal/render` — presenters; recap adds its JSON/text writers (or extends this package).
- Phase 4 consumes the parser package directly — one model, one derivation (D-01), so the package boundary is the parser/view seam.

</code_context>

<specifics>
## Specific Ideas

- The agreed text mockup (sectioned report, D-08):

  ```
  efx-next · milestone v2.0.5

  Position
    Phase 3 — GSD Parser (Headless)
    status: planning · stopped at: Phase 02 complete

  Phases
    ✓ 01 Headless Foundation    5/5 plans
    ✓ 02 Live Log View          6/6 plans
    ▸ 03 GSD Parser (Headless)  0 plans
    ○ 04 Recap Dashboard        0 plans
    ○ 05 Measured KPIs          0 plans

  Attention
    - blocker: Phase 5 command config location
    - verification: 0 gaps, 0 human checkpoints
    - parse problems: none
  ```

- `recap --json` is exactly the ROADMAP-named surface; the text mirror is CLI-02's plain-text half — both render one model.
- `problems[]` is empty when clean; severities separate vocabulary drift (low) from structural damage (higher).
- Counts (D-13): per-phase + project roll-ups of human checkpoints, verification failures, blocked UAT — computed in the model; the failure-status / blocked-UAT *definitions* get locked by the vocabulary sampling (research flag) before planning bakes them in.
- The verification template already documents the CURRENT vocabulary (`passed | gaps_found | human_needed`; `score: N/M must-haves verified`; tokens like `✓ VERIFIED`, `⚠️ PRESENT_BEHAVIOR_UNVERIFIED`, `✓ VERIFIED (coincidental-reliance)`; `behavior_unverified_items`, `coincidental_reliance_items`). Research must sample the real trees to catch older/divergent vocabularies before locking the union — the template is the floor, not the whole set.
- Criterion 4's real-tree run: efx-mux's milestone-grouped layouts are the critical second shape; this repo's phases 01/02 artifact sets are the current-vintage samples. The live-tree run is phase validation evidence; the committed fixtures encode each discovered shape (D-12).

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope.

</deferred>

---

*Phase: 3-GSD Parser (Headless)*
*Context gathered: 2026-09-14*
