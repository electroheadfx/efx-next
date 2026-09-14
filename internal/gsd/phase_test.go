package gsd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writePhaseDir creates a phase directory inside a fresh temp root and returns
// the directory's path. files is keyed by slash-separated paths relative to the
// phase directory, so a `plans/...` key writes into the nested subdirectory.
func writePhaseDir(t *testing.T, dirName string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), dirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for rel, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return dir
}

// planDoc renders a minimal plan artifact carrying the given extra frontmatter
// lines (each already newline-terminated).
func planDoc(extra string) string {
	return "---\nphase: \"01\"\nplan: 01\nwave: 1\n" + extra + "---\n\n# Plan\n\nBody.\n"
}

// summaryDoc renders a minimal summary artifact carrying the given extra
// frontmatter lines.
func summaryDoc(extra string) string {
	return "---\nphase: \"01\"\nplan: 01\n" + extra + "---\n\n# Summary\n\nBody.\n"
}

// TestPlanFilePredicates is the port's table: every name form the producer
// recognises, every form it refuses, and each asserted against both the root
// and the nested reader.
func TestPlanFilePredicates(t *testing.T) {
	tests := []struct {
		name          string
		prefix        string
		rootPlan      bool
		nestedPlan    bool
		rootSummary   bool
		nestedSummary bool
	}{
		// The canonical scoped forms, including a decimal phase prefix.
		{"02-01-PLAN.md", "02", true, true, false, false},
		{"02-12-PLAN.md", "02", true, true, false, false},
		{"02.1-01-PLAN.md", "02.1", true, true, false, false},
		// The delimited fallbacks.
		{"PLAN.md", "02", true, true, false, false},
		{"PLAN-01-setup.md", "02", true, true, false, false},
		{"02-PLAN-01-setup.md", "02", true, true, false, false},
		// Summaries: the scoped form, the loose form, the bare one, and the
		// producer's numbered nested spelling.
		{"02-01-SUMMARY.md", "02", false, false, true, true},
		{"SUMMARY.md", "02", false, false, true, true},
		{"cleanup-SUMMARY.md", "02", false, false, true, true},
		{"SUMMARY-01-checkpoint.md", "02", false, false, false, true},
		// plan-scan.cjs #500: the legacy `<n>-PLAN-<nn>-SUMMARY.md` carries the
		// PLAN token and must be a summary, never a second plan.
		{"02-PLAN-01-SUMMARY.md", "02", false, false, true, true},
		// The three excluded derivative names.
		{"02-01-OUTLINE.md", "02", false, false, false, false},
		{"02-01.pre-bounce.md", "02", false, false, false, false},
		{"02-01-PLAN-REVIEW.md", "02", false, false, false, false},
		// The same three names refused even when they ALSO match the delimited
		// fallback: the exclusion is consulted first, so an outline can never be
		// promoted to a plan by adding a PLAN token to its name.
		{"02-PLAN-01-OUTLINE.md", "02", false, false, false, false},
		{"02-PLAN-01.pre-bounce.md", "02", false, false, false, false},
		{"02-PLAN-01-PLAN-REVIEW.md", "02", false, false, false, false},
		// PLAN embedded in a larger word is not the token.
		{"REPLAN.md", "02", false, false, false, false},
		{"02-01-PLANNING.md", "02", false, false, false, false},
		// Unrelated names.
		{"02-01-REPORT.md", "02", false, false, false, false},
		{"README.md", "02", false, false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRootPlanFile(tt.name, tt.prefix); got != tt.rootPlan {
				t.Errorf("isRootPlanFile(%q, %q) = %v, want %v", tt.name, tt.prefix, got, tt.rootPlan)
			}
			if got := isNestedPlanFile(tt.name, tt.prefix); got != tt.nestedPlan {
				t.Errorf("isNestedPlanFile(%q, %q) = %v, want %v", tt.name, tt.prefix, got, tt.nestedPlan)
			}
			if got := isRootSummaryFile(tt.name, tt.prefix); got != tt.rootSummary {
				t.Errorf("isRootSummaryFile(%q, %q) = %v, want %v", tt.name, tt.prefix, got, tt.rootSummary)
			}
			if got := isNestedSummaryFile(tt.name, tt.prefix); got != tt.nestedSummary {
				t.Errorf("isNestedSummaryFile(%q, %q) = %v, want %v", tt.name, tt.prefix, got, tt.nestedSummary)
			}
		})
	}
}

// TestPairingAcrossConventions pins the cross-directory pairing rule: a
// root-level plan pairs with the nested summary of the same canonical stem and
// a nested plan pairs with the root-level summary, because the pairing is by
// stem equality and not by directory proximity.
func TestPairingAcrossConventions(t *testing.T) {
	dir := writePhaseDir(t, "01-pair-test", map[string]string{
		"01-01-PLAN.md":          planDoc(""),
		"plans/01-01-SUMMARY.md": summaryDoc("status: complete\n"),
		"plans/01-02-PLAN.md":    planDoc(""),
		"01-02-SUMMARY.md":       summaryDoc("status: complete\n"),
	})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if phase.PlanCount != 2 || phase.SummaryCount != 2 {
		t.Errorf("counts = %d plans / %d summaries, want 2/2", phase.PlanCount, phase.SummaryCount)
	}
	if !phase.Complete {
		t.Error("Complete = false, want true")
	}
	if len(phase.Unsummarized) != 0 || len(phase.OrphanSummaries) != 0 {
		t.Errorf("Unsummarized = %v, OrphanSummaries = %v, want none", phase.Unsummarized, phase.OrphanSummaries)
	}
	for _, p := range phase.Plans {
		if p.Summary == nil {
			t.Errorf("plan %q has no summary", p.File)
			continue
		}
		// Each plan's partner sits on the other side of the root/nested split.
		wantPartnerNested := !strings.Contains(p.File, "plans/")
		if gotPartnerNested := strings.HasPrefix(p.Summary.File, "plans/"); gotPartnerNested != wantPartnerNested {
			t.Errorf("plan %q paired with summary %q: partner nested = %v, want %v",
				p.File, p.Summary.File, gotPartnerNested, wantPartnerNested)
		}
	}
}

// TestSupersededIsExcludedFromBothCounts pins plan-scan.cjs #2349: a plan whose
// frontmatter says `status: superseded` leaves the numerator and the denominator
// together, so the phase it was abandoned in still reads complete.
func TestSupersededIsExcludedFromBothCounts(t *testing.T) {
	dir := writePhaseDir(t, "01-superseded-test", map[string]string{
		"01-01-PLAN.md":    planDoc("status: superseded\n"),
		"01-02-PLAN.md":    planDoc(""),
		"01-02-SUMMARY.md": summaryDoc("status: complete\n"),
	})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if phase.PlanCount != 1 {
		t.Errorf("PlanCount = %d, want 1 (the superseded plan is not counted)", phase.PlanCount)
	}
	if phase.SummaryCount != 1 {
		t.Errorf("SummaryCount = %d, want 1", phase.SummaryCount)
	}
	if !phase.Complete {
		t.Error("Complete = false, want true: a superseded plan is excluded from both counts")
	}
	for _, p := range phase.Plans {
		if p.ID == "01-01" {
			t.Errorf("the superseded plan stayed in the inventory: %+v", p)
		}
	}
}

// TestBlockedSummaryIsNotCountable pins the two halves of the summary-status
// rule (#2830, #3345): a `blocked` summary still pairs with its plan but is
// dropped from the countable set, while a `halted` summary is counted because a
// designed stop still wrote a completion record.
func TestBlockedSummaryIsNotCountable(t *testing.T) {
	dir := writePhaseDir(t, "01-blocked-test", map[string]string{
		"01-01-PLAN.md":    planDoc(""),
		"01-01-SUMMARY.md": summaryDoc("status: blocked # waiting on 02-01\n"),
		"01-02-PLAN.md":    planDoc(""),
		"01-02-SUMMARY.md": summaryDoc("status: halted\n"),
	})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if phase.PlanCount != 2 {
		t.Errorf("PlanCount = %d, want 2", phase.PlanCount)
	}
	if phase.SummaryCount != 1 {
		t.Errorf("SummaryCount = %d, want 1 (blocked dropped, halted counted)", phase.SummaryCount)
	}
	if phase.Complete {
		t.Error("Complete = true with a blocked summary, want false")
	}
	for _, p := range phase.Plans {
		switch p.ID {
		case "01-01":
			if p.Summary == nil {
				t.Error("the blocked summary must still pair: pairing and counting are separate decisions")
			}
			// The countability verdict is published on the plan beside the
			// count it feeds, so a consumer renders it instead of re-deriving
			// the rule from the pointer above.
			if p.SummaryCounted {
				t.Error("SummaryCounted = true for the blocked plan, want the uncounted verdict SummaryCount applied")
			}
			if p.Status != planStatusPlanned {
				t.Errorf("blocked plan status = %q, want %q", p.Status, planStatusPlanned)
			}
		case "01-02":
			if !p.SummaryCounted {
				t.Error("SummaryCounted = false for the halted plan, want true (a designed stop is a completion record)")
			}
			if p.Status != statusHalted {
				t.Errorf("halted plan status = %q, want %q", p.Status, statusHalted)
			}
		default:
			t.Errorf("unexpected plan %q", p.ID)
		}
	}
}

// TestZeroPlansIsNotVacuouslyComplete pins the completion gate's shape: a phase
// directory with no plan files reports incomplete rather than the vacuously
// true `0 >= 0`.
func TestZeroPlansIsNotVacuouslyComplete(t *testing.T) {
	dir := writePhaseDir(t, "01-empty-test", map[string]string{})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if phase.Complete {
		t.Error("Complete = true for a directory with no plan files, want false")
	}
	if phase.PlanCount != 0 || phase.SummaryCount != 0 {
		t.Errorf("counts = %d/%d, want 0/0", phase.PlanCount, phase.SummaryCount)
	}
	if phase.Status != phaseStatusEmpty {
		t.Errorf("Status = %q, want %q", phase.Status, phaseStatusEmpty)
	}
}

// TestUnsummarizedAndOrphanAreStateNotDamage pins both halves of a pairing that
// did not join: each is recorded by name, neither produces a problem, and
// neither satisfies the completion rule.
func TestUnsummarizedAndOrphanAreStateNotDamage(t *testing.T) {
	dir := writePhaseDir(t, "01-loose-ends", map[string]string{
		"01-01-PLAN.md":    planDoc(""),
		"99-99-SUMMARY.md": summaryDoc("status: complete\n"),
	})

	phase, problems := decodePhaseDir(dir)
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none: a plan without a summary and a summary without a plan are state", problems)
	}
	if len(phase.Unsummarized) != 1 || phase.Unsummarized[0] != "01-01-PLAN.md" {
		t.Errorf("Unsummarized = %v, want [01-01-PLAN.md]", phase.Unsummarized)
	}
	if len(phase.OrphanSummaries) != 1 || phase.OrphanSummaries[0] != "99-99-SUMMARY.md" {
		t.Errorf("OrphanSummaries = %v, want [99-99-SUMMARY.md]", phase.OrphanSummaries)
	}
	if phase.PlanCount != 1 || phase.SummaryCount != 0 {
		t.Errorf("counts = %d plans / %d summaries, want 1/0", phase.PlanCount, phase.SummaryCount)
	}
	if phase.Complete {
		t.Error("Complete = true with an unsummarized plan, want false")
	}
}

// decodePlanFront decodes one plan artifact carrying the given extra
// frontmatter lines.
func decodePlanFront(t *testing.T, front string) (Plan, []Problem) {
	t.Helper()
	dir := writePhaseDir(t, "01-decode-test", map[string]string{
		"01-01-PLAN.md": "---\nphase: \"01\"\nplan: 01\ntype: execute\n" + front + "---\n\n# Plan\n",
	})
	return decodePlanFile(filepath.Join(dir, "01-01-PLAN.md"), "01-01-PLAN.md")
}

// decodeSummaryFront decodes one summary artifact carrying the given
// frontmatter region.
func decodeSummaryFront(t *testing.T, front string) (Summary, []Problem) {
	t.Helper()
	dir := writePhaseDir(t, "01-decode-test", map[string]string{
		"01-01-SUMMARY.md": "---\n" + front + "---\n\n# Summary\n",
	})
	return decodeSummaryFile(filepath.Join(dir, "01-01-SUMMARY.md"), "01-01-SUMMARY.md")
}

// TestPlanFrontmatterDecode is the permissive decode's table: every spelling
// V7 records, plus the two answers an unrepresentable value gets — a nil
// pointer and no problem.
func TestPlanFrontmatterDecode(t *testing.T) {
	t.Run("wave as an integer", func(t *testing.T) {
		plan, problems := decodePlanFront(t, "wave: 3\n")
		if len(problems) != 0 {
			t.Fatalf("problems = %v, want none", problems)
		}
		if plan.Wave == nil || *plan.Wave != 3 {
			t.Errorf("Wave = %v, want 3", plan.Wave)
		}
	})
	t.Run("wave as a quoted integer", func(t *testing.T) {
		plan, _ := decodePlanFront(t, "wave: \"4\"\n")
		if plan.Wave == nil || *plan.Wave != 4 {
			t.Errorf("Wave = %v, want 4", plan.Wave)
		}
	})
	t.Run("wave absent or unrepresentable leaves the pointer nil", func(t *testing.T) {
		plan, problems := decodePlanFront(t, "wave: wide\n")
		if len(problems) != 0 {
			t.Fatalf("problems = %v, want none", problems)
		}
		if plan.Wave != nil {
			t.Errorf("Wave = %v, want nil", plan.Wave)
		}
		if plan, _ := decodePlanFront(t, ""); plan.Wave != nil {
			t.Errorf("absent wave = %v, want nil: absent is not zero", plan.Wave)
		}
	})
	t.Run("depends_on: [] is an empty non-nil slice", func(t *testing.T) {
		plan, _ := decodePlanFront(t, "depends_on: []\n")
		if plan.DependsOn == nil {
			t.Fatal("DependsOn = nil, want an empty non-nil slice so it marshals []")
		}
		if len(plan.DependsOn) != 0 {
			t.Errorf("DependsOn = %v, want empty", plan.DependsOn)
		}
	})
	t.Run("depends_on block list", func(t *testing.T) {
		plan, _ := decodePlanFront(t, "depends_on:\n  - 01-01\n  - 01-02\n")
		if want := []string{"01-01", "01-02"}; !equalStrings(plan.DependsOn, want) {
			t.Errorf("DependsOn = %v, want %v", plan.DependsOn, want)
		}
	})
	t.Run("depends_on quoted flow sequence", func(t *testing.T) {
		plan, _ := decodePlanFront(t, "depends_on: [\"01-01\", \"01-02\"]\n")
		if want := []string{"01-01", "01-02"}; !equalStrings(plan.DependsOn, want) {
			t.Errorf("DependsOn = %v, want %v", plan.DependsOn, want)
		}
	})
	t.Run("depends_on unquoted flow sequence", func(t *testing.T) {
		plan, _ := decodePlanFront(t, "depends_on: [01-01]\n")
		if want := []string{"01-01"}; !equalStrings(plan.DependsOn, want) {
			t.Errorf("DependsOn = %v, want %v", plan.DependsOn, want)
		}
	})
	t.Run("depends_on single-quoted flow sequence", func(t *testing.T) {
		plan, _ := decodePlanFront(t, "depends_on: ['01-01']\n")
		if want := []string{"01-01"}; !equalStrings(plan.DependsOn, want) {
			t.Errorf("DependsOn = %v, want %v", plan.DependsOn, want)
		}
	})
	t.Run("depends_on single bare string", func(t *testing.T) {
		plan, _ := decodePlanFront(t, "depends_on: 01-01\n")
		if want := []string{"01-01"}; !equalStrings(plan.DependsOn, want) {
			t.Errorf("DependsOn = %v, want %v", plan.DependsOn, want)
		}
	})
	t.Run("autonomous true, false and absent", func(t *testing.T) {
		plan, _ := decodePlanFront(t, "autonomous: true\n")
		if plan.Autonomous == nil || !*plan.Autonomous {
			t.Errorf("Autonomous = %v, want true", plan.Autonomous)
		}
		plan, _ = decodePlanFront(t, "autonomous: \"false\"\n")
		if plan.Autonomous == nil || *plan.Autonomous {
			t.Errorf("Autonomous = %v, want false", plan.Autonomous)
		}
		plan, _ = decodePlanFront(t, "")
		if plan.Autonomous != nil {
			t.Errorf("absent autonomous = %v, want nil: absent is not false", plan.Autonomous)
		}
	})
	t.Run("requirements and type", func(t *testing.T) {
		plan, _ := decodePlanFront(t, "requirements: [RECAP-01, RECAP-04]\n")
		if want := []string{"RECAP-01", "RECAP-04"}; !equalStrings(plan.Requirements, want) {
			t.Errorf("Requirements = %v, want %v", plan.Requirements, want)
		}
		if plan.Type != "execute" {
			t.Errorf("Type = %q, want %q", plan.Type, "execute")
		}
		if plan.ID != "01-01" || plan.File != "01-01-PLAN.md" {
			t.Errorf("identity = (%q, %q), want (01-01, 01-01-PLAN.md)", plan.ID, plan.File)
		}
	})
	t.Run("an unknown key is ignored silently", func(t *testing.T) {
		plan, problems := decodePlanFront(t, "wave: 1\nfuture_field:\n  nested: true\n")
		if len(problems) != 0 {
			t.Fatalf("problems = %v, want none: additive growth is never a problem", problems)
		}
		if plan.Wave == nil || *plan.Wave != 1 {
			t.Errorf("Wave = %v, want 1", plan.Wave)
		}
	})
}

// TestMustHavesBothShapes pins the two in-repo shapes decoding into the one
// MustHaves type: the string-shaped items keep their text in Path and Raw, the
// map-shaped ones populate their named fields, and neither shape produces a
// problem.
func TestMustHavesBothShapes(t *testing.T) {
	t.Run("string-shaped items", func(t *testing.T) {
		plan, problems := decodePlanFile(
			filepath.Join("testdata", "current", "phases", "01-headless-foundation", "01-01-PLAN.md"),
			"01-01-PLAN.md")
		if len(problems) != 0 {
			t.Fatalf("problems = %v, want none", problems)
		}
		if len(plan.MustHaves.Truths) != 2 {
			t.Errorf("Truths = %d, want 2", len(plan.MustHaves.Truths))
		}
		if len(plan.MustHaves.Artifacts) != 3 {
			t.Fatalf("Artifacts = %d, want 3", len(plan.MustHaves.Artifacts))
		}
		first := plan.MustHaves.Artifacts[0]
		if first.Path == "" || first.Path != first.Raw {
			t.Errorf("string-shaped item = %+v, want its text in both Path and Raw", first)
		}
		if !strings.Contains(first.Path, "go.mod / go.sum") {
			t.Errorf("Artifacts[0].Path = %q, want the real item's text", first.Path)
		}
		if len(plan.MustHaves.KeyLinks) != 2 || plan.MustHaves.KeyLinks[0].Raw == "" {
			t.Errorf("KeyLinks = %+v, want two string-shaped items with their text preserved", plan.MustHaves.KeyLinks)
		}
		if len(plan.MustHaves.Prohibitions) != 2 {
			t.Fatalf("Prohibitions = %+v, want two statements", plan.MustHaves.Prohibitions)
		}
		if !strings.Contains(plan.MustHaves.Prohibitions[0], "No timer, ticker") {
			t.Errorf("Prohibitions[0] = %q, want the statement text", plan.MustHaves.Prohibitions[0])
		}
	})
	t.Run("map-shaped items", func(t *testing.T) {
		plan, problems := decodePlanFile(
			filepath.Join("testdata", "current", "phases", "02-live-log-view", "02-01-PLAN.md"),
			"02-01-PLAN.md")
		if len(problems) != 0 {
			t.Fatalf("problems = %v, want none", problems)
		}
		if len(plan.MustHaves.Artifacts) != 2 {
			t.Fatalf("Artifacts = %+v, want two map-shaped items", plan.MustHaves.Artifacts)
		}
		first := plan.MustHaves.Artifacts[0]
		if first.Path != "internal/git/discover.go" || first.Provides == "" {
			t.Errorf("map-shaped item = %+v, want path and provides populated", first)
		}
		if first.Raw != "" {
			t.Errorf("Raw = %q, want empty: every key of a fully-named map item has a field", first.Raw)
		}
		if len(plan.MustHaves.KeyLinks) != 1 || plan.MustHaves.KeyLinks[0].Raw == "" {
			t.Errorf("KeyLinks = %+v, want the one string-shaped item", plan.MustHaves.KeyLinks)
		}
		if len(plan.MustHaves.Prohibitions) != 1 {
			t.Errorf("Prohibitions = %+v, want one statement", plan.MustHaves.Prohibitions)
		}
	})
}

// TestSummaryFrontmatterDecode pins the V9 decode: the full shape populates
// every field with the three actuals counters kept as raw scalars, a minimal
// summary yields the zero values with no problem, an unknown key is ignored
// silently, and StatusClass is filled by the one vocabulary classifier —
// `complete` is a member of the known set, so the class is `known` and the
// status costs no problem.
func TestSummaryFrontmatterDecode(t *testing.T) {
	t.Run("the full V9 shape", func(t *testing.T) {
		summary, problems := decodeSummaryFront(t, `status: complete
coverage:
  - id: D1
    description: "A bare invocation enters the Log view"
    requirement: CLI-01
    verification:
      - kind: integration
        ref: "test/tui_pty_test.go#TestTerminalRestore"
        status: pass
    human_judgment: false
  - id: D8
    description: "Real-pane legibility"
    verification: []
    human_judgment: true
    rationale: "An aesthetic judgement the golden frames cannot make."
actuals:
  tokens: 17427
  tasks: "3"
  commits: 6
key-files:
  created:
    - internal/tui/model.go
  modified:
    - cmd/efx-next/main.go
requirements-completed: [CLI-01, ROBUST-01]
future_key: ignored
`)
		if len(problems) != 0 {
			t.Fatalf("problems = %v, want none: an unknown key is ignored silently", problems)
		}
		if summary.Status != "complete" {
			t.Errorf("Status = %q, want %q", summary.Status, "complete")
		}
		if summary.StatusClass != classKnown {
			t.Errorf("StatusClass = %q, want %q: `complete` is a member of every known set it could belong to",
				summary.StatusClass, classKnown)
		}
		if summary.Unread {
			t.Error("Unread = true, want false")
		}
		if len(summary.Coverage) != 2 {
			t.Fatalf("Coverage = %+v, want two entries", summary.Coverage)
		}
		first := summary.Coverage[0]
		if first.ID != "D1" || first.Description == "" || first.Requirement != "CLI-01" {
			t.Errorf("Coverage[0] = %+v, want id, description and requirement", first)
		}
		if len(first.Verification) != 1 {
			t.Fatalf("Verification = %+v, want one record", first.Verification)
		}
		if v := first.Verification[0]; v.Kind != "integration" || v.Ref == "" || v.Status != "pass" {
			t.Errorf("Verification[0] = %+v, want kind, ref and status", v)
		}
		if first.HumanJudgment == nil || *first.HumanJudgment {
			t.Errorf("Coverage[0].HumanJudgment = %v, want false", first.HumanJudgment)
		}
		second := summary.Coverage[1]
		if second.HumanJudgment == nil || !*second.HumanJudgment {
			t.Errorf("Coverage[1].HumanJudgment = %v, want true", second.HumanJudgment)
		}
		if second.Rationale == "" {
			t.Error("Coverage[1].Rationale is empty, want the rationale text")
		}
		if second.Verification == nil || len(second.Verification) != 0 {
			t.Errorf("Coverage[1].Verification = %v, want an empty non-nil list", second.Verification)
		}
		if summary.Actuals.Tokens != "17427" || summary.Actuals.Tasks != "3" || summary.Actuals.Commits != "6" {
			t.Errorf("Actuals = %+v, want the counters as raw scalars whether quoted or not", summary.Actuals)
		}
		if want := []string{"internal/tui/model.go"}; !equalStrings(summary.KeyFiles.Created, want) {
			t.Errorf("KeyFiles.Created = %v, want %v", summary.KeyFiles.Created, want)
		}
		if want := []string{"cmd/efx-next/main.go"}; !equalStrings(summary.KeyFiles.Modified, want) {
			t.Errorf("KeyFiles.Modified = %v, want %v", summary.KeyFiles.Modified, want)
		}
		if want := []string{"CLI-01", "ROBUST-01"}; !equalStrings(summary.RequirementsCompleted, want) {
			t.Errorf("RequirementsCompleted = %v, want %v", summary.RequirementsCompleted, want)
		}
	})
	t.Run("a minimal summary yields the zero values and no problem", func(t *testing.T) {
		summary, problems := decodeSummaryFront(t, "status: complete\n")
		if len(problems) != 0 {
			t.Fatalf("problems = %v, want none", problems)
		}
		if summary.Coverage == nil || len(summary.Coverage) != 0 {
			t.Errorf("Coverage = %v, want an empty non-nil list", summary.Coverage)
		}
		if summary.KeyFiles.Created == nil || summary.KeyFiles.Modified == nil {
			t.Errorf("KeyFiles = %+v, want empty non-nil lists", summary.KeyFiles)
		}
		if summary.RequirementsCompleted == nil {
			t.Error("RequirementsCompleted = nil, want an empty non-nil list")
		}
		if summary.Actuals != (SummaryActuals{}) {
			t.Errorf("Actuals = %+v, want the zero value", summary.Actuals)
		}
		if summary.ID != "01-01" || summary.File != "01-01-SUMMARY.md" {
			t.Errorf("identity = (%q, %q), want (01-01, 01-01-SUMMARY.md)", summary.ID, summary.File)
		}
	})
}

// TestMalformedPlanKeepsItsIdentity pins RECAP-04 at artifact granularity: a
// plan whose frontmatter will not decode stays in its phase with its ID and File
// set and exactly one high-severity problem, and the phase is not aborted.
func TestMalformedPlanKeepsItsIdentity(t *testing.T) {
	tests := []struct {
		name string
		plan string
	}{
		{"an unterminated fence", "---\nphase: \"01\"\nwave: 1\n\n# Plan\n"},
		{"invalid YAML", "---\nphase: \"01\"\nwave: [\n---\n\n# Plan\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writePhaseDir(t, "01-malformed-plan", map[string]string{
				"01-01-PLAN.md":    tt.plan,
				"01-01-SUMMARY.md": summaryDoc("status: complete\n"),
			})
			phase, problems := decodePhaseDir(dir)
			if len(phase.Plans) != 1 {
				t.Fatalf("Plans = %+v, want the malformed plan to keep its place", phase.Plans)
			}
			if phase.Plans[0].ID != "01-01" || phase.Plans[0].File != "01-01-PLAN.md" {
				t.Errorf("identity = (%q, %q), want (01-01, 01-01-PLAN.md)",
					phase.Plans[0].ID, phase.Plans[0].File)
			}
			if phase.PlanCount != 1 {
				t.Errorf("PlanCount = %d, want 1", phase.PlanCount)
			}
			if len(problems) != 1 {
				t.Fatalf("problems = %v, want exactly one", problems)
			}
			if problems[0].Kind != KindMalformedFrontmatter || problems[0].Severity != SeverityHigh {
				t.Errorf("problem = %+v, want %q at %q", problems[0], KindMalformedFrontmatter, SeverityHigh)
			}
		})
	}
}

// TestMalformedSummaryKeepsItsPlace pins the same rule for the summary half: an
// unterminated fence or invalid YAML costs the summary its fields and marks it
// Unread, while its identity, its pairing and the phase's counts are unchanged.
func TestMalformedSummaryKeepsItsPlace(t *testing.T) {
	tests := []struct {
		name    string
		summary string
	}{
		{"an unterminated fence", "---\nphase: \"01\"\nstatus: complete\n\n# Summary\n"},
		{"invalid YAML", "---\nphase: \"01\"\nstatus: [\n---\n\n# Summary\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writePhaseDir(t, "01-malformed-summary", map[string]string{
				"01-01-PLAN.md":    planDoc(""),
				"01-01-SUMMARY.md": tt.summary,
			})
			phase, problems := decodePhaseDir(dir)
			if len(phase.Plans) != 1 {
				t.Fatalf("Plans = %+v, want one plan", phase.Plans)
			}
			summary := phase.Plans[0].Summary
			if summary == nil {
				t.Fatal("Summary = nil, want the malformed summary to stay paired")
			}
			if summary.ID != "01-01" || summary.File != "01-01-SUMMARY.md" {
				t.Errorf("identity = (%q, %q), want (01-01, 01-01-SUMMARY.md)", summary.ID, summary.File)
			}
			if !summary.Unread {
				t.Error("Unread = false, want true: the fields are unavailable, not empty")
			}
			if len(problems) != 1 {
				t.Fatalf("problems = %v, want exactly one", problems)
			}
			if problems[0].Kind != KindMalformedFrontmatter || problems[0].Severity != SeverityHigh {
				t.Errorf("problem = %+v, want %q at %q", problems[0], KindMalformedFrontmatter, SeverityHigh)
			}
			if phase.PlanCount != 1 || phase.SummaryCount != 1 {
				t.Errorf("counts = %d/%d, want 1/1: a malformed summary costs fields, not its pairing",
					phase.PlanCount, phase.SummaryCount)
			}
		})
	}
}

// TestDecodedStringsAreSanitized pins ROBUST-03's single sanitize site at the
// two decoders: an ESC byte inside a plan's must_haves text or a summary's
// coverage text cannot reach the model.
func TestDecodedStringsAreSanitized(t *testing.T) {
	plan, problems := decodePlanFront(t, `must_haves:
  truths:
    - "a truth \u001b[31m"
  artifacts:
    - path: "internal/gsd/phase.go\u001b[31m"
      provides: "a provides\u001b[31m"
      note: "an unobserved key\u001b[31m"
  prohibitions:
    - statement: "a statement\u001b[31m"
`)
	if len(problems) != 0 {
		t.Fatalf("plan problems = %v, want none", problems)
	}
	for _, s := range append(append(append([]string{}, plan.MustHaves.Truths...),
		plan.MustHaves.Artifacts[0].Path, plan.MustHaves.Artifacts[0].Provides, plan.MustHaves.Artifacts[0].Raw),
		plan.MustHaves.Prohibitions...) {
		if strings.ContainsRune(s, '\x1b') {
			t.Errorf("plan string %q carries an ESC byte", s)
		}
	}

	summary, problems := decodeSummaryFront(t, `status: complete
coverage:
  - id: D1
    description: "a description \u001b[31m"
    rationale: "a rationale \u001b[31m"
    verification:
      - kind: unit
        ref: "a ref\u001b[31m"
        status: pass
`)
	if len(problems) != 0 {
		t.Fatalf("summary problems = %v, want none", problems)
	}
	entry := summary.Coverage[0]
	for _, s := range []string{entry.Description, entry.Rationale, entry.Verification[0].Ref} {
		if strings.ContainsRune(s, '\x1b') {
			t.Errorf("summary string %q carries an ESC byte", s)
		}
	}
}

// TestDerivePhaseStatusVerificationRung pins the rung the verification status
// adds above completion, and the two things it must never absorb: the older
// `verified` spelling is drift the classifier flags, not a pass, and
// `gaps_found` leaves the phase `complete` because completion and verification
// are two facts — the failure is counted in Flags, never spelled into the
// status.
//
// It calls the derivation directly because the merged inventory publishes the
// ROADMAP bullet's declared status for a phase both sources name; this pins the
// artifact-derived rule itself.
func TestDerivePhaseStatusVerificationRung(t *testing.T) {
	completePlan := Plan{Status: planStatusComplete}
	plannedPlan := Plan{Status: planStatusPlanned}

	cases := []struct {
		name               string
		plans              []Plan
		verificationStatus string
		want               string
	}{
		{"complete plans, verification passed", []Plan{completePlan, completePlan}, "passed", phaseStatusVerified},
		{"PASSED is the same value", []Plan{completePlan}, "PASSED", phaseStatusVerified},
		{"complete plans, gaps found", []Plan{completePlan}, "gaps_found", phaseStatusComplete},
		{"complete plans, an older vintage's spelling", []Plan{completePlan}, "verified", phaseStatusComplete},
		{"complete plans, no verification", []Plan{completePlan}, "", phaseStatusComplete},
		{"one plan outstanding never verifies", []Plan{completePlan, plannedPlan}, "passed", phaseStatusInProgress},
		{"no plans is empty, never verified", nil, "passed", phaseStatusEmpty},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := derivePhaseStatus(tc.plans, tc.verificationStatus); got != tc.want {
				t.Errorf("derivePhaseStatus(%d plans, %q) = %q, want %q",
					len(tc.plans), tc.verificationStatus, got, tc.want)
			}
		})
	}
}

// equalStrings compares two string slices element-wise.
func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
