---
phase: 02-live-log-view
verified: 2026-09-13T19:51:59Z
status: human_needed
score: 33/33 must-haves verified
covered_files:
  - .planning/REQUIREMENTS.md
  - .planning/ROADMAP.md
  - .planning/WINDOWS.md
  - .planning/phases/02-live-log-view/02-01-PLAN.md
  - .planning/phases/02-live-log-view/02-01-SUMMARY.md
  - .planning/phases/02-live-log-view/02-02-PLAN.md
  - .planning/phases/02-live-log-view/02-02-SUMMARY.md
  - .planning/phases/02-live-log-view/02-03-PLAN.md
  - .planning/phases/02-live-log-view/02-03-SUMMARY.md
  - .planning/phases/02-live-log-view/02-04-PLAN.md
  - .planning/phases/02-live-log-view/02-04-SUMMARY.md
  - .planning/phases/02-live-log-view/02-05-PLAN.md
  - .planning/phases/02-live-log-view/02-05-SUMMARY.md
  - .planning/phases/02-live-log-view/02-06-PLAN.md
  - .planning/phases/02-live-log-view/02-06-SUMMARY.md
  - .planning/phases/02-live-log-view/02-CONTEXT.md
  - .planning/phases/02-live-log-view/02-RESEARCH.md
  - .planning/phases/02-live-log-view/02-REVIEW.md
  - .planning/phases/02-live-log-view/02-REVIEW-FIX.md
  - .planning/phases/02-live-log-view/02-UI-SPEC.md
  - .planning/phases/02-live-log-view/02-VALIDATION.md
  - .planning/phases/02-live-log-view/deferred-items.md
  - .planning/quick/260913-u1i-fix-log-08-freeze-gap-in-phase-2-a-commi/260913-u1i-PLAN.md
  - .planning/quick/260913-u1i-fix-log-08-freeze-gap-in-phase-2-a-commi/260913-u1i-SUMMARY.md
  - cmd/efx-next/main.go
  - go.mod
  - go.sum
  - internal/follow/follow.go
  - internal/follow/follow_test.go
  - internal/git/search.go
  - internal/git/search_test.go
  - internal/log/parse.go
  - internal/log/parse_test.go
  - internal/render/text.go
  - internal/render/text_test.go
  - internal/tui/filter.go
  - internal/tui/filter_test.go
  - internal/tui/golden_test.go
  - internal/tui/gutter.go
  - internal/tui/gutter_test.go
  - internal/tui/keys.go
  - internal/tui/layout.go
  - internal/tui/layout_test.go
  - internal/tui/live.go
  - internal/tui/live_test.go
  - internal/tui/model.go
  - internal/tui/model_test.go
  - internal/tui/row.go
  - internal/tui/row_test.go
  - internal/tui/view.go
  - internal/tui/view_test.go
  - internal/tui/testdata/compact-30x10.golden
  - internal/tui/testdata/compact-44x20.golden
  - internal/tui/testdata/full-45x24.golden
  - internal/tui/testdata/guard-10x2.golden
  - internal/tui/testdata/guard-20x3.golden
  - internal/tui/testdata/live-log-24x4.golden
  - internal/tui/testdata/live-log-80x24.golden
  - internal/tui/testdata/search-zero-matches.golden
  - test/tui_pty_test.go
covered_digest: "v1:sha256:4b4451872680e597c35d3549dfd1bd881628e12edf4604739dcbe477b7e4c49e"
behavior_unverified: 0
overrides_applied: 0
flagged_prohibitions: 45 # plan prohibition statements across six plans (21 distinct families), all judgment-tier; non-authoritative LLM-judge verdicts below — human review recommended. Family 21's prior violation is now closed by deterministic band-identity evidence (quick 260913-u1i).
re_verification:
  previous_status: gaps_found
  previous_score: 33/34 # as recorded; its truth table listed 33 consolidated must-haves (32 verified, 1 failed) — see the accounting note in the Re-verification Summary
  gaps_closed:
    - "SC4/LOG-08 — once the user has scrolled away, a refresh that prepends commits changes nothing on screen, and the footer shows `+N new`"
  gaps_remaining: []
  regressions: []
human_verification:
  - test: "OSC 52 paste in a real terminal"
    expected: "in a herdr pane, select a commit and press `y`, then paste into an editor: the full 40-character hash lands on the clipboard and the frame shows `copied <7-char short hash>`"
    why_human: "delivery is environment-dependent (tmux/terminal clipboard policies) and cannot be asserted from inside the process; the automated test verifies the emitted sequence only"
  - test: "Real-pane layout and readability at 80 / 45 / 30 / 24x4 columns"
    expected: "tiers switch where the UI-SPEC says, the gutter stays pinned while the body pans, the footer never wraps, compact rows stay readable, and the guard message appears below the floor"
    why_human: "golden frames cover the arithmetic, not readability in a real pane (the harvested `<human-check>` from 02-04-PLAN Task 3; WINDOWS #3)"
---

# Phase 02: Live Log View Verification Report

**Phase Goal:** A user in a narrow pane can read, navigate, and search the repository's live commit history without ever relaunching the tool.
**Verified:** 2026-09-13T19:51:59Z
**Status:** human_needed
**Re-verification:** Yes — after gap closure (quick task `260913-u1i`, commits `3397aa0` RED and `1785547` GREEN, on top of the review fixes `cffd098`/`ecc43fb`/`e1fc8e6`)

## Re-verification Summary

**Previous finding:** `gaps_found`, recorded as 33/34 — SC4/LOG-08's freeze clause FAILED. At a frozen offset, a prepending refresh kept `vp.YOffset()` numerically while the rendered band slid down by the prepend count: the commit the reader was on moved under them. The previous report's overlay probe showed the band's top row going from `h0003` to `h0001` at offset 3 with a 2-commit prepend.

**Accounting note:** the previous report's frontmatter said 33/34 but its truth table listed 33 consolidated must-haves (32 verified, 1 failed). This report verifies that same 33-row must-have set — no row was dropped or merged — and scores it 33/33, all verified. The 33 rows consolidate the six plans' 66 `must_haves.truths` and the five roadmap success criteria exactly as the previous report did; the scope is unchanged.

**What changed since:** `internal/tui/model.go` `setWindow` now captures `prevOffset := m.vp.YOffset()` beside `prev` (:501) and, after `syncBody` and before `followCursor`, applies `m.vp.SetYOffset(prevOffset + m.rows.rowForCommit(arrived))` when `arrived > 0 && !atTop(prevOffset)` and the shift is positive (:562-566). The shift is the row index of the first previously-loaded commit, not the commit count, so a prepended merge commit's raccord lines are counted. `internal/tui/live_test.go` `TestFrozen` was rewritten around rendered-band byte-identity: it captures `before := m.body()`, applies the arrival inline, and requires `slices.Equal(before, m.body())` in addition to the offset arithmetic (3→5; raccord case 3→6), the anchor, the cursor and `+2 new` (:137-224). Only these two non-doc files changed since the previous verification (`git diff --stat 2704a06..HEAD`).

**Falsifiability — the numeric-proxy blind spot is genuinely closed.** The verifier re-ran the instrument class that found the defect, as an overlay-injected test (no repository file touched):

- **Fixed code:** a 7-scenario overlay probe (`TestVerifyLog08BandFreeze` + `TestVerifyLog08BoundedWindow`) PASSES — the reported scenario (80x6, offset 3, 2-commit prepend), a cursor mid-band, a prepend with two raccord rows, a deep offset (15) with a raccord inside the prepend group, the re-extraction answering window (no double-compensation), follow-at-top, and a bounded window whose bottom commits fall off. In every arrival scenario the band check is asserted first and the band is byte-identical.
- **Pre-fix code:** with `model.go` overlaid back to `1785547^` (same overlay, no repo file touched), the repo's own `TestFrozen` FAILS (offset = 3, want 5; successive = 3, want 6; raccord = 3, want 6) and the independent probe FAILS on the **band assertion itself** (not a numeric proxy) in 6 scenarios: `LOG-08 VIOLATED (...)`: the frozen band moved across the arrival`. A test that would still pass with the fix reverted does not exist here — the committed test and the independent instrument both go red on the pre-fix model and green on the fixed one.
- RED before GREEN is also recorded in history: `3397aa0` (test, failing) precedes `1785547` (fix).

**Mode note (discrepancy surfaced, not resolved here):** `ROADMAP.md` marks Phase 2 `Mode: mvp`, but the phase goal is not in User Story form — `gsd_run query user-story.validate` returns `valid: false` for the goal. The MVP-mode UAT framing therefore cannot apply; the standard goal-backward contract (roadmap SC1-SC5, 33 consolidated must-haves) is used. If MVP semantics are intended for this phase, run `/gsd mvp-phase 2` to reformat the goal.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | SC1 — `efx-next` with no subcommand, in a git repo, on a terminal enters the Log view on the AltScreen and the first frame is never blank (loading row, then commit rows); the follower is started from `Init()` and never before `Program.Run()` | ✓ VERIFIED | `cmd/efx-next/main.go:45` routes the bare invocation to `runTUI` (:60); AltScreen set on `tea.View` (view.go:85-89); PTY session waits for `ESC[?1049h` and renders the footer (`test/tui_pty_test.go:89-100`); `TestGoldenFrames` (80x24/24x4 populated frames); `TestWindowMsgReceipt` (commits reach the frame); `Init()` at model.go:369 starts the follower |
| 2 | CLI refusals verbatim: non-TTY stdout → `efx-next: the interactive view needs a terminal; use efx-next log or efx-next log --json`, exit 1, before discovery; outside a repo → `efx-next: not a git repository`, exit 1 | ✓ VERIFIED | Live re-run of the rebuilt binary (stdout piped): exact copy, exit 1; live `log` outside a repo: exact copy, exit 1. `TestTUINonTTYRefusal` covers both "inside a repository" and "guard precedes discovery" |
| 3 | ROBUST-01 — exit contract nil→0 / `tea.ErrInterrupted`→0 / `tea.ErrProgramPanic`→1 matched first / other→1 + stderr; `tea.WithoutCatchPanics` never set; q and a real SIGINT both leave the alt screen | ✓ VERIFIED | `TestTUIExitMapping`; `TestTerminalRestore` (q exit 0, SIGINT exit 0, alt-screen enter+leave in the typescript); grep: `WithoutCatchPanics` appears only in a comment (model.go:1322) |
| 4 | SC3 — frame totality: `W<24 \|\| H<4` renders only the guard (`need 24x4`, dim `current WxH` with ASCII `x`), the log returns on resize with no key press, W=0/H=0 is a correct frame; backstop goldens at 20x3 and 10x2 | ✓ VERIFIED | `TestGuardView`, `TestTUIGuardAtZeroSize`, `TestGoldenFrames` over `guard-20x3.golden`/`guard-10x2.golden`; guard branch is first in `render()` (view.go:96-102); both guard fixtures survive the fix unmodified |
| 5 | `render()` is clock-free and byte-stable when nothing visible changed | ✓ VERIFIED | `TestTUIByteStableRender` (guard/empty/populated/two-models subtests); `TestRefreshLabels` "unchanged tick leaves the frame byte-identical" + 0 extractions |
| 6 | Empty window renders `no commits yet` + dim body copy with footer intact; unborn HEAD is that state, not an error | ✓ VERIFIED | `TestWindowMsgReceipt` "zero commits is a state, not an error"; `TestTUIByteStableRender` empty subtest; unborn subtest of `TestHeadJump` |
| 7 | SC1 — `?` opens/closes the help overlay (`?`/Esc/q) and `q`/ctrl+c quit from every mode with the terminal restored | ✓ VERIFIED | `TestHelpMode`, `TestHelpOverlayColumns`, `TestQuit`; the CR-02 fix backs the overlay with `helpVp` (view.go:150-153) so it fits/scolls at 24x4 |
| 8 | 02-02 — search argv: `--grep=<text>` / `--author=<text>` / `-- <path>` forms only, `--fixed-strings` on every pattern (grep and author), flag-shaped values inert | ✓ VERIFIED | `TestSearchArgs` (element-by-element incl. forbidden forms), `TestSearchLiteralSemantics` |
| 9 | 02-02 — a zero-match traversal is not an error (empty slice, nil) | ✓ VERIFIED | `TestSearchNonexistentPathIsNotAnError`, `TestZeroMatch`, `TestEmptyFilterResultIsNotAnError` |
| 10 | 02-02 — `follow.Options` gains Query/Limit additively under one mutex; `ForceRefresh` bypasses the fingerprint gate; emits serialized | ✓ VERIFIED | `TestForceRefreshBypassesGate`, `TestForceRefreshConcurrentWithRun`, `TestSetLimitChangesBudget`, `TestNoEmitWhenUnchanged`; targeted `-race` runs green |
| 11 | 02-02 — graph alphabet accepts `-`/`.`; a subject containing the field separator is re-joined end-anchored | ✓ VERIFIED | `TestParseWindowGraphPrefixAlphabet`, `TestParseWindowSubjectContainingFieldSep`, `TestParseWindowSubjectFieldSep`, `TestGraphPrefixWideOctopus` |
| 12 | SC2 — cursor lands on commits only; raccord rows dim and never selectable; j/k hop raccords; page/half-page move by visible commit count | ✓ VERIFIED | `TestRowMapping`, `TestCursorSteps`, `TestMoveCursor`, `TestPageMovesByCommitCount`, `TestPageSize`, `TestMarkerFollowsCursor` (CR-01 fix) |
| 13 | SC2 — `g`/`G`/`H` + `HEAD not loaded - r refreshes` when HEAD is outside the loaded region | ✓ VERIFIED | `TestHeadJump` (incl. unborn), `TestJumpToNew` |
| 14 | LOG-03 — cursor at the last loaded commit requests exactly one load; `loading...` + spinner in flight; root ends loading (`end of history`) and refuses further loads; a taller pane refills with no key press | ✓ VERIFIED | `TestLoadInFlight`, `TestAutoLoadAtBottom`, `TestRootReached`, `TestStatusRow`, `TestResizeRefill`, `TestNeedsFilling`, `TestSpinner` |
| 15 | 02-03 — region only grows (`skip` stays 0, budget monotonic, prepends raise it); cursor anchored by commit hash with clamped fallback | ✓ VERIFIED | `TestPrepended`, `TestPrependGrowth`, `TestGrownForPrepends`, `TestInitialBudget`, `TestGrownBudget`, `TestReanchor`, `TestCursorAnchor` |
| 16 | 02-03 — every vertical motion sets `YOffset` itself; no movement key reaches `viewport.Update` | ✓ VERIFIED | one-owner `updateKey` switch (code read); non-test `SetYOffset` call sites are the frozen-arrival compensation (model.go:564), `followCursor` (model.go:828/830) and the help-viewport reset (:773) only |
| 17 | SC3/LOG-05 — panning moves the body only: the marker and graph stay pinned in the viewport's left gutter; gutter width constant `1+min(maxGraphTextWidth, W-1-4)` | ✓ VERIFIED | `TestGutterPinned`, `TestGutterRaccordPinning`, `TestGutterWidth` |
| 18 | LOG-05 — `l`/`right` +4 clamp at max, `h`/`left` -4 clamp 0, `0` resets; the padded tail is reachable at max pan | ✓ VERIFIED | `TestPanKeys`, `TestPanReachability`, `TestPadContent` (pad = gutter width closes the viewport `maxXOffset` defect) |
| 19 | LOG-06 — footer `[<]N/M[>]`: `<` only when paned, `>` only when content remains, blanks otherwise; M derived from the same padded width the viewport uses | ✓ VERIFIED | `TestPanCounter`, `TestFooterZones`; `counterZone` (view.go:219-230) |
| 20 | LOG-07 — footer is exactly one unwrapped row at every supported width; the ladder drops j/k → y copy → / search; `? help` and the counter are never dropped; the state zone truncates first | ✓ VERIFIED | `TestFooterFits`, `TestHintLadder`, `TestFooterZones`; `footerZones` totality cut (view.go:256-305) |
| 21 | SC3/LOG-07 — tiers: W≥45 renders the full field set, 24≤W<45 compact hash+subject; no word-wrap, no empty row, frame exactly H rows; backstop goldens 24x4/30x10/44x20 (+full-45x24) | ✓ VERIFIED | `TestTierBoundary`, `TestTierRows`, `TestPaneRows`, `TestGoldenTierFrames`; eight committed `.golden` fixtures, all byte-unregenerated by the fix |
| 22 | SC4 — at the top, an arriving commit rides the view: offset stays 0, the cursor keeps *its* commit (the marker drifts to the new head row), no counter appears | ✓ VERIFIED | `TestFollowTop` "an arrival at the top rides the view" — asserts the visible first row carries `new0`; the overlay probe re-confirms the ride and that no compensation fires at the top |
| 23 | **SC4/LOG-08 — once the user has scrolled away, a refresh that prepends commits changes nothing on screen, and the footer shows `+N new`** | ✓ VERIFIED | `setWindow` advances the frozen offset by the prepended rows: `prevOffset` captured before adoption (model.go:501), `m.vp.SetYOffset(prevOffset + m.rows.rowForCommit(arrived))` after `syncBody`, before `followCursor` (:562-566), row-based so raccords count. `TestFrozen` requires rendered-band byte-identity (`slices.Equal(m.body())`) on top of the offset arithmetic (3→5), the anchor/cursor on `h0003` and `+2 new` (live_test.go:137-170); a raccord subtest pins rows-not-commits (3→6); successive arrivals pin 5→6. Verifier overlay probe: 7 scenarios PASS fixed; against the pre-fix model 6 FAIL on the band assertion itself (`LOG-08 VIOLATED … the frozen band moved across the arrival`) and the committed `TestFrozen` also fails |
| 24 | LOG-08 — counter arithmetic: counts leading commits exactly once, accumulates per arrival, non-zero count implies non-zero offset, cleared only by returning to the top (any route) | ✓ VERIFIED | `TestNewCount`, `TestFrozen` "successive arrivals accumulate" / "a pure ref change adds nothing" (the ref-only arrival keeps its offset too), `TestClearCounter` (key sweep incl. `g`, `j`, `G`, `0`) |
| 25 | LOG-08 — `g` is the single action back to the newest commits: cursor to top, offset 0, counter and footer state cleared | ✓ VERIFIED | `TestJumpToNew` (asserts the first row is `new0` and the counter is absent) |
| 26 | 02-05 — a filtered view follows/freezes by the same rule; the counter counts newly *matching* commits | ✓ VERIFIED | the path is query-independent (`setWindow`/`observeArrival` read only the pre-arrival offset and `prepended`; the arriving window is itself the filtered traversal), so the now-verified row 23 compensation is the same shared path (`TestQuerySelectsTraversal`, `TestStaleQueryRefreshesOnTheNextTick`, `TestQueryAppliedMidRefreshIsNotLost`); no dedicated filtered-freeze test exists |
| 27 | LOG-09 — a 60 s label-only ticker recomputes ages from loaded data, mutates only on visible change, never forks git and never gates a refresh; clock threaded, render clock-free; >30 days absolute `(YYYY-MM-DD)`, unparseable `(?)` | ✓ VERIFIED | `TestRefreshLabels` (byte-identity + spy 0 + "a minute later changes a visible label"), `TestLabelTick`, `TestAgeLabel`, `TestRelativeAuthorDate` (headless ladder untouched) |
| 28 | 02-05 — watcher death (bold red) and reduced coverage (dim) banners in their width-keyed forms; history stays navigable; clears only on evidence; `r` is the universal escape hatch (healthy: forced re-extract bypassing the gate, degraded: rebuild) and never changes filter/scope/anchor | ✓ VERIFIED | `TestDegraded` (5 subtests incl. hostile error never in frame), `TestReducedCoverage` (3), `TestBannerWidth`, `TestRetryRebuild` (2), `TestForceRefreshBypassesGate` |
| 29 | SC5/LOG-10 — `/` runs the query on Enter only (one traversal, no as-you-type); the grammar `subject \| author:<t> \| path:<t>` composes; sanitized at the prompt boundary; values are literal, not regex | ✓ VERIFIED | `TestPrompt`, `TestParseQuery`, `TestSearchInFlight`, `TestSearchPathAndAuthorCompose`, `TestPromptLiteralTraversal`, `TestEscSemantics` |
| 30 | LOG-10 — the filter is a live lens: `filter:<query>` marker from the reconstructed spec, every refresh re-runs it, Esc clears back to the unfiltered live log | ✓ VERIFIED | `TestFilterMarker`, `TestFitMarker`, `TestEscSemantics`, `TestQueryAppliedMidRefreshIsNotLost` (WR-01 fix: sticky stale flag) |
| 31 | 02-06 — zero-match state: `no commits match this filter` + dim `Esc clears the filter`, marker stays, quitting is normal; never confused with the unfiltered empty state | ✓ VERIFIED | `TestZeroMatch`, `TestGoldenZeroMatch` over `search-zero-matches.golden`, `TestEmptyFilterResultIsNotAnError` |
| 32 | 02-06 — `searching...` with the ASCII spinner while in flight; the chain is not re-armed once the search landed | ✓ VERIFIED | `TestSearchInFlight`, `TestSpinner` |
| 33 | SC5/LOG-11 — `y` copies the selected commit's full hash through `tea.SetClipboard` with `copied <7-char>` confirmation, cleared by the next keypress or state change and never by a timer; inert without a selection | ✓ VERIFIED | `model.go:1081` `tea.SetClipboard(c.Hash)`; `TestCopyHash` (emitted cmd compared to the expected `tea.SetClipboard`), `TestCopyCleared`. Real-clipboard paste is the manual item below |

**Score:** 33/33 truths verified (0 present, behavior-unverified; 0 overrides)

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `go.mod` / `go.sum` | The four pinned direct modules; no Phase 3+ module | ✓ VERIFIED | bubbletea v2.0.9, bubbles v2.2.1, lipgloss v2.0.5, x/ansi v0.11.7, fsnotify, x/term; no glamour/chroma/goldmark/yaml/gocloc/go-git. `atotto/clipboard v0.1.4` is indirect via bubbles/textinput (recorded WINDOWS #8) |
| `cmd/efx-next/main.go` | Bare invocation → `runTUI`; terminal probe before discovery; two-valued exit; `runLog`/`runFollow` untouched | ✓ VERIFIED | :45 default branch, :76/:138 single `ProfileFrom(os.Stdout)` probe, exit mapping; live spot checks below |
| `internal/tui/model.go` | The model: Init/Update/Close, `Program.Send` seam, ticker, rebuild, receipt, and the frozen-arrival scroll compensation | ✓ VERIFIED | 1353 lines read; epoch-guarded messages; `prevOffset` + `rowForCommit(arrived)` compensation at :562-566, before `followCursor`; overlay probe pins the band |
| `internal/tui/view.go` | Guard-first frame assembly, banner row, body, status row, footer; AltScreen; MouseMode zero | ✓ VERIFIED | Comment + zero value at :83-88; every string a UI-SPEC literal |
| `internal/tui/keys.go` | One binding source for the ladder and overlay | ✓ VERIFIED | Used by `hintLadder()` and `FullHelp()` |
| `internal/tui/row.go` | row/rowSet model, O(1) both-directions mapping | ✓ VERIFIED | `TestRowMapping`, `TestRowSetEmpty`, `TestBuildRows`; `rowForCommit(arrived)` is the compensation's row-shift source |
| `internal/tui/layout.go` | Sizing, fill decision + cap, prepend growth, identity re-anchor | ✓ VERIFIED | `TestInitialBudget`, `TestGrownBudget`, `TestGrownForPrepends`, `TestNeedsFilling`, `TestReanchor` |
| `internal/tui/gutter.go` | Constant-width gutter, marker cell, cap, padding | ✓ VERIFIED | `TestGutterWidth`, `TestGutterPinned`, `TestPadContent` |
| `internal/tui/live.go` | Freeze decision, `+N new`, label tick, banner precedence | ✓ VERIFIED | `observeArrival` still reads the pre-adoption offset and counts correctly (170 lines); the scroll companion now lives in `setWindow` (`model.go:562-566`) and consumes the same count |
| `internal/tui/filter.go` | Grammar, boundary sanitizer, spec→marker | ✓ VERIFIED | `TestParseQuery`, `TestFitMarker`, `TestPromptLiteralTraversal` |
| `internal/tui/golden_test.go` + `testdata/*.golden` | stdlib-only golden harness, 8 fixtures | ✓ VERIFIED | `TestGoldenFrames`, `TestGoldenTierFrames`, `TestGoldenZeroMatch`, `TestGoldenColourOverlay`; fixtures unmodified by the fix |
| `internal/render/text.go` | `AgeLabel` + exported SGR constants; `RelativeLabel` untouched | ✓ VERIFIED | `TestAgeLabel`, `TestRelativeAuthorDate` |
| `internal/git/search.go` | `SearchSpec`/`SearchArgs`/`Search`, read-only env | ✓ VERIFIED | `TestSearchArgs`, `TestSearchLiteralSemantics`, `TestSearchPathAndAuthorCompose` |
| `internal/follow/follow.go` | Mutex options snapshot, emit mutex, `SetLimit`, `ForceRefresh`, sticky stale flag | ✓ VERIFIED | `TestSetLimitChangesBudget`, `TestForceRefresh*`, `TestStaleQueryRefreshesOnTheNextTick` |
| `internal/log/parse.go` | Repaired graph alphabet, end-anchored separator rejoin | ✓ VERIFIED | `TestParseWindowGraphPrefixAlphabet`, `TestParseWindowSubjectContainingFieldSep` |
| `test/tui_pty_test.go` | Non-TTY refusal + real-PTY terminal restore (`/usr/bin/script`, never creack/pty) | ✓ VERIFIED | `TestTUINonTTYRefusal`, `TestTerminalRestore` |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `main.runTUI` | tui model | `tui.Run` + follower launched from `Init()` | ✓ WIRED | `Init` (model.go:369); no extraction is issued before `Program.Run()` |
| follow `EmitFunc` | `Program.Send(windowMsg)` | `m.send(windowMsg{gen, win})` (model.go:1271) | ✓ WIRED | epoch-guarded; superseded windows dropped (`TestWindowMsgReceipt`) |
| `internal/tui/view.go` | `internal/render` | styling reconstructed from sanitized `log.Commit` fields | ✓ WIRED | no git SGR forwarded; hostile-content tests |
| `main.runTUI` | `render.ProfileFrom(os.Stdout)` | single terminal probe | ✓ WIRED | :76 and :138 only |
| `defer f.Close()` | follower release on every exit path | `runTUI`/`Close` | ✓ WIRED | idempotent, epoch retired; `TestRetryRebuild` closes the dead follower first |
| `filter.go` | `git.SearchSpec` → `SearchArgs` | grammar's only product is a spec | ✓ WIRED | `TestQuerySelectsTraversal`; no bare positional |
| `follow extractWindow` | `git.Search` vs `git.Extract` | live lens re-runs the query per refresh | ✓ WIRED | `TestStaleQueryRefreshesOnTheNextTick` |
| `layout needsFilling` | `SetLimit` + `ForceRefresh` | off-goroutine call (`launchLoad`) | ✓ WIRED | `TestAutoLoadAtBottom`, `TestSetLimitChangesBudget` |
| `row.go rowOfCommit` | `viewport.SetYOffset` | cursor-derived offset in `followCursor` | ✓ WIRED | `TestCursorAnchor`; movement keys never forwarded |
| model window receipt | `log.Commit.Hash` anchor | `reanchor` on every window | ✓ WIRED | `TestReanchor`; the anchor survives and the frozen scroll position is now carried by `prevOffset` + `rowForCommit(arrived)` |
| `live` counter | window receipt | `prepended(prev, next)` | ✓ WIRED | arithmetic (`TestNewCount`, `TestFrozen`); the same prepend count's row form now drives the scroll compensation, so the counter and the freeze can no longer disagree |
| gutter width | row `graph` field | recomputed per rebuild | ✓ WIRED | `TestGutterWidth` |
| content padding | viewport `maxXOffset` | pad length == gutter width | ✓ WIRED | `TestPadContent`, `TestPanReachability` |
| counter M | the same padded longest width | `syncBody` derives both | ✓ WIRED | `TestPanCounter` |
| `AgeLabel` | row builder / ticker | one implementation | ✓ WIRED | `TestAgeLabel`, `TestRefreshLabels` |
| Enter | off-goroutine `ForceRefresh` | `searching` set before spawn | ✓ WIRED | `TestSearchInFlight` |
| `y` | `tea.SetClipboard(c.Hash)` | full hash + short confirmation | ✓ WIRED | `TestCopyHash` |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| `internal/tui/model.go` | body rows | `follow.Extract` → real `git log` window | Yes — live `log --limit 2` prints real commits; receipt tested | ✓ FLOWING |
| `internal/tui/model.go` | labels | `AuthorDate` → `AgeLabel` at receipt and on the tick | Yes — `TestRefreshLabels` moves a visible label | ✓ FLOWING |
| `internal/tui/model.go` | `newCount` | `prepended(prev, next)` leading hashes | Yes — probe showed `newCount=2` for a 2-commit prepend | ✓ FLOWING |
| `internal/tui/model.go` | `vp.YOffset` across a frozen prepend | `prevOffset` + `rowForCommit(arrived)` row shift | Yes — `TestFrozen` band byte-identity (3→5; raccord 3→6) and the overlay probe pin the same rows on screen for prepends, raccords, deep offsets and bounded windows whose bottom falls off | ✓ FLOWING |
| `internal/tui/gutter.go` | gutter width / pad | every loaded row's graph text | Yes — `TestPadContent`, `TestPanReachability` | ✓ FLOWING |
| `internal/tui/filter.go` | `filter:` marker | `SearchSpec.String()` reconstruction | Yes — `TestFilterMarker` round-trips | ✓ FLOWING |
| `internal/tui/model.go` | copy payload | `selectedCommit().Hash` | Yes — full 40-char hash in the emitted cmd | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Build + vet + full suite, one run | `go build ./...`; `go vet ./...`; `go test ./... -count=1` | BUILD=0, VET=0, TEST=0 — follow 13.1s, git 5.5s, log 0.6s, render 0.3s, tui 0.7s, watch 2.7s, test 66.7s | ✓ PASS |
| Frozen-arrival visible band, fixed code (adversarial probe, build overlay, no repo file touched) | `go test -overlay=/tmp/verify_overlay_probe.json ./internal/tui/ -run 'TestVerifyLog08' -count=1 -v` | 7 scenarios PASS (reported scenario, cursor mid-band, 2 raccord rows, deep offset 15 + raccord, answering window, at-top ride, bounded window); every arrival band byte-identical | ✓ PASS |
| Same probe, pre-fix model (falsifiability) | `go test -overlay=/tmp/verify_overlay_prefix.json ./internal/tui/ -run 'TestVerifyLog08' -count=1 -v` | 6 scenarios FAIL on the band assertion itself: `LOG-08 VIOLATED (…) the frozen band moved across the arrival` | ✓ PASS (probe is falsifiable) |
| Committed regression net, pre-fix model | `go test -overlay=/tmp/verify_overlay_prefix.json ./internal/tui/ -run 'TestFrozen' -count=1 -v` | FAIL: offset = 3 want 5 / 3 want 6 / 3 want 6; RED commit `3397aa0` predates GREEN `1785547` | ✓ PASS (test can see the defect) |
| Race detector on the tui package | `go test ./internal/tui/ -count=1 -race` | `ok` 1.5s, no DATA RACE | ✓ PASS |
| Post-review regression tests | `TestMarkerFollowsCursor`, `TestHelpMode`, `TestQueryAppliedMidRefreshIsNotLost`, `TestStaleQueryRefreshesOnTheNextTick` | all pass | ✓ PASS |
| Non-TTY refusal | rebuilt binary, stdout piped | exact copy, exit 1 | ✓ PASS |
| Non-repo refusal | `efx-next log` in `/tmp/not-a-repo-verify` | `efx-next: not a git repository`, exit 1 | ✓ PASS |
| One-shot headless surface intact | `efx-next log --limit 2` | two real commit rows | ✓ PASS |
| Golden fixtures present and unmodified | `ls internal/tui/testdata/*.golden`; `git diff --stat 2704a06..HEAD` | 8 files; only `model.go`/`live_test.go` changed since the previous verification | ✓ PASS |
| Test existence proof | `grep "^func Test" …` across 7 packages | all cited test names exist; suite green above | ✓ PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist in this repository and no PLAN declares a probe path — not applicable. The two probes used here are verifier-written build-overlay tests in `/tmp` (not committed, not part of the repository): `/tmp/verify_log08_probe_test.go` added through `/tmp/verify_overlay_probe.json`, and the same probe plus the pre-fix `model.go` through `/tmp/verify_overlay_prefix.json`.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| CLI-01 | 02-01 | Bare invocation → interactive TUI, Log view default, `?` help, manual refresh | ✓ SATISFIED | Rows 1, 2, 7; PTY + golden + refusal checks |
| LOG-03 | 02-03 | Scroll back through the full history beyond the initial window | ✓ SATISFIED | Row 14 (`needsFillRequest` gate, root latch, resize refill) |
| LOG-04 | 02-03 | Cursor navigation: steps, page/half-page, `g`/`G`, return-to-HEAD | ✓ SATISFIED | Rows 12, 13 |
| LOG-05 | 02-04 | Horizontal scroll of long lines; graph + selection pinned | ✓ SATISFIED | Rows 17, 18 |
| LOG-06 | 02-04 | Explicit truncation: edge markers + position counter | ✓ SATISFIED | Row 19 |
| LOG-07 | 02-04 | Narrow-pane tiers (45–80 / <45), hard 24x4 floor with guard | ✓ SATISFIED (manual readability pass still open — Human Verification) | Rows 4, 20, 21 |
| LOG-08 | 02-05, 02-06 | Arriving commits don't jump the view; `N new` counter; one-action jump | ✓ SATISFIED | Rows 22-26: the band byte-identity fix closes the freeze clause; counter arithmetic and `g` unchanged and re-verified |
| LOG-09 | 02-05 | Fresh relative timestamps without git events; absolute beyond a threshold | ✓ SATISFIED | Row 27 |
| LOG-10 | 02-02, 02-06 | Search/filter by message, author, path across all history, server-side to git | ✓ SATISFIED | Rows 8-11, 29-32 |
| LOG-11 | 02-06 | Copy selected hash without a mouse (OSC 52) with visible confirmation | ✓ SATISFIED (automated half; real-clipboard paste is manual) | Row 33 |
| ROBUST-01 | 02-01 | Terminal restored on quit and crash (SIGINT, panic) | ✓ SATISFIED | Row 3 |

No orphaned requirement IDs: all 11 appear in PLAN frontmatter (`02-01`: CLI-01, ROBUST-01; `02-02`: LOG-10; `02-03`: LOG-03, LOG-04; `02-04`: LOG-05, LOG-06, LOG-07; `02-05`: LOG-08, LOG-09; `02-06`: LOG-10, LOG-11). `ROADMAP.md` maps exactly these 11 to Phase 2. The LOG-08 gap-closure quick task declares `requirements: [LOG-08]` and does not widen scope.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| `internal/tui/model.go` | 562-566 | Former 🛑 BLOCKER — a frozen arrival never compensated the scroll offset for prepended rows. **Closed by quick 260913-u1i** (verified above, fixed and falsifiable) | Resolved | Roadmap SC4/LOG-08 now holds: the reader's band is byte-identical across a prepend |
| `internal/tui/live_test.go` | 137-224 | Former ⚠️ Warning — `TestFrozen` asserted offset/anchor proxies only. **Closed:** the freeze subtest now requires `slices.Equal(m.body())` and goes red against the pre-fix model | Resolved | The regression net can see this defect class |
| `internal/tui/view.go` | 118-125 | Guard frame is not width-clamped (`current 10x2` overflows a 10-cell pane) | ℹ️ Info — recorded deferral (WINDOWS ledger) | Tracked in `deferred-items.md`; not re-reported as a gap per the orchestrator's instruction |
| `internal/tui/live.go` | 120-131 | `+N new` counter not wrapped in the UI-SPEC accent | ℹ️ Info — recorded deferral (WINDOWS #10) | Tracked in `deferred-items.md`; one-line change, unpinned |
| `test/follow_integration_test.go`, `internal/watch/watch_test.go` | — | Two load-sensitive Phase-1 fsnotify deadline flakes; did not reproduce in this run (full suite green) | ℹ️ Info — recorded deferral | Tracked in `deferred-items.md`; unrelated to Phase 2 changes |

Debt-marker gate: **clean**. `grep -E "TBD|FIXME|XXX"` over every covered implementation file returns no matches (exit 1), and the "placeholder" hits in `model.go` are the textinput prompt labels, not stub markers. No stubs: every artifact in the table above has a production caller and a passing behavioral or golden test.

### Prohibitions Review (must-NOT checks)

**unverified-prohibition — human review recommended.** All 45 prohibition statements across the six plans are judgment-tier (`status: flagged-unverified`, no `verification:` field in any plan frontmatter) and were not resolved by a human in this run. The verdicts below are non-authoritative LLM-judge results backed by the greps/tests named. The one family that was deterministically **VIOLATED** in the previous verification (#21) is now deterministically **not violated**, by the band byte-identity evidence above.

| # | Prohibition family (plans) | Verdict | Evidence |
| --- | --- | --- | --- |
| 1 | No timer/ticker/sleep beyond the label ticker, spinner tick and prompt blink; no polling; chains end when idle | not violated | grep: no `time.NewTicker`/`time.Tick`/`time.AfterFunc` in non-test `internal/tui`/`internal/follow`; spinner arm returns nil when nothing is in flight |
| 2 | Read-only toward the repo and `.planning/`; `GIT_OPTIONAL_LOCKS=0` never omitted | not violated | no write paths in the TUI; single child env (Phase 1 `TestGitEnvAppendsReadOnlySuppressions`) |
| 3 | Shell out to system git only; no go-git; no shell anywhere | not violated | no go-git in go.mod/imports; `os/exec` only in `internal/git` |
| 4 | Mouse mode never enabled | not violated | `view.go:83-88` — zero value, comment only |
| 5 | No background painted over a row; `>` marker is the only selection signal | not violated | gutter marker only; no background style in row rendering |
| 6 | Commit lines never word-wrapped | not violated | viewport SoftWrap false; every frame row fits (`TestFooterFits`, `TestPaneRows`) |
| 7 | Panning only via viewport `LeftGutterFunc`/scroll; pan never moves graph, lanes or marker | not violated | `TestGutterPinned`, `TestGutterRaccordPinning` |
| 8 | `bubbles/list` and `bubbles/paginator` not adopted | not violated | no such imports |
| 9 | Headless surfaces (`log`, `--follow`, exit codes, JSON/NDJSON schemas) unchanged; 30-day rule TUI-only | not violated | live one-shot check; `TestRelativeAuthorDate`; `TestCLIContract` |
| 10 | No `%C(` placeholder; git-produced SGR never forwarded | not violated | grep; sanitizer at the parse boundary |
| 11 | Dependency surface: nothing beyond the four pinned modules may enter go.mod | deviation recorded | `atotto/clipboard v0.1.4` entered indirect via bubbles/textinput (WINDOWS #8); no direct new dependency, offline resolve intact — human ratification listed here |
| 12 | PTY tests use `/usr/bin/script`; `creack/pty` not adopted | not violated | `test/tui_pty_test.go:31` |
| 13 | Golden harness stdlib-only; `x/exp/golden` not added | not violated | stdlib comparisons; absent from go.mod |
| 14 | Search never a bare positional; no in-memory filtering; no per-keystroke traversal | not violated | `TestSearchArgs`; spec-only path; `TestSearchInFlight` |
| 15 | No in-memory paging; `skip` stays 0; `--skip` never passed | not violated | layout tests; Phase-1 argv tests |
| 16 | Raccords never selectable; movement keys never forwarded to viewport | not violated | row tests; one-owner key switch |
| 17 | Extraction size derived from pane height, never a fixed constant | not violated | `TestInitialBudget`, `TestResizeRefill` |
| 18 | Only the selected commit's hash to the clipboard; confirmation never timer-cleared | not violated | `model.go:1081`; `TestCopyCleared` |
| 19 | `r` never changes filter/scope/anchor; never synchronous in Update | not violated | `TestRetryRebuild`, `TestQueryAppliedMidRefreshIsNotLost` |
| 20 | Watcher death never exits; error text never in the frame | not violated | `TestDegraded` hostile-error assertions |
| 21 | New commits must never move a scrolled-away view; counter cleared only by reaching the top (02-05) | **not violated (deterministic)** | `TestFrozen` band byte-identity + raccord/accumulation arithmetics, and the overlay probe's 7 scenarios on the fixed code vs 6 band failures on the pre-fix model; the counter half holds (`TestClearCounter`) |

### Human Verification Required

These items remain open independently of the now-empty gaps list (recorded in `02-VALIDATION.md` and WINDOWS.md #3).

1. **OSC 52 paste in a real terminal**
   **Test:** in a herdr pane, select a commit and press `y`, then paste into an editor.
   **Expected:** the full 40-character hash lands on the clipboard and the frame shows `copied <7-char short hash>`.
   **Why human:** delivery is environment-dependent (tmux/terminal clipboard policies) and cannot be asserted from inside the process; the automated test verifies the emitted sequence only.

2. **Real-pane layout and readability at 80 / 45 / 30 / 24x4 columns**
   **Test:** open `efx-next` in herdr panes at those widths; pan the body; cross the 45-column tier boundary; shrink below 24x4.
   **Expected:** tiers switch where the UI-SPEC says, the gutter stays pinned while the body pans, the footer never wraps, compact rows stay readable, and the guard message appears below the floor.
   **Why human:** golden frames cover the arithmetic, not readability in a real pane (the harvested `<human-check>` from 02-04-PLAN Task 3; WINDOWS #3).

### Gaps Summary

No gaps remain. The single gap from the previous verification — SC4/LOG-08's freeze clause, "a commit arriving while the user reads older history moves the view" — is closed by quick task `260913-u1i`: `setWindow` now advances the frozen offset by `rowForCommit(arrived)` rows (the row form, so a prepended merge commit's raccords count), and the regression net now proves the promise by rendered-band byte-identity instead of the numeric proxies that stayed true while the band slid. The verifier reproduced the RED/GREEN split with an overlay-injected probe: the band assertion fails on the pre-fix model in 6 independent scenarios and passes in 7 on the fixed model, including the reported 80x6 scenario, raccord-carrying prepends, deep offsets and a bounded window whose bottom commits fall off. The three post-summary review fixes (CR-01/CR-02/WR-01) remain in the tree and their tests pass; the full repository suite, `go vet` and the `-race` run on `internal/tui` are green; the eight golden fixtures are unmodified. The four consciously deferred items (guard width clamp, counter accent, two Phase-1 fsnotify flakes) are recorded in `deferred-items.md`/`WINDOWS.md` and are not counted as gaps. Two manual UAT items (real clipboard paste, real-pane readability) remain for a human, which is why the phase status is `human_needed` rather than `passed`.

---

_Verified: 2026-09-13T19:51:59Z_
_Verifier: Claude (gsd-verifier)_
