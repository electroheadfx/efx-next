package measured

import (
	"errors"
	"strings"
	"testing"
)

// genericClassifier is the rule a project with no `error_pattern` gets.
func genericClassifier(t *testing.T) *Classifier {
	t.Helper()
	c, err := NewClassifier(Config{})
	if err != nil {
		t.Fatalf("NewClassifier(no pattern) = %v, want no error", err)
	}
	return c
}

func TestClassifyRules(t *testing.T) {
	t.Run("several positions", func(t *testing.T) {
		c := genericClassifier(t)
		lines := []string{
			"./main.go:12:5: undefined: foo",
			"internal/measured/config.go:210:1: syntax error: unexpected }",
			"src/app.ts:7:3: error TS2304: Cannot find name 'x'.",
		}
		for _, line := range lines {
			if !c.Observe(line) {
				t.Errorf("Observe(%q) = false, want true — the position form is one of the rule's two shapes", line)
			}
		}

		got := c.Classification()
		if got.Count != 3 {
			t.Fatalf("Count = %d, want 3 distinct positions", got.Count)
		}
		// The method is asserted as a literal, not as the constant that defines
		// it: D-09 renders this string on the measured line, so a rename that
		// changed what the reader sees is a change this test must catch.
		if got.Method != "generic" {
			t.Fatalf("Method = %q, want %q", got.Method, "generic")
		}
		if got.Pattern != "" {
			t.Fatalf("Pattern = %q, want empty — the generic rule has no pattern to name", got.Pattern)
		}
	})

	t.Run("duplicate position", func(t *testing.T) {
		c := genericClassifier(t)
		first := "./main.go:12:5: undefined: foo"
		// The same position, a different column and a different message: one
		// error reported by two toolchain stages, which is what the dedup
		// exists for.
		second := "./main.go:12:9: note: declared here"
		third := "./main.go:12:5: undefined: foo"

		if !c.Observe(first) {
			t.Fatalf("Observe(%q) = false, want true", first)
		}
		if c.Observe(second) {
			t.Fatalf("Observe(%q) = true, want false — the identity is the position, not the line", second)
		}
		if c.Observe(third) {
			t.Fatalf("Observe(%q) = true, want false — an identical line is still the same position", third)
		}
		if got := c.Classification().Count; got != 1 {
			t.Fatalf("Count = %d, want 1 for one distinct position reported three times", got)
		}
	})

	t.Run("bracket form", func(t *testing.T) {
		c := genericClassifier(t)
		header := "error[E0308]: mismatched types"
		if !c.Observe(header) {
			t.Fatalf("Observe(%q) = false, want true — the bracket form is the rule's other shape", header)
		}
		if c.Observe(header) {
			t.Fatalf("Observe(%q) = true, want false — a repeated header is one error", header)
		}
		other := "error[E0277]: the trait bound `T: Clone` is not satisfied"
		if !c.Observe(other) {
			t.Fatalf("Observe(%q) = false, want true — a second code is a second error", other)
		}
		got := c.Classification()
		if got.Count != 2 {
			t.Fatalf("Count = %d, want 2 distinct codes", got.Count)
		}
		if got.Method != "generic" {
			t.Fatalf("Method = %q, want %q", got.Method, "generic")
		}
	})

	t.Run("prose is not a position", func(t *testing.T) {
		c := genericClassifier(t)
		lines := []string{
			"Note: 12 items: skipped",            // a colon-space number, not a line number
			"See: 12:30 for details",             // a time, with a word that is not a path
			"the build finished in 3:20",         // a duration, and not at the line's start
			"see ./main.go:12:5: undefined: foo", // a real position, but not the leading token
			"warning: 2 problems: ignored",       // a colon then a number, with no path
		}
		for _, line := range lines {
			if c.Observe(line) {
				t.Errorf("Observe(%q) = true, want false — the rule matches the leading token, not prose containing a colon", line)
			}
		}
		if got := c.Classification().Count; got != 0 {
			t.Fatalf("Count = %d, want 0 — a rule that counts prose reports errors that do not exist", got)
		}
	})

	t.Run("over-long line", func(t *testing.T) {
		c := genericClassifier(t)
		// Longer than the reader will hold, which must not stop the rule from
		// seeing it: the cap belongs to the reader, not to the classification.
		long := "./main.go:7:1: " + strings.Repeat("x", MaxLineBytes+1024)
		if !c.Observe(long) {
			t.Fatalf("Observe(a line longer than MaxLineBytes) = false, want true — a long message is still a diagnostic")
		}
		if got := c.Classification().Count; got != 1 {
			t.Fatalf("Count = %d, want 1", got)
		}
	})

	t.Run("empty and whitespace", func(t *testing.T) {
		c := genericClassifier(t)
		for _, line := range []string{"", " ", "   ", "\t", "\t \t"} {
			if c.Observe(line) {
				t.Errorf("Observe(%q) = true, want false", line)
			}
		}
		if got := c.Classification().Count; got != 0 {
			t.Fatalf("Count = %d, want 0", got)
		}
	})

	t.Run("user pattern matches", func(t *testing.T) {
		const pattern = `^(FAIL|ERROR) \S+`
		c, err := NewClassifier(Config{ErrorPattern: pattern})
		if err != nil {
			t.Fatalf("NewClassifier(%q) = %v, want no error", pattern, err)
		}

		if !c.Observe("FAIL TestFoo") {
			t.Error("Observe(FAIL TestFoo) = false, want true — the user's rule is the rule that runs")
		}
		if c.Observe("ok  TestBar") {
			t.Error("Observe(ok  TestBar) = true, want false — the pattern does not match it")
		}
		if !c.Observe("ERROR TestBaz") {
			t.Error("Observe(ERROR TestBaz) = false, want true")
		}

		got := c.Classification()
		if got.Count != 2 {
			t.Fatalf("Count = %d, want 2", got.Count)
		}
		if got.Method != "pattern" {
			t.Fatalf("Method = %q, want %q — the line must name the user's rule, not the default", got.Method, "pattern")
		}
		if got.Pattern != pattern {
			t.Fatalf("Pattern = %q, want %q", got.Pattern, pattern)
		}
	})

	t.Run("user pattern dedups by its match", func(t *testing.T) {
		c, err := NewClassifier(Config{ErrorPattern: `^FAIL \S+`})
		if err != nil {
			t.Fatalf("NewClassifier = %v, want no error", err)
		}
		if !c.Observe("FAIL TestFoo: expected 1 got 2") {
			t.Fatal("the first FAIL line did not match")
		}
		// Same matched text, different message: the pattern's match is the
		// identity, so this is the same error.
		if c.Observe("FAIL TestFoo: expected 1 got 3") {
			t.Fatal("a second line with the same matched text counted as a new error")
		}
		if !c.Observe("FAIL TestBar: expected 1 got 2") {
			t.Fatal("a distinct matched text must count as a new error")
		}
		if got := c.Classification().Count; got != 2 {
			t.Fatalf("Count = %d, want 2", got)
		}
	})

	t.Run("invalid pattern", func(t *testing.T) {
		const bad = `^(FAIL|ERROR`
		c, err := NewClassifier(Config{ErrorPattern: bad})

		if err == nil {
			t.Fatal("NewClassifier(an uncompilable pattern) = nil error, want a typed error — a typo must be a message, not a panic and not a silently ignored rule")
		}
		if c != nil {
			t.Fatalf("NewClassifier returned a classifier alongside the error: %+v", c)
		}
		if !errors.Is(err, ErrConfigMalformed) {
			t.Fatalf("err = %v, want it to classify as ErrConfigMalformed with the loader's other refusals", err)
		}
		var ce *ConfigError
		if !errors.As(err, &ce) {
			t.Fatalf("err = %T, want a *ConfigError", err)
		}
		if ce.Key != "error_pattern" {
			t.Fatalf("ConfigError.Key = %q, want %q", ce.Key, "error_pattern")
		}
		if !strings.Contains(err.Error(), bad) {
			t.Fatalf("error %q does not name the pattern that failed", err.Error())
		}
	})

	t.Run("late diagnostics after a long run", func(t *testing.T) {
		c := genericClassifier(t)
		// Far more output than the retained head may hold. The count is a
		// property of the stream, not of what the caller kept, so these
		// diagnostics are counted however much ordinary output preceded them.
		for i := 0; i < 3*RetainedErrorLines; i++ {
			c.Observe("ok: ordinary output line with a colon and a number, 12:30")
		}
		if !c.Observe("pkg/slow.go:9001:1: undefined: late") {
			t.Fatal("a diagnostic after a long run was not counted")
		}
		if !c.Observe("error[E0412]: cannot find type `Late`") {
			t.Fatal("a bracket-form diagnostic after a long run was not counted")
		}
		got := c.Classification()
		if got.Count != 2 {
			t.Fatalf("Count = %d, want 2 — the count does not depend on how many lines the caller kept", got.Count)
		}
		if got.Method != "generic" {
			t.Fatalf("Method = %q, want %q", got.Method, "generic")
		}
	})
}
