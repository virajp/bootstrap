package tui

import (
	"slices"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// The Packs tab (screen 2 of the design): the packs with their marks in the
// left pane, the members of the pack under the cursor in the right pane,
// read-only, and the details of the item under the cursor in the bottom
// pane. A pack is a shortcut: select is one AddPack item, and deselect is
// one RemoveTool item of its members. A pack that gives values has no
// deselect: the values file can have them from another source. On the repo
// side, the select asks for the projects that record the pack. Each text of a
// pack comes from the data.

// packsTab is the index of the Packs tab.
const packsTab = 1

// The widths of the columns of the Packs tab (screens.txt, "The fixed
// columns").
const (
	packW      = 16 // The name of a pack.
	memberSumW = 35 // The summary of a member.
	memberStW  = 11 // The status of a member.
)

// The marks of a pack row (ruling 47).
const (
	packOn      = "[x]" // Each member is selected, and add pack writes no value.
	packSome    = "[~]" // Some members are selected, one is only a dependency, or a value is not set.
	packOff     = "[ ]" // No member is selected.
	packAdd     = "[+]" // The change list adds the pack.
	packRemove  = "[-]" // The change list removes the pack.
	packLocked  = "[=]" // The pack base: the user cannot deselect it.
	packLockedS = "required"
)

// packRow is a row of the left pane: a pack, its mark and its counter.
type packRow struct {
	name, mark, count string
}

func (r packRow) render(w int, cursor bool, tick int) line {
	cur := "  "
	if cursor {
		cur = "▸ "
	}
	return line{text(cur), styled(r.mark, packMarkStyle(r.mark)), text(" " + cell(r.name, packW+max(w-leftRowW, 0), tick) + " " + rightAlign(r.count, countW) + " ")}
}

// packMarkStyle gives the style of the pack mark <mk>.
func packMarkStyle(mk string) lipgloss.Style {
	switch mk {
	case packOn, packSome:
		return stSel
	case packAdd:
		return stAdd
	case packRemove:
		return stRemove
	case packLocked:
		return stLock
	}
	return stPlain
}

// memberRow is a row of the right pane: a member of the pack, with no
// selector, its summary and a dim status.
type memberRow struct {
	tool, summary, status string
	nameSt                lipgloss.Style
}

func (r memberRow) render(w int, _ bool, tick int) line {
	name, st := scaled(nameW, w), scaled(memberStW, w)
	sum := max(w, rightRowW) - rightRowW + memberSumW + nameW + memberStW - name - st
	return line{
		text("     "), styled(cell(r.tool, name, tick), r.nameSt), text(" "),
		styled(fit(r.summary, sum), stDim), text(" "),
		styled(fit(r.status, st), stDim), text(" "),
	}
}

// The packs of the data.

// packNames gives the packs of the catalog in the order of the packs file,
// then each pack with no member line, then the own packs. A catalog pack with
// the name of an own pack is not in the list: the own pack wins.
func (m *Model) packNames() []string {
	p, own := m.state.Packs, m.state.Own().Packs
	var out []string
	for _, o := range p.Order {
		if !slices.Contains(out, o.Pack) && p.HasPack(o.Pack) && !own.HasPack(o.Pack) {
			out = append(out, o.Pack)
		}
	}
	for _, n := range p.Names {
		if !slices.Contains(out, n) && !own.HasPack(n) {
			out = append(out, n)
		}
	}
	return append(out, own.Names...)
}

// packSet gives the packs that have the pack <name> of the list: the own packs
// or the packs of the catalog.
func (m *Model) packSet(name string) *source.Packs {
	if own := m.state.Own().Packs; own.HasPack(name) {
		return own
	}
	return m.state.Packs
}

// packMembers gives the tools of the pack <name> in file order, a nested
// pack "pack:<x>" expanded in turn.
func (m *Model) packMembers(name string) []string {
	var out []string
	seen := map[source.Ref]bool{}
	var walk func(at source.Ref)
	walk = func(at source.Ref) {
		if seen[at] {
			return
		}
		seen[at] = true
		p, n := at.Set, at.Name
		for _, o := range p.Order {
			if o.Pack != n || !p.HasMember(n, o.Key) {
				continue
			}
			if set, rest, ok := p.Nested(n, o.Key); ok {
				walk(source.Ref{Set: set, Name: rest})
				continue
			}
			if m.manifest(o.Key) != nil && !slices.Contains(out, o.Key) {
				out = append(out, o.Key)
			}
		}
	}
	walk(source.Ref{Set: m.packSet(name), Name: name})
	return out
}

// usable tells if the member <t> can be selected here: a pack leaves out a
// member with selectable = false, or that is not available here.
func (m *Model) usable(t string) bool {
	return m.manifest(t).Selectable && m.notHere(t) == ""
}

// packItem gives the index of the change of the pack <name> on the list, or
// -1.
func (m *Model) packItem(name string) int {
	for i := len(m.list.Items) - 1; i >= 0; i-- {
		it := m.list.Items[i]
		if (it.Kind == core.AddPack && slices.Contains(it.Names, name)) || (it.Kind == core.RemoveTool && it.Pack == name) {
			return i
		}
	}
	return -1
}

// packMark gives the mark of the pack <name>, and the counter of the
// members that the values file selects (screen 2). A member that is selected
// only as a dependency has no table, so the counter leaves it out, and add pack
// has something to do (D4).
func (m *Model) packMark(name string) (string, string) {
	all, n, now, deps := 0, 0, 0, 0
	for _, t := range m.packMembers(name) {
		if !m.usable(t) {
			continue
		}
		all++
		if m.state.Selected(t) && (m.inTable(t) || m.state.Required(t)) {
			n++
		}
		switch {
		case m.onlyDependency(t):
			deps++
		case m.selected(t):
			now++
		}
	}
	count := itoa(n) + "/" + itoa(all)
	if name == selection.BasePack {
		return packLocked, count
	}
	if i := m.packItem(name); i >= 0 {
		if m.list.Items[i].Kind == core.AddPack {
			return packAdd, count
		}
		return packRemove, count
	}
	switch {
	case all > 0 && now == all && !m.packOpen(name):
		return packOn, count
	case now+deps > 0:
		return packSome, count
	}
	return packOff, count
}

// packOpen tells if add pack of <name> writes a value into the values file
// after the change list, or stops on one.
func (m *Model) packOpen(name string) bool {
	if !m.packSet(name).GivesValues(name) {
		return false
	}
	items := append(slices.Clone(m.list.Items), core.Item{Kind: core.AddPack, Names: []string{name}})
	eff, err := m.state.Effect(items, m.list.Answers...)
	return err != nil || len(eff.Values) > len(m.effect().Values)
}

// memberStatus gives the status of the member <t> of a pack.
func (m *Model) memberStatus(t string) string {
	e := m.effect()
	switch {
	case !m.selected(t) && !m.usable(t):
		return "not here"
	case e.Removed[t] && m.state.Selected(t):
		return "will remove"
	case e.Added[t]:
		return "will add"
	case m.selected(t) && m.state.Required(t):
		return packLockedS
	case m.onlyDependency(t):
		return "dependency"
	case m.selected(t):
		return "installed"
	}
	return "not added"
}

// refreshPacks builds the panes of the Packs tab again from the state and
// the change list. The cursors stay where they are.
func (m *Model) refreshPacks() {
	if m.state == nil {
		return
	}
	t := m.tabs[packsTab]
	var rows []row
	for _, n := range m.packNames() {
		mk, count := m.packMark(n)
		rows = append(rows, packRow{name: n, mark: mk, count: count})
	}
	t.left.rows = rows
	t.left.move(0)
	t.right.title, t.right.rows = "", nil
	if p, ok := m.curPack(); ok {
		t.right.title = p.name
		e := m.effect()
		for _, tool := range m.packMembers(p.name) {
			st := stPlain
			switch {
			case e.Removed[tool] && m.state.Selected(tool):
				st = stRemove
			case e.Added[tool]:
				st = stAdd
			case !m.selected(tool) && !m.usable(tool):
				st = stDim
			}
			t.right.rows = append(t.right.rows, memberRow{tool: tool, summary: m.manifest(tool).Summary, status: m.memberStatus(tool), nameSt: st})
		}
	}
	t.right.move(0)
	t.bottom = m.packsBottom()
}

// curPack gives the pack under the cursor of the left pane.
func (m *Model) curPack() (packRow, bool) {
	l := m.tabs[packsTab].left
	if l.cursor < len(l.rows) {
		p, ok := l.rows[l.cursor].(packRow)
		return p, ok
	}
	return packRow{}, false
}

// curMember gives the member under the cursor of the right pane.
func (m *Model) curMember() (memberRow, bool) {
	r := m.tabs[packsTab].right
	if r.cursor < len(r.rows) {
		t, ok := r.rows[r.cursor].(memberRow)
		return t, ok
	}
	return memberRow{}, false
}

// The bottom pane.

// packsBottom gives the lines of the bottom pane: on a pack, its name, its
// description, its status and its members (D7 a), then the warnings of the own
// packs; on a member, the details of the tool.
func (m *Model) packsBottom() []line {
	if m.tabs[packsTab].onRight {
		r, ok := m.curMember()
		if !ok {
			return nil
		}
		out := m.toolDetail(r.tool)
		return append(out, line{styled(" The right pane is read-only."+m.memberHint(r.tool), stDim)})
	}
	p, ok := m.curPack()
	if !ok {
		return nil
	}
	out := []line{{styled(" "+p.name, stHead)}}
	for _, l := range wrap(m.packSet(p.name).Descriptions[p.name], m.lay.w-3) {
		out = append(out, line{text(" " + source.ShowText(l))})
	}
	out = append(out, line{})
	members := m.packMembers(p.name)
	out = append(out, line{
		styled(" "+fit("Status", kvKeyW), stDim), text(fit(m.packStatus(p.name, p.mark), kvValW)),
		styled(" "+fit("Members", kvKeyW), stDim), text(itoa(len(members))),
	})
	switch p.mark {
	case packAdd:
		for i, l := range wrap("Same as: "+m.cliOf(m.list.Items[m.packItem(p.name)]), m.lay.w-5) {
			mark := " "
			if i > 0 {
				mark = "   "
			}
			out = append(out, line{styled(mark+l, stDim)})
		}
	case packRemove:
		out = append(out, line{styled(" Same as: one "+core.CmdName(m.opt.Side.Mac, "remove tool")+" for each member (no remove pack).", stDim)})
	}
	for _, w := range m.state.Own().Warnings {
		for i, l := range wrap(w, m.lay.w-5) {
			mark := " ! "
			if i > 0 {
				mark = "   "
			}
			out = append(out, line{styled(mark, stLock), text(l)})
		}
	}
	return out
}

// memberHint tells what space on the Tools tab does with the member <t> of a
// pack: it removes a tool with the mark [x] or [+], and adds a tool with the
// mark [ ] or [-], also a tool that is only a dependency. A tool that space
// cannot change has no hint: a required tool, a tool with the mark [x] that a
// required tool needs, a tool that is not available here, and a tool that is not
// selectable. For a dependency that only a pack of the change list selects, it
// names that pack (D7).
func (m *Model) memberHint(t string) string {
	if p := m.packSelects(t); p != "" {
		return " " + packSelectsText(p)
	}
	mk, _ := m.markOf(t)
	switch {
	case mk == markLocked || mk == markNotHere || !m.manifest(t).Selectable:
		return ""
	case mk == markOn && m.requiredNeeds(t):
		return ""
	case mk == markOn || mk == markAdd:
		return " To remove " + t + ", use the Tools tab."
	}
	return " To add " + t + ", use the Tools tab."
}

// requiredNeeds tells if a selected required tool needs <t>: unselect then
// refuses to remove <t>.
func (m *Model) requiredNeeds(t string) bool {
	for _, n := range m.state.Sel.Idx.Names {
		if n != t && m.selected(n) && m.requiredBy(n) != "" && m.state.Closure([]string{n})[t] {
			return true
		}
	}
	return false
}

// packStatus gives the status of the pack <name> with the mark <mk>.
func (m *Model) packStatus(name, mk string) string {
	e := m.effect()
	members := m.packMembers(name)
	n, off, deps := 0, 0, 0
	for _, t := range members {
		if m.usable(t) && m.onlyDependency(t) {
			deps++
		}
		if m.usable(t) && !m.selected(t) {
			off++
		}
		if (mk == packAdd && e.Added[t]) || (mk == packRemove && e.Removed[t] && m.state.Selected(t)) {
			n++
		}
	}
	switch mk {
	case packAdd:
		vals := 0
		for _, v := range e.Values {
			if slices.Contains(members, v.Tool) {
				vals++
			}
		}
		if vals > 0 {
			return "will add " + plural(n, "tool") + ", " + plural(vals, "value")
		}
		return "will add " + plural(n, "tool")
	case packRemove:
		return "will remove " + plural(n, "tool")
	case packLocked:
		return packLockedS
	case packOn:
		return "installed"
	case packSome:
		switch {
		case off > 0:
			return "some members are selected"
		case deps == 1:
			return "1 tool is only a dependency"
		case deps > 0:
			return itoa(deps) + " tools are only dependencies"
		}
		return "some values are not set"
	}
	return "not selected"
}

// The keys of the tab.

// packsKey handles a key of the Packs tab that the main screen does not
// handle. It tells if it handled the key. Space in the right pane does
// nothing (ruling 59).
func (m *Model) packsKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if m.state == nil || msg.String() != "space" {
		return nil, false
	}
	if m.tabs[packsTab].onRight {
		return nil, true
	}
	return m.packSpace(), true
}

// afterPacksKey follows a key of the main screen on the Packs tab: a move
// in the left pane shows the members of the new pack from the top, and the
// bottom pane shows the item under the cursor.
func (m *Model) afterPacksKey(msg tea.KeyPressMsg) {
	t := m.tabs[packsTab]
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
	m.refreshPacks()
}

// packSpace selects or deselects the pack under the cursor. [=] does
// nothing; [+] and [-] take the change of the pack off the list. [x] of a
// pack that gives values does nothing: the values file had its tools and its
// values before.
func (m *Model) packSpace() tea.Cmd {
	p, ok := m.curPack()
	if !ok {
		return nil
	}
	switch p.mark {
	case packLocked:
		return nil
	case packAdd, packRemove:
		m.setItems(slices.Delete(slices.Clone(m.list.Items), m.packItem(p.name), m.packItem(p.name)+1))
		return nil
	case packOn:
		if m.packSet(p.name).GivesValues(p.name) {
			return nil
		}
		return m.packDeselect(p.name)
	}
	if m.opt.Side.Mac {
		return m.selectHook(core.Item{Kind: core.AddPack, Names: []string{p.name}})
	}
	return m.packProjects(p.name)
}

// packProjects selects the pack <name> with the projects that record it: the
// one project of repo.toml, else the projects that the user marks in a
// dialog. With no project, a dialog shows the command that adds one, and the
// pack is not added.
func (m *Model) packProjects(name string) tea.Cmd {
	ps := projects.Listed(m.state.Raw)
	switch len(ps) {
	case 0:
		m.modal = noProjectModal(name)
		return nil
	case 1:
		return m.selectHook(core.Item{Kind: core.AddPack, Names: []string{name}, Projects: []string{ps[0].Name}})
	}
	m.modal = projectsModal(name, ps)
	return nil
}

// noProjectModal says that the pack <name> needs a project, with the command
// that adds one. Any key closes it.
func noProjectModal(name string) *modal {
	return &modal{
		title: "Cannot add " + name,
		warn:  true,
		width: 72,
		body: []line{
			{text("A pack needs a project, and this repository has none. Add one with:")},
			{},
			{text(core.CmdName(false, "config set") + " repo.projects.<name>.folder <folder>")},
			{},
			{styled("Press any key to close.", stDim)},
		},
		keys: "any key closes",
	}
}

// projectsModal asks for the projects of the pack <name>: one row for each
// project of <ps>, with its mark, its name and its folder. Enter adds the pack
// with the marked projects, and does nothing with no mark. Esc closes the
// dialog with no change.
func projectsModal(name string, ps []projects.Project) *modal {
	const width = 72
	marked := make([]bool, len(ps))
	cursor, nameCol := 0, nameW
	for _, p := range ps {
		nameCol = min(max(nameCol, len(p.Name)), width/2)
	}
	body := func() []line {
		out := make([]line, len(ps))
		for i, p := range ps {
			cur, mk, st := "  ", packOff, stPlain
			if i == cursor {
				cur = "▸ "
			}
			if marked[i] {
				mk, st = packOn, stSel
			}
			l := line{text(cur), styled(mk, st), text(" " + fit(p.Name, nameCol) + " "), styled(source.ShowText(p.Folder), stDim)}
			if i == cursor {
				l = clip(l, width-5).pad(width - 5).cursorRow()
			}
			out[i] = l
		}
		return out
	}
	return &modal{
		title: "The projects of " + name,
		width: width,
		body:  body(),
		keys:  "↑↓ move  space mark  enter add the pack  esc cancel",
		onKey: func(m *Model, k tea.KeyPressMsg) tea.Cmd {
			d := m.modal
			switch k.String() {
			case "esc", "ctrl+c":
				m.modal = nil
				return nil
			case "up":
				cursor = max(cursor-1, 0)
			case "down":
				cursor = min(cursor+1, len(ps)-1)
			case "space":
				marked[cursor] = !marked[cursor]
			case "enter":
				var names []string
				for i, p := range ps {
					if marked[i] {
						names = append(names, p.Name)
					}
				}
				if len(names) == 0 {
					return nil
				}
				m.modal = nil
				return m.selectHook(core.Item{Kind: core.AddPack, Names: []string{name}, Projects: names})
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
		},
	}
}

// packDeselect removes the selected members of the pack <name>, except a
// required member and a member that a tool that stays needs. A selected
// tool outside the pack that needs a member leaves too, after the cascade
// dialog (ruling 48).
func (m *Model) packDeselect(name string) tea.Cmd {
	members := m.packMembers(name)
	// The tools that stay: each required tool and what it needs.
	var stay []string
	for _, n := range m.state.Sel.Idx.Names {
		if m.selected(n) && m.state.Required(n) {
			stay = append(stay, n)
		}
	}
	kept := m.state.Closure(stay)
	var gone []string
	for _, t := range members {
		if m.selected(t) && !kept[t] {
			gone = append(gone, t)
		}
	}
	// Each selected member stays: the deselect changes nothing, as space
	// on [=] does.
	if len(gone) == 0 {
		return nil
	}
	// The selected tools outside the pack that need a member that leaves.
	var outside []string
	for _, n := range m.state.Sel.Idx.Names {
		if slices.Contains(gone, n) || !m.selected(n) || kept[n] {
			continue
		}
		for c := range m.state.Closure([]string{n}) {
			if c != n && slices.Contains(gone, c) {
				outside = append(outside, n)
				break
			}
		}
	}
	it := core.Item{Kind: core.RemoveTool, Names: append(slices.Clone(gone), outside...), Pack: name}
	items := append(slices.Clone(m.list.Items), it)
	if len(outside) == 0 {
		m.setItems(items)
		return nil
	}
	eff, err := m.state.Effect(items)
	if err != nil {
		m.modal = errModal(err)
		return nil
	}
	var extra []string
	for _, n := range m.state.Sel.Idx.Names {
		if eff.Removed[n] && !m.effect().Removed[n] && !slices.Contains(it.Names, n) && m.selected(n) {
			extra = append(extra, n)
		}
	}
	m.modal = m.cascadeModal(name, gone, outside, extra, eff.Unneeded, items)
	return nil
}
