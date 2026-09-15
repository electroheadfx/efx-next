package test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWorktreeRoot is KPI-04's CLI-level cover for the project root the binary
// resolves. The unit case in internal/git proves the function; this one proves
// the binary calls it, which is the half a unit test cannot reach.
//
// The fixture is the tree shape Research Finding 2 identified: a main checkout
// with a linked worktree beside it, and a `.planning/` tree planted inside the
// linked worktree only. Run from that worktree, the binary must report the
// worktree's own root and find its planning tree there — and every assertion
// below is false under the derivation this plan deleted, which took the
// discovered git directory's parent: inside a linked worktree that is
// <main>/.git/worktrees, a path with no work tree above it and no `.planning/`
// under it, so the binary would report that path as the root and no planning
// tree at all. The last two assertions state that displaced derivation
// explicitly rather than trusting the reader to reconstruct it.
func TestWorktreeRoot(t *testing.T) {
	repo := newTempRepo(t)
	linked := t.TempDir()
	gitAt(t, repo, "worktree", "add", "-q", "-b", "linked", linked)

	// Only the linked worktree gets a planning tree: a binary that resolved the
	// main checkout would fail on `hasPlanning` rather than merely report a
	// different path, so the routing is observable as a fact about the tree and
	// not only as a string comparison.
	writeMinimalPlanningTree(t, linked)

	stdout, stderr, code := runEf(t, linked, "recap", "--json")
	if code != 0 {
		t.Fatalf("recap --json in a linked worktree: exit code %d, want 0; stderr: %s", code, stderr)
	}
	if len(stderr) != 0 {
		t.Errorf("recap --json in a linked worktree wrote to stderr: %s", stderr)
	}

	var env recapContractEnvelope
	if err := json.Unmarshal(stdout, &env); err != nil {
		t.Fatalf("decode the recap envelope: %v\n%s", err, stdout)
	}

	// git prints the top level with symlinks already resolved — on macOS
	// /private/var/... for a path handed to it as /var/... — and the binary
	// reports what git answered, so the expectation is resolved the same way.
	wantRoot, err := filepath.EvalSymlinks(linked)
	if err != nil {
		t.Fatalf("resolve the linked worktree %s: %v", linked, err)
	}
	if env.Project.Root != wantRoot {
		t.Errorf("project.root = %q, want the linked worktree %q", env.Project.Root, wantRoot)
	}
	if !env.Project.HasPlanning {
		t.Errorf("project.hasPlanning = false in a worktree whose .planning/ exists at %s", wantRoot)
	}
	if want := 1; env.Totals.Phases != want {
		t.Errorf("totals.phases = %d, want the %d phase the planted ROADMAP declares", env.Totals.Phases, want)
	}

	// The derivation this plan deleted, run against the same worktree: its
	// parent directory is not a work tree and carries no planning tree, so a
	// binary that still resolved the root this way would report neither of the
	// two facts asserted above.
	gitDir := strings.TrimSpace(gitAt(t, linked, "rev-parse", "--absolute-git-dir"))
	naive := filepath.Dir(gitDir)
	if naive == env.Project.Root {
		t.Fatalf("the git-directory parent %s is the reported root, so this test would not have caught the derivation", naive)
	}
	if _, err := os.Stat(filepath.Join(naive, ".planning")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stat %s = %v, want the directory to be absent: the deleted derivation must not be able to find a planning tree",
			filepath.Join(naive, ".planning"), err)
	}
}
