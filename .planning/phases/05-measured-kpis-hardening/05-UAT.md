---
status: complete
phase: 05-measured-kpis-hardening
source: [05-VERIFICATION.md]
started: 2026-09-15T16:44:28Z
updated: 2026-09-15T18:57:34Z
---

## Current Test

[testing complete]

## Tests

### 1. The Measured section at 45/30 columns in a real herdr pane
expected: In a real herdr pane at 45 and 30 columns, open the recap with a warm measured cache and read the Measured section's lines. The wrapped figure, its `counted` provenance marker, its age and its omissions clause read well rather than merely fitting — including the mid-word breaks the character-based wrap produces (`unr`/`esolved`). Frozen bytes prove presence, marking and wrap-not-truncate; whether a person reads it well is the product call (05-05 D6 / A-05-12; UA-02 in deferred-items.md).
result: issue
reported: |
  actually Measured is on last row at bottom, its not good.
  Visually its not very nice: no color, no border, no background. its dead text :(
  Measured should to be at top with Position. The measured are KPI, it should to be graphiccaly design and big number.
  You could enhance the layout to have two cols layouts and the KPI/measured in one col at first and the position at 2nd row on one col. And the next on the 2 cols réparti
severity: major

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

## Summary

total: 8
passed: 7
issues: 1
pending: 0
skipped: 0
blocked: 0

## Gaps

- gap_id: G-05-1
  truth: "The Measured band is the recap's KPI surface: it sits with Position at the top of the root, is visually designed (colour, borders, background) with large figures for its numbers, and lays out in two columns — the KPIs in the first column, Position on the second row of the other, the remaining sections distributed across both — rather than as plain dim rows at the bottom"
  status: failed
  reason: |
    User reported: actually Measured is on last row at bottom, its not good.
    Visually its not very nice: no color, no border, no background. its dead text :(
    Measured should to be at top with Position. The measured are KPI, it should to be graphiccaly design and big number.
    You could enhance the layout to have two cols layouts and the KPI/measured in one col at first and the position at 2nd row on one col. And the next on the 2 cols réparti
  severity: major
  test: 1
  artifacts: []
  missing: []
