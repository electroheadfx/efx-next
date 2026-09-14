package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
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
	// Switch is D-05's view cycle: `tab` moves between the log and the recap.
	// The binding is declared once and both views route it identically; each
	// view's ladder names the view the key goes *to*, so the two ladders carry
	// different help text over the same key (see hintLadder).
	Switch key.Binding
	Help   key.Binding
	Esc    key.Binding
	Quit   key.Binding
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
		Enter:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "run")),
		Copy:    key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "copy")),
		Refresh: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		Switch:  key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "recap")),
		Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Esc:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close")),
		Quit:    key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),

		Interrupt: key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
	}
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

// switchHint returns the Switch binding worded for the view that is rendering
// it: D-08's `tab recap` in the log, `tab log` in the recap. There is still one
// binding — D-05's one key cycling both ways — and only the help text differs,
// chosen here because the ladder and the overlay are what render it.
func (k KeyMap) switchHint(to string) key.Binding {
	hint := k.Switch
	hint.SetHelp("tab", to)
	return hint
}

// enterHint returns Enter worded for the recap (D-01's descent). There is one
// Enter binding — the log's runs the search prompt — and only the help text
// differs, chosen here for the same reason switchHint chooses the switch's: the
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
// documents its own keys only, because the log's search, copy and pan bindings
// mean nothing in a view with no filter, no commit selection and no horizontal
// pan (D-04).
func (k KeyMap) fullHelp(view viewKind) [][]key.Binding {
	if view == viewRecap {
		return [][]key.Binding{
			{k.Up, k.Down},
			{k.PageDown, k.PageUp, k.HalfDown, k.HalfUp},
			{k.enterHint(), k.escHint()},
			{k.switchHint("log")},
			{k.Help, k.Quit, k.Interrupt},
		}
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
// width. The recap's own ladder carries the return switch and the keys the
// recap actually honours. `? help` is the last binding of every entry of both
// ladders, so the tail the width ladder keeps is the one that names its own
// view's way out.
func (k KeyMap) hintLadder(view viewKind) [][]key.Binding {
	if view == viewRecap {
		return [][]key.Binding{
			{k.Down, k.switchHint("log"), k.Help},
			{k.switchHint("log"), k.Help},
			{k.Help},
		}
	}
	return [][]key.Binding{
		{k.Down, k.Search, k.Copy, k.Switch, k.Help},
		{k.Down, k.Search, k.Copy, k.Help},
		{k.Search, k.Copy, k.Help},
		{k.Search, k.Help},
		{k.Help},
	}
}
