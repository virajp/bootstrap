package cli

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// pickApp is an app with <stdin>, on a terminal when <terminal>.
func pickApp(stdin string, terminal, json bool) (*app, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	a := &app{stdin: strings.NewReader(stdin), stdout: &stdout, stderr: &stderr,
		getenv: func(string) string { return "" }, terminal: terminal, json: json}
	return a, &stdout, &stderr
}

var (
	twoCands = values.Pick{Owner: "o", Key: "defaults.features.f", From: "features.f", Candidates: []string{"a", "b"}}
	macSide  = core.Side{Mac: true, Root: "/r", Values: "/r/macos.toml", Pwd: "/r"}
	repoSide = core.Side{Root: "/r", Values: "/r/.config/bootstrap", Pwd: "/r"}
	oneCand  = values.Pick{Owner: "o", Key: "defaults.features.g", From: "features.g", Candidates: []string{"a"}}
)

// On a terminal, one question for each pick with 2 or more candidates, asked
// again for an answer that is not a candidate.
func TestAskPicksTerminal(t *testing.T) {
	wrong := oneCand
	wrong.Tool = "z"
	a, stdout, _ := pickApp("c\nb\n", true, false)
	got, code := a.askPicks([]values.Pick{twoCands, wrong}, opts{})
	if code != fail.OK {
		t.Fatalf("code = %d", code)
	}
	want := []core.PickAnswer{{Tool: "o", Key: "defaults.features.f", Value: "b"}, {Tool: "o", Key: "defaults.features.g", Value: ""}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("answers = %+v, want %+v", got, want)
	}
	q := "? Which tool is the default for defaults.features.f of o? (a, b) "
	if n := strings.Count(stdout.String(), q); n != 2 {
		t.Errorf("the question shows %d times, want 2:\n%s", n, stdout.String())
	}
	if strings.Contains(stdout.String(), "defaults.features.g of o?") {
		t.Errorf("a pick with 1 candidate is asked:\n%s", stdout.String())
	}
}

// An empty answer picks none.
func TestAskPicksEmpty(t *testing.T) {
	a, _, _ := pickApp("\n", true, false)
	got, code := a.askPicks([]values.Pick{twoCands}, opts{})
	if code != fail.OK || len(got) != 0 {
		t.Errorf("answers = %+v, code %d, want none", got, code)
	}
}

// With --yes, nothing is asked: a wrong pick goes, and the line tells how to
// set the pick.
func TestAskPicksYes(t *testing.T) {
	wrong := twoCands
	wrong.Tool = "z"
	a, stdout, _ := pickApp("b\n", true, false)
	got, _ := a.askPicks([]values.Pick{twoCands, wrong}, opts{yes: true})
	want := []core.PickAnswer{{Tool: "o", Key: "defaults.features.f", Value: ""}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("answers = %+v, want %+v", got, want)
	}
	if stdout.Len() != 0 {
		t.Errorf("a question with --yes:\n%s", stdout.String())
	}
	a, _, stderr := pickApp("", false, false)
	a.pickLines(macSide, []values.Pick{twoCands, oneCand})
	line := `defaults.features.f of o has no pick - set f = "a" in the table [tools.o.defaults.features] of macos.toml, or press e on o in bootstrap mac tui (the candidates are "a" and "b")`
	if !strings.Contains(stderr.String()+stdout.String(), line) {
		t.Errorf("no line %q in:\n%s", line, stderr.String())
	}
	if strings.Contains(stderr.String(), "defaults.features.g") {
		t.Errorf("a line for a pick with 1 candidate:\n%s", stderr.String())
	}
}

// With --json, the line is a warning of the envelope.
func TestPickLinesJSON(t *testing.T) {
	a, _, _ := pickApp("", false, true)
	a.pickLines(repoSide, []values.Pick{twoCands})
	a.pickLines(macSide, []values.Pick{twoCands})
	if len(a.warnings) != 2 ||
		a.warnings[0].Message != `defaults.features.f of o has no pick - run bootstrap config set tools.o.defaults.features.f <candidate> (the candidates are "a" and "b")` ||
		!strings.Contains(a.warnings[1].Message, `set f = "a" in the table [tools.o.defaults.features] of macos.toml`) {
		t.Errorf("warnings = %+v", a.warnings)
	}
}

// An answer that is not a candidate, or that names no { from } choice, is
// code 2; an empty answer and a candidate pass.
func TestCheckPicks(t *testing.T) {
	picks := []values.Pick{twoCands}
	ok := []core.PickAnswer{{Tool: "o", Key: "defaults.features.f", Value: "b"}, {Tool: "o", Key: "defaults.features.f", Value: ""}}
	if err := core.CheckPicks(picks, ok); err != nil {
		t.Errorf("err = %v", err)
	}
	for _, ans := range []core.PickAnswer{{Tool: "o", Key: "defaults.features.f", Value: "z"}, {Tool: "o", Key: "x", Value: "a"}} {
		if err := core.CheckPicks(picks, []core.PickAnswer{ans}); fail.CodeOf(err) != fail.Usage {
			t.Errorf("%+v: code %d, want 2", ans, fail.CodeOf(err))
		}
	}
}
