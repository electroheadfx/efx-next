package gsd

import "testing"

// boolPtr is what a Plan literal needs for Autonomous, whose whole point on the
// model is that absent and false are different states — so a test that wants a
// checkpoint cannot write a bare bool.
func boolPtr(v bool) *bool { return &v }

// TestPhaseFlags pins each of the four D-13 counts against its own boundary:
// what is counted, what is deliberately not counted, and the two ways a count
// could silently overreach (absent autonomy read as a checkpoint, an
// unrecognised status read as a failure, a deferred item read as blocked, a
// structurally damaged phase read as drift).
func TestPhaseFlags(t *testing.T) {
	t.Run("the four counts over one populated phase", func(t *testing.T) {
		p := Phase{
			Plans: []Plan{
				{Autonomous: boolPtr(false)},
				{Autonomous: boolPtr(true)},
				{},
			},
			Verification: &Verification{Status: "gaps_found"},
			UAT: &UAT{Items: []UATItem{
				{Result: "blocked"},
				{Result: "[blocked — needs ≥2 tracks]"},
				{Result: "⚠️ blocked"},
				{Result: "superseded_deferred"},
				{Result: "passed — signed off by hand"},
				{Result: ""},
			}},
		}
		problems := []Problem{
			{Kind: KindVocabulary, Severity: SeverityLow},
			{Kind: KindVocabulary, Severity: SeverityLow},
			{Kind: KindUnreadable, Severity: SeverityHigh},
		}
		got := phaseFlags(p, problems)
		want := Flags{HumanCheckpoints: 1, VerificationFailures: 1, BlockedUAT: 3, UnknownValues: 2}
		if got != want {
			t.Errorf("phaseFlags = %+v, want %+v", got, want)
		}
	})

	t.Run("an empty phase counts nothing", func(t *testing.T) {
		if got := phaseFlags(Phase{}, nil); got != (Flags{}) {
			t.Errorf("phaseFlags(empty) = %+v, want the zero value", got)
		}
	})

	t.Run("autonomy counts only a written false", func(t *testing.T) {
		cases := []struct {
			name string
			plan Plan
		}{
			{"written false", Plan{Autonomous: boolPtr(false)}},
			{"written true", Plan{Autonomous: boolPtr(true)}},
			{"absent", Plan{}},
		}
		wants := []int{1, 0, 0}
		for i, tc := range cases {
			got := phaseFlags(Phase{Plans: []Plan{tc.plan}}, nil).HumanCheckpoints
			if got != wants[i] {
				t.Errorf("%s: HumanCheckpoints = %d, want %d", tc.name, got, wants[i])
			}
		}
	})

	t.Run("only the two failure statuses count", func(t *testing.T) {
		cases := map[string]int{
			"gaps_found":        1,
			"failed_superseded": 1,
			"GAPS_FOUND":        1,
			"passed":            0,
			"human_needed":      0,
			"verified":          0,
			"":                  0,
		}
		for status, want := range cases {
			got := phaseFlags(Phase{Verification: &Verification{Status: status}}, nil).VerificationFailures
			if got != want {
				t.Errorf("status %q: VerificationFailures = %d, want %d", status, got, want)
			}
		}
		if got := phaseFlags(Phase{}, nil).VerificationFailures; got != 0 {
			t.Errorf("no verification: VerificationFailures = %d, want 0", got)
		}
	})

	t.Run("a deferred item is not a blocked one", func(t *testing.T) {
		cases := map[string]int{
			"blocked":                     1,
			"[blocked]":                   1,
			"⚠ blocked":                   1,
			"⚠️ blocked":                  1,
			"[blocked — needs ≥2 tracks]": 1,
			"superseded_deferred":         0,
			"pending":                     0,
			"passed":                      0,
			"":                            0,
		}
		items := make([]UATItem, 0, len(cases))
		for result := range cases {
			items = append(items, UATItem{Result: result})
		}
		phase := Phase{UAT: &UAT{Items: items}}
		for result, want := range cases {
			one := phaseFlags(Phase{UAT: &UAT{Items: []UATItem{{Result: result}}}}, nil).BlockedUAT
			if one != want {
				t.Errorf("result %q: BlockedUAT = %d, want %d", result, one, want)
			}
		}
		total := 0
		for _, want := range cases {
			total += want
		}
		if got := phaseFlags(phase, nil).BlockedUAT; got != total {
			t.Errorf("all results together: BlockedUAT = %d, want %d", got, total)
		}
	})

	t.Run("drift is counted, damage is not", func(t *testing.T) {
		problems := []Problem{
			{Kind: KindVocabulary, Severity: SeverityLow},
			{Kind: KindMalformedFrontmatter, Severity: SeverityHigh},
			{Kind: KindTorn, Severity: SeverityHigh},
			{Kind: KindUnreadable, Severity: SeverityHigh},
		}
		if got := phaseFlags(Phase{}, problems).UnknownValues; got != 1 {
			t.Errorf("UnknownValues = %d, want 1: only vocabulary problems are drift", got)
		}
	})
}

// TestProjectFlagTotals pins the project roll-up as an addition of the phases'
// stored flags rather than a second derivation: the drift fixture's totals are
// the exact field-wise sums of its two phases, so a phase count and the project
// count can never come from two decodes.
func TestProjectFlagTotals(t *testing.T) {
	m, err := Parse(fixtureRoot(t, "vocabulary-drift"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(m.Phases) != 2 {
		t.Fatalf("len(Phases) = %d, want 2", len(m.Phases))
	}

	want := map[string]Flags{
		"01-drift":         {HumanCheckpoints: 1, VerificationFailures: 0, BlockedUAT: 1, UnknownValues: 5},
		"02-older-vintage": {HumanCheckpoints: 0, VerificationFailures: 0, BlockedUAT: 0, UnknownValues: 2},
	}
	seen := 0
	var sum Flags
	for i := range m.Phases {
		phase := &m.Phases[i]
		expected, ok := want[phase.Dir]
		if !ok {
			t.Fatalf("unexpected phase %q in the drift fixture", phase.Dir)
		}
		seen++
		if phase.Flags != expected {
			t.Errorf("phase %s Flags = %+v, want %+v", phase.Dir, phase.Flags, expected)
		}
		sum.HumanCheckpoints += phase.Flags.HumanCheckpoints
		sum.VerificationFailures += phase.Flags.VerificationFailures
		sum.BlockedUAT += phase.Flags.BlockedUAT
		sum.UnknownValues += phase.Flags.UnknownValues
	}
	if seen != len(want) {
		t.Fatalf("checked %d phases, want the fixture's %d", seen, len(want))
	}
	if sum == (Flags{}) {
		t.Fatal("every drift total is zero, so this asserts nothing")
	}
	if got := projectFlags(m.Phases); got != sum {
		t.Errorf("projectFlags = %+v, want the phases' sum %+v", got, sum)
	}
	if m.Totals.Flags != sum {
		t.Errorf("Totals.Flags = %+v, want %+v: the project total is the phases' sum", m.Totals.Flags, sum)
	}

	low, medium, high := severityCounts(m.Problems)
	if m.Totals.ProblemsLow != low || m.Totals.ProblemsMedium != medium || m.Totals.ProblemsHigh != high {
		t.Errorf("Totals severities = %d/%d/%d, want %d/%d/%d",
			m.Totals.ProblemsLow, m.Totals.ProblemsMedium, m.Totals.ProblemsHigh, low, medium, high)
	}
	if low+medium+high != len(m.Problems) {
		t.Errorf("severity counts = %d/%d/%d over %d problems, want a complete total",
			low, medium, high, len(m.Problems))
	}
}

// TestFailureAndBlockedSets pins the two membership rules the counts read, as
// sets: the failure set is exactly two values, and its asymmetry with the
// known-status set is deliberate — `gaps_found` is known AND counts as a
// failure, `failed_superseded` counts as a failure and is drift.
func TestFailureAndBlockedSets(t *testing.T) {
	if len(verificationFailureStatus) != 2 {
		t.Fatalf("verificationFailureStatus has %d members, want exactly 2", len(verificationFailureStatus))
	}
	for _, status := range []string{"gaps_found", "failed_superseded"} {
		if !verificationFailureStatus[normalizedValue(status)] {
			t.Errorf("%q is not a failure, want it counted", status)
		}
	}
	for _, status := range []string{"passed", "human_needed", "verified", "resolved", "failed"} {
		if verificationFailureStatus[normalizedValue(status)] {
			t.Errorf("%q counts as a failure, want it not counted", status)
		}
	}
	if !knownVerificationStatus["gaps_found"] || knownVerificationStatus["failed_superseded"] {
		t.Error("the failure set and the known set disagree about the two statuses: " +
			"gaps_found is both, failed_superseded is only a failure")
	}

	blocked := []string{"blocked", "[blocked]", "⚠ blocked", "⚠️ blocked", "[blocked — needs ≥2 tracks]"}
	for _, cell := range blocked {
		if !isBlockedResult(resultHead(cell)) {
			t.Errorf("result %q does not count as blocked, want it counted", cell)
		}
	}
	for _, cell := range []string{"superseded_deferred", "passed", "pending", "issue", ""} {
		if isBlockedResult(resultHead(cell)) {
			t.Errorf("result %q counts as blocked, want it not counted", cell)
		}
	}
}
