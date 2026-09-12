// Package watch is the adapter tier that owns filesystem watching: the bounded
// directory-only watch set over a repository's git internals, the fsnotify
// registration, and the health invariant that turns a lost watch into a loud
// failure instead of a silent stall (D-12).
//
// It is deliberately the only package in efx-next that imports fsnotify and the
// only one that touches .git without executing git. Registration is read-only:
// watching a directory never opens the files inside it for writing, and no ref
// file is ever touched.
package watch

// Set is the bounded watch set: exactly the git-internal directories that git
// actually mutates for ref/HEAD changes, and nothing else.
type Set struct {
	GitDir               string
	Required             []string
	Optional             []string
	Diagnostics          []string
	ProjectedDescriptors int
}

// Build constructs the watch set for one git directory.
func Build(gitDir string) (*Set, error) {
	return &Set{GitDir: gitDir}, nil
}
