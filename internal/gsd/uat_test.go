package gsd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// uatDoc renders a minimal UAT artifact carrying the given frontmatter lines
// and body.
func uatDoc(extra, body string) string {
	return "---\nphase: \"01\"\n" + extra + "---\n\n# UAT\n\n" + body + "\n"
}

// decodeFixtureUAT writes one file into a phase directory and decodes it.
func decodeFixtureUAT(t *testing.T, name, doc string) (UAT, []Problem) {
	t.Helper()
	dir := writePhaseDir(t, "01-fixture", map[string]string{name: doc})
	uat, problems := decodeUAT(filepath.Join(dir, name))
	return uat, problems
}

// TestUATFileFamilyRanking pins the filename family's order and its refusals:
// `UAT` before `HUMAN-UAT` before the numbered variants, case-insensitive, and
// a derivative `POST-UAT` name is never a candidate.
func TestUATFileFamilyRanking(t *testing.T) {
	const prefix = "01"
	if got := uatFileRank("01-UAT.md", prefix); got != uatRankPlain {
		t.Errorf("01-UAT.md rank = %d, want %d", got, uatRankPlain)
	}
	if got := uatFileRank("01-HUMAN-UAT.md", prefix); got != uatRankHuman {
		t.Errorf("01-HUMAN-UAT.md rank = %d, want %d", got, uatRankHuman)
	}
	plain, human, numbered := uatFileRank("01-UAT.md", prefix), uatFileRank("01-HUMAN-UAT.md", prefix), uatFileRank("01-UAT-r2.md", prefix)
	if !(plain < human && human < numbered) {
		t.Errorf("ranks = %d/%d/%d, want UAT < HUMAN-UAT < numbered", plain, human, numbered)
	}
	if got, want := uatFileRank("01-HUMAN-UAT-2.md", prefix), uatFileRank("01-UAT-r3.md", prefix); !(got > human) || got == uatNoCandidate || want == uatNoCandidate {
		t.Errorf("numbered variants = %d/%d, want both candidates and both after HUMAN-UAT", got, want)
	}
	if got := uatFileRank("01-HUMAN-UAT-r2.md", prefix); got < uatFileRank("01-HUMAN-UAT.md", prefix) {
		t.Errorf("01-HUMAN-UAT-r2.md rank = %d, want after the unnumbered form", got)
	}
	for _, name := range []string{
		"01-POST-UAT.md",
		"01-POST-UAT-PLAN.md",
		"01-UAT-PLAN.md",
		"01-uat-notes.txt",
		"02-UAT.md",
		"UAT.md",
		"01-PLAN.md",
	} {
		if got := uatFileRank(name, prefix); got != uatNoCandidate {
			t.Errorf("%s rank = %d, want no candidate", name, got)
		}
	}
	for _, name := range []string{"01-uat.md", "01-UAT.MD", "01-HUMAN-UAT.md"} {
		if got := uatFileRank(name, prefix); got == uatNoCandidate {
			t.Errorf("%s is not a candidate, want one: the match is case-insensitive", name)
		}
	}
}

// TestUATFileFamilyLookup pins the lookup the rank function feeds: the best
// candidate is what a phase directory yields, numbered variants never outrank
// an unnumbered form, a derivative file is never returned, and the walk never
// descends into a `quick/` or `debug/` subtree.
func TestUATFileFamilyLookup(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{
			name:  "UAT outranks its HUMAN form",
			files: map[string]string{"01-UAT.md": "a", "01-HUMAN-UAT.md": "b"},
			want:  "01-UAT.md",
		},
		{
			name:  "HUMAN-UAT outranks a numbered UAT",
			files: map[string]string{"01-HUMAN-UAT.md": "a", "01-UAT-r2.md": "b"},
			want:  "01-HUMAN-UAT.md",
		},
		{
			name:  "the unnumbered form outranks its own variant",
			files: map[string]string{"01-UAT.md": "a", "01-UAT-r2.md": "b"},
			want:  "01-UAT.md",
		},
		{
			name:  "only the HUMAN form exists",
			files: map[string]string{"01-HUMAN-UAT.md": "a"},
			want:  "01-HUMAN-UAT.md",
		},
		{
			name:  "a POST-UAT file is never returned",
			files: map[string]string{"01-POST-UAT-PLAN.md": "a"},
			want:  "",
		},
		{
			name:  "an upper-case stem is accepted",
			files: map[string]string{"01-uat.md": "a"},
			want:  "01-uat.md",
		},
		{
			name:  "a derived UAT plan is not a UAT",
			files: map[string]string{"01-UAT-PLAN.md": "a", "01-PLAN.md": "b"},
			want:  "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := writePhaseDir(t, "01-fixture", tc.files)
			got, _ := findUAT(dir, "01")
			if tc.want == "" {
				if got != "" {
					t.Errorf("findUAT = %q, want no candidate", got)
				}
				return
			}
			if filepath.Base(got) != tc.want {
				t.Errorf("findUAT = %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("the quick and debug trees are never searched", func(t *testing.T) {
		dir := writePhaseDir(t, "01-fixture", map[string]string{
			"quick/01-UAT.md": "a",
			"debug/01-UAT.md": "b",
		})
		if got, _ := findUAT(dir, "01"); got != "" {
			t.Errorf("findUAT = %q, want \"\": the walk is one level deep", got)
		}
	})
}

// TestUATItemDecode pins the raw-preserving item decode: every result value is
// stored exactly as written, the bracket form and the sentence form included,
// and each item carries its name and expected behaviour.
func TestUATItemDecode(t *testing.T) {
	body := "## Tests\n\n" +
		"| # | Test | Expected | Result | Notes |\n" +
		"| --- | --- | --- | --- | --- |\n" +
		"| 1 | osc52 yank | The clipboard receives the full hash | pass | |\n" +
		"| 2 | pane readability | The log stays readable at 24x4 | issue | severity: minor |\n" +
		"| 3 | filter marker | The marker clears on Esc | [pending] | |\n" +
		"| 4 | retest after the fix | The same walkthrough now passes | pass (retest) | |\n"

	uat, problems := decodeFixtureUAT(t, "01-UAT.md", uatDoc("status: complete\n", body))
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if len(uat.Items) != 4 {
		t.Fatalf("Items = %+v, want 4", uat.Items)
	}
	wantResults := []string{"pass", "issue", "[pending]", "pass (retest)"}
	for i, want := range wantResults {
		if got := uat.Items[i].Result; got != want {
			t.Errorf("Items[%d].Result = %q, want the raw text %q", i, got, want)
		}
	}
	if got := uat.Items[0].Name; got != "osc52 yank" {
		t.Errorf("Items[0].Name = %q, want the test column's text", got)
	}
	if got := uat.Items[1].Expected; got != "The log stays readable at 24x4" {
		t.Errorf("Items[1].Expected = %q, want the expected column's text", got)
	}
	if got := uat.Items[1].Notes; got != "severity: minor" {
		t.Errorf("Items[1].Notes = %q, want the notes column's text", got)
	}
	// Every result in this document is a known head once the head rule runs, the
	// bracket form included: `[pending]` and `pass (retest)` resolve to `pending`
	// and `pass` without the raw cell being touched.
	for i := range uat.Items {
		if uat.Items[i].ResultClass != classKnown {
			t.Errorf("Items[%d].ResultClass = %q, want %q for result %q",
				i, uat.Items[i].ResultClass, classKnown, uat.Items[i].Result)
		}
	}
}

// TestUATHeadingBlockDecode pins the template's own item shape — the one this
// repository's UAT artifacts carry — as a second input beside the table: a
// `### N. Name` block with its `expected:` and `result:` fields, section
// headings that are not items, and a documentation heading that carries
// neither field.
func TestUATHeadingBlockDecode(t *testing.T) {
	body := "## Tests\n\n" +
		"### 1. The text mirror reads like lg1\n" +
		"expected: Run `efx-next log` in a real pane and compare it with your alias.\n" +
		"result: pass\n" +
		"coverage_id: D6\n" +
		"\n" +
		"### 2. TTY live repaint quality\n" +
		"expected: Commit, branch and delete in another pane; each change repaints once.\n" +
		"result: pass\n" +
		"reported: \"no flicker observed\"\n" +
		"\n" +
		"### 3. Watcher death is loud\n" +
		"expected: A dead follower leaves a diagnostic on stderr.\n" +
		"result: [pending]\n" +
		"\n" +
		"### Notes on the harness\n" +
		"The harness itself is documented here, with no result field at all.\n" +
		"\n" +
		"## Summary\n\n" +
		"total: 3\n" +
		"passed: 2\n" +
		"blocked: 0\n"

	uat, problems := decodeFixtureUAT(t, "01-UAT.md", uatDoc("status: complete\n", body))
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if len(uat.Items) != 3 {
		t.Fatalf("Items = %+v, want the three test blocks and not the prose heading", uat.Items)
	}
	if got := uat.Items[0].Name; got != "The text mirror reads like lg1" {
		t.Errorf("Items[0].Name = %q, want the ordinal stripped from the heading", got)
	}
	if got := uat.Items[0].Result; got != "pass" {
		t.Errorf("Items[0].Result = %q, want pass", got)
	}
	if !strings.HasPrefix(uat.Items[0].Expected, "Run `efx-next log` in a real pane") {
		t.Errorf("Items[0].Expected = %q, want the expected field's text", uat.Items[0].Expected)
	}
	if got := uat.Items[1].Notes; got != "no flicker observed" {
		t.Errorf("Items[1].Notes = %q, want the reported field's text", got)
	}
	if got := uat.Items[2].Result; got != "[pending]" {
		t.Errorf("Items[2].Result = %q, want the bracket form preserved", got)
	}
}

// TestUATNonTableYieldsNoItems pins absence as a state: a UAT written as prose
// still yields its frontmatter status, no items and no problem.
func TestUATNonTableYieldsNoItems(t *testing.T) {
	body := "## Notes\n\n" +
		"We will test this by hand when the second pane is available.\n" +
		"No results have been recorded yet, and none is owed.\n"

	uat, problems := decodeFixtureUAT(t, "01-UAT.md", uatDoc("status: testing\n", body))
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none: prose is not damage", problems)
	}
	if uat.Status != "testing" {
		t.Errorf("Status = %q, want the frontmatter status read", uat.Status)
	}
	if uat.Items == nil {
		t.Error("Items is nil, want an empty non-nil list so it marshals as []")
	}
	if len(uat.Items) != 0 {
		t.Errorf("Items = %+v, want none", uat.Items)
	}
}

// TestUATStatusUnion pins the frontmatter status as raw data: the template's
// values and an older vintage's one all round-trip exactly as written, and the
// classification beside them distinguishes a member of the known set from a
// value the corpus writes but the template does not declare.
func TestUATStatusUnion(t *testing.T) {
	cases := []struct {
		status    string
		wantClass string
		problems  int
	}{
		{"testing", classKnown, 0},
		{"partial", classKnown, 0},
		{"complete", classKnown, 0},
		{"diagnosed", classKnown, 0},
		{"resolved", classUnknown, 1},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			uat, problems := decodeFixtureUAT(t, "01-UAT.md", uatDoc("status: "+tc.status+"\n", ""))
			if uat.Status != tc.status {
				t.Errorf("Status = %q, want %q", uat.Status, tc.status)
			}
			if uat.StatusClass != tc.wantClass {
				t.Errorf("StatusClass = %q, want %q", uat.StatusClass, tc.wantClass)
			}
			if len(problems) != tc.problems {
				t.Fatalf("problems = %v, want %d", problems, tc.problems)
			}
			for _, p := range problems {
				if p.Kind != KindVocabulary || p.Severity != SeverityLow {
					t.Errorf("problem %+v, want a low-severity vocabulary problem", p)
				}
			}
		})
	}
}

// TestFindUATNeverOpensATreeEntry guards the traversal's depth: a directory
// whose only candidate name is a directory is not a UAT, and nothing below the
// phase directory is reached.
func TestFindUATNeverOpensATreeEntry(t *testing.T) {
	dir := writePhaseDir(t, "01-fixture", map[string]string{"01-UAT.md": "a"})
	if err := os.MkdirAll(filepath.Join(dir, "quick"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if got, _ := findUAT(dir, "01"); filepath.Base(got) != "01-UAT.md" {
		t.Errorf("findUAT = %q, want the phase directory's own file", got)
	}
}
