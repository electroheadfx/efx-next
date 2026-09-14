---
phase: 02-live-log-view
verified: 2026-09-14T06:08:19Z
status: passed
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
  - .planning/phases/02-live-log-view/02-SECURITY.md
  - .planning/phases/02-live-log-view/02-UAT.md
  - .planning/phases/02-live-log-view/02-UI-REVIEW.md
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
  - test/cli_contract_test.go
  - test/hostile_test.go
  - test/tui_pty_test.go

covered_digest: "v1:sha256:73f05950bf498383a838181a4272ee76944057c541b091ed67c31aee61bcbb80"
behavior_unverified: 0
overrides_applied: 0
flagged_prohibitions: 45 # plan prohibition statements across six plans (21 distinct families), all unflagged/unenforced (`status: flagged-unverified`, no `verification:` tier in any plan). Non-authoritative LLM-judge verdicts in the Prohibitions Review below; per ADR-550 they are NOT absorbed into a `passed` verdict — human ratification is the checkpoint (Human Verification item 1).
re_verification:
  previous_status: human_needed
  previous_score: 33/33
  gaps_closed: [] # the previous report carried no gaps (the LOG-08 gap was closed by 260913-u1i before it)
  gaps_remaining: []
  regressions: [] # no implementation, plan, summary or fixture changed since bdccb9a — only four phase documents
  human_items_closed:
    - "OSC 52 paste in a real terminal — closed by 02-UAT.md test 1 (pass, 2026-09-14): the full 40-char HEAD hash b37fc3c09dc3978357e95337c7ae39084fafe3a2 pasted, frame showed `copied b37fc3c`"
    - "Real-pane layout and readability at 80 / 45 / 30 / 24x4 columns — closed by 02-UAT.md test 2 (pass, 2026-09-14)"

human_verification:

  - test: "Ratify the 45 flagged prohibition statements (21 families) listed in the Prohibitions Review"
    expected: "Each family's verdict is confirmed (or a violation is reported). All 45 carry `status: flagged-unverified` with no `verification:` tier, so no deterministic enforcement exists and the verdicts below are non-authoritative LLM-judge results."
    why_human: "ADR-550 routes untiered/flagged prohibitions to an explicit human resolution rather than silent absorption. The evidence is documented and reproducible, but ratification is a human act; 02-SECURITY.md covers the overlapping threat families (32 threats, 0 open) and does not itself ratify the must-NOT statements."
  - test: "Watch a live pane for one minute with no git activity, then scroll away and make a commit in another pane"
    expected: "The visible relative labels advance on their own (60 s), the `+N new` counter appears while scrolled away and `g` returns, and an idle pane produces no visible repaint churn"
    why_human: "LOG-09's real chain cannot be asserted in-process: `tea.Tick` sleeps for the interval, so every test drives synthetic `labelTickMsg` values. The plan declares this residual itself — 02-05-SUMMARY coverage D7 (`human_judgment: true`, status `unknown`) — and no UAT item closed it."
---

# Phase 02: Live Log View Verification Report

**Phase Goal:** A user in a narrow pane can read, navigate, and search the repository's live commit history without ever relaunching the tool.
**Verified:** 2026-09-14T06:08:19Z
**Status:** passed (human items resolved 2026-09-14 — see Human Verification Resolution)
**Re-verification:** Yes — initial re-derivation after the human UAT round (commits `b37fc3c` → `bf6f5e4`, docs only)

## Re-verification Summary

**Previous report (`bdccb9a`):** status `human_needed`, 33/33 must-haves, 45 flagged prohibitions, 0 gaps, 2 open human items. The orchestrator reported it `stale` because one covered input changed: `/gsd-validate-phase` rewrote `02-VALIDATION.md` (per-task map populated, `status: validated`, `nyquist_compliant: true`).

**Scope of change since the previous verification (`git diff --name-only bdccb9a..HEAD`):**

| File | Nature |
| --- | --- |
| `.planning/phases/02-live-log-view/02-VALIDATION.md` | rewritten by `/gsd-validate-phase` (18-task map, all rows green; Wave 0 cleared; both Manual-Only rows closed) |
| `.planning/phases/02-live-log-view/02-UAT.md` | created — the human UAT record (`status: complete`, 2/2 pass) |
| `.planning/phases/02-live-log-view/02-SECURITY.md` | created — `status: verified`, `threats_open: 0`, 32/32 threats closed, ASVS L1 |
| `.planning/phases/02-live-log-view/02-UI-REVIEW.md` | created — 18/24, 0 BLOCKERs, 10 WARNINGs |

`git diff --stat bdccb9a..HEAD -- ':(exclude).planning'` is **empty**: no implementation file, test, golden fixture, plan or summary changed between the previous verification and this one. Every truth row below is therefore re-derived on the same code revision the previous report verified, and this run's own test evidence (below) re-confirms it on that revision rather than inheriting it.

**What this run independently did (not inherited from the previous report):**

1. Read `internal/tui/model.go` `setWindow` (`:494-577`) and confirmed the frozen-arrival compensation is present and correct: `prevOffset := m.vp.YOffset()` read before window adoption (`:501`), `m.vp.SetYOffset(prevOffset + shift)` applied after `syncBody` and before `followCursor` (`:562-566`), shift = `m.rows.rowForCommit(arrived)` (rows, not commits).
2. Ran `go build ./...` (exit 0) and `go vet ./...` (exit 0).
3. Ran the full repository suite once: `go test ./... -count=1` — **all 7 packages green** (follow 13.642 s, git 5.664 s, log 0.448 s, render 0.578 s, tui 0.856 s, watch 2.607 s, test 66.513 s); the Phase-1 fsnotify flake did not reproduce.
4. Ran `go test ./internal/tui/... -race -count=1` — green (1.578 s, no DATA RACE).
5. Ran the six task-level verification batches from `02-VALIDATION.md` by name (not by grepping a full run): the guard/golden/gutter/pan/footer batch (80 subtests, green), the search/copy/prompt batch (61 subtests, green), the freeze/counter batch (`TestFrozen`, `TestFollowTop`, `TestNewCount`, `TestClearCounter`, `TestJumpToNew`, green), `internal/git` `TestSearch*` (green), `internal/follow -race` (green), `internal/log` and `internal/render` (green), and the PTY/refusal/hostile/contract batch in `test/` (green, subtests listed below).
6. Ran an **independent falsifiability check** of the LOG-08 regression net with `go test -overlay` (no repository file touched). Mutation A removes the compensation; mutation B compensates by commit count instead of rows. Both go red on the committed `TestFrozen` (details in Behavioral Spot-Checks). This is this run's own evidence that the regression net can still see the defect class that caused the previous gap.
7. Enumerated the tests in `internal/tui` (`go test -list '.*'`, 74 test functions) so every test name cited below is confirmed to exist rather than assumed.
8. Ran the decision-coverage gate: `decision_coverage {honored: 14, total: 14, not_honored: []}`.
9. Re-checked requirement coverage from PLAN frontmatter: `02-01` CLI-01/ROBUST-01, `02-02` LOG-10, `02-03` LOG-03/LOG-04, `02-04` LOG-05/LOG-06/LOG-07, `02-05` LOG-08/LOG-09, `02-06` LOG-10/LOG-11 = the 11 IDs `ROADMAP.md` maps to Phase 2, with no orphan.
10. Scanned every covered implementation file for debt markers (`TBD|FIXME|XXX`) — zero matches.

**Human items from the previous report — both CLOSED by `02-UAT.md`** (real human run, `updated: 2026-09-14T05:46:21Z`):

- OSC 52 round-trip: pasted `b37fc3c09dc3978357e95337c7ae39084fafe3a2` (matches `git rev-parse HEAD`), frame showed `copied b37fc3c`. The OSC-52-delivery uncertainty that made this item human is resolved for the user's real environment.
- Real-pane readability at 80 / 45 / 30 / 24x4: passed.

**Why the status is still `human_needed` rather than `passed`.** The goal itself is achieved and every must-have truth is verified below. What remains is not a gap: the six plans declare **45 prohibition statements** (`must_haves.prohibitions`, 21 families) and every one carries `status: flagged-unverified` with no `verification:` field — no wired deterministic enforcement exists, so each is fail-closed *flagged*, never green. Per ADR-550 D4 a flagged prohibition is a human-verification item and must not be silently absorbed into a `passed` verdict; the same rule makes an autonomous run report "complete with N flagged prohibitions". This run therefore reports `human_needed` with the flag prominent (`flagged_prohibitions: 45`) and one consolidated ratification item, plus the one plan-declared residual live-chain check (02-05 coverage D7) that no UAT item closed.

**Mode note (discrepancy surfaced, not resolved here).** `ROADMAP.md` marks Phase 2 `Mode: mvp`, but the phase goal is not in User Story form: `gsd_run query user-story.validate --story "<goal>"` returns `valid: false` (all three slot errors). Per the MVP-mode guard the goal is not verifiable against the User Flow Coverage contract, so the standard goal-backward contract (roadmap SC1–SC5, 33 consolidated must-haves) is used. If MVP semantics are intended for this phase, run `/gsd mvp-phase 2` to reformat the goal.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | SC1 — `efx-next` with no subcommand, in a git repo, on a terminal enters the Log view on the AltScreen and the first frame is never blank (loading row, then commit rows); the follower is started from `Init()` and never before `Program.Run()` | ✓ VERIFIED | `cmd/efx-next/main.go:45` routes the bare invocation to `runTUI` (:60); AltScreen set on every returned `tea.View` (`view.go:85-89`, comment + field read); PTY session waits for `ESC[?1049h` and renders the footer (`test/tui_pty_test.go`, `TestTerminalRestore` green); `TestGoldenFrames` (80x24/24x4 populated fixtures); `TestWindowMsgReceipt` green; `Init()` (`model.go:369-373`) starts the follower inside the event loop |
| 2 | CLI refusals verbatim: non-TTY stdout → `efx-next: the interactive view needs a terminal; use efx-next log or efx-next log --json`, exit 1, before discovery; outside a repo → `efx-next: not a git repository`, exit 1 | ✓ VERIFIED | code read: the terminal probe (`main.go:76-80`) precedes `git.Discover` (`:85`), so a redirected run is refused before any git fork; `TestTUINonTTYRefusal` (subtests "inside a repository", "guard precedes discovery") green |
| 3 | ROBUST-01 — exit contract nil→0 / `tea.ErrInterrupted`→0 / `tea.ErrProgramPanic`→1 matched first / other→1 + stderr; `tea.WithoutCatchPanics` never set; q and a real SIGINT both leave the alt screen | ✓ VERIFIED | `TestTUIExitMapping` green; `TestTerminalRestore` ("q restores the terminal", "SIGINT restores the terminal") green under a real PTY via `/usr/bin/script`; `ErrProgramPanic` matched before `ErrInterrupted` (`model.go:1345-1348`) |
| 4 | SC3 — frame totality: `W<24 \|\| H<4` renders only the guard (`need 24x4`, dim `current WxH` with ASCII `x`), the log returns on resize with no key press, W=0/H=0 is a correct frame; backstop goldens at 20x3 and 10x2 | ✓ VERIFIED | guard branch is first in `render()` (`view.go:96-102`); `TestGuardView`, `TestTUIGuardAtZeroSize` green; `guard-20x3.golden` and `guard-10x2.golden` present and byte-compared by `TestGoldenFrames`; no quit message is produced below the floor |
| 5 | `render()` is clock-free and byte-stable when nothing visible changed | ✓ VERIFIED | `TestTUIByteStableRender` (guard/empty/populated/two-models subtests) green; `TestRefreshLabels` "an unchanged tick leaves the frame byte-identical" green; `render()` reads no clock (`view.go:91-111`) |
| 6 | Empty window renders `no commits yet` + dim body copy with footer intact; unborn HEAD is that state, not an error | ✓ VERIFIED | `TestWindowMsgReceipt` "zero commits is a state, not an error"; `TestTUIByteStableRender` empty subtest; `TestHeadJump` unborn subtest; `TestGoldenFrames` covers the empty body |
| 7 | SC1 — `?` opens/closes the help overlay (`?`/Esc/q) and `q`/ctrl+c quit from every mode with the terminal restored | ✓ VERIFIED | `TestHelpMode`, `TestHelpOverlayColumns`, `TestQuit` green; the CR-02 fix backs the overlay with its own viewport (`view.go`, `helpVp`) so it fits at 24x4 |
| 8 | 02-02 — search argv: `--grep=<text>` / `--author=<text>` / `-- <path>` forms only, `--fixed-strings` on every pattern, flag-shaped values inert | ✓ VERIFIED | `git/search.go:82-95` (code read: `--fixed-strings` emitted only with a non-empty pattern, values always in `--flag=value` form, path via `--`); `TestSearchArgs` green; `TestPromptLiteralTraversal` green (prompt path) |
| 9 | 02-02 — a zero-match traversal is not an error (empty slice, nil) | ✓ VERIFIED | `TestSearchNonexistentPathIsNotAnError`, `TestZeroMatch`, `TestEmptyFilterResultIsNotAnError` green |
| 10 | 02-02 — `follow.Options` gains Query/Limit additively under one mutex; `ForceRefresh` bypasses the fingerprint gate; emits serialized | ✓ VERIFIED | `follow.go:46-57` (`Query *git.SearchSpec`, nil = unfiltered), `:250-316` (`SetLimit`, `SetQuery`, `ForceRefresh` with TryLock); `TestSetLimit|TestForceRefresh|TestQuerySelects|TestEmptyFilter` green under `-race` (6.054 s) |
| 11 | 02-02 — graph alphabet accepts `-`/`.`; a subject containing the field separator is re-joined end-anchored | ✓ VERIFIED | `TestGraphPrefix|TestParseWindow|TestSplitLine` green (`internal/log`, 0.146 s); sanitization at the parse boundary (`parse.go:100-124`) |
| 12 | SC2 — cursor lands on commits only; raccord rows dim and never selectable; j/k hop raccords; page/half-page move by visible commit count | ✓ VERIFIED | `TestRowMapping`, `TestCursorSteps`, `TestMoveCursor`, `TestPageMovesByCommitCount`, `TestPageSize`, `TestMarkerFollowsCursor` green |
| 13 | SC2 — `g`/`G`/`H` + `HEAD not loaded - r refreshes` when HEAD is outside the loaded region | ✓ VERIFIED | `keys.go:69-71` (`g` top, `G` last loaded, `H` HEAD); `TestHeadJump` (incl. unborn), `TestJumpToNew`, `TestStatusRow` green |
| 14 | LOG-03 — cursor at the last loaded commit requests exactly one load; `loading...` + spinner in flight; root ends loading (`end of history`) and refuses further loads; a taller pane refills with no key press | ✓ VERIFIED | `TestLoadInFlight`, `TestAutoLoadAtBottom`, `TestRootReached`, `TestStatusRow`, `TestResizeRefill`, `TestNeedsFilling`, `TestSpinner` green; `keys.go:64-67` (space/f/pgdn, b/pgup, ctrl+d/d, ctrl+u/u) |
| 15 | 02-03 — region only grows (`skip` stays 0, budget monotonic, prepends raise it); cursor anchored by commit hash with clamped fallback | ✓ VERIFIED | `TestPrepended`, `TestPrependGrowth`, `TestGrownForPrepends`, `TestInitialBudget`, `TestGrownBudget`, `TestReanchor`, `TestCursorAnchor` green; region grows via `requestLoad(m.budget)` (`model.go:573-576`) |
| 16 | 02-03 — every vertical motion sets `YOffset` itself; no movement key reaches `viewport.Update` | ✓ VERIFIED | non-test `SetYOffset` call sites are exactly four: the frozen-arrival compensation (`model.go:564`), `followCursor` (`:828`, `:830`) and the help-viewport reset (`:773`); `updateKey` returns early for every key it handles |
| 17 | SC3/LOG-05 — panning moves the body only: the marker and graph stay pinned in the viewport's left gutter; gutter width constant `1+min(maxGraphTextWidth, W-1-4)` | ✓ VERIFIED | `TestGutterPinned`, `TestGutterRaccordPinning`, `TestGutterWidth` green; `viewport.LeftGutterFunc` (`gutter.go:44,98`) is the only marker path |
| 18 | LOG-05 — `l`/`right` +4 clamp at max, `h`/`left` -4 clamp 0, `0` resets; the padded tail is reachable at max pan | ✓ VERIFIED | `TestPanKeys`, `TestPanReachability`, `TestPadContent` green; `keys.go:73-75`; pad length == gutter width (`gutter.go`) |
| 19 | LOG-06 — footer `[<]N/M[>]`: `<` only when paned, `>` only when content remains, blanks otherwise; M derived from the same padded width the viewport uses | ✓ VERIFIED | `TestPanCounter`, `TestFooterZones` green; counter zone right-aligns N to M's digit count so the field cannot shift mid-pan |
| 20 | LOG-07 — footer is exactly one unwrapped row at every supported width; the ladder drops j/k → y copy → / search; `? help` and the counter are never dropped; the state zone truncates first | ✓ VERIFIED | `TestFooterFits`, `TestHintLadder`, `TestFooterZones` green; the ladder is the declared one (`keys.go:117-124`), `footerZones` performs the totality cut |
| 21 | SC3/LOG-07 — tiers: W≥45 renders the full field set, 24≤W<45 compact hash+subject; no word-wrap, no empty row, frame exactly H rows; backstop goldens 24x4/30x10/44x20 (+full-45x24) | ✓ VERIFIED | `TestTierBoundary`, `TestTierRows`, `TestPaneRows`, `TestGoldenTierFrames` green; `tierFullWidth = 45` (`view.go:27`); eight `.golden` fixtures present and byte-unmodified |
| 22 | SC4 — at the top, an arriving commit rides the view: offset stays 0, the cursor keeps *its* commit (the marker drifts to the new head row), no counter appears | ✓ VERIFIED | `TestFollowTop` green — asserts offset 0, anchor `h0000`, cursor index 2, `newCount == 0`, no `+2 new` in the frame, and the newest commit in the first row; compensation is explicitly skipped at the top (`!atTop(prevOffset)`, `model.go:562`) |
| 23 | **SC4/LOG-08 — once the user has scrolled away, a refresh that prepends commits changes nothing on screen, and the footer shows `+N new`** | ✓ VERIFIED | code read: `prevOffset` captured before adoption (`model.go:501`), compensation `SetYOffset(prevOffset + shift)` with `shift = rowForCommit(arrived)` after `syncBody`, before `followCursor` (`:562-566`), row-based so raccord lines count. `TestFrozen` green and asserts rendered-band byte-identity (`slices.Equal(before, after)`, `live_test.go:158-162`) on top of offset arithmetic (3→5), anchor/cursor on `h0003` and `+2 new`; raccord subtest pins rows-not-commits (3→6); successive arrivals 5→6. **Independent falsifiability (this run, `-overlay`, no repo file touched):** removing the compensation fails 3 subtests (offset 3≠5, 3≠6, 3≠6); compensating by commit count fails the raccord subtest (5≠6) |
| 24 | LOG-08 — counter arithmetic: counts leading commits exactly once, accumulates per arrival, non-zero count implies non-zero offset, cleared only by returning to the top (any route) | ✓ VERIFIED | `TestNewCount`, `TestFrozen` "successive arrivals accumulate" / "a pure ref change adds nothing", `TestClearCounter` (key sweep `{k,k,k,g,j,G,0}`) green; `observeArrival` reads the pre-adoption offset and `prepended` (`live.go:81-85`); `followCursor` clears on every route to offset 0 |
| 25 | LOG-08 — `g` is the single action back to the newest commits: cursor to top, offset 0, counter and footer state cleared | ✓ VERIFIED | `TestJumpToNew` green (first row is the new head, counter absent) |
| 26 | 02-05 — a filtered view follows/freezes by the same rule; the counter counts newly *matching* commits | ✓ VERIFIED | the path is query-independent: `setWindow`/`observeArrival` read only the pre-arrival offset and `prepended`; the arriving window is itself the filtered traversal. `TestQuerySelectsTraversal`, `TestQueryAppliedMidRefreshIsNotLost` green. No dedicated filtered-freeze fixture exists (noted under Anti-Patterns as ℹ️ Info) |
| 27 | LOG-09 — a 60 s label-only ticker recomputes ages from loaded data, mutates only on visible change, never forks git and never gates a refresh; clock threaded, render clock-free; >30 days absolute `(YYYY-MM-DD)`, unparseable `(?)` | ✓ VERIFIED | `labelTickInterval = 60 * time.Second` (`live.go:29`), `refreshLabels` mutates only on change (`:49-64`); `TestRefreshLabels` (byte-identity + 0 extractions + "a changed label moves the frame"), `TestLabelTick` (command non-nil, re-arms on receipt, re-arms while a load is in flight), `TestAgeLabel`, `TestRelativeAuthorDate` green |
| 28 | 02-05 — watcher death (bold red) and reduced coverage (dim) banners in their width-keyed forms; history stays navigable; clears only on evidence; `r` is the universal escape hatch and never changes filter/scope/anchor | ✓ VERIFIED | `banner()` precedence + width keying (`live.go:152-166`), `bannerRow` red/dim (`view.go:131-138`), body rows still render (banner row subtracted); `TestDegraded`, `TestReducedCoverage`, `TestBannerWidth`, `TestRetryRebuild`, `TestForceRefreshBypassesGate` green |
| 29 | SC5/LOG-10 — `/` runs the query on Enter only (one traversal, no as-you-type); the grammar composes `subject \| author:<t> \| path:<t>`; sanitized at the prompt boundary; values are literal, not regex | ✓ VERIFIED | `TestPrompt`, `TestParseQuery` (18 table cases), `TestSearchInFlight`, `TestPromptLiteralTraversal`, `TestEscSemantics`, `TestFitMarker` green (61 subtests in this batch) |
| 30 | LOG-10 — the filter is a live lens: `filter:<query>` marker from the reconstructed spec, every refresh re-runs it, Esc clears back to the unfiltered live log | ✓ VERIFIED | `footerState` renders the marker from `filterMarker` (`live.go:126-127`); `TestFilterMarker`, `TestFitMarker`, `TestEscSemantics` green; the spec lives on the follower's options, so each refresh re-runs it |
| 31 | 02-06 — zero-match state: `no commits match this filter` + dim `Esc clears the filter`, marker stays, quitting is normal; never confused with the unfiltered empty state | ✓ VERIFIED | `TestZeroMatch`, `TestGoldenZeroMatch` over `search-zero-matches.golden` (24 rows, present) green; the branch is `len(rows)==0 && query != nil` |
| 32 | 02-06 — `searching...` with the ASCII spinner while in flight; the chain is not re-armed once the search landed | ✓ VERIFIED | `footerState` case 2 (`live.go:124-125`); `TestSearchInFlight`, `TestSpinner` green; `searching` is set on the update goroutine before the spawn |
| 33 | SC5/LOG-11 — `y` copies the selected commit's full hash through `tea.SetClipboard` with `copied <7-char>` confirmation, cleared by the next keypress or state change and never by a timer; inert without a selection | ✓ VERIFIED (real-clipboard half closed by UAT) | `copyHash` returns `tea.SetClipboard(c.Hash)` for the selected commit only (`model.go:1093-1099`, code read); `TestCopyHash` (emitted cmd compared to the expected `tea.SetClipboard`), `TestCopyCleared` (6 subtests) green. 02-UAT.md test 1: the full 40-char hash pasted in the user's real terminal |

**Score:** 33/33 truths verified (0 present-behavior-unverified; 0 overrides)

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `go.mod` / `go.sum` | The four pinned direct modules; no Phase 3+ module | ✓ VERIFIED | bubbletea v2.0.9, bubbles v2.2.1, lipgloss v2.0.5, x/ansi v0.11.7 (direct), fsnotify, x/term; no glamour/chroma/goldmark/yaml/gocloc/go-git. `atotto/clipboard v0.1.4` indirect via bubbles/textinput (recorded WINDOWS #8; prohibition family 11) |
| `cmd/efx-next/main.go` | Bare invocation → `runTUI`; terminal probe before discovery; two-valued exit; `runLog`/`runFollow` untouched | ✓ VERIFIED | `:45` default branch, `:76-80` single probe, `:85` discovery, exit mapping; read in full |
| `internal/tui/model.go` | The model: Init/Update/Close, `Program.Send` seam, ticker, rebuild, receipt, frozen-arrival scroll compensation | ✓ VERIFIED | Epoch-guarded messages (`:400-406`); compensation `:562-566`; `Run` `:347-363`; `Init` `:369-377`; `Close` `:379-389`; data flow from `log.Window` only |
| `internal/tui/view.go` | Guard-first frame assembly, banner row, body, status row, footer; AltScreen; MouseMode zero | ✓ VERIFIED | `render()` `:96-111`, guard `:100`, `guardFrame` `:118-125`, `View()` AltScreen `:85-89` with MouseMode left at its zero value |
| `internal/tui/keys.go` | One binding source for the ladder and overlay | ✓ VERIFIED | `:26-89` bindings; used by `ShortHelp`/`FullHelp` |
| `internal/tui/row.go` | row/rowSet model, O(1) both-directions mapping | ✓ VERIFIED | `buildRows` `:93-119` consumes only `log.Commit` fields (hash/subject/author/refs/graph prefix/raccords), all sanitized at parse; `rowForCommit` is the compensation's row-shift source |
| `internal/tui/layout.go` | Sizing, fill decision + cap, prepend growth, identity re-anchor | ✓ VERIFIED | `TestInitialBudget`, `TestGrownBudget`, `TestGrownForPrepends`, `TestNeedsFilling`, `TestReanchor` green |
| `internal/tui/gutter.go` | Constant-width gutter, marker cell, cap, padding | ✓ VERIFIED | `TestGutterWidth`, `TestGutterPinned`, `TestPadContent`, `TestGutterRaccordPinning` green |
| `internal/tui/live.go` | Freeze decision, `+N new`, label tick, banner precedence | ✓ VERIFIED | read in full (171 lines); `atTop` is the only freeze test; `footerState` precedence list; `stateStyle` accent after fitting |
| `internal/tui/filter.go` | Grammar, boundary sanitizer, spec→marker | ✓ VERIFIED | `TestParseQuery`, `TestFitMarker`, `TestPromptLiteralTraversal` green |
| `internal/tui/golden_test.go` + `testdata/*.golden` | stdlib-only golden harness, 8 fixtures | ✓ VERIFIED | all 8 fixtures on disk (sizes 23 B–1939 B); `TestGoldenFrames`, `TestGoldenTierFrames`, `TestGoldenZeroMatch`, `TestGoldenColourOverlay` green; `git diff bdccb9a..HEAD -- internal/tui/testdata/` empty |
| `internal/render/text.go` | `AgeLabel` + exported SGR constants; `RelativeLabel` untouched | ✓ VERIFIED | `TestAgeLabel`, `TestRelativeAuthorDate` green; the headless one-shot output is covered by `TestCLIContract` |
| `internal/git/search.go` | `SearchSpec`/`SearchArgs`/`Search`, read-only env | ✓ VERIFIED | `:82-95` argv builder read; `TestSearch*` green; `os/exec` appears only under `internal/git`; `GIT_OPTIONAL_LOCKS=0` in the child env |
| `internal/follow/follow.go` | Mutex options snapshot, emit mutex, `SetLimit`, `ForceRefresh`, sticky stale flag | ✓ VERIFIED | `:46-57`, `:250-316`, `:443-450` read; `-race` green |
| `internal/log/parse.go` | Repaired graph alphabet, end-anchored separator rejoin | ✓ VERIFIED | `TestParseWindow*`, `TestGraphPrefix*` green |
| `test/tui_pty_test.go` | Non-TTY refusal + real-PTY terminal restore (`/usr/bin/script`, never creack/pty) | ✓ VERIFIED | `TestTUINonTTYRefusal`, `TestTerminalRestore` green under PTY |

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `main.runTUI` | tui model | `tui.Run(ctx, watch.Roots{...}, follow.Options{Limit}, profile)` | ✓ WIRED | `main.go:107-113`; the model is constructed at `:347-348`; no extraction before `Program.Run()` |
| `Init()` | follow goroutine | `go m.startFollower()` inside `tea.Batch` | ✓ WIRED | `model.go:369-377`; epoch assigned before the goroutine's first emit |
| follow emit | `Program.Send(windowMsg)` | `m.send` assigned from `p.Send` before `p.Run()` | ✓ WIRED | `model.go:344-346`; the unbuffered channel forces refresh work off the event loop |
| `windowMsg` | rendered rows | `setWindow` → `buildRows` → `syncBody` → viewport | ✓ WIRED | `:400-406` receipt arm (epoch-checked, clears degraded + copy) → `:494-577`; `TestWindowMsgReceipt` green |
| `internal/tui/view.go` | `internal/render` | styling reconstructed from sanitized `log.Commit` fields | ✓ WIRED | no git SGR forwarded; `test/hostile_test.go` `TestHostileRepositoryContentStaysInert` (json / text color=never / color=always) green |
| `filter.go` | `git.SearchSpec` → `SearchArgs` | grammar's only product is a spec | ✓ WIRED | `TestPromptLiteralTraversal` green; no bare positional can be produced |
| `follow extractWindow` | `git.Search` vs `git.Extract` | live lens re-runs the query per refresh | ✓ WIRED | `follow.go:443-450` snapshot under the options mutex; `TestQuerySelects`, `TestEmptyFilter` green |
| `layout needsFilling` | `SetLimit` + `ForceRefresh` | off-goroutine call | ✓ WIRED | `requestLoad`/`launchLoad`; `TestAutoLoadAtBottom`, `TestSetLimit` green |
| `row.go rowOfCommit` | `viewport.SetYOffset` | cursor-derived offset in `followCursor` | ✓ WIRED | `model.go:822-830`; movement keys never forwarded to the viewport |
| model window receipt | `log.Commit.Hash` anchor | `reanchor` on every window | ✓ WIRED | `:541-546`; `TestReanchor`, `TestCursorAnchor` green |
| `live` counter | window receipt | `prepended(prev, next)` | ✓ WIRED | `live.go:81-85`; the same prepend count's row form drives the scroll compensation, so counter and freeze cannot disagree |
| gutter width | row `graph` field | recomputed per rebuild | ✓ WIRED | `TestGutterWidth` green |
| content padding | viewport `maxXOffset` | pad length == gutter width (repairs the bubbles defect) | ✓ WIRED | `TestPadContent`, `TestPanReachability` green |
| counter M | the same padded longest width | `syncBody` derives both | ✓ WIRED | `TestPanCounter` green |
| `AgeLabel` | row builder / ticker | one implementation in `internal/render` | ✓ WIRED | `TestAgeLabel`, `TestRefreshLabels` green |
| Enter | off-goroutine `ForceRefresh` | `searching` set before the spawn | ✓ WIRED | `TestSearchInFlight` green |
| `y` | `tea.SetClipboard(c.Hash)` | full hash + short confirmation | ✓ WIRED | `model.go:1093-1099`; `TestCopyHash` green; UAT test 1 confirmed end-to-end delivery |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| --- | --- | --- | --- | --- |
| `internal/tui/model.go` | body rows | `follow.Extract` → real `git log` window → `buildRows` | Yes — `TestWindowMsgReceipt` + `TestGoldenFrames` render real commit rows; `buildRows` reads only `log.Commit` fields | ✓ FLOWING |
| `internal/tui/model.go` | labels | `commit.AuthorDate` → `render.AgeLabel` at receipt, and on the tick from loaded data | Yes — `TestRefreshLabels` "a minute later changes a visible label" | ✓ FLOWING |
| `internal/tui/model.go` | `newCount` | `prepended(prev, next)` leading commits | Yes — `TestFrozen` shows 2 for a 2-commit prepend, accumulation 5→6 | ✓ FLOWING |
| `internal/tui/model.go` | `vp.YOffset` across a frozen prepend | `prevOffset + rowForCommit(arrived)` | Yes — `TestFrozen` band byte-identity (3→5; raccord 3→6); the overlay mutants collapse the band and the test goes red | ✓ FLOWING |
| `internal/tui/gutter.go` | gutter width / pad | every loaded row's graph text | Yes — `TestPadContent`, `TestPanReachability` | ✓ FLOWING |
| `internal/tui/filter.go` | `filter:` marker | `SearchSpec.String()` reconstruction (never the raw buffer) | Yes — `TestFilterMarker`, `TestFitMarker` | ✓ FLOWING |
| `internal/tui/model.go` | copy payload | `selectedCommit().Hash` (the real 40-char object name) | Yes — `TestCopyHash` compares the emitted command to `tea.SetClipboard(c.Hash)`; UAT pasted `b37fc3c0…` | ✓ FLOWING |
| `internal/tui/live.go` | banner text | fixed width-keyed literals selected by `m.width` | Yes — `TestBannerWidth` pins 24/34/35/40/41/80; the error value is stored, never rendered | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Build + vet | `go build ./...`; `go vet ./...` | exit 0, exit 0 | ✓ PASS |
| Full suite, one run (this run) | `go test ./... -count=1` | all 7 packages `ok` — follow 13.642 s, git 5.664 s, log 0.448 s, render 0.578 s, tui 0.856 s, watch 2.607 s, `test/` 66.513 s | ✓ PASS |
| Race detector | `go test ./internal/tui/... -race -count=1` | `ok` 1.578 s, no DATA RACE | ✓ PASS |
| Guard / golden / gutter / pan / footer batch | `go test ./internal/tui/ -run 'TestGuardView\|TestGoldenFrames\|TestGoldenTierFrames\|TestGoldenZeroMatch\|TestFooterFits\|TestGutterWidth\|TestPadContent\|TestPanReachability\|TestGutterRaccordPinning\|TestTierBoundary\|TestPanKeys\|TestPanCounter\|TestGutterPinned\|TestFooterZones\|TestHintLadder\|TestTruncateCells' -count=1 -v` | 80 subtests RUN, package `ok` | ✓ PASS |
| Search / copy / prompt batch | `go test ./internal/tui/ -run 'TestCopyHash\|TestCopyCleared\|TestPrompt\|TestParseQuery\|TestFitMarker\|TestPromptLiteralTraversal\|TestFilterMarker\|TestZeroMatch\|TestEscSemantics\|TestSearchInFlight' -count=1 -v` | 61 subtests RUN, package `ok` | ✓ PASS |
| LOG-08 freeze net | `go test ./internal/tui/ -run 'TestFrozen\|TestFollowTop\|TestNewCount\|TestClearCounter\|TestJumpToNew' -count=1` | `ok` 0.242 s | ✓ PASS |
| Follow seam under race | `go test ./internal/follow/ -run 'TestSetLimit\|TestForceRefresh\|TestQuerySelects\|TestEmptyFilter' -race -count=1` | `ok` 6.054 s | ✓ PASS |
| Search argv / graph parse / age rule | `go test ./internal/git/ -run TestSearch`; `./internal/log/ -run 'TestGraphPrefix\|TestParseWindow\|TestSplitLine'`; `./internal/render/ -run 'TestAgeLabel\|TestRelativeAuthorDate'` | `ok` 1.047 s / 0.146 s / 0.147 s | ✓ PASS |
| PTY, refusal, hostile content, CLI contract | `go test ./test/ -run 'TestTUINonTTYRefusal\|TestTerminalRestore\|TestHostileRepositoryContentStaysInert\|TestCLIContract' -count=1 -v` | `ok` 3.724 s — all listed subtests PASS | ✓ PASS |
| **Falsifiability — mutation A: compensation removed** (overlay, no repo file touched) | `go test -overlay=/tmp/verify02/overlay_removed.json ./internal/tui/ -run TestFrozen -count=1` | FAIL — 3 subtests: `offset = 3, want 5`; `= 3, want 6`; raccord `= 3, want 6` | ✓ PASS (net is falsifiable) |
| **Falsifiability — mutation B: compensate by commit count, not rows** | `go test -overlay=/tmp/verify02/overlay_count.json ./internal/tui/ -run TestFrozen -count=1` | FAIL — raccord subtest `offset = 5, want 6 (3 + the merge commit's row + its raccord row + the second commit)` | ✓ PASS (rows-vs-commits distinction is pinned) |
| Test existence proof | `go test ./internal/tui/ -list '.*'` | 74 test functions enumerated; every name cited above is present | ✓ PASS |
| Fixture presence | `ls -la internal/tui/testdata/` | 8 `.golden` files present | ✓ PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exist in this repository and no PLAN declares a probe path — not applicable. The falsifiability instruments used here are verifier-written **build overlays** in `/tmp` (`/tmp/verify02/model_removed.go`, `/tmp/verify02/model_count.go` + their `overlay_*.json`), applied with `go test -overlay`; no repository file was touched (`git status --porcelain` shows only the pre-existing untracked lock/state files).

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| CLI-01 | 02-01 | Bare invocation → interactive TUI, Log view default, `?` help, manual refresh key | ✓ SATISFIED | Rows 1, 2, 7; PTY + golden + refusal checks all green |
| LOG-03 | 02-03 | Scroll back through the full history beyond the initial window | ✓ SATISFIED | Row 14 (`needsFillRequest` gate, root latch, resize refill) |
| LOG-04 | 02-03 | Cursor navigation: steps, page/half-page, `g`/`G`, return-to-HEAD | ✓ SATISFIED | Rows 12, 13 |
| LOG-05 | 02-04 | Horizontal scroll of long lines; graph + selection pinned | ✓ SATISFIED | Rows 17, 18 |
| LOG-06 | 02-04 | Explicit truncation: edge markers + position counter | ✓ SATISFIED | Row 19 |
| LOG-07 | 02-04 | Narrow-pane tiers (45–80 / <45), hard 24x4 floor with guard | ✓ SATISFIED | Rows 4, 20, 21; real-pane readability confirmed by 02-UAT.md test 2 |
| LOG-08 | 02-05, 02-06 | Arriving commits don't jump the view; `N new` counter; one-action jump | ✓ SATISFIED | Rows 22–26 (the freeze clause verified with a passing band-identity test and falsified mutants) |
| LOG-09 | 02-05 | Fresh relative timestamps without git events; absolute beyond a threshold | ✓ SATISFIED (automated half; real 60 s chain in Human Verification item 2) | Row 27 |
| LOG-10 | 02-02, 02-06 | Search/filter by message, author, path across all history, server-side to git | ✓ SATISFIED | Rows 8–11, 29–32 |
| LOG-11 | 02-06 | Copy selected hash without a mouse (OSC 52) with visible confirmation | ✓ SATISFIED | Row 33; real-clipboard paste confirmed by 02-UAT.md test 1 |
| ROBUST-01 | 02-01 | Terminal restored on quit and crash (SIGINT, panic) | ✓ SATISFIED | Row 3, PTY-verified |

No orphaned requirement IDs: the union of PLAN `requirements:` frontmatter is exactly the 11 IDs `ROADMAP.md` maps to Phase 2 (`02-01`: CLI-01, ROBUST-01; `02-02`: LOG-10; `02-03`: LOG-03, LOG-04; `02-04`: LOG-05, LOG-06, LOG-07; `02-05`: LOG-08, LOG-09; `02-06`: LOG-10, LOG-11). `REQUIREMENTS.md`'s traceability column still reads "Gaps Found" for these rows — a stale label from the pre-`260913-u1i` report, not evidence; the quick task declares `requirements: [LOG-08]` and widens nothing.

**Decision coverage:** `decision_coverage {honored: 14, total: 14, not_honored: []}` — all trackable `02-CONTEXT.md` decisions are honored by shipped artifacts.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| — | — | Debt-marker gate over every covered implementation file (`grep -E "TBD\|FIXME\|XXX"`): **zero matches** | — | Clean; no unreferenced marker blocks the phase |
| — | — | Placeholder/stub scan (`TODO\|HACK\|PLACEHOLDER\|coming soon\|not yet implemented`, `return null/\{\}`): the only "placeholder" hits are the textinput prompt labels (`model.go:194,305,312`, `view.go:48`) — UI copy, not stubs | — | Clean |
| `internal/tui/model.go` | 562-566 | ❌→✓ Former BLOCKER (previous report): a frozen arrival never compensated the scroll offset for prepended rows | Resolved | Closed by `260913-u1i`; re-confirmed this run by code read + a passing `TestFrozen` + two falsifying mutants |
| `internal/tui/live_test.go` | 137-224 | ⚠️→✓ Former warning: `TestFrozen` asserted offset/anchor proxies only | Resolved | The freeze subtest now requires `slices.Equal(m.body())`; the offset assertions run first, so they are the primary detector and the band check is the backstop (ℹ️ observation, not a gap) |
| `internal/tui/view.go` | 118-125 | Guard frame is not width-clamped (`current 10x2` = 12 cells in a 10-cell pane); the two guard fixtures are excluded from `TestFooterFits` | ℹ️ Info — recorded deferral | Tracked in `deferred-items.md` and 02-UI-REVIEW W-4 (UI audit priority fix 3); below the log floor, does not affect any log-level frame |
| `internal/tui/live.go` | 131 | `+N new` counter is not wrapped in the UI-SPEC accent | ℹ️ Info — recorded deferral | Tracked in `deferred-items.md` and 02-UI-REVIEW W-5 (priority fix 1); one line, unpinned today |
| `internal/tui/model.go` | 410-423, 704-716 | A failed *initial* extraction renders the empty state's copy (`no commits yet`) under the degraded banner | ℹ️ Info — UI-audit finding | 02-UI-REVIEW W-9; no fixture covers "no rows and not healthy". Not a truth failure (no must-have asserts this state); passed to the resolver with the other UI findings |
| `test/follow_integration_test.go`, `internal/watch/watch_test.go` | — | Two load-sensitive Phase-1 fsnotify deadline flakes; **did not reproduce** in this run's full suite | ℹ️ Info — recorded deferral | Tracked in `deferred-items.md`; unrelated to Phase 2 code |

### Prohibitions Review (must-NOT checks)

**unverified-prohibition — human review recommended.** All 45 prohibition statements across the six plans (13 + 5 + 7 + 7 + 7 + 6) carry `status: flagged-unverified` and **no `verification:` field in any plan frontmatter** — there is no test-tier item and no wired deterministic enforcement for any of them, so under the ADR-550 fail-closed default every one stays *flagged*, never green. The verdicts below are non-authoritative LLM-judge results backed by the greps/code reads/tests named; they are reproduced for the human ratification item, not asserted as resolved. Family 21's violation was the previous report's single gap and was closed deterministically by `260913-u1i` (band byte-identity + this run's two falsifying mutants).

| # | Prohibition family (plans) | Verdict | Evidence |
| --- | --- | --- | --- |
| 1 | No timer/ticker/sleep beyond the label ticker, spinner tick and prompt blink; no polling; chains end when idle | not violated | `labelTickInterval` is the only `tea.Tick` in non-test code (`live.go:29-40`); the spinner chain is armed only while work is in flight; the prompt blink is off (`SetVirtualCursor(false)`) |
| 2 | Read-only toward the repo and `.planning/`; `GIT_OPTIONAL_LOCKS=0` never omitted | not violated | no write path in the TUI; `GIT_OPTIONAL_LOCKS=0` in the single child env (`internal/git`); `test/readonly_test.go` exists for the Phase-1 invariant |
| 3 | Shell out to system git only; no go-git; no shell anywhere | not violated | no go-git in `go.mod`/imports; `os/exec` appears only under `internal/git` (`grep -rln os/exec internal/`) |
| 4 | Mouse mode never enabled | not violated | `View()` leaves `MouseMode` at its zero value, comment only (`view.go:83-88`) |
| 5 | No background painted over a row; `>` marker is the only selection signal | not violated | no `Background(` call site; the marker is gutter column 1 |
| 6 | Commit lines never word-wrapped | not violated | `SoftWrap` false; `TestFooterFits`/`TestPaneRows` assert frame shape |
| 7 | Panning only via `LeftGutterFunc`/viewport scroll; pan never moves graph, lanes or marker | not violated | `TestGutterPinned`, `TestGutterRaccordPinning` |
| 8 | `bubbles/list` and `bubbles/paginator` not adopted | not violated | absent from imports and `go.mod` |
| 9 | Headless surfaces (`log`, `--follow`, exit codes, JSON/NDJSON schemas) unchanged; the 30-day rule stays TUI-only | not violated | `TestCLIContract` green; `RelativeLabel` untouched; `TestRelativeAuthorDate` pins the ladder |
| 10 | No `%C(` placeholder; git-produced SGR never forwarded | not violated | parse-boundary sanitizer (`parse.go:100-124`); `TestHostileRepositoryContentStaysInert` green |
| 11 | Dependency surface: nothing beyond the four pinned modules may enter `go.mod` | **deviation recorded** | `atotto/clipboard v0.1.4` entered indirect via `bubbles/v2/textinput` (WINDOWS #8); no direct dependency added, offline resolve intact (`GOPROXY=off` build passed at execution) |
| 12 | PTY tests use `/usr/bin/script`; `creack/pty` not adopted | not violated | `test/tui_pty_test.go`; not in `go.mod` |
| 13 | Golden harness stdlib-only; `x/exp/golden` not added | not violated | stdlib comparisons; absent from `go.mod` |
| 14 | Search never a bare positional; no in-memory filtering; no per-keystroke traversal | not violated | `TestSearchArgs`; spec-only path through the follower; `TestSearchInFlight` |
| 15 | No in-memory paging; `skip` stays 0; `--skip` never passed | not violated | region grows by budget (`requestLoad(m.budget)`); Phase-1 argv tests |
| 16 | Raccords never selectable; movement keys never forwarded to the viewport | not violated | `rowSet.commitOfRow` maps raccords to -1; `updateKey` returns early for handled keys |
| 17 | Extraction size derived from pane height, never a fixed constant | not violated | `initialBudget(paneBodyRows())`, `grownBudget`; `TestInitialBudget`, `TestResizeRefill` |
| 18 | Only the selected commit's hash to the clipboard; confirmation never timer-cleared | not violated | `copyHash` (`model.go:1093-1099`); `TestCopyHash`, `TestCopyCleared` |
| 19 | `r` never changes filter/scope/anchor; never synchronous in `Update` | not violated | `refreshCmd`/`rebuildFollower` run on a command goroutine; `TestRetryRebuild`, `TestQueryAppliedMidRefreshIsNotLost` |
| 20 | Watcher death never exits; error text never in the frame | not violated | the error is stored and written to stderr after the terminal is restored (`model.go:347-361`); `TestDegraded` hostile-error subtests |
| 21 | New commits must never move a scrolled-away view; the counter is cleared only by reaching the top | **not violated (deterministic)** | `TestFrozen` band byte-identity + this run's two mutants (compensation removed → 3 failures; commit-count compensation → raccord failure) and `TestClearCounter`'s key sweep |

### Human Verification Required

1. **Ratify the flagged prohibition set (45 statements, 21 families)**

   **Test:** Review the Prohibitions Review table above. `MUST NOT` statements carry no test-tier enforcement (`status: flagged-unverified`), so they were assessed by a non-authoritative LLM judge. Confirm each family's verdict, or report a violation.
   **Expected:** Every family confirmed not violated, with family 11's deviation (the indirect `atotto/clipboard` module) explicitly accepted or rejected.
   **Why human:** ADR-550 routes untiered/flagged prohibitions to an explicit human resolution rather than a silent pass. `02-SECURITY.md` (verified, 32 threats closed, `threats_open: 0`) covers the overlapping threat families but does not ratify the must-NOT statements.

2. **The live 60 s label chain in a real pane**

   **Test:** Run `efx-next` in a herdr pane, leave it idle for a minute with no git activity, then scroll away with `j` and make a commit in another pane.
   **Expected:** Visible relative labels advance on their own; `+N new` appears while scrolled away and `g` returns to it; the idle pane shows no repaint churn.
   **Why human:** `tea.Tick` sleeps for the interval, so no in-process test evaluates the real chain — every test drives synthetic `labelTickMsg` values. The plan declares this residual itself (02-05-SUMMARY coverage D7, `human_judgment: true`, status `unknown`); the 02-UAT round closed only the OSC 52 and real-pane-readability items.

*(The two human items of the previous report — OSC 52 paste, real-pane readability — are CLOSED; see `02-UAT.md` and the Re-verification Summary.)*

### Gaps Summary

**No gaps.** The phase goal is achieved in the code: the 11 required IDs have implementations with production callers, wired key links, real data flow, and passing behavioral tests; the full suite, `go vet` and the `-race` run are green on the verified revision; the eight golden fixtures are unmodified; and the one previously failing must-have (SC4/LOG-08's freeze clause) is closed with a regression net this run re-falsified independently. The four consciously deferred items (guard width clamp, counter accent, degraded-empty copy, two Phase-1 flakes) are recorded in `deferred-items.md` / `WINDOWS.md` and are not gaps.

The status is `human_needed` — not `gaps_found` — because what remains is human judgment, not missing work: (a) 45 flagged prohibition statements with no deterministic enforcement, which ADR-550 forbids absorbing into a `passed` verdict, and (b) one plan-declared real-time residual (the 60 s label chain). Both are cheap to close and neither blocks the goal.

---

_Verified: 2026-09-14T06:08:19Z_
_Verifier: Claude (gsd-verifier)_

---

## Human Verification Resolution (2026-09-14)

**Item 1 — flagged prohibitions ratified by the project owner.** Families 1–10 and 12–21 confirmed not violated. Family 11's deviation — `github.com/atotto/clipboard v0.1.4` entering `go.mod` as an indirect transitive of `charm.land/bubbles/v2/textinput` — explicitly **accepted** (chain: `internal/tui` → `bubbles/v2/textinput` → `atotto/clipboard`; no direct dependency added; recorded in WINDOWS #8; `GOPROXY=off` resolve intact).

**Item 2 — live 60 s label chain verified in a real pane.** With `efx-next` idle and no git activity, the relative labels advanced on their own (approved: "date update"). After scrolling away and committing in another pane, `+N new` appeared and `g` returned to it (approved: "g"). No repaint churn observed.

**Status:** `human_needed` → `passed` (2026-09-14).
