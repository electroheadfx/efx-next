package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/electroheadfx/efx-next/internal/git"
)

// TestParseQuery pins the prompt's grammar: plain text scopes to the subject,
// `author:` and `path:` switch scope, prefixes compose in one query, repetition
// is last-wins, an unknown prefix is plain text, and nothing control-shaped
// survives the boundary (D-05, LOG-10, RESEARCH Pattern 5).
func TestParseQuery(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want git.SearchSpec
	}{
		{"plain text scopes to the subject", "fix parse", git.SearchSpec{Grep: "fix parse"}},
		{"path composes with subject text", "path:internal/log fix parse", git.SearchSpec{Path: "internal/log", Grep: "fix parse"}},
		{"author composes with subject text", "author:alice fix", git.SearchSpec{Author: "alice", Grep: "fix"}},
		{"subject text accumulates around a prefix", "fix author:alice thing", git.SearchSpec{Author: "alice", Grep: "fix thing"}},
		{"all three scopes compose", "author:alice path:internal/log fix", git.SearchSpec{Author: "alice", Path: "internal/log", Grep: "fix"}},
		{"repetition is last wins per scope", "path:a author:b path:c", git.SearchSpec{Path: "c", Author: "b"}},
		{"an unknown prefix is plain text", "foo:bar", git.SearchSpec{Grep: "foo:bar"}},
		{"a colon inside a value is kept", "path:intern:al", git.SearchSpec{Path: "intern:al"}},
		{"a value containing a colon never leaks into the subject", "author:a@b:c fix", git.SearchSpec{Author: "a@b:c", Grep: "fix"}},
		{"empty input", "", git.SearchSpec{}},
		{"whitespace-only input", "   ", git.SearchSpec{}},
		{"a bare prefix leaves its scope empty", "author:", git.SearchSpec{}},
		{"a bare path prefix leaves its scope empty", "path:", git.SearchSpec{}},
		{"a later bare prefix clears an earlier value", "author:a author:", git.SearchSpec{}},
		{"internal whitespace runs collapse", "fix   parse", git.SearchSpec{Grep: "fix parse"}},
		{"the ends are trimmed", "  fix  ", git.SearchSpec{Grep: "fix"}},
		{"control runes are stripped", "\x1b[2J\x07fix", git.SearchSpec{Grep: "[2Jfix"}},
		{"a newline never becomes a word joiner", "fix\n\tparse", git.SearchSpec{Grep: "fix parse"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.in
			got := ParseQuery(tc.in)
			if got != tc.want {
				t.Fatalf("ParseQuery(%q) = %+v, want %+v", tc.in, got, tc.want)
			}
			if in != tc.in {
				t.Fatalf("ParseQuery mutated its input: %q", tc.in)
			}
			// The argv discipline is what makes the query safe, but no spec
			// field may ever carry a byte that would confuse a terminal, and
			// the pathspec is one token by construction.
			for _, field := range []string{got.Grep, got.Author, got.Path} {
				if strings.ContainsAny(field, "\x00\x1b\x07\n\r") {
					t.Fatalf("a spec field carries a control byte: %q", field)
				}
			}
			if strings.Contains(got.Path, " ") {
				t.Fatalf("the pathspec carries a space: %q", got.Path)
			}
		})
	}

	t.Run("Empty reports the two cleared forms", func(t *testing.T) {
		for _, in := range []string{"", "   ", "author:", "path:", "\x1b"} {
			if spec := ParseQuery(in); !spec.Empty() {
				t.Fatalf("ParseQuery(%q).Empty() = false, want true (%+v)", in, spec)
			}
		}
	})

	t.Run("a 300-character query parses", func(t *testing.T) {
		long := strings.Repeat("a", 300)
		if got := ParseQuery(long); got.Grep != long {
			t.Fatalf("a 300-character query was not kept whole: %d chars", len(got.Grep))
		}
		if got := ParseQuery("path:" + long); got.Path != long {
			t.Fatalf("a 300-character path was not kept whole: %d chars", len(got.Path))
		}
	})
}

// TestFitMarker pins the footer marker's cut: the head survives, the ASCII
// ellipsis marks the cut, and a width that cannot hold anything useful yields
// the empty string rather than a bare marker.
func TestFitMarker(t *testing.T) {
	cases := []struct {
		name  string
		in    string
		width int
		want  string
	}{
		{"fits whole", "filter:fix", 20, "filter:fix"},
		{"exactly the head width", "filter:fix", 10, "filter:fix"},
		{"one cell short of the head", "filter:fix", 9, "filter..."},
		{"keeps the head and marks the cut", "filter:fix", 8, "filte..."},
		{"width equal to the ellipsis", "filter:fix", 3, "..."},
		{"width shorter than the ellipsis", "filter:fix", 2, ""},
		{"zero width", "filter:fix", 0, ""},
		{"negative width", "filter:fix", -3, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := fitMarker(tc.in, tc.width)
			if got != tc.want {
				t.Fatalf("fitMarker(%q, %d) = %q, want %q", tc.in, tc.width, got, tc.want)
			}
			if tc.width > 0 {
				if w := lipgloss.Width(got); w > tc.width {
					t.Fatalf("fitMarker(%q, %d) measures %d cells", tc.in, tc.width, w)
				}
			}
		})
	}
}

// TestPromptLiteralTraversal closes T-02-28's prompt-to-argv half: the grammar's
// product is a spec whose patterns reach git through `--grep=` with
// `--fixed-strings`, so a typed `.` is a period and a typed `*` is an asterisk,
// never a wildcard. The other half — that a fixed-string pattern really does
// match one commit rather than the whole history — is asserted end to end in
// internal/git's SearchRun test, which is the only place a repository is read;
// internal/git cannot import this package, so the two halves cannot live in one
// test.
func TestPromptLiteralTraversal(t *testing.T) {
	for _, in := range []string{".", "*", "fix.*", "café"} {
		spec := ParseQuery(in)
		if spec.Grep != in {
			t.Fatalf("ParseQuery(%q).Grep = %q, want the text verbatim", in, spec.Grep)
		}
		args := git.SearchArgs("tok", 50, spec)
		var fixed, grep bool
		for _, a := range args {
			switch a {
			case "--fixed-strings":
				fixed = true
			case "--grep=" + in:
				grep = true
			case in:
				t.Fatalf("the query reached argv as a bare positional: %q", in)
			}
		}
		if !fixed || !grep {
			t.Fatalf("SearchArgs(%q) = %v, want --fixed-strings and --grep=%s", in, args, in)
		}
	}
}
