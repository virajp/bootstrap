package schema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// read decodes the TOML text <text>.
func read(t *testing.T, text string) *source.Obj {
	t.Helper()
	p := filepath.Join(t.TempDir(), "f.toml")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := source.ReadTOML(p)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// messages gives the messages of <err>, one per line.
func messages(err error) string {
	var out []string
	for _, m := range source.Messages(err) {
		out = append(out, m.Error())
	}
	return strings.Join(out, "\n")
}

const head = "format = 4\nrepo_name = \"r\"\ncore_branches = [ \"main\", \"develop\" ]\n"

func TestCheckRepo(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"valid", head + `product_name = "p"
repo_url = "https://example.com/r"
environments = [ "dev", "ci" ]
bootstrap_commit = ""
topology = "multi-repo"
topology_reason = "one repo"

[branches.main]
landing = "pr"
merge_from = [ "develop" ]

[branches.develop]
landing = "direct-merge"
merge_never = [ "main" ]

[commits]
style = "conventional"
scopes = [ "api" ]

[worktree]
files = [ ".config/mise.local.toml" ]

[members.web]
folder = "../web"
type = "sibling"
url = "https://example.com/web"
label = "Web"
worktree_install = "pnpm install"

[home]
folder = ".."
type = "submodule"
url = "https://example.com/home"

[projects.web]
folder = "web"

[release.web.prod]
type = "tag"
tag = "v{version}"
version = "package.json"
branch = "main"
preflight = [ "p:check" ]
workflow = "release.yml"

[release.web.local]
type = "task"
task = "p:local"
args = [ "--fast" ]
`, ""},
		{"unknown key", head + "colour = \"red\"\n", "colour in repo.toml is not a key of repo.toml"},
		{"unknown nested key", head + "[branches.main]\nmerge_model = \"pr\"\n", "branches.main.merge_model in repo.toml is not a key of repo.toml"},
		{"bad enum", head + "[branches.main]\nlanding = \"merge\"\n", `branches.main.landing = "merge" in repo.toml is not one of pr, direct-merge, direct-commit`},
		{"bad member type", head + "[members.x]\ntype = \"repo\"\n", `members.x.type = "repo" in repo.toml is not one of submodule, folder, sibling`},
		{"bad topology", head + "topology = \"polyrepo\"\n", `topology = "polyrepo" in repo.toml is not one of repo, monorepo, multi-repo`},
		{"sibling without url", head + "[members.web]\nfolder = \"../web\"\ntype = \"sibling\"\n", "[members.web] in repo.toml has type sibling, but no url - add the url of its repo"},
		{"submodule without url", head + "[members.web]\ntype = \"submodule\"\n", ""},
		{"bad member name", head + "[members.\"a[$(cmd)]\"]\ntype = \"folder\"\n", `[members."a[$(cmd)]"] in repo.toml has a name that is not valid - a member name has only letters, digits, - and _`},
		{"member without type", head + "[members.web]\nfolder = \"web\"\n", "[members.web] in repo.toml has no type - set type to submodule, folder or sibling"},
		{"home without url", head + "[home]\nfolder = \"../home\"\ntype = \"sibling\"\n", ""},
		{"home without folder and type", head + "[home]\nurl = \"u\"\n", "[home] in repo.toml has no folder - run bootstrap sync from the home repo, which writes [home]\n[home] in repo.toml has no type - run bootstrap sync from the home repo, which writes [home]"},
		{"home of a folder member", head + "[home]\nfolder = \"..\"\ntype = \"folder\"\n", `home.type = "folder" in repo.toml is not one of submodule, sibling`},
		{"bad format", "format = 3\nrepo_name = \"r\"\ncore_branches = [ \"main\" ]\n", "format = 3 in repo.toml is not one of 4"},
		{"wrong type", head + "repo_url = 1\n", "repo_url in repo.toml must be a string"},
		{"wrong list type", "format = 4\nrepo_name = \"r\"\ncore_branches = \"main\"\n", "core_branches in repo.toml must be a list of strings"},
		{"missing repo_name", "format = 4\ncore_branches = [ \"main\" ]\n", "repo.toml has no repo_name - it is a required key of repo.toml"},
		{"missing all", "", "repo.toml has no format - it is a required key of repo.toml\nrepo.toml has no repo_name - it is a required key of repo.toml\nrepo.toml has no core_branches - it is a required key of repo.toml"},
		{"branch not core", "format = 4\nrepo_name = \"r\"\ncore_branches = [ \"main\" ]\n[branches.develop]\nlanding = \"pr\"\n", "[branches.develop] in repo.toml: develop is not in core_branches - add it there, or remove the table"},
		{"main direct-commit alone (the check script of the tool)", head + "[branches.main]\nlanding = \"direct-commit\"\n", ""},
		{"both direct-commit", head + "[branches.main]\nlanding = \"direct-commit\"\n[branches.develop]\nlanding = \"direct-commit\"\n", ""},
		{"default_branch develop", head + "default_branch = \"develop\"\n", ""},
		{"default_branch not core", head + "default_branch = \"trunk\"\n", `default_branch = "trunk" in repo.toml is not in core_branches - add it there, or change default_branch`},
		{"default_branch main with develop (the check script of the tool)", head + "default_branch = \"main\"\n", ""},
		{"default_branch main with a list", head + "default_branch = \"main\"\n[branches.main]\nmerge_never = []\n", ""},
		{"default_branch main alone", "format = 4\nrepo_name = \"r\"\ncore_branches = [ \"main\" ]\ndefault_branch = \"main\"\n", ""},
		{"main direct-commit, no develop", "format = 4\nrepo_name = \"r\"\ncore_branches = [ \"main\" ]\n[branches.main]\nlanding = \"direct-commit\"\n", ""},
		{"migrations keep", head + "[migrations]\nkeep = [ \"mise:3\" ]\n", ""},
		{"migrations keep not strings", head + "[migrations]\nkeep = [ 1 ]\n", "migrations.keep in repo.toml must be a list of strings"},
	}
	for _, c := range cases {
		if got := messages(CheckRepo(read(t, c.text), "repo.toml")); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestReleaseRules(t *testing.T) {
	const base = head + "[projects.web]\nfolder = \"web\"\n[projects.api]\nfolder = \"api\"\n"

	cases := []struct{ name, text, want string }{
		{"promotion", base + `[release.web.staging]
type = "tag"
tag = "web-staging-v{version}"
branch = "develop"
[release.web.prod]
type = "tag"
tag = "web-v{version}"
from = "staging"
[release.api.prod]
type = "tag"
tag = "api@{version}"
version = "Cargo.toml"
`, ""},
		{"no project", base + "[release.cli.prod]\ntype = \"tag\"\ntag = \"v{version}\"\n", "[release.cli] in repo.toml: cli is not a [projects.<name>] table - add the project, or remove the table"},
		{"bad kind", base + "[release.web.Prod]\ntype = \"task\"\ntask = \"t\"\n", `[release.web."Prod"] in repo.toml has a name that is not valid - a kind is lowercase kebab case, for example prod`},
		{"no type", base + "[release.web.prod]\ntag = \"v{version}\"\n", "[release.web.prod] in repo.toml has no type - set type to tag or task"},
		{"bad type", base + "[release.web.prod]\ntype = \"ci\"\n", `release.web.prod.type = "ci" in repo.toml is not one of tag, task`},
		{"task without task, with tag", base + "[release.web.local]\ntype = \"task\"\ntag = \"v{version}\"\n",
			"[release.web.local] in repo.toml has tag, but tag is for type = \"tag\" - remove it\n[release.web.local] in repo.toml has no task - set task to the task that does the release"},
		{"tag with task", base + "[release.web.prod]\ntype = \"tag\"\ntag = \"v{version}\"\ntask = \"t\"\n", `[release.web.prod] in repo.toml has task, but task is for type = "task" - remove it`},
		{"tag with args", base + "[release.web.prod]\ntype = \"tag\"\ntag = \"v{version}\"\nargs = [ \"-x\" ]\n", `[release.web.prod] in repo.toml has args, but args is for type = "task" - remove it`},
		{"args not a list", base + "[release.web.l]\ntype = \"task\"\ntask = \"t\"\nargs = \"-x\"\n", "release.web.l.args in repo.toml must be a list of strings"},
		{"no tag", base + "[release.web.prod]\ntype = \"tag\"\n", `[release.web.prod] in repo.toml has no tag - set tag to the name of the tag, with {version}, for example "v{version}"`},
		{"tag without version", base + "[release.web.prod]\ntype = \"tag\"\ntag = \"latest\"\n", `[release.web.prod] in repo.toml has tag = "latest" without {version} - add {version} to it`},
		{"same tag", base + "[release.web.prod]\ntype = \"tag\"\ntag = \"v{version}\"\n[release.api.prod]\ntype = \"tag\"\ntag = \"v{version}\"\n", `[release.web.prod] in repo.toml has the tag "v{version}" of [release.api.prod] too - each table has its own tag`},
		{"bad branch", base + "[release.web.prod]\ntype = \"tag\"\ntag = \"v{version}\"\nbranch = \"trunk\"\n", `[release.web.prod] in repo.toml has branch = "trunk", which is not in core_branches - use a core branch`},
		{"bad version", base + "[release.web.prod]\ntype = \"tag\"\ntag = \"v{version}\"\nversion = \"../package.json\"\n", `[release.web.prod] in repo.toml has version = "../package.json" - use "tag", or a file relative to the folder of the project`},
		{"any version file (the check script of the tool)", base + "[release.web.prod]\ntype = \"tag\"\ntag = \"v{version}\"\nversion = \"sub/VERSION\"\n", ""},
		{"from with version", base + "[release.web.a]\ntype = \"tag\"\ntag = \"a{version}\"\n[release.web.b]\ntype = \"tag\"\ntag = \"b{version}\"\nfrom = \"a\"\nversion = \"tag\"\n", "[release.web.b] in repo.toml has from and version - a promotion takes the version of its from kind, so remove version"},
		{"from missing", base + "[release.web.a]\ntype = \"tag\"\ntag = \"a{version}\"\nfrom = \"z\"\n", `[release.web.a] in repo.toml has from = "z", which is not another kind of the project`},
		{"from a task kind", base + "[release.web.l]\ntype = \"task\"\ntask = \"t\"\n[release.web.a]\ntype = \"tag\"\ntag = \"a{version}\"\nfrom = \"l\"\n", `[release.web.a] in repo.toml has from = "l", which is not a tag kind without from`},
		{"two roots", base + "[release.web.a]\ntype = \"tag\"\ntag = \"a{version}\"\n[release.web.b]\ntype = \"tag\"\ntag = \"b{version}\"\n", "[release.web] in repo.toml has more than one tag kind without from (a, b) - one kind bumps the version, and the other kinds promote it with from"},
	}

	for _, c := range cases {
		if got := messages(CheckRepo(read(t, c.text), "repo.toml")); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestCheckReleases(t *testing.T) {
	cases := []struct{ text, want string }{
		{"format = 4\napi = \"MINOR\"\nweb = \"NONE\"\n", ""},
		{"format = 4\napi = \"BIG\"\n", `api = "BIG" in releases.toml is not one of NONE, PATCH, MINOR, MAJOR`},
		{"api = \"PATCH\"\n", "releases.toml has no format - it is a required key of releases.toml"},
		{"format = 4\n[api]\nlevel = \"PATCH\"\n", "api in releases.toml must be a string"},
	}
	for _, c := range cases {
		if got := messages(CheckReleases(read(t, c.text), "releases.toml")); got != c.want {
			t.Errorf("%q:\n got %q\nwant %q", c.text, got, c.want)
		}
	}
}

func TestFind(t *testing.T) {
	for path, want := range map[string]string{
		"branches.main.landing": "branches.*.landing",
		"members.web":           "members.*",
		"release.web.prod.tag":  "release.*.*.tag",
		"format":                "format",
		"repo_name.x":           "",
		"nope":                  "",
	} {
		got := ""
		if k := Find(Repo, strings.Split(path, ".")); k != nil {
			got = k.Path
		}
		if got != want {
			t.Errorf("Find(%s) = %q, want %q", path, got, want)
		}
	}
	// A literal segment wins over a name.
	if k := Find(Releases, []string{"format"}); k == nil || k.Type != Integer {
		t.Errorf("Find(releases format) = %+v", k)
	}
	if k := Find(Releases, []string{"api"}); k == nil || k.Default != "NONE" {
		t.Errorf("Find(releases api) = %+v", k)
	}
	if k := Find(Repo, []string{"branches", "x", "landing"}); k == nil || k.Default != LandingDirectMerge || !k.Sync {
		t.Errorf("landing = %+v", k)
	}
	if k := Find(Repo, []string{"release", "web", "prod", "tag"}); k == nil || !k.Sync {
		t.Errorf("release: a sync reads it: %+v", k)
	}
	if k := Find(Repo, []string{"projects", "web", "packs"}); k == nil || !k.Sync || k.Required {
		t.Errorf("projects.*.packs = %+v", k)
	}
	for _, path := range []string{"topology", "topology_reason", "bootstrap_commit", "format"} {
		if k := Find(Repo, strings.Split(path, ".")); k == nil || k.Sync {
			t.Errorf("%s: a sync does not read it (D90): %+v", path, k)
		}
	}
}

func TestCheckToolsShape(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"valid", "format = 4\n[tools.a]\nk = 1\n[overrides.tools.a]\nk = 2\n[overrides.mise.x]\nv = 1\n", ""},
		{"no format", "[tools.a]\n", "tools.toml has no format - it is a required key of tools.toml"},
		{"bad format", "format = 3\n", "format = 3 in tools.toml is not valid - the format of a values file is 4"},
		{"unknown key", "format = 4\nrepo_name = \"r\"\n", "repo_name is not a key of tools.toml - the top-level keys are format, [tools.<name>], [install.\"<key>\"], [install_env.<env>.\"<key>\"] and [overrides.*]"},
		{"override not table", "format = 4\n[overrides.tools]\na = 1\n", "[overrides.tools.a] in tools.toml must be a table"},
		{"old tools key (CheckTools names it)", "format = 4\n[tools.git.branch.main]\nmerge_model = \"pr\"\n", ""},
		{"old override key", "format = 4\n[overrides.tools.mise]\nworktree_files = []\n", ""},
		{"own install", "format = 4\n[install.fd]\nvia = \"mise\"\nversion = \"1\"\n[install_env.ci.\"npm:x\"]\nvia = \"mise\"\n", ""},
		{"own install no via", "format = 4\n[install.fd]\nversion = \"1\"\n", "[install.\"fd\"] in tools.toml needs via, a string"},
		{"own install requires_found", "format = 4\n[install.fd]\nvia = \"mise\"\nrequires_found = [ \"a\" ]\n", "[install.\"fd\"] in tools.toml: requires_found is only for an entry of a tool - remove it"},
		{"own install string", "format = 4\n[install]\nfd = \"1\"\n", "[install.\"fd\"] in tools.toml must be a table with via, for example via = \"mise\""},
	}
	for _, c := range cases {
		if got := messages(CheckToolsShape(read(t, c.text), "tools.toml")); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// TestCheckTools: a key of [tools.<name>] is env, files, or a question or a
// default of the tool in the catalog.
func TestCheckTools(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"repo/categories.toml":    "[category.core]\ntitle = \"Core\"\n",
		"repo/tools/a/tools.toml": "summary = \"A\"\ncategory = \"core\"\ndefault_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n[defaults]\nlevel = 1\n[questions.name]\nquestion = \"Name?\"\n",
	}
	for p, text := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := source.Source{Root: root, Side: source.Repo}.Open()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, text, want string }{
		{"valid", "format = 4\n[tools.a]\nenv = [ \"dev\" ]\nlevel = 2\nname = \"x\"\n[tools.a.files.\".gitignore\"]\n\"*.log\" = { \"$mode\" = \"remove\" }\n", ""},
		{"unknown key", "format = 4\n[tools.a]\ncolour = 1\n", "[tools.a].colour in tools.toml is not a key of the tool a - its keys are env, files, projects, and its questions and defaults"},
		{"unknown tool", "format = 4\n[tools.zzz]\ncolour = 1\n", ""},
		{"override keeps its rules", "format = 4\n[overrides.tools.a]\ncolour = 1\n", ""},
	}
	for _, c := range cases {
		if got := messages(CheckTools(idx, read(t, c.text), "tools.toml")); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// TestProjectRules: a [projects.<name>] table has a kebab-case name and a
// folder of the repo; . is the root (D3, D7).
func TestProjectRules(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"valid", head + "[projects.web]\nfolder = \"apps/web\"\n[projects.repo]\nfolder = \".\"\n", ""},
		{"bad name", head + "[projects.My_App]\nfolder = \"a\"\n", `[projects."My_App"] in repo.toml has a name that is not valid - a project name is lowercase kebab case, for example my-app`},
		{"no folder", head + "[projects.web]\n", "[projects.web] in repo.toml has no folder - set folder to its folder, relative to the root of the repo (. is the root)"},
		{"outside", head + "[projects.web]\nfolder = \"../x\"\n", `[projects.web].folder = "../x" in repo.toml is not a folder of the repo - give it relative to the root of the repo (. is the root)`},
		{"same folder", head + "[projects.a]\nfolder = \"x\"\n[projects.b]\nfolder = \"./x\"\n", "[projects.a] and [projects.b] in repo.toml have the same folder x - a folder is one project"},
		{"packs", head + "[projects.web]\nfolder = \"a\"\npacks = [ \"x\", \"x\" ]\n[projects.api]\nfolder = \"b\"\npacks = []\n", ""},
		{"packs, not a list", head + "[projects.web]\nfolder = \"a\"\npacks = \"x\"\n", "projects.web.packs in repo.toml must be a list of strings"},
		{"packs with a number", head + "[projects.web]\nfolder = \"a\"\npacks = [ \"x\", 1 ]\n", "projects.web.packs in repo.toml must be a list of strings"},
		{"unknown key", head + "[projects.web]\nfolder = \"a\"\nplatforms = [\"ios\"]\n", "projects.web.platforms in repo.toml is not a key of repo.toml"},
	}
	for _, c := range cases {
		if got := messages(CheckRepo(read(t, c.text), "repo.toml")); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// TestCheckProjects: a projects list names projects of repo.toml, and a
// root_only tool has none (D7).
func TestCheckProjects(t *testing.T) {
	root := t.TempDir()
	keys := "summary = \"A\"\ncategory = \"core\"\ndefault_envs = [ \"dev\" ]\ndepends = []\n"
	files := map[string]string{
		"repo/categories.toml":    "[category.core]\ntitle = \"Core\"\n",
		"repo/tools/a/tools.toml": keys + "root_only = false\n",
		"repo/tools/r/tools.toml": keys + "root_only = true\n",
	}
	for p, text := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := source.Source{Root: root, Side: source.Repo}.Open()
	if err != nil {
		t.Fatal(err)
	}
	repo := read(t, head+"[projects.web]\nfolder = \"web\"\n")
	cases := []struct {
		name, text, want string
		catalog          bool
	}{
		{"valid", "format = 4\n[tools.a]\nprojects = [\"web\"]\n", "", true},
		{"empty", "format = 4\n[tools.a]\nprojects = []\n", "", true},
		{"unknown", "format = 4\n[tools.a]\nprojects = [\"web\", \"api\"]\n", "[tools.a].projects in tools.toml names api, which is not a [projects.<name>] table of repo.toml - add [projects.api], or remove the name", false},
		{"not a list", "format = 4\n[tools.a]\nprojects = \"web\"\n", "[tools.a].projects in tools.toml must be a list of strings - the names of [projects.<name>] tables of repo.toml", false},
		{"root_only", "format = 4\n[tools.r]\nprojects = [\"web\"]\n", "[tools.r].projects in tools.toml: r is root_only, so it has no projects - remove the key", true},
		{"root_only without the catalog", "format = 4\n[tools.r]\nprojects = [\"web\"]\n", "", false},
	}
	for _, c := range cases {
		var ix *source.Index
		if c.catalog {
			ix = idx
		}
		if got := messages(CheckProjects(ix, repo, read(t, c.text), "tools.toml")); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
	// projects is always a key of a tool, as env is.
	if !ToolKey(idx, "a", "projects") {
		t.Error("projects is not a key of a tool")
	}
}
