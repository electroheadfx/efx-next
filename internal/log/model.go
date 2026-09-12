// Package log is the domain tier: the commit-graph model, the sentinel-split
// parser, the sanitizer and the windowing functions. It is pure — it must not
// import os, os/exec or fsnotify outside its test files. If a domain type ever
// needs to read a file or join a path, the tier boundary has leaked.
package log

// Commit is one commit row of the bounded window (D-07).
type Commit struct {
	Hash          string   // full object name (%H)
	ShortHash     string   // abbreviated object name (%h), pinned to 7 chars
	Parents       []string // decoded %P; empty for a root commit
	Refs          []string // decoded %D decorations; empty when undecorated
	Subject       string   // %s, sanitized
	AuthorName    string   // %an, sanitized
	AuthorEmail   string   // %ae, sanitized
	AuthorDate    string   // %aI, ISO 8601 strict
	CommitterDate string   // %cI, ISO 8601 strict
	GraphPrefix   string   // the text git's --graph renderer drew before this commit
	Raccord       []string // token-less continuation lines that follow this commit
}

// Window is the bounded slice of the commit graph presented by one extraction.
type Window struct {
	// Head is the resolved HEAD commit SHA, or nil in an unborn repository.
	Head *string
	// Commits is never nil: an empty window marshals to [] and never null.
	Commits []Commit
}
