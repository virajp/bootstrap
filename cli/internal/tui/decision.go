package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/migrate"
)

// The section Decision of the review (D23): the items of a removal script or of
// a migration step that stopped the plan. k keeps an item, and r plans again
// after the user changed a file by hand. A kept item is no change of the change
// list, and its mark lives while the review is open.

// decision is one item with its mark.
type decision struct {
	migrate.Item
	kept bool
}

// setItems sets the items of the review <r>, which follows <old>: the kept items
// of <old>, then the items that stopped the plan of <r>. The cursor goes to the
// first open item.
func (r *review) setItems(old *review) {
	have := map[string]bool{}
	for _, it := range old.items {
		if it.kept {
			r.items = append(r.items, it)
			have[it.ID] = true
		}
	}
	kept := len(r.items)
	for _, it := range r.plan.Items {
		if !have[it.ID] {
			r.items = append(r.items, decision{Item: it})
		}
	}
	r.noKeep = r.plan.Stopped() && len(r.items) == kept
	r.item = 0
	if len(r.items) > kept {
		r.item = kept
	}
}

// open gives the count of the open items.
func (r *review) open() int {
	n := 0
	for _, it := range r.items {
		if !it.kept {
			n++
		}
	}
	return n
}

// keep changes the mark of the item under the cursor. The mark of the last open
// item plans again.
func (m *Model) keep() tea.Cmd {
	r := m.review
	if len(r.items) == 0 {
		return nil
	}
	it := &r.items[r.item]
	it.kept = !it.kept
	if it.kept && r.open() == 0 {
		return m.planAgain(r, false)
	}
	m.showItem()
	return nil
}

// moveItem moves the cursor of the items by <d>. It gives false at the first and
// at the last item, and with no item: the key then scrolls the review.
func (m *Model) moveItem(d int) bool {
	r := m.review
	if i := r.item + d; i >= 0 && i < len(r.items) {
		r.item = i
		m.showItem()
		return true
	}
	return false
}

// showItem scrolls the review so that the item under the cursor shows.
func (m *Model) showItem() {
	r := m.review
	if len(r.items) == 0 {
		return
	}
	m.reviewBody() // It sets the lines of the items.
	if end := r.itemAt[r.item+1]; end > r.top+m.reviewH() {
		r.top = end - m.reviewH()
	}
	r.top = min(r.top, r.itemAt[r.item])
}

// decisionLines gives the section Decision: each item with its mark and its
// question, then its file and its instruction. <first> is the line of the review
// where the section starts: the first line of each item and the line after the
// last one go into itemAt.
func (m *Model) decisionLines(first int) []line {
	r := m.review
	out := []line{{styled(" Decision · "+itoa(r.open())+" open", stHead)}}
	r.itemAt = nil
	w := m.lay.w - 10
	for i, it := range r.items {
		r.itemAt = append(r.itemAt, first+len(out))
		mark, st := "[ ] ", stLock
		if it.kept {
			mark, st = "[x] ", stSel
		}
		for n, l := range wrap(it.Question, w) {
			if n > 0 {
				mark = "    "
			}
			q := line{styled("   "+mark, st), text(l)}
			if i == r.item {
				q = q.pad(m.lay.w - 1).cursorRow()
			}
			out = append(out, q)
		}
		where := it.File
		if it.Key != "" {
			where += " · " + it.Key
		}
		for _, s := range []string{where, it.Instruction} {
			for _, l := range wrap(s, w) {
				out = append(out, line{styled("       "+l, stDim)})
			}
		}
	}
	r.itemAt = append(r.itemAt, first+len(out))
	if r.noKeep {
		out = append(out, line{})
		out = append(out, m.markLines("This catalog does not know k. Change the file by hand, then press r.")...)
	}
	return out
}

// answerNotes gives a line for each tool of the answers of this Apply, then one
// for each of its picks.
func (r *review) answerNotes() []line {
	var tools []string
	keys := map[string][]string{}
	for _, a := range r.answers {
		t := answerTool(a)
		if keys[t] == nil {
			tools = append(tools, t)
		}
		keys[t] = append(keys[t], strings.TrimPrefix(a.Name, t+"."))
	}
	var out []line
	for _, t := range tools {
		out = append(out, changeLine("~", stLock, t, "answers: "+strings.Join(keys[t], ", ")))
	}
	return append(out, pickLines(r.picks)...)
}
