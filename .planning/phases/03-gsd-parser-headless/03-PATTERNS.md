# Phase 3: GSD Parser (Headless) - Pattern Map

**Mapped:** 2026-09-14
**Revised:** 2026-09-14 — the five decode/derivation files split out of `phase.go` and `model.go` during planning (`verify.go`, `uat.go`, `vocabulary.go`, `flags.go`, `position.go`) are now classified and assigned; the original 17 rows are unchanged.
**Files analyzed:** 22 (17 new, 5 modified)
**Analogs found:** 21 / 22 — 8 exact, 10 role-match, 3 partial (structural analog only; decode/ordering semantics come from RESEARCH patterns). The one file with no analog is `go.mod`/`go.sum`.

Every analog path below was verified git-tracked with `git ls-files -- <path>` (non-empty). No gitignored mirror paths are cited.

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `internal/gsd/model.go` | model | transform | `internal/log/model.go` | exact |
| `internal/gsd/scan.go` | service (fs adapter) | file-I/O | `internal/watch/watchset.go` | role-match |
| `internal/gsd/frontmatter.go` | utility (parser) | transform | `internal/log/parse.go` | partial (no YAML precedent in repo) |
| `internal/gsd/roadmap.go` | parser | transform | `internal/log/parse.go` | role-match |
| `internal/gsd/state.go` | parser | transform | `internal/log/parse.go` | role-match |
| `internal/gsd/phase.go` | service (aggregation) | file-I/O + transform | `internal/watch/watchset.go` + `internal/log/parse.go` | partial |
| `internal/gsd/order.go` | utility | transform | `internal/log/window.go` (`Slice`, pure fn + table test) | partial (semantics port from gsd-core) |
| `internal/gsd/problems.go` | model | transform | `internal/watch/watch.go` (typed error + sentinel block) | role-match |
| `internal/gsd/verify.go` | parser | transform | `internal/log/parse.go` | role-match |
| `internal/gsd/uat.go` | parser | transform | `internal/log/parse.go` | role-match |
| `internal/gsd/vocabulary.go` | utility (classifier) | transform | `internal/log/parse.go` (named sets) + `internal/log/window.go` (`Slice`, pure fn) | role-match |
| `internal/gsd/flags.go` | utility (derivation) | transform | `internal/log/window.go` (`Slice`, pure fn + table test) | role-match |
| `internal/gsd/position.go` | utility (derivation) | transform | `internal/log/window.go` (`Slice`, pure fn + table test) | role-match |
| `internal/gsd/testdata/**` | fixture | — | `internal/tui/testdata/*.golden` (directory convention) | role-match |
| `internal/render/recap.go` | presenter | request-response | `internal/render/json.go` | exact |
| `internal/render/recap_text.go` | presenter | request-response | `internal/render/text.go` | exact |
| `internal/gsd/*_test.go` | test | — | `internal/log/window_test.go`, `internal/log/parse_test.go` | exact |
| `cmd/efx-next/main.go` (modify) | route | request-response | `runLog` in the same file | exact |
| `test/cli_contract_test.go` (modify) | test | — | `TestCLIContract` in the same file | exact |
| `test/readonly_test.go` (modify) | test | — | `TestReadOnly` + `assertOneShotUntouched` | exact |
| `test/hostile_test.go` (modify) | test | — | `TestHostileRepositoryContentStaysInert` | exact |
| `go.mod` / `go.sum` (modify) | config | — | none (one pinned module, verified offline at v3.0.4) | n/a |

---

## Pattern Assignments

### `internal/gsd/model.go` (model, transform)

**Analog:** `internal/log/model.go`

**Package doc convention** (lines 1-5) — every package states its tier boundary in the package comment. Note the tier difference: `log` is pure and must not import `os`; `internal/gsd` MUST import `os` (it is the sole reader of `.planning/`), so its package comment declares *that* boundary instead (mirror of `internal/watch/watchset.go:1-7`, "the only package in efx-next that imports fsnotify"):

```go
// Package log is the domain tier: the commit-graph model, the sentinel-split
// parser, the sanitizer and the windowing functions. It is pure — it must not
// import os, os/exec or fsnotify outside its test files. If a domain type ever
// needs to read a file or join a path, the tier boundary has leaked.
package log
```

**Model struct convention** (lines 7-28) — flat structs, field comments name the source token, slices documented for their nil contract:

```go
// Commit is one commit row of the bounded window (D-07).
type Commit struct {
	Hash          string   // full object name (%H)
	...
	Subject       string   // %s, sanitized
	...
}

// Window is the bounded slice of the commit graph presented by one extraction.
type Window struct {
	// Head is the resolved HEAD commit SHA, or nil in an unborn repository.
	Head *string
	// Commits is never nil: an empty window marshals to [] and never null.
	Commits []Commit
}
```

Apply the same "never nil — an empty model marshals to []" contract to `Phases` and `Problems` (D-04: `problems[]` is ALWAYS present).

---

### `internal/gsd/scan.go` (service / fs adapter, file-I/O)

**Analog:** `internal/watch/watchset.go` — the repo's only bounded, read-only filesystem walk, and its only `os.Lstat`/symlink-refusal precedent. Secondary: `internal/git/discover.go` for the boundary error.

**Bounded recursive descent, symlinks never followed** (lines 357-381):

```go
// walkNamespaces recurses through one namespace root. depth counts the path
// components below the root, so refs/heads/feature is depth 2 under refs.
func walkNamespaces(roots Roots, dir string, depth int, skip map[string]struct{}, diagnostics *[]string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil // unreadable or vanished: nothing to cover, nothing to report
	}
	var out []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue // ref files, and symlinks (never followed)
		}
		...
		if depth+1 > maxNamespaceDepth {
			*diagnostics = append(*diagnostics, fmt.Sprintf(
				"ref namespace %s is deeper than the %d-level watch bound; ...", child, maxNamespaceDepth))
			continue
		}
```

Two conventions to copy verbatim: degradation is **data** (`append` to a `*[]string` diagnostics accumulator, never an error that aborts the walk), and the bound is a named constant with a comment stating the reason (`maxNamespaceDepth`, watchset.go:33-38).

**Structural guard: Lstat + IsDir + Rel containment + `..` rejection** (lines 404-423):

```go
	// Reject a raw `..` component before anything else: the guard must not rely
	// on filepath.Rel's cleaning to neutralise a traversal spelling.
	for _, part := range strings.Split(filepath.ToSlash(p), "/") {
		if part == ".." {
			return false
		}
	}
	// Lstat, not Stat: a symlink is a non-directory here, so a link pointing out
	// of the git directory can never extend the watch set to its target.
	fi, err := os.Lstat(p)
	if err != nil || !fi.IsDir() {
		return false
	}
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
```

`scan.go`'s artifact read replaces `IsDir` with `Mode().IsRegular()` (the `/dev/zero` refusal, RESEARCH Pattern 6) but keeps this exact three-step spelling. The bounded frontmatter prefix read (64KB cap) has no repo precedent — take it from RESEARCH `plan-scan.cjs:33`.

**Boundary error owned by the adapter** (`internal/git/discover.go:15-34`):

```go
// ErrNotARepo reports that the working directory is not inside a git
// repository. cmd/efx-next maps it to a stderr message and exit 1 (D-09).
var ErrNotARepo = errors.New("not a git repository")

func Discover(ctx context.Context) (string, error) {
	stdout, stderr, err := runGit(ctx, "rev-parse", "--absolute-git-dir")
	if err != nil {
		if isExitCode(err, 128) && strings.Contains(string(stderr), "not a git repository") {
			return "", ErrNotARepo
		}
		return "", fmt.Errorf("git rev-parse --absolute-git-dir: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(stdout)), nil
}
```

`scan.go` does NOT re-implement discovery (D-10): the repo root is `filepath.Dir(gitDir)` from the caller's `git.Discover`, and it never walks up looking for `.git`.

---

### `internal/gsd/frontmatter.go` (utility/parser, transform)

**Analog:** `internal/log/parse.go` (pure line/anchor scanning style) — **partial**: the repo contains no YAML usage at all, so the decode half follows RESEARCH Pattern 3, not a codebase analog.

**Pure-function, sentinel-anchored scanning with an explicit boundary contract** (`internal/log/parse.go:34-48`):

```go
// SplitLine splits one line of git's --graph output at the FIRST occurrence of
// the sentinel token.
//
// The token is emitted by git immediately after the graph prefix and before
// any user-controlled field, so a commit subject that itself contains the
// token cannot move the split point. A token-less line is a raccord
// (continuation) line, identified structurally — never by column counting or
// heuristics.
func SplitLine(line, token string) (prefix, body string, isCommit bool) {
	i := strings.Index(line, token)
	if i < 0 {
		return line, "", false
	}
	return line[:i], line[i+len(token):], true
}
```

Mirror the shape for the `---` fence split: a small pure function returning `(front, body string, ok bool)` with an explicit "identified structurally, never by heuristics" contract, BOM/CRLF tolerant, unterminated fence → `ok=false` plus a `problems` entry (never a panic, never a whole-parse abort).

**Sanitize on entry to the model** (`internal/log/parse.go:59` comment + `:100-103`):

```go
// Every text field passes through Sanitize the moment it enters the model.
...
Subject:       Sanitize(fields[4]),
AuthorName:    Sanitize(fields[5]),
```

The recap equivalent: every string decoded from frontmatter (`name`, `status`, `score`, `message`, verdict text) passes through `log.Sanitize` *inside the gsd package*, so the presenters and Phase 4 inherit it (Shared Patterns #1).

---

### `internal/gsd/roadmap.go`, `internal/gsd/state.go` (parser, transform)

**Analog:** `internal/log/parse.go`

**Line-anchored body scan + explicit field-count contract + skip-don't-error** (lines 60-110, excerpted):

```go
// ParseWindow walks raw extraction lines and builds the bounded Window.
...
// A token-less line is a raccord and appends to the commit above it; a leading
// raccord with no open commit is discarded.
func ParseWindow(lines []string, token string) Window {
	win := Window{Commits: []Commit{}}
	open := -1
	for _, line := range lines {
		...
		if len(fields) != fieldCount {
			// Our own format always emits nine fields; anything else is not a
			// row we produced and is dropped rather than rendered.
			continue
		}
```

The convention is: scan line by line, anchor on a structural prefix, **discard what does not match rather than erroring**, and return a zero-valued-but-non-nil model. For ROADMAP/STATE that becomes: level-agnostic heading anchor (`#{2,4}` — RESEARCH Pattern 2), bullet anchor, table rows keyed by header name (never by column count, Pitfall 9), everything optional (RECAP-04). A line that matches nothing is not a problem; only unreadable, malformed and torn artifacts are (Pitfall 6 — narrowed during planning: a declared phase with no directory is state, not damage, and emits nothing).

Note the shared-state-free signature style: `ParseWindow(lines []string, token string) Window` is a pure function over already-read input. Keep `roadmap.go`/`state.go` the same shape — take `[]byte`/`string`, return parsed structs plus `[]Problem` — and let only `scan.go` do I/O. That keeps the unit tests fixture-string-based (see the test section below).

---

### `internal/gsd/phase.go` (service/aggregation, file-I/O + transform)

**Analogs:** `internal/watch/watchset.go` (discovery predicates), `internal/log/window.go` (derivation over an already-collected set)

**Discovery predicate style** — one small named predicate, heavily commented with the rule's origin (watchset.go:404-411 excerpt above). `phase.go` ports the `plan-scan.cjs` predicates (superseded exclusion, blocked-summary drop, `completed` expression) into the same style: a named function per rule, each citing the upstream rule it ports (Pitfall 7).

**Derivation = pure function over the collected slice** (`internal/log/window.go:21-38`):

```go
// Slice returns the tail slice of a replay-from-root extraction.
//
// skip and limit count commits, not rendered rows (decision lock): raccord
// lines are attached to their commit and are never counted. Flags are clamped
// defensively even though the CLI rejects negatives first. The result is a
// copy, so the caller may mutate it without disturbing the input, and it is
// never nil — an empty window is an empty slice (D-09).
func Slice(commits []Commit, skip, limit int) []Commit {
```

Plan status / phase completion / flag roll-ups (D-01/D-13) follow this pattern: pure, deterministic, table-testable, never nil, documented as "the caller may mutate it" or not as appropriate.

---

### `internal/gsd/order.go` (utility, transform)

**Analog:** `internal/log/window.go` + `internal/log/window_test.go` — **partial**: the repo has no ordering utility; only the pure-function shape is analogous. The *semantics* are a port from gsd-core (RESEARCH Pattern 5), and any deviation there is a RECAP-04 failure.

The convention to copy is the named-constants-with-rationale + total-function style (`internal/log/parse.go:21-32`):

```go
// graphAlphabet is git's own drawing set: every rune the --graph renderer draws
// lane prefixes from (*, |, \, /, _, -, . and space). A parsed prefix that
// stays inside it is the cheap assertion that the sentinel split landed where
// git drew the graph — it is never a sanitizer (Sanitize has already run) and
// never a general text filter.
const graphAlphabet = `*|\/_ -.`
```

`order.go` declares the token grammar (`\d+[A-Z]?(?:\.\d+)*`, phase-id.cjs:61) as a named constant with the same "this is the producer's own grammar" comment, and implements `Compare(a, b PhaseToken) int` with the absent-letter-sorts-first and 0-fill-decimal rules. Exported so the model sort, the JSON order and the text mirror all share one comparator (the `render.RelativeLabel` single-implementation precedent, `internal/render/text.go:87-92`).

---

### `internal/gsd/verify.go`, `internal/gsd/uat.go` (parser, transform)

**Analog:** `internal/log/parse.go` — the same role-match as `roadmap.go`/`state.go`, applied to two more artifact families.

These two files are deliberately the same idiom as the ROADMAP/STATE parsers rather than a second one: line-anchored scanning that **discards what does not match rather than erroring** (`internal/log/parse.go:60-110`), and a table decoded with rows matched to their columns **by header name, never by column count** — the "identified structurally, never by column counting or heuristics" contract `SplitLine` states for itself (`parse.go:34-48`), carried into Pitfall 9. Both are pure over bytes, with the `ParseWindow(lines []string, token string) Window` signature style noted in the `roadmap.go`/`state.go` assignment above, so their tests build artifact bodies from strings; only `scan.go` does I/O.

The header token sets (`#`/`id`, `truth`/`observable`, `verdict`/`status`, `evidence`, `reason`; and `#`, `test`/`name`, `expected`, `result`, `notes`/`reason`) are declared as named package constants with a rationale comment, per the `graphAlphabet` precedent (`parse.go:21-32`) — where the comment's load-bearing content is what the set is *not* for.

### `internal/gsd/vocabulary.go` (utility/classifier, transform)

**Analogs:** `internal/log/parse.go:21-32` for the declaration style, `internal/log/window.go:21-38` for the function style.

`knownVerificationStatus`, `knownUATStatus`, `knownUATResult`, `knownSummaryStatus` and the derived `verificationFailureStatus` are declared beside a comment naming the template each comes from — the `graphAlphabet` shape, where the comment states provenance and limits rather than restating the contents. `classify`, `verdictClass`, `resultHead` and `isBlockedResult` are pure and total, the `Slice` shape: no I/O, no shared state, deterministic, table-testable. The `verdictClass` ordering rule (failure before success before human before unknown) is a decision lock and belongs in the doc comment, the way `Slice` documents its clamping rule there.

### `internal/gsd/flags.go`, `internal/gsd/position.go` (utility/derivation, transform)

**Analogs:** `internal/log/window.go:21-38` (`Slice`) and `internal/render/text.go:87-92` (`RelativeLabel`).

Both are a derivation over an already-collected set, never a reader — the `Slice` shape: pure, deterministic, documented for its nil contract, table-testable with one named case per rule (`internal/log/window_test.go:23-59`). Both are also the single implementation of a rule a later consumer reuses (`projectFlags` sums `phaseFlags`; Phase 4 renders `Project.Current`/`Project.LastComplete`), so they follow the `RelativeLabel` precedent: one exported rule, no second derivation anywhere, and the presenter only formats what it was handed. `position.go`'s distinction from `flags.go` is that its nil result is meaningful in three degenerate cases, so its doc comment carries that contract explicitly rather than only the "never nil" rule `Slice` states.

---

### `internal/gsd/problems.go` (model, transform)

**Analog:** `internal/watch/watch.go:22-44` (sentinel block + typed error carrying Op/Path/Err)

```go
// Sentinel errors carried by the typed Error below.
var (
	// ErrWatchLost means a path we registered is no longer in the kernel's
	// watch list. It is the signature of the silent stall D-12 forbids.
	ErrWatchLost = errors.New("watch registration lost")
	...
)

// Error is the typed watch error: every failure names the operation and the
// path it concerns, so the caller can surface it (D-12) without guessing.
type Error struct {
	Op   string
	Path string
	Err  error
}

func (e *Error) Error() string {
	return fmt.Sprintf("watch %s %s: %v", e.Op, e.Path, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }
```

Same shape, different names: the problem kind constants are a documented block of short strings (`torn`, `malformed-frontmatter`, `unreadable`, `vocabulary`) with a severity rule stated once — RESEARCH A4's list minus `referenced-but-absent`, which planning dropped deliberately: a phase the ROADMAP declares with no directory is state the inventory publishes (`Dir == ""`), not damage it reports, and `SeverityMedium` is therefore declared and ranked but emitted by no rule in this phase. `Error()`'s "names the operation and the path it concerns" is the convention `problems[].message` should read like. Note the contrast the phase depends on: `internal/watch` errors ABORT; `problems` NEVER change the exit code (D-05) — the typed-error convention is shared, the failure policy is deliberately different.

---

### `internal/render/recap.go` (presenter, request-response)

**Analog:** `internal/render/json.go` — exact match (same role, same flow).

**Contract version constant + separate envelope type** (lines 13-40):

```go
// SchemaVersion is the version of the published `efx-next log --json`
// contract. It is the documented escape hatch for a one-way contract (D-06).
const SchemaVersion = 1
...
type jsonEnvelope struct {
	SchemaVersion int          `json:"schemaVersion"`
	Head          *string      `json:"head"`
	Count         int          `json:"count"`
	Commits       []jsonCommit `json:"commits"`
}
```

Recap gets its OWN type and constant (e.g. `recapSchemaVersion`, `recapEnvelope`) with the same doc-comment rationale; do not share or bump `render.SchemaVersion` (RESEARCH Open Question 3, Code Examples).

**The writer** (lines 42-83):

```go
// WriteEnvelope writes one JSON envelope object: schemaVersion, head (the HEAD
// SHA or JSON null), count, and the commits array (D-06/D-07).
//
// encoding/json does the escaping — hand-rolled JSON is how injection bugs
// ship — with SetEscapeHTML(false) so hostile-but-legal commit text stays
// readable while the parse-boundary sanitizer keeps it inert.
//
// Empty slices are constructed explicitly: a nil Go slice marshals to null,
// which would break consumers expecting [].
func WriteEnvelope(w io.Writer, win log.Window) error {
	out := jsonEnvelope{ ..., Commits: make([]jsonCommit, 0, len(win.Commits)) }
	...
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}

// nonNil returns an empty non-nil slice for nil input so it marshals to [].
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
```

`WriteRecapEnvelope(w io.Writer, m gsd.Model) error` mirrors this byte for byte: whole object, `SetEscapeHTML(false)`, one trailing newline via `enc.Encode` (the `TestNDJSONTwoWritesAreTwoParseableLines` pin, `internal/render/json_test.go:196-231`), `make(..., 0, ...)` for every array — including `problems` (D-04) — and `nonNil` for every `[]string` field.

---

### `internal/render/recap_text.go` (presenter, request-response)

**Analog:** `internal/render/text.go` — exact match.

**One write path, SGR only through `Style`, model values only** (lines 12-33, 43-85):

```go
// SGR sequences reproducing the lg1 look. These constants are the only escape
// bytes this binary writes to a terminal, and they only ever wrap the
// sanitized model fields — the presenter is the single write path ...
const (
	SGRReset      = "\x1b[0m"
	SGRBoldBlue   = "\x1b[1;34m" // %h in lg1
	...
	SGRDim = "\x1b[2m"
)

// Styling is applied only when p.Enabled, so colour is a pure overlay on the
// logical content and a pipe receives the same structure as a TTY (D-05).
func WriteText(w io.Writer, win log.Window, p Profile) error {
	...
}

// Style wraps s in the SGR sequence when colour is enabled and returns it
// untouched otherwise, so toggling colour never changes the logical content.
// Exported so the TUI applies the exact same gate with the same palette.
func Style(s, sgr string, enabled bool) string {
	if !enabled {
		return s
	}
	return sgr + s + SGRReset
}
```

`WriteRecapText(w io.Writer, m gsd.Model, p Profile) error` reuses the existing palette constants (no new SGR), applies `Style` only under `p.Enabled` (D-08), and renders Position/Phases/Attention as plain `fmt.Fprintln` lines — the `WriteText` loop shape. The `--color=always` vs `--color=never` byte-equivalence assertion already exists (`test/cli_contract_test.go:185-216`) and must hold for the recap text too.

---

### `internal/gsd/*_test.go` (test)

**Analogs:** `internal/log/window_test.go` (table-driven, in-memory fixtures), `internal/log/parse_test.go` (line-builder helpers), `internal/tui/golden_test.go` (golden files).

**Table-driven with a named case per rule** (`internal/log/window_test.go:23-59`):

```go
	cases := []struct {
		name        string
		skip, limit int
		wantLen     int
		wantFirst   string
	}{
		{"first window", 0, 100, 100, "hash-000"},
		...
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
```

**Fixture-builder helpers that assert the fixture is non-vacuous** (`internal/log/parse_test.go:10-33`):

```go
// commitLine builds one extraction line exactly the way internal/git/format.go's
// tformat: emits it: graph prefix, sentinel token, then the nine
// fieldSep-separated fields.
func commitLine(prefix string, fields [9]string) string {
	return prefix + testToken + strings.Join(fields[:], fieldSep)
}
```

Since `roadmap.go`/`state.go`/`frontmatter.go` are pure over strings, their tests build artifact bodies with equivalent helpers — no temp dirs for the parsers; temp dirs only for `scan.go` (`t.TempDir()` + the `planningFixture` writer shape, `test/readonly_test.go:20-36`) and the golden tree tests.

**Golden files, plain stdlib, `-update` flag** (`internal/tui/golden_test.go:26, 143-164`):

```go
var update = flag.Bool("update", false, "rewrite the golden fixtures instead of comparing them")
...
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got+"\n"), 0o644); err != nil { ... }
		return
	}
	raw, err := os.ReadFile(path)
	...
	if !profile.Enabled && strings.ContainsRune(got, '\x1b') {
		t.Fatalf("monochrome fixture %s contains an ESC byte:\n%s", name, got)
	}
```

If the parser's model gets a `testdata/*.json` golden under `internal/gsd/testdata/`, mirror this exact helper (single trailing newline normalized, `-update` regenerates, no third-party golden library — the comment at golden_test.go:19-25 explains why).

---

### `cmd/efx-next/main.go` (modify — route, request-response)

**Analog:** `runLog` in the same file (lines 114-221) — exact match.

**Dispatch** (lines 40-54):

```go
func run(args []string) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return runTUI(args)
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

`case "recap": return runRecap(args[1:])` lands here (CONTEXT integration point names `main.go:47`).

**Flag block + validation before any work** (lines 114-134):

```go
func runLog(args []string) int {
	fs := flag.NewFlagSet("log", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	asJSON := fs.Bool("json", false, "print one JSON envelope instead of the text mirror")
	...
	if err := fs.Parse(args); err != nil {
		return exitFailure
	}
	// Validated on the parsed integers, before any argv is constructed and
	// before any git process is spawned, so a user value can never reach git
	// as a flag (T-01-03, T-03-03).
	if *limit < 1 || *skip < 0 {
		fmt.Fprintln(os.Stderr, "efx-next: --limit must be at least 1 and --skip must be at least 0")
		return exitFailure
	}
```

**One profile resolution, then discovery, then `ErrNotARepo` mapping** (lines 138-150):

```go
	// The colour profile is resolved exactly once per invocation and passed
	// down; no presenter inspects the environment or the stream itself (D-05).
	profile := render.ProfileFrom(*colorMode, os.Stdout)

	ctx := context.Background()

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

**Presenter dispatch at the tail** (lines 208-220):

```go
	if *asJSON {
		if err := render.WriteEnvelope(os.Stdout, win); err != nil {
			fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
			return exitFailure
		}
		return exitOK
	}

	if err := render.WriteText(os.Stdout, win, profile); err != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", err)
		return exitFailure
	}
	return exitOK
```

`runRecap` differs in exactly one place: the torn-guard branch (main.go:181-195 is the log's `log.GuardedExtract(4, ...)` call site) must NOT map exhaustion to `exitFailure` — D-05 says record a `torn` problem and exit 0. Keep the 4-attempt budget and the `fingerprint func() (string, error)` closure shape.

---

### `test/cli_contract_test.go` (modify) / `test/readonly_test.go` (modify) / `test/hostile_test.go` (modify)

**Analogs:** the same files' existing suites — extend, don't restructure.

**CLI contract additions** — one `t.Run` per published rule; `contractEnvelope` is the decode-target precedent (`test/cli_contract_test.go:23-33`):

```go
// contractEnvelope decodes exactly the published fields of the `log --json`
// contract (D-06). Commits is a []json.RawMessage on purpose: an empty JSON
// array decodes to a non-nil empty slice while JSON null decodes to nil, so
// the empty-repository contract can distinguish the two ...
type contractEnvelope struct {
	SchemaVersion int               `json:"schemaVersion"`
	Head          *string           `json:"head"`
	Count         int               `json:"count"`
	Commits       []json.RawMessage `json:"commits"`
}
```

The recap twin decodes `schemaVersion` and `problems []json.RawMessage` the same way: an empty `.planning/` must publish `"problems":[]`, never `null` (D-04). The `sgrSequence` regexp (line 21) and `runEfEnv` (lines 39-57) are reused as-is for the recap colour-equivalence subtest.

**Read-only additions** — the helpers are named in the research and already exist; a recap round is one `t.Run` in `TestReadOnly` (lines 184-198 are the model):

```go
	t.Run("one-shot json", func(t *testing.T) {
		stdout, stderr, code := runEf(t, repo, "log", "--json")
		if code != 0 {
			t.Fatalf("log --json: exit code %d, want 0; stderr: %s", code, stderr)
		}
		...
		base = assertOneShotUntouched(t, repo, base, "log --json")
	})
```

`planningFixture` (lines 20-36), `digestTree` (lines 43-79) and `assertOneShotUntouched` (lines 145-178) are used unchanged; the recap fixture plants real artifact files so the parser actually reads them (a vacuous fixture would pass the digest check trivially).

**Hostile additions** — the assertion helper and the "fixture self-check first" discipline (`test/hostile_test.go:27-40, 61-66`):

```go
// assertNoControlRune fails when s carries any rune below 0x20 other than
// newline, any DEL, or any rune in the C1 range — the ROBUST-03 assertion.
func assertNoControlRune(t *testing.T, name, s string) {
	...
}
...
	// Fixture self-check: git really did store the hostile bytes, so a green
	// run cannot be the accidental result of a benign fixture.
	raw := gitAt(t, repo, "log", "-1", "--format=%s")
	if !strings.Contains(raw, "\x1b[31m") {
		t.Fatalf("the fixture commit's subject lost its escape bytes: %q", raw)
	}
```

The recap variant writes a `.planning/` tree whose titles/statuses/verdicts carry ESC/OSC/C1/DEL/TAB, self-checks the bytes landed on disk, then asserts `assertNoControlRune` on both `recap` and `recap --json` stdout (strip only the presenter's own SGR under `--color=always`, exactly as `TestHostile` does at lines 116-133).

---

## Shared Patterns

### 1. Sanitize at the parse boundary (the single site)
**Source:** `internal/log/sanitize.go:23-35`
**Apply to:** every string entering `internal/gsd` (frontmatter values, headings, bullet text, table cells, verdicts, `problems[].message`)

```go
// It is applied at model construction (the parse boundary), never at render
// time: the text presenter emits its own SGR codes for the lg1 mirror, so a
// render-time strip would remove our own styling. Sanitizing on entry means
// the JSON presenter, the text presenter and the future TUI all inherit the
// guarantee for free.
func Sanitize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\t':
			b.WriteRune(' ')
		case unicode.IsPrint(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}
```

Call it on the way in, never in `internal/render` (a render-time strip would delete the presenter's own SGR — `render/json_test.go:98-129` pins exactly this boundary).

### 2. Torn-read guard around the whole scan+parse
**Source:** `internal/log/window.go:65-91` (used at `cmd/efx-next/main.go:181-195`)
**Apply to:** `internal/gsd/scan.go`'s tree parse

```go
// Read fp₁, call extract, read fp₂; when the fingerprints are equal, the
// extraction was bracketed by an unchanged repository and is returned.
// Otherwise the value is discarded — a mid-write snapshot is never presented
// as final — and the attempt repeats, up to the budget. Exhausting the budget
// returns a typed error wrapping ErrTornRead.
func GuardedExtract[T any](attempts int, extract func() (T, error), fingerprint func() (string, error)) (T, error) {
```

Budget 4, same closure signature. The recap-specific difference (RESEARCH Pattern 4): on `errors.Is(err, log.ErrTornRead)` parse the last snapshot, append a `torn` problem, and return exit 0 — D-05 forbids failing on degradation.

### 3. Typed errors; `main` is the only `os.Exit`
**Source:** `internal/watch/watch.go:34-44` (struct + `Unwrap`), `cmd/efx-next/main.go:1-4, 31-38`
**Apply to:** any error `internal/gsd` returns for a fatal condition (unreadable `.planning/`); everything else is a `problems[]` entry

```go
// Exit codes. The published contract is deliberately two-valued so a script
// can branch on a single condition (01-03 decision lock): 0 is success,
// including the empty-repository case; 1 is every rejected flag, unknown
// invocation, outside-a-repository run and runtime failure.
```

### 4. Discovery is `internal/git.Discover`, mapped once per subcommand
**Source:** `internal/git/discover.go:17, 25-34`; mapping in `cmd/efx-next/main.go:84-92, 142-150`
**Apply to:** `runRecap` — identical block, so "outside a git repository" reads the same in every subcommand (D-10).

### 5. JSON: whole document, explicit empty slices, one trailing newline
**Source:** `internal/render/json.go:45-50, 72-83`
**Apply to:** `internal/render/recap.go` — including `Problems: make([]jsonProblem, 0, ...)` (D-04).

### 6. Colour profile resolved once, styling is a pure overlay
**Source:** `internal/render/color.go:32-53`, `internal/render/text.go:80-85`
**Apply to:** `runRecap` (one `render.ProfileFrom` call) and `recap_text.go` (only `Style`).

```go
func ProfileFrom(mode string, stdout *os.File) Profile {
	terminal := term.IsTerminal(int(stdout.Fd()))
	return Profile{
		Enabled:  colorEnabled(mode, terminal, os.Getenv("NO_COLOR")),
		Terminal: terminal,
	}
}
```

### 7. Test harness: build once, subprocess, explicit cwd
**Source:** `test/harness_test.go:24-42, 138-153`
**Apply to:** every new recap integration assertion — `runEf(t, repo, "recap", "--json")`, never a direct package call, for anything that is a published contract.

### 8. Read-only proof: recursive `.planning/` digest
**Source:** `test/readonly_test.go:43-79, 145-178`
**Apply to:** the recap rounds (ROBUST-04) — no writes anywhere in the parse path (no cache, no lock).

### 9. Bounded, symlink-refusing, regular-file-only walk
**Source:** `internal/watch/watchset.go:357-381, 391-425`
**Apply to:** `internal/gsd/scan.go` — `os.ReadDir` for descent, `os.Lstat` before every read, `Mode().IsRegular()` check, `..` rejected before `filepath.Rel`, depth/prefix caps as named constants.

### 10. Diagnostics are data, not stderr
**Source:** `internal/watch/watchset.go:344-355` (`diagnostics []string` accumulator), surfaced once by `cmd/efx-next/main.go:302-315`
**Apply to:** `problems[]` — D-04 is stricter than the watch precedent: problems ride in the envelope, and stderr stays reserved for fatal errors and usage.

---

## No Analog Found

Files (or file-halves) with no close match in this repo; the planner should point these at the RESEARCH patterns and the tracked gsd-core reference readers instead.

| File / part | Role | Data Flow | Reason |
|-------------|------|-----------|--------|
| `internal/gsd/frontmatter.go` — the `yaml.Unmarshal` half | utility | transform | No package in efx-next imports a YAML library; there is no permissive-decode precedent to copy. Use RESEARCH Pattern 3 + Pitfall 1 (raw scalar preservation for `1.0` / `02` / `"52.2"`) and pin `go.yaml.in/yaml/v3 v3.0.4` (v3.0.2 is not in the offline cache). |
| `internal/gsd/order.go` — the comparison logic | utility | transform | No ordering/parsing-of-identifiers utility exists in Go here. Port `comparePhaseNum` semantics from the tracked `.claude/gsd-core/bin/lib/phase-id.cjs:646-700` (RESEARCH Pattern 5, V11) — the port is the pinned behavior, not an invention. |

**Deliberately excluded from this map** (per orchestrator guidance): efx-mux TypeScript files (`/Users/lmarques/Dev/efx-mux/src/services/gsd-parser.ts` etc.) are inputs to *parser semantics*, never Go code patterns to mirror — its H3-only scan, `cells.length >= 5` and empty-data-on-error are the anti-patterns (RESEARCH Anti-Patterns, Pitfalls 3/9). Anything under `.planning/` is data, not code.

## Metadata

**Analog search scope:** `internal/render/`, `internal/log/`, `internal/git/`, `internal/watch/`, `internal/follow/`, `internal/tui/` (+ `testdata/`), `cmd/efx-next/`, `test/` — every Go file in the repository was listed; 14 read in full or by section.
**Files scanned:** 51 Go source files in the repo; 20 read (in full or by section) for excerpts.
**Tracked-source gate:** every cited analog verified with `git ls-files -- <path>` (non-empty output).
**Pattern extraction date:** 2026-09-14

---

## Pattern Mapping Complete

**Phase:** 3 - GSD Parser (Headless)
**Files classified:** 22 (17 new, 5 modified)
**Analogs found:** 21 / 22 (8 exact, 10 role-match, 3 partial, 1 none)

### Coverage
- Files with exact analog: 8 (`model.go`, `recap.go`, `recap_text.go`, `cmd/efx-next/main.go`, `cli_contract_test.go`, `readonly_test.go`, `hostile_test.go`, `internal/gsd/*_test.go`)
- Files with role-match analog: 10 (`scan.go`, `roadmap.go`, `state.go`, `problems.go`, `testdata/`, `verify.go`, `uat.go`, `vocabulary.go`, `flags.go`, `position.go`)
- Files with partial analog only: 3 (`frontmatter.go` — no YAML precedent in the repo, so the decode half follows RESEARCH; `phase.go` — the aggregation shape matches, the plan/summary semantics are ported from `plan-scan.cjs`; `order.go` — the pure-function shape matches, the comparison semantics are ported from `phase-id.cjs`)
- Files with no analog at all: 1 (`go.mod`/`go.sum` — one pinned module, version verified offline)

### Key Patterns Identified
- Presenters never invent: `recap.go` mirrors `WriteEnvelope` exactly (whole object, `SetEscapeHTML(false)`, one newline, `make(..., 0, ...)` arrays); `recap_text.go` reuses the existing SGR constants and `Style`.
- Sanitize once, at the parse boundary (`log.Sanitize` on every string entering the gsd model); presenters emit only their own SGR; the boundary itself is pinned by `render/json_test.go:98-129`.
- Torn reads reuse the generic `log.GuardedExtract` (4 attempts) with a recap-specific failure policy: record a `torn` problem and exit 0 (D-05), where `runLog` fails typed.
- Degradation is data: `problems[]` always present and possibly empty, mirroring the `diagnostics []string` accumulator precedent in `internal/watch` — but stricter, in-band.
- The walk is bounded and defensive: `os.ReadDir` descent, `os.Lstat` + `IsRegular` before every read, `..` rejected before `filepath.Rel`, caps as named constants (mirror of `watchset.go`).
- Tests extend the existing suites rather than adding frameworks: table-driven in-memory parsers, `t.TempDir()` + `planningFixture` for the scanner, `digestTree`/`assertOneShotUntouched` for read-only, `assertNoControlRune` for hostile content, `-update` goldens only if the model gets a golden file.
- The five decode/derivation files that planning separated out of `phase.go`/`model.go` are all one of two shapes and nothing else: a **pure parser** over bytes in `internal/log/parse.go`'s idiom (`verify.go`, `uat.go`), or a **pure derivation** over an already-collected set in `internal/log/window.go`'s `Slice` idiom (`vocabulary.go`'s functions, `flags.go`, `position.go`). Neither shape does I/O; `scan.go` remains the only reader.

### File Created
`/Users/lmarques/Dev/efx-next/.planning/phases/03-gsd-parser-headless/03-PATTERNS.md`

### Ready for Planning
Pattern mapping complete. The planner can reference each analog's `file:line` excerpts directly in PLAN.md actions; the three partial-analog files (`frontmatter.go`'s YAML decode, `phase.go`'s plan/summary semantics, `order.go`'s comparison port) should cite the RESEARCH patterns instead.
