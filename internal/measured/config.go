package measured

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// ConfigFileName is the name of the read-only project configuration file. It is
// resolved against the repository root the caller has already discovered, so
// the tool reads it at exactly one place and never goes looking for it.
//
// The name is a constant rather than a literal repeated at the loader, the
// tests and the documentation, because those three disagreeing is how a
// configuration silently stops being read: a file the user wrote under one
// spelling would simply never be found by a loader looking for another.
//
// It is deliberately not `.planning/config.json`. That path belongs to GSD's
// own schema, and v1's read-only invariant forbids this tool writing planning
// artifacts at all. A configuration whose values the tool *executes* belongs in
// a file the user owns, reviews and commits — a file this tool only ever reads
// (D-01).
const ConfigFileName = ".efx-next.yaml"

// DefaultTimeout bounds one configured command's run when the configuration
// does not override it (D-04).
//
// A default exists so that a user who writes only a command still gets a
// bounded run; it is deliberately generous, because the cost of killing a slow
// build too early is a false failure, while the cost of a run that never ends
// is a process the user has to hunt down. The `timeout` key exists precisely so
// this number is not the only possible one.
const DefaultTimeout = 120 * time.Second

// The loader's three outcomes, as sentinels a caller branches on with
// errors.Is. The vocabulary mirrors internal/gsd's: absence is state, damage is
// not.
var (
	// ErrConfigAbsent reports that no configuration file exists at the root.
	//
	// It is not a failure the user should be shown: D-03 makes no configuration
	// mean no feature, so a caller hides the build/test surface entirely rather
	// than reporting an error about a file the user never wrote.
	ErrConfigAbsent = errors.New("no project configuration")

	// ErrConfigMalformed reports a configuration file that exists but cannot be
	// understood: bytes that are not YAML, a value of the wrong shape, a key
	// whose value does not parse.
	//
	// It is the opposite of absence for the caller: the user asked for the
	// feature by writing the file, so a malformed one is a problem to state
	// rather than a surface to hide.
	ErrConfigMalformed = errors.New("malformed project configuration")

	// ErrConfigUnreadable reports a configuration file that exists but must not
	// or cannot be read: a symlink, a path that escapes the repository root, a
	// permission failure, or a file that is not a regular file at all.
	//
	// It is distinct from malformed because the remedy is different — nothing
	// the user can edit inside the file fixes it, and the file's contents were
	// never seen.
	ErrConfigUnreadable = errors.New("unreadable project configuration")
)

// ConfigError is the loader's typed failure. It carries the file the failure
// concerns, the key at fault when a single key is at fault, and wraps one of the
// three sentinels so the caller can classify with errors.Is while still being
// able to print something specific.
//
// The shape follows this project's other typed errors (follow.Error,
// watch.Error, planningWatchError): a failure names what it was doing and what
// it was doing it to, so no caller ever has to string-match a message.
type ConfigError struct {
	// Path is the configuration file the failure concerns. It is empty only for
	// a failure about the root the caller supplied, where no file was resolved.
	Path string

	// Key is the YAML key at fault — "timeout", "build" — or empty when the
	// failure is not attributable to one key. A duration that does not parse is
	// the reason this field exists: "your timeout is wrong" is actionable where
	// "your configuration is wrong" is not.
	Key string

	// Err is the cause, and it is one of the three sentinels (possibly wrapped
	// with detail), which is what makes errors.Is work on the classification
	// while the detail stays printable.
	Err error
}

func (e *ConfigError) Error() string {
	switch {
	case e.Key != "":
		return fmt.Sprintf("project configuration %s: key %q: %v", e.Path, e.Key, e.Err)
	case e.Path != "":
		return fmt.Sprintf("project configuration %s: %v", e.Path, e.Err)
	default:
		return fmt.Sprintf("project configuration: %v", e.Err)
	}
}

func (e *ConfigError) Unwrap() error { return e.Err }

// Config is what the user declared, translated into an argument list per
// command.
//
// Build and Test are nil when the file carries no such key, and
// non-nil-but-empty when the file declares the key with an empty list. The two
// are different facts and the loader never conflates them (D-03): nil is "the
// user did not ask for this command", so the caller renders no binding and no
// row at all, while an empty list is "the user declared a command that names no
// program", which is a value the runner refuses out loud. Test with
// BuildDeclared/TestDeclared or reflect.DeepEqual — slices.Equal reports the
// absent and the declared-empty cases as equal, which is exactly the
// distinction D-03 turns on.
//
// Timeout is never zero on a successful load: a file that declares none gets
// DefaultTimeout. Exclude is D-16's optional user key and is nil when absent.
//
// ErrorPattern is D-06's optional override of the error-classification rule,
// empty when the file declares none. The loader checks only that it is a
// non-empty scalar string; whether it is a pattern the regexp engine can run is
// the classifier's question, asked once when the classifier is built, and a
// pattern that does not compile is a configuration problem reported there
// rather than a rule silently ignored here.
type Config struct {
	Build        []string
	Test         []string
	Timeout      time.Duration
	Exclude      []string
	ErrorPattern string
}

// BuildDeclared reports whether the configuration carries a build key.
//
// It is the question D-03's caller actually asks — does this command exist for
// this project — and it is deliberately not `len(c.Build) > 0`: a declared
// command that lists no arguments is declared, and hiding it would leave the
// user's file silently ignored.
func (c Config) BuildDeclared() bool { return c.Build != nil }

// TestDeclared reports whether the configuration carries a test key. See
// BuildDeclared for why this is not a length test.
func (c Config) TestDeclared() bool { return c.Test != nil }

// Load reads the project configuration at root — the repository root the caller
// discovered, never a path a file names — and translates it into a Config.
//
// It reads exactly one file, through the same discipline the planning walk uses
// for its artifacts: an Lstat first, so a symlink is refused rather than
// followed to wherever it points, and a containment check, so a resolved path
// that leaves the root is refused before any open (T-05-17).
//
// Absence is returned as ErrConfigAbsent with the zero Config — never a
// partially populated one, so a caller that ignores the error cannot mistake a
// missing file for a configured project (D-03).
func Load(root string) (Config, error) {
	path, err := configPath(root)
	if err != nil {
		return Config{}, err
	}

	info, err := os.Lstat(path)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist):
		return Config{}, &ConfigError{Path: path, Err: ErrConfigAbsent}
	default:
		return Config{}, &ConfigError{Path: path, Err: fmt.Errorf("%w: %v", ErrConfigUnreadable, err)}
	}
	if !info.Mode().IsRegular() {
		return Config{}, &ConfigError{Path: path, Err: fmt.Errorf("%w: not a regular file; a symlink is refused rather than followed", ErrConfigUnreadable)}
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, &ConfigError{Path: path, Err: fmt.Errorf("%w: %v", ErrConfigUnreadable, err)}
	}
	return parseConfig(path, raw)
}

// configPath resolves the one file Load reads, and refuses any spelling whose
// joined path leaves root.
//
// The join itself cannot escape — ConfigFileName is a constant with no
// separator — so this is a structural guard rather than a live filter: it is
// applied where the join happens so that a later reader adding a second
// join from some other source inherits the rule instead of having to
// rediscover it. It is internal/gsd's underDir discipline (PATTERNS Shared
// Pattern 9, the bounded symlink-refusing walk): a raw `..` component is
// rejected before anything else, so the guard never leans on filepath.Rel's
// cleaning to neutralise a traversal spelling, and the relative spelling must
// then be the directory itself or lie beneath it with a separator boundary.
func configPath(root string) (string, error) {
	if root == "" {
		return "", &ConfigError{Err: fmt.Errorf("%w: empty repository root", ErrConfigUnreadable)}
	}
	path := filepath.Join(root, ConfigFileName)
	if !insideDir(root, path) {
		return "", &ConfigError{Path: path, Err: fmt.Errorf("%w: the configuration path escapes the repository root", ErrConfigUnreadable)}
	}
	return path, nil
}

// insideDir reports whether path stays inside dir. See configPath for the rule
// it implements and why it is spelled this way rather than normalised away.
func insideDir(dir, path string) bool {
	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		if part == ".." {
			return false
		}
	}
	rel, err := filepath.Rel(dir, path)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// wireConfig is the file's shape as decoded, before any translation into the
// runtime type. Every field is a yaml.Node rather than the value it will become,
// for one reason: the loader owes a different message to an absent key, a key
// holding the wrong shape, and a key holding an unusable value, and a node
// preserves all three distinctions that decoding straight into the typed struct
// would collapse into one decoder error.
type wireConfig struct {
	Build        yaml.Node `yaml:"build"`
	Test         yaml.Node `yaml:"test"`
	Timeout      yaml.Node `yaml:"timeout"`
	Exclude      yaml.Node `yaml:"exclude"`
	ErrorPattern yaml.Node `yaml:"error_pattern"`
}

// parseConfig translates a decoded file into a Config. Every value here is
// untrusted input in the ASVS V5 sense — it was written by a person and edited
// by whatever else touches their tree — so each is validated into a typed value
// once, here, and nothing downstream re-parses a string.
func parseConfig(path string, raw []byte) (Config, error) {
	var wire wireConfig
	if err := yaml.Unmarshal(raw, &wire); err != nil {
		return Config{}, &ConfigError{Path: path, Err: fmt.Errorf("%w: %v", ErrConfigMalformed, err)}
	}

	// A file that carries none of the keys this tool understands declares
	// nothing: the feature it was written to configure cannot appear, so the
	// user is told rather than left with a file that appears to do nothing.
	// This is also where a misspelled key surfaces — `bulid:` is not silently
	// a repository with no build command (A-05-06).
	if absent(wire.Build) && absent(wire.Test) && absent(wire.Timeout) && absent(wire.Exclude) && absent(wire.ErrorPattern) {
		return Config{}, &ConfigError{Path: path, Err: fmt.Errorf("%w: the file declares none of the keys this tool understands (%s, %s, %s, %s, %s)",
			ErrConfigMalformed, "build", "test", "timeout", "exclude", "error_pattern")}
	}

	cfg := Config{}
	var err error
	if cfg.Build, err = commandArgv(path, "build", wire.Build); err != nil {
		return Config{}, err
	}
	if cfg.Test, err = commandArgv(path, "test", wire.Test); err != nil {
		return Config{}, err
	}
	if cfg.Exclude, err = excludeList(path, wire.Exclude); err != nil {
		return Config{}, err
	}
	if cfg.Timeout, err = timeoutValue(path, wire.Timeout); err != nil {
		return Config{}, err
	}
	if cfg.ErrorPattern, err = patternValue(path, wire.ErrorPattern); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// absent reports whether a key was not present in the document at all. A zero
// yaml.Node is what a decoder leaves behind for a key it never saw; a key that
// is present always has a kind, including the bare `build:` form (a null scalar,
// which is present and therefore not absent).
func absent(n yaml.Node) bool { return n.Kind == 0 }

// commandArgv turns an absent key into nil, a declared list into its arguments
// verbatim, and everything else into a message the user can act on.
//
// The rejected shapes are the ones a shell would have accepted: a command
// written as a single string with spaces, or as a scalar of any kind. Passing
// such a value to a shell is exactly what D-02 forbids, so the refusal names
// the fix rather than reporting a type mismatch.
func commandArgv(path, key string, n yaml.Node) ([]string, error) {
	if absent(n) {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, &ConfigError{Path: path, Key: key, Err: fmt.Errorf(
			"%w: a command must be a list of arguments, one per element — e.g. [go, build, ./...] — not a single string; this tool never runs a shell, so each argument has to be its own entry",
			ErrConfigMalformed)}
	}
	// A declared-but-empty list stays a non-nil empty slice: "the user declared
	// a command that names no program" must not decode into the same value as
	// "there is no such command" (D-03).
	argv := make([]string, 0, len(n.Content))
	for _, item := range n.Content {
		if item.Kind != yaml.ScalarNode || item.Tag == "!!null" {
			return nil, &ConfigError{Path: path, Key: key, Err: fmt.Errorf(
				"%w: every argument must be a plain scalar; argument %d is not", ErrConfigMalformed, len(argv)+1)}
		}
		argv = append(argv, item.Value)
	}
	return argv, nil
}

// excludeList validates D-16's optional `exclude` key: an absent key is nil, a
// list is its entries, anything else is malformed. It shares commandArgv's rule
// for the same reason — the entries are paths, and a single string would have to
// be split by a rule this tool does not have.
func excludeList(path string, n yaml.Node) ([]string, error) {
	if absent(n) {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, &ConfigError{Path: path, Key: "exclude", Err: fmt.Errorf(
			"%w: exclusions must be a list of entries, one per element — e.g. [vendor/, \"*.pb.go\"]", ErrConfigMalformed)}
	}
	entries := make([]string, 0, len(n.Content))
	for _, item := range n.Content {
		if item.Kind != yaml.ScalarNode || item.Tag == "!!null" {
			return nil, &ConfigError{Path: path, Key: "exclude", Err: fmt.Errorf(
				"%w: every exclusion must be a plain scalar; entry %d is not", ErrConfigMalformed, len(entries)+1)}
		}
		entries = append(entries, item.Value)
	}
	return entries, nil
}

// timeoutValue reads D-04's override through the standard library's duration
// parser, with no bare-number convenience: `120` is not 120 seconds, and a
// value that does not parse is a configuration error naming the key rather than
// a silently substituted default. A user who wrote `2 minutes` is owed the
// information that the tool wanted `2m`.
func timeoutValue(path string, n yaml.Node) (time.Duration, error) {
	if absent(n) {
		return DefaultTimeout, nil
	}
	if n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return 0, &ConfigError{Path: path, Key: "timeout", Err: fmt.Errorf(
			"%w: the timeout must be a single duration value — e.g. 120s or 2m", ErrConfigMalformed)}
	}
	d, err := time.ParseDuration(n.Value)
	if err != nil {
		return 0, &ConfigError{Path: path, Key: "timeout", Err: fmt.Errorf("%w: %v (want a duration such as 120s or 2m)", ErrConfigMalformed, err)}
	}
	if d <= 0 {
		return 0, &ConfigError{Path: path, Key: "timeout", Err: fmt.Errorf("%w: the timeout must be positive", ErrConfigMalformed)}
	}
	return d, nil
}

// patternValue validates D-06's optional `error_pattern` key: an absent key is
// the empty string, a non-empty scalar is the pattern text, anything else is
// malformed.
//
// The loader deliberately stops at the shape. Whether the text is something the
// regexp engine can run is the classifier's question, asked once when the
// classifier is built (classify.go), where the answer is a typed error naming
// both the key and the pattern. Splitting it that way keeps this file free of
// the regexp package and keeps the refusal where the rule lives.
//
// A declared-but-empty pattern is refused rather than treated as no pattern:
// the empty regular expression matches every line, so accepting it would turn
// "count my errors" into "count my output" while looking like an unset key.
func patternValue(path string, n yaml.Node) (string, error) {
	if absent(n) {
		return "", nil
	}
	if n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return "", &ConfigError{Path: path, Key: "error_pattern", Err: fmt.Errorf(
			"%w: the error pattern must be a single regular expression — e.g. \"^FAIL\"", ErrConfigMalformed)}
	}
	if n.Value == "" {
		return "", &ConfigError{Path: path, Key: "error_pattern", Err: fmt.Errorf(
			"%w: the error pattern is empty, and an empty pattern matches every line; remove the key instead", ErrConfigMalformed)}
	}
	return n.Value, nil
}
