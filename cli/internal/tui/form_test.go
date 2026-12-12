package tui

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/textinput"

	"github.com/virajp/bootstrap/cli/internal/questions"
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
