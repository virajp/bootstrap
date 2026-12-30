package tui

// The tab Config: on the repo side, the values of repo.toml, releases.toml and
// packs.toml, and on the Mac, the ones of macos.toml that are not of a tool. The left
// pane has the groups, the right pane the rows of the group, and the bottom pane the
// fields of the row. e edits a row, n adds one and d removes one: each makes edits of
// List.Config, and core examines the list with them (D21). On the repo side, the keys,
// their types and their choices come from the schema. The own packs are in
// config_packs.go, and the rows of the Mac in config_mac.go.

import (
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/schema"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The ids of the groups of the tab Config, in their order. An id does not tell the place
// of its group (sideGroups).
const (
	inRepository = iota
	inBranches
	inMembers
	inProjectTables
	inReleaseTasks
	inReleaseLevels
	inOwnPacks
	inConfigRepo
	inOwnPackages
)

// configGroup is a group of the tab Config.
type configGroup struct {
	title string
	file  core.ConfigFile
	// base is the table of the file that has one table for each row, or "".
	base string
	// names are the labels of the names of a row, which n asks first.
	names []string
	// noNew is why n is refused, or "".
	noNew string
}

// configGroups are the groups by their ids.
var configGroups = []configGroup{
	inRepository:    {title: "Repository", file: core.RepoValues, noNew: "Edit a row with e"},
	inBranches:      {title: "Branches", file: core.RepoValues, base: "branches", names: []string{"name"}, noNew: "Add the branch to " + coreBranches + " of Repository"},
	inMembers:       {title: "Members", file: core.RepoValues, base: "members", names: []string{"name"}},
	inProjectTables: {title: "Projects", file: core.RepoValues, base: projectsKey, names: []string{"name"}},
	inReleaseTasks:  {title: "Release tasks", file: core.RepoValues, base: "release", names: []string{"project", "kind"}},
	inReleaseLevels: {title: "Release levels", file: core.ReleaseLevels, names: []string{"name"}},
	inOwnPacks:      {title: "Own packs", file: core.OwnPacks, names: []string{"name"}},
	inConfigRepo:    {title: "Config repo", file: core.MacValues, noNew: "Edit the row with e"},
	inOwnPackages:   {title: ownTitle, file: core.MacValues, base: installTable, names: []string{"key"}},
}

// sideGroups gives the ids of the groups of a side in their order.
func sideGroups(mac bool) []int {
	if mac {
		return []int{inConfigRepo, inOwnPackages}
	}
	return []int{inRepository, inBranches, inMembers, inProjectTables, inReleaseTasks, inReleaseLevels, inOwnPacks}
}

// curGroup gives the id of the group under the cursor of the left pane.
func (m *Model) curGroup() int {
	return sideGroups(m.opt.Side.Mac)[m.tabs[configTab].left.cursor]
}

const (
	coreBranches = "core_branches"
	homeTable    = "home" // The one table of repo.toml that is one row of Repository.
)

// The keys of each file that the engine writes: the tab does not show them (D15). A
// key of releases.toml is the name of a project, so only its format is one.
var hiddenKeys = map[core.ConfigFile][]string{
	core.RepoValues:    {"format", "bootstrap_commit", "migrations"},
	core.ReleaseLevels: {"format"},
}

// packsField is the field of a project that only the tab Packs changes.
const packsField = "packs"

// configField is a key of a row: its name in the row and its path in the file.
type configField struct {
	name string
	path []string
	key  *schema.Key // The key of the schema, or nil for a key of macos.toml.
	mac  keyField    // With no key, the type, the notes and must of the field.
	// shown tells that the bottom pane shows the key, and the form does not.
	shown bool
}

// configRow is a row of the right pane.
type configRow struct {
	group  int
	name   string
	path   []string // The path of its key or of its table.
	table  bool
	fields []configField
	mark   string // [+], [~], [-], [!] or "".
	value  string // Its value or a summary.
	valSt  lipgloss.Style
	found  bool   // It is an accepted project or an accepted package of the detection.
	bad    string // The problem of the file or of the own pack, or "".
	member string // The key of a member of an own pack, or "".
	last   bool   // The last member of its pack.
}

// The marks of a row, besides packAdd and packRemove.
const (
	rowChanged = "[~]"
	rowBad     = "[!]"
)

// configNameW is the width of the name of a row at the smallest screen.
const configNameW = 24

func (r configRow) render(w int, _ bool, tick int) line {
	st := stPlain
	switch r.mark {
	case packAdd:
		st = stAdd
	case packRemove, rowBad:
		st = stRemove
	case rowChanged:
		st = stLock
	}
	name, glyphs := r.name, ""
	if r.member != "" {
		name, glyphs = r.member, "├─ "
		if r.last {
			glyphs = "└─ "
		}
	}
	n := scaled(configNameW, w)
	return line{
		text(" "), styled(fit(r.mark, 3), st), text(" "), styled(glyphs, stDim), text(cell(name, n-len([]rune(glyphs)), tick) + " "),
		styled(fit(r.value, max(w-n-7, 1)), r.valSt), text(" "),
	}
}

// The values of the files.

// fileCache holds the keys and the problems of the values files of <state>.
type fileCache struct {
	state *core.State
	keys  map[core.ConfigFile]*source.Obj
	errs  map[core.ConfigFile]error
}

// fileKeys gives the keys of the values file <f> with no edit. With a problem, the
// keys are empty.
func (m *Model) fileKeys(f core.ConfigFile) (*source.Obj, error) { return m.cfg.of(m.state, f) }

// of gives the keys of the values file <f> of <st>, and its problem.
func (c *fileCache) of(st *core.State, f core.ConfigFile) (*source.Obj, error) {
	if c.state != st {
		*c = fileCache{state: st, keys: map[core.ConfigFile]*source.Obj{}, errs: map[core.ConfigFile]error{}}
	}
	if c.keys[f] == nil {
		keys, err := st.ConfigKeys(f)
		if err != nil {
			keys = source.NewObj()
		}
		c.keys[f], c.errs[f] = keys, err
	}
	return c.keys[f], c.errs[f]
}

// oldAt gives the value at <path> of the file <f>.
func (m *Model) oldAt(f core.ConfigFile, path []string) (any, bool) {
	keys, _ := m.fileKeys(f)
	return valueAt(keys, path)
}

// nowAt gives the value at <path> of the file <f>, or the one of the last edit of the
// list of this path or of a table above it. It reads the list also when core refuses
// it, so the user always sees each edit. On the Mac, core can add a value to the edits,
// so the value comes from core when it accepts the list.
func (m *Model) nowAt(f core.ConfigFile, path []string) (any, bool) {
	if keys := m.coreKeys(f); keys != nil {
		return valueAt(keys, path)
	}
	v, has := m.oldAt(f, path)
	for _, e := range m.list.Config {
		if e.File != f || !under(path, e.Path) {
			continue
		}
		if v, has = nil, false; e.Unset {
			continue
		}
		if len(path) == len(e.Path) {
			v, has = source.FromMap(e.Value), true
		} else if o, ok := source.FromMap(e.Value).(*source.Obj); ok {
			v, has = valueAt(o, path[len(e.Path):])
		}
	}
	return v, has
}

// under tells if <path> is <top> or below it.
func under(path, top []string) bool {
	return len(path) >= len(top) && slices.Equal(path[:len(top)], top)
}

// The edits of the list.

// editsAt gives the edits of the file <f> at <path> and below it.
func (m *Model) editsAt(f core.ConfigFile, path []string) []core.ConfigEdit {
	return slices.DeleteFunc(slices.Clone(m.list.Config), func(e core.ConfigEdit) bool { return e.File != f || !under(e.Path, path) })
}

// putEdits puts the edits <es> in the place of the edits of editsAt.
func (m *Model) putEdits(f core.ConfigFile, path []string, es ...core.ConfigEdit) {
	var out []core.ConfigEdit
	done := false
	for _, e := range m.list.Config {
		if e.File != f || !under(e.Path, path) {
			out = append(out, e)
			continue
		}
		if !done {
			out, done = append(out, es...), true
		}
	}
	if !done {
		out = append(out, es...)
	}
	m.list.Config = out
}

// setValue puts the value <v> of the key <path> of the file <f> on the change list, or
// with <there> false its removal. The value of the file is no edit (D29). config set
// never makes a release level lower, so a lower one comes after an unset (D14).
func (m *Model) setValue(f core.ConfigFile, path []string, v any, there bool) {
	old, has := m.oldAt(f, path)
	set, unset := core.ConfigEdit{File: f, Path: path, Value: v}, core.ConfigEdit{File: f, Path: path, Unset: true}
	switch {
	case there && has && source.Equal(old, source.FromMap(v)), !there && !has:
		m.putEdits(f, path)
	case !there:
		m.putEdits(f, path, unset)
	case has && f == core.ReleaseLevels && levelRank(v) < levelRank(old):
		m.putEdits(f, path, unset, set)
	default:
		m.putEdits(f, path, set)
	}
}

func levelRank(v any) int {
	s, _ := v.(string)
	return core.LevelRank(s)
}

// setField puts the value <v> of the field <fd> of the row <r> on the change list. A
// table that the file does not have is one edit. In Repository and Branches, a table
// with no key left is no edit: its row stays.
func (m *Model) setField(r configRow, fd configField, v any, there bool) {
	file := configGroups[r.group].file
	at := slices.IndexFunc(m.list.Config, func(e core.ConfigEdit) bool {
		return e.File == file && slices.Equal(e.Path, r.path) && !e.Unset
	})
	if _, has := m.oldAt(file, r.path); !r.table || has && at < 0 {
		m.setValue(file, fd.path, v, there)
		return
	}
	vals := map[string]any{}
	if at >= 0 {
		old, _ := m.list.Config[at].Value.(map[string]any)
		maps.Copy(vals, old)
	}
	if delete(vals, fd.name); there {
		vals[fd.name] = v
	}
	if len(vals) == 0 && configGroups[r.group].noNew != "" {
		m.putEdits(file, r.path)
		return
	}
	m.putEdits(file, r.path, core.ConfigEdit{File: file, Path: r.path, Value: vals})
}

// pruneConfig takes each edit that gives the value of the file off the list, after
// the files were read again.
func (m *Model) pruneConfig() {
	for _, e := range slices.Clone(m.list.Config) {
		if e.File == core.ToolValues {
			continue
		}
		old, has := m.oldAt(e.File, e.Path)
		now, there := m.nowAt(e.File, e.Path)
		if has == there && (!has || source.Equal(old, now)) {
			m.putEdits(e.File, e.Path)
		}
	}
}

// tryConfig is tryEdit for a change of the edits of the tab Config. The user can take
// a bad edit off also when core still refuses the rest of the list: the bottom pane
// then shows the problem.
func (m *Model) tryConfig(change func()) error {
	err := m.tryEdit(change)
	if err != nil && m.takeOff(change) {
		m.say(err.Error())
		return nil
	}
	if err == nil && m.opt.Side.Mac {
		// The value that core adds can be the one of the file.
		m.pruneConfig()
	}
	return err
}

// The rows.

// groupFields gives the fields of a row of the group <g>: the keys of the schema below
// the table of the row. <path> is the path of the table.
func groupFields(g configGroup, path []string) []configField {
	var out []configField
	prefix := g.base + strings.Repeat(".*", len(path)-1) + "."
	for i := range schema.Repo {
		if n, ok := strings.CutPrefix(schema.Repo[i].Path, prefix); ok && !strings.Contains(n, "*") {
			out = append(out, configField{
				name: n, path: append(slices.Clone(path), strings.Split(n, ".")...), key: &schema.Repo[i],
				shown: g.base == projectsKey && n == packsField,
			})
		}
	}
	return out
}

// repositoryRows gives the rows of the group Repository with no value: each key of the
// schema that is in no table with names, and one row for the table home.
func repositoryRows() []configRow {
	var out []configRow
	for i := range schema.Repo {
		k := &schema.Repo[i]
		segs := strings.Split(k.Path, ".")
		switch {
		case slices.Contains(hiddenKeys[core.RepoValues], segs[0]), slices.Contains(segs, "*"):
		case k.Path == homeTable:
			out = append(out, configRow{name: homeTable, path: segs, table: true, fields: groupFields(configGroup{base: homeTable}, segs)})
		case k.Type == schema.Table, segs[0] == homeTable:
		default:
			out = append(out, configRow{name: k.Path, path: segs, fields: []configField{{name: k.Path, path: segs, key: k}}})
		}
	}
	return out
}

// tablePaths gives the paths of the tables of the group <g>: the ones of the file in
// the order of their names, then the new ones of the list.
func (m *Model) tablePaths(g configGroup) [][]string {
	var out [][]string
	add := func(p []string) {
		if !slices.ContainsFunc(out, func(o []string) bool { return slices.Equal(o, p) }) {
			out = append(out, slices.Clone(p))
		}
	}
	keys, _ := m.fileKeys(g.file)
	var walk func(at []string)
	walk = func(at []string) {
		if len(at) == len(g.names)+1 {
			add(at)
			return
		}
		v, _ := valueAt(keys, at)
		if o, ok := v.(*source.Obj); ok {
			for _, k := range o.Keys() {
				walk(append(slices.Clone(at), k))
			}
		}
	}
	walk([]string{g.base})
	for _, e := range m.list.Config {
		if e.File == g.file && e.Path[0] == g.base && len(e.Path) > len(g.names) {
			add(e.Path[:len(g.names)+1])
		}
	}
	return out
}

// configRows gives the rows of the group <i>.
func (m *Model) configRows(i int) []configRow {
	g := configGroups[i]
	var rows []configRow
	switch i {
	case inOwnPacks:
		return m.packConfigRows()
	case inRepository:
		rows = repositoryRows()
	case inConfigRepo:
		rows = configRepoRows()
	case inReleaseLevels:
		keys, err := m.fileKeys(g.file)
		if err != nil {
			rows = append(rows, badRow(i, g.file, err))
		}
		names := slices.Clone(keys.Keys())
		for _, e := range m.list.Config {
			if e.File == g.file && !slices.Contains(names, e.Path[0]) {
				names = append(names, e.Path[0])
			}
		}
		for _, n := range names {
			if path := []string{n}; !slices.Contains(hiddenKeys[g.file], n) {
				rows = append(rows, configRow{name: n, path: path, fields: []configField{levelField(n)}})
			}
		}
	default:
		paths := m.tablePaths(g)
		if i == inBranches {
			list, _ := m.nowAt(g.file, []string{coreBranches})
			names, _ := list.([]any)
			var all [][]string
			for _, n := range names {
				if s, ok := n.(string); ok {
					all = append(all, []string{g.base, s})
				}
			}
			for _, p := range paths {
				if !slices.ContainsFunc(all, func(o []string) bool { return slices.Equal(o, p) }) {
					all = append(all, p)
				}
			}
			paths = all
		}
		for _, p := range paths {
			fields := groupFields(g, p)
			if i == inOwnPackages {
				fields = m.packageFields(p)
			}
			rows = append(rows, configRow{name: strings.Join(p[1:], "."), path: p, table: true, fields: fields})
		}
	}
	for n := range rows {
		if rows[n].group = i; rows[n].bad == "" {
			m.fillRow(&rows[n])
		}
	}
	if i == inProjectTables {
		for _, p := range m.detProjects() {
			if p.isNew && slices.Contains(m.accepted, p.Project) {
				rows = append(rows, configRow{group: i, name: p.Name, path: []string{g.base, p.Name}, table: true, mark: packAdd, value: m.projectNote(p), found: true})
			}
		}
	}
	if i == inOwnPackages {
		rows = m.acceptedPackages(rows)
	}
	return rows
}

// levelField gives the field of the release level <name>.
func levelField(name string) configField {
	return configField{name: name, path: []string{name}, key: schema.Find(schema.Releases, []string{name})}
}

// badRow gives the row of the file <f> of the group <i> that cannot be read.
func badRow(i int, f core.ConfigFile, err error) configRow {
	return configRow{group: i, name: fileName(f), mark: rowBad, value: err.Error(), bad: err.Error()}
}

// fillRow sets the mark and the value of the row <r>.
func (m *Model) fillRow(r *configRow) {
	g := configGroups[r.group]
	r.mark = m.rowMark(g, r.path)
	var texts []string
	for _, fd := range r.fields {
		v, has := m.nowAt(g.file, fd.path)
		if r.mark == packRemove {
			v, has = m.oldAt(g.file, fd.path)
		}
		if has && !fd.shown {
			texts = append(texts, valueText(v))
		}
	}
	if r.value = strings.Join(texts, " · "); len(texts) == 0 {
		r.value, r.valSt = "not set", stDim
	}
	if r.mark == packRemove {
		r.valSt = stDim
	}
}

// rowMark gives the mark of the row at <path> of the group <g>: "" with no edit.
func (m *Model) rowMark(g configGroup, path []string) string {
	edits := m.editsAt(g.file, path)
	if len(edits) == 0 {
		return ""
	}
	_, has := m.oldAt(g.file, path)
	switch last := edits[len(edits)-1]; {
	case last.Unset && len(last.Path) == len(path):
		return packRemove
	case !has && g.noNew == "":
		return packAdd
	}
	return rowChanged // A row of Repository or Branches is always there.
}

// refreshConfig builds the panes of the tab Config again. The cursors stay where they
// are.
func (m *Model) refreshConfig() {
	if m.state == nil {
		return
	}
	t := m.tabs[configTab]
	var rows []row
	for _, i := range sideGroups(m.opt.Side.Mac) {
		n := 0
		for _, r := range m.configRows(i) {
			if len(r.path) > 0 && r.member == "" {
				n++
			}
		}
		rows = append(rows, catRow{title: configGroups[i].title, count: itoa(n)})
	}
	t.left.rows = rows
	t.left.move(0)
	t.right.title, t.right.rows = configGroups[m.curGroup()].title, nil
	for _, r := range m.configRows(m.curGroup()) {
		t.right.rows = append(t.right.rows, r)
	}
	if len(t.right.rows) == 0 {
		t.right.rows = []row{textRow{" No row", stDim}}
	}
	t.right.move(0)
	t.bottom = append(m.saidLines(), m.configBottom()...)
}

// curConfig gives the row under the cursor of the right pane.
func (m *Model) curConfig() (configRow, bool) {
	r := m.tabs[configTab].right
	if r.cursor < len(r.rows) {
		c, ok := r.rows[r.cursor].(configRow)
		return c, ok
	}
	return configRow{}, false
}

// showRow puts the cursor of the right pane on the row at <path>.
func (m *Model) showRow(path []string) {
	t := m.tabs[configTab]
	for i, r := range t.right.rows {
		if c, ok := r.(configRow); ok && c.member == "" && slices.Equal(c.path, path) {
			t.onRight = true
			t.right.move(i - t.right.cursor)
		}
	}
	m.refreshConfig()
}

// The bottom pane.

// fileName gives the name of the values file <f>.
func fileName(f core.ConfigFile) string {
	switch f {
	case core.ReleaseLevels:
		return values.ReleasesName
	case core.OwnPacks:
		return values.PacksName
	case core.MacValues:
		return "macos.toml"
	}
	return values.RepoName
}

// configBottom gives the lines of the bottom pane: on a group, its file and its keys;
// on a row, its fields, its file, its status and its commands.
func (m *Model) configBottom() []line {
	t := m.tabs[configTab]
	i := m.curGroup()
	if !t.onRight {
		g, dir := configGroups[i], m.opt.Side.Show(m.opt.Side.Values)
		if m.opt.Side.Mac {
			dir = m.home(filepath.Dir(m.opt.Side.Values)) // The values are one file.
		}
		out := []line{{styled(" "+g.title, stHead)}, {text(" The values of " + fileName(g.file) + " in " + showText(dir) + ".")}}
		if g.noNew != "" {
			return append(out, line{styled(" "+g.noNew+".", stDim)})
		}
		return append(out, line{styled(" n adds a row.", stDim)})
	}
	r, ok := m.curConfig()
	if !ok {
		return nil
	}
	name := r.name
	if r.member != "" {
		name += " · " + r.member
	}
	out := []line{{styled(" "+name, stHead)}}
	for _, l := range strings.Split(r.bad, "\n") {
		for _, w := range wrap(l, m.lay.w-5) {
			out = append(out, line{styled(" ! ", stLock), text(w)})
		}
	}
	if len(r.path) == 0 {
		return out
	}
	if r.found {
		return append(out, line{text(" " + r.value)}, line{styled(" The detection found it. Change it on the tab Detected.", stDim)})
	}
	out = append(out, m.fieldLines(r)...)
	out = append(out, pairLines([][2]string{{"File", fileName(configGroups[i].file)}, {"Status", m.rowStatus(r)}})...)
	return append(out, m.sameLines(m.rowCommands(r)...)...)
}

// fieldLines gives a line for each field of the row <r>: its value, with the old one
// before it when an edit changes it.
func (m *Model) fieldLines(r configRow) []line {
	if r.group == inOwnPacks {
		return m.packFieldLines(r)
	}
	var out []line
	file := configGroups[r.group].file
	for _, fd := range r.fields {
		old, was := m.oldAt(file, fd.path)
		now, is := m.nowAt(file, fd.path)
		l := diffLine(fd.name, old, was, now, is)
		if !is && fd.key != nil && fd.key.Default != nil {
			l = append(l, styled(" · default "+valueText(fd.key.Default), stDim))
		}
		out = append(out, l)
	}
	return out
}

// fieldNameW is the width of the name of a field in the bottom pane.
const fieldNameW = 16

// diffLine gives the line of the field <name> in the bottom pane.
func diffLine(name string, old any, was bool, now any, is bool) line {
	l := line{styled(" "+fit(name, max(fieldNameW, len([]rune(name))))+" ", stDim)}
	if was != is || is && !source.Equal(old, now) {
		l = append(l, styled(valueOr(old, was)+" → ", stDim))
	}
	return append(l, text(valueOr(now, is)))
}

// valueOr gives the text of the value <v>, or not set.
func valueOr(v any, has bool) string {
	if !has {
		return "not set"
	}
	return valueText(v)
}

// rowStatus gives the status of the row <r>.
func (m *Model) rowStatus(r configRow) string {
	switch r.mark {
	case packAdd:
		return "will add"
	case rowChanged:
		return "will change"
	case packRemove:
		return "will remove"
	}
	if _, has := m.oldAt(configGroups[r.group].file, r.path); !has {
		return "not set"
	}
	return "in the file"
}

// rowCommands gives the commands of the CLI for the edits of the row <r>. config
// examines the file after each command, so a table with two edits or more, and a new
// table, is one command. An own package of the Mac has its own rule (packageCommands).
func (m *Model) rowCommands(r configRow) []string {
	file := configGroups[r.group].file
	edits := m.editsAt(file, r.path)
	if r.group == inOwnPackages && len(edits) > 1 {
		return m.packageCommands(r.path, edits)
	}
	if r.table && len(edits) > 1 {
		vals := map[string]any{}
		for _, fd := range r.fields {
			if v, has := m.nowAt(file, fd.path); has {
				vals[fd.name] = plainValue(v)
			}
		}
		edits = []core.ConfigEdit{{File: file, Path: r.path, Value: vals}}
	}
	return m.commandsOf(edits)
}

// plainValue gives <v> as a value of a ConfigEdit: a table is a map.
func plainValue(v any) any {
	switch x := v.(type) {
	case *source.Obj:
		out := make(map[string]any, x.Len())
		for _, k := range x.Keys() {
			out[k] = plainValue(x.Get(k))
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = plainValue(e)
		}
		return out
	}
	return v
}

// The keys of the tab.

// configKey handles a key of the tab Config that the main screen does not handle. It
// tells if it handled the key.
func (m *Model) configKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if m.state == nil {
		return nil, false
	}
	k := msg.String()
	switch k {
	case "space":
		return nil, true
	case "n":
		m.newRow()
		return nil, true
	case "e", "d", "m":
	default:
		return nil, false
	}
	r, ok := m.curConfig()
	if !ok || !m.tabs[configTab].onRight {
		return nil, true
	}
	switch {
	case r.found && k != "m":
		m.say("Change it on the tab Detected")
	case r.bad != "" && (k != "d" || len(r.path) == 0):
		m.say(r.bad)
	case r.group == inOwnPacks:
		m.packKey(r, k)
	case k == "e":
		m.editRow(r)
	case k == "d":
		m.removeRow(r)
	}
	return nil, true
}

// afterConfigKey follows a key of the main screen on the tab Config: a move in the
// left pane shows the rows of the new group from the top.
func (m *Model) afterConfigKey(msg tea.KeyPressMsg) {
	t := m.tabs[configTab]
	switch {
	case key.Matches(msg, m.keys.Move):
		if !t.onRight {
			t.right.cursor, t.right.top = 0, 0
		}
	case key.Matches(msg, m.keys.Pane):
	default:
		return
	}
	t.bottomTop = 0
	m.refreshConfig()
}

// fieldOf gives the field of the form for the key <fd> of the group <group>, with the
// value <v> at the start.
func (m *Model) fieldOf(group int, fd configField, v any, has bool) keyField {
	if fd.key == nil {
		k := fd.mac
		if has {
			k.start = k.typ.text(v)
		}
		return k
	}
	typ := fieldType{kind: textKind, choices: fd.key.Enum}
	switch fd.key.Type {
	case schema.Integer:
		typ = fieldType{kind: numberKind}
	case schema.StringList:
		typ = fieldType{kind: listKind}
	case schema.Table:
		typ = fieldType{kind: jsonKind}
	}
	k := keyField{}
	if group == inReleaseLevels {
		k.only = true
		file := configGroups[group].file
		old, inFile := m.oldAt(file, fd.path)
		// With an unset on the list, config set takes each level.
		if inFile && levelRank(old) > 0 && !slices.ContainsFunc(m.editsAt(file, fd.path), func(e core.ConfigEdit) bool { return e.Unset }) {
			typ.choices = slices.DeleteFunc(slices.Clone(typ.choices), func(l string) bool { return core.LevelRank(l) < levelRank(old) })
			k.notes = []string{"For a lower level, remove the level first with d."}
		}
	}
	k.typ = typ
	k.notes = append([]string{toolKey{typ: typ, def: fd.key.Default, hasDef: fd.key.Default != nil}.note()}, k.notes...)
	if has {
		k.start = typ.text(v)
	}
	return k
}

// editRow opens the form of the row <r> (e). A removed row starts with the values of
// the file, and an Accept takes the removal back.
func (m *Model) editRow(r configRow) {
	file, removed := configGroups[r.group].file, r.mark == packRemove
	f := &form{title: "The values of " + r.name}
	for _, fd := range r.fields {
		if fd.shown {
			continue
		}
		v, has := m.nowAt(file, fd.path)
		if removed {
			v, has = m.oldAt(file, fd.path)
		}
		k := m.fieldOf(r.group, fd, v, has)
		k.set = func(m *Model, v any, there bool) { m.setField(r, fd, v, there) }
		f.addKey(fd.name, k)
	}
	m.showConfigForm(f, removed, func() { m.putEdits(file, r.path) })
}

// showConfigForm shows the form <f>, whose Accept puts its changed keys on the change
// list. <back> takes the removal of a row with <removed> off the list first.
func (m *Model) showConfigForm(f *form, removed bool, back func()) {
	f.accept = func(m *Model) error {
		if !removed && !f.keysChanged() {
			return nil
		}
		return m.tryConfig(func() {
			if removed {
				back()
			}
			f.setKeys(m)
		})
	}
	f.done = func(m *Model, _ []core.Answer) tea.Cmd {
		m.refreshAll()
		return nil
	}
	f.cancel = func(*Model) tea.Cmd { return nil }
	m.showForm(f)
}

// newRow opens the form of a new row of the group under the cursor (n): its names, then
// its fields.
func (m *Model) newRow() {
	i := m.curGroup()
	g := configGroups[i]
	if _, err := m.fileKeys(g.file); err != nil {
		m.say(err.Error())
		return
	}
	switch {
	case g.noNew != "":
		m.say(g.noNew)
		return
	case i == inOwnPacks:
		m.newPack()
		return
	}
	names, vals := make([]string, len(g.names)), map[string]any{}
	f := &form{title: "New row · " + g.title}
	for n, label := range g.names {
		typ := fieldType{kind: textKind}
		if i == inReleaseLevels {
			for _, p := range projects.Listed(m.after().Raw) {
				if !m.used(i, []string{p.Name}) {
					typ.choices = append(typ.choices, p.Name)
				}
			}
		}
		note := "text"
		if len(typ.choices) > 0 {
			note += " · the projects with no level: " + strings.Join(typ.choices, ", ")
		}
		f.addKey(label, keyField{typ: typ, notes: []string{note}, must: true, set: func(_ *Model, v any, _ bool) { names[n], _ = v.(string) }})
	}
	fields := groupFields(g, make([]string, len(g.names)+1))
	if i == inReleaseLevels {
		fields = []configField{levelField("")}
		fields[0].name = "level"
	}
	if i == inOwnPackages {
		fields = m.packageFields(nil)
	}
	for _, fd := range fields {
		if fd.shown {
			continue
		}
		k := m.fieldOf(i, fd, nil, false)
		k.must = k.must || i == inReleaseLevels
		k.set = func(_ *Model, v any, _ bool) { vals[fd.name] = v }
		f.addKey(fd.name, k)
	}
	var path []string
	f.accept = func(m *Model) error {
		clear(vals)
		f.setKeys(m)
		path = names
		v := vals["level"] // Of the type any, as each value of vals.
		if i != inReleaseLevels {
			path, v = append([]string{g.base}, names...), maps.Clone(vals)
		}
		path = slices.Clone(path)
		if m.used(i, path) {
			return usedName(strings.Join(names, "."))
		}
		return m.tryConfig(func() { m.putEdits(g.file, path, core.ConfigEdit{File: g.file, Path: path, Value: v}) })
	}
	f.done = func(m *Model, _ []core.Answer) tea.Cmd {
		m.refreshAll()
		m.showRow(path)
		return nil
	}
	f.cancel = func(*Model) tea.Cmd { return nil }
	m.showForm(f)
}

// usedName is the problem of a new row with a name of another row.
func usedName(name string) error { return errors.New("The name " + name + " is used already") }

// used tells if a row of the group <i> has the path <path>, also a removed one.
func (m *Model) used(i int, path []string) bool {
	return slices.ContainsFunc(m.configRows(i), func(r configRow) bool { return r.member == "" && slices.Equal(r.path, path) })
}

// removeRow removes the row <r>, or takes its removal back (d). A new row leaves the
// list, and so does the edit of a row that core refuses.
func (m *Model) removeRow(r configRow) {
	file := configGroups[r.group].file
	_, has := m.oldAt(file, r.path)
	// When core refuses the list, the edit of the row can be the cause, and a removal
	// can be refused also. So d first takes the edit off.
	back := !has || r.mark == packRemove || len(m.editsAt(file, r.path)) > 0 && (r.bad != "" || m.checkEdits() != nil)
	project := r.group == inProjectTables && (!has || !back)
	switch {
	case !has && r.mark == "" && r.group == inBranches:
		m.say("Remove the branch from " + coreBranches + " of Repository")
		return
	case !has && r.mark == "":
		m.say(core.ConfigEdit{File: file, Path: r.path}.Key() + " is not set")
		return
	case project && m.acceptedLinks(r.path[1]):
		m.say("Take the links back on the tab Detected first")
		return
	}
	err := m.tryConfig(func() {
		if back {
			m.putEdits(file, r.path)
		} else {
			m.putEdits(file, r.path, core.ConfigEdit{File: file, Path: r.path, Unset: true})
		}
		if project {
			// The records of the project on the list go with it (D26, D28).
			m.dropProjects(func(name string) bool { return name == r.path[1] })
			m.list.Unrecord = slices.DeleteFunc(slices.Clone(m.list.Unrecord), func(u core.Record) bool { return u.Project == r.path[1] })
		}
	})
	if err != nil {
		m.modal = errModal(err)
		return
	}
	m.refreshAll()
}

// The projects of the tab and the ones of the detection.

// acceptedLinks tells if the user accepted new links of the project <name> of
// repo.toml.
func (m *Model) acceptedLinks(name string) bool {
	return slices.ContainsFunc(m.detProjects(), func(p projProposal) bool {
		return !p.isNew && p.Name == name && slices.Contains(m.accepted, p.Project)
	})
}

// onConfig tells if an edit of the tab Config gives or removes a project with the name
// of <p>, or gives a project the folder of the new project <p>.
func (m *Model) onConfig(p projProposal) bool {
	file, now := projects.Listed(m.state.Raw), projects.Listed(m.after().Raw)
	named := func(ps []projects.Project) bool {
		return slices.ContainsFunc(ps, func(o projects.Project) bool { return o.Name == p.Name })
	}
	if slices.Contains(m.list.Projects, p.Project) {
		return false
	}
	return named(file) != named(now) || p.isNew && slices.ContainsFunc(now, func(o projects.Project) bool {
		return o.Folder == p.Folder && !slices.Contains(file, o)
	})
}

// The review.

// configLines gives the lines of the section Config of the review: each changed row
// with its edits. It also gives the count of the rows: each one is one change (D29).
func (m *Model) configLines() (out []line, n int) {
	if !slices.ContainsFunc(m.list.Config, func(e core.ConfigEdit) bool { return e.File != core.ToolValues }) {
		return nil, 0
	}
	for _, i := range sideGroups(m.opt.Side.Mac) {
		g := configGroups[i]
		for _, r := range m.configRows(i) {
			if len(r.path) == 0 || r.member != "" || len(m.editsAt(g.file, r.path)) == 0 {
				continue
			}
			n++
			sign, st := "~", stLock
			switch r.mark {
			case packAdd:
				sign, st = "+", stAdd
			case packRemove:
				sign, st = "-", stRemove
			}
			out = append(out, changeLine(sign, st, r.name, g.title))
			if r.table && r.mark == packRemove {
				continue // The whole table goes.
			}
			for _, d := range m.rowDiffs(r) {
				out = append(out, line{styled("     "+d.name+": "+valueOr(d.old, d.was), stDim), styled(" → ", stDim), text(valueOr(d.now, d.is))})
			}
		}
	}
	return out, n
}

// keyDiff is a key of a row with its old value and its new one.
type keyDiff struct {
	name     string
	old, now any
	was, is  bool
}

func (d keyDiff) same() bool { return d.was == d.is && (!d.is || source.Equal(d.old, d.now)) }

// rowDiffs gives the changed keys of the row <r>.
func (m *Model) rowDiffs(r configRow) []keyDiff {
	var out []keyDiff
	if r.group == inOwnPacks {
		out = m.packDiffs(r.path)
	}
	for _, fd := range r.fields {
		d := keyDiff{name: fd.name}
		d.old, d.was = m.oldAt(configGroups[r.group].file, fd.path)
		d.now, d.is = m.nowAt(configGroups[r.group].file, fd.path)
		out = append(out, d)
	}
	return slices.DeleteFunc(out, keyDiff.same)
}
