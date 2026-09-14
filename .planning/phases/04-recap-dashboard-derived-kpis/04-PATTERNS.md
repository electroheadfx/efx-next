# Phase 4: Recap Dashboard & Derived KPIs - Pattern Map

**Mapped:** 2026-09-14
**Files analyzed:** 18 (13 source/entry files, 2 of them discretionary; 5 test/fixture groups)
**Analogs found:** 18 / 18 (every file has at least a role-match analog; none is greenfield-except-research)

Every analog path in this document was verified git-TRACKED with `git ls-files` (no `.gsd/` mirror paths, no gitignored trees).

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `internal/gsd/model.go` (mod) | model/domain | transform (derivation) | itself — `Totals`/`RecomputeTotals` (:358-391); `internal/gsd/position.go` | exact |
| `internal/gsd/gsd.go` (mod) | service/domain | batch (tree scan → derivations) | itself — `parseTree`/`RecomputeTotals` call site (:126-133) | exact |
| `internal/gsd/derive.go` (new — discretionary, may be additions to `gsd.go`/`position.go`) | service/domain | transform | `internal/gsd/position.go`; `internal/gsd/flags.go` | role-match |
| `internal/tui/model.go` (mod) | controller | event-driven | itself — `follower` seam + epoch + `updateKey` ladder (:96-111, :255-273, :842-876) | exact |
| `internal/tui/recap.go` (new) | component + store (view state) | request-response (level nav) | `internal/tui/row.go` (row model, clamped cursor); `internal/tui/live.go` (pure state machine) | role-match |
| `internal/tui/recapsource.go` (new) | service/adapter (planning source) | event-driven (fsnotify + debounce) | `internal/follow/follow.go`; `internal/watch/watch.go` | exact (role + flow) |
| `internal/tui/keys.go` (mod) | config (keymaps) | request-response | itself — `KeyMap` is the single binding source | exact |
| `internal/tui/view.go` (mod) | component (renderer) | transform | itself — `render`/`body`/`footer`/`footerZones` | exact |
| `internal/tui/live.go` (mod) | component (state precedence) | event-driven | itself — `footerState`/`banner` precedence lists | exact |
| `cmd/efx-next/main.go` (mod) | config (entry point) | request-response | itself — `runTUI` (:64-116); root derivation already in `runRecap` (:262-266) | exact |
| `internal/render/recap.go` (mod) | renderer (published contract) | transform | itself — explicit field projection `recapFlags` (:350-361) | exact |
| `internal/render/recap_text.go` (mod — discretionary) | renderer | transform | itself — Attention lines (:74-79), `recapProblemsLine` (:191-197) | exact |
| `test/live_tree_test.go` (mod — Wave 0) | test | n/a | itself — counted literals (:168-172, :183-185) | exact |
| `internal/tui/recap_test.go` (new) | test | n/a | `internal/tui/model_test.go` (harness seams); `golden_test.go` | exact |
| `internal/tui/recapsource_test.go` (new) | test | n/a | `internal/tui/live_test.go` (`fakeFollower`); `test/follow_integration_test.go` | exact |
| `internal/gsd/*_test.go` additions (mod) | test | n/a | `internal/gsd/flags_test.go`; `position_test.go` | exact |
| `internal/render/recap_test.go` (mod) | test | n/a | itself — `jsonKeySetIs`/`jsonObjectAt` key-set assertions | exact |
| `internal/tui/testdata/golden-recap-*.golden` (new) | fixtures | n/a | existing `internal/tui/testdata/*.golden` (8 files) | exact |

## Pattern Assignments

### `internal/gsd/model.go` + `internal/gsd/gsd.go` (model, derivation)

**Analog:** themselves — the new fields are additive to structures that already exist.

**Additive-field doc convention** (model.go:72-82) — every declared/derived pair is documented where it is declared; the new `Totals.CompletePhases`, coverage figure and divergence flags must be documented the same way:

```go
	// DeclaredPlans and DeclaredComplete are what the ROADMAP *claims* about
	// this phase ("(3/3 plans)" in a bullet, the "Plans Complete" cell of the
	// Progress table). They are deliberately kept apart from PlanCount and
	// SummaryCount above, which are derived from artifacts on disk: the whole
	// point of the recap is that a claim and a derivation can disagree.
	DeclaredPlans    int
	DeclaredComplete int
	// Complete is the derived completion fact: at least one plan file was
	// recognised and every one of them has a countable summary (#2349). A phase
	// with no plan files is never vacuously complete.
	Complete bool
```

**The roll-up extension point** (model.go:376-391) — `RecomputeTotals` already loops the phases; `CompletePhases` and the coverage roll-up belong in this loop, nowhere else:

```go
func (m *Model) RecomputeTotals() {
	t := Totals{
		Phases:   len(m.Phases),
		Problems: len(m.Problems),
	}
	t.ProblemsLow, t.ProblemsMedium, t.ProblemsHigh = severityCounts(m.Problems)
	t.Flags = projectFlags(m.Phases)
	for _, p := range m.Phases {
		t.Plans += p.PlanCount
		t.Summaries += p.SummaryCount
	}
	m.Totals = t
}
```

**Declared-string convention** (model.go:333-341) — `RawProgress` fields stay strings; the divergence check parses/compares but the published model keeps the raw spelling:

```go
// RawProgress carries STATE.md's declared progress counters as raw strings. They are
// numbers in the artifact and identifiers of nothing: re-reading them as text
// preserves "02" and "1.0" and leaves the interpretation to the consumer.
type RawProgress struct {
	TotalPhases     string
	CompletedPhases string
	TotalPlans      string
	CompletedPlans  string
}
```

**Pointer-alias convention** (model.go:30-37) — derived entities are published as pointers aliasing `m.Phases` elements; a presenter compares by pointer identity and never re-runs the rule.

**Call-site order** (gsd.go:126-133) — every derivation runs after `sortPhases` and before `RecomputeTotals`; new derivations slot into this sequence:

```go
	m.Phases = applyProgress(mergeInventory(scan.Phases, rm.Phases), rm.Rows)
	sortPhases(m.Phases)
	m.Project.Current, m.Project.LastComplete = derivePosition(m.Phases)
	m.RecomputeTotals()
```

**Pitfall to respect (RESEARCH Pitfall 5):** `Phase.Status` is the ROADMAP-declared value (roadmap.go:514-532 `fillDisplay` overwrites it) — do NOT build the phase-level divergence from `Status` vs a "derived status" that does not exist. Divergence inputs that ARE separately published: `DeclaredPlans`/`DeclaredComplete` vs `PlanCount`/`SummaryCount`/`Complete`; project level: `State.Progress` vs `Totals`.

### `internal/gsd/derive.go` (new, discretionary) — or additions to `gsd.go`/`position.go`

**Analog:** `internal/gsd/position.go` (the whole file, 38 lines)

**The derivation-file pattern** (position.go:1-38) — a small, pure, deterministic file whose doc states the rule once, the nil/zero semantics, and who consumes it:

```go
// derivePosition computes the recap's two derived position pointers over an
// inventory the caller has already ordered canonically (sortPhases).
//
// It is a pure derivation over an already-collected slice — no I/O, no map
// iteration, deterministic — and it is the single implementation of the rule:
// Current is the first phase that is not complete, LastComplete is the last
// phase that is. Phase 4 renders these same two fields off the same model, so
// a second derivation anywhere would be a second answer to one question (D-01).
// ...
// The returned pointers ALIAS the input slice's own elements, never copies, so a
// consumer compares them by pointer identity against &phases[i] rather than by
// re-running the rule.
func derivePosition(phases []Phase) (current, lastComplete *Phase) {
	for i := range phases {
		if phases[i].Complete {
			lastComplete = &phases[i]
			continue
		}
		if current == nil {
			current = &phases[i]
		}
	}
	return current, lastComplete
}
```

**Sum-of-stored-fields pattern** (flags.go:75-84) — a project roll-up must SUM stored per-entity values, never recompute them:

```go
// projectFlags is the field-wise sum of the phases' flags. It reads the phases'
// stored Flags rather than recomputing them, so the project total and the
// per-phase numbers are the same numbers added up and can never disagree
func projectFlags(phases []Phase) Flags {
	var flags Flags
	for i := range phases {
		flags.HumanCheckpoints += phases[i].Flags.HumanCheckpoints
		...
	}
	return flags
}
```

Plan the coverage figure as **numbers** (`Percent int` + reused `Plans`/`Summaries`, per RESEARCH Open Question 1); the view formats.

### `internal/tui/model.go` (controller, event-driven)

**Analog:** itself — the follower machinery is the exact template for the planning source's lifetime and message discipline.

**The interface + constructor seam** (:96-111) — copy this shape for `planningSource`:

```go
// follower is the model's handle on one running follower: the operations the
// model drives it through. It is an interface so the rebuild path — the one
// place the model closes and re-creates a follower — is testable without
// forking git; the production implementation is *follow.Follower.
type follower interface {
	SetLimit(n int)
	SetQuery(q *git.SearchSpec)
	ForceRefresh(ctx context.Context) error
	Diagnostics() []string
	Close() error
	Run(ctx context.Context) error
}

// defaultNewFollower is the production constructor behind the newFollower seam.
func defaultNewFollower(roots watch.Roots, opts follow.Options, emit follow.EmitFunc) (follower, error) {
	return follow.New(roots, opts, emit)
}
```

**The settable-constructor field** (:255-259) and **the send seam** (:271-273):

```go
	newFollower func(roots watch.Roots, opts follow.Options, emit follow.EmitFunc) (follower, error)
	...
	// send posts a message into the program. runTUI assigns it Program.Send
	// before Run; tests assign a collector.
	send func(tea.Msg)
```

**The epoch guard** (:1316-1330) — a superseded source's late message must be dropped; the planning source's `planningGen` mirrors `followGen` exactly:

```go
func (m *model) fail(gen int, err error) {
	if m.current(gen) {
		m.send(followErrMsg{gen: gen, err: err})
	}
}

func (m *model) current(gen int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.followGen == gen
}
```

**The message-envelope convention** (:66-90) — every async message carries `gen int`; the torn/stale policy keys on the payload, not on an error:

```go
type windowMsg struct {
	gen int
	win log.Window
}
```

**The key-dispatch insertion point** (:842-895) — `m.clearCopy()` first, interrupt second, prompt/help modes third, then the shared branch. `Tab` slots after the help block, before the log branch; the recap branch dispatches on `m.view` after that.

**The help-close branch — leave it as it is** (:865-868): it restores the base rung of the mode ladder, and `modeLog` here names that rung, not the log *view*:

```go
		if keyMatches(msg, m.keys.Help, m.keys.Esc, m.keys.Quit) {
			m.mode = modeLog
			return m, nil
		}
```

The view dimension lives in `m.view` (a `viewKind`), which this branch never writes, so the overlay already closes back into whichever view opened it. Assigning `m.view` here would not compile (`viewKind` and `mode` are distinct types) and would fuse two dimensions the design keeps orthogonal. An earlier note here read the branch as "hard-returning the log mode" (as does the RESEARCH Pattern 1 comment it cited); that reading is superseded — 04-01 T1 holds the behaviour with `TestViewSwitchState` and edits no code in this branch.

**Run signature** (:347) — `func Run(ctx context.Context, roots watch.Roots, opts follow.Options, profile render.Profile) error`; Phase 4 threads the project root here. RESEARCH recommends a small `tui.Options` struct rather than a fifth positional parameter.

### `internal/tui/recap.go` (new — view state: levels, rows, collapse, cursor)

**Analog:** `internal/tui/row.go` (row model + clamped cursor arithmetic) and `internal/tui/live.go` (pure state machine).

**Structural types** (row.go:21-64) — kinds are typed constants, never text scanning; the cursor indexes domain entities (commit/plan), never rendered rows:

```go
type rowKind uint8

const (
	rowCommit rowKind = iota
	rowRaccord
)
...
type row struct {
	kind      rowKind // commit or raccord, decided when the window arrives
	commitIdx int     // index into log.Window.Commits; -1 for a raccord row
	graph string
	text  string
}
```

The recap's `recapRowKind` follows this: `sectionHeading | phase | waveHeader | plan | detail | kpi`, with selectability a property of the kind (RESEARCH Pattern 2). `text` carries already-sanitized model strings only.

**Build-once, O(1) maps** (row.go:75-119) — `buildRows(win, profile, labels, t) rowSet` builds rows and the index maps in one pass. The recap's `buildRecapRows(level, model, width)` is the same discipline: build once per level/content change, rebuild only when data or tier changes (mirrors `rebuildRows`, model.go:684-687).

**Clamp totality** (row.go:230-241) — every index arithmetic is total for an empty input:

```go
func (rs rowSet) clampCommit(i, commits int) int {
	if commits <= 0 {
		return 0
	}
	if i < 0 {
		return 0
	}
	if i >= commits {
		return commits - 1
	}
	return i
}
```

**Pure-file rule** (live.go:1-12) — the file's header states "no timer, no goroutine, no clock read, no process, so it is testable without a tea.Program". `recap.go` must hold that same property; the cursor-follow math (RESEARCH Pattern 3, wrapped-height prefix sum computed with `max(1, (ansi.StringWidth(text)+bodyWidth-1)/bodyWidth)`) is pure arithmetic and belongs here, unit-testable without a terminal.

**Level state** (D-06): level, cursor, per-level `YOffset`, collapsed waves live in `recapState` on the model, preserved across `tab` switches. Identity preservation on refresh (D-17) mirrors `reanchor` (layout.go:127-137): keep the entity if it still exists, else ascend — never an offset.

### `internal/tui/recapsource.go` (new — planning source: watch + debounce + parse)

**Analog:** `internal/follow/follow.go` (role AND data flow: one watcher, one event-armed timer, one emit) and `internal/watch/watch.go` (registration discipline).

**Debounce constant + the "not polling" doc** (follow.go:27-36) — the phase's precedent for the 100 ms unexported constant:

```go
// debounceWindow is how long the follower waits for a burst of filesystem
// events to finish before it looks at the repository. Decision lock: 100 ms as
// an unexported constant — deliberately not a flag and not an environment
// override, because a tuning knob invites misconfiguring a value with a wide
// margin (observed bursts complete within ~30 ms against the 1 s budget).
//
// A debounce timer is NOT polling: it is armed only by a filesystem event and
// cannot fire on its own, so the zero-idle-CPU invariant holds. Nothing in
// this package creates a ticker, and nothing sleeps in a loop.
const debounceWindow = 100 * time.Millisecond
```

**Ownership struct** (follow.go:88-131) — one timer, created stopped, plus the mutex split (options under `mu`, emissions serialized by `emitMu`, refresh atomic via TryLock). The planning source needs only: `opts`-shaped fields (root), `emit`, `watcher`, `timer`.

**Construct-then-run, register-before-emit** (follow.go:141-167) — `New` registers the watch set and performs no emit; `Run` emits exactly once, then loops. The planning source follows this: create on recap entry with a fresh parse, tear down on exit (D-14).

**The loop** (follow.go:179-228) — `select` over `ctx.Done()`, `events`, `watchErrors` (drain BOTH; a loop reading only Events is the silent-death signature), and `f.timer.C`.

**Timer re-arm discipline** (follow.go:521-529 + :569-573) — stop-then-drain-then-Reset; a timer created stopped with an empty channel:

```go
func (f *Follower) arm() {
	if !f.timer.Stop() {
		select {
		case <-f.timer.C:
		default:
		}
	}
	f.timer.Reset(debounceWindow)
}
```

**Typed errors + loud, never silent** (follow.go:65-86; watch.go:20-45):

```go
var ErrWatcherDeath = errors.New("watcher death")

type Error struct {
	Op   string
	Path string
	Err  error
}

func (e *Error) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("follow %s: %v", e.Op, e.Err)
	}
	return fmt.Sprintf("follow %s %s: %v", e.Op, e.Path, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }
```

**Registration discipline** (watch.go:93-134): required vs optional vs namespace; descriptor exhaustion (`EMFILE`/`ENOSPC`) is always fatal-typed (`classifyAddError`), never a diagnostic; Add is directory-only and never follows a symlink (`os.Lstat` + `fi.IsDir()`, :119-123). Mirror the `Health`/`ReAdd` resubscribe pair (:215-239). For the planning walk: directories only, bounded depth (precedent `fingerprintMaxDepth = 8`, gsd.go:35), no symlink follow.

**kqueue facts the plan must honor (RESEARCH Pattern 4 / Pitfall 3):** each directory must be Added individually (no native recursion); a new direct child DOES produce a Create event, so handle `fsnotify.Create` naming a directory by Adding it too (follow.go:384-388 is the runtime-coverage precedent); cost ≈ one fd per entry.

**Torn keep-last-good policy** — the one policy with no existing file analog; its shape is the RESEARCH Pattern 5 excerpt, keyed on `msg.model.Project.Torn` (gsd.go:65-74 publishes torn with nil error):

```go
case planningModelMsg:
    if msg.gen != m.planningGen { return m, nil }
    m.recapUpdating = false
    if msg.model.Project.Torn {
        m.recapStale = true
        return m, nil
    }
    m.recapModel, m.recapStale = msg.model, false
```

### `internal/tui/keys.go` (config, request-response)

**Analog:** itself. One struct is the single source for the footer ladder AND the `?` overlay (header comment :16-24). Add to all four sites together:

```go
type KeyMap struct {
	Up       key.Binding
	Down     key.Binding
	...
	Interrupt key.Binding
}
```

- `defaultKeyMap()` (:56-91): `Tab: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "recap"))` — the name "tab" is verified (ultraviolet key.go:460-463).
- `FullHelp()` (:101-111): add the recap group(s); the 2-column split is width-keyed in `helpBody`.
- `hintLadder()` (:117-124): **per-view ladders** (D-08). The log ladder gains `tab recap`; the recap owns its own ladder ending in `{k.Help}` (never dropped). The ladder is a `[][]key.Binding` widest-first; `footerZones` scans it.
- `ShortHelp()` (:95-97) delegates to the ladder's first entry — if ladders become per-view, this becomes a per-view method too, and `narrowestHint()` (view.go:186-194) must follow.

### `internal/tui/view.go` (component/renderer, transform)

**Analog:** itself.

**Empty-state convention** (:31-34) — RECAP-05/D-07 copies this shape exactly (`no .planning/ found` heading + body naming what the recap reads and the GSD commands):

```go
	guardCopy     = "need 24x4"
	emptyHeading  = "no commits yet"
	emptyBody     = "make a commit and it will appear here without relaunching"
```

**Frame assembly** (:96-111) — guard first, then optional banner, body, footer; the recap renders through the same `render()`, branching on `m.view` for the body and the ladder:

```go
	if m.width < minWidth || m.height < minHeight {
		return m.guardFrame()
	}
	bands := make([]string, 0, 4)
	if m.bannerVisible() {
		bands = append(bands, m.bannerRow())
	}
	bands = append(bands, m.body()...)
	bands = append(bands, m.footer())
```

**Body band** (:149-154) — one viewport per view (Pitfall 8: two viewports, one owner each). The recap viewport is `SoftWrap = true` and MUST NOT call `SetXOffset`/`ScrollLeft`/`ScrollRight` (documented no-ops under soft wrap, viewport.go:552-566). The log's `padContent`/gutter padding must NOT be applied to recap rows.

**Footer zone budget** (:256-305) — `footerZones(width, counter, state, ladder, help)` is view-agnostic; the recap's counter zone is not the pan counter (D-04: no position counter). Pass a breadcrumb-or-empty left zone; the new state literals (`updating…`, `stale`) pass through `footerZones` unchanged. New literals must fit `stateBudget()` (:202-204) or truncate via `fitMarker`/`truncateCells`.

**Breadcrumb placement** (D-01) — the header band is new; it is a band appended before `m.body()` in `render()`, never a body row.

### `internal/tui/live.go` (component — state precedence, event-driven)

**Analog:** itself.

**The single precedence list** (:103-132) — add the two new literals in ONE place; `updating` outranks `stale` (D-16), both sit below the existing literals per A6 unless discretion says otherwise, and both are cleared by state change, never by a timer:

```go
func (m *model) footerState() string {
	switch {
	case m.copyConfirm != "":
		return m.stateStyle(copiedPrefix + m.copyConfirm)
	case m.searching:
		return m.stateStyle(searchingLabel) + " " + m.spin.View()
	case m.filterMarker != "":
		return m.stateStyle(fitMarker(filterPrefix+m.filterMarker, m.stateBudget()))
	case m.state != "":
		return m.state
	}
	return newCountLabel(m.newCount)
}
```

`updating…` is the exception to `stateStyle`'s accent: D-16 fixes **bold red** (`render.SGRBoldRed` — the same family `bannerRow` uses for death), not the accent. `stale` is dim.

**The banner vocabulary** (:144-166) — the planning watcher's death reuses this row, adding one width-keyed literal pair (RESEARCH Open Question 3 recommendation: `planning watcher stopped - r restarts it` / short form), styled bold red:

```go
func (m *model) banner() (text string, red bool) {
	if m.degraded {
		if m.width >= lipgloss.Width(bannerLong) {
			return bannerLong, true
		}
		return bannerShort, true
	}
	if m.reducedCoverage { ... }
	return "", false
}
```

### `cmd/efx-next/main.go` (entry point, request-response)

**Analog:** itself. `runTUI` (:88-116) already discovers `gitDir`; the root is `filepath.Dir(gitDir)` — the EXACT derivation `runRecap` uses (:262-266):

```go
	// D-10: the project root is the discovered git directory's parent, never
	// os.Getwd. Running from a subdirectory therefore reads the same tree as
	// running from the root.
	root := filepath.Dir(gitDir)
```

The call site to extend (:110):

```go
	err = tui.Run(ctx, watch.Roots{GitDir: gitDir, CommonDir: commonDir}, follow.Options{Limit: defaultLimit}, profile)
```

Keep the guard order intact (terminal probe → discovery → common dir → Run) and the two-valued exit contract (`tui.ExitCode`).

### `internal/render/recap.go` (renderer — published contract, transform)

**Analog:** itself.

**Explicit projection, never conversion** (:350-361) — a field added to the domain type is a deliberate wire key here, and existing keys are NEVER renamed/retyped (additive only):

```go
// recapFlags mirrors the D-13 roll-up. It is an explicit field-by-field
// projection rather than a conversion, so a counter added to the domain type is
// a deliberate decision here — and a wire key — rather than arriving on the
// contract by accident.
func recapFlags(f gsd.Flags) jsonRecapFlags {
	return jsonRecapFlags{
		HumanCheckpoints:     f.HumanCheckpoints,
		...
	}
}
```

**Envelope assembly** (:259-307) — new totals keys added beside the existing ones; **always-present slices** via `make(..., 0, ...)`/`nonNil` (a nil slice marshals `null` and breaks consumers).

### `internal/render/recap_text.go` (renderer — discretionary, transform)

**Analog:** itself. If the mirror grows the coverage / blocked-UAT lines (RESEARCH Open Question 4), extend the Attention section in place, additively:

```go
	lines = append(lines, fmt.Sprintf("%s- verification: %d gaps, %d human checkpoints",
		recapIndent, m.Totals.Flags.VerificationFailures, m.Totals.Flags.HumanCheckpoints))
	lines = append(lines, recapIndent+"- parse problems: "+recapProblemsLine(m))
```

The `none`-is-a-guarantee convention (:191-197) applies to any new count line rendered at zero. Glyph set `✓ ▸ ○` (:15-19) is the dashboard's inherited vocabulary (A5).

### `test/live_tree_test.go` (Wave 0 repair)

**Analog:** itself. The two counted literals (:168-172 and :183-185) are RED today because `.planning/phases/04-recap-dashboard-derived-kpis/` exists:

```go
	if dirCount != 3 {
		t.Errorf("the tree holds %d phase directories, want the counted 3", dirCount)
	}
	...
	if absent != 2 {
		t.Errorf("%d phases have no directory, want the counted 2", absent)
	}
```

Re-measure at execution start (`4` and `1` at mapping time; the file's own comment says the literals are deliberate snapshots). Phase 4's own plans/summaries landing in the 04 directory do not change either count.

### `internal/tui/recap_test.go` (new — terminal-free + golden)

**Analog:** `internal/tui/model_test.go` + `golden_test.go`.

**The terminal-free constructor seam** (model_test.go:92-98) — no follower, fixed clock, collector send:

```go
func newTestModelLimit(profile render.Profile, limit int) (*model, *loadSpy) {
	spy := &loadSpy{}
	m := newModel(context.Background(), watch.Roots{GitDir: "/nonexistent/git", CommonDir: "/nonexistent/common"}, follow.Options{Limit: limit}, profile)
	m.now = func() time.Time { return fixedNow }
	m.send = func(tea.Msg) {}
	m.launchLoad = spy.launch
	return m, spy
}
```

**The healthy-state helper** (model_test.go:1531-1541) — `withFollower(t)` loads a window, installs a fake, sets 80x24. The recap tests need the same shape: a `withRecap(t)`/`withPlanning(t)` helper that installs a fake planning source and a fixed `gsd.Model` fixture.

**Golden harness** (golden_test.go:143-164, :385-396) — `goldenBytes(t, name, got, profile)` with `-update`, trailing-newline normalization, and the **monochrome-no-ESC assertion**; `assertFrameFits(t, frame, width, height)` enforces frame height and per-row width. Every recap golden must run through both.

### `internal/tui/recapsource_test.go` (new — seam double + integration)

**Analog:** `internal/tui/live_test.go` `fakeFollower` (:685-800) and `test/follow_integration_test.go`.

**The seam double** — mutex-guarded recording, channels instead of sleeps, `waitRefresh(t)` with a bounded timeout:

```go
type fakeFollower struct {
	mu        sync.Mutex
	limits    []int
	queries   []*git.SearchSpec
	refreshes int
	closed    bool
	diags     []string
	release   chan struct{}
	refreshed chan struct{}
	hold      chan struct{}
}

func (f *fakeFollower) waitRefresh(t *testing.T) {
	t.Helper()
	select {
	case <-f.refreshed:
	case <-time.After(5 * time.Second):
		t.Fatal("r never forced a refresh on the live follower")
	}
}
```

The planning double records parse requests and lets a test drive torn/clean models without a real tree; `followerFactory` is the construction seam (records every build, hands each a channel).

**Real-watcher integration** — `test/follow_integration_test.go` uses `t.TempDir()` + real fsnotify with event-driven waits (`TestFollowNestedRefNamespacesRefresh` :94, `TestFollowNamespaceCreatedWithItsChildrenRefresh` :238). The RECAP-03 integration test (temp `.planning/` tree + write → debounced refresh) follows this, and the torn-keeps-last-good unit test drives `Project.Torn` directly, no filesystem.

### `internal/gsd/*_test.go` additions (mod)

**Analog:** `internal/gsd/flags_test.go` / `position_test.go` — table-driven, pure-function tests over constructed `Phase` slices; no filesystem needed for the new derivations. Assert new JSON keys in `internal/render/recap_test.go` with the existing `jsonKeySetIs`/`jsonObjectAt` helpers (:611-668) and never rename an existing key.

## Shared Patterns

### The async-source seam (all controller/source files)
**Source:** `internal/tui/model.go:96-111, :255-259, :271-273` and `internal/tui/live_test.go:685-800`
**Apply to:** `internal/tui/model.go`, `internal/tui/recapsource.go`, `internal/tui/recapsource_test.go`
A `planningSource` interface + a `newPlanningSource` field (production constructor defaulted in `newModel`) + a `planningGen` epoch + `m.send` for delivery. The production source is *never* constructed inside `Update` synchronously; it starts from a `tea.Cmd` goroutine (the follower's Pitfall 2 discipline, model.go:1-9).

### Epoch guard on every async message
**Source:** `internal/tui/model.go:400, :411, :426, :1316-1330`
**Apply to:** all new message types
`if msg.gen != m.planningGen { return m, nil }` as the first line of every new `case` in `Update`.

### Presenters derive nothing (D-12 / Phase 3 D-01)
**Source:** `internal/gsd/model.go:376-391`, `internal/render/recap_text.go:36-41`
**Apply to:** `internal/tui/view.go`, `internal/tui/recap.go`, both `internal/render/recap*.go`
Every number the dashboard paints is a model field. "If a render function contains a `for`-loop that counts, it is wrong" (RESEARCH Anti-Patterns). The view formats; `internal/gsd` computes.

### Single precedence lists, state cleared by state change
**Source:** `internal/tui/live.go:103-132` (footer), `:144-166` (banner)
**Apply to:** `internal/tui/live.go`, `internal/tui/model.go` update branches
One switch per zone; literals clear on the next successful event, never on a timer. `updating > stale` (D-16) joins the footer list; watcher death owns the banner row.

### Loud, never silent
**Source:** `internal/watch/watch.go:20-45, :93-134`; `internal/follow/follow.go:65-86`
**Apply to:** `internal/tui/recapsource.go`
Typed errors naming the operation and path; registration failures are fatal-typed (including `EMFILE`/`ENOSPC`); degraded coverage surfaces in the banner. A silently narrower watch set is the one forbidden outcome.

### Zero polling; render is pure
**Source:** `internal/tui/model.go:363-378, :451-462`; `internal/follow/follow.go:27-36`
**Apply to:** every new file
No ticker, no sleep-loop, no clock read in `render()`. The only new timer is the event-armed debounce, stopped when the recap is left.

### Sanitization at the parse boundary
**Source:** `internal/gsd/gsd.go:10-12` (package invariant), `internal/tui/view.go:59-136` (styling via `render.Style` only)
**Apply to:** every renderer
The recap view renders model strings only; it never reads files. All styling goes through `render.Style(s, sgr, m.profile.Enabled)`.

### Golden frame fixtures
**Source:** `internal/tui/golden_test.go:143-164, :385-396`; `internal/tui/testdata/`
**Apply to:** `internal/tui/recap_test.go`, new `testdata/golden-recap-*.golden`
Fixtures are monochrome (ESC is a test failure), compared byte-for-byte after one-trailing-newline normalization, regenerated with `-update`, and every frame is run through `assertFrameFits`.

## No Analog Found

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| (none) | — | — | Every Phase-4 file has at least a role-match analog. The two genuinely unprecedented surfaces are internal to files that DO have analogs: the wrapped-height cursor-follow math (`internal/tui/recap.go`) and the torn keep-last-good policy (`internal/tui/recapsource.go`) have no codebase copy — the planner must reference 04-RESEARCH.md Patterns 3 and 5 and the bubbles viewport source (`SoftWrap` offset semantics), not a local file. |

## Metadata

**Analog search scope:** `internal/tui/`, `internal/gsd/`, `internal/render/`, `internal/watch/`, `internal/follow/`, `cmd/efx-next/`, `test/`
**Files scanned:** 23 read in full or by range (model.go, view.go, keys.go, live.go, row.go, layout.go, filter.go, golden_test.go, model_test.go ranges, live_test.go ranges, gsd model.go/gsd.go/position.go/flags.go/problems.go/phase.go ranges, render recap.go/recap_text.go/recap_test.go ranges, follow.go, watch.go, main.go, live_tree_test.go, follow_integration_test.go ranges)
**Pattern extraction date:** 2026-09-14
**Tracked-source gate:** all analog paths verified with `git ls-files` (all tracked; no `.gsd/` capability mirrors involved — this repo has none).
