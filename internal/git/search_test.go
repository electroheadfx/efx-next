package git_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/log"
)

// emptyCommit adds one commit with an explicit message and no file change, so
// the search fixtures have subjects to match against without depending on the
// file-based helper's `add <name>` wording.
func (r *repo) emptyCommit(subject string) {
	r.t.Helper()
	r.git("commit", "-q", "--allow-empty", "-m", subject)
}

// commitAs adds one empty commit with a non-default author identity, so the
// author scope has a second identity to select and --grep/--author can be
// shown to compose as AND.
func (r *repo) commitAs(author, email, subject string) {
	r.t.Helper()
	r.clock++
	date := time.Unix(r.clock, 0).UTC().Format(time.RFC3339)
	cmd := exec.Command("git", "commit", "-q", "--allow-empty", "-m", subject)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(),
		"HOME="+testHome,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME="+author,
		"GIT_AUTHOR_EMAIL="+email,
		"GIT_COMMITTER_NAME=Test Committer",
		"GIT_COMMITTER_EMAIL=committer@example.com",
		"GIT_AUTHOR_DATE="+date,
		"GIT_COMMITTER_DATE="+date,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("git commit as %s in %s: %v\n%s", author, r.dir, err, out)
	}
}

// commitPath adds a commit that writes rel, so a pathspec search has a real
// path to narrow to.
func (r *repo) commitPath(rel, subject string) {
	r.t.Helper()
	path := filepath.Join(r.dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(subject+"\n"), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.git("add", rel)
	r.git("commit", "-q", "-m", subject)
}

// searchSubjects runs Search with a fresh token and returns the decoded
// commits, so a test asserts on subjects rather than on raw lines.
func searchSubjects(t *testing.T, gitDir string, budget int, spec git.SearchSpec) []log.Commit {
	t.Helper()
	token := newToken(t)
	lines, err := git.Search(context.Background(), gitDir, budget, token, spec)
	if err != nil {
		t.Fatalf("Search(%+v): %v", spec, err)
	}
	return log.ParseWindow(lines, token).Commits
}

// merge returns base's elements followed by extra, in a fresh slice.
func merge(base []string, extra ...string) []string {
	out := make([]string, 0, len(base)+len(extra))
	out = append(out, base...)
	return append(out, extra...)
}

// indexOf returns the position of want in args, or -1.
func indexOf(args []string, want string) int {
	for i, a := range args {
		if a == want {
			return i
		}
	}
	return -1
}

// countOf counts how many elements equal want.
func countOf(args []string, want string) int {
	n := 0
	for _, a := range args {
		if a == want {
			n++
		}
	}
	return n
}

func TestSearchArgs(t *testing.T) {
	const token = "0123456789abcdef"
	const budget = 25

	base := git.LogArgs(token, budget)
	equal := func(t *testing.T, got, want []string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("argv = %q, want %q", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("argv[%d] = %q, want %q", i, got[i], want[i])
			}
		}
	}

	t.Run("an empty spec is LogArgs unchanged", func(t *testing.T) {
		equal(t, git.SearchArgs(token, budget, git.SearchSpec{}), base)
	})

	t.Run("grep appends --fixed-strings then --grep=", func(t *testing.T) {
		want := merge(base, "--fixed-strings", "--grep=fix parse")
		equal(t, git.SearchArgs(token, budget, git.SearchSpec{Grep: "fix parse"}), want)
	})

	t.Run("author follows grep", func(t *testing.T) {
		spec := git.SearchSpec{Grep: "fix parse", Author: "alice"}
		want := merge(base, "--fixed-strings", "--grep=fix parse", "--author=alice")
		equal(t, git.SearchArgs(token, budget, spec), want)
	})

	t.Run("an author-only spec still carries --fixed-strings", func(t *testing.T) {
		want := merge(base, "--fixed-strings", "--author=alice")
		equal(t, git.SearchArgs(token, budget, git.SearchSpec{Author: "alice"}), want)
	})

	t.Run("the path is the final element, immediately after --", func(t *testing.T) {
		got := git.SearchArgs(token, budget, git.SearchSpec{Path: "internal/log"})
		equal(t, got, merge(base, "--", "internal/log"))
		if n := len(got); n < 2 || got[n-2] != "--" || got[n-1] != "internal/log" {
			t.Fatalf("the pathspec is not the trailing `-- <path>` pair: %q", got[n-2:])
		}
	})

	t.Run("all three fields compose in the locked order", func(t *testing.T) {
		spec := git.SearchSpec{Grep: "fix parse", Author: "alice", Path: "internal/log"}
		want := merge(base, "--fixed-strings", "--grep=fix parse", "--author=alice", "--", "internal/log")
		got := git.SearchArgs(token, budget, spec)
		equal(t, got, want)

		// The named positional facts, asserted independently of the exact slice.
		if indexOf(got, "--fixed-strings") > indexOf(got, "--grep=fix parse") {
			t.Error("--fixed-strings does not precede --grep=")
		}
		if indexOf(got, "--grep=fix parse") > indexOf(got, "--author=alice") {
			t.Error("--author= does not follow --grep=")
		}
		if indexOf(got, "--author=alice") > indexOf(got, "--") {
			t.Error("-- does not terminate the option list")
		}
		if got[len(got)-1] != "internal/log" {
			t.Errorf("the pathspec is not the last element: %q", got[len(got)-1])
		}
	})

	t.Run("a flag-shaped value stays inert", func(t *testing.T) {
		got := git.SearchArgs(token, budget, git.SearchSpec{Grep: "--all"})
		if indexOf(got, "--grep=--all") < 0 {
			t.Fatalf("argv does not carry the value in --grep= form: %q", got)
		}
		if n, want := countOf(got, "--all"), countOf(base, "--all"); n != want {
			t.Fatalf("argv carries %d bare --all elements, want %d (only LogArgs's own ref flag): %q", n, want, got)
		}
	})

	t.Run("a flag-shaped path stays inert after --", func(t *testing.T) {
		got := git.SearchArgs(token, budget, git.SearchSpec{Path: "--weird"})
		if indexOf(got, "--weird") < 0 {
			t.Fatalf("argv lost the path: %q", got)
		}
		if got[len(got)-1] != "--weird" || got[len(got)-2] != "--" {
			t.Fatalf("a flag-shaped path is not inert after --: %q", got[len(got)-2:])
		}
	})

	t.Run("the forbidden forms are absent", func(t *testing.T) {
		spec := git.SearchSpec{Grep: "fix parse", Author: "alice", Path: "internal/log"}
		got := git.SearchArgs(token, budget, spec)
		for _, arg := range got {
			if arg == "--skip" || strings.HasPrefix(arg, "--skip=") {
				t.Fatalf("argv contains %q: the offset must never be delegated to git (D-02)", arg)
			}
			if strings.Contains(arg, "%C(") {
				t.Fatalf("argv contains a colour placeholder: %q defeats ROBUST-03", arg)
			}
		}
		for _, value := range []string{spec.Grep, spec.Author} {
			for _, arg := range got {
				if arg == value {
					t.Fatalf("argv carries %q as a bare positional: every query value rides as --flag=value or after -- (T-02-07)", arg)
				}
			}
		}
	})
}

func TestSearchSpecEmptyAndString(t *testing.T) {
	if !(git.SearchSpec{}).Empty() {
		t.Error("the zero SearchSpec is not Empty")
	}
	for _, spec := range []git.SearchSpec{{Grep: "x"}, {Author: "x"}, {Path: "x"}} {
		if spec.Empty() {
			t.Errorf("SearchSpec%+v reports Empty", spec)
		}
	}

	cases := []struct {
		spec git.SearchSpec
		want string
	}{
		{git.SearchSpec{}, ""},
		{git.SearchSpec{Grep: "fix parse"}, "fix parse"},
		{git.SearchSpec{Path: "internal/log", Grep: "fix parse"}, "path:internal/log fix parse"},
		{git.SearchSpec{Author: "alice"}, "author:alice"},
		{git.SearchSpec{Author: "alice", Path: "internal/log", Grep: "fix parse"},
			"author:alice path:internal/log fix parse"},
	}
	for _, tc := range cases {
		if got := tc.spec.String(); got != tc.want {
			t.Errorf("SearchSpec%+v.String() = %q, want %q", tc.spec, got, tc.want)
		}
	}
}

// TestSearchLiteralSemantics is the integration half of Pitfall 5: git's
// limiting patterns are POSIX basic regex by default, so without
// --fixed-strings a typed `.` matches the whole history.
func TestSearchLiteralSemantics(t *testing.T) {
	r := newRepo(t, 1) // subject "add file-000.txt", which contains a literal '.'
	r.emptyCommit("no dot in this subject")
	gitDir := r.gitDir()

	got := searchSubjects(t, gitDir, 20, git.SearchSpec{Grep: "."})
	if len(got) != 1 {
		t.Fatalf("Grep %q matched %d commits, want 1: without --fixed-strings a typed '.' matches every commit (Pitfall 5)", ".", len(got))
	}
	if !strings.Contains(got[0].Subject, ".") {
		t.Errorf("Grep %q matched %q, which does not contain a literal period", ".", got[0].Subject)
	}

	// A regex metacharacter must be inert, never a git error and never a
	// whole-history match.
	token := newToken(t)
	lines, err := git.Search(context.Background(), gitDir, 20, token, git.SearchSpec{Grep: "*"})
	if err != nil {
		t.Fatalf("Grep %q returned %v: --fixed-strings must make it a literal", "*", err)
	}
	if len(lines) != 0 {
		t.Fatalf("Grep %q produced %d rows, want 0", "*", len(lines))
	}
}

// TestSearchNonexistentPathIsNotAnError pins the probed zero-exit contract:
// `git log -- nonexistent-path` exits 0 with empty output.
func TestSearchNonexistentPathIsNotAnError(t *testing.T) {
	gitDir := newRepo(t, 3).gitDir()
	token := newToken(t)

	lines, err := git.Search(context.Background(), gitDir, 20, token, git.SearchSpec{Path: "no/such/path"})
	if err != nil {
		t.Fatalf("Search over a nonexistent path returned %v, want nil", err)
	}
	if len(lines) != 0 {
		t.Fatalf("Search over a nonexistent path returned %d lines, want 0", len(lines))
	}
}

// TestSearchPathAndAuthorCompose covers the remaining probed semantics: a
// pathspec narrows, and --grep with --author composes as AND.
func TestSearchPathAndAuthorCompose(t *testing.T) {
	r := newRepo(t, 2)
	r.commitPath("internal/log/parse.go", "add the parser")
	gitDir := r.gitDir()

	if got := searchSubjects(t, gitDir, 20, git.SearchSpec{Path: "internal/log"}); len(got) != 1 {
		t.Fatalf("Path %q matched %d commits, want 1", "internal/log", len(got))
	}

	r.commitAs("Alice", "alice@example.com", "alice fixes the parser")
	r.commitAs("Bob", "bob@example.com", "bob fixes the parser")

	if got := searchSubjects(t, gitDir, 20, git.SearchSpec{Grep: "fixes"}); len(got) != 2 {
		t.Fatalf("Grep %q matched %d commits, want 2", "fixes", len(got))
	}
	if got := searchSubjects(t, gitDir, 20, git.SearchSpec{Author: "Alice"}); len(got) != 1 {
		t.Fatalf("Author %q matched %d commits, want 1", "Alice", len(got))
	}
	both := searchSubjects(t, gitDir, 20, git.SearchSpec{Grep: "fixes", Author: "Alice"})
	if len(both) != 1 {
		t.Fatalf("Grep+Author matched %d commits, want 1: --grep and --author compose as AND", len(both))
	}
	if !strings.Contains(both[0].Subject, "alice") {
		t.Errorf("Grep+Author matched %q, want Alice's commit", both[0].Subject)
	}
}
