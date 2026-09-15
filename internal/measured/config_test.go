package measured

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// fixture builds the path of one of the four checked-in configuration shapes.
// The file name comes from ConfigFileName rather than a literal, so a rename of
// the loader's constant cannot leave the fixtures pointing at a name nothing
// reads (and the fixtures themselves are named after the constant they test).
func fixture(shape string) string {
	return filepath.Join("testdata", shape)
}

// tempRoot creates a directory containing exactly one configuration file with
// the given bytes, for the shapes that are about a value rather than about the
// file's existence and so do not need to live in the repository.
func tempRoot(t *testing.T, content string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ConfigFileName), []byte(content), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return root
}

func TestConfigLoad(t *testing.T) {
	t.Run("absent", func(t *testing.T) {
		cfg, err := Load(fixture("config-none"))

		if !errors.Is(err, ErrConfigAbsent) {
			t.Fatalf("Load(no file) = %v, want ErrConfigAbsent", err)
		}
		if errors.Is(err, ErrConfigMalformed) || errors.Is(err, ErrConfigUnreadable) {
			t.Fatalf("an absent file must be classified as absence alone, got %v", err)
		}
		if !reflect.DeepEqual(cfg, Config{}) {
			t.Fatalf("Load(no file) returned %+v, want the zero Config — a partially populated one would let a caller mistake absence for a configured project (D-03)", cfg)
		}
	})

	t.Run("build-only", func(t *testing.T) {
		cfg, err := Load(fixture("config-build"))
		if err != nil {
			t.Fatalf("Load(config-build) = %v, want no error", err)
		}

		want := []string{"go", "build", "./..."}
		if !reflect.DeepEqual(cfg.Build, want) {
			t.Fatalf("Build = %q, want %q", cfg.Build, want)
		}
		if !cfg.BuildDeclared() {
			t.Error("BuildDeclared() = false, want true for a declared build key")
		}
		if cfg.Test != nil {
			t.Fatalf("Test = %q, want nil — an undeclared command and an empty one are different facts", cfg.Test)
		}
		if cfg.TestDeclared() {
			t.Error("TestDeclared() = true, want false when the file carries no test key")
		}
		if cfg.Timeout != DefaultTimeout {
			t.Fatalf("Timeout = %v, want the documented default %v", cfg.Timeout, DefaultTimeout)
		}
		if cfg.Exclude != nil {
			t.Fatalf("Exclude = %q, want nil when the file carries no exclude key", cfg.Exclude)
		}
	})

	t.Run("both", func(t *testing.T) {
		cfg, err := Load(fixture("config-both"))
		if err != nil {
			t.Fatalf("Load(config-both) = %v, want no error", err)
		}

		// The fifth build argument is one string containing a space. If any
		// layer ever joined and re-split the arguments, this is the assertion
		// that fails: the count is 6 and the entry is "-s -w".
		wantBuild := []string{"go", "build", "-trimpath", "-ldflags", "-s -w", "./..."}
		if !reflect.DeepEqual(cfg.Build, wantBuild) {
			t.Fatalf("Build = %q, want %q (argument count and order preserved, a space inside an argument intact)", cfg.Build, wantBuild)
		}
		if got := cfg.Build[4]; got != "-s -w" {
			t.Fatalf("Build[4] = %q, want %q as a single argument", got, "-s -w")
		}
		wantTest := []string{"go", "test", "-count=1", "./..."}
		if !reflect.DeepEqual(cfg.Test, wantTest) {
			t.Fatalf("Test = %q, want %q", cfg.Test, wantTest)
		}
		if cfg.Timeout != 90*time.Second {
			t.Fatalf("Timeout = %v, want the declared 90s", cfg.Timeout)
		}
	})

	t.Run("declared-empty", func(t *testing.T) {
		cfg, err := Load(tempRoot(t, "build: []\n"))
		if err != nil {
			t.Fatalf("Load(build: []) = %v, want no error — a declared command is not a malformed one", err)
		}

		if cfg.Build == nil {
			t.Fatal("Build = nil, want a non-nil empty slice: the key was declared")
		}
		if len(cfg.Build) != 0 {
			t.Fatalf("Build = %q, want no arguments", cfg.Build)
		}
		if !cfg.BuildDeclared() {
			t.Error("BuildDeclared() = false for a declared key")
		}
		if reflect.DeepEqual(cfg.Build, cfg.Test) {
			t.Fatal("the declared-empty command compares equal to the absent one; slices.Equal would conflate the two, so the loader must not produce equal values")
		}
	})

	t.Run("malformed-duration", func(t *testing.T) {
		_, err := Load(fixture("config-malformed"))

		if !errors.Is(err, ErrConfigMalformed) {
			t.Fatalf("Load(bad duration) = %v, want ErrConfigMalformed", err)
		}
		if errors.Is(err, ErrConfigAbsent) {
			t.Fatalf("a malformed file must not classify as absent: %v", err)
		}
		var ce *ConfigError
		if !errors.As(err, &ce) {
			t.Fatalf("err = %T, want a *ConfigError carrying the offending key", err)
		}
		if ce.Key != "timeout" {
			t.Fatalf("ConfigError.Key = %q, want %q", ce.Key, "timeout")
		}
		if !strings.Contains(err.Error(), "timeout") {
			t.Fatalf("error message %q does not name the offending key", err.Error())
		}
	})

	t.Run("unparseable-yaml", func(t *testing.T) {
		_, err := Load(tempRoot(t, "build: [go, build\n"))

		if !errors.Is(err, ErrConfigMalformed) {
			t.Fatalf("Load(not yaml) = %v, want ErrConfigMalformed", err)
		}
		if errors.Is(err, ErrConfigAbsent) {
			t.Fatalf("a file that exists but does not parse must be distinct from an absence: %v", err)
		}
	})

	t.Run("string-not-a-list", func(t *testing.T) {
		_, err := Load(tempRoot(t, "build: go build ./...\n"))

		if !errors.Is(err, ErrConfigMalformed) {
			t.Fatalf("Load(string command) = %v, want ErrConfigMalformed", err)
		}
		var ce *ConfigError
		if !errors.As(err, &ce) {
			t.Fatalf("err = %T, want a *ConfigError naming the key", err)
		}
		if ce.Key != "build" {
			t.Fatalf("ConfigError.Key = %q, want %q", ce.Key, "build")
		}
		msg := err.Error()
		if !strings.Contains(msg, "list") || !strings.Contains(msg, "arguments") {
			t.Fatalf("the refusal must explain that arguments have to be listed, got %q", msg)
		}
	})

	t.Run("empty-file", func(t *testing.T) {
		_, err := Load(tempRoot(t, "\n# nothing but a comment\n"))

		if !errors.Is(err, ErrConfigMalformed) {
			t.Fatalf("Load(declares nothing) = %v, want ErrConfigMalformed — a present but empty file is a problem to state, not a feature to hide (A-05-06)", err)
		}
		if !strings.Contains(err.Error(), "build") {
			t.Fatalf("error message %q should name the keys the loader understands", err.Error())
		}
	})

	t.Run("malformed-exclude", func(t *testing.T) {
		_, err := Load(tempRoot(t, "test: [go, test, ./...]\nexclude: vendor/\n"))

		if !errors.Is(err, ErrConfigMalformed) {
			t.Fatalf("Load(string exclude) = %v, want ErrConfigMalformed", err)
		}
		var ce *ConfigError
		if !errors.As(err, &ce) || ce.Key != "exclude" {
			t.Fatalf("want a *ConfigError naming the exclude key, got %v", err)
		}
	})

	t.Run("error-pattern", func(t *testing.T) {
		const declared = `^(FAIL|ERROR)\s+\S+`
		cfg, err := Load(tempRoot(t, "test: [go, test, ./...]\nerror_pattern: \"^(FAIL|ERROR)\\\\s+\\\\S+\"\n"))
		if err != nil {
			t.Fatalf("Load(error_pattern) = %v, want no error", err)
		}
		if cfg.ErrorPattern != declared {
			t.Fatalf("ErrorPattern = %q, want the declared %q — the loader validates the shape and leaves the regexp engine to the classifier", cfg.ErrorPattern, declared)
		}
	})

	t.Run("malformed-error-pattern", func(t *testing.T) {
		_, err := Load(tempRoot(t, "test: [go, test, ./...]\nerror_pattern: [\"^FAIL\"]\n"))

		if !errors.Is(err, ErrConfigMalformed) {
			t.Fatalf("Load(list pattern) = %v, want ErrConfigMalformed", err)
		}
		var ce *ConfigError
		if !errors.As(err, &ce) || ce.Key != "error_pattern" {
			t.Fatalf("want a *ConfigError naming the error_pattern key, got %v", err)
		}
	})

	t.Run("empty-error-pattern", func(t *testing.T) {
		_, err := Load(tempRoot(t, "test: [go, test, ./...]\nerror_pattern: \"\"\n"))

		if !errors.Is(err, ErrConfigMalformed) {
			t.Fatalf("Load(pattern: \"\") = %v, want ErrConfigMalformed — the empty regular expression matches every line", err)
		}
	})

	t.Run("symlink", func(t *testing.T) {
		root := t.TempDir()
		target := filepath.Join(t.TempDir(), "elsewhere.yaml")
		if err := os.WriteFile(target, []byte("build: [go, build, ./...]\n"), 0o600); err != nil {
			t.Fatalf("write target: %v", err)
		}
		if err := os.Symlink(target, filepath.Join(root, ConfigFileName)); err != nil {
			t.Fatalf("symlink: %v", err)
		}

		_, err := Load(root)
		if !errors.Is(err, ErrConfigUnreadable) {
			t.Fatalf("Load(symlinked config) = %v, want ErrConfigUnreadable — a symlink is refused, never followed", err)
		}
		if errors.Is(err, ErrConfigMalformed) || errors.Is(err, ErrConfigAbsent) {
			t.Fatalf("a refused symlink is neither malformed nor absent: %v", err)
		}
	})

	t.Run("outside-root", func(t *testing.T) {
		// A root spelled with a parent component would resolve the
		// configuration path outside the tree the caller named. The refusal is
		// fail-closed and happens before any read, so this assertion does not
		// depend on what the parent directory contains.
		_, err := Load(filepath.Join("..", ".."))

		if !errors.Is(err, ErrConfigUnreadable) {
			t.Fatalf("Load(root above the tree) = %v, want ErrConfigUnreadable", err)
		}
		if errors.Is(err, ErrConfigAbsent) {
			t.Fatalf("an escaping root must be refused rather than reported as absent: %v", err)
		}
	})

	t.Run("guard", func(t *testing.T) {
		root := filepath.Join(string(filepath.Separator)+"a", "b")
		cases := []struct {
			name string
			path string
			want bool
		}{
			{"inside", filepath.Join(root, ConfigFileName), true},
			{"root itself", root, true},
			{"sibling with the root as a name prefix", root + "-evil" + string(filepath.Separator) + ConfigFileName, false},
			{"parent component", filepath.Join(root, "..", ConfigFileName), false},
			{"elsewhere entirely", filepath.Join(string(filepath.Separator), "etc", ConfigFileName), false},
		}
		for _, tc := range cases {
			if got := insideDir(root, tc.path); got != tc.want {
				t.Errorf("insideDir(%q, %q) = %v, want %v", root, tc.path, got, tc.want)
			}
		}
	})
}
