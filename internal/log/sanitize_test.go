package log

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// assertInert is the shared assertion every hostile case runs through: the
// sanitized output must contain no C0 rune (0x00–0x1F, which includes ESC), no
// DEL (0x7F) and no C1 rune (0x80–0x9F), and must be valid UTF-8. Routing every
// matrix case through one helper means a new hostile input cannot be added
// without inheriting the assertion (ROBUST-03, T-03-01).
func assertInert(t *testing.T, name, got string) {
	t.Helper()
	for i, r := range got {
		switch {
		case r < 0x20:
			t.Errorf("%s: output carries C0 rune %U at byte %d: %q", name, r, i, got)
		case r == 0x7F:
			t.Errorf("%s: output carries DEL at byte %d: %q", name, i, got)
		case r >= 0x80 && r <= 0x9F:
			t.Errorf("%s: output carries C1 rune %U at byte %d: %q", name, r, i, got)
		}
	}
	if !utf8.ValidString(got) {
		t.Errorf("%s: output is not valid UTF-8: %q", name, got)
	}
}

// TestSanitize is the hostile-input matrix. Every control byte is written as a
// Go escape sequence, never as a literal control byte, so the file stays
// readable and diffable.
func TestSanitize(t *testing.T) {
	cases := []struct {
		name  string
		input string
		// want is asserted exactly only when exact is true; every case still
		// runs through assertInert.
		want  string
		exact bool
	}{
		{name: "empty string", input: "", want: "", exact: true},
		{name: "single space", input: " ", want: " ", exact: true},
		{name: "tab only becomes one space", input: "\t", want: " ", exact: true},
		{name: "tab inside text becomes exactly one space", input: "a\tb", want: "a b", exact: true},
		{name: "two tabs are two spaces", input: "\t\t", want: "  ", exact: true},
		{name: "bare escape only", input: "\x1b", want: "", exact: true},
		{name: "control bytes only", input: "\x1b\x1b\x00\x07\x7f", want: "", exact: true},
		{name: "CSI colour sequence", input: "\x1b[31mRED\x1b[0m"},
		{name: "CSI cursor movement", input: "\x1b[2J\x1b[H\x1b[1;2H"},
		{name: "OSC title terminated by BEL", input: "\x1b]0;pwned\x07"},
		{name: "OSC 52 clipboard write", input: "\x1b]52;c;cGF5bG9hZA==\x07"},
		{name: "OSC 8 hyperlink with ST terminator", input: "\x1b]8;;https://evil.example\x1b\\click\x1b]8;;\x1b\\"},
		{name: "carriage return and newline are dropped", input: "line\r\nbreak", want: "linebreak", exact: true},
		{
			name:  "hostile subject with the graph alphabet",
			input: "evil \x1b[31mRED\x1b[0m * | \\ / _\ttab\x7f",
		},
		{name: "delete and C1 bytes", input: "del\x7f csi\u009b nel\u0085"},
		{name: "C1 byte then printable text", input: "\u009b31m"},
		{name: "graph alphabet untouched", input: "* | \\ / _", want: "* | \\ / _", exact: true},
		{name: "printable unicode preserved", input: "café 中文 🚀 naïve", want: "café 中文 🚀 naïve", exact: true},
		{name: "printable unicode around a sequence", input: "café \x1b[1m中文\x1b[0m 🚀"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Sanitize(tc.input)
			assertInert(t, tc.name, got)
			if tc.exact && got != tc.want {
				t.Errorf("Sanitize(%q) = %q, want %q", tc.input, got, tc.want)
			}
			// Idempotence: sanitizing inert text must be a no-op, or the
			// guarantee would depend on how many times a field was processed.
			if again := Sanitize(got); again != got {
				t.Errorf("Sanitize is not idempotent: first %q, then %q", got, again)
			}
		})
	}
}

// TestSanitizeInvalidUTF8 pins the invalid-byte behaviour: Go's range loop
// substitutes U+FFFD for every invalid byte, so no raw invalid byte can survive
// the allowlist and the output is always valid UTF-8.
func TestSanitizeInvalidUTF8(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "lone continuation byte", input: string([]byte{'a', 0x80, 'b'})},
		{name: "truncated two-byte sequence", input: string([]byte{0xC3})},
		{name: "truncated three-byte sequence", input: string([]byte{0xE4, 0xB8})},
		{name: "lone continuation after a sequence", input: "\x1b[31m" + string([]byte{0x80, 0x9B})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Sanitize(tc.input) // must not panic
			assertInert(t, tc.name, got)
			if !utf8.ValidString(got) {
				t.Fatalf("Sanitize(%q) produced invalid UTF-8: %q", tc.input, got)
			}
			if strings.Contains(got, string([]byte{0x80})) {
				t.Fatalf("a raw 0x80 byte survived: %q", got)
			}
		})
	}
}
