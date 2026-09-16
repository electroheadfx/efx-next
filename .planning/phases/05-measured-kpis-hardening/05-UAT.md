---
status: complete
phase: 05-measured-kpis-hardening
source: [05-VERIFICATION.md]
started: 2026-09-15T16:44:28Z
updated: 2026-09-16T00:00:00Z
---

## Current Test

[testing complete]

Approved by Laurent on 2026-09-16: all items accepted without an interactive re-walk.
The UI design feedback that follows is routed to `/gsd-quick` as follow-up work, not as
UAT failures. Items 2-8 and 9-14 are decisions — accepting them records the shipped
behaviour as the chosen one.

## Tests

### 1. The Measured section at 45/30 columns in a real herdr pane
expected: In a real herdr pane at 45 and 30 columns, open the recap with a warm measured cache and read the Measured section's lines. The wrapped figure, its `counted` provenance marker, its age and its omissions clause read well rather than merely fitting — including the mid-word breaks the character-based wrap produces (`unr`/`esolved`). Frozen bytes prove presence, marking and wrap-not-truncate; whether a person reads it well is the product call (05-05 D6 / A-05-12; UA-02 in deferred-items.md). Re-tested after the G-05-1 gap closure (05-11, 05-12): the Measured block now leads the root beside Position, its figures are bordered cards, and the root folds to two columns at 60 cells and stacks below.
result: pass
reported: |
  actually Measured is on last row at bottom, its not good.
  Visually its not very nice: no color, no border, no background. its dead text :(
  Measured should to be at top with Position. The measured are KPI, it should to be graphiccaly design and big number.
  You could enhance the layout to have two cols layouts and the KPI/measured in one col at first and the position at 2nd row on one col. And the next on the 2 cols réparti
severity: major
resolution: |
  Originally reported as an issue; it became gap G-05-1 and was closed by 05-11 (Measured leads the root; every figure a bordered, colour-gated card with the number isolated on its own line) and 05-12 (the root folds to two columns at >=60 cells; each column wrapped to its own width before joining; stacks in the order Measured, Position, Phases, Attention below). Approved 2026-09-16. Three clauses of the original request were deliberately reinterpreted, not delivered literally — the re-verification named them and this approval accepts all three: (a) a painted background is refused by design (the no-floating-box rule, view.go:374-376, enforced by sgrPaintsBackground); (b) "big numbers" is refused as a multi-row block-digit font — largeness is the figure isolated on its own line in the accent register inside its card; (c) "Position on the second row of the other" is read as Position opening the second column. Remaining UI design feedback is routed to /gsd-quick as follow-up, not as an open gap.

### 2. The build-output page's register at 45 cells
expected: Press the build key, let the command run, open the output page, and read the outcome line, the retained diagnostics and the two closing notices at 45 cells. The bounded head, the omission notice, the shortened-lines notice and the classification wording are self-describing in a herdr pane. Wording and register are product judgment (05-06 D8 / A-05-14).
result: pass

### 3. The Measured band's row order and one-band call
expected: Read the Measured section's row order and the one-band register on the recap root. git state first, the remaining measured lines after it, in the order their plans add them, reads as the intended register. The order is asserted by TestRecapMeasuredPosition; whether one band is enough for this state is the UAT's call (05-01 K7 / A-05-02).
result: pass

### 4. The run row's register on a non-zero count
expected: Read the run row's register at 45 cells when the count is non-zero. The register the line takes on a non-zero count is the one the reader wants. The frame gate proves it fits; it cannot say whether the register is right (05-06 D8).
result: pass

### 5. Reachability of the measured rows at 45x24
expected: Scroll the recap root at 45x24 and drive the cursor past the wrap to reach the measured rows — the measured rows are reachable by keyboard at the narrow tier. Originally registered in .planning/WINDOWS.md as entry #36 ("THE GIT ROW IS UNREACHABLE AT 45x24... Phase 5 UAT call"), now closed by the reachability fix (56ca59a) with the 45x24 measured frame frozen as a test (c3e1dc2); this test confirms the fix holds in a real pane.
result: pass

### 6. Decision — the `exclude` paragraph's completeness
expected: Read README.md:64-68 against internal/measured/exclude.go:478-507 and decide whether the `exclude` paragraph is complete as shipped. Either the paragraph gains the two missing clauses — every entry is also read as a directory name at any depth, and a `*` with nothing behind it (`*`, `dir/*`) names nothing — or the omission is accepted as intended. The code honors every shape the paragraph states; what is missing is a reading the code also applies (silent over-exclusion for `exclude: ["vendor"]`) and a degenerate spelling the paragraph implies works and does not. Wording/policy call, not a code fix (Warning W-1).
result: pass

### 7. Decision — the run row's provenance marker
expected: Compare the run row's frozen line (`  build: 3 errors · generic · 2 minutes ago`, golden-recap-measured-build-80x24.golden:22) with its two siblings' `counted` prefix. Either the run row leads with `measuredMarker` — as measuredMarker's own doc requires, "The mark sits on each measured line" — or the divergence is recorded as a decision. KPI-06's provenance rule is satisfied at the band level (the row is under the `Measured` heading and carries its method and age), but 05-06-SUMMARY.md:253 claims "the run's own figure carries the same provenance marker" and it does not. Product call (UA-01 in deferred-items.md).
result: pass

### 8. Decision — the runner's non-zero-exit race
expected: Judge the runner's non-zero-exit race (05-REVIEW.md WR-02, internal/measured/runner.go:305-336). Either the process's own ending is discriminated before the cause arms (ExitCode() >= 0 means a result whatever the context did), or the narrow window is accepted as documented behaviour. A command that exits non-zero in the window before context.Cause is read is reported as `timed out` or as abandoned; the window is narrow and no in-tree caller passes a deadline today (`measuredCtx` is WithCancel), so this is a latent correctness call rather than a reached defect (Warning W-2).
result: pass

### 9. Decision — the fold at 60-78 cells (W-10)
expected: Resize the pane from 59 to 60 and up through 78 and compare the stacked frame with the folded one. Either the folded frame reads better than the stacked one it replaces at every width over the threshold, or the threshold becomes a floor (raised until the left column fits its widest card whole). `assertFrameFits` and the wrap gates prove the frame is legal at those widths, not that it reads well — product call.
result: pass
resolution: Accepted as shipped 2026-09-16. The fold's `(body-gap)*3/5` ratio is not a floor: at 60-78 cells both cards are narrower than the 42-cell git figure and prose collapses to a 22-30-cell ribbon. Recorded as W-10 in deferred-items.md; the user's UI design feedback will address it via /gsd-quick.

### 10. Decision — Attention at 45x24 (W-11)
expected: At 45x24, try to tell from the frame that the Attention section exists below the band. Either the absence of an affordance is accepted for the narrowest tier, or the root gains a footer offset / fold affordance. The rows are reachable by keyboard (gates pass); visibility of the fact that there is more below is a human judgment.
result: pass
resolution: Accepted as shipped 2026-09-16. Measured+Position+Phases now exactly consume the 45x24 band, so Attention sits below the fold with no scrollbar and no footer offset. Recorded as W-11; candidate for the follow-up UI quicks.

### 11. Decision — the selected run card's rail (W-13)
expected: Open the recap with a held run, move the cursor onto the run card, and look at the card's left edge. Either the marker-over-the-rail treatment is accepted, or the marker is composed beside the card (and the selected frame is frozen as a golden so it cannot regress unseen). No golden freezes a selected run card; the effect is unfrozen and easy to regress.
result: pass
resolution: Accepted as shipped 2026-09-16. The rail-aware marker replaces the card's leading two cells, so a selected card's left border opens where the cursor sits. Recorded as W-13; candidate for the follow-up UI quicks.

### 12. Decision — the run row's provenance and the two stale prose statements (W-14 / UA-01)
expected: Compare the run card line (`build: 3 errors`) with the loc and git cards' `counted` lead. Either the accepted divergence is recorded in `measuredMarker`'s doc comment and `05-06-SUMMARY.md:253`, or the run card gains the marker. KPI-06 holds at the band level and UAT test 7 accepted the divergence; the two prose statements that assert the opposite are a documentation decision.
result: pass
resolution: Accepted as shipped 2026-09-16 — the marker-less run row stands (already ratified by test 7). The two prose statements that contradict it remain uncorrected and are recorded as W-14 / UA-01 in deferred-items.md; a docs-only fix for the next plan that touches recap.go.

### 13. Decision — folded continuation indent (W-12)
expected: At 80 cells read a wrapped bullet in the folded root. Either ragged continuations are accepted, or continuation lines carry the row's own indent. No must-have names continuation indent; whether the fold reads as intended is a product call.
result: pass
resolution: Accepted as shipped 2026-09-16. Folded continuations resume at the column's left edge rather than under the row's content, leaving bullets ragged by two cells. Recorded as W-12; candidate for the follow-up UI quicks.

### 14. Decision — the latent unguarded index in measuredRunLine (WR-01)
expected: Judge `internal/tui/recap.go:1803-1809`, where `measuredRunLine` writes through `rows[at]` unguarded and `render.Box` returns nil for width <= 0. Either the guard (`return nil, false` when `len(rows) == 0`) is added, or the unreachability argument is accepted as the contract. Unreachable through the traced production orderings today; the invariant that saves it lives in `syncRecap` (which forces the viewport width).
result: pass
resolution: Accepted as shipped 2026-09-16. The unreachability argument stands as the contract for now; the guard is a cheap hardening for the next plan that touches recap.go. Raised by the phase code review as WR-01.

## Summary

total: 14
passed: 14
issues: 0
pending: 0
skipped: 0
blocked: 0

## Gaps

- gap_id: G-05-1
  truth: "The Measured band is the recap's KPI surface: it sits with Position at the top of the root, is visually designed (colour, borders, background) with large figures for its numbers, and lays out in two columns — the KPIs in the first column, Position on the second row of the other, the remaining sections distributed across both — rather than as plain dim rows at the bottom"
  status: resolved
  reason: |
    User reported: actually Measured is on last row at bottom, its not good.
    Visually its not very nice: no color, no border, no background. its dead text :(
    Measured should to be at top with Position. The measured are KPI, it should to be graphiccaly design and big number.
    You could enhance the layout to have two cols layouts and the KPI/measured in one col at first and the position at 2nd row on one col. And the next on the 2 cols réparti
  severity: major
  test: 1
  root_cause: "Not a defect — a product/layout reversal of pinned decisions. recapRootRows (internal/tui/recap.go:1025-1049) appends the Measured band last, after Attention, via recapMeasuredPosition() at recap.go:1046 — the slot Phase 4 reserved (D-13) and Phase 5 filled in the neighbours' section shape (05-CONTEXT.md:19); the band renders as plain row-grammar lines with the product's SGR constants only (internal/render/text.go:21-33). Placement, visual treatment and a two-column root are each changes to pinned GSD decisions, not bug fixes."
  artifacts:
    - path: "internal/tui/recap.go"
      issue: "recapRootRows :1025-1049 is the single composition site (Measured appended at :1046); band composers recapMeasuredPosition :1606-1620, measuredLocRow :1666-1693, measuredGitRow :1730-1766, measuredRunRow :1798-1820; constants recapMeasuredHeading :1515, measuredMarker :1531, measuredStaleAfter :1580"
    - path: "internal/render/text.go"
      issue: "the entire styling vocabulary is 7 SGR constants (:21-33) applied via render.Style (:80-85); no lipgloss border or background exists in production code"
    - path: "internal/tui/view.go"
      issue: "the only in-house two-column precedent is helpBody's lipgloss.JoinHorizontal (:393), thresholded at helpTwoColumnWidth = 60 (:80), explicitly with no painted background (:371-373)"
    - path: "internal/tui/recap_test.go"
      issue: "gates: TestRecapMeasuredPosition :2010 — its order subtest :2119-2138 asserts the Measured heading sits BELOW the parse-problems row (direct contradiction with KPI-first); :2039 pins len(rows)==3 and loc-before-git; TestGoldenRecapMeasured :692 (80x24 + scrolled 45x24), TestProvenanceMarkers :2773 (Count 'counted' == 2), TestMeasuredLineShape :2217 (exact string), TestRecapKPILevels :1961-1989 (digest table of frames this plan must not move), TestRecapRootReachability :826, assertKPIFrameFits :2935-2944 (80x24, 45x24, 30x10)"
    - path: "internal/tui/testdata"
      issue: "seven goldens contain the band (measured-80x24 :18-21, measured-45x24, measured-build-80x24, root-80x24, stale, updating, kpi-clear); the four band-free recap goldens are blast-radius canaries that must stay byte-identical"
  missing:
    - "Lead the root with the Measured band beside Position — recapRootRows :1025-1049 is the one composition site to change"
    - "Give the KPI figures a visual treatment (colour, borders, background, large figures) via new gated monochrome-strip-safe primitives beside render.Style"
    - "Two-column root layout that wraps each column to its own width before joining and stacks to one column below a width threshold (the help overlay's >=60 pattern); 30x10 forecloses two columns"
    - "Rewrite TestRecapMeasuredPosition's band-after-Attention assertion as the new order's assertion; regenerate the seven band-bearing goldens deliberately; keep the four canaries byte-identical; keep TestRecapRootReachability and the 45x24 frozen frame passing"
  debug_session: .planning/debug/measured-band-kpi-surface.md
  resolved_by: [05-11, 05-12]
  resolved_at: 2026-09-16
  resolution: |
    Closed by 05-11 and 05-12, approved 2026-09-16. Measured leads the root beside Position at
    >=60 cells; every figure is a bordered card with its number isolated on its own line; the
    root folds to two columns with each column wrapped to its own width before joining, and
    stacks in the order Measured, Position, Phases, Attention below the threshold. Three
    clauses were deliberately reinterpreted rather than delivered literally (no painted
    background; "big numbers" as isolation + accent register rather than a block-digit font;
    "Position on the second row of the other" read as Position opening the second column) —
    the re-verification named these and the approval accepts them.
