package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// The commands that a pane shows, for a copy into a shell. A name, a key or a value of
// a command can come from a repository that the user does not trust. shellWord quotes
// each word, but a copy of the screen also has the line breaks of the screen, and a
// part of a command can lose a quote. So only commandLines cuts a command, and a pane
// shows each line of a command or none.

const (
	sameMark    = "Same as: " // Before the first command of a pane.
	tooLongText = "the command is too long to show here"
	scrollText  = "Scroll to see the full command."
)

// sameLines gives the lines of the commands <cmds> for the bottom pane.
func (m *Model) sameLines(cmds ...string) []line {
	// The last column has the scroll mark, with a space before it.
	return commandBlock(" "+sameMark, cmds, m.lay.w-2, m.lay.bottom)
}

// commandBlock gives the lines of the commands <cmds>, of <w> columns or fewer, with
// <mark> before the first one. A command that needs more than <h> lines, or that
// commandLines cannot cut, gives one line with tooLongText and no part of the command.
func commandBlock(mark string, cmds []string, w, h int) []line {
	var out []line
	for _, c := range cmds {
		parts := commandLines(c, w-len(mark))
		n := len(parts)
		if n == 0 || n > h {
			parts, n = []string{tooLongText}, 0 // No line of a command.
		}
		for i, p := range parts {
			s := styled(mark+p, stDim)
			s.part, s.parts = i+1, n
			out = append(out, line{s})
			mark = strings.Repeat(" ", len(mark))
		}
	}
	return out
}

// commandLines gives the command <s> in lines of <w> columns or fewer, or nil when that
// is not possible. Each cut is between two characters of one single-quoted text, so a
// line break in a copy can change a value, and never ends the command.
func commandLines(s string, w int) []string {
	r := []rune(showText(s))
	cut := cutPlaces(r)
	var out []string
	for from := 0; ; {
		// Some terminals show an emoji of more than one character as its single
		// characters, so the line is not too wide in the two ways to count.
		to := from
		for n := 0; to < len(r); to++ {
			if n += lipgloss.Width(string(r[to])); n > w {
				break
			}
		}
		for to > from && lipgloss.Width(string(r[from:to])) > w {
			to--
		}
		if to == len(r) {
			return append(out, string(r[from:]))
		}
		for to > from && !cut[to] {
			to--
		}
		if to == from {
			return nil
		}
		out = append(out, string(r[from:to]))
		from = to
	}
}

// cutPlaces tells for each character of the command <r> if a cut can come before it:
// the character and the one before it are in the same single-quoted text, and it has a
// width, so it is no part of the character before it.
func cutPlaces(r []rune) []bool {
	out := make([]bool, len(r))
	quoted, before := false, false // <before>: the last character is in a quoted text.
	for i := 0; i < len(r); i++ {
		in := quoted && r[i] != '\''
		out[i] = in && before && lipgloss.Width(string(r[i])) > 0
		before = in
		switch {
		case r[i] == '\'':
			quoted = !quoted
		case r[i] == '\\' && !quoted:
			i++ // The next character is no quote of a text.
		}
	}
	return out
}

// commandAt gives the first line and the line after the last one of the command that
// has the line <n> of <lines>. <ok> is false when the line is not of a command.
func commandAt(lines []line, n int) (first, end int, ok bool) {
	if len(lines[n]) == 0 || lines[n][0].parts == 0 {
		return 0, 0, false
	}
	s := lines[n][0]
	first = n - s.part + 1
	return first, first + s.parts, true
}
