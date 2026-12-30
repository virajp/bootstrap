package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// keepScript gives a script that stops with the item <id> until BOOTSTRAP_KEEP
// has it, and then runs <body>.
func keepScript(id, body string) string {
	return "#!/usr/bin/env python3\nimport json, os, re, sys\n" +
		"if '" + id + "' not in json.loads(os.environ.get('BOOTSTRAP_KEEP', '[]')):\n" +
		"  print(json.dumps({'id': '" + id + "', 'file': 'x.txt', 'question': 'Keep x.txt?'}))\n" +
		"  sys.exit(6)\n" + body
}

func writeScript(t *testing.T, p, text string) {
	t.Helper()
	writeTest(t, p, text)
	if err := os.Chmod(p, 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestPlanKeepRemoval: a removal script stops the plan with its item. The same
// list with Keep does not stop, and puts the id into repo.toml, also after a
// change of the script in that file.
func TestPlanKeepRemoval(t *testing.T) {
	for _, c := range []struct{ name, extra, body, want string }{
		{"no list", "", "", `keep = [ "x-1" ]`},
		{"a list with another id", "[migrations]\nkeep = [ \"old\" ] # mine\n", "", `keep = [ "old", "x-1" ] # mine`},
		{"a script that changes repo.toml", "", "open('.config/bootstrap/repo.toml', 'a').write('# by the script\\n')\n", "# by the script"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := fixture(t, source.Repo, map[string]string{"a": repoTool, "b": repoTool}, "[pack.base]\na = { required = true }\n", "format = 4\n\n[tools.a]\n[tools.b]\n")
			addText(t, values.RepoFile(sd.Values), c.extra)
			before, _ := os.ReadFile(values.RepoFile(sd.Values))
			writeScript(t, filepath.Join(sd.Clone, "repo/tools/b/migrations/remove.py"), keepScript("x-1", c.body))
			(&fakeSync{}).install(t, sd)
			l := List{Items: []Item{{Kind: RemoveTool, Names: []string{"b"}}}}
			p, err := Plan(sd, l, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			if !p.Stopped() || p.Items[0].ID != "x-1" || changeOf(p, values.RepoFile(sd.Values)) != nil {
				t.Fatalf("no stop: %+v, changes %v", p.Items, p.Changes)
			}
			l.Keep = []string{"x-1", "x-1"}
			if p, err = Plan(sd, l, Options{}); err != nil {
				t.Fatal(problems(err))
			}
			if p.Stopped() {
				t.Fatalf("stopped again: %+v", p.Items)
			}
			all := slices.Concat(p.Removal, p.Changes)
			ch := changeOf(p, values.RepoFile(sd.Values))
			if ch == nil || !strings.Contains(ch.Note, "keep x-1") {
				t.Fatalf("no keep change: %+v", all)
			}
			if now, _ := os.ReadFile(values.RepoFile(sd.Values)); string(now) != string(before) {
				t.Errorf("the plan wrote repo.toml:\n%s", now)
			}
			if r := Apply(p, Options{}); r.Code != 0 || r.Err != nil {
				t.Fatalf("apply: %+v", r)
			}
			text, _ := os.ReadFile(values.RepoFile(sd.Values))
			if !strings.Contains(string(text), c.want) || strings.Count(string(text), `"x-1"`) != 1 {
				t.Errorf("no %s in\n%s", c.want, text)
			}
			// The id is there, so the same Keep changes nothing.
			l.Items = nil
			if p, err = Plan(sd, l, Options{}); err != nil || len(p.Changes) != 0 {
				t.Errorf("again: %v, changes %+v", problems(err), p.Changes)
			}
		})
	}
}

// TestPlanKeepMigration: a format step stops, and with Keep the ids go into the
// migrated file of each side.
func TestPlanKeepMigration(t *testing.T) {
	step := func(file, from, to string) string {
		return keepScript("s-1", "p = os.path.join(os.environ['BOOTSTRAP_VALUES'], '"+file+"')\n"+
			"t = open(p).read()\nopen(p, 'w').write(t.replace('format = "+from+"', 'format = "+to+"') + '# migrated\\n')\n")
	}
	t.Run("repo", func(t *testing.T) {
		sd := fixture(t, source.Repo, map[string]string{"a": repoTool}, "[pack.base]\na = { required = true }\n", "format = 4\n\n[tools.a]\n")
		file := values.RepoFile(sd.Values)
		writeTest(t, file, "format = 3\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n")
		writeScript(t, filepath.Join(sd.Clone, "repo/migrations/4.py"), step("repo.toml", "3", "4"))
		(&fakeSync{}).install(t, sd)
		p, err := Plan(sd, List{Init: true}, Options{})
		if err != nil || !p.Stopped() {
			t.Fatalf("no stop: %v", problems(err))
		}
		if p, err = Plan(sd, List{Init: true, AskAll: true, Keep: []string{"s-1"}}, Options{}); err != nil || p.Stopped() {
			t.Fatalf("stopped: %v", problems(err))
		}
		ch := changeOf(p, file)
		if ch == nil {
			t.Fatal("no change of repo.toml")
		}
		for _, w := range []string{"format = 4\n", "# migrated\n", `keep = [ "s-1" ]`} {
			if !strings.Contains(string(ch.Content), w) {
				t.Errorf("no %q in\n%s", w, ch.Content)
			}
		}
		if ch.Note != "run repo/migrations/4.py; migrated; keep s-1" && ch.Note != "migrated; keep s-1" {
			t.Errorf("note %q", ch.Note)
		}
	})
	t.Run("mac", func(t *testing.T) {
		sd := fixture(t, source.Macos, map[string]string{"a": ""}, "[pack.base]\na = { required = true }\n", "format = 3\n\n[tools.a]\n")
		t.Setenv("HOME", sd.Root)
		writeScript(t, filepath.Join(sd.Clone, "macos/migrations/4.py"), step("macos.toml", "3", "4"))
		(&fakeSync{}).install(t, sd)
		p, err := Plan(sd, List{Init: true}, Options{})
		if err != nil || !p.Stopped() {
			t.Fatalf("no stop: %v", problems(err))
		}
		if p, err = Plan(sd, List{Init: true, Keep: []string{"s-1"}}, Options{}); err != nil || p.Stopped() {
			t.Fatalf("stopped: %v", problems(err))
		}
		for _, w := range []string{"format = 4\n", "# migrated\n", `keep = [ "s-1" ]`} {
			if !strings.Contains(string(p.Next), w) {
				t.Errorf("no %q in\n%s", w, p.Next)
			}
		}
		if !slices.Contains(p.Notes, "keep s-1") {
			t.Errorf("notes %q", p.Notes)
		}
	})
}

// TestRemovalAndList: a removal script and the list change the same values
// files. Apply keeps both changes, and a failed sync puts each file back.
func TestRemovalAndList(t *testing.T) {
	const (
		inner   = "[projects.web]\nfolder = \"web\"\npacks = [ \"inner\", \"base\" ]\n"
		addRepo = "p = '.config/bootstrap/repo.toml'\nt = open(p).read()\nopen(p, 'w').write(t.replace('repo_name = \"x\"', 'repo_name = \"script\"') + '# by the script\\n')\n"
	)
	for _, c := range []struct {
		name, body string
		list       List
		file       ConfigFile
		want       []string
		note       string
	}{
		{"a removed record", addRepo, List{Unrecord: []Record{{"inner", "web"}}}, RepoValues,
			[]string{"# by the script", `repo_name = "script"`, `packs = [ "base" ]`}, "remove the record of the pack inner on the project web"},
		{"a config edit", addRepo, List{Config: []ConfigEdit{set(RepoValues, "apps/web", "projects", "web", "folder")}}, RepoValues,
			[]string{"# by the script", `repo_name = "script"`, `folder = "apps/web"`}, "set repo.projects.web.folder"},
		{"the same key", addRepo, List{Config: []ConfigEdit{set(RepoValues, "mine", "repo_name")}}, RepoValues,
			[]string{"# by the script", `repo_name = "mine"`}, "set repo.repo_name"},
		{"the text of the disk", addRepo, List{Config: []ConfigEdit{set(RepoValues, "x", "repo_name")}}, RepoValues,
			[]string{"# by the script", `repo_name = "x"`}, "set repo.repo_name"},
		{"a new project and a record", addRepo, List{
			Projects: []projects.Project{{Name: "api", Folder: "api"}},
			Items:    []Item{{Kind: AddPack, Names: []string{"inner"}, Projects: []string{"api"}}},
		}, RepoValues, []string{"# by the script", `repo_name = "script"`, "[projects.api]", "folder = \"api\"\npacks = [ \"inner\" ]"},
			"add the projects api; record the pack inner on the project api"},
		{"a keep answer too", addRepo, List{Unrecord: []Record{{"inner", "web"}}, Keep: []string{"k-1"}}, RepoValues,
			[]string{"# by the script", `packs = [ "base" ]`, `keep = [ "k-1" ]`}, "remove the record of the pack inner on the project web; keep k-1"},
		{"the own packs", "open('.config/bootstrap/packs.toml', 'a').write('# by the script\\n')\n",
			List{Config: []ConfigEdit{set(OwnPacks, map[string]any{"m": map[string]any{}}, "pack", "new")}}, OwnPacks,
			[]string{"# by the script", "[pack.old", "new"}, "set packs.new"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := configFixture(t, inner, "[tools.m]\n[tools.d]\n")
			addText(t, values.PacksFile(sd.Values), "[pack.old]\nm = {}\n")
			writeScript(t, filepath.Join(sd.Clone, "repo/tools/d/migrations/remove.py"), "#!/usr/bin/env python3\n"+c.body)
			f := &fakeSync{}
			f.install(t, sd)
			before := snapshot(sd)
			c.list.Items = append(slices.Clone(c.list.Items), Item{Kind: RemoveTool, Names: []string{"d"}})
			p, err := Plan(sd, c.list, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			if ch := changeOf(p, c.file.pathOf(sd)); ch == nil || ch.Note != c.note {
				t.Errorf("change %+v, want the note %q", ch, c.note)
			}
			f.code = 1
			if r := Apply(p, Options{}); r.Err != nil || !same(before, snapshot(sd)) {
				t.Errorf("a failed sync did not put the files back: %+v", r)
			}
			f.code = 0
			if r := Apply(p, Options{}); r.Code != 0 || r.Err != nil {
				t.Fatalf("apply: %+v", r)
			}
			text := snapshot(sd)[c.file]
			for _, w := range c.want {
				if !strings.Contains(text, w) {
					t.Errorf("no %q in\n%s", w, text)
				}
			}
		})
	}
}
