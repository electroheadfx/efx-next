---
phase: 05-measured-kpis-hardening
reviewed: 2026-09-15T16:33:19Z
depth: standard
files_reviewed: 14
files_reviewed_list:
  - README.md
  - internal/measured/exclude.go
  - internal/measured/exclude_test.go
  - internal/measured/loc_test.go
  - internal/measured/runner.go
  - internal/measured/runner_test.go
  - internal/tui/buildpage.go
  - internal/tui/keys_test.go
  - internal/tui/live.go
  - internal/tui/measuredstate.go
  - internal/tui/measuredstate_test.go
  - internal/tui/model.go
  - internal/tui/recap.go
  - internal/tui/recap_test.go
findings:
  critical: 0
  warning: 2
  info: 4
  total: 6
status: issues_found
---

# Phase 05: Code Review Report

**Reviewed:** 2026-09-15T16:33:19Z
**Depth:** standard
**Files Reviewed:** 14
**Status:** issues_found

## Summary

Incremental review of the delta since `1997ccca843ae88ff32cf299a3c0d149dfe509f8` (1997ccc) on
`gsd/phase-05-measured-kpis-hardening`: the three gap-closure plans 05-08 (the recap states a
refused configuration and a failed refresh), 05-09 (file-shaped `exclude` entries honoured by a
fourth chain stage), and 05-10 (the runner's two deadlines told apart, the plan-level phase
lookup resolved once, `Result.TruncatedLines` reaching the output page). Those plans close the
prior phase review's CR-01, CR-02 and WR-01 through WR-04, and all six repairs hold under
reading: the truncation notice's `measured.MaxLineBytes` matches `lineReader.next()`'s cap
exactly, the fourth exclusion stage is appended after `configured` so no path's reported rule
changed, the `errRunTimeout` sentinel is compared through `context.Cause` and is the only path
that sets `TimedOut`, and the epoch guards remain the first statement of every measured arm, so
a superseded failure cannot raise a clause.

No critical findings. Two warnings: the rewritten `exclude` paragraph understates what a
configured entry does (every entry is still a directory run at any depth, which is silent
over-exclusion), and `Runner.Run` states a rule it only implements for a zero exit, so a
non-zero exit racing the bound is reported as `timed out`. Four info items, none of them
behavioural on their own.

Verification run: `go test ./internal/measured/ ./internal/tui/` both ok, `go vet ./...` clean.
The prior review's IN-01 (the `cap` parameter shadowing the builtin, `internal/measured/loc.go:157`)
is still present and is outside this delta's files; IN-02 (symlinks and gitlinks) is likewise
untouched by 05-08/09/10.

## Narrative Findings (AI reviewer)

## Warnings

### WR-01: The `exclude` paragraph now reads as a file-only grammar, but every entry is still a directory run at any depth

**File:** `README.md:64-68` (code: `internal/measured/exclude.go:225-233`, `:494-498`, `:139-145`)
**Issue:** The pre-delta sentence named both readings ("a trailing `/` matches a directory,
anything else matches path components or globs"). The replacement enumerates three shapes — a
trailing slash names a directory, a `*`-leading last component names files, "any other entry
names a file by its own name" — and a reader now concludes that `exclude: ["vendor"]` names a
file called `vendor`. The chain still does what it always did: `NewExcluder` passes every entry
through `newPattern` into `e.configured`, and `Path` tries `e.configured` before `e.files`, so
`["vendor"]` leaves out the entire `vendor` tree wherever it sits, and `["dist"]` does the same
to every `dist` directory. The over-exclusion is invisible in the figure it shortens, and it is
invisible in the reported rules too: a file excluded by the directory reading reports `vendor`,
which the new paragraph says means a file. The README's own configuration line (`README.md:46`,
`exclude: ["vendor/", "*.pb.go"]`) cannot reveal this, because the built-in `vendor/` rule fires
first on that path (`TestLocREADMEExample` records that masking honestly).
**Fix:** State both readings in the paragraph, e.g. after the first sentence:
```markdown
**`exclude`** leaves paths out of the lines-of-code figure. Every entry is also read as a
directory name, so `vendor` leaves out everything under any directory called `vendor` at any
depth — write the trailing `/` when that is what you mean and the three rules below otherwise.
A trailing `/` names a directory and matches it at any depth. ...
```
If the file-only reading is the one that should be offered, the change is not in the sentence
but in `NewExcluder` — and it would change the rule some paths report, so the sentence is the
repair to make here.

### WR-02: A completed non-zero exit is reported as `timed out` or as abandoned when the bound expires in the window before the cause is read

**File:** `internal/measured/runner.go:303-336` (arms at `:305-323`)
**Issue:** The switch's own comment states the rule: "a command that finished before its context
ended is a result whatever the context did afterwards", and calls the first arm deliberate. The
first arm implements that only for a clean exit (`waitErr == nil`). A build that exits non-zero
at the instant `r.timeout` elapses — or at the instant the caller cancels — produces `waitErr` as
an `*exec.ExitError` and `cause` as a live cause, so the second or third arm wins: the pane says
`timed out` and invites raising a bound the command had already finished within, and the
caller-cancel arm throws away a `Result` that describes a run which did complete. The window is
the interval between the process exiting and `context.Cause` being read (plus the output-copy
tail that `cmd.Wait` covers), so it is narrow, but it is real and it is exactly the seam 05-10a
exists for. `waitErr` alone cannot discriminate the two cases: a group SIGKILLed by `cmd.Cancel`
also returns an `*exec.ExitError`.
**Fix:** Put the process's own ending before the cause arms, and discriminate on how it ended.
`ExitCode()` is `-1` for a signalled process, and this runner's kill is a SIGKILL to the group,
so a non-negative code means the command exited under its own steam:
```go
switch {
case waitErr == nil:
	return result, nil

case cmd.ProcessState != nil && cmd.ProcessState.ExitCode() >= 0:
	// The process exited on its own — not our signal, which leaves it
	// signalled and the code at -1. A result whatever the context did next.
	return result, nil

case errors.Is(cause, errRunTimeout):
	...
```
The existing tests still hold: both caller-ending cases run a process that never exits, so their
codes are `-1` and the cause arms are still the ones that answer.

## Info

### IN-01: The two measured rows put the same `refresh failed` clause on opposite sides of their age

**File:** `internal/tui/recap.go:1643-1655` (loc) and `:1719-1728` (git)
**Issue:** The loc row reads `figure · shortfall · age · refresh failed`; the git row reads
`figure · refresh failed · age`. Both are composed through the one `measuredFailureClause`, and
the clause's doc says it is "stated once for both figures", but the placement rule is written
down only on the loc row ("appended after the figure, the shortfall and the age"); the git row's
comment says only that the clause "sits beside the age rather than replacing it". No test pins
either order (the git subtest at `internal/tui/measuredstate_test.go:270` asserts presence, not
position), so the asymmetry is free to drift further.
**Fix:** Unify on the loc row's order — append the clause after the age on both:
```go
	row += " · " + m.measuredAge(g.MeasuredAt, now, true)
	if clause != "" {
		row += " · " + clause
	}
	return row
```
or, if the age must end the git row, say so in its comment.

### IN-02: The git row's failure-only branch is justified by a mechanism that cannot reach it

**File:** `internal/tui/recap.go:1697-1704`
**Issue:** The comment justifies the figure-less row with "It is the systematic case — a refused
configuration makes every traversal fail". The git traversal never reads the configuration
(`internal/tui/measuredstate.go:594-604` calls `git.WorktreeRoot` and `git.Status` only), so a
refused `.efx-next.yaml` cannot produce this branch. The systematic case belongs to the code
figure: `deriveLoc` re-loads the configuration at walk time and returns its error
(`internal/tui/measuredstate.go:639-642`), so every walk fails and no code figure ever lands —
which is the loc row's branch at `internal/tui/recap.go:1632-1642`. The design decision (state
the failure as a row of its own) is right; the reason attached to it is not, and a maintainer
reasoning about when the git row can be figure-less would be reasoning from a false premise.
**Fix:** Name the walk: "the systematic case belongs to the code figure — a refused
configuration fails every walk — and the same rule is stated here so neither figure's absence is
silent."

### IN-03: A `dir/*` entry is a silent no-op, while the paragraph's rule implies it names files under `dir`

**File:** `README.md:65-67` (code: `internal/measured/exclude.go:350-353`, guard doc `:320-333`)
**Issue:** The guard is keyed on the last component alone (`if len(last) == 1 { return r }`), so
`foo/*` carries no file reading; its directory reading can only match a directory literally
named `*`, so the entry excludes nothing whatever. The paragraph says a last component that
"begins with `*`" names files "whose name ends with the text after the `*`" — for `foo/*` that
text is empty, i.e. every file under `foo`, which is precisely what does not happen. Because the
figure states what it left out and never what it failed to leave out, the user gets no signal
that the entry did nothing. The safe direction is deliberate and documented in the code; the
documented grammar is what does not match it.
**Fix:** Add the condition to the sentence, e.g.: "the text after the `*` must not be empty — a
wildcard with nothing behind it (`*`, `dir/*`) names nothing and is ignored."

### IN-04: The repaired plan arm still resolves the phase twice

**File:** `internal/tui/recap.go:774-794` (and `recapPlanIndex` at `:818-830`)
**Issue:** The arm now guards `pi` and indexes `Phases[pi]` with that guarded value, which is the
repair. But the plan lookup it calls, `recapPlanIndex`, re-runs `recapPhaseIndex` itself, so the
comment's claim that "the plan lookup is justified by that one resolution" is not literally
true — there are two resolutions. Nothing mutates between them, so both return the same index
and no reader is affected today; the residual is the same class T-05-51 was written against, and
the new guard would not catch it if a future edit ever made the window between the calls
non-empty.
**Fix:** Either note the second resolution in the comment, or resolve once and pass it:
`func (m *model) recapPlanIndexAt(pi int) int` with `recapPlanIndex()` calling it as
`m.recapPlanIndexAt(m.recapPhaseIndex())`, and the plan arm calling the inner form with its own
`pi`.

---

_Reviewed: 2026-09-15T16:33:19Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
