package core

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

const configKeys = "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"

// configFixture is a repository with the project web, which the tool m links,
// and with the text <repoExtra> at the end of repo.toml.
func configFixture(t *testing.T, repoExtra, tools string) Side {
	t.Helper()
	sd := fixture(t, source.Repo, map[string]string{
		"m": configKeys + "[defaults]\nitems = []\nstrict = true\ncount = 1\nratio = 0.5\nmode = \"on\"\n[choices]\nmode = [ \"on\", \"off\" ]\n",
		"n": configKeys + "[questions.who]\nquestion = \"Who?\"\n",
		"d": strings.Replace(configKeys, "[]", "[ \"m\" ]", 1),
	}, "[pack.base]\n[pack.inner]\nm = {}\n", "format = 4\n"+tools)
	addText(t, values.RepoFile(sd.Values), repoExtra)
	return sd
}

func addText(t *testing.T, path, text string) {
	t.Helper()
	b, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(b, text...), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	webTable = "[projects.web]\nfolder = \"web\"\n"
	webLink  = "[tools.m]\nprojects = [ \"web\" ]\n"
)

func set(f ConfigFile, v any, path ...string) ConfigEdit {
	return ConfigEdit{File: f, Path: path, Value: v}
}

func unset(f ConfigFile, path ...string) ConfigEdit {
	return ConfigEdit{File: f, Path: path, Unset: true}
}

// changeOf gives the change of the file <path> of <p>, or nil.
func changeOf(p *PlanResult, path string) *Change {
	for i := range p.Changes {
		if p.Changes[i].Path == path {
			return &p.Changes[i]
		}
	}
	return nil
}

// snapshot gives the text of each values file of <sd>.
func snapshot(sd Side) map[ConfigFile]string {
	out := map[ConfigFile]string{}
	for _, f := range []ConfigFile{RepoValues, ReleaseLevels, OwnPacks, ToolValues} {
		if b, err := os.ReadFile(f.pathOf(sd)); err == nil {
			out[f] = string(b)
		}
	}
	return out
}

func same(a, b map[ConfigFile]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func TestConfigKey(t *testing.T) {
	for want, e := range map[string]ConfigEdit{
		"repo.projects.web.folder": set(RepoValues, "x", "projects", "web", "folder"),
		"releases.web":             set(ReleaseLevels, "x", "web"),
		"packs.acme":               set(OwnPacks, nil, "pack", "acme"),
		"tools.go.env":             set(ToolValues, nil, "tools", "go", "env"),
		`tools.go.files.".x.yml"`:  set(ToolValues, nil, "tools", "go", "files", ".x.yml"),
		"config_repo":              set(MacValues, "x", "config_repo"),
		"install.jq.version":       set(MacValues, "x", "install", "jq", "version"),
		`install."a.b"`:            set(MacValues, nil, "install", "a.b"),
	} {
		if got := e.Key(); got != want {
			t.Errorf("Key = %s, want %s", got, want)
		}
	}
}

// TestPlanConfigFiles: an edit of each file goes to the change of the file,
// with its note, and the plan writes nothing.
func TestPlanConfigFiles(t *testing.T) {
	sd := configFixture(t, webTable, webLink)
	(&fakeSync{}).install(t, sd)
	before := snapshot(sd)
	p, err := Plan(sd, List{Config: []ConfigEdit{
		set(RepoValues, "apps/web", "projects", "web", "folder"),
		set(RepoValues, "y", "repo_name"),
		set(ReleaseLevels, "MINOR", "web"),
		set(OwnPacks, map[string]any{"m": map[string]any{"items": []any{"o"}}}, "pack", "acme"),
		set(ToolValues, []any{"dev"}, "tools", "m", "env"),
		set(ToolValues, "false", "tools", "m", "strict"),
		set(ToolValues, "3", "tools", "m", "count"),
		unset(ToolValues, "tools", "m", "items"),
	}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	for _, c := range []struct {
		file ConfigFile
		note string
		text []string
	}{
		{RepoValues, "set repo.projects.web.folder; set repo.repo_name", []string{`folder = "apps/web"`, `repo_name = "y"`}},
		{ReleaseLevels, "set releases.web", []string{"format = 4\n", `web = "MINOR"`}},
		{OwnPacks, "set packs.acme", []string{PacksHeader + "\n", "acme", `"o"`}},
		{ToolValues, "set tools.m.env; set tools.m.strict; set tools.m.count; tools.m.items is not set", []string{"env = ", "strict = false", "count = 3", `"web"`}},
	} {
		ch := changeOf(p, c.file.pathOf(sd))
		if ch == nil {
			t.Errorf("no change of %s", c.file.word())
			continue
		}
		if ch.Note != c.note {
			t.Errorf("%s: note %q, want %q", c.file.word(), ch.Note, c.note)
		}
		for _, w := range c.text {
			if !strings.Contains(string(ch.Content), w) {
				t.Errorf("%s has no %q:\n%s", c.file.word(), w, ch.Content)
			}
		}
	}
	if len(p.Changes) != 4 {
		t.Errorf("%d changes, want 4", len(p.Changes))
	}
	if !same(before, snapshot(sd)) {
		t.Error("the plan wrote a file")
	}
	// The text is the text that config set writes.
	if _, err := SetConfig(sd, ConfigKey{File: RepoValues, Path: []string{"repo_name"}, Text: "repo.repo_name"}, "y", nil); err != nil {
		t.Fatal(problems(err))
	}
	p, err = Plan(sd, List{Config: []ConfigEdit{set(RepoValues, "y", "repo_name")}}, Options{})
	if err != nil || len(p.Changes) != 0 || !slices.Equal(p.Notes, []string{"set repo.repo_name"}) {
		t.Errorf("the same value: %v, %d changes, notes %q", problems(err), len(p.Changes), p.Notes)
	}
}

// TestPlanConfigProblems: each rule of config set and config unset stops the
// plan and CheckList with code 2 and the message of the command.
func TestPlanConfigProblems(t *testing.T) {
	recorded := "[projects.web]\nfolder = \"web\"\npacks = [ \"acme\" ]\n"
	const acme = "[pack.acme]\nm = {}\n"
	for _, c := range []struct {
		name, repo, tools, packs string
		edits                    []ConfigEdit
		want                     string
	}{
		{name: "an unknown key", edits: []ConfigEdit{set(RepoValues, "x", "nope")},
			want: "repo.nope is not a key of the values: the schema of repo.toml has no such key"},
		{name: "a value of the wrong kind", tools: "[tools.m]\n", edits: []ConfigEdit{set(ToolValues, "x", "tools", "m", "strict")},
			want: "tools.m.strict needs true or false, not x"},
		{name: "no integer", tools: "[tools.m]\n", edits: []ConfigEdit{set(ToolValues, 1.5, "tools", "m", "count")},
			want: "tools.m.count needs an integer, not 1.5"},
		{name: "no JSON", tools: "[tools.m]\n", edits: []ConfigEdit{set(ToolValues, "x", "tools", "m", "items")},
			want: "tools.m.items needs a JSON value"},
		{name: "no number", tools: "[tools.m]\n", edits: []ConfigEdit{set(ToolValues, "x", "tools", "m", "ratio")},
			want: "tools.m.ratio needs a number, not x"},
		{name: "a file and no key", edits: []ConfigEdit{set(RepoValues, "x")},
			want: "repo is not a key of the values: it names a file and no key"},
		{name: "a value that breaks the schema", edits: []ConfigEdit{set(RepoValues, int64(5), "repo_name")},
			want: "repo_name in .config/bootstrap/repo.toml must be a string"},
		{name: "an unset of a required key", edits: []ConfigEdit{unset(RepoValues, "repo_name")},
			want: "repo.repo_name is a required key of repo.toml, so config unset cannot remove it"},
		{name: "a release level that is no level", edits: []ConfigEdit{set(ReleaseLevels, "HUGE", "web")},
			want: "HUGE"},
		{name: "a tool that is not selected", edits: []ConfigEdit{set(ToolValues, []any{"dev"}, "tools", "n", "env")},
			want: "n is not selected, so tools.n.env cannot be set"},
		{name: "a tool that is not in the catalog", edits: []ConfigEdit{unset(ToolValues, "tools", "zz", "env")},
			want: "zz is not a bootstrap tool"},
		{name: "no key of the tool", tools: "[tools.m]\n", edits: []ConfigEdit{set(ToolValues, "x", "tools", "m", "zz")},
			want: "zz is not a key of the tool m"},
		{name: "the table of a tool", tools: "[tools.m]\n", edits: []ConfigEdit{unset(ToolValues, "tools", "m")},
			want: "tools.m names the table of a tool, not a key"},
		{name: "a project of a tool that is not there", tools: "[tools.m]\n", edits: []ConfigEdit{set(ToolValues, []any{"zz"}, "tools", "m", "projects")},
			want: "zz"},
		{name: "a project that a tool links", repo: webTable, tools: webLink, edits: []ConfigEdit{unset(RepoValues, "projects", "web")},
			want: "the project web is in the projects of the tools m, so config unset cannot remove [projects.web]"},
		{name: "all projects", repo: webTable, tools: webLink, edits: []ConfigEdit{unset(RepoValues, "projects")},
			want: "the project web is in the projects of the tools m"},
		{name: "all own packs", edits: []ConfigEdit{unset(OwnPacks, "pack")},
			want: "packs names each own pack"},
		{name: "a bad name of a pack", edits: []ConfigEdit{set(OwnPacks, map[string]any{}, "pack", "a/b")},
			want: "\"a/b\" is not a name of a pack"},
		{name: "a path that is too long for an own pack", edits: []ConfigEdit{set(OwnPacks, map[string]any{}, "pack", "acme", "m")},
			want: "packs.acme.m is not a key of the values: a key of the own packs is packs or packs.<name>"},
		{name: "a packs.toml that does not parse", packs: "[pack\n", edits: []ConfigEdit{set(OwnPacks, map[string]any{}, "pack", "acme")},
			want: "cannot read .config/bootstrap/packs.toml: "},
		{name: "a pack that is no table", edits: []ConfigEdit{set(OwnPacks, "x", "pack", "acme")},
			want: "packs.acme needs a JSON object, not x"},
		{name: "the name of a catalog pack", edits: []ConfigEdit{set(OwnPacks, map[string]any{}, "pack", "inner")},
			want: "inner is a pack of the catalog, so packs.inner cannot be set"},
		{name: "the name of a tool", edits: []ConfigEdit{set(OwnPacks, map[string]any{}, "pack", "m")},
			want: "m is a bootstrap tool, so packs.m cannot be set"},
		{name: "a pack with an unknown tool", edits: []ConfigEdit{set(OwnPacks, map[string]any{"zz": map[string]any{}}, "pack", "acme")},
			want: "zz is not a bootstrap tool (named in pack acme)"},
		{name: "a value that TOML cannot hold", edits: []ConfigEdit{set(OwnPacks, map[string]any{"m": nil}, "pack", "acme")},
			want: "packs.acme has a value that TOML cannot hold"},
		{name: "a pack that a project records", repo: recorded, packs: acme, edits: []ConfigEdit{unset(OwnPacks, "pack", "acme")},
			want: "the own pack acme is in the packs of the projects web, so config unset cannot remove it"},
		{name: "a pack that an own pack names", packs: acme + "[pack.two]\n\"pack:acme\" = {}\n", edits: []ConfigEdit{unset(OwnPacks, "pack", "acme")},
			want: "the own pack acme is in the own packs two, so config unset cannot remove it"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := configFixture(t, c.repo, c.tools)
			if c.packs != "" {
				ownPacks(t, sd, c.packs)
			}
			f := &fakeSync{}
			f.install(t, sd)
			before := snapshot(sd)
			_, perr := Plan(sd, List{Config: c.edits}, Options{})
			for what, err := range map[string]error{"Plan": perr, "CheckList": CheckList(sd, List{Config: c.edits})} {
				if got := strings.Join(problems(err), "|"); fail.CodeOf(err) != fail.Usage || !strings.Contains(got, c.want) {
					t.Errorf("%s: code %d %q, want %q", what, fail.CodeOf(err), got, c.want)
				}
			}
			if f.runs != 0 || !same(before, snapshot(sd)) {
				t.Errorf("%d runs of the sync, or a file changed", f.runs)
			}
		})
	}
}

// TestPlanConfigTogether: edits and items that are valid only together.
func TestPlanConfigTogether(t *testing.T) {
	acme := set(OwnPacks, map[string]any{"n": map[string]any{}}, "pack", "acme")
	for _, c := range []struct {
		name, repo, tools, packs string
		list                     List
		has                      map[ConfigFile]string
		not                      map[ConfigFile]string
		removed                  bool
	}{
		{name: "a project goes with the last tool that links it", repo: webTable, tools: webLink,
			list: List{Items: []Item{removeTool("m")}, Config: []ConfigEdit{unset(RepoValues, "projects", "web")}},
			not:  map[ConfigFile]string{RepoValues: "projects.web", ToolValues: "tools.m"}},
		{name: "a project goes with its link", repo: webTable, tools: webLink,
			list: List{Config: []ConfigEdit{unset(RepoValues, "projects", "web"), unset(ToolValues, "tools", "m", "projects")}},
			has:  map[ConfigFile]string{ToolValues: "[tools.m]"},
			not:  map[ConfigFile]string{RepoValues: "projects.web"}},
		{name: "a new project and its link", tools: "[tools.m]\n",
			list: List{Config: []ConfigEdit{set(ToolValues, []any{"api"}, "tools", "m", "projects"), set(RepoValues, "api", "projects", "api", "folder")}},
			has:  map[ConfigFile]string{RepoValues: "projects", ToolValues: `"api"`}},
		{name: "a new project that records a pack",
			list: List{Items: []Item{{Kind: AddPack, Names: []string{"inner"}, Projects: []string{"api"}}},
				Config: []ConfigEdit{set(RepoValues, "api", "projects", "api", "folder")}},
			has: map[ConfigFile]string{RepoValues: `"inner"`, ToolValues: "[tools.m]"}},
		{name: "a new own pack that the list adds",
			list: List{Items: []Item{{Kind: AddPack, Names: []string{"acme"}}}, Config: []ConfigEdit{acme},
				Answers: []Answer{{Name: "n.who", Value: "me"}}},
			has: map[ConfigFile]string{OwnPacks: "acme", ToolValues: "[tools.n]"}},
		{name: "a tool that the list adds, and an answer that wins",
			list: List{Items: []Item{addTool("n")}, Config: []ConfigEdit{set(ToolValues, []any{"dev"}, "tools", "n", "env"), set(ToolValues, "you", "tools", "n", "who")},
				Answers: []Answer{{Name: "n.who", Value: "me"}}},
			has: map[ConfigFile]string{ToolValues: `who = "me"`}},
		{name: "a dependency gets its table, and a link joins its projects", repo: webTable + "[projects.root]\nfolder = \".\"\n", tools: "[tools.d]\n",
			list: List{Config: []ConfigEdit{set(ToolValues, []any{"root"}, "tools", "m", "projects")}, Links: []Link{{Tool: "m", Projects: []string{"web"}}}},
			has:  map[ConfigFile]string{ToolValues: `projects = [ "root", "web" ]`}},
		{name: "the last own pack", packs: "[pack.acme]\nm = {}\n",
			list: List{Config: []ConfigEdit{unset(OwnPacks, "pack", "acme")}}, removed: true},
		{name: "an unset and a set of a pack", packs: "[pack.acme]\nm = {}\n",
			list: List{Config: []ConfigEdit{unset(OwnPacks, "pack", "acme"), acme}},
			has:  map[ConfigFile]string{OwnPacks: "acme.n]"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := configFixture(t, c.repo, c.tools)
			if c.packs != "" {
				ownPacks(t, sd, c.packs)
			}
			(&fakeSync{}).install(t, sd)
			if err := CheckList(sd, c.list); err != nil {
				t.Errorf("CheckList: %q", problems(err))
			}
			p, err := Plan(sd, c.list, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			for f, w := range c.has {
				if ch := changeOf(p, f.pathOf(sd)); ch == nil || !strings.Contains(string(ch.Content), w) {
					t.Errorf("%s has no %q: %+v", f.word(), w, ch)
				}
			}
			for f, w := range c.not {
				if ch := changeOf(p, f.pathOf(sd)); ch == nil || strings.Contains(string(ch.Content), w) {
					t.Errorf("%s has %q: %+v", f.word(), w, ch)
				}
			}
			if ch := changeOf(p, OwnPacks.pathOf(sd)); c.removed && (ch == nil || !ch.Remove) {
				t.Errorf("packs.toml stays: %+v", ch)
			}
		})
	}
}

// TestPlanConfigLevels: a lower release level writes nothing with a note, and
// an unset before it permits it (D14).
func TestPlanConfigLevels(t *testing.T) {
	sd := configFixture(t, webTable, webLink)
	(&fakeSync{}).install(t, sd)
	addText(t, values.ReleasesFile(sd.Values), "format = 4\nweb = \"MAJOR\"\n")
	low := set(ReleaseLevels, "PATCH", "web")
	p, err := Plan(sd, List{Config: []ConfigEdit{low}}, Options{})
	if err != nil || len(p.Changes) != 0 || !slices.Equal(p.Notes, []string{"releases.web stays MAJOR: it is higher than PATCH"}) {
		t.Errorf("lower: %q, changes %v, notes %q", problems(err), p.Changes, p.Notes)
	}
	p, err = Plan(sd, List{Config: []ConfigEdit{unset(ReleaseLevels, "web"), low}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	ch := changeOf(p, ReleaseLevels.pathOf(sd))
	if ch == nil || !strings.Contains(string(ch.Content), `web = "PATCH"`) || ch.Note != "unset releases.web; set releases.web" {
		t.Errorf("unset, then lower: %+v", ch)
	}
	// An unset of a key that is not there is no problem.
	p, err = Plan(sd, List{Config: []ConfigEdit{unset(ReleaseLevels, "api")}}, Options{})
	if err != nil || len(p.Changes) != 0 || !slices.Equal(p.Notes, []string{"releases.api is not set"}) {
		t.Errorf("not set: %q %v", problems(err), p.Notes)
	}
}

// TestPlanConfigMac: a tool key of macos.toml, and code 2 for another file.
func TestPlanConfigMac(t *testing.T) {
	sd := depFixture(t, "[tools.y]\nk = \"v\"\nown = 1\n")
	(&fakeSync{}).install(t, sd)
	p, err := Plan(sd, List{Config: []ConfigEdit{set(ToolValues, []any{"i"}, "tools", "y", "list")}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if ch := changeOf(p, sd.Values); ch == nil || !strings.Contains(string(ch.Content), "list = ") || ch.Note != "set tools.y.list" {
		t.Errorf("change %+v", ch)
	}
	edits := []ConfigEdit{set(RepoValues, "x", "repo_name")}
	st, err := Open(sd)
	if err != nil {
		t.Fatal(err)
	}
	_, perr := Plan(sd, List{Config: edits}, Options{})
	_, serr := StateOf(st, List{Config: edits})
	for _, err := range []error{perr, serr} {
		if fail.CodeOf(err) != fail.Usage || !strings.Contains(strings.Join(problems(err), "|"), "repo.toml is only for the repo side") {
			t.Errorf("repo.toml on the Mac: code %d %q", fail.CodeOf(err), problems(err))
		}
	}
}

// TestApplyConfig: Apply writes each file, and a sync that fails puts each one
// back.
func TestApplyConfig(t *testing.T) {
	for _, code := range []fail.Code{fail.OK, fail.Network} {
		sd := configFixture(t, webTable, webLink)
		ownPacks(t, sd, "[pack.acme]\nm = {}\n")
		(&fakeSync{code: code}).install(t, sd)
		before := snapshot(sd)
		p, err := Plan(sd, List{Config: []ConfigEdit{
			set(RepoValues, "y", "repo_name"),
			set(ReleaseLevels, "MINOR", "web"),
			unset(OwnPacks, "pack", "acme"),
			set(ToolValues, false, "tools", "m", "strict"),
		}}, Options{})
		if err != nil {
			t.Fatal(problems(err))
		}
		if r := Apply(p, Options{}); r.Code != code || r.Err != nil {
			t.Fatalf("result %+v", r)
		}
		after := snapshot(sd)
		if code != fail.OK {
			if !same(before, after) {
				t.Errorf("a file did not go back: %v", after)
			}
			continue
		}
		if _, ok := after[OwnPacks]; ok || !strings.Contains(after[RepoValues], `"y"`) || !strings.Contains(after[ReleaseLevels], "MINOR") || !strings.Contains(after[ToolValues], "strict = false") {
			t.Errorf("files %v", after)
		}
	}
}

// TestCheckListChoices: CheckList applies the rule of [choices] to an edited
// key only, and config set does not.
func TestCheckListChoices(t *testing.T) {
	sd := configFixture(t, "", "[tools.m]\n[tools.n]\n")
	f := &fakeSync{}
	f.install(t, sd)
	bad := List{Config: []ConfigEdit{set(ToolValues, "maybe", "tools", "m", "mode")}}
	const want = `[tools.m] of .config/bootstrap/tools.toml sets mode to "maybe", which is not one of its choices`
	if err := CheckList(sd, bad); fail.CodeOf(err) != fail.Usage || !strings.Contains(strings.Join(problems(err), "|"), want) {
		t.Errorf("code %d %q", fail.CodeOf(err), problems(err))
	}
	idx := func() (*source.Index, error) { return source.Source{Root: sd.Clone, Side: source.Repo}.Open() }
	if _, err := SetConfig(sd, ConfigKey{File: ToolValues, Path: []string{"tools", "m", "mode"}, Text: "tools.m.mode"}, "maybe", idx); err != nil {
		t.Errorf("config set: %q", problems(err))
	}
	// The old wrong value stops no edit of another key, and the question
	// n.who with no answer is no problem.
	if err := CheckList(sd, List{Config: []ConfigEdit{set(ToolValues, true, "tools", "m", "strict")}}); err != nil {
		t.Errorf("another key: %q", problems(err))
	}
	if f.runs != 0 {
		t.Errorf("CheckList ran the sync %d times", f.runs)
	}
	// Only the first problem.
	two := List{Config: []ConfigEdit{unset(RepoValues, "projects")}}
	sd = configFixture(t, webTable+"[projects.api]\nfolder = \"api\"\n", "[tools.m]\nprojects = [ \"web\", \"api\" ]\n")
	if got := problems(CheckList(sd, two)); len(got) != 1 {
		t.Errorf("problems %q, want one", got)
	}
}

// TestStateOf: the state after the edits of a list gives the new projects and
// own packs to an item, and the files of the user do not change.
func TestStateOf(t *testing.T) {
	sd := configFixture(t, webTable, webLink)
	before := snapshot(sd)
	st, err := Open(sd)
	if err != nil {
		t.Fatal(err)
	}
	l := List{
		Projects: []projects.Project{{Name: "app", Folder: "app"}},
		Config: []ConfigEdit{
			set(RepoValues, "api", "projects", "api", "folder"),
			unset(RepoValues, "projects", "web"),
			set(OwnPacks, map[string]any{"n": map[string]any{}}, "pack", "acme"),
			set(ToolValues, "x", "tools", "zz", "y"),
		},
	}
	got, err := StateOf(st, l)
	if err != nil {
		t.Fatal(problems(err))
	}
	var names []string
	for _, p := range projects.Listed(got.Raw) {
		names = append(names, p.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"api", "app"}) {
		t.Errorf("projects %q", names)
	}
	if _, err := got.Own().Find("acme"); err != nil {
		t.Errorf("own pack: %v", err)
	}
	for _, name := range []string{"api", "app"} {
		e, err := got.Effect([]Item{{Kind: AddPack, Names: []string{"acme"}, Projects: []string{name}}})
		if err != nil || !e.Added["n"] {
			t.Errorf("%s: effect %+v, %q", name, e, problems(err))
		}
	}
	if !same(before, snapshot(sd)) {
		t.Error("StateOf wrote a file")
	}
	if same, err := StateOf(st, List{Config: l.Config[3:]}); err != nil || same != st {
		t.Errorf("an edit of a tool only: a new state, %v", err)
	}
}

// viaFixture is a Mac with the tool back, which declares the vias f and g, and
// the tool other, which declares the via h. a is selected.
func viaFixture(t *testing.T, values string) Side {
	t.Helper()
	return fixture(t, source.Macos, map[string]string{
		"a":     "[defaults]\nword = \"x\"\n",
		"back":  "[installers.f]\nkind = \"app\"\nrank = 1\n[installers.g]\nkind = \"app\"\nrank = 2\n",
		"other": "[installers.h]\nkind = \"app\"\nrank = 1\n",
	}, "[pack.base]\na = { required = true }\n", "# Head.\nformat = 4\n\n"+values)
}

const (
	backTable = "[tools.back]\n"
	noVia     = `macos.toml: [install."x"] has via = "f", but no selected tool declares [installers.f] - select the tool that declares it`
)

// TestMacEdits: the edits of MacValues in a plan and in config: the text of
// macos.toml, or the problem.
func TestMacEdits(t *testing.T) {
	entry := func(kv ...string) map[string]any {
		m := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	for _, c := range []struct {
		name, values string
		items        []Item
		edits        []ConfigEdit
		want, bad    string // The end of macos.toml, or a part of the problem.
	}{
		{name: "config_repo", edits: []ConfigEdit{set(MacValues, "~/x", "config_repo")}, want: "# Head.\nconfig_repo = \"~/x\"\nformat = 4\n"},
		{name: "unset of config_repo", values: "config_repo = \"/r\"\n", edits: []ConfigEdit{unset(MacValues, "config_repo")}, want: "format = 4\n\n[tools.a]\n"},
		{name: "an empty config_repo", edits: []ConfigEdit{set(MacValues, "", "config_repo")}, bad: "config_repo needs a text that is not empty"},
		{name: "a config_repo of another type", edits: []ConfigEdit{set(MacValues, true, "config_repo")}, bad: "config_repo in macos.toml must be a string"},
		{name: "an entry of mise gets a version", edits: []ConfigEdit{set(MacValues, entry("via", "mise"), "install", "x")},
			want: "[install.x]\nversion = \"latest\"\nvia = \"mise\"\n"},
		{name: "an entry of mise with a path", edits: []ConfigEdit{set(MacValues, entry("via", "mise", "path", "/p"), "install", "x")},
			want: "[install.x]\npath = \"/p\"\nvia = \"mise\"\n"},
		{name: "the properties one by one", edits: []ConfigEdit{set(MacValues, "mise", "install", "x", "via"), set(MacValues, "1", "install", "x", "ref")},
			want: "[install.x]\nref = \"1\"\nvia = \"mise\"\n"},
		{name: "a set that adds a path to a version", values: "[install.x]\nvia = \"mise\"\nversion = \"1\"\n", edits: []ConfigEdit{set(MacValues, "/p", "install", "x", "path")},
			bad: `[install."x"] in macos.toml has version and path - mise takes only one of version, path, prefix and ref, so set the whole entry`},
		{name: "unset of version", values: "[install.x]\nvia = \"mise\"\nversion = \"1\"\n", edits: []ConfigEdit{unset(MacValues, "install", "x", "version")},
			want: "[install.x]\nversion = \"latest\"\nvia = \"mise\"\n\n[tools.a]\n"},
		{name: "version to path", values: "[install.x]\nvia = \"mise\"\nversion = \"1\"\n",
			edits: []ConfigEdit{unset(MacValues, "install", "x", "version"), set(MacValues, "/p", "install", "x", "path")},
			want:  "[install.x]\npath = \"/p\"\nvia = \"mise\"\n\n[tools.a]\n"},
		{name: "unset of via", values: "[install.x]\nvia = \"mise\"\nversion = \"1\"\n", edits: []ConfigEdit{unset(MacValues, "install", "x", "via")},
			bad: `[install."x"] in macos.toml needs via, a string`},
		{name: "unset of the last entry", values: "[install.x]\nvia = \"mise\"\nversion = \"1\"\n", edits: []ConfigEdit{unset(MacValues, "install", "x")},
			want: "# Head.\nformat = 4\n\n[tools.a]\n"},
		{name: "requires_found", edits: []ConfigEdit{set(MacValues, map[string]any{"via": "mise", "requires_found": "y"}, "install", "x")},
			bad: "requires_found is only for an entry of a tool"},
		{name: "an entry that is no object", edits: []ConfigEdit{set(MacValues, "mise", "install", "x")}, bad: "install.x needs a JSON object, not mise"},
		{name: "each entry", edits: []ConfigEdit{unset(MacValues, "install")}, bad: "install names each own package - set or unset one package with install.<key>"},
		{name: "another key", edits: []ConfigEdit{unset(MacValues, "overrides", "install")}, bad: "a key of the Mac is config_repo, install.<key> or tools.<tool>.<key>"},
		{name: "a via that no selected tool declares", edits: []ConfigEdit{set(MacValues, entry("via", "f"), "install", "x")}, bad: noVia},
		{name: "a via of a selected tool", values: backTable, edits: []ConfigEdit{set(MacValues, entry("via", "f"), "install", "x")}, want: "[install.x]\nvia = \"f\"\n"},
		{name: "a via of a tool that the list adds", items: []Item{addTool("back")}, edits: []ConfigEdit{set(MacValues, entry("via", "f"), "install", "x")}, want: "[tools.back]\n"},
		{name: "a via of a tool that the list removes", values: backTable, items: []Item{removeTool("back")}, edits: []ConfigEdit{set(MacValues, entry("via", "f"), "install", "x")}, bad: noVia},
		{name: "a via with a template", edits: []ConfigEdit{set(MacValues, entry("via", "<% .x %>"), "install", "x")}, want: "[install.x]\nvia = \"<% .x %>\"\n"},
		{name: "a bad via that no edit names", values: "[install.x]\nvia = \"f\"\n", edits: []ConfigEdit{set(MacValues, "/r", "config_repo")}, want: "[install.x]\nvia = \"f\"\n\n[tools.a]\n"},
		{name: "an unset of an entry with a bad via", values: "[install.x]\nvia = \"f\"\nn = 1\n", edits: []ConfigEdit{unset(MacValues, "install", "x", "n")}, want: "[install.x]\nvia = \"f\"\n\n[tools.a]\n"},
		{name: "with a package and a tool key", items: []Item{{Kind: AddPackage, Package: Package{"mise", "y"}}},
			edits: []ConfigEdit{set(MacValues, "/r", "config_repo"), set(ToolValues, "z", "tools", "a", "word")}, want: "[tools.a]\nword = \"z\"\n"},
		{name: "env of a tool", edits: []ConfigEdit{set(ToolValues, []any{"dev"}, "tools", "a", "env")}, bad: "env is not a key of the tool a - its keys are files, and its questions and defaults"},
		{name: "projects of a tool", edits: []ConfigEdit{unset(ToolValues, "tools", "a", "projects")}, bad: "projects is not a key of the tool a"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := viaFixture(t, c.values+"\n[tools.a]\n")
			l := List{Items: c.items, Config: c.edits}
			p, err := planCheck(sd, l)
			got := ""
			if err != nil {
				got = strings.Join(problems(err), "|")
			}
			if c.bad == "" && err != nil || c.bad != "" && (fail.CodeOf(err) != fail.Usage || !strings.Contains(got, c.bad)) {
				t.Fatalf("problem %q, want %q", got, c.bad)
			}
			if c.bad == "" && !strings.Contains(string(p.Next), c.want) {
				t.Errorf("macos.toml has no\n%s:\n%s", c.want, p.Next)
			}
			if c.bad == "" && (!strings.HasPrefix(string(p.Next), "# Head.\n") || !strings.Contains(string(p.Next), "\nformat = 4\n")) {
				t.Errorf("the head changed:\n%s", p.Next)
			}
			if len(c.items) > 0 || len(c.edits) > 1 {
				return
			}
			// The command gives the same text or problem for the one edit.
			e := c.edits[0]
			before, _ := os.ReadFile(sd.Values)
			idx := func() (*source.Index, error) { return source.Source{Root: sd.Clone, Side: source.Macos}.Open() }
			k := ConfigKey{File: e.File, Path: e.Path, Text: e.Key()}
			if e.Unset {
				_, err = UnsetConfig(sd, k, idx)
			} else {
				text, isText := e.Value.(string)
				if !isText {
					b, _ := json.Marshal(e.Value)
					text = string(b)
				}
				if e.Value == true {
					return // The command writes it as a text.
				}
				_, err = SetConfig(sd, k, text, idx)
			}
			after, _ := os.ReadFile(sd.Values)
			switch {
			case c.bad == "" && (err != nil || string(after) != string(p.Next)):
				t.Errorf("command: %v\n%s\nwant\n%s", err, after, p.Next)
			case c.bad != "" && (fail.CodeOf(err) != fail.Usage || !strings.Contains(strings.Join(problems(err), "|"), c.bad) || string(after) != string(before)):
				t.Errorf("command: %v, want %q and no write", err, c.bad)
			}
		})
	}
}

// TestMacState: StateOf and ConfigKeys of the edits of MacValues, with the
// version that core adds, the text of an edit for the command, and the tables
// of the tools.
func TestMacState(t *testing.T) {
	sd := viaFixture(t, "[tools.a]\n"+backTable)
	st, err := Open(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	l := List{Config: []ConfigEdit{
		set(MacValues, map[string]any{"via": "mise"}, "install", "x"),
		set(MacValues, "/r", "config_repo"),
		set(ToolValues, "z", "tools", "a", "word"),
	}}
	got, err := StateOf(st, l)
	if err != nil {
		t.Fatal(problems(err))
	}
	keys, err := got.ConfigKeys(MacValues)
	if err != nil {
		t.Fatal(problems(err))
	}
	if v, _ := lookup(keys, []string{"install", "x", "version"}); v != "latest" || keys.Get("config_repo") != "/r" || got.ConfigRepo() != "/r" {
		t.Errorf("keys %s, config repo %q", source.JSON(keys), got.ConfigRepo())
	}
	tools, err := ToolTables(sd, l)
	if err != nil {
		t.Fatal(problems(err))
	}
	if v, _ := lookup(tools, []string{"a", "word"}); v != "z" {
		t.Errorf("tools %s", source.JSON(tools))
	}
	if v := Vias(st.Sel.Idx, st.Sel.Tools); !slices.Equal(v, []string{"mise", "f", "g"}) {
		t.Errorf("vias %q", v)
	}
	if v := Vias(st.Sel.Idx, nil); !slices.Equal(v, []string{"mise"}) {
		t.Errorf("vias of no tool %q", v)
	}
	for _, c := range []struct {
		e    ConfigEdit
		want string
	}{
		{set(MacValues, "~/r", "config_repo"), "~/r"},
		{set(MacValues, map[string]any{"via": "mise"}, "install", "x"), `{"via":"mise"}`},
		{set(MacValues, "1.2", "install", "x", "version"), "1.2"},
		{set(MacValues, "1.2", "install", "x", "ref"), `"1.2"`},
		{set(MacValues, []any{"a"}, "install", "x", "os"), `["a"]`},
	} {
		if text, ok := st.CommandText(c.e); !ok || text != c.want {
			t.Errorf("%s: text %q %v, want %q", c.e.Key(), text, ok, c.want)
		}
	}
}

// TestMacValuesRepo: the repo side refuses an edit of MacValues.
func TestMacValuesRepo(t *testing.T) {
	sd := configFixture(t, "", "[tools.m]\n")
	err := CheckList(sd, List{Config: []ConfigEdit{set(MacValues, "/r", "config_repo")}})
	if got := problems(err); fail.CodeOf(err) != fail.Usage || !slices.Equal(got, []string{"config_repo is only for the Mac side"}) {
		t.Errorf("problems %q", got)
	}
}
