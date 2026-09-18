# Phase 5: Measured KPIs & Hardening - Pattern Map

**Mapped:** 2026-09-15
**Files analyzed:** 22 (12 new, 10 modified)
**Analogs found:** 21 / 22 (only `go.mod`/`go.sum` has none — it is a dependency addition)

> Every analog path below was verified with `git ls-files` (tracked source, no
> `.gsd/capabilities/` mirror is referenced). Line numbers are from the tree at
> commit `f6bf7ac`.

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `internal/git/head_tree.go` (new) | adapter (git traversal) | batch → transform | `internal/git/refs.go` + `internal/git/log.go:78-88` | exact |
| `internal/git/blobs.go` (new) | adapter (git stream) | streaming / file-I/O | `internal/git/log.go:47-58` (exec seam) + `internal/log/parse.go` (grammar→records) | role-match |
| `internal/git/status.go` (new) | adapter (git traversal) | request-response | `internal/git/discover.go` + `internal/git/refs.go` | exact |
| `internal/measured/model.go` (new) | model | transform | `internal/gsd/flags.go` + `internal/gsd/model.go` + `internal/log/window.go:21-38` | role-match |
| `internal/measured/config.go` (new) | config (file load + validate) | file-I/O → transform | `internal/gsd/frontmatter.go:210-222` + `internal/gsd/scan.go:316-328` | role-match |
| `internal/measured/exclude.go` (new) | utility (pure predicate) | transform | `internal/gsd/vocabulary.go:52-106,116-137` | role-match |
| `internal/measured/language.go` (new) | utility (pure lookup, nil-safe) | transform | `internal/gsd/vocabulary.go:116-137` | role-match |
| `internal/measured/loc.go` (new) | service (derivation + cache) | batch | `internal/gsd/flags.go:44-67` + `internal/log/window.go:49-91` (cache key) | role-match |
| `internal/measured/classify.go` (new) | utility (classifier) | transform | `internal/gsd/vocabulary.go:116-137,166-194` + `internal/log/parse.go:60-110` | role-match |
| `internal/measured/runner.go` (new) | service (subprocess lifecycle) | streaming / event-driven | `internal/tui/recapsource.go` (lifecycle only) | partial — kill pattern from RESEARCH |
| `internal/tui/measuredstate.go` (new) | model / state | event-driven | `internal/tui/recapsource.go:62-100` + `internal/tui/model.go:585-674` | role-match |
| `internal/tui/recap.go` (mod) | component / view | render | itself: `recapSectionHeader`, `recapPlanBody`, the level model | exact |
| `internal/tui/keys.go` (mod) | config (bindings) | transform | itself: `KeyMap`, `fullHelp`, `hintLadder` | exact |
| `internal/tui/model.go` (mod) | controller | event-driven | itself: planning-msg branches, `Close`, `startPlanningSource` | exact |
| `internal/tui/live.go` (mod) | component (tick + state zone) | event-driven | itself: `refreshLabels`, `footerState` | exact |
| `cmd/efx-next/main.go` (mod) | CLI route | request-response | itself: `runTUI`, `runRecap` root derivation | exact |
| `go.mod` / `go.sum` (mod) | config | — | none | none |
| `internal/git/head_tree_test.go`, `blobs_test.go`, `status_test.go` (new) | test | — | `internal/git/refs_test.go`, `internal/git/log_test.go:40-121` | exact |
| `internal/measured/*_test.go` (new) | test | — | `internal/gsd/metrics_test.go` (table-driven derivation over fixtures) | role-match |
| `internal/tui/soak_test.go` (new) | test (soak) | — | `internal/tui/recapsource_test.go:39-183` + `internal/tui/live_test.go` | role-match |
| `internal/tui/recap_test.go` (mod — **rewrite, never delete**) | test | — | itself, T-04-22 at lines 1513-1539 | exact |
| `test/readonly_test.go`, `test/harness_test.go` (mod) | test (integration) | — | themselves | exact |

**Scope note:** the file split above is RESEARCH's recommended structure
(`## Recommended Project Structure`), not a locked layout — whether the measured
state lives in `measuredstate.go` or inside `recap.go`, and whether `exclude.go`
and `language.go` are separate files, is the planner's call. What is locked by
D-13: the measured types must **not** land on `gsd.Model`.

---

## Pattern Assignments

### `internal/git/head_tree.go` (adapter, batch → transform)

**Analog:** `internal/git/refs.go` (whole file, 41 lines — one `runGitIn` traversal, one error wrap, one return)

**Package doc contract** (`internal/git/discover.go:1-5`):
```go
// Package git is the adapter tier: the only package in efx-next that executes
// the system git binary, and the only one that touches .git at all. Every
// invocation goes through the shared read-only child environment in log.go,
// and no git subcommand that writes is ever invoked (ROBUST-04).
package git
```

**Imports + traversal + error wrap** (`internal/git/refs.go:1-9,33-41`):
```go
import (
	"context"
	"fmt"
	"strings"
)

func RefsList(ctx context.Context, gitDir string) ([]byte, error) {
	stdout, stderr, err := runGitIn(ctx, gitDir,
		"for-each-ref", "--format=%(refname) %(objectname)")
	if err != nil {
		return nil, fmt.Errorf("git for-each-ref in %s: %w: %s",
			gitDir, err, strings.TrimSpace(string(stderr)))
	}
	return stdout, nil
}
```
Copy this exactly: `runGitIn(ctx, gitDir, "ls-tree", "-r", "-z", "HEAD")`, wrap
the error as `fmt.Errorf("git ls-tree in %s: %w: %s", gitDir, err, strings.TrimSpace(string(stderr)))`.

**Record-splitting precedent** (`internal/git/log.go:78-88` — split, drop the trailing empty element):
```go
lines := strings.Split(string(stdout), "\n")
if n := len(lines); n > 0 && lines[n-1] == "" {
	lines = lines[:n-1]
}
```
For `-z` output, split on `[]byte{0}` instead and skip the empty final record the
same way. Per-record: `bytes.Cut(rec, []byte{'\t'})` then `bytes.Fields(meta)`
(RESEARCH Code Example, `internal/git/head_tree.go`).

**The exec seam** (`internal/git/log.go:47-58`) — the only permitted way to fork git:
```go
func runGitIn(ctx context.Context, dir string, args ...string) (stdout, stderr []byte, err error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = gitEnv()
	...
}
```
`gitEnv()` (`log.go:24-30`) is where `GIT_OPTIONAL_LOCKS=0` lives; no call site may
build its own env (Pitfall 7).

**Signature note:** RESEARCH sketches `HeadTree(ctx, gitDir, fn func(path, oid string) error) error`
(callback form) rather than returning a slice. If a slice is preferred, mirror
`RefsList`'s single-value return; either way the traversal lives here, not in `internal/measured`.

---

### `internal/git/blobs.go` (adapter, streaming / framed I/O)

**Analogs:** `internal/git/log.go:47-58` (the seam shape to mirror) and
`internal/log/parse.go:60-110` (the repo's precedent for parsing git's output
grammar into records, including the "drop what is not a record we produced" rule).

**Gap the planner must close — verified:** `grep -rn "cmd.Stdin|StdinPipe" internal/ cmd/`
returns **nothing**. `runGitIn` returns only after the process exits, with stdout
buffered whole; `cat-file --batch` needs OIDs on stdin and a framed read of the
child's stdout while it runs. The plan therefore needs a **second seam in
`internal/git/log.go`** next to `runGitIn` (same `gitEnv()`, same `cmd.Dir`
discipline) — not an `exec.Command` in `blobs.go` or in `internal/measured`.

**Framing rule** (Pitfall 4, RESEARCH): header line `<oid> SP <type> SP <size> LF`,
then **exactly `size` bytes**, then one `LF`. Parse the header with a line
reader, hand `io.LimitReader(r, size)` to the analyzer, consume exactly one
trailing byte, and handle `<oid> SP missing LF` explicitly. Never feed the whole
stream to a line scanner — a blob's contents contain newlines.

**Grammar→records discipline** (`internal/log/parse.go:90-94`) — the rule a
malformed record gets:
```go
if len(fields) != fieldCount {
	// Our own format always emits nine fields; anything else is not a
	// row we produced and is dropped rather than rendered.
	continue
}
```

**Sanitize boundary:** blob contents are only ever *counted* here, never rendered;
but anything the runner captures for the build-output page must pass
`log.Sanitize` (see Shared Pattern 15).

---

### `internal/git/status.go` (adapter, request-response)

**Analog:** `internal/git/discover.go` — the `rev-parse` + normalise + typed-error shape.

**Root derivation, verbatim** (`internal/git/discover.go:58-72`, abridged):
```go
func CommonDir(ctx context.Context) (string, error) {
	stdout, stderr, err := runGit(ctx, "rev-parse", "--git-common-dir")
	if err != nil {
		if isExitCode(err, 128) && strings.Contains(string(stderr), "not a git repository") {
			return "", ErrNotARepo
		}
		return "", fmt.Errorf("git rev-parse --git-common-dir: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	raw := strings.TrimSpace(string(stdout))
	abs, err := filepath.Abs(raw)
	...
	return filepath.Clean(abs), nil
}
```
`WorktreeRoot(ctx)` is this function with `rev-parse --show-toplevel` (RESEARCH
Finding 2: `filepath.Dir(gitDir)` is `<main>/.git/worktrees` in a linked
worktree; `git status` there fails with `fatal: this operation must be run in a
work tree`).

**Exit-code classification** (`internal/git/log.go:60-64`):
```go
func isExitCode(err error, code int) bool {
	var exitErr *exec.ExitError
	return errors.As(err, &exitErr) && exitErr.ExitCode() == code
}
```

**Parse rule for `status --porcelain -z`** (Pitfall 5, D-11): no `-u` flag
(bare `-u` means `all`); consume NUL-terminated fields; a rename/copy is **two
fields for one entry** (`R  c.go\0b.go\0`); `untracked` = count of `??`;
`conflicts` = entries whose XY is in the unmerged set; `modified` = every other
entry where at least one of X, Y is not a space.

---

### `internal/measured/model.go` (model, transform)

**Analogs:** `internal/gsd/flags.go` (the derivation-shape precedent), `internal/gsd/model.go` (the documented-value-type precedent), `internal/log/window.go:21-38` (the "documented for copy semantics, never nil" precedent).

**The shape contract to copy** (`internal/gsd/flags.go:1-11`):
```go
// Its shape is the log tier's window.Slice (internal/log/window.go:21-38):
// deterministic, table-testable, documented for whether the result is a copy,
// and pure. The counts are plain ints rather than a richer type because their
// only consumer is a render.
```

**Field documentation discipline** (`internal/gsd/flags.go:17-35`) — every count
says what it counts and what it excludes; copy this density for `LocTotal`,
`GitState`, `RunResult`.

**Never-nil rule** (`internal/gsd/model.go:5-8`) — adapted, since this type is
deliberately *not* on `gsd.Model`:
```go
// Every slice is built with make(...) of a known capacity and is never nil:
// `null` and `[]` are different JSON, and D-04 requires `problems` to be
// present even when there is nothing to report.
```

**Cache-key precedent** (`internal/log/window.go:49-55`) — "HEAD sha" is the same
fingerprint discipline the follower already uses:
```go
func Fingerprint(head, refs []byte) string {
	h := sha256.New()
	h.Write(head)
	h.Write([]byte{0x00})
	h.Write(refs)
	return hex.EncodeToString(h.Sum(nil))
}
```

**Anti-pattern, explicitly:** do **not** add a field to `gsd.Model` (RESEARCH
Anti-Patterns; D-13 must stay structural — `render.WriteRecapEnvelope` and
`WriteRecapText` take a `gsd.Model` and must be unable to marshal a measured value).

---

### `internal/measured/config.go` (config, file-I/O → transform)

**Analogs:** `internal/gsd/frontmatter.go:210-222` (the project's only YAML decode)
+ `internal/gsd/scan.go:316-328` (the only safe file read).

**YAML decode** (`internal/gsd/frontmatter.go:210-222`):
```go
func decodeFrontmatter(raw []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	...
}
```
Import is `go.yaml.in/yaml/v3` (already a direct `go.mod` entry — no new dependency).
Unlike the permissive frontmatter decode, this is a **typed** decode (`build`,
`test`, `timeout`, `error_pattern`, `exclude`) — but keep the "absent file /
absent key is a state, not damage" rule from the same file.

**File read** (`internal/gsd/scan.go:316-328`):
```go
func readArtifact(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", path, errNotRegular)
	}
	return os.ReadFile(path)
}
```
Lstat-refuse (symlinks never followed) — `planningWatchSet`'s rule
(`internal/tui/recapsource.go:199-203`).

**Validation mapping (D-03 + V5):** a config that fails validation makes the
bindings absent, exactly as a missing file does — the same "a failure is data,
never an exit" register the parser's problem entries use. `timeout:` through
`time.ParseDuration`; `error_pattern:` through `regexp.Compile` **once at load**.

---

### `internal/measured/exclude.go` + `internal/measured/language.go` (utility, transform)

**Analog:** `internal/gsd/vocabulary.go` — the repo's pure-classifier precedent.

**Pure, map-driven classification** (`internal/gsd/vocabulary.go:52-106,116-137`):
```go
var knownVerificationStatus = map[string]bool{ ... }

func classify(value string, known map[string]bool) string {
	...
}

func normalizedValue(s string) string {
	...
}
```
Both `exclude.go` (D-16 chain: path defaults · suffixes · content markers ·
`cfg.Exclude`) and `language.go` (`gocloc.Exts` → `gocloc.Langs`, **nil-safe**,
Pitfall 1) are pure functions of (path, head bytes, config). Neither may touch
the filesystem — D-14 forbids the working tree.

**Nil-language rule (Pitfall 1):** never index `gocloc.Exts[...]` straight into
`Langs[...]`; resolve behind `(lang *gocloc.Language, ok bool)` and count the
blob as **skipped** (published as a skipped count), never as zero lines.

---

### `internal/measured/loc.go` (service, derivation + cache)

**Analog:** `internal/gsd/flags.go:44-67` — derivation over an already-collected
set, returning a value the caller places.

```go
// It returns a value, never a pointer, and the phase it is given is not
// modified — Flags is the caller's to place.
func phaseFlags(p Phase, problems []Problem) Flags {
	var flags Flags
	for i := range p.Plans {
		if p.Plans[i].Autonomous != nil && !*p.Plans[i].Autonomous {
			flags.HumanCheckpoints++
		}
	}
	...
	return flags
}
```

**Derive-once rule** (`internal/gsd/model.go:430-453`, `RecomputeTotals`): the
figure is computed in one walk, stored, and never re-derived by a presenter.
Same for LOC: walk the HEAD blobs, call `gocloc.AnalyzeReader` per blob,
accumulate `Code/Comments/Blanks`, store the `LocTotal` keyed by the HEAD sha.

**Off the UI thread:** the walk runs in a `tea.Cmd`, never in `Update` (Shared
Pattern 13).

---

### `internal/measured/classify.go` (utility, classifier)

**Analogs:** `internal/gsd/vocabulary.go:166-194` (head extraction from free
text) + `internal/log/parse.go:60-110` (scan lines, classify each).

**Head-of-value extraction** (`internal/gsd/vocabulary.go:166-188`):
```go
func resultHead(raw string) string {
	...
}
```

**Per-line consume + classify** (`internal/log/parse.go:63-70`):
```go
for _, line := range lines {
	prefix, body, isCommit := SplitLine(line, token)
	if !isCommit {
		if open >= 0 {
			win.Commits[open].Raccord = append(win.Commits[open].Raccord, Sanitize(line))
		}
		continue
	}
	...
}
```
Same loop shape for D-06: match the generic shapes (`file:line:col:`, `error[`),
or the compiled `cfg.ErrorPattern`, dedup, count, retain the bounded head.
Classify on the **stream** while the buffer stays bounded (RESEARCH Open
Question 2), and state the truncation on the page.

---

### `internal/measured/runner.go` (service, subprocess lifecycle)

**Analog:** `internal/tui/recapsource.go` — the project's own template for a
long-lived, cancellable source ("created on entry, torn down on exit, posts into
the update loop", RESEARCH Pattern 2). The process-group mechanics themselves
come from RESEARCH's verified Code Example (no in-repo analog exists — nothing
in the repo sets `Setpgid`).

**Typed error shape** (`internal/tui/recapsource.go:87-100`):
```go
type planningWatchError struct {
	Op   string
	Path string
	Err  error
}

func (e *planningWatchError) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("planning %s: %v", e.Op, e.Err)
	}
	return fmt.Sprintf("planning %s %s: %v", e.Op, e.Path, e.Err)
}

func (e *planningWatchError) Unwrap() error { return e.Err }
```

**Constructor guards** (`internal/tui/recapsource.go:163-169`): nil-seam rejection
with a typed error, then construction, then fail-loud registration.

**Idempotent Close that never waits** (`internal/tui/recapsource.go:432-444`):
```go
func (s *planningWatcher) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	s.mu.Unlock()

	s.timer.Stop()
	close(s.done)
	return s.watcher.Close()
}
```
The runner's `Close` cancels the model's lifetime context; the group kill rides
`cmd.Cancel` (Pitfall 6).

**The Kill pattern (RESEARCH Code Example, verified on darwin/arm64):**
```go
cmd := exec.CommandContext(ctx, argv[0], argv[1:]...) // argv, never a shell
cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
cmd.WaitDelay = 5 * time.Second
```
Two disciplines from the same file's `post`/`stopped` pair
(`internal/tui/recapsource.go:449-464`): never emit after close, and never hold
the lock across the emit.

---

### `internal/tui/measuredstate.go` (model/state, event-driven)

**Analogs:** `internal/tui/recapsource.go:62-100` (epoch-carrying messages) and
`internal/tui/model.go:585-674` (the epoch-guarded branches that receive them).

**Message types carry the epoch** (`internal/tui/recapsource.go:62-66`):
```go
type planningMsg struct {
	gen   int
	model gsd.Model
	err   error
}
```
`measuredRunMsg`, `measuredLocMsg`, `measuredGitStateMsg` follow this shape: value
payload + epoch + error.

**Every branch's first line is the epoch guard** (`internal/tui/model.go:585-591`):
```go
case planningMsg:
	if !m.planningCurrent(msg.gen) {
		return m, nil
	}
```
and the epoch helpers themselves (`internal/tui/model.go:1680-1693`):
```go
func (m *model) planningCurrent(gen int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.planningGen == gen
}
```

**The source-backed, config-conditional start path** (`internal/tui/model.go:1618-1660`,
abridged) — the template for "one key press starts the command, the message lands
through Update":
```go
func (m *model) startPlanningSource() tea.Cmd {
	m.mu.Lock()
	m.planningGen++
	gen := m.planningGen
	m.mu.Unlock()
	...
	root, parse, emit := m.projectRoot, m.recapParse, m.send
	return func() tea.Msg {
		src, err := m.newPlanningSource(root, parse, gen, emit)
		...
		go src.Run()
		return planningWatchErrMsg{gen: gen}
	}
}
```
Copy the seam-as-a-field pattern for testability: see the field declarations at
`internal/tui/model.go:206` (`recapParse`), `241-245` (`newPlanningSource`),
`327` (`now func() time.Time`), `356` (`send func(tea.Msg)`).

---

### `internal/tui/recap.go` (component/view, render) — modified

**Analog:** itself.

**The slot being filled** (`internal/tui/recap.go:1314-1321`, current):
```go
func recapMeasuredPosition() []recapRow { return nil }
```
and its one call site (`internal/tui/recap.go:847-850`):
```go
rows = append(rows, recapTextRows(m.recapSectionHeader(render.RecapHeadingAttention))...)
rows = append(rows, recapTextRows(m.recapAttentionBody(mdl)...)...)
rows = append(rows, recapMeasuredPosition()...)
rows = append(rows, recapTextRows("")...)
```
It becomes a method (`m.recapMeasuredPosition()`) because the section reads
model state; keep the guard test's **intent** by asserting the populated shape,
not the empty one.

**Heading + rows assembly precedent** (`internal/tui/recap.go:805-807, 828-852`):
```go
func (m *model) recapSectionHeader(title string) string {
	return render.Style(title, render.SGRBoldYellow, m.profile.Enabled)
}
```

**Always-print-at-zero / presence-is-a-guarantee rules** (`internal/tui/recap.go:1274-1299`):
```go
func recapAttentionLine(flags gsd.Flags) []string {
	return []string{
		fmt.Sprintf("%s- verification: %d gaps, %d human checkpoints", render.RecapIndent, ...),
		fmt.Sprintf("%s- blocked UAT: %d", render.RecapIndent, flags.BlockedUAT),
	}
}
```
The measured section inherits this: a measured line is present whenever the
surface exists (D-03 absent-config case is the one deliberate absence), conflicts
render loud at non-zero and quiet at zero (D-12).

**Adding a level — the exact model to extend** (`internal/tui/recap.go:99-108`):
```go
type recapLevel int

const (
	recapLevelRoot recapLevel = iota
	recapLevelPhase
	recapLevelPlan
)
```
`recapLevelBuild` joins this list. What must move with it, all in the same file:
- `descend()` (`:326-341`) — a new `recapRowBuild` case;
- `ascend()` (`:345-352`) — `recapLevelBuild` ascends to `recapLevelRoot`;
- `recapSelectable` (`:406-414`) and `recapSlot` (`:380-388`) — the build page is a
  reader with no cursor, exactly like `recapLevelPlan` (`recapScrollsViewport`, `:289`);
- `recapRows()` (`:638-650`) — the level dispatch.

**Full-page precedent** (`internal/tui/recap.go:983-993`):
```go
func (m *model) recapPlanBody(plan gsd.Plan) []recapRow {
	lines := m.recapPlanIdentity(plan)
	lines = append(lines, "")
	...
	return recapTextRows(lines...)
}
```
The build-output page is this shape: a headed, unselectable, scrollable reader.
Sanitize every captured output line before it reaches these rows.

**Row kind + identity** (`internal/tui/recap.go:110-134`) — Enter is routed by
kind, never position; the measured line's row carries a stable id (e.g.
`"measured:test"`).

---

### `internal/tui/keys.go` (config, transform) — modified

**Analog:** itself.

**The binding source** (`internal/tui/keys.go:25-58, 61-97`) — every key is
declared in one struct and one constructor:
```go
type KeyMap struct {
	Up       key.Binding
	...
	Refresh key.Binding
	Switch key.Binding
	Help   key.Binding
	Esc    key.Binding
	Quit   key.Binding
	Interrupt key.Binding
}
```

**Per-view wording of one binding** (`internal/tui/keys.go:118-142`) — the
precedent for the build/test keys' help text:
```go
func (k KeyMap) switchHint(to string) key.Binding {
	hint := k.Switch
	hint.SetHelp("tab", to)
	return hint
}
```

**Ladder + overlay are pure functions of a `KeyMap` value** (`internal/tui/keys.go:150-195`).
D-03 makes the bindings' *existence* conditional, so follow RESEARCH Pattern 3:
build the active `KeyMap` once when the config loads and store it on the model —
never filter the ladder per frame. Absent config ⇒ the keys are in neither
`fullHelp(viewRecap)` nor `hintLadder(viewRecap)`.

---

### `internal/tui/model.go` (controller, event-driven) — modified

**Analog:** itself.

**Where new messages land** (`internal/tui/model.go:585-626`) — the `planningMsg`
branch is the exact template for `measuredRunMsg` (epoch guard, transients
cleared by the publication, `syncBody()` at the end, never a timer).

**Teardown hook** (`internal/tui/model.go:485-500`):
```go
func (m *model) Close() {
	m.mu.Lock()
	f := m.follower
	m.follower = nil
	m.followGen++ // retire the epoch: the closing follower's error is expected
	src := m.planning
	m.planning = nil
	m.planningGen++
	m.mu.Unlock()
	if f != nil {
		_ = f.Close()
	}
	if src != nil {
		_ = src.Close()
	}
}
```
The command runner's context **must** be cancelled here (Pitfall 6: a `tea.Cmd`
goroutine outliving the model). Verify with the ESRCH probe in the soak.

**Error text never enters the frame** (`internal/tui/model.go:441-462`) — fixed
literals in the frame, the value to stderr after the terminal is restored:
```go
if followErr := m.followErr; followErr != nil {
	fmt.Fprintf(os.Stderr, "efx-next: %v\n", followErr)
}
```

---

### `internal/tui/live.go` (component, event-driven) — modified (likely)

**Analog:** itself.

**Staleness without a new ticker** (`internal/tui/live.go:50-65` — Pitfall 8's
only sanctioned solution):
```go
func (m *model) refreshLabels(now time.Time) bool {
	next := make([]string, len(m.win.Commits))
	changed := len(m.labels) != len(next)
	for i, c := range m.win.Commits {
		next[i] = render.AgeLabel(c.AuthorDate, now)
		if !changed && next[i] != m.labels[i] {
			changed = true
		}
	}
	if !changed {
		return false
	}
	m.labels = next
	m.rebuildRows()
	return true
}
```
The measured ages ("2m ago", "just now") refresh through this same
`labelTickMsg` branch (`internal/tui/model.go:560-571`), mutating the model only
when the label text actually changes. **No new `tea.Tick` call site.**

**State-zone precedence list** (`internal/tui/live.go:115-181`) — the recap's own
pair:
```go
switch {
case m.recapUpdating:
	return render.Style(updatingLabel, render.SGRBoldRed, m.profile.Enabled)
case m.recapStale:
	return render.Style(staleLabel, render.SGRDim, m.profile.Enabled)
case m.recap.vanished:
	return m.stateStyle(vanishedLabel)
}
```
Any new measured transient literal joins **this** list, in a documented position.

**Styling helper** (`internal/tui/live.go:186-191`): `m.stateStyle` — never a raw
SGR string at a render site.

---

### `cmd/efx-next/main.go` (CLI route, request-response) — modified

**Analog:** itself.

**The root derivation, both call sites** (`cmd/efx-next/main.go:107-115` for
`runTUI`, `:270` for `runRecap`):
```go
root := filepath.Dir(gitDir)
```
RESEARCH Finding 2 + Open Question 3: this is wrong inside a linked worktree
(`filepath.Dir` → `<main>/.git/worktrees`). `git.WorktreeRoot` (`rev-parse
--show-toplevel`) is required for KPI-04's `git status` regardless; routing
`.efx-next.yaml` and the measured side through it is in scope, fixing the
already-shipped `tui.Options.ProjectRoot` is a flag to surface, not a silent fold-in.

**Options struct** (`internal/tui/model.go:87-92`) — the one place the root enters
the TUI:
```go
type Options struct {
	Profile render.Profile
	ProjectRoot string
}
```

---

### `internal/git/*_test.go` (new tests)

**Analog:** `internal/git/log_test.go:40-121` — external `package git_test`, a real
temp repo, no mocking.

**Fixture + helpers** (`internal/git/log_test.go:40-121`, `refs_test.go:16-18`):
```go
type repo struct { ... }
func newRepo(t *testing.T, commits int) *repo { ... }
func (r *repo) git(args ...string) string { ... }
func (r *repo) gitDir() string { ... }

r := newRepo(t, 3)
r.git("branch", "topic")
```
The status tests need a **richer fixture** than exists (RESEARCH Wave 0 gap):
staged/unstaged/rename/untracked-directory/conflict states, plus a
`vendor/` + `*.min.js` + generated-marker tree for the LOC tests.

**Assertion style** (`internal/git/refs_test.go:46-52`): plain `t.Fatalf` with the
whole output printed on mismatch — no assertion library anywhere in the repo.

---

### `internal/tui/soak_test.go` (new — the ROBUST-02 instrumented soak)

**Analogs:** `internal/tui/recapsource_test.go:39-183` (probe + await helpers that
drive real sources without a `tea.Program`) and `internal/tui/live_test.go`
(driving the model with fixed-clock ticks).

**The await discipline** (`internal/tui/recapsource_test.go:137-183`):
```go
src, err := newPlanningSource(root, probe.parse, 7, func(msg tea.Msg) { msgs <- msg })
...
func awaitParse(t *testing.T, msgs <-chan tea.Msg, d time.Duration) ([]tea.Msg, planningMsg)
func assertSilent(t *testing.T, msgs <-chan tea.Msg, d time.Duration)
```
The soak uses the same shape around repeated commits, checkouts, view switches
and command runs, plus RESEARCH's counted dimensions (`runtime.NumGoroutine()`,
`os.ReadDir("/dev/fd")`) with a timed retry loop (Pitfall 9: sample after a
warm-up, retry with backoff, assert the **end state** — the watcher must still
fire after the last iteration).

---

### `internal/tui/recap_test.go` (mod — the reserved-slot guard)

**Analog:** itself, `:1513-1539`. This test **must be deliberately rewritten, not
deleted** (T-04-22, CONTEXT's code_context):
```go
t.Run("the reserved measured position renders no text at all", func(t *testing.T) {
	if rows := recapMeasuredPosition(); len(rows) != 0 { ... }
	...
	if !strings.Contains(last, "- parse problems: ") {
		t.Errorf("the root body's last line is %q, want the parse-problems line: the reserved position grew a band", last)
	}
})
```
The rewrite keeps the spirit: with no config and no measured data the section
still says nothing false.

**Harness helpers to reuse** (`internal/tui/recap_test.go:449-487`):
`recapFixtureModel` (real `gsd.Parse` over a copied fixture, fails on any
problem), `renderRecapModel`, `renderRecapFrame` (resize → render → assert fits).

**Golden conventions** (`internal/tui/golden_test.go:143-164`): `testdata/<name>.golden`,
`-update` regeneration, and the hard rule that a monochrome fixture contains no
ESC byte.

---

### `test/readonly_test.go` + `test/harness_test.go` (mod — integration rounds)

**Analogs:** themselves.

**Build-once + subprocess** (`test/harness_test.go:21-42, 138-153`): `TestMain`
builds the binary once; `runEf` runs it in an explicit `dir`; `gitAt` drives real
git; `newTempRepo` is the one-commit fixture to extend.

**The read-only proof** (`test/readonly_test.go:20-120`): `digestTree` records a
recursive content digest of `.planning/`, `lockFilesUnder` walks for any `*.lock`,
and `snapshotState`/`repoBaseline` compare status, HEAD and **index mtime** before
and after every run path. The new measured refresh and a build/test run extend
this round unchanged (Pitfall 7's assertion: `.git/index` mtime must not move).

**Offline closure check** (`test/network_test.go:38-88`): `GOPROXY=off go list -deps`
must succeed and the net-prefixed allowlist holds — this is what must stay green
after the one-time gocloc fetch.

---

## Shared Patterns

Numbering continues the phase-3 series (03-PATTERNS "Shared Pattern 9" is the
bounded, symlink-refusing walk referenced in `internal/gsd/scan.go`).

### 11. The exec seam: `internal/git` is the only place git is forked
**Source:** `internal/git/log.go:24-58` (`gitEnv`, `runGit`, `runGitIn`).
**Apply to:** `head_tree.go`, `blobs.go`, `status.go`, and anything that later
needs the batch stream.
```go
cmd := exec.CommandContext(ctx, "git", args...)
cmd.Env = gitEnv() // GIT_OPTIONAL_LOCKS=0, GIT_PAGER=cat, GIT_TERMINAL_PROMPT=0
```
No shell ever (`argv` slices only), no local env slice, no `os/exec` at a
`internal/measured` call site. `blobs.go` needs a **new sibling seam in this
package** (verified: nothing in the repo feeds a child's stdin today).

### 12. Lifecycle discipline: one constructor, one Run, one idempotent Close, one epoch
**Source:** `internal/tui/recapsource.go` (whole file).
**Apply to:** `internal/measured/runner.go`, `internal/tui/measuredstate.go`, all
of `internal/tui/model.go`'s new branches.
- construction guards nil seams with a typed error naming Op/Path;
- every message carries the epoch, every receiving branch's first line is the guard;
- `Close` sets a flag under a mutex, never waits on the loop, never emits after close;
- `post` checks `stopped()` but does not hold the lock across the emit.

### 13. Update and View are pure; everything long-running posts messages
**Source:** `internal/tui/model.go:1-9` (package doc), `internal/tui/view.go:91-96`.
**Apply to:** every new measured path.
```go
// render ... reads no clock — every relative label was stamped into a
// row string when the window arrived — so two consecutive calls on an
// unmodified model return identical bytes and the renderer's frame-skip holds
```
Consequence for D-17: the staleness label is stamped into the model by
`refreshLabels`'s tick (Shared Pattern 18 below), never computed in `View`.

### 14. Model construction: value types, never-nil slices, derive-once, documented copy semantics
**Source:** `internal/gsd/model.go:5-8,430-453`, `internal/gsd/flags.go:1-11,44-67`,
`internal/log/window.go:21-38`.
**Apply to:** `internal/measured/model.go`, `loc.go`, `runner.go`.

### 15. Sanitize at the single parse boundary
**Source:** `internal/log/sanitize.go:23-35`, applied at `internal/log/parse.go:100-105`.
**Apply to:** every captured build/test output line before it reaches the
build-output page, and any `error_pattern`-captured text (Security V5: build
output is untrusted terminal content).
```go
// It is applied at model construction (the parse boundary), never at render
// time: the text presenter emits its own SGR codes ... so a render-time strip
// would remove our own styling.
func Sanitize(s string) string { ... }
```

### 16. Errors are states, values, or fixed literals — never frame text
**Source:** `internal/tui/view.go:134-145` (fixed banner literals),
`internal/tui/model.go:441-462` (error value to stderr after the terminal is restored).
**Apply to:** the runner's failure, the config's validation failure, the LOC
walk's failure. The build-output page shows sanitized *program output*; the
runner's own error text never enters the frame.

### 17. Single precedence lists; transients cleared by state change, never a timer
**Source:** `internal/tui/live.go:115-181` (`footerState`), `internal/tui/recap.go:203-209`
(the vanished flag cleared by the next key press).
**Apply to:** the measured state literals and the `git:` conflict register's
"loud at non-zero, quiet at zero" rule (D-12).

### 18. Zero polling: the only unconditional wake-up is the label tick
**Source:** `internal/tui/live.go:30-65`; package doc `internal/tui/model.go:22-31`.
**Apply to:** every measured refresh trigger — recap entry, HEAD-fingerprint
event, `r`, key press. D-10 adds no watcher; D-17's ages ride the existing tick.

### 19. Published contracts grow by insertion only; render is a pure function of the model
**Source:** `internal/render/recap_text.go`, `internal/render/recap.go:298` and
`internal/tui/recap.go:1259-1263` (the mirror and the recap assert they agree line for line).
**Apply to:** D-13 — the mirror and the JSON envelope are **not touched** this
phase, and the measured type never reaches `gsd.Model` so they cannot grow one.

### 20. Read-only is proven on state, not intent; the offline build stays green
**Source:** `test/readonly_test.go:38-120` (recursive digest, lock sweep, index
mtime), `test/network_test.go:38-88` (`GOPROXY=off go list -deps` allowlist).
**Apply to:** the three new traversals, the one-time gocloc fetch, and every
new run path in the soak.

### 21. Test harness: build once, subprocess, real git, explicit cwd, no assertion library
**Source:** `test/harness_test.go`, `internal/git/log_test.go:40-121`,
`internal/tui/golden_test.go:143-164`.
**Apply to:** all Wave-0 tests (RESEARCH "Validation Architecture").

---

## No Analog Found

| File / Area | Role | Data Flow | Reason |
|-------------|------|-----------|--------|
| `go.mod` / `go.sum` change | config | — | A dependency addition has no in-repo analog; follow RESEARCH's one-time fetch + `GOPROXY=off` re-check. |
| Process-group kill (`Setpgid`, `cmd.Cancel`, `WaitDelay`) | service mechanic | — | Nothing in the repo spawns a process it must kill; `internal/git`'s children are short-lived and synchronous. Use RESEARCH's verified Code Example verbatim. |
| Stdin-fed streaming exec seam | adapter mechanic | streaming | Verified: no `cmd.Stdin`/`StdinPipe` anywhere in `internal/` or `cmd/`. The new seam in `internal/git/log.go` must be written fresh, mirroring `runGitIn`'s env discipline. |
| `cat-file --batch` framing parser | utility | streaming/file-I/O | No framed binary-ish stream is parsed anywhere; `internal/log/parse.go` is line-based. RESEARCH Pitfall 4 + its Code Example are the source. |
| `.efx-next.yaml` typed config loader | config | file-I/O | `internal/gsd/frontmatter.go` decodes permissive maps from artifacts, not a typed root config; only the decoder and the safe-read helper transfer. |
| A README / `docs/` (the D-05 trust statement) | docs | — | Verified: the repository has **no** README and **no** `docs/`. RESEARCH Open Question 1 recommends the `?` overlay's recap footnote (currently empty, `internal/tui/view.go:386-391`) plus a README the phase creates — confirm with the user before choosing. |

## Metadata

**Analog search scope:** `internal/git/`, `internal/gsd/`, `internal/tui/`,
`internal/log/`, `internal/render/`, `cmd/efx-next/`, `test/`, `go.mod`.
**Files scanned:** 30 read in full or in targeted ranges (every file cited above);
tracked-source verified with `git ls-files` for all 22 analog paths.
**Pattern extraction date:** 2026-09-15
