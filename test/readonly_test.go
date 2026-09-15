package test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// planningFixture plants a small .planning/ tree in the repository's working
// tree, including a nested file so the digest walk is proven recursive. Phase 1
// never reads .planning/, so any byte the tool writes there is a defect; the
// fixture is what makes such a write fail loudly instead of going unnoticed.
func planningFixture(t *testing.T, repo string) {
	t.Helper()
	files := map[string]string{
		".planning/STATE.md":                        "---\nphase: 01\n---\n\nfixture state\n",
		".planning/ROADMAP.md":                      "# Roadmap\n\n- [x] Phase 1\n",
		".planning/phases/01-fixture/01-01-PLAN.md": "# Plan\n\nfixture plan\n",
	}
	for rel, content := range files {
		path := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
}

// digestTree walks root and returns a content-derived digest over the tree's
// relative paths and file contents, plus a readable listing for diagnostics.
// The digest is what the assertions compare: content-based, so a test operation
// outside the tree (a commit) cannot perturb it, while any write inside it
// changes it.
func digestTree(t *testing.T, root string) (digest, listing string) {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	if len(files) == 0 {
		t.Fatalf("no files under %s: the digest would be vacuous", root)
	}
	sort.Strings(files)

	var b strings.Builder
	for _, path := range files {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatalf("relpath of %s: %v", path, err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		sum := sha256.Sum256(data)
		fmt.Fprintf(&b, "%s\t%x\n", filepath.ToSlash(rel), sum)
	}
	listing = b.String()
	sum := sha256.Sum256([]byte(listing))
	return hex.EncodeToString(sum[:]), listing
}

// lockFilesUnder returns every file under root whose name ends in ".lock" —
// a tree walk, not a fixed list of names, so a lock this tool creates under a
// name we did not anticipate is still caught.
func lockFilesUnder(t *testing.T, root string) []string {
	t.Helper()
	var locks []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".lock") {
			locks = append(locks, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	sort.Strings(locks)
	return locks
}

// repoBaseline is the recorded state a one-shot run must leave untouched.
type repoBaseline struct {
	status          string
	head            string
	indexMod        time.Time
	planningDigest  string
	planningListing string
	planningStatus  string
}

// snapshotState records the baseline after the fixture is in place. The index
// mtime is statted last, after this function's own plain `git status` calls
// (which run under the inherited environment and may legitimately refresh the
// index once): with the working tree settled, later refreshes do not happen,
// so a moved mtime after a tool run is the tool's doing.
func snapshotState(t *testing.T, repo string) repoBaseline {
	t.Helper()
	base := repoBaseline{
		status:         gitAt(t, repo, "status", "--porcelain"),
		head:           strings.TrimSpace(gitAt(t, repo, "rev-parse", "HEAD")),
		planningStatus: gitAt(t, repo, "status", "--porcelain", "--", ".planning"),
	}
	base.planningDigest, base.planningListing = digestTree(t, filepath.Join(repo, ".planning"))
	info, err := os.Stat(filepath.Join(repo, ".git", "index"))
	if err != nil {
		t.Fatalf("stat .git/index: %v", err)
	}
	base.indexMod = info.ModTime()
	return base
}

// assertOneShotUntouched attributes the whole read-only footprint to the run
// that just finished: no lock file anywhere under .git, an unchanged index
// mtime, the recorded `git status --porcelain` and HEAD values reproduced, and
// the .planning/ digest and its git-visible status reproduced.
//
// The index mtime is read first, before this function's own git commands: the
// test's plain `git status` is exactly the operation that rewrites the index
// and creates index.lock (which GIT_OPTIONAL_LOCKS=0 suppresses), so it must
// not run between the tool run and the measurement. The returned baseline
// re-stats the index after those commands so the next comparison starts from
// the settled value.
func assertOneShotUntouched(t *testing.T, repo string, base repoBaseline, label string) repoBaseline {
	t.Helper()

	if locks := lockFilesUnder(t, filepath.Join(repo, ".git")); len(locks) != 0 {
		t.Errorf("%s: lock files under .git: %v", label, locks)
	}
	info, err := os.Stat(filepath.Join(repo, ".git", "index"))
	if err != nil {
		t.Fatalf("%s: stat .git/index: %v", label, err)
	}
	if !info.ModTime().Equal(base.indexMod) {
		t.Errorf("%s: .git/index mtime moved from %v to %v", label, base.indexMod, info.ModTime())
	}

	if got := gitAt(t, repo, "status", "--porcelain"); got != base.status {
		t.Errorf("%s: git status --porcelain changed:\nbefore: %q\nafter:  %q", label, base.status, got)
	}
	if got := strings.TrimSpace(gitAt(t, repo, "rev-parse", "HEAD")); got != base.head {
		t.Errorf("%s: HEAD moved from %s to %s", label, base.head, got)
	}
	if digest, listing := digestTree(t, filepath.Join(repo, ".planning")); digest != base.planningDigest {
		t.Errorf("%s: .planning digest changed:\nbefore:\n%s\nafter:\n%s", label, base.planningListing, listing)
	}
	if got := gitAt(t, repo, "status", "--porcelain", "--", ".planning"); got != base.planningStatus {
		t.Errorf("%s: git status --porcelain -- .planning changed: before %q, after %q", label, base.planningStatus, got)
	}

	info, err = os.Stat(filepath.Join(repo, ".git", "index"))
	if err != nil {
		t.Fatalf("%s: re-stat .git/index: %v", label, err)
	}
	base.indexMod = info.ModTime()
	return base
}

// TestReadOnly is the state-based proof of the strictly-read-only invariant
// (ROBUST-04, T-03-02). Every assertion is attributed to the tool rather than
// to the test's own git operations, and no assertion is satisfied by writing
// and then cleaning up: the point is that the tool writes nothing at all.
func TestReadOnly(t *testing.T) {
	repo := newTempRepo(t)
	planningFixture(t, repo)
	base := snapshotState(t, repo)

	t.Run("one-shot text", func(t *testing.T) {
		stdout, stderr, code := runEf(t, repo, "log")
		if code != 0 {
			t.Fatalf("log: exit code %d, want 0; stderr: %s", code, stderr)
		}
		if len(stdout) == 0 {
			t.Fatal("log wrote no stdout; the fixture has a commit")
		}
		base = assertOneShotUntouched(t, repo, base, "log")
	})

	t.Run("one-shot json", func(t *testing.T) {
		stdout, stderr, code := runEf(t, repo, "log", "--json")
		if code != 0 {
			t.Fatalf("log --json: exit code %d, want 0; stderr: %s", code, stderr)
		}
		if len(stdout) == 0 {
			t.Fatal("log --json wrote no stdout; the fixture has a commit")
		}
		base = assertOneShotUntouched(t, repo, base, "log --json")
	})

	// The recap rounds are the same proof for the subcommand that reads the whole
	// artifact tree: the fixture's nested .planning/phases/01-fixture/
	// 01-01-PLAN.md is what makes the digest recursive. stdout is asserted
	// non-empty first, so the claim is attributed to a run that actually read
	// something, and the full footprint applies — recap is a one-shot, so
	// nothing is narrowed the way the follow round's footprint is.
	t.Run("recap", func(t *testing.T) {
		stdout, stderr, code := runEf(t, repo, "recap")
		if code != 0 {
			t.Fatalf("recap: exit code %d, want 0; stderr: %s", code, stderr)
		}
		if len(stdout) == 0 {
			t.Fatal("recap wrote no stdout; the fixture has a planning tree")
		}
		base = assertOneShotUntouched(t, repo, base, "recap")
	})

	t.Run("recap json", func(t *testing.T) {
		stdout, stderr, code := runEf(t, repo, "recap", "--json")
		if code != 0 {
			t.Fatalf("recap --json: exit code %d, want 0; stderr: %s", code, stderr)
		}
		if len(stdout) == 0 {
			t.Fatal("recap --json wrote no stdout; the fixture has a planning tree")
		}
		base = assertOneShotUntouched(t, repo, base, "recap --json")
	})

	// The follow session asserts only the tool's own footprint: a quiesced
	// lock-file walk and the reproduced .planning/ digest. The index-mtime and
	// HEAD assertions are deliberately skipped here, because the session's own
	// `git add` / `git commit` are the test's operations and they legitimately
	// rewrite the index and move HEAD — measured, .git/index mtime advances
	// across a `git commit` and does not advance across a `git log` under
	// GIT_OPTIONAL_LOCKS=0. The lock walk is sampled after quiescence for the
	// same reason: mid-commit it would catch the transient index.lock the
	// test's own git commit creates, which is not the tool's doing.
	t.Run("follow session", func(t *testing.T) {
		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c) // the opening snapshot is the readiness signal
		commit(t, repo, "written while the follower is attached")
		nextEnvelope(t, c) // the refresh caused by that commit
		noRefreshWithin(t, c, quietPeriod)
		c.stop()

		if locks := lockFilesUnder(t, filepath.Join(repo, ".git")); len(locks) != 0 {
			t.Errorf("follow session: lock files under .git: %v", locks)
		}
		if digest, listing := digestTree(t, filepath.Join(repo, ".planning")); digest != base.planningDigest {
			t.Errorf("follow session: .planning digest changed:\nbefore:\n%s\nafter:\n%s", base.planningListing, listing)
		}
	})

	// The measured rounds are the same proof for this phase's two new
	// operations — the recap's measured side (a LOC traversal and a git-state
	// count) and a configured command run — driven as interactive sessions,
	// because that is where both live: the measured refresh is what entering
	// the recap starts, and the run keys are bound only on its root frame.
	//
	// The configuration the run round needs is written here, before this
	// fixture's own baseline and never committed. It has to be in the tree at
	// all because the loader reads the project root's ConfigFileName and there
	// is no flag or environment variable that points elsewhere; it must be
	// written before snapshotState and stay untracked, because a fixture that
	// appeared after the baseline or one that entered git's index would change
	// the state these assertions compare. The command it declares prints and
	// does nothing else — a command that wrote would make the round meaningless.
	writeBuildConfig(t, repo, []string{"/bin/sh", "-c", "echo efx-next-command-ran"})
	base = snapshotState(t, repo)

	t.Run("recap measured", func(t *testing.T) {
		s := startPTY(t, repo)
		driveToRecap(t, s)
		// "counted" is the Measured section's own marker, and its rows render
		// only once the traversal and the git count have produced values: a
		// wait on it is a wait on the measured side having run.
		s.waitForOutput(t, "counted", ptyWait)
		if _, err := io.WriteString(s.stdin, "q"); err != nil {
			t.Fatalf("write q: %v", err)
		}
		if code := s.waitExit(t, ptyWait); code != 0 {
			t.Fatalf("exit = %d, want 0", code)
		}
		base = assertOneShotUntouched(t, repo, base, "recap measured")
	})

	t.Run("configured command run", func(t *testing.T) {
		s := startPTY(t, repo)
		driveToRecap(t, s)

		mark := s.mark()
		if _, err := io.WriteString(s.stdin, "B"); err != nil {
			t.Fatalf("write B: %v", err)
		}
		// The completed run's own line is what attributes the round to a
		// command that actually executed: it appears only once the result has
		// landed, and the command it describes writes nothing.
		waitForOutputPast(t, s, mark, "build: 0 errors", ptyWait)

		if _, err := io.WriteString(s.stdin, "q"); err != nil {
			t.Fatalf("write q: %v", err)
		}
		if code := s.waitExit(t, ptyWait); code != 0 {
			t.Fatalf("exit = %d, want 0", code)
		}
		base = assertOneShotUntouched(t, repo, base, "configured command run")
	})
}
