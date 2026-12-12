// Package field is the text field of a question: the question, a note on a
// line under it, and a field that starts with a proposal. The user edits or
// deletes the text, and Enter accepts it. A necessary field stays open on an
// empty text. A question with 2 or more choices first shows a list of their
// labels and a last row TypeRow: Enter on a choice accepts its value, and
// Enter on TypeRow opens the empty text field. It knows no command: init and
// the TUI give it the texts.
//
// Contract: docs/design/cli.md.
package field

import (
	"errors"
	"io"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// ErrInterrupted is the error of a field that the user stopped (ctrl+c).
var ErrInterrupted = errors.New("interrupted")

// Necessary is the line of a necessary field with an empty text.
const Necessary = "an answer is necessary"

// TypeRow is the last row of a list: it opens the empty text field.
const TypeRow = "Type a value"

// Choice is one row of a list: the value that Enter accepts, and the label
// that the row shows.
type Choice struct {
	Value, Label string
}

// Spec is the text of a field.
type Spec struct {
	Question  string // The question line.
	Note      string // A line under the question, or empty.
	Proposal  string // The start text of the field: the detected value, or empty.
	Necessary bool   // An empty text keeps the field open.
	// Choices are the rows of the list. With fewer than 2, the field has no
	// list.
	Choices []Choice
}

// Model is the Bubble Tea model of one field.
type Model struct {
	spec        Spec
	input       textinput.Model
	list        bool // The list shows, not the text field.
	row         int  // The row of the list under the cursor; len(Choices) is TypeRow.
	chosen      int  // The accepted choice, or -1 for the text.
	need        bool // The last Enter had an empty text on a necessary field.
	done        bool
	interrupted bool
}

// New gives the model of <s>: the list of its choices, else the field
// started with its proposal.
func New(s Spec) Model {
	in := textinput.New()
	in.Prompt = "  "
	m := Model{spec: s, input: in, chosen: -1, list: len(s.Choices) >= 2}
	if !m.list {
		in.SetValue(s.Proposal)
		in.CursorEnd()
		in.Focus()
		m.input = in
	}
	return m
}

// Init is a part of tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// Update is a part of tea.Model: Enter accepts the text, ctrl+c stops the
// field, and each other key goes to the text field.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.InterruptMsg:
		m.interrupted = true
		return m, tea.Quit
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.interrupted = true
			return m, tea.Quit
		}
		if m.list {
			return m.updateList(msg)
		}
		switch msg.String() {
		case "esc":
			if len(m.spec.Choices) >= 2 {
				m.list, m.need = true, false
				m.input.Blur()
				return m, nil
			}
		case "enter":
			if m.spec.Necessary && m.Value() == "" {
				m.need = true
				return m, nil
			}
			m.done = true
			m.input.Blur()
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.Value() != "" {
		m.need = false
	}
	return m, cmd
}

// updateList moves the cursor of the list, and Enter accepts a choice or
// opens the text field.
func (m Model) updateList(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	n := len(m.spec.Choices) + 1
	switch msg.String() {
	case "up", "ctrl+p", "k":
		m.row = (m.row - 1 + n) % n
	case "down", "ctrl+n", "j":
		m.row = (m.row + 1) % n
	case "enter":
		if m.row < len(m.spec.Choices) {
			m.chosen, m.done = m.row, true
			return m, tea.Quit
		}
		m.list = false
		m.input.SetValue("")
		m.input.Focus()
	}
	return m, nil
}

// View is a part of tea.Model.
func (m Model) View() tea.View {
	var b strings.Builder
	b.WriteString("? " + m.spec.Question + "\n")
	if m.spec.Note != "" {
		b.WriteString("  " + m.spec.Note + "\n")
	}
	if m.done {
		shown := m.Value()
		if m.chosen >= 0 {
			shown = m.spec.Choices[m.chosen].Label
		}
		b.WriteString("  " + shown + "\n")
		return tea.NewView(b.String())
	}
	if m.list {
		rows := append(slices.Clone(m.spec.Choices), Choice{Label: TypeRow})
		for i, c := range rows {
			mark := "  "
			if i == m.row {
				mark = "> "
			}
			b.WriteString("  " + mark + c.Label + "\n")
		}
		return tea.NewView(b.String())
	}
	b.WriteString(m.input.View() + "\n")
	if m.need {
		b.WriteString("  " + Necessary + "\n")
	}
	return tea.NewView(b.String())
}

// Value gives the value of the accepted choice, else the text of the field,
// without the spaces at its ends.
func (m Model) Value() string {
	if m.chosen >= 0 {
		return m.spec.Choices[m.chosen].Value
	}
	return strings.TrimSpace(m.input.Value())
}

// Done tells if Enter accepted the text.
func (m Model) Done() bool { return m.done }

// Interrupted tells if the user stopped the field.
func (m Model) Interrupted() bool { return m.interrupted }

// Need tells if the field shows the line of a necessary field.
func (m Model) Need() bool { return m.need }

// Ask runs the field of <s> on <in> and <out>, and gives the accepted text,
// or ErrInterrupted.
func Ask(in io.Reader, out io.Writer, s Spec) (string, error) {
	p := tea.NewProgram(New(s), tea.WithInput(in), tea.WithOutput(out))
	end, err := p.Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return "", ErrInterrupted
	}
	if err != nil {
		return "", err
	}
	m, ok := end.(Model)
	if !ok || !m.done {
		return "", ErrInterrupted
	}
	return m.Value(), nil
}
