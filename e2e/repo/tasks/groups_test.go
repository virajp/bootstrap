package tasks

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// gateGroups are the groups that share the file rules of gate_files.
var gateGroups = []string{"format", "lint", "check"}

// probeGate is a gate of a *.txt file. It prints its header only with a
// file, as each shipped gate does, and exits with PROBE_CODE, else 0.
const probeGate = `#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
# MISE tools={uv="latest"}
# USAGE flag "--all" help="all"
# USAGE flag "--debug" help="debug"
# USAGE flag "--fix" help="fix"
# USAGE arg "[files]" var=#true help="files"
# FILES include="*.txt"
import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, f"{os.environ['MISE_PROJECT_ROOT']}/.config/mise/tasks/_scripts")
import helpers  # noqa: E402

args = [f"--{flag}" for flag in ("all", "debug") if os.environ.get(f"usage_{flag}") == "true"]
listing = helpers.gate_files(__file__, *args, *helpers.usage_files())
with open(listing) as f:
  files = f.read().split()
os.remove(listing)
if files:
  group = os.path.basename(os.path.dirname(os.path.abspath(__file__)))
  helpers.print_header(f"probe {group}: {' '.join(files)}")
  sys.exit(int(os.environ.get("PROBE_CODE", "0")))
`

// groupRepo is a scratch repository with the working tree's code tasks and
// libraries, the gate 10-probe in each group of <groups>, a code:sec that
// prints one line, and one commit with same.txt and skip.txt. The file lists
// exclude skip.txt. It gives the root and the environment of `mise run`.
func groupRepo(t *testing.T, groups ...string) (string, []string) {
	t.Helper()
	base := harness.Dir(t)
	root := filepath.Join(base, "repo")
	tasks := filepath.Join(root, ".config", "mise", "tasks")
	copyFile(t, helpersPath(), filepath.Join(tasks, "_scripts", "helpers.py"))
	copyFile(t, miseTask("gate_files.py"), filepath.Join(tasks, "_scripts", "gate_files.py"))
	copyFile(t, miseTask("code.py"), filepath.Join(tasks, "code", "_default.py"))
	script := func(path, text string) {
		harness.WriteFile(t, filepath.Join(tasks, path), text)
		if err := os.Chmod(filepath.Join(tasks, path), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script("code/sec/_default", "#!/usr/bin/env bash\necho probe sec\n")
	for _, g := range gateGroups {
		dst := filepath.Join(tasks, "code", g, "_default.py")
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		gomplate(t, miseTask("code-"+g+".py.tmpl"), dst, "")
		pyTask(t, dst)
	}
	for _, g := range groups {
		script("code/"+g+"/10-probe.py", probeGate)
	}
	harness.WriteFile(t, filepath.Join(root, ".config", "mise.toml"), "")
	harness.WriteFile(t, filepath.Join(root, ".config", "bootstrap", "config-files.toml"),
		harness.Lines("includes = []", `excludes = [ "skip.txt" ]`))
	harness.WriteFile(t, filepath.Join(root, "same.txt"), "x\n")
	harness.WriteFile(t, filepath.Join(root, "skip.txt"), "x\n")
	harness.Git(t, root, "init", "--quiet", "-b", "main")
	harness.Git(t, root, "add", "-A")
	harness.Git(t, root, "commit", "--quiet", "--no-verify", "-m", "files")
	env := harness.SetEnv(harness.Env(), "MISE_ENV", "MISE_ORIGINAL_CWD", "MISE_TASK_NAME", "MISE_TASK_DIR",
		"MISE_TASK_FILE", "MISE_CONFIG_ROOT", "MISE_PROJECT_ROOT", "FORCE_COLOR", "BOOTSTRAP_GATE_RAN",
		"TMPDIR="+base, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"XDG_CONFIG_HOME="+filepath.Join(base, "no-config"))
	// The mise config of the repository has no python, so uv gets one here.
	if harness.GetEnv(env, "UV_PYTHON") == "" {
		python, _ := gfTools(t)
		env = harness.SetEnv(env, "UV_PYTHON="+python)
	}
	return root, env
}

// groupRun runs `mise run <args>` in <root>.
func groupRun(root string, env []string, args ...string) (int, string) {
	cmd := &harness.Cmd{Dir: root, Env: env, Args: append([]string{"mise", "run"}, args...)}
	return cmd.Run()
}

// groupCheck compares the exit code, the strings that the output has and the
// strings that it does not have. No marker folder may stay.
func groupCheck(t *testing.T, name, root string, got, want int, log string, has, lacks []string) {
	t.Helper()
	bad := ""
	if got != want {
		bad = fmt.Sprintf(": exit %d, expected %d", got, want)
	}
	for _, s := range has {
		if !strings.Contains(log, s) {
			bad += ": the output lacks: " + s
		}
	}
	for _, s := range lacks {
		if strings.Contains(log, s) {
			bad += ": the output has: " + s
		}
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(root), "gate-ran-*")); len(left) > 0 {
		bad += ": a marker folder stays"
	}
	harness.Check(t, name+bad, bad == "", log)
}

// TestGroupWarning: code:format, code:lint and code:check print one warning
// and exit 0 when no gate examined a file. A gate that fails keeps its code.
func TestGroupWarning(t *testing.T) {
	done := map[string]string{"format": "Formatting done", "lint": "Linting done", "check": "Type check done"}
	for _, g := range gateGroups {
		task := "code:" + g
		warn := "[WARN] " + task + ": no gate had a file to examine."
		hint := " Use --all to examine every file."
		sub := func(name string, f func(t *testing.T)) {
			t.Run(task+", "+name, func(t *testing.T) { t.Parallel(); f(t) })
		}

		sub("no gate", func(t *testing.T) {
			root, env := groupRepo(t)
			got, log := groupRun(root, env, task)
			groupCheck(t, task+", no gate", root, got, 0, log, []string{warn + hint}, []string{done[g]})
			got, log = groupRun(root, env, task, "--all")
			groupCheck(t, task+" --all, no gate", root, got, 0, log, []string{warn}, []string{hint, done[g]})
		})
		sub("no file", func(t *testing.T) {
			root, env := groupRepo(t, g)
			got, log := groupRun(root, env, task)
			groupCheck(t, task+", no changed file", root, got, 0, log, []string{warn + hint}, []string{done[g], "probe " + g + ":"})
			harness.WriteFile(t, filepath.Join(root, "skip.txt"), "y\n")
			got, log = groupRun(root, env, task)
			groupCheck(t, task+", only an excluded file", root, got, 0, log, []string{warn + hint}, []string{done[g], "probe " + g + ":"})
			got, log = groupRun(root, env, task, "skip.txt")
			groupCheck(t, task+", an excluded file given", root, got, 0, log, []string{warn}, []string{hint, done[g], "probe " + g + ":"})
			harness.Git(t, root, "rm", "--quiet", "same.txt")
			got, log = groupRun(root, env, task, "--all")
			groupCheck(t, task+" --all, only an excluded file", root, got, 0, log, []string{warn}, []string{hint, done[g], "probe " + g + ":"})
		})
		sub("a file", func(t *testing.T) {
			root, env := groupRepo(t, g)
			got, log := groupRun(root, env, task, "--all")
			groupCheck(t, task+" --all, a file", root, got, 0, log, []string{"probe " + g + ": same.txt", done[g]}, []string{warn})
			got, log = groupRun(root, harness.SetEnv(env, "PROBE_CODE=7"), task, "--all")
			groupCheck(t, task+", a failed gate keeps its code", root, got, 7, log, []string{"probe " + g + ": same.txt"},
				[]string{warn, done[g]})
			got, log = groupRun(root, env, task, "--all", "same.txt")
			groupCheck(t, task+" --all with files", root, got, 2, log, []string{"Use --all or files, not both."}, []string{"probe " + g + ":", warn})
			// A gate alone stays silent without a file.
			got, log = groupRun(root, env, "--quiet", task+":10-probe")
			groupCheck(t, task+":10-probe alone, no file", root, got, 0, log, nil, []string{"probe " + g, warn})
		})
	}
}

// TestGroupOrder: code runs format, check, lint and sec, and stops at the
// first group that fails.
func TestGroupOrder(t *testing.T) {
	t.Parallel()
	root, env := groupRepo(t, gateGroups...)
	got, log := groupRun(root, env, "code", "--all")
	var ran []string
	for _, line := range strings.Split(log, "\n") {
		if i := strings.Index(line, "probe "); i >= 0 && !strings.Contains(line, "$") {
			ran = append(ran, strings.TrimSpace(line[i:]))
		}
	}
	want := []string{"probe format: same.txt", "probe check: same.txt", "probe lint: same.txt", "probe sec"}
	harness.Check(t, "code --all: format, check, lint, sec", got == 0 && slices.Equal(ran, want), log)

	harness.WriteFile(t, filepath.Join(root, ".config", "bootstrap", "config-files.toml"),
		harness.Lines("[format]", `excludes = [ "*.txt" ]`))
	got, log = groupRun(root, harness.SetEnv(env, "PROBE_CODE=7"), "code", "--all")
	groupCheck(t, "code --all: a failed code:check stops it", root, got, 7, log, []string{"probe check: "},
		[]string{"probe lint", "probe sec"})
}

// TestGroupFiles: the lists of a group of config-files.toml, which
// gate_files applies to the gates of the folder code/<group>/ only.
func TestGroupFiles(t *testing.T) {
	config := ".config/bootstrap/config-files.toml"
	// group moves the gate file to <folder>, below the folder of the case.
	group := func(g *gf, folder string) {
		g.gate = filepath.Join(filepath.Dir(g.dir), folder, "10-gate")
		g.header(`# FILES include="*.txt *.md"`)
	}
	repo := func(t *testing.T, lines ...string) *gf {
		g := newGF(t)
		for _, f := range []string{"a.txt", "b.md", "skip.txt"} {
			g.file(f)
		}
		g.file(config, lines...)
		g.commit()
		return g
	}

	t.Run("excludes", func(t *testing.T) {
		t.Parallel()
		g := repo(t, "includes = []", "excludes = []", "[check]", "includes = []", `excludes = [ "skip.txt" ]`)
		group(g, "code/check")
		g.run("--all")
		g.check("the excludes of the group check", 0, []string{"a.txt", "b.md"}, `drop skip.txt: group exclude "skip.txt"`)
		g.run("skip.txt")
		g.check("the excludes of the group check, a given file", 0, nil, `drop skip.txt: group exclude "skip.txt"`)
		for _, folder := range []string{"code/lint", "code/format", "code/sec", "other/check"} {
			group(g, folder)
			g.run("--all")
			g.check("the excludes of check in a gate of "+folder, 0, []string{"a.txt", "b.md", "skip.txt"})
		}
	})
	t.Run("includes and the order of the filters", func(t *testing.T) {
		t.Parallel()
		g := repo(t, `excludes = [ "skip.txt" ]`, "[lint]", `includes = [ "*.txt" ]`, `excludes = [ "skip.txt" ]`)
		group(g, "code/lint")
		g.run("--all")
		g.check("the includes of the group lint, after the global lists", 0, []string{"a.txt"},
			"drop b.md: group include", `drop skip.txt: global exclude "skip.txt"`, "drop "+config+": group include")
	})
	t.Run("no table and a bad table", func(t *testing.T) {
		t.Parallel()
		g := repo(t, `excludes = [ "skip.txt" ]`)
		group(g, "code/check")
		g.run("--all")
		g.check("a config-files.toml with no group table", 0, []string{"a.txt", "b.md"})
		g.file(config, `check = "x"`)
		g.run("--all")
		g.check("a group that is not a table", 2, nil, "check is not a table")
		g.file(config, "[check]", `excludes = "x"`)
		g.run("--all")
		g.check("a group list that is not a list", 2, nil, "check.excludes is not a list of strings")
	})
}

// TestGroupSync: the sync renders the lists of each group, gives dprint.jsonc
// the excludes of the group format only, ships code:check and its hook, and
// pre-commit runs that hook.
func TestGroupSync(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "code:check: the sync and the hook",
		Values: `environments = [ "dev" ]

[tools.mise]
code_files.format.excludes = [ "only-format" ]
code_files.check.excludes = [ "only-check" ]`,
		Args: []string{}, Message: "Synced: ",
		Check: func(c *rc.Case) {
			file := c.Path(".config/bootstrap/config-files.toml")
			dprint := c.Path("dprint.jsonc")
			c.CheckThat("the table format", c.TomlQ(`(.format.excludes | join(" ")) == "only-format" and (.format.includes | length) == 0`, file))
			c.CheckThat("the table lint", c.TomlQ(`(.lint | has("excludes") and has("includes")) and (.lint.excludes + .lint.includes | length) == 0`, file))
			c.CheckThat("the table check", c.TomlQ(`(.check.excludes | join(" ")) == "only-check" and (.check.includes | length) == 0`, file))
			c.CheckThat("dprint.jsonc: the excludes of format", rc.FileHas(dprint, `"**/only-format"`))
			c.CheckThat("dprint.jsonc: not the excludes of check", !rc.FileHas(dprint, "only-check"))
			info, err := os.Stat(c.Path(".config/mise/tasks/code/check/_default.py"))
			c.CheckThat("the task code:check is executable", err == nil && info.Mode()&0o111 != 0)

			root, env := groupRepo(c.T, "check")
			// Only the check hook, so pre-commit clones no hook repository.
			cmd := &harness.Cmd{Env: c.Env, Args: []string{"yq",
				`.repos |= map(select(.hooks[0].id == "check"))`, c.Path(".config/pre-commit-config.yaml")}}
			code, config := cmd.Run()
			harness.Check(c.T, "the check hook in the pre-commit config",
				code == 0 && strings.Contains(config, "entry: mise x -- mise run code:check\n"), config)
			harness.WriteFile(c.T, filepath.Join(root, ".config", "pre-commit-config.yaml"), config)
			harness.WriteFile(c.T, filepath.Join(root, "new.txt"), "x\n")
			harness.Git(c.T, root, "add", "-A")
			env = harness.SetEnv(env, "PRE_COMMIT_HOME="+filepath.Join(filepath.Dir(root), "pre-commit-home"),
				"PATH="+harness.GetEnv(env, "PATH")+string(os.PathListSeparator)+pcTool(c.T))
			pc := func(env []string, args ...string) (int, string) {
				cmd := &harness.Cmd{Dir: root, Env: env, Args: append([]string{"pre-commit", "run", "--config",
					".config/pre-commit-config.yaml", "--verbose", "check"}, args...)}
				return cmd.Run()
			}
			got, log := pc(env)
			groupCheck(c.T, "pre-commit, the staged files", root, got, 0, log, []string{"probe check: new.txt", "Type check done"}, nil)
			got, log = pc(env, "--all-files")
			groupCheck(c.T, "pre-commit --all-files", root, got, 0, log, []string{"probe check: new.txt same.txt"}, nil)
			got, log = pc(harness.SetEnv(env, "PROBE_CODE=7"))
			groupCheck(c.T, "pre-commit, a failed gate", root, got, 1, log, []string{"exit code: 7"}, nil)

			// mise reads a file name such as --help as a flag, prints its help
			// and exits 0, so the hook must not pass that name.
			for _, name := range []string{"--help", "-h"} {
				harness.WriteFile(c.T, filepath.Join(root, name), "x\n")
				harness.Git(c.T, root, "add", "-A")
				got, log = pc(harness.SetEnv(env, "PROBE_CODE=7"))
				groupCheck(c.T, "pre-commit, a tracked file "+name, root, got, 1, log,
					[]string{"probe check: new.txt", "exit code: 7"}, nil)
				harness.Git(c.T, root, "rm", "--quiet", "--force", "--", name)
			}
		}})
}
