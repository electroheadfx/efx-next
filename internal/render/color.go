package render

import "os"

// Profile carries the two facts resolved once at startup: Enabled is the
// colour decision, Terminal is the stdout-is-a-terminal decision. They answer
// different questions and neither stands in for the other.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
type Profile struct {
	Enabled  bool
	Terminal bool
}

// ProfileFrom resolves the colour profile from --color and the stream.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func ProfileFrom(mode string, stdout *os.File) Profile {
	return Profile{}
}

// colorEnabled is the pure colour matrix.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func colorEnabled(mode string, terminal bool, noColor string) bool {
	return false
}
