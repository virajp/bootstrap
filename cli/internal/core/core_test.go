package core

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The keys that each tool needs, and the categories file of the clone.
const (
	catalogKeys = "summary = \"A tool\"\ncategory = \"core\"\n"
	catalogFile = "[category.core]\ntitle = \"Core\"\n"
	// envKeys and runnerTOML declare the env names, the main env and the
	// [runner] of the repo mise tool of today: the engine has no fallback
	// for them (D14).
	envKeys    = "env_names = [ \"dev\", \"ci\" ]\nmain_env = \"dev\"\n"
	runnerTOML = "\n[runner]\nexec = [ \"mise\", \"x\", \"--\" ]\ntasks = [ \"mise\", \"tasks\", \"ls\", \"--json\", \"--no-global\", \"--hidden\" ]\nown_folder = \"zz-repo\"\n"
)

// declareRepo gives the texts of the tools.toml files <tools> of a repo
// side with envKeys and runnerTOML on the first tool, unless a tool already
// declares env_names or [runner].
func declareRepo(tools map[string]string) map[string]string {
	out := map[string]string{}
	first := ""
	env, runner := true, true
	for name, text := range tools {
		out[name] = text
		if first == "" || name < first {
			first = name
		}
		env = env && !strings.Contains(text, "env_names")
		runner = runner && !strings.Contains(text, "[runner]")
	}
	if first == "" {
		return out
	}
	if env {
		out[first] = envKeys + out[first]
	}
	if runner {
		out[first] += runnerTOML
	}
	return out
}

// fixture is a clone with the tools <tools> and the packs file <packs> on
// the side <side>, and a folder with the values file <values>. On the repo
// side, the folder is a git repository on main, and <values> is its
// tools.toml, next to a repo.toml with the required keys.
func fixture(t *testing.T, side source.Side, tools map[string]string, packs, values string) Side {
	t.Helper()
	if side == source.Macos {
		// An empty cache: no test reads the manifest of the machine.
		t.Setenv("BOOTSTRAP_CACHE", t.TempDir())
	}
	clone, root := t.TempDir(), t.TempDir()
	write := func(p, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if side == source.Repo {
		tools = declareRepo(tools)
	}
	for name, text := range tools {
		write(filepath.Join(clone, string(side), "tools", name, "tools.toml"), catalogKeys+text)
	}
	write(filepath.Join(clone, string(side), "categories.toml"), catalogFile)
	if packs != "" {
		write(filepath.Join(clone, string(side), "packs.toml"), packs)
	}
	sd := Side{Mac: side == source.Macos, Root: root, Clone: clone, Pwd: root}
	if sd.Mac {
		sd.Values = filepath.Join(root, "macos.toml")
	} else {
		sd.Values = filepath.Join(root, ".config", "bootstrap")
		if out, err := exec.Command("git", "-C", root, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
			t.Fatalf("git init: %s", out)
		}
		if values != "" {
			write(filepath.Join(sd.Values, "repo.toml"), "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n")
		}
	}
	if values != "" {
		write(sd.EditFile(), values)
	}
	return sd
}

// fakeSync replaces the sync of Plan and Apply: it gives the file <file>
// and <code>, and records the values file that each run sees.
type fakeSync struct {
	code  fail.Code
	file  string
	runs  int
	dry   []bool
	saw   []string
	last  []string // The arguments of the last run.
	value string   // The values file of the side.
}

func (f *fakeSync) install(t *testing.T, sd Side) {
	t.Helper()
	old := frontEnd
	t.Cleanup(func() { frontEnd = old })
	f.value = sd.EditFile()
	frontEnd = func(bool) FrontEnd {
		return func(args []string, stdout, stderr io.Writer) ([]target.Planned, []report.Result, fail.Code) {
			f.runs++
			f.last = args
			dry := len(args) > 0 && args[0] == "--dry-run"
			f.dry = append(f.dry, dry)
			file := f.value
			if dry && sd.Mac {
				file = os.Getenv("BOOTSTRAP_VALUES") + "/macos.toml"
			}
			b, _ := os.ReadFile(file)
			f.saw = append(f.saw, string(b))
			if !dry && f.code != fail.OK {
				// The sync fails after it wrote the values file.
				_ = os.WriteFile(f.value, []byte("broken\n"), 0o644)
				return nil, nil, f.code
			}
			return []target.Planned{{Path: f.file, Kind: 1}}, nil, fail.OK
		}
	}
}

const macTools = `
[pack.base]
a = { required = true }

[pack.dev]
b = {}
c = {}
"pack:extra" = {}

[pack.extra]
d = {}
h = {}
`

func macFixture(t *testing.T, values string) Side {
	// An empty cache: the Mac has no manifest, so mac migrate plans a first
	// setup, and no test reads the cache of the machine.
	t.Setenv("BOOTSTRAP_CACHE", t.TempDir())
	return fixture(t, source.Macos, map[string]string{
		"a": "",
		"b": "depends = [ \"e\" ]\n",
		"c": "",
		"d": "",
		"e": "",
		"h": "selectable = false\n",
		"q": "[questions.k]\nquestion = \"K?\"\n",
	}, macTools, values)
}

func problems(err error) []string {
	var out []string
	var walk func(error)
	walk = func(e error) {
		if j, ok := e.(interface{ Unwrap() []error }); ok {
			for _, x := range j.Unwrap() {
				walk(x)
			}
			return
		}
		var p *Problem
		if errors.As(e, &p) {
			out = append(out, p.Error())
			return
		}
		out = append(out, e.Error())
	}
	if err != nil {
		walk(err)
	}
	return out
}

func TestPlanAddTool(t *testing.T) {
	sd := macFixture(t, "format = 4\n[tools.a]\n")
	f := &fakeSync{file: "/x/y"}
	f.install(t, sd)
	p, err := Plan(sd, List{Items: []Item{{Kind: AddTool, Names: []string{"b"}}}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	// The dependency e gets no table (D4).
	if !strings.Contains(string(p.Next), "[tools.b]") || strings.Contains(string(p.Next), "tools.e") {
		t.Errorf("next:\n%s", p.Next)
	}
	if want := []string{"select e (a dependency)", "select b"}; !reflect.DeepEqual(p.Notes, want) {
		t.Errorf("notes = %v, want %v", p.Notes, want)
	}
	if !p.AskOnly["b"] || !p.AskOnly["e"] || len(p.AskOnly) != 2 {
		t.Errorf("askOnly = %v", p.AskOnly)
	}
	if len(p.Changes) != 1 || p.Changes[0].Path != sd.Values || len(p.Files) != 1 || p.Files[0].Path != "/x/y" {
		t.Errorf("changes %v files %v", p.Changes, p.Files)
	}
	// The dry run saw the new values file; the values file did not change.
	if f.runs != 1 || !f.dry[0] || !strings.Contains(f.saw[0], "[tools.b]") {
		t.Errorf("runs %d dry %v saw %q", f.runs, f.dry, f.saw)
	}
	if b, _ := os.ReadFile(sd.Values); string(b) != "format = 4\n[tools.a]\n" {
		t.Errorf("values file changed: %q", b)
	}
	// Again: b is already selected.
	sd2 := macFixture(t, "format = 4\n[tools.b]\n[tools.e]\n")
	f.install(t, sd2)
	p, err = Plan(sd2, List{Items: []Item{{Kind: AddTool, Names: []string{"b"}}}}, Options{})
	if err != nil || len(p.Changes) != 0 || !reflect.DeepEqual(p.Reasons, []string{"b is already selected"}) {
		t.Errorf("err %v changes %v reasons %v", err, p.Changes, p.Reasons)
	}
}

func TestPlanProblems(t *testing.T) {
	sd := macFixture(t, "format = 4\n[tools.b]\n[tools.e]\n")
	(&fakeSync{}).install(t, sd)
	cases := []struct {
		item Item
		code fail.Code
		want []string
	}{
		{Item{Kind: AddTool, Names: []string{"zz"}}, fail.Missing, []string{"zz is not a bootstrap tool"}},
		{Item{Kind: AddTool, Names: []string{"h"}}, fail.Usage, []string{"h is not selectable."}},
		{Item{Kind: RemoveTool, Names: []string{"a"}}, fail.Usage, []string{"a is required by the base pack, so mac remove cannot remove it"}},
		{Item{Kind: RemoveTool, Names: []string{"e"}}, fail.Usage, []string{"e is needed by b - remove b first"}},
		{Item{Kind: RemoveTool, Names: []string{"c"}}, fail.Usage, []string{"c is not selected"}},
		{Item{Kind: AddPack, Names: []string{"nope"}}, fail.Missing, []string{"nope is not a bootstrap pack"}},
		{Item{Kind: AddPack, Names: []string{"dev", "extra"}, Exclude: []string{"c"}}, fail.Usage, []string{"--exclude needs exactly one pack name - run bootstrap mac add pack once for each pack"}},
		{Item{Kind: AddPack, Names: []string{"dev"}, Exclude: []string{"x"}}, fail.Usage, []string{"x is not a member of the pack dev"}},
		{Item{Kind: AddPack, Names: []string{"base"}, Exclude: []string{"a"}}, fail.Usage, []string{"a is required in the pack base, so mac add pack cannot exclude it"}},
	}
	for _, c := range cases {
		_, err := Plan(sd, List{Items: []Item{c.item}}, Options{})
		if got := problems(err); fail.CodeOf(err) != c.code || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%+v: code %d problems %q, want %d %q", c.item, fail.CodeOf(err), got, c.code, c.want)
		}
	}
}

func TestPlanRemoveTool(t *testing.T) {
	sd := macFixture(t, "format = 4\n[tools.a]\n[tools.b]\n")
	(&fakeSync{}).install(t, sd)
	p, err := Plan(sd, List{Items: []Item{{Kind: RemoveTool, Names: []string{"b"}}}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if strings.Contains(string(p.Next), "tools.b") || strings.Contains(string(p.Next), "tools.e") {
		t.Errorf("next:\n%s", p.Next)
	}
	if want := []string{"remove b", "remove e (a dependency that no tool needs)"}; !reflect.DeepEqual(p.Notes, want) {
		t.Errorf("notes = %v", p.Notes)
	}
	if len(p.AskOnly) != 0 || p.AskOnly == nil {
		t.Errorf("askOnly = %v", p.AskOnly)
	}
}

func TestPlanAddPack(t *testing.T) {
	sd := macFixture(t, "format = 4\n[tools.a]\n[tools.c]\n")
	(&fakeSync{}).install(t, sd)
	// The nested pack extra adds d; h is not selectable; c is selected.
	p, err := Plan(sd, List{Items: []Item{{Kind: AddPack, Names: []string{"dev"}}}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if want := []string{"select e (a dependency)", "select b", "select d"}; !reflect.DeepEqual(p.Notes, want) {
		t.Errorf("notes = %v, want %v", p.Notes, want)
	}
	if want := []Skip{{"h", "selectable"}}; !reflect.DeepEqual(p.Skipped, want) {
		t.Errorf("skipped = %v", p.Skipped)
	}
	// --exclude of a nested pack and of a member.
	p, err = Plan(sd, List{Items: []Item{{Kind: AddPack, Names: []string{"dev"}, Exclude: []string{"pack:extra"}}}}, Options{})
	if err != nil || !reflect.DeepEqual(p.Notes, []string{"select e (a dependency)", "select b"}) {
		t.Errorf("err %v notes %v", problems(err), p.Notes)
	}
	// An excluded member that another member needs.
	_, err = Plan(sd, List{Items: []Item{{Kind: AddPack, Names: []string{"dev"}, Exclude: []string{"pack:extra", "b"}}}}, Options{})
	if err != nil {
		t.Errorf("b needs nothing excluded: %v", problems(err))
	}
	sd2 := fixture(t, source.Macos, map[string]string{"a": "", "b": "depends = [ \"c\" ]\n", "c": ""},
		"[pack.base]\na = { required = true }\n[pack.dev]\nb = {}\nc = {}\n", "format = 4\n")
	(&fakeSync{}).install(t, sd2)
	_, err = Plan(sd2, List{Items: []Item{{Kind: AddPack, Names: []string{"dev"}, Exclude: []string{"c"}}}}, Options{})
	if got := problems(err); fail.CodeOf(err) != fail.Usage || !reflect.DeepEqual(got, []string{"c is needed by b - exclude b too, or keep c"}) {
		t.Errorf("problems %q", got)
	}
	// A pack with no member that is not selected.
	sd3 := macFixture(t, "format = 4\n[tools.d]\n")
	(&fakeSync{}).install(t, sd3)
	p, err = Plan(sd3, List{Items: []Item{{Kind: AddPack, Names: []string{"extra"}}}}, Options{})
	if err != nil || len(p.Changes) != 0 || !reflect.DeepEqual(p.Reasons, []string{"extra is already selected"}) {
		t.Errorf("err %v changes %v reasons %v", problems(err), p.Changes, p.Reasons)
	}
}

// valueFixture is a repo side with the tool n, whose values the packs web,
// outer and other set.
func valueFixture(t *testing.T, tools string) Side {
	t.Helper()
	const keys = "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"
	return fixture(t, source.Repo, map[string]string{
		"a": keys,
		"n": keys + "[defaults]\nskills = []\nkind = \"\"\n\n[questions.who]\nquestion = \"Who?\"\noptional = true\n",
		"m": keys + "[defaults]\nitems = []\n",
	}, `
[pack.base]
a = { required = true }

[pack.web]
"pack:inner" = {}
n = { skills = [ "x", "y" ], kind = "web", who = "pack" }

[pack.inner]
m = { items = [ "i" ] }
n = { skills = [ "z" ], kind = "inner" }

[pack.other]
n = { skills = [ "y" ], kind = "other" }
`, "format = 4\n[tools.a]\n"+tools)
}

// A pack gives values to its members (D5).
func TestPlanPackValues(t *testing.T) {
	conflict := `the pack web gives "web" for n.kind and the pack inner gives "inner" - the value of web wins`
	stays := `kind is "own" in [tools.n] of .config/bootstrap/tools.toml, but the pack web gives "web" - the value of the file stays`
	otherStays := `kind is "own" in [tools.n] of .config/bootstrap/tools.toml, but the pack other gives "other" - the value of the file stays`
	for _, c := range []struct {
		name, tools string
		item        Item
		answers     []Answer
		has, lacks  []string // Parts of the new tools.toml.
		notes       []string
		warnings    []string
		reasons     []string
	}{
		{name: "a new tool", item: Item{Kind: AddPack, Names: []string{"web"}},
			has:      []string{`skills = [ "x", "y", "z" ]`, `kind = "web"`, `who = "pack"`, `items = [ "i" ]`},
			notes:    []string{"select m", "select n", `set n.kind = "web"`, `add "x", "y" to n.skills`, `set n.who = "pack"`, `add "i" to m.items`, `add "z" to n.skills`},
			warnings: []string{conflict}},
		{name: "a selected tool with a part of the list",
			tools: "[tools.m]\nitems = [ \"i\" ]\n# why\n[tools.n]\nskills = [\"own\", \"y\"] # mine\nenv = [ \"dev\" ]\nkind = \"own\"\nwho = \"me\"\n",
			item:  Item{Kind: AddPack, Names: []string{"web"}},
			has:   []string{`skills = ["own", "y", "x", "z"] # mine`, "# why\n[tools.n]", `env = [ "dev" ]`, `kind = "own"`, `who = "me"`},
			notes: []string{`add "x" to n.skills`, `add "z" to n.skills`},
			warnings: []string{stays,
				`who is "me" in [tools.n] of .config/bootstrap/tools.toml, but the pack web gives "pack" - the value of the file stays`}},
		{name: "a pack that changes nothing", tools: "[tools.n]\nskills = [\"z\", \"y\"]\nkind = \"own\"\n",
			item: Item{Kind: AddPack, Names: []string{"other"}}, warnings: []string{otherStays}, reasons: []string{"other is already selected"}},
		{name: "only new values", tools: "[tools.n]\n", item: Item{Kind: AddPack, Names: []string{"other"}},
			notes: []string{`set n.kind = "other"`, `add "y" to n.skills`}},
		{name: "an answer", item: Item{Kind: AddPack, Names: []string{"web"}, Exclude: []string{"m"}},
			answers:  []Answer{FlagAnswer("n.who=me")},
			has:      []string{`who = "me"`},
			notes:    []string{"select n", `set n.kind = "web"`, `add "x", "y" to n.skills`, `add "z" to n.skills`, "answer n.who"},
			warnings: []string{conflict}},
		{name: "--exclude of a member", tools: "[tools.n]\n", item: Item{Kind: AddPack, Names: []string{"web"}, Exclude: []string{"n"}},
			lacks: []string{"skills", "kind"}, notes: []string{"select m", `add "i" to m.items`}},
		{name: "two packs", item: Item{Kind: AddPack, Names: []string{"other", "web"}},
			has: []string{`kind = "other"`, `skills = [ "y", "x", "z" ]`},
			notes: []string{"select n", `set n.kind = "other"`, `add "y" to n.skills`, "select m", `add "x" to n.skills`, `set n.who = "pack"`,
				`add "i" to m.items`, `add "z" to n.skills`},
			warnings: []string{`the pack other gives "other" for n.kind and the pack web gives "web" - the value of other wins`,
				`the pack other gives "other" for n.kind and the pack inner gives "inner" - the value of other wins`}},
		{name: "an override", tools: "[overrides.tools.n]\nkind = \"over\"\n", item: Item{Kind: AddPack, Names: []string{"other"}},
			has:      []string{`kind = "other"`},
			notes:    []string{"select n", `set n.kind = "other"`, `add "y" to n.skills`},
			warnings: []string{"kind of n is set in [overrides.tools] of .config/bootstrap/tools.toml, which wins over the value of the pack other"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := valueFixture(t, c.tools)
			(&fakeSync{}).install(t, sd)
			p, err := Plan(sd, List{Items: []Item{c.item}, Answers: c.answers}, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			for _, s := range c.has {
				if !strings.Contains(string(p.Next), s) {
					t.Errorf("no %q in:\n%s", s, p.Next)
				}
			}
			for _, s := range c.lacks {
				if strings.Contains(string(p.Next), s) {
					t.Errorf("%q in:\n%s", s, p.Next)
				}
			}
			if !slices.Equal(p.Notes, c.notes) {
				t.Errorf("notes = %q\nwant    %q", p.Notes, c.notes)
			}
			if !slices.Equal(p.Warnings, c.warnings) {
				t.Errorf("warnings = %q\nwant       %q", p.Warnings, c.warnings)
			}
			if !slices.Equal(p.Reasons, c.reasons) {
				t.Errorf("reasons = %q, want %q", p.Reasons, c.reasons)
			}
		})
	}

	// A value of the file that is not a list, where the pack gives one.
	sd := valueFixture(t, "[tools.n]\nskills = \"x\"\n")
	(&fakeSync{}).install(t, sd)
	_, err := Plan(sd, List{Items: []Item{{Kind: AddPack, Names: []string{"other"}}}}, Options{})
	want := []string{`skills is "x" in [tools.n] of .config/bootstrap/tools.toml, but the pack other gives a list - make it a list there`}
	if got := problems(err); fail.CodeOf(err) != fail.Usage || !slices.Equal(got, want) {
		t.Errorf("problems %q, want %q", got, want)
	}
}

// A member that its hosts, selectable = false or root_only skips gets no value
// of the pack (D5).
func TestPlanPackValuesSkipped(t *testing.T) {
	const keys = "default_envs = [ \"dev\" ]\ndepends = []\n"
	const all = keys + "root_only = false\n"
	for _, c := range []struct {
		name, tool, home, skip string
	}{
		{name: "hosts", tool: all + "hosts = [ \"windows\" ]\n", skip: "hosts"},
		{name: "selectable", tool: all + "selectable = false\n", skip: "selectable"},
		{name: "root_only in a submodule", tool: keys + "root_only = true\n", home: "submodule", skip: "root_only"},
		{name: "root_only in a sibling", tool: keys + "root_only = true\n", home: "sibling"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := fixture(t, source.Repo, map[string]string{
				"a": all,
				"n": c.tool + "[defaults]\nkind = \"\"\nskills = []\n",
				"m": all + "[defaults]\nitems = []\n",
			}, "[pack.base]\na = { required = true }\n[pack.web]\nm = { items = [ \"i\" ] }\nn = { kind = \"web\", skills = [ \"x\" ] }\n",
				"format = 4\n[tools.a]\n")
			if c.home != "" {
				repo := filepath.Join(sd.Values, "repo.toml")
				b, err := os.ReadFile(repo)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(repo, append(b, "[home]\nfolder = \"..\"\nurl = \"https://example.com/root.git\"\ntype = \""+c.home+"\"\n"...), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			(&fakeSync{}).install(t, sd)
			p, err := Plan(sd, List{Items: []Item{{Kind: AddPack, Names: []string{"web"}}}}, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			notes := []string{"select m", `add "i" to m.items`}
			var skipped []Skip
			if c.skip != "" {
				skipped = []Skip{{"n", c.skip}}
			} else {
				notes = []string{"select m", "select n", `add "i" to m.items`, `set n.kind = "web"`, `add "x" to n.skills`}
			}
			if !slices.Equal(p.Notes, notes) || !slices.Equal(p.Skipped, skipped) {
				t.Errorf("notes %q skipped %v\nwant  %q skipped %v", p.Notes, p.Skipped, notes, skipped)
			}
			if got := strings.Contains(string(p.Next), "[tools.n]"); got != (c.skip == "") {
				t.Errorf("[tools.n] = %v in:\n%s", got, p.Next)
			}
		})
	}
}

func TestPlanQuestions(t *testing.T) {
	sd := macFixture(t, "format = 4\n[tools.a]\n")
	f := &fakeSync{}
	f.install(t, sd)
	l := List{Items: []Item{{Kind: AddTool, Names: []string{"q"}}}}
	p, err := Plan(sd, l, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if len(p.Pending) != 1 || p.Pending[0].Name() != "q.k" || p.Files != nil || f.runs != 0 {
		t.Errorf("pending %v files %v runs %d", p.Pending, p.Files, f.runs)
	}
	// A flag that names no question, and an empty answer of a question
	// that needs one.
	l.Answers = []Answer{FlagAnswer("q.x=1"), FlagAnswer("q.k=")}
	_, err = Plan(sd, l, Options{})
	want := []string{
		"--answer q.x=1: no question q.x of the selected tools - the form is <tool>.<key>=<value>",
		"--answer q.k=: an empty answer is only for an optional or a group question - give it with --answer q.k=<value>",
	}
	if got := problems(err); !reflect.DeepEqual(got, want) {
		t.Errorf("problems %q", got)
	}
	l.Answers = []Answer{{Name: "q.k", Value: "v"}}
	p, err = Plan(sd, l, Options{})
	if err != nil || len(p.Pending) != 0 || len(p.Files) != 1 || !strings.Contains(string(p.Next), "k = \"v\"") {
		t.Errorf("err %v pending %v files %v next:\n%s", problems(err), p.Pending, p.Files, p.Next)
	}
	if want := []string{"select q", "answer q.k"}; !reflect.DeepEqual(p.Notes, want) {
		t.Errorf("notes = %v", p.Notes)
	}
}

// TestPlanRequiredTables: a command that writes the values file also adds
// the table of each required member of base that has none, so the sync of
// Apply writes no table and the values file is written one time (D21 d). A
// command that writes nothing leaves it to the sync (D14 d).
func TestPlanRequiredTables(t *testing.T) {
	sd := macFixture(t, "format = 4\n")
	f := &fakeSync{file: "/x/y"}
	f.install(t, sd)
	p, err := Plan(sd, List{Items: []Item{{Kind: AddTool, Names: []string{"c"}}}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if want := []string{"select c", "add [tools.a] (required by the base pack)"}; !reflect.DeepEqual(p.Notes, want) {
		t.Errorf("notes = %v, want %v", p.Notes, want)
	}
	if len(p.Changes) != 1 || !strings.Contains(string(p.Changes[0].Content), "[tools.a]") {
		t.Errorf("changes %v", p.Changes)
	}
	// The dry run of the sync saw the table, so it has none to add.
	if f.runs != 1 || !strings.Contains(f.saw[0], "[tools.a]") {
		t.Errorf("runs %d saw %q", f.runs, f.saw)
	}
	// An answer that gave the table keeps its keys.
	sd2 := fixture(t, source.Macos, map[string]string{"a": "[questions.k]\nquestion = \"K?\"\n", "c": ""},
		"[pack.base]\na = { required = true }\n[pack.dev]\nc = {}\n", "format = 4\n")
	(&fakeSync{}).install(t, sd2)
	p, err = Plan(sd2, List{Items: []Item{{Kind: AddTool, Names: []string{"c"}}}, Answers: []Answer{{Name: "a.k", Value: "v"}}}, Options{})
	if err != nil || !strings.Contains(string(p.Next), "k = \"v\"") {
		t.Errorf("err %v next:\n%s", problems(err), p.Next)
	}
	// Nothing to add: no write, the table stays for the sync.
	sd3 := macFixture(t, "format = 4\n[tools.c]\n")
	(&fakeSync{}).install(t, sd3)
	p, err = Plan(sd3, List{Items: []Item{{Kind: AddTool, Names: []string{"c"}}}}, Options{})
	if err != nil || len(p.Changes) != 0 || strings.Contains(string(p.Next), "[tools.a]") {
		t.Errorf("err %v changes %v next:\n%s", problems(err), p.Changes, p.Next)
	}
}

func TestPlanSyncFails(t *testing.T) {
	sd := macFixture(t, "format = 4\n")
	old := frontEnd
	t.Cleanup(func() { frontEnd = old })
	frontEnd = func(bool) FrontEnd {
		return func(_ []string, stdout, _ io.Writer) ([]target.Planned, []report.Result, fail.Code) {
			_, _ = io.WriteString(stdout, "the reason\n")
			return nil, nil, fail.Missing
		}
	}
	var out strings.Builder
	_, err := Plan(sd, List{Items: []Item{{Kind: AddTool, Names: []string{"c"}}}}, Options{Stdout: &out})
	var p *Problem
	if !errors.As(err, &p) || p.Code != fail.Missing || p.Msg != "" || out.String() != "the reason\n" {
		t.Errorf("err %v output %q", err, out.String())
	}
}

func TestApply(t *testing.T) {
	const cur = "format = 4\n"
	sd := macFixture(t, cur)
	f := &fakeSync{}
	f.install(t, sd)
	p, err := Plan(sd, List{Items: []Item{{Kind: AddTool, Names: []string{"c"}}}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	var steps []Step
	r := Apply(p, Options{Step: func(s Step) { steps = append(steps, s) }})
	if r.Code != fail.OK || !r.Synced || r.PutBack != nil || r.Err != nil {
		t.Fatalf("result %+v", r)
	}
	if b, _ := os.ReadFile(sd.Values); string(b) != string(p.Next) || f.saw[len(f.saw)-1] != string(p.Next) {
		t.Errorf("values %q, sync saw %q", b, f.saw)
	}
	if len(steps) != 1 || steps[0].Kind != Wrote || steps[0].Path != sd.Values {
		t.Errorf("steps %v", steps)
	}

	// A sync that fails: the values file is back as it was before Apply.
	sd = macFixture(t, cur)
	f = &fakeSync{code: fail.Network}
	f.install(t, sd)
	if p, err = Plan(sd, List{Items: []Item{{Kind: AddTool, Names: []string{"c"}}}}, Options{}); err != nil {
		t.Fatal(problems(err))
	}
	r = Apply(p, Options{})
	if r.Code != fail.Network || !r.Synced || !slices.Equal(r.PutBack, []string{sd.Values}) || r.Err != nil {
		t.Fatalf("result %+v", r)
	}
	if b, _ := os.ReadFile(sd.Values); string(b) != cur {
		t.Errorf("values %q, want %q", b, cur)
	}
	if !strings.Contains(f.saw[len(f.saw)-1], "[tools.c]") {
		t.Errorf("the sync did not see the new values file: %q", f.saw)
	}

	// A sync that stops with code 4 (the Mac init stage changed) keeps the
	// values file as the sync left it: Apply does not put it back.
	sd = macFixture(t, cur)
	f = &fakeSync{code: fail.Terminal}
	f.install(t, sd)
	if p, err = Plan(sd, List{Items: []Item{{Kind: AddTool, Names: []string{"c"}}}}, Options{}); err != nil {
		t.Fatal(problems(err))
	}
	if r = Apply(p, Options{}); r.Code != fail.Terminal || !r.Synced || r.PutBack != nil || r.Err != nil {
		t.Fatalf("result %+v", r)
	}
	if b, _ := os.ReadFile(sd.Values); string(b) != "broken\n" {
		t.Errorf("values %q, want the file of the sync", b)
	}

	// mac migrate on a Mac with no manifest runs the first setup in place
	// of the sync. A values file that it creates goes when the first setup
	// fails.
	f = &fakeSync{code: fail.Network}
	sd = macFixture(t, "")
	f.install(t, sd)
	if p, err = Plan(sd, List{Init: true}, Options{}); err != nil {
		t.Fatal(problems(err))
	}
	if !p.FirstSetup {
		t.Fatal("no manifest: the plan is not a first setup")
	}
	if r = Apply(p, Options{}); r.Code != fail.Network || !r.Synced || !slices.Equal(r.PutBack, []string{sd.Values}) || r.Err != nil {
		t.Fatalf("result %+v", r)
	}
	if !slices.Contains(f.last, macos.FirstSetupFlag) {
		t.Errorf("the first setup ran with %v", f.last)
	}
	if _, err := os.Stat(sd.Values); !os.IsNotExist(err) {
		t.Errorf("values file stays: %v", err)
	}

	// mac migrate on a Mac with a manifest writes the values file and runs
	// no sync: the user runs bootstrap mac sync next. A synced Mac has a
	// values file (else migrate stops: macos.LostValues).
	f = &fakeSync{code: fail.Network}
	sd = macFixture(t, "format = 4\n")
	f.install(t, sd)
	if err := os.WriteFile(macos.ManifestFile(os.Getenv), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if p, err = Plan(sd, List{Init: true}, Options{}); err != nil {
		t.Fatal(problems(err))
	}
	runs := f.runs
	if r = Apply(p, Options{}); r.Code != fail.OK || r.Synced || r.PutBack != nil || r.Err != nil {
		t.Fatalf("result %+v", r)
	}
	if f.runs != runs || p.FirstSetup || len(p.Files) != 0 {
		t.Errorf("migrate ran the sync: %d runs, first setup %v, files %v", f.runs-runs, p.FirstSetup, p.Files)
	}
	if b, _ := os.ReadFile(sd.Values); string(b) != string(p.Next) {
		t.Errorf("values %q, want %q", b, p.Next)
	}
}

func TestDetect(t *testing.T) {
	const repoKeys = "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"
	sd := fixture(t, source.Repo, map[string]string{
		"a": repoKeys,
		"b": repoKeys,
		"c": repoKeys,
		"d": repoKeys,
	}, "[pack.base]\na = { required = true }\n", "format = 4\n")
	scripts := map[string]string{
		"a": `{"result":"match","evidence":["f"],"message":"m"}`,
		"b": `{"result":"match","evidence":["f"],"message":"m"}`,
		"c": `{"result":"match","evidence":["g","h"],"message":"n"}`,
		"d": `{"result":"none","evidence":[],"message":"no"}`,
	}
	for tool, out := range scripts {
		p := filepath.Join(sd.Clone, "repo", "tools", tool, "scripts", "detect")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("#!/bin/bash\necho '"+out+"'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	d, err := Detect(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	if !reflect.DeepEqual(d.Tools, []string{"a", "b", "c", "d"}) || !reflect.DeepEqual(d.Offers, []string{"c"}) {
		t.Errorf("tools %v offers %v", d.Tools, d.Offers)
	}
	want := []Proposal{
		{Tool: "b", Shared: "f", Of: "a", Found: d.Found["b"]},
		{Tool: "c", Offered: true, Found: d.Found["c"]},
	}
	if !reflect.DeepEqual(d.Proposals, want) || d.Mismatch != nil {
		t.Errorf("proposals %+v mismatch %v", d.Proposals, d.Mismatch)
	}
	if items := d.Items([]string{"c"}, nil); len(items) != 1 || items[0].Kind != AddTool {
		t.Errorf("items %v", items)
	}
}

func TestPending(t *testing.T) {
	x := fixture(t, source.Macos, map[string]string{"t": `
[questions.a]
question = "A?"
group = "g"
[questions.b]
question = "B?"
group = "g"
[questions.d]
question = "D?"
`}, "[pack.base]\n", "format = 4\n[tools.t]\nd = \"v\"\n")
	sel, err := SelectionOf(x, x.Values, x.Values)
	if err != nil {
		t.Fatal(err)
	}
	names := func(given map[string]string, only map[string]bool) string {
		var out []string
		for _, q := range Pending(sel, given, only) {
			out = append(out, q.Name())
		}
		return strings.Join(out, " ")
	}
	if got := names(nil, nil); got != "t.a t.b" {
		t.Errorf("pending %q", got)
	}
	if got := names(map[string]string{"t.b": "x"}, nil); got != "t.a" {
		t.Errorf("pending %q", got)
	}
	if got := names(nil, map[string]bool{}); got != "" {
		t.Errorf("pending %q", got)
	}
}

// TestPlanInit: init on a new values file writes format = 4 and a table for
// each member of base (add pack base; D6, D16 c), not for a dependency. init on a file with format
// = 2 adds no member of base that is not required again.
func TestPlanInit(t *testing.T) {
	tools := map[string]string{"a": "", "b": "depends = [ \"e\" ]\n", "e": "", "h": "selectable = false\n"}
	const packs = "[pack.base]\na = { required = true }\nb = {}\nh = {}\n"
	sd := fixture(t, source.Macos, tools, packs, "")
	(&fakeSync{}).install(t, sd)
	p, err := Plan(sd, List{Init: true}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	// a is selected as a required member already: the table of a required
	// member comes from requiredTables.
	if want := []string{"create the values file", "select e (a dependency)", "select b", "add [tools.a] (required by the base pack)"}; !reflect.DeepEqual(p.Notes, want) {
		t.Errorf("notes = %v, want %v", p.Notes, want)
	}
	next := string(p.Next)
	if !strings.HasPrefix(next, MacHeader+"\n") || !strings.Contains(next, "format = 4") {
		t.Errorf("next:\n%s", next)
	}
	for _, tbl := range []string{"[tools.a]", "[tools.b]"} {
		if !strings.Contains(next, tbl) {
			t.Errorf("next lacks %s:\n%s", tbl, next)
		}
	}
	if strings.Contains(next, "tools.e") {
		t.Errorf("the dependency e has a table:\n%s", next)
	}
	if strings.Contains(next, "[tools.h]") || !reflect.DeepEqual(p.Skipped, []Skip{{"h", "selectable"}}) {
		t.Errorf("h: skipped %v next:\n%s", p.Skipped, next)
	}
	if p.AskOnly != nil {
		t.Errorf("askOnly = %v", p.AskOnly)
	}

	// The repo side: a new tools.toml with format = 4 and the tables, and a
	// new repo.toml with format = 4, the required keys and the unborn branch
	// main as its core branch (D48).
	rd := fixture(t, source.Repo, map[string]string{"a": "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"},
		"[pack.base]\na = { required = true }\n", "")
	(&fakeSync{}).install(t, rd)
	if p, err = Plan(rd, List{Init: true}, Options{}); err != nil {
		t.Fatal(problems(err))
	}
	if next := string(p.Next); !strings.HasPrefix(next, ToolsHeader+"\n") || !strings.Contains(next, "format = 4") || !strings.Contains(next, "[tools.a]") {
		t.Errorf("repo next:\n%s", next)
	}
	repoNew := string(p.RepoNew)
	for _, want := range []string{"format = 4", `repo_name = "`, `core_branches = [ "main" ]`, `environments = [ "dev" ]`} {
		if !strings.Contains(repoNew, want) {
			t.Errorf("repo.toml lacks %s:\n%s", want, repoNew)
		}
	}
	if paths := Paths(p.Changes); !reflect.DeepEqual(paths, []string{values.RepoFile(rd.Values), values.ToolsFile(rd.Values)}) {
		t.Errorf("repo changes = %v", paths)
	}

	// A file with format = 4 without the member b: init does not add it.
	sd2 := fixture(t, source.Macos, tools, packs, "format = 4\n\n[tools.a]\n")
	(&fakeSync{}).install(t, sd2)
	if p, err = Plan(sd2, List{Init: true}, Options{}); err != nil {
		t.Fatal(problems(err))
	}
	if len(p.Changes) != 0 || strings.Contains(string(p.Next), "[tools.b]") {
		t.Errorf("changes %v next:\n%s", p.Changes, p.Next)
	}
}

// TestPlanInitNoBase: with no pack base, init on a new values file adds no
// pack and no required table, and raises no error (D7).
func TestPlanInitNoBase(t *testing.T) {
	sd := fixture(t, source.Macos, map[string]string{"a": "", "b": ""}, "[pack.dev]\na = {}\n", "")
	(&fakeSync{}).install(t, sd)
	p, err := Plan(sd, List{Init: true}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if want := []string{"create the values file"}; !reflect.DeepEqual(p.Notes, want) {
		t.Errorf("notes = %v, want %v", p.Notes, want)
	}
	if next := string(p.Next); strings.Contains(next, "[tools.") {
		t.Errorf("next:\n%s", next)
	}

	rd := fixture(t, source.Repo, map[string]string{"a": "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"}, "[pack.dev]\na = {}\n", "")
	(&fakeSync{}).install(t, rd)
	if p, err = Plan(rd, List{Init: true}, Options{}); err != nil {
		t.Fatal(problems(err))
	}
	if next := string(p.Next); !strings.Contains(next, "format = 4") || strings.Contains(next, "[tools.") {
		t.Errorf("repo next:\n%s", next)
	}
}

// TestCoreBranches: the core branches of a new repo.toml are the candidates
// that exist, in the order of the list, else the current branch; a HEAD
// that is not on a branch is an error that names no branch (D6).
func TestCoreBranches(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	git("init", "-q", "-b", "work")
	if got, err := CoreBranches(root, []string{"trunk"}); err != nil || !reflect.DeepEqual(got, []string{"work"}) {
		t.Errorf("unborn = %v %v", got, err)
	}
	git("-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x")
	git("branch", "trunk")
	git("branch", "next")
	if got, err := CoreBranches(root, []string{"next", "gone", "trunk"}); err != nil || !reflect.DeepEqual(got, []string{"next", "trunk"}) {
		t.Errorf("candidates = %v %v", got, err)
	}
	if got, err := CoreBranches(root, nil); err != nil || !reflect.DeepEqual(got, []string{"work"}) {
		t.Errorf("no candidates = %v %v", got, err)
	}
	git("checkout", "-q", "--detach")
	for _, c := range []struct {
		cands []string
		want  string
	}{
		{[]string{"gone"}, root + " has no branch of core_branch_candidates, and HEAD is not on a branch"},
		{nil, root + ": HEAD is not on a branch"},
	} {
		_, err := CoreBranches(root, c.cands)
		if fail.CodeOf(err) != fail.Usage || !strings.Contains(err.Error(), c.want) || problemFix(err) != "check out a branch, then run bootstrap migrate again" {
			t.Errorf("detached %v: %v", c.cands, err)
		}
	}
}

// TestPlanInitCandidates: init writes the core_branch_candidates of the
// catalog that exist; with no clone or a catalog that opens with a problem,
// the list is empty, so CoreBranches gives the current branch.
func TestPlanInitCandidates(t *testing.T) {
	tool := "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\ncore_branch_candidates = [ \"trunk\", \"next\" ]\n"
	rd := fixture(t, source.Repo, map[string]string{"a": tool}, "[pack.base]\na = { required = true }\n", "")
	for _, args := range [][]string{{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x"}, {"branch", "next"}} {
		if out, err := exec.Command("git", append([]string{"-C", rd.Root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git: %s", out)
		}
	}
	(&fakeSync{}).install(t, rd)
	p, err := Plan(rd, List{Init: true}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if want := `core_branches = [ "next" ]`; !strings.Contains(string(p.RepoNew), want) {
		t.Errorf("repo.toml lacks %s:\n%s", want, p.RepoNew)
	}
	if got := initCandidates(rd.Clone); !reflect.DeepEqual(got, []string{"trunk", "next"}) {
		t.Errorf("initCandidates = %v", got)
	}
	if got := initCandidates(""); got != nil {
		t.Errorf("initCandidates without a clone = %v", got)
	}
	bad := filepath.Join(rd.Clone, "repo", "tools", "b", "tools.toml")
	if err := os.MkdirAll(filepath.Dir(bad), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("summary = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := initCandidates(rd.Clone); got != nil {
		t.Errorf("initCandidates of an index with a problem = %v", got)
	}
}

// ownPacks writes <text> to the packs.toml of the values folder of <sd>.
func ownPacks(t *testing.T, sd Side, text string) {
	t.Helper()
	if err := os.WriteFile(values.PacksFile(sd.Values), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestPlanOwnPacks: add pack finds an own pack, and gives one warning for each
// problem of the file.
func TestPlanOwnPacks(t *testing.T) {
	const at = ".config/bootstrap/packs.toml"
	const wins = at + ": the own pack inner has the name of a catalog pack - the own pack wins"
	const bad = at + ": nope is not a bootstrap tool (named in pack bad) - the own pack bad is left out"
	for _, c := range []struct {
		name, own string
		packs     []string
		notes     []string
		warnings  []string
	}{
		{name: "an own pack", own: "[pack.own.n]\nskills = [\n  \"o\",\n]\n[pack.own.m]\n", packs: []string{"own"},
			notes: []string{"select m", "select n", `add "o" to n.skills`}},
		{name: "a catalog pack and an own pack in an own pack", own: "[pack.own]\n\"pack:other\" = {}\n\"pack:mine\" = {}\n[pack.mine]\nm = { items = [ \"o\" ] }\n", packs: []string{"own"},
			notes: []string{"select m", "select n", `add "o" to m.items`, `set n.kind = "other"`, `add "y" to n.skills`}},
		{name: "a name that both have", own: "[pack.inner]\nm = { items = [ \"o\" ] }\n", packs: []string{"inner"},
			notes: []string{"select m", `add "o" to m.items`}, warnings: []string{wins}},
		{name: "an own pack over the catalog pack of its name", own: "[pack.inner]\n\"pack:inner\" = {}\nm = { items = [ \"o\" ] }\n", packs: []string{"inner"},
			notes: []string{"select m", "select n", `add "o" to m.items`, `add "i" to m.items`, `set n.kind = "inner"`, `add "z" to n.skills`}, warnings: []string{wins}},
		{name: "a catalog pack that names a name that both have", own: "[pack.inner]\nm = { items = [ \"o\" ] }\n", packs: []string{"web"},
			notes:    []string{"select m", "select n", `set n.kind = "web"`, `add "x", "y" to n.skills`, `set n.who = "pack"`, `add "i" to m.items`, `add "z" to n.skills`},
			warnings: []string{wins, `the pack web gives "web" for n.kind and the pack inner gives "inner" - the value of web wins`}},
		{name: "an own pack and the catalog pack of its name give a value", own: "[pack.inner]\n\"pack:inner\" = {}\nn = { kind = \"mine\" }\n", packs: []string{"inner"},
			notes:    []string{"select n", "select m", `set n.kind = "mine"`, `add "i" to m.items`, `add "z" to n.skills`},
			warnings: []string{wins, `the own pack inner gives "mine" for n.kind and the catalog pack inner gives "inner" - the value of the own pack inner wins`}},
		{name: "a control character in a value", own: "[pack.own]\nn = { kind = \"a\\u001b\\u009b\" }\n", packs: []string{"own"},
			notes: []string{"select n", `set n.kind = "a\u001b\u009b"`}},
		{name: "a pack that is not valid is left out", own: "[pack.bad]\nnope = {}\n[pack.own]\nm = {}\n", packs: []string{"own"},
			notes: []string{"select m"}, warnings: []string{bad}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := valueFixture(t, "")
			ownPacks(t, sd, c.own)
			(&fakeSync{}).install(t, sd)
			for _, dry := range []bool{true, false} {
				p, err := Plan(sd, List{Items: []Item{{Kind: AddPack, Names: c.packs}}}, Options{DryRun: dry})
				if err != nil {
					t.Fatal(problems(err))
				}
				if !slices.Equal(p.Notes, c.notes) || !slices.Equal(p.Warnings, c.warnings) {
					t.Errorf("notes = %q\nwant    %q\nwarnings = %q\nwant       %q", p.Notes, c.notes, p.Warnings, c.warnings)
				}
			}
		})
	}
}

// TestPlanOwnPacksStops: add pack of an own pack that is not valid, and of an
// unknown name with a file that does not parse, is code 2. Another item, and
// migrate, do not read the file, but the temporary values have it.
func TestPlanOwnPacksStops(t *testing.T) {
	sd := valueFixture(t, "")
	(&fakeSync{}).install(t, sd)
	add := func(names ...string) (*PlanResult, error) {
		return Plan(sd, List{Items: []Item{{Kind: AddPack, Names: names}}}, Options{})
	}
	stops := func(where, name, want string, code fail.Code) {
		t.Helper()
		if _, err := add(name); fail.CodeOf(err) != code || !strings.Contains(strings.Join(problems(err), "|"), want) {
			t.Errorf("%s: code %d, %q", where, fail.CodeOf(err), problems(err))
		}
	}
	stops("no file", "own", "own is not a bootstrap pack", fail.Missing)
	ownPacks(t, sd, "[pack.own]\nnope = {}\n[pack.inner]\nnope = {}\n")
	stops("not valid", "own", "nope is not a bootstrap tool (named in pack own)", fail.Usage)
	stops("not valid, with the name of a catalog pack", "inner", "nope is not a bootstrap tool (named in pack inner)", fail.Usage)
	stops("an unknown name", "other2", "other2 is not a bootstrap pack", fail.Missing)

	ownPacks(t, sd, "[pack.own\n")
	stops("broken", "own", "cannot read .config/bootstrap/packs.toml: ", fail.Usage)
	p, err := add("other")
	if err != nil || len(p.Warnings) != 1 || !strings.HasPrefix(p.Warnings[0], "cannot read .config/bootstrap/packs.toml: ") {
		t.Errorf("broken, a catalog pack: %v %q", problems(err), p.Warnings)
	}
	if p, err = Plan(sd, List{Items: []Item{{Kind: AddTool, Names: []string{"m"}}}}, Options{}); err != nil || len(p.Warnings) != 0 {
		t.Errorf("broken, add tool: %v %q", problems(err), p.Warnings)
	}

	rd := fixture(t, source.Repo, map[string]string{"a": "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"},
		"[pack.base]\na = { required = true }\n", "")
	(&fakeSync{}).install(t, rd)
	if err := os.MkdirAll(rd.Values, 0o755); err != nil {
		t.Fatal(err)
	}
	ownPacks(t, rd, "[pack.own\n")
	if p, err := Plan(rd, List{Init: true}, Options{}); strings.Contains(strings.Join(append(problems(err), p.Warnings...), "|"), "packs.toml") {
		t.Errorf("migrate: %v %q", problems(err), p.Warnings)
	}
}

// TestLayoutPacks: the temporary values of a plan have the own packs, so the
// dry run of the sync finds a recorded own pack.
func TestLayoutPacks(t *testing.T) {
	sd := valueFixture(t, "")
	packs := func() (string, error) {
		t.Helper()
		dir, _, err := (&PlanResult{Side: sd}).layout(t.TempDir())
		if err != nil {
			t.Fatal(problems(err))
		}
		b, err := os.ReadFile(values.PacksFile(dir))
		return string(b), err
	}
	if _, err := packs(); !os.IsNotExist(err) {
		t.Errorf("no file: %v", err)
	}
	const text = "[pack.own]\nm = {}\n"
	ownPacks(t, sd, text)
	if got, err := packs(); err != nil || got != text {
		t.Errorf("%v %q", err, got)
	}
}

// TestPlanPackProjects: add pack records each named pack at the end of the
// list of each project (D2, D4). The rest of repo.toml stays, and the plan has
// one change of it with a note for each record.
func TestPlanPackProjects(t *testing.T) {
	const head = "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n"
	const text = head + "\n# The site.\n[projects.web]\nfolder = \"web\" # here\n\n[projects.api]\nfolder = \"api\"\npacks = [\n  \"base\", # one\n]\n"
	web := func(packs string) string {
		return strings.Replace(text, "# here\n", "# here\npacks = [ "+packs+" ]\n", 1)
	}
	for _, c := range []struct {
		name, tools string
		list        List
		want        string // The new repo.toml, or "" with no change.
		note        string
		notes       []string
		reasons     []string
	}{
		{name: "a pack and its tools", list: List{Items: []Item{{Kind: AddPack, Names: []string{"other"}, Projects: []string{"web"}}}, Answers: []Answer{FlagAnswer("n.who=me")}},
			want: web(`"other"`), note: "record the pack other on the project web",
			notes: []string{"select n", `set n.kind = "other"`, `add "y" to n.skills`, "answer n.who"}},
		{name: "only the record", tools: "[tools.n]\nkind = \"other\"\nskills = [ \"y\" ]\n",
			list: List{Items: []Item{{Kind: AddPack, Names: []string{"other"}, Projects: []string{"web", "web"}}}},
			want: web(`"other"`), note: "record the pack other on the project web"},
		{name: "a record that is there", list: List{Items: []Item{{Kind: AddPack, Names: []string{"base"}, Projects: []string{"api"}}}},
			reasons: []string{"base is already selected"}},
		{name: "a nested pack is not recorded, and an excluded member changes no record",
			list: List{Items: []Item{{Kind: AddPack, Names: []string{"web"}, Exclude: []string{"n"}, Projects: []string{"web"}}}},
			want: web(`"web"`), note: "record the pack web on the project web",
			notes: []string{"select m", `add "i" to m.items`}},
		{name: "two packs and two projects", tools: "[tools.n]\nkind = \"other\"\nskills = [ \"y\" ]\n",
			list: List{Items: []Item{{Kind: AddPack, Names: []string{"other", "base"}, Projects: []string{"web", "api"}}}},
			want: strings.Replace(web(`"other", "base"`), "  \"base\", # one\n", "  \"base\", # one\n  \"other\",\n", 1),
			note: "record the pack other on the project web; record the pack other on the project api; record the pack base on the project web"},
		{name: "a new project of the plan", tools: "[tools.n]\nkind = \"other\"\nskills = [ \"y\" ]\n",
			list: List{Projects: []projects.Project{{Name: "cli", Folder: "cli"}}, Items: []Item{{Kind: AddPack, Names: []string{"other"}, Projects: []string{"cli"}}}},
			want: text + "\n[projects.cli]\nfolder = \"cli\"\npacks = [ \"other\" ]\n",
			note: "add the projects cli; record the pack other on the project cli"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := valueFixture(t, c.tools)
			repoFile := values.RepoFile(sd.Values)
			if err := os.WriteFile(repoFile, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			(&fakeSync{}).install(t, sd)
			// The dry run of the sync sees the new repo.toml.
			saw, fake := "", frontEnd(false)
			frontEnd = func(bool) FrontEnd {
				return func(args []string, stdout, stderr io.Writer) ([]target.Planned, []report.Result, fail.Code) {
					b, _ := os.ReadFile(values.RepoFile(os.Getenv("BOOTSTRAP_VALUES")))
					saw = string(b)
					return fake(args, stdout, stderr)
				}
			}
			p, err := Plan(sd, c.list, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			var got []Change
			for _, ch := range p.Changes {
				if ch.Path == repoFile {
					got = append(got, ch)
				}
			}
			if c.want == "" {
				if len(got) != 0 || saw != text {
					t.Errorf("changes %+v, the sync saw\n%s", got, saw)
				}
			} else if len(got) != 1 || string(got[0].Content) != c.want || got[0].Note != c.note || saw != c.want {
				t.Errorf("changes %+v\nwant %q\n%s\nthe sync saw\n%s", got, c.note, c.want, saw)
			}
			if !slices.Equal(p.Notes, c.notes) || !slices.Equal(p.Reasons, c.reasons) {
				t.Errorf("notes %q, reasons %q", p.Notes, p.Reasons)
			}
		})
	}
}

// TestPlanPackProjectsStops: an unknown project is code 2 with the command
// that adds it (D8), and a failed sync puts repo.toml back.
func TestPlanPackProjectsStops(t *testing.T) {
	sd := valueFixture(t, "")
	repoFile := values.RepoFile(sd.Values)
	const text = "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n[projects.web]\nfolder = \"web\"\n"
	if err := os.WriteFile(repoFile, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	(&fakeSync{code: fail.Other}).install(t, sd)
	item := func(ps ...string) List {
		return List{Items: []Item{{Kind: AddPack, Names: []string{"other"}, Projects: ps}}}
	}
	_, err := Plan(sd, item("web", "nope"), Options{})
	want := []string{"nope is not a project of .config/bootstrap/repo.toml - add it with bootstrap config set repo.projects.nope.folder <folder>"}
	if got := problems(err); fail.CodeOf(err) != fail.Usage || !slices.Equal(got, want) {
		t.Errorf("code %d problems %q, want %q", fail.CodeOf(err), got, want)
	}
	p, err := Plan(sd, item("web"), Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if r := Apply(p, Options{}); !slices.Equal(r.PutBack, []string{repoFile, sd.EditFile()}) || r.Err != nil {
		t.Fatalf("result %+v", r)
	}
	if after, _ := os.ReadFile(repoFile); string(after) != text {
		t.Errorf("repo.toml %q", after)
	}
}
