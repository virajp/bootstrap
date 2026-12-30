package tui

import (
	"slices"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/schema"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The other keys of the form of e (D27): each key of the table of a tool that is
// not a question and not a pick. An Accept makes one edit of List.Config for each
// changed key, and core examines the list with it (D21).

// The keys that the engine gives to each tool (schema.ToolKey).
const (
	envKey      = "env"
	filesKey    = "files"
	projectsKey = "projects"
)

// toolLink is the link of the project <project> in the projects of <tool>.
type toolLink struct{ tool, project string }

// toolKey is a key of the table of a tool: its path in the table, its type, its
// value and its default.
type toolKey struct {
	path        []string
	typ         fieldType
	val, def    any
	has, hasDef bool
}

// valueAt gives the value at <path> of <o>.
func valueAt(o *source.Obj, path []string) (any, bool) {
	var cur any = o
	for _, k := range path {
		t, ok := cur.(*source.Obj)
		if !ok || t == nil {
			return nil, false
		}
		if cur, ok = t.Lookup(k); !ok {
			return nil, false
		}
	}
	return cur, true
}

// fileTable gives the table of the tool <t> in the values file after the items of
// the change list, with no edit of a key and no link: the old values of its edits
// (D29).
func (m *Model) fileTable(t string) *source.Obj {
	tools := m.effect().Tools
	if tools == nil {
		// The list has no effect yet, so the tables are the ones of the file.
		tools, _ = m.state.Raw.Get("tools").(*source.Obj)
	}
	return tableOf(tools, t)
}

// tableOf gives the table of the tool <t> of <tools>, or an empty one.
func tableOf(tools *source.Obj, t string) *source.Obj {
	if v, _ := valueAt(tools, []string{t}); v != nil {
		if o, ok := v.(*source.Obj); ok {
			return o
		}
	}
	return source.NewObj()
}

// keyName gives the key at <path> of a table as config writes it.
func keyName(path []string) string {
	e := core.ConfigEdit{File: core.ToolValues, Path: append([]string{"tools"}, path...)}
	return strings.TrimPrefix(e.Key(), "tools.")
}

// toolKeys gives the other keys of the tool <t>, in the order of the form: env,
// files and projects (on the Mac only files), the keys of tableKeys that are not a
// question and not a pick, and each key of an edit of the list that is none of them.
func (m *Model) toolKeys(t string) []toolKey {
	mf, tab := m.manifest(t), m.fileTable(t)
	engine := []string{envKey, filesKey, projectsKey}
	if m.opt.Side.Mac {
		engine = []string{filesKey}
	}
	var out []toolKey
	for _, k := range engine {
		path := []string{k}
		switch k {
		case envKey:
			o, _ := values.EngineOrigin(mf, nil, path)
			def, _ := o.Value.([]any)
			out = append(out, newToolKey(tab, path, fieldType{kind: listKind}, def, len(def) > 0))
		case filesKey:
			out = append(out, newToolKey(tab, path, fieldType{kind: jsonKind}, nil, false))
		case projectsKey:
			var names []string
			for _, p := range projects.Listed(m.after().Raw) {
				names = append(names, p.Name)
			}
			out = append(out, newToolKey(tab, path, fieldType{kind: listKind, choices: names}, nil, false))
		}
	}
	// The questions and the picks have their own field, or no field.
	skip := pickPaths(mf)
	for _, q := range questions.Of(m.state.Sel.Idx, []string{t}) {
		skip = append(skip, []string{q.Key})
	}
	for _, k := range engine {
		skip = append(skip, []string{k})
	}
	out = append(out, m.tableKeys(t, tab, skip)...)
	for _, e := range m.keyEdits(t) {
		path := e.Path[2:]
		if !hasPath(out, path) {
			out = append(out, toolKey{path: path, typ: typeOf(source.FromMap(e.Value))})
		}
	}
	return out
}

// note gives the dim line of the field of the key: its type and its default.
func (k toolKey) note() string {
	if k.hasDef {
		return k.typ.label() + " · default " + k.typ.text(k.def)
	}
	return k.typ.label()
}

// newToolKey gives the key <path> of the table <tab>, with its type and its default.
func newToolKey(tab *source.Obj, path []string, typ fieldType, def any, hasDef bool) toolKey {
	k := toolKey{path: path, typ: typ, def: def, hasDef: hasDef}
	if k.val, k.has = valueAt(tab, path); k.has && typeOf(k.val).kind != typ.kind {
		k.typ = fieldType{kind: jsonKind} // It is not of the type of its key.
	}
	return k
}

// hasPath tells if <keys> has the key <path>.
func hasPath(keys []toolKey, path []string) bool {
	return slices.ContainsFunc(keys, func(k toolKey) bool { return slices.Equal(k.path, path) })
}

// pickPaths gives the paths of the { from } choices of the tool <mf>.
func pickPaths(mf *source.Manifest) [][]string {
	var out [][]string
	for k := range source.ChoicesFrom(mf.Raw) {
		out = append(out, strings.Split(k, "."))
	}
	slices.SortFunc(out, slices.Compare)
	return out
}

// tableKeys gives the keys of the table <tab> of the tool <t>, without the paths
// <skip>: each leaf of [defaults], then each key of the table that no default has
// and that the schema permits.
func (m *Model) tableKeys(t string, tab *source.Obj, skip [][]string) []toolKey {
	mf := m.manifest(t)
	choices := source.Choices(mf.Raw)
	skipped := func(path []string) bool {
		return slices.ContainsFunc(skip, func(s []string) bool { return slices.Equal(s, path) })
	}
	above := func(path []string) bool {
		return slices.ContainsFunc(skip, func(s []string) bool { return len(s) > len(path) && slices.Equal(s[:len(path)], path) })
	}
	var out []toolKey
	leaf := func(path []string, def any, hasDef bool) {
		from := def
		if !hasDef {
			from, _ = valueAt(tab, path)
		}
		typ := typeOf(from)
		if c := choices[strings.Join(path, ".")]; typ.kind == textKind || typ.kind == listKind {
			typ.choices = c
		}
		out = append(out, newToolKey(tab, path, typ, def, hasDef))
	}
	var walk func(at []string, defs, vals *source.Obj)
	walk = func(at []string, defs, vals *source.Obj) {
		for _, k := range defs.Keys() {
			path := append(slices.Clone(at), k)
			if skipped(path) {
				continue
			}
			v, has := vals.Lookup(k)
			d, isTable := defs.Get(k).(*source.Obj)
			below, valTable := v.(*source.Obj)
			if isTable && (d.Len() > 0 || above(path)) && (!has || valTable) {
				if below == nil {
					below = source.NewObj()
				}
				walk(path, d, below)
				continue
			}
			leaf(path, defs.Get(k), true)
		}
		for _, k := range vals.Keys() {
			path := append(slices.Clone(at), k)
			if defs.Has(k) || skipped(path) || len(at) == 0 && !schema.ToolKey(m.state.Sel.Idx, t, k) {
				continue
			}
			if below, ok := vals.Get(k).(*source.Obj); ok && above(path) {
				walk(path, source.NewObj(), below)
				continue
			}
			leaf(path, nil, false)
		}
	}
	defs, _ := mf.Raw.Get("defaults").(*source.Obj)
	if defs == nil {
		defs = source.NewObj()
	}
	walk(nil, defs, tab)
	return out
}

// addKeys adds the fields of the other keys of the tool <t> to its form <f>. A
// field starts with the value after the change list.
func (m *Model) addKeys(f *form, t string) {
	head, tab := "Other keys", m.fileTable(t)
	refused := false
	if len(m.list.Config)+len(m.list.Links) > 0 {
		// A new detection can keep an edit that core refuses (settleDetected).
		tools, err := core.ToolTables(m.opt.Side, m.list)
		refused = err != nil
		if tools != nil {
			tab = tableOf(tools, t)
		}
	}
	for _, k := range m.toolKeys(t) {
		kf := keyField{typ: k.typ, head: head, notes: []string{k.note()}, set: func(m *Model, v any, there bool) { m.setKey(t, k.path, v, there) }}
		head = ""
		if o := m.overrideNote(t, k.path); o != "" {
			kf.notes = append(kf.notes, o)
		}
		v, has := valueAt(tab, k.path)
		if slices.Equal(k.path, []string{projectsKey}) && len(m.linksOf(t)) > 0 {
			kf.set = func(m *Model, v any, there bool) { m.setProjects(t, v, there) }
		} else if e := m.keyEdit(t, k.path); refused && e >= 0 {
			// The tables can end before this edit.
			v, has = source.FromMap(m.list.Config[e].Value), !m.list.Config[e].Unset
		}
		if has {
			// Another edit can give the key a value of another type.
			if typeOf(v).kind != kf.typ.kind {
				kf.typ = fieldType{kind: jsonKind}
			}
			kf.start = kf.typ.text(v)
		}
		f.addKey(keyName(k.path), kf)
	}
}

// overrideNote tells that the overrides set the key <path> of the tool <t>, so
// that an edit has no effect, or "" (D16). An override table can set a part of the
// key only. The engine reads its own keys from the values file alone.
func (m *Model) overrideNote(t string, path []string) string {
	if slices.Contains(values.EngineKeys, path[0]) || m.state.Sel.Over == nil {
		return ""
	}
	sd := m.opt.Side
	file := "[overrides] of " + sd.Show(sd.EditFile())
	if sd.Mac {
		file = sd.Show(values.OverridesPath(sd.Values))
	}
	cur := m.state.Sel.Over.Get(t)
	for _, k := range path {
		o, ok := cur.(*source.Obj)
		if !ok {
			break
		}
		if cur = o.Get(k); cur == nil {
			return ""
		}
	}
	o, isTable := cur.(*source.Obj)
	switch {
	case cur == nil, isTable && o.Len() == 0:
		return ""
	case isTable:
		return file + " sets a part of this key, so an edit of that part has no effect"
	}
	return file + " sets this key, so an edit has no effect"
}

// The edits of the keys of a tool on the change list.

// keyEdits gives the edits of the keys of the tool <t>.
func (m *Model) keyEdits(t string) []core.ConfigEdit {
	return slices.DeleteFunc(slices.Clone(m.list.Config), func(e core.ConfigEdit) bool { return e.File != core.ToolValues || e.Path[1] != t })
}

// keyEdit gives the index of the edit of the key <path> of the tool <t>, or -1.
func (m *Model) keyEdit(t string, path []string) int {
	return slices.IndexFunc(m.list.Config, func(e core.ConfigEdit) bool {
		return e.File == core.ToolValues && e.Path[1] == t && slices.Equal(e.Path[2:], path)
	})
}

// setKey puts the value <v> of the key <path> of the tool <t> on the change list,
// or with <there> false its removal, in the place of the edit before. An edit that
// gives the value of the file again is not on the list (D29).
func (m *Model) setKey(t string, path []string, v any, there bool) {
	e := core.ConfigEdit{File: core.ToolValues, Path: append([]string{"tools", t}, path...), Value: v, Unset: !there}
	config := slices.Clone(m.list.Config)
	if i := m.keyEdit(t, path); i >= 0 {
		config[i] = e
	} else {
		config = append(config, e)
	}
	m.list.Config = config
	m.pruneKeys()
}

// pruneKeys takes each edit of a key of a tool off the list whose tool is not
// selected after the items, or that changes nothing.
func (m *Model) pruneKeys() {
	m.list.Config = slices.DeleteFunc(slices.Clone(m.list.Config), func(e core.ConfigEdit) bool {
		if e.File != core.ToolValues {
			return false
		}
		old, has := valueAt(m.fileTable(e.Path[1]), e.Path[2:])
		return !m.selected(e.Path[1]) || e.Unset && !has || !e.Unset && has && source.Equal(old, source.FromMap(e.Value))
	})
}

// linksOf gives the projects of the accepted links of the tool <t>.
func (m *Model) linksOf(t string) []string {
	for _, l := range m.list.Links {
		if l.Tool == t {
			return l.Projects
		}
	}
	return nil
}

// setProjects is setKey for the projects of the tool <t>, which has accepted links:
// a link that <v> does not have leaves the list. A link that stays is in the edit
// only when it is not at the end of <v>, so it still leaves with its project.
func (m *Model) setProjects(t string, v any, there bool) {
	path := []string{projectsKey}
	l, _ := v.([]any)
	old, has := valueAt(m.fileTable(t), path)
	inFile, _ := old.([]any)
	var keep []string
	for _, p := range m.linksOf(t) {
		switch {
		case !slices.Contains(l, any(p)):
			m.unlinked = append(m.unlinked, toolLink{t, p})
		case !slices.Contains(inFile, any(p)):
			keep = append(keep, p)
		}
	}
	// core adds the links to the edited list.
	if n := len(l) - len(keep); len(keep) > 0 && n >= 0 {
		same := func(a any, b string) bool { return a == any(b) }
		if slices.EqualFunc(l[n:], keep, same) && !slices.ContainsFunc(keep, func(p string) bool { return slices.Contains(l[:n], any(p)) }) {
			v, there = l[:n], has || n > 0
		}
	}
	m.setKey(t, path, v, there)
}

// The edits in the review and in the bottom pane.

// keyLines gives the lines of the section Tools for each tool with an edit of a
// key that no line of <items> shows.
func (m *Model) keyLines(items []itemLines) []line {
	var out []line
	var done []string
	for _, e := range m.list.Config {
		if e.File != core.ToolValues || slices.Contains(done, e.Path[1]) {
			continue
		}
		t := e.Path[1]
		done = append(done, t)
		if !slices.ContainsFunc(items, func(it itemLines) bool { return slices.Contains(it.named, t) }) {
			out = append(out, changeLine("~", stLock, t, ""))
			out = append(out, m.keyEditLines(t)...)
		}
	}
	return out
}

// keyEditLines gives a line for each edit of a key of the tool <t>: the old value
// and the new one.
func (m *Model) keyEditLines(t string) []line {
	var out []line
	tab := m.fileTable(t)
	for _, e := range m.keyEdits(t) {
		old, now := "not set", "not set"
		if v, ok := valueAt(tab, e.Path[2:]); ok {
			old = valueText(v)
		}
		if !e.Unset {
			now = valueText(source.FromMap(e.Value))
		}
		out = append(out, line{styled("     "+keyName(e.Path[2:])+": "+old, stDim), styled(" → ", stDim), text(now)})
	}
	return out
}

// keyCommands gives the command of the CLI for each edit of a key of the tool
// <t>. The Mac has none, because no command does it (D27, D3), and so has a value
// that the command cannot read.
func (m *Model) keyCommands(t string) []string {
	if m.opt.Side.Mac {
		return nil
	}
	return m.commandsOf(m.keyEdits(t))
}

// commandsOf gives the command of the CLI for each edit of <edits>, without a set
// whose value the command cannot read. The word -- comes before a value that starts
// with -, because the command line reads such a value as a flag.
func (m *Model) commandsOf(edits []core.ConfigEdit) []string {
	var out []string
	for _, e := range edits {
		if e.Unset {
			out = append(out, core.CmdName(false, "config unset")+" "+shellWord(e.Key()))
			continue
		}
		if v, ok := m.state.CommandText(e); ok {
			end := " "
			if strings.HasPrefix(v, "-") {
				end = " -- "
			}
			out = append(out, core.CmdName(false, "config set")+" "+shellWord(e.Key())+end+shellWord(v))
		}
	}
	return out
}

// shellQuotes takes each quote and each backslash of a word out of its single quotes:
// fish reads a backslash before a quote as an escape inside single quotes too.
var shellQuotes = strings.NewReplacer("'", `'\''`, `\`, `'\\'`)

// shellWord gives <s> as one word that sh, bash, zsh and fish read the same way.
func shellWord(s string) string {
	plain := func(r rune) bool {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_./:@+,", r)
	}
	if s != "" && strings.IndexFunc(s, func(r rune) bool { return !plain(r) }) < 0 {
		return s
	}
	return "'" + shellQuotes.Replace(s) + "'"
}

// shellWords gives each name of <l> as one word of a shell.
func shellWords(l []string) string {
	out := make([]string, len(l))
	for i, s := range l {
		out[i] = shellWord(s)
	}
	return strings.Join(out, " ")
}
