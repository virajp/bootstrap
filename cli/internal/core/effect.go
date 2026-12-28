package core

// Effect is what the items of a change list do to the selection of a state,
// before the questions and the sync.
type Effect struct {
	// Added holds the tools that the items select, with their new
	// dependencies: also a tool that was only a dependency and that gets a
	// table.
	Added map[string]bool
	// Removed holds the tools that the files select and that are not selected
	// after the last item, also a dependency that no tool needs. It leaves out
	// a dependency with selectable = false, which no list names.
	Removed  map[string]bool
	Direct   map[string]bool // The tools that an item names, or that a pack of an item adds.
	Values   []ValueChange   // The values that the packs of the items write.
	Unneeded []string        // PlanResult.Unneeded.
}

// Effect applies the items <items> in order to the selection of <s>, as
// Plan does, and gives the tools that they add and remove. It writes
// nothing, runs no script and no sync, and gives the problem of the first
// item that Plan refuses. A pack gives no value for a question of <answers>. The TUI calls it after each change of its list.
func (s *State) Effect(items []Item, answers ...Answer) (*Effect, error) {
	p := &PlanResult{Side: s.Side}
	pl := newPlanner(s, p, Options{DryRun: true}, answers)
	for _, it := range items {
		if err := pl.item(it); err != nil {
			return nil, err
		}
	}
	unneeded, err := pl.unneeded()
	if err != nil {
		return nil, err
	}
	removed := map[string]bool{}
	for _, t := range pl.dropped() {
		if m := s.Manifest(t); m == nil || m.Selectable || s.Named[t] {
			removed[t] = true
		}
	}
	return &Effect{Added: pl.added(), Removed: removed, Direct: pl.direct, Values: p.PackValues, Unneeded: unneeded}, nil
}
