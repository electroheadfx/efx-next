package render

import (
	"os"

	"golang.org/x/term"
)

// Profile carries the two facts resolved once at startup: Enabled is the
// colour decision, Terminal is the stdout-is-a-terminal decision. They answer
// different questions and neither may stand in for the other — --color=never
// on a TTY reports Terminal true, --color=always into a pipe reports it false.
type Profile struct {
	// Enabled decides whether the presenters may emit SGR sequences.
	Enabled bool
	// Terminal publishes the terminal probe's own result so a consumer (for
	// instance plan 01-02's text --follow guard) can tell a TTY from a pipe
	// without calling the probe or inferring it from Enabled.
	Terminal bool
}

// ProfileFrom resolves the colour profile from the --color mode and the
// stream the presenters will write to.
//
// This is the only place in the binary that probes the terminal or reads the
// colour-off environment variable; every consumer works from the resolved
// Profile and inspects neither the environment nor the stream itself.
//
// The probe is x/term's IsTerminal rather than the stdlib os.ModeCharDevice
// check, which misreports /dev/null as a terminal and would colour
// `efx-next log > /dev/null` (decision lock).
func ProfileFrom(mode string, stdout *os.File) Profile {
	terminal := term.IsTerminal(int(stdout.Fd()))
	return Profile{
		Enabled:  colorEnabled(mode, terminal, os.Getenv("NO_COLOR")),
		Terminal: terminal,
	}
}

// colorEnabled is the pure colour matrix: never disables unconditionally,
// always enables unconditionally, and auto (or any unrecognised value)
// disables when the colour-off variable is present and non-empty, otherwise
// follows the terminal probe.
func colorEnabled(mode string, terminal bool, noColor string) bool {
	switch mode {
	case "never":
		return false
	case "always":
		return true
	default:
		return terminal && noColor == ""
	}
}
