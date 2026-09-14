---
status: bounced
score: 1/2
---

# Verification: degraded corpus

The `status` above is outside every known set: the phase must decode fully, keep
the raw value, and record exactly one low-severity vocabulary problem for it.
Both verdicts below are inside the known verdict classes, so the drift is the
status alone.

| Truth | Verdict |
|-------|---------|
| the damaged corpus parses without aborting | VERIFIED (code) |
| a structural problem outranks the drift | HUMAN (runtime) |
