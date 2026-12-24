// Package detect tests `bootstrap detect`, the detect script of each tool,
// the projects, and the selection commands add, remove and replace, the exec
// commands of dprint.jsonc and the first catalog cases. The cases came from
// test:repo, lines 4120 to 4559.
package detect

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

func TestMain(m *testing.M) { rc.Main(m) }

const devValues = `environments = [ "dev" ]`

// writeFiles writes each file of <files> (path=content) in the consumer, with
// a newline at the end.
func writeFiles(files ...string) func(c *rc.Case) {
	return func(c *rc.Case) {
		for _, f := range files {
			p, content, _ := strings.Cut(f, "=")
			harness.WriteFile(c.T, c.Path(p), content+"\n")
		}
	}
}

var (
	pnpmFiles       = writeFiles("package.json={}", "pnpm-workspace.yaml=packages: []")
	aubeFiles       = writeFiles("package.json={}", "aube-workspace.yaml=packages: []")
	bothFiles       = writeFiles("package.json={}", "pnpm-workspace.yaml=packages: []", "aube-workspace.yaml=packages: []")
	kotlinJavaFiles = writeFiles(`build.gradle.kts=plugins { kotlin("jvm") version "2.0.0" }`)
)

// engineCall gives a Call that syncs, commits, then runs the engine with
// <args>.
func engineCall(args ...string) func(c *rc.Case) int {
	return func(c *rc.Case) int {
		if code := c.Synced(); code != 0 {
			return code
		}
		return c.Engine(args...)
	}
}

var detectNo = engineCall("detect")

func notGrep(path, s string) bool { return !strings.Contains(harness.ReadFile(path), s) }

func checkDetectKept(c *rc.Case) {
	c.CheckThat("detect: the values file stays", notGrep(c.ToolsValues, "pnpm"))
}

func checkDetectDry(c *rc.Case) {
	c.CheckThat("detect --dry-run: the values file stays", notGrep(c.ToolsValues, "pnpm"))
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestDetect(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "detect: a tool that matches and is not selected", Code: 1, Values: devValues, Change: pnpmFiles,
		Call:    detectNo,
		Message: "pnpm is found, but it is not selected - run bootstrap add tool pnpm, or bootstrap detect --add"})
	rc.Run(t, rc.Spec{Name: "detect with no flag writes nothing", Code: 1, Values: devValues, Change: pnpmFiles,
		Call: detectNo, Check: checkDetectKept})
	rc.Run(t, rc.Spec{Name: "detect --add --yes adds the tool that matches", Values: devValues, Change: pnpmFiles,
		Call: engineCall("detect", "--add", "--yes"), Message: "Synced: ", Check: func(c *rc.Case) {
			c.CheckThat("detect --add --yes: the values file selects pnpm", c.TomlQ(`.tools | has("pnpm")`, ""))
			c.CheckThat("detect --add --yes: the mise config of pnpm", exists(c.Path(".config/mise/conf.d/pnpm/mise.dev.toml")))
		}})
	rc.Run(t, rc.Spec{Name: "detect --add --yes --dry-run", Values: devValues, Change: pnpmFiles,
		Call: engineCall("detect", "--add", "--yes", "--dry-run"), Message: "changes, nothing written", Check: checkDetectDry})
	rc.Run(t, rc.Spec{Name: "detect --dry-run without --add", Code: 1, Values: devValues, Change: pnpmFiles,
		Call: engineCall("detect", "--dry-run"), Message: "pnpm is found, but it is not selected", Check: checkDetectDry})
	rc.Run(t, rc.Spec{Name: "detect --add without --yes and without a terminal", Code: 2, Values: devValues, Change: pnpmFiles,
		Call: engineCall("detect", "--add"), Message: "changes need --yes", Check: checkDetectKept})
	rc.Run(t, rc.Spec{Name: "detect: each detected tool is selected", Values: devValues + "\n[tools.pnpm]", Change: pnpmFiles,
		Call: detectNo})
	rc.Run(t, rc.Spec{Name: "detect: a selected tool that finds nothing stays", Values: devValues, Call: detectNo})
	rc.Run(t, rc.Spec{Name: "detect: a mismatch for a selected tool", Code: 2, Values: devValues + "\n[tools.pnpm]", Change: bothFiles,
		Call: detectNo, Message: "pnpm is selected, but its detect script gives mismatch: aube-workspace.yaml exists"})
	rc.Run(t, rc.Spec{Name: "detect: a mismatch for a tool that is not selected", Values: devValues + "\n[tools.aube]", Change: bothFiles,
		Call: detectNo})
	rc.Run(t, rc.Spec{Name: "detect: a tool with the evidence of a selected tool", Values: devValues + "\n[tools.java]",
		Change: kotlinJavaFiles, Call: detectNo, Check: func(c *rc.Case) {
			c.CheckThat("detect: kotlin matches", c.LogHas("not offered"))
		}})
	// detect_flag: the sync stops the case on an error, as `synced` did.
	rc.Run(t, rc.Spec{Name: "detect --no: an unknown flag", Code: 2, Values: devValues,
		Call: engineCall("detect", "--no"), Message: "detect has no flag --no"})
	rc.Run(t, rc.Spec{Name: "detect --yes without --add", Code: 2, Values: devValues,
		Call: engineCall("detect", "--yes"), Message: "detect --yes needs --add - add --add"})
	rc.Run(t, rc.Spec{Name: "detect --answer without --add", Code: 2, Values: devValues,
		Call: engineCall("detect", "--answer", "go.flavor=x"), Message: "detect --answer needs --add - add --add"})
}

// detectCase: a consumer with the evidence of <tool>, and the match line.
func detectCase(t *testing.T, tool string, code int, files ...string) {
	re := regexp.MustCompile(`(` + tool + ` +\[OK\] found|\[NEW\] ` + tool + ` +offered)`)
	rc.Run(t, rc.Spec{Name: "detect script of " + tool, Code: code, Values: devValues, Change: writeFiles(files...),
		Call: detectNo, Check: func(c *rc.Case) {
			c.CheckThat("detect script of "+tool+": found", re.MatchString(c.LogText()))
		}})
}

const melange = "melange.yaml=package:\n  name: x\nenvironment:\n  contents: {}\npipeline: []"

func TestDetectScripts(t *testing.T) {
	detectCase(t, "node", 0, "package.json={}")
	detectCase(t, "pnpm", 1, "package.json={}", "pnpm-workspace.yaml=packages: []")
	detectCase(t, "aube", 1, "package.json={}", "aube-workspace.yaml=packages: []")
	detectCase(t, "python", 0, "pyproject.toml=[project]")
	detectCase(t, "go", 1, "go.mod=module example.com/x")
	detectCase(t, "rust", 1, "Cargo.toml=[package]")
	detectCase(t, "flutter", 1, "pubspec.yaml=name: x\ndependencies:\n  flutter:\n    sdk: flutter")
	detectCase(t, "swift", 1, "Package.swift=// swift-tools-version:5.9")
	detectCase(t, "swift", 1, "App.xcodeproj/project.pbxproj={}")
	detectCase(t, "kotlin", 1, `build.gradle.kts=plugins { kotlin("jvm") }`)
	detectCase(t, "java", 1, `build.gradle=apply plugin: "java"`)
	detectCase(t, "android", 1, `app/build.gradle.kts=plugins { id("com.android.application") }`)
	detectCase(t, "docker", 1, "Dockerfile=FROM scratch")
	detectCase(t, "cloudflare", 1, `wrangler.toml=name = "x"`)
	detectCase(t, "cloudflare", 1, "cloudflare.config.ts=export default {}")
	detectCase(t, "firebase", 1, "firebase.json={}")
	detectCase(t, "pulumi", 1, "Pulumi.yaml=name: x")
	detectCase(t, "fnox", 1, ".config/fnox.toml=[secrets]")
	detectCase(t, "github", 1, ".github/CODEOWNERS=* @x")
	detectCase(t, "gitlab", 1, ".gitlab-ci.yml=stages: []")
	detectCase(t, "doppler", 1, "doppler.yaml=setup: []")
	detectCase(t, "gcloud", 1, ".gcloudignore=.git")
	detectCase(t, "gcloud", 1, "cloudbuild.yaml=steps: []")
	detectCase(t, "claude", 1, "CLAUDE.md=# x")
	detectCase(t, "claude", 1, ".claude/settings.json={}")
	detectCase(t, "apko", 1, "image/apko.yaml=contents:\n  packages: []\nentrypoint:\n  command: /bin/sh")
	detectCase(t, "melange", 1, melange)

	noApko := regexp.MustCompile(`(apko +\[OK\] found|\[NEW\] apko +offered)`)
	rc.Run(t, rc.Spec{Name: "detect script of apko: a melange config", Code: 1, Values: devValues, Change: writeFiles(melange),
		Call: detectNo, Check: func(c *rc.Case) {
			c.CheckThat("detect: apko does not match a melange config", !noApko.MatchString(c.LogText()))
		}})
	rc.Run(t, rc.Spec{Name: "detect script of flutter: Dart only", Values: devValues, Change: writeFiles("pubspec.yaml=name: x"),
		Call: detectNo, Check: func(c *rc.Case) {
			c.CheckThat("detect: flutter does not match Dart only", c.LogLacks("flutter  offered"))
		}})
}

// projectsJQ tells whether the value at <path> (keys below the root) of the
// JSON envelope in the log is equal to the JSON <want> (projects_jq).
func projectsJQ(c *rc.Case, want string, path ...string) bool {
	var got any
	if err := json.Unmarshal([]byte(c.LogText()), &got); err != nil {
		return false
	}
	for _, k := range path {
		m, ok := got.(map[string]any)
		if !ok {
			return false
		}
		got = m[k]
	}
	var w any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		c.T.Fatal(err)
	}
	return reflect.DeepEqual(got, w)
}

// detectJSON: sync, then `bootstrap detect --json`, with only its stdout in
// the log (2> /dev/null).
func detectJSON(c *rc.Case) int {
	if code := c.Synced(); code != 0 {
		return code
	}
	cmd := exec.Command(harness.Bin, "detect", "--json")
	cmd.Dir = harness.Root
	cmd.Env = c.Env
	out, err := cmd.Output()
	harness.AppendFile(c.T, c.Log, string(out))
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		return 127
	}
	return 0
}

// checkLogLacks is check_log_lacks: the check name is "<name>: no <text>".
func checkLogLacks(c *rc.Case, name, text string) {
	if c.LogHas(text) {
		c.Fail(name + ": the output has: " + text)
	} else {
		c.Pass(name + ": no " + text)
	}
}

// The K1 shape: a pnpm workspace with apps/*, and a Go module in
// services/api. apps/docs holds no package.json, so it is not a project.
var k1Files = writeFiles("package.json={}", "pnpm-workspace.yaml=packages:\n  - apps/*", "apps/web/package.json={}",
	"apps/docs/README.md=# docs", "services/api/go.mod=module example.com/api")

func TestProjects(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "projects: detect --json of a pnpm and Go monorepo", Code: 1, Values: devValues, Change: k1Files,
		Call: detectJSON, Message: `"ok":false,"code":1`, Check: func(c *rc.Case) {
			c.CheckThat("projects, a pnpm and Go monorepo: the projects",
				projectsJQ(c, `{"test":{"folder":"."},"api":{"folder":"services/api"}}`, "data", "projects"))
			c.CheckThat("projects, a pnpm and Go monorepo: the links",
				projectsJQ(c, `{"go":["api"],"node":["test"],"pnpm":["test"]}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "projects: detect --add --yes of a pnpm and Go monorepo, then check", Values: devValues, Change: k1Files,
		Call: func(c *rc.Case) int {
			if code := c.Synced(); code != 0 {
				return code
			}
			add := &harness.Cmd{Env: c.Env, Args: []string{harness.Bin, "detect", "--add", "--yes"}}
			if code, _ := add.Run(); code != 0 {
				return code
			}
			c.CommitConsumer()
			return c.Engine("check")
		}, Message: ".config/bootstrap is valid", Check: func(c *rc.Case) {
			c.CheckThat("projects, detect --add: the tables in repo.toml",
				c.TomlQ(`.projects.test.folder == "." and .projects.api.folder == "services/api" and (.projects | length) == 2`,
					c.RepoValues))
			c.CheckThat("projects, detect --add: the projects of each tool", c.TomlQ(`(.tools.go.projects | join(",")) == "api" and
    (.tools.node.projects | join(",")) == "test" and (.tools.pnpm.projects | join(",")) == "test"`, ""))
			checkLogLacks(c, "projects, detect --add: check gives no link warning", "gives no match")
			checkLogLacks(c, "projects, detect --add: check gives no uncovered warning", "covers it")
		}})
	rc.Run(t, rc.Spec{Name: "projects: detect --json of a repo with one package", Values: devValues, Change: writeFiles("package.json={}"),
		Call: detectJSON, Message: `"ok":true,"code":0`, Check: func(c *rc.Case) {
			c.CheckThat("projects, one package: the root is the project repo_name",
				projectsJQ(c, `{"test":{"folder":"."}}`, "data", "projects"))
			c.CheckThat("projects, one package: the link of node", projectsJQ(c, `{"node":["test"]}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "projects: detect with no flag only lists the projects", Values: devValues, Change: writeFiles("package.json={}"),
		Call: detectNo, Message: "run bootstrap detect --add to write the projects", Check: func(c *rc.Case) {
			c.CheckThat("projects, detect with no flag: repo.toml stays", notGrep(c.RepoValues, "projects"))
		}})
	rc.Run(t, rc.Spec{Name: "projects: two folders with the same basename", Code: 1, Values: devValues,
		Change: writeFiles("a/api/go.mod=module example.com/a", "b/api/go.mod=module example.com/b"),
		Call:   detectJSON, Check: func(c *rc.Case) {
			c.CheckThat("projects, two folders named api: the path form of each name",
				projectsJQ(c, `{"a-api":{"folder":"a/api"},"b-api":{"folder":"b/api"}}`, "data", "projects"))
		}})
	rc.Run(t, rc.Spec{Name: "projects: a gitignored folder is not a project", Code: 1, Values: devValues,
		Change: writeFiles("svc/go.mod=module example.com/svc", "ignored/go.mod=module example.com/ignored", ".gitignore=/ignored/"),
		Call:   detectJSON, Check: func(c *rc.Case) {
			c.CheckThat("projects, a gitignored folder: it is skipped", projectsJQ(c, `{"svc":{"folder":"svc"}}`, "data", "projects"))
		}})
	rc.Run(t, rc.Spec{Name: "projects: check of a project whose folder is gone", Code: 2, Values: devValues + `
[projects.api]
folder = "services/api"

[tools.go]
projects = [ "api" ]`, Call: engineCall("check"), Message: "[projects.api].folder = services/api in ",
		Check: func(c *rc.Case) { checkLogLacks(c, "projects, a deleted folder: no link warning", "gives no match") }})
	rc.Run(t, rc.Spec{Name: "projects: config unset of a project that a tool lists", Code: 2, Values: devValues + `
[projects.web]
folder = "apps/web"

[tools.node]
projects = [ "web" ]`, Call: func(c *rc.Case) int {
		harness.WriteFile(c.T, filepath.Join(c.Dir, "repo.before"), harness.ReadFile(c.RepoValues))
		return c.Engine("config", "unset", "repo.projects.web")
	}, Message: "the project web is in the projects of the tools node, so config unset cannot remove [projects.web]",
		Check: func(c *rc.Case) {
			before, err := os.ReadFile(filepath.Join(c.Dir, "repo.before"))
			after, err2 := os.ReadFile(c.RepoValues)
			c.CheckThat("a refused set: repo.toml stays", err == nil && err2 == nil && string(before) == string(after))
		}})
	rc.Run(t, rc.Spec{Name: "projects: the root beside other projects", Code: 1, Values: devValues,
		Change: writeFiles(`package.json={"main":"index.js"}`, "api/go.mod=module example.com/api"),
		Call:   detectJSON, Check: func(c *rc.Case) {
			c.CheckThat("projects, the root beside api: the projects",
				projectsJQ(c, `{"test":{"folder":"."},"api":{"folder":"api"}}`, "data", "projects"))
			c.CheckThat("projects, the root beside api: the links", projectsJQ(c, `{"go":["api"],"node":["test"]}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "projects: a project inside a project of another tool", Code: 1, Values: devValues,
		Change: writeFiles("api/go.mod=module example.com/api", `api/web/package.json={"main":"index.js"}`),
		Call:   detectJSON, Check: func(c *rc.Case) {
			c.CheckThat("projects, api/web inside api: the projects",
				projectsJQ(c, `{"api":{"folder":"api"},"web":{"folder":"api/web"}}`, "data", "projects"))
			c.CheckThat("projects, api/web inside api: the links", projectsJQ(c, `{"go":["api"],"node":["web"]}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "projects: a folder below testdata or fixtures is not a project", Code: 1, Values: devValues,
		Change: writeFiles("svc/go.mod=module example.com/svc", "testdata/a/go.mod=module example.com/a",
			"fixtures/b/go.mod=module example.com/b", "x/__fixtures__/go.mod=module example.com/c"),
		Call: detectJSON, Check: func(c *rc.Case) {
			c.CheckThat("projects, testdata and fixtures: only svc", projectsJQ(c, `{"svc":{"folder":"svc"}}`, "data", "projects"))
		}})
	rc.Run(t, rc.Spec{Name: "projects: a folder 5 levels down is not a project", Code: 1, Values: devValues,
		Change: writeFiles("svc/go.mod=module example.com/svc", "a/b/c/d/deep/go.mod=module example.com/deep",
			"a/b/c/four/go.mod=module example.com/four"),
		Call: detectJSON, Check: func(c *rc.Case) {
			c.CheckThat("projects, 5 levels down: svc and the folder 4 levels down",
				projectsJQ(c, `{"svc":{"folder":"svc"},"four":{"folder":"a/b/c/four"}}`, "data", "projects"))
		}})
	rc.Run(t, rc.Spec{Call: engineCall("check"), Name: "projects: check of a project folder that no project covers", Values: devValues + `
[projects.api]
folder = "api"

[tools.go]
projects = [ "api" ]`, Change: writeFiles("api/go.mod=module example.com/api", "other/go.mod=module example.com/other"),
		Message: "the detect script of go reports the project folder other, but no project of [tools.go].projects in ",
		Check: func(c *rc.Case) {
			c.CheckThat("projects, an uncovered folder: the fix", c.LogHas("covers it - run bootstrap detect --add"))
			checkLogLacks(c, "projects, an uncovered folder: no warning for api", "project folder api,")
			checkLogLacks(c, "projects, an uncovered folder: no link warning", "gives no match")
		}})
	rc.Run(t, rc.Spec{Call: engineCall("check"), Name: "projects: check of a tool with no projects list", Values: devValues + "\n[tools.go]",
		Change: writeFiles("api/go.mod=module example.com/api", "other/go.mod=module example.com/other"),
		Check: func(c *rc.Case) {
			checkLogLacks(c, "projects, no projects list: no uncovered warning", "covers it")
		}})
	rc.Run(t, rc.Spec{Name: "projects: a detect script that prints none with a project", Code: 2, Values: devValues,
		Change: func(c *rc.Case) {
			p := c.ClonePath("repo/tools/go/scripts/detect")
			harness.WriteFile(c.T, p, "#!/usr/bin/env bash\ncat > /dev/null\n"+
				`printf '%s\n' '{"result":"none","evidence":[],"projects":["."],"message":""}'`)
			if err := os.Chmod(p, 0o755); err != nil {
				c.T.Fatal(err)
			}
		}, Call: detectNo, Message: "printed the result none with the projects . - a script that reports a project gives match or mismatch"})
	// The root name: WriteValues gives each case repo_name = "test", and the
	// consumer folder is named consumer, so these two cases test the
	// repo_name branch. repo_name is a required key, so the basename branch
	// has no e2e case.
	rc.Run(t, rc.Spec{Name: "projects: the root name in use", Values: devValues + `
[projects.test]
folder = "api"

[tools.go]
projects = [ "test" ]`, Change: writeFiles(`package.json={"main":"index.js"}`, "api/go.mod=module example.com/api"),
		Call: detectJSON, Check: func(c *rc.Case) {
			c.CheckThat("projects, the root name in use: repo_name is test, not the basename of the root",
				c.TomlQ(`.repo_name == "test"`, c.RepoValues) && filepath.Base(c.Consumer) != "test")
			c.CheckThat("projects, the root name in use: the root is root",
				projectsJQ(c, `{"root":{"folder":"."}}`, "data", "projects"))
			c.CheckThat("projects, the root name in use: the link of node", projectsJQ(c, `{"node":["root"]}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "projects: the root name and root in use", Values: devValues + `
[projects.test]
folder = "api"

[projects.root]
folder = "svc"

[tools.go]
projects = [ "test", "root" ]`, Change: writeFiles(`package.json={"main":"index.js"}`, "api/go.mod=module example.com/api",
		"svc/go.mod=module example.com/svc"),
		Call: detectJSON, Message: "the root is not proposed as a project: the names test and root are the names of other projects" +
			" - run bootstrap config set repo.projects.<name>.folder . with a free name",
		Check: func(c *rc.Case) {
			c.CheckThat("projects, the root name and root in use: no project", projectsJQ(c, `{}`, "data", "projects"))
		}})
	rc.Run(t, rc.Spec{Call: engineCall("check"), Name: "projects: check of a declared Gradle module whose build root the script finds", Values: devValues + `
[projects.app]
folder = "app"

[tools.kotlin]
projects = [ "app" ]`, Change: writeFiles(`settings.gradle.kts=include(":app")`, `app/build.gradle.kts=plugins { kotlin("jvm") }`),
		Check: func(c *rc.Case) {
			checkLogLacks(c, "projects, a declared Gradle module: no link warning", "gives no match")
			checkLogLacks(c, "projects, a declared Gradle module: no uncovered warning", "covers it")
		}})
	rc.Run(t, rc.Spec{Call: engineCall("check"), Name: "projects: check of a node member of a pnpm workspace whose root is a declared node project",
		Values: devValues + `
[projects.test]
folder = "."

[tools.node]
projects = [ "test" ]

[tools.pnpm]
projects = [ "test" ]`, Change: writeFiles("package.json={}", "pnpm-workspace.yaml=packages:\n  - apps/*", "apps/web/package.json={}"),
		Check: func(c *rc.Case) {
			checkLogLacks(c, "projects, a node member: no link warning", "gives no match")
			checkLogLacks(c, "projects, a node member: no uncovered warning", "covers it")
		}})
}

// scriptAlone runs the detect script of <tool> of the clone by itself in the
// folder <folder> of the consumer, with a stdin without folders, as an older
// engine runs it (D7), and appends its output to the log.
func scriptAlone(tool, folder string) func(c *rc.Case) int {
	return func(c *rc.Case) int {
		cmd := &harness.Cmd{Dir: c.Path(folder), Env: c.Env, Stdin: `{"tool":"` + tool + `","values":{}}`,
			Args: []string{c.ClonePath("repo/tools/" + tool + "/scripts/detect")}}
		code, out := cmd.Run()
		harness.AppendFile(c.T, c.Log, out)
		return code
	}
}

func TestDetectOldEngine(t *testing.T) {
	for _, s := range []struct{ tool, file, want string }{
		{"node", `sub/package.json={"main":"index.js"}`,
			`{"result":"match","evidence":["package.json"],"projects":["."],"message":"package.json exists"}`},
		{"go", "sub/go.mod=module example.com/sub",
			`{"result":"match","evidence":["go.mod"],"projects":["."],"message":"go.mod exists"}`},
		{"node", "sub/README.md=# x", `{"result":"none","evidence":[],"projects":[],"message":"no package.json"}`},
		{"go", "sub/README.md=# x", `{"result":"none","evidence":[],"projects":[],"message":"no go.mod"}`},
	} {
		rc.Run(t, rc.Spec{Name: "old engine: the detect script of " + s.tool + " in a subfolder, " + s.file, Values: devValues,
			Change: writeFiles(s.file, "package.json={}", "go.mod=module example.com/root"), Call: scriptAlone(s.tool, "sub"),
			Check: func(c *rc.Case) {
				c.CheckThat("old engine, "+s.tool+": the result of the subfolder", projectsJQ(c, s.want))
			}})
	}
}
