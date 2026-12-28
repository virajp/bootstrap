package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// depFixture is a Mac side with the values <tables>. a is required. x needs
// y, y needs z, and z needs n, which is not selectable. w needs z. l1 and l2
// are alternatives of p, and l1 needs y. The pack kit has y and w.
func depFixture(t *testing.T, tables string) Side {
	t.Helper()
	sd := fixture(t, source.Macos, map[string]string{
		"a":  "",
		"x":  "depends = [ \"y\" ]\n",
		"y":  "depends = [ \"z\" ]\n[defaults]\nlist = []\n[questions.k]\nquestion = \"K?\"\n",
		"z":  "depends = [ \"n\" ]\n",
		"n":  "selectable = false\n",
		"w":  "depends = [ \"z\" ]\n",
		"p":  "",
		"l1": "parent = \"p\"\ndepends = [ \"y\" ]\n",
		"l2": "parent = \"p\"\n",
	}, "[pack.base]\na = { required = true }\n[pack.kit]\ny = { list = [ \"i\" ] }\nw = {}\n", "format = 3\n[tools.a]\n"+tables)
	script := filepath.Join(sd.Clone, "macos/tools/l2/scripts/migrate-l1")
	if err := os.MkdirAll(filepath.Dir(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return sd
}

func addTool(names ...string) Item    { return Item{Kind: AddTool, Names: names} }
func removeTool(names ...string) Item { return Item{Kind: RemoveTool, Names: names} }

// The table of each tool, the lines and the removed tools of a change list
// with dependencies (D4 to D9).
func TestDependencies(t *testing.T) {
	const yAnswer = "[tools.y]\nk = \"1\"\n"
	leaves := func(names ...string) []string {
		var out []string
		for _, n := range names {
			out = append(out, "remove "+n+" (a dependency that no tool needs)")
		}
		return out
	}
	for _, c := range []struct {
		name, tables string
		items        []Item
		has          []string // The tables of the new file, without a.
		notes        []string
		removed      []string // Effect.Removed.
		dropped      string   // The tools whose removal script runs.
		added        []string // Effect.Added, the tools whose questions show.
		unneeded     []string
		reasons      []string
	}{
		{name: "D4: a new dependency has no table", items: []Item{addTool("x")}, has: []string{"x"},
			notes: []string{"select z (a dependency)", "select y (a dependency)", "select x"}, added: []string{"x", "y", "z"}},
		{name: "D4: a pack gives a table to a member that is only a dependency", tables: "[tools.x]\n[tools.w]\n",
			items: []Item{{Kind: AddPack, Names: []string{"kit"}}}, has: []string{"w", "x", "y"},
			notes: []string{"select y", `add "i" to y.list`}, added: []string{"y"}},
		{name: "D5: a removal keeps the table of a dependency", tables: "[tools.x]\n[tools.y]\n[tools.z]\n",
			items: []Item{removeTool("x")}, has: []string{"y", "z"}, notes: []string{"remove x"},
			removed: []string{"x"}, dropped: "x", unneeded: []string{"y"}},
		{name: "D6: a tool that only an unneeded tool needs shows after the removal of that tool", tables: "[tools.y]\n[tools.z]\n",
			items: []Item{removeTool("y")}, has: []string{"z"}, notes: []string{"remove y"},
			removed: []string{"y"}, dropped: "y", unneeded: []string{"z"}},
		{name: "D6: a tool that is unneeded since before, and no tool that no tool names", tables: "[tools.z]\n[tools.p]\n[tools.l2]\n",
			items: []Item{removeTool("l2")}, has: []string{"p", "z"}, notes: []string{"remove l2"},
			removed: []string{"l2"}, dropped: "l2", unneeded: []string{"z"}},
		{name: "D6: not a tool that the list adds", tables: "[tools.x]\n", items: []Item{removeTool("x"), addTool("y")},
			has: []string{"y"}, notes: []string{"remove x", "select y"}, removed: []string{"x"}, dropped: "x", added: []string{"y"}},
		{name: "D6: only for a removal", tables: "[tools.z]\n", items: []Item{addTool("p")}, has: []string{"p", "z"},
			notes: []string{"select p"}, added: []string{"p"}},
		{name: "D7: add of a tool that is only a dependency", tables: "[tools.x]\n", items: []Item{addTool("y")},
			has: []string{"x", "y"}, notes: []string{"select y"}, added: []string{"y"}},
		{name: "D7: add of a tool with a table and of a required tool", tables: "[tools.y]\n", items: []Item{addTool("y", "a")},
			has: []string{"y"}, reasons: []string{"y is already selected", "a is already selected"}},
		{name: "D8: a table with an answer makes a tool of the user", tables: "[tools.x]\n" + yAnswer, items: []Item{removeTool("x")},
			has: []string{"y"}, notes: []string{"remove x"}, removed: []string{"x"}, dropped: "x", unneeded: []string{"y"}},
		{name: "D9: a chain with no table leaves", tables: "[tools.x]\n", items: []Item{removeTool("x")},
			notes: append([]string{"remove x"}, leaves("y", "z")...), removed: []string{"x", "y", "z"}, dropped: "n x y z"},
		{name: "D9: a dependency that another tool needs stays", tables: "[tools.x]\n[tools.w]\n", items: []Item{removeTool("x")},
			has: []string{"w"}, notes: append([]string{"remove x"}, leaves("y")...), removed: []string{"x", "y"}, dropped: "x y"},
		{name: "D9: add then remove leaves no trace", items: []Item{addTool("x"), removeTool("x")}},
		{name: "D9: a pack then a removal of its member", items: []Item{{Kind: AddPack, Names: []string{"kit"}}, removeTool("y")},
			has: []string{"w"}, notes: []string{"select z (a dependency)", "select w"}, added: []string{"w", "z"}},
		{name: "D9: a later item needs the dependency again", tables: "[tools.x]\n", items: []Item{removeTool("x"), addTool("w")},
			has: []string{"w"}, notes: append(append([]string{"remove x"}, leaves("y")...), "select w"),
			removed: []string{"x", "y"}, dropped: "x y", added: []string{"w"}},
		{name: "D9: a later item names the removed tool again", tables: "[tools.x]\nk = 1\n", items: []Item{removeTool("x"), addTool("x")},
			has: []string{"x"}, notes: []string{"remove x", "select x"}, added: []string{"x"}},
		{name: "D9: a removed table of a tool that comes back as a dependency", tables: "[tools.x]\n[tools.y]\n",
			items: []Item{removeTool("x", "y"), addTool("x")}, has: []string{"x"},
			notes: []string{"remove x", "remove y", "select y (a dependency)", "select x"}, added: []string{"x", "y"}},
		{name: "D9: a removed table of a tool that comes back as a dependency and leaves again", tables: "[tools.x]\n[tools.y]\n",
			items: []Item{removeTool("x", "y"), addTool("x"), removeTool("x")},
			notes: append([]string{"remove x", "remove y"}, leaves("z")...), removed: []string{"x", "y", "z"}, dropped: "n x y z"},
		{name: "D9: the same, and it comes back again", tables: "[tools.x]\n[tools.y]\n",
			items: []Item{removeTool("x", "y"), addTool("x"), removeTool("x"), addTool("x")}, has: []string{"x"},
			notes: []string{"remove x", "remove y", "select y (a dependency)", "select x"}, added: []string{"x", "y"}},
		{name: "a removal that names a dependency with no table", tables: "[tools.x]\n", items: []Item{removeTool("y", "x")},
			notes: append([]string{"remove y", "remove x"}, leaves("z")...), removed: []string{"x", "y", "z"}, dropped: "n x y z"},
		{name: "a dependency that a later item names has one line", items: []Item{addTool("x"), addTool("z")},
			has: []string{"x", "z"}, notes: []string{"select y (a dependency)", "select x", "select z"}, added: []string{"x", "y", "z"}},
		{name: "replace: the dependency with no table leaves", tables: "[tools.l1]\n[tools.z]\n",
			items: []Item{{Kind: Replace, Old: "l1", New: "l2"}}, has: []string{"l2", "z"},
			notes:   append(append([]string{"remove l1"}, leaves("y")...), "select l2"),
			removed: []string{"l1", "y"}, dropped: "l1 y", added: []string{"l2"}, unneeded: []string{"z"}},
		{name: "replace: the table of a dependency stays", tables: "[tools.l1]\n" + yAnswer,
			items: []Item{{Kind: Replace, Old: "l1", New: "l2"}}, has: []string{"l2", "y"}, notes: []string{"remove l1", "select l2"},
			removed: []string{"l1"}, dropped: "l1", added: []string{"l2"}, unneeded: []string{"y"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := depFixture(t, c.tables)
			(&fakeSync{}).install(t, sd)
			p, err := Plan(sd, List{Items: c.items}, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			raw, err := rawTOML(p.Next, "next")
			if err != nil {
				t.Fatal(err)
			}
			tables := map[string]bool{}
			if o, ok := raw.Get("tools").(*source.Obj); ok {
				for _, k := range o.Keys() {
					tables[k] = k != "a"
				}
			}
			eq := func(what string, got, want []string) {
				t.Helper()
				if !slices.Equal(got, want) {
					t.Errorf("%s = %q, want %q", what, got, want)
				}
			}
			eq("tables", sortedKeys(tables), c.has)
			eq("notes", p.Notes, c.notes)
			eq("reasons", p.Reasons, c.reasons)
			eq("unneeded", p.Unneeded, c.unneeded)
			eq("asked", sortedKeys(p.AskOnly), c.added)
			st, err := Open(sd)
			if err != nil {
				t.Fatal(problems(err))
			}
			e, err := st.Effect(c.items)
			if err != nil {
				t.Fatal(problems(err))
			}
			eq("Effect.Removed", sortedKeys(e.Removed), c.removed)
			eq("Effect.Added", sortedKeys(e.Added), c.added)
			eq("Effect.Unneeded", e.Unneeded, c.unneeded)

			pl := newPlanner(st, &PlanResult{Side: sd}, Options{DryRun: true}, nil)
			for _, it := range c.items {
				if err := pl.item(it); err != nil {
					t.Fatal(problems(err))
				}
			}
			eq("dropped", pl.dropped(), strings.Fields(c.dropped))
		})
	}
}

// D9: a tool that one item adds and a later item removes changes no byte of
// the values file.
func TestAddThenRemove(t *testing.T) {
	sd := depFixture(t, "# mine\n[tools.p]\n")
	(&fakeSync{}).install(t, sd)
	p, err := Plan(sd, List{Items: []Item{addTool("x"), removeTool("x")}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if string(p.Next) != string(p.Cur) || len(p.Changes) != 0 {
		t.Errorf("next:\n%s\nchanges %v", p.Next, p.Changes)
	}
}

// D8: an answer that is only on the change list does not keep a dependency,
// and gives a dependency that stays its table.
func TestDependencyAnswer(t *testing.T) {
	sd := depFixture(t, "[tools.x]\n")
	(&fakeSync{}).install(t, sd)
	answers := []Answer{{Name: "y.k", Value: "1"}}
	p, err := Plan(sd, List{Items: []Item{removeTool("x")}, Answers: answers}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if strings.Contains(string(p.Next), "tools.y") {
		t.Errorf("next:\n%s", p.Next)
	}
	sd = depFixture(t, "")
	(&fakeSync{}).install(t, sd)
	if p, err = Plan(sd, List{Items: []Item{addTool("x")}}, Options{}); err != nil {
		t.Fatal(problems(err))
	}
	if len(p.Pending) != 1 || p.Pending[0].Name() != "y.k" {
		t.Errorf("pending %v", p.Pending)
	}
	if p, err = Plan(sd, List{Items: []Item{addTool("x")}, Answers: answers}, Options{}); err != nil {
		t.Fatal(problems(err))
	}
	if !strings.Contains(string(p.Next), "[tools.y]\nk = \"1\"") || strings.Contains(string(p.Next), "tools.z") {
		t.Errorf("next:\n%s", p.Next)
	}
}

// D9: the removal script of a dependency with no table runs, also with
// selectable = false, and it does not run for a tool that stays selected.
func TestDependencyRemovalScript(t *testing.T) {
	sd := depFixture(t, "[tools.x]\n")
	for _, tool := range []string{"y", "n"} {
		dir := filepath.Join(sd.Clone, "macos/tools", tool, "migrations")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "remove.py"), []byte("#!/usr/bin/env python3\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	(&fakeSync{}).install(t, sd)
	ran := func(items ...Item) []string {
		t.Helper()
		p, err := Plan(sd, List{Items: items}, Options{})
		if err != nil {
			t.Fatal(problems(err))
		}
		return slices.DeleteFunc(slices.Clone(p.Notes), func(n string) bool { return !strings.HasPrefix(n, "run ") })
	}
	if got := ran(removeTool("x")); len(got) != 2 || !strings.Contains(got[0], "/n/") || !strings.Contains(got[1], "/y/") {
		t.Errorf("remove x: %q", got)
	}
	for _, items := range [][]Item{{removeTool("x"), addTool("x")}, {removeTool("x"), addTool("y")}} {
		if got := ran(items...); len(got) != 0 {
			t.Errorf("%v: %q", items, got)
		}
	}
}

// D6: a member of a pack that a project records is needed, also a member of
// a nested pack and of an own pack. A recorded pack that is unknown or not
// valid is skipped with no message.
func TestUnneededRecorded(t *testing.T) {
	const keys = "default_envs = [ \"dev\" ]\nroot_only = false\n"
	sd := fixture(t, source.Repo, map[string]string{
		"a": keys + "depends = []\n",
		"x": keys + "depends = [ \"u\", \"v\", \"w\", \"y\" ]\n",
		"u": keys + "depends = []\n", "v": keys + "depends = []\n", "w": keys + "depends = []\n", "y": keys + "depends = []\n",
	}, "[pack.base]\na = { required = true }\n[pack.outer]\n\"pack:inner\" = {}\nu = {}\n[pack.inner]\nv = {}\n",
		"format = 4\n[tools.a]\n[tools.u]\n[tools.v]\n[tools.w]\n[tools.x]\n[tools.y]\n")
	(&fakeSync{}).install(t, sd)
	write := func(p, text string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const repoTOML = "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n[projects.web]\nfolder = \"web\"\n"
	for _, c := range []struct {
		name, packs, own string
		items            []Item
		want             []string
	}{
		{"no record", "", "", nil, []string{"u", "v", "w", "y"}},
		{"a nested pack", "packs = [ \"outer\" ]\n", "", nil, []string{"w", "y"}},
		{"an own pack, an unknown pack and a pack that is not valid", "packs = [ \"mine\", \"gone\", \"bad\" ]\n",
			"[pack.mine]\nw = {}\n[pack.bad]\nnope = {}\ny = {}\n", nil, []string{"u", "v", "y"}},
		{"a pack that the same list records", "", "", []Item{{Kind: AddPack, Names: []string{"inner"}, Projects: []string{"web"}}}, []string{"u", "w", "y"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			write(values.RepoFile(sd.Values), repoTOML+c.packs)
			write(values.PacksFile(sd.Values), c.own)
			items := append(slices.Clone(c.items), removeTool("x"))
			p, err := Plan(sd, List{Items: items}, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			if !slices.Equal(p.Unneeded, c.want) {
				t.Errorf("unneeded %q, want %q", p.Unneeded, c.want)
			}
			if len(p.Warnings) != 0 && c.items == nil {
				t.Errorf("warnings %q", p.Warnings)
			}
		})
	}
	if got, want := UnneededLine(sd, "u"), "u stays: no other tool needs it - run bootstrap remove tool u to remove it"; got != want {
		t.Errorf("line %q, want %q", got, want)
	}
	if got, want := UnneededLine(Side{Mac: true}, "u"), "u stays: no other tool needs it - run bootstrap mac remove tool u to remove it"; got != want {
		t.Errorf("line %q, want %q", got, want)
	}
}
