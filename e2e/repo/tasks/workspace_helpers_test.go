package tasks

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// wsCall runs <script> as helpersCall does, but imports the helpers.py of
// <root> by its path, so MISE_PROJECT_ROOT and the other KEY=VALUE pairs of
// <env> can point elsewhere.
func wsCall(t *testing.T, root, script string, env ...string) (int, string) {
	t.Helper()
	python, _ := gfTools(t)
	vars := harness.SetEnv(harness.Env(), append([]string{"MISE_PROJECT_ROOT=" + root}, env...)...)
	src := `import json
import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, sys.argv[1])
import helpers
` + script
	scripts := filepath.Join(root, ".config", "mise", "tasks", "_scripts")
	cmd := &harness.Cmd{Env: vars, Args: []string{python, "-B", "-c", src, scripts}}
	return cmd.Run()
}

// wsRoot is a scratch git repository with the working tree's helpers.py and
// the files <files> (path, content pairs).
func wsRoot(t *testing.T, files ...string) string {
	t.Helper()
	root := filepath.Join(harness.Dir(t), "ws-consumer")
	harness.Git(t, filepath.Dir(root), "init", "--quiet", "-b", "main", "--", root)
	copyFile(t, helpersPath(), filepath.Join(root, ".config", "mise", "tasks", "_scripts", "helpers.py"))
	for i := 0; i+1 < len(files); i += 2 {
		harness.WriteFile(t, filepath.Join(root, files[i]), files[i+1])
	}
	return root
}

// wsCheck passes when the call exits <code> and, for code 0, prints <want>.
func wsCheck(t *testing.T, name string, got int, log string, code int, want string) {
	t.Helper()
	if got == code && (code != 0 || log == want+"\n") {
		harness.Pass(t, name)
	} else {
		harness.Fail(t, fmt.Sprintf("%s: exit %d, want %d and %s", name, got, code, want), log)
	}
}

// TestWorkspaceHelpers: the shared helpers of the workspace readers in
// helpers.py: tool_projects, tracked_folders and glob_members.
func TestWorkspaceHelpers(t *testing.T) {
	sub := func(name string, f func(t *testing.T)) {
		t.Run(name, func(t *testing.T) { t.Parallel(); f(t) })
	}
	const repoToml = "[projects.web]\nfolder = \"apps/web\"\n\n[projects.api]\nfolder = \"services/api\"\n"
	values := func(tools, repo string) []string {
		files := []string{".config/bootstrap/tools.toml", tools}
		if repo != "" {
			files = append(files, ".config/bootstrap/repo.toml", repo)
		}
		return files
	}
	projects := "import json\nprint(json.dumps(helpers.tool_projects('node')))\n"

	// tool_projects
	sub("tool_projects, two projects", func(t *testing.T) {
		root := wsRoot(t, values("[tools.node]\nprojects = [\"web\", \"api\"]\n", repoToml)...)
		got, log := helpersCall(t, root, projects)
		wsCheck(t, "tool_projects: two projects of a tool, sorted", got, log, 0,
			`[["api", "services/api"], ["web", "apps/web"]]`)
	})
	sub("tool_projects, no projects", func(t *testing.T) {
		root := wsRoot(t, values("[tools.node]\nversion = \"lts\"\n", repoToml)...)
		got, log := helpersCall(t, root, projects)
		wsCheck(t, "tool_projects: a tool with no projects gives []", got, log, 0, "[]")
	})
	sub("tool_projects, an unknown name", func(t *testing.T) {
		root := wsRoot(t, values("[tools.node]\nprojects = [\"web\", \"docs\"]\n", repoToml)...)
		got, log := helpersCall(t, root, projects)
		wsCheck(t, "tool_projects: a name with no [projects.<name>] exits 2", got, log, 2, "")
	})
	sub("tool_projects, no repo.toml", func(t *testing.T) {
		root := wsRoot(t, values("[tools.node]\nprojects = [\"web\"]\n", "")...)
		got, log := helpersCall(t, root, projects)
		wsCheck(t, "tool_projects: a missing repo.toml exits 2", got, log, 2, "")
	})
	sub("tool_projects, BOOTSTRAP_VALUES", func(t *testing.T) {
		root := wsRoot(t, values("[tools.node]\nprojects = [\"web\", \"api\"]\n", repoToml)...)
		other := filepath.Join(filepath.Dir(root), "values")
		harness.WriteFile(t, filepath.Join(other, "tools.toml"), "[tools.node]\nprojects = [\"web\"]\n")
		harness.WriteFile(t, filepath.Join(other, "repo.toml"), "[projects.web]\nfolder = \"web\"\n")
		got, log := wsCall(t, root, projects, "BOOTSTRAP_VALUES="+other)
		wsCheck(t, "tool_projects: BOOTSTRAP_VALUES wins over .config/bootstrap/", got, log, 0, `[["web", "web"]]`)
	})
	sub("tool_projects, not a list", func(t *testing.T) {
		root := wsRoot(t, values("[tools.node]\nprojects = \"web\"\n", repoToml)...)
		got, log := helpersCall(t, root, projects)
		wsCheck(t, "tool_projects: a projects value that is not a list exits 2", got, log, 2, "")
	})
	sub("tool_projects, not a string", func(t *testing.T) {
		root := wsRoot(t, values("[tools.node]\nprojects = [\"web\", 3]\n", repoToml)...)
		got, log := helpersCall(t, root, projects)
		wsCheck(t, "tool_projects: an item that is not a string exits 2", got, log, 2, "")
	})
	sub("tool_projects, a name twice", func(t *testing.T) {
		root := wsRoot(t, values("[tools.node]\nprojects = [\"web\", \"web\"]\n", repoToml)...)
		got, log := helpersCall(t, root, projects)
		wsCheck(t, "tool_projects: a name given twice gives one tuple", got, log, 0, `[["web", "apps/web"]]`)
	})

	// tracked_folders
	tracked := func(t *testing.T) string {
		root := wsRoot(t,
			// The negation beats a global ignore of node_modules, so git lists
			// the file, and only the part rule drops web/node_modules.
			".gitignore", "ignored/\n!node_modules/\n",
			"tracked/a.txt", "a\n",
			"web/node_modules/pkg/index.js", "x\n",
			"sub/x.txt", "x\n",
		)
		harness.Git(t, filepath.Join(root, "sub"), "init", "--quiet", "-b", "main")
		harness.Git(t, filepath.Join(root, "sub"), "add", "-A")
		harness.Git(t, filepath.Join(root, "sub"), "commit", "--quiet", "--no-verify", "-m", "sub")
		harness.Git(t, root, "add", ".gitignore", "tracked", "sub")
		harness.Git(t, root, "commit", "--quiet", "--no-verify", "-m", "files")
		harness.WriteFile(t, filepath.Join(root, "untracked", "b.txt"), "b\n")
		harness.WriteFile(t, filepath.Join(root, "ignored", "c.txt"), "c\n")
		harness.Git(t, filepath.Dir(root), "init", "--quiet", "-b", "main", "--", filepath.Join(root, "nested"))
		harness.WriteFile(t, filepath.Join(root, "nested", "n.txt"), "n\n")
		return root
	}
	list := `["untracked", "ignored", "sub", "tracked", "web/node_modules", "nested", "web", "missing", "."]`
	want := `["untracked", "tracked", "web", "."]`
	sub("tracked_folders, MISE_PROJECT_ROOT", func(t *testing.T) {
		root := tracked(t)
		got, log := helpersCall(t, root, "import json\nprint(json.dumps(helpers.tracked_folders("+list+")))\n")
		wsCheck(t, "tracked_folders: MISE_PROJECT_ROOT; no ignored, submodule, node_modules or nested repository folder; "+
			"the order kept", got, log, 0, want)
	})
	sub("tracked_folders, root", func(t *testing.T) {
		root := tracked(t)
		other := filepath.Join(harness.Dir(t), "plain")
		if err := os.MkdirAll(other, 0o755); err != nil {
			t.Fatal(err)
		}
		got, log := wsCall(t, root, "print(json.dumps(helpers.tracked_folders("+list+", root=os.environ['WS_ROOT'])))\n",
			"WS_ROOT="+root, "MISE_PROJECT_ROOT="+other, "GIT_CEILING_DIRECTORIES="+filepath.Dir(other))
		wsCheck(t, "tracked_folders: root wins over MISE_PROJECT_ROOT", got, log, 0, want)
	})
	sub("tracked_folders, outside git", func(t *testing.T) {
		root := wsRoot(t)
		outside := filepath.Join(harness.Dir(t), "plain")
		if err := os.MkdirAll(outside, 0o755); err != nil {
			t.Fatal(err)
		}
		got, log := wsCall(t, root, "print(json.dumps(helpers.tracked_folders(['.'])))\n",
			"MISE_PROJECT_ROOT="+outside, "GIT_CEILING_DIRECTORIES="+filepath.Dir(outside))
		wsCheck(t, "tracked_folders: outside a git repository the call exits with the code of git", got, log, 128, "")
	})

	// glob_members
	members := func(t *testing.T) string {
		root := wsRoot(t,
			".gitignore", "apps/ignored/\napps/fsonly/package.json\n",
			"package.json", "{}\n",
			"apps/web/package.json", "{}\n",
			"apps/api/package.json", "{}\n",
			"apps/legacy/package.json", "{}\n",
			"apps/docs/README.md", "docs\n",
			"apps/ignored/package.json", "{}\n",
			"apps/fsonly/package.json", "{}\n",
			"apps/fsonly/README.md", "fs\n",
			"packages/deep/x/package.json", "{}\n",
			"tools/ws/package.json", "{}\n",
			"tools/ws/libs/one/package.json", "{}\n",
			"tools/ws/libs/two/README.md", "two\n",
		)
		harness.Git(t, root, "add", "-A")
		harness.Git(t, root, "commit", "--quiet", "--no-verify", "-m", "files")
		return root
	}
	sub("glob_members, the root", func(t *testing.T) {
		root := members(t)
		script := `import json, os
print(json.dumps(helpers.glob_members(os.environ["MISE_PROJECT_ROOT"], ".", ` +
			`["apps/*", "!apps/legacy", "packages/**", "."], "package.json")))` + "\n"
		got, log := helpersCall(t, root, script)
		wsCheck(t, "glob_members: apps/*, !apps/legacy and **; no match without a marker, no marker only on the file "+
			"system, no ignored match, not the folder itself", got, log, 0, `["apps/api", "apps/web", "packages/deep/x"]`)
	})
	sub("glob_members, a subfolder", func(t *testing.T) {
		root := members(t)
		script := `import json, os
print(json.dumps(helpers.glob_members(os.environ["MISE_PROJECT_ROOT"], "tools/ws", ` +
			`["**", "../../apps/*", "/apps/*"], "package.json")))` + "\n"
		got, log := helpersCall(t, root, script)
		wsCheck(t, "glob_members: a workspace in a subfolder gives paths relative to the root, without the folder "+
			"itself and without a .. or an absolute pattern", got, log, 0, `["tools/ws/libs/one"]`)
	})
}
