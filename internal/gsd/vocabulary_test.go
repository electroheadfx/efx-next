package gsd

import (
	"strings"
	"testing"
)

// TestKnownSetsClassify pins the four known sets and the classifier that reads
// them: every member classifies `known` whatever its casing, a value outside
// each set classifies `unknown`, and the SUMMARY decode — the site 03-02
// deliberately left empty for this task — fills StatusClass from the same
// function, so `complete` reaches the envelope as `known` and an older
// vintage's spelling reaches it as `unknown` with exactly one low problem.
func TestKnownSetsClassify(t *testing.T) {
	sets := []struct {
		name  string
		known map[string]bool
		probe string
	}{
		{"verification status", knownVerificationStatus, "verified"},
		{"UAT status", knownUATStatus, "resolved"},
		{"UAT result", knownUATResult, "superseded_deferred"},
		{"summary status", knownSummaryStatus, "verified"},
	}
	for _, set := range sets {
		t.Run(set.name, func(t *testing.T) {
			if len(set.known) == 0 {
				t.Fatalf("%s is empty, which would classify nothing as known", set.name)
			}
			for member := range set.known {
				if got := classify(member, set.known); got != classKnown {
					t.Errorf("classify(%q) = %q, want %q", member, got, classKnown)
				}
				if got := classify(strings.ToUpper(member), set.known); got != classKnown {
					t.Errorf("classify(%q) = %q, want %q: membership is case-insensitive", member, got, classKnown)
				}
			}
			if got := classify(set.probe, set.known); got != classUnknown {
				t.Errorf("classify(%q) = %q, want %q", set.probe, got, classUnknown)
			}
		})
	}

	t.Run("the current vintage's summaries classify as written", func(t *testing.T) {
		m, err := Parse(fixtureRoot(t, "current"))
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		written, absent := 0, 0
		for _, phase := range m.Phases {
			for _, plan := range phase.Plans {
				if plan.Summary == nil {
					continue
				}
				if plan.Summary.Status == "" {
					// The current fixture keeps one summary that writes no
					// status key at all: absence is unclassified, not drift.
					absent++
					if plan.Summary.StatusClass != "" {
						t.Errorf("summary %s writes no status, StatusClass = %q, want unclassified",
							plan.Summary.File, plan.Summary.StatusClass)
					}
					continue
				}
				written++
				if plan.Summary.StatusClass != classKnown {
					t.Errorf("summary %s Status = %q, StatusClass = %q, want %q",
						plan.Summary.File, plan.Summary.Status, plan.Summary.StatusClass, classKnown)
				}
			}
		}
		if written == 0 || absent == 0 {
			t.Fatalf("current fixture has %d written and %d absent summary statuses, want both: "+
				"the rule is a written status is classified and an absent one is not", written, absent)
		}
	})

	t.Run("an unrecognised summary status is unknown with one low problem", func(t *testing.T) {
		m, err := Parse(fixtureRoot(t, "vocabulary-drift"))
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		checked := 0
		for _, phase := range m.Phases {
			for _, plan := range phase.Plans {
				if plan.Summary == nil {
					continue
				}
				checked++
				if plan.Summary.StatusClass != classUnknown {
					t.Errorf("summary %s Status = %q, StatusClass = %q, want %q",
						plan.Summary.File, plan.Summary.Status, plan.Summary.StatusClass, classUnknown)
				}
				if n := countProblems(m.Problems, plan.Summary.File, KindVocabulary); n != 1 {
					t.Errorf("summary %s carries %d vocabulary problems, want exactly 1", plan.Summary.File, n)
				}
			}
		}
		if checked != 1 {
			t.Fatalf("checked %d summaries, want the drift fixture's one unrecognised summary", checked)
		}
	})
}

// countProblems counts the problems naming one file for one kind.
func countProblems(problems []Problem, file, kind string) int {
	n := 0
	for _, p := range problems {
		if p.Kind == kind && strings.HasSuffix(p.File, file) {
			n++
		}
	}
	return n
}

// TestVerdictClassOrdering pins the verdict classifier's four answers and the
// order of the tests that produce them: failure before success before human
// before unknown, so a compound cell carrying both signals is classified by its
// worst one and never by whichever test happened to run first.
func TestVerdictClassOrdering(t *testing.T) {
	cases := []struct {
		cell string
		want string
	}{
		{"✗ FAILED", verdictFailure},
		{"✓ VERIFIED", verdictSuccess},
		{"? HUMAN NEEDED", verdictHuman},
		{"OK", classUnknown},
		{"✗ FAILED — ✓ VERIFIED before the change", verdictFailure},
		{"VERIFIED (code) / ? (runtime)", verdictSuccess},
		{"PASSED (override)", verdictSuccess},
		{"Verified", verdictSuccess},
		{"NEEDS_HUMAN", verdictHuman},
		{"⚠️ PRESENT_BEHAVIOR_UNVERIFIED", classUnknown},
		{"not violated", classUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.cell, func(t *testing.T) {
			if got := verdictClass(tc.cell); got != tc.want {
				t.Errorf("verdictClass(%q) = %q, want %q", tc.cell, got, tc.want)
			}
		})
	}
}

// TestResultHeadStripsBrackets pins the one normalisation the bracket form
// gets: the raw cell is published whole, and the head that decides the class
// and the blocked count is the same word whichever annotation surrounds it.
func TestResultHeadStripsBrackets(t *testing.T) {
	for _, raw := range []string{
		"[blocked — needs ≥2 tracks]",
		"[blocked]",
		"blocked",
		"⚠ blocked",
		"⚠️ blocked",
		"  blocked  ",
	} {
		if got := resultHead(raw); got != "blocked" {
			t.Errorf("resultHead(%q) = %q, want %q", raw, got, "blocked")
		}
		if !isBlockedResult(resultHead(raw)) {
			t.Errorf("isBlockedResult(resultHead(%q)) = false, want true", raw)
		}
	}
	for raw, want := range map[string]string{
		"pass (retest)":                    "pass",
		"[passed — native UAT 2026-07-26]": "passed",
		"superseded_deferred":              "superseded_deferred",
		"pending":                          "pending",
		"":                                 "",
	} {
		if got := resultHead(raw); got != want {
			t.Errorf("resultHead(%q) = %q, want %q", raw, got, want)
		}
	}
	if isBlockedResult(resultHead("superseded_deferred")) {
		t.Error("superseded_deferred is blocked, want not blocked: a deferred item is not a blocked one")
	}
}

// TestSeverityLadder asserts the ladder rather than ordering a const block:
// high outranks medium outranks low, no vocabulary problem is ever above low,
// and every problem the current and drift fixtures produce carries a severity
// from {low, high} — which is the assertion that medium is declared and ranked
// but emitted by no rule in this phase.
func TestSeverityLadder(t *testing.T) {
	if !(severityRank(SeverityHigh) > severityRank(SeverityMedium) &&
		severityRank(SeverityMedium) > severityRank(SeverityLow)) {
		t.Fatalf("ladder = %d/%d/%d, want high > medium > low",
			severityRank(SeverityHigh), severityRank(SeverityMedium), severityRank(SeverityLow))
	}
	if got := severityRank("unranked"); got >= severityRank(SeverityLow) {
		t.Errorf("severityRank(a value outside the ladder) = %d, want below low", got)
	}

	for _, fixture := range []string{"current", "vocabulary-drift"} {
		t.Run(fixture, func(t *testing.T) {
			m, err := Parse(fixtureRoot(t, fixture))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			for _, p := range m.Problems {
				if p.Kind == KindVocabulary {
					if p.Severity != SeverityLow {
						t.Errorf("vocabulary problem %+v, want low severity: drift never outranks damage", p)
					}
					continue
				}
				if r := severityRank(p.Severity); r < severityRank(SeverityHigh) {
					t.Errorf("structural problem %+v ranks %d, want the high rung", p, r)
				}
			}
			if low, medium, high := severityCounts(m.Problems); medium != 0 || low+medium+high != len(m.Problems) {
				t.Errorf("severity counts = %d/%d/%d over %d problems, want no medium and a complete total",
					low, medium, high, len(m.Problems))
			}
		})
	}
}

// TestVocabularyDriftIsLowSeverityAndNonFatal is the RECAP-04 end-to-end: a tree
// written entirely outside the known sets parses with a nil error, its drift is
// one low-severity problem per unrecognised value, every structural severity
// present outranks that drift, and the phases, plans and UAT items are all
// still in the model — the drift cost the classification, never the data.
//
// It also pins the absence rule the trimmed fixture would otherwise merely
// demonstrate: 01-drift's plan has no summary anywhere, and that absence
// produced no problem at all.
func TestVocabularyDriftIsLowSeverityAndNonFatal(t *testing.T) {
	m, err := Parse(fixtureRoot(t, "vocabulary-drift"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Phases) != 2 {
		t.Fatalf("len(Phases) = %d, want 2: the drift never costs a phase", len(m.Phases))
	}

	vocabulary := 0
	for _, p := range m.Problems {
		if p.Kind != KindVocabulary {
			if severityRank(p.Severity) <= severityRank(SeverityLow) {
				t.Errorf("problem %+v ranks no higher than drift", p)
			}
			continue
		}
		vocabulary++
		if p.Severity != SeverityLow {
			t.Errorf("vocabulary problem %+v, want low severity", p)
		}
		if p.Message == "" {
			t.Errorf("vocabulary problem %+v, want a message naming the value", p)
		}
	}
	if vocabulary == 0 {
		t.Fatal("no vocabulary problem in the drift fixture, want at least one")
	}

	// The values themselves survive: the raw status, the raw verdicts, the raw
	// results and the unknown summary's status.
	var drift *Phase
	for i := range m.Phases {
		if m.Phases[i].Dir == "01-drift" {
			drift = &m.Phases[i]
		}
	}
	if drift == nil {
		t.Fatalf("phase 01-drift missing from %v", phaseIDs(m.Phases))
	}
	if drift.Verification == nil || drift.Verification.Status != "verified" || drift.Verification.StatusClass != classUnknown {
		t.Errorf("verification = %+v, want the older vintage's status preserved raw and classified unknown", drift.Verification)
	}
	if len(drift.Verification.Truths) != 3 {
		t.Fatalf("Truths = %+v, want the three rows", drift.Verification.Truths)
	}
	for i, want := range []string{"OK", "not violated", "? UNCERTAIN"} {
		if got := drift.Verification.Truths[i].Verdict; got != want {
			t.Errorf("Truths[%d].Verdict = %q, want the raw cell %q", i, got, want)
		}
		if drift.Verification.Truths[i].VerdictClass != classUnknown {
			t.Errorf("Truths[%d].VerdictClass = %q, want %q",
				i, drift.Verification.Truths[i].VerdictClass, classUnknown)
		}
	}
	if drift.UAT == nil || len(drift.UAT.Items) != 2 {
		t.Fatalf("UAT = %+v, want the two decoded items", drift.UAT)
	}
	if got := drift.UAT.Items[0].Result; got != "superseded_deferred" {
		t.Errorf("Items[0].Result = %q, want the raw value preserved", got)
	}
	if cls := drift.UAT.Items[0].ResultClass; cls != classUnknown {
		t.Errorf("Items[0].ResultClass = %q, want %q: a deferred item is drift, not a known result", cls, classUnknown)
	}
	if got := drift.UAT.Items[1].Result; !strings.HasPrefix(got, "[blocked") {
		t.Errorf("Items[1].Result = %q, want the bracket form preserved whole", got)
	}
	if cls := drift.UAT.Items[1].ResultClass; cls != classKnown {
		t.Errorf("Items[1].ResultClass = %q, want %q: the bracket form's head is the blocked member", cls, classKnown)
	}

	// The absence rule: one plan with no summary anywhere, and no problem.
	if len(drift.Plans) != 1 || drift.Plans[0].Summary != nil {
		t.Fatalf("01-drift plans = %+v, want one plan with no summary", drift.Plans)
	}
	if drift.Plans[0].Status != planStatusPlanned {
		t.Errorf("01-drift plan status = %q, want %q", drift.Plans[0].Status, planStatusPlanned)
	}
	if n := countProblems(m.Problems, drift.Plans[0].File, KindUnreadable); n != 0 {
		t.Errorf("%d unreadable problems name the unsummarized plan, want none", n)
	}
	if len(drift.Unsummarized) != 1 {
		t.Errorf("Unsummarized = %v, want the one plan with no summary", drift.Unsummarized)
	}
}
