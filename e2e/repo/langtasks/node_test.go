package langtasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// The files of a Node consumer that selects pnpm (or aube with nodeAube).
const (
	nodePkg    = "{\"name\":\"x\",\"version\":\"1.0.0\"}\n"
	nodePnpm   = ".config/mise/conf.d/pnpm/mise.dev.toml"
	nodeAube   = ".config/mise/conf.d/aube/mise.dev.toml"
	nodeConfig = "# a fragment of the sync\n"
	// Two declared projects of the node tool, apps/a and apps/b.
	nodeTools = "[tools.node]\nprojects = [\"a\", \"b\"]\n"
	nodeRepo  = "[projects.a]\nfolder = \"apps/a\"\n\n[projects.b]\nfolder = \"apps/b\"\n"
)

// nodeConsumer makes a consumer with the node, pnpm and aube tasks, the files
// <files> (path, content pairs) and a fake pnpm and aube.
func nodeConsumer(t *testing.T, files ...string) *Consumer {
	t.Helper()
	c := NewConsumer(t, []string{"node", "pnpm", "aube"}, files...)
	c.Fake("pnpm", "aube")
	return c
}

// nodeCheck checks the exit code, the calls of the fake commands and each
// line of <lines> in the output.
func nodeCheck(t *testing.T, c *Consumer, name string, got int, log string, code int, calls string, lines ...string) {
	t.Helper()
	ok := got == code && c.CallLines() == calls
	for _, line := range lines {
		ok = ok && strings.Contains(log, line)
	}
	harness.Check(t, "node: "+name, ok, fmt.Sprintf("exit %d, want %d\ncalls:\n%swant:\n%soutput:\n%s", got, code,
		c.CallLines(), calls, log))
}

// TestNodeSetup: setup:deps:40-node runs in each run folder of the node tool:
// the root fallback, the declared projects, and a workspace root for its
// members; --upgrade, the report as a warning, a missing package manager and
// a failed install.
func TestNodeSetup(t *testing.T) {
	t.Parallel()
	install := func(dir string) string {
		return harness.Lines(dir+": pnpm install --frozen-lockfile", dir+": pnpm outdated --recursive --long")
	}
	t.Run("no package.json", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, nodePnpm, nodeConfig)
		got, log := c.Run("setup:deps:40-node")
		nodeCheck(t, c, "no package.json: the task prints nothing and exits 0", got, log, 0, "")
		harness.Check(t, "node: no package.json: no output", log == "", log)
	})
	t.Run("root fallback", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, nodePnpm, nodeConfig)
		got, log := c.Run("setup:deps:40-node")
		nodeCheck(t, c, "the root fallback installs, then reports, in the root", got, log, 0, install("."),
			"Installing the Node dependencies ...", "in the root ...",
			"Checking for outdated Node dependencies in the root ...")
	})
	t.Run("nested fallback", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, "web/package.json", nodePkg, nodePnpm, nodeConfig)
		got, log := c.Run("setup:deps:40-node")
		nodeCheck(t, c, "the fallback also finds a nested package.json", got, log, 0, install(".")+install("web"),
			"in web ...")
	})
	t.Run("declared projects", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, "apps/a/package.json", nodePkg, "apps/b/package.json", nodePkg,
			"tools/x/package.json", nodePkg, ".config/bootstrap/tools.toml", nodeTools,
			".config/bootstrap/repo.toml", nodeRepo, nodePnpm, nodeConfig)
		got, log := c.Run("setup:deps:40-node")
		nodeCheck(t, c, "two declared projects replace the fallback", got, log, 0, install("apps/a")+install("apps/b"),
			"in apps/a ...", "in apps/b ...")
	})
	t.Run("declared project without package.json", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "apps/a/package.json", nodePkg, ".config/bootstrap/tools.toml", nodeTools,
			".config/bootstrap/repo.toml", nodeRepo, nodePnpm, nodeConfig)
		got, log := c.Run("setup:deps:40-node")
		warn := "the project folder apps/b of [tools.node] has no package.json, so the task skips it."
		header := strings.Index(log, "Installing the Node dependencies ...")
		nodeCheck(t, c, "a declared project without package.json gives one warning after the header", got, log, 0,
			install("apps/a"), warn)
		harness.Check(t, "node: the warning comes after the header", header >= 0 && strings.Index(log, warn) > header, log)
	})
	t.Run("workspace", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, "pnpm-workspace.yaml", "packages:\n  - \"packages/*\"\n",
			"packages/x/package.json", nodePkg, "packages/y/package.json", nodePkg, nodePnpm, nodeConfig)
		got, log := c.Run("setup:deps:40-node")
		nodeCheck(t, c, "the members of a pnpm workspace are skipped for the workspace root", got, log, 0, install("."))
	})
	t.Run("aube workspace", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, "aube-workspace.yaml", "packages:\n  - \"packages/*\"\n",
			"packages/x/package.json", nodePkg, nodeAube, nodeConfig)
		got, log := c.Run("setup:deps:40-node")
		nodeCheck(t, c, "aube runs in the root of an aube workspace", got, log, 0,
			harness.Lines(".: aube install --frozen-lockfile", ".: aube outdated --recursive --long"))
	})
	t.Run("upgrade", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, nodePnpm, nodeConfig)
		got, log := c.Run("setup:deps:40-node", "usage_upgrade=true")
		nodeCheck(t, c, "--upgrade updates inside the ranges, then reports", got, log, 0,
			harness.Lines(".: pnpm update --recursive --no-save", ".: pnpm outdated --recursive --long"),
			"Upgrading the Node dependencies ...")
	})
	t.Run("report warning", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, "web/package.json", nodePkg, nodePnpm, nodeConfig)
		// A pnpm whose outdated exits 1, as pnpm does for an outdated package.
		script := `#!/bin/sh
{ printf '%s\t%s' pnpm "$PWD"; for a in "$@"; do printf '\t%s' "$a"; done; printf '\n'; } >> "$FAKE_LOG"
[ "$1" = outdated ] && exit 1
exit 0
`
		if err := os.WriteFile(filepath.Join(c.Bin, "pnpm"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		got, log := c.Run("setup:deps:40-node")
		nodeCheck(t, c, "a report that exits 1 is a warning, and the task goes on", got, log, 0, install(".")+install("web"),
			"pnpm outdated --recursive --long exited with code 1 in the root.",
			"pnpm outdated --recursive --long exited with code 1 in web.")
	})
	t.Run("missing package manager", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"node", "pnpm"}, "package.json", nodePkg, nodePnpm, nodeConfig,
			"mise.toml", "[tools]\npnpm = \"latest\"\n")
		got, log := c.Run("setup:deps:40-node", "PATH="+c.Bin+string(os.PathListSeparator)+nodePath(t))
		nodeCheck(t, c, "a declared package manager that mise cannot find stops the task with code 1", got, log, 1, "",
			"pnpm is declared in the mise config, but mise cannot find pnpm.")
	})
	t.Run("no package manager", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg)
		got, log := c.Run("setup:deps:40-node")
		nodeCheck(t, c, "a package.json with no package manager stops the task with code 1", got, log, 1, "",
			"this repository has a package.json, and it selects no package manager.")
	})
	t.Run("both package managers", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, nodePnpm, nodeConfig, nodeAube, nodeConfig)
		got, log := c.Run("setup:deps:40-node")
		nodeCheck(t, c, "pnpm and aube both selected stops the task with code 1", got, log, 1, "",
			"this repository selects both pnpm and aube.")
	})
	t.Run("failed install", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, "web/package.json", nodePkg, nodePnpm, nodeConfig)
		got, log := c.Run("setup:deps:40-node", "FAKE_EXIT_PNPM=3")
		nodeCheck(t, c, "a failed install prints the error line and exits with its code", got, log, 3,
			harness.Lines(".: pnpm install --frozen-lockfile"),
			"[ERROR] pnpm install --frozen-lockfile failed in the root with exit code 3.")
	})
}

// nodePath is the PATH of the tests without each folder that holds a pnpm or
// an aube, so a declared package manager is missing.
func nodePath(t *testing.T) string {
	t.Helper()
	var keep []string
	for _, dir := range filepath.SplitList(harness.GetEnv(harness.Env(), "PATH")) {
		_, pnpm := os.Stat(filepath.Join(dir, "pnpm"))
		_, aube := os.Stat(filepath.Join(dir, "aube"))
		if pnpm != nil && aube != nil {
			keep = append(keep, dir)
		}
	}
	return strings.Join(keep, string(os.PathListSeparator))
}

// TestNodeLint: code:lint:91-node checks the lockfile in the run folder of
// each file of its list; a file outside each run folder is not checked.
func TestNodeLint(t *testing.T) {
	t.Parallel()
	declared := []string{"apps/a/package.json", nodePkg, "apps/b/package.json", nodePkg, "tools/x/package.json", nodePkg,
		".config/bootstrap/tools.toml", nodeTools, ".config/bootstrap/repo.toml", nodeRepo}
	t.Run("pnpm", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, append(declared, nodePnpm, nodeConfig)...)
		got, log := c.Run("code:lint:91-node", "usage_files=apps/a/package.json tools/x/package.json README.md")
		nodeCheck(t, c, "pnpm: a file inside a run folder is checked, a file outside each run folder is not", got, log, 0,
			harness.Lines("apps/a: pnpm install --frozen-lockfile --lockfile-only"),
			"Linting with pnpm ...", "Checking the lockfile in apps/a ...")
	})
	t.Run("debug", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, append(declared, nodePnpm, nodeConfig)...)
		got, log := c.Run("code:lint:91-node", "usage_debug=true", "usage_files=apps/a/package.json tools/x/package.json")
		nodeCheck(t, c, "--debug prints one drop line for a file outside each run folder", got, log, 0,
			harness.Lines("apps/a: pnpm install --frozen-lockfile --lockfile-only"),
			"drop tools/x/package.json: outside each run folder")
		harness.Check(t, "node: --debug: no drop line for a file inside a run folder",
			!strings.Contains(log, "drop apps/a/package.json"), log)
	})
	t.Run("aube", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, append(declared, nodeAube, nodeConfig)...)
		got, log := c.Run("code:lint:91-node", "usage_files=apps/b/package.json tools/x/package.json")
		nodeCheck(t, c, "aube: the check is a frozen dry run", got, log, 0,
			harness.Lines("apps/b: aube install --frozen-lockfile --dry-run"), "Linting with aube ...")
	})
	t.Run("workspace member", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, "pnpm-workspace.yaml", "packages:\n  - \"packages/*\"\n",
			"packages/x/package.json", nodePkg, nodePnpm, nodeConfig)
		got, log := c.Run("code:lint:91-node", "usage_files=packages/x/package.json")
		nodeCheck(t, c, "a file of a workspace member selects the workspace root", got, log, 0,
			harness.Lines(".: pnpm install --frozen-lockfile --lockfile-only"), "Checking the lockfile in the root ...")
	})
	t.Run("fix", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, nodePnpm, nodeConfig)
		got, log := c.Run("code:lint:91-node", "usage_fix=true", "usage_files=package.json")
		nodeCheck(t, c, "--fix prints one info line and checks", got, log, 0,
			harness.Lines(".: pnpm install --frozen-lockfile --lockfile-only"),
			"the gate has no fix: run mise run setup --upgrade to write the lockfile.")
	})
	t.Run("failed check", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, "package.json", nodePkg, nodePnpm, nodeConfig)
		got, log := c.Run("code:lint:91-node", "usage_files=package.json", "FAKE_EXIT_PNPM=1")
		nodeCheck(t, c, "a lockfile that does not agree fails the gate with the code of the tool", got, log, 1,
			harness.Lines(".: pnpm install --frozen-lockfile --lockfile-only"),
			"[ERROR] pnpm install --frozen-lockfile --lockfile-only failed in the root with exit code 1.")
	})
	t.Run("outside", func(t *testing.T) {
		t.Parallel()
		c := nodeConsumer(t, append(declared, nodePnpm, nodeConfig)...)
		got, log := c.Run("code:lint:91-node", "usage_files=tools/x/package.json")
		nodeCheck(t, c, "only files outside each run folder: the gate prints nothing", got, log, 0, "")
		harness.Check(t, "node: outside: no output", log == "", log)
	})
}
