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

// nodeTsc writes a fake tsc at <path>. It logs its calls as <name>, with its
// folder. --showConfig prints TSC_CONFIG, else {}, and exits with
// TSC_CONFIG_EXIT, else 0; --version prints TSC_VERSION; each other call
// prints TSC_OUT when it is set, and exits with TSC_EXIT, else 0.
func nodeTsc(t *testing.T, path, name string) {
	t.Helper()
	script := `#!/bin/sh
{ printf '%s\t%s' ` + name + ` "$PWD"; for a in "$@"; do printf '\t%s' "$a"; done; printf '\n'; } >> "$FAKE_LOG"
config=${TSC_CONFIG:-}
[ -n "$config" ] || config='{}'
case "$1" in
--showConfig) printf '%s\n' "$config"; exit "${TSC_CONFIG_EXIT:-0}" ;;
--version) printf 'Version %s\n' "$TSC_VERSION"; exit 0 ;;
esac
if [ -n "${TSC_OUT:-}" ]; then printf '%s\n' "$TSC_OUT"; fi
exit "${TSC_EXIT:-0}"
`
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

// tscConsumer makes a consumer with the node tasks, the files <files> (path,
// content pairs), a .gitignore with node_modules/, the tsc of mise (tsc-mise
// in the log), and the tsc of node_modules in each folder of <local>
// (tsc-local in the log).
func tscConsumer(t *testing.T, local []string, files ...string) *Consumer {
	t.Helper()
	c := NewConsumer(t, []string{"node"}, append([]string{".gitignore", "node_modules/\n"}, files...)...)
	nodeTsc(t, filepath.Join(c.Bin, "tsc"), "tsc-mise")
	for _, dir := range local {
		nodeTsc(t, filepath.Join(c.Root, dir, "node_modules", ".bin", "tsc"), "tsc-local")
	}
	return c
}

// nodeNoTsc is the PATH of the tests without each folder that holds a tsc.
func nodeNoTsc() string {
	var keep []string
	for _, dir := range filepath.SplitList(harness.GetEnv(harness.Env(), "PATH")) {
		if _, err := os.Stat(filepath.Join(dir, "tsc")); err != nil {
			keep = append(keep, dir)
		}
	}
	return strings.Join(keep, string(os.PathListSeparator))
}

// TestNodeCheck: code:check:80-tsc runs tsc one time in the nearest folder
// with a tsconfig.json of each file of its list, with the tsc of
// node_modules, else the one of mise.
func TestNodeCheck(t *testing.T) {
	t.Parallel()
	const (
		task     = "code:check:80-tsc"
		deps     = "{\"dependencies\":{\"a\":\"1\"}}\n"
		refs     = `TSC_CONFIG={"files":[],"references":[{"path":"./src"}]}`
		refsLine = "a tsconfig.json with references needs TypeScript 5.6 or newer"
	)
	check := func(tsc, dir string) string {
		return harness.Lines(dir+": "+tsc+" --showConfig", dir+": "+tsc+" --noEmit")
	}
	build := func(tsc, dir string) string {
		return harness.Lines(dir+": "+tsc+" --showConfig", dir+": "+tsc+" --build --noEmit")
	}
	web := []string{"web/tsconfig.json", "{}\n", "web/a.ts", "export {}\n"}
	silent := func(t *testing.T, name, log string) {
		t.Helper()
		harness.Check(t, "node: "+name+": no output", log == "", log)
	}

	t.Run("local tsc", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, []string{".", "web"}, append([]string{"web/package.json", deps}, web...)...)
		got, log := c.Run(task, "usage_files=web/a.ts")
		nodeCheck(t, c, "the tsc of node_modules of the folder", got, log, 0, check("tsc-local", "web"),
			"Checking the types with tsc ...", "Checking the types in web ...")
	})
	t.Run("parent tsc", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, []string{"."}, append([]string{"package.json", deps, "web/package.json", deps}, web...)...)
		got, log := c.Run(task, "usage_files=web/a.ts")
		nodeCheck(t, c, "the tsc of node_modules of a parent folder", got, log, 0, check("tsc-local", "web"))
	})
	t.Run("mise tsc", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, web...)
		got, log := c.Run(task, "usage_files=web/a.ts")
		nodeCheck(t, c, "no package.json and no node_modules: the tsc of mise", got, log, 0, check("tsc-mise", "web"))
	})
	t.Run("mise tsc beside node_modules", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"web/package.json", deps, "web/node_modules/a/index.js", ""}, web...)...)
		got, log := c.Run(task, "usage_files=web/a.ts")
		nodeCheck(t, c, "a node_modules with no tsc: the tsc of mise", got, log, 0, check("tsc-mise", "web"))
	})
	t.Run("undeclared tsc", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, web...)
		got, log := c.Run(task, "usage_files=web/a.ts", "PATH="+nodeNoTsc())
		nodeCheck(t, c, "no local tsc and no tsc in the mise config: the folder does not apply", got, log, 0, "")
		silent(t, "undeclared tsc", log)
	})
	t.Run("missing tsc", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"mise.toml", "[tools]\n\"npm:typescript\" = \"latest\"\n"}, web...)...)
		got, log := c.Run(task, "usage_files=web/a.ts", "PATH="+nodeNoTsc())
		nodeCheck(t, c, "a declared tsc that mise cannot find stops the gate with code 1", got, log, 1, "",
			"npm:typescript is declared in the mise config, but mise cannot find tsc.")
	})
	t.Run("references", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, web...)
		got, log := c.Run(task, "usage_files=web/a.ts", refs)
		nodeCheck(t, c, "a tsconfig.json with references uses --build", got, log, 0, build("tsc-mise", "web"))
	})
	t.Run("empty references", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, web...)
		got, log := c.Run(task, "usage_files=web/a.ts", `TSC_CONFIG={"references":[]}`)
		nodeCheck(t, c, "an empty references list uses plain --noEmit", got, log, 0, check("tsc-mise", "web"))
	})
	t.Run("references with an old tsc", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, []string{"web"}, web...)
		got, log := c.Run(task, "usage_files=web/a.ts", refs, "TSC_VERSION=5.5.4", "TSC_EXIT=1", "TSC_OUT=error TS5094")
		nodeCheck(t, c, "references with a tsc before 5.6 fail with the error of tsc and one line", got, log, 1,
			build("tsc-local", "web")+harness.Lines("web: tsc-local --version"), "error TS5094",
			"[ERROR] "+refsLine)
	})
	t.Run("references with a type error", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, web...)
		got, log := c.Run(task, "usage_files=web/a.ts", refs, "TSC_VERSION=5.10.0", "TSC_EXIT=2")
		nodeCheck(t, c, "references with a type error and a new tsc fail with the code of tsc", got, log, 2,
			build("tsc-mise", "web")+harness.Lines("web: tsc-mise --version"),
			"[ERROR] tsc --build --noEmit failed in web with exit code 2.")
		harness.Check(t, "node: a new tsc gives no version line", !strings.Contains(log, refsLine), log)
	})
	t.Run("failed showConfig", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, web...)
		got, log := c.Run(task, "usage_files=web/a.ts", refs, "TSC_CONFIG_EXIT=1", "TSC_EXIT=1", "TSC_OUT=error TS5083")
		nodeCheck(t, c, "a failed --showConfig runs plain --noEmit, which prints the error", got, log, 1,
			check("tsc-mise", "web"), "error TS5083")
	})
	t.Run("nested folders", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"tsconfig.json", "{}\n", "b.ts", "", "web/src/c.ts", ""}, web...)...)
		got, log := c.Run(task, "usage_files=web/a.ts web/src/c.ts")
		nodeCheck(t, c, "two files run one time in the nearest of two nested folders", got, log, 0, check("tsc-mise", "web"))
	})
	t.Run("fixture folder", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, "tsconfig.json", "{}\n", "testdata/x/tsconfig.json", "{}\n", "testdata/x/a.ts", "")
		got, log := c.Run(task, "usage_files=testdata/x/a.ts")
		nodeCheck(t, c, "a tsconfig.json below testdata is no project", got, log, 0, check("tsc-mise", "."),
			"Checking the types in the root ...")
	})
	t.Run("no node_modules", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"web/package.json", "{\"devDependencies\":{\"a\":\"1\"}}\n"}, web...)...)
		got, log := c.Run(task, "usage_files=web/a.ts")
		nodeCheck(t, c, "dependencies with no node_modules stop the gate with code 1", got, log, 1, "",
			"[ERROR] the package.json in web has dependencies, but no node_modules: run `mise run setup`.")
	})
	t.Run("no dependencies", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"package.json", deps, "web/package.json",
			"{\"dependencies\":{}}\n"}, web...)...)
		got, log := c.Run(task, "usage_files=web/a.ts")
		nodeCheck(t, c, "the nearest package.json has no dependencies: the gate runs", got, log, 0, check("tsc-mise", "web"))
	})
	t.Run("package.json not valid", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"web/package.json", "{"}, web...)...)
		got, log := c.Run(task, "usage_files=web/a.ts")
		nodeCheck(t, c, "a package.json that is not valid JSON stops the gate with code 1", got, log, 1, "",
			"cannot read web/package.json: ")
	})
	t.Run("type error", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"app/tsconfig.json", "{}\n", "app/a.ts", ""}, web...)...)
		got, log := c.Run(task, "usage_files=app/a.ts web/a.ts", "TSC_EXIT=2", "TSC_OUT=a.ts(1,1): error TS2322")
		nodeCheck(t, c, "a type error stops the gate with the code of tsc", got, log, 2, check("tsc-mise", "app"),
			"error TS2322", "[ERROR] tsc --noEmit failed in app with exit code 2.")
	})
	t.Run("debug", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"tools/x.js", ""}, web...)...)
		got, log := c.Run(task, "usage_debug=true", "usage_files=web/a.ts tools/x.js")
		nodeCheck(t, c, "--debug prints one drop line for a file outside each folder", got, log, 0,
			check("tsc-mise", "web"), "drop tools/x.js: outside each run folder")
		harness.Check(t, "node: --debug: no drop line for a file inside a folder", !strings.Contains(log, "drop web/a.ts"), log)
	})
	t.Run("outside", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"tools/x.js", ""}, web...)...)
		got, log := c.Run(task, "usage_files=tools/x.js")
		nodeCheck(t, c, "only files outside each folder: the gate prints nothing", got, log, 0, "")
		silent(t, "only files outside each folder", log)
	})
	t.Run("all", func(t *testing.T) {
		t.Parallel()
		c := tscConsumer(t, nil, append([]string{"app/tsconfig.json", "{}\n", "app/a.mts", "", "docs/x.md", "x\n"}, web...)...)
		harness.Git(t, c.Root, "add", "--all")
		harness.Git(t, c.Root, "commit", "--quiet", "-m", "feat: x")
		got, log := c.Run(task)
		nodeCheck(t, c, "no uncommitted file: the gate prints nothing", got, log, 0, "")
		silent(t, "no uncommitted file", log)
		got, log = c.Run(task, "usage_all=true")
		nodeCheck(t, c, "--all checks each folder with a tsconfig.json", got, log, 0,
			check("tsc-mise", "app")+check("tsc-mise", "web"))
	})
}
