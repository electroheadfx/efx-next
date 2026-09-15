package measured

import "testing"

// TestLanguageFor pins the resolver's two lookups, their order, and the one
// outcome the counter cannot be handed.
//
// The unresolved case is asserted as a distinguishable outcome rather than as a
// language named the empty string, because that distinction is the whole reason
// this function returns two values: the counter dereferences what it is given
// on its first statement, so an unresolved path that still produced a language
// would be a panic on a key press (T-05-19).
func TestLanguageFor(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		// An unambiguous extension.
		{path: "main.go", want: "Go"},
		{path: "internal/measured/loc.go", want: "Go"},
		{path: "web/app.js", want: "JavaScript"},
		{path: "api/service.py", want: "Python"},

		// A case-variant extension resolves to the same language rather than
		// falling out of the figure for a spelling nobody thought about.
		{path: "main.Go", want: "Go"},
		{path: "web/App.JS", want: "JavaScript"},
		{path: "docs/README.MD", want: "Markdown"},

		// A file whose name decides its language. `pom.xml` is the interesting
		// one: XML is a language the table knows, so a resolver that tried the
		// extension first would answer XML and be wrong.
		{path: "Makefile", want: "Makefile"},
		{path: "MAKEFILE", want: "Makefile"},
		{path: "pom.xml", want: "Maven"},
		{path: "build.xml", want: "Ant"},
		{path: "CMakeLists.txt", want: "CMake"},
		{path: "meson.build", want: "Meson"},
		{path: "justfile", want: "Just"},
	}

	for _, c := range cases {
		lang, ok := LanguageFor(c.path)
		switch {
		case !ok:
			t.Errorf("LanguageFor(%q) did not resolve, want %s", c.path, c.want)
		case lang == nil:
			t.Errorf("LanguageFor(%q) resolved to a nil language with ok true: the counter would dereference it", c.path)
		case lang.Name != c.want:
			t.Errorf("LanguageFor(%q) = %s, want %s", c.path, lang.Name, c.want)
		}
	}

	t.Run("a path of no resolvable language is unresolved, not zero-valued", func(t *testing.T) {
		for _, path := range []string{
			"LICENSE",    // no extension at all
			"NOTES.qqzz", // an extension the table does not know
			"",           // nothing to go on
			"dir/",       // a directory-shaped path
		} {
			lang, ok := LanguageFor(path)
			if ok {
				t.Errorf("LanguageFor(%q) resolved to %v, want unresolved", path, lang.Name)
			}
			if lang != nil {
				t.Errorf("LanguageFor(%q) returned a non-nil language with ok false: %v", path, lang.Name)
			}
		}
	})
}
