package tui

import "charm.land/bubbles/v2/key"

// keyMap holds the keys of the main screen. The key line shows the short
// view of the help component after the key of Review, and ? shows the full
// view in a modal dialog.
type keyMap struct {
	Move, Pane, Scroll, Space, Projects, AcceptAll, Edit, New, Remove, Members, Check, Tab, Search, Review, Help, Quit key.Binding
	// noPane leaves ←→ out of the key line, which has no place for it on the tab
	// Config. The help has it.
	noPane bool
}

func newKeyMap() keyMap {
	return keyMap{
		Move:   key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑↓", "move")),
		Pane:   key.NewBinding(key.WithKeys("left", "right"), key.WithHelp("←→", "pane")),
		Scroll: key.NewBinding(key.WithKeys("shift+up", "shift+down"), key.WithHelp("shift ↑↓", "scroll the details")),
		Space:  key.NewBinding(key.WithKeys("space"), key.WithHelp("space", "select")),
		// Projects is a key of the Packs tab of the repo side only (keysNow).
		Projects: key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "projects"), key.WithDisabled()),
		// AcceptAll is a key of the Detected tab only (keysFor).
		AcceptAll: key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "accept all"), key.WithDisabled()),
		// Edit is a key of the tabs Tools and Config only (keysFor).
		Edit: key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "values")),
		// New, Remove and Members are keys of the tab Config only (keysFor), and
		// Members of the repo side only (keysNow).
		New:     key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new"), key.WithDisabled()),
		Remove:  key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "remove"), key.WithDisabled()),
		Members: key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "members"), key.WithDisabled()),
		Check:   key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "check")),
		Tab:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next tab")),
		// Search is a key of the Tools tab only (keysFor).
		Search: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		Review: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "apply")),
		Help:   key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

// ShortHelp gives the keys of the key line after the key of Review, which
// the screen shows first, in its own color (applyKey).
func (k keyMap) ShortHelp() []key.Binding {
	if k.noPane {
		k.Pane.SetEnabled(false)
	}
	return []key.Binding{k.Move, k.Pane, k.Space, k.Projects, k.AcceptAll, k.Edit, k.New, k.Remove, k.Members, k.Check, k.Tab, k.Search, k.Help, k.Quit}
}

// FullHelp gives each key of the screen, one line for each key.
func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Move, k.Pane, k.Scroll, k.Space, k.Projects, k.AcceptAll, k.Edit, k.New, k.Remove, k.Members, k.Check, k.Tab, k.Search, k.Review, k.Help, k.Quit}}
}

// keysFor gives the keys of the tab <tab>: on the Detected tab, space
// accepts a proposal and a accepts all of them; / is a key of the Tools tab, e of
// the tabs Tools and Config, p of the Packs tab, and n, d and m of the tab Config,
// where space does nothing. With an empty change list <empty>, r is the sync.
// Read-only mode <ro> has no key that changes the change list, and no r.
func (k keyMap) keysFor(tab int, ro, empty bool) keyMap {
	if empty {
		k.Review.SetHelp("r", "sync")
	}
	k.Edit.SetEnabled((tab == toolsTab || tab == configTab) && !ro)
	k.Search.SetEnabled(tab == toolsTab)
	k.Projects.SetEnabled(tab == packsTab && !ro)
	if tab == detectedTab {
		k.Space.SetHelp("space", "accept")
		k.AcceptAll.SetEnabled(!ro)
	}
	if tab == configTab {
		k.noPane = true
		k.Edit.SetHelp("e", "edit")
		k.Space.SetEnabled(false)
		for _, b := range []*key.Binding{&k.New, &k.Remove, &k.Members} {
			b.SetEnabled(!ro)
		}
	}
	if ro {
		k.Space.SetEnabled(false)
		k.Review.SetEnabled(false)
	}
	return k
}
