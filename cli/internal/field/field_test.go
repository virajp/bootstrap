package field

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func press(m Model, keys ...tea.KeyPressMsg) Model {
	for _, k := range keys {
		next, _ := m.Update(k)
		m = next.(Model)
	}
	return m
}

func text(s string) []tea.KeyPressMsg {
	var out []tea.KeyPressMsg
	for _, r := range s {
		out = append(out, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return out
}

var (
	enter     = tea.KeyPressMsg{Code: tea.KeyEnter}
	backspace = tea.KeyPressMsg{Code: tea.KeyBackspace}
	ctrlC     = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
)

func TestStartsWithProposal(t *testing.T) {
	m := New(Spec{Question: "Which name?", Proposal: "abc"})
	if m.Value() != "abc" {
		t.Fatalf("start text %q, want abc", m.Value())
	}
	m = press(m, enter)
	if !m.Done() || m.Value() != "abc" {
		t.Fatalf("done %v value %q", m.Done(), m.Value())
	}
}

func TestDeleteAndNewText(t *testing.T) {
	m := New(Spec{Question: "Which name?", Proposal: "abc"})
	m = press(m, backspace, backspace, backspace)
	m = press(m, text("xy")...)
	m = press(m, enter)
	if !m.Done() || m.Value() != "xy" {
		t.Fatalf("done %v value %q, want xy", m.Done(), m.Value())
	}
}

func TestNecessaryStaysOpen(t *testing.T) {
	m := New(Spec{Question: "Which name?", Proposal: "a", Necessary: true})
	m = press(m, backspace, enter)
	if m.Done() || !m.Need() {
		t.Fatalf("done %v need %v, want an open field", m.Done(), m.Need())
	}
	if !strings.Contains(m.View().Content, Necessary) {
		t.Fatalf("view %q has no %q", m.View().Content, Necessary)
	}
	m = press(m, text("b")...)
	m = press(m, enter)
	if !m.Done() || m.Value() != "b" {
		t.Fatalf("done %v value %q, want b", m.Done(), m.Value())
	}
}

func TestEmptyAccepted(t *testing.T) {
	m := New(Spec{Question: "Which name?", Proposal: "a"})
	m = press(m, backspace, enter)
	if !m.Done() || m.Value() != "" {
		t.Fatalf("done %v value %q, want an empty answer", m.Done(), m.Value())
	}
}

func TestInterrupt(t *testing.T) {
	m := press(New(Spec{Question: "Which name?"}), ctrlC)
	if !m.Interrupted() || m.Done() {
		t.Fatalf("interrupted %v done %v", m.Interrupted(), m.Done())
	}
}

func TestViewHasNote(t *testing.T) {
	v := New(Spec{Question: "Which name?", Note: "a note"}).View().Content
	if !strings.Contains(v, "? Which name?\n  a note\n") {
		t.Fatalf("view %q", v)
	}
}

var (
	down = tea.KeyPressMsg{Code: tea.KeyDown}
	up   = tea.KeyPressMsg{Code: tea.KeyUp}
	esc  = tea.KeyPressMsg{Code: tea.KeyEscape}
)

var listSpec = Spec{Question: "Which key?", Proposal: "v1", Necessary: true,
	Choices: []Choice{{Value: "v1", Label: "Key one"}, {Value: "v2", Label: "Key two"}}}

// A spec with 2 or more choices shows a list of the labels and TypeRow.
// Enter on a row accepts the full value, and the view shows the label.
func TestListChoice(t *testing.T) {
	m := New(listSpec)
	v := m.View().Content
	if !strings.Contains(v, "  > Key one\n    Key two\n    "+TypeRow+"\n") {
		t.Fatalf("view %q", v)
	}
	m = press(m, down, enter)
	if !m.Done() || m.Value() != "v2" {
		t.Fatalf("done %v value %q, want v2", m.Done(), m.Value())
	}
	if v := m.View().Content; !strings.HasSuffix(v, "  Key two\n") {
		t.Fatalf("view %q", v)
	}
}

// The cursor moves round the list, up from the first row to TypeRow.
func TestListWraps(t *testing.T) {
	m := press(New(listSpec), up, up, enter)
	if !m.Done() || m.Value() != "v2" {
		t.Fatalf("done %v value %q, want v2", m.Done(), m.Value())
	}
}

// Enter on TypeRow opens the empty text field; esc goes back to the list,
// with the cursor on TypeRow.
func TestListTypeRow(t *testing.T) {
	m := press(New(listSpec), up, enter)
	if m.Done() || m.Value() != "" {
		t.Fatalf("done %v value %q, want an empty open field", m.Done(), m.Value())
	}
	m = press(m, esc, down, enter)
	if !m.Done() || m.Value() != "v1" {
		t.Fatalf("done %v value %q, want v1 after esc", m.Done(), m.Value())
	}
	m = press(New(listSpec), up, enter)
	m = press(m, text("own")...)
	m = press(m, enter)
	if !m.Done() || m.Value() != "own" {
		t.Fatalf("done %v value %q, want own", m.Done(), m.Value())
	}
}

// One choice gives no list: the field starts with the proposal.
func TestOneChoiceNoList(t *testing.T) {
	m := New(Spec{Question: "Which key?", Proposal: "v1", Choices: []Choice{{Value: "v1", Label: "Key one"}}})
	if strings.Contains(m.View().Content, TypeRow) || m.Value() != "v1" {
		t.Fatalf("view %q value %q", m.View().Content, m.Value())
	}
}
