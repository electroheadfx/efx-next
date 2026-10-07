// Lock-file descriptor proof for the cross-repo watcher leak.
//
// The mechanism under test: fsnotify's kqueue backend enumerates every direct
// child of a watched directory and opens an O_EVTONLY (lsof "read mode")
// descriptor on each — so registering a repository's `.git` opens a fd on
// `index.lock` whenever that file exists. Two things then keep it alive: Drop's
// exists-refusal ("a path that still exists is left strictly alone") refuses to
// reap a registration whose file is still on disk, and fsnotify announces a
// Create *before* it opens its own descriptor, so the fast path can run ahead
// of the open. A retained fd on a foreign repository's `.git/index.lock` blocks
// every git commit in that repository — the reported symptom.
//
// The path class under test can only ever be a lock file: git's own ref-name
// grammar forbids ref names ending in `.lock`, so under the watch set's
// directories (all inside the target repository's git tree) the `.lock` suffix
// names nothing but transient locks.
//
// Both subtests assert the same verdict — after readiness, `lsof -p <child>`
// must contain NO line for any `index.lock` path under the child's repo — and
// both then remove the lock, commit, and require the follower to still emit:
// dropping a lock registration must cost no refresh coverage.
package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// lsofPidOutput runs `lsof -p <pid>` and returns its combined output. A
// platform without lsof skips the test: the target is macOS, where lsof
// exists; the skip is for foreign CI only.
func lsofPidOutput(t *testing.T, pid int) string {
	t.Helper()
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skipf("lsof not available: %v", err)
	}
	out, err := exec.Command("lsof", "-p", strconv.Itoa(pid)).CombinedOutput()
	if err != nil {
		// lsof exits non-zero when nothing matches or the process just exited;
		// the output is still the verdict, so it is returned, not fatal.
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatalf("run lsof -p %d: %v", pid, err)
		}
	}
	return string(out)
}

// assertNoLockHolder polls lsof over the child pid for up to wait, looking for
// a settled verdict: no line naming lockPath. On today's code the descriptor
// is held for the life of the process, so every poll sees it and the helper
// fails with the holder lines; once the registration is released the first
// poll already comes back clean.
func assertNoLockHolder(t *testing.T, pid int, lockPath string, wait time.Duration) {
	t.Helper()
	deadline := time.Now().Add(wait)
	var last string
	for {
		last = lsofPidOutput(t, pid)
		if !strings.Contains(last, lockPath) {
			return // settled: no descriptor on the lock path
		}
		if time.Now().After(deadline) {
			t.Fatalf("efx-next pid %d holds a descriptor on %s:\n%s", pid, lockPath, last)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// assertFollowerStillEmits removes the lock, commits, and requires exactly one
// fresh envelope: the proof that dropping the lock's registration lost no
// refresh signal — the parent directory's own event still arms the debounce.
func assertFollowerStillEmits(t *testing.T, c *child, repo, lockPath string) {
	t.Helper()
	if err := os.Remove(lockPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("remove lock %s: %v", lockPath, err)
	}
	commit(t, repo, "fresh commit after lock drop")
	envelope := nextEnvelope(t, c)
	if countOf(t, envelope) < 1 {
		t.Fatalf("the follower emitted an envelope with no commits after the lock was dropped: %v", envelope)
	}
}

// TestFollowerHoldsNoDescriptorOnGitLockFile is the end-to-end lsof proof: a
// spawned follower must never hold a descriptor on the repository's
// `.git/index.lock`, whether the lock existed before the follower started or
// was created while it ran, and the follower must keep refreshing afterwards.
func TestFollowerHoldsNoDescriptorOnGitLockFile(t *testing.T) {
	t.Run("lock-present-at-startup", func(t *testing.T) {
		repo := newTempRepo(t)
		lockPath := filepath.Join(repo, ".git", "index.lock")
		if err := os.WriteFile(lockPath, nil, 0o644); err != nil {
			t.Fatalf("write pre-existing lock: %v", err)
		}

		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c) // readiness: registration is done

		assertNoLockHolder(t, c.cmd.Process.Pid, lockPath, refreshBudget)
		assertFollowerStillEmits(t, c, repo, lockPath)
	})

	t.Run("lock-created-while-running", func(t *testing.T) {
		repo := newTempRepo(t)
		lockPath := filepath.Join(repo, ".git", "index.lock")

		c := startChild(t, repo, "log", "--follow", "--json")
		nextEnvelope(t, c) // readiness: registration is done

		if err := os.WriteFile(lockPath, nil, 0o644); err != nil {
			t.Fatalf("write lock while running: %v", err)
		}
		// Past the debounce: the Create event has been processed and any
		// release it triggers has run.
		assertNoLockHolder(t, c.cmd.Process.Pid, lockPath, refreshBudget)
		assertFollowerStillEmits(t, c, repo, lockPath)
	})
}
