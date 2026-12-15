package langtasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// goReport is the report command of setup:deps:25-go, as the fake logs it.
const goReport = "go list -m -u -f {{if and (not .Main) (not .Indirect) .Update}}{{.Path}} {{.Version}} -> {{.Update.Version}}{{end}} all"

// goInstall gives the fake calls of setup:deps:25-go in each folder of
// <folders>: the download, the verify and the report.
func goInstall(folders ...string) string {
	var lines []string
	for _, f := range folders {
		lines = append(lines, f+": go mod download", f+": go mod verify", f+": "+goReport)
	}
	return harness.Lines(lines...)
}

// fakeGo writes a fake go that exits with FAKE_EXIT_GO_<FIRST ARG> when it
// is set (for example FAKE_EXIT_GO_LIST=1), so a case can fail one step.
func fakeGo(c *Consumer) {
	c.T.Helper()
	script := strings.Replace(fakeScript("go"), `exit "${FAKE_EXIT_GO:-0}"`,
		`sub=$(printf '%s' "${1:-}" | tr '[:lower:]' '[:upper:]')
eval "code=\${FAKE_EXIT_GO_$sub:-}"
if [ -n "$code" ]; then exit "$code"; fi
exit "${FAKE_EXIT_GO:-0}"`, 1)
	if err := os.WriteFile(filepath.Join(c.Bin, "go"), []byte(script), 0o755); err != nil {
		c.T.Fatal(err)
	}
}

// goProjects gives the values files that declare the projects <names> of
// [tools.go], each in the folder of its name.
func goProjects(names ...string) []string {
	var repo strings.Builder
	quoted := make([]string, len(names))
	for i, n := range names {
		fmt.Fprintf(&repo, "[projects.%s]\nfolder = %q\n\n", n, n)
		quoted[i] = fmt.Sprintf("%q", n)
	}
	return []string{".config/bootstrap/repo.toml", repo.String(),
		".config/bootstrap/tools.toml", "[tools.go]\nprojects = [ " + strings.Join(quoted, ", ") + " ]\n"}
}

const goMod = "module example.com/m\n\ngo 1.22\n"

// TestGoSetupDeps: setup:deps:25-go runs in each run folder of the go tool:
// the fallback (each folder with a go.mod), the declared projects only, and
// each go.work member as its own run folder. --upgrade stays within the
// versions of the module path, a failed report is a warning, a declared go
// that mise cannot find exits 1, and a failed install stops the task with its
// code.
func TestGoSetupDeps(t *testing.T) {
	t.Parallel()
	t.Run("the root fallback", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "go.mod", goMod, "cli/go.mod", goMod, "cli/main.go", "package main\n",
			"docs/readme.txt", "no module\n")
		fakeGo(c)
		got, log := c.Run("setup:deps:25-go")
		harness.Check(t, "go setup: the fallback runs in each folder with a go.mod",
			got == 0 && c.CallLines() == goInstall(".", "cli") && strings.Contains(log, "Installing the Go dependencies ...") &&
				strings.Contains(log, "in the root ...") && strings.Contains(log, "in cli ...") &&
				strings.Contains(log, "Checking for outdated Go dependencies in cli ..."),
			fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
	})
	t.Run("two declared projects", func(t *testing.T) {
		t.Parallel()
		files := append(goProjects("a", "b", "d"), "go.mod", goMod, "a/go.mod", goMod, "b/go.mod", goMod, "c/go.mod", goMod,
			"d/readme.txt", "no module\n")
		c := NewConsumer(t, []string{"go"}, files...)
		fakeGo(c)
		got, log := c.Run("setup:deps:25-go")
		header := strings.Index(log, "Installing the Go dependencies ...")
		warn := strings.Index(log, "[WARN] the project folder d of [tools.go] has no go.mod, so the task skips it.")
		harness.Check(t, "go setup: a projects list replaces the fallback, and a project with no go.mod is a warning after the header",
			got == 0 && c.CallLines() == goInstall("a", "b") && header >= 0 && warn > header,
			fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
	})
	t.Run("a go.work", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "go.work", "go 1.22\n\nuse (\n\t./a\n\t./b\n)\n", "a/go.mod", goMod,
			"b/go.mod", goMod)
		fakeGo(c)
		got, log := c.Run("setup:deps:25-go")
		harness.Check(t, "go setup: each go.work member stays its own run folder",
			got == 0 && c.CallLines() == goInstall("a", "b"), fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
	})
	t.Run("--upgrade", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "go.mod", goMod)
		fakeGo(c)
		got, log := c.Run("setup:deps:25-go", "usage_upgrade=true")
		want := harness.Lines(".: go get -u ./...", ".: go mod tidy", ".: "+goReport)
		harness.Check(t, "go setup --upgrade: go get -u and go mod tidy, then the report",
			got == 0 && c.CallLines() == want && strings.Contains(log, "Upgrading the Go dependencies ..."),
			fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
	})
	t.Run("a failed report", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "go.mod", goMod)
		fakeGo(c)
		got, log := c.Run("setup:deps:25-go", "FAKE_EXIT_GO_LIST=1")
		harness.Check(t, "go setup: a failed report is a warning, and the task exits 0",
			got == 0 && strings.Contains(log, "[WARN] go list -m -u all failed in the root with exit code 1.") &&
				!strings.Contains(log, "[ERROR]"),
			fmt.Sprintf("exit %d\n%s", got, log))
	})
	t.Run("a declared go that is missing", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "go.mod", goMod, "mise.toml", "[tools]\ngo = \"latest\"\n")
		// A which that cannot find go, so `mise x -- which go` fails while the
		// go of the test run is on PATH.
		harness.WriteFile(t, filepath.Join(c.Bin, "which"),
			"#!/bin/sh\nif [ \"$1\" = go ]; then exit 1; fi\nexec /usr/bin/which \"$@\"\n")
		if err := os.Chmod(filepath.Join(c.Bin, "which"), 0o755); err != nil {
			t.Fatal(err)
		}
		got, log := c.Run("setup:deps:25-go")
		harness.Check(t, "go setup: a declared go that mise cannot find exits 1",
			got == 1 && strings.Contains(log, "go is declared in the mise config, but mise cannot find go."),
			fmt.Sprintf("exit %d\n%s", got, log))
	})
	t.Run("a failed install", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "go.mod", goMod, "cli/go.mod", goMod)
		fakeGo(c)
		got, log := c.Run("setup:deps:25-go", "FAKE_EXIT_GO_MOD=3")
		harness.Check(t, "go setup: a failed install prints the error line and exits with its code",
			got == 3 && strings.Contains(log, "[ERROR] go mod download failed in the root with exit code 3.") &&
				c.CallLines() == ".: go mod download\n",
			fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
	})
}

// TestGoGates: code:lint:40-go and code:lint:45-gomod map each file of the
// list to the nearest run folder of the go tool; a file outside each run
// folder is not checked.
func TestGoGates(t *testing.T) {
	t.Parallel()
	src := "package x\n"
	cases := []struct {
		name, task string
		files      []string
		env        []string
		want       string
	}{
		{"40-go, the fallback", "code:lint:40-go",
			[]string{"a/go.mod", goMod, "a/x.go", src, "a/sub/y.go", src, "tools/z.go", src},
			[]string{"usage_files=a/x.go a/sub/y.go tools/z.go"}, "a: golangci-lint run ./...\n"},
		{"40-go, declared projects, --fix", "code:lint:40-go",
			append(goProjects("a"), "a/go.mod", goMod, "a/x.go", src, "b/go.mod", goMod, "b/y.go", src),
			[]string{"usage_files=a/x.go b/y.go", "usage_fix=true"}, "a: golangci-lint run --fix ./...\n"},
		{"45-gomod, the fallback", "code:lint:45-gomod",
			[]string{"go.mod", goMod, "x.go", src, "cli/go.mod", goMod, "cli/y.go", src},
			[]string{"usage_files=cli/y.go"}, "cli: go mod tidy -diff\n"},
		{"45-gomod, declared projects, --fix", "code:lint:45-gomod",
			append(goProjects("a"), "a/go.mod", goMod, "a/x.go", src, "b/go.mod", goMod, "b/y.go", src),
			[]string{"usage_files=a/x.go b/y.go", "usage_fix=true"}, "a: go mod tidy\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"go"}, tc.files...)
			fakeGo(c)
			c.Fake("golangci-lint")
			got, log := c.Run(tc.task, tc.env...)
			harness.Check(t, "go gates: "+tc.name+": a file outside each run folder is not checked",
				got == 0 && c.CallLines() == tc.want, fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
		})
	}
	for _, task := range []string{"code:lint:40-go", "code:lint:45-gomod"} {
		t.Run(task+" --debug", func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"go"}, "a/go.mod", goMod, "a/x.go", src, "tools/z.go", src)
			fakeGo(c)
			c.Fake("golangci-lint")
			got, log := c.Run(task, "usage_files=a/x.go tools/z.go", "usage_debug=true")
			harness.Check(t, "go gates: "+task+" --debug prints one drop line for a file outside each run folder",
				got == 0 && strings.Count(log, "drop tools/z.go: outside each run folder\n") == 1 &&
					!strings.Contains(log, "drop a/x.go"),
				fmt.Sprintf("exit %d\n%s", got, log))
		})
	}
	t.Run("a failed gate", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "go.mod", goMod, "x.go", src)
		fakeGo(c)
		got, log := c.Run("code:lint:45-gomod", "usage_files=x.go", "FAKE_EXIT_GO_MOD=1")
		harness.Check(t, "go gates: a failed gate prints the error line and exits with its code",
			got == 1 && strings.Contains(log, "Linting with go mod tidy ...") &&
				strings.Contains(log, "[ERROR] go mod tidy -diff failed in the root with exit code 1."),
			fmt.Sprintf("exit %d\n%s", got, log))
	})
}

// TestGoCheck: code:check:40-go runs go vet in the nearest run folder of each
// file of the list, or go build with check_tests = false, and skips a module
// with no package with one warning.
func TestGoCheck(t *testing.T) {
	t.Parallel()
	src := "package x\n"
	const pkg = "FAKE_STDOUT_GO=example.com/m"
	cases := []struct {
		name  string
		files []string
		env   []string
		want  string
	}{
		{"the fallback",
			[]string{"a/go.mod", goMod, "a/x.go", src, "a/sub/y_test.go", src, "tools/z.go", src},
			[]string{"usage_files=a/x.go a/sub/y_test.go tools/z.go"},
			harness.Lines("a: go list ./...", "a: go vet ./...")},
		{"declared projects",
			append(goProjects("a"), "a/go.mod", goMod, "a/x.go", src, "b/go.mod", goMod, "b/y.go", src),
			[]string{"usage_files=a/x.go b/y.go"},
			harness.Lines("a: go list ./...", "a: go vet ./...")},
		{"check_tests = false",
			[]string{"go.mod", goMod, "x.go", src, ".config/bootstrap/tools.toml", "[tools.go]\ncheck_tests = false\n"},
			[]string{"usage_files=x.go"},
			harness.Lines(".: go list ./...", ".: go build -o /dev/null ./...")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"go"}, tc.files...)
			fakeGo(c)
			got, log := c.Run("code:check:40-go", append(tc.env, pkg)...)
			harness.Check(t, "go check: "+tc.name+": the command runs once in each run folder of the files",
				got == 0 && c.CallLines() == tc.want && strings.Contains(log, "Checking the types with go ...") && !strings.Contains(log, "[WARN]"),
				fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
		})
	}
	t.Run("a module with no package", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "a/go.mod", goMod, "b/go.mod", goMod, "b/x.go", src)
		fakeGo(c)
		// The fake go list prints a package only in a folder with x.go.
		path := filepath.Join(c.Bin, "go")
		script := strings.Replace(harness.ReadFile(path), "#!/bin/sh\n", "#!/bin/sh\n[ -f x.go ] || FAKE_STDOUT_GO=\n", 1)
		if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		got, log := c.Run("code:check:40-go", "usage_files=a/go.mod b/x.go", pkg)
		harness.Check(t, "go check: a module with no package gives one warning, and the next module runs",
			got == 0 && c.CallLines() == harness.Lines("a: go list ./...", "b: go list ./...", "b: go vet ./...") &&
				strings.Count(log, "[WARN]") == 1 &&
				strings.Contains(log, "[WARN] the module in a has no Go package, so the task skips it."),
			fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
	})
	t.Run("a failed go list", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "go.mod", goMod, "x.go", src)
		fakeGo(c)
		got, log := c.Run("code:check:40-go", "usage_files=x.go", "FAKE_EXIT_GO=1")
		harness.Check(t, "go check: a failed go list still runs go vet, which gives the error",
			got == 1 && c.CallLines() == harness.Lines(".: go list ./...", ".: go vet ./...") && !strings.Contains(log, "[WARN]"),
			fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
	})
	t.Run("--debug", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "a/go.mod", goMod, "a/x.go", src, "tools/z.go", src)
		fakeGo(c)
		got, log := c.Run("code:check:40-go", "usage_files=a/x.go tools/z.go", "usage_debug=true", pkg)
		harness.Check(t, "go check: --debug prints one drop line for a file outside each run folder",
			got == 0 && strings.Count(log, "drop tools/z.go: outside each run folder\n") == 1 &&
				!strings.Contains(log, "drop a/x.go"),
			fmt.Sprintf("exit %d\n%s", got, log))
	})
	t.Run("a failed gate", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"go"}, "go.mod", goMod, "x.go", src)
		fakeGo(c)
		got, log := c.Run("code:check:40-go", "usage_files=x.go", "FAKE_EXIT_GO_VET=1", pkg)
		harness.Check(t, "go check: a failed gate prints the error line and exits with its code",
			got == 1 && strings.Contains(log, "[ERROR] go vet ./... failed in the root with exit code 1."),
			fmt.Sprintf("exit %d\n%s", got, log))
	})
}
