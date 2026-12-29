package core

import (
	"errors"
	"os"
	"slices"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/schema"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tomledit"
	"github.com/virajp/bootstrap/cli/internal/yqedit"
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
	// Tools holds the [tools.*] tables of the values file after the items, with
	// no answer, no edit of a key and no link.
	Tools *source.Obj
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
	p.Next = s.Cur
	if len(pl.edits) > 0 {
		edits := make([]yqedit.Edit, len(pl.edits))
		for i, e := range pl.edits {
			edits[i] = e.edit
		}
		if err := p.edit(edits); err != nil {
			return nil, err
		}
	}
	tools, err := p.toolTables()
	if err != nil {
		return nil, err
	}
	return &Effect{Added: pl.added(), Removed: removed, Direct: pl.direct, Values: p.PackValues, Unneeded: unneeded, Reasons: p.Reasons, Tools: tools}, nil
}

// toolTables gives the [tools.*] tables of the new values file of the plan.
func (p *PlanResult) toolTables() (*source.Obj, error) {
	raw, err := decodeTOML(p.Next)
	if err != nil {
		return nil, problem(fail.Usage, "cannot read "+p.Show(p.EditFile()), "")
	}
	if t, ok := raw.Get("tools").(*source.Obj); ok {
		return t, nil
	}
	return source.NewObj(), nil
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
	_, err := planCheck(sd, l)
	return err
}

// planCheck is the plan of CheckList.
func planCheck(sd Side, l List) (*PlanResult, error) {
	l.Init, l.Scan = false, false
	p, err := Plan(sd, l, Options{DryRun: true, check: true})
	return p, firstError(err)
}

// ToolTables gives the [tools.*] tables that the change list <l> gives the values
// file of the side <sd>, with its edits, its links and its answers, but not its
// picks. As CheckList, it writes nothing and gives the first problem. With a
// problem, it also gives the tables up to the step that found it, or nil when no
// step made one. The rules of the end state come after the edits and the links, so
// the tables then have them.
func ToolTables(sd Side, l List) (*source.Obj, error) {
	p, err := planCheck(sd, l)
	if err != nil && (p == nil || p.Next == nil) {
		return nil, err
	}
	tools, bad := p.toolTables()
	if err == nil {
		err = bad
	}
	return tools, err
}

// ConfigKeys gives the keys of the values file <f> of the state: the file with the
// edits of a StateOf state. A file that is not there has none. A file that does
// not parse, and a releases.toml that breaks its schema, give the problem of config.
func (s *State) ConfigKeys(f ConfigFile) (*source.Obj, error) {
	rules := (&PlanResult{Side: s.Side, Next: s.Cur, Changes: slices.Clone(s.changes)}).configRules(s.Sel.Idx)
	_, there, err := rules.read(f)
	if err == nil && !there {
		return source.NewObj(), nil
	}
	raw, err := rules.raw(f)
	if err == nil && f == ReleaseLevels {
		err = schema.CheckReleases(raw, rules.shown(f))
	}
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// CommandText gives a text for the value of <e>, a set, that the
// command line takes and that config set reads as this value: the text of a string
// when it can, else JSON. The command line reads a text that starts with - as a
// flag, so JSON then has a space before it. It gives false when no such text is
// there, for example for a negative integer at a key with an integer default.
func (s *State) CommandText(e ConfigEdit) (string, bool) {
	v := configValue{val: e.Value}
	texts := []string{v.shown(), " " + v.shown()}
	if text, ok := e.Value.(string); ok {
		texts = []string{text, source.JSON(text)}
	}
	k := ConfigKey{File: e.File, Path: e.Path, Text: e.Key()}
	// Two values are the same when a set writes the same text.
	written := func(v configValue) string {
		val, decoded := v.val, true
		if k.File == OwnPacks {
			// An own pack is one JSON value (setPack).
			if v.cli {
				val, _ = tomledit.Decode(v.text)
			}
		} else {
			var err error
			if val, _, decoded, err = v.of(k, s.Sel.Idx); err != nil {
				return ""
			}
		}
		out, err := setText(nil, k.Path, val, decoded)
		if err != nil {
			return ""
		}
		return string(out)
	}
	want := written(v)
	for _, t := range texts {
		if want != "" && !strings.HasPrefix(t, "-") && written(configValue{cli: true, text: t}) == want {
			return t, true
		}
	}
	return "", false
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
