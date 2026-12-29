package tui

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// The Packs tab (screen 2 of the design): the packs with their marks in the
// left pane, the members of the pack under the cursor in the right pane
// (members.go), and the details of the item under the cursor in the bottom
// pane. A pack is a shortcut: select is one AddPack item, and deselect is
// one RemoveTool item of its members. A pack that gives values has no
// deselect: the values file can have them from another source. On the repo
// side, the select asks for the projects that record the pack, and p changes
// them (records.go). Each text of a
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

// addItem gives the index of the item that adds the pack <name>, or -1.
func (m *Model) addItem(name string) int {
	if i := m.packItem(name); i >= 0 && m.list.Items[i].Kind == core.AddPack {
		return i
	}
	return -1
}

// packMark gives the mark of the pack <name>, and the counter of the
// members that the values file selects (screen 2). A member that is selected
// only as a dependency has no table, so the counter leaves it out, and add pack
// has something to do (D4).
func (m *Model) packMark(name string) (string, string) {
	members := m.packMembers(name)
	n, all := m.inFilesOf(members)
	now, deps := 0, 0
	for _, t := range members {
		switch {
		case !m.usable(t):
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
	eff, err := m.after().Effect(items, m.list.Answers...)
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
		t.right.title, t.right.rows = p.name, m.memberRows(p.name)
	}
	t.right.move(0)
	t.bottom = append(m.saidLines(), m.packsBottom()...)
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
		out, hint := []line(nil), m.memberKeys(r)
		if r.nested != nil {
			out = m.nestedBottom(r)
		} else {
			out, hint = m.toolDetail(r.key), hint+m.memberHint(r.key)
		}
		if hint = strings.TrimSpace(hint); hint != "" {
			out = append(out, line{styled(" "+hint, stDim)})
		}
		return out
	}
	p, ok := m.curPack()
	if !ok {
		return nil
	}
	out := []line{{styled(" "+p.name, stHead)}}
	for _, l := range wrap(m.packSet(p.name).Descriptions[p.name], m.lay.w-3) {
		out = append(out, line{text(" " + l)})
	}
	out = append(out, line{})
	members := m.packMembers(p.name)
	out = append(out, line{
		styled(" "+fit("Status", kvKeyW), stDim), text(fit(m.packStatus(p.name, p.mark), kvValW)),
		styled(" "+fit("Members", kvKeyW), stDim), text(itoa(len(members))),
	})
	var same []string
	if i := m.addItem(p.name); i >= 0 {
		if adds := m.packAdds(p.name); len(adds) > 0 {
			for i, l := range wrap(strings.Join(adds, ", "), m.lay.w-kvKeyW-3) {
				key := ""
				if i == 0 {
					key = "Adds"
				}
				out = append(out, line{styled(" "+fit(key, kvKeyW), stDim), text(l)})
			}
		}
		same = append(same, m.cliOf(m.list.Items[i]))
	}
	for _, cmd := range append(m.recordCommands(p.name), same...) {
		for i, l := range wrap("Same as: "+cmd, m.lay.w-5) {
			mark := " "
			if i > 0 {
				mark = "   "
			}
			out = append(out, line{styled(mark+l, stDim)})
		}
	}
	if p.mark == packRemove {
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

// packAdds gives the members of the pack <name> that the change list adds,
// without the ones that the pack leaves out.
func (m *Model) packAdds(name string) []string {
	var left map[string]string
	if i := m.addItem(name); i >= 0 {
		left = m.leftOut(name, m.list.Items[i].Exclude)
	}
	return slices.DeleteFunc(m.packMembers(name), func(t string) bool {
		_, out := left[t]
		return out || !m.effect().Added[t]
	})
}

// recordStatus gives the status of the records of the pack <name> that p
// changes, when the pack writes no tool and no value, or "".
func (m *Model) recordStatus(name string) string {
	var out []string
	if i := m.addItem(name); i >= 0 {
		if n := m.newRecords(m.list.Items[i]); n > 0 {
			out = append(out, "add "+plural(n, "record"))
		}
	}
	if n := len(m.unrecordLines(name)); n > 0 {
		out = append(out, "remove "+plural(n, "record"))
	}
	if len(out) == 0 {
		return ""
	}
	return "will " + strings.Join(out, ", ")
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
		if mk == packRemove && e.Removed[t] && m.state.Selected(t) {
			n++
		}
	}
	records := m.recordStatus(name)
	if m.addItem(name) >= 0 {
		n = len(m.packAdds(name))
		vals := 0
		for _, v := range e.Values {
			if slices.Contains(members, v.Tool) {
				vals++
			}
		}
		if n+vals == 0 && records != "" {
			return records
		}
		if vals > 0 {
			return "will add " + plural(n, "tool") + ", " + plural(vals, "value")
		}
		return "will add " + plural(n, "tool")
	}
	if records != "" {
		return records
	}
	switch mk {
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
// handle. It tells if it handled the key. The Mac has no projects, so it has
// no p.
func (m *Model) packsKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if m.state == nil {
		return nil, false
	}
	switch k := msg.String(); {
	case k == "space" && m.tabs[packsTab].onRight:
		m.memberSpace()
		return nil, true
	case k == "space":
		return m.packSpace(), true
	case k == "p" && !m.opt.Side.Mac:
		return m.packRecords(), true
	}
	return nil, false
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
// values before. A pack with removed records on the list and no item is for p
// first (D26).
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
	}
	if m.removesRecords(p.name) {
		m.say("Change the records with p first")
		return nil
	}
	switch p.mark {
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
	eff, err := m.after().Effect(items)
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
