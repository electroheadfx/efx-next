package tui

// This file is the phase's one user-grammar parser (D-05, LOG-10): it turns
// the text typed at the `/` prompt into a git.SearchSpec, and it is the only
// place a user-typed query becomes structured data. The structured form's only
// consumer is internal/git, whose SearchArgs builds the argv — the grammar
// never builds a command line, never touches a process and never sees a
// repository.
//
// Two boundaries, stated once so neither is confused with the other:
//
//   - sanitizeQuery is the input boundary the UI-SPEC names: the prompt's value
//     passes the same rune allowlist internal/log applies at the parse boundary
//     (C0 + C1 + DEL dropped, TAB becomes one space) before it is stored,
//     rendered or handed to git. It is applied on every keypress, so no escape
//     sequence can reach the footer's marker or a traversal.
//   - normalizeQuery is the spec boundary: the allowlist, then internal
//     whitespace runs collapsed to a single space and the ends trimmed, because
//     a query is a one-line search expression (decision lock) — a doubled space
//     between words must not become a literal two-space pattern under
//     --fixed-strings.
//
// The real defence is neither of these: it is internal/git's argv-form
// discipline (--grep= / --author= / -- <path>, --fixed-strings, no shell). The
// boundary rule is what keeps the frame honest, not what keeps git safe.

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/log"
)

// The grammar's two recognized prefixes. Everything else is plain text: there
// is no error mode, so an unknown prefix cannot produce a rejection.
const (
	authorPrefix = "author:"
	pathPrefix   = "path:"
)

// sanitizeQuery is the input-boundary rule (see the file comment).
func sanitizeQuery(q string) string { return log.Sanitize(q) }

// normalizeQuery is the spec-boundary rule (see the file comment).
func normalizeQuery(q string) string {
	return strings.Join(strings.Fields(sanitizeQuery(q)), " ")
}

// ParseQuery turns one line of prompt text into the traversal's spec.
//
// The token walk is strictly structural, in the spirit of internal/log's
// SplitLine: no column counting, no heuristics, no error mode. A token equal to
// a prefix opens that scope and contributes nothing; a token beginning with a
// prefix contributes its remainder to that scope; every other token appends to
// the subject scope. Consequences, all deliberate and all asserted in
// filter_test.go:
//
//   - a value runs from its prefix to the end of its whitespace-delimited
//     token, so a non-empty Path never contains a space;
//   - repetition is last-wins per scope (a later token of the same scope
//     replaces the earlier value, and a later bare prefix clears it);
//   - an unknown prefix (`foo:bar`) and a colon inside a value are plain text;
//   - the empty spec is the zero value, so SearchSpec.Empty() stays meaningful
//     and the caller clears the filter with nil rather than installing an
//     empty one.
func ParseQuery(q string) git.SearchSpec {
	var spec git.SearchSpec
	subject := make([]string, 0, 4)
	for _, tok := range strings.Fields(normalizeQuery(q)) {
		switch {
		case strings.HasPrefix(tok, authorPrefix):
			spec.Author = strings.TrimPrefix(tok, authorPrefix)
		case strings.HasPrefix(tok, pathPrefix):
			spec.Path = strings.TrimPrefix(tok, pathPrefix)
		default:
			subject = append(subject, tok)
		}
	}
	spec.Grep = strings.Join(subject, " ")
	return spec
}

// fitMarker tail-truncates marker to at most width cells, keeping the head and
// marking the cut with the ASCII ellipsis — the UI-SPEC's filter-marker form
// (the head is what identifies the query; the tail is what a reader can
// dispense with). A width that cannot hold the ellipsis yields the empty
// string rather than a stub: the caller renders no marker instead of a mark
// that says nothing, and the footer's own minStateCells rule then applies.
//
// The cut is ANSI-aware, so a styled marker is never severed mid-sequence; the
// width is measured with lipgloss's ANSI-aware width, never byte length.
func fitMarker(marker string, width int) string {
	if width < 1 {
		return ""
	}
	if lipgloss.Width(marker) <= width {
		return marker
	}
	if width < len(ellipsis) {
		return ""
	}
	return ansi.Cut(marker, 0, width-len(ellipsis)) + ellipsis
}
