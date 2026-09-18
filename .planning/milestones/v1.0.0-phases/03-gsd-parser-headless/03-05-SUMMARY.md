---
phase: 03-gsd-parser-headless
plan: 03-05
subsystem: gsd-presenter
tags: [go, recap, text-mirror, derived-position, cli-contract, read-only, offline-graph, live-tree]

# Dependency graph
requires:
  - phase: 03-gsd-parser-headless
    plan: 03-04
    provides: "the hardened walk, the severity ladder and the Problems list the Attention section ranks and renders, plus the recorded pre-existing 02-06-SUMMARY.md problem the unconditional live-tree test pins as its one expected exception"
  - phase: 03-gsd-parser-headless
    plan: 03-02
    provides: "the plan/summary decode, applyProgress's SummaryCount/PlanCount and the State/Flags counters the Phases and Attention lines render"
  - phase: 03-gsd-parser-headless
    plan: 03-01
    provides: "gsd.Parse, sortPhases' canonical order, the Model shape (Phases/State/Totals/Problems) and the render package's Profile/Style seam the mirror reuses"
provides:
  - "internal/gsd/position.go: derivePosition — the single derivation rule (first incomplete phase as Current, highest-ordered complete one as LastComplete), nil meaningful in all three degenerate cases"
  - "internal/gsd/model.go: Project.Current and Project.LastComplete, pointers aliasing the inventory slice so pointer identity is the comparison consumers use"
  - "internal/gsd/gsd.go: parseTree computes the derived position once, after sortPhases, beside RecomputeTotals"
  - "internal/render/recap_text.go: WriteRecapText — the sectioned mirror (header, Position, Phases, Attention) with the glyph and count rules, no wrapping and no truncation"
  - "cmd/efx-next/main.go: runRecap's text arm is the mirror; the 03-01 placeholder listing is deleted"
  - "test/cli_contract_test.go: the four recap contract subtests, including glyph presence under --color=never and a git-shim-sentinel proof that a rejected invocation spawns no git"
  - "test/readonly_test.go: the two recap rounds through assertOneShotUntouched with the full footprint"
  - "test/network_test.go: TestBinaryHasNoNetworkDeps — the offline import-closure allowlist (176 packages; net/netip and net/url only; crypto/tls absent)"
  - "test/live_tree_test.go: TestRecapCurrentRepository (unconditional) and TestRecapLiveTree (env-gated) — criterion 4's two real-tree inventories"

affects: [phase-04]

# Actuals (#2632) — same estimateTokens scale as the plan's estimate (chars/4 over the realized diff).
actuals:
  tokens: 16467
  tasks: 3
  commits: 3
plan_head_before: aeb710fccc85a0c01bc1a5a69ddac1cec4ce295d

tech-stack:
  added: []
  patterns:
    - "Derivation once, formatting elsewhere: the model carries Current/LastComplete as pointers into the inventory slice; the renderer compares by pointer identity and never re-runs the rule, so Phase 4 has nothing to keep in sync"
    - "A placeholder is removed, not deprecated: 03-01's hand-rolled listing was deleted the moment the mirror existed, so there is exactly one text arm in runRecap"
    - "A published claim is asserted against the thing itself: the no-network clause runs the toolchain's own go list -deps under GOPROXY=off rather than reading go.mod, and a failed toolchain is a failure rather than an empty allowlist pass"
    - "Counted literals, never lower bounds: both live-tree inventories are asserted against numbers measured from the trees, so an empty or partial model cannot satisfy criterion 4"
    - "An env-gated skip must name its variable and what the skip costs, so an externally-unproven run is explicit rather than silently green"

key-files:
  created:
    - internal/gsd/position.go
    - internal/gsd/position_test.go
    - internal/render/recap_text.go
    - internal/render/recap_text_test.go
    - test/network_test.go
    - test/live_tree_test.go
  modified:
    - internal/gsd/model.go
    - internal/gsd/gsd.go
    - cmd/efx-next/main.go
    - test/cli_contract_test.go
    - test/readonly_test.go

key-decisions:
  - "The derived position is computed once inside parseTree, immediately after sortPhases and beside RecomputeTotals, and both fields alias the inventory slice: the glyph rule needs pointer identity, so a copy would silently break the current-phase marker. This added model.go and gsd.go to the realized file set beyond the plan's files_modified, which the plan's own prohibition ('the mirror must never derive state') makes unavoidable — the alternative is a second derivation in the renderer."
  - "The plan's rejection proof for `recap --color=bogus` cannot pass: ProfileFrom's published Phase-1 contract (internal/render/color.go) is that an unrecognised --color value behaves as auto, so the invocation legitimately exits 0 and there is no error naming colour to assert. The subtest instead proves three invocations the flag set itself rejects — `recap --color` (missing value), `recap --limit 0` (a flag recap does not take), `recap bogus` (trailing argument) — each exit 1, empty stdout, stderr naming the offending token, and the git-shim sentinel absent so no git process was spawned. Changing recap's colour contract to make the plan's literal pass would have been a regression."
  - "The unconditional live-tree test asserts the recorded exception rather than an empty problems array: this repository publishes exactly one malformed-frontmatter@high for .planning/phases/02-live-log-view/02-06-SUMMARY.md (frontmatter carrying a plain scalar that begins with a backtick; WINDOWS.md id 17, recorded at 03-04 and proven pre-existing there). The test allows that entry verbatim plus a `torn` problem (logged, not failed), and the phase-2 artifact stays unfixed because rewriting it would perturb phase 2's coverage fingerprint."
  - "The measured import closure is 176 packages, not the 174 the plan's action text recorded; the test comment carries the real measurement (2026-09-14, local toolchain), whose only net-prefixed members are net/netip and net/url and which contains no crypto/tls."
  - "The mockup in 03-CONTEXT.md governs the line shapes where the plan's action prose compresses them: the header carries the tool name and, when the model holds a milestone, a middle dot plus `milestone` plus the value; Position renders `Phase <token> — <name>` (or `all phases complete` / `no phases`) above its status line. This repository's flat tree does carry a milestone (STATE.md's `milestone: v2.0.5`), so it exercises the separator form; the no-separator branch is pinned by the renderer-level header test."
  - "The status line substitutes `unknown` when State.Status is empty, so the line can never read as a dangling label; the stopped-at clause appears only when LastComplete is non-nil, and State.CurrentPhase remains deliberately unread by both the derivation and the mirror."
  - "The three Position cases (current, all-complete, empty) and the two count forms (N/M plans, 0 plans) are asserted as whole-output strings in the renderer test, built from hand-written model literals rather than fixtures, so a fixture change cannot silently move a rendering expectation."

requirements-completed: [RECAP-01, CLI-02, ROBUST-04]

coverage:
  - id: D1
    description: "The derived position lives once in internal/gsd: Current is the first incomplete phase in canonical order and LastComplete the highest-ordered complete one, nil is meaningful in all three degenerate cases, the pointers alias the inventory (pointer identity is the glyph rule), and State.CurrentPhase naming a different phase does not influence either"
    requirement: RECAP-01
    verification:
      - kind: unit
        ref: "internal/gsd/position_test.go#TestPositionDerivation"
        status: pass
      - kind: unit
        ref: "internal/gsd/position_test.go#TestPositionPointersAliasTheInventory"
        status: pass
      - kind: unit
        ref: "internal/gsd/position_test.go#TestPositionIgnoresStateCurrentPhase"
        status: pass
    human_judgment: false
  - id: D2
    description: "Bare recap prints the agreed sectioned report — header, Position, Phases, Attention in that order — with one line per phase carrying glyph, token, name and count, both count forms, both header forms, the three Position cases, the Attention lines for empty and populated models, and a name longer than any terminal width printed whole"
    requirement: CLI-02
    verification:
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextSectionsAndOrder"
        status: pass
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextHeaderForms"
        status: pass
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextGlyphs"
        status: pass
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextCounts"
        status: pass
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextPositionCases"
        status: pass
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextAttentionLines"
        status: pass
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextLongNameNeverTruncated"
        status: pass
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextReturnsTheWriteError"
        status: pass
    human_judgment: false
  - id: D3
    description: "Colour is styling and never content: recap --color=never, --color=always and NO_COLOR runs are byte-equal after SGR stripping, at least one SGR sequence is really emitted so the equivalence is not vacuous, and the glyph set appears in the colour-never capture so no status signal travels as an escape sequence"
    requirement: CLI-02
    verification:
      - kind: unit
        ref: "internal/render/recap_text_test.go#TestRecapTextColourEquivalence"
        status: pass
      - kind: integration
        ref: "test/cli_contract_test.go#TestCLIContract/recap_colour_modes_carry_identical_logical_content"
        status: pass
    human_judgment: false
  - id: D4
    description: "The published CLI contract covers recap: outside a repository both modes exit 1 with empty stdout and non-empty stderr; an unborn repository with no planning tree exits 0 with schemaVersion 1, phases and problems as [] rather than null, and the no-phases Position form; a rejected invocation exits 1 before any git process is spawned (git-shim sentinel absent)"
    requirement: CLI-02
    verification:
      - kind: integration
        ref: "test/cli_contract_test.go#TestCLIContract/recap_outside_a_repository"
        status: pass
      - kind: integration
        ref: "test/cli_contract_test.go#TestCLIContract/recap_on_a_repository_with_no_planning_tree"
        status: pass
      - kind: integration
        ref: "test/cli_contract_test.go#TestCLIContract/recap_rejects_a_bad_invocation_before_spawning_git"
        status: pass
    human_judgment: false
  - id: D5
    description: "recap is strictly read-only on a real planning tree: both the text and --json one-shots leave the recursive .planning/ digest byte-identical, no lock file under .git, the index mtime and HEAD unmoved and git status --porcelain reproduced, each round asserted non-empty on stdout first so the claim is attributed to a run that read something"
    requirement: ROBUST-04
    verification:
      - kind: integration
        ref: "test/readonly_test.go#TestReadOnly/recap"
        status: pass
      - kind: integration
        ref: "test/readonly_test.go#TestReadOnly/recap_json"
        status: pass
    human_judgment: false
  - id: D6
    description: "No network capability is in the binary's import closure: go list -deps under GOPROXY=off names 176 packages whose only net-prefixed members are net/netip and net/url, crypto/tls is absent, and the package count is self-checked so a failed toolchain cannot pass the allowlist vacuously"
    requirement: RECAP-01
    verification:
      - kind: integration
        ref: "test/network_test.go#TestBinaryHasNoNetworkDeps"
        status: pass
    human_judgment: false
  - id: D7
    description: "Criterion 4: the built binary parses both real artifact trees with exit 0 — this repository's flat tree (5 declared phases, 3 directories, 16 plans, 15 summaries, one recorded problem) cross-checked against its own ROADMAP bullets, and the env-gated efx-mux predecessor's milestone-grouped tree (23 phases, 112 plans, 111 summaries, dual phase-directory roots, decimal phase 6.1 between 6 and 7, 24 problems)"
    requirement: RECAP-01
    verification:
      - kind: e2e
        ref: "test/live_tree_test.go#TestRecapCurrentRepository"
        status: pass
      - kind: e2e
        ref: "test/live_tree_test.go#TestRecapLiveTree (EFX_RECAP_LIVE_TREE=/Users/lmarques/Dev/efx-mux)"
        status: pass
    human_judgment: false

# Metrics
duration: 11min
completed: 2026-09-14
status: complete
---

# Phase 3 Plan 5: Sectioned Recap Text Mirror Summary

**Bare `recap` now prints the agreed sectioned report — header, Position from a single derived position, one glyph line per phase and an Attention block — with colour as styling only, both real artifact trees inventoried through the built binary, the import closure proven offline to carry no network capability, and both `recap` modes proven read-only over a recursive `.planning/` tree.**

## Performance

- **Duration:** ~11 min measured from the plan ledger baseline to this SUMMARY (the pre-ledger drafting of Task 1 is not separately recorded; the plan ran across one context compaction)
- **Started:** 2026-09-14T11:35:28Z (ledger baseline — earliest persisted evidence)
- **Completed:** 2026-09-14T11:46:31Z
- **Tasks:** 3
- **Files modified:** 11 (6 created, 5 modified)

## Accomplishments

- The derived position is one rule in one place: `derivePosition` walks the canonically ordered inventory, `Project.Current` is the first phase not complete and `Project.LastComplete` the highest-ordered complete one, nil survives all three degenerate cases, and both fields alias the slice so the glyph rule can compare by pointer identity. `parseTree` computes it once, after `sortPhases` and beside `RecomputeTotals`; `State.CurrentPhase` is deliberately not an input, which is the divergence Phase 4 will surface as a diagnostic.
- The mirror lands as `WriteRecapText`, an exact-match sibling of `internal/render/text.go` that adds no SGR constant and no second styling gate: header with the milestone separator when the model carries one, then Position, Phases and Attention, one line per phase with glyph, token, name and count. Every line ends with exactly one newline, the writer returns the first write error unshortened, and nothing is wrapped, truncated or width-queried.
- The glyph and count rules are pinned: ✓ complete (bold green), ▸ the current phase, ○ otherwise, chosen by character and never by colour; `N/M plans` when `PlanCount` is non-zero and `0 plans` when it is zero. The colour-equivalence assertion is proven non-vacuous from both sides — at least one SGR sequence is really emitted, and the glyph set is asserted present in the `--color=never` capture.
- The 03-01 placeholder listing is gone: `runRecap`'s text arm is now the mirror, and `log`, `follow` and the TUI entry point are untouched.
- The CLI contract and the read-only invariant both cover the new subcommand: four `recap` subtests (outside a repository; an unborn repository with no planning tree asserting `[]` rather than `null` plus the no-phases form; three rejected invocations proven to spawn no git via the shim sentinel; colour equivalence with glyph presence), and two `TestReadOnly` rounds running both `recap` modes through the full `assertOneShotUntouched` footprint over the fixture's recursive tree.
- The no-network clause is asserted against the toolchain rather than a promise: `go list -deps ../cmd/efx-next` under `GOPROXY=off` names 176 packages, the only net-prefixed members are `net/netip` and `net/url`, `crypto/tls` is absent, and a package-count self-check plus a "no net-prefixed member at all" check make a vacuous pass impossible.
- Criterion 4 runs against both real trees through the built binary. This repository: flat layout, 5 declared phases against 3 phase directories (2 declared phases with no directory, inventoried with no problem), 16 plans, 15 summaries, and exactly one published problem — the recorded exception. The predecessor: milestone-grouped layout, 23 phases, 112 plans, 111 summaries spanning both phase-directory roots (8 + 12 directories), the decimal phase `6.1` sitting between `6` and `7`, 23 detail headings across the per-milestone ROADMAP files all inventoried, 4 phases whose directory is absent, and 24 problems (22 high, 0 medium, 2 low).
- The wave gate is green on the real run: `go test ./... -count=1` all packages ok, `go vet ./...` exit 0, the phase subset green, `GOPROXY=off go build ./... && GOPROXY=off go mod tidy && git diff --exit-code go.mod go.sum` clean, and the built binary against the predecessor tree exits 0 with empty stderr and a 39-line report whose `- parse problems:` line reads `24 (22 high, 0 medium, 2 low)`.

## Task Commits

Each task was committed atomically:

1. **Task 1: The derived position and the sectioned text mirror** - `66f1c49` (feat)
2. **Task 2: The CLI contract, the read-only rounds, and the offline dependency-graph check** - `fe405e4` (test)
3. **Task 3: The two real trees — criterion 4's inventory runs** - `5865dab` (test)

**Plan metadata:** the final `docs(03-05): complete sectioned recap text mirror plan` commit (this SUMMARY + STATE.md + ROADMAP.md + REQUIREMENTS.md).

## Files Created/Modified

- `internal/gsd/position.go` - `derivePosition`, the single derivation rule, with its contract in the doc comment: pure, order-based not adjacency-based, nil meaningful in all three degenerate cases, pointers aliasing the inventory, `State.CurrentPhase` deliberately not an input
- `internal/gsd/position_test.go` - the derivation table (all complete, none complete, a gap of skipped phases, single-phase in each state, empty, a decimal token among integers), the pointer-alias assertion, and the `State.CurrentPhase` divergence case
- `internal/render/recap_text.go` - `WriteRecapText`: the glyph and heading constants, `nameWidth` measured with `utf8.RuneCountInString`, the `lines`-then-`writeRecapLines` shape, and the header/position/status/phase/count/problem line builders
- `internal/render/recap_text_test.go` - the hand-written `mockupModel`, whole-output assertions where the mockup fixes the shape, the glyph/count/position/attention cases, the 240-rune no-truncation case, the colour-equivalence property and the write-error identity check
- `internal/gsd/model.go` - `Project.Current` and `Project.LastComplete` with the aliasing contract documented
- `internal/gsd/gsd.go` - `parseTree` computes the derived position once, after `sortPhases`
- `cmd/efx-next/main.go` - `writeRecapList` deleted; the text arm calls `render.WriteRecapText`; the `--json` help text now says "instead of the text report"
- `test/cli_contract_test.go` - the typed `recapContractEnvelope` (so `[]` vs `null` is a real distinction), `containsAnyGlyph`, and the four `recap` subtests
- `test/readonly_test.go` - the `recap` and `recap json` rounds with the full footprint
- `test/network_test.go` - `TestBinaryHasNoNetworkDeps`, the offline closure allowlist with its self-checks and the recorded measurement in the comment
- `test/live_tree_test.go` - `TestRecapCurrentRepository` (unconditional, cross-checked against the ROADMAP bullets it reads), the env-gated `TestRecapLiveTree`, and the shared canonical-token helpers

## Decisions Made

- **The derived position is computed once in `parseTree`, and both fields alias the inventory.** The glyph rule needs pointer identity (`ph == m.Project.Current`), so a copy would silently break the current-phase marker; putting the computation anywhere but the model layer would give the renderer its own derivation, which the plan's prohibition forbids. This is the one place the realized file set exceeds the plan's `files_modified` (see Deviations 1).
- **`recap --color=bogus` is not a rejected invocation.** `ProfileFrom`'s published contract is that an unrecognised `--color` value behaves as auto (documented in `internal/render/color.go`), so the plan's literal proof cannot pass without regressing Phase 1's colour contract. The subtest proves three invocations the flag set itself rejects instead — `recap --color`, `recap --limit 0`, `recap bogus` — each exit 1, empty stdout, stderr naming the offending token, and the git-shim sentinel absent.
- **The live tree publishes one problem, not zero.** `.planning/phases/02-live-log-view/02-06-SUMMARY.md` carries frontmatter whose plain scalar begins with a backtick, so it fails to decode as `malformed-frontmatter`@high (WINDOWS.md id 17, recorded and proven pre-existing at 03-04). The unconditional test asserts exactly that recorded entry, tolerates a `torn` problem with a log line (a concurrently writing agent is not this plan's subject), and fails on anything else. The phase-2 artifact is deliberately not fixed: rewriting it would perturb phase 2's coverage fingerprint.
- **The measured import closure is 176 packages, not 174.** The plan's action text recorded 174; the real measurement on 2026-09-14 is 176, whose only net-prefixed members are `net/netip` and `net/url`. The test comment carries the real number.
- **The predecessor tree's problem line is not what the wave gate predicted.** The gate expected `high` and `medium` at 0 with only the two low-severity vocabulary drifts; the real run publishes 24 problems — the two predicted lows (`10-VERIFICATION.md`'s `PARTIAL` verdict and `10-06-SUMMARY.md`'s `status: completed`) plus 22 `malformed-frontmatter`@high from this vintage's frontmatter defects (e.g. `- @codemirror/lang-javascript@^6.2.5`, an `@`-leading list item no YAML parser accepts). That is the parser behaving as designed — damage is published as data and the exit code stays 0 — and the numbers are recorded here rather than asserted as a 0/2 split.
- **The mockup governs the line shapes.** Position renders `Phase <token> — <name>`, the status line carries `status: <value>` with `unknown` substituted when empty, and the stopped-at clause appears only when `LastComplete` is non-nil. This repository's flat tree does carry a milestone (STATE.md's `milestone: v2.0.5`), so it exercises the separator header form; the no-separator branch is pinned by the renderer-level header test.
- **Renderer expectations are hand-written literals.** The model literals in `recap_text_test.go` are built by hand rather than read from fixtures, so a fixture change cannot silently move a rendering expectation.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing Critical] Task 1 wrote the derived position into `internal/gsd/model.go` and `internal/gsd/gsd.go`, beyond the declared file set**
- **Found during:** Task 1 (the derived position)
- **Issue:** The plan's `files_modified` lists `position.go` as the rule's home and `main.go` as its only consumer seam, but nothing in that set may legally hold the computed pointers: `Project` must carry them for the mirror (and Phase 4) to read, and they must be computed where the canonical order is final — inside `parseTree`, after `sortPhases` — or the renderer would have to derive them itself, which the plan's own prohibition ("The text mirror must never derive state") forbids.
- **Fix:** `Project` gained `Current *Phase` and `LastComplete *Phase` with the aliasing contract documented; `parseTree` computes both once after `sortPhases` and before `RecomputeTotals`.
- **Files modified:** `internal/gsd/model.go`, `internal/gsd/gsd.go`
- **Verification:** `TestPositionPointersAliasTheInventory` (pointer identity, not value equality), `TestPositionDerivation`, and the mirror's glyph test asserting the current phase renders `▸`.
- **Committed in:** `66f1c49`

**2. [Rule 2 - Missing Critical] Task 2 replaced the plan's `--color=bogus` rejection proof with three genuinely-rejected invocations**
- **Found during:** Task 2 (the CLI contract)
- **Issue:** The plan's subtest asserts that `recap --color=bogus` exits 1 naming `color`. It cannot: `render.ProfileFrom`'s published contract (Phase 1, documented in `internal/render/color.go`) is that an unrecognised `--color` value behaves as auto, so the invocation succeeds. Making the test's literal pass would have required changing that published contract.
- **Fix:** The subtest proves three invocations the flag set itself rejects — `recap --color` (missing value), `recap --limit 0` (a flag `recap` does not take), `recap bogus` (trailing argument) — each asserting exit 1, empty stdout, stderr naming the offending token, and the git-shim sentinel absent, so the "before spawning git" claim (T-03-03) stays as strong as the plan intended. The reason is stated in the test's own comment.
- **Files modified:** `test/cli_contract_test.go`
- **Verification:** `TestCLIContract/recap_rejects_a_bad_invocation_before_spawning_git`, all three rows green with no skips.
- **Committed in:** `fe405e4`

**3. [Rule 2 - Missing Critical] Task 3 asserted the recorded live problem instead of an empty problems array**
- **Found during:** Task 3 (the two real trees)
- **Issue:** The plan's action text says the unconditional test asserts "an empty `problems` array", but the live tree publishes exactly one `malformed-frontmatter`@high problem (`.planning/phases/02-live-log-view/02-06-SUMMARY.md`; WINDOWS.md id 17). Asserting emptiness would have failed, and "fixing" it by editing the phase-2 artifact would perturb phase 2's coverage fingerprint.
- **Fix:** The test asserts that a problem published by this tree is the recorded entry verbatim (file, kind, severity), tolerates a `torn` problem with a log line, and fails on any other entry — so a NEW problem introduced by this plan's changes would still turn the test red. The exception and its reason are stated in the test's own comment and the file-level constant.
- **Files modified:** `test/live_tree_test.go`
- **Verification:** `TestRecapCurrentRepository` green; the run logs `problems: 1 (1 high, 0 medium, 0 low)`.
- **Committed in:** `5865dab`

**4. [Rule 2 - Missing Critical] Two plan-recorded measurements were corrected to the real ones**
- **Found during:** Tasks 2 and 3 (the offline graph check; the wave gate)
- **Issue:** The plan's action text records the import closure as 174 packages (measured: 176) and the wave gate predicts the predecessor tree's `- parse problems:` line at `high` and `medium` 0 with only low vocabulary drift (measured: 22 high + 0 medium + 2 low — the 22 are this vintage's pre-existing `malformed-frontmatter` defects, e.g. `@`-leading list items).
- **Fix:** Neither claim is asserted as written. The test comment carries the real package count; the real predecessor numbers are recorded here (key decisions and Next Phase Readiness) instead of being forced into the gate's prose. The two low-severity entries are exactly the two the plan predicted.
- **Files modified:** `test/network_test.go` (comment), this SUMMARY (measurements)
- **Verification:** the runs themselves — `import closure: 176 packages; net-prefixed: [net/netip net/url]` and `parse problems: 24 (22 high, 0 medium, 2 low)`.
- **Committed in:** `fe405e4` (test comment); recorded here

---

**Total deviations:** 4 auto-fixed (all Rule 2 — correctness of the plan's own claims against published contracts and real trees). No architectural change, no scope creep.
**Impact on plan:** Deviation 1 is the only realized change to production code beyond the declared file set, and the plan's own prohibition requires it. Deviations 2-4 keep published contracts and real-tree evidence authoritative over prose written from expectation.

## Issues Encountered

- **This repository's flat tree carries a milestone, contrary to the plan's prose.** The plan says the flat tree "exercises the form with no separator at all", but STATE.md declares `milestone: v2.0.5`, so the header renders `efx-next · milestone v2.0.5` and the no-separator branch is exercised by the renderer-level test instead. No behaviour change — the model is right and the plan's sentence was an assumption about this repo's STATE.md.
- **`TestFollowWatcherDeathIsLoud` (pre-existing flake) was not observed.** The full `go test ./... -count=1` run was green with no retry (`./test` 69.3s, `./internal/follow` 12.3s). Not touched (scope boundary).
- **A `.planning/milestone.lock` file sits untracked in the working tree** (present before this plan started, owned by the planning tooling). It was never staged, committed or deleted by this plan's commits.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- **Criterion 4's evidence, as the plan asks both trees' measured counts and layout labels be recorded:** this repository produces `layout: flat`, 5 phases, 16 plans, 15 summaries, 3 phase directories (2 declared phases without one), 1 problem (1 high, 0 medium, 0 low — the recorded exception); the efx-mux predecessor produces `layout: milestone-grouped`, 23 phases, 112 plans, 111 summaries, 24 problems (22 high, 0 medium, 2 low), with `6.1` ordered between `6` and `7`.
- Phase 3's plan set is complete (5/5). Phase 4 renders the same derived model: `Project.Current`/`LastComplete` are pointers into the inventory for pointer-identity glyph decisions, and the text mirror is the reference for the line shapes the TUI will reuse.
- The phase's committed fixtures plus the live run together cover both ROADMAP layouts, both plan filename conventions, both `must_haves` shapes and the decimal phase (D-11, D-12).
- Open item unchanged from 03-04: `.planning/phases/02-live-log-view/02-06-SUMMARY.md` is the live tree's one published problem; any edit to that file must quote its backtick-leading scalar or leave it alone.

## Self-Check

- Every created file verified on disk: `internal/gsd/position.go`, `internal/gsd/position_test.go`, `internal/render/recap_text.go`, `internal/render/recap_text_test.go`, `test/network_test.go`, `test/live_tree_test.go` — FOUND.
- Every task commit verified in `git log`: `66f1c49`, `fe405e4`, `5865dab`, measured from the ledger base `aeb710fccc85a0c01bc1a5a69ddac1cec4ce295d` — FOUND.

## Self-Check: PASSED

---
*Phase: 03-gsd-parser-headless*
*Completed: 2026-09-14*
