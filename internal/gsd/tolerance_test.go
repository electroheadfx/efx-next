package gsd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/electroheadfx/efx-next/internal/log"
)

// wantProblem is one problem a tolerance row requires: kind and severity are
// mandatory, and file is matched by suffix when non-empty so a row can name the
// artifact without pinning the whole relative path.
type wantProblem struct {
	kind     string
	severity string
	file     string
}

func (w wantProblem) String() string {
	if w.file == "" {
		return w.kind + " at " + w.severity
	}
	return w.kind + " at " + w.severity + " on " + w.file
}

// hasProblem reports whether the list carries a problem matching the want.
func hasProblem(problems []Problem, want wantProblem) bool {
	for _, p := range problems {
		if p.Kind != want.kind || p.Severity != want.severity {
			continue
		}
		if want.file != "" && !strings.HasSuffix(p.File, want.file) {
			continue
		}
		return true
	}
	return false
}

// damageRow is one row of the degradation matrix: a root builder, the damage the
// row requires, and the surface the row asserts still came back — a row that
// would pass against an empty model is not a row.
type damageRow struct {
	name string
	// root builds the project root the row parses: a fixture row copies the
	// committed corpus, a generated row writes its inputs into t.TempDir().
	root func(t *testing.T) string
	// wantProblems names the problems the row requires; wantNoProblems asserts
	// the list is empty instead. Every row states one or the other.
	wantProblems   []wantProblem
	wantNoProblems bool
	// assert runs after the shared checks and must assert a surviving surface,
	// so a parser that stopped early or dropped the damage is red.
	assert func(t *testing.T, m Model)
}

// damageRows is the matrix: every damage class this phase recognises, plus the
// absence classes that must stay problem-free beside it.
func damageRows() []damageRow {
	return []damageRow{{
		name:         "malformed ROADMAP frontmatter",
		root:         func(t *testing.T) string { return fixtureRoot(t, "degraded") },
		wantProblems: []wantProblem{{KindMalformedFrontmatter, SeverityHigh, "ROADMAP.md"}},
		assert: func(t *testing.T, m Model) {
			// The bullets below the broken region still scanned: the damage cost
			// the document nothing it could still say.
			if len(m.Phases) != 2 {
				t.Errorf("len(Phases) = %d (%v), want the two declared phases", len(m.Phases), phaseIDs(m.Phases))
			}
		},
	}, {
		name:         "unterminated STATE fence",
		root:         func(t *testing.T) string { return fixtureRoot(t, "degraded") },
		wantProblems: []wantProblem{{KindMalformedFrontmatter, SeverityHigh, "STATE.md"}},
		assert: func(t *testing.T, m Model) {
			// The extract degrades to the empty State: a body that may sit inside
			// the unterminated region must not be published as settled state.
			if m.State.Status != "" || m.State.CurrentPhase != "" || m.State.Position.Phase != "" {
				t.Errorf("State = %+v, want the empty State", m.State)
			}
			if len(m.State.Blockers) != 0 || len(m.State.PendingTodos) != 0 {
				t.Errorf("State bullets = %v / %v, want none", m.State.Blockers, m.State.PendingTodos)
			}
			if m.State.Blockers == nil || m.State.PendingTodos == nil {
				t.Error("the degraded State's slices must stay non-nil so they marshal as []")
			}
		},
	}, {
		name:         "valid plan beside a damaged sibling",
		root:         func(t *testing.T) string { return fixtureRoot(t, "degraded") },
		wantProblems: []wantProblem{{KindVocabulary, SeverityLow, "01-VERIFICATION.md"}},
		assert: func(t *testing.T, m Model) {
			phase, ok := phaseByID(m.Phases, "1")
			if !ok {
				t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
			}
			if phase.PlanCount != 1 || phase.SummaryCount != 1 || !phase.Complete {
				t.Errorf("phase 1 = %d plans / %d summaries / Complete %v, want 1 / 1 / true",
					phase.PlanCount, phase.SummaryCount, phase.Complete)
			}
			plan := phase.Plans[0]
			if plan.ID != "01-01" || plan.Status != planStatusComplete {
				t.Errorf("plan = %q / %q, want 01-01 / %q", plan.ID, plan.Status, planStatusComplete)
			}
			if len(plan.MustHaves.Truths) != 1 || plan.MustHaves.Truths[0] == "" {
				t.Errorf("plan must_haves truths = %v, want the one declared truth decoded", plan.MustHaves.Truths)
			}
			if plan.Summary == nil || plan.Summary.Status != "complete" {
				t.Errorf("plan summary = %+v, want the paired complete summary", plan.Summary)
			}
			if phase.Verification == nil || phase.Verification.Status != "bounced" {
				t.Fatalf("Verification = %+v, want the decoded artifact with its raw status", phase.Verification)
			}
			if phase.Verification.StatusClass != classUnknown {
				t.Errorf("StatusClass = %q, want %q", phase.Verification.StatusClass, classUnknown)
			}
		},
	}, {
		name: "phase directory holding no plans",
		root: func(t *testing.T) string {
			// The ROADMAP names no phase at all: the one phase is sourced from
			// the directory listing, so its status is the derived rung and not a
			// declared claim.
			root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", nil)
			if err := os.MkdirAll(filepath.Join(root, ".planning", "phases", "01-solo"), 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			return root
		},
		wantNoProblems: true,
		assert: func(t *testing.T, m Model) {
			phase, ok := phaseByID(m.Phases, "1")
			if !ok {
				t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
			}
			if phase.PlanCount != 0 || phase.Complete {
				t.Errorf("phase = %d plans / Complete %v, want 0 / false", phase.PlanCount, phase.Complete)
			}
			if phase.Status != phaseStatusEmpty {
				t.Errorf("phase Status = %q, want %q", phase.Status, phaseStatusEmpty)
			}
		},
	}, {
		name: "zero-byte ROADMAP",
		root: func(t *testing.T) string {
			return writePlanning(t, "", map[string]string{
				"phases/01-alpha/01-01-PLAN.md": planDoc(""),
			})
		},
		wantNoProblems: true,
		assert: func(t *testing.T, m Model) {
			phase, ok := phaseByID(m.Phases, "1")
			if !ok {
				t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
			}
			if phase.PlanCount != 1 {
				t.Errorf("phase PlanCount = %d, want 1: the directory inventory survives an empty roadmap", phase.PlanCount)
			}
		},
	}, {
		name: "zero-byte STATE",
		root: func(t *testing.T) string {
			return writePlanning(t, "# Roadmap\n\n- [ ] **Phase 01: Solo**\n", map[string]string{
				"STATE.md": "",
			})
		},
		wantNoProblems: true,
		assert: func(t *testing.T, m Model) {
			if m.State.Status != "" || m.State.Progress.TotalPhases != "" {
				t.Errorf("State = %+v, want the zero State with no problem", m.State)
			}
		},
	}, {
		name: "zero-byte PLAN",
		root: func(t *testing.T) string {
			return writePlanning(t, "# Roadmap\n\n- [ ] **Phase 01: Alpha**\n", map[string]string{
				"phases/01-alpha/01-01-PLAN.md": "",
			})
		},
		wantNoProblems: true,
		assert: func(t *testing.T, m Model) {
			phase, ok := phaseByID(m.Phases, "1")
			if !ok {
				t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
			}
			if phase.PlanCount != 1 {
				t.Fatalf("phase PlanCount = %d, want 1: an empty plan file keeps its identity", phase.PlanCount)
			}
			if phase.Plans[0].ID != "01-01" || phase.Plans[0].Status != planStatusPlanned {
				t.Errorf("plan = %q / %q, want 01-01 / %q",
					phase.Plans[0].ID, phase.Plans[0].Status, planStatusPlanned)
			}
			if len(phase.Unsummarized) != 1 || phase.Unsummarized[0] != "01-01-PLAN.md" {
				t.Errorf("Unsummarized = %v, want the one unpaired plan", phase.Unsummarized)
			}
		},
	}, {
		name: "plan file with no frontmatter at all",
		root: func(t *testing.T) string {
			return writePlanning(t, "# Roadmap\n\n- [ ] **Phase 01: Alpha**\n", map[string]string{
				"phases/01-alpha/01-01-PLAN.md": "# Plan\n\nProse only: no fence anywhere.\n",
			})
		},
		wantNoProblems: true,
		assert: func(t *testing.T, m Model) {
			phase, ok := phaseByID(m.Phases, "1")
			if !ok {
				t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
			}
			if phase.PlanCount != 1 || phase.Plans[0].File != "01-01-PLAN.md" {
				t.Errorf("plans = %+v, want the one prose-only plan inventoried", phase.Plans)
			}
		},
	}}
}

// TestToleranceOverDamageClasses is the matrix: every row must parse with a nil
// error and a complete model, the named problem must be present at the named
// severity, and the row's asserted surface must have survived — which is what
// distinguishes tolerance from a parser that quietly stopped at the first
// failure.
func TestToleranceOverDamageClasses(t *testing.T) {
	rows := damageRows()
	if len(rows) < 8 {
		t.Fatalf("the matrix holds %d rows, want at least 8 distinct damage classes", len(rows))
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			root := row.root(t)
			m, err := Parse(root)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if !m.Project.HasPlanning {
				t.Error("HasPlanning = false, want true: every row's root holds a .planning/ tree")
			}
			if m.Phases == nil || m.Problems == nil {
				t.Error("Phases and Problems must be non-nil so they marshal as []")
			}
			if row.wantNoProblems {
				if len(m.Problems) != 0 {
					t.Errorf("Problems = %+v, want none: this row's case is absence, which is state", m.Problems)
				}
			}
			for _, want := range row.wantProblems {
				if !hasProblem(m.Problems, want) {
					t.Errorf("Problems = %+v, want %s", m.Problems, want)
				}
			}
			if row.assert != nil {
				row.assert(t, m)
			}
		})
	}
}

// TestDegradedCorpusInventoryIsComplete pins the corpus's exact damage set and
// the state half of 03-01's absence rule inside the same tree: the declared
// phase with no directory anywhere is inventoried, and it contributes nothing to
// the problem list.
func TestDegradedCorpusInventoryIsComplete(t *testing.T) {
	root := fixtureRoot(t, "degraded")

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	want := []wantProblem{
		{KindMalformedFrontmatter, SeverityHigh, ".planning/ROADMAP.md"},
		{KindMalformedFrontmatter, SeverityHigh, ".planning/STATE.md"},
		{KindVocabulary, SeverityLow, ".planning/phases/01-alpha/01-VERIFICATION.md"},
	}
	if len(m.Problems) != len(want) {
		t.Fatalf("Problems = %+v, want exactly %v", m.Problems, want)
	}
	for _, w := range want {
		if !hasProblem(m.Problems, w) {
			t.Errorf("Problems = %+v, want %s", m.Problems, w)
		}
	}

	// Phase 02: Beta is declared by the ROADMAP bullet and has no directory
	// anywhere: absence is state, so it is inventoried with no plans and no
	// problem of its own.
	beta, ok := phaseByID(m.Phases, "2")
	if !ok {
		t.Fatalf("phase 2 (Beta) missing from %v", phaseIDs(m.Phases))
	}
	if beta.Dir != "" || beta.PlanCount != 0 {
		t.Errorf("Beta = Dir %q / %d plans, want \"\" / 0", beta.Dir, beta.PlanCount)
	}
	if beta.Name != "Beta" {
		t.Errorf("Beta.Name = %q, want %q", beta.Name, "Beta")
	}
	for _, p := range m.Problems {
		if strings.Contains(p.Message, "Beta") {
			t.Errorf("the declared phase with no directory contributed a problem: %+v", p)
		}
	}

	// The damaged phase still carries its whole decoded surface.
	alpha, ok := phaseByID(m.Phases, "1")
	if !ok {
		t.Fatalf("phase 1 (Alpha) missing from %v", phaseIDs(m.Phases))
	}
	if alpha.Dir != "01-alpha" || alpha.PlanCount != 1 || !alpha.Complete {
		t.Errorf("Alpha = %q / %d plans / Complete %v, want 01-alpha / 1 / true",
			alpha.Dir, alpha.PlanCount, alpha.Complete)
	}
}

// TestSeverityOrderingOnDegradedTree is the ladder asserted over a corpus built
// to try it: every vocabulary problem is low, every structural problem is high,
// nothing carries the reserved SeverityMedium, and the three published counters
// partition the list rather than repeating one number three times.
func TestSeverityOrderingOnDegradedTree(t *testing.T) {
	root := fixtureRoot(t, "degraded")

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Problems) == 0 {
		t.Fatal("the degraded corpus reported no problems at all: the ladder assertion would be vacuous")
	}

	for _, p := range m.Problems {
		switch p.Kind {
		case KindVocabulary:
			if p.Severity != SeverityLow {
				t.Errorf("vocabulary problem at %q, want %q: %+v", p.Severity, SeverityLow, p)
			}
		case KindTorn, KindMalformedFrontmatter, KindUnreadable:
			if p.Severity != SeverityHigh {
				t.Errorf("%s problem at %q, want %q: %+v", p.Kind, p.Severity, SeverityHigh, p)
			}
		default:
			t.Errorf("problem kind %q is outside the four this phase emits: %+v", p.Kind, p)
		}
		if p.Severity == SeverityMedium {
			t.Errorf("SeverityMedium is declared and ranked but emitted by no rule in this phase: %+v", p)
		}
		if severityRank(p.Severity) == 0 {
			t.Errorf("severity %q is outside the ladder: %+v", p.Severity, p)
		}
	}

	if m.Totals.Problems != len(m.Problems) {
		t.Errorf("Totals.Problems = %d, want %d", m.Totals.Problems, len(m.Problems))
	}
	sum := m.Totals.ProblemsLow + m.Totals.ProblemsMedium + m.Totals.ProblemsHigh
	if sum != m.Totals.Problems {
		t.Errorf("severity counters %d + %d + %d = %d, want Totals.Problems %d",
			m.Totals.ProblemsLow, m.Totals.ProblemsMedium, m.Totals.ProblemsHigh, sum, m.Totals.Problems)
	}
	if m.Totals.ProblemsMedium != 0 {
		t.Errorf("problemsMedium = %d, want 0", m.Totals.ProblemsMedium)
	}
	if m.Totals.ProblemsLow != 1 || m.Totals.ProblemsHigh != 2 {
		t.Errorf("counters = %d low / %d medium / %d high, want 1 / 0 / 2",
			m.Totals.ProblemsLow, m.Totals.ProblemsMedium, m.Totals.ProblemsHigh)
	}

	// Structural damage outranks drift, computed over the corpus rather than
	// restated: the worst drift rank is strictly below the mildest structural
	// rank, so a consumer reading the list top-down meets the damage first.
	worstDrift, mildestStructural := severityRank(SeverityLow), severityRank(SeverityHigh)
	for _, p := range m.Problems {
		if p.Kind == KindVocabulary {
			if r := severityRank(p.Severity); r > worstDrift {
				worstDrift = r
			}
			continue
		}
		if r := severityRank(p.Severity); r < mildestStructural {
			mildestStructural = r
		}
	}
	if worstDrift >= mildestStructural {
		t.Errorf("the corpus ranks drift at %d and structural damage at its mildest %d: structural damage must outrank drift",
			worstDrift, mildestStructural)
	}
}

// TestTornDegradedTreeStillPublishesBothProblems is the D-05 fallback over the
// damaged corpus: a tree that never settles is published with a torn problem at
// high severity, and the final unguarded parse still carries the phases, the
// plans and the verification data — the torn entry displaces nothing.
func TestTornDegradedTreeStillPublishesBothProblems(t *testing.T) {
	root := fixtureRoot(t, "degraded")

	original := fingerprintFn
	t.Cleanup(func() { fingerprintFn = original })
	calls := 0
	fingerprintFn = func(string) (string, error) {
		calls++
		return fmt.Sprintf("never-settles-%d", calls), nil
	}

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !m.Project.Torn {
		t.Error("Project.Torn = false, want true")
	}
	if !hasProblem(m.Problems, wantProblem{KindTorn, SeverityHigh, relPlanning}) {
		t.Errorf("Problems = %+v, want a %s problem at %s on %s", m.Problems, KindTorn, SeverityHigh, relPlanning)
	}

	// The published snapshot is the final parse, not an empty model.
	if len(m.Phases) != 2 {
		t.Fatalf("len(Phases) = %d (%v), want the two phases of the final parse", len(m.Phases), phaseIDs(m.Phases))
	}
	alpha, ok := phaseByID(m.Phases, "1")
	if !ok {
		t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
	}
	if alpha.PlanCount != 1 || alpha.SummaryCount != 1 || !alpha.Complete {
		t.Errorf("Alpha = %d plans / %d summaries / Complete %v, want 1 / 1 / true",
			alpha.PlanCount, alpha.SummaryCount, alpha.Complete)
	}
	if alpha.Plans[0].Summary == nil {
		t.Error("the torn model's plan lost its paired summary")
	}
	if alpha.Verification == nil || alpha.Verification.Status != "bounced" {
		t.Errorf("Verification = %+v, want the decoded artifact", alpha.Verification)
	}

	// The torn entry sits beside the structural and drift problems.
	for _, want := range []wantProblem{
		{KindMalformedFrontmatter, SeverityHigh, "ROADMAP.md"},
		{KindMalformedFrontmatter, SeverityHigh, "STATE.md"},
		{KindVocabulary, SeverityLow, "01-VERIFICATION.md"},
	} {
		if !hasProblem(m.Problems, want) {
			t.Errorf("Problems = %+v, want %s beside the torn entry", m.Problems, want)
		}
	}
	if m.Totals.Problems != len(m.Problems) {
		t.Errorf("Totals.Problems = %d, want %d", m.Totals.Problems, len(m.Problems))
	}
}

// TestUnreadableRootStillFails is the other side of the exit-code boundary: the
// same Parse that publishes every artefact-damage class with a nil error must
// return the root's own read error unchanged, so tolerance is bounded by the
// root rather than unbounded.
func TestUnreadableRootStillFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as uid 0: a permissions-based unreadable root cannot be asserted")
	}
	root := t.TempDir()
	pd := filepath.Join(root, ".planning")
	if err := os.MkdirAll(pd, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(pd, 0o755) })
	if err := os.Chmod(pd, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	m, err := Parse(root)
	if err == nil {
		t.Fatalf("Parse over an unreadable .planning root returned %d phases and a nil error; want the root error", len(m.Phases))
	}
	if errors.Is(err, log.ErrTornRead) {
		t.Errorf("err = %v, want the root's own read error rather than the torn-read signal", err)
	}
	if m.Project.HasPlanning || len(m.Phases) != 0 || len(m.Problems) != 0 {
		t.Errorf("the error path must not publish a model: %+v", m)
	}
}

// oversizedFrontmatter renders a plan artifact whose frontmatter region alone is
// several times the read cap: an opening fence, then valid YAML lines, and the
// closing fence deliberately placed past the budget. The generated bytes never
// enter the repository — the plan fixture is written into t.TempDir() by
// writePlanning — so no committed fixture approaches the cap.
func oversizedFrontmatter(t *testing.T, root, body string) {
	t.Helper()
	pad := strings.Repeat("filler: "+strings.Repeat("x", 60)+"\n", 2000)
	doc := "---\n" + pad + "---\n\n" + body
	path := filepath.Join(root, ".planning", "phases", "01-alpha", "01-01-PLAN.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatalf("write plan: %v", err)
	}
	if len(doc) <= frontmatterReadCap {
		t.Fatalf("the generated artifact is %d bytes, not over the %d-byte cap: the case is not the case",
			len(doc), frontmatterReadCap)
	}
}

// TestFrontmatterCapTruncationIsMalformed pins the cap's boundary contract from
// both sides: a region that outruns the budget is damage reported at high
// severity naming the file and the cap, never a silently empty frontmatter, and
// a region that closes inside the budget but does not decode is damage for the
// other reason, with a message that tells the two apart.
func TestFrontmatterCapTruncationIsMalformed(t *testing.T) {
	t.Run("a region longer than the cap", func(t *testing.T) {
		root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", nil)
		oversizedFrontmatter(t, root, "# Plan\n\nThe body below the region is irrelevant here.\n")

		m, err := Parse(root)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if len(m.Problems) != 1 {
			t.Fatalf("Problems = %+v, want exactly one for the truncated region", m.Problems)
		}
		p := m.Problems[0]
		if p.Kind != KindMalformedFrontmatter || p.Severity != SeverityHigh {
			t.Errorf("problem = %+v, want %q at %q", p, KindMalformedFrontmatter, SeverityHigh)
		}
		if !strings.HasSuffix(p.File, "01-01-PLAN.md") {
			t.Errorf("problem File = %q, want the truncated artifact", p.File)
		}
		if !strings.Contains(p.Message, "cap") || !strings.Contains(p.Message, "64 KB") {
			t.Errorf("message = %q, want it to name the cap that was exceeded", p.Message)
		}
		// The empty decode RECAP-04 forbids: the phase still lists the plan, so
		// the damage cost the artifact its fields and nothing else.
		phase, ok := phaseByID(m.Phases, "1")
		if !ok {
			t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
		}
		if phase.PlanCount != 1 || phase.Plans[0].ID != "01-01" {
			t.Errorf("phase = %d plans %+v, want the truncated plan still inventoried", phase.PlanCount, phase.Plans)
		}
	})

	t.Run("a region that closed but did not decode", func(t *testing.T) {
		// A merge key whose value is a sequence where a mapping is required: the
		// fence closes well inside the cap, so truncation is provably not the
		// reason this document failed.
		root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", map[string]string{
			"phases/01-alpha/01-01-PLAN.md": "---\nphase: \"01\"\nplan: 01\nwave: 1\n<<: [a, b]\n---\n\n# Plan\n",
		})

		m, err := Parse(root)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if len(m.Problems) != 1 {
			t.Fatalf("Problems = %+v, want exactly one for the undecodable region", m.Problems)
		}
		p := m.Problems[0]
		if p.Kind != KindMalformedFrontmatter || p.Severity != SeverityHigh {
			t.Errorf("problem = %+v, want %q at %q", p, KindMalformedFrontmatter, SeverityHigh)
		}
		if !strings.HasSuffix(p.File, "01-01-PLAN.md") {
			t.Errorf("problem File = %q, want the undecodable artifact", p.File)
		}
		if strings.Contains(p.Message, "cap") {
			t.Errorf("message = %q, want a decode failure rather than a truncation", p.Message)
		}
		if !strings.Contains(p.Message, "did not decode") {
			t.Errorf("message = %q, want it to say the region did not decode", p.Message)
		}
	})
}

// TestTruncatedFrontmatterKeepsItsIdentity is the same boundary at summary
// granularity: a region past the cap costs the summary its fields and marks it
// Unread, while its identity, its pairing and the phase's counts are unchanged —
// a truncated frontmatter is never read as "this artifact said nothing".
func TestTruncatedFrontmatterKeepsItsIdentity(t *testing.T) {
	root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", map[string]string{
		"phases/01-alpha/01-01-PLAN.md": planDoc(""),
	})
	pad := strings.Repeat("filler: "+strings.Repeat("x", 60)+"\n", 2000)
	summaryPath := filepath.Join(root, ".planning", "phases", "01-alpha", "01-01-SUMMARY.md")
	if err := os.WriteFile(summaryPath, []byte("---\n"+pad), 0o644); err != nil {
		t.Fatalf("write summary: %v", err)
	}

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	phase, ok := phaseByID(m.Phases, "1")
	if !ok {
		t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
	}
	if len(phase.Plans) != 1 {
		t.Fatalf("Plans = %+v, want the one plan", phase.Plans)
	}
	summary := phase.Plans[0].Summary
	if summary == nil {
		t.Fatal("Summary = nil, want the truncated summary to stay paired")
	}
	if summary.ID != "01-01" || summary.File != "01-01-SUMMARY.md" {
		t.Errorf("identity = (%q, %q), want (01-01, 01-01-SUMMARY.md)", summary.ID, summary.File)
	}
	if !summary.Unread {
		t.Error("Unread = false, want true: the fields are unavailable, not empty")
	}
	if len(m.Problems) != 1 {
		t.Fatalf("Problems = %+v, want exactly one for the truncated region", m.Problems)
	}
	if p := m.Problems[0]; p.Kind != KindMalformedFrontmatter || p.Severity != SeverityHigh ||
		!strings.HasSuffix(p.File, "01-01-SUMMARY.md") {
		t.Errorf("problem = %+v, want %q at %q on the summary", p, KindMalformedFrontmatter, SeverityHigh)
	}
	if phase.PlanCount != 1 || phase.SummaryCount != 1 {
		t.Errorf("counts = %d/%d, want 1/1: truncation costs fields, not pairing",
			phase.PlanCount, phase.SummaryCount)
	}
}

// TestOversizedBodyDecodesIntact pins the cap's other boundary: it bounds the
// frontmatter region and nothing else, so a plan whose body is twice the cap
// decodes with its status and its must_haves intact and no problem at all.
func TestOversizedBodyDecodesIntact(t *testing.T) {
	frontmatter := "---\n" +
		"phase: \"01\"\nplan: 01\nwave: 2\nstatus: planned\n" +
		"must_haves:\n" +
		"  truths:\n" +
		"    - \"the body is never bounded by the frontmatter cap\"\n" +
		"  artifacts:\n" +
		"    - path: internal/gsd/frontmatter.go\n" +
		"      provides: the cap's boundary contract\n" +
		"---\n\n"
	body := strings.Repeat("A body line that is not frontmatter at all.\n", 3000)
	doc := frontmatter + body
	if len(doc) <= 2*frontmatterReadCap {
		t.Fatalf("the generated artifact is %d bytes, not comfortably over twice the %d-byte cap",
			len(doc), frontmatterReadCap)
	}

	root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", map[string]string{
		"phases/01-alpha/01-01-PLAN.md": doc,
	})
	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Problems) != 0 {
		t.Fatalf("Problems = %+v, want none: the cap bounds the region, not the body", m.Problems)
	}
	phase, ok := phaseByID(m.Phases, "1")
	if !ok {
		t.Fatalf("phase 1 missing from %v", phaseIDs(m.Phases))
	}
	if phase.PlanCount != 1 {
		t.Fatalf("PlanCount = %d, want 1", phase.PlanCount)
	}
	plan := phase.Plans[0]
	if plan.Wave == nil || *plan.Wave != 2 {
		t.Errorf("Wave = %v, want 2 decoded from the region", plan.Wave)
	}
	if plan.Status != planStatusPlanned {
		t.Errorf("Status = %q, want %q", plan.Status, planStatusPlanned)
	}
	if len(plan.MustHaves.Truths) != 1 || !strings.Contains(plan.MustHaves.Truths[0], "frontmatter cap") {
		t.Errorf("MustHaves.Truths = %v, want the declared truth intact", plan.MustHaves.Truths)
	}
	if len(plan.MustHaves.Artifacts) != 1 || plan.MustHaves.Artifacts[0].Path != "internal/gsd/frontmatter.go" {
		t.Errorf("MustHaves.Artifacts = %+v, want the declared artifact intact", plan.MustHaves.Artifacts)
	}
}

// aliasBomb is a nine-level alias expansion: 354 bytes of source whose
// evaluation would be ~9^9 nodes, which is exactly why the read cap does not
// bound this class and the decoder's own limit is the backstop (A7).
const aliasBomb = `a: &a ["x","x","x","x","x","x","x","x","x"]
b: &b [*a,*a,*a,*a,*a,*a,*a,*a,*a]
c: &c [*b,*b,*b,*b,*b,*b,*b,*b,*b]
d: &d [*c,*c,*c,*c,*c,*c,*c,*c,*c]
e: &e [*d,*d,*d,*d,*d,*d,*d,*d,*d]
f: &f [*e,*e,*e,*e,*e,*e,*e,*e,*e]
g: &g [*f,*f,*f,*f,*f,*f,*f,*f,*f]
h: &h [*g,*g,*g,*g,*g,*g,*g,*g,*g]
i: &i [*h,*h,*h,*h,*h,*h,*h,*h,*h]
`

// aliasWatchdog is the bound the A7 measurement runs under, far above the
// sub-millisecond decode the measurement observed and far below a test suite
// timeout to hang on.
const aliasWatchdog = 5 * time.Second

// TestAliasExpansionIsNonFatal discharges A7 as a measurement rather than an
// assumption: the bomb fits inside the read cap, so the cap cannot be what
// stops it, and the parser must still come back nil-errored and bounded under a
// five-second watchdog. Either outcome the decoder can produce is a valid
// discharge — rejection or clean completion — and which one obtained is
// recorded on the run; the watchdog firing is the failure this test exists to
// catch.
func TestAliasExpansionIsNonFatal(t *testing.T) {
	doc := "---\n" + aliasBomb + "---\n\n# Plan\n"
	if len(doc) >= frontmatterReadCap {
		t.Fatalf("the bomb is %d bytes and would be bounded by the cap: the case is not the case", len(doc))
	}
	root := writePlanning(t, "# Roadmap\n\nNo phases declared yet.\n", map[string]string{
		"phases/01-alpha/01-01-PLAN.md": doc,
	})

	type result struct {
		m   Model
		err error
	}
	done := make(chan result, 1)
	go func() {
		m, err := Parse(root)
		done <- result{m, err}
	}()

	var got result
	select {
	case got = <-done:
	case <-time.After(aliasWatchdog):
		t.Fatalf("Parse did not return within %s: the alias-expansion document (A7) is not bounded by the %d-byte frontmatter cap",
			aliasWatchdog, frontmatterReadCap)
	}
	if got.err != nil {
		t.Fatalf("Parse: %v", got.err)
	}
	if len(got.m.Problems) > 1 {
		t.Fatalf("Problems = %+v, want at most the one problem a rejected decode produces", got.m.Problems)
	}
	phase, ok := phaseByID(got.m.Phases, "1")
	if !ok {
		t.Fatalf("phase 1 missing from %v: the bomb must cost the plan its fields, never its place", phaseIDs(got.m.Phases))
	}
	if phase.PlanCount != 1 || phase.Plans[0].ID != "01-01" {
		t.Errorf("phase = %d plans %+v, want the bombed plan still inventoried", phase.PlanCount, phase.Plans)
	}

	// Record which discharge obtained. Decoder rejection shows up as exactly one
	// high-severity malformed problem on the artifact; clean completion shows up
	// as none. Nothing else is a discharge.
	switch problems := got.m.Problems; {
	case len(problems) == 0:
		t.Log("A7 discharge: the decoder completed the alias-expansion document cleanly under the watchdog")
	case len(problems) == 1 && problems[0].Kind == KindMalformedFrontmatter &&
		problems[0].Severity == SeverityHigh && strings.HasSuffix(problems[0].File, "01-01-PLAN.md"):
		t.Logf("A7 discharge: the decoder rejected the alias-expansion document — %q", problems[0].Message)
	default:
		t.Errorf("Problems = %+v, want either none (clean completion) or the one malformed problem a rejected decode produces", problems)
	}
}

// TestEmptyPlanningTreeShapes pins the empty edge: a `.planning/` holding only a
// zero-byte ROADMAP.md and an empty `phases/` directory is a valid project, not
// an error and not a problem, and its slices marshal as [] rather than null so a
// consumer's array iteration cannot be met by a null.
func TestEmptyPlanningTreeShapes(t *testing.T) {
	root := writePlanning(t, "", nil)
	if err := os.MkdirAll(filepath.Join(root, ".planning", "phases"), 0o755); err != nil {
		t.Fatalf("mkdir phases: %v", err)
	}

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !m.Project.HasPlanning {
		t.Error("HasPlanning = false, want true: the directory exists even when it holds nothing")
	}
	if len(m.Problems) != 0 {
		t.Errorf("Problems = %+v, want none: emptiness is state", m.Problems)
	}
	if len(m.Phases) != 0 {
		t.Errorf("Phases = %+v, want none", m.Phases)
	}
	if m.Phases == nil || m.Problems == nil || m.Roadmap.Milestones == nil || m.Roadmap.PhaseIDs == nil {
		t.Errorf("a slice field is nil and would marshal as null: %+v", m)
	}

	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	for _, want := range []string{`"Phases":[]`, `"Problems":[]`, `"Milestones":[]`, `"PhaseIDs":[]`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the marshalled model does not contain %s: %s", want, raw)
		}
	}
}
