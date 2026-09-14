package gsd

import (
	"bytes"
	"testing"
)

// TestSplitFrontmatter pins the region scan: a BOM and CRLF endings are
// tolerated, an unterminated fence is not frontmatter at all, and a body-level
// thematic break never reopens the region.
func TestSplitFrontmatter(t *testing.T) {
	bom := "\xef\xbb\xbf"
	tests := []struct {
		name     string
		in       string
		wantRaw  string
		wantBody string
		wantOK   bool
	}{
		{
			name:     "plain",
			in:       "---\nkey: value\n---\nbody\n",
			wantRaw:  "key: value\n",
			wantBody: "body\n",
			wantOK:   true,
		},
		{
			name:     "bom before the opening fence",
			in:       bom + "---\nkey: value\n---\nbody\n",
			wantRaw:  "key: value\n",
			wantBody: "body\n",
			wantOK:   true,
		},
		{
			name:     "crlf endings",
			in:       "---\r\nkey: value\r\n---\r\nbody\r\n",
			wantRaw:  "key: value\r\n",
			wantBody: "body\r\n",
			wantOK:   true,
		},
		{
			name:     "body-level thematic break stays in the body",
			in:       "---\na: 1\n---\nbody\n---\ntail\n",
			wantRaw:  "a: 1\n",
			wantBody: "body\n---\ntail\n",
			wantOK:   true,
		},
		{
			name:     "unterminated fence is all body",
			in:       "---\nkey: value\nbody\n",
			wantRaw:  "",
			wantBody: "---\nkey: value\nbody\n",
			wantOK:   false,
		},
		{
			name:     "no fence at all",
			in:       "# Title\n\n---\n",
			wantRaw:  "",
			wantBody: "# Title\n\n---\n",
			wantOK:   false,
		},
		{
			name:     "empty input",
			in:       "",
			wantRaw:  "",
			wantBody: "",
			wantOK:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, body, ok := SplitFrontmatter([]byte(tt.in))
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if string(raw) != tt.wantRaw {
				t.Errorf("raw = %q, want %q", raw, tt.wantRaw)
			}
			if string(body) != tt.wantBody {
				t.Errorf("body = %q, want %q", body, tt.wantBody)
			}
			if !tt.wantOK && !bytes.Equal(body, []byte(tt.in)) {
				t.Errorf("a non-frontmatter document must return its whole input as body, got %q", body)
			}
		})
	}
}

// TestRawScalarPreservesIdentifiers pins the reason rawScalar exists: the YAML
// decoder would render `1.0` as a float and `02` as an integer, but all three
// values are identifiers and must come back exactly as written.
func TestRawScalarPreservesIdentifiers(t *testing.T) {
	raw := []byte("gsd_state_version: 1.0\n" +
		"current_phase: 02\n" +
		"nested:\n" +
		"  total_plans: \"52.2\"\n" +
		"status_detail: not-a-value\n" +
		"status: executing\n")

	tests := []struct {
		key    string
		want   string
		wantOK bool
	}{
		{"gsd_state_version", "1.0", true},
		{"current_phase", "02", true},
		{"total_plans", "52.2", true}, // nested indentation tolerated, quotes stripped
		{"status", "executing", true}, // the key must end at the colon
		{"absent", "", false},
	}
	for _, tt := range tests {
		got, ok := rawScalar(raw, tt.key)
		if ok != tt.wantOK {
			t.Errorf("rawScalar(%q) ok = %v, want %v", tt.key, ok, tt.wantOK)
			continue
		}
		if got != tt.want {
			t.Errorf("rawScalar(%q) = %q, want %q", tt.key, got, tt.want)
		}
	}
}

// TestDecodeFrontmatterToleratesTypeDrift proves the permissive decode: the
// three type-drift classes the corpus carries all decode without error, and a
// non-scalar value is rendered rather than dropped.
func TestDecodeFrontmatterToleratesTypeDrift(t *testing.T) {
	raw := []byte("gsd_state_version: 1.0\n" +
		"current_phase: 02\n" +
		"artifacts:\n" +
		"  - path: a.go\n" +
		"    provides: x\n" +
		"  - internal/log/window.go\n")

	m, err := decodeFrontmatter(raw)
	if err != nil {
		t.Fatalf("decodeFrontmatter: %v", err)
	}
	if got := scalarString(m["gsd_state_version"]); got != "1" {
		t.Errorf("scalarString(gsd_state_version) = %q, want %q", got, "1")
	}
	items := scalarStringList(m["artifacts"])
	if len(items) != 2 {
		t.Fatalf("len(artifacts) = %d, want 2", len(items))
	}
	if items[1] != "internal/log/window.go" {
		t.Errorf("artifacts[1] = %q, want %q", items[1], "internal/log/window.go")
	}
	if items[0] == "" {
		t.Error("a map artifact must render as text, not vanish")
	}

	empty, err := decodeFrontmatter(nil)
	if err != nil {
		t.Fatalf("decodeFrontmatter(nil): %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("decodeFrontmatter(nil) = %v, want an empty map", empty)
	}
}
