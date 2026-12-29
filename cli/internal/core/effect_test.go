package core

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

func TestEffect(t *testing.T) {
	sd := macFixture(t, "format = 3\n[tools.a]\n[tools.b]\n")
	st, err := Open(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	// A removal takes the dependency with no table that no tool needs; the
	// values file does not change.
	e, err := st.Effect([]Item{{Kind: RemoveTool, Names: []string{"b"}}})
	if err != nil {
		t.Fatal(problems(err))
	}
	if got := sortedKeys(e.Removed); !reflect.DeepEqual(got, []string{"b", "e"}) || len(e.Added) != 0 || len(e.Unneeded) != 0 {
		t.Errorf("removed %v added %v unneeded %v", got, sortedKeys(e.Added), e.Unneeded)
	}
	// An add after the removal: b starts with an empty table, e stays the
	// dependency that it was, and no tool is a removed tool (D9).
	e, err = st.Effect([]Item{{Kind: RemoveTool, Names: []string{"b"}}, {Kind: AddTool, Names: []string{"b"}}})
	if err != nil {
		t.Fatal(problems(err))
	}
	if !reflect.DeepEqual(sortedKeys(e.Added), []string{"b"}) || !reflect.DeepEqual(sortedKeys(e.Direct), []string{"b"}) || len(e.Removed) != 0 {
		t.Errorf("added %v direct %v removed %v", sortedKeys(e.Added), sortedKeys(e.Direct), sortedKeys(e.Removed))
	}
	// A new tool: it is direct, its dependency is not.
	st, err = Open(macFixture(t, "format = 3\n[tools.a]\n"))
	if err != nil {
		t.Fatal(problems(err))
	}
	if e, err = st.Effect([]Item{{Kind: AddTool, Names: []string{"b"}}}); err != nil {
		t.Fatal(problems(err))
	}
	if !reflect.DeepEqual(sortedKeys(e.Added), []string{"b", "e"}) || !reflect.DeepEqual(sortedKeys(e.Direct), []string{"b"}) {
		t.Errorf("added %v direct %v", sortedKeys(e.Added), sortedKeys(e.Direct))
	}
	// The problem of an item that Plan refuses.
	if _, err := st.Effect([]Item{{Kind: AddTool, Names: []string{"b"}}, {Kind: RemoveTool, Names: []string{"e"}}}); !slices.Equal(problems(err), []string{"e is needed by b - remove b first"}) {
		t.Errorf("problems %q", problems(err))
	}
}

// TestEffectReasons: an item with nothing to add has the reason that Plan gives. A
// pack that gives a table to a dependency of another item has something to add.
func TestEffectReasons(t *testing.T) {
	for _, c := range []struct {
		name  string
		items []Item
		want  []string
	}{
		{"a tool of the file", []Item{{Kind: AddTool, Names: []string{"a"}}}, []string{"a is already selected"}},
		{"a new tool", []Item{{Kind: AddTool, Names: []string{"b"}}}, nil},
		{"the same tool again", []Item{{Kind: AddTool, Names: []string{"b"}}, {Kind: AddTool, Names: []string{"b"}}}, []string{"b is already selected"}},
		{"a table for a dependency", []Item{{Kind: AddTool, Names: []string{"b"}}, {Kind: AddTool, Names: []string{"e"}}}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := macFixture(t, "format = 3\n[tools.a]\n")
			(&fakeSync{}).install(t, sd)
			st, err := Open(sd)
			if err != nil {
				t.Fatal(problems(err))
			}
			e, err := st.Effect(c.items)
			if err != nil {
				t.Fatal(problems(err))
			}
			p, err := Plan(sd, List{Items: c.items}, Options{DryRun: true})
			if err != nil {
				t.Fatal(problems(err))
			}
			if !slices.Equal(e.Reasons, c.want) || !slices.Equal(p.Reasons, c.want) {
				t.Errorf("the effect %q, the plan %q, want %q", e.Reasons, p.Reasons, c.want)
			}
		})
	}
}

// TestEffectTools: the tables of an effect are the tables of the file that Plan
// writes for the same items.
func TestEffectTools(t *testing.T) {
	const keys = "[defaults]\nlabel = \"plain\"\nshades = []\n[defaults.lamp]\nsize = \"small\"\n"
	value := Item{Kind: SetValue, Names: []string{"m"}, Key: "lamp.size", Value: "large"}
	hues := Item{Kind: AddPack, Names: []string{"hues"}, Projects: []string{"web"}}
	rm, add := Item{Kind: RemoveTool, Names: []string{"m"}}, Item{Kind: AddTool, Names: []string{"m"}}
	for _, c := range []struct {
		name  string
		items []Item
		tool  string
		want  string
	}{
		{"no item", nil, "m", `{"label":"mine","shades":["red"]}`},
		{"a pack", []Item{hues}, "m", `{"label":"mine","shades":["red","blue"]}`},
		{"a value", []Item{value}, "m", `{"label":"mine","lamp":{"size":"large"},"shades":["red"]}`},
		{"a removed tool", []Item{rm}, "m", `null`},
		{"a new table", []Item{rm, add}, "m", `{}`},
		{"a new table with a pack", []Item{rm, add, hues}, "m", `{"label":"pack","shades":["red","blue"]}`},
		{"a value of a removed table", []Item{value, rm, add}, "m", `{}`},
		{"a replace", []Item{{Kind: Replace, Old: "old", New: "new"}}, "new", `{"env":["ci"]}`},
		{"a new tool", []Item{{Kind: AddTool, Names: []string{"new"}}}, "new", `{}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := fixture(t, source.Repo, map[string]string{
				"m": configKeys + keys, "top": configKeys, "old": configKeys + "parent = \"top\"\n", "new": configKeys + "parent = \"top\"\n",
			}, "[pack.base]\n[pack.hues]\nm = { label = \"pack\", shades = [ \"red\", \"blue\" ] }\n",
				"format = 4\n[tools.m]\nlabel = \"mine\"\nshades = [ \"red\" ]\n[tools.old]\nenv = [ \"ci\" ]\n")
			addText(t, values.RepoFile(sd.Values), webTable)
			scripts := filepath.Join(sd.Clone, "repo/tools/new/scripts")
			if err := os.MkdirAll(scripts, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(scripts, "migrate-old"), []byte("#!/bin/sh\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			(&fakeSync{}).install(t, sd)
			st, err := Open(sd)
			if err != nil {
				t.Fatal(problems(err))
			}
			e, err := st.Effect(c.items)
			if err != nil {
				t.Fatal(problems(err))
			}
			if got := source.JSON(e.Tools.Get(c.tool)); got != c.want {
				t.Errorf("the table %s, want %s", got, c.want)
			}
			p, err := Plan(sd, List{Items: c.items}, Options{DryRun: true})
			if err != nil {
				t.Fatal(problems(err))
			}
			raw, err := decodeTOML(p.Next)
			if err != nil {
				t.Fatal(err)
			}
			if want := raw.Get("tools"); !source.Equal(e.Tools, want) {
				t.Errorf("the tables %s, the plan %s", source.JSON(e.Tools), source.JSON(want))
			}
		})
	}
}

// TestToolTables: the tables after a list have its edits and its links. A list that
// CheckList refuses gives its problem.
func TestToolTables(t *testing.T) {
	sd := configFixture(t, webTable+"[projects.api]\nfolder = \"api\"\n", webLink)
	l := List{Config: []ConfigEdit{set(ToolValues, int64(4), "tools", "m", "count")}, Links: []Link{{Tool: "m", Projects: []string{"api"}}}}
	got, err := ToolTables(sd, l)
	if err != nil {
		t.Fatal(problems(err))
	}
	if s := source.JSON(got.Get("m")); s != `{"count":4,"projects":["web","api"]}` {
		t.Errorf("the table %s", s)
	}
	l.Config = []ConfigEdit{set(ToolValues, "huge", "tools", "m", "mode")}
	got, err = ToolTables(sd, l)
	if err == nil || err.Error() != CheckList(sd, l).Error() {
		t.Fatalf("a wrong choice: %v", err)
	}
	// The tables have the edits and the links of the refused list.
	if s := source.JSON(got.Get("m")); s != `{"mode":"huge","projects":["web","api"]}` {
		t.Errorf("the table of a refused list %s", s)
	}
}

// TestCommandText: config set reads the text as the value again: it writes the file
// that the edit writes. No text is a flag for the command line.
func TestCommandText(t *testing.T) {
	const none = "no text"
	for _, c := range []struct {
		val  any
		path []string
		want string
	}{
		{"off", []string{"mode"}, "off"},
		{"true", []string{"mode"}, "true"},
		{"", []string{"mode"}, ""},
		{"-x", []string{"mode"}, none},
		{"true", []string{"files", "key"}, `"true"`},
		{"plain", []string{"files", "key"}, "plain"},
		{"-x", []string{"files", "key"}, `"-x"`},
		{int64(-3), []string{"files", "key"}, " -3"},
		{-2.5, []string{"files", "key"}, " -2.5"},
		{true, []string{"strict"}, "true"},
		{int64(3), []string{"count"}, "3"},
		{int64(-3), []string{"count"}, none},
		{[]any{"a", "-b"}, []string{"items"}, `["a","-b"]`},
		{"x", []string{"items"}, none}, // core refuses this edit too.
		{map[string]any{"a": int64(-1)}, []string{"files"}, `{"a":-1}`},
	} {
		sd := configFixture(t, webTable, webLink)
		st, err := Open(sd)
		if err != nil {
			t.Fatal(problems(err))
		}
		e := set(ToolValues, c.val, append([]string{"tools", "m"}, c.path...)...)
		got, ok := st.CommandText(e)
		if !ok {
			got = none
		}
		if got != c.want {
			t.Errorf("%v at %v: %q, want %q", c.val, c.path, got, c.want)
		}
		if !ok {
			continue
		}
		if strings.HasPrefix(got, "-") {
			t.Errorf("%v at %v: the command line reads %q as a flag", c.val, c.path, got)
		}
		rules := (&PlanResult{Side: sd, Next: st.Cur}).configRules(st.Sel.Idx)
		rules.selected = func(*source.Index) ([]string, error) { return st.Sel.Tools, nil }
		next := func(v configValue) string {
			var out string
			rules.write = func(_ ConfigFile, text []byte, _ bool, _ string) { out = string(text) }
			if _, err := rules.set(ConfigKey{File: e.File, Path: e.Path, Text: e.Key()}, v); err != nil {
				t.Errorf("%v at %v: %v", c.val, c.path, problems(err))
			}
			return out
		}
		if a, b := next(configValue{val: c.val}), next(configValue{cli: true, text: got}); a != b {
			t.Errorf("%v at %v: the edit writes\n%s\nthe command writes\n%s", c.val, c.path, a, b)
		}
	}
}

// TestCommandTextOwnPack: the text of an own pack is its JSON, which config set reads
// as the same pack.
func TestCommandTextOwnPack(t *testing.T) {
	st, err := Open(configFixture(t, "", ""))
	if err != nil {
		t.Fatal(problems(err))
	}
	pack := map[string]any{"description": "The house.", "m": map[string]any{"count": int64(3), "items": []any{"a"}}, "n": map[string]any{}}
	const want = `{"description":"The house.","m":{"count":3,"items":["a"]},"n":{}}`
	if got, ok := st.CommandText(set(OwnPacks, pack, "pack", "acme")); !ok || got != want {
		t.Errorf("the text %q, %v, want %q", got, ok, want)
	}
	if got, ok := st.CommandText(set(OwnPacks, map[string]any{}, "pack", "acme")); !ok || got != "{}" {
		t.Errorf("an empty pack: %q, %v", got, ok)
	}
}

// TestConfigKeys: the keys of a values file, with the edits of a StateOf state, a file
// that is not there, and a file with a problem.
func TestConfigKeys(t *testing.T) {
	sd := configFixture(t, webTable, "")
	keys := func(st *State, f ConfigFile) string {
		t.Helper()
		o, err := st.ConfigKeys(f)
		if err != nil {
			t.Fatal(problems(err))
		}
		return strings.Join(o.Keys(), " ")
	}
	st, err := Open(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	if got := keys(st, ReleaseLevels) + "|" + keys(st, OwnPacks); got != "|" {
		t.Errorf("files that are not there: %q", got)
	}
	if o, err := st.ConfigKeys(RepoValues); err != nil || !o.Has("projects") {
		t.Errorf("repo.toml: %v", err)
	}
	next, err := StateOf(st, List{Config: []ConfigEdit{set(OwnPacks, map[string]any{}, "pack", "acme"), set(ReleaseLevels, "MINOR", "web")}})
	if err != nil {
		t.Fatal(problems(err))
	}
	if got := keys(next, OwnPacks); got != "pack" {
		t.Errorf("a new own pack: %q", got)
	}
	if o, err := next.ConfigKeys(ReleaseLevels); err != nil || o.Get("web") != "MINOR" {
		t.Errorf("a new level: %v", err)
	}
	for _, text := range []string{"web = \"HUGE\"\n", "web = \n"} {
		if err := os.WriteFile(values.ReleasesFile(sd.Values), []byte("format = 4\n"+text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := st.ConfigKeys(ReleaseLevels); err == nil {
			t.Errorf("%q has no problem", text)
		}
	}
}
