// Package tui is the interactive tier: one bubbletea model that renders the
// Phase-1 pipeline's bounded window as a keyboard-driven Log view.
//
// The tier invariant is the same discipline internal/follow states for its
// loop: Update and View are pure functions of the messages the model has
// received, there is no I/O in either, and the only goroutine this package
// starts is the follower — launched from Init(), never from main, because
// Program.Send writes to an unbuffered channel and a send issued before the
// event loop runs would block (or leak) rather than deliver (Pitfall 2).
//
// Nothing here forks git: the model is handed a git directory and a
// constructed follow.Options, exactly like runFollow. Styling is reconstructed
// from the sanitized model through internal/render's palette; no git-produced
// byte is ever forwarded (T-01-01, T-02-01).
package tui

import (
	"context"
	"errors"
	"sync"
	"time"

	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"github.com/lmarques/efx-next/internal/follow"
	"github.com/lmarques/efx-next/internal/log"
	"github.com/lmarques/efx-next/internal/render"
	"github.com/lmarques/efx-next/internal/watch"
)

// mode is the UI-SPEC's strict precedence ladder: prompt > help > filter >
// quit. Only log and help exist in this plan; modePrompt is reserved for the
// `/` filter prompt (plan 02-06) so the enum does not need reshaping later.
type mode int

const (
	modeLog mode = iota
	modeHelp
	modePrompt
)

// windowMsg carries one follower window into the update loop. gen is the
// follower epoch that emitted it: a superseded follower (retired by `r`) must
// not deliver its last window after the refresh started.
type windowMsg struct {
	gen int
	win log.Window
}

// followErrMsg reports a non-nil return from Follower.Run. It is the D-12
// degraded state, never an exit: the loaded history stays navigable and the
// banner row announces that watching stopped.
type followErrMsg struct {
	gen int
	err error
}

// model is the tea.Model. It owns no I/O beyond the follower goroutine, and
// every field it renders is written on the event-loop goroutine (the follower
// only ever posts messages).
type model struct {
	ctx       context.Context
	gitDir    string
	commonDir string
	opts      follow.Options
	profile   render.Profile

	win         log.Window
	rows        []string
	width       int
	height      int
	mode        mode
	loading     bool
	rootReached bool
	// anchor is the identity of the commit the cursor sits on (D-10): a
	// refresh re-extracts and must keep the user where they were. Empty
	// before the cursor model lands in plan 02-03.
	anchor string
	// followErr is the last non-nil Follower.Run return. The banner renders a
	// fixed literal for it; the error value itself never enters the frame
	// (T-02-04) and reaches the user through stderr on exit.
	followErr error

	// now is the clock seam. Relative labels are computed when a window
	// arrives and stored in the row strings, so render() itself never reads
	// the clock and stays byte-stable (Pitfall 4, T-02-05).
	now func() time.Time

	keys KeyMap
	help help.Model

	// mu guards the follower handle, its epoch and Close(). The emit closure
	// and the follower goroutine run off the event loop and touch both.
	mu        sync.Mutex
	follower  *follow.Follower
	followGen int

	// send posts a message into the program. runTUI assigns it Program.Send
	// before Run; tests assign a collector.
	send func(tea.Msg)
}

// newModel constructs the Log view for one repository. It performs no I/O:
// the follower is created inside Init's goroutine.
func newModel(ctx context.Context, gitDir, commonDir string, opts follow.Options, profile render.Profile) *model {
	h := help.New()
	// The chrome is dim default-foreground, never a palette of its own. The
	// zero Styles render plain text, so the help component can never introduce
	// a third-party SGR sequence (or truecolor) into the frame, and the
	// monochrome fixture holds no ESC byte.
	h.Styles = help.Styles{}
	h.ShortSeparator = "  " // two ASCII spaces: U+00B7 is width-ambiguous
	h.FullSeparator = "    "
	h.Ellipsis = ""

	return &model{
		ctx:       ctx,
		gitDir:    gitDir,
		commonDir: commonDir,
		opts:      opts,
		profile:   profile,
		win:       log.Window{Commits: []log.Commit{}},
		// The pane is never blank at launch: the first frame carries the
		// loading row until the follower's initial emission lands.
		loading: true,
		now:     time.Now,
		keys:    defaultKeyMap(),
		help:    h,
	}
}

// Run builds the program for one repository, hands the model the Program.Send
// seam, and blocks until the user quits. It is the only constructor of the
// tea.Program, and it is constructed with no option that would disable panic
// catching: the framework's recoverFromPanic path is what restores the
// terminal on a crash (T-02-02).
//
// Assigning send before p.Run is safe because the send closure is only ever
// read from the follower goroutine, which Init starts after the event loop is
// live. The model is released on every return path — including a panic that
// unwind-protects its way back here — because Close is deferred.
func Run(ctx context.Context, gitDir, commonDir string, opts follow.Options, profile render.Profile) error {
	m := newModel(ctx, gitDir, commonDir, opts, profile)
	defer m.Close()
	p := tea.NewProgram(m)
	m.send = p.Send
	_, err := p.Run()
	return err
}

// Init starts the one goroutine this package owns. It runs inside the event
// loop's startup, so the event loop is already live when the follower's first
// emit calls send (Pitfall 2). No initial window is seeded here: Run emits
// exactly once before its loop, and a second seed would duplicate the opening
// frame.
func (m *model) Init() tea.Cmd {
	return func() tea.Msg {
		go m.startFollower()
		return nil
	}
}

// Close releases the follower on every exit path, including a recovered panic
// (runTUI defers it). It is idempotent and safe to call from any goroutine.
func (m *model) Close() {
	m.mu.Lock()
	f := m.follower
	m.follower = nil
	m.followGen++ // retire the epoch: the closing follower's error is expected
	m.mu.Unlock()
	if f != nil {
		_ = f.Close()
	}
}

// Update is a pure function of messages. It handles, in order: a follower
// window, a follower failure, a resize, and key presses. Movement keys are
// deliberately unhandled in this plan and are never forwarded anywhere else,
// which establishes Pitfall 8's one-owner-per-key rule before the viewport
// arrives in plan 02-04.
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case windowMsg:
		if !m.current(msg.gen) {
			return m, nil
		}
		m.setWindow(msg.win)
		return m, nil

	case followErrMsg:
		if !m.current(msg.gen) {
			return m, nil
		}
		m.followErr = msg.err
		m.loading = false
		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyPressMsg:
		return m.updateKey(msg)
	}
	return m, nil
}

// setWindow stores one window and rebuilds its row strings. The rebuild is
// where relative labels are computed: doing it here rather than in render()
// is what makes View() byte-stable between events.
func (m *model) setWindow(win log.Window) {
	m.win = win
	now := m.now()
	rows := make([]string, 0, len(win.Commits))
	for _, c := range win.Commits {
		rows = append(rows, commitRow(c, m.profile, now))
		for _, r := range c.Raccord {
			rows = append(rows, raccordRow(r, m.profile))
		}
	}
	m.rows = rows
	m.loading = false
	m.rootReached = rootLoaded(win)
}

// rootLoaded reports whether the bounded window already contains the graph's
// root commit, which is what turns the trailing row into "end of history".
// Paging beyond one window is plan 02-03's; this is the honest signal
// available from a single window.
func rootLoaded(win log.Window) bool {
	if len(win.Commits) == 0 {
		return false
	}
	last := win.Commits[len(win.Commits)-1]
	return len(last.Parents) == 0
}

// updateKey implements the UI-SPEC's interaction tables for this plan's key
// set. `ctrl+c` is split out of `q` so it quits from every mode while `q`
// stays mode-scoped.
func (m *model) updateKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if keyMatches(msg, m.keys.Interrupt) {
		return m, tea.Quit
	}
	if m.mode == modeHelp {
		// In help mode `?`, `esc` and `q` all close the overlay (UI-SPEC Help
		// mode table); nothing here forwards a movement key anywhere.
		if keyMatches(msg, m.keys.Help, m.keys.Esc, m.keys.Quit) {
			m.mode = modeLog
		}
		return m, nil
	}
	switch {
	case keyMatches(msg, m.keys.Help):
		m.mode = modeHelp
	case keyMatches(msg, m.keys.Quit):
		return m, tea.Quit
	case keyMatches(msg, m.keys.Refresh):
		return m, m.refreshCmd()
	}
	return m, nil
}

// refreshCmd is the D-13 escape hatch: a full re-extract now, bypassing the
// fingerprint gate, keeping the anchor. It is a command, never inline work:
// the follower's emit closure calls Program.Send on an unbuffered channel, so
// a synchronous restart from inside Update would deadlock against itself.
func (m *model) refreshCmd() tea.Cmd {
	return func() tea.Msg {
		go m.refresh()
		return nil
	}
}

// refresh retires the current follower and starts a new one. This is coarse
// but correct: plan 02-02 adds ForceRefresh/SetLimit to internal/follow and
// plan 02-05 rewires `r` onto them.
func (m *model) refresh() {
	m.mu.Lock()
	old := m.follower
	m.follower = nil
	// Retire the old epoch *before* closing it, so its Run can no longer
	// report the shutdown as watcher death and raise a false banner.
	m.followGen++
	m.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	m.startFollower()
}

// startFollower launches one follower under a fresh epoch. The emit closure is
// the only path by which git data reaches the model, and it carries the epoch
// so a superseded follower's last window is dropped rather than applied.
func (m *model) startFollower() {
	m.mu.Lock()
	m.followGen++
	gen := m.followGen
	m.mu.Unlock()

	emit := func(win log.Window) error {
		m.send(windowMsg{gen: gen, win: win})
		return nil
	}
	f, err := follow.New(watch.Roots{GitDir: m.gitDir, CommonDir: m.commonDir}, m.opts, emit)
	if err != nil {
		m.fail(gen, err)
		return
	}
	m.mu.Lock()
	superseded := m.followGen != gen
	if !superseded {
		m.follower = f
	}
	m.mu.Unlock()
	if superseded {
		_ = f.Close()
		return
	}
	if err := f.Run(m.ctx); err != nil {
		m.fail(gen, err)
	}
}

// fail publishes a follower failure only while its epoch is current: the
// non-nil return of a follower we closed on purpose is the refresh working,
// not a degraded state.
func (m *model) fail(gen int, err error) {
	if m.current(gen) {
		m.send(followErrMsg{gen: gen, err: err})
	}
}

// current reports whether gen is still the live follower epoch.
func (m *model) current(gen int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.followGen == gen
}

// ExitCode maps Program.Run's error to the binary's two-valued exit contract:
// 0 for a clean quit and for a user interrupt (a normal quit, with the
// terminal already restored), 1 for everything else.
//
// ErrProgramPanic is matched before ErrInterrupted because the panic error is
// built as ErrProgramKilled wrapping ErrProgramPanic (tea.go:1037) while an
// interrupt wraps ErrInterrupted — testing in the other order would still
// work today, but the panic case is the one that must never be mistaken for a
// normal exit. tea.WithoutCatchPanics is never set, so this path exists at all.
func ExitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, tea.ErrProgramPanic):
		// recoverFromPanic already wrote the stack trace to stderr.
		return 1
	case errors.Is(err, tea.ErrInterrupted):
		return 0
	default:
		return 1
	}
}
