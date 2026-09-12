package git

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadHead returns the raw contents of <gitDir>/HEAD: the symbolic ref target
// ("ref: refs/heads/main") or the object name when HEAD is detached.
//
// The file is replaced by an atomic rename, so a single read is never torn.
// Because it holds the symref target, it also distinguishes a checkout between
// two branches that point at the same commit (Pattern 2).
func ReadHead(gitDir string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return nil, fmt.Errorf("read HEAD in %s: %w", gitDir, err)
	}
	return data, nil
}

// RefsList returns the output of
// `git for-each-ref --format=%(refname) %(objectname)` verbatim.
//
// Never read .git/refs/** or packed-refs by hand and never build a path like
// filepath.Join(gitDir, "refs", "heads", branch): git gc moves refs between
// the loose and packed forms, so the loose file stops existing (Pitfall 8).
// for-each-ref prints refs deterministically sorted by refname, which is what
// keeps the fingerprint stable across runs (EDGE-ABSENT / ROBUST-04 ordering).
func RefsList(ctx context.Context, gitDir string) ([]byte, error) {
	stdout, stderr, err := runGitIn(ctx, gitDir,
		"for-each-ref", "--format=%(refname) %(objectname)")
	if err != nil {
		return nil, fmt.Errorf("git for-each-ref in %s: %w: %s",
			gitDir, err, strings.TrimSpace(string(stderr)))
	}
	return stdout, nil
}
