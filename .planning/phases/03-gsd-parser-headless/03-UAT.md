---
status: testing
phase: 03-gsd-parser-headless
source: [03-VERIFICATION.md]
started: 2026-09-14T12:10:00Z
updated: 2026-09-14T12:10:00Z
---

## Current Test

number: 1
name: Ratify the 28 flagged prohibition statements (five families per plan)
expected: |
  Each family's verdict is confirmed (or a violation is reported). All 28 carry
  `status: flagged-unverified` with no `verification:` tier, so no deterministic
  enforcement exists and the verdicts in the report are non-authoritative
  LLM-judge results backed by the named tests, greps and code reads.
awaiting: user response

## Tests

### 1. Ratify the 28 flagged prohibition statements (five families per plan)
expected: Each family's verdict is confirmed, or a violation is reported. Review each family's verdict in 03-VERIFICATION.md's "Prohibitions Review (must-NOT checks)" section — none currently show a violation; the evidence for each is a named test, grep, or code read.
result: [pending]

## Summary

total: 1
passed: 0
issues: 0
pending: 1
skipped: 0
blocked: 0

## Gaps
