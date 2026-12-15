package langtasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// pyproject gives a pyproject.toml of the project <name>, with the <extra>
// lines at the end.
func pyproject(name string, extra ...string) string {
	return harness.Lines(append([]string{"[project]", `name = "` + name + `"`, `version = "0.1.0"`}, extra...)...)
}

// pythonDeclared gives the values files that declare the projects a
// (apps/a) and b (apps/b) of the python tool.
func pythonDeclared(names ...string) []string {
	return []string{
		".config/bootstrap/tools.toml", "[tools.python]\nprojects = [" + quoteList(names) + "]\n",
		".config/bootstrap/repo.toml", "[projects.a]\nfolder = \"apps/a\"\n\n[projects.b]\nfolder = \"apps/b\"\n",
	}
}

func quoteList(names []string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = `"` + n + `"`
	}
	return strings.Join(q, ", ")
}

// checkRun checks the exit code, the lines of the output and the fake calls
// of one run.
func checkRun(t *testing.T, c *Consumer, name string, got, want int, log string, lines []string, calls string) {
	t.Helper()
	ok := got == want && c.CallLines() == calls
	for _, line := range lines {
		ok = ok && strings.Contains(log, line)
	}
	harness.Check(t, name, ok, fmt.Sprintf("exit %d, want %d\n%s\ncalls:\n%s", got, want, log, c.CallLines()))
}

// TestPythonSetupDeps: setup:deps:50-python runs uv sync, then the outdated
// report, in each run folder of the python tool.
func TestPythonSetupDeps(t *testing.T) {
	t.Parallel()
	tree := ".: uv tree --outdated --depth 1"

	t.Run("root fallback", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"python"}, "pyproject.toml", pyproject("a"), "lib/pyproject.toml", pyproject("b"))
		c.Fake("uv")
		got, log := c.Run("setup:deps:50-python")
		checkRun(t, c, "python setup: without projects, each folder with a pyproject.toml is a run folder",
			got, 0, log, []string{"Installing the Python dependencies ...", "in the root ...", "in lib ...",
				"Checking for outdated Python dependencies in lib ..."},
			harness.Lines(".: uv sync --locked", tree, "lib: uv sync --locked", "lib: uv tree --outdated --depth 1"))
	})

	t.Run("no pyproject.toml", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"python"}, "README.md", "a\n")
		c.Fake("uv")
		got, log := c.Run("setup:deps:50-python")
		checkRun(t, c, "python setup: without a pyproject.toml, the task prints nothing", got, 0, log, nil, "")
		harness.Check(t, "python setup: without a pyproject.toml, the output is empty", log == "", log)
	})

	t.Run("declared projects", func(t *testing.T) {
		t.Parallel()
		files := append(pythonDeclared("a", "b"), "pyproject.toml", pyproject("root"),
			"apps/a/pyproject.toml", pyproject("a"), "apps/b/pyproject.toml", pyproject("b"))
		c := NewConsumer(t, []string{"python"}, files...)
		c.Fake("uv")
		got, log := c.Run("setup:deps:50-python")
		checkRun(t, c, "python setup: a projects list gives only its folders, not the root", got, 0, log,
			[]string{"in apps/a ...", "in apps/b ..."},
			harness.Lines("apps/a: uv sync --locked", "apps/a: uv tree --outdated --depth 1",
				"apps/b: uv sync --locked", "apps/b: uv tree --outdated --depth 1"))
	})

	t.Run("declared project without pyproject.toml", func(t *testing.T) {
		t.Parallel()
		files := append(pythonDeclared("a", "b"), "apps/a/pyproject.toml", pyproject("a"), "apps/b/README.md", "b\n")
		c := NewConsumer(t, []string{"python"}, files...)
		c.Fake("uv")
		got, log := c.Run("setup:deps:50-python")
		warn := "the project folder apps/b of [tools.python] has no pyproject.toml, so the task skips it."
		header := strings.Index(log, "Installing the Python dependencies ...")
		checkRun(t, c, "python setup: a declared folder without a pyproject.toml is skipped with one warning", got, 0,
			log, []string{warn}, harness.Lines("apps/a: uv sync --locked", "apps/a: uv tree --outdated --depth 1"))
		harness.Check(t, "python setup: the warning comes after the header",
			header >= 0 && strings.Index(log, warn) > header, log)
	})

	t.Run("workspace", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"python"},
			"pyproject.toml", pyproject("root", "", "[tool.uv.workspace]", `members = ["packages/*"]`),
			"packages/x/pyproject.toml", pyproject("x"), "packages/y/pyproject.toml", pyproject("y"))
		c.Fake("uv")
		got, log := c.Run("setup:deps:50-python")
		checkRun(t, c, "python setup: the members of a uv workspace run once, in the workspace root", got, 0, log,
			nil, harness.Lines(".: uv sync --locked", tree))
	})

	t.Run("upgrade", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"python"}, "pyproject.toml", pyproject("a"))
		c.Fake("uv")
		got, log := c.Run("setup:deps:50-python", "usage_upgrade=true")
		checkRun(t, c, "python setup: --upgrade runs uv sync --upgrade within the ranges, then the report", got, 0,
			log, []string{"Upgrading the Python dependencies ..."}, harness.Lines(".: uv sync --upgrade", tree))
	})

	t.Run("report fails", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"python"}, "pyproject.toml", pyproject("a"), "lib/pyproject.toml", pyproject("b"))
		c.Fake("uv")
		// uv tree fails, uv sync passes: a wrapper sets the code of the fake.
		fake := filepath.Join(c.Bin, "uv")
		if err := os.Rename(fake, fake+".fake"); err != nil {
			t.Fatal(err)
		}
		harness.WriteFile(t, fake, "#!/bin/sh\nif [ \"$1\" = tree ]; then FAKE_EXIT_UV=1; export FAKE_EXIT_UV; fi\n"+
			"exec \"$0.fake\" \"$@\"\n")
		if err := os.Chmod(fake, 0o755); err != nil {
			t.Fatal(err)
		}
		got, log := c.Run("setup:deps:50-python")
		checkRun(t, c, "python setup: a failed report is one warning, and the task goes on and exits 0", got, 0, log,
			[]string{"uv tree --outdated --depth 1 failed in the root with exit code 1.",
				"uv tree --outdated --depth 1 failed in lib with exit code 1."},
			harness.Lines(".: uv sync --locked", tree, "lib: uv sync --locked", "lib: uv tree --outdated --depth 1"))
	})

	t.Run("missing tool", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"python"}, "pyproject.toml", pyproject("a"),
			"mise.toml", "[tools]\nuv = \"latest\"\n")
		// The fake which finds no command, so mise cannot find uv, and the
		// mise config declares it.
		c.Fake("which")
		got, log := c.Run("setup:deps:50-python", "FAKE_EXIT_WHICH=1")
		checkRun(t, c, "python setup: a declared uv that mise cannot find stops the task with exit 1", got, 1, log,
			[]string{"uv is declared in the mise config, but mise cannot find uv."}, harness.Lines(".: which uv"))
	})

	t.Run("failed install", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"python"}, "pyproject.toml", pyproject("a"), "lib/pyproject.toml", pyproject("b"))
		c.Fake("uv")
		got, log := c.Run("setup:deps:50-python", "FAKE_EXIT_UV=3")
		checkRun(t, c, "python setup: a failed uv sync prints the error line and exits with its code", got, 3, log,
			[]string{"uv sync --locked failed in the root with exit code 3."}, harness.Lines(".: uv sync --locked"))
	})
}

// pythonGateConsumer gives a consumer with the declared project a (apps/a,
// with a uv.lock) and the folder other/, which is outside each run folder.
func pythonGateConsumer(t *testing.T, fakes ...string) *Consumer {
	t.Helper()
	files := append(pythonDeclared("a"),
		"apps/a/pyproject.toml", pyproject("a"), "apps/a/uv.lock", "version = 1\n", "apps/a/src/m.py", "x = 1\n",
		"other/pyproject.toml", pyproject("other"), "other/uv.lock", "version = 1\n", "other/x.py", "y = 2\n")
	c := NewConsumer(t, []string{"python"}, files...)
	c.Fake(fakes...)
	return c
}

// TestPythonGates: the gates of the python tool map each file to the nearest
// run folder of the tool, run there, and skip a file outside each run folder.
func TestPythonGates(t *testing.T) {
	t.Parallel()

	t.Run("uv", func(t *testing.T) {
		t.Parallel()
		c := pythonGateConsumer(t, "uv")
		got, log := c.Run("code:lint:90-uv", "usage_files=apps/a/uv.lock other/pyproject.toml")
		checkRun(t, c, "python gate uv: a file of a run folder checks its uv.lock there; a file outside is skipped",
			got, 0, log, []string{"Linting with uv ...", "Checking the uv.lock in apps/a ..."},
			harness.Lines("apps/a: uv lock --check"))
	})

	t.Run("uv outside", func(t *testing.T) {
		t.Parallel()
		c := pythonGateConsumer(t, "uv")
		got, log := c.Run("code:lint:90-uv", "usage_files=other/uv.lock")
		checkRun(t, c, "python gate uv: only files outside each run folder: nothing to do", got, 0, log, nil, "")
		harness.Check(t, "python gate uv: only files outside each run folder print nothing", log == "", log)
	})

	t.Run("uv fails", func(t *testing.T) {
		t.Parallel()
		c := pythonGateConsumer(t, "uv")
		got, log := c.Run("code:lint:90-uv", "usage_files=apps/a/pyproject.toml", "FAKE_EXIT_UV=2")
		checkRun(t, c, "python gate uv: a failed check prints the error line and exits with its code", got, 2, log,
			[]string{"uv lock --check failed in apps/a with exit code 2."}, harness.Lines("apps/a: uv lock --check"))
	})

	t.Run("ruff", func(t *testing.T) {
		t.Parallel()
		c := pythonGateConsumer(t, "ruff")
		got, log := c.Run("code:lint:70-ruff", "usage_files=apps/a/src/m.py other/x.py", "usage_fix=true")
		checkRun(t, c, "python gate ruff: a file runs in its run folder; a file outside is skipped", got, 0, log,
			[]string{"Linting with ruff ..."}, harness.Lines("apps/a: ruff check --fix ./src/m.py"))
	})

	t.Run("ruff fails", func(t *testing.T) {
		t.Parallel()
		c := pythonGateConsumer(t, "ruff")
		// xargs gives the code: 1 for BSD xargs and 123 for GNU xargs, when
		// the tool exits with a code from 1 to 125.
		got, log := c.Run("code:lint:70-ruff", "usage_files=apps/a/src/m.py", "FAKE_EXIT_RUFF=1")
		want := 1
		if got == 123 {
			want = 123
		}
		checkRun(t, c, "python gate ruff: a failed check prints the error line and exits with the code of xargs",
			got, want, log, []string{fmt.Sprintf("ruff check failed in apps/a with exit code %d.", want)},
			harness.Lines("apps/a: ruff check ./src/m.py"))
	})

	t.Run("debug", func(t *testing.T) {
		t.Parallel()
		var bad []string
		for _, task := range []string{"code:lint:90-uv", "code:lint:70-ruff", "code:check:50-pyrefly"} {
			c := pythonGateConsumer(t, "uv", "ruff", "pyrefly")
			got, log := c.Run(task, "usage_files=apps/a/pyproject.toml other/pyproject.toml apps/a/src/m.py other/x.py",
				"usage_debug=true")
			drop := "drop other/x.py: outside each run folder"
			if task == "code:lint:90-uv" {
				drop = "drop other/pyproject.toml: outside each run folder"
			}
			if got != 0 || !strings.Contains(log, drop+"\n") {
				bad = append(bad, fmt.Sprintf("%s: exit %d\n%s", task, got, log))
			}
		}
		harness.Check(t, "python gates: with --debug, each gate prints one drop line for a file outside each run folder",
			len(bad) == 0, strings.Join(bad, "\n"))
	})

	t.Run("leading dash", func(t *testing.T) {
		t.Parallel()
		var bad []string
		for _, tc := range []struct{ task, fake, want string }{
			{"code:lint:70-ruff", "ruff", "apps/a: ruff check ./--x.py"},
			{"code:check:50-pyrefly", "pyrefly", "apps/a: pyrefly check -c %s ./--x.py"},
		} {
			c := pythonGateConsumer(t, tc.fake)
			harness.WriteFile(t, filepath.Join(c.Root, "apps", "a", "--x.py"), "z = 3\n")
			got, log := c.Run(tc.task, "usage_files=apps/a/--x.py")
			want := tc.want
			if strings.Contains(want, "%s") {
				want = fmt.Sprintf(want, filepath.Join(c.Root, ".config", "pyrefly.toml"))
			}
			if got != 0 || c.CallLines() != want+"\n" {
				bad = append(bad, fmt.Sprintf("%s: exit %d\n%s\ncalls:\n%s", tc.task, got, log, c.CallLines()))
			}
		}
		harness.Check(t, "python gates: a file of a run folder whose name starts with - goes to the tool as ./<name>",
			len(bad) == 0, strings.Join(bad, "\n"))
	})

	t.Run("pyrefly", func(t *testing.T) {
		t.Parallel()
		c := pythonGateConsumer(t, "pyrefly")
		got, log := c.Run("code:check:50-pyrefly", "usage_files=apps/a/src/m.py other/x.py")
		checkRun(t, c, "python gate pyrefly: a file runs in its run folder with the root config; a file outside is skipped",
			got, 0, log, []string{"Checking the types with pyrefly ..."},
			harness.Lines("apps/a: pyrefly check -c "+filepath.Join(c.Root, ".config", "pyrefly.toml")+" ./src/m.py"))
	})
}
