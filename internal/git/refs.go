package git

import "context"

// ReadHead returns the raw contents of <gitDir>/HEAD: the symbolic ref target
// ("ref: refs/heads/main") or the object name when HEAD is detached.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func ReadHead(gitDir string) ([]byte, error) {
	return nil, nil
}

// RefsList returns the output of
// `git for-each-ref --format=%(refname) %(objectname)` verbatim.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func RefsList(ctx context.Context, gitDir string) ([]byte, error) {
	return nil, nil
}
