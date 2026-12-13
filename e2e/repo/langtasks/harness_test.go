package langtasks

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// Consumer is a scratch consumer of the language tasks: a git repository
// with a values folder, the task files of some tools and the libraries of the
// mise tool below .config/mise/tasks/, and a fake bin folder first on PATH.
type Consumer struct {
	T    *testing.T
	Root string // the repository
	Bin  string // the fake bin folder, first on PATH
	Log  string // the log file of the fake commands
}

// Call is one call of a fake command, as the fake logs it.
type Call struct {
	Name string   // the name of the command
	Dir  string   // the working folder, relative to the root ("." for the root)
	Args []string // the arguments
}

// String gives the call as one line: "<dir>: <name> <args...>".
func (c Call) String() string {
	return strings.TrimSpace(fmt.Sprintf("%s: %s %s", c.Dir, c.Name, strings.Join(c.Args, " ")))
}

// NewConsumer makes a scratch consumer. It copies the task files of each
// tool of <tools> (each [tasks."<key>"] entry of its tools.toml that is not a
// template, from repo/tools/<tool>/tasks/<source> to
// .config/mise/tasks/<key>, mode 755) and the libraries of the mise tool to
// _scripts/, writes the files <files> (path, content pairs), and writes an
// empty .config/bootstrap/tools.toml and repo.toml when <files> has none. It
// writes no fake command: see Fake and FakeFile.
func NewConsumer(t *testing.T, tools []string, files ...string) *Consumer {
	t.Helper()
	dir := harness.Dir(t)
	c := &Consumer{T: t, Root: filepath.Join(dir, "consumer"), Bin: filepath.Join(dir, "bin"),
		Log: filepath.Join(dir, "calls.log")}
	harness.Git(t, dir, "init", "--quiet", "-b", "main", "--", c.Root)
	if err := os.MkdirAll(c.Bin, 0o755); err != nil {
		t.Fatal(err)
	}
	copyTasks(t, c.Root, "mise", true)
	for _, tool := range tools {
		copyTasks(t, c.Root, tool, false)
	}
	given := map[string]bool{}
	for i := 0; i+1 < len(files); i += 2 {
		harness.WriteFile(t, filepath.Join(c.Root, files[i]), files[i+1])
		given[filepath.ToSlash(filepath.Clean(files[i]))] = true
	}
	for _, name := range []string{".config/bootstrap/tools.toml", ".config/bootstrap/repo.toml"} {
		if !given[name] {
			harness.WriteFile(t, filepath.Join(c.Root, name), "")
		}
	}
	return c
}

var (
	tableRe  = regexp.MustCompile(`^\[tasks\."([^"]+)"\]\s*$`)
	sourceRe = regexp.MustCompile(`^source\s*=\s*"([^"]+)"\s*$`)
	modeRe   = regexp.MustCompile(`^mode\s*=\s*"template"\s*$`)
	libRe    = regexp.MustCompile(`^library\s*=\s*true\s*$`)
)

// copyTasks copies the task entries of the tools.toml of <tool> into the
// task folder of <root>; with <libraries>, only the library entries.
func copyTasks(t *testing.T, root, tool string, libraries bool) {
	t.Helper()
	folder := filepath.Join(harness.Root, "repo", "tools", tool)
	f, err := os.Open(filepath.Join(folder, "tools.toml"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	type entry struct {
		key, source     string
		template, isLib bool
	}
	var entries []*entry
	var cur *entry
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if strings.HasPrefix(line, "[") {
			cur = nil
			if m := tableRe.FindStringSubmatch(line); m != nil {
				cur = &entry{key: m[1]}
				entries = append(entries, cur)
			}
			continue
		}
		if cur == nil {
			continue
		}
		if m := sourceRe.FindStringSubmatch(line); m != nil {
			cur.source = m[1]
		}
		cur.template = cur.template || modeRe.MatchString(line)
		cur.isLib = cur.isLib || libRe.MatchString(line)
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.template || e.source == "" || (libraries && !e.isLib) {
			continue
		}
		dst := filepath.Join(root, ".config", "mise", "tasks", filepath.FromSlash(e.key))
		b, err := os.ReadFile(filepath.Join(folder, "tasks", e.source))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// fakeScript logs "<name>\t<cwd>\t<arg>..." as one line to FAKE_LOG, prints
// FAKE_STDOUT_<NAME> when it is set, and exits with FAKE_EXIT_<NAME>, else 0.
// <NAME> is the name in upper case, with each other character than a letter
// or a digit changed to _.
func fakeScript(name string) string {
	key := strings.ToUpper(regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(name, "_"))
	return `#!/bin/sh
# A fake command of e2e/repo/langtasks.
{
  printf '%s\t%s' ` + quote(name) + ` "$PWD"
  for a in "$@"; do printf '\t%s' "$a"; done
  printf '\n'
} >> "$FAKE_LOG"
if [ -n "${FAKE_STDOUT_` + key + `:-}" ]; then printf '%s\n' "$FAKE_STDOUT_` + key + `"; fi
exit "${FAKE_EXIT_` + key + `:-0}"
`
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Fake writes a fake command in the bin folder for each name of <names>.
func (c *Consumer) Fake(names ...string) {
	c.T.Helper()
	for _, name := range names {
		path := filepath.Join(c.Bin, name)
		if err := os.WriteFile(path, []byte(fakeScript(name)), 0o755); err != nil {
			c.T.Fatal(err)
		}
	}
}

// FakeFile writes a fake command at <rel> (a path relative to the root, for
// example "android/gradlew"), named by the base name of <rel>.
func (c *Consumer) FakeFile(rel string) {
	c.T.Helper()
	path := filepath.Join(c.Root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		c.T.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(fakeScript(filepath.Base(rel))), 0o755); err != nil {
		c.T.Fatal(err)
	}
}

// Env is the environment of a task of the consumer: the environment of a
// case with MISE_PROJECT_ROOT at the root, the bin folder first on PATH,
// FAKE_LOG, and the KEY=VALUE pairs of <env> (for example usage_upgrade=true
// or FAKE_EXIT_UV=3).
func (c *Consumer) Env(env ...string) []string {
	base := harness.Env()
	vars := []string{"MISE_PROJECT_ROOT=" + c.Root, "FAKE_LOG=" + c.Log,
		"PATH=" + c.Bin + string(os.PathListSeparator) + harness.GetEnv(base, "PATH")}
	return harness.SetEnv(base, append(vars, env...)...)
}

// Run runs the task <task> (for example "setup:deps:50-python") of the
// consumer, in the root, as its shebang does, but with the real uv
// (`uv run --script`), because a fake uv can be first on PATH. It gives the
// exit code and the combined output. The file is <path> or <path>.py, as mise
// finds it.
func (c *Consumer) Run(task string, env ...string) (int, string) {
	c.T.Helper()
	path := filepath.Join(c.Root, ".config", "mise", "tasks", filepath.FromSlash(strings.ReplaceAll(task, ":", "/")))
	if _, err := os.Stat(path); err != nil {
		path += ".py"
	}
	_, uv := testTools(c.T)
	cmd := &harness.Cmd{Dir: c.Root, Env: c.Env(env...), Args: []string{uv, "run", "--quiet", "--script", path}}
	return cmd.Run()
}

// Python runs <script> with the python of the tests, after the import of
// helpers from the _scripts/ folder of the consumer, in the root, and gives
// the exit code and the combined output.
func (c *Consumer) Python(script string, env ...string) (int, string) {
	c.T.Helper()
	python, _ := testTools(c.T)
	src := `import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, f"{os.environ['MISE_PROJECT_ROOT']}/.config/mise/tasks/_scripts")
import helpers
` + script
	cmd := &harness.Cmd{Dir: c.Root, Env: c.Env(env...), Args: []string{python, "-B", "-c", src}}
	return cmd.Run()
}

// Calls gives the calls of the fake commands, in order.
func (c *Consumer) Calls() []Call {
	c.T.Helper()
	var calls []Call
	root, err := filepath.EvalSymlinks(c.Root)
	if err != nil {
		c.T.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSuffix(harness.ReadFile(c.Log), "\n"), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		dir := parts[1]
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			dir = real
		}
		if rel, err := filepath.Rel(root, dir); err == nil && !strings.HasPrefix(rel, "..") {
			dir = filepath.ToSlash(rel)
		}
		calls = append(calls, Call{Name: parts[0], Dir: dir, Args: parts[2:]})
	}
	return calls
}

// CallLines gives the calls as lines of Call.String, each with "\n".
func (c *Consumer) CallLines() string {
	c.T.Helper()
	var b strings.Builder
	for _, call := range c.Calls() {
		b.WriteString(call.String() + "\n")
	}
	return b.String()
}

var (
	toolsOnce        sync.Once
	toolsPy, toolsUV string
	toolsErr         error
)

// testTools gives the python3 of `mise x python@latest` and the uv of
// `mise x uv@latest`.
func testTools(t *testing.T) (string, string) {
	t.Helper()
	toolsOnce.Do(func() {
		which := func(tool, bin string) string {
			cmd := exec.Command(harness.RealMise, "x", tool, "--", "which", bin)
			cmd.Dir = harness.Root
			cmd.Env = harness.Env()
			out, err := cmd.Output()
			if err != nil && toolsErr == nil {
				toolsErr = fmt.Errorf("mise x %s -- which %s: %v", tool, bin, err)
			}
			return strings.TrimSpace(string(out))
		}
		toolsPy = which("python@latest", "python3")
		toolsUV = which("uv@latest", "uv")
	})
	if toolsErr != nil {
		t.Fatal(toolsErr)
	}
	return toolsPy, toolsUV
}

// TestHarness: the scratch consumer copies the tasks of a tool and the
// libraries of the mise tool, and a fake command logs its arguments and its
// folder and exits with the code of its env var.
func TestHarness(t *testing.T) {
	t.Parallel()
	c := NewConsumer(t, []string{"python"},
		"pyproject.toml", "[project]\nname = \"a\"\nversion = \"0.1.0\"\n",
		"lib/pyproject.toml", "[project]\nname = \"b\"\nversion = \"0.1.0\"\n",
	)
	c.Fake("uv", "pod")
	c.FakeFile("android/gradlew")
	for _, rel := range []string{"_scripts/helpers.py", "_scripts/gate_files.py", "_scripts/workspace_python.py",
		"setup/deps/50-python.py"} {
		info, err := os.Stat(filepath.Join(c.Root, ".config", "mise", "tasks", filepath.FromSlash(rel)))
		harness.Check(t, "harness: the consumer has the executable task file "+rel, err == nil && info.Mode()&0o111 != 0,
			fmt.Sprint(err))
	}
	script := `root = os.environ["MISE_PROJECT_ROOT"]
codes = []
folders, warnings = helpers.project_folders("python", ("pyproject.toml",), "workspace_python")
for folder in folders:
  codes.append(helpers.run_tool("uv", "sync", "--locked", cwd=os.path.join(root, folder)))
codes.append(helpers.run_tool("./gradlew", "tasks", cwd=os.path.join(root, "android"), mise=False))
print(codes, flush=True)
`
	got, log := c.Python(script, "FAKE_EXIT_UV=3", "FAKE_STDOUT_GRADLEW=hello")
	want := harness.Lines("[ERROR] uv sync --locked failed in the root with exit code 3.",
		"[ERROR] uv sync --locked failed in lib with exit code 3.", "hello", "[3, 3, 0]")
	harness.Check(t, "harness: a fake command exits with FAKE_EXIT_<NAME> and prints FAKE_STDOUT_<NAME>",
		got == 0 && log == want, fmt.Sprintf("exit %d\n%s", got, log))
	probe := filepath.Join(c.Root, ".config", "mise", "tasks", "probe.py")
	harness.WriteFile(t, probe, harness.Lines("#!/usr/bin/env -S uv run --script", "import os", "import sys",
		`sys.dont_write_bytecode = True`,
		`sys.path.insert(0, f"{os.environ['MISE_PROJECT_ROOT']}/.config/mise/tasks/_scripts")`,
		"import helpers", `sys.exit(helpers.run_tool("uv", "lock", os.environ.get("usage_upgrade", "")))`))
	got, log = c.Run("probe", "usage_upgrade=--upgrade", "FAKE_EXIT_UV=5")
	harness.Check(t, "harness: Run runs a task file with the real uv while a fake uv is first on PATH",
		got == 5 && log == "[ERROR] uv lock --upgrade failed in the root with exit code 5.\n",
		fmt.Sprintf("exit %d\n%s", got, log))
	calls := harness.Lines(".: uv sync --locked", "lib: uv sync --locked", "android: gradlew tasks", ".: uv lock --upgrade")
	harness.Check(t, "harness: each fake call is logged with its folder and its arguments", c.CallLines() == calls,
		c.CallLines())
}
