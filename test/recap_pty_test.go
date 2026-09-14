package test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeMinimalPlanningTree writes the smallest real GSD tree the recap can be
// populated from: one ROADMAP.md declaring one phase. A phase with no directory
// is state rather than damage (the live tree has such phases too), so the tree
// needs no phase directory, no plan and no STATE.md to make the report render —
// and the omissions are deliberate, so this fixture cannot start failing when
// an unrelated artifact's grammar moves.
func writeMinimalPlanningTree(t *testing.T, root string) {
	t.Helper()
	planning := filepath.Join(root, ".planning")
	if err := os.MkdirAll(planning, 0o755); err != nil {
		t.Fatalf("create %s: %v", planning, err)
	}
	roadmap := "# Roadmap\n\n- [ ] **Phase 1: Alpha**\n"
	if err := os.WriteFile(filepath.Join(planning, "ROADMAP.md"), []byte(roadmap), 0o644); err != nil {
		t.Fatalf("write ROADMAP.md: %v", err)
	}
}

// TestRecapPTY is the tracer's end-to-end proof: the view switch and the
// drill-down are driven through the built binary under a real PTY, so the
// cmd/efx-next -> tui.Run -> gsd.Parse(root) path is exercised as one path
// rather than only in-process. The token the switch keys on is the Position
// heading: it belongs to the recap's report and to no log frame, so seeing it
// means Tab reached a recap that parsed the project root. The drill-down then
// keys on the phase-level copy — a literal no root frame carries — and on the
// report coming back after the ascent. It ends on the liveness promise the
// whole dashboard rests on: the recap re-reads the planning tree because the
// tree changed, not because a key asked it to.
func TestRecapPTY(t *testing.T) {
	repo := newTempRepo(t)
	writeMinimalPlanningTree(t, repo)

	s := startPTY(t, repo)
	s.waitForOutput(t, altScreenEnter, 10*time.Second)
	// The log frame is up before the switch is driven — waiting for the "help"
	// hint is what makes the Tab write race-free, exactly as TestTerminalRestore
	// waits before writing its quit.
	s.waitForOutput(t, "help", 10*time.Second)

	if _, err := io.WriteString(s.stdin, "\t"); err != nil {
		t.Fatalf("write tab: %v", err)
	}
	s.waitForOutput(t, "Position", 10*time.Second)

	// The drill-down leg: Enter opens the phase the cursor is on — the tree
	// declares one phase and no directory, so its page is the level that states
	// the zero — and Esc comes back to the root. Both waits are mark-scoped
	// because both literals have been on screen once already: the phase-level
	// copy replaced the root's report, and the root's report replaced it back.
	descent := s.mark()
	if _, err := io.WriteString(s.stdin, "\r"); err != nil {
		t.Fatalf("write enter: %v", err)
	}
	s.waitForOutputAfter(t, descent, "no plans in this phase", 10*time.Second)

	ascent := s.mark()
	if _, err := io.WriteString(s.stdin, "\x1b"); err != nil {
		t.Fatalf("write esc: %v", err)
	}
	s.waitForOutputAfter(t, ascent, "Position", 10*time.Second)

	// The liveness leg: from here the test writes nothing to stdin. The binary
	// is sitting on the recap's root frame, the phase directory is created and
	// the ROADMAP that declares the phase is rewritten in place, and the proof
	// is the new phase's name arriving on the screen no key asked for. The
	// artifact is written the way a GSD tool writes it — one whole file, in
	// place — because the source's debounce is what makes the read land after
	// the write; nothing here is a synchronization step. The mark is taken
	// before either write so the wait can only be satisfied by output that
	// followed them.
	live := s.mark()
	phaseDir := filepath.Join(repo, ".planning", "phases", "02-livewrite")
	if err := os.MkdirAll(phaseDir, 0o755); err != nil {
		t.Fatalf("create %s: %v", phaseDir, err)
	}
	roadmap := "# Roadmap\n\n- [ ] **Phase 1: Alpha**\n- [ ] **Phase 2: Livewrite**\n"
	if err := os.WriteFile(filepath.Join(repo, ".planning", "ROADMAP.md"), []byte(roadmap), 0o644); err != nil {
		t.Fatalf("rewrite ROADMAP.md: %v", err)
	}
	s.waitForOutputAfter(t, live, "Livewrite", 10*time.Second)

	if _, err := io.WriteString(s.stdin, "q"); err != nil {
		t.Fatalf("write q: %v", err)
	}
	if code := s.waitExit(t, 10*time.Second); code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}

	ts := s.transcript(t)
	if !strings.Contains(ts, altScreenEnter) {
		t.Fatalf("the session never entered the alt screen:\n%q", ts)
	}
	if !strings.Contains(ts, altScreenLeave) {
		t.Fatalf("the session never left the alt screen:\n%q", ts)
	}
}
