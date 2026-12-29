package tui

// A change of the change list: each key that changes the items, the accepted
// projects, the removed records or the edits of the values does it with tryEdit
// or selectEdit. The change stays only when core accepts the whole list (D21,
// D31).

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/projects"
)

// after gives the state that the items of the change list see: the files with
// the edits, the accepted projects and the removed records of the list (D31).
// The marks and the old values come from m.state.
func (m *Model) after() *core.State {
	if m.at == nil {
		return m.state
	}
	return m.at
}

// readAfter sets the state of after again, when m.state changed. When core
// refuses the list, the state is the one of the files.
func (m *Model) readAfter() {
	m.at = nil
	if st, err := core.StateOf(m.state, m.list); err == nil {
		m.at = st
	}
}

// keepList keeps the change list as it is now, and gives the function that puts
// it back.
func (m *Model) keepList() func() {
	list := m.list
	list.Items, list.Answers = slices.Clone(list.Items), slices.Clone(list.Answers)
	list.Projects, list.Links = slices.Clone(list.Projects), slices.Clone(list.Links)
	list.Picks, list.Config = slices.Clone(list.Picks), slices.Clone(list.Config)
	list.Unrecord = slices.Clone(list.Unrecord)
	accepted, edits := slices.Clone(m.accepted), slices.Clone(m.edits)
	mine, asked, unlinked := slices.Clone(m.mine), slices.Clone(m.asked), slices.Clone(m.unlinked)
	at, eff := m.at, m.eff
	return func() {
		m.list, m.accepted, m.edits = list, accepted, edits
		m.mine, m.asked, m.unlinked = mine, asked, unlinked
		m.at, m.eff = at, eff
		m.effs, m.effsBad = nil, false
	}
}

// tryEdit runs <edit>, which changes the change list. When core refuses the
// new list, the list stays as it was, and the problem comes back.
func (m *Model) tryEdit(edit func()) error {
	undo := m.keepList()
	edit()
	err := m.settle(m.newProjects())
	if err == nil {
		err = m.checkEdits()
	}
	if err != nil {
		undo()
	}
	return err
}

// settle sets the state and the effect of the change list <l>, then the parts of
// the list that follow the selection: the answers, the picks, the edits of the keys
// of a tool, the projects and the links.
func (m *Model) settle(l core.List) error {
	m.effs, m.effsBad = nil, false
	at, err := core.StateOf(m.state, l)
	if err != nil {
		return err
	}
	eff, err := at.Effect(l.Items, l.Answers...)
	if err != nil {
		return err
	}
	m.at, m.eff = at, eff
	m.pruneAnswers()
	m.syncProjects()
	return nil
}

// checkEdits gives the first problem of the change list with edits of the
// values: a change on one tab can make an edit of another tab wrong (D21).
func (m *Model) checkEdits() error {
	if len(m.list.Config) == 0 {
		return nil
	}
	return core.CheckList(m.opt.Side, m.list)
}

// settleDetected takes the projects of a new detection. A project that the
// detection no longer gives leaves the list also when an edit names it: the edit
// stays, and the bottom pane shows the problem (D26).
func (m *Model) settleDetected() {
	l := m.newProjects()
	err := m.settle(l)
	if err != nil {
		l.Config = nil
		_ = m.settle(l)
	} else {
		err = m.checkEdits()
	}
	if err != nil {
		m.say(err.Error())
	}
}

// newProjects sets the new projects of the change list from the accepted
// projects, and gives the list. A project that is accepted no more also leaves
// each pack of the list, and a pack leaves with its last project (D26).
func (m *Model) newProjects() core.List {
	old := m.list.Projects
	m.list.Projects = nil
	for _, p := range m.detProjects() {
		if p.isNew && slices.Contains(m.accepted, p.Project) {
			m.list.Projects = append(m.list.Projects, p.Project)
		}
	}
	gone := func(name string) bool {
		is := func(p projects.Project) bool { return p.Name == name }
		return slices.ContainsFunc(old, is) && !slices.ContainsFunc(m.list.Projects, is)
	}
	var items []core.Item
	for _, it := range m.list.Items {
		if slices.ContainsFunc(it.Projects, gone) {
			it.Projects = slices.DeleteFunc(slices.Clone(it.Projects), gone)
			if len(it.Projects) == 0 {
				continue
			}
		}
		items = append(items, it)
	}
	m.list.Items = items
	return m.list
}

// refuse shows why core refuses a change: in the bottom pane when the list has
// edits of the values (D21), else in a dialog.
func (m *Model) refuse(err error) {
	if len(m.list.Config) > 0 {
		m.say(err.Error())
		return
	}
	m.modal = errModal(err)
}

// say shows the message <s> at the top of the bottom pane, up to the next key.
func (m *Model) say(s string) {
	m.said = s
	for _, t := range m.tabs {
		t.bottomTop = 0
	}
	m.refreshAll()
}

// saidLines gives the lines of the message of say.
func (m *Model) saidLines() []line {
	var out []line
	for _, l := range wrap(m.said, m.lay.w-3) {
		out = append(out, line{styled(" "+l, stRemove)})
	}
	return out
}

// selectEdit runs <edit>, which changes the change list. When the tools that it
// adds have questions with no answer, a form for each such tool asks them first,
// and a Cancel changes nothing (D6). <bad> takes a problem of core, and <then>
// runs at the end, also after a Cancel and after a problem.
func (m *Model) selectEdit(edit func(), bad func(err error), then func(m *Model)) tea.Cmd {
	undo, before := m.keepList(), m.effect()
	if err := m.tryEdit(edit); err != nil {
		bad(err)
		then(m)
		return nil
	}
	var tools []string
	for _, n := range m.state.Sel.Idx.Names {
		if m.effect().Added[n] && !before.Added[n] {
			tools = append(tools, n)
		}
	}
	groups := m.pendingOf(tools, m.effect())
	if len(groups) == 0 {
		m.refreshAll()
		then(m)
		return nil
	}
	undo()
	var answers []core.Answer
	return m.askEach(groups,
		func(tool string, n int) string { return tool + " needs " + plural(n, "value") },
		func(_ *Model, a []core.Answer) { answers = append(answers, a...) },
		func(m *Model) tea.Cmd {
			if err := m.tryEdit(edit); err != nil {
				bad(err)
			} else {
				m.setAnswers(answers)
				m.refreshAll()
			}
			then(m)
			return nil
		},
		func(m *Model) tea.Cmd {
			then(m)
			return nil
		})
}
