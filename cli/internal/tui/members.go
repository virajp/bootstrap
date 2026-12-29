package tui

// The right pane of the Packs tab: the members of the pack under the cursor as
// a tree, and space on a member, which leaves it out of a pack that the change
// list adds (D7, D25).

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// packMember is a member of the tree of a pack: a tool, or a nested pack with
// its members after it. key is its key in the packs file.
type packMember struct {
	key    string
	depth  int
	nested *source.Ref // The nested pack, or nil for a tool.
}

// packTree gives the members of the pack <at> in file order, a nested pack with
// its members below it. A tool that is a direct member and also in a nested pack
// shows once, as the direct member; a tool in two nested packs shows below the
// first.
func (m *Model) packTree(at source.Ref) []packMember {
	var out []packMember
	packs, tools := map[source.Ref]bool{at: true}, map[string]bool{}
	direct := func(key string) bool {
		_, _, nested := at.Set.Nested(at.Name, key)
		return !nested && at.Set.HasMember(at.Name, key)
	}
	var walk func(at source.Ref, depth int)
	walk = func(at source.Ref, depth int) {
		for _, o := range at.Set.Order {
			if o.Pack != at.Name || !at.Set.HasMember(at.Name, o.Key) {
				continue
			}
			if set, name, ok := at.Set.Nested(at.Name, o.Key); ok {
				ref := source.Ref{Set: set, Name: name}
				if !packs[ref] {
					packs[ref] = true
					out = append(out, packMember{key: o.Key, depth: depth, nested: &ref})
					walk(ref, depth+1)
				}
				continue
			}
			if m.manifest(o.Key) != nil && !tools[o.Key] && (depth == 0 || !direct(o.Key)) {
				tools[o.Key] = true
				out = append(out, packMember{key: o.Key, depth: depth})
			}
		}
	}
	walk(at, 0)
	return out
}

// refOf gives the pack <name> of the list.
func (m *Model) refOf(name string) source.Ref {
	return source.Ref{Set: m.packSet(name), Name: name}
}

// packMembers gives the tools of the pack <name>, also the ones of its nested
// packs.
func (m *Model) packMembers(name string) []string { return m.toolsBelow(m.refOf(name)) }

// toolsBelow gives the tools of packTree.
func (m *Model) toolsBelow(at source.Ref) []string {
	var out []string
	for _, x := range m.packTree(at) {
		if x.nested == nil {
			out = append(out, x.key)
		}
	}
	return out
}

// leftOut gives the members that add pack of <name> leaves out with
// --exclude <exclude>, as core does: a tool of a left out nested pack leaves at
// each place. The value is the key of the nested pack that takes the member with
// it, or empty for a member that <exclude> names alone.
func (m *Model) leftOut(name string, exclude []string) map[string]string {
	out := map[string]string{}
	if len(exclude) == 0 {
		return out
	}
	seen := map[source.Ref]bool{}
	var walk func(at source.Ref, by string)
	walk = func(at source.Ref, by string) {
		if seen[at] {
			return
		}
		seen[at] = true
		defer delete(seen, at)
		for _, o := range at.Set.Order {
			if o.Pack != at.Name || !at.Set.HasMember(at.Name, o.Key) {
				continue
			}
			if by != "" || slices.Contains(exclude, o.Key) {
				if out[o.Key] == "" {
					out[o.Key] = by
				}
			}
			if set, rest, ok := at.Set.Nested(at.Name, o.Key); ok {
				below := by
				if below == "" && slices.Contains(exclude, o.Key) {
					below = o.Key
				}
				walk(source.Ref{Set: set, Name: rest}, below)
			}
		}
	}
	walk(m.refOf(name), "")
	return out
}

// memberRow is a row of the right pane: a member of the pack with its summary
// and a dim status. out tells that the change of the pack leaves the member out,
// and by names the nested pack that takes it with it.
type memberRow struct {
	packMember
	summary, status string
	nameSt          lipgloss.Style
	out             bool
	by              string
}

func (r memberRow) render(w int, _ bool, tick int) line {
	name, st := scaled(nameW, w), scaled(memberStW, w)
	sum := max(w, rightRowW) - rightRowW + memberSumW + nameW + memberStW - name - st
	return line{
		text("     "), styled(cell(strings.Repeat("  ", r.depth)+r.key, name, tick), r.nameSt), text(" "),
		styled(fit(r.summary, sum), stDim), text(" "),
		styled(fit(r.status, st), stDim), text(" "),
	}
}

// memberRows gives the rows of the right pane for the pack <name>.
func (m *Model) memberRows(name string) []row {
	var exclude []string
	if i := m.addItem(name); i >= 0 {
		exclude = m.list.Items[i].Exclude
	}
	left, e := m.leftOut(name, exclude), m.effect()
	var rows []row
	for _, x := range m.packTree(m.refOf(name)) {
		r := memberRow{packMember: x, nameSt: stPlain}
		r.by, r.out = left[x.key]
		switch {
		case x.nested != nil:
			r.summary = x.nested.Set.Descriptions[x.nested.Name]
			n, all := m.inFilesOf(m.toolsBelow(*x.nested))
			r.status = itoa(n) + "/" + itoa(all)
		default:
			r.summary, r.status = m.manifest(x.key).Summary, m.memberStatus(x.key)
			switch {
			case e.Removed[x.key] && m.state.Selected(x.key):
				r.nameSt = stRemove
			case e.Added[x.key]:
				r.nameSt = stAdd
			case !m.selected(x.key) && !m.usable(x.key):
				r.nameSt = stDim
			}
		}
		// A member that another change adds keeps its status.
		if r.out && (x.nested != nil || !e.Added[x.key]) {
			r.status, r.nameSt = "left out", stDim
		}
		rows = append(rows, r)
	}
	return rows
}

// inFilesOf gives the count of the tools of <tools> that the values file
// selects, and the count of the ones that can be selected here. A tool that is
// selected only as a dependency has no table, so the first count leaves it out.
func (m *Model) inFilesOf(tools []string) (n, all int) {
	for _, t := range tools {
		if !m.usable(t) {
			continue
		}
		all++
		if m.state.Selected(t) && (m.inTable(t) || m.state.Required(t)) {
			n++
		}
	}
	return n, all
}

// nestedBottom gives the lines of the bottom pane on the nested pack <r>.
func (m *Model) nestedBottom(r memberRow) []line {
	out := []line{{styled(" "+r.key, stHead)}}
	for _, l := range wrap(r.nested.Set.Descriptions[r.nested.Name], m.lay.w-3) {
		out = append(out, line{text(" " + l)})
	}
	return append(append(out, line{}), pairLines([][2]string{{"Status", r.status}, {"Members", itoa(len(m.toolsBelow(*r.nested)))}})...)
}

// memberKeys tells what space does with the member <r>, or gives "".
func (m *Model) memberKeys(r memberRow) string {
	p, _ := m.curPack()
	switch {
	case m.readOnly || m.addItem(p.name) < 0:
		return ""
	case r.by != "":
		return "Left out with " + r.by + "."
	case r.out:
		return "Space takes it back."
	case m.canLeave(r):
		return "Space leaves it out of " + p.name + "."
	}
	return ""
}

// canLeave tells if the change list writes something for the member <r>: a tool
// that it adds, or for a nested pack also a value. A member that is installed
// already has nothing to leave out.
func (m *Model) canLeave(r memberRow) bool {
	e := m.effect()
	if r.nested == nil {
		return e.Added[r.key]
	}
	tools := m.toolsBelow(*r.nested)
	return slices.ContainsFunc(tools, func(t string) bool { return e.Added[t] }) ||
		slices.ContainsFunc(e.Values, func(v core.ValueChange) bool { return slices.Contains(tools, v.Tool) })
}

// memberSpace leaves the member under the cursor out of the pack that the change
// list adds, or takes it back (D25). The bottom pane shows why it cannot.
func (m *Model) memberSpace() {
	p, ok := m.curPack()
	r, isMember := m.curMember()
	if !ok || !isMember {
		return
	}
	i := m.addItem(p.name)
	switch {
	case i < 0:
		m.say("Select the pack first")
		return
	case r.by != "":
		m.say("Take back " + r.by + " first")
		return
	}
	// core refuses to leave a required member out, also when it is installed.
	leaves := r.out || m.canLeave(r)
	if !leaves && !m.state.Required(r.key) {
		return
	}
	undo := m.keepList()
	err := m.tryEdit(func() {
		items := slices.Clone(m.list.Items)
		if r.out {
			items[i].Exclude = slices.DeleteFunc(slices.Clone(items[i].Exclude), func(x string) bool { return x == r.key })
		} else {
			items[i].Exclude = append(slices.Clone(items[i].Exclude), r.key)
		}
		m.list.Items = items
	})
	if err != nil {
		m.say(err.Error())
		return
	}
	reason := m.nothingToAdd(i)
	switch {
	case !leaves:
		undo()
	case !r.out && reason != "":
		undo()
		m.say(reason)
	default:
		m.refreshAll()
	}
}

// nothingToAdd gives the reason of core when the item <i> of the change list has
// nothing to add, or "".
func (m *Model) nothingToAdd(i int) string {
	effs := m.itemEffects()
	if effs == nil {
		return ""
	}
	before := 0
	if i > 0 {
		before = len(effs[i-1].Reasons)
	}
	if r := effs[i].Reasons; len(r) > before {
		return r[len(r)-1]
	}
	return ""
}

// newRecords gives the count of the records that the item <it> adds to the
// projects.
func (m *Model) newRecords(it core.Item) int {
	n := 0
	for _, name := range it.Names {
		have := selection.RecordedBy(m.state.Raw, name)
		for _, p := range it.Projects {
			if !slices.Contains(have, p) {
				n++
			}
		}
	}
	return n
}
