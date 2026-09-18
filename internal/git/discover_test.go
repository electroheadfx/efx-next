package git_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electroheadfx/efx-next/internal/git"
)

// canonicalTestPath resolves the symlinks in a test path. It is needed because
// CommonDir deliberately does NOT canonicalise: t.TempDir() spells /var/... on
// darwin while git answers `--absolute-git-dir` with the realpath
// /private/var/..., so the two functions can name one directory with two
// spellings. Canonicalising the two sides before comparing them is what makes
// the equality assertion about identity rather than about text.
func canonicalTestPath(t *testing.T, p string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatalf("EvalSymlinks(%s): %v", p, err)
	}
	return resolved
}

// TestCommonDirAbsolutisesTheRelativeAnswer pins the second root's contract
// (T-05-03): `git rev-parse --git-common-dir` answers with a path RELATIVE to
// the process working directory in an ordinary checkout (".git" at the root,
// "../../.git" two levels down) and an ABSOLUTE one inside a linked worktree,
// so CommonDir must absolutise both spellings, agree with Discover in an
// ordinary checkout at every nesting depth, name the MAIN repository's .git
// from inside a worktree — where that worktree's refs are actually written
// (LOG-02) — and map a non-repository to ErrNotARepo rather than a bare git
// failure, so runFollow can print the same message the log command prints.
func TestCommonDirAbsolutisesTheRelativeAnswer(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t, 1)

	// A nested subdirectory: the only place git produces a `..`-laden relative
	// answer, so the only place the absolutising step is load-bearing.
	nested := filepath.Join(r.dir, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", nested, err)
	}

	t.Chdir(r.dir)
	rootCommon, err := git.CommonDir(ctx)
	if err != nil {
		t.Fatalf("CommonDir at the repository root: %v", err)
	}
	if !filepath.IsAbs(rootCommon) {
		t.Fatalf("CommonDir returned the relative spelling %q; it must absolutise git's answer", rootCommon)
	}
	rootDiscover, err := git.Discover(ctx)
	if err != nil {
		t.Fatalf("Discover at the repository root: %v", err)
	}
	if canonicalTestPath(t, rootCommon) != canonicalTestPath(t, rootDiscover) {
		t.Errorf("an ordinary checkout has one git directory, not two:\n CommonDir %s\n Discover  %s",
			canonicalTestPath(t, rootCommon), canonicalTestPath(t, rootDiscover))
	}

	t.Chdir(nested)
	nestedCommon, err := git.CommonDir(ctx)
	if err != nil {
		t.Fatalf("CommonDir in a nested subdirectory: %v", err)
	}
	if nestedCommon != rootCommon {
		t.Errorf("CommonDir from a nested subdirectory = %q, want %q: a relative answer must absolutise to the same path",
			nestedCommon, rootCommon)
	}

	// A linked worktree: Discover answers the per-worktree git dir, which git
	// places inside the common dir's worktrees/ tree and whose refs/ is empty,
	// while CommonDir must keep naming the main repository's .git.
	wt := filepath.Join(t.TempDir(), "wt")
	r.git("worktree", "add", "-q", "-b", "wtbranch", wt)
	t.Chdir(wt)
	wtGit, err := git.Discover(ctx)
	if err != nil {
		t.Fatalf("Discover inside a linked worktree: %v", err)
	}
	wtCommon, err := git.CommonDir(ctx)
	if err != nil {
		t.Fatalf("CommonDir inside a linked worktree: %v", err)
	}
	if canonicalTestPath(t, wtCommon) != canonicalTestPath(t, rootCommon) {
		t.Errorf("CommonDir inside a linked worktree = %q, want the main repository's .git %q: that is where the worktree's refs are written",
			wtCommon, rootCommon)
	}
	if canonicalTestPath(t, wtGit) == canonicalTestPath(t, wtCommon) {
		t.Errorf("Discover inside a linked worktree = %q, which is the common dir; the per-worktree git dir must stay a distinct directory", wtGit)
	}
	if !strings.HasPrefix(canonicalTestPath(t, wtGit), canonicalTestPath(t, wtCommon)+string(filepath.Separator)) {
		t.Errorf("the worktree git dir %q is not inside the common dir %q", wtGit, wtCommon)
	}

	// Outside any repository: the mapped sentinel, never a raw git failure.
	t.Chdir(t.TempDir())
	if _, err := git.CommonDir(ctx); !errors.Is(err, git.ErrNotARepo) {
		t.Errorf("CommonDir outside a repository = %v, want ErrNotARepo", err)
	}
}
