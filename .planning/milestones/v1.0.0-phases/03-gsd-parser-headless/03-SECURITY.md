---
phase: "3"
slug: "gsd-parser-headless"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-09-14"
---

# Phase 3 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
>
> Register authored at plan time (every PLAN.md carried a `<threat_model>` block).
> Verified 2026-09-14 by `/gsd-secure-phase 3` at ASVS L1 (grep-depth verification;
> `threats_open: 0` + plan-time register + L1 satisfies the short-circuit rule).

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| `.planning/` filesystem → parser | Every byte under `.planning/` is attacker-controllable (cloned repo, agent-written artifact, crafted name). The phase's primary boundary. | Untrusted markdown/YAML bytes, directory names |
| artifact names → filesystem reads | Directory/artifact names cross into `filepath.Join` and the read path | Untrusted path components |
| YAML text → decoded values | A YAML document is a small language; alias expansion and deep nesting are its attack surface | Untrusted YAML |
| model strings → terminal / JSON | Sanitized model strings are re-emitted by `recap --json` now and the TUI in Phase 4 | Sanitized model text |
| cwd → target selection | The working directory decides which repository the report describes | Environment-provided path |
| Go module graph → binary | One new module entered `go.mod` in this phase | Third-party module source |
| ROADMAP-supplied text → inventory keys | Phase tokens from ROADMAP.md are canonicalised and matched, never joined into paths | Untrusted tokens |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-03-01 | Spoofing / Tampering | `internal/gsd/*` model strings rendered by `recap --json` | high | mitigate | Single `log.Sanitize` site at model entry (`problems.go:60-63`, `scan.go:203,287`, `uat.go:154`); no presenter strips or forwards raw bytes | closed |
| T-03-02 | Denial of service | `scan.go` opening a non-regular file (FIFO, device, symlink) | high | mitigate | `os.Lstat` + `Mode().IsRegular()` before every open (`scan.go:317-330`); non-regular ⇒ `unreadable`@high, never opened; fixed-depth `os.ReadDir` never traverses symlinks | closed |
| T-03-03 | Denial of service | Oversized artifacts, deep YAML nesting, alias expansion | medium | mitigate | 64 KB bounded frontmatter prefix (`frontmatter.go:28`); alias expansion measured under a 5 s watchdog (`TestAliasExpansionIsNonFatal`) | closed |
| T-03-04 | Information disclosure | Path traversal via crafted phase-dir or artifact name | high | mitigate | `.`/`..` rejected (`scan.go:28`); root-containment via `filepath.Rel` with a `..`-boundary check (`scan.go:339-353`); symlinks never followed | closed |
| T-03-05 | Tampering | Half-written artifact published as truth | high | mitigate | `log.GuardedExtract(4, …)` with a stat-only tree fingerprint (`gsd.go:56`); exhaustion publishes `torn`@high and exits 0 (D-05) | closed |
| T-03-06 | Tampering | Agent-written values interpolated into shell/prompt | medium | mitigate | Values published as JSON data only; no `eval`, no format-string interpolation of model data; `internal/gsd` spawns no subprocess (grep: no `os/exec`) | closed |
| T-03-07 | Spoofing | Report describing a different repository than believed | medium | mitigate | Root always from `git.Discover`, never `os.Getwd`/flag (`main.go:265`); `Project.Root` published absolute | closed |
| T-03-08 | Tampering | Crafted `must_haves`/`depends_on`/`coverage[]` shapes in plan/summary decode | medium | mitigate | Permissive field-by-field decoders; unknown shapes ⇒ low `vocabulary` problem or preserved `Raw`, never panic/error | closed |
| T-03-09 | Denial of service | Per-phase `readdir` + `plans/` subdirectory read | medium | mitigate | One level deep by construction; regular-file gate + 64 KB cap still bound every read | closed |
| T-03-10 | Spoofing | Plan filename crafted to count as a different plan | medium | mitigate | Identity from the canonical stem only; exclusion predicates consulted before the delimited fallback; pairing by stem equality | closed |
| T-03-11 | Repudiation | Superseded plan silently counted as outstanding | medium | mitigate | `superseded` exclusion applied before both counts (`phase.go:253-303`); asserted by `TestSupersededIsExcludedFromBothCounts` | closed |
| T-03-12 | Tampering | Hostile text in plan/summary frontmatter reaching the envelope | high | mitigate | Same single `log.Sanitize` site at assignment; ESC-byte fixtures asserted by test | closed |
| T-03-13 | Spoofing | Crafted verdict/UAT cell presented as authoritative | medium | mitigate | Leading-token normalisation, worst-signal classification, `unknown` for unreadable cells; raw preserved (`TestVerdictClassOrdering`, `TestCompoundVerdictKeepsRawText`) | closed |
| T-03-14 | Denial of service (signal) | Vocabulary drift outranking structural damage | medium | mitigate | Severity assigned at the classifier; ladder asserted (`TestSeverityLadder`); three severity counters published separately | closed |
| T-03-15 | Tampering | Table-cell text reaching terminal/downstream | high | mitigate | Every decoded cell sanitized at model entry; envelope test asserts unescaped `<`/`>`/`&` survive as JSON data while control bytes do not | closed |
| T-03-16 | Repudiation | Superseded/blocked artifact counted as satisfying work | medium | mitigate | Failure set + blocked rule are single functions (`TestFailureAndBlockedSets`); roll-ups call classifier decisions | closed |
| T-03-17 | Information disclosure | UAT/VERIFICATION file outside the phase directory read | low | mitigate | `findUAT` ranks only regular `.md` files in the phase directory (`uat.go:115`); walk never descends into `quick/`/`debug/`; containment check gates every path (`TestFindUATNeverOpensATreeEntry`) | closed |
| T-03-18 | Tampering | Symlinked artefact/phase directory resolving outside root | high | mitigate | `d.Type()` captured before any `Stat`; symlink bit refused; `os.Lstat` everywhere; explicit root containment (`TestWalkRefusesSymlinkedEntries`) | closed |
| T-03-19 | Denial of service | Oversized/deep/alias-bomb frontmatter | high | mitigate | 64 KB cap with truncation ⇒ `malformed`@high; alias-bomb rejection measured under 5 s watchdog (`TestAliasExpansionIsNonFatal`, `TestFrontmatterCapTruncationIsMalformed`) | closed |
| T-03-20 | Spoofing | Hostile `.planning/` content reaching the terminal | high | mitigate | `TestHostilePlanningContentStaysInert` asserts no C0 (but newline)/DEL/C1 survives on stdout in both modes, and that the sanitized payload is present | closed |
| T-03-21 | Elevation of privilege | Tolerance policy swallowing unreadable-root and exiting 0 | high | mitigate | Exit boundary asserted both sides (`TestUnreadableRootStillFails`): artefact damage cannot move exit 0; unreadable root ⇒ non-nil error ⇒ stderr + exit 1 | closed |
| T-03-22 | Information disclosure | ROADMAP token concatenated into a filesystem path | medium | mitigate | Tokens canonicalised and matched against the walk's own listing, never joined (`roadmap.go:119,150,272`); `TestPhaseLookupNeverBuildsAPathFromRoadmapText` | closed |
| T-03-23 | Repudiation | Degradation presented as clean because only the exit code was asserted | medium | mitigate | Every tolerance row asserts a specific problem kind + severity + surviving-entity count (`TestToleranceOverDamageClasses`, `TestSeverityOrderingOnDegradedTree`) | closed |
| T-03-24 | Spoofing | Glyph delivered as an escape sequence (status only visible with colour) | medium | mitigate | `recap_text_test.go` asserts glyphs under `Profile{Enabled: false}`; CLI-contract subtest asserts the glyph set in the `--color=never` capture | closed |
| T-03-25 | Information disclosure | Network client entering the binary's import closure | high | mitigate | `TestBinaryHasNoNetworkDeps` runs real `go list -deps` under `GOPROXY=off`, allows only the two recorded pure-computation `net`-prefixed packages, requires `crypto/tls` absent, self-checks the package count | closed |
| T-03-26 | Tampering | `recap` writing to the repo/`.planning/` while reading | high | mitigate | Both modes run through `assertOneShotUntouched` (lock walk, index mtime, `git status --porcelain`, HEAD, recursive `.planning/` digest); non-empty stdout asserted first (`test/readonly_test.go`) | closed |
| T-03-27 | Repudiation | Inventory assertion satisfied by an empty/partial model | high | mitigate | Every count in `test/live_tree_test.go` is a literal measured at authoring time; this repo cross-checked against ROADMAP bullets; text-mode asserts a real phase name | closed |
| T-03-28 | Denial of service (signal) | Live-tree test failing the suite where the external tree is absent | low | accept | Env-gated (`EFX_RECAP_LIVE_TREE`), skips with a naming message; the unconditional this-repo test keeps criterion 4 covered. See Accepted Risks Log. | closed |
| T-03-SC | Tampering | Go module fetch (`go.yaml.in/yaml/v3`) | high | mitigate | RESEARCH Package Legitimacy Audit verdict OK; module pinned exactly at `v3.0.4`; `GOPROXY=off go mod tidy && go build` proven exit 0 (offline gate in every task's verification) | closed |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on (`high`) count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-03-01 | T-03-28 | The efx-mux predecessor tree lives outside this repository, so CI cannot own the path. Making the live-tree test unconditional would make the suite unrunnable on any other machine; the committed fixture encodes the shape and the unconditional this-repository test keeps RECAP-01 criterion 4 covered on every run. | Project decision (discuss-phase D-11 / plan 03-05) | 2026-09-14 |

*Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-09-14 | 29 | 29 | 0 | /gsd-secure-phase 3 (ASVS L1, grep-depth; short-circuit: threats_open 0 + plan-time register) |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-09-14
