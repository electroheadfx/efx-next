---
status: partial
phase: 01-drift
source: [01-VERIFICATION.md]
---

## Tests

### 1. A deferred item is not a blocked one

expected: The item is published raw and does not raise the blocked count.
result: superseded_deferred

### 2. A bracket-annotated blocked item is blocked

expected: The count rises by one and the raw cell keeps its annotation.
result: [blocked — needs ≥2 tracks; the second pane was never opened]

## Summary

total: 2
passed: 0
blocked: 1
