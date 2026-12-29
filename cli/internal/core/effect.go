package core

import (
	"errors"
	"os"
	"slices"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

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
	Reasons  []string        // PlanResult.Reasons: each item with nothing to add.
}

// Effect applies the items <items> in order to the selection of <s>, as
// Plan does, and gives the tools that they add and remove. It writes
// nothing, runs no script and no sync, and gives the problem of the first
// item that Plan refuses. A pack gives no value for a question of <answers>. The TUI calls it after each change of its list.
func (s *State) Effect(items []Item, answers ...Answer) (*Effect, error) {
	p := &PlanResult{Side: s.Side, Changes: slices.Clone(s.changes)}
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
	return &Effect{Added: pl.added(), Removed: removed, Direct: pl.direct, Values: p.PackValues, Unneeded: unneeded, Reasons: p.Reasons}, nil
}

// StateOf gives the state of <st>, a state of Open, after the edits of
// repo.toml, releases.toml and packs.toml of the list <l>, its accepted
// projects and its removed records (D31). It reads them from a temporary copy of the values, and
// writes no file of the user. It applies no item and no edit of a tool, and
// runs no in-use rule: CheckList does. With nothing to apply, it gives <st>.
func StateOf(st *State, l List) (_ *State, err error) {
	files := slices.ContainsFunc(l.Config, func(e ConfigEdit) bool { return e.File != ToolValues })
	if !files && (len(l.Projects) == 0 && len(l.Unrecord) == 0 || st.Mac) {
		return st, nil
	}
	p := &PlanResult{Side: st.Side, Next: st.Cur, config: true}
	if err := p.configEdits(p.configRules(st.Sel.Idx), l.Config, false); err != nil {
		return nil, err
	}
	if err := p.addProjects(l.Projects); err != nil {
		return nil, err
	}
	if _, err := p.unrecord(l.Unrecord); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(tmpDir(), "bootstrap-init.")
	if err != nil {
		return nil, problem(fail.Other, "cannot create a temp folder", "")
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	tmpValues, tmpEdit, err := p.layout(tmp)
	if err != nil {
		return nil, err
	}
	defer func() { err = realPaths(err, tmpValues, st.Values) }()
	if err := os.WriteFile(tmpEdit, p.Next, 0o644); err != nil {
		return nil, problem(fail.Other, "cannot write a temp file", "")
	}
	out, err := p.tmpState(tmpValues)
	if err != nil {
		return nil, err
	}
	// The temporary copy goes, so read the own packs now.
	out.Own()
	out.changes = p.Changes
	return out, nil
}

// CheckList examines the change list <l> on the side <sd> before the user
// accepts an edit (D21): it does the steps of Plan up to the answers, and
// applies the rules of the config edits and the rule of [choices] to each
// edit of a tool key. It writes nothing, and runs no script, no migration step
// and no dry run of the sync. It gives the first problem. A question with no
// answer is no problem.
func CheckList(sd Side, l List) error {
	l.Init, l.Scan = false, false
	_, err := Plan(sd, l, Options{DryRun: true, check: true})
	return firstError(err)
}

// firstError gives the first part of the joined error <err>.
func firstError(err error) error {
	for {
		var j interface{ Unwrap() []error }
		if !errors.As(err, &j) || len(j.Unwrap()) == 0 {
			return err
		}
		err = j.Unwrap()[0]
	}
}
