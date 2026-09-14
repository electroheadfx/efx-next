package gsd

import "testing"

// posEntry is one synthetic inventory element. Only the two fields the rule
// reads are set — id is the token the assertions name, complete is the rule's
// one input — so a case cannot accidentally depend on anything else.
type posEntry struct {
	id       string
	complete bool
}

func posPhases(entries ...posEntry) []Phase {
	phases := make([]Phase, 0, len(entries))
	for _, e := range entries {
		phases = append(phases, Phase{ID: e.id, Num: e.id, Complete: e.complete})
	}
	return phases
}

// TestPositionDerivation is the derivation's table: the three degenerate cases
// the model promises nil for, plus the gap case that proves the rule is
// order-based rather than adjacency-based.
func TestPositionDerivation(t *testing.T) {
	cases := []struct {
		name             string
		phases           []Phase
		wantCurrent      string // "" means the pointer must be nil
		wantLastComplete string
	}{
		{
			name:             "all complete",
			phases:           posPhases(posEntry{"1", true}, posEntry{"2", true}, posEntry{"3", true}),
			wantCurrent:      "",
			wantLastComplete: "3",
		},
		{
			name:             "none complete",
			phases:           posPhases(posEntry{"1", false}, posEntry{"2", false}),
			wantCurrent:      "1",
			wantLastComplete: "",
		},
		{
			name:             "gap of skipped phases",
			phases:           posPhases(posEntry{"1", false}, posEntry{"2", true}, posEntry{"3", true}, posEntry{"4", false}),
			wantCurrent:      "1",
			wantLastComplete: "3",
		},
		{
			name:             "single complete phase",
			phases:           posPhases(posEntry{"1", true}),
			wantCurrent:      "",
			wantLastComplete: "1",
		},
		{
			name:             "single incomplete phase",
			phases:           posPhases(posEntry{"1", false}),
			wantCurrent:      "1",
			wantLastComplete: "",
		},
		{
			name:             "empty inventory",
			phases:           []Phase{},
			wantCurrent:      "",
			wantLastComplete: "",
		},
		{
			// 02.1 is just another element of the order here: the rule reads the
			// slice it is handed, and the canonical ordering that places 2.1
			// between 2 and 3 is sortPhases's contract, asserted in the ordering
			// suite, not this one.
			name:             "decimal token among integers",
			phases:           posPhases(posEntry{"3", false}, posEntry{"2.1", false}),
			wantCurrent:      "3",
			wantLastComplete: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			current, lastComplete := derivePosition(tc.phases)

			switch {
			case tc.wantCurrent == "":
				if current != nil {
					t.Errorf("Current = %q, want nil", current.ID)
				}
			case current == nil:
				t.Errorf("Current = nil, want %q", tc.wantCurrent)
			case current.ID != tc.wantCurrent:
				t.Errorf("Current = %q, want %q", current.ID, tc.wantCurrent)
			}

			switch {
			case tc.wantLastComplete == "":
				if lastComplete != nil {
					t.Errorf("LastComplete = %q, want nil", lastComplete.ID)
				}
			case lastComplete == nil:
				t.Errorf("LastComplete = nil, want %q", tc.wantLastComplete)
			case lastComplete.ID != tc.wantLastComplete:
				t.Errorf("LastComplete = %q, want %q", lastComplete.ID, tc.wantLastComplete)
			}
		})
	}
}

// TestPositionPointersAliasTheInventory pins the contract the renderers depend
// on: the pointers alias the inventory's own elements, so the text mirror's
// glyph decision is a pointer comparison against Project.Current rather than a
// re-run of the rule. A derivation that returned copies would silently render
// every phase as pending.
func TestPositionPointersAliasTheInventory(t *testing.T) {
	phases := posPhases(posEntry{"1", true}, posEntry{"2", true}, posEntry{"3", false})

	current, lastComplete := derivePosition(phases)

	if current != &phases[2] {
		t.Errorf("Current does not alias phases[2]: got %p, want %p", current, &phases[2])
	}
	if lastComplete != &phases[1] {
		t.Errorf("LastComplete does not alias phases[1]: got %p, want %p", lastComplete, &phases[1])
	}
}

// TestPositionIgnoresStateCurrentPhase proves the derived answer is not
// STATE.md's claim: the `current` fixture's STATE names phase 03 while both of
// its phases are complete on disk, so the derivation must publish no current
// phase at all. The claim stays available on State beside it — that divergence
// is what Phase 4 surfaces as a diagnostic (D-01).
func TestPositionIgnoresStateCurrentPhase(t *testing.T) {
	root := fixtureRoot(t, "current")

	m, err := Parse(root)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if m.State.CurrentPhase != "03" {
		t.Fatalf("fixture State.CurrentPhase = %q, want %q — the assertion below would be vacuous",
			m.State.CurrentPhase, "03")
	}
	if m.Project.Current != nil {
		t.Errorf("Project.Current = %q, want nil: both fixture phases are complete, whatever STATE claims",
			m.Project.Current.ID)
	}
	if m.Project.LastComplete == nil {
		t.Fatal("Project.LastComplete = nil, want the last complete phase")
	}
	if m.Project.LastComplete.ID != "2" {
		t.Errorf("Project.LastComplete = %q, want %q", m.Project.LastComplete.ID, "2")
	}
}
