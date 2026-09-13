---
status: testing
phase: 02-live-log-view
source: [02-VERIFICATION.md]
started: 2026-09-13T19:56:00Z
updated: 2026-09-13T19:56:00Z
---

## Current Test

number: 1
name: OSC 52 yank and paste round-trip
expected: |
  In a real terminal, open `efx-next` in a git repository, select a commit,
  press `y`, and paste into any text field. The clipboard receives the full
  40-character commit hash, and the frame shows `copied <7-char-prefix>`
  without leaving the alternate screen.
awaiting: user response

## Tests

### 1. OSC 52 yank and paste round-trip
expected: In a real terminal (herdr pane), run `efx-next` in a git repository, select a commit, press `y`, then paste into any text field. The clipboard should receive the full 40-character commit hash and the frame should show `copied <7-char-prefix>` as an in-frame confirmation, without leaving the alternate screen.
result: [pending]

### 2. Real-pane readability at 80 / 45 / 30 / 24x4
expected: In real panes at 80, 45, 30 columns and at the 24x4 floor, the log is readable: the graph and selection marker stay pinned while the commit line pans horizontally, edge markers and the `[<]N/M[>]` counter track the hidden content, and the footer does not wrap or overflow. Below 24x4 a guard message replaces the log. Golden frames cover the arithmetic; this check is about human readability.
result: [pending]

## Summary

total: 2
passed: 0
issues: 0
pending: 2
skipped: 0
blocked: 0

## Gaps
