package commands

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// projectValues: two projects in deploy of cloudflare and in icons of node,
// and the project docs in no list.
const projectValues = devValues + `

[projects.web]
folder = "apps/web"

[projects.api]
folder = "services/api"

[projects.docs]
folder = "docs"

[tools.cloudflare]
deploy = [ "web", "api" ]

[tools.node]
icons = [ "web", "api" ]`

func projectFolders(c *rc.Case) {
	for _, dir := range []string{"apps/web", "services/api", "docs"} {
		writeConsumer(c, dir+"/README.md", "# x")
	}
}

// The tasks p:<project>:deploy and p:<project>:icons: the sync writes one for
// each project of the list, with the folder of the project. The cases never
// run a deploy task: e2e/repo/tasks runs it with a fake cf.
func TestProjectTasksSynced(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "project tasks: one for each project of the list", Values: projectValues, Change: projectFolders,
		Call: synced(func(c *rc.Case) int { return gitTaskList(c) }),
		Check: func(c *rc.Case) {
			for project, folder := range map[string]string{"web": "apps/web", "api": "services/api"} {
				for task, library := range map[string]string{"deploy": "cloudflare", "icons": "icons"} {
					name := "p:" + project + ":" + task
					c.CheckThat(name+": mise has the task", logRe(c, "^"+name+"$"))
					c.CheckThat(name+": the project and its folder", rc.FileHas(c.Path(tasksPath+"/p/"+project+"/"+task+".py"),
						library+`.main("`+project+`", "`+folder+`")`))
				}
				// _scripts/cloudflare.py reads usage_mode and usage_dry_run, which
				// mise sets only for these declared flags.
				flags := taskFlags(c, "p:"+project+":deploy")
				c.CheckThat("p:"+project+":deploy: declares --mode <mode> and --dry-run",
					slices.Equal(flags, []string{"--mode <mode>", "--dry-run"}))
			}
			c.CheckThat("project tasks: none for a project in no list", rc.NoFile(c.Path(tasksPath+"/p/docs")))
			c.CheckThat("project tasks: the libraries", isFile(c.Path(tasksPath+"/_scripts/cloudflare.py")) &&
				isFile(c.Path(tasksPath+"/_scripts/icons.py")))

			harness.WriteFile(c.T, c.ToolsValues, strings.Replace(strings.Replace(harness.ReadFile(c.ToolsValues),
				`deploy = [ "web", "api" ]`, `deploy = [ "web" ]`, 1), `icons = [ "web", "api" ]`, `icons = [ "web" ]`, 1))
			c.CheckThat("project tasks, api off the lists: exits 0", c.Synced() == 0)
			c.CheckThat("project tasks, api off the lists: its tasks go",
				rc.NoFile(c.Path(tasksPath+"/p/api/deploy.py")) && rc.NoFile(c.Path(tasksPath+"/p/api/icons.py")))
			c.CheckThat("project tasks, api off the lists: the tasks of web stay",
				isFile(c.Path(tasksPath+"/p/web/deploy.py")) && isFile(c.Path(tasksPath+"/p/web/icons.py")))
		}})
}

// gitTaskList prints the names of the tasks of the consumer to the log.
func gitTaskList(c *rc.Case) int {
	env := harness.SetEnv(harness.Env(), "MISE_ENV", "MISE_PROJECT_ROOT", "FORCE_COLOR")
	return run{dir: c.Consumer, env: env, quiet: true}.do(c, "mise", "tasks", "ls", "--name-only")
}

// taskFlags gives the usage of each flag that mise reads from the task <name>.
// It does not run the task.
func taskFlags(c *rc.Case, name string) []string {
	c.T.Helper()
	env := harness.SetEnv(harness.Env(), "MISE_ENV", "MISE_PROJECT_ROOT", "FORCE_COLOR")
	out := filepath.Join(c.Dir, "task.json")
	if code := (run{dir: c.Consumer, env: env, out: out, trunc: true, quiet: true}).do(c, "mise", "tasks", "info", name, "--json"); code != 0 {
		c.T.Errorf("mise tasks info %s: code %d", name, code)
		return nil
	}
	var info struct {
		Spec struct {
			Cmd struct {
				Flags []struct{ Usage string }
			}
		} `json:"usage_spec"`
	}
	if err := json.Unmarshal([]byte(harness.ReadFile(out)), &info); err != nil {
		c.T.Errorf("mise tasks info %s: %v", name, err)
		return nil
	}
	var flags []string
	for _, f := range info.Spec.Cmd.Flags {
		flags = append(flags, f.Usage)
	}
	return flags
}

// onlyValuesChanged: the sync changed at most tools.toml, which gets the table
// of each required tool before the check scripts run.
func onlyValuesChanged(c *rc.Case) bool {
	return harness.Git(c.T, c.Consumer, "status", "--porcelain", "--", ".", ":!.config/bootstrap/tools.toml") == ""
}

// A wrong name and an own task file each stop the sync before it writes a
// file.
func TestProjectTasksRefused(t *testing.T) {
	const own = "#!/bin/sh\necho mine\n"
	for _, s := range []struct{ tool, task, dir string }{
		{"cloudflare", "deploy", "p/web/deploy.py"},
		{"cloudflare", "deploy", "p/web/deploy"},
		{"cloudflare", "deploy", "p/web/deploy/_default.py"},
		{"node", "icons", "p/web/icons.py"},
		{"node", "icons", "p/web/icons"},
		{"node", "icons", "p/web/icons/_default.py"},
	} {
		file := tasksPath + "/" + s.dir
		rc.Run(t, rc.Spec{Name: "project tasks: the own task " + s.dir, Code: 2, Args: []string{}, Values: devValues +
			"\n[projects.web]\nfolder = \"apps/web\"\n[tools." + s.tool + "]\n" + s.task + " = [ \"web\" ]",
			Change:  func(c *rc.Case) { projectFolders(c); harness.WriteFile(c.T, c.Path(file), own) },
			Message: file + " is an own task of the repository, and " + s.task + " of [tools." + s.tool + "] has ",
			Check: func(c *rc.Case) {
				c.CheckFile("the own task stays: "+s.dir, c.Path(file), strings.TrimSpace(own))
				c.CheckThat("the own task: no file written", onlyValuesChanged(c))
			}})
	}
	for _, s := range []struct{ tool, task, message string }{
		{"cloudflare", "deploy", "deploy of [tools.cloudflare] has 'wbe', which is not a [projects.<name>] of .config/bootstrap/repo.toml - the projects are: api, web"},
		{"node", "icons", `icons of [tools.node] has "wbe", but [projects.*] in .config/bootstrap/repo.toml has no such project - the projects are api, web`},
	} {
		rc.Run(t, rc.Spec{Name: "project tasks: a wrong name in " + s.task, Code: 2, Args: []string{}, Values: devValues +
			"\n[projects.web]\nfolder = \"apps/web\"\n[projects.api]\nfolder = \"services/api\"\n[tools." + s.tool + "]\n" + s.task + " = [ \"web\", \"wbe\" ]",
			Change: projectFolders, Message: s.message,
			Check: func(c *rc.Case) {
				c.CheckThat("a wrong name: no file written", onlyValuesChanged(c))
			}})
	}
}
