package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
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
// read-only child environment, in the process working directory (used by
// Discover and HeadSHA, which read the repository the user is standing in).
// There is never a shell, so an argument can never be re-parsed (Pitfall 12).
// It returns stdout, stderr and the process error separately so callers can
// classify by exit code and message.
func runGit(ctx context.Context, args ...string) (stdout, stderr []byte, err error) {
	return runGitIn(ctx, "", args...)
}

// runGitIn is runGit with an explicit working directory: the operations that
// were handed a gitDir (Extract, RefsList) run there, so they read exactly the
// repository discovery resolved — not whatever directory the process happens
// to be in. Verified to work for a plain repository's gitDir and for a linked
// worktree's gitDir alike; git log and for-each-ref need no working tree.
func runGitIn(ctx context.Context, dir string, args ...string) (stdout, stderr []byte, err error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = gitEnv()
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return out.Bytes(), errBuf.Bytes(), err
}

// gitStream is a git process whose stdin and stdout stay pipes owned by the
// caller instead of buffers filled and returned: the two long-lived traversals
// in this package (a whole tree, and a batch of object contents) stream, so
// neither has to hold its output in memory all at once.
//
// stderr is collected by cmd's own copy goroutine, which does not finish until
// the pipe reaches EOF; Wait is what guarantees that. The buffer is therefore
// only read through wrap and stderrText, and only after wait has returned —
// describe exists for the window before that.
type gitStream struct {
	cmd    *exec.Cmd
	argv   []string
	where  string
	stdin  io.WriteCloser
	stdout io.ReadCloser
	stderr bytes.Buffer
}

// startGitIn is the streaming sibling of runGitIn: same context, same explicit
// working directory, same argv discipline, but it hands back a running process
// and its pipes rather than a finished buffer.
//
// It is the only way this package may start git besides runGitIn, and that is
// the point. The seam owns gitEnv(), so a caller that builds its own command
// instead of coming through here silently loses GIT_OPTIONAL_LOCKS=0,
// GIT_PAGER=cat and GIT_TERMINAL_PROMPT=0 — the read-only promise — with no
// compile error and no failing test to say so.
//
// The caller owns the returned stream and must reap it with wait; the pipes
// must be drained (or closed) before that, because Wait closes them underneath
// any reader still holding them.
func startGitIn(ctx context.Context, dir string, args ...string) (*gitStream, error) {
	if len(args) == 0 {
		return nil, errors.New("git: no arguments given")
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = gitEnv()
	s := &gitStream{cmd: cmd, argv: args, where: dir}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", s.describe(), err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		stdin.Close()
		return nil, fmt.Errorf("%s: %w", s.describe(), err)
	}
	cmd.Stderr = &s.stderr
	if err := cmd.Start(); err != nil {
		stdin.Close()
		stdout.Close()
		return nil, fmt.Errorf("%s: %w", s.describe(), err)
	}
	s.stdin, s.stdout = stdin, stdout
	return s, nil
}

// describe names the process for an error message. It never touches stderr, so
// it is safe to call while the process is still running.
func (s *gitStream) describe() string {
	name := "git " + strings.Join(s.argv, " ")
	if s.where == "" {
		return name
	}
	return name + " in " + s.where
}

// stderrText is git's diagnostics, trimmed. Call it only after wait: until the
// process is reaped, cmd's copy goroutine is still writing to the buffer.
func (s *gitStream) stderrText() string {
	return strings.TrimSpace(s.stderr.String())
}

// wrap decorates err with the process it came from and whatever git wrote to
// stderr. Like stderrText, it is only valid after wait.
func (s *gitStream) wrap(err error) error {
	if err == nil {
		return nil
	}
	if text := s.stderrText(); text != "" {
		return fmt.Errorf("%s: %w: %s", s.describe(), err, text)
	}
	return fmt.Errorf("%s: %w", s.describe(), err)
}

// wait reaps the process and reports a non-zero exit with git's stderr
// attached. The caller must be done reading s.stdout before calling it.
func (s *gitStream) wait() error {
	return s.wrap(s.cmd.Wait())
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
//
// maxCommits counts commits, not rendered lines: raccord (continuation) lines
// are extra and may push len(lines) past maxCommits. Callers never index rows
// as if they were commits — windowing happens on the parsed commits.
func Extract(ctx context.Context, gitDir string, maxCommits int, token string) ([]string, error) {
	stdout, stderr, err := runGitIn(ctx, gitDir, LogArgs(token, maxCommits)...)
	if err != nil {
		return nil, fmt.Errorf("git log in %s: %w: %s", gitDir, err, strings.TrimSpace(string(stderr)))
	}
	lines := strings.Split(string(stdout), "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines, nil
}
