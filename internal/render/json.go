// Package render holds the presenters. Nothing in this package inspects the
// environment or a stream: colour and terminal state are resolved once by
// color.go and passed in as a Profile.
package render

import (
	"encoding/json"
	"io"

	"github.com/electroheadfx/efx-next/internal/log"
)

// SchemaVersion is the version of the published `efx-next log --json`
// contract. It is the documented escape hatch for a one-way contract (D-06).
const SchemaVersion = 1

type jsonAuthor struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type jsonCommit struct {
	Hash          string     `json:"hash"`
	ShortHash     string     `json:"shortHash"`
	Parents       []string   `json:"parents"`
	Refs          []string   `json:"refs"`
	Subject       string     `json:"subject"`
	Author        jsonAuthor `json:"author"`
	AuthorDate    string     `json:"authorDate"`
	CommitterDate string     `json:"committerDate"`
	GraphPrefix   string     `json:"graphPrefix"`
	Raccord       []string   `json:"raccord"`
}

type jsonEnvelope struct {
	SchemaVersion int          `json:"schemaVersion"`
	Head          *string      `json:"head"`
	Count         int          `json:"count"`
	Commits       []jsonCommit `json:"commits"`
}

// WriteEnvelope writes one JSON envelope object: schemaVersion, head (the HEAD
// SHA or JSON null), count, and the commits array (D-06/D-07).
//
// encoding/json does the escaping — hand-rolled JSON is how injection bugs
// ship — with SetEscapeHTML(false) so hostile-but-legal commit text stays
// readable while the parse-boundary sanitizer keeps it inert.
//
// Empty slices are constructed explicitly: a nil Go slice marshals to null,
// which would break consumers expecting [].
func WriteEnvelope(w io.Writer, win log.Window) error {
	out := jsonEnvelope{
		SchemaVersion: SchemaVersion,
		Head:          win.Head,
		Count:         len(win.Commits),
		Commits:       make([]jsonCommit, 0, len(win.Commits)),
	}
	for _, c := range win.Commits {
		out.Commits = append(out.Commits, jsonCommit{
			Hash:          c.Hash,
			ShortHash:     c.ShortHash,
			Parents:       nonNil(c.Parents),
			Refs:          nonNil(c.Refs),
			Subject:       c.Subject,
			Author:        jsonAuthor{Name: c.AuthorName, Email: c.AuthorEmail},
			AuthorDate:    c.AuthorDate,
			CommitterDate: c.CommitterDate,
			GraphPrefix:   c.GraphPrefix,
			Raccord:       nonNil(c.Raccord),
		})
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(out)
}

// nonNil returns an empty non-nil slice for nil input so it marshals to [].
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
