package git_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/electroheadfx/efx-next/internal/git"
)

// gitTry runs one git command in the scratch repository with the same hermetic
// environment as repo.git and returns its combined output, tolerating the
// non-zero exit repo.git treats as fatal. It exists for the one command this
// fixture needs that legitimately fails: a three-way merge that leaves a
// conflict exits 1, and the conflicted index it leaves behind is precisely the
// state under test.
func (r *repo) gitTry(args ...string) string {
	r.t.Helper()
	r.clock++
	date := time.Unix(r.clock, 0).UTC().Format(time.RFC3339)
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(),
		"HOME="+testHome,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test Author",
		"GIT_AUTHOR_EMAIL=author@example.com",
		"GIT_COMMITTER_NAME=Test Committer",
		"GIT_COMMITTER_EMAIL=committer@example.com",
		"GIT_AUTHOR_DATE="+date,
		"GIT_COMMITTER_DATE="+date,
	)
	out, _ := cmd.CombinedOutput()
	return string(out)
}

// writeWorkTree writes one file under the work tree, creating its parents.
func writeWorkTree(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// TestStatusCounts pins D-11's three definitions against a working tree that
// carries all of them at once, and pins WorktreeRoot's reason to exist against
// a real linked worktree.
//
// The counts are asserted as one struct comparison rather than figure by
// figure, because the failure this test exists to catch is a
// misclassification — a rename counted twice, a conflict read as a
// modification, an untracked directory counted per file — and a per-figure
// assertion can pass while compensating errors cancel out.
func TestStatusCounts(t *testing.T) {
	ctx := context.Background()

	t.Run("one tree carrying all three states yields 3/1/1", func(t *testing.T) {
		r := newRepo(t, 3)

		// The conflict is built first, while the index is still clean: git
		// refuses to start a merge over uncommitted changes, and a conflicted
		// index is the one state this fixture cannot reach any other way.
		r.git("checkout", "-q", "-b", "topic")
		writeWorkTree(t, r.dir, "file-000.txt", "topic's rewrite\n")
		r.git("commit", "-aqm", "topic rewrites file-000")
		r.git("checkout", "-q", "main")
		writeWorkTree(t, r.dir, "file-000.txt", "main's rewrite\n")
		r.git("commit", "-aqm", "main rewrites file-000")
		r.gitTry("merge", "topic")

		// A staged addition: porcelain's "A ".
		writeWorkTree(t, r.dir, "staged.txt", "staged\n")
		r.git("add", "staged.txt")

		// An unstaged modification of a tracked file: " M". It is a different
		// path from the staged addition, so nothing dedupes and nothing
		// compensates.
		writeWorkTree(t, r.dir, "file-001.txt", "edited, never staged\n")

		// A rename: "R  renamed.txt\0file-002.txt\0" — TWO NUL fields, which is
		// the whole point of the -z framing.
		r.git("mv", "file-002.txt", "renamed.txt")

		// An untracked directory holding three files: one "?? dir/" entry, not
		// three. A -u / --untracked-files=all flag would turn this into three
		// and let an unignored node_modules explode the figure.
		writeWorkTree(t, r.dir, "dir/a.txt", "a\n")
		writeWorkTree(t, r.dir, "dir/b.txt", "b\n")
		writeWorkTree(t, r.dir, "dir/c.txt", "c\n")

		root, err := git.WorktreeRoot(ctx, r.dir)
		if err != nil {
			t.Fatalf("WorktreeRoot: %v", err)
		}
		counts, err := git.Status(ctx, root)
		if err != nil {
			t.Fatalf("Status: %v", err)
		}
		if want := (git.StatusCounts{Modified: 3, Untracked: 1, Conflicts: 1}); counts != want {
			t.Errorf("Status = %+v, want %+v", counts, want)
		}
	})

	t.Run("a rename counts once, not twice", func(t *testing.T) {
		// The rename entry is two fields: the destination, then the source. A
		// parser that reads the NUL-separated fields as a flat list — or that
		// splits on newlines — reads the source path as a second entry and
		// reports 2 here. This case is asserted on its own so a regression
		// names the rename rather than showing up as an off-by-one inside the
		// five-state fixture above.
		r := newRepo(t, 2)
		r.git("mv", "file-000.txt", "renamed.txt")

		counts, err := git.Status(ctx, r.dir)
		if err != nil {
			t.Fatalf("Status: %v", err)
		}
		if want := (git.StatusCounts{Modified: 1}); counts != want {
			t.Errorf("Status after one rename = %+v, want %+v: the second NUL field was classified as an entry", counts, want)
		}
	})

	t.Run("a clean checkout yields the zero value", func(t *testing.T) {
		r := newRepo(t, 2)

		counts, err := git.Status(ctx, r.dir)
		if err != nil {
			t.Fatalf("Status: %v", err)
		}
		if want := (git.StatusCounts{}); counts != want {
			t.Errorf("Status on a clean tree = %+v, want the zero value", counts)
		}
	})

	t.Run("a linked worktree resolves to its own root, where status succeeds", func(t *testing.T) {
		// The defect WorktreeRoot exists for: inside `git worktree add`'s
		// checkout, the git directory is <main>/.git/worktrees/<name>, so the
		// derivation the CLI used before this plan — filepath.Dir(gitDir) —
		// yields <main>/.git/worktrees, a directory with no work tree above it.
		// Both halves are asserted below: the new function answers the linked
		// worktree's own path, and the old derivation's path still fails.
		r := newRepo(t, 2)
		linked := t.TempDir()

		r.git("worktree", "add", "-q", "-b", "linked", linked)
		root, err := git.WorktreeRoot(ctx, linked)
		if err != nil {
			t.Fatalf("WorktreeRoot(%s): %v", linked, err)
		}
		if want := canonicalTestPath(t, linked); root != want {
			t.Errorf("WorktreeRoot(%s) = %s, want %s", linked, root, want)
		}
		counts, err := git.Status(ctx, root)
		if err != nil {
			t.Fatalf("Status(%s): %v", root, err)
		}
		if want := (git.StatusCounts{}); counts != want {
			t.Errorf("Status in the linked worktree = %+v, want the zero value: a fresh checkout is clean", counts)
		}

		// The derivation this function replaces, run against the same worktree.
		linkedGitDir := strings.TrimSpace(r.git("-C", linked, "rev-parse", "--absolute-git-dir"))
		naive := filepath.Dir(linkedGitDir)
		if _, err := git.WorktreeRoot(ctx, naive); err == nil {
			t.Errorf("WorktreeRoot(%s) succeeded, so this test would not have caught the .git/worktrees derivation", naive)
		}
		if _, err := git.Status(ctx, naive); err == nil {
			t.Errorf("Status(%s) succeeded, so this test would not have caught the .git/worktrees derivation", naive)
		}
	})

	t.Run("a repository with no work tree reports ErrNotAWorkTree", func(t *testing.T) {
		r := newRepo(t, 1)
		bare := t.TempDir()
		r.git("init", "-q", "--bare", bare)

		if _, err := git.WorktreeRoot(ctx, bare); !errors.Is(err, git.ErrNotAWorkTree) {
			t.Errorf("WorktreeRoot in a bare repository = %v, want ErrNotAWorkTree", err)
		}
		counts, err := git.Status(ctx, bare)
		if !errors.Is(err, git.ErrNotAWorkTree) {
			t.Errorf("Status in a bare repository = %v, want ErrNotAWorkTree", err)
		}
		if want := (git.StatusCounts{}); counts != want {
			t.Errorf("Status in a bare repository = %+v, want the zero value", counts)
		}
	})

	t.Run("a directory that is not a repository returns an error", func(t *testing.T) {
		outside := t.TempDir()

		counts, err := git.Status(ctx, outside)
		if err == nil {
			t.Errorf("Status(%s) = %+v with no error, want a non-nil error", outside, counts)
		}
		if want := (git.StatusCounts{}); counts != want {
			t.Errorf("Status(%s) = %+v, want the zero value", outside, counts)
		}
		if _, err := git.WorktreeRoot(ctx, outside); !errors.Is(err, git.ErrNotARepo) {
			t.Errorf("WorktreeRoot(%s) = %v, want ErrNotARepo", outside, err)
		}
	})
}
