package test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// refreshBudget is the ROADMAP's ~1 s refresh budget with margin: a false
// negative here is worse than a slow test, so the waits are generous.
const refreshBudget = 3 * time.Second

// quietPeriod is how long the test listens for a second line before asserting
// an exact count. It must exceed the debounce window plus the fingerprint and
// extraction forks by a wide margin.
const quietPeriod = 1500 * time.Millisecond

// nextEnvelope reads the next stdout line, asserts that exactly one complete
// newline-terminated JSON object came out of one refresh (no zero-length line
// between emissions), and returns it decoded.
func nextEnvelope(t *testing.T, c *child) map[string]any {
	t.Helper()
	line := c.nextLine(t, refreshBudget)
	if line == "" {
		t.Fatal("the scanner yielded a zero-length line: each refresh must be exactly one newline-terminated object")
	}
	var envelope map[string]any
	if err := json.Unmarshal([]byte(line), &envelope); err != nil {
		t.Fatalf("line %q is not a complete JSON object: %v", line, err)
	}
	return envelope
}

// noRefreshWithin asserts that no further line arrives during the quiet period
// and that the follower is still alive at the end of it.
func noRefreshWithin(t *testing.T, c *child, quiet time.Duration) {
	t.Helper()
	c.noLineWithin(t, quiet)
}

func countOf(t *testing.T, envelope map[string]any) int {
	t.Helper()
	raw, ok := envelope["count"].(float64)
	if !ok {
		t.Fatalf("envelope has no numeric count: %v", envelope)
	}
	return int(raw)
}

// refsContain reports whether one of the envelope's commits carries want as an
// exact ref name. Decorations arrive as "HEAD -> main", "tag: rel/v2" or
// "feature/two"; the prefixes are stripped and the remainder compared exactly,
// so feature/two can never be satisfied by feature/two-longer.
func refsContain(t *testing.T, envelope map[string]any, want string) bool {
	t.Helper()
	commits, ok := envelope["commits"].([]any)
	if !ok {
		t.Fatalf("envelope has no commits array: %v", envelope)
	}
	for _, raw := range commits {
		commit, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("commit entry is not an object: %v", raw)
		}
		refs, ok := commit["refs"].([]any)
		if !ok {
			continue
		}
		for _, r := range refs {
			name, ok := r.(string)
			if !ok {
				continue
			}
			name = strings.TrimPrefix(name, "HEAD -> ")
			name = strings.TrimPrefix(name, "tag: ")
			if name == want {
				return true
			}
		}
	}
	return false
}

// TestFollowNestedRefNamespacesRefresh is the LOG-02 regression proof for refs
// whose namespace directory already exists when the follower starts (or is
// created while it runs). fsnotify's kqueue backend never enumerates a
// directory it discovers inside another watch, so before this fix a branch or
// tag named feature/two in a repository that already had refs/heads/feature/
// produced zero refreshes while the process reported healthy.
func TestFollowNestedRefNamespacesRefresh(t *testing.T) {
	t.Run("pre-existing-branch-namespace", func(t *testing.T) {
		repo := newTempRepo(t)
		// The namespace must predate the follower: this is the shape that was
		// silently unwatched.
		gitAt(t, repo, "branch", "feature/one")

		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c) // readiness: registration is done

		gitAt(t, repo, "branch", "feature/two")
		second := nextEnvelope(t, c)
		if !refsContain(t, second, "feature/two") {
			t.Errorf("the refresh after `git branch feature/two` does not carry feature/two in its commit refs: %v", second["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)

		gitAt(t, repo, "branch", "feature/three")
		third := nextEnvelope(t, c)
		if !refsContain(t, third, "feature/three") {
			t.Errorf("the refresh after `git branch feature/three` does not carry feature/three in its commit refs: %v", third["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)
	})

	t.Run("pre-existing-tag-namespace", func(t *testing.T) {
		repo := newTempRepo(t)
		gitAt(t, repo, "tag", "rel/v1")

		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c)

		gitAt(t, repo, "tag", "rel/v2")
		second := nextEnvelope(t, c)
		if !refsContain(t, second, "rel/v2") {
			t.Errorf("the refresh after `git tag rel/v2` does not carry rel/v2 in its commit refs: %v", second["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)
	})

	t.Run("runtime-created-namespace", func(t *testing.T) {
		repo := newTempRepo(t)
		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c)

		// `hot/new` creates refs/heads/hot and the ref in one command: the
		// refresh here comes from the Create event on refs/heads, and that same
		// event is the only chance to extend coverage to the new namespace.
		gitAt(t, repo, "branch", "hot/new")
		first := nextEnvelope(t, c)
		if !refsContain(t, first, "hot/new") {
			t.Errorf("the refresh after `git branch hot/new` does not carry hot/new in its commit refs: %v", first["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)

		// The proof that coverage was extended: a write inside the namespace now
		// produces exactly one more refresh, with no restart. This is the case
		// the verification probe measured as delta=0.
		gitAt(t, repo, "branch", "hot/again")
		second := nextEnvelope(t, c)
		if !refsContain(t, second, "hot/again") {
			t.Errorf("the refresh after `git branch hot/again` does not carry hot/again in its commit refs: %v", second["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)
	})

	// CR-01: a namespace directory that git removes (the last ref in it was
	// deleted, so the now-empty directory is pruned) and then recreates must be
	// covered again. fsnotify drops the kernel registration with the directory;
	// an in-memory record that still names it turns every later write inside the
	// recreated directory into a silent no-event for the rest of the session.
	t.Run("recreated-namespace", func(t *testing.T) {
		repo := newTempRepo(t)
		// The namespace is part of the declared watch set at startup: it is the
		// Build-time list that must not be trusted after the directory is gone.
		gitAt(t, repo, "branch", "feature/one")

		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c) // readiness: registration is done

		gitAt(t, repo, "branch", "-D", "feature/one")
		nextEnvelope(t, c)
		noRefreshWithin(t, c, quietPeriod)

		gitAt(t, repo, "branch", "feature/two")
		second := nextEnvelope(t, c)
		if !refsContain(t, second, "feature/two") {
			t.Errorf("the refresh after recreating the namespace with `git branch feature/two` does not carry feature/two: %v", second["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)

		// The falsifiable half: these writes are observable only if the
		// recreated directory was re-added to the kernel watch set.
		gitAt(t, repo, "branch", "feature/three")
		third := nextEnvelope(t, c)
		if !refsContain(t, third, "feature/three") {
			t.Errorf("the refresh after `git branch feature/three` does not carry feature/three: "+
				"the recreated namespace was never re-covered: %v", third["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)

		gitAt(t, repo, "branch", "feature/four")
		fourth := nextEnvelope(t, c)
		if !refsContain(t, fourth, "feature/four") {
			t.Errorf("the refresh after `git branch feature/four` does not carry feature/four: %v", fourth["commits"])
		}
	})

	// CR-01, runtime half: the same deletion-and-recreation sequence for a
	// namespace that only entered the watch set at runtime.
	t.Run("recreated-runtime-namespace", func(t *testing.T) {
		repo := newTempRepo(t)
		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c)

		gitAt(t, repo, "branch", "hot/new")
		nextEnvelope(t, c)
		noRefreshWithin(t, c, quietPeriod)

		gitAt(t, repo, "branch", "-D", "hot/new")
		nextEnvelope(t, c)
		noRefreshWithin(t, c, quietPeriod)

		gitAt(t, repo, "branch", "hot/other")
		second := nextEnvelope(t, c)
		if !refsContain(t, second, "hot/other") {
			t.Errorf("the refresh after recreating the runtime namespace with `git branch hot/other` does not carry hot/other: %v", second["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)

		gitAt(t, repo, "branch", "hot/third")
		third := nextEnvelope(t, c)
		if !refsContain(t, third, "hot/third") {
			t.Errorf("the refresh after `git branch hot/third` does not carry hot/third: "+
				"the recreated runtime namespace was never re-covered: %v", third["commits"])
		}
	})
}

// TestFollowNamespaceCreatedWithItsChildrenRefresh is the CR-02 regression
// proof: a namespace directory created together with its own children in one
// git command is covered only one level deep unless the runtime path walks the
// subtree, so every later write below that level is invisible for the rest of
// the session.
func TestFollowNamespaceCreatedWithItsChildrenRefresh(t *testing.T) {
	t.Run("branch-namespace", func(t *testing.T) {
		repo := newTempRepo(t)
		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c) // readiness: registration is done

		// One command creates refs/heads/hot, refs/heads/hot/sub and the ref:
		// the Create event names only the first level.
		gitAt(t, repo, "branch", "hot/sub/one")
		first := nextEnvelope(t, c)
		if !refsContain(t, first, "hot/sub/one") {
			t.Errorf("the refresh after `git branch hot/sub/one` does not carry hot/sub/one: %v", first["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)

		// The falsifiable half: these writes are observable only if the
		// descendant directory was added too.
		gitAt(t, repo, "branch", "hot/sub/two")
		second := nextEnvelope(t, c)
		if !refsContain(t, second, "hot/sub/two") {
			t.Errorf("the refresh after `git branch hot/sub/two` does not carry hot/sub/two: "+
				"the namespace's descendant was never covered: %v", second["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)

		gitAt(t, repo, "branch", "hot/sub/three")
		third := nextEnvelope(t, c)
		if !refsContain(t, third, "hot/sub/three") {
			t.Errorf("the refresh after `git branch hot/sub/three` does not carry hot/sub/three: %v", third["commits"])
		}
	})

	t.Run("remote-tracking-namespace", func(t *testing.T) {
		repo := newTempRepo(t)
		sha := strings.TrimSpace(gitAt(t, repo, "rev-parse", "HEAD"))
		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c)

		// A fetch writes refs/remotes/origin and its refs together. When
		// refs/remotes/origin predates the follower the build-time walk covers
		// it (which is why the suite passed); this is the first-fetch shape.
		gitAt(t, repo, "update-ref", "refs/remotes/origin/main", sha)
		first := nextEnvelope(t, c)
		if !refsContain(t, first, "origin/main") {
			t.Errorf("the refresh after creating refs/remotes/origin/main does not carry origin/main: %v", first["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)

		gitAt(t, repo, "update-ref", "refs/remotes/origin/dev", sha)
		second := nextEnvelope(t, c)
		if !refsContain(t, second, "origin/dev") {
			t.Errorf("the refresh after creating refs/remotes/origin/dev does not carry origin/dev: "+
				"the remote-tracking namespace was never covered: %v", second["commits"])
		}
		noRefreshWithin(t, c, quietPeriod)

		gitAt(t, repo, "update-ref", "refs/remotes/origin/next", sha)
		third := nextEnvelope(t, c)
		if !refsContain(t, third, "origin/next") {
			t.Errorf("the refresh after creating refs/remotes/origin/next does not carry origin/next: %v", third["commits"])
		}
	})
}

// TestFollowLinkedWorktreeCoversCommonRefs is the truth-#5 gap-closure proof:
// inside a linked worktree `git.Discover` resolves
// <main>/.git/worktrees/<name> — whose refs/ is EMPTY — while every branch and
// tag the user creates is written into the SHARED common dir
// <main>/.git/refs/.... A watch set rooted at the worktree's git dir alone
// therefore opens a healthy-looking stream that never refreshes (LOG-02).
func TestFollowLinkedWorktreeCoversCommonRefs(t *testing.T) {
	repo := newTempRepo(t)
	wt := filepath.Join(t.TempDir(), "wt")
	gitAt(t, repo, "worktree", "add", "-q", "-b", "wtbranch", wt)

	// A namespace in the SHARED ref tree, created before the follower starts:
	// the pre-existing-namespace shape, now on the common root.
	createBranch(t, wt, "feature/one")

	c := startChild(t, wt, "log", "--follow", "--json")
	opening := nextEnvelope(t, c)
	head := strings.TrimSpace(gitAt(t, wt, "rev-parse", "HEAD"))
	if got := opening["head"]; got != head {
		t.Fatalf("opening head = %v, want the worktree's own HEAD %s: the stream must be rooted in the worktree", got, head)
	}

	// 1. A branch in the shared ref namespace: written to the common dir, which
	// the worktree's own git dir does not contain.
	createBranch(t, wt, "shared")
	second := nextEnvelope(t, c)
	if !refsContain(t, second, "shared") {
		t.Errorf("the refresh after `git branch shared` in the worktree does not carry shared in its commit refs: %v", second["commits"])
	}
	noRefreshWithin(t, c, quietPeriod)

	// 2. The 01-04 x 01-05 interaction: a branch inside a namespace of the
	// common root that already existed when the follower started.
	createBranch(t, wt, "feature/two")
	third := nextEnvelope(t, c)
	if !refsContain(t, third, "feature/two") {
		t.Errorf("the refresh after `git branch feature/two` in the worktree does not carry feature/two in its commit refs: %v", third["commits"])
	}
	noRefreshWithin(t, c, quietPeriod)

	// 3. A commit made in the worktree: the per-worktree git dir (index,
	// COMMIT_EDITMSG, logs/HEAD, HEAD) must stay covered alongside the common
	// dir the refs live in.
	commit(t, wt, "worktree commit")
	newHead := strings.TrimSpace(gitAt(t, wt, "rev-parse", "HEAD"))
	fourth := nextEnvelope(t, c)
	if got := fourth["head"]; got != newHead {
		t.Errorf("after a commit in the worktree head = %v, want %s", got, newHead)
	}
	if got := countOf(t, fourth); got != 2 {
		t.Errorf("after one worktree commit count = %d, want 2", got)
	}
	noRefreshWithin(t, c, quietPeriod)

	// The per-worktree git dir legitimately has no refs/heads (its refs live in
	// the common dir), so that absence must be skipped silently rather than
	// announced on every worktree run (T-05-04).
	if stderr := c.stderrText(); strings.Contains(stderr, "watch diagnostic:") {
		t.Errorf("a linked worktree produced a watch diagnostic: %q", stderr)
	}
}

// TestFollowDegradedWatchSetIsVisible is the D-12 visibility proof: a
// repository whose ref directories cannot be watched must not look like a
// healthy idle log. refs/heads is packed away and removed, so the watch set is
// genuinely degraded; the stream still opens and stderr names what is missing.
func TestFollowDegradedWatchSetIsVisible(t *testing.T) {
	repo := newTempRepo(t)
	// Packing first keeps the repository usable with the loose-ref directory
	// gone, so the stream still opens — the point is that the degradation is
	// announced before the opening envelope, not hidden behind it.
	gitAt(t, repo, "pack-refs", "--all")
	heads := filepath.Join(repo, ".git", "refs", "heads")
	if err := os.RemoveAll(heads); err != nil {
		t.Fatalf("remove %s: %v", heads, err)
	}

	c := startChild(t, repo, "log", "--follow", "--json")
	opening := nextEnvelope(t, c)
	if opening["head"] == nil {
		t.Fatal("opening head is null although packed-refs still holds the branch")
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		stderr := c.stderrText()
		if strings.Contains(stderr, "watch diagnostic:") && strings.Contains(stderr, "refs/heads") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("stderr still does not contain a watch diagnostic naming refs/heads after 2s: %q", stderr)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestFollowEmitsExactlyOneLinePerCommit is the exactly-one-refresh proof:
// deltas are counted against the opening snapshot line, which is the
// readiness signal emitted after the watch set was registered.
func TestFollowEmitsExactlyOneLinePerCommit(t *testing.T) {
	repo := newTempRepo(t)
	c := startChild(t, repo, "log", "--follow", "--json")

	opening := nextEnvelope(t, c)
	if got := opening["schemaVersion"]; got != float64(1) {
		t.Fatalf("opening schemaVersion = %v, want 1", got)
	}
	if got := countOf(t, opening); got != 1 {
		t.Fatalf("opening count = %d, want 1 (the harness repository has one commit)", got)
	}
	if opening["head"] == nil {
		t.Fatal("opening head is null for a repository with one commit")
	}

	commit(t, repo, "second")
	second := nextEnvelope(t, c)
	if got := countOf(t, second); got != 2 {
		t.Errorf("after one commit count = %d, want 2", got)
	}
	noRefreshWithin(t, c, quietPeriod) // exactly one line, not "at least one"

	commit(t, repo, "third")
	third := nextEnvelope(t, c)
	if got := countOf(t, third); got != 3 {
		t.Errorf("after a second commit count = %d, want 3", got)
	}
	noRefreshWithin(t, c, quietPeriod) // the process observed both, without restarting
}

func TestFollowBranchCheckoutAndTagEachEmitExactlyOneLine(t *testing.T) {
	repo := newTempRepo(t)
	c := startChild(t, repo, "log", "--follow", "--json")
	nextEnvelope(t, c)

	createBranch(t, repo, "topic")
	nextEnvelope(t, c)
	noRefreshWithin(t, c, quietPeriod)

	checkout(t, repo, "topic")
	nextEnvelope(t, c)
	noRefreshWithin(t, c, quietPeriod)

	tag(t, repo, "v1")
	nextEnvelope(t, c)
	noRefreshWithin(t, c, quietPeriod)
}

func TestFollowWorkingTreeSaveEmitsNothing(t *testing.T) {
	repo := newTempRepo(t)
	c := startChild(t, repo, "log", "--follow", "--json")
	nextEnvelope(t, c)

	saveWorkingTreeFile(t, repo)
	noRefreshWithin(t, c, quietPeriod)
}

func TestFollowGCSurvivesWithNoRefresh(t *testing.T) {
	repo := newTempRepo(t)
	c := startChild(t, repo, "log", "--follow", "--json")
	nextEnvelope(t, c)

	gitGC(t, repo)
	noRefreshWithin(t, c, quietPeriod)

	// gc must not kill the watcher: the next real change is still observed.
	commit(t, repo, "after gc")
	nextEnvelope(t, c)
	noRefreshWithin(t, c, quietPeriod)
}

func TestFollowDetachedAndUnbornHeadStayAlive(t *testing.T) {
	t.Run("detached", func(t *testing.T) {
		repo := newTempRepo(t)
		sha := strings.TrimSpace(gitAt(t, repo, "rev-parse", "HEAD"))
		checkout(t, repo, sha)

		c := startChild(t, repo, "log", "--follow", "--json")
		opening := nextEnvelope(t, c)
		if opening["head"] == nil {
			t.Fatal("opening head is null for a detached HEAD with one commit")
		}

		commit(t, repo, "detached commit")
		nextEnvelope(t, c)
		noRefreshWithin(t, c, quietPeriod)
	})

	t.Run("unborn", func(t *testing.T) {
		repo := newUnbornRepo(t)
		c := startChild(t, repo, "log", "--follow", "--json")

		// Empty input: a fresh repository with an unborn HEAD starts
		// successfully and its opening line is an envelope with head null and
		// count 0 — reading <gitdir>/HEAD succeeded with zero refs.
		opening := nextEnvelope(t, c)
		if opening["head"] != nil {
			t.Errorf("unborn opening head = %v, want null", opening["head"])
		}
		if got := countOf(t, opening); got != 0 {
			t.Errorf("unborn opening count = %d, want 0", got)
		}
		noRefreshWithin(t, c, quietPeriod)

		commit(t, repo, "first")
		after := nextEnvelope(t, c)
		if after["head"] == nil {
			t.Error("head is still null after the first commit")
		}
		if got := countOf(t, after); got != 1 {
			t.Errorf("after the first commit count = %d, want 1", got)
		}
	})
}

// TestFollowTextStreamsOnlyToATerminal pins the D-11 contract and the
// Profile.Terminal key link: text --follow without a terminal is an explicit
// error naming --json, and it must key on terminal-ness, not on colour.
func TestFollowTextStreamsOnlyToATerminal(t *testing.T) {
	repo := newTempRepo(t)
	for _, args := range [][]string{
		{"log", "--follow"},
		{"log", "--follow", "--color=always"},
	} {
		stdout, stderr, code := runEf(t, repo, args...)
		if code == 0 {
			t.Errorf("%v with stdout redirected: exit code 0, want non-zero", args)
		}
		if !strings.Contains(string(stderr), "--json") {
			t.Errorf("%v with stdout redirected: stderr does not name --json: %q", args, stderr)
		}
		if len(stdout) != 0 {
			t.Errorf("%v with stdout redirected: wrote %q to stdout, want nothing", args, stdout)
		}
	}
}

// TestFollowWatcherDeathIsLoud exercises D-12 with the git-shim trigger: a
// shim on the child's PATH delegates to the real git while the sentinel is
// absent and fails once it exists. Creating the sentinel inside the git dir is
// both a Create event in a watched directory (which arms the debounce) and the
// cause of the next for-each-ref failing, so the failure surfaces through
// onTick's fingerprint error and terminates the follower.
func TestFollowWatcherDeathIsLoud(t *testing.T) {
	repo := newTempRepo(t)
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("look up git: %v", err)
	}

	shimDir := t.TempDir()
	sentinel := filepath.Join(repo, ".git", "efx-next-fail")
	shim := filepath.Join(shimDir, "git")
	script := "#!/bin/sh\n" +
		"if [ -e " + shellQuote(sentinel) + " ]; then\n" +
		"  echo 'efx-next-test git shim is failing on purpose' >&2\n" +
		"  exit 1\n" +
		"fi\n" +
		"exec " + shellQuote(realGit) + " \"$@\"\n"
	if err := os.WriteFile(shim, []byte(script), 0o755); err != nil {
		t.Fatalf("write shim: %v", err)
	}

	env := []string{"PATH=" + shimDir + string(os.PathListSeparator) + os.Getenv("PATH")}
	c := startChildEnv(t, repo, env, "log", "--follow", "--json")
	nextEnvelope(t, c) // readiness: registration is done, the shim is in place

	if err := os.WriteFile(sentinel, []byte("x"), 0o644); err != nil {
		t.Fatalf("write sentinel: %v", err)
	}

	final := nextEnvelope(t, c)
	message, ok := final["error"].(string)
	if !ok {
		t.Fatalf("the final line is not an error object: %v", final)
	}
	if message == "" {
		t.Error("the final error object carries an empty message")
	}

	if code := c.exitCode(t); code == 0 {
		t.Error("watcher death exited 0, want non-zero")
	}
	if stderr := c.stderrText(); !strings.Contains(stderr, "shim is failing on purpose") {
		t.Errorf("stderr does not carry the failure: %q", stderr)
	}
}

// shellQuote single-quotes a string for /bin/sh, so a temp path containing a
// quote or a space cannot break the shim.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
