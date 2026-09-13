package log

import (
	"reflect"
	"strings"
	"testing"
)

// testToken mirrors the shape internal/git.NewToken produces: 16 lowercase hex
// characters, fresh per run.
const testToken = "9f1c2ab34d5e6f70"

// commitLine builds one extraction line exactly the way internal/git/format.go's
// tformat: emits it: graph prefix, sentinel token, then the nine
// fieldSep-separated fields.
func commitLine(prefix string, fields [9]string) string {
	return prefix + testToken + strings.Join(fields[:], fieldSep)
}

// defaultFields returns the nine fields of an ordinary decorated commit. Callers
// overwrite the field under test.
func defaultFields() [9]string {
	return [9]string{
		"3f2a1b4c5d6e7f8091a2b3c4d5e6f708192a3b4c",
		"3f2a1b4",
		"", // %P: empty for a root commit
		"", // %D: empty is the majority case under --all
		"initial commit",
		"Example Author",
		"author@example.com",
		"2026-09-12T10:00:00+02:00",
		"2026-09-12T10:00:00+02:00",
	}
}

func TestSplitLine(t *testing.T) {
	t.Run("splits at the injected token", func(t *testing.T) {
		fields := defaultFields()
		line := commitLine("*   ", fields)
		prefix, body, isCommit := SplitLine(line, testToken)
		if !isCommit {
			t.Fatal("a token-carrying line was not identified as a commit")
		}
		if prefix != "*   " {
			t.Errorf("prefix = %q, want %q", prefix, "*   ")
		}
		if want := strings.Join(fields[:], fieldSep); body != want {
			t.Errorf("body = %q, want %q", body, want)
		}
	})

	t.Run("a subject containing the token does not move the split", func(t *testing.T) {
		// The regression guard for the first-occurrence rule: the token is
		// emitted before any user-controlled field, so the split must land at
		// the injected position even when the subject literally contains it.
		fields := defaultFields()
		fields[4] = "subject that contains " + testToken + " literally"
		line := "* " + testToken + strings.Join(fields[:], fieldSep)

		prefix, body, isCommit := SplitLine(line, testToken)
		if !isCommit {
			t.Fatal("the line was not identified as a commit")
		}
		if prefix != "* " {
			t.Errorf("prefix = %q, want %q (the split must land at the injected token)", prefix, "* ")
		}
		if want := strings.Join(fields[:], fieldSep); body != want {
			t.Errorf("body = %q, want %q", body, want)
		}
		if !strings.Contains(body, testToken) {
			t.Error("the hostile subject's own token was lost from the body")
		}

		win := ParseWindow([]string{line}, testToken)
		if len(win.Commits) != 1 {
			t.Fatalf("ParseWindow returned %d commits, want 1", len(win.Commits))
		}
		if got := win.Commits[0].Subject; got != fields[4] {
			t.Errorf("subject = %q, want %q", got, fields[4])
		}
	})

	t.Run("a token-less line is a raccord and keeps its prefix", func(t *testing.T) {
		for _, line := range []string{"|\\  ", "|/  ", "| | "} {
			prefix, body, isCommit := SplitLine(line, testToken)
			if isCommit {
				t.Errorf("token-less line %q was identified as a commit", line)
			}
			if prefix != line {
				t.Errorf("prefix = %q, want the line unchanged (%q)", prefix, line)
			}
			if body != "" {
				t.Errorf("body = %q, want empty", body)
			}
		}
	})
}

func TestParseWindowRaccords(t *testing.T) {
	a := defaultFields()
	a[4] = "first"
	b := defaultFields()
	b[4] = "second"

	lines := []string{
		"|/  ", // leading raccord with no open commit: discarded
		commitLine("*   ", a),
		"|\\  ",
		"| | ",
		commitLine("| * ", b),
		"|/  ",
	}
	win := ParseWindow(lines, testToken)
	if len(win.Commits) != 2 {
		t.Fatalf("ParseWindow returned %d commits, want 2", len(win.Commits))
	}
	if got := win.Commits[0].Raccord; !reflect.DeepEqual(got, []string{"|\\  ", "| | "}) {
		t.Errorf("first commit's raccords = %q, want both continuation lines in order", got)
	}
	if got := win.Commits[1].Raccord; !reflect.DeepEqual(got, []string{"|/  "}) {
		t.Errorf("second commit's raccords = %q, want one continuation line", got)
	}
	// The discarded leading raccord must not have been attributed to anything.
	for i, c := range win.Commits {
		for _, r := range c.Raccord {
			if r == "|/  " && i == 0 {
				t.Error("the leading raccord was attached to the first commit")
			}
		}
	}
}

func TestParseWindowParents(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []string
	}{
		{"root commit decodes to an empty slice", "", []string{}},
		{"one parent", "3f2a1b4c5d6e7f8091a2b3c4d5e6f708192a3b4c", []string{"3f2a1b4c5d6e7f8091a2b3c4d5e6f708192a3b4c"}},
		{"merge parents", "aaaa bbbb", []string{"aaaa", "bbbb"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fields := defaultFields()
			fields[2] = tc.raw
			win := ParseWindow([]string{commitLine("* ", fields)}, testToken)
			if len(win.Commits) != 1 {
				t.Fatalf("ParseWindow returned %d commits, want 1", len(win.Commits))
			}
			got := win.Commits[0].Parents
			if got == nil {
				t.Fatal("Parents is nil; it must be an empty non-nil slice so JSON carries []")
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Parents(%q) = %q, want %q", tc.raw, got, tc.want)
			}
			if len(got) == 1 && got[0] == "" {
				t.Error("Parents decoded to [\"\"]; the empty %P must decode to an empty slice")
			}
		})
	}
}

func TestParseWindowRefsShapes(t *testing.T) {
	cases := []struct {
		name       string
		decoration string
		want       []string
	}{
		// The empty decoration is the majority case in a real --all listing,
		// and strings.Split("", ", ") is [""] — a naive decode would publish
		// refs: [""] for every undecorated commit.
		{"empty decoration decodes to an empty slice", "", []string{}},
		{"branch decoration", "HEAD -> main", []string{"HEAD -> main"}},
		{"bare detached HEAD", "HEAD", []string{"HEAD"}},
		{"tag decoration", "tag: v1.0.0", []string{"tag: v1.0.0"}},
		{
			"combination",
			"HEAD -> main, tag: v1.0.0, topic-two",
			[]string{"HEAD -> main", "tag: v1.0.0", "topic-two"},
		},
		{
			"hostile ref names remain inert",
			"HEAD -> main, semi;colon, $(whoami)",
			[]string{"HEAD -> main", "semi;colon", "$(whoami)"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fields := defaultFields()
			fields[3] = tc.decoration
			win := ParseWindow([]string{commitLine("* ", fields)}, testToken)
			if len(win.Commits) != 1 {
				t.Fatalf("ParseWindow returned %d commits, want 1", len(win.Commits))
			}
			got := win.Commits[0].Refs
			if got == nil {
				t.Fatal("Refs is nil; it must be an empty non-nil slice so JSON carries []")
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Refs(%q) = %q, want %q", tc.decoration, got, tc.want)
			}
			for _, ref := range got {
				if ref == "" {
					t.Error("Refs contains the empty string")
				}
				assertInert(t, tc.name, ref)
			}
		})
	}
}

// TestParseWindowSanitizesAtTheBoundary is the parse-boundary proof: the model
// field itself is inert, not only the rendered line. Both presenters (and the
// future TUI) inherit the guarantee from here.
func TestParseWindowSanitizesAtTheBoundary(t *testing.T) {
	hostileSubject := "evil \x1b[31mRED\x1b[0m \x1b]0;title\x07 * | \\ / _\ttab\x7f"
	hostileAuthor := "Eve \x1b]52;c;cGF5bG9hZA==\x07"

	fields := defaultFields()
	fields[4] = hostileSubject
	fields[5] = hostileAuthor

	win := ParseWindow([]string{commitLine("* ", fields)}, testToken)
	if len(win.Commits) != 1 {
		t.Fatalf("ParseWindow returned %d commits, want 1", len(win.Commits))
	}
	c := win.Commits[0]
	assertInert(t, "subject", c.Subject)
	assertInert(t, "author name", c.AuthorName)
	assertInert(t, "graph prefix", c.GraphPrefix)
	if strings.ContainsRune(c.Subject, 0x1b) {
		t.Error("the model subject still carries ESC")
	}
	if !strings.Contains(c.Subject, "[31m") {
		// The allowlist is not sequence-aware: it drops the ESC and keeps the
		// inert remainder as visible text, which is the intended behaviour.
		t.Errorf("subject = %q, want the escape's inert remainder preserved", c.Subject)
	}
	if c.Subject == hostileSubject {
		t.Error("the subject entered the model unsanitized")
	}
}

// TestParseWindowGraphPrefixAlphabet asserts the cheap parser sanity check:
// every prefix a parsed commit carries is drawn only from git's fixed graph
// alphabet, so a token-adjacent untrusted string can never be rendered as
// graph.
func TestParseWindowGraphPrefixAlphabet(t *testing.T) {
	a := defaultFields()
	b := defaultFields()
	b[4] = "second"
	// A hostile prefix: a subject's text ended up where the graph would be.
	hostile := defaultFields()
	hostile[4] = "third"

	lines := []string{
		"|/  ",
		commitLine("*   ", a),
		commitLine("| * ", b),
		commitLine("evil ", hostile), // not from the graph alphabet
	}
	win := ParseWindow(lines, testToken)
	if len(win.Commits) != 3 {
		t.Fatalf("ParseWindow returned %d commits, want 3", len(win.Commits))
	}
	for i, c := range win.Commits {
		for _, r := range c.GraphPrefix {
			if !strings.ContainsRune(graphAlphabet, r) {
				t.Errorf("commit %d: graph prefix %q contains %q, outside the fixed alphabet", i, c.GraphPrefix, r)
			}
		}
	}
	if got := win.Commits[2].GraphPrefix; got != "" {
		t.Errorf("a non-alphabet prefix was kept as graph: %q", got)
	}
	if got := win.Commits[2].Subject; got != "third" {
		t.Errorf("the commit's data was lost when its prefix was rejected: subject = %q", got)
	}
}

// TestParseWindowSubjectContainingFieldSep covers the surplus-field path: the
// subject is the only free-form field in the middle of the row, so a subject
// carrying the field separator must not misalign the fields that follow it.
func TestParseWindowSubjectContainingFieldSep(t *testing.T) {
	fields := defaultFields()
	fields[4] = "before" + fieldSep + "after"
	fields[5] = "Real Author"
	line := commitLine("* ", fields)

	win := ParseWindow([]string{line}, testToken)
	if len(win.Commits) != 1 {
		t.Fatalf("ParseWindow returned %d commits, want 1", len(win.Commits))
	}
	c := win.Commits[0]
	if c.AuthorName != "Real Author" {
		t.Errorf("author name = %q, want %q (fields after the subject were misaligned)", c.AuthorName, "Real Author")
	}
	assertInert(t, "subject with field separator", c.Subject)
	if c.AuthorEmail != "author@example.com" {
		t.Errorf("author email = %q, want %q", c.AuthorEmail, "author@example.com")
	}
}

// TestParseWindowDropsMalformedRows pins the "nine fields or nothing" rule: a
// row our own format did not produce is dropped rather than rendered.
func TestParseWindowDropsMalformedRows(t *testing.T) {
	line := "* " + testToken + "only-two" + fieldSep + "fields"
	win := ParseWindow([]string{line}, testToken)
	if len(win.Commits) != 0 {
		t.Fatalf("a malformed row produced %d commits, want 0", len(win.Commits))
	}
}

// TestGraphPrefixWideOctopus pins the widened drawing alphabet: git's --graph
// renderer draws `-` and `.` lanes on wide octopus rows, and a prefix rejected
// by the validator is discarded to "" — which silently shortens the pinned
// gutter and breaks its constant-width contract.
func TestGraphPrefixWideOctopus(t *testing.T) {
	fields := defaultFields()
	fields[4] = "merge topic, second and third"

	cases := []struct {
		name   string
		prefix string
	}{
		{"a row drawing a dash lane", "*---.  "},
		{"a row drawing dot lanes", "*.-.   "},
		{"a wide row mixing every drawing rune", "|\\ .-  "},
		{"a lone dash and dot", "-. "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			win := ParseWindow([]string{commitLine(tc.prefix, fields)}, testToken)
			if len(win.Commits) != 1 {
				t.Fatalf("ParseWindow returned %d commits, want 1", len(win.Commits))
			}
			if got := win.Commits[0].GraphPrefix; got != tc.prefix {
				t.Errorf("GraphPrefix = %q, want %q verbatim: a discarded prefix shortens the pinned gutter", got, tc.prefix)
			}
		})
	}

	// The assertion still fails closed: text outside the drawing alphabet is
	// never rendered as if it were graph.
	control := defaultFields()
	control[4] = "third"
	win := ParseWindow([]string{commitLine("wide ", control)}, testToken)
	if len(win.Commits) != 1 {
		t.Fatalf("ParseWindow returned %d commits, want 1", len(win.Commits))
	}
	if got := win.Commits[0].GraphPrefix; got != "" {
		t.Errorf("a non-alphabet prefix was kept as graph: %q", got)
	}
	if got := win.Commits[0].Subject; got != "third" {
		t.Errorf("the commit's data was lost when its prefix was rejected: subject = %q", got)
	}
}

// TestParseWindowSubjectFieldSep covers the surplus-field rejoin: the subject
// is the only free-form field in the middle of the row, so a separator inside
// it must be absorbed there rather than shifting the fields that follow.
//
// The model field is asserted after Sanitize (the parse boundary), which drops
// the C0 separator itself; the proof that the rejoin happened is that every
// neighbouring field still holds its own value.
func TestParseWindowSubjectFieldSep(t *testing.T) {
	fields := defaultFields()
	fields[4] = "before" + fieldSep + "after"
	fields[5] = "Real Author"
	fields[6] = "real@example.com"

	win := ParseWindow([]string{commitLine("* ", fields)}, testToken)
	if len(win.Commits) != 1 {
		t.Fatalf("ParseWindow returned %d commits, want 1", len(win.Commits))
	}
	c := win.Commits[0]
	assertInert(t, "subject with field separator", c.Subject)
	if c.Subject != "beforeafter" {
		t.Errorf("subject = %q, want %q: the surplus must be rejoined into the subject field", c.Subject, "beforeafter")
	}
	if c.AuthorName != "Real Author" {
		t.Errorf("author name = %q, want %q (fields after the subject were misaligned)", c.AuthorName, "Real Author")
	}
	if c.AuthorEmail != "real@example.com" {
		t.Errorf("author email = %q, want %q", c.AuthorEmail, "real@example.com")
	}
	if c.AuthorDate != fields[7] {
		t.Errorf("author date = %q, want %q", c.AuthorDate, fields[7])
	}
	if c.CommitterDate != fields[8] {
		t.Errorf("committer date = %q, want %q", c.CommitterDate, fields[8])
	}
	if c.Hash != fields[0] || c.ShortHash != fields[1] {
		t.Errorf("the leading fields shifted: hash = %q, short = %q", c.Hash, c.ShortHash)
	}
}

// TestParseWindowFieldCounts pins the end-anchored rejoin across the field
// counts a separator-bearing subject can produce: exactly nine parses, ten and
// eleven rejoin with the four trailing fields intact, and fewer than nine is
// dropped.
func TestParseWindowFieldCounts(t *testing.T) {
	cases := []struct {
		name        string
		subject     string
		wantSubject string
		wantCommits int
	}{
		{"exactly nine fields parses unchanged", "plain subject", "plain subject", 1},
		{"ten fields rejoin into the subject", "one" + fieldSep + "two", "onetwo", 1},
		{"eleven fields rejoin into the subject", "one" + fieldSep + "two" + fieldSep + "three", "onetwothree", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fields := defaultFields()
			fields[4] = tc.subject
			win := ParseWindow([]string{commitLine("* ", fields)}, testToken)
			if len(win.Commits) != tc.wantCommits {
				t.Fatalf("ParseWindow returned %d commits, want %d", len(win.Commits), tc.wantCommits)
			}
			c := win.Commits[0]
			if c.Subject != tc.wantSubject {
				t.Errorf("subject = %q, want %q", c.Subject, tc.wantSubject)
			}
			// The four trailing fields are anchored from the END: each must
			// still hold its own value whatever the subject carried.
			if c.AuthorName != fields[5] || c.AuthorEmail != fields[6] {
				t.Errorf("author fields shifted: name = %q, email = %q", c.AuthorName, c.AuthorEmail)
			}
			if c.AuthorDate != fields[7] || c.CommitterDate != fields[8] {
				t.Errorf("date fields shifted: author = %q, committer = %q", c.AuthorDate, c.CommitterDate)
			}
		})
	}

	t.Run("fewer than nine fields is dropped", func(t *testing.T) {
		fields := defaultFields()
		fields[4] = "short"
		line := "* " + testToken + strings.Join(fields[:8], fieldSep)
		if win := ParseWindow([]string{line}, testToken); len(win.Commits) != 0 {
			t.Fatalf("an eight-field row produced %d commits, want 0", len(win.Commits))
		}
	})
}
