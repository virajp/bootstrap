package tui

import (
	"slices"
	"strings"
	"testing"

	"charm.land/bubbles/v2/textinput"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// bodyText gives the plain lines of the body of <f>.
func bodyText(f *form) string {
	body, _ := f.body()
	var b strings.Builder
	for _, l := range body {
		b.WriteString(strings.TrimRight(l.plain(), " ") + "\n")
	}
	return b.String()
}

// A field with 2 or more candidates shows the label of the candidate in the
// field under it; ctrl+n and ctrl+p put the next and the previous candidate
// in the field, round the list.
func TestFormCandidates(t *testing.T) {
	in := textinput.New()
	in.SetValue("v1")
	f := &form{fields: []formField{{
		q:     questions.Question{Tool: "t", Key: "k", Text: "K?"},
		in:    in,
		cands: []questions.Candidate{{Value: "v1", Label: "Key one"}, {Value: "v2", Label: "Key two"}, {Value: "v3", Label: "Key three"}},
		cand:  0,
	}}}
	if b := bodyText(f); !strings.Contains(b, "1/3 · Key one\n") {
		t.Fatalf("body:\n%s", b)
	}
	f.nextCandidate(0, true)
	if v := f.value(0); v != "v2" || !strings.Contains(bodyText(f), "2/3 · Key two\n") {
		t.Fatalf("value %q body:\n%s", v, bodyText(f))
	}
	f.nextCandidate(0, false)
	f.nextCandidate(0, false)
	if v := f.value(0); v != "v3" || f.fields[0].tag != "detected" {
		t.Fatalf("value %q tag %q", v, f.fields[0].tag)
	}
	// After an edit, the field has no candidate: the line shows the count,
	// and ctrl+n starts at the first candidate.
	f.fields[0].cand = -1
	if b := bodyText(f); !strings.Contains(b, "3 candidates · ctrl+n next\n") {
		t.Fatalf("body:\n%s", b)
	}
	f.nextCandidate(0, true)
	if v := f.value(0); v != "v1" {
		t.Fatalf("value %q, want v1", v)
	}
}

// The field of a pick takes only a candidate. An empty text is good when the
// field does not need a pick.
func TestPickField(t *testing.T) {
	two := []string{"a", "b"}
	for _, c := range []struct {
		name          string
		p             pickField
		text          string
		refused, note string
	}{
		{"a candidate", pickField{Pick: values.Pick{Candidates: two}}, "b", "", ""},
		{"another text", pickField{Pick: values.Pick{Candidates: two}}, "c", "Give one of: a, b", ""},
		{"no text", pickField{Pick: values.Pick{Candidates: two}}, "", "", ""},
		{"no text for a set pick", pickField{Pick: values.Pick{Tool: "a", Candidates: two}, must: true}, "", "Give one of: a, b", ""},
		{"a wrong pick", pickField{Pick: values.Pick{From: "f.x", Tool: "z", Candidates: two}}, "", "", "z is not one of the tools that give f.x"},
		{"no candidate", pickField{Pick: values.Pick{From: "f.x", Tool: "z"}}, "z", "Leave it empty", "No selected tool gives f.x"},
		{"no candidate, no text", pickField{Pick: values.Pick{From: "f.x", Tool: "z"}}, "", "", "No selected tool gives f.x"},
	} {
		if got := c.p.refuse(c.text); got != c.refused {
			t.Errorf("%s: refused %q, want %q", c.name, got, c.refused)
		}
		if got := c.p.note(); got != c.note {
			t.Errorf("%s: the note %q, want %q", c.name, got, c.note)
		}
	}
}

// A form with a question and a pick keeps their answers apart, and a pick with
// one candidate moves to it.
func TestFormPick(t *testing.T) {
	s := openScreen(t, macSide, nil)
	f := s.m.newForm("The values", "kegger", []questions.Question{{Tool: "kegger", Key: "k", Text: "K?", Optional: true}},
		func(questions.Question) (string, bool) { return "v", true })
	s.m.addPick(f, pickField{Pick: values.Pick{Owner: "kegger", Key: "p", From: "f", Tool: "x", Candidates: []string{"lomp"}}, must: true}, "x")
	s.m.showForm(f)
	if b := bodyText(f); !strings.Contains(b, "Which tool is the default for p?\nx is not one of the tools that give f\nx") || !strings.Contains(b, "1 candidate · ctrl+n next\n") {
		t.Fatalf("body:\n%s", b)
	}
	s.press("enter")
	if f.focus != 1 || f.fields[1].refused != "Give one of: lomp" {
		t.Fatalf("focus %d, refused %q", f.focus, f.fields[1].refused)
	}
	s.press("ctrl+n")
	if b := bodyText(f); !strings.Contains(b, "1/1 · A prompt with a clock\n") || strings.Contains(b, "Give one of") {
		t.Fatalf("body:\n%s", b)
	}
	if got, want := f.answers(), []core.Answer{{Name: "kegger.k", Value: "v"}}; !slices.Equal(got, want) {
		t.Errorf("answers %+v, want %+v", got, want)
	}
	if got, want := f.picks(), []core.PickAnswer{{Tool: "kegger", Key: "p", Value: "lomp"}}; !slices.Equal(got, want) {
		t.Errorf("picks %+v, want %+v", got, want)
	}
}

// The change list holds one entry for each pick. An answer that changes nothing
// has no entry, and a pick leaves with its owner or its tool.
func TestListPicks(t *testing.T) {
	s := openScreen(t, macSide, nil)
	m := s.m
	pick := func(key, tool string, set bool, cands ...string) core.PickState {
		return core.PickState{Pick: values.Pick{Owner: "kegger", Key: key, Tool: tool, Candidates: cands}, Set: set}
	}
	base := []core.PickState{
		pick("set", "pondview", true, "lomp", "pondview"), pick("one", "pondview", false, "pondview"),
		pick("none", "", false, "lomp", "pondview"), pick("wrong", "wisp", true, "lomp", "pondview"),
	}
	check := func(what string, changes int, want ...core.PickAnswer) {
		t.Helper()
		if !slices.Equal(m.list.Picks, want) || m.changes() != changes {
			t.Errorf("%s: %+v and %d changes, want %+v and %d", what, m.list.Picks, m.changes(), want, changes)
		}
	}
	a := func(key, v string) core.PickAnswer { return core.PickAnswer{Tool: "kegger", Key: key, Value: v} }
	m.setPicks([]core.PickAnswer{a("set", "pondview"), a("none", "")}, base)
	check("no change", 0)
	m.setPicks([]core.PickAnswer{a("one", "pondview"), a("wrong", "")}, base)
	check("the one candidate, and a cleared pick", 1, a("one", "pondview"), a("wrong", ""))
	m.setPicks([]core.PickAnswer{a("wrong", "pondview")}, base)
	check("a new answer", 1, a("one", "pondview"), a("wrong", "pondview"))

	// lomp comes and goes.
	m.push(core.Item{Kind: core.AddTool, Names: []string{"lomp"}})
	m.setPicks([]core.PickAnswer{a("set", "lomp"), a("one", "")}, base)
	check("a tool of the list", 2, a("wrong", "pondview"), a("set", "lomp"))
	m.setItems(nil)
	check("the tool leaves", 1, a("wrong", "pondview"))
	m.setPicks([]core.PickAnswer{a("wrong", "")}, base)
	m.push(core.Item{Kind: core.RemoveTool, Names: []string{"pondview"}})
	check("a cleared pick stays", 2, a("wrong", ""))
	m.setItems(nil)

	// The edit stays while an answer differs from the file.
	m.list.Picks = nil
	k := core.Answer{Name: "kegger.k", Value: "v"}
	m.editAnswers([]core.Answer{k})
	m.setPicks([]core.PickAnswer{a("one", "pondview")}, base)
	check("an answer and a pick", 1, a("one", "pondview"))
	m.setPicks([]core.PickAnswer{a("one", "")}, base)
	check("an answer", 1)
	m.mine = nil
	m.setItems(nil)
	check("no answer", 0)

	// The picks of an owner that leaves.
	m.push(core.Item{Kind: core.AddTool, Names: []string{"lomp"}})
	m.setPicks([]core.PickAnswer{{Tool: "lomp", Key: "x", Value: "pondview"}}, nil)
	check("the pick of an added tool", 1, core.PickAnswer{Tool: "lomp", Key: "x", Value: "pondview"})
	m.setItems(nil)
	check("the owner leaves", 0)
}
