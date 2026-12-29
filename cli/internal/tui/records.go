package tui

// The records of a pack on the projects (repo side): the window that space on a
// pack and p open, and the records that p adds and removes (D8, D26).

import (
	"encoding/json"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// packProjects selects the pack <name> with the projects that record it: the
// one project of repo.toml after the change list, else the projects that the
// user marks in a window. With no project, a dialog says how to add one, and the
// pack is not added.
func (m *Model) packProjects(name string) tea.Cmd {
	ps := projects.Listed(m.after().Raw)
	add := func(names []string) tea.Cmd {
		return m.selectHook(core.Item{Kind: core.AddPack, Names: []string{name}, Projects: names})
	}
	switch len(ps) {
	case 0:
		m.modal = noProjectModal(name)
		return nil
	case 1:
		return add([]string{ps[0].Name})
	}
	m.modal = projectsModal(name, "add the pack", ps, nil, func(names []string, _ func(error)) tea.Cmd {
		if len(names) == 0 {
			return nil
		}
		m.modal = nil
		return add(names)
	})
	return nil
}

// removesRecords tells if the change list removes a record of the pack <name>.
func (m *Model) removesRecords(name string) bool {
	return slices.ContainsFunc(m.list.Unrecord, func(r core.Record) bool { return r.Pack == name })
}

// packRecords opens the window of p: the projects, with a mark on each one that
// records the pack under the cursor after the change list. Accept adds a record
// for each new mark and removes one for each cleared mark; no tool leaves with a
// record. With no change it does nothing.
func (m *Model) packRecords() tea.Cmd {
	p, ok := m.curPack()
	if !ok {
		return nil
	}
	name := p.name
	if m.packItem(name) >= 0 && m.addItem(name) < 0 {
		m.say("Take the deselect back with space first")
		return nil
	}
	ps := projects.Listed(m.after().Raw)
	if len(ps) == 0 {
		m.modal = noProjectModal(name)
		return nil
	}
	have := selection.RecordedBy(m.after().Raw, name)
	if i := m.addItem(name); i >= 0 {
		have = append(have, m.list.Items[i].Projects...)
	}
	var start []string
	for _, pr := range ps {
		if slices.Contains(have, pr.Name) {
			start = append(start, pr.Name)
		}
	}
	m.modal = projectsModal(name, "accept", ps, start, func(names []string, bad func(error)) tea.Cmd {
		if slices.Equal(names, start) {
			return nil
		}
		window := m.modal
		m.modal = nil
		return m.selectEdit(func() { m.setRecords(name, ps, names) }, func(err error) {
			m.modal = window
			bad(err)
		}, func(*Model) {})
	})
	return nil
}

// setRecords changes the change list so that the projects <names> of <ps> record
// the pack <name>: a project of the files loses its record with List.Unrecord,
// and another one is a project of the item of the pack, which leaves the list
// with its last project.
func (m *Model) setRecords(name string, ps []projects.Project, names []string) {
	file := selection.RecordedBy(m.state.Raw, name)
	i := m.addItem(name)
	var have, projs []string
	if i >= 0 {
		have = m.list.Items[i].Projects
	}
	unrecord := slices.DeleteFunc(slices.Clone(m.list.Unrecord), func(r core.Record) bool { return r.Pack == name })
	for _, p := range ps {
		on, inFile := slices.Contains(names, p.Name), slices.Contains(file, p.Name)
		switch {
		case on && (!inFile || slices.Contains(have, p.Name)):
			projs = append(projs, p.Name)
		case !on && inFile:
			unrecord = append(unrecord, core.Record{Pack: name, Project: p.Name})
		}
	}
	m.list.Unrecord = unrecord
	items := slices.Clone(m.list.Items)
	switch {
	case i < 0 && len(projs) > 0:
		items = append(items, core.Item{Kind: core.AddPack, Names: []string{name}, Projects: projs})
	case i >= 0 && len(projs) == 0 && len(have) > 0:
		items = slices.Delete(items, i, i+1)
	case i >= 0:
		items[i].Projects = projs
	}
	m.list.Items = items
}

// recordCommands gives the command of the CLI for each record of the pack <name>
// that the change list removes: it writes the packs list of the project after
// the removed records of the list.
func (m *Model) recordCommands(name string) []string {
	var out []string
	for _, r := range m.list.Unrecord {
		if r.Pack != name {
			continue
		}
		key := core.ConfigEdit{File: core.RepoValues, Path: []string{"projects", r.Project, "packs"}}.Key()
		var packs []any
		if all, ok := m.after().Raw.Get("projects").(*source.Obj); ok {
			if p, ok := all.Get(r.Project).(*source.Obj); ok {
				packs, _ = p.Get("packs").([]any)
			}
		}
		if len(packs) == 0 {
			out = append(out, core.CmdName(false, "config unset")+" "+shellWord(key))
			continue
		}
		list, _ := json.Marshal(packs)
		out = append(out, core.CmdName(false, "config set")+" "+shellWord(key)+" "+shellWord(string(list)))
	}
	return out
}

// noProjectModal says that the pack <name> needs a project. Any key closes it.
func noProjectModal(name string) *modal {
	return &modal{
		title: "Cannot add " + name,
		warn:  true,
		width: 72,
		body: []line{
			{text("A pack needs a project, and this repository has none.")},
			{text("Add a project on the tab Config")},
			{},
			{styled("Press any key to close.", stDim)},
		},
		keys: "any key closes",
	}
}

// projectsModal is the window of the projects <ps> of the pack <name>.
func projectsModal(name, enter string, ps []projects.Project, start []string, accept func(names []string, bad func(error)) tea.Cmd) *modal {
	rows := make([]markRow, len(ps))
	for i, p := range ps {
		rows[i] = markRow{name: p.Name, note: p.Folder}
	}
	return marksModal("The projects of "+name, enter, rows, start, accept)
}

// markRow is a row of the window of marksModal: its name and a dim note.
type markRow struct{ name, note string }

// marksModal is a window with a mark on each row of <rows>. The names <start> have a
// mark at the start. Enter, with the text <enter> in the key line,
// gives the marked names to <accept>, whose second argument shows a problem in
// the window. Esc closes the window with no change.
func marksModal(title, enter string, rows []markRow, start []string, accept func(names []string, bad func(error)) tea.Cmd) *modal {
	const width = 72
	marked := make([]bool, len(rows))
	cursor, nameCol := 0, nameW
	for i, r := range rows {
		nameCol = min(max(nameCol, len([]rune(showText(r.name)))), width/2)
		marked[i] = slices.Contains(start, r.name)
	}
	var problem []line // The lines of the problem, above the rows.
	body := func() []line {
		out := slices.Clone(problem)
		for i, r := range rows {
			cur, mk, st := "  ", packOff, stPlain
			if i == cursor {
				cur = "▸ "
			}
			if marked[i] {
				mk, st = packOn, stSel
			}
			l := line{text(cur), styled(mk, st), text(" " + fit(r.name, nameCol) + " "), styled(r.note, stDim)}
			if i == cursor {
				l = clip(l, width-5).pad(width - 5).cursorRow()
			}
			out = append(out, l)
		}
		return out
	}
	d := &modal{
		title: title,
		width: width,
		body:  body(),
		keys:  "↑↓ move  space mark  enter " + enter + "  esc cancel",
	}
	bad := func(err error) {
		problem = nil
		for _, l := range wrap(err.Error(), width-5) {
			problem = append(problem, line{styled(l, stRemove)})
		}
		problem = append(problem, line{})
		d.body, d.top = body(), 0
	}
	d.onKey = func(m *Model, k tea.KeyPressMsg) tea.Cmd {
		problem = nil
		switch k.String() {
		case "esc", "ctrl+c":
			m.modal = nil
			return nil
		case "up":
			cursor = max(cursor-1, 0)
		case "down":
			cursor = min(cursor+1, len(rows)-1)
		case "space":
			marked[cursor] = !marked[cursor]
		case "enter":
			var names []string
			for i, r := range rows {
				if marked[i] {
					names = append(names, r.name)
				}
			}
			return accept(names, bad)
		}
		d.body = body()
		// The cursor row stays in view.
		if cursor < d.top {
			d.top = cursor
		}
		if n := d.rows(); cursor >= d.top+n {
			d.top = cursor - n + 1
		}
		return nil
	}
	return d
}
