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
// The cursor is the model's and the motion is the model's. The body's
// viewport owns the scroll position and the horizontal cut, but every vertical
// move is derived from the cursor and applied with SetYOffset: no movement key
// is ever forwarded to the viewport, which is what keeps the selection marker
// and the scroll position from desyncing (Pitfall 8, D-11).
//
// Nothing here forks git: the model is handed a git directory and a
// constructed follow.Options, exactly like runFollow. Styling is reconstructed
// from the sanitized model through internal/render's palette; no git-produced
// byte is ever forwarded (T-01-01, T-02-01).
//
// Exactly two wake-ups are permitted, and the rule that separates them is
// whether they have a transient state to end: the spinner's tick chain is
// armed only while an extraction or a filter traversal is in flight and is
// never re-armed once both have landed, so an idle view writes nothing; the
// label-only ticker (live.go) always re-arms, because its whole purpose is to
// notice time passing with no filesystem event — it costs nothing because a
// tick with no changed label mutates no row and leaves the frame
// byte-identical. The prompt is deliberately outside this budget: its input is
// built with zero styles and its virtual cursor off, so no keystroke arms a
// blink chain.
package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/electroheadfx/efx-next/internal/follow"
	"github.com/electroheadfx/efx-next/internal/git"
	"github.com/electroheadfx/efx-next/internal/gsd"
	"github.com/electroheadfx/efx-next/internal/log"
	"github.com/electroheadfx/efx-next/internal/measured"
	"github.com/electroheadfx/efx-next/internal/render"
	"github.com/electroheadfx/efx-next/internal/watch"
)

// mode is the UI-SPEC's strict precedence ladder: prompt > help > filter >
// quit. All three modes exist: modePrompt is the `/` filter prompt, whose
// precedence is what makes `q` a character there and `Esc` a cancel.
type mode int

const (
	modeLog mode = iota
	modeHelp
	modePrompt
)

// viewKind is the frame's view dimension: which view owns the body band. It is
// deliberately a type of its own, orthogonal to mode — the mode ladder
// (prompt > help > filter > quit) applies on top of whichever view is active.
// Keeping the two apart is what lets the help overlay's close branch restore
// the base mode without touching the view, so the overlay always closes back
// into the view that opened it.
type viewKind int

const (
	// viewLog is the live log, and the default at launch (CLI-01).
	viewLog viewKind = iota
	// viewRecap is D-01's recap dashboard.
	viewRecap
)

// Options carries the CLI-chosen inputs the TUI runs with. It is a struct
// rather than another positional parameter so Run's surface stays readable as
// the phase grows (RESEARCH's recommendation), and it is the only place the
// project root enters this package: the recap's parse seam reads it, the
// measured status traversal resolves against it, and no code path here calls
// os.Getwd — the CLI resolves the root and hands it over (D-10).
type Options struct {
	Profile render.Profile
	// ProjectRoot is the repository's working-tree top level as
	// git.WorktreeRoot resolves it — `git rev-parse --show-toplevel`, absolutised
	// CLI-side and passed through unchanged.
	//
	// It is deliberately not the discovered git directory's parent: inside a
	// linked worktree the git directory is <main>/.git/worktrees/<name>, whose
	// parent is a path inside the main checkout's .git with no work tree above
	// it, so both the recap's parse and the measured status traversal would
	// resolve against the wrong tree. This field carries the tree the process is
	// standing in, whether that is an ordinary checkout, a subdirectory or a
	// linked worktree.
	ProjectRoot string
}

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

// diagnosticsMsg carries the follower's watch-coverage diagnostics off the
// goroutine that built it and onto the update goroutine. A non-empty list is
// the non-fatal narrowed watch set D-12 forbids hiding; only the list's
// emptiness is ever read — the strings themselves never enter the frame
// (T-02-04, RESEARCH Open Question 3).
type diagnosticsMsg struct {
	gen   int
	diags []string
}

// follower is the model's handle on one running follower: the operations the
// model drives it through. It is an interface so the rebuild path — the one
// place the model closes and re-creates a follower — is testable without
// forking git; the production implementation is *follow.Follower.
type follower interface {
	SetLimit(n int)
	// SetQuery applies — or, with nil, clears — the live-lens filter (D-06).
	// The spec then lives on the follower's options, so every later refresh
	// re-runs the traversal with no further work in the model.
	SetQuery(q *git.SearchSpec)
	ForceRefresh(ctx context.Context) error
	Diagnostics() []string
	Close() error
	Run(ctx context.Context) error
}

// defaultNewFollower is the production constructor behind the newFollower seam.
func defaultNewFollower(roots watch.Roots, opts follow.Options, emit follow.EmitFunc) (follower, error) {
	return follow.New(roots, opts, emit)
}

// model is the tea.Model. It owns no I/O beyond the follower goroutine, and
// every field it renders is written on the event-loop goroutine (the follower
// only ever posts messages).
type model struct {
	ctx context.Context
	// roots is the two-root watch set a follower is built on: the same
	// {GitDir, CommonDir} pair runFollow constructs, kept here because a dead
	// watcher must be rebuildable with the roots it was built from (D-13).
	roots   watch.Roots
	opts    follow.Options
	profile render.Profile

	win log.Window
	// rows is the loaded region's body: one row per commit plus one per
	// raccord line, with the row↔commit maps the cursor moves through (D-01).
	// It is rebuilt only when the window's data differs, so an arrival that
	// carries nothing new leaves the frame byte-identical (Pitfall 4).
	rows rowSet
	// rowsTier is the content tier m.rows was built with. The tier selects a
	// field set at build time (row.go), so a width change that crosses the
	// 45-cell boundary must rebuild the rows (LOG-07).
	rowsTier tier
	// labels holds the age label per commit, stamped when the window arrived
	// and refreshed only by LOG-09's ticker when a visible label actually
	// changed. A tier rebuild reuses them, so the same window always rebuilds
	// to the same bytes whatever the wall clock says (Pitfall 4).
	labels []string
	// vp is the body's window: the vertical scroll position and the
	// horizontal cut. It never owns the motion (Pitfall 8) and it is sized
	// from the pane on every content change.
	vp viewport.Model
	// helpVp is the help overlay's own window, sized to the same body band and
	// scrolled by the UI-SPEC's Help-mode keys. The overlay needs one: at the
	// 24x4 floor the single-column overlay is taller than its band, and a frame
	// taller than the pane has its top lines dropped by the renderer — the
	// groups a reader opens `?` for (CR-02). It carries no gutter and no
	// selection: it is a read-only reader with a scroll position of its own.
	helpVp viewport.Model
	// maxXOffset is the largest body offset the loaded region can pan to:
	// longest padded line width minus the pane width (LOG-06's `M`). It is
	// recomputed by syncBody from the same padded content the viewport is
	// given, so the counter can never claim overflow the pan cannot reach, and
	// it is the value the pan is clamped against after a rebuild.
	maxXOffset int
	// cursor is the selected *commit* index into win.Commits — never a row
	// index, and never a raccord row (D-01).
	cursor int
	width  int
	height int
	mode   mode
	// view is the active view. It defaults to viewLog (CLI-01) and is written
	// only by setView, so every branch that dispatches on it reads a value no
	// view-specific key path can have changed behind its back.
	view viewKind
	// recap is the recap view's own state: its parsed model, the load state
	// around that parse and its own viewport. It is a field of the model rather
	// than something rebuilt on entry, which is what makes the Tab cycle
	// lossless in both directions (D-06).
	recap recapState
	// recapParse is the recap's parse seam: it reads the project root the CLI
	// resolved and returns the model the recap renders. It is a field so a test
	// can drive the recap without a filesystem tree — the follower field's
	// shape in this file is the precedent — and its production value is
	// gsd.Parse over Options.ProjectRoot. The planning source hands it to every
	// parse it runs, so this is the one place the recap parses.
	recapParse func() (gsd.Model, error)
	// projectRoot is the root the recap's source watches and its parse reads:
	// the value the CLI resolved, never re-derived here (this package never
	// calls os.Getwd, D-10).
	projectRoot string
	// planning is the running planning source, nil while the recap view is not
	// visible (D-14): the log view pays nothing for a feature it does not show.
	// It is guarded by mu, because the entry path constructs it on a command
	// goroutine while the exit path closes it from the update goroutine.
	planning planningSource
	// planningGen is the planning epoch: a parse result from a source the user
	// has left — or one a later entry has replaced — must not land on the
	// model (the followGen pattern). It is guarded by mu.
	planningGen int
	// recapStale is D-15's badge state: the last parse reported a torn tree or
	// failed, and the model on screen is the last good one. It is written only
	// where a planning message lands and cleared only by a parse that publishes
	// clean — never by a timer and never by a key press alone.
	recapStale bool
	// recapUpdating is D-16's in-flight flag: a write has been observed (or a
	// parse forced) and no parse has published since. It is what puts the bold
	// red `updating…` in the recap footer's state zone. The epoch guard is what
	// keeps it from sticking: only a live source's announcement may set it, and
	// every publication that source makes — clean, torn or failed — clears it.
	recapUpdating bool
	// planningDegraded records that the planning source could not register its
	// watch set: the recap's watcher is not watching, and the frame says so in
	// the banner band (D-14, T-04-18). It is raised by planningWatchErrMsg and
	// cleared only by one carrying no error — a registration that covered the
	// set again — never by a key press alone and never by a timer.
	planningDegraded bool
	// planningErr is the last registration failure, retained so it reaches
	// stderr after exit exactly as followErr does: the frame carries fixed
	// literals and never an error's text (T-02-04, T-02-23).
	planningErr error
	// newPlanningSource builds one planning source. It is a field so the
	// view-switch lifetime and the refresh path are testable without a kernel
	// watcher; its production value is newPlanningSource, and it is written only
	// by the constructor.
	newPlanningSource func(root string, parse func() (gsd.Model, error), gen int, emit func(tea.Msg)) (planningSource, error)
	// measured is the measured side's state: the last git state derived for
	// this repository, its dispatch epoch, its last failure and the HEAD its
	// last dispatch was triggered by (D-11). It is a field of the model for the
	// recap's own reason — the value outlives the frame that showed it — and it
	// is written only on the update goroutine, so it needs no lock. It carries
	// no measured value into this package's published surfaces: measured values
	// are dashboard-only (D-13).
	measured measuredState
	// measuredCtx is the measured side's lifetime: every refresh derives its
	// context from this one, so a traversal in flight when the program quits is
	// cancelled instead of running on into a gone program. Unlike the follower
	// and the planning source there is nothing to close — a traversal holds no
	// descriptors past its own execution — so cancel is the whole of the
	// teardown. Both fields are written once by the constructor and read by
	// Close, and context.CancelFunc is safe to call more than once, so neither
	// needs mu.
	measuredCtx    context.Context
	measuredCancel context.CancelFunc
	// gitDerive and locDerive are the measured side's two traversals, held as
	// fields rather than reached for by name so a test can substitute a counting
	// stub and prove the work is dispatched rather than performed: a count read
	// immediately after Update returns is zero, and rises only when the returned
	// command is executed (T-05-27). Their production values are deriveGitState
	// and deriveLoc, and they are written only by the constructor, so the
	// goroutines that read them need no lock.
	gitDerive gitDeriveFunc
	locDerive locDeriveFunc
	// loading is true while one extraction is in flight (D-07: at most one).
	// It is what the trailing status row reports and what makes a second
	// request a no-op.
	loading bool
	// rootReached is D-07's end-of-history latch, derived as
	// len(win.Commits) < budget: with skip == 0 the traversal returns exactly
	// min(available, budget) commits, so a short window is the root — and an
	// unborn repository is short.
	rootReached bool
	// budget is the extraction size the region was requested at. It is
	// monotonically non-decreasing: no refresh may discard a commit the user
	// could already see (D-09), so a request may only ever raise it.
	budget int
	// fillAttempts counts consecutive load requests that produced no progress.
	// The cap lives in maxFillAttempts; it resets when an arrival changes the
	// loaded commit count and on an explicit user action (T-02-12).
	fillAttempts int
	// state is the footer's state zone: a UI-SPEC copy literal, or empty for
	// D-14's quiet default. The next successful movement or arrival clears it.
	state string
	// newCount is LOG-08's `+N new` counter: the commits the region has gained
	// since the user last sat at the top (D-03). It is written only by
	// observeArrival and cleared whenever the offset reaches 0 — the freeze
	// state is the offset itself, so nothing can desync the two (D-02).
	newCount int
	// spin is the trailing status row's ASCII spinner, shared with the filter
	// search's footer label. Its tick chain is armed when a load or a search
	// begins and is never re-armed once both have landed, so an idle view
	// produces no wake-up at all (the UI-SPEC's permitted wake-ups).
	spin spinner.Model

	// prompt is the `/` filter prompt: the UI-SPEC's label, placeholder and
	// character limit. Its value passes the boundary rule (filter.go) after
	// every update, so the stored, rendered and handed-over text is sanitized
	// at all times.
	prompt textinput.Model
	// query is the applied filter — D-06's live lens. The same pointer lives on
	// the follower's options, so every refresh re-runs the traversal; nil is
	// "unfiltered" and is the only cleared form (an empty spec is a bug, not a
	// state).
	query *git.SearchSpec
	// filterMarker is the footer's `filter:` text, reconstructed from the
	// parsed spec (never copied from the prompt buffer), so a value the grammar
	// dropped cannot come back through the frame.
	filterMarker string
	// searching is true while one filter traversal is in flight: the footer's
	// state zone says `searching...` and a second Enter is a no-op. It is
	// cleared by the window the traversal lands, never by a timer.
	searching bool
	// copyConfirm is LOG-11's in-frame confirmation: the selected commit's
	// 7-character short hash, set by `y` and cleared by the next keypress or
	// state change — never by a timer. It asserts "the OSC 52 sequence was
	// emitted", not "the clipboard now holds the hash": delivery is
	// environment-dependent (tmux passthrough, terminal support) and
	// unverifiable from inside the process, so the real-pane paste is the
	// manual UAT item in 02-VALIDATION.md (Pitfall 3).
	copyConfirm string

	// mouse is the synthesized double click's memory: the instant, the cell
	// and the button of the last left click (mouse.go). It sits with the rest
	// of the transient input state because that is what it is — one gesture's
	// record, read through the clock seam above so a test plants the instant
	// rather than sleeping through the window.
	mouse mouseState

	// anchor is the identity of the commit the cursor sits on (D-10). A window
	// replacement re-resolves it against the new commit list, so the marker
	// stays on the same commit while commits arrive and only falls back to a
	// clamped index when that commit has genuinely left the region.
	anchor string
	// followErr is the last non-nil Follower.Run or ForceRefresh return. The
	// banner renders a fixed literal selected by width; the error value itself
	// never enters the frame (T-02-04, T-02-23) and reaches the user through
	// stderr after the program exits.
	followErr error
	// degraded is D-12's watcher-death state. It clears only on evidence of
	// success — a window arriving from a (rebuilt) follower — never on a key
	// press, so the banner cannot blink out while the watcher is still dead
	// (decision lock: no generation counter).
	degraded bool
	// reducedCoverage is a non-empty Follower.Diagnostics(): the watch set is
	// narrowed but alive. It owns the same banner row as death, dim rather than
	// red, and clears when a re-captured list is empty.
	reducedCoverage bool

	// now is the clock seam. Relative labels are computed when a window
	// arrives and stored in the row strings, so render() itself never reads
	// the clock and stays byte-stable (Pitfall 4, T-02-05).
	now func() time.Time

	keys KeyMap
	help help.Model

	// launchLoad performs one load request: the follower's limit moves to the
	// new budget and one forced refresh re-extracts. It is a field so a test
	// can count requests without forking git; the production value is
	// launchFollowLoad.
	launchLoad func(budget int)

	// newFollower builds one follower from the watch roots and options. It is a
	// field so the rebuild path can be driven by a test double; the production
	// value is defaultNewFollower. It is written only by the constructor, so
	// the goroutines that read it need no lock.
	newFollower func(roots watch.Roots, opts follow.Options, emit follow.EmitFunc) (follower, error)

	// mu guards the follower handle, its epoch, Close(), and limit — the
	// extraction size a follower started later must extract at. The emit
	// closure and the follower goroutine run off the event loop and touch the
	// first two; limit is written by the update goroutine and read when a
	// follower (re)starts.
	mu        sync.Mutex
	follower  follower
	followGen int
	limit     int

	// send posts a message into the program. runTUI assigns it Program.Send
	// before Run; tests assign a collector.
	send func(tea.Msg)
}

// newModel constructs the Log view for one repository. It reads exactly one
// file — the project's configuration — and performs no other I/O: the follower
// is created inside Init's goroutine, from the same watch roots a rebuild would
// use, and the recap's parse is not started until the view is first entered.
func newModel(ctx context.Context, roots watch.Roots, opts follow.Options, options Options) *model {
	h := help.New()
	// The chrome is dim default-foreground, never a palette of its own. The
	// zero Styles render plain text, so the help component can never introduce
	// a third-party SGR sequence (or truecolor) into the frame, and the
	// monochrome fixture holds no ESC byte.
	h.Styles = help.Styles{}
	h.ShortSeparator = "  " // two ASCII spaces: U+00B7 is width-ambiguous
	h.FullSeparator = "    "
	h.Ellipsis = ""

	// The measured side's lifetime is its own child of the program's: a refresh
	// is not the follower and must not be cancelled by a follower rebuild, and
	// Close cancels this one alone.
	measuredCtx, measuredCancel := context.WithCancel(ctx)

	m := &model{
		ctx:            ctx,
		roots:          roots,
		opts:           opts,
		profile:        options.Profile,
		measuredCtx:    measuredCtx,
		measuredCancel: measuredCancel,
		gitDerive:      deriveGitState,
		locDerive:      deriveLoc,
		win:            log.Window{Commits: []log.Commit{}},
		// The pane is never blank at launch: the first frame carries the
		// loading row until the follower's initial emission lands, and Init
		// arms the tick chain that animates it.
		loading: true,
		spin:    spinner.New(spinner.WithSpinner(spinner.Line)),
		now:     time.Now,
		keys:    defaultKeyMap(),
		help:    h,
	}
	// The project's configuration, read once, here. D-03 makes its absence a
	// state and not a failure: no file means no configured commands, which is
	// the default map and nothing to explain — the feature leaves no trace
	// because it does not exist. A file that exists and could not be
	// understood is the opposite, and the two outcomes are kept apart on
	// purpose: the user asked for the feature by writing the file, so the
	// failure is retained for the recap's surface to state while the default
	// map stays in place, because a binding is a promise to run something and a
	// file nobody could read promises nothing.
	switch cfg, err := measured.Load(options.ProjectRoot); {
	case err == nil:
		if cerr := m.configureMeasured(options.ProjectRoot, cfg); cerr != nil {
			m.measured.configErr = cerr
		} else {
			m.keys = keyMapFor(cfg)
		}
	case errors.Is(err, measured.ErrConfigAbsent):
		// No file: no feature, and no trace of one (D-03).
	default:
		m.measured.configErr = err
	}

	// The prompt carries the UI-SPEC's label and placeholder. Its styles are
	// the zero value and its virtual cursor is off: the cursor's reverse-video
	// block is the one SGR the zero styles cannot suppress, and a labelled
	// prompt does not need a drawn cursor — while its absence also keeps the
	// blink chain out of the wake-up budget entirely.
	p := textinput.New()
	p.Prompt = promptLabel
	p.Placeholder = promptPlaceholder
	p.CharLimit = promptCharLimit
	p.SetStyles(textinput.Styles{})
	p.SetVirtualCursor(false)
	m.prompt = p
	m.syncPromptWidth()

	// SoftWrap is off — one row per commit, never wrapped (the locked product
	// decision); the viewport's horizontal cut is the narrow pane's answer.
	// The step matches panStep, which is what the model's own pan branches
	// actually move by; setting it on the viewport keeps the component's own
	// keymap consistent with the model's for anyone reading either.
	m.vp = viewport.New()
	m.vp.SoftWrap = false
	m.vp.SetHorizontalStep(panStep)
	// The overlay's viewport follows the same rules: one row per binding line,
	// the horizontal cut rather than a wrap, and the model's own pan step.
	m.helpVp = viewport.New()
	m.helpVp.SoftWrap = false
	m.helpVp.SetHorizontalStep(panStep)
	m.launchLoad = m.launchFollowLoad
	m.newFollower = defaultNewFollower

	// The recap's own state and its parse seam. The closure captures the root
	// the CLI resolved rather than re-deriving one: this package never calls
	// os.Getwd (D-10), and the root is the same value runRecap parses. The root
	// is also kept beside the seam, because the planning source watches it.
	m.recap = newRecapState()
	m.projectRoot = options.ProjectRoot
	root := options.ProjectRoot
	m.recapParse = func() (gsd.Model, error) { return gsd.Parse(root) }
	m.newPlanningSource = newPlanningSource
	return m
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
func Run(ctx context.Context, roots watch.Roots, opts follow.Options, options Options) error {
	m := newModel(ctx, roots, opts, options)
	defer m.Close()
	p := tea.NewProgram(m)
	m.send = p.Send
	_, err := p.Run()
	// The in-app banner told the user watching stopped; the error value itself
	// never entered the frame, so it reaches stderr here, after the terminal has
	// been restored (T-02-23, Phase 1's diagnostics discipline). The read is
	// safe: followErr is written only on the event loop, which has stopped.
	if followErr := m.followErr; followErr != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", followErr)
	}
	// The planning source's registration failure gets the same treatment: the
	// banner said `.planning/` is not being watched, and the error value — whose
	// path is the actionable half — reaches stderr only now that the terminal is
	// restored. The read is safe for the follower's reason: planningErr is
	// written only on the event loop, which has stopped.
	if planningErr := m.planningErr; planningErr != nil {
		fmt.Fprintf(os.Stderr, "efx-next: %v\n", planningErr)
	}
	return err
}

// Init starts the one goroutine this package owns, the spinner's tick chain for
// the opening extraction, and the label-only ticker. It runs inside the event
// loop's startup, so the event loop is already live when the follower's first
// emit calls send (Pitfall 2). No initial window is seeded here: Run emits
// exactly once before its loop, and a second seed would duplicate the opening
// frame.
func (m *model) Init() tea.Cmd {
	return tea.Batch(
		func() tea.Msg {
			go m.startFollower()
			return nil
		},
		m.spin.Tick,
		labelTick(),
	)
}

// Close releases the follower and the planning source — whichever of them is
// running — on every exit path, including a recovered panic (runTUI defers it).
// It is idempotent and safe to call from any goroutine.
func (m *model) Close() {
	// The measured side has nothing to release but its context: a traversal in
	// flight is cancelled here rather than left to finish into a program that
	// has gone. Cancelling before the lock is deliberate — it touches no field
	// Close guards, and a refresh that returns on the cancellation lands on an
	// update goroutine that Program.Run has already stopped.
	m.measuredCancel()
	m.mu.Lock()
	f := m.follower
	m.follower = nil
	m.followGen++ // retire the epoch: the closing follower's error is expected
	src := m.planning
	m.planning = nil
	m.planningGen++ // and the closing source's message is expected too
	m.mu.Unlock()
	if f != nil {
		_ = f.Close()
	}
	if src != nil {
		_ = src.Close()
	}
}

// Update is a pure function of messages. It handles, in order: a follower
// window, a follower failure, a resize, the spinner's tick and key presses.
// Every key the model acts on returns early, so no movement key can ever be
// forwarded to the viewport (Pitfall 8's one-owner-per-key rule).
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case windowMsg:
		if !m.current(msg.gen) {
			return m, nil
		}
		// Evidence of a working watcher: the degraded banner clears on the
		// first arrival after a rebuild, and never on the retry itself
		// (decision lock: no generation counter).
		m.degraded = false
		m.clearCopy()
		// D-10's git-event trigger rides the arrival: a window is emitted only
		// when the follower's own fingerprint moved, and the measured refresh is
		// narrowed further to the arrivals that moved HEAD. It is batched rather
		// than sequenced, because the two share nothing but the event that
		// produced them — the window is applied to the frame, the measurement is
		// derived off it.
		return m, tea.Batch(m.setWindow(msg.win), m.measuredRefreshOnHead(msg.win.Head))

	case followErrMsg:
		if !m.current(msg.gen) {
			return m, nil
		}
		m.followErr = msg.err
		m.degraded = true
		m.clearCopy()
		m.loading = false
		// A failed traversal ends the search state too: the banner announces
		// the failure, and a footer still saying `searching...` would claim a
		// traversal that has already returned.
		m.searching = false
		m.syncBody()
		return m, nil

	case diagnosticsMsg:
		if !m.current(msg.gen) {
			return m, nil
		}
		// A re-captured list is the only thing that clears the flag, so a
		// narrowed watch set stays visible until the rebuild proves otherwise.
		m.reducedCoverage = len(msg.diags) > 0
		m.clearCopy()
		m.syncBody()
		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.syncPromptWidth()
		// A resize is an explicit user action: it clears the fill cap, so a
		// taller pane refills even after an exhausted fill burst (T-02-12).
		m.fillAttempts = 0
		if m.rowsTier != m.contentTier() {
			// The pane crossed the LOG-07 boundary: the row text itself
			// changes, so the rows are rebuilt before the body is re-synced.
			m.rebuildRows()
		}
		m.syncBody()
		m.followCursor()
		return m, m.maybeLoad()

	case labelTickMsg:
		// The label-only tick: recompute ages from the loaded window, touch the
		// frame only on a real change, and always re-arm. This is the phase's
		// one unconditional wake-up — its whole purpose is to notice time
		// passing when no filesystem event will.
		if m.refreshLabels(time.Time(msg)) {
			// The body is re-synced so the pan ceiling (the counter's M) is
			// re-derived from the new row widths; render() itself stays a pure
			// function of the model (Pitfall 4).
			m.syncBody()
		}
		return m, labelTick()

	case spinner.TickMsg:
		if !m.loading && !m.searching {
			// The chain ends here: nothing is in flight, so the tick is not
			// re-armed and an idle view wakes nobody. The status row is either
			// absent or the static end-of-history literal by now.
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		m.syncBody()
		return m, cmd

	case planningMsg:
		// A message from a source the user has left — or from one a later entry
		// replaced — is dropped on its epoch, exactly as a retired follower's
		// window is.
		if !m.planningCurrent(msg.gen) {
			return m, nil
		}
		// The publication ends the in-flight window whichever way it goes: D-16's
		// `updating…` describes a parse that is running, and this is the one
		// message that can prove none is.
		m.recapUpdating = false
		switch {
		case msg.err != nil:
			// D-15: an error is a state, not an exit. A model already on screen
			// stays and the badge says the picture is behind; with no last good
			// model the body carries the fixed retry line instead of a blank band,
			// and there is no picture for the badge to qualify.
			m.recap.failed = !m.recap.valid
			m.recapStale = m.recap.valid
		case msg.model.Project.Torn && m.recap.valid:
			// D-15: a torn read is discarded rather than published over a good
			// model — the tree is mid-write, and half of it describes a state that
			// never existed.
			m.recapStale = true
		default:
			// A clean model publishes and clears both badges. A torn one with no
			// model to displace publishes too, with the badge set: the flagged
			// first-parse edge would rather show the settled snapshot than a blank
			// band (D-15).
			m.recap.model = msg.model
			m.recap.valid = true
			m.recap.failed = false
			m.recapStale = msg.model.Project.Torn
			// D-17's re-anchor rides the publication: the place is preserved by
			// identity while its entity exists, and a subject the new model no
			// longer carries ascends to its nearest existing parent with the
			// ascent announced (recapReanchor). A discarded parse changed nothing
			// on screen, so the branches above deliberately do not reach here.
			m.recapReanchor()
		}
		m.syncBody()
		return m, nil

	case planningBusyMsg:
		// The source has seen a write and is absorbing the burst or parsing it.
		// Marking the frame is all this does: the body is untouched, and the
		// clear arrives with the publication — never on a timer, so a frame
		// cannot go stale-looking on its own.
		if !m.planningCurrent(msg.gen) {
			return m, nil
		}
		m.recapUpdating = true
		return m, nil

	case planningWatchErrMsg:
		// The source's own health, never a parse result: a registration failure
		// owns the banner band (T-04-18), and a nil error is the successful
		// registration that is the only thing allowed to clear it. The epoch
		// guard is every planning message's first line: a retired source's
		// failure is not this view's state, and its success must not clear a
		// banner a live source raised.
		if !m.planningCurrent(msg.gen) {
			return m, nil
		}
		if msg.err != nil {
			m.planningErr = msg.err
			m.planningDegraded = true
			// D-15: the body names the failure too. No source exists and no
			// parse is running, so `loading...` would claim one is; only a model
			// already on screen keeps the band it owns, because failed is
			// consulted only when there is no model to show.
			m.recap.failed = !m.recap.valid
		} else {
			// A registration that covered the set is also what retires the
			// failure value: the error describes the state at exit, and the
			// state is watching again.
			m.planningErr = nil
			m.planningDegraded = false
			if !m.recap.valid {
				// The registration is the promise of the opening parse, so a
				// body with no model is legitimately loading again rather than
				// naming the failure the new source no longer has.
				m.recap.failed = false
			}
		}
		// The banner row appears or leaves, which moves the body band: the
		// frame's own row arithmetic is re-run here rather than left to the
		// next event.
		m.syncBody()
		return m, nil

	case measuredGitMsg:
		// The epoch guard is every measured message's first line, exactly as it
		// is every planning message's: the result of a refresh the model has
		// since superseded must not overwrite a newer state (A-05-01).
		if !m.measuredCurrent(msg.gen) {
			return m, nil
		}
		if msg.err != nil {
			// A failed refresh is a state, not a blank. The counts already on
			// screen stay: they were measured, they carry their own age, and a
			// traversal that could not run is no reason to hide a figure the
			// reader is looking at.
			//
			// Keeping the figure is not the same as saying nothing about the
			// failure: a reader looking at counts that a repository event has
			// since made unrefreshable deserves to be told, and told without the
			// traversal's own words — the row carries one fixed clause, and the
			// error is read for whether it is set and never for what it says
			// (T-05-42). The row is recomposed through the same helper the
			// success arm uses, so the failure path is not a second composer that
			// could disagree with it, and the body is rebuilt here rather than
			// waiting for the next event to carry it.
			m.measured.err = msg.err
			m.refreshMeasuredAges(m.now())
			m.syncBody()
			return m, nil
		}
		// The value is already dated by the traversal that produced it, so
		// there is no follow-up command: nothing here polls, and a count that
		// is only wrong until the next event is exactly the acknowledged lag
		// D-10 chose over a watcher.
		m.measured.git = msg.state
		m.measured.haveGit = true
		m.measured.err = nil
		// The section's row is composed here, where the value is accepted, and
		// not at render time: the renderer reads a string and never a clock, so
		// two renders of an unchanged model stay byte-identical. The instant the
		// composition uses is the model's own clock seam, the same seam the log's
		// labels are stamped with when a window lands.
		m.refreshMeasuredAges(m.now())
		// The band is part of the frame, so the body is rebuilt here rather than
		// waiting for the next event to carry it (the planning publication's own
		// rule).
		m.syncBody()
		return m, nil

	case measuredLocMsg:
		// The epoch guard is every measured message's first line, and it is the
		// same guard the git state asks — one rule, one method (A-05-01).
		if !m.measuredCurrent(msg.gen) {
			return m, nil
		}
		if msg.err != nil {
			// D-17's keep-last-good discipline, for the second figure too: a walk
			// that could not run is no reason to blank a count the reader is
			// looking at, and the figure already on screen still carries the age
			// of the walk that produced it.
			//
			// Keeping the figure is not the same as saying nothing about the walk,
			// which is the git arm's rule stated for this figure: the row is
			// recomposed through the same helper the success arm uses and the body
			// is rebuilt here, so the failure is stated where the state changed.
			// The walk's own message stays out of the row — the clause is
			// measuredFailureClause's fixed literal and this error is read for
			// whether it is set (T-05-42).
			m.measured.locErr = msg.err
			m.refreshMeasuredAges(m.now())
			m.syncBody()
			return m, nil
		}
		// The result's own commit against the HEAD the model is showing. It is
		// the epoch guard's second half and it catches what the epoch cannot: a
		// walk dispatched correctly, finished correctly, and describing a tree
		// the user has since left. Adopting it would date a figure to a commit
		// the recap is not about — and a checkout is exactly when a reader is
		// most likely to be looking (D-14).
		if m.measured.haveHead && msg.commit != m.measured.head {
			return m, nil
		}
		m.measured.loc = msg.result
		m.measured.haveLoc = true
		m.measured.locErr = nil
		// The second row, composed by the same helper and stamped with the same
		// seam: the two figures share one composer for the reason they share one
		// guard — the rule is the model's, not either figure's.
		m.refreshMeasuredAges(m.now())
		m.syncBody()
		return m, nil

	case measuredRunMsg:
		// The epoch guard is every measured message's first line, and the run
		// epoch is its own: a refresh that landed while a command was running
		// must not make the command's answer inert, which is exactly what
		// asking the refresh epoch here would do (A-05-01's rule, applied to
		// the second kind of epoch the measured side keeps).
		if msg.gen != m.measured.runGen {
			return m, nil
		}
		// The result is accepted whatever it says — a non-zero exit is an
		// outcome, not a failure — and the row is composed here, where the
		// value is accepted: the renderer reads a string and never a clock, so
		// two renders of an unchanged model stay byte-identical.
		m.acceptMeasuredRun(msg)
		m.refreshMeasuredAges(m.now())
		m.syncBody()
		return m, nil

	case tea.PasteMsg:
		// A bracketed paste is offered to the prompt alone: in every other mode
		// the model has no text field to receive it.
		if m.mode != modePrompt {
			return m, nil
		}
		return m, m.promptUpdate(msg)

	case tea.MouseMsg:
		// Every pointer message lands in one place (mouse.go): a left click, the
		// Enter a second click inside the window synthesizes, and the wheel. No
		// other file reads a cell, and the case is placed beside the key case
		// because the two are the model's only input paths.
		return m, m.updateMouse(msg)

	case tea.KeyPressMsg:
		return m.updateKey(msg)
	}
	return m, nil
}

// setWindow stores one window and reconciles the region with it: the
// end-of-history latch, the prepend growth, the identity-anchored cursor, the
// row rebuild, the viewport content, the frozen-offset compensation that keeps
// a scrolled-away reader's band in place, and at most one follow-up extraction.
func (m *model) setWindow(win log.Window) tea.Cmd {
	m.ensureBudget()
	prev := m.win.Commits
	// The offset the reader is looking at before the window is adopted: the
	// freeze decision tests it and a frozen arrival is compensated by it. Read
	// once, here, because the viewport's own SetYOffset clamps below would
	// otherwise leave only the post-arrival number to reason about.
	prevOffset := m.vp.YOffset()
	n := len(win.Commits)

	// The root is a short traversal, measured against the budget the
	// extraction actually used — before the prepend growth below, which would
	// otherwise make a full window look short.
	m.rootReached = n < m.budget
	arrived := prepended(prev, win.Commits)
	m.budget = grownForPrepends(m.budget, arrived)
	// The freeze decision is taken against the offset the user is looking at
	// *before* the window is adopted, so a prepend at the top rides the view
	// and a prepend at a frozen offset is announced once (D-02, D-03).
	m.observeArrival(win)

	m.win = win
	if n != len(prev) {
		m.fillAttempts = 0 // progress: the loaded commit count changed
	}
	// The rows are rebuilt when the data changed or when the pane crossed the
	// tier boundary: the tier picks a field set at build time (LOG-07), so a
	// resize that changes it changes the row text. An arrival with no new data
	// and an unchanged tier rebuilds nothing, so the frame stays byte-identical
	// (Pitfall 4).
	if changed := !sameWindowData(prev, win.Commits); changed {
		// Labels are stamped here, once, with the TUI's own LOG-09 rule: the
		// ticker refreshes them later from this window and never re-extracts.
		m.labels = make([]string, n)
		now := m.now()
		for i, c := range win.Commits {
			m.labels[i] = render.AgeLabel(c.AuthorDate, now)
		}
		m.rebuildRows()
	} else if m.rowsTier != m.contentTier() {
		m.rebuildRows()
	}

	// The cursor is anchored by commit identity (D-10): it stays on the same
	// hash across a window replacement — re-resolved against the new list —
	// and only falls back to the clamped previous index when that commit has
	// genuinely left the region.
	if idx, ok := reanchor(m.anchor, win.Commits); ok {
		m.cursor = idx
	} else {
		m.cursor = m.rows.clampCommit(m.cursor, n)
	}
	m.anchor = m.hashAt(m.cursor)

	m.loading = false
	// Any arriving window is the traversal's product — the load's or the
	// filter's — so it ends both in-flight states. Nothing else could have
	// emitted it.
	m.searching = false
	m.state = ""
	m.syncBody()
	// A prepend at a frozen offset leaves the offset's number untouched —
	// SetContentLines preserves and clamps it — while every loaded row has moved
	// down. Advance it by the rows the prepended commits added: the new row
	// index of the first previously-loaded commit, not the commit count, so a
	// prepended merge commit's raccord lines are counted too. The same rows then
	// stay on screen (LOG-08); running before followCursor leaves it nothing to
	// re-scroll, and the offset stays the whole freeze state (D-02).
	if arrived > 0 && !atTop(prevOffset) {
		if shift := m.rows.rowForCommit(arrived); shift > 0 {
			m.vp.SetYOffset(prevOffset + shift)
		}
	}
	m.followCursor()

	// A prepend pushed the previously-loaded bottom commit out of the window.
	// The region grew by `arrived` commits, so the extraction is re-run at the
	// newly grown budget to bring it back (D-09/D-10). Everything else is the
	// ordinary fill decision.
	if arrived > 0 && !m.rootReached {
		return m.requestLoad(m.budget)
	}
	return m.maybeLoad()
}

// ensureBudget floors the budget at the limit the opening extraction actually
// used. The pane-derived estimate is deliberately not applied here: the TUI
// may only ever raise the limit (D-09) and the opening window is already
// extracted, so a smaller estimate would either understate the loaded region
// or force the limit down. Growth is a request, never an assignment.
func (m *model) ensureBudget() {
	if m.opts.Limit > m.budget {
		m.budget = m.opts.Limit
	}
}

// fillBudget is the next extraction size: one growth step, floored at the
// current pane's estimate so a resize alone can fill a taller pane. It is
// always strictly greater than the current budget, so a request can never
// shrink the region.
func (m *model) fillBudget() int {
	next := grownBudget(m.budget)
	if want := initialBudget(m.paneBodyRows()); want > next {
		next = want
	}
	return next
}

// maybeLoad is the one load decision, shared by the arrival, the resize and
// every movement. It requests an extraction when either the pane underfills
// (D-08's resize/arrival refill) or the cursor has reached the last loaded
// commit and history continues (D-07's auto-load) — and only while nothing is
// in flight and the attempt cap has room (T-02-12).
func (m *model) maybeLoad() tea.Cmd {
	loaded, pane := len(m.rows.rows), m.paneBodyRows()
	switch {
	case needsFilling(loaded, pane, m.rootReached, m.loading, m.fillAttempts):
	case m.cursorAtLast() && needsFillRequest(m.rootReached, m.loading, m.fillAttempts):
	default:
		return nil
	}
	return m.requestLoad(m.fillBudget())
}

// requestLoad puts one extraction in flight: the follower's limit moves to
// budget (never down) and one forced refresh re-extracts. At most one load is
// in flight (D-07), so a request while loading is a no-op.
//
// The refresh is launched on its own goroutine, and that is mandatory rather
// than tidy: the follower's emit closure calls Program.Send on an unbuffered
// channel, so a refresh run synchronously from Update would block the update
// goroutine against the very event loop it is part of (T-02-13).
//
// The returned command starts the spinner's tick chain. It is nil when the
// request did not start a load, so the chain is never armed twice.
func (m *model) requestLoad(budget int) tea.Cmd {
	if m.loading {
		return nil
	}
	m.loading = true
	m.clearCopy() // a load start is a state change: the confirmation does not survive it
	m.fillAttempts++
	m.budget = budget
	m.mu.Lock()
	m.limit = budget
	m.mu.Unlock()
	m.syncBody()
	m.launchLoad(budget)
	return m.spin.Tick
}

// launchFollowLoad is the production launchLoad: it moves the follower's limit
// and forces one refresh, off the update goroutine. SetLimit is the follower's
// mutex-guarded setter and performs no I/O; the refresh is the goroutine.
func (m *model) launchFollowLoad(budget int) {
	m.mu.Lock()
	f := m.follower
	gen := m.followGen
	m.mu.Unlock()
	if f == nil {
		return
	}
	f.SetLimit(budget)
	go func() {
		if err := f.ForceRefresh(m.ctx); err != nil {
			m.fail(gen, err)
		}
	}()
}

// contentTier is the LOG-07 content tier for the current pane width: the full
// field set at or above tierFullWidth, the compact hash-and-subject form below
// it. Below the 24-cell floor the guard view owns the frame, so the tier is
// never rendered there; the comparison stays total for that reason.
func (m *model) contentTier() tier {
	if m.width < tierFullWidth {
		return tierCompact
	}
	return tierFull
}

// rebuildRows rebuilds the body rows for the pane's current tier and records
// the tier they were built with. The tier is a build-time parameter: the
// compact form is a different field set, not a shorter rendering of the full
// one (the age label sits between the hash and the subject in the reading
// order), so crossing the boundary must rebuild rather than re-cut.
//
// The stored labels are reused, never recomputed, so a rebuild is a pure
// function of (window, width) and two rebuilds from the same inputs return
// identical bytes (Pitfall 4).
func (m *model) rebuildRows() {
	m.rowsTier = m.contentTier()
	m.rows = buildRows(m.win, m.profile, m.labels, m.rowsTier)
}

// syncBody rebuilds the viewport's content lines and re-applies its size. The
// trailing status row is an extra content line, not a reserved band: it
// scrolls with the content and shifts the last commit row up by one when it
// appears (UI-SPEC Layout grid).
//
// This is the one place the frame's horizontal arithmetic is computed, and the
// three values must agree: the gutter width the body is cut at, the number of
// trailing spaces every line carries, and the offset the counter reports as the
// maximum. The gutter function, the pad and M are all read from this frame's
// single `gw`; one cell of drift and either the tail becomes unreachable or the
// counter over-reports (T-02-18).
func (m *model) syncBody() {
	m.vp.SetWidth(max(1, m.width))
	m.vp.SetHeight(m.paneBodyRows())

	var lines []string
	switch {
	case len(m.rows.rows) == 0 && m.loading:
		lines = []string{m.statusRow()}
	case len(m.rows.rows) == 0 && m.query != nil:
		// A filtered window with no matching commits is a state, not an error
		// (LOG-10): its own copy, and the dim line names the way back — the
		// marker stays in the footer so the view never looks unfiltered.
		lines = []string{zeroMatchHeading, render.Style(zeroMatchHint, render.SGRDim, m.profile.Enabled)}
	case len(m.rows.rows) == 0:
		// An empty window is a state, not an error: an unborn HEAD lands here
		// and the dim body line says what to do about it.
		lines = []string{emptyHeading, render.Style(emptyBody, render.SGRDim, m.profile.Enabled)}
	default:
		// The pannable half only: the graph half is the pinned gutter, which
		// the viewport prepends after its own cut.
		lines = make([]string, 0, len(m.rows.rows)+1)
		for _, r := range m.rows.rows {
			lines = append(lines, r.text)
		}
		if row := m.statusRow(); row != "" {
			lines = append(lines, row)
		}
	}

	gw := gutterWidth(m.vp.Width(), graphTextWidth(m.rows.rows))
	// The gutter is rebuilt on every sync, but it reads the cursor row through
	// m.cursorRow rather than capturing it: a movement lands without a sync (see
	// land), and the marker must follow it on the very next frame.
	m.vp.LeftGutterFunc = makeGutter(m.rows.rows, m.cursorRow, gw, m.profile)
	padded := padContent(lines, gw)
	m.vp.SetContentLines(padded)

	// The pan's ceiling is derived here, from the same padded content the
	// viewport measured, and the current offset is re-clamped to it: a rebuild
	// can shorten the region (a narrower tier, a dropped trailing row) and the
	// body must never sit panned past the end of its own content.
	m.maxXOffset = max(0, contentWidth(padded)-m.vp.Width())
	if m.vp.XOffset() > m.maxXOffset {
		m.vp.SetXOffset(m.maxXOffset)
	}

	m.syncRecap()
	m.syncHelp()
}

// syncRecap keeps the recap's body in step with the frame: while the recap is
// on screen the body is re-placed and re-published. Nothing is sized here — the
// placement builds every block's viewport from the pane the page is placed in,
// so a viewport built here would be a second, disagreeing answer to a question
// the placement owns.
//
// The content is deliberately not built while the log is on screen (entering
// the view syncs it, and every event that can move the band routes through
// syncBody), so nothing rebuilds the report on a path no one is looking at.
func (m *model) syncRecap() {
	if m.view == viewRecap {
		// The recap's body is published through its own single write path, which
		// re-applies each block's stored cursor, scroll and pan: a resize or a
		// refresh re-renders the level the user walked to rather than resetting
		// it (D-06).
		m.recapPublish()
	}
}

// syncHelp keeps the help overlay's window in step with the frame: the same
// body band as the log's, and — while the overlay is open — its content
// re-rendered, because the UI-SPEC's two-column split is a function of the
// pane's width. It runs from syncBody, so every path that can move the band (a
// resize, a resize that crosses the 60-cell split, a banner appearing or
// clearing, a window arriving) keeps the overlay's frame exact.
//
// The content is deliberately not re-rendered while the log is on screen: in
// log mode the viewport's geometry is all that must stay current, and building
// the overlay's twenty lines on every spinner tick would be pure waste.
func (m *model) syncHelp() {
	m.helpVp.SetWidth(max(1, m.width))
	// The overlay closes over the active view's band, so it fits the recap's
	// frame (one row shorter than the log's) as exactly as it fits the log's.
	m.helpVp.SetHeight(m.bodyBandRows())
	if m.mode == modeHelp {
		m.helpVp.SetContent(m.helpBody())
	}
}

// openHelp is `?`: the overlay takes the body region over through its own
// viewport, sized to the band and holding the overlay's rendered content. The
// scroll position starts at the top for each opening — the overlay is a reader
// the user opens, not a document they left behind.
func (m *model) openHelp() {
	m.mode = modeHelp
	m.helpVp.SetYOffset(0)
	m.syncHelp()
}

// setView makes v the active view. It writes the view dimension and nothing
// else: the log's cursor, anchor, offset, rows and filter and the recap's
// parsed model, load state and scroll are all untouched, which is what makes
// the switch lossless in both directions (D-06). The two views' body bands
// differ (the recap carries the breadcrumb band), so the sync hub runs once
// here and sizes both viewports to the active view's bands.
func (m *model) setView(v viewKind) {
	m.view = v
	m.syncBody()
}

// cycleView is Tab: the other view becomes active, and the recap's planning
// source lives exactly as long as that visibility (D-14). Leaving the recap
// retires and closes the source before the log is shown, so the log view
// registers no planning watch and pays nothing for a feature it does not show;
// entering it builds one. The source's construction is I/O, so it leaves as a
// command; a recap that already holds a model is entered as it stands and
// re-parsed in place, never reset to its root (D-06).
func (m *model) cycleView() tea.Cmd {
	if m.view == viewRecap {
		m.stopPlanningSource()
		m.setView(viewLog)
		return nil
	}
	m.setView(viewRecap)
	// The lines-of-code walk is armed by the first entry and never disarmed: a
	// reader who has once asked to see the figure has asked for it, and a later
	// commit change owes them an updated one. Arming here rather than inside the
	// refresh helper is what keeps the walk off the log view's path entirely —
	// the helper serves three sites, and only this one knows the user has asked
	// (the eager-versus-lazy resolution recorded at startMeasuredRefresh).
	m.measured.locArmed = true
	// D-10's first trigger: entering the recap derives the measured side beside
	// the parse it starts. The two are independent commands with independent
	// failure stories — a git status that fails must not delay or fail the
	// parse — so they are batched, not sequenced.
	return tea.Batch(m.enterRecap(), m.startMeasuredRefresh())
}

// cursorRow is the gutter's cursor-row accessor: the row the selection marker
// belongs to, resolved from the current cursor every time the viewport draws a
// line rather than captured when the body was last synced (CR-01).
//
// It exists because the two halves of a movement happen at different times:
// land() owns the cursor and the vertical offset, syncBody() owns the gutter
// closure, and no movement key calls syncBody — rebuilding the padded content on
// every keypress would buy nothing the offset does not already provide. Reading
// the row here is what keeps the invariant on every frame, for every path that
// moves the cursor, including jumpToHead's fallback branch.
func (m *model) cursorRow() int { return m.rows.rowForCommit(m.cursor) }

// statusRow is the trailing status row's copy: the accent label plus the
// spinner frame while a load is in flight, the dim end-of-history literal once
// the root is loaded, and nothing at all otherwise. The spinner frame is baked
// in here, so frame assembly stays a pure function of the model and the row
// never varies while nothing is in flight.
func (m *model) statusRow() string {
	switch {
	case m.loading:
		return render.Style(loadingLabel, render.SGRBoldYellow, m.profile.Enabled) + " " + m.spin.View()
	case m.rootReached && len(m.rows.rows) > 0:
		return render.Style(endOfHistory, render.SGRDim, m.profile.Enabled)
	}
	return ""
}

// bodyRows is the loaded region's drawn row count: the cursor's band, without
// the trailing status row (which is content, not a band).
func (m *model) bodyRows() int { return len(m.rows.rows) }

// paneBodyRows is the body band's row count for the current frame: the
// UI-SPEC's grid band, one row shorter while the banner is up.
func (m *model) paneBodyRows() int { return paneRows(m.height, m.bannerVisible()) }

// bodyBandRows is the active view's body band: the log's grid band, or the
// recap's — one row shorter, because the recap's frame carries the breadcrumb
// band above the body (D-01). The help overlay is sized from this, so it fits
// whichever view opened it without the frame growing a row.
func (m *model) bodyBandRows() int {
	if m.view == viewRecap {
		return m.recapBodyRows()
	}
	return m.paneBodyRows()
}

// followCursor scrolls the viewport so the cursor's row is inside its band.
// The offset is computed here, from the cursor; the viewport is never asked to
// move itself (Pitfall 8), and SetYOffset clamps to the content's own maximum
// — which includes the trailing status row.
//
// It is also the one place LOG-08's invariant is enforced: a view whose offset
// has reached 0 is at the top, so it must not carry a stale `+N new` count.
// Clearing here rather than only in the `g` branch makes the invariant hold
// for every route back to the top (D-02).
func (m *model) followCursor() {
	row := m.rows.rowForCommit(m.cursor)
	h := m.vp.Height()
	if row >= 0 && h > 0 {
		top := m.vp.YOffset()
		switch {
		case row < top:
			m.vp.SetYOffset(row)
		case row >= top+h:
			m.vp.SetYOffset(row - h + 1)
		}
	}
	if atTop(m.vp.YOffset()) {
		m.clearNew()
	}
}

// updateKey implements the UI-SPEC's interaction tables for this plan's key
// set. `ctrl+c` is split out of `q` so it quits from every mode while `q`
// stays mode-scoped. Every movement key the cursor owns returns here; none of
// them reaches viewport.Update (Pitfall 8).
func (m *model) updateKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// LOG-11's confirmation dies on the next keypress of any kind, before that
	// keypress is handled: the `y` that sets it is handled after this line, so
	// the confirmation survives its own key rather than its own key clearing it.
	m.clearCopy()
	// The recap's ascent announcement (D-17) follows the same convention: it
	// states what the last refresh did, so the user's next keypress retires it.
	// It is cleared here rather than in recapKey so a Tab — which the view
	// cycle handles above the recap's table — retires it too.
	m.recap.vanished = false
	if keyMatches(msg, m.keys.Interrupt) {
		return m, tea.Quit
	}
	if m.mode == modePrompt {
		// Prompt mode outranks every other mode (the UI-SPEC's ladder), so
		// every printable key here is text — including `q` — and only Enter,
		// Esc and the interrupt above mean anything else.
		return m, m.promptKey(msg)
	}
	if m.mode == modeHelp {
		// In help mode `?`, `esc` and `q` all close the overlay (UI-SPEC Help
		// mode table). The movement keys the same table reserves scroll and pan
		// the overlay's own viewport, and they are the one place this package
		// forwards a movement key to a viewport: the log's one-owner rule
		// (Pitfall 8) is about the log's cursor and its raccord rows, and the
		// overlay has neither. The list is the UI-SPEC's, not the component's
		// own keymap, so a key the table does not name (g, G, 0, y, r) stays
		// inert here.
		if keyMatches(msg, m.keys.Help, m.keys.Esc, m.keys.Quit) {
			m.mode = modeLog
			return m, nil
		}
		if keyMatches(msg, m.keys.Up, m.keys.Down, m.keys.PageDown, m.keys.PageUp,
			m.keys.HalfDown, m.keys.HalfUp, m.keys.Left, m.keys.Right) {
			var cmd tea.Cmd
			m.helpVp, cmd = m.helpVp.Update(msg)
			return m, cmd
		}
		return m, nil
	}
	// Tab sits above the per-view tables and below the mode ladder: it works
	// from either view, and the prompt and the help overlay keep their keys
	// because their branches returned above. Its meaning is the drawing view's —
	// one binding, routed here — because the two surfaces cycle different
	// things: the log cycles views (D-05), and the recap cycles the focus over
	// the blocks its page draws. Shift+Tab is the focus cycle's other direction
	// and lives in the log nowhere, so it is a no-op there.
	if keyMatches(msg, m.keys.Switch) {
		if m.view == viewRecap {
			m.recapFocus(1)
			return m, nil
		}
		return m, m.cycleView()
	}
	if keyMatches(msg, m.keys.FocusPrev) {
		if m.view == viewRecap {
			m.recapFocus(-1)
		}
		return m, nil
	}
	// Everything else dispatches on the active view. A recap key never reaches
	// the log's table and a log key never reaches the recap's, so neither view
	// can move the other's cursor or viewport (Pitfall 8).
	if m.view == viewRecap {
		return m, m.recapKey(msg)
	}
	switch {
	case keyMatches(msg, m.keys.Help):
		m.openHelp()
	case keyMatches(msg, m.keys.Search):
		return m, m.openPrompt()
	case keyMatches(msg, m.keys.Quit):
		return m, tea.Quit
	case keyMatches(msg, m.keys.Esc):
		// Log-mode `Esc` clears the applied filter — D-06's escape back to the
		// unfiltered live log, and the one the zero-match hint advertises. The
		// prompt's `Esc` means cancel instead (see promptKey); the two meanings
		// are the decision lock that reconciles the UI-SPEC's prompt table and
		// D-06. A no-op when no filter is applied.
		return m, m.clearQuery()
	case keyMatches(msg, m.keys.Refresh):
		return m, m.refreshCmd()
	case keyMatches(msg, m.keys.Copy):
		return m, m.copyHash()

	// Movement: one commit per step, never one row.
	case keyMatches(msg, m.keys.Down):
		return m, m.moveBy(1)
	case keyMatches(msg, m.keys.Up):
		return m, m.moveBy(-1)
	case keyMatches(msg, m.keys.PageDown):
		return m, m.moveBy(m.pageDelta(false))
	case keyMatches(msg, m.keys.PageUp):
		return m, m.moveBy(-m.pageDelta(false))
	case keyMatches(msg, m.keys.HalfDown):
		return m, m.moveBy(m.pageDelta(true))
	case keyMatches(msg, m.keys.HalfUp):
		return m, m.moveBy(-m.pageDelta(true))
	case keyMatches(msg, m.keys.Top):
		return m, m.jumpToTop()
	case keyMatches(msg, m.keys.Bottom):
		return m, m.moveTo(m.rows.commits() - 1)
	case keyMatches(msg, m.keys.Head):
		return m, m.jumpToHead()

	// Horizontal motion: the body alone moves. The cursor, the anchor, the
	// vertical offset and the gutter are untouched — the gutter is the
	// viewport's pinned prefix, not content, so it has no offset to change
	// (LOG-05/LOG-06). The footer's state literal is not cleared either: D-14's
	// literals describe the cursor's relation to the region, which a pan does
	// not change.
	case keyMatches(msg, m.keys.Right):
		m.vp.ScrollRight(panStep)
		return m, nil
	case keyMatches(msg, m.keys.Left):
		m.vp.ScrollLeft(panStep)
		return m, nil
	case keyMatches(msg, m.keys.Zero):
		m.vp.SetXOffset(0)
		return m, nil
	}
	return m, nil
}

// openPrompt is `/`: the prompt takes the footer and the focus, starting from
// an empty value so its placeholder advertises the grammar. The applied filter,
// if any, is untouched — it stays live while a new query is typed.
func (m *model) openPrompt() tea.Cmd {
	m.prompt.SetValue("")
	m.mode = modePrompt
	return m.prompt.Focus()
}

// promptKey is prompt mode's table. Esc cancels the prompt and keeps the
// applied filter (the decision lock); Enter runs the query; every other key is
// the input's. The value passes the boundary rule after every update, so the
// text is sanitized before it is stored or rendered.
func (m *model) promptKey(msg tea.KeyPressMsg) tea.Cmd {
	switch {
	case keyMatches(msg, m.keys.Esc):
		m.leavePrompt()
		return nil
	case keyMatches(msg, m.keys.Enter):
		return m.runQuery()
	}
	return m.promptUpdate(msg)
}

// promptUpdate forwards one message to the input and re-applies the boundary
// rule to the value it produced. SetValue is called only when the rule actually
// changed something, because it can move the cursor to the end — a sanitizer
// that ran unconditionally would fight the user's own editing.
func (m *model) promptUpdate(msg tea.Msg) tea.Cmd {
	out, cmd := m.prompt.Update(msg)
	m.prompt = out
	if v := m.prompt.Value(); sanitizeQuery(v) != v {
		m.prompt.SetValue(sanitizeQuery(v))
	}
	return cmd
}

// leavePrompt closes the prompt and discards the edit — "cancel the prompt"
// means the typed text is not kept — while the previously applied filter stays
// exactly as it was (the locked reconciliation of the UI-SPEC's prompt table
// with D-06).
func (m *model) leavePrompt() {
	m.prompt.SetValue("")
	m.prompt.Blur()
	m.mode = modeLog
}

// runQuery is the prompt's Enter: the typed text becomes a spec through the
// phase's one grammar, an empty spec clears the filter, and anything else
// becomes the live lens with one traversal launched off the update goroutine.
// A second Enter while a traversal is in flight is a no-op — D-04's
// one-traversal-per-run is a rule, not a hope.
func (m *model) runQuery() tea.Cmd {
	spec := ParseQuery(m.prompt.Value())
	m.leavePrompt()
	if m.searching {
		return nil
	}
	if spec.Empty() {
		return m.clearQuery()
	}
	q := spec
	m.applyQuery(&q)
	return m.startSearch()
}

// clearQuery drops the applied filter and re-runs the traversal: the unfiltered
// live log is one extraction away, never an in-memory re-render. It is a no-op
// when no filter is applied, so log-mode Esc is inert on an unfiltered view.
func (m *model) clearQuery() tea.Cmd {
	if m.query == nil {
		return nil
	}
	m.applyQuery(nil)
	return m.startSearch()
}

// applyQuery installs — or, with nil, clears — the live-lens filter. The spec
// lives in two places on purpose: on the model (the marker, the Esc semantics,
// the zero-match state) and on the follower's options, guarded by the same
// mutex startFollower reads them under, so a follower rebuilt by `r` is born
// holding the filter instead of silently losing it. The pointer is shared, not
// copied: nothing may mutate it after this call.
func (m *model) applyQuery(spec *git.SearchSpec) {
	if spec != nil && spec.Empty() {
		spec = nil
	}
	m.query = spec
	if spec == nil {
		m.filterMarker = ""
	} else {
		m.filterMarker = spec.String()
	}
	m.state = ""
	m.clearCopy()
	m.mu.Lock()
	m.opts.Query = spec
	f := m.follower
	m.mu.Unlock()
	if f != nil {
		f.SetQuery(spec)
	}
}

// startSearch puts one filter traversal in flight. Two rules are structural:
// the state is set before the work leaves this goroutine, so the first frame
// after Enter already shows `searching...`; and the refresh runs on its own
// goroutine, because the follower's emit closure sends on an unbuffered channel
// and a synchronous refresh from Update would deadlock against the event loop
// (T-02-13). With no follower there is nothing to refresh, so the state is not
// entered at all — a sticky `searching...` would claim a traversal that can
// never land.
//
// The returned command arms the spinner chain unless it is already armed for a
// load: the two in-flight states share one chain, and a second arm would tick
// twice.
func (m *model) startSearch() tea.Cmd {
	if m.searching {
		return nil
	}
	m.mu.Lock()
	f := m.follower
	gen := m.followGen
	m.mu.Unlock()
	if f == nil {
		return nil
	}
	armed := m.loading
	m.searching = true
	go func() {
		if err := f.ForceRefresh(m.ctx); err != nil {
			m.fail(gen, err)
		}
	}()
	if armed {
		return nil
	}
	return m.spin.Tick
}

// selectedCommit is the cursor's commit. The cursor is a commit index, so this
// is one bounds check against the window — never a row scan and never a row
// index (D-01).
func (m *model) selectedCommit() (log.Commit, bool) {
	if m.cursor < 0 || m.cursor >= len(m.win.Commits) {
		return log.Commit{}, false
	}
	return m.win.Commits[m.cursor], true
}

// copyHash is `y`: the one action in the view that leaves the process. It emits
// the selected commit's full 40-character object name through OSC 52
// (tea.SetClipboard) and sets the footer's confirmation to the short form the
// user can see in the row. With no selected commit it is inert — there is
// nothing to copy and nothing to confirm (UI-SPEC selection rule).
//
// The command's contract is the emitted sequence, not delivery (see the
// copyConfirm field's comment).
func (m *model) copyHash() tea.Cmd {
	c, ok := m.selectedCommit()
	if !ok {
		return nil
	}
	m.copyConfirm = c.ShortHash
	return tea.SetClipboard(c.Hash)
}

// clearCopy drops the confirmation. It is called from exactly two kinds of
// place: the top of the key-press branch, so any keypress clears it (the
// keypress that set it is handled after that line, so the confirmation survives
// its own key and dies on the following one), and every state-changing branch —
// an arrival, a filter change, a banner change, a load start. No timer clears
// it and no tick owns it.
func (m *model) clearCopy() { m.copyConfirm = "" }

// moveBy is one cursor motion of delta commits, then the viewport follows and
// the load decision runs.
func (m *model) moveBy(delta int) tea.Cmd {
	return m.land(m.cursor + delta)
}

// moveTo lands the cursor on one commit index.
func (m *model) moveTo(i int) tea.Cmd { return m.land(i) }

// jumpToTop is `g`: the single action that returns to the newest commits
// (LOG-08). It lands through the same clamp as every movement and clears the
// counter explicitly — the landing path's followCursor would also clear it,
// but the jump's contract must not depend on where the cursor happened to be.
func (m *model) jumpToTop() tea.Cmd {
	m.clearNew()
	return m.land(0)
}

// land is the single landing path: it folds the target into the region, keeps
// the identity anchor in step, brings the row into view and re-evaluates the
// load decision. A movement is an explicit user action, so it clears both the
// fill cap and the footer's state literal (D-14).
func (m *model) land(i int) tea.Cmd {
	m.fillAttempts = 0
	m.state = ""
	m.cursor = m.rows.clampCommit(i, m.rows.commits())
	m.anchor = m.hashAt(m.cursor)
	m.followCursor()
	return m.maybeLoad()
}

// jumpToHead is `H`: the extraction already resolved HEAD (win.Head), so this
// never forks git. When HEAD is not in the loaded region the cursor goes to
// the top and the footer says how to bring it back.
func (m *model) jumpToHead() tea.Cmd {
	if m.win.Head == nil {
		return nil // unborn HEAD: there is nothing to jump to
	}
	if idx, ok := reanchor(*m.win.Head, m.win.Commits); ok {
		return m.land(idx)
	}
	m.fillAttempts = 0
	m.state = headNotLoaded
	m.cursor = 0
	m.anchor = m.hashAt(0)
	m.followCursor()
	return m.maybeLoad()
}

// pageDelta is the page or half-page step in *commits*: the commit rows the
// pane actually shows, so a screen carrying raccord rows still advances a full
// page of commits (LOG-04). The floor of one commit is the caller's, and it is
// applied here because only this function knows the band is empty.
func (m *model) pageDelta(half bool) int {
	top, h := m.vp.YOffset(), m.vp.Height()
	if h < 1 {
		h = 1
	}
	n := m.rows.pageSize(m.cursor, top, top+h)
	if half {
		n /= 2
	}
	if n < 1 {
		n = 1
	}
	return n
}

// cursorAtLast reports whether the cursor sits on the last loaded (oldest)
// commit: D-07's auto-load trigger.
func (m *model) cursorAtLast() bool {
	n := m.rows.commits()
	return n > 0 && m.cursor == n-1
}

// hashAt is the identity of commit i, or empty for an index outside the
// window.
func (m *model) hashAt(i int) string {
	if i < 0 || i >= len(m.win.Commits) {
		return ""
	}
	return m.win.Commits[i].Hash
}

// sameWindowData reports whether two arrivals would render the same rows. It
// is the rebuild gate: an arrival that carries no new data must not relabel or
// reallocate, so the frame stays byte-identical and the renderer's frame-skip
// holds (Pitfall 4).
func sameWindowData(a, b []log.Commit) bool {
	return slices.EqualFunc(a, b, sameCommitData)
}

// sameCommitData compares the fields a row is assembled from — everything the
// row builder reads, so a ref that lands on an already-loaded commit still
// counts as a change.
func sameCommitData(a, b log.Commit) bool {
	return a.Hash == b.Hash &&
		a.ShortHash == b.ShortHash &&
		a.Subject == b.Subject &&
		a.AuthorName == b.AuthorName &&
		a.AuthorDate == b.AuthorDate &&
		a.GraphPrefix == b.GraphPrefix &&
		slices.Equal(a.Refs, b.Refs) &&
		slices.Equal(a.Raccord, b.Raccord)
}

// refreshCmd is the D-13 escape hatch, and the branch is taken here, on the
// update goroutine, from the state the frame is showing: healthy, `r` forces a
// full re-extract now (bypassing the fingerprint gate); degraded, it rebuilds
// the watcher. Either way the work is a command, never inline: the follower's
// emit closure calls Program.Send on an unbuffered channel, so a synchronous
// restart or refresh from inside Update would deadlock against itself
// (T-02-26). Neither path touches the anchor, the cursor, the filter or the
// offset.
func (m *model) refreshCmd() tea.Cmd {
	if m.degraded {
		return func() tea.Msg {
			go m.rebuildFollower()
			return nil
		}
	}
	return func() tea.Msg {
		go m.refreshNow()
		return nil
	}
}

// refreshNow is the healthy `r`: one forced re-extract of the region the user
// is already reading, at the current limit. It forks no new follower.
func (m *model) refreshNow() {
	m.mu.Lock()
	f := m.follower
	gen := m.followGen
	m.mu.Unlock()
	if f == nil {
		return
	}
	if err := f.ForceRefresh(m.ctx); err != nil {
		m.fail(gen, err)
	}
}

// rebuildFollower is the degraded `r`: the current follower is closed —
// releasing its descriptors and stopping its loop — and a replacement is built
// and run on this goroutine (T-02-25). Closing first is what makes the banner's
// clearing rule safe without a generation counter: the old follower emits
// nothing further, and any arrival already in flight carries valid data.
func (m *model) rebuildFollower() {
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
//
// The options carry the region's current budget: a follower restarted by `r`
// must extract the same region the user is already reading, never a smaller
// one (D-09).
func (m *model) startFollower() {
	m.mu.Lock()
	m.followGen++
	gen := m.followGen
	opts := m.opts
	if m.limit > opts.Limit {
		opts.Limit = m.limit
	}
	m.mu.Unlock()

	emit := func(win log.Window) error {
		m.send(windowMsg{gen: gen, win: win})
		return nil
	}
	f, err := m.newFollower(m.roots, opts, emit)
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
	// The diagnostics are captured once the follower exists and re-captured on
	// every rebuild: a narrowed watch set is surfaced rather than swallowed
	// (RESEARCH Open Question 3). Only the list's emptiness is read.
	m.send(diagnosticsMsg{gen: gen, diags: f.Diagnostics()})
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

// startPlanningSource builds one planning source under a fresh epoch and runs
// it. The construction happens on the command's own goroutine, never inline:
// the production constructor walks the tree to build the watch set and
// registers it, and Update performs no I/O (the follower's Pitfall 2
// discipline). A source the user has already left — the epoch moved while it was
// being built — closes itself instead of registering late, so a watcher can
// never outlive the visibility it was created for.
//
// Run is started on its own goroutine for the follower's reason: Run is the
// source's loop and blocks until Close, and a command's goroutine may not be
// held. The first parse it performs is the one view entry promises.
func (m *model) startPlanningSource() tea.Cmd {
	m.mu.Lock()
	m.planningGen++
	gen := m.planningGen
	m.mu.Unlock()

	// Entry — and the rebuild a failed registration's `r` asks for — resets the
	// recap's transient flags: a freshness badge carried over from a previous
	// visit would describe a parse that no longer exists (D-15, D-16), and an
	// ascent announcement describes a refresh that has already been replaced.
	// The banner flag is deliberately not reset here: it clears on the
	// successful registration the constructor itself proves below, never on the
	// key press that asked for the rebuild.
	m.recapStale, m.recapUpdating = false, false
	m.recap.vanished = false

	root, parse, emit := m.projectRoot, m.recapParse, m.send
	return func() tea.Msg {
		src, err := m.newPlanningSource(root, parse, gen, emit)
		if err != nil {
			// The failure is loud and carries its path; the banner band is the
			// loud channel Phase 2 established, and it clears only when a later
			// registration covers the set again.
			return planningWatchErrMsg{gen: gen, err: err}
		}
		m.mu.Lock()
		superseded := m.planningGen != gen
		if !superseded {
			m.planning = src
		}
		m.mu.Unlock()
		if superseded {
			_ = src.Close()
			return nil
		}
		go src.Run()
		// A registration that covered the watch set is the evidence the banner
		// waits for; a nil error on this message is the only thing that clears
		// it. The source's own loop announces the same fact when a later
		// re-registration recovers a degraded stretch.
		return planningWatchErrMsg{gen: gen}
	}
}

// stopPlanningSource retires and closes the running source, if any: the view
// that owned it is going away, so the epoch moves first — a message its loop has
// already posted is dropped rather than landing on the log view — and the
// closing source can never raise a false banner through that same epoch.
func (m *model) stopPlanningSource() {
	m.mu.Lock()
	src := m.planning
	m.planning = nil
	m.planningGen++
	m.mu.Unlock()
	if src != nil {
		_ = src.Close()
	}
}

// planningCurrent reports whether gen is still the live planning epoch. Every
// planning message's first line asks it, exactly as every follower message asks
// current.
func (m *model) planningCurrent(gen int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.planningGen == gen
}

// planningRunning is the source the recap is driving, nil when none is: the
// refresh path's handle on it. It takes the lock because the entry path stores
// the source from a command goroutine.
func (m *model) planningRunning() planningSource {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.planning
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
