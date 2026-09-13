---
phase: 02-live-log-view
plan: 06
subsystem: tui
tags: [bubbletea, tdd, tui, search, filter, prompt, query-grammar, fixed-strings, live-lens, zero-match, osc52, clipboard, textinput]

# Dependency graph
requires:
  - phase: 01-core-pipeline
    provides: the sanitized log.Commit/Window model, the render palette with its profile-gated Style mirror (a monochrome frame carries no ESC byte), the single age/short-hash rules, and Phase 1's stderr diagnostics discipline and two-valued exit contract
  - phase: 02-live-log-view (plan 01)
    provides: the Log view scaffold with its guard branch and alternate screen, the golden-frame harness with the `-update` regen flag, and the `modeLog`/`modePrompt` enum `Enter` and the prompt can now claim
  - phase: 02-live-log-view (plan 02)
    provides: the follower's liveness seams — `ForceRefresh`, `SetQuery`, `SetLimit`, `Diagnostics` — and `git.SearchSpec`/`SearchArgs` with the argv-form discipline (`--fixed-strings`, `--grep=`, `--author=`, `-- <path>`, no shell, no bare positional)
  - phase: 02-live-log-view (plan 03)
    provides: the commit-indexed row model (`rowSet`, `buildRows`, `clampCommit`) the cursor resolves through, and the sizing arithmetic the zero-match body renders under
  - phase: 02-live-log-view (plan 04)
    provides: the pinned gutter, the pan keys, and the truthful counter zone plus the pinned `footerZones` algebra (`minStateCells`, the widest-first ladder scan) the filter marker is fitted into
  - phase: 02-live-log-view (plan 05)
    provides: `footerState`'s precedence list and the `+N new` counter (the marker and the confirmation land above it), the freeze/counter semantics the filtered view inherits unchanged, and the label ticker
provides:
  - "`internal/tui/filter.go` — the phase's one user-grammar parser: `ParseQuery` (prefix scopes with last-wins repetition and no error mode), the two boundary rules (`sanitizeQuery` = log.Sanitize's rune allowlist; `normalizeQuery` = the allowlist then whitespace-run collapse and trim), and `fitMarker` (ANSI-aware head-keeping tail cut)"
  - "The `/` prompt mode and its dual `Esc`: prompt `Esc` cancels the edit and keeps the applied filter; log `Esc` clears the filter, its marker and the follower's lens"
  - "The live-lens filter: the spec lives on the follower's options, so every refresh re-runs it; the footer shows `filter:<reconstructed query>` fitted to the state zone's real budget, with the counter and `? help` never sacrificed"
  - "The search lifecycle: Enter-only trigger, one traversal per run off the update goroutine, `searching...` with the shared spinner chain, and a second Enter that is inert while one is in flight"
  - "The zero-match state (`no commits match this filter` + the dim `Esc clears the filter`), rendered instead of the empty state whenever a filter is applied"
  - "LOG-11's copy: `y` emits `tea.SetClipboard(c.Hash)` (the full 40-character object name) and shows `copied <short hash>` in the accent, cleared by the next keypress or state change and never by a timer"
  - "`internal/tui/testdata/search-zero-matches.golden` — the zero-match frame frozen at 80x24"
affects: [internal/tui, cmd/efx-next, .planning/phases/02-live-log-view/02-VALIDATION.md]

# Actuals (#2632) — same estimateTokens scale (chars/4 over the realized diff) as the plan's estimate (50000 / 3 tasks, confidence low).
actuals:
  tokens: 16818
  tasks: 3
  commits: 6
plan_head_before: 3c3bea8fab1feb43e876081d01df3af8f251b4b0

# Tech tracking
tech-stack:
  added:
    - "github.com/atotto/clipboard v0.1.4 (indirect) — pulled by `bubbles/v2/textinput`, the prompt's only new module; the bubbles module itself was audited in 02-01 and no direct dependency was added"
  patterns:
    - "Grammar value rule: a token is classified by `strings.HasPrefix` on the two recognized prefixes and nothing else — no column counting, no heuristics, no error mode, so an unknown prefix is plain text and a colon inside a value is data (mirrors internal/log's SplitLine style)"
    - "Boundary rules stated once, at two levels: `sanitizeQuery` (input allowlist, applied on every keypress so no escape reaches the frame) and `normalizeQuery` (allowlist + whitespace collapse + trim, applied before the spec is built so a doubled space cannot become a literal two-space `--fixed-strings` pattern). The comment says plainly that the real defence is internal/git's argv form, not either rule"
    - "The filter is a lens, not a snapshot: the TUI never filters a window it holds — it hands the spec to the follower, so 02-02's extractWindow re-runs it on every refresh and the follow/freeze/counter rules from 02-05 apply inside it untouched"
    - "Search off the update goroutine: `startSearch` spawns the traversal because the follower's emit closure sends on an unbuffered channel; `searching` is set on the update goroutine *before* the spawn so the first frame after Enter already carries the label"
    - "One spinner chain shared by two in-flight states: the chain is armed while `loading || searching` and not re-armed once both are false — the same discipline 02-03 established for loading, with the `Tick()` that returns synchronously separated from the `tick` that sleeps (so tests never wait)"
    - "Two boundary rules, one product: the parser's only output is a `git.SearchSpec`, and the footer renders the reconstructed spec (`filterPrefix + m.filterMarker`), never the raw buffer — T-02-30's mitigation and the reason the marker cannot show an escape the body never showed"
    - "Confirmation lifetime is event-driven by construction: `clearCopy()` is called at the top of the `tea.KeyPressMsg` branch (so the keypress after `y` clears, not `y` itself) and in every state-changing arm (window arrival, filter apply or clear, banner state, load start) — there is no expiry path to disable because none was written"
    - "A cut is fitted twice, deliberately: `fitMarker` truncates the marker to `stateBudget()` (the room left after the counter and `? help`), and `footerZones` then re-cuts the result into the surviving ladder's remainder — the second cut is the pinned 02-04 algebra, not a second opinion"

key-files:
  created:
    - internal/tui/filter.go
    - internal/tui/filter_test.go
    - internal/tui/testdata/search-zero-matches.golden
  modified:
    - internal/tui/model.go
    - internal/tui/model_test.go
    - internal/tui/view.go
    - internal/tui/live.go
    - internal/tui/live_test.go
    - internal/tui/keys.go
    - internal/tui/golden_test.go
    - go.mod
    - go.sum

key-decisions:
  - "`Esc`'s two meanings are implemented as one branch each, not as a shared handler with a mode test inside: the prompt branch is entered first (mode precedence `prompt > help > filter > quit`), so pressing `Esc` twice from the prompt cancels the edit and then clears the filter — exactly what D-06's sentence promises while the UI-SPEC's prompt table also holds"
  - "`Enter` on an empty spec clears the filter rather than installing an empty one: `SearchSpec.Empty()` stays meaningful and the model's `query` stays nil-or-real, so the zero-match branch (`len(rows) == 0 && m.query != nil`) can never fire on the unfiltered empty state"
  - "The marker is the reconstructed query, always: `applyFilter` runs the same normalizer the prompt runs, so the footer and the traversal are two renderings of one value and the raw buffer is never stored, let alone rendered"
  - "The copy confirmation asserts 'the sequence was emitted', not 'the clipboard now holds it' — written into both the field's comment and the `Copy` binding's comment, because OSC 52 is silently dropped under some tmux/terminal configurations and the real-pane paste is the manual UAT item in 02-VALIDATION.md (Pitfall 3)"
  - "`y` reads the selection through `selectedCommit()` (one index lookup — the cursor is a commit index since 02-03), returns nil on an empty window and touches nothing else, so an inert key leaves no confirmation behind"
  - "The state zone's three loud literals this plan introduced (`copied <hash>`, `searching...`, `filter:` marker) go through one `stateStyle` helper that applies `render.SGRBoldYellow` after fitting and emits nothing for the empty string — the quiet default stays byte-identical (D-14). The `+N new` counter is left as 02-05 wrote it (scope boundary) and the gap is recorded in deferred-items.md"
  - "The prompt's virtual cursor and blink are off (`SetStyles(textinput.Styles{})` + `SetVirtualCursor(false)`): the blink chain would be a third unconditional wake-up and, in a monochrome profile, would put an ESC byte in a frame that promises none"
  - "The prompt owns the footer's leftmost zone while active, with the state zone left empty: the counter and hint zones stay put, so the pane does not reflow when `/` is pressed and the ladder's arithmetic is untouched"

patterns-established:
  - "Parse-to-spec seams: a user-facing grammar lives in its own pure file with no `tea`, no `os/exec` and no runner, so it is testable as a table and its only product is a value the argv builder owns"
  - "Prompt mode as a mode-first branch: `updateKey` opens with the prompt arm (and the clear-copy line), so every later branch can assume log mode and no key handler needs a mode guard of its own"
  - "In-flight states are booleans the frame reads, never goroutine state: `searching` is set before the spawn, cleared by the arrival, and asserted in the first frame — which is what makes 'the label was there before the work started' a testable claim"

requirements-completed: [LOG-10, LOG-11]

# Coverage metadata (#1602) — one entry per shipped deliverable.
coverage:
  - id: D1
    description: "LOG-10's grammar: plain text scopes to the subject, `author:`/`path:` switch scope, prefixes compose in one query (`path:internal/log fix parse` asserted verbatim), repetition is last-wins per scope, an unknown prefix and a colon inside a value are plain text, a value never contains a space, and control runes/DEL never survive either boundary"
    requirement: "LOG-10"
    verification:
      - kind: unit
        ref: "internal/tui/filter_test.go#TestParseQuery"
        status: pass
    human_judgment: false
  - id: D2
    description: "The prompt's product reaches git as a literal pattern: `ParseQuery` keeps `.`/`*`/`fix.*` verbatim and `git.SearchArgs` carries them as `--grep=` under `--fixed-strings`, never as a bare positional (T-02-28's prompt-to-argv half)"
    requirement: "LOG-10"
    verification:
      - kind: unit
        ref: "internal/tui/filter_test.go#TestPromptLiteralTraversal"
        status: pass
      - kind: integration
        ref: "internal/git/search_test.go#TestSearchRun"
        status: pass
    human_judgment: false
  - id: D3
    description: "The `/` prompt runs its query on Enter and only on Enter: printable keys are captured by the input (not the cursor), no traversal starts as the user types, the traversal runs off the update goroutine with `searching...` in the first frame, a second Enter while in flight starts nothing, the spinner chain dies with the search, and Enter on an empty prompt clears the filter"
    requirement: "LOG-10"
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestPrompt"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestSearchInFlight"
        status: pass
      - kind: integration
        ref: "cd /Users/lmarques/Dev/efx-next && go test ./internal/tui/... -count=1 -race"
        status: pass
    human_judgment: false
  - id: D4
    description: "The live lens: the applied query is the footer's `filter:` marker, the marker is fitted so the counter zone and `? help` survive at 24 and 40 cells, it renders in the accent after fitting, and the counter keeps counting inside a filtered view"
    requirement: "LOG-10"
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestFilterMarker"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestSearchInFlight"
        status: pass
      - kind: unit
        ref: "internal/tui/filter_test.go#TestFitMarker"
        status: pass
    human_judgment: false
  - id: D5
    description: "The dual `Esc`: prompt `Esc` cancels the edit and keeps the filter, its marker and the follower's lens, running no traversal; log `Esc` clears the query, the marker and the lens and starts the unfiltered refresh"
    requirement: "LOG-10"
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestEscSemantics"
        status: pass
    human_judgment: false
  - id: D6
    description: "A zero-match result is a state, not an error: the body renders `no commits match this filter` with the dim `Esc clears the filter`, keeps the marker, and never renders the unfiltered `no commits yet` copy — pinned by a byte-exact 80x24 fixture"
    requirement: "LOG-10"
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestZeroMatch"
        status: pass
      - kind: unit
        ref: "internal/tui/golden_test.go#TestGoldenZeroMatch"
        status: pass
    human_judgment: false
  - id: D7
    description: "LOG-11's copy: `y` emits `tea.SetClipboard` with the selected commit's full 40-character hash, shows `copied <7-char short hash>` in the accent, is inert on an empty window, and its confirmation clears on the next keypress, a window arrival, a filter change, a banner state change or a load start — never on a timer, surviving an idle tick sequence"
    requirement: "LOG-11"
    verification:
      - kind: unit
        ref: "internal/tui/model_test.go#TestCopyHash"
        status: pass
      - kind: unit
        ref: "internal/tui/model_test.go#TestCopyCleared"
        status: pass
    human_judgment: false
  - id: D8
    description: "The hash reaches a real clipboard: in a herdr pane a `y` paste into another application yields the full 40-character hash (OSC 52 delivery is environment-dependent — tmux `allow-passthrough`, terminal support — and unverifiable from inside the process)"
    verification:
      - kind: manual_procedural
        ref: "run efx-next in herdr, select a commit with j/k, press y, confirm `copied <short>` appears, then paste in another pane/application and compare the 40 characters; repeat in tmux if used, noting whether `set -g allow-passthrough on` is required"
        status: unknown
    human_judgment: true
    rationale: "The automated tests assert the emitted command and the visible confirmation; whether the terminal actually delivers OSC 52 to the system clipboard is outside the process's knowledge (02-VALIDATION.md's manual-only row, Pitfall 3)."

# Metrics
duration: 24min
completed: 2026-09-13
status: complete
---

# Phase 2 Plan 06: The `/` Filter Prompt, the Live Lens, and the OSC 52 Copy Summary

**One typed line becomes a server-side git traversal through a two-prefix grammar with no error mode: the query is a live lens (marked, re-run on every refresh, zero-match as a state of its own) and the selected commit's full hash leaves the process through OSC 52 with an in-frame confirmation that promises emission, not delivery**

## Performance

- **Duration:** 24 min (measured from the plan's base commit to the last task commit, including the follow-up T-02-28 test)
- **Started:** 2026-09-13T20:34:50+02:00
- **Completed:** 2026-09-13T20:59:07+02:00
- **Tasks:** 3 (Tasks 1 and 3 TDD: RED then GREEN; Task 2 with its tests in the task commit)
- **Files modified:** 12 (3 created, 9 modified)

## Accomplishments

- `internal/tui/filter.go` (created, 105 lines) — the phase's one grammar. `ParseQuery` walks whitespace-delimited tokens and classifies each by `HasPrefix` alone: `author:`/`path:` open a scope and contribute their remainder, everything else accumulates into the subject. Repetition is last-wins per scope (a later bare prefix clears an earlier value); an unknown prefix is plain text; the result is always a `git.SearchSpec`, so no user text can reach a shell or a bare positional. Two boundary rules are stated separately and once: `sanitizeQuery` (log.Sanitize's rune allowlist, so no C0/DEL byte can reach the footer or a traversal) and `normalizeQuery` (the allowlist, then whitespace-run collapse and trim, because a doubled space must not become a literal two-space `--fixed-strings` pattern). The file comment says explicitly that the real defence is internal/git's argv form, not either rule. `fitMarker` tail-truncates with the ASCII ellipsis, ANSI-aware, returning the empty string rather than a stub when the width cannot hold the mark.
- `internal/tui/filter_test.go` (created, 115 lines) — `TestParseQuery` (18 table cases including composition, last-wins, `foo:bar`, a colon inside a value, hostile input, a 300-character query, and a field-level sweep asserting no spec field ever carries a control byte and no `Path` ever carries a space), `TestFitMarker` (8 widths, each also asserting the result measures at most the width), and `TestPromptLiteralTraversal` (the prompt-to-argv half of T-02-28).
- `internal/tui/model.go` (modified, +286/-13) — prompt mode and the whole search lifecycle: `openPrompt`/`promptKey`/`promptUpdate`/`leavePrompt`, `runQuery`/`clearQuery`/`applyQuery`/`startSearch`, and the copy triple `selectedCommit`/`copyHash`/`clearCopy`. The prompt is built once with the UI-SPEC's label, placeholder and 256-rune cap, zero styles and no virtual cursor. `updateKey` opens with the prompt arm and the copy-clearing line, so every other branch may assume log mode; `tea.PasteMsg` is routed to the prompt only. `applyQuery` clears the copy confirmation and sets `searching` before spawning the traversal; `setWindow` clears `searching` on arrival. `syncBody` renders the zero-match body whenever the row set is empty and a query is applied.
- `internal/tui/view.go` (modified, +61/-5) — the new literals (`searching...`, `filter:`, `copied `, both zero-match lines, the prompt's label/placeholder/cap), the prompt as the footer's leftmost zone with the state zone left empty while active, and the three sizing helpers the marker needs: `syncPromptWidth` (recomputed on every resize), `narrowestHint` (the `? help` zone the marker may never eat) and `stateBudget` (room left after the counter zone, both gaps and the narrowest hint).
- `internal/tui/live.go` (modified, +26/-3) — `footerState` is now the full precedence list (confirmation, `searching...`, marker, the held `HEAD not loaded` notice, the counter), with the three loud literals this plan introduced wrapped after fitting by the new `stateStyle` helper. The banner row is untouched: degradation still owns the row above the body, never the footer (D-12).
- `internal/tui/model_test.go` (modified, +540) — the plan's evidence, all terminal-free: `TestPrompt` (3 subtests, including a `hold` gate on the follower's `ForceRefresh` plus a watchdog goroutine that fails with "Update blocked on the traversal" rather than hanging), `TestFilterMarker` (3), `TestZeroMatch` (2), `TestEscSemantics` (2), `TestSearchInFlight` (3), `TestCopyHash` (3, comparing the emitted command with `tea.SetClipboard(c.Hash)`'s message value via `reflect.DeepEqual`), `TestCopyCleared` (6).
- `internal/tui/live_test.go` (modified, +30) — the follower double gains `SetQuery`/`lastQuery` and the `hold` gate, which is what makes "the search left the update goroutine" a deterministic assertion rather than a timing hope.
- `internal/tui/keys.go` (modified, +17/-6) — `Enter` (the prompt's `run`, declared with the rest of the reserved keys but belonging to no overlay group) and the `Copy` binding's comment recording the emitted-sequence contract and the manual UAT item.
- `internal/tui/golden_test.go` + `testdata/search-zero-matches.golden` (created, 24 rows) — `goldenFrame` split so a frame can be compared without a model (`goldenBytes`), `zeroMatchModel` applying the query *before* the empty window (the real arrival order), and `TestGoldenZeroMatch` pairing the byte comparison with the logical assertion that `no commits yet` is absent.
- `go.mod` / `go.sum` (+1/+6) — `github.com/atotto/clipboard v0.1.4` (indirect) rides in with `bubbles/v2/textinput`; no direct dependency was added.

## Task Commits

Each task was committed atomically (TDD tasks have a RED then a GREEN commit):

1. **Task 1: The query grammar and the spec it produces** — `d9132da` (test), `e4ffb0a` (feat)
2. **Task 2: The `/` prompt, the live-lens filter marker, and the zero-match state** — `3eb7ec0` (feat)
3. **Task 3: Copy the selected commit's full hash with the in-frame confirmation** — `1c72dfb` (test), `c65d9b1` (feat)

**Follow-up (Rule 2, threat register):** `fb0f47c` — `TestPromptLiteralTraversal`, closing T-02-28's prompt-to-argv half after the task commits.

**Plan metadata:** the docs commit that carries this SUMMARY.

## Files Created/Modified

- `internal/tui/filter.go` (created, 105 lines) — `authorPrefix`/`pathPrefix`, `sanitizeQuery`, `normalizeQuery`, `ParseQuery`, `fitMarker`.
- `internal/tui/filter_test.go` (created, 115 lines) — the grammar table, the marker cut table, and the literal-argv assertion.
- `internal/tui/testdata/search-zero-matches.golden` (created, 24 rows at 80x24) — the zero-match frame: the two body lines, the marker in the footer beside the counter and `j/k move  / search  y copy  ? help`.
- `internal/tui/model.go` (+286/-13) — `prompt`/`query`/`filterMarker`/`searching`/`copyConfirm` fields, the `follower` interface's `SetQuery`, the prompt lifecycle, the search lifecycle, the copy triple, the zero-match branch in `syncBody`, and the copy-clearing call sites.
- `internal/tui/model_test.go` (+540) — the seven new test functions and their helpers (`withFollower`, `applyFilter`, `lastRow`, `copyModel`).
- `internal/tui/view.go` (+61/-5) — the literals, the prompt footer zone, `syncPromptWidth`/`narrowestHint`/`stateBudget`.
- `internal/tui/live.go` (+26/-3) — `footerState`'s full precedence list and `stateStyle`.
- `internal/tui/live_test.go` (+30) — `SetQuery`/`lastQuery` plus the `hold` gate on the double.
- `internal/tui/keys.go` (+17/-6) — the `Enter` binding and the `Copy` comment.
- `internal/tui/golden_test.go` (+50/-2) — `goldenBytes`, `zeroMatchModel`, `TestGoldenZeroMatch`.
- `go.mod`, `go.sum` (+1/+6) — the textinput transitive module.

## Decisions Made

- `Esc`'s two meanings are two branches, not one handler with a mode test: the prompt arm is reachable first, so `Esc` twice from the prompt cancels the edit and then clears the filter.
- `Enter` on an empty spec clears the filter rather than installing an empty spec, keeping `Empty()` meaningful and the zero-match branch unreachable in the unfiltered case.
- The marker is always the reconstructed query (`applyQuery` runs the same normalizer), never the raw buffer.
- The copy confirmation's contract is emission, not delivery — recorded in the field's comment, the binding's comment and the coverage block's manual row.
- The three new loud literals go through one `stateStyle` helper applying the accent after fitting; the `+N new` counter keeps 02-05's unstyled form and the gap is deferred.
- The prompt's blink chain is off, so the phase still has exactly two unconditional wake-ups and a monochrome frame still contains no ESC byte.
- A cut is fitted twice by design (`fitMarker` to the state budget, then `footerZones`' pinned algebra to the surviving remainder) — the test asserts the observable contract (`? help` and the counter survive; the marker's head is intact), not the intermediate width.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing critical functionality] The state zone's accent for the three literals this plan introduced**
- **Found during:** Task 2 and Task 3, reading the UI-SPEC's Color section
- **Issue:** The UI-SPEC reserves bold yellow (`render.SGRBoldYellow`) for the loud states and names the `filter:` marker, `searching...` and the copy confirmation among them; the task actions never mentioned the accent, and without it the three new states rendered unstyled.
- **Fix:** added `stateStyle` in `live.go` and routed the three literals through it, applying the accent after fitting so no cut can land inside an escape sequence and an empty string stays an unstyled blank (D-14).
- **Files modified:** `internal/tui/live.go`
- **Commit:** `c65d9b1`

**2. [Rule 3 - Blocking issue] `go mod tidy` pulled `bubbles/v2/textinput`'s transitive module**
- **Found during:** Task 2, first build after importing `textinput`
- **Issue:** `github.com/atotto/clipboard v0.1.4` was missing from `go.sum`, so the package would not build; the plan's threat register (T-02-SC) assumed no dependency change in this plan.
- **Fix:** `go mod tidy` (indirect requirement only; no direct dependency added, no version of an audited module changed).
- **Files modified:** `go.mod`, `go.sum`
- **Commit:** `3eb7ec0`

**3. [Rule 3 - Blocking issue] The follower double needed `SetQuery` and a hold gate**
- **Found during:** Task 2, `go vet`
- **Issue:** the `follower` interface gained `SetQuery`, so `*fakeFollower` no longer satisfied it and the test package would not compile; the search test also needed a way to park `ForceRefresh` to prove the traversal left the update goroutine.
- **Fix:** added `SetQuery`/`lastQuery` and the `hold` channel to the double in `live_test.go` (a file outside the plan's declared list).
- **Files modified:** `internal/tui/live_test.go`
- **Commit:** `3eb7ec0`

**4. [Rule 2 - Missing critical functionality] T-02-28's prompt-to-argv assertion**
- **Found during:** the pre-SUMMARY threat-register sweep
- **Issue:** T-02-28's mitigation names this plan asserting the end-to-end literal behaviour through the prompt path; the committed tests asserted the grammar half only, and `internal/git` cannot import `internal/tui`, so the two halves cannot share a test.
- **Fix:** added `TestPromptLiteralTraversal`: `ParseQuery` keeps `.`/`*`/`fix.*`/`café` verbatim and `git.SearchArgs` carries them as `--grep=` under `--fixed-strings`, never as a bare positional; the repository-level half stays `internal/git`'s `TestSearchRun`.
- **Files modified:** `internal/tui/filter_test.go`
- **Commit:** `fb0f47c`

**5. [Rule 3 - Blocking issue] The frame writer had to be split for a model-less fixture**
- **Found during:** Task 2, building the zero-match fixture
- **Issue:** `goldenFrame` coupled frame construction to the model, but the zero-match fixture needs the empty window installed in a specific order (query first, then the window) that the generic helper cannot express.
- **Fix:** extracted `goldenBytes(t, name, got, profile)` from `goldenFrame` and added `zeroMatchModel`; the existing fixtures call the same code path, so no fixture moved.
- **Files modified:** `internal/tui/golden_test.go`
- **Commit:** `3eb7ec0`

## Issues Encountered

- `TestFilterMarker`'s first assertion expected the 42-cell marker at 80 cells and failed against `filter:path:internal/log/dir/w...`. A temporary debug test proved `fitMarker` did not truncate (stateBudget 61 > 42) — `footerZones`' pinned 02-04 algebra cuts the state into the widest surviving ladder's remainder. Resolution: assert the marker's head plus `? help` survival and the row's exact width, which is the plan's actual acceptance criterion; `footerZones` and its 02-04 tests were not touched.
- The zero-match fixture's first `-update` run wrote `no commits yet`: `zeroMatchModel` applied the query after `setWindow`, and `applyQuery` does not `syncBody`. Resolution: apply the query first, then install the empty window (the real arrival order).
- `TestCopyHash`'s first run reported "the emitted hash is h0000 (5 characters)": `withFollower` builds a `seqWindow`, whose synthetic commits have 5-character hashes. Resolution: added `copyModel(t)` on the real 40/7-character `goldenWindow()` plus a fixture sanity check, and switched the clearing test's helper to it.
- `go vet` and the race detector are clean; the full `go test ./...` run (including `./test/`, 65 s) is green after the follow-up commit.

## Known Stubs

None. The one UI-SPEC conformance gap found (the `+N new` counter's missing accent, which is 02-05's string) is out of this plan's scope and is recorded in `deferred-items.md` and the WINDOWS ledger; no hardcoded empty value, placeholder literal or unwired data source was introduced by this plan.

## Threat Flags

None. The plan's threat register is closed: T-02-27 (argv flag injection) rests on `internal/git`'s exclusive argv construction, T-02-28 (regex-shaped DoS) on `--fixed-strings` plus the new prompt-path assertion, T-02-29 (clipboard exfiltration) on `y` writing only the selected commit's hash, T-02-30 (hostile text reaching the frame) on the boundary normalizer plus marker-from-spec rendering, T-02-31 (per-keystroke traversal) on the `searching` guard, and T-02-SC on the textinput module already audited in 02-01. No new surface outside the register was introduced.

## Next Phase Readiness

- Phase 02's plan list is complete; every requirement the phase owns now has an executed plan behind it. The phase's remaining work is the verification pass in `02-VALIDATION.md`, whose manual-only rows (the real-pane readability sweep from 02-04 and the real-clipboard paste from this plan) are exactly the two claims automation cannot make.
- The headless surfaces are byte-identical: `efx-next log`, `--follow`, the exit contract and the JSON/NDJSON schemas were not touched by this plan, and `go test ./test/` confirms it.
- Every key the UI-SPEC reserves is now either wired or explicitly mode-scoped (`Enter` lives in the prompt table), so the `?` overlay's groups and the footer ladder need no further change.

## Self-Check: PASSED
