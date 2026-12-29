package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// modal is a modal dialog (ruling 22): it takes over the center of the
// screen, over the dimmed panes, up to modalMax lines. A long body scrolls
// in the dialog, with ▲ ▼ at its right edge. A yes/no question is the last
// line of the body and ends with [y/N]. The key line shows the keys of the
// dialog.
type modal struct {
	title   string
	warn    bool // The title has the color of a warning.
	width   int
	body    []line
	top     int    // The first body line that shows.
	notes   []line // The lines above the buttons, which do not scroll, or nil.
	buttons line   // The buttons of a form, or nil.
	keys    string
	onKey   func(m *Model, k tea.KeyPressMsg) tea.Cmd
}

// notesMax is the most lines of the notes of a dialog.
const notesMax = 6

// key handles a key of the dialog.
func (d *modal) key(m *Model, k tea.KeyPressMsg) tea.Cmd {
	if d.onKey == nil {
		m.modal = nil
		return nil
	}
	return d.onKey(m, k)
}

// rows gives the count of the body lines that show.
func (d *modal) rows() int {
	frame := 4 // The title, a blank line, a blank line and the bottom.
	if d.buttons != nil {
		frame++
	}
	return min(len(d.body), modalMax-frame-min(len(d.notes), notesMax))
}

// scroll scrolls the body by <n> lines.
func (d *modal) scroll(n int) {
	d.top = min(max(d.top+n, 0), len(d.body)-d.rows())
}

// box gives the lines of the dialog.
func (d *modal) box() []line {
	w, title := d.width, showText(d.title)
	edge := func(s string) seg { return styled(s, stHead) }
	titleSt := stHead
	if d.warn {
		titleSt = stLock.Bold(true)
	}
	out := []line{{
		edge("┌─ "), styled(title, titleSt),
		edge(" " + strings.Repeat("─", max(0, w-5-len([]rune(title)))) + "┐"),
	}}
	blank := line{edge("│"), text(strings.Repeat(" ", w-2)), edge("│")}
	out = append(out, blank)
	n := d.rows()
	for i := range n {
		body := clip(d.body[d.top+i], w-5).pad(w - 5)
		l := append(line{edge("│ ")}, body...)
		l = append(l, scrollMark(i, n, d.top > 0, d.top+n < len(d.body)), edge(" │"))
		out = append(out, l)
	}
	out = append(out, blank)
	for i, n := range d.notes[:min(len(d.notes), notesMax)] {
		if i == notesMax-1 && len(d.notes) > notesMax {
			n = append(clip(n, w-7), styled(" …", n[0].style))
		}
		l := append(line{edge("│ ")}, clip(n, w-4).pad(w-4)...)
		out = append(out, append(l, edge(" │")))
	}
	if d.buttons != nil {
		l := append(line{edge("│ ")}, clip(d.buttons, w-4).pad(w-4)...)
		out = append(out, append(l, edge(" │")))
	}
	return append(out, line{edge("└" + strings.Repeat("─", w-2) + "┘")})
}

// over gives the lines of the screen <bg> of the layout <lay> with the
// dialog over its center: the screen is dimmed, and its key line shows the
// keys of the dialog. A command shows in full, or not at all when the dialog covers a
// part of it.
func (d *modal) over(bg []line, lay layout) []line {
	box := d.box()
	top := modalTop + (lay.h-screenH+modalMax-len(box))/2
	left := (lay.w - d.width) / 2
	out := make([]line, len(bg))
	for i, l := range bg {
		plain := []rune(fit(l.plain(), lay.w))
		if first, end, ok := commandAt(bg, i); ok {
			plain = []rune(l.plain())
			if first < top+len(box) && end > top {
				plain = []rune(fit("", lay.w))
			}
		}
		switch {
		case i == len(bg)-1:
			out[i] = line{styled(" "+d.keys, stDim)}
		case i >= top && i < top+len(box):
			o := line{styled(string(plain[:left]), stBehind)}
			o = append(o, box[i-top]...)
			out[i] = append(o, styled(string(plain[left+d.width:]), stBehind))
		default:
			out[i] = line{styled(string(plain), stBehind)}
		}
	}
	return out
}
