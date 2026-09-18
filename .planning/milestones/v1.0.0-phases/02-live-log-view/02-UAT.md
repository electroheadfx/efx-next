---
status: complete
phase: 02-live-log-view
source: [02-VERIFICATION.md]
started: 2026-09-13T19:56:00Z
updated: 2026-09-14T05:46:21Z
---

## Current Test

[testing complete]

## Tests

### 1. OSC 52 yank and paste round-trip
expected: In a real terminal (herdr pane), run `efx-next` in a git repository, select a commit, press `y`, then paste into any text field. The clipboard should receive the full 40-character commit hash and the frame should show `copied <7-char-prefix>` as an in-frame confirmation, without leaving the alternate screen.
result: pass
reported: "Paste delivered the full 40-char HEAD hash b37fc3c09dc3978357e95337c7ae39084fafe3a2 (matches git rev-parse HEAD); frame showed `copied b37fc3c`"

### 2. Real-pane readability at 80 / 45 / 30 / 24x4
expected: In real panes at 80, 45, 30 columns and at the 24x4 floor, the log is readable: the graph and selection marker stay pinned while the commit line pans horizontally, edge markers and the `[<]N/M[>]` counter track the hidden content, and the footer does not wrap or overflow. Below 24x4 a guard message replaces the log. Golden frames cover the arithmetic; this check is about human readability.
result: pass

## Summary

total: 2
passed: 2
issues: 0
pending: 0
skipped: 0
blocked: 0

## Gaps
