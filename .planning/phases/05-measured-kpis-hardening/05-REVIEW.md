---
phase: 05-measured-kpis-hardening
reviewed: 2026-09-15T14:38:05Z
depth: standard
files_reviewed: 60
files_reviewed_list:
  - cmd/efx-next/main.go
  - go.mod
  - go.sum
  - internal/follow/follow.go
  - internal/git/blobs.go
  - internal/git/blobs_test.go
  - internal/git/head_tree.go
  - internal/git/head_tree_test.go
  - internal/git/log.go
  - internal/git/status.go
  - internal/git/status_test.go
  - internal/measured/classify.go
  - internal/measured/classify_test.go
  - internal/measured/config.go
  - internal/measured/config_test.go
  - internal/measured/exclude.go
  - internal/measured/exclude_test.go
  - internal/measured/language.go
  - internal/measured/language_test.go
  - internal/measured/loc.go
  - internal/measured/loc_test.go
  - internal/measured/model.go
  - internal/measured/runner.go
  - internal/measured/runner_test.go
  - internal/measured/testdata/config-both/.efx-next.yaml
  - internal/measured/testdata/config-build/.efx-next.yaml
  - internal/measured/testdata/config-malformed/.efx-next.yaml
  - internal/measured/testdata/config-none/README.md
  - internal/measured/testdata/locfix/README.md
  - internal/tui/buildpage.go
  - internal/tui/keys.go
  - internal/tui/keys_test.go
  - internal/tui/live.go
  - internal/tui/live_test.go
  - internal/tui/measuredstate.go
  - internal/tui/measuredstate_test.go
  - internal/tui/model.go
  - internal/tui/model_test.go
  - internal/tui/recap.go
  - internal/tui/recap_test.go
  - internal/tui/soak_test.go
  - internal/tui/testdata/golden-buildoutput-80x24.golden
  - internal/tui/testdata/golden-recap-kpi-clear-80x24.golden
  - internal/tui/testdata/golden-recap-measured-45x24.golden
  - internal/tui/testdata/golden-recap-measured-80x24.golden
  - internal/tui/testdata/golden-recap-measured-build-80x24.golden
  - internal/tui/testdata/golden-recap-root-80x24.golden
  - internal/tui/testdata/golden-recap-stale-80x24.golden
  - internal/tui/testdata/golden-recap-updating-80x24.golden
  - internal/tui/view.go
  - internal/watch/watch.go
  - README.md
  - test/cli_contract_test.go
  - test/harness_test.go
  - test/live_tree_test.go
  - test/network_test.go
  - test/orphan_test.go
  - test/readonly_test.go
  - test/worktree_root_test.go
findings:
  critical: 2
  warning: 4
  info: 2
  total: 8
status: issues_found
---

# Phase 05: Code Review Report

**Reviewed:** 2026-09-15T14:38:05Z
**Depth:** standard
**Files Reviewed:** 60
**Status:** issues_found

## Summary

Phase 05 is a large, unusually disciplined body of work. The measured side separates
values from I/O cleanly, the runner's process-group kill and bounded reader are correct,
the config loader's three-way absent/malformed/unreadable distinction is sound, the git
batch framing gets the "missing" reply's missing delimiter right, and the TUI keeps the
"renderer derives nothing" rule (rows are strings composed on the update goroutine, so
`View` reads no clock). I found no injection, traversal, secret, or process-lifecycle
defect, and no false statement in the code's own comments except where noted.

The defects I can prove are all of one family: **the phase promises a surface it did not
build**. Two user-facing contracts are silently unimplemented — configured `exclude`
entries cannot match files (the README's own `"*.pb.go"` example), and a configuration the
loader refused is stated nowhere, though both the README and the loader's doc say it is.
Four smaller gaps carry the same shape: values that exist precisely so the reader can be
told something (`Result.TruncatedLines`, `measured.err`, `measured.locErr`) travel to the
TUI and are never rendered, and `Runner.Run` can mislabel why a run stopped.

Not re-reported (known and recorded): the 45x24 measured-row wrap with no root scroll key
(`.planning/WINDOWS.md`), `recapBreadcrumb`'s `log.Sanitize` call (Phase-4 mitigation),
the untracked `.planning/milestone.lock`, and `internal/measured/model.go`'s stale "no I/O"
package doc (`05-deferred-items.md`).

## Narrative Findings (AI reviewer)

Eight findings: 2 Critical, 4 Warnings, 2 Info. Every one below was confirmed against the
current source; the two Critical findings were additionally checked against the shipped
README, the loader's own error text, and the test suite (neither is covered by any test,
which is why both are green).

## Critical Issues

### CR-01: Configured `exclude` entries can never match a file, though the README and the loader advertise `"*.pb.go"`

**File:** `internal/measured/exclude.go:187-191`, `internal/measured/exclude.go:207-216`, `internal/measured/exclude.go:280-302`; `internal/measured/config.go:325`; `README.md:46`, `README.md:64-66`
**Severity:** BLOCKER

**Issue:** Every configured entry is reduced by `newPattern`, which splits the string on
`/` into path *components* (`newPattern`, `exclude.go:207-216` — no glob expansion
anywhere), and the configured stage matches those components against
`dirSegments(path)` — the path's components *minus the file's own name*
(`exclude.go:281`, `exclude.go:296-300`). A configured entry therefore can only ever
name a directory. The consequence is that the exact example the project ships in two
places does nothing:

- `README.md:46` — `exclude: ["vendor/", "*.pb.go"]`
- `README.md:64-66` — "a trailing `/` matches a directory, anything else matches path
  components or globs (`"*.pb.go"`)"
- `internal/measured/config.go:325` — the loader's own refusal message repeats the same
  example: `e.g. [vendor/, "*.pb.go"]`

Trace, with the README's own entry: for `exclude: ["*.pb.go"]`, `newPattern` yields
`parts = ["*.pb.go"]`; for the path `api/service.pb.go`, `dirSegments` yields `["api"]`;
`pattern.matches(["api"])` compares `"api"` against `"*.pb.go"` and returns false. For a
root-level `service.pb.go`, `dirSegments` yields `[]` and the `len(p.parts) > len(segs)`
early return fires. The rule matches nothing, ever, and `strings.Contains(base, "*")` is
never consulted by `Path`. No diagnostic is produced: the user's files are counted, and
the measured line says nothing about it — so KPI-02's transparency promise is inverted
(the tool reports the omissions it chose and stays silent about the one the user asked
for).

The gap is green in the suite: `internal/measured/exclude_test.go:160-179` exercises only
directory-shaped configured entries (`"spikes/"`, `"tools/fixtures/"`), and the only
`"*.pb.go"` case (`exclude_test.go:113-121`) is in the *built-in suffix* group. Neither
`README.md`'s nor `config.go`'s example is tested, which is why the contradiction shipped.

**Fix:** Teach the chain to apply file-shaped entries to the basename, next to the
built-in suffix stage. In `NewExcluder` (`exclude.go:187-191`):

```go
for _, entry := range cfg.Exclude {
	// A trailing slash names a directory; anything else names a file-shaped
	// rule, applied to the basename the way DefaultExcludeSuffixes are.
	if !strings.HasSuffix(entry, "/") && strings.Contains(baseName(entry), "*") {
		e.fileRules = append(e.fileRules, suffixRule{
			name:    entry,
			literal: strings.TrimPrefix(baseName(entry), "*"),
		})
		continue
	}
	if p, ok := newPattern(entry); ok {
		e.configured = append(e.configured, p)
	}
}
```

and match `e.fileRules` against `baseName(path)` in `Path` (before `e.configured`, so a
configured file rule is reported under the user's own spelling). Then add the case the
README advertises to `exclude_test.go`'s configured-entry table. If instead the intent is
that configured entries are directories only, then `README.md:64-66` and
`config.go:325` must both stop advertising the glob example — shipping documentation
that contradicts the binary is the defect, whichever side is fixed.

### CR-02: A malformed or unreadable `.efx-next.yaml` is never stated on any surface

**File:** `internal/tui/model.go:445-456`; `internal/tui/measuredstate.go:144-154`; `internal/tui/measuredstate.go:627-630`; `README.md:69-71`; `internal/measured/config.go:52-59`
**Severity:** BLOCKER

**Issue:** `m.measured.configErr` is written in two places (`model.go:448`, `model.go:455`)
and read **nowhere** in production code. I verified this by grepping the whole module: the
only readers are `internal/tui/keys_test.go:213` and `:244`, which assert that the field is
set and that no bindings follow — never that anything is shown. Every surface that could
carry the fact is silent: `view.go` (footer and help overlay), `live.go` (`banner`),
`recap.go` (body and rows) and `buildpage.go` contain no reference to it.

That is precisely the behaviour three shipped statements forbid:

- `README.md:69-71` — "When the file is **present but unusable**, the problem is stated
  rather than silently ignored — you asked for the feature by writing the file, so a file
  the loader refused is a fact worth telling you."
- `internal/measured/config.go:56-59` — "It is the opposite of absence for the caller: the
  user asked for the feature by writing the file, so a malformed one is a problem to state
  rather than a surface to hide."
- `internal/tui/model.go:440-444` — "the failure is retained for the recap's surface to
  state while the default map stays in place."

The user-visible result of a typo is indistinguishable from a repository that has no
configuration at all. Two concrete triggers, both reachable from the README's own
examples:

1. `build: go build ./...` (a single string — refused on purpose by D-02,
   `config.go:296-300`): `Load` returns `ErrConfigMalformed`, `keyMapFor` is never
   called, no `B` key exists, no measured row exists, and no sentence says why.
2. `error_pattern: '^(FAIL'` (an uncompilable regexp): the loader accepts it by shape
   (`patternValue` stops at the shape, by design) and `measured.NewRunner` refuses it at
   `configureMeasured` (`measuredstate.go:295-299`), so `cerr` lands in `configErr` with
   the same silence.

The failure also compounds: `deriveLoc` (`measuredstate.go:627-630`) re-loads the
configuration on every walk and returns that error when it cannot be read, so the walk
fails every time and the code figure is silently absent as well — into `locErr`, which is
likewise never read (see WR-01).

**Fix:** Add the row. The precedent is already in the file the reader is looking at —
`recap.go:51` defines `recapLoadError = "could not read the project root - r retries"`,
rendered by `recapBody` at `recap.go:707-708` for `recap.failed`. Do the same for the
configuration, in `recapBody` (`recap.go:705-718`) or as the footer banner `live.go`
already provides for `followErr`/`planningErr`:

```go
case m.measured.configErr != nil:
	return recapTextRows(render.Style(
		measured.ConfigFileName+" could not be read - fix it and relaunch",
		render.SGRDim, m.profile.Enabled))
```

Order it after the `!m.recap.valid` states so a still-loading project is not warned about
a file it may not have (`configErr` is set once, in the constructor, so the two states
cannot interleave). If the surface is deliberately deferred to a later plan, then
`README.md:69-71` and `model.go:440-444` must be withdrawn in the same change — the
current state ships a promise the binary does not keep.

## Warnings

### WR-01: A failed git-state refresh or walk leaves the previous figure on screen with nothing to say so

**File:** `internal/tui/model.go:764-770`, `internal/tui/model.go:797-803`; `internal/tui/measuredstate.go:91-102`
**Severity:** WARNING

**Issue:** `m.measured.err` and `m.measured.locErr` are written on the two failure paths
and, like `configErr`, read only by tests (`measuredstate_test.go:182-231`, `:439-456`
assert retention, never rendering). The keep-last-good discipline they implement is
correct — a figure the reader is looking at is not blanked by a refresh that could not
run — but the reader is never told the refresh failed. The visible outcome is a stale
figure with only its age to distinguish it: once `measuredStaleAfter` (5 min,
`recap.go:1467`) passes, the git row shows `stale` (`recap.go:1713-1715`) whether the
cause was age or a traversal that keeps failing, and `r` re-dispatches without saying
whether the last attempt worked.

I weigh this as a WARNING rather than a BLOCKER because `err`'s own doc states the
deferral ("retained so a later plan can state the shortfall", `measuredstate.go:91-94`) —
a recorded decision rather than a broken promise. `locErr`'s doc (`measuredstate.go:96-102`)
does not record one, and the walk is the expensive figure: a user who presses `r` and sees
nothing change has no way to learn why.

**Fix:** State it on the same line family that already carries the shortfall. `measuredLocRow`
already appends `recapLocShortfall(res)` for the walk's own omissions (`recap.go:1555-1558`);
add the failure as a sibling clause composed in `refreshMeasuredAges` from
`m.measured.locErr`/`m.measured.err` (`live.go:101-113`), e.g. a dim ` · last refresh failed`
suffix on the affected row only. If the deferral is intentional, say so in `locErr`'s doc
the way `err`'s does, so the next reader does not have to grep to discover it.

### WR-02: `Runner.Run` reports the caller's own expired deadline as `TimedOut`

**File:** `internal/measured/runner.go:219`, `internal/measured/runner.go:284-288`
**Severity:** WARNING

**Issue:** `runCtx` is derived from the caller's context with the runner's own timeout
(`runner.go:219`), so `runCtx.Err()` is `context.DeadlineExceeded` when *either* deadline
fired. The outcome switch tests `errors.Is(runCtx.Err(), context.DeadlineExceeded)` first
(`runner.go:284`) and, on a hit, returns `TimedOut = true` with a **nil error** — the
branch that D-04 exists to make readable as "stopped by the bound you configured". A
caller that passes a context with an earlier deadline therefore gets a run reported as
"stopped by its timeout", rendered to the user as `runTimedOut = "timed out"`
(`recap.go:1444`, `recap.go:1681-1682`, `buildpage.go:96-98`) — a statement about a bound
that did not fire, with no error for the caller to distinguish it by. The same branch also
absorbs a `WaitDelay` expiry (`groupWaitDelay`, `runner.go:41`), i.e. "a descendant still
held the pipe", as a clean timeout outcome.

No in-tree caller passes a deadline today (`m.measuredCtx` is `context.WithCancel` of the
program's context, `model.go:415`), so this is latent — but `TimedOut` is a field the
interface states as fact, which is what makes a false positive here worth fixing now.
`TestRunnerNoOrphanOnClose` (`runner_test.go:362-394`) covers cancellation, not a
caller-supplied deadline, which is why the mislabel is green.

**Fix:** Distinguish the two deadlines by asking whether the caller's context is still
live:

```go
case ctx.Err() == nil && errors.Is(runCtx.Err(), context.DeadlineExceeded):
	// The parent was still live, so the deadline that fired is the runner's own.
	result.TimedOut = true
	return result, nil
```

Every other case falls through to the existing `runCtx.Err() != nil` branch
(`runner.go:290-293`), which already returns the cancellation error, so the cancel
behaviour and `TestRunnerNoOrphanOnClose` are unchanged. Add a case with a
caller-supplied deadline to pin it.

### WR-03: `recapRows` indexes `Phases` with a function that can return -1

**File:** `internal/tui/recap.go:729-732`, `internal/tui/recap.go:745-768`
**Severity:** WARNING

**Issue:**

```go
case recapLevelPlan:
	if i := m.recapPlanIndex(); i >= 0 {
		return m.recapPlanBody(m.recap.model.Phases[m.recapPhaseIndex()].Plans[i])
	}
```

The guard that makes `i` safe is the one `recapPlanIndex` derived internally, and the
index used at the call site is a **second** call to `recapPhaseIndex()`, whose contract is
"or -1 when the model no longer carries it". The two calls agree only because nothing
mutates `m.recap.model` between them — an invariant no type enforces and no comment
states. `recapReanchor` (`recap.go:789-800`) exists precisely because a refresh can
remove a phase or a plan under a reader, and `recapPlanIndex` returns -1 in exactly that
case, so this is the code path where the two lookups could diverge. A `Phases[-1]` panic
inside `View` takes the program down on a key press — T-05-19's class, which the measured
side's nil-language design (`language.go:54-59`) was written to avoid.

Not reachable today (the calls are adjacent and mutation-free), which is why this is a
WARNING and not a Critical.

**Fix:** Capture the phase index once, in the form the sibling `recapLevelPhase` branch
already uses:

```go
case recapLevelPlan:
	pi := m.recapPhaseIndex()
	if pi < 0 {
		break
	}
	if i := m.recapPlanIndex(); i >= 0 {
		return m.recapPlanBody(m.recap.model.Phases[pi].Plans[i])
	}
```

### WR-04: A run's truncated diagnostics are never stated, though the field exists to state them

**File:** `internal/measured/runner.go:103-109`; `internal/tui/buildpage.go:48-74`; `internal/tui/measuredstate.go:270-277`
**Severity:** WARNING

**Issue:** `Result.TruncatedLines` is counted (`runner.go:339-341`), carried
(`runner.go:275`) and **read by nothing in the interface** — grep finds it in
`internal/measured/runner.go` and its tests only. Its own doc states the contract it does
not meet: "this field is what keeps the cut from being invisible: a count derived from a
line the reader could only partly hold is a count whose evidence was shortened, and the
caller is told so (T-05-14)". The output page, the one surface that renders a run's
evidence, states the outcome, the retained lines and the dropped count
(`buildPageRows`, `buildpage.go:48-74`; `buildPageOmission`, `buildpage.go:113-115`) and
never mentions that any retained line was cut at `MaxLineBytes`.

The asymmetry is instructive: the walk's equivalent qualifier *is* rendered —
`recapLocShortfall` includes `partial` (`recap.go:1775`) — so the section can qualify its
code figure for evidence it could not read in full, while the run line and its page
cannot. A reader looking at a 64 KiB-truncated diagnostics list has no signal that the
needle may be past the cut.

**Fix:** Add the clause beside the omission notice in `buildPageRows`:

```go
if r.res.TruncatedLines > 0 {
	rows = append(rows, recapTextRows(m.buildPageDim(fmt.Sprintf(
		"%d %s shortened to %d bytes", r.res.TruncatedLines,
		errorNoun(r.res.TruncatedLines), measured.MaxLineBytes)))...)
}
```

and consider the one-word form on the measured line (`measuredRunRow`, `recap.go:1622-1644`)
so the fact reaches the reader before they open the page.

## Info

### IN-01: `hasOverlongLine`'s parameter shadows the `cap` builtin

**File:** `internal/measured/loc.go:157`
**Severity:** INFO

**Issue:** `func hasOverlongLine(content []byte, cap int) bool` shadows the predeclared
`cap`. The function is short and never calls it, so nothing is wrong today, but a reader
editing the loop to grow a slice would find the builtin silently unavailable — and
`cap` also reads as "the cap on a buffer", which is not what the value is (it is
`scannerCap`, the threshold to compare against).

**Fix:** Rename the parameter to `limit` at the declaration and both call sites
(`loc.go:161`, `loc.go:163`, `loc.go:191`). The `>=` boundary itself is deliberate and
documented (`loc.go:143-156`) and should not change.

### IN-02: Symlinks and gitlinks leave the figure with no record, against the result's own exhaustiveness claim

**File:** `internal/git/head_tree.go:34-38`, `internal/git/head_tree.go:72`; `internal/measured/loc.go:66-70`, `internal/measured/loc.go:208-211`
**Severity:** INFO

**Issue:** `HeadTree` yields only modes `100644`/`100755`, so a tracked symlink (`120000`)
and a gitlink (`160000`, a submodule) are dropped before the chain sees them. That is the
right call for counting (a symlink's blob is a path string, not lines), and `head_tree.go`
documents it. The problem is the claim on the other side: `loc.go` states that "Every way
a file can fall out of the totals is recorded in the result: kept out by a rule, of no
resolvable language, unreadable, or readable only in part" (`loc.go:208-211`), and
`LOCResult`'s doc presents the four lists as the transparency requirement made structural
(`loc.go:66-70`). A submodule path falls out of the totals in a fifth way that appears in
none of the four lists, so the measured line's `left out:` clause is not the complete
account it reads as. Impact is transparency only — the numbers are right.

**Fix:** Either widen the claim (`loc.go:208-211`: add "a symlink or gitlink is not a
regular file and is not offered as one — see `git.HeadTree`") or record the omission as a
fifth value the way the other four are, so a renderer that wants to state it can. The doc
correction is the cheap, sufficient fix.

---

_Reviewed: 2026-09-15T14:38:05Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
