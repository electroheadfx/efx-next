---
phase: "02"
slug: "live-log-view"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-09-14"
---

# Phase 02 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.

This phase adds the interactive TUI: a keyboard-driven, alternate-screen log view with a live
follower, horizontal pan, narrow-pane tiers, a search prompt and OSC 52 copy. It remains a
strictly read-only, single-user local tool. The new boundaries are the terminal input path (keys
and the typed query), the follower goroutine bridging into the event loop, the pane size driving
layout, and one egress path — the clipboard. The posture is unchanged from Phase 1: the tool
cannot be made to write to the repository, cannot be made to emit attacker-controlled bytes to
the terminal, and cannot be made to run git with attacker-shaped arguments.

Register authored at plan time (all six plans carry a `<threat_model>` block) and verified at
ASVS level 1 (grep-depth control presence) with behavioural evidence from the full test suite,
the `-race` runs and the PTY tests. Because `threats_open: 0`, `register_authored_at_plan_time:
true` and `asvs_level == 1`, the deep auditor pass was correctly short-circuited per the
secure-phase workflow; the evidence cited below was re-derived directly from the implementation
during this audit (2026-09-14).

**ID scope.** The `T-02-xx` ids below are the ones declared by this phase's own plan registers
(`02-01-PLAN.md` … `02-06-PLAN.md`). The `T-02-xx` rows recorded in `01-SECURITY.md` belong to
Phase 1's plan threat models and are a separate series — the two must not be conflated.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| terminal input → `Update` | Every keypress is untrusted input, including the typed search query and pasted text into the prompt. | User-controlled keystrokes / query text |
| query text → git argv | The filter string crosses from the prompt into a git subprocess argv via the exclusive builder in `internal/git`. | Untrusted query string |
| git stdout → parser | Everything git returns is untrusted (subjects, authors, refs, the graph prefix) — unchanged from Phase 1, now flowing into rows and the pinned gutter. | Untrusted repository content |
| follower goroutine → event loop | The follower emits windows into the unbuffered `Program.Send` channel from its own goroutine; the model's follower handle is mutable (query, limit, rebuild). | Windows and error values |
| sanitized model → frame assembly | Rows, gutter, counter and footer are assembled per window from the sanitized model; `render.Style` is the only styling path. | Sanitized content + styling |
| pane size → layout | Width/height arrive from the terminal and select the tier and guard branches. | Untrusted integers |
| selected hash → clipboard (OSC 52) | The one egress path: `y` emits a clipboard sequence built from the selected commit's object name. | Selected 40-char hash |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-02-01 | Tampering / Spoofing | `internal/tui/view.go` row assembly | high | mitigate | Styling is reconstructed from the sanitized `log.Commit` fields through `render.Style` (6 call sites in `row.go`, 2 in `view.go`, 4 in `model.go`); the graph prefix is the only verbatim git text and passed `graphPrefix` validation + `Sanitize` at the parse boundary (`internal/log/parse.go:113–124`, `:114`). No git-produced SGR byte is forwarded. Pinned by `TestBuildRows`, `TestRowMapping`. | closed |
| T-02-02 | Denial of service (usability) | Terminal left in raw mode / alt screen on panic or SIGINT | high | mitigate | `AltScreen` is set on every returned `tea.View` (`view.go:87`); panic catching stays at its default; `defer m.Close()` runs on every return path; the exit table matches `tea.ErrProgramPanic` before `tea.ErrInterrupted` (`main.go`). Pinned by `TestTerminalRestore` (PTY, via `/usr/bin/script`). | closed |
| T-02-03 | Denial of service | Goroutine / fd leak from the follower bridge | high | mitigate | The follower is started only from `Init()`'s command goroutine (`model.go:369–372`), assigned under a mutex, and closed via `defer` on every exit path; `Program.Send` is cancellation-aware. Pinned by the leak-sensitive `-race` run and `TestRetryRebuild`. | closed |
| T-02-04 | Information disclosure | Untrusted-shaped error text entering the frame | medium | mitigate | Only fixed literals render in the banner (`bannerLong`/`bannerShort`, `view.go:55–56`); the underlying error is stored and reaches the user through stderr on exit only. Pinned by `TestBanner`, `TestBannerWidth`. | closed |
| T-02-05 | Denial of service | Unstable `View()` burning CPU while idle | high | mitigate | Row strings and relative labels are computed when a window arrives, never during frame assembly; `render()` reads no clock. Pinned by `TestTUIByteStableRender` (`model_test.go:200`), which asserts byte-identity across consecutive renders. | closed |
| T-02-06 | Tampering | `AltScreen` / terminal lifecycle misconfiguration | medium | mitigate | `AltScreen` is set on every returned `tea.View` (`view.go:87`), so no code path can render one frame outside the alt screen; no field of the returned view enables mouse reporting. | closed |
| T-02-07 | Tampering | argv flag injection through the search query | high | mitigate | All git argv is constructed exclusively in `internal/git`; the query reaches it as a `--grep=`/`--author=`/path value, never as a flag. Pinned by `TestSearchArgs` (asserts the exact argv shape) and `filter_test.go:119–144`. | closed |
| T-02-08 | Denial of service | ReDoS via `--grep` / `--author` | high | mitigate | Searches run with `--fixed-strings` (`internal/tui/filter.go:21`), so a typed `.` is a period and a typed `*` an asterisk; the query is never a regex engine input. Pinned by `filter_test.go:135,144`. | closed |
| T-02-09 | Tampering | Data race between the UI goroutine and the follower loop | medium | mitigate | Query/budget mutation and the follower handle are mutex-guarded (`model.go` follower seam); `go test ./internal/follow/ -race -count=1` green (2026-09-14). | closed |
| T-02-10 | Tampering | Graph prefix spoofing after widening the alphabet | low | mitigate | `graphPrefix` validates against git's fixed drawing alphabet (`parse.go:21`, `:113–124`) and sanitizes; anything outside it degrades to inert text. Pinned by `TestGraphPrefix`. | closed |
| T-02-11 | Denial of service | Unbounded extraction if a filter is combined with a growing budget | medium | mitigate | Every extraction carries a bounded budget (`skip+limit`, grown only on an explicit fill decision); a filter does not lift the bound. Pinned by `TestGrownBudget`, `TestInitialBudget`. | closed |
| T-02-12 | Denial of service | Unbounded re-extract loop from the fill/auto-load decision | medium | mitigate | The fill decision is gated (`needsFillRequest` + root latch): at most one load in flight, no re-arm after the root is reached. Pinned by `TestNeedsFilling`, `TestAutoLoad`, `TestRootReached`, `TestLoadInFlight`. | closed |
| T-02-13 | Denial of service | Deadlock or goroutine leak from a refresh issued inside `Update` | high | mitigate | `Update` never performs I/O: refresh and rebuild return `tea.Cmd`s whose work runs on its own goroutine (`model.go:1224–1239` `refreshCmd` → `go m.refreshNow()`; loads via `requestLoad`, `model.go:629`), so the unbuffered `Program.Send` can never deadlock the event loop. Pinned by the `-race` suite and the review fix recorded in `02-REVIEW-FIX.md`. | closed |
| T-02-14 | Denial of service (usability) | A degenerate pane size producing a zero or negative extraction budget | medium | mitigate | The guard branch is first in `render()` (`view.go:100`, `minWidth = 24`, `minHeight = 4`, `view.go:19–27`): below the floor the log is replaced by the guard copy, and the initial `W=0/H=0` frame is correct rather than a panic. Pinned by `TestGuard` + `guard-10x2`/`guard-20x3` fixtures. | closed |
| T-02-15 | Tampering | Row text assembled outside the sanitized model | high | mitigate | `buildRows` consumes only `log.Commit` fields (all `Sanitize()`-applied at parse: `parse.go:100–102`, raccord `:67`, prefix `:114`); no render path touches raw git bytes. Pinned by `TestBuildRows`, `TestRowMapping`. | closed |
| T-02-16 | Information disclosure | A git error string reaching the frame | medium | mitigate | Errors are stored on the model and rendered only through the fixed banner literals; the error text itself leaves via stderr on exit. Pinned by `TestBanner`. | closed |
| T-02-17 | Tampering / Spoofing | Graph text carrying escape bytes into the pinned gutter | high | mitigate | The gutter is built from the validated graph prefix + styled fields, never raw bytes; adversarial content (CSI, OSC title, OSC 52, OSC 8, TAB, C1) is driven end-to-end by `TestHostileRepositoryContentStaysInert` (`test/hostile_test.go:55`). Pinned by `TestGutter`, `TestPadContent`. | closed |
| T-02-18 | Denial of service (usability) | A wrong pad length silently hiding the tail of a long line | high | mitigate | The pad arithmetic is proven by `TestPadContent` and the pan-reachability proof (`TestPanReachability`): the maximum pan offset exposes the true line end. | closed |
| T-02-19 | Denial of service (usability) | A footer wider than the pane wrapping the frame | medium | mitigate | The hint ladder drops whole entries by documented order (`keys.go:117–124`); the footer is exactly one row at every covered tier. Pinned by `TestFooterFits`, `TestHintLadder` + tier goldens. | closed |
| T-02-20 | Tampering | Tier collapse losing a field silently | low | mitigate | Tier selection is width-keyed (`tierFullWidth = 45`, `view.go:23–27`) and each tier's full frame is byte-compared against committed goldens (`compact-30x10`, `compact-44x20`, `full-45x24`). Pinned by `TestTier`, `TestGolden`. | closed |
| T-02-21 | Denial of service | Unbounded work per keypress from a rebuild | low | mitigate | Pan and movement operate on already-rendered rows (no extraction, no git fork); a rebuild is reachable only through `r`. Pinned by `TestPanKeys`, `TestPanCounter`. | closed |
| T-02-22 | Denial of service | A per-frame-varying `View()` from the ticker turning the renderer into a 60 fps write loop | high | mitigate | The ticker is label-only (`live.go:31–46`): one message per tick, no git, no extraction, no refresh gating, and the model mutates only on a real label change — so an unchanged tick leaves `View()` byte-identical. Pinned by `TestLabelTick`, `TestTUIByteStableRender`. | closed |
| T-02-23 | Information disclosure | A git/watcher error string rendered in the banner | medium | mitigate | Same fixed literals as T-02-04; the degraded/reduced-coverage announcements are fixed strings with width-keyed variants. Pinned by `TestDegraded`, `TestReducedCoverage`. | closed |
| T-02-24 | Denial of service (usability) | A dead watcher silently leaving a stale view with no signal | high | mitigate | A degraded or dead watch set announces itself and `r` rebuilds the follower as the escape hatch; no silent-stale state exists. Pinned by `TestDegraded`, `TestReducedCoverage`, `TestRetryRebuild`. | closed |
| T-02-25 | Denial of service | Goroutine/fd leak from repeatedly rebuilding the follower | medium | mitigate | `Close()` runs before the replacement is built; the rebuild is reachable only through `r`; the `-race` run covers concurrent handle access (`02-05-SUMMARY.md` Threat Flags). Pinned by `TestRetryRebuild`. | closed |
| T-02-26 | Denial of service | Deadlock from a rebuild or refresh issued inside `Update` | high | mitigate | Same seam as T-02-13: the rebuild is a command on its own goroutine, never inline in the event loop. Pinned by `TestRetryRebuild` + the `-race` suite. | closed |
| T-02-27 | Tampering | argv flag injection through the prompt | high | mitigate | The prompt produces a parsed spec (kind + literal string); argv is built exclusively in `internal/git` from literal flags — a flag-shaped query cannot become a flag. Pinned by `TestParseQuery`, `TestSearchArgs`. | closed |
| T-02-28 | Denial of service | ReDoS or a full-history match from a regex-looking query | high | mitigate | `--fixed-strings` on the prompt path too; the prompt-path assertion is pinned in `filter_test.go`. Pinned by `TestParseQuery`. | closed |
| T-02-29 | Information disclosure | Clipboard exfiltration via OSC 52 | medium | mitigate | `y` emits `tea.SetClipboard(c.Hash)` for the selected commit only, on explicit keypress, with no repository-controlled content (`model.go:1086–1105` `copyHash`); the confirmation string is the fixed short form and clears on any state change (`clearCopy`). Pinned by `TestCopyHash`, `TestCopyCleared`. | closed |
| T-02-30 | Spoofing | A hostile query string rendering escapes into the prompt line or the footer marker | high | mitigate | The boundary normalizer strips control bytes from the query before it reaches the prompt line or the marker, and the marker is rendered from the parsed spec, never from raw input. Pinned by `TestFilterMarker`, `TestHostileRepositoryContentStaysInert`. | closed |
| T-02-31 | Denial of service | A second traversal per keypress (as-you-type) burning CPU | medium | mitigate | The `searching` guard admits one traversal in flight — a second Enter is a no-op (`model.go:208–211`); typing never triggers a traversal. Pinned by `TestSearchInFlight`. | closed |
| T-02-SC | Tampering | Go module fetch (Charm v2 set + `x/ansi`) — declared once per plan, one module set | high | mitigate | `go.mod` pins exactly `charm.land/bubbletea/v2 v2.0.9`, `charm.land/bubbles/v2 v2.2.1`, `charm.land/lipgloss/v2 v2.0.5`, `github.com/charmbracelet/x/ansi v0.11.7` — re-verified with `go list -m` on 2026-09-14; the `GOPROXY=off` build passed at execution, so the set resolves from the local cache (no new fetch surface); all four were vetted in the RESEARCH package-legitimacy audit and are present in `.claude/CLAUDE.md`'s stack tables. No `[ASSUMED]`/`[SUS]`/`[SLOP]` module entered the diff. | closed |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|

*No accepted risks. Accepted risks do not resurface in future audit runs.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-09-14 | 32 | 32 | 0 | Claude (orchestrator, ASVS L1 control-presence audit; register re-derived from all six PLAN `<threat_model>` blocks, controls re-confirmed by grep and targeted test runs — full suite, `-race` on `internal/tui` and `internal/follow`, module pins) |
| 2026-09-14 | 32 | 32 | 0 | Claude (orchestrator, ASVS L1 re-audit on `/gsd-secure-phase 2`; register re-derived from the six PLAN `<threat_model>` blocks, statuses re-confirmed unchanged, controls re-checked by grep — argv builder, tier guard, AltScreen, copyHash, query normalizer, root latch; full suite and `-race` on `internal/tui`/`internal/follow` green; no `.go` change since 95365eb) |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-09-14
