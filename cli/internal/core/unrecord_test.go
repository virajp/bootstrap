package core

import (
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// TestPlanUnrecord: a removed record leaves the packs list of its project, and
// no tool leaves with it. A record that is not there is no problem.
func TestPlanUnrecord(t *testing.T) {
	two := "[projects.web]\nfolder = \"web\"\npacks = [ \"inner\", \"base\" ]\n"
	one := "[projects.web]\nfolder = \"web\"\npacks = [ \"inner\" ]\n"
	web := []Record{{"inner", "web"}}
	for _, c := range []struct {
		name, repo string
		list       List
		want, gone string // A text that repo.toml has, and one that it does not have.
		note       string // Empty: no change of repo.toml.
	}{
		{"one of two", two, List{Unrecord: web}, `packs = [ "base" ]`, "inner", "remove the record of the pack inner on the project web"},
		{"the last one", one, List{Unrecord: web}, "[projects.web]\nfolder = \"web\"\n", "packs", "remove the record of the pack inner on the project web"},
		{"no record", webTable, List{Unrecord: web}, "", "", ""},
		{"no project", "", List{Unrecord: web}, "", "", ""},
		{"a record of an edit of the same list", webTable, List{
			Config:   []ConfigEdit{set(RepoValues, []any{"inner", "base"}, "projects", "web", "packs")},
			Unrecord: web,
		}, `packs = [ "base" ]`, "inner", "set repo.projects.web.packs; remove the record of the pack inner on the project web"},
		{"a new record of the same pack", one, List{
			Projects: []projects.Project{{Name: "api", Folder: "api"}},
			Items:    []Item{{Kind: AddPack, Names: []string{"inner"}, Projects: []string{"api"}}},
			Unrecord: web,
		}, "folder = \"api\"\npacks = [ \"inner\" ]", "folder = \"web\"\npacks", "add the projects api; remove the record of the pack inner on the project web; record the pack inner on the project api"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := configFixture(t, c.repo, "[tools.m]\n")
			(&fakeSync{}).install(t, sd)
			p, err := Plan(sd, c.list, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			ch := changeOf(p, values.RepoFile(sd.Values))
			if c.note == "" {
				if len(p.Changes) != 0 {
					t.Errorf("changes %+v", p.Changes)
				}
				return
			}
			if ch == nil {
				t.Fatal("no change of repo.toml")
			}
			if !strings.Contains(string(ch.Content), c.want) || strings.Contains(string(ch.Content), c.gone) || ch.Note != c.note {
				t.Errorf("note %q\n%s", ch.Note, ch.Content)
			}
			if !strings.Contains(string(p.Next), "[tools.m]") {
				t.Errorf("a tool left:\n%s", p.Next)
			}
		})
	}
}

// TestUnrecordState: StateOf, CheckList and the items of the list see the
// removed records.
func TestUnrecordState(t *testing.T) {
	sd := configFixture(t, "[projects.web]\nfolder = \"web\"\npacks = [ \"acme\" ]\n", "[tools.m]\n[tools.d]\n")
	addText(t, values.PacksFile(sd.Values), "[pack.acme]\nm = {}\n")
	(&fakeSync{}).install(t, sd)
	before := snapshot(sd)
	gone := []ConfigEdit{unset(OwnPacks, "pack", "acme")}
	rec := []Record{{"acme", "web"}}
	if err := CheckList(sd, List{Config: gone}); err == nil || !strings.Contains(err.Error(), "is in the packs of the projects web") {
		t.Errorf("a recorded pack: %v", err)
	}
	if err := CheckList(sd, List{Config: gone, Unrecord: rec}); err != nil {
		t.Errorf("with the record removed: %v", problems(err))
	}
	st, err := Open(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	out, err := StateOf(st, List{Unrecord: rec})
	if err != nil {
		t.Fatal(problems(err))
	}
	if _, ok := lookup(out.Raw, []string{"projects", "web", "packs"}); ok {
		t.Error("StateOf keeps the record")
	}
	// A tool that only the removed record needed is not needed now.
	items := []Item{{Kind: RemoveTool, Names: []string{"d"}}}
	for _, c := range []struct {
		rec  []Record
		want []string
	}{{nil, nil}, {rec, []string{"m"}}} {
		p, err := Plan(sd, List{Items: items, Unrecord: c.rec}, Options{})
		if err != nil {
			t.Fatal(problems(err))
		}
		at, err := StateOf(st, List{Unrecord: c.rec})
		if err != nil {
			t.Fatal(problems(err))
		}
		e, err := at.Effect(items)
		if err != nil {
			t.Fatal(problems(err))
		}
		if !slices.Equal(p.Unneeded, c.want) || !slices.Equal(e.Unneeded, c.want) {
			t.Errorf("%v: unneeded %q, effect %q, want %q", c.rec, p.Unneeded, e.Unneeded, c.want)
		}
	}
	if !same(before, snapshot(sd)) {
		t.Error("a file changed")
	}
	// The Mac has no records.
	mac := fixture(t, source.Macos, map[string]string{"a": ""}, "[pack.base]\na = { required = true }\n", "format = 4\n[tools.a]\n")
	(&fakeSync{}).install(t, mac)
	if p, err := Plan(mac, List{Unrecord: rec}, Options{}); err != nil || len(p.Changes) != 0 {
		t.Errorf("mac: %v %+v", problems(err), p.Changes)
	}
}
