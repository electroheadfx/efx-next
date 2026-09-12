package git

import (
	"strings"
	"testing"
)

// lastEnvValue returns the value the OS would resolve for key, and whether the
// key is present at all. os/exec documents that a duplicated key resolves to
// its last occurrence, which is the property gitEnv's appends rely on when the
// ambient environment already sets one of the suppressions.
func lastEnvValue(env []string, key string) (string, bool) {
	value, found := "", false
	prefix := key + "="
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			value, found = entry[len(prefix):], true
		}
	}
	return value, found
}

// countEnvValue returns how many entries in env carry key. It distinguishes
// "appended after an inherited entry" from "filtered then set", which the
// last-value lookup alone cannot.
func countEnvValue(env []string, key string) int {
	prefix := key + "="
	n := 0
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			n++
		}
	}
	return n
}

// TestGitEnvAppendsReadOnlySuppressions is the in-package layer of the
// read-only proof (T-01-04, T-03-02): the child environment carries the three
// suppressions, and it is the inherited environment plus those entries rather
// than a replacement — dropping the inherited environment would break the
// identical-semantics promise with the user's own git config and aliases.
func TestGitEnvAppendsReadOnlySuppressions(t *testing.T) {
	// A sentinel that only the inherited environment can supply: if gitEnv
	// replaced rather than appended, this value would be missing.
	t.Setenv("EFX_NEXT_INHERITED_SENTINEL", "kept")

	env := gitEnv()
	if value, ok := lastEnvValue(env, "EFX_NEXT_INHERITED_SENTINEL"); !ok || value != "kept" {
		t.Errorf("gitEnv does not carry the inherited environment: sentinel = %q, present = %v", value, ok)
	}

	for key, want := range map[string]string{
		"GIT_OPTIONAL_LOCKS":  "0",
		"GIT_PAGER":           "cat",
		"GIT_TERMINAL_PROMPT": "0",
	} {
		if value, ok := lastEnvValue(env, key); !ok || value != want {
			t.Errorf("gitEnv: %s = %q (present %v), want %q", key, value, ok, want)
		}
	}
}

// TestGitEnvSuppressionWinsOverAmbient pins the last-wins rule: when the
// ambient environment already sets one of the keys, the appended suppression
// is the value git resolves. Without it, a user shell exporting
// GIT_OPTIONAL_LOCKS=1 would silently reintroduce index writes.
func TestGitEnvSuppressionWinsOverAmbient(t *testing.T) {
	suppressions := map[string]string{
		"GIT_OPTIONAL_LOCKS":  "0",
		"GIT_PAGER":           "cat",
		"GIT_TERMINAL_PROMPT": "0",
	}
	decoy := map[string]string{
		"GIT_OPTIONAL_LOCKS":  "1",
		"GIT_PAGER":           "less -R",
		"GIT_TERMINAL_PROMPT": "1",
	}
	for key, value := range decoy {
		t.Setenv(key, value)
	}

	env := gitEnv()
	for key, want := range suppressions {
		if value, ok := lastEnvValue(env, key); !ok || value != want {
			t.Errorf("gitEnv resolves %s to %q (present %v), want the appended %q", key, value, ok, want)
		}
		if n := countEnvValue(env, key); n < 2 {
			t.Errorf("gitEnv holds %d entries for %s, want the inherited decoy and the appended suppression", n, key)
		}
	}
}
