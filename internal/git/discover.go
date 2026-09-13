// Package git is the adapter tier: the only package in efx-next that executes
// the system git binary, and the only one that touches .git at all. Every
// invocation goes through the shared read-only child environment in log.go,
// and no git subcommand that writes is ever invoked (ROBUST-04).
package git

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// ErrNotARepo reports that the working directory is not inside a git
// repository. cmd/efx-next maps it to a stderr message and exit 1 (D-09).
var ErrNotARepo = errors.New("not a git repository")

// Discover returns the absolute path of the git directory of the repository
// containing the working directory, via `git rev-parse --absolute-git-dir`.
//
// The git binary is the only authority on repository discovery: it handles
// GIT_DIR, linked worktrees, submodules, bare repositories and core.worktree.
// We never walk up from os.Getwd() looking for a .git entry.
func Discover(ctx context.Context) (string, error) {
	stdout, stderr, err := runGit(ctx, "rev-parse", "--absolute-git-dir")
	if err != nil {
		if isExitCode(err, 128) && strings.Contains(string(stderr), "not a git repository") {
			return "", ErrNotARepo
		}
		return "", fmt.Errorf("git rev-parse --absolute-git-dir: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(stdout)), nil
}

// CommonDir returns the absolute path of the shared git directory that holds
// the repository's refs, via `git rev-parse --git-common-dir`.
//
// The git binary is again the authority: `--git-common-dir` honours GIT_DIR and
// GIT_COMMON_DIR exactly as `--absolute-git-dir` does (T-05-05). In an ordinary
// checkout it names the same directory Discover returns; inside a linked
// worktree Discover answers <main>/.git/worktrees/<name> — whose refs/ is empty
// — while this answers the ancestor <main>/.git, which is where every branch
// and tag the worktree creates is actually written. Watching only the first
// root is the silent stall LOG-02 forbids.
//
// Absolutisation: git prints a path RELATIVE to the process working directory
// (".git" at the repository root, "../.git" in a subdirectory) in an ordinary
// checkout, and an absolute one in a linked worktree, so filepath.Abs is the
// correct and sufficient normalisation. --path-format=absolute is deliberately
// NOT used: it would add a git >= 2.31 precondition for no benefit here.
//
// This function does NOT resolve symlinks. On macOS `--absolute-git-dir`
// returns the realpath (/private/var/...) while the absolutised answer here
// keeps the spelling it was given (/var/...); canonicalising the two into one
// identity is internal/watch's policy, because only the watch tier must decide
// whether two spellings name one directory.
func CommonDir(ctx context.Context) (string, error) {
	stdout, stderr, err := runGit(ctx, "rev-parse", "--git-common-dir")
	if err != nil {
		if isExitCode(err, 128) && strings.Contains(string(stderr), "not a git repository") {
			return "", ErrNotARepo
		}
		return "", fmt.Errorf("git rev-parse --git-common-dir: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	raw := strings.TrimSpace(string(stdout))
	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", fmt.Errorf("git rev-parse --git-common-dir: absolutise %q: %w", raw, err)
	}
	return filepath.Clean(abs), nil
}

// HeadSHA returns the SHA of the commit HEAD resolves to, in the repository
// containing the process working directory. ok is false in an unborn
// repository (a fresh `git init` with no commits yet) — a valid state reported
// as head: null, never an error (D-09).
func HeadSHA(ctx context.Context) (sha string, ok bool, err error) {
	return HeadSHAIn(ctx, "")
}

// HeadSHAIn is HeadSHA resolved in an explicit directory: "" keeps the process
// working directory, while a git directory makes the answer independent of
// where the process happens to stand. The follower is handed a git directory
// rather than a working directory, so it must resolve HEAD there — reading
// HEAD from an unrelated repository would label a window with the wrong
// commit.
//
// The -q flag is mandatory: `git rev-parse --verify HEAD` without it writes
// "fatal: Needed a single revision" to stderr and exits 128 in an unborn
// repository, which would corrupt the machine-readable output.
func HeadSHAIn(ctx context.Context, dir string) (sha string, ok bool, err error) {
	stdout, stderr, err := runGitIn(ctx, dir, "rev-parse", "-q", "--verify", "HEAD")
	if err != nil {
		if isExitCode(err, 1) {
			// Silent exit 1 is precisely "HEAD does not resolve yet".
			return "", false, nil
		}
		return "", false, fmt.Errorf("git rev-parse -q --verify HEAD: %w: %s", err, strings.TrimSpace(string(stderr)))
	}
	return strings.TrimSpace(string(stdout)), true, nil
}
