package gsd

import (
	"path/filepath"
	"strings"
	"testing"
)

// decodeFixtureVerification writes one phase directory holding one verification
// artifact and decodes it, the same one-file-in/one-artifact-out shape the
// other decode tests use.
func decodeFixtureVerification(t *testing.T, doc string) (Verification, []Problem) {
	t.Helper()
	dir := writePhaseDir(t, "01-fixture", map[string]string{"01-VERIFICATION.md": doc})
	verification, problems := decodeVerification(filepath.Join(dir, "01-VERIFICATION.md"))
	return verification, problems
}

// verificationDoc renders a minimal verification artifact carrying the given
// extra frontmatter lines and body.
func verificationDoc(extra, body string) string {
	return "---\nphase: \"01\"\n" + extra + "---\n\n# Verification Report\n\n" + body + "\n"
}

// TestVerificationFrontmatterDecode pins the raw-preserving frontmatter decode
// and the additive score derivation: the published score text is never
// re-serialised, an N/M kernel yields the integer pair beside it, and a
// free-text score yields neither integers nor a problem — the survey found
// score is free text by nature (RESEARCH V2). The status is classified beside
// its raw value: a member of the known set is `known` and costs nothing, and
// the older vintages' `verified` is `unknown` with exactly one low-severity
// problem.
func TestVerificationFrontmatterDecode(t *testing.T) {
	cases := []struct {
		name      string
		fm        string
		status    string
		statusCls string
		score     string
		wantNum   *int
		wantDen   *int
		problems  int
	}{
		{
			name:      "the dominant kernel",
			fm:        "status: passed\nscore: 12/12 must-haves verified\n",
			status:    "passed",
			statusCls: classKnown,
			score:     "12/12 must-haves verified",
			wantNum:   intPtr(12),
			wantDen:   intPtr(12),
		},
		{
			name:      "a bare fraction",
			fm:        "status: passed\nscore: 20/20\n",
			status:    "passed",
			statusCls: classKnown,
			score:     "20/20",
			wantNum:   intPtr(20),
			wantDen:   intPtr(20),
		},
		{
			name:      "an older vintage's status is kept raw and flagged",
			fm:        "status: verified\nscore: 5/5\n",
			status:    "verified",
			statusCls: classUnknown,
			score:     "5/5",
			wantNum:   intPtr(5),
			wantDen:   intPtr(5),
			problems:  1,
		},
		{
			name:      "a prose score whose fraction does not lead",
			fm:        "status: passed\nscore: administrative closure; 8/8 child evidence phases reviewed\n",
			status:    "passed",
			statusCls: classKnown,
			score:     "administrative closure; 8/8 child evidence phases reviewed",
		},
		{
			name:      "a quoted non-fraction score keeps its quote-free content",
			fm:        "status: passed\nscore: \"failed/superseded\"\n",
			status:    "passed",
			statusCls: classKnown,
			score:     "failed/superseded",
		},
		{
			name:      "an absent score is free text too",
			fm:        "status: passed\nscore: not scored yet\n",
			status:    "passed",
			statusCls: classKnown,
			score:     "not scored yet",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verification, problems := decodeFixtureVerification(t, verificationDoc(tc.fm, ""))
			if verification.Status != tc.status {
				t.Errorf("Status = %q, want %q", verification.Status, tc.status)
			}
			if verification.Score != tc.score {
				t.Errorf("Score = %q, want the raw text %q", verification.Score, tc.score)
			}
			if tc.wantNum == nil {
				if verification.ScoreNum != nil || verification.ScoreDen != nil {
					t.Errorf("ScoreNum/ScoreDen = %v/%v, want nil/nil for a non-fraction score",
						verification.ScoreNum, verification.ScoreDen)
				}
			} else {
				if verification.ScoreNum == nil || *verification.ScoreNum != *tc.wantNum {
					t.Errorf("ScoreNum = %v, want %d", verification.ScoreNum, *tc.wantNum)
				}
				if verification.ScoreDen == nil || *verification.ScoreDen != *tc.wantDen {
					t.Errorf("ScoreDen = %v, want %d", verification.ScoreDen, *tc.wantDen)
				}
			}
			if verification.StatusClass != tc.statusCls {
				t.Errorf("StatusClass = %q, want %q", verification.StatusClass, tc.statusCls)
			}
			if len(problems) != tc.problems {
				t.Errorf("problems = %v, want %d", problems, tc.problems)
			}
			for _, p := range problems {
				if p.Kind != KindVocabulary || p.Severity != SeverityLow {
					t.Errorf("problem %+v, want a low-severity vocabulary problem", p)
				}
			}
		})
	}
}

// TestTruthTableColumnCountIndependent pins Pitfall 9: the table is decoded key
// anchored, never by column count. The current four-column form and the older
// five-column form resolve through the same path, and a row that does not fit
// its header produces no row and no problem.
func TestTruthTableColumnCountIndependent(t *testing.T) {
	fourCol := "### Observable Truths\n\n" +
		"| # | Truth | Status | Evidence |\n" +
		"| --- | --- | --- | --- |\n" +
		"| 1 | the log window is bounded | ✓ VERIFIED | re-run live |\n"
	fiveCol := "### Observable Truths\n\n" +
		"| # | Observable Truth | Verdict | Evidence | Notes |\n" +
		"| --- | --- | --- | --- | --- |\n" +
		"| 1 | the guard renders below 24x4 | PASSED (override) | goldens | older vintage |\n"
	shortRow := "### Observable Truths\n\n" +
		"| # | Truth | Status | Evidence |\n" +
		"| --- | --- | --- | --- |\n" +
		"| 1 | a row that does not fit its header |\n"

	cases := []struct {
		name    string
		body    string
		want    int
		verdict string
	}{
		{"four columns", fourCol, 1, "✓ VERIFIED"},
		{"five columns", fiveCol, 1, "PASSED (override)"},
		{"a short row produces no row", shortRow, 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verification, problems := decodeFixtureVerification(t, verificationDoc("status: passed\n", tc.body))
			if len(verification.Truths) != tc.want {
				t.Fatalf("Truths = %+v, want %d", verification.Truths, tc.want)
			}
			if len(problems) != 0 {
				t.Errorf("problems = %v, want none: a row that does not fit its header is skipped silently", problems)
			}
			if tc.want == 0 {
				return
			}
			if got := verification.Truths[0].Verdict; got != tc.verdict {
				t.Errorf("Verdict = %q, want the raw cell %q", got, tc.verdict)
			}
		})
	}
}

// TestCompoundVerdictKeepsRawText pins the precision contract on the verdict
// cell and the truth text: the cell is stored exactly as written — a compound
// verdict keeps its full raw text — and legal HTML characters in a truth cell
// survive the parse untouched.
func TestCompoundVerdictKeepsRawText(t *testing.T) {
	body := "### Observable Truths\n\n" +
		"| # | Truth | Status | Evidence |\n" +
		"| --- | --- | --- | --- |\n" +
		"| 1 | the compound verdict is preserved | VERIFIED (code) / ? (runtime) | two halves |\n" +
		"| 2 | `W<24 & H>=4` renders only the guard | ✓ VERIFIED | goldens |\n"

	verification, problems := decodeFixtureVerification(t, verificationDoc("status: passed\n", body))
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	if len(verification.Truths) != 2 {
		t.Fatalf("Truths = %+v, want 2", verification.Truths)
	}
	const compound = "VERIFIED (code) / ? (runtime)"
	if got := verification.Truths[0].Verdict; got != compound {
		t.Errorf("Verdict = %q, want %q stored verbatim", got, compound)
	}
	if got := verification.Truths[1].Text; !strings.Contains(got, "W<24 & H>=4") {
		t.Errorf("Text = %q, want the legal HTML characters preserved", got)
	}
}

// TestTruthTableIsFoundByHeaderNotPosition pins the header, not the position,
// as the table's identity: a two-column `File | Nature` table above the real
// four-column truth table contributes no row, no verdict and no problem, which
// is what a scan that adopted the first `|`-line would silently violate.
func TestTruthTableIsFoundByHeaderNotPosition(t *testing.T) {
	body := "### Re-verification Coverage\n\n" +
		"| File | Nature |\n" +
		"| --- | --- |\n" +
		"| `.planning/phases/01/01-VALIDATION.md` | +12 lines of re-audit |\n" +
		"\n" +
		"### Observable Truths\n\n" +
		"| # | Truth | Status | Evidence |\n" +
		"| --- | --- | --- | --- |\n" +
		"| 1 | the real truth is the only row | ✓ VERIFIED | evidence |\n"

	verification, problems := decodeFixtureVerification(t, verificationDoc("status: passed\n", body))
	if len(problems) != 0 {
		t.Errorf("problems = %v, want none: the leading table is not damage", problems)
	}
	if len(verification.Truths) != 1 {
		t.Fatalf("Truths = %+v, want exactly the one truth-table row", verification.Truths)
	}
	if got := verification.Truths[0].Text; got != "the real truth is the only row" {
		t.Errorf("Text = %q, want the truth row, not a prose cell from the table above", got)
	}
	if got := verification.Truths[0].Verdict; got != "✓ VERIFIED" {
		t.Errorf("Verdict = %q, want the truth row's verdict", got)
	}
}

// TestTruthListAndTableDisagree pins the two inputs as independent: a list
// longer than the table keeps every entry, the surplus carries an empty verdict
// no source ever wrote, and the disagreement is never a problem.
func TestTruthListAndTableDisagree(t *testing.T) {
	body := "### Observable Truths\n\n" +
		"- First truth from the list\n" +
		"- Second truth from the list\n" +
		"- Third truth the table does not carry\n" +
		"- Fourth truth the table does not carry\n" +
		"\n" +
		"| # | Truth | Status |\n" +
		"| --- | --- | --- |\n" +
		"| 1 | First truth from the list | ✓ VERIFIED |\n" +
		"| 2 | Second truth from the list | ✓ VERIFIED |\n"

	verification, problems := decodeFixtureVerification(t, verificationDoc("status: passed\n", body))
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none: the two sources disagreeing in length is not damage", problems)
	}
	if len(verification.Truths) != 4 {
		t.Fatalf("Truths = %+v, want all four list entries", verification.Truths)
	}
	for i, want := range []string{
		"First truth from the list",
		"Second truth from the list",
		"Third truth the table does not carry",
		"Fourth truth the table does not carry",
	} {
		if got := verification.Truths[i].Text; got != want {
			t.Errorf("Truths[%d].Text = %q, want %q", i, got, want)
		}
	}
	if got := verification.Truths[0].Verdict; got != "✓ VERIFIED" {
		t.Errorf("Truths[0].Verdict = %q, want the table row's verdict at the same ordinal", got)
	}
	for _, i := range []int{2, 3} {
		if got := verification.Truths[i].Verdict; got != "" {
			t.Errorf("Truths[%d].Verdict = %q, want empty: a surplus entry is never given an invented verdict", i, got)
		}
	}
}

// intPtr is the one-line helper the score assertions need.
func intPtr(n int) *int { return &n }
