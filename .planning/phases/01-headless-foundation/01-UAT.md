---
status: testing
phase: 01-headless-foundation
source: [01-VERIFICATION.md]
started: 2026-09-13T07:53:31Z
updated: 2026-09-13T07:53:31Z
---

## Current Test

number: 1
name: TTY repaint quality of `efx-next log --follow`
expected: |
  Running `efx-next log --follow` in a real terminal pane (herdr) while committing
  in another pane repaints exactly once per change, promptly, with the new commit
  at the top — no flicker, no cursor artefacts, no drift, only one screen clear
  per change. With a degraded watch set, the `watch diagnostic:` line on stderr
  stays readable after the opening paint.
awaiting: user response

## Tests

### 1. TTY repaint quality of `efx-next log --follow`
expected: One clean repaint per change in a real pane; no flicker or cursor artefacts; degraded-watch diagnostic readable after the opening paint.
result: [pending]

## Summary

total: 1
passed: 0
issues: 0
pending: 1
skipped: 0
blocked: 0

## Gaps
