package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// gitEnv is the child environment for every git invocation in this package.
// Centralizing it here is what makes "no call site can forget" true (T-01-04):
//
//   - GIT_OPTIONAL_LOCKS=0 stops git from taking any optional lock; without it
//     even `git status` refreshes .git/index and creates index.lock, breaking
//     the strictly read-only promise (ROBUST-04).
//   - GIT_PAGER=cat defeats the user's pager.
//   - GIT_TERMINAL_PROMPT=0 never blocks on a credential prompt.
//
// GIT_CONFIG_NOSYSTEM is deliberately NOT set: the user's config and aliases
// are part of the identical-semantics promise.
func gitEnv() []string {
	return append(os.Environ(),
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"GIT_TERMINAL_PROMPT=0",
	)
}

// runGit executes the system git binary with an explicit argv slice and the
// read-only child environment. There is never a shell, so an argument can
// never be re-parsed (Pitfall 12). It returns stdout, stderr and the process
// error separately so callers can classify by exit code and message.
func runGit(ctx context.Context, args ...string) (stdout, stderr []byte, err error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = gitEnv()
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return out.Bytes(), errBuf.Bytes(), err
}

// isExitCode reports whether err is an *exec.ExitError with the given code.
func isExitCode(err error, code int) bool {
	var exitErr *exec.ExitError
	return errors.As(err, &exitErr) && exitErr.ExitCode() == code
}

// Extract runs the bounded extraction (LogArgs) and returns stdout split into
// lines, dropping the single trailing empty element produced by the final
// newline.
//
// maxCommits is always skip+limit: the caller owns the arithmetic, and --skip
// is never passed to git. Git re-derives the graph from wherever its traversal
// starts, so delegating the offset would silently rewrite lane prefixes at the
// page boundary and break the replay-from-root continuity guarantee (D-02).
func Extract(ctx context.Context, gitDir string, maxCommits int, token string) ([]string, error) {
	stdout, stderr, err := runGit(ctx, LogArgs(token, maxCommits)...)
	if err != nil {
		return nil, fmt.Errorf("git log in %s: %w: %s", gitDir, err, strings.TrimSpace(string(stderr)))
	}
	lines := strings.Split(string(stdout), "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines, nil
}
