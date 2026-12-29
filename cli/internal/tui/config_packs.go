package tui

// The own packs of the tab Config (D30): a row for each pack of packs.toml with its
// members as a tree, the window of the members, and the forms of a pack and of a
// member. An edit of a pack writes the whole pack, as config set does, and core has
// each rule of a pack.

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// packTable is the table of packs.toml that has the packs.
const packTable = "pack"

// nestedPrefix is the start of the key of a member that is a pack (source.Packs.Nested).
const nestedPrefix = "pack:"

// packPath gives the path of the own pack <name> in packs.toml.
func packPath(name string) []string { return []string{packTable, name} }

// ownTable gives the table of the own pack <name>: after the change list, or with <old>
// in the file. A pack that is not there gives nil.
func (m *Model) ownTable(name string, old bool) *source.Obj {
	v, _ := m.nowAt(core.OwnPacks, packPath(name))
	if old {
		v, _ = m.oldAt(core.OwnPacks, packPath(name))
	}
	o, _ := v.(*source.Obj)
	return o
}

// baseTable gives the table that a form or the window of the own pack <name> starts
// with: the one of the file for a removed pack.
func (m *Model) baseTable(name string) *source.Obj {
	if o := m.ownTable(name, false); o != nil {
		return o
	}
	if o := m.ownTable(name, true); o != nil {
		return o
	}
	return source.NewObj()
}

// memberKeysOf gives the keys of the members of the table <o> of a pack.
func memberKeysOf(o *source.Obj) []string {
	if o == nil {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(o.Keys()), func(k string) bool { return k == source.DescriptionKey || k == source.LabelsKey })
}

// packConfigRows gives the rows of the group Own packs.
func (m *Model) packConfigRows() []configRow {
	keys, err := m.fileKeys(core.OwnPacks)
	var rows []configRow
	if err != nil {
		rows = append(rows, badRow(inOwnPacks, core.OwnPacks, err))
	}
	var names []string
	if all, ok := keys.Get(packTable).(*source.Obj); ok {
		names = slices.Clone(all.Keys())
	}
	for _, e := range m.list.Config {
		if e.File == core.OwnPacks && len(e.Path) > 1 && !slices.Contains(names, e.Path[1]) {
			names = append(names, e.Path[1])
		}
	}
	bad := m.after().Own().Bad
	for _, n := range names {
		r := configRow{group: inOwnPacks, name: n, path: packPath(n), table: true, mark: m.rowMark(configGroups[inOwnPacks], packPath(n)), valSt: stDim}
		now, old := m.ownTable(n, false), m.ownTable(n, true)
		if err := bad[n]; err != nil && r.mark != packRemove {
			r.bad, r.value = err.Error(), err.Error()
			if r.mark == "" {
				r.mark = rowBad
			}
			rows = append(rows, r)
			continue
		}
		if r.mark == packRemove {
			r.value = plural(len(memberKeysOf(old)), "member")
			rows = append(rows, r)
			continue
		}
		members := memberKeysOf(now)
		r.value = plural(len(members), "member")
		if d, ok := now.Get(source.DescriptionKey).(string); ok && d != "" {
			r.value += " · " + d
		}
		rows = append(rows, r)
		for _, k := range memberKeysOf(old) {
			if !slices.Contains(members, k) {
				members = append(members, k)
			}
		}
		slices.Sort(members)
		for i, k := range members {
			rows = append(rows, m.memberConfigRow(r, k, now, old, i == len(members)-1))
		}
	}
	return rows
}

// memberConfigRow gives the row of the member <key> of the pack <pack>, whose table is
// <now> after the change list and <old> in the file.
func (m *Model) memberConfigRow(pack configRow, key string, now, old *source.Obj, last bool) configRow {
	r := configRow{group: inOwnPacks, name: pack.name, path: pack.path, table: true, member: key, last: last, valSt: stDim}
	v, is := valueAt(now, []string{key})
	was, had := valueAt(old, []string{key})
	switch {
	case !is:
		r.mark, v = packRemove, was
	case !had:
		r.mark = packAdd
	case !source.Equal(v, was):
		r.mark = rowChanged
	}
	if o, ok := v.(*source.Obj); ok && o.Len() > 0 {
		r.value = jsonText(o)
	} else if set, n, nested := m.after().Own().Packs.Nested(pack.name, key); nested {
		r.value = set.Descriptions[n]
	} else if mf := m.manifest(key); mf != nil {
		r.value = mf.Summary
	}
	return r
}

// packDiffs gives the keys of the own pack at <path>, with the values of the file and
// the ones after the change list.
func (m *Model) packDiffs(path []string) []keyDiff {
	now, old := m.ownTable(path[1], false), m.ownTable(path[1], true)
	var keys []string
	for _, o := range []*source.Obj{old, now} {
		if o != nil {
			keys = append(keys, o.Keys()...)
		}
	}
	var out []keyDiff
	for _, k := range slices.Compact(slices.Sorted(slices.Values(keys))) {
		d := keyDiff{name: k}
		d.old, d.was = valueAt(old, []string{k})
		d.now, d.is = valueAt(now, []string{k})
		out = append(out, d)
	}
	return out
}

// packFieldLines gives the lines of the bottom pane for the keys of the own pack <r>, or
// of its member.
func (m *Model) packFieldLines(r configRow) []line {
	var out []line
	for _, d := range m.packDiffs(r.path) {
		if member := d.name != source.DescriptionKey && d.name != source.LabelsKey; r.member == "" && member || r.member != "" && d.name != r.member {
			continue
		}
		out = append(out, diffLine(d.name, d.old, d.was, d.now, d.is))
	}
	return out
}

// writePack puts the table <o> of the own pack <name> on the change list as one edit.
func (m *Model) writePack(name string, o *source.Obj) {
	m.setValue(core.OwnPacks, packPath(name), plainValue(o), true)
}

// withAt gives a copy of <o> with the value <v> at <path>, or with <there> false
// without this key. A table below <o> that is then empty goes too.
func withAt(o *source.Obj, path []string, v any, there bool) *source.Obj {
	if len(path) > 1 {
		below, _ := o.Get(path[0]).(*source.Obj)
		if below == nil {
			below = source.NewObj()
		}
		next := withAt(below, path[1:], v, there)
		v, there = next, next.Len() > 0
	}
	out := source.NewObj()
	for _, k := range o.Keys() {
		if k != path[0] {
			out.Set(k, o.Get(k))
		}
	}
	if there {
		out.Set(path[0], v)
	}
	out.Sort()
	return out
}

// packKey handles e, d and m on the row <r> of an own pack or of its member.
func (m *Model) packKey(r configRow, k string) {
	switch {
	case k == "m":
		m.membersWindow(r.name)
	case k == "e" && r.member == "":
		m.editPack(r)
	case k == "e":
		m.editMember(r)
	case r.member == "":
		m.removeRow(r)
	default:
		now := m.baseTable(r.name)
		old, _ := valueAt(m.ownTable(r.name, true), []string{r.member})
		if err := m.tryConfig(func() { m.writePack(r.name, withAt(now, []string{r.member}, old, r.mark == packRemove)) }); err != nil {
			m.modal = errModal(err)
			return
		}
		m.refreshAll()
	}
}

// editPack opens the form of the own pack <r>: its description and its labels.
func (m *Model) editPack(r configRow) {
	f, start := &form{title: "The values of " + r.name}, m.baseTable(r.name)
	for _, k := range []struct {
		name string
		typ  fieldType
		note string
	}{
		{source.DescriptionKey, fieldType{kind: textKind}, "text"},
		{source.LabelsKey, fieldType{kind: jsonKind}, `JSON, a table of strings, for example {"area": "docs"}`},
	} {
		kf := keyField{typ: k.typ, notes: []string{k.note}, set: func(m *Model, v any, there bool) {
			m.writePack(r.name, withAt(m.baseTable(r.name), []string{k.name}, source.FromMap(v), there))
		}}
		if v, has := start.Lookup(k.name); has {
			kf.start = kf.typ.text(v)
		}
		f.addKey(k.name, kf)
	}
	m.showConfigForm(f, r.mark == packRemove, func() { m.putEdits(core.OwnPacks, r.path) })
}

// editMember opens the form of the values of the member <r>, a tool: its questions and
// its picks as keys, then its other keys, without the ones of the engine. An empty
// field removes the value from the member.
func (m *Model) editMember(r configRow) {
	if _, _, nested := m.after().Own().Packs.Nested(r.name, r.member); nested {
		m.say("A nested pack has no values")
		return
	}
	mf, removed := m.manifest(r.member), r.mark == packRemove
	at := []string{r.member}
	v, _ := valueAt(m.ownTable(r.name, removed), at)
	vals, _ := v.(*source.Obj)
	if vals == nil {
		vals = source.NewObj()
	}
	f := &form{title: "The values of " + r.member + " in " + r.name}
	add := func(k toolKey, notes ...string) {
		kf := keyField{typ: k.typ, notes: append([]string{k.note()}, notes...), set: func(m *Model, v any, there bool) {
			table := m.baseTable(r.name)
			was, _ := valueAt(table, at)
			member, _ := was.(*source.Obj)
			if member == nil {
				member = source.NewObj()
			}
			// A member with no value stays a member.
			m.writePack(r.name, withAt(table, at, withAt(member, k.path, source.FromMap(v), there), true))
		}}
		if k.has {
			kf.start = k.typ.text(k.val)
		}
		f.addKey(keyName(append([]string{r.member}, k.path...)), kf)
	}
	skip := [][]string{{envKey}, {filesKey}, {projectsKey}}
	one := func(path []string, choices []string, notes ...string) {
		if slices.ContainsFunc(skip, func(s []string) bool { return slices.Equal(s, path) }) {
			return
		}
		skip = append(skip, path)
		def, hasDef := valueAt(mf.Raw, append([]string{"defaults"}, path...))
		add(newToolKey(vals, path, fieldType{kind: textKind, choices: choices}, def, hasDef), notes...)
	}
	for _, q := range questions.Of(m.state.Sel.Idx, []string{r.member}) {
		one([]string{q.Key}, source.Choices(mf.Raw)[q.Key], q.Text)
	}
	for _, p := range pickPaths(mf) {
		one(p, nil) // The rules of an own pack examine its value (D30).
	}
	for _, k := range m.tableKeys(r.member, vals, skip) {
		add(k)
	}
	if len(f.fields) == 0 {
		m.say(r.member + " has no key that a pack can give")
		return
	}
	m.showConfigForm(f, removed, func() { m.writePack(r.name, withAt(m.baseTable(r.name), at, vals, true)) })
}

// newPack asks the name of a new own pack, then opens the window of its members (n).
// core examines the name with an empty pack.
func (m *Model) newPack() {
	name := ""
	f := &form{title: "New row · " + configGroups[inOwnPacks].title}
	f.addKey("name", keyField{typ: fieldType{kind: textKind}, notes: []string{"text"}, must: true, set: func(_ *Model, v any, _ bool) { name, _ = v.(string) }})
	f.accept = func(m *Model) error {
		f.setKeys(m)
		if m.used(inOwnPacks, packPath(name)) {
			return usedName(name)
		}
		undo := m.keepList()
		err := m.tryEdit(func() { m.writePack(name, source.NewObj()) })
		undo()
		return err
	}
	f.done = func(m *Model, _ []core.Answer) tea.Cmd {
		m.membersWindow(name)
		return nil
	}
	f.cancel = func(*Model) tea.Cmd { return nil }
	m.showForm(f)
}

// membersWindow opens the window of the members of the own pack <name> (m): each
// selectable tool, each other pack, and each member that the pack has already. A new
// mark is an empty member, and a cleared mark drops the member with its values.
func (m *Model) membersWindow(name string) {
	table := m.baseTable(name)
	have := memberKeysOf(table)
	var rows []markRow
	for _, t := range slices.Sorted(slices.Values(m.state.Sel.Idx.Names)) {
		if mf := m.manifest(t); mf.Selectable {
			rows = append(rows, markRow{t, mf.Summary})
		}
	}
	var packs []string
	for _, set := range []*source.Packs{m.after().Packs, m.after().Own().Packs} {
		for _, n := range set.Names {
			if set == m.after().Packs || n != name {
				packs = append(packs, n)
			}
		}
	}
	for _, n := range slices.Compact(slices.Sorted(slices.Values(packs))) {
		rows = append(rows, markRow{nestedPrefix + n, m.packSet(n).Descriptions[n]})
	}
	for _, k := range have {
		if !slices.ContainsFunc(rows, func(r markRow) bool { return r.name == k }) {
			note := ""
			if mf := m.manifest(k); mf != nil {
				note = mf.Summary
			}
			rows = append(rows, markRow{k, note})
		}
	}
	m.modal = marksModal("The members of "+name, "accept", rows, have, func(names []string, bad func(error)) tea.Cmd {
		next := table
		for _, k := range have {
			if !slices.Contains(names, k) {
				next = withAt(next, []string{k}, nil, false)
			}
		}
		for _, k := range names {
			if !slices.Contains(have, k) {
				next = withAt(next, []string{k}, source.NewObj(), true)
			}
		}
		window := m.modal
		if err := m.tryConfig(func() { m.writePack(name, next) }); err != nil {
			m.modal = window
			bad(err)
			return nil
		}
		m.modal = nil
		m.refreshAll()
		m.showRow(packPath(name))
		return nil
	})
}
