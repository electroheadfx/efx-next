package render

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lmarques/efx-next/internal/gsd"
)

// TestWriteRecapEnvelopeEmptyModel is the D-04 contract at the wire: a zero
// model publishes one JSON object on one line, every collection as [] and never
// null, and schemaVersion 1.
func TestWriteRecapEnvelopeEmptyModel(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteRecapEnvelope(&buf, gsd.Model{}); err != nil {
		t.Fatalf("WriteRecapEnvelope: %v", err)
	}
	out := buf.String()

	if !strings.HasSuffix(out, "\n") {
		t.Error("the envelope must end with a newline")
	}
	if strings.Count(out, "\n") != 1 {
		t.Errorf("the envelope must be exactly one line, got %d newlines: %q", strings.Count(out, "\n"), out)
	}
	for _, want := range []string{`"phases":[]`, `"problems":[]`, `"phaseIds":[]`, `"milestones":[]`, `"blockers":[]`, `"pendingTodos":[]`} {
		if !strings.Contains(out, want) {
			t.Errorf("envelope does not carry %s: %s", want, out)
		}
	}
	if strings.Contains(out, "null") {
		t.Errorf("the envelope carries null, which breaks consumers expecting []: %s", out)
	}

	var got recapEnvelope
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.SchemaVersion != 1 {
		t.Errorf("schemaVersion = %d, want 1", got.SchemaVersion)
	}
	if got.Project.Layout != "" || got.Project.HasPlanning {
		t.Errorf("project = %+v, want the zero project", got.Project)
	}
}

// TestWriteRecapEnvelopeKeepsHostileTextReadable pins SetEscapeHTML(false): the
// parse-boundary sanitizer keeps artifact text inert, and the encoder must not
// mangle the legal characters it let through.
func TestWriteRecapEnvelopeKeepsHostileTextReadable(t *testing.T) {
	name := "GSD <Parser> & \"Headless\""
	var buf bytes.Buffer
	if err := WriteRecapEnvelope(&buf, gsd.Model{
		Phases: []gsd.Phase{{ID: "3", Name: name}},
	}); err != nil {
		t.Fatalf("WriteRecapEnvelope: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, `<Parser> &`) {
		t.Errorf("legal HTML characters were escaped: %q", out)
	}
	for _, escape := range []string{"\\u003c", "\\u003e", "\\u0026"} {
		if strings.Contains(out, escape) {
			t.Errorf("the encoder HTML-escaped as %s: %q", escape, out)
		}
	}
	assertNoControlByteExceptNewline(t, "recap envelope", out)

	var got recapEnvelope
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(got.Phases) != 1 || got.Phases[0].Name != name {
		t.Errorf("phase name round-trip = %+v, want %q", got.Phases, name)
	}
	if got.Phases[0].Requirements == nil || got.Phases[0].SuccessCriteria == nil {
		t.Error("a phase's requirement lists must marshal as [], never null")
	}
}
