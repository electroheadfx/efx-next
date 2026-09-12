package render

import (
	"io"
	"time"

	"github.com/lmarques/efx-next/internal/log"
)

// WriteText writes the lg1-shaped text mirror: one line per commit — graph
// prefix, short hash, relative author date, subject, author, decorations —
// followed by the commit's raccord lines, never word-wrapped.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func WriteText(w io.Writer, win log.Window, p Profile) error {
	return nil
}

// textRow renders one commit row, applying SGR only when p.Enabled.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func textRow(c log.Commit, p Profile, now time.Time) string {
	return ""
}

// relativeAuthorDate computes the "(N units ago)" label in Go from the ISO
// authorDate, per the decision lock.
//
// PLACEHOLDER: implemented in the GREEN phase of this task.
func relativeAuthorDate(iso string, now time.Time) string {
	return ""
}
