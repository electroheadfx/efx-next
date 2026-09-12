package log

import "strings"

// fieldSep separates the nine fields of our tformat: string
// (internal/git/format.go). It cannot appear in ref names — check-ref-format
// rejects control characters — and anything of it that survives into a text
// field is inert after Sanitize.
const fieldSep = "\x1f"

// graphAlphabet is the fixed set of runes git's --graph renderer draws lane
// prefixes from (*, |, \, /, _, space). A parsed prefix that stays inside it
// is the cheap assertion that the sentinel split landed where git drew the
// graph.
const graphAlphabet = `*|\/_ `

// SplitLine splits one line of git's --graph output at the FIRST occurrence of
// the sentinel token.
//
// The token is emitted by git immediately after the graph prefix and before
// any user-controlled field, so a commit subject that itself contains the
// token cannot move the split point. A token-less line is a raccord
// (continuation) line, identified structurally — never by column counting or
// heuristics.
func SplitLine(line, token string) (prefix, body string, isCommit bool) {
	i := strings.Index(line, token)
	if i < 0 {
		return line, "", false
	}
	return line[:i], line[i+len(token):], true
}

// ParseWindow walks raw extraction lines and builds the bounded Window.
//
// A token-containing line becomes a Commit: the text before the token is the
// graph prefix, the body is split on fieldSep into the nine declared fields.
// A token-less line is a raccord and appends to the commit above it; a leading
// raccord with no open commit is discarded. The last commit's raccord block
// may be truncated at the window edge, because git stops at the commit budget
// — no code may assume a following line exists.
//
// Every text field passes through Sanitize the moment it enters the model.
func ParseWindow(lines []string, token string) Window {
	win := Window{Commits: []Commit{}}
	open := -1
	for _, line := range lines {
		prefix, body, isCommit := SplitLine(line, token)
		if !isCommit {
			if open >= 0 {
				win.Commits[open].Raccord = append(win.Commits[open].Raccord, Sanitize(line))
			}
			continue
		}
		fields := strings.Split(body, fieldSep)
		if len(fields) > 9 {
			// A subject may itself contain fieldSep. The subject is the only
			// free-form field in the middle of the row, so re-join the surplus
			// parts into it and keep the fields after it aligned.
			extra := len(fields) - 9
			fields[4] = strings.Join(fields[4:5+extra], fieldSep)
			fields = append(fields[:5], fields[5+extra:]...)
		}
		if len(fields) != 9 {
			// Our own format always emits nine fields; anything else is not a
			// row we produced and is dropped rather than rendered.
			continue
		}
		win.Commits = append(win.Commits, Commit{
			Hash:          fields[0],
			ShortHash:     fields[1],
			Parents:       decodeParents(fields[2]),
			Refs:          decodeRefs(fields[3]),
			Subject:       Sanitize(fields[4]),
			AuthorName:    Sanitize(fields[5]),
			AuthorEmail:   Sanitize(fields[6]),
			AuthorDate:    fields[7],
			CommitterDate: fields[8],
			GraphPrefix:   graphPrefix(prefix),
		})
		open = len(win.Commits) - 1
	}
	return win
}

// graphPrefix validates and sanitizes the text git drew before the token.
func graphPrefix(prefix string) string {
	prefix = Sanitize(prefix)
	if !validGraphPrefix(prefix) {
		// Git's renderer only ever draws from the fixed alphabet, so a prefix
		// outside it means the split did not land on a graph row. Keep the
		// commit's data, but never render untrusted text as if it were graph.
		return ""
	}
	return prefix
}

func validGraphPrefix(prefix string) bool {
	for _, r := range prefix {
		if !strings.ContainsRune(graphAlphabet, r) {
			return false
		}
	}
	return true
}

// decodeParents splits git's space-separated %P field. Git emits an empty
// string for a root commit, which must decode to an empty slice and never a
// one-element slice holding the empty string.
func decodeParents(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, " ")
}

// decodeRefs splits git's ", "-separated %D field and sanitizes every decoded
// ref name.
//
// The empty field is the common case, not an edge case: in a repository where
// only the HEAD-carrying commit is decorated, every other commit has an empty
// %D. It must decode to an empty slice, because strings.Split("", ", ")
// returns [""] and would publish refs: [""] in the JSON contract.
func decodeRefs(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ", ")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = Sanitize(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
