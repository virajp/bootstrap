package tui

// The groups of the tab Config on the Mac (D13): the row config_repo, and a row for each
// own package of macos.toml. macos.toml has no schema, so the type of a field comes from
// this file or from its value. core has each rule of a value.

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"

	"github.com/BurntSushi/toml"
	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tomledit"
)

const (
	configRepo   = "config_repo"
	installTable = "install" // The table of macos.toml that has the own packages.
	versionKey   = "version" // The property that a package has next to its via.
)

// coreKeys gives the keys of <f> of macos.toml after the edits, with each value that
// core adds to them. It gives nil for another file, with no edit, and when core refuses
// the list.
func (m *Model) coreKeys(f core.ConfigFile) *source.Obj {
	if f != core.MacValues || m.at == nil || m.at == m.state {
		return nil
	}
	keys, err := m.cfgAt.of(m.at, f)
	if err != nil {
		return nil
	}
	return keys
}

// configRepoRows gives the one row of the group Config repo with no value.
func configRepoRows() []configRow {
	path := []string{configRepo}
	typ := fieldType{kind: textKind}
	return []configRow{{name: configRepo, path: path, fields: []configField{{name: configRepo, path: path, mac: keyField{typ: typ, notes: []string{typ.label()}}}}}}
}

// packageFields gives the fields of the own package at <path>: its via, its version, and
// each other property that it has in the file or after the edits. A nil path is a new
// package.
func (m *Model) packageFields(path []string) []configField {
	var tables []*source.Obj
	if path != nil {
		now, _ := m.nowAt(core.MacValues, path)
		old, _ := m.oldAt(core.MacValues, path)
		for _, v := range []any{now, old} {
			if o, ok := v.(*source.Obj); ok {
				tables = append(tables, o)
			}
		}
	}
	names := []string{source.ViaKey, versionKey}
	for _, o := range tables {
		for _, k := range o.Keys() {
			if !slices.Contains(names, k) {
				names = append(names, k)
			}
		}
	}
	slices.Sort(names[2:])
	var out []configField
	for _, n := range names {
		var v any
		for _, o := range tables {
			if x, has := o.Lookup(n); has {
				v = x
				break
			}
		}
		k := keyField{typ: typeOf(v)}
		if n == source.ViaKey {
			k.must, k.typ.choices = true, m.viaChoices(v)
		}
		k.notes = []string{k.typ.label()}
		if n == versionKey {
			k.notes = append(k.notes, "for a mise tool, for example latest")
		}
		out = append(out, configField{name: n, path: append(slices.Clone(path), n), mac: k})
	}
	return out
}

// viaChoices gives each via that core offers for an own package with the tools that are
// selected after the change list, and the via <v> of the package when it is another one
// (D14).
func (m *Model) viaChoices(v any) []string {
	idx := m.state.Sel.Idx
	out := core.Vias(idx, slices.DeleteFunc(slices.Clone(idx.Names), func(t string) bool { return !m.selected(t) }))
	if s, ok := v.(string); ok && !slices.Contains(out, s) {
		out = append(out, s)
	}
	return out
}

// acceptedPackages gives <rows> with a row for each package that the user accepted on
// the tab Detected (D15). A package with the key of a row changes that row.
func (m *Model) acceptedPackages(rows []configRow) []configRow {
	for _, it := range m.list.Items {
		if it.Kind != core.AddPackage {
			continue
		}
		r := configRow{group: inOwnPackages, name: it.Package.Key, path: []string{installTable, it.Package.Key}, table: true, mark: packAdd, value: it.Package.Via, found: true}
		if i := slices.IndexFunc(rows, func(o configRow) bool { return slices.Equal(o.path, r.path) }); i >= 0 {
			if r.mark = rowChanged; rows[i].found {
				r.mark = rows[i].mark
			}
			rows[i] = r
			continue
		}
		rows = append(rows, r)
	}
	return rows
}

// packageCommands gives the commands of the CLI for the edits <edits>, two or more, of
// the own package at <path>. core examines and completes the file after each command,
// but Apply does so only after the last edit. So the commands run on a copy of
// macos.toml first: one command for each edit in the order of the list, then in the
// other order, then one command with the whole table. The first of them that gives the
// entry of Apply is the result. With none, no command can make the edits, and there is no
// line.
func (m *Model) packageCommands(path []string, edits []core.ConfigEdit) []string {
	want, err := core.StateOf(m.state, core.List{Config: edits})
	if err != nil {
		return nil
	}
	keys, err := want.ConfigKeys(core.MacValues)
	if err != nil {
		return nil
	}
	entry, _ := valueAt(keys, path)
	back := slices.Clone(edits)
	slices.Reverse(back)
	tries := [][]core.ConfigEdit{edits, back}
	if _, ok := entry.(*source.Obj); ok {
		tries = append(tries, []core.ConfigEdit{{File: core.MacValues, Path: path, Value: plainValue(entry)}})
	}
	for _, try := range tries {
		cmds := m.commandsOf(try)
		if len(cmds) != len(try) {
			continue // The command cannot read a value.
		}
		text, ok := m.runEdits(try)
		// A command with the whole table can lose the comments of the entry.
		if ok && sameEntry(text, want.Cur, path) && bytes.Count(text, []byte("#")) == bytes.Count(want.Cur, []byte("#")) {
			return cmds
		}
	}
	return nil
}

// runEdits runs the command of each edit of <edits> on a copy of macos.toml, with a
// table for each tool that the change list adds. It gives the text of the copy, and false
// when core refuses a command.
func (m *Model) runEdits(edits []core.ConfigEdit) ([]byte, bool) {
	text, idx := m.state.Cur, m.state.Sel.Idx
	for _, t := range idx.Names {
		if m.selected(t) && !m.state.Selected(t) {
			next, ok := tomledit.EnsureTable(text, []string{"tools", t})
			if !ok {
				return nil, false
			}
			text = next
		}
	}
	dir, err := os.MkdirTemp("", "bootstrap-config.")
	if err != nil {
		return nil, false
	}
	defer func() { _ = os.RemoveAll(dir) }()
	sd := m.opt.Side
	sd.Values = filepath.Join(dir, filepath.Base(sd.Values))
	if os.WriteFile(sd.Values, text, 0o600) != nil {
		return nil, false
	}
	open := func() (*source.Index, error) { return idx, nil }
	for _, e := range edits {
		k := core.ConfigKey{File: e.File, Path: e.Path, Text: e.Key()}
		if e.Unset {
			_, err = core.UnsetConfig(sd, k, open)
		} else if v, ok := m.state.CommandText(e); ok {
			_, err = core.SetConfig(sd, k, v, open)
		} else {
			return nil, false
		}
		if err != nil {
			return nil, false
		}
	}
	text, err = os.ReadFile(sd.Values)
	return text, err == nil
}

// sameEntry tells if the TOML texts <a> and <b> have the same value at <path>, with the
// same types. It reads the texts itself, because the readers of core give a date as a
// text, and source.Equal does not keep 1 and 1.0 apart.
func sameEntry(a, b []byte, path []string) bool {
	var vals [2]any
	for i, text := range [][]byte{a, b} {
		var top map[string]any
		if _, err := toml.Decode(string(text), &top); err != nil {
			return false
		}
		var v any = top
		for _, k := range path {
			t, _ := v.(map[string]any)
			v = t[k]
		}
		vals[i] = typedValue(v)
	}
	return reflect.DeepEqual(vals[0], vals[1])
}

// notNumber is nan in a typedValue, because nan is not equal to nan.
type notNumber struct{}

// typedValue gives the decoded TOML value <v> for reflect.DeepEqual: a list of tables has
// one type, for [[a]] and for a = [ {} ].
func typedValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = typedValue(e)
		}
		return out
	case []map[string]any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = typedValue(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = typedValue(e)
		}
		return out
	case float64:
		if math.IsNaN(x) {
			return notNumber{}
		}
	}
	return v
}

// pkgOnConfig tells if the tab Config has an edit of the own package <p> (D15).
func (m *Model) pkgOnConfig(p core.Package) bool {
	return len(m.editsAt(core.MacValues, []string{installTable, p.Key})) > 0
}
