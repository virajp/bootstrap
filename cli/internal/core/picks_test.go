package core

import (
	"io"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// pickFixture is a Mac side with the owner o of the { from } choice
// defaults.features.f, the keys <defaults> of its table
// [defaults.defaults.features], and the tools a, b and g: a and b contribute
// to the from path, and g gives the pick "a" in its contribution. A sync, a
// removal script and a migrate script fail the test.
func pickFixture(t *testing.T, defaults, text, overrides string) Side {
	t.Helper()
	t.Setenv("BOOTSTRAP_CACHE", t.TempDir())
	gives := func(n string) string { return "parent = \"x\"\n[contributes.o.features.f." + n + "]\nx = \"1\"\n" }
	sd := fixture(t, source.Macos, map[string]string{
		"o": "[defaults.defaults.features]\n" + defaults + "\n[choices]\n\"defaults.features.f\" = { from = \"features.f\" }\n",
		"a": gives("a"),
		"b": gives("b"),
		"g": "[contributes.o.defaults.features]\nf = \"a\"\n",
		"x": "",
	}, "[pack.base]\nx = { required = true }\n", "format = 4\n"+text)
	if overrides != "" {
		writeTest(t, values.OverridesPath(sd.Values), overrides)
	}
	old := frontEnd
	t.Cleanup(func() { frontEnd = old })
	frontEnd = func(bool) FrontEnd {
		return func([]string, io.Writer, io.Writer) ([]target.Planned, []report.Result, fail.Code) {
			t.Error("PicksOf ran a sync")
			return nil, nil, fail.OK
		}
	}
	return sd
}

func TestPicksOf(t *testing.T) {
	const key = "defaults.features.f"
	const both = "[tools.a]\n[tools.b]\n"
	const pickB = "[tools.o.defaults.features]\nf = \"b\"\n"
	ab := []string{"a", "b"}
	removeB := []Item{{Kind: RemoveTool, Names: []string{"b"}}}
	answer := func(v string) []PickAnswer { return []PickAnswer{{Tool: "o", Key: key, Value: v}} }
	for _, c := range []struct {
		name, defaults, text, overrides string
		list                            List
		tool                            string
		cands                           []string
		set, over                       bool
	}{
		{name: "missing", text: "[tools.o]\n" + both, cands: ab},
		{name: "set in the values file", text: pickB + both, tool: "b", cands: ab, set: true},
		{name: "set by a default", defaults: `f = "b"`, text: "[tools.o]\n" + both, tool: "b", cands: ab, set: true},
		{name: "set by a contribution", text: "[tools.o]\n[tools.g]\n" + both, tool: "a", cands: ab, set: true},
		{name: "an empty pick wins over a default", defaults: `f = "b"`, text: "[tools.o.defaults.features]\nf = \"\"\n" + both, cands: ab},
		{name: "wrong", text: pickB + "[tools.a]\n", tool: "b", cands: []string{"a"}, set: true},
		{name: "the one candidate of the merge", text: "[tools.o]\n[tools.a]\n", tool: "a", cands: []string{"a"}},
		{name: "the one candidate, set", text: strings.Replace(pickB, "b", "a", 1) + "[tools.a]\n", tool: "a", cands: []string{"a"}, set: true},
		{name: "no candidate", text: "[tools.o]\n"},
		{name: "overridden", text: pickB + both, overrides: "[tools.o.defaults.features]\nf = \"a\"\n", tool: "a", cands: ab, set: true, over: true},
		{name: "overridden with no pick", text: pickB + both, overrides: "[tools.o.defaults.features]\nf = \"\"\n", cands: ab, over: true},
		{name: "a tool of the list", text: "[tools.o]\n[tools.a]\n", list: List{Items: []Item{{Kind: AddTool, Names: []string{"b"}}}}, cands: ab},
		{name: "a tool that leaves", text: pickB + both, list: List{Items: removeB}, tool: "b", cands: []string{"a"}, set: true},
		{name: "a replaced tool", text: pickB + "[tools.b]\n", list: List{Items: []Item{{Kind: Replace, Old: "b", New: "a"}}}, tool: "b", cands: []string{"a"}, set: true},
		{name: "an answer", text: "[tools.o]\n" + both, list: List{Picks: answer("b")}, tool: "b", cands: ab, set: true},
		{name: "a cleared wrong pick", text: pickB + both, list: List{Items: removeB, Picks: answer("")}, tool: "a", cands: []string{"a"}},
		{name: "a cleared wrong pick of a default", defaults: `f = "b"`, text: "[tools.o]\n" + both, list: List{Items: removeB, Picks: answer("")}, tool: "a", cands: []string{"a"}},
		{name: "a cleared pick over a default", defaults: `f = "a"`, text: pickB + both, list: List{Picks: answer("")}, tool: "a", cands: ab, set: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := pickFixture(t, c.defaults, c.text, c.overrides)
			bad := "#!/bin/sh\necho 'a script ran' >&2\nexit 2\n"
			writeTest(t, filepath.Join(sd.Clone, "macos", "tools", "b", "migrations", "remove.py"), bad)
			writeTest(t, filepath.Join(sd.Clone, "macos", "tools", "a", "scripts", source.MigratePrefix+"b"), bad)
			got, err := PicksOf(sd, c.list, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			want := []PickState{{Pick: values.Pick{Owner: "o", Key: key, From: "features.f", Tool: c.tool, Candidates: c.cands}, Set: c.set, Overridden: c.over}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
	// An answer that is not a candidate is a problem, as in Plan.
	sd := pickFixture(t, "", "[tools.o]\n"+both, "")
	if _, err := PicksOf(sd, List{Picks: answer("x")}, Options{}); fail.CodeOf(err) != fail.Usage {
		t.Errorf("an answer that is not a candidate: %v", err)
	}
	// With no { from } choice there is no pick.
	if got, err := PicksOf(pickFixture(t, "", both, ""), List{}, Options{}); err != nil || len(got) != 0 {
		t.Errorf("no owner: %+v %v", got, err)
	}
}

// TestPickRules: the picks to ask and to clear, their answers, and the picks
// that the overrides file sets.
func TestPickRules(t *testing.T) {
	pick := func(key, tool string, cands ...string) values.Pick {
		return values.Pick{Owner: "o", Key: key, From: "x", Tool: tool, Candidates: cands}
	}
	missing, wrong := pick("m", "", "a", "b"), pick("w", "z", "a", "b")
	one, none := pick("one", "z", "a"), pick("none", "z")
	over := pick("over", "", "a", "b")
	p := &PlanResult{Picks: []values.Pick{missing, over, one, wrong, none}, Overridden: []values.Pick{over}}
	open := p.OpenPicks()
	if want := []values.Pick{missing, one, wrong, none}; !reflect.DeepEqual(open, want) || len(p.Picks) != 5 {
		t.Errorf("open %+v, want %+v", open, want)
	}
	ask, drop := SplitPicks(open)
	if !reflect.DeepEqual(ask, []values.Pick{missing, wrong}) || !reflect.DeepEqual(drop, []values.Pick{one, none}) {
		t.Errorf("ask %+v, drop %+v", ask, drop)
	}
	for _, c := range []struct {
		given, want []PickAnswer
	}{
		{nil, []PickAnswer{{"o", "one", ""}, {"o", "w", ""}, {"o", "none", ""}}},
		{[]PickAnswer{{"o", "w", "a"}, {"o", "m", ""}}, []PickAnswer{{"o", "one", ""}, {"o", "w", "a"}, {"o", "none", ""}}},
		{[]PickAnswer{{"o", "w", ""}, {"o", "m", "b"}}, []PickAnswer{{"o", "m", "b"}, {"o", "one", ""}, {"o", "w", ""}, {"o", "none", ""}}},
	} {
		if got := PickAnswers(open, c.given); !slices.Equal(got, c.want) {
			t.Errorf("answers of %+v: %+v, want %+v", c.given, got, c.want)
		}
	}
}

// TestMissingPickLine: the line of a pick with no tool. The Mac has no config
// command, so its line names the table of macos.toml (D14).
func TestMissingPickLine(t *testing.T) {
	mac := Side{Mac: true, Root: "/r", Values: "/r/macos.toml", Pwd: "/r"}
	repo := Side{Root: "/r", Values: "/r/.config/bootstrap", Pwd: "/r"}
	pk := values.Pick{Owner: "o", Key: "defaults.features.f", Candidates: []string{"a", "b"}}
	short, set, one := pk, pk, pk
	short.Key, set.Tool, one.Candidates = "f", "z", []string{"a"}
	for _, c := range []struct {
		sd   Side
		pk   values.Pick
		want string
	}{
		{mac, pk, `defaults.features.f of o has no pick - set f = "a" in the table [tools.o.defaults.features] of macos.toml, or press e on o in bootstrap mac tui (the candidates are "a" and "b")`},
		{mac, short, `f of o has no pick - set f = "a" in the table [tools.o] of macos.toml, or press e on o in bootstrap mac tui (the candidates are "a" and "b")`},
		{repo, pk, `defaults.features.f of o has no pick - run bootstrap config set tools.o.defaults.features.f <candidate> (the candidates are "a" and "b")`},
		{mac, set, ""},
		{repo, one, ""},
	} {
		if got := MissingPickLine(c.sd, c.pk); got != c.want {
			t.Errorf("got  %s\nwant %s", got, c.want)
		}
	}
}
