package measured

import (
	"path"
	"strings"
	"sync"

	"github.com/hhatto/gocloc"
)

// languages returns the counting library's table of languages, building it on
// first use and returning the same one on every call after that.
//
// It is built once for the process rather than once per file because it holds
// several hundred languages, each with its own comment syntaxes, and rebuilding
// that per path would cost more than the counting it exists to serve. It is
// built on first use rather than at start-up so a run that never asks for a
// line count never pays for it.
//
// The table is shared and is only ever read — the counter does not modify the
// language it is handed — which is what makes handing the same *Language to
// every file of a walk safe.
var languages = sync.OnceValue(gocloc.NewDefinedLanguages)

// namedFiles maps a whole filename to the key the library resolves it by.
//
// Some languages are decided by a file's name rather than by its extension:
// `Makefile` and `CMakeLists.txt` have no extension at all, and `pom.xml` is
// Maven rather than XML. The library resolves these itself, in an unexported
// function that also opens the file to read a shebang line — a working-tree
// read, which D-14 forbids outright — so the name-only half of that rule is
// restated here and the reading half is left out.
//
// The right-hand side is an extension-table key, not a language name, so that
// both of this resolver's lookups end at the same place: the key goes through
// gocloc.Exts to a language name and then through the registry to the language
// itself. The list is short and changes only when the library's does.
var namedFiles = map[string]string{
	"meson.build":       "meson",
	"meson_options.txt": "meson",
	"CMakeLists.txt":    "cmake",
	"configure.ac":      "m4",
	"Makefile.am":       "makefile",
	"build.xml":         "Ant",
	"pom.xml":           "maven",
	"justfile":          "just",
	"makefile":          "makefile",
	"nukefile":          "nu",
}

// LanguageFor maps a repository-relative path to the language its contents are
// counted as, and reports whether there is one.
//
// The second result is not a convenience. The counting library dereferences the
// language it is given on its very first statement, so a nil language is a
// panic — and a panic raised inside a tea.Cmd takes the whole program down on a
// key press (T-05-19). Making resolution a value the caller has to test is what
// keeps that panic unreachable: there is no way to obtain a *gocloc.Language
// from here without also being told whether there is one.
//
// Two lookups are tried, in this order, and the order is part of the contract:
//
//  1. The file's name, matched whole, exactly and then lowercased. A name wins
//     over a suffix when it matches: `pom.xml` is Maven, not XML, which is the
//     answer the library itself gives.
//  2. The file's extension without its dot, matched exactly and then
//     lowercased. `main.go` and `main.Go` resolve alike, while the library's
//     capitalised keys — `S` for Assembly, `Ant` — keep the meaning that case
//     carries.
//
// An exact match is tried before a lowercased one in both, because lowercasing
// first would collapse two keys the library keeps apart.
//
// Unlike the library's own resolution this opens nothing: it reads the path's
// name and stops there. The library reads a file's first line when a suffix
// alone is ambiguous, and that is exactly the working-tree read the measurement
// must not make (D-14).
func LanguageFor(name string) (*gocloc.Language, bool) {
	base := baseName(name)

	if key, ok := namedFileKey(base); ok {
		return languageFor(key)
	}

	ext := strings.TrimPrefix(path.Ext(base), ".")
	if ext == "" {
		return nil, false
	}
	if key, ok := extensionKey(ext); ok {
		return languageFor(key)
	}
	return nil, false
}

// namedFileKey looks a basename up in namedFiles, as written and then
// lowercased.
func namedFileKey(base string) (string, bool) {
	if key, ok := namedFiles[base]; ok {
		return key, true
	}
	key, ok := namedFiles[strings.ToLower(base)]
	return key, ok
}

// extensionKey reports whether the library's table knows this extension, and
// returns the table key to resolve it by — the extension as the table spells
// it, which is not always the extension as the path spells it.
func extensionKey(ext string) (string, bool) {
	if _, ok := gocloc.Exts[ext]; ok {
		return ext, true
	}
	lower := strings.ToLower(ext)
	if _, ok := gocloc.Exts[lower]; ok {
		return lower, true
	}
	return "", false
}

// languageFor turns an extension-table key into the language the counter wants:
// the key names a language in the table, and the table's language name is the
// registry's key.
//
// A key the table knows but the registry does not is reported as unresolved
// rather than as a nil language, because "the library cannot count this" and
// "here is a language" are the two outcomes the caller branches on, and a nil
// language would be neither.
func languageFor(key string) (*gocloc.Language, bool) {
	name, ok := gocloc.Exts[key]
	if !ok {
		return nil, false
	}
	lang, ok := languages().Langs[name]
	if !ok {
		return nil, false
	}
	return lang, true
}
