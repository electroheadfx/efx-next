package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// ErrNotAWorkTree reports that the directory is inside a git repository that
// has no work tree to describe — a bare repository, or a path under
// <main>/.git/worktrees, where git answers "this operation must be run in a
// work tree" rather than naming a working directory. It is the sentinel the
// working-tree traversals return instead of a bare error, exactly as
// ErrNotARepo is the one Discover returns for a directory that is not a
// repository at all.
var ErrNotAWorkTree = errors.New("not a work tree")

// StatusCounts is the working tree's shape relative to HEAD, as the three
// figures D-11 defines. Each is a whole-number summary of a traversal, never
// the traversal's own bytes: no subprocess output leaves internal/git by this
// route, so no byte a repository produced can reach a renderer.
//
//   - Modified is every path that differs from HEAD — staged ∪ unstaged,
//     deduplicated by path. It is the intuitive "files that moved since the
//     last commit", not the porcelain's index bucket and not its worktree
//     bucket: a path that is staged and then edited again counts once, because
//     git reports it once with both columns set.
//   - Untracked is the count of `??` entries, one per entry: an untracked
//     directory counts once, however many files it holds. That is why no
//     --untracked-files option is passed — porcelain's default already reports
//     a directory as a single entry, and `all` would let an unignored
//     node_modules explode the counter.
//   - Conflicts is the unmerged set: paths git could not reconcile. They are
//     counted here and nowhere else, so a conflict can never be read as a
//     modification. It is a separate field rather than part of Modified for
//     that reason.
type StatusCounts struct {
	Modified  int
	Untracked int
	Conflicts int
}

// WorktreeRoot returns the absolute top level of the work tree containing dir,
// via `git rev-parse --show-toplevel`.
//
// It exists because a git directory is not a working directory. Inside a linked
// worktree (`git worktree add`), `--absolute-git-dir` answers
// <main>/.git/worktrees/<name>, so a root derived as filepath.Dir(gitDir)
// yields <main>/.git/worktrees — a path with no work tree above it, where
// `git status` fails with "this operation must be run in a work tree" and where
// no `.planning/` tree exists. --show-toplevel is git's own answer to "which
// tree is this", and it is correct in an ordinary checkout, in a linked
// worktree and in a subdirectory alike.
//
// The answer is absolutised the way CommonDir absolutises its own: git prints
// an absolute path by default, and a relative one would be relative to the
// directory the traversal ran in (dir), never to this process's working
// directory. Symlinks are not resolved, for CommonDir's reason — only the watch
// tier must decide whether two spellings name one directory.
func WorktreeRoot(ctx context.Context, dir string) (string, error) {
	stdout, stderr, err := runGitIn(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		if isExitCode(err, 128) && strings.Contains(string(stderr), "not a git repository") {
			return "", ErrNotARepo
		}
		if isExitCode(err, 128) && strings.Contains(string(stderr), "must be run in a work tree") {
			return "", ErrNotAWorkTree
		}
		return "", fmt.Errorf("git rev-parse --show-toplevel in %s: %w: %s",
			dir, err, strings.TrimSpace(string(stderr)))
	}
	raw := strings.TrimSpace(string(stdout))
	if !filepath.IsAbs(raw) {
		raw = filepath.Join(dir, raw)
	}
	return filepath.Clean(raw), nil
}

// Status reports the working tree's shape relative to HEAD: the three figures
// D-11 defines (see StatusCounts).
//
// It runs one `git status --porcelain -z` in worktreeRoot and parses the
// NUL-framed stream itself. The -z framing is not cosmetic: it is what makes a
// path containing a newline inert, because no byte of a path can forge an entry
// boundary when the boundary is a NUL. It is also what the rename handling
// below depends on — a rename or copy entry occupies TWO fields (the
// destination, then the source), so the parse walks the fields with an index
// and consumes the second one. A parser that split on lines, or that read the
// fields as a flat list, would count every rename twice.
//
// Read-only, and that promise is load-bearing here: gitEnv sets
// GIT_OPTIONAL_LOCKS=0, without which `git status` refreshes the index and
// advances its mtime, breaking test/readonly_test.go's baseline. No
// --no-optional-locks argument is added: log.go's environment seam is the
// single place that governs this, and a second one here would be a second
// authority for the same rule.
func Status(ctx context.Context, worktreeRoot string) (StatusCounts, error) {
	stdout, stderr, err := runGitIn(ctx, worktreeRoot, "status", "--porcelain", "-z")
	if err != nil {
		if isExitCode(err, 128) && strings.Contains(string(stderr), "must be run in a work tree") {
			return StatusCounts{}, ErrNotAWorkTree
		}
		return StatusCounts{}, fmt.Errorf("git status --porcelain in %s: %w: %s",
			worktreeRoot, err, strings.TrimSpace(string(stderr)))
	}
	return parseStatus(stdout), nil
}

// parseStatus classifies the NUL-framed porcelain v1 stream Status reads.
//
// The two-character XY pair, and never the entry's position, is the
// classification. The unmerged set is a closed list of the seven pairs git
// prints during a merge or rebase; a looser "both characters are in {A,D,U}"
// test would also match AD and DA, which are not unmerged states and would
// misreport a conflict.
func parseStatus(out []byte) StatusCounts {
	fields := bytes.Split(out, []byte{0})
	var counts StatusCounts
	for i := 0; i < len(fields); i++ {
		entry := fields[i]
		// A clean tree yields a single empty field, and the entry that follows
		// a rename is consumed below rather than classified: both are shorter
		// than a status pair and carry no classification.
		if len(entry) < 2 {
			continue
		}
		x, y := entry[0], entry[1]
		switch {
		case x == ' ' && y == ' ':
			// Neither the index nor the work tree moved for this path.
			continue
		case isUnmerged(x, y):
			counts.Conflicts++
		case x == '?' && y == '?':
			counts.Untracked++
		default:
			counts.Modified++
		}
		// A rename or a copy — in either column — is followed by a second field
		// holding the source path. Stepping over it is what keeps one rename at
		// one entry.
		if x == 'R' || x == 'C' || y == 'R' || y == 'C' {
			i++
		}
	}
	return counts
}

// isUnmerged reports whether the XY pair is one of the seven unmerged states
// porcelain v1 prints while a merge, rebase or cherry-pick is unresolved.
func isUnmerged(x, y byte) bool {
	switch string([]byte{x, y}) {
	case "DD", "AU", "UD", "UA", "DU", "AA", "UU":
		return true
	}
	return false
}
