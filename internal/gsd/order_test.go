package gsd

import "testing"

// TestComparePhaseOrder pins the ported comparePhaseNum semantics: the
// "2 sorts before 2.1" rule, the absent letter suffix sorting first, zero
// padding collapsing to one phase, and unparseable tokens sorting last.
func TestComparePhaseOrder(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"2", "2.1", -1},
		{"2.1", "2.1.1", -1},
		{"2.1.1", "2.2", -1},
		{"2.2", "3", -1},
		{"3", "3A", -1},
		{"3A", "4", -1},
		{"2", "3", -1},
		{"2.1", "2", 1},
		{"4", "3A", 1},
		{"3.2", "3.10", -1},
		{"02", "2", 0},
		{"03", "3", 0},
		{"02.1", "2.1", 0},
		{"02.10", "2.10", 0},
		{"icebox", "3", 1},
		{"3", "icebox", -1},
		{"alpha", "beta", -1},
	}
	for _, tt := range tests {
		if got := Compare(tt.a, tt.b); got != tt.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
		if got := Compare(tt.b, tt.a); got != -tt.want {
			t.Errorf("Compare(%q, %q) = %d, want %d (antisymmetry)", tt.b, tt.a, got, -tt.want)
		}
	}
}

// TestSortPhasesCanonicalOrder proves the inventory order the envelope publishes
// is total and deterministic, with a decimal phase landing between its
// neighbours and an unparseable token landing last.
func TestSortPhasesCanonicalOrder(t *testing.T) {
	phases := []Phase{
		{ID: "4"},
		{ID: "icebox"},
		{ID: "2.1"},
		{ID: "3"},
		{ID: "2"},
		{ID: "2.1.1"},
	}
	SortPhases(phases)

	want := []string{"2", "2.1", "2.1.1", "3", "4", "icebox"}
	for i, id := range want {
		if phases[i].ID != id {
			t.Fatalf("phases[%d].ID = %q, want %q (full order: %v)", i, phases[i].ID, id, phaseIDs(phases))
		}
	}
}

// TestParsePhaseToken covers the pinned grammar, including the project-code
// prefix and the parenthesised tag.
func TestParsePhaseToken(t *testing.T) {
	tests := []struct {
		in     string
		want   PhaseToken
		wantOK bool
	}{
		{"3", PhaseToken{Int: 3}, true},
		{"03", PhaseToken{Int: 3}, true},
		{"3A", PhaseToken{Int: 3, Letter: "A"}, true},
		{"3a", PhaseToken{Int: 3, Letter: "A"}, true},
		{"2.1", PhaseToken{Int: 2, Decimals: []int{1}}, true},
		{"2.1.1", PhaseToken{Int: 2, Decimals: []int{1, 1}}, true},
		{"CK-01", PhaseToken{Int: 1}, true},
		{"3 (INSERTED)", PhaseToken{Int: 3}, true},
		{"icebox", PhaseToken{}, false},
	}
	for _, tt := range tests {
		got, ok := ParsePhaseToken(tt.in)
		if ok != tt.wantOK {
			t.Errorf("ParsePhaseToken(%q) ok = %v, want %v", tt.in, ok, tt.wantOK)
			continue
		}
		if !ok {
			continue
		}
		if got.Int != tt.want.Int || got.Letter != tt.want.Letter || len(got.Decimals) != len(tt.want.Decimals) {
			t.Errorf("ParsePhaseToken(%q) = %+v, want %+v", tt.in, got, tt.want)
			continue
		}
		for i := range got.Decimals {
			if got.Decimals[i] != tt.want.Decimals[i] {
				t.Errorf("ParsePhaseToken(%q) decimals = %v, want %v", tt.in, got.Decimals, tt.want.Decimals)
				break
			}
		}
	}
}

func phaseIDs(phases []Phase) []string {
	out := make([]string, 0, len(phases))
	for _, p := range phases {
		out = append(out, p.ID)
	}
	return out
}
