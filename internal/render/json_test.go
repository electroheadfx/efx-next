package render

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/electroheadfx/efx-next/internal/log"
)

// hostileRaw is the adversarial payload as it arrives from git: a CSI sequence,
// an OSC title sequence terminated by BEL, an OSC 52 clipboard write, an OSC 8
// hyperlink, a TAB, a DEL and the graph alphabet.
const hostileRaw = "evil \x1b[31mRED\x1b[0m \x1b]0;title\x07 \x1b]52;c;cGF5bG9hZA==\x07 \x1b]8;;https://evil.example\x1b\\click\x1b]8;;\x1b\\ * | \\ / _\ttab\x7f"

func hostileWindow() log.Window {
	head := "3f2a1b4c5d6e7f8091a2b3c4d5e6f708192a3b4c"
	return log.Window{
		Head: &head,
		Commits: []log.Commit{
			{
				Hash:          head,
				ShortHash:     "3f2a1b4",
				Parents:       []string{},
				Refs:          []string{"HEAD -> main", "semi;colon", "$(whoami)"},
				Subject:       log.Sanitize(hostileRaw),
				AuthorName:    "Eve",
				AuthorEmail:   "eve@example.com",
				AuthorDate:    "2026-09-12T10:00:00+02:00",
				CommitterDate: "2026-09-12T10:00:00+02:00",
				GraphPrefix:   "* ",
				Raccord:       []string{`|\`},
			},
		},
	}
}

// assertNoC0Byte fails when s carries any rune below 0x20 other than newline.
func assertNoC0Byte(t *testing.T, name, s string) {
	t.Helper()
	for i, r := range s {
		if r != '\n' && r < 0x20 {
			t.Errorf("%s: output carries C0 rune %U at byte %d: %q", name, r, i, s)
		}
	}
}

// assertNoControlByteExceptNewline enforces the full stdout invariant on a raw
// byte stream rendered from the sanitized model: no C0 rune other than newline,
// no DEL and no C1 rune.
func assertNoControlByteExceptNewline(t *testing.T, name, s string) {
	t.Helper()
	assertNoC0Byte(t, name, s)
	for i, r := range s {
		switch {
		case r == 0x7F:
			t.Errorf("%s: output carries DEL at byte %d: %q", name, i, s)
		case r >= 0x80 && r <= 0x9F:
			t.Errorf("%s: output carries C1 rune %U at byte %d: %q", name, r, i, s)
		}
	}
}

func TestEnvelopeEscapesHostileContent(t *testing.T) {
	win := hostileWindow()

	t.Run("a sanitized hostile subject round-trips", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteEnvelope(&buf, win); err != nil {
			t.Fatalf("WriteEnvelope: %v", err)
		}
		out := buf.String()
		assertNoControlByteExceptNewline(t, "envelope", out)
		if strings.ContainsRune(out, 0x1b) {
			t.Errorf("the envelope carries a raw ESC byte: %q", out)
		}

		var got jsonEnvelope
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatalf("the envelope does not parse back as JSON: %v", err)
		}
		if got.Count != 1 || len(got.Commits) != 1 {
			t.Fatalf("count = %d, commits = %d, want 1 and 1", got.Count, len(got.Commits))
		}
		want := log.Sanitize(hostileRaw)
		if got.Commits[0].Subject != want {
			t.Errorf("subject = %q, want the sanitized value %q", got.Commits[0].Subject, want)
		}
		if strings.Contains(got.Commits[0].Subject, "\x1b") {
			t.Error("the decoded subject carries ESC")
		}
		if len(got.Commits[0].Refs) != 3 || got.Commits[0].Refs[1] != "semi;colon" {
			t.Errorf("refs = %q, want the three decoded decorations", got.Commits[0].Refs)
		}
	})

	// This subtest documents why the parse boundary must remain the single
	// sanitize site instead of double-controlling at the presenter:
	// encoding/json escapes every C0 rune as \u00XX — so ESC cannot escape a
	// value placed directly in the model — but it leaves DEL (0x7F) raw, as
	// the assertion below records. A model value that bypassed the allowlist
	// would therefore reach stdout with its DEL intact; the allowlist at model
	// construction is what makes that unreachable, and this test pins the
	// boundary rather than adding a second control that would hide a
	// parse-boundary regression.
	t.Run("a raw hostile value in the model still emits no ESC", func(t *testing.T) {
		raw := win
		raw.Commits = []log.Commit{win.Commits[0]}
		raw.Commits[0].Subject = hostileRaw

		var buf bytes.Buffer
		if err := WriteEnvelope(&buf, raw); err != nil {
			t.Fatalf("WriteEnvelope: %v", err)
		}
		out := buf.String()
		assertNoC0Byte(t, "envelope", out)
		if strings.ContainsRune(out, 0x1b) {
			t.Errorf("the envelope carries a raw ESC byte: %q", out)
		}

		var got jsonEnvelope
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatalf("the envelope does not parse back as JSON: %v", err)
		}
		if got.Commits[0].Subject != hostileRaw {
			t.Error("the escaped subject did not round-trip to its original value")
		}
	})
}

func TestEnvelopeEmptyWindowIsEmptyArray(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteEnvelope(&buf, log.Window{Commits: []log.Commit{}}); err != nil {
		t.Fatalf("WriteEnvelope: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, `"commits":[]`) {
		t.Errorf("empty window does not marshal commits as []: %s", out)
	}
	if strings.Contains(out, `"commits":null`) {
		t.Errorf("empty window marshals commits as null: %s", out)
	}

	var got jsonEnvelope
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("the envelope does not parse back as JSON: %v", err)
	}
	if got.Commits == nil {
		t.Error("decoded commits is nil; consumers must receive an empty array")
	}
	if got.Count != 0 || len(got.Commits) != 0 {
		t.Errorf("count = %d, commits = %d, want 0 and 0", got.Count, len(got.Commits))
	}
	if got.SchemaVersion != SchemaVersion {
		t.Errorf("schemaVersion = %d, want %d", got.SchemaVersion, SchemaVersion)
	}
}

func TestEnvelopeHeadIsNullForUnbornAndStringOtherwise(t *testing.T) {
	t.Run("unborn repository", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteEnvelope(&buf, log.Window{Commits: []log.Commit{}}); err != nil {
			t.Fatalf("WriteEnvelope: %v", err)
		}
		if !strings.Contains(buf.String(), `"head":null`) {
			t.Errorf("unborn HEAD does not marshal as null: %s", buf.String())
		}
		var got jsonEnvelope
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatalf("the envelope does not parse back as JSON: %v", err)
		}
		if got.Head != nil {
			t.Errorf("decoded head = %q, want nil", *got.Head)
		}
	})

	t.Run("born repository", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteEnvelope(&buf, sampleWindow()); err != nil {
			t.Fatalf("WriteEnvelope: %v", err)
		}
		var got jsonEnvelope
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatalf("the envelope does not parse back as JSON: %v", err)
		}
		if got.Head == nil || *got.Head != "0123456789abcdef0123456789abcdef01234567" {
			t.Errorf("decoded head = %v, want the SHA string", got.Head)
		}
		if got.Count != len(got.Commits) {
			t.Errorf("count = %d but the commits array holds %d", got.Count, len(got.Commits))
		}
	})
}

// TestNDJSONTwoWritesAreTwoParseableLines is the unit-level pin for the
// one-line-per-emission property the --follow NDJSON stream depends on: the
// encoder already terminates every value, so two consecutive writes must yield
// exactly two newline-terminated lines with no zero-length line between them.
func TestNDJSONTwoWritesAreTwoParseableLines(t *testing.T) {
	var buf bytes.Buffer
	for i := 0; i < 2; i++ {
		if err := WriteEnvelope(&buf, sampleWindow()); err != nil {
			t.Fatalf("WriteEnvelope %d: %v", i, err)
		}
	}
	out := buf.String()
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("the stream does not end with a newline: %q", out)
	}
	if n := strings.Count(out, "\n"); n != 2 {
		t.Fatalf("the stream holds %d newlines, want exactly 2 (one per emission)", n)
	}

	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("the stream split into %d lines, want 2", len(lines))
	}
	for i, line := range lines {
		if line == "" {
			t.Fatalf("line %d is zero-length: each emission must be one complete object", i)
		}
		var env jsonEnvelope
		if err := json.Unmarshal([]byte(line), &env); err != nil {
			t.Fatalf("line %d does not parse independently: %v", i, err)
		}
		if env.SchemaVersion != SchemaVersion || env.Count != len(env.Commits) {
			t.Errorf("line %d: schemaVersion = %d, count = %d, commits = %d", i, env.SchemaVersion, env.Count, len(env.Commits))
		}
	}
}
