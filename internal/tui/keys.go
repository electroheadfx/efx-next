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
// tries to render. The ladder itself lives in hintLadder.
func (k KeyMap) ShortHelp() []key.Binding {
	return k.hintLadder()[0]
}

// FullHelp returns the `?` overlay's binding groups in the UI-SPEC's declared
// order: Move / Page / Pan / Search / View / Copy / Quit.
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down},
		{k.PageDown, k.PageUp, k.HalfDown, k.HalfUp},
		{k.Left, k.Right, k.Zero},
		{k.Search},
		{k.Top, k.Bottom, k.Head, k.Refresh, k.Help},
		{k.Copy},
		{k.Quit, k.Interrupt},
	}
}

// hintLadder is the footer's documented drop order, widest first: the whole
// hint set, then `j/k move` dropped, then `y copy`, then `/ search`. `? help`
// is never dropped — the last entry always fits a pane at or above the 24-cell
// floor (Copywriting Contract).
func (k KeyMap) hintLadder() [][]key.Binding {
	return [][]key.Binding{
		{k.Down, k.Search, k.Copy, k.Help},
		{k.Search, k.Copy, k.Help},
		{k.Search, k.Help},
		{k.Help},
	}
}
