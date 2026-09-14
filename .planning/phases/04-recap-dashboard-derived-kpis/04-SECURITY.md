---
phase: "4"
slug: "recap-dashboard-derived-kpis"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
block_on: high
register_authored_at_plan_time: true
created: "2026-09-14"
audited: "2026-09-14"
---

# Phase 4 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| `.planning/` on disk → `internal/gsd` → the recap frame | Untrusted, possibly mid-write, possibly hostile artifact bytes cross into the rendered frame here | Markdown/YAML artifact text (hostile-capable); phase/plan prose; declared counters |
| `cmd/efx-next` → `tui.Run` | The project root and watch roots are chosen CLI-side; nothing downstream may widen or re-derive them | Filesystem paths (trusted; CLI-authored) |
| the terminal → the TUI | Keystrokes are the only input; the TUI must never take more of the terminal than it redraws | Key events |
| `.planning/` on disk → the watcher | Any process — including an agent mid-phase — can write, rename or remove anything under this tree while it is watched | fsnotify event stream |
| the watched tree → the parse | Files are read while they may be half-written (torn-read case) | Partial file contents |
| the watcher → the frame | A watcher that is not watching must never look like one that is | Registration state, freshness |
| the envelope → external consumers | `recap --json` is a published contract; a non-additive change breaks consumers silently | JSON (published schema) |
| the mirror → humans and scripts | `efx-next recap` output is consumed by both | ANSI text |
| the fixture tree → the parser under test | Authored data fed to the real parse path | Fixture markdown |
| the golden files → the repository | Regeneration writes files; an unnoticed regeneration would let a real regression pass | Frozen frame bytes |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-04-01 | Tampering | `internal/tui/recap.go` renderer | high | mitigate | Sanitization stays at the Phase-3 parse boundary; the recap forwards nothing raw. `golden_test.go` refuses any ESC byte into a monochrome frame; `TestDecodedStringsAreSanitized` holds the boundary. | closed |
| T-04-02 | Information Disclosure | every recap code path | high | mitigate | No create/truncate/remove/rename call and no write handle exists on any recap path (grep-verified empty over `recap.go`, `recapsource.go`, `metrics.go`); `TestReadOnly` (6 assertions) green over a recap session. | closed |
| T-04-03 | Spoofing | the recap's rendered figures | medium | mitigate | Every rendered figure is read from a published `gsd.Model` field; the recap renders the same fixture the envelope test uses (`TestRecapEnvelopeProjectsFlags`). | closed |
| T-04-04 | Denial of Service | `internal/tui` render loop | medium | mitigate | No ticker and no periodic timer in the recap path; the single `time.Timer` is a debounce timer created stopped (`newStoppedPlanningTimer`) and fires only when armed by a filesystem event. An idle project arms nothing. | closed |
| T-04-05 | Elevation of Privilege | terminal handling | low | accept | The recap takes no terminal capability the log did not: no mouse mode (project constraint), no raw-mode widening, alt-screen on/off unchanged. `TestTerminalRestore` is the ongoing check. | closed |
| T-04-06 | Tampering | `internal/tui/recap.go` phase and plan bodies | high | mitigate | Phase/plan bodies render only parse-boundary-sanitized strings; monochrome goldens assert no ESC byte at every level (`TestGoldenRecapRoot/Phase/Plan`). | closed |
| T-04-07 | Spoofing | the plan page's autonomy and status rows | high | mitigate | Nil pointers render as absent, distinctly from `false` and from zero — asserted over a plan with absent wave and autonomy (`recap_test.go:2275,2290`). | closed |
| T-04-08 | Denial of Service | wrapped-line measurement | medium | mitigate | The wrapped-height table is recomputed per layout pass and bounded by rendered rows; no unbounded recursion or allocation added to the render path. | closed |
| T-04-09 | Tampering | the log view's shared key routing | medium | mitigate | Log pan/tier/filter regression tests (`TestPanKeys`, `TestPanReachability`, `TestTierBoundary`, `TestFooterZones`, `TestFilterMarker`) pass unmodified after the routing change. | closed |
| T-04-10 | Spoofing | the declared-counter parse in `internal/gsd/metrics.go` | high | mitigate | Absence is unclassified; unreadable is exactly one low-severity problem and no divergence; a declared counter is never defaulted to zero (`TestDeclaredCounter`). | closed |
| T-04-11 | Tampering | the declared-counter parse, overflow path | medium | mitigate | An oversized declared counter parses as unreadable rather than wrapping; the parse is bounded and never allocates from input size (`TestDeclaredCounter`). | closed |
| T-04-12 | Repudiation | `recap --json` envelope growth | high | mitigate | Additive-only growth enforced by the Phase-3 contract test running unmodified (`TestRecapEnvelope*`); a renamed/retyped/removed key fails it. | closed |
| T-04-13 | Tampering | the text mirror's line shapes | medium | mitigate | `TestRecapTextGrowsByInsertionOnly` proves mechanically that removing the two added lines reproduces the frozen pre-04-03 18-line sequence byte for byte. | closed |
| T-04-14 | Information Disclosure | coverage figures | low | accept | Derived from file existence in a local read-only tree already visible to anyone who can see `.planning/`; discloses nothing new on the wire. | closed |
| T-04-15 | Denial of Service | `internal/tui/recapsource.go` watch registration | high | mitigate | The watch set is coarse and bounded in depth; `EMFILE`/`ENOSPC` are fatal rather than ignored; a partial registration is a typed loud failure, never a narrowed set presenting as healthy (`TestRecapSource`, `TestPlanningBanner`). | closed |
| T-04-16 | Denial of Service | the debounce and the parse | high | mitigate | Writes coalesce inside one 100 ms window (`planningDebounceWindow`); parses never run concurrently; a generation guard drops superseded results (`TestRecapSource`). | closed |
| T-04-17 | Tampering | the torn read (TOCTOU) | high | mitigate | A torn model never displaces a good one; a dim badge discloses the lag and clears only on a clean parse (`TestTornKeepsLastGood` ×5, `TestRecapFreshness`). | closed |
| T-04-18 | Repudiation | a dead watcher | high | mitigate | Failure surfaces in the loud banner band, stays until a registration actually succeeds, and `r` is the documented retry (`TestPlanningBanner`, composed floor literal `! watchers degraded - r`). | closed |
| T-04-19 | Information Disclosure | the watcher's read path | medium | mitigate | Nothing in the plan creates/truncates/removes/renames; the recursive `.planning/` digest is unchanged across a full session including entries, exits and refreshes (`TestReadOnly`). | closed |
| T-04-20 | Spoofing | the refresh's identity anchor | medium | mitigate | Selection is carried as identity; a vanished entity produces an announced ascent, never a silent jump (`TestRecapReanchor`, D-17). | closed |
| T-04-21 | Spoofing | the divergence annotation | high | mitigate | Both directions asserted from real parses — the fixture carries one diverging and one agreeing phase; `TestRecapKPIAnnotation` plus goldens prove visibility rather than reasoning about it. | closed |
| T-04-22 | Spoofing | the reserved measured position | high | mitigate | `recapMeasuredPosition` renders no text at all this phase; commit `c3297a8` asserts the frame carries no label there. | closed |
| T-04-23 | Tampering | the phase and plan bodies' mixed content | medium | mitigate | Sanitization stays at the parse boundary; no ESC byte reaches a KPI frame (asserted); no artifact string is ever parsed as a figure. | closed |
| T-04-24 | Repudiation | the fixed attention ordering | low | mitigate | The order is fixed and asserted by position (`TestRecapKPILevels`, `TestRecapTextAttentionLines`); no magnitude sort can move a figure between frames. | closed |
| T-04-25 | Denial of Service | the narrow tier | low | accept | The recap wraps rather than truncates, so no line can be dropped by width; cost is bounded by frame size and the tier ladder governs below 45 cells. | closed |
| T-04-26 | Spoofing | the fixture's agreement and divergence sides | high | mitigate | Both sides exist in the same tree and `TestRecapFixtureFacts` asserts which phase is which from the real parse, so neither an always-on nor an always-off annotation can pass. | closed |
| T-04-27 | Repudiation | golden regeneration | high | mitigate | Every regeneration was a named step whose diff was read, followed by a re-run without `-update`; log-view goldens are asserted byte-identical rather than regenerated anywhere this phase. | closed |
| T-04-28 | Tampering | the fixture as a write path | medium | mitigate | The tree is copied into `t.TempDir()` via `os.CopyFS` before parsing (`recap_test.go:414,432`); no test writes to package testdata. | closed |
| T-04-29 | Denial of Service | the fixture's copy-per-test cost | low | accept | Each test copies a handful of small markdown files into its own temp dir; cost is milliseconds and bounded by the fixture's nine files. | closed |
| T-04-SC | Tampering | package installs | high | accept | This phase installs no package: `go.mod`/`go.sum` unchanged (`git diff --stat 7faaf47..HEAD` empty) and the offline build (`GOPROXY=off go build ./...`) is green. `os.CopyFS` is stdlib. | closed |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above `security_block_on` (high) count toward `threats_open`*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

**Audit method — ASVS L1.** `security_asvs_level` is `1`, the register was authored at plan time (every one of the six PLANs carries a parseable `<threat_model>` block), and no threat remains open at or above the `high` block threshold. Per the workflow's short-circuit rule, L1 grep-depth verification against the implementation is sufficient and the gsd-security-auditor was not spawned; L2/L3 boundary-placement and end-to-end trace checks are not required at this level.

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-04-01 | T-04-05 | Terminal capability is unchanged from the log view; mouse mode stays unset by project constraint (preserves herdr drag-select), and the PTY restore test covers the one behaviour that could regress. | Laurent Marques | 2026-09-14 |
| AR-04-02 | T-04-14 | Coverage is computed from file existence in a local read-only tree; anyone who can read the repo can read `.planning/` directly, so nothing new is disclosed. | Laurent Marques | 2026-09-14 |
| AR-04-03 | T-04-25 | Wrap-not-truncate means no line is droppable by width; the residual cost is frame-bounded and governed by the tier ladder. | Laurent Marques | 2026-09-14 |
| AR-04-04 | T-04-29 | Copy-per-test cost is milliseconds over a deliberately nine-file fixture; hardening it would add fixture-caching machinery for no security gain. | Laurent Marques | 2026-09-14 |
| AR-04-05 | T-04-SC | No package was installed this phase; `go.mod`/`go.sum` are byte-identical across the whole phase and the offline build is green. The row is re-opened automatically if any future task adds a module. | Laurent Marques | 2026-09-14 |

---

## Security Audit Trail

| Date | Auditor | Scope | Result |
|------|---------|-------|--------|
| 2026-09-14 | `/gsd-secure-phase 4` (L1, register authored at plan time) | 6 PLAN threat models, 6 SUMMARYs, implementation + test evidence | 29/29 threats closed · 0 open · 0 at-or-above `high` |

### Security Audit 2026-09-14

| Metric | Count |
|--------|-------|
| Threats found | 29 (+1 repeated supply-chain row per plan) |
| Closed | 29 |
| Open | 0 |
| Accepted risks documented | 5 |
| Below-threshold (low) accepted | 4 (T-04-05, T-04-14, T-04-25, T-04-29) |

---

## Sign-Off

- [x] Every PLAN with a threat model parsed into the register
- [x] Every threat classified against implementation evidence, not intent
- [x] All threats at or above the `high` block threshold closed
- [x] Accepted risks documented with rationale
- [x] `threats_open: 0` set in frontmatter
- [x] Package-install rows re-checked against `go.mod`/`go.sum` (unchanged)

**Approval:** verified 2026-09-14
