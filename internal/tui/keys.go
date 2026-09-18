package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/electroheadfx/efx-next/internal/measured"
)

// keyMatches is key.Matches over a call site's binding list, kept as a named
// helper so every branch of updateKey reads the same way and every match goes
// through one implementation.
func keyMatches(msg tea.KeyPressMsg, bindings ...key.Binding) bool {
	return key.Matches(msg, bindings...)
}

// KeyMap is the single binding source for both the footer hint ladder and the
// `?` overlay (UI-SPEC "Component Inventory"). Every key the UI-SPEC's
// interaction tables reserve is declared here, including the ones no plan has
// wired yet, so a later plan cannot invent a colliding binding.
//
// The viewport's own default keys are declared verbatim from
// charm.land/bubbles/v2@v2.2.1/viewport/keymap.go (D-11): page/half-page keep
// the letters the component would bind, but the *motion* is the cursor model's
// (raccord rows are never reachable), so no movement key is ever forwarded to
// the viewport (Pitfall 8).
type KeyMap struct {
	Up       key.Binding
	Down     key.Binding
	PageDown key.Binding
	PageUp   key.Binding
	HalfDown key.Binding
	HalfUp   key.Binding
	Top      key.Binding
	Bottom   key.Binding
	Head     key.Binding
	Left     key.Binding
	Right    key.Binding
	Zero     key.Binding
	Search   key.Binding
	Enter    key.Binding
	// Copy is LOG-11's `y`: it emits the selected commit's full 40-character
	// hash through OSC 52 and confirms with the short form. The confirmation
	// asserts "the sequence was emitted", never "the clipboard now holds it" —
	// delivery is environment-dependent (tmux passthrough, terminal support) and
	// the real-pane paste is the manual UAT item in 02-VALIDATION.md (Pitfall 3).
	Copy    key.Binding
	Refresh key.Binding
	// Build and Test are the two conditional bindings: they carry keys only in
	// a project whose configuration declares the command they run (D-03), and
	// in every other project they are the zero key.Binding — no keys, no help
	// text, nothing the ladder or the overlay can render. That zero value is
	// the whole test (len(Binding.Keys()) > 0), which is what lets fullHelp and
	// hintLadder stay pure functions of the map: they read the binding they
	// were handed and never ask where it came from.
	//
	// The letters are free ones: no log table and no recap table binds B or T,
	// so the pair adds keys rather than moving any. A project with no
	// configuration keeps today's bindings byte for byte, and a key that runs
	// nothing is never advertised.
	Build key.Binding
	Test  key.Binding
	// Switch is D-05's `tab`, and its meaning is the drawing view's: in the log
	// it cycles to the recap, and while the recap is drawn it walks the block
	// focus cycle — one key, one binding, and updateKey's Switch branch routes
	// it. The help text carried here is the log's (`tab OpenGSD-core`); the recap's own
	// wording is focusHint's, chosen at the render site.
	Switch key.Binding
	// FocusPrev is the focus cycle's other direction: `shift+tab` walks the
	// recap's blocks backwards. It is declared once for every view and routed by
	// the recap alone, the way every other binding the log does not reach is.
	FocusPrev key.Binding
	Help      key.Binding
	Esc       key.Binding
	Quit      key.Binding
	// Interrupt is split out of Quit so `ctrl+c` can quit from every mode
	// while `q` stays mode-scoped (`q` closes the help overlay).
	Interrupt key.Binding
}

// defaultKeyMap declares every binding in the UI-SPEC's interaction tables.
func defaultKeyMap() KeyMap {
	return KeyMap{
		// Down carries the pair's hint text: the footer ladder shows movement
		// as one group (`j/k move`, Copywriting Contract) while the overlay
		// lists both directions, so Up keeps its per-action help.
		Up:   key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/up", "move up")),
		Down: key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/k", "move")),

		PageDown: key.NewBinding(key.WithKeys("space", "f", "pgdown"), key.WithHelp("space/f/pgdn", "next page")),
		PageUp:   key.NewBinding(key.WithKeys("b", "pgup"), key.WithHelp("b/pgup", "previous page")),
		HalfDown: key.NewBinding(key.WithKeys("ctrl+d", "d"), key.WithHelp("ctrl+d", "half page down")),
		HalfUp:   key.NewBinding(key.WithKeys("ctrl+u", "u"), key.WithHelp("ctrl+u", "half page up")),

		Top:    key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "top")),
		Bottom: key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "last loaded")),
		Head:   key.NewBinding(key.WithKeys("H"), key.WithHelp("H", "HEAD")),

		Left:  key.NewBinding(key.WithKeys("h", "left"), key.WithHelp("h/left", "pan left")),
		Right: key.NewBinding(key.WithKeys("l", "right"), key.WithHelp("l/right", "pan right")),
		Zero:  key.NewBinding(key.WithKeys("0"), key.WithHelp("0", "reset pan")),

		Search: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		// Enter exists only in prompt mode (it runs the query). It is declared
		// here with the rest of the reserved keys but belongs to no overlay
		// group: the `?` overlay documents the log's tables, and the prompt
		// table is the mode's own contract.
		Enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "run")),
		Copy:      key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "copy")),
		Refresh:   key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		Switch:    key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "OpenGSD-core")),
		FocusPrev: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev block")),
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Esc:       key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close")),
		Quit:      key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),

		Interrupt: key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
	}
}

// keyMapFor derives the binding map for one project's configuration (D-03).
//
// It is defaultKeyMap plus the two run bindings, each added only when the
// configuration declares the command it runs — so a project with no
// `.efx-next.yaml` gets the default map unchanged, and the configuration is
// read at exactly one place (the model's constructor) and translated into
// bindings at exactly this one. The function cannot fail: a file that is
// absent or unreadable is the caller's problem to state, not a reason to
// invent or withhold a key, and the question here is only whether the command
// the key would run exists.
//
// The commands are keyed verbatim from the configuration and never
// synthesized: the binding's help text names the key and nothing else, because
// the argv belongs to the user's file and the disclosure of what will run is
// the overlay's job (D-05), not a hint's.
func keyMapFor(cfg measured.Config) KeyMap {
	km := defaultKeyMap()
	if cfg.BuildDeclared() {
		km.Build = key.NewBinding(key.WithKeys("B"), key.WithHelp("B", "run build"))
	}
	if cfg.TestDeclared() {
		km.Test = key.NewBinding(key.WithKeys("T"), key.WithHelp("T", "run tests"))
	}
	return km
}

// runBindings returns the two conditional bindings with the absent ones elided,
// which is the shape both recap surfaces want: an empty slice adds no group to
// the overlay and no entry to the ladder, so a project that declares nothing
// renders exactly what it rendered before this pair existed.
func (k KeyMap) runBindings() []key.Binding {
	var out []key.Binding
	if len(k.Build.Keys()) > 0 {
		out = append(out, k.Build)
	}
	if len(k.Test.Keys()) > 0 {
		out = append(out, k.Test)
	}
	return out
}

// ShortHelp is the footer's hint ladder entry point: the widest set the footer
// tries to render. It names the log's ladder because the interface it satisfies
// takes no view argument; the footer itself reads the active view's ladder
// through hintLadder.
func (k KeyMap) ShortHelp() []key.Binding {
	return k.hintLadder(viewLog)[0]
}

// FullHelp returns the `?` overlay's binding groups for the log, the shape the
// help component's interface expects; the overlay itself reads the active
// view's groups through fullHelp.
func (k KeyMap) FullHelp() [][]key.Binding {
	return k.fullHelp(viewLog)
}

// focusHint returns the Switch binding worded for the recap, where Tab walks the
// block focus cycle instead of leaving the view: the binding is one, its meaning
// is the drawing view's, and the help text differs with it. The way out of the
// recap is Esc's — `back` — so the ladder's tail is where the leaving key is
// named, and it is never the Switch.
func (k KeyMap) focusHint() key.Binding {
	hint := k.Switch
	hint.SetHelp("tab", "next block")
	return hint
}

// enterHint returns Enter worded for the recap (D-01's descent). There is one
// Enter binding — the log's runs the search prompt — and only the help text
// differs, chosen here for the same reason focusHint chooses the switch's: the
// overlay is what renders it, so the wording is picked at the render site.
func (k KeyMap) enterHint() key.Binding {
	hint := k.Enter
	hint.SetHelp("enter", "open")
	return hint
}

// escHint returns Esc worded for the recap: one press ascends one level, so
// `back` is what the key does here. In the log the same key closes the overlay
// or clears the filter, which is why the binding carries its meaning per view
// rather than one description for both.
func (k KeyMap) escHint() key.Binding {
	hint := k.Esc
	hint.SetHelp("esc", "back")
	return hint
}

// fullHelp returns the `?` overlay's groups for one view. The log's groups are
// the UI-SPEC's seven in their declared order — Move / Page / Pan / Search /
// View / Copy / Quit — with the view switch in the View group; the recap
// documents its own keys only, because the log's search and copy bindings mean
// nothing in a view with no filter and no commit selection. The recap's pan
// group is no longer excluded: h/l and 0 act on the focused block now, so they
// mean something here (D-04's no-pan rule is superseded by the block model).
func (k KeyMap) fullHelp(view viewKind) [][]key.Binding {
	if view == viewRecap {
		groups := [][]key.Binding{
			{k.Up, k.Down},
			{k.PageDown, k.PageUp, k.HalfDown, k.HalfUp},
			{k.Top, k.Bottom},
			{k.Left, k.Right, k.Zero},
			{k.enterHint(), k.escHint()},
		}
		// The run group exists exactly when the project's configuration
		// declares a command: an empty group would be a blank line in the
		// overlay advertising keys that are not bound.
		if run := k.runBindings(); len(run) > 0 {
			groups = append(groups, run)
		}
		return append(groups, []key.Binding{k.focusHint(), k.FocusPrev}, []key.Binding{k.Help, k.Quit, k.Interrupt})
	}
	return [][]key.Binding{
		{k.Up, k.Down},
		{k.PageDown, k.PageUp, k.HalfDown, k.HalfUp},
		{k.Left, k.Right, k.Zero},
		{k.Search},
		{k.Top, k.Bottom, k.Head, k.Refresh, k.Switch, k.Help},
		{k.Copy},
		{k.Quit, k.Interrupt},
	}
}

// hintLadder is the footer's documented drop order, widest first, one ladder
// per view (D-08). The log's is the UI-SPEC's with the recap-switch entry in a
// new widest rung: the switch drops before every other group, and every rung
// the UI-SPEC pinned — and every width it was pinned at — is untouched. `?
// help`, never dropped, keeps naming the switch through the overlay at every
// width. The recap's own ladder carries the focus cycle, the way out and the
// keys the recap actually honours: Tab no longer leaves the view, so Esc is the
// leaving key its tail names. `? help` is the last binding of every entry of
// both ladders, so the tail the width ladder keeps is the one that names its own
// view's way out.
func (k KeyMap) hintLadder(view viewKind) [][]key.Binding {
	if view == viewRecap {
		ladder := [][]key.Binding{
			{k.Down, k.focusHint(), k.escHint(), k.Help},
			{k.focusHint(), k.escHint(), k.Help},
			{k.Help},
		}
		if run := k.runBindings(); len(run) > 0 {
			// The run keys ride the two widest rungs, directly after the
			// movement hint: they are this project's own commands — the reason
			// the file was written — so they are advertised wherever there is
			// room for them, while the rung that survives the narrowest pane
			// stays the lone `? help` that names the way out; the overlay the
			// ladder points at carries them at every width.
			wide := append([]key.Binding{k.Down}, run...)
			ladder[0] = append(wide, k.focusHint(), k.escHint(), k.Help)
			ladder[1] = append(append([]key.Binding{}, run...), k.focusHint(), k.escHint(), k.Help)
		}
		return ladder
	}
	return [][]key.Binding{
		{k.Down, k.Search, k.Copy, k.Switch, k.Help},
		{k.Down, k.Search, k.Copy, k.Help},
		{k.Search, k.Copy, k.Help},
		{k.Search, k.Help},
		{k.Help},
	}
}
