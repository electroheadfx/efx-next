# Phase 2: Live Log View - Pattern Map

**Mapped:** 2026-09-13
**Files analyzed:** 13 (7 new in `internal/tui`, 1 new test file in `test/`, 2 new/renamed in `internal/git`, 4 modified)
**Analogs found:** 11 / 13 (2 have no in-repo analog — `keys.go` and the golden/PTY harness; both are grounded in RESEARCH.md)

**Source of truth for this phase:** `02-CONTEXT.md` (D-01…D-14, locked), `02-RESEARCH.md` (executed probes), `02-UI-SPEC.md` (approved interaction contract). Where an analog conflicts with RESEARCH, RESEARCH wins — it was probed against the pinned versions.

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `cmd/efx-next/main.go` (modify: no-args → `runTUI`) | command / dispatch | request-response | itself — `runLog`/`runFollow` same file | exact (self) |
| `internal/git/search.go` (new: search argv + one traversal) | adapter | request-response | `internal/git/format.go` + `internal/git/log.go` | exact |
| `internal/follow/follow.go` (modify: `Options.Query` + resizable limit) | service | event-driven | itself | exact (self) |
| `internal/log/parse.go` (modify, planning decision: graph-alphabet carry-over) | parser | transform | itself | exact (self) |
| `internal/render/text.go` (modify, planning decision: export ladder/SGR for LOG-09) | presenter | transform | itself | exact (self) |
| `internal/tui/model.go` (new: `tea.Model`, Update/View/Init) | model | event-driven | `internal/follow/follow.go` + `runFollow` in `cmd/efx-next/main.go` | role-match |
| `internal/tui/row.go` (new: commit/raccord rows, cursor arithmetic) | model | transform | `internal/log/window.go` (`Slice`) + `internal/log/model.go` | role-match |
| `internal/tui/view.go` (new: frame assembly, gutter, footer, guard) | view / presenter | transform | `internal/render/text.go` | exact |
| `internal/tui/keys.go` (new: `key.Binding` set) | config / utility | event-driven | none in repo | none |
| `internal/tui/filter.go` (new: prefix grammar → git search spec) | parser | transform | `internal/log/parse.go` + `internal/log/sanitize.go` | role-match |
| `internal/tui/layout.go` (new: D-08 viewport-derived sizing) | utility | transform | `internal/log/window.go` (`Slice` clamping) | role-match |
| `internal/tui/*_test.go` (new: model + golden-frame tests) | test | — | `internal/render/text_test.go` + `internal/log/parse_test.go` | exact (style) |
| `test/tui_pty_test.go` (new: non-TTY refusal, ROBUST-01 restore) | test | integration / PTY | `test/cli_contract_test.go` + `test/harness_test.go` | exact (harness) |

---

## Pattern Assignments

### `cmd/efx-next/main.go` (modify)

**Analog:** itself. The new `runTUI` must copy three existing shapes verbatim.

**Dispatch seam to replace** (lines 38-50):
```go
func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: efx-next log [--json] [--limit N] [--skip M]")
		return exitFailure
	}
	switch args[0] {
	case "log":
		return runLog(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "efx-next: unknown command %q\n", args[0])
		return exitFailure
	}
}
```
CLI-01 replaces the `len(args) == 0` branch with `return runTUI(ctx)`. Keep the two-valued exit constants (lines 29-32) and the `main` one-liner (34-36) untouched.

**Non-TTY refusal — copy this guard shape** (`runFollow`, lines 171-181). The TUI copy uses the UI-SPEC string instead:
```go
if !asJSON && !profile.Terminal {
	// The guard reads Profile.Terminal and never Profile.Enabled: colour
	// and terminal-ness are independent decisions...
	fmt.Fprintln(os.Stderr, "efx-next: --follow needs a terminal to repaint; use --json for a line-per-refresh stream")
	return exitFailure
}
```
UI-SPEC verbatim for Phase 2: `efx-next: the interactive view needs a terminal; use efx-next log or efx-next log --json`.

**Discovery + typed-error mapping** (lines 80-88) — the `ErrNotARepo` special case maps to the locked copy `efx-next: not a git repository`:
```go
gitDir, err := git.Discover(ctx)
if err != nil {
	if errors.Is(err, git.ErrNotARepo) {
		fmt.Fprintln(os.Stderr, "efx-next: not a git repository")
		return exitFailure
	}
	fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
	return exitFailure
}
```
`runTUI` additionally resolves `git.CommonDir(ctx)` exactly as `runFollow` does (lines 227-231) — an unresolvable common dir is a loud failure, never a fall back (T-05-03).

**Profile resolution, once** (line 76): `profile := render.ProfileFrom(*colorMode, os.Stdout)` — the only terminal probe in the binary stays true for the TUI too (UI-SPEC "Modes, CLI and terminal lifecycle").

**Exit mapping after `Program.Run()`:** no in-repo analog — use RESEARCH Code Examples "The program lifecycle and exit mapping". Match `tea.ErrProgramPanic` before `tea.ErrInterrupted`-vs-nil; the `err == nil` and `ErrInterrupted` cases both return 0.

**`runLog` stays untouched.** The TUI must not reshape the published headless contracts (locked upstream).

---

### `internal/git/search.go` (new)

**Analog 1:** `internal/git/format.go` `LogArgs` (lines 38-51) — the argv-builder pattern to extend:
```go
func LogArgs(token string, maxCommits int) []string {
	return []string{
		"--no-pager",          // git-wide: defeats the user's pager
		"log",                 // subcommand
		"--no-show-signature", // git-log option: defeats log.showSignature=true
		"--graph",             // D-01: git's own lane rendering is the source of truth
		"--all",               // D-03: every ref, like lg1/lg2/gitlglive
		"--abbrev=7",          // decision lock: pin the short-hash width
		"--max-count=" + strconv.Itoa(maxCommits),
		"--format=tformat:" + token + "%H\x1f%h\x1f%P\x1f%D\x1f%s\x1f%an\x1f%ae\x1f%aI\x1f%cI",
	}
}
```
Pattern to copy: one pure function returning `[]string`, option position documented in comments, all values in `--flag=value` form, `strconv.Itoa` for integers. Add a pure `SearchArgs(token string, maxCommits int, spec SearchSpec) []string` alongside it (same file or `search.go`), appending in this probed-safe order: `--fixed-strings`, `--grep=<text>`, `--author=<text>`, then `--` `<path>`. Never a bare positional (RESEARCH Pattern 5, probe: a bare `--all` is a git flag).

**Analog 2:** `internal/git/log.go` `Extract` (lines 78-88) — the traversal + line-splitting + error-wrapping pattern:
```go
func Extract(ctx context.Context, gitDir string, maxCommits int, token string) ([]string, error) {
	stdout, stderr, err := runGitIn(ctx, gitDir, LogArgs(token, maxCommits)...)
	if err != nil {
		return nil, fmt.Errorf("git log in %s: %w: %s", gitDir, err, strings.TrimSpace(string(stderr)))
	}
	lines := strings.Split(string(stdout), "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines, nil
}
```
A `Search(...)` twin calling `runGitIn` and reusing `runGitIn`'s `gitEnv()` (lines 24-30) is the whole adapter change; the sanitized-model parse stays in `internal/log`.

**Test pattern:** `TestLogArgs` (`internal/git/log_test.go` lines 144-176) asserts argv element-by-element AND asserts forbidden forms:
```go
for _, arg := range got {
	if arg == "--skip" || strings.HasPrefix(arg, "--skip=") {
		t.Fatalf("argv contains %q: the offset must never be delegated to git (D-02)", arg)
	}
	if strings.Contains(arg, "%C(") {
		t.Fatalf("argv contains a colour placeholder: %q defeats ROBUST-03", arg)
	}
}
```
The search test must assert `--fixed-strings` is present, `--grep=`/`--author=` carry the values, and the path follows `--`. Use the hermetic `repo` helper (lines 40-106, `HOME=testHome`, fixed clock) for the integration half.

---

### `internal/follow/follow.go` (modify)

**Analog:** itself. This is the Phase-1 machine the TUI composes, never re-implements (RESEARCH Pattern 1, A2). The modification seam is here:

**`Options` is frozen at `New`** (lines 44-47, 103-129) but D-08 recomputes the extraction size on resize and D-06 threads filter state through the refresh path:
```go
type Options struct {
	Limit int
	Skip  int
}
```
Both fields are read inside `extractWindow` (lines 313-326):
```go
lines, err := log.GuardedExtract(extractAttempts,
	func() ([]string, error) {
		return git.Extract(ctx, f.gitDir, f.opts.Skip+f.opts.Limit, token)
	},
	...
	win.Commits = log.Slice(log.ParseWindow(lines, token).Commits, f.opts.Skip, f.opts.Limit)
```
The additive change is an `Options.Query` field (a search spec from `internal/git`) plus a setter or re-`New`-on-change; the read sites above become the query-aware call. `TestLogArgs`'s forbidden-form discipline plus `internal/follow/follow_test.go:120,152` are the regression net. Confirm against `01-05-SUMMARY.md` whether `Options` is part of a published headless contract before changing it (RESEARCH Open Question 2); if it is, rebuild the `Follower` instead of mutating.

**Patterns the TUI consumes unchanged:**
- Emit contract (lines 49-52): `type EmitFunc func(log.Window) error` — the bridge target.
- Initial emission (lines 141-149): `Run` emits exactly once before its loop, so the TUI must NOT seed a second initial window.
- `Diagnostics()` (202-204) and `Close()` (206-210): banner input and the `defer` on every exit path.
- Watcher death is a typed error wrapping `ErrWatcherDeath` (line 58) — the TUI maps it to D-12's banner instead of exiting.
- Zero-polling comment discipline (lines 26-35): "A debounce timer is NOT polling... Nothing in this package creates a ticker". The TUI's ticker comments should cite the same rule.

---

### `internal/log/parse.go` (modify — planning decision)

**Analog:** itself. Two carry-overs from `.planning/STATE.md` become visible in this phase (CONTEXT "Known carry-over"); decide in-phase per the CONTEXT note.

**`graphAlphabet` omits `-` and `.`** (line 15):
```go
const graphAlphabet = `*|\/_ `
```
Wide octopus rows draw `-` and `.` lanes, so `validGraphPrefix` (97-104) rejects them and `graphPrefix` (86-95) returns `""` — lanes vanish for exactly the wide merges this phase is about. The parser's own contract is the repair pattern: extend the alphabet to the runes git actually draws, then the cheap assertion still guards the split.

**The `0x1F` rejoin assumes only the subject is free-form** (lines 54-62) — refs can contain the separator; the rejoin rewrites only field 4. The existing structural disambiguation is the pattern to preserve; the fix is planning-discretion.

**Test pattern:** `internal/log/parse_test.go` builds exact extraction lines with `commitLine(prefix, fields)` (16-18) and `defaultFields()` (22-34) — reuse for any new regression case. Dates bypass `Sanitize` by design (measured 0 ESC bytes); leave unless the planner re-measures.

---

### `internal/render/text.go` (modify — planning decision)

**Analog:** itself. LOG-09 says the ticker "reuses the Go-side relative-date ladder", and the UI-SPEC says the palette constants are these exact values — but both are **unexported today** (package `render`, no accessor):

- SGR constants (lines 17-24): `sgrReset`, `sgrBoldBlue`, `sgrBoldGreen`, `sgrWhite`, `sgrDimWhite`, `sgrBoldYellow`; the UI-SPEC also needs red `1;31` (banner) and dim `2` (chrome), which do not exist here yet.
- `relativeAuthorDate` (lines 84-114): the ladder (`year`/`month`/`week`/`day`/`hour`/`minute`/`second`, 365/30/7-day units; unparseable → `""`) plus `d < 0` clamping.
- `style` gating (lines 70-75):
```go
func style(s, sgr string, enabled bool) string {
	if !enabled {
		return s
	}
	return sgr + s + sgrReset
}
```
The planner must choose one seam and record it: export the ladder + constants (or add an exported `RelativeLabel(iso string, now time.Time) string` and a small styles type), or re-implement in `internal/tui`. Exporting is the pattern-preserving option — the UI-SPEC's "reuse, never a second formatter" (`Don't Hand-Roll`) and the byte-stability of `View()` both depend on one implementation. The `Enabled` flag comes from `render.ProfileFrom` (color.go lines 32-38), resolved once in `main` and passed in.

---

### `internal/tui/model.go` (new)

**Analog 1:** `internal/follow/follow.go` — the state-machine + composition pattern.
- Package comment declares the tier and the invariant (lines 1-11); `model.go` should state "pure Update/View, no I/O" the same way.
- Typed error type with `Op`/`Path`/`Err` and `Unwrap` (lines 62-75) — reuse this shape for TUI-local failures, `errors.Is`-able from tests.
- Lifecycle: `New` returns a ready value + error, `Run` owns the loop, `Close` releases (103-129, 141-190, 206-210). The TUI mirrors this as `Init` starts the follower, `Update` owns the loop, and a `defer` closes it.

**Analog 2:** `runFollow`'s emit wiring (`cmd/efx-next/main.go` lines 198-217) — the closure shape the bridge copies:
```go
var emit follow.EmitFunc
if asJSON {
	emit = func(win log.Window) error { return render.WriteEnvelope(os.Stdout, win) }
} else {
	emit = func(win log.Window) error {
		if err := repaint(os.Stdout, win, profile); err != nil {
			return err
		}
		reportDiagnostics()
		return nil
	}
}
```
For the TUI it becomes `func(win log.Window) error { m.send(windowMsg{win: win}); return nil }`, with the goroutine started from `Init()` (never before `Program.Run()` — unbuffered `p.msgs`, RESEARCH Pattern 1 hazard). The follower-lifecycle sequence to preserve verbatim: `follow.New` → `Diagnostics()` → `f.Run(ctx)` → `defer f.Close()` (main.go 233-238, 255-266). `ErrWatcherDeath` maps to the degraded banner, not to `Program.Run` returning.

**No analog** for `tea.Program` lifecycle, `tea.Cmd`, `tea.SetClipboard`, or the ticker — use RESEARCH Code Examples (lifecycle/exit mapping, `View() tea.View` with `AltScreen`, label ticker) and the UI-SPEC permitted-wake-ups list (ticker / spinner / prompt cursor only).

---

### `internal/tui/row.go` (new)

**Analog 1:** `internal/log/window.go` `Slice` (lines 21-38) — the pure-arithmetic house style: defensive clamping, result is a copy, never nil:
```go
func Slice(commits []Commit, skip, limit int) []Commit {
	if skip < 0 {
		skip = 0
	}
	if limit < 0 {
		limit = 0
	}
	if skip >= len(commits) || limit == 0 {
		return []Commit{}
	}
	end := skip + limit
	if end > len(commits) {
		end = len(commits)
	}
	out := make([]Commit, end-skip)
	copy(out, commits[skip:end])
	return out
}
```
The row builder clamps terminal/limit-derived sizes the same way and returns non-nil slices (the UI-SPEC's "no row is ever empty" needs the same discipline).

**Analog 2:** `internal/log/model.go` (lines 8-28) — typed value structs with per-field comments naming the git source (`Commit`, `Window`); `row` follows the same shape (`kind`, `commitIdx`), with `rowOfCommit []int` / `commitOfRow []int` for the O(1) both-directions mapping (RESEARCH Pattern 2).

**Analog 3:** `internal/log/parse.go` `SplitLine` (lines 25-31) — classify rows structurally, never heuristically: `Raccord` is identified by the absent token, exactly as the row model identifies raccords by `kind`, not by scanning text.

**Rule to encode (D-01/D-11 + Pitfall 8):** do not forward movement keys to `viewport.Update`; compute the cursor commit, then `SetYOffset`. The viewport's verified default keymap is in RESEARCH Pattern 2 (bubbles v2.2.1 `keymap.go:23-58`).

---

### `internal/tui/view.go` (new)

**Analog:** `internal/render/text.go` — same role (reconstruct lg1-style rows from the sanitized model) and the same single-write-path discipline.

**Row assembly** (lines 52-66) — fields optional, separators collapse, graph prefix verbatim:
```go
func textRow(c log.Commit, p Profile, now time.Time) string {
	var b strings.Builder
	b.WriteString(c.GraphPrefix)
	b.WriteString(style(c.ShortHash, sgrBoldBlue, p.Enabled))
	b.WriteString(" - ")
	b.WriteString(style("("+relativeAuthorDate(c.AuthorDate, now)+")", sgrBoldGreen, p.Enabled))
	b.WriteString(" ")
	b.WriteString(style(c.Subject, sgrWhite, p.Enabled))
	b.WriteString(" ")
	b.WriteString(style("- "+c.AuthorName, sgrDimWhite, p.Enabled))
	if len(c.Refs) > 0 {
		b.WriteString(style(" ("+strings.Join(c.Refs, ", ")+")", sgrBoldYellow, p.Enabled))
	}
	return b.String()
}
```
The TUI variant inserts the gutter marker cell and the pinned graph prefix, then pads every content line by `gutterWidth` trailing spaces — the empirically verified fix for the `maxXOffset` defect (RESEARCH Pitfall 1; an explicit, evidenced UI-SPEC correction the planner must record). The gutter computation (`1 + min(maxGutterTextWidth, W − 1 − 4)`) produces a constant per frame, and the `N/M` counter's `M` is computed from the same padded longest-line width, or the counter lies.

**Hard rules this file owns:** `View()` byte-stable when nothing visible changed (Pitfall 4); total at W=0/H=0 with the below-floor guard branch first (Pitfall 7 — `W < 24 || H < 4`, guard copy `need 24x4` + dim `current {W}x{H}`); content lines never carry git SGR; styles only through the exported/`Enabled`-gated helpers from `internal/render`.

**Copy sources:** every string is fixed by `02-UI-SPEC.md` `## Copywriting Contract` — no string is invented at execution time.

---

### `internal/tui/keys.go` (new)

**Analog: none in repo** (no `key.Binding` usage exists yet). Use RESEARCH/UI-SPEC:
- `key.NewBinding(key.WithKeys(...), key.WithHelp(key, desc))` — one binding source for the footer (`ShowAll=false`) and the `?` overlay (`ShowAll=true`), per UI-SPEC Component Inventory.
- Reserved keys are locked: the viewport's own defaults (`pgup`/`pgdn`/`space`/`b`/`f`/`u`/`d`/`ctrl+u`/`ctrl+d`/`j`/`k`/`h`/`l`) plus `g`/`G`/`H`/`0`/`y`/`r`/`?`/`q` (UI-SPEC interaction tables). One owner per key (Pitfall 8).
- `?` is never dropped from the footer hint ladder; `j/k move` drops first (Copywriting Contract).

---

### `internal/tui/filter.go` (new)

**Analog 1:** `internal/log/parse.go` `SplitLine` (lines 25-31) — exact structural split, no column counting or heuristics:
```go
func SplitLine(line, token string) (prefix, body string, isCommit bool) {
	i := strings.Index(line, token)
	if i < 0 {
		return line, "", false
	}
	return line[:i], line[i+len(token):], true
}
```
The prefix grammar (`author:<text>`, `path:<text>`, plain = subject, prefixes compose) parses the same way: scan for exact prefixes, take the remainder literally, emit a search spec consumed by `internal/git.SearchArgs`. Never interpolate the raw query into argv — the spec feeds the `--grep=`/`--author=`/`--` forms (RESEARCH Pattern 5).

**Analog 2:** `internal/log/sanitize.go` `Sanitize` (lines 23-35) — the rune-allowlist applied at the input boundary (the prompt), before storage/render/handoff. Note it deliberately permits spaces and `:` (required by the grammar); the argv-form discipline, not sanitization, is what makes the query safe (`--flag=value` is never re-parsed).

**Test pattern:** `internal/log/parse_test.go` `commitLine`/`defaultFields` (16-34) — fixture-driven table subtests for a pure parser (`render/text_test.go` `TestRelativeAuthorDate`, lines 156-187, is the table style to copy).

---

### `internal/tui/layout.go` (new)

**Analog:** `internal/log/window.go` `Slice` — but the semantic is D-08's, stated in RESEARCH Pattern 4:
- `limit` derived from terminal height, adjusted for raccord rows (unknown a priori): estimate from height, extract, and if the merged rows underfill the pane and history continues, re-extract with a larger budget.
- "Loads only more, never discards": always grow `skip+limit` and re-slice from the front — the exact `Slice` contract above.
- Cap re-extract attempts per resize event (RESEARCH Pattern 4) — the loop guard is this file's responsibility.
- The headless default (100) is untouched: this file is TUI-only (D-08).

---

### `internal/tui/*_test.go` (new)

**Analogs:**
- `internal/render/text_test.go` — the fixture kit: `fixedNow` (line 15), `at(offset)` (18), `sampleWindow()` building a `log.Window` by hand (20-53), an SGR-stripping regex (55-57), table subtests, and the hostile-field assertion (126-153) that no control rune survives into a rendered row. Copy `sampleWindow` into the TUI tests for row/frame fixtures.
- `internal/log/parse_test.go` — pure-parser tests with exact line builders (16-34).
- Existing assertion style throughout: stdlib `testing` only, `t.Fatalf` with got/want, no assertion library.

**Golden-frame harness — no analog** (no `testdata/` infra exists). RESEARCH requires it in Wave 0 (LOG-05/06/07 and the UI-SPEC's two `🧪 backstop` rows); build it as plain stdlib string comparison — do NOT add `github.com/charmbracelet/x/exp/golden` (it is a test-only dep of a dep and produced the tidy complaint noted in RESEARCH Environment Availability). Render `View()` at synthetic sizes (80, 45, 44, 30, 24×4; guard at 20×3, 10×2) and diff against committed fixtures; a `-update`-flag regen helper follows the same stdlib-only rule.

**Byte-stability test (LOG-09):** the tick with no label change must leave `View()` byte-identical — assert it directly, per RESEARCH Pitfall 4.

---

### `test/tui_pty_test.go` (new)

**Analog 1:** `test/cli_contract_test.go` — the integration assertions.
- Non-TTY refusal needs **no PTY**: `runEf` already points stdout at a pipe (harness 138-153), so the existing helper exercises the guard directly. Assert exit 1, empty stdout, stderr names `efx-next log --json`, mirroring the `--follow` guard subtest (lines 222-239).
- Exit-code and stderr assertions copy the `outside a repository` subtest shape (81-95).
- The git-shim pattern (143-183) is available for "TUI rejected before spawning git" if the planner wants it.

**Analog 2:** `test/harness_test.go` — reuse, do not rebuild: `TestMain` builds the binary once (24-42), `newTempRepo` (58-70), `commit` (85-93), `runEf` (138-153), and the `child` lifecycle (`startChild` 190-246, `waitForExit` 258-268, `exitCode` 271-282) for a running TUI to SIGINT. `lockedBuffer` (157-172) covers the crash-path stderr assertion.

**PTY spawn — no analog** in `test/`: use `/usr/bin/script` (present, verified by RESEARCH) to give the child a terminal for the ROBUST-01 restore test; `github.com/creack/pty` is the gated alternative (SUS — requires `checkpoint:human-verify` before adoption).

---

## Shared Patterns

### Typed errors per package
**Source:** `internal/follow/follow.go` lines 62-75 (identical shape in `internal/watch/watch.go` 35-45).
```go
type Error struct {
	Op   string
	Path string
	Err  error
}
func (e *Error) Error() string { ... }
func (e *Error) Unwrap() error { return e.Err }
```
**Apply to:** `internal/git/search.go`, `internal/tui/*`. Sentinel + `errors.Join` for compound causes (`ErrWatcherDeath`, `watch/watch.go` 21-31). `errors.Is` must work from tests.

### Read-only invariant — all git through `internal/git`
**Source:** `internal/git/log.go` `gitEnv()` lines 24-30.
```go
func gitEnv() []string {
	return append(os.Environ(),
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"GIT_TERMINAL_PROMPT=0",
	)
}
```
**Apply to:** `internal/git/search.go` only. The TUI never forks git itself and never touches `.git` (it is handed `gitDir`/`commonDir`, like `runFollow`).

### Sanitization at the parse boundary; styling reconstructed, never forwarded
**Source:** `internal/log/sanitize.go` lines 23-35 + `internal/render/text.go` `style` (70-75).
**Apply to:** all of `internal/tui`. `View()` consumes only `log.Commit` fields already sanitized by `ParseWindow`; no git-produced SGR is ever forwarded (Phase 1 T-01-01, UI-SPEC palette origin).

### Color enablement follows `render.Profile`
**Source:** `internal/render/color.go` `ProfileFrom` lines 32-38; `Profile{Enabled, Terminal}` 13-20.
**Apply to:** `runTUI` resolves once; the model carries the flag; `View()` styles only when `Enabled` — and never colourizes in a way that changes logical content.

### Two-valued exit contract
**Source:** `cmd/efx-next/main.go` lines 29-32; mapping table in RESEARCH "Exit-code table for runTUI".
**Apply to:** `runTUI` — `nil`/`ErrInterrupted` → 0, panic/other → 1, with `efx-next: <err>` on stderr. Never `tea.WithoutCatchPanics` (it disables ROBUST-01's restore path).

### Follower lifecycle on every exit path
**Source:** `cmd/efx-next/main.go` lines 233-238 (`follow.New` → `defer f.Close()`), 250-253 (`Diagnostics()`).
**Apply to:** `internal/tui/model.go` — start from `Init()`, close via `defer`; `Diagnostics()` feeds the reduced-coverage banner (UI-SPEC "Refresh, liveness and degradation").

### Zero polling — comment and code discipline
**Source:** `internal/follow/follow.go` lines 26-35 ("A debounce timer is NOT polling... Nothing in this package creates a ticker").
**Apply to:** every new wake-up source in `internal/tui` — exactly the UI-SPEC's three: the 60 s label-only ticker, the in-flight spinner tick, and the focused prompt cursor. A tick chain is never re-armed when its work is not in flight.

## No Analog Found

Files with no close match in the codebase (planner should use RESEARCH.md patterns instead):

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `internal/tui/keys.go` | config | event-driven | No `key.Binding`/`help` usage exists yet; bindings are fixed by the UI-SPEC tables + RESEARCH component reads |
| `internal/tui/*_test.go` golden harness | test | — | No `testdata/` or golden infrastructure exists; plain stdlib string comparison required |
| `test/tui_pty_test.go` PTY spawn | test | PTY | No PTY machinery in `test/`; use `/usr/bin/script`, gate `creack/pty` behind a checkpoint |
| `internal/tui/model.go` `tea.Program` lifecycle | model | event-driven | No bubbletea code in the repo yet; use RESEARCH Code Examples (Init bridge, exit mapping, AltScreen as a View field) |

## Metadata

**Analog search scope:** `cmd/efx-next/`, `internal/{log,git,follow,watch,render}/`, `test/` — all Go files read directly (find listing + 20 targeted reads).
**Files scanned:** 22 (all `.go` files in the list plus `go.mod`, `02-UI-SPEC.md`)
**Tracked-source gate:** every analog path in this document verified with `git ls-files -- <path>` (all tracked; no `.gsd/` capability mirror is referenced)
**Pattern extraction date:** 2026-09-13
