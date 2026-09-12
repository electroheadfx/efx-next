package log

import (
	"strings"
	"unicode"
)

// Sanitize returns s with every control rune removed and TAB replaced by a
// single space. It is a strict rune allowlist, not a denylist: an allowlist
// does not require enumerating the attack, and a denylist that strips ANSI
// sequences would leave TAB (column corruption in a pinned-graph view) and any
// future sequence form unaddressed (ROBUST-03).
//
// It drops C0 0x00–0x1F (which includes ESC), C1 0x80–0x9F and 0x7F. Go's
// range loop over a string substitutes U+FFFD for invalid UTF-8 bytes, so no
// raw byte can survive this filter. No Unicode normalization is applied.
//
// It is applied at model construction (the parse boundary), never at render
// time: the text presenter emits its own SGR codes for the lg1 mirror, so a
// render-time strip would remove our own styling. Sanitizing on entry means
// the JSON presenter, the text presenter and the future TUI all inherit the
// guarantee for free.
func Sanitize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\t':
			b.WriteRune(' ')
		case unicode.IsPrint(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}
