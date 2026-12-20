package repo

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// TestCheckProjectFolders: a listed project whose folder is not there is a
// finding with code 2 (D10).
func TestCheckProjectFolders(t *testing.T) {
	root := checkRepo(t, repoHead+"environments = [\"dev\"]\n[projects.web]\nfolder = \"web\"\n[projects.api]\nfolder = \"api\"\n", "format = 4\n")
	if err := os.MkdirAll(filepath.Join(root, "api"), 0o755); err != nil {
		t.Fatal(err)
	}
	stages, _, code, errText := runCheck(t)
	st := stageOf(t, stages, "projects")
	if code != fail.Usage || st.Status != StageFail || len(st.Findings) != 1 ||
		!strings.Contains(st.Findings[0].Message, "[projects.web].folder = web in") || st.Findings[0].Code != fail.Usage {
		t.Errorf("code %d, stage %+v, stderr %q", code, st, errText)
	}
	if s := stageOf(t, stages, "project-links"); s.Status != StageSkipped {
		t.Errorf("project-links %+v", s)
	}
}

// TestCheckProjectNames: a projects list with a name that repo.toml does
// not have stops the values stage with code 2 (D7).
func TestCheckProjectNames(t *testing.T) {
	checkRepo(t, repoHead+"environments = [\"dev\"]\n", "format = 4\n[tools.a]\nprojects = [\"web\"]\n")
	stages, _, code, errText := runCheck(t)
	st := stageOf(t, stages, "values")
	if code != fail.Usage || st.Status != StageFail || !strings.Contains(errText, "names web, which is not a [projects.<name>] table of repo.toml") {
		t.Errorf("code %d, stage %+v, stderr %q", code, st, errText)
	}
}

// reportScript is a detect script that reports each candidate folder of its
// input that holds the file FILE as a project. FILE "!" + text makes a script
// that prints the text.
const reportScript = `in=$(cat)
list=$(printf '%s' "$in" | sed 's/.*"folders":\[\([^]]*\)\].*/\1/' | tr ',' '\n' | tr -d '"')
pr=""
while IFS= read -r f; do
  [ -n "$f" ] || continue
  [ -f "$f/FILE" ] && pr="$pr${pr:+,}\"$f\""
done <<< "$list"
if [ -n "$pr" ]; then echo "{\"result\":\"match\",\"evidence\":[],\"projects\":[$pr]}"
else echo '{"result":"none","evidence":[]}'; fi
`

// linksRepo is a clone with the tools <tools> (name: category, root_only,
// the file of its detect script, its workspace reader or empty), and a git
// repository with the files <files>, the projects <repoExtra> and the tool
// values <toolsText>. It gives the state of a check of the links, and its
// stderr.
func linksRepo(t *testing.T, tools map[string][4]string, files map[string]string, repoExtra, toolsText string) (*state, *bytes.Buffer) {
	t.Helper()
	clone, root := t.TempDir(), t.TempDir()
	all := map[string]string{
		filepath.Join(clone, "repo/categories.toml"): "[category.core]\ntitle = \"Core\"\n[category.package-managers]\ntitle = \"P\"\n[category.languages]\ntitle = \"L\"\n",
	}
	exec755 := map[string]bool{}
	owner := ""
	for name, tl := range tools {
		if tl[3] != "" && (owner == "" || name < owner) {
			owner = name
		}
	}
	for name, tl := range tools {
		text := "summary = \"A\"\ncategory = \"" + tl[0] + "\"\ndefault_envs = [ \"dev\" ]\ndepends = []\nroot_only = " + tl[1] + "\n"
		if name == owner {
			text += "tasks_root = \".config/mise/tasks\"\n"
		}
		if tl[3] != "" {
			text += "workspace_reader = \"_scripts/ws\"\n[tasks.\"_scripts/ws\"]\nlibrary = true\nsource = \"ws\"\n"
			p := filepath.Join(clone, "repo/tools", name, "tasks/ws")
			all[p] = "#!/bin/bash\ncat >/dev/null\n" + tl[3]
			exec755[p] = true
		}
		all[filepath.Join(clone, "repo/tools", name, "tools.toml")] = text
		p := filepath.Join(clone, "repo/tools", name, "scripts/detect")
		all[p] = "#!/bin/bash\n" + strings.ReplaceAll(reportScript, "FILE", tl[2])
		if out, ok := strings.CutPrefix(tl[2], "!"); ok {
			all[p] = "#!/bin/bash\ncat >/dev/null\necho '" + out + "'\n"
		}
		exec755[p] = true
	}
	for p, text := range files {
		all[filepath.Join(root, p)] = text
	}
	all[values.RepoFile(values.FolderOf(root))] = repoHead + repoExtra
	all[values.ToolsFile(values.FolderOf(root))] = toolsText
	for p, text := range all {
		writeFile(t, p, text)
		if exec755[p] {
			_ = os.Chmod(p, 0o755)
		}
	}
	if out, err := exec.Command("git", "-C", root, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("git init: %s", out)
	}
	t.Setenv("NO_COLOR", "1")
	errs := &bytes.Buffer{}
	s := newState(io.Discard, errs)
	s.root = root
	s.values = values.FolderOf(root)
	s.showTools = "tools.toml"
	s.src = source.Source{Root: clone, Side: source.Repo}
	idx, err := s.src.Open()
	if err != nil {
		t.Fatal(err)
	}
	s.idx = idx
	if s.vals, err = values.ReadRepo(s.values, "values", ""); err != nil {
		t.Fatal(err)
	}
	return s, errs
}

// TestProjectLinks: each detect script runs one time, in the root, for a
// tool with a projects list (D4 1). A link passes when the script reports its
// folder, for a tool with a workspace reader when the reader gives the folder
// as a member, or when the folder is the root of a workspace with a member
// that the script reports (D20 b). Else it is a warning (D4 2). A reported
// folder that no declared folder of the tool covers, itself or as the root of
// a workspace with that member, is a warning too (D4 3); a tool with no
// projects list gets none (D4 4). A root_only tool and a missing folder are
// skipped (D21, D26).
func TestProjectLinks(t *testing.T) {
	s, errs := linksRepo(t, map[string][4]string{
		"lang":  {"languages", "false", "lang.txt", ""},
		"lone":  {"languages", "false", "lang.txt", ""},
		"nd":    {"languages", "false", "package.json", ""},
		"pm":    {"package-managers", "false", "pnpm-workspace.yaml", `echo '{"workspaces":[{"root":".","members":["web"]}]}'` + "\n"},
		"pm2":   {"package-managers", "false", "nothing", `echo '{"workspaces":[{"root":".","members":["api"]}]}'` + "\n"},
		"other": {"core", "false", "nothing", ""},
		"ro":    {"core", "true", "nothing", ""},
	}, map[string]string{
		"pnpm-workspace.yaml": "packages: [\"web\"]\n",
		"web/package.json":    "{}",
		"api/lang.txt":        "",
		"x/lang.txt":          "",
		"old/y.txt":           "",
	}, "[projects.web]\nfolder = \"web\"\n[projects.api]\nfolder = \"api\"\n[projects.old]\nfolder = \"old\"\n[projects.gone]\nfolder = \"gone\"\n[projects.top]\nfolder = \".\"\n",
		"format = 4\n[tools.lang]\nprojects = [\"api\", \"old\", \"gone\"]\n[tools.lone]\n[tools.nd]\nprojects = [\"top\"]\n[tools.pm]\nprojects = [\"web\", \"top\"]\n[tools.pm2]\nprojects = [\"web\"]\n[tools.other]\nprojects = [\"web\"]\n[tools.ro]\nprojects = [\"web\"]\n")
	if code := s.projectLinks(); code != fail.OK {
		t.Fatalf("code %d, stderr %q", code, errs.String())
	}
	// lang reports api and x: old warns, x is not covered; pm passes web
	// by its reader; nd reports web, a member of the workspace of top, so
	// top passes and web is covered; pm2 has a reader that does not give
	// web; other has no reader; ro is root_only; gone is not there; lone has
	// no projects list.
	got := errs.String()
	for _, want := range []string{
		"lists old, but the detect script of lang gives no match in old",
		"[tools.other].projects in tools.toml lists web",
		"[tools.pm2].projects in tools.toml lists web",
		"the detect script of lang reports the project folder x, but no project of [tools.lang].projects in tools.toml covers it - run bootstrap detect --add",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	if n := strings.Count(got, ".projects in tools.toml lists "); n != 3 {
		t.Errorf("%d link warnings: %q", n, got)
	}
	if n := strings.Count(got, "reports the project folder"); n != 1 {
		t.Errorf("%d uncovered warnings: %q", n, got)
	}
}

// TestProjectLinksRoot: the uncovered warning names the root as the root.
func TestProjectLinksRoot(t *testing.T) {
	s, errs := linksRepo(t, map[string][4]string{"lang": {"languages", "false", "lang.txt", ""}},
		map[string]string{"lang.txt": "", "api/lang.txt": ""}, "[projects.api]\nfolder = \"api\"\n", "format = 4\n[tools.lang]\nprojects = [\"api\"]\n")
	if code := s.projectLinks(); code != fail.OK {
		t.Fatalf("code %d, stderr %q", code, errs.String())
	}
	if got := errs.String(); !strings.Contains(got, "the detect script of lang reports the project folder the root, but no project") || strings.Contains(got, "lists api") {
		t.Errorf("stderr %q", got)
	}
}

// TestProjectLinksRefused: a script whose output breaks the projects
// contract is an error with code 2 (D4 5, D5 5).
func TestProjectLinksRefused(t *testing.T) {
	s, errs := linksRepo(t, map[string][4]string{"lang": {"languages", "false", `!{"result":"none","evidence":[],"projects":["api"]}`, ""}},
		map[string]string{"api/lang.txt": ""}, "[projects.api]\nfolder = \"api\"\n", "format = 4\n[tools.lang]\nprojects = [\"api\"]\n")
	if code := s.projectLinks(); code != fail.Usage {
		t.Errorf("code %d", code)
	}
	if got := errs.String(); !strings.Contains(got, "repo/tools/lang/scripts/detect printed the result none with the projects api") || strings.Contains(got, "lists api") {
		t.Errorf("stderr %q", got)
	}
}

// TestProjectLinksReaderFails: a workspace reader that fails is an error
// with code 2 and its stderr line (D12 2).
func TestProjectLinksReaderFails(t *testing.T) {
	s, errs := linksRepo(t, map[string][4]string{
		"pm": {"package-managers", "false", "pnpm-workspace.yaml", "echo 'pnpm-workspace.yaml cannot be read' >&2\nexit 2\n"},
	}, map[string]string{"pnpm-workspace.yaml": "", "web/package.json": "{}"},
		"[projects.web]\nfolder = \"web\"\n", "format = 4\n[tools.pm]\nprojects = [\"web\"]\n")
	if code := s.projectLinks(); code != fail.Usage {
		t.Errorf("code %d", code)
	}
	got := errs.String()
	for _, want := range []string{"repo/tools/pm/tasks/ws: pnpm-workspace.yaml cannot be read", "repo/tools/pm/tasks/ws failed with exit code 2"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	if strings.Contains(got, "gives no match") {
		t.Errorf("a link warning after a failed reader: %q", got)
	}
}
