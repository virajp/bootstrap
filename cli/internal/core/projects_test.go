package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/projects"
)

// A detect script that matches when the file of its first argument is in
// its folder, with that file as the evidence.
const fileScript = `#!/bin/bash
cat > /dev/null
if [ -f %s ]; then echo '{"result":"match","evidence":["%s"],"message":"found"}'
else echo '{"result":"none","evidence":[],"message":"no"}'; fi
`

// A detect script that reads the candidate folders of its input and reports
// each one that holds the file FILE as a project, with the evidence of each
// one relative to the root.
const projectScript = `#!/bin/bash
in=$(cat)
list=$(printf '%s' "$in" | sed 's/.*"folders":\[\([^]]*\)\].*/\1/' | tr ',' '\n' | tr -d '"')
ev=""; pr=""
while IFS= read -r f; do
  [ -n "$f" ] || continue
  if [ -f "$f/FILE" ]; then
    p="$f/FILE"; [ "$f" = . ] && p="FILE"
    ev="$ev${ev:+,}\"$p\""; pr="$pr${pr:+,}\"$f\""
  fi
done <<< "$list"
if [ -n "$pr" ]; then echo "{\"result\":\"match\",\"evidence\":[$ev],\"projects\":[$pr],\"message\":\"found\"}"
else echo '{"result":"none","evidence":[],"message":"no"}'; fi
`

// projects gives the projectScript of the file <name>.
func projectsOf(name string) string { return strings.ReplaceAll(projectScript, "FILE", name) }

// printScript gives a detect script that prints <out>.
func printScript(out string) string { return "#!/bin/bash\ncat > /dev/null\necho '" + out + "'\n" }

// projectTool is a tool of the project fixture: its category, root_only,
// its detect script, and its workspace reader (none when empty).
type projectTool struct {
	category string
	rootOnly bool
	script   string
	reader   string
}

// A workspace reader that gives the members of its argument for the root
// when the root has pnpm-workspace.yaml, and keeps its input in the file
// $READER_IN when it is set.
const membersReader = `#!/bin/bash
in=$(cat)
[ -z "$READER_IN" ] || printf '%%s' "$in" > "$READER_IN"
if [ -f pnpm-workspace.yaml ]; then echo '{"workspaces":[{"root":".","members":[%s]}]}'
else echo '{"workspaces":[]}'; fi
`

// A workspace reader that fails.
const failedReader = `#!/bin/bash
cat > /dev/null
echo 'pnpm-workspace.yaml cannot be read' >&2
exit 2
`

// projectFixture is a repo side with the tools <tools>, each selected by
// <selected>, the repo.toml keys <repoExtra>, and the files <files> in the
// git repository of the values.
func projectFixture(t *testing.T, tools map[string]projectTool, selected []string, repoExtra string, files map[string]string) Side {
	t.Helper()
	clone, root := t.TempDir(), t.TempDir()
	write := func(p, text string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(clone, "repo", "categories.toml"), "[category.core]\ntitle = \"Core\"\n[category.languages]\ntitle = \"Languages\"\n[category.package-managers]\ntitle = \"Package managers\"\n[category.containers]\ntitle = \"Containers\"\n", 0o644)
	write(filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\n", 0o644)
	texts := map[string]string{}
	// The first tool with a reader declares tasks_root, which a [tasks]
	// entry needs.
	rootOwner := ""
	for name, tl := range tools {
		if tl.reader != "" && (rootOwner == "" || name < rootOwner) {
			rootOwner = name
		}
	}
	for name, tl := range tools {
		texts[name] = "summary = \"A tool\"\ncategory = \"" + tl.category + "\"\ndefault_envs = [ \"dev\" ]\ndepends = []\nroot_only = " + map[bool]string{true: "true", false: "false"}[tl.rootOnly] + "\n"
		if name == rootOwner {
			texts[name] += "tasks_root = \".config/mise/tasks\"\n"
		}
		if tl.reader != "" {
			texts[name] += "workspace_reader = \"_scripts/ws\"\n[tasks.\"_scripts/ws\"]\nlibrary = true\nsource = \"ws\"\n"
		}
	}
	texts = declareRepo(texts)
	for name, tl := range tools {
		text := texts[name]
		write(filepath.Join(clone, "repo", "tools", name, "tools.toml"), text, 0o644)
		write(filepath.Join(clone, "repo", "tools", name, "scripts", "detect"), tl.script, 0o755)
		if tl.reader != "" {
			write(filepath.Join(clone, "repo", "tools", name, "tasks", "ws"), tl.reader, 0o755)
		}
	}
	if out, err := exec.Command("git", "-C", root, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("git init: %s", out)
	}
	sd := Side{Root: root, Clone: clone, Pwd: root, Values: filepath.Join(root, ".config", "bootstrap")}
	write(filepath.Join(sd.Values, "repo.toml"), "format = 4\nrepo_name = \"My_Repo\"\ncore_branches = [ \"main\" ]\n"+repoExtra, 0o644)
	tt := "format = 4\n"
	for _, s := range selected {
		tt += "[tools." + s + "]\n"
	}
	write(sd.EditFile(), tt, 0o644)
	for p, text := range files {
		write(filepath.Join(root, p), text, 0o644)
	}
	return sd
}

func script(f, name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(f, "%%", "\x00"), "%s", name), "\x00", "%")
}

// monorepoTools are the tools of the monorepo case.
func monorepoTools() map[string]projectTool {
	return map[string]projectTool{
		"golang": {"languages", false, projectsOf("go.mod"), ""},
		"nodejs": {"languages", false, projectsOf("package.json"), ""},
		"pn":     {"package-managers", false, projectsOf("pnpm-workspace.yaml"), script(membersReader, `"apps/web"`)},
		"gitx":   {"core", false, script(fileScript, "README.md"), ""},
		"dock":   {"containers", true, script(fileScript, "Dockerfile"), ""},
		"extra":  {"languages", false, projectsOf("extra.txt"), ""},
		"wk":     {"languages", false, script(fileScript, "nothing.here"), script(membersReader, "")},
	}
}

// monorepoFiles are the files of the monorepo case.
var monorepoFiles = map[string]string{
	".gitignore":                  "ignored/\n",
	"pnpm-workspace.yaml":         "packages:\n  - \"apps/*\"\n  - \".\"\n",
	"README.md":                   "",
	"apps/web/package.json":       "{}",
	"apps/web/README.md":          "",
	"apps/web/Dockerfile":         "",
	"apps/web/src/go.mod":         "",
	"apps/My_Api/go.mod":          "",
	"tools/x/web/package.json":    "{}",
	"node_modules/p/package.json": "{}",
	"ignored/go.mod":              "",
	"deep/a/b/c/d/go.mod":         "",
	"srv/go.mod":                  "",
	"srv/inner/go.mod":            "",
	"only/extra.txt":              "",
	"___/go.mod":                  "",
}

// TestDetectProjects: the project pass on a monorepo. Each script runs one
// time, in the root, and the projects are the folders that the selected and
// the offered tools report (D1, D2, D5): the engine has no depth limit and
// no nesting rule across tools. The root, which pn reports, is a project
// beside the others (D5 3), and apps/web, a member of the workspace of the
// root, is not a project of its own (D17 4).
func TestDetectProjects(t *testing.T) {
	tools := monorepoTools()
	readerIn := filepath.Join(t.TempDir(), "reader.in")
	tools["wk"] = projectTool{"languages", false, script(fileScript, "nothing.here"), strings.ReplaceAll(script(membersReader, ""), "$READER_IN", readerIn)}
	sd := projectFixture(t, tools, []string{"golang", "nodejs", "pn", "gitx", "dock"},
		"[projects.listed]\nfolder = \"srv\"\n", monorepoFiles)
	d, err := Detect(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	// srv is listed; node_modules and ignored are not candidates; ___ has
	// no name (D16).
	want := []projects.Project{
		{Name: "my-repo", Folder: "."},
		{Name: "my-api", Folder: "apps/My_Api"},
		{Name: "src", Folder: "apps/web/src"},
		{Name: "d", Folder: "deep/a/b/c/d"},
		{Name: "only", Folder: "only"},
		{Name: "inner", Folder: "srv/inner"},
		{Name: "web", Folder: "tools/x/web"},
	}
	if !reflect.DeepEqual(d.Projects, want) {
		t.Errorf("projects %+v", d.Projects)
	}
	if len(d.Warnings) != 1 || !strings.Contains(d.Warnings[0], "the folder ___ is not proposed") {
		t.Errorf("warnings %q", d.Warnings)
	}
	// Each project links to each tool that reported its folder, the listed
	// one too; nodejs reports apps/web, a member of the workspace of the
	// root, so it links to the root (D20 b); gitx reports no project; dock
	// is root_only.
	wantLinks := []Link{
		{Tool: "extra", Projects: []string{"only"}},
		{Tool: "golang", Projects: []string{"listed", "my-api", "src", "d", "inner"}},
		{Tool: "nodejs", Projects: []string{"my-repo", "web"}},
		{Tool: "pn", Projects: []string{"my-repo"}},
	}
	if !reflect.DeepEqual(d.Links, wantLinks) {
		t.Errorf("links %+v", d.Links)
	}
	// extra is not selected and gives match: it is offered.
	if !reflect.DeepEqual(d.Offers, []string{"extra"}) || d.Found["extra"].Evidence[0] != "only/extra.txt" {
		t.Errorf("offers %v, extra %+v", d.Offers, d.Found["extra"])
	}
	// The reader of each tool runs, selected or not: the input of a tool
	// that is not selected has its name and the values {}, and each has
	// the candidate folders, the root first (D12 1, D17 j, D20 h).
	in, err := os.ReadFile(readerIn)
	if err != nil || !strings.HasPrefix(string(in), `{"tool":"wk","values":{},"repo":{"root":`) ||
		!strings.Contains(string(in), `"folders":[".","___","apps","apps/My_Api",`) ||
		strings.Contains(string(in), "node_modules") {
		t.Errorf("reader input %q, %v", in, err)
	}
}

// TestDetectInput: each detect script gets the candidate folders and the
// declared folders of its tool, [] when none (D2, D20 a).
func TestDetectInput(t *testing.T) {
	keep := func(file string) string {
		return "#!/bin/bash\ncat > " + file + "\necho '{\"result\":\"none\",\"evidence\":[],\"message\":\"\"}'\n"
	}
	dir := t.TempDir()
	sd := projectFixture(t, map[string]projectTool{
		"golang": {"languages", false, keep(filepath.Join(dir, "golang")), ""},
		"nodejs": {"languages", false, keep(filepath.Join(dir, "nodejs")), ""},
	}, []string{"golang", "nodejs"}, "[projects.api]\nfolder = \"api\"\n", map[string]string{"api/go.mod": ""})
	toolsText, _ := os.ReadFile(sd.EditFile())
	if err := os.WriteFile(sd.EditFile(), []byte(strings.Replace(string(toolsText), "[tools.golang]\n", "[tools.golang]\nprojects = [\"api\"]\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Detect(sd); err != nil {
		t.Fatal(problems(err))
	}
	for tool, want := range map[string]string{"golang": `"folders":[".","api"],"declared":["api"]}`, "nodejs": `"folders":[".","api"],"declared":[]}`} {
		if b, err := os.ReadFile(filepath.Join(dir, tool)); err != nil || !strings.HasSuffix(string(b), want) {
			t.Errorf("input of %s %q, %v", tool, b, err)
		}
	}
}

// TestDetectReaderFails: a workspace reader that fails stops detect with
// code 2 and its stderr line (D12 2).
func TestDetectReaderFails(t *testing.T) {
	tools := monorepoTools()
	tools["pn"] = projectTool{"package-managers", false, projectsOf("pnpm-workspace.yaml"), failedReader}
	sd := projectFixture(t, tools, []string{"pn"}, "", map[string]string{"pnpm-workspace.yaml": ""})
	_, err := Detect(sd)
	got := strings.Join(problems(err), "\n")
	if !strings.Contains(got, "repo/tools/pn/tasks/ws: pnpm-workspace.yaml cannot be read") ||
		!strings.Contains(got, "repo/tools/pn/tasks/ws failed with exit code 2") {
		t.Errorf("problems %q", got)
	}
	var p *Problem
	if !errors.As(err, &p) || p.Code != fail.Usage {
		t.Errorf("error %v", err)
	}
}

// TestDetectRootProject: a tool that reports the root gives the root
// project, named repo_name, and the link of that tool; a tool that reports
// no project links to nothing (D5 3, D5 4). A second detect with the project
// and the links written proposes nothing.
func TestDetectRootProject(t *testing.T) {
	tools := monorepoTools()
	sd := projectFixture(t, tools, []string{"golang", "gitx", "pn"}, "", map[string]string{"go.mod": "", "README.md": "", "src/main.go": ""})
	d, err := Detect(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	if !reflect.DeepEqual(d.Projects, []projects.Project{{Name: "my-repo", Folder: "."}}) {
		t.Errorf("projects %+v", d.Projects)
	}
	if !reflect.DeepEqual(d.Links, []Link{{Tool: "golang", Projects: []string{"my-repo"}}}) {
		t.Errorf("links %+v", d.Links)
	}
	// The plan of detect --add writes both files together (D9, D19).
	(&fakeSync{}).install(t, sd)
	p, err := Plan(sd, List{Projects: d.Projects, Links: d.Links}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if err := Apply(p, Options{}).Err; err != nil {
		t.Fatal(problems(err))
	}
	repoText, _ := os.ReadFile(filepath.Join(sd.Values, "repo.toml"))
	toolsText, _ := os.ReadFile(sd.EditFile())
	if !strings.Contains(string(repoText), "[projects.my-repo]\nfolder = \".\"") || !strings.Contains(string(toolsText), "[tools.golang]\nprojects = [ \"my-repo\" ]") {
		t.Errorf("repo.toml %q, tools.toml %q", repoText, toolsText)
	}
	d, err = Detect(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	if len(d.Projects) != 0 || len(d.Links) != 0 {
		t.Errorf("second detect: projects %+v links %+v", d.Projects, d.Links)
	}
}

// TestDetectRootBeside: the root is a project beside the other projects, and
// a project in a folder of a project of another tool is a project too (D3,
// D5 3).
func TestDetectRootBeside(t *testing.T) {
	sd := projectFixture(t, monorepoTools(), []string{"golang", "nodejs"}, "", map[string]string{"go.mod": "", "api/go.mod": "", "api/web/package.json": "{}"})
	d, err := Detect(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	if !reflect.DeepEqual(d.Projects, []projects.Project{{Name: "my-repo", Folder: "."}, {Name: "api", Folder: "api"}, {Name: "web", Folder: "api/web"}}) ||
		!reflect.DeepEqual(d.Links, []Link{{Tool: "golang", Projects: []string{"my-repo", "api"}}, {Tool: "nodejs", Projects: []string{"web"}}}) {
		t.Errorf("projects %+v links %+v", d.Projects, d.Links)
	}
}

// TestDetectRootName: when the name of the root is the name of a project in
// another folder, the root gets the name root; when root is in use too, one
// warning names the conflict and the root is not proposed (D15 2, D17 5).
func TestDetectRootName(t *testing.T) {
	files := map[string]string{"go.mod": "", "my-repo/go.mod": ""}
	sd := projectFixture(t, monorepoTools(), []string{"golang"}, "", files)
	d, err := Detect(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	if !reflect.DeepEqual(d.Projects, []projects.Project{{Name: "root", Folder: "."}, {Name: "my-repo", Folder: "my-repo"}}) || len(d.Warnings) != 0 {
		t.Errorf("projects %+v warnings %q", d.Projects, d.Warnings)
	}
	files["other/x.txt"] = ""
	sd = projectFixture(t, monorepoTools(), []string{"golang"}, "[projects.root]\nfolder = \"other\"\n", files)
	if d, err = Detect(sd); err != nil {
		t.Fatal(problems(err))
	}
	if !reflect.DeepEqual(d.Projects, []projects.Project{{Name: "my-repo", Folder: "my-repo"}}) || len(d.Warnings) != 1 ||
		!strings.Contains(d.Warnings[0], "the names my-repo and root are the names of other projects - run bootstrap config set repo.projects.<name>.folder . with a free name") {
		t.Errorf("projects %+v warnings %q", d.Projects, d.Warnings)
	}
}

// TestDetectRefused: an output that breaks the projects contract stops
// detect with code 2 and a message that names the script and the path (D5
// 5).
func TestDetectRefused(t *testing.T) {
	for out, want := range map[string]string{
		`{"result":"none","evidence":[],"projects":["api"]}`:      "repo/tools/golang/scripts/detect printed the result none with the projects api",
		`{"result":"match","evidence":[],"projects":["/abs"]}`:    "repo/tools/golang/scripts/detect printed the project folder '/abs', which is not a clean folder",
		`{"result":"match","evidence":[],"projects":["../x"]}`:    "repo/tools/golang/scripts/detect printed the project folder '../x', which is not a clean folder",
		`{"result":"match","evidence":[],"projects":["api/"]}`:    "repo/tools/golang/scripts/detect printed the project folder 'api/', which is not a clean folder",
		`{"result":"match","evidence":[],"projects":["nope"]}`:    "repo/tools/golang/scripts/detect printed the project folder 'nope', which is not one of the folders of its input",
		`{"result":"match","evidence":[],"projects":["."],"x":1}`: "",
	} {
		sd := projectFixture(t, map[string]projectTool{"golang": {"languages", false, printScript(out), ""}}, []string{"golang"}, "", map[string]string{"api/go.mod": ""})
		_, err := Detect(sd)
		got := strings.Join(problems(err), "\n")
		var p *Problem
		if want == "" {
			if err != nil {
				t.Errorf("%s: %v", out, got)
			}
		} else if !strings.Contains(got, want) || !errors.As(err, &p) || p.Code != fail.Usage {
			t.Errorf("%s: problems %q", out, got)
		}
	}
	sd := projectFixture(t, map[string]projectTool{"dock": {"containers", true, printScript(`{"result":"match","evidence":[],"projects":["."]}`), ""}}, []string{"dock"}, "", nil)
	if _, err := Detect(sd); !strings.Contains(strings.Join(problems(err), "\n"), "repo/tools/dock/scripts/detect printed the projects ., but its tool is root_only") {
		t.Errorf("root_only: %v", problems(err))
	}
}

// TestPlanProjectsRestore: a failed sync puts repo.toml back.
func TestPlanProjectsRestore(t *testing.T) {
	sd := projectFixture(t, monorepoTools(), []string{"golang"}, "", nil)
	before, _ := os.ReadFile(filepath.Join(sd.Values, "repo.toml"))
	(&fakeSync{code: 1}).install(t, sd)
	p, err := Plan(sd, List{Projects: []projects.Project{{Name: "x", Folder: "."}}, Links: []Link{{Tool: "golang", Projects: []string{"x"}}}}, Options{})
	if err != nil {
		t.Fatal(problems(err))
	}
	if r := Apply(p, Options{}); !slices.Equal(r.PutBack, []string{filepath.Join(sd.Values, "repo.toml"), sd.EditFile()}) || r.Err != nil {
		t.Fatalf("result %+v", r)
	}
	if after, _ := os.ReadFile(filepath.Join(sd.Values, "repo.toml")); string(after) != string(before) {
		t.Errorf("repo.toml %q", after)
	}
}
