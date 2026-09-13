package git

import (
	"context"
	"errors"
)

// SearchSpec is the structured form of a user query. RED-phase compile shim:
// the shapes the tests exercise, without behaviour.
type SearchSpec struct {
	Grep   string
	Author string
	Path   string
}

func (s SearchSpec) Empty() bool { return false }

func (s SearchSpec) String() string { return "" }

func SearchArgs(token string, maxCommits int, spec SearchSpec) []string { return nil }

func Search(ctx context.Context, gitDir string, maxCommits int, token string, spec SearchSpec) ([]string, error) {
	return nil, errors.New("search: not implemented")
}
