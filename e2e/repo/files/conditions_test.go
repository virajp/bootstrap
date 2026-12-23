package files

import (
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

const (
	nodeValues = `environments = [ "dev" ]
[tools.pnpm]`
	aubeValues = `environments = [ "dev" ]
[tools.aube]`
	nodeOwnSeed = "# my own settings"
)

func nodePackage(c *rc.Case)    { consumerFile(c, "package.json") }
func nodeSeedExists(c *rc.Case) { consumerFile(c, "pnpm-workspace.yaml", nodeOwnSeed) }

func checkSeedKept(c *rc.Case) {
	c.CheckThat("a seed that exists: kept seed", c.LogHas("kept seed  "+c.Path("pnpm-workspace.yaml")))
	c.CheckThat("a seed that exists: no skip seed", c.LogLacks("skip seed  "+c.Path("pnpm-workspace.yaml")))
	checkExact(c, "a seed that exists: not changed", c.Path("pnpm-workspace.yaml"), nodeOwnSeed+"\n")
}

// A seed: the pnpm-workspace.yaml of the pnpm tool, with requires =
// package.json.
func TestSeeds(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "a seed, its requires absent", Values: nodeValues,
		Check: func(c *rc.Case) {
			p := c.Path("pnpm-workspace.yaml")
			c.CheckThat("a seed, its requires absent: skip seed", c.LogHas("skip seed  "+p+" (no package.json)"))
			c.CheckThat("a seed, its requires absent: not written", c.LogLacks("would update "+p))
		}})
	rc.Run(t, rc.Spec{Name: "a seed that exists, its requires absent", Values: nodeValues,
		Change: nodeSeedExists, Check: checkSeedKept})
	rc.Run(t, rc.Spec{Name: "a seed that exists, its requires present", Values: nodeValues,
		Change: func(c *rc.Case) {
			nodePackage(c)
			nodeSeedExists(c)
		}, Check: checkSeedKept})
	rc.Run(t, rc.Spec{Name: "a seed, its requires present", Values: nodeValues, Args: realRun,
		Change: nodePackage,
		Check: func(c *rc.Case) {
			c.CheckThat("a seed, its requires present: written", notEmpty(c.Path("pnpm-workspace.yaml")))
		}})
	rc.Run(t, rc.Spec{Name: "the aube seed, its requires present", Values: aubeValues, Args: realRun,
		Change: nodePackage,
		Check: func(c *rc.Case) {
			c.CheckThat("the aube seed: written", notEmpty(c.Path("aube-workspace.yaml")))
			c.CheckThat("the aube seed: no pnpm seed", !exists(c.Path("pnpm-workspace.yaml")))
		}})
	// The python tool: the seed .config/pyrefly.toml with a pyproject.toml,
	// the gate passes it with -c, and VS Code gets its path in the shared
	// settings.json of the vscode tool.
	rc.Run(t, rc.Spec{Name: "the pyrefly seed, its requires_found present", Values: pythonValues + "\n[tools.vscode]",
		Args: realRun, Change: func(c *rc.Case) { consumerFile(c, "pyproject.toml") },
		Check: func(c *rc.Case) {
			c.CheckThat("the pyrefly seed: written", rc.FileHas(c.Path(".config/pyrefly.toml"), `preset = "strict"`))
			c.CheckThat("the pyrefly seed: the gate passes it", rc.FileHas(c.Path(gate), `".config", "pyrefly.toml"`))
			c.CheckThat("the pyrefly seed: the VS Code key",
				rc.FileHas(c.Path(".vscode/settings.json"), `"python.pyrefly.configPath": ".config/pyrefly.toml"`))
		}})
	rc.Run(t, rc.Spec{Name: "a seed, its requires_found absent", Values: fixtureValues,
		Change: func(c *rc.Case) {
			fixtureTxt(c)
			fixtureToml(c, `[files."a.txt"]`, `mode = "seed"`, `requires_found = [ "marker.toml" ]`)
		},
		Check: func(c *rc.Case) {
			c.CheckThat("a seed, its requires_found absent: skip seed", c.LogHas("skip seed  "+c.Path("a.txt")+" (no marker.toml)"))
		}})
}

// excludeIs: the top-level exclude of the pre-commit config is <value>.
func excludeIs(c *rc.Case, value string) bool {
	cmd := &harness.Cmd{Env: c.Env, Args: []string{"yq", ".exclude", c.Path(".config/pre-commit-config.yaml")}}
	code, out := cmd.Run()
	return code == 0 && strings.TrimSuffix(out, "\n") == value
}

// The top-level exclude of the pre-commit config: the default, then a
// contribution of a selected tool, then the values file.
func TestPrecommitExclude(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "pre-commit exclude, no values", Values: devValues, Args: realRun,
		Check: func(c *rc.Case) {
			c.CheckThat("exclude, only the default", excludeIs(c, `(^|/)\.config/mise/locks/`))
		}})
	rc.Run(t, rc.Spec{Name: "pre-commit exclude, default, contribution and values", Args: realRun,
		Values: `environments = [ "dev" ]
[tools.pre-commit]
exclude = [ '(^|/)vendor/', '\.snap$' ]`,
		Change: func(c *rc.Case) {
			harness.AppendFile(c.T, c.ClonePath("repo/tools/dprint/tools.toml"),
				harness.Lines("[contributes.pre-commit]", "exclude = [ '(^|/)contributed/' ]"))
		},
		Check: func(c *rc.Case) {
			c.CheckThat("exclude, all sources merged in order",
				excludeIs(c, `(^|/)\.config/mise/locks/|(^|/)contributed/|(^|/)vendor/|\.snap$`))
		}})
	rc.Run(t, rc.Spec{Name: "pre-commit exclude, a string and not a list", Code: 2, Values: `environments = [ "dev" ]
[tools.pre-commit]
exclude = "vendor"`, Message: "sets exclude to a string, but it is a list"})
}

// genFound: a generated target with requires_found.
func genFound(c *rc.Case) {
	fixtureTxt(c)
	fixtureToml(c, `[files."a.txt"]`, `requires_found = [ "marker.toml" ]`)
}

func genFound5(c *rc.Case) {
	genFound(c)
	markerAt(c, "a/b/c/d/e")
}

func genFound5Synced(c *rc.Case) {
	genFound5(c)
	copySynced(c)
	manifestFile(c, "fixture"+tab+"a.txt")
}

// A generated target with requires_found: found 3 folders down, not found 5
// folders down.
func TestRequiresFoundDepth(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "a generated target, requires_found 3 folders down", Values: fixtureValues, Args: realRun,
		Change: func(c *rc.Case) {
			genFound(c)
			markerAt(c, "a/b/c")
		},
		Check: func(c *rc.Case) {
			c.CheckThat("requires_found 3 folders down: written", hasLine(c.Path("a.txt"), "a"))
			c.CheckThat("requires_found 3 folders down: no skip", c.LogLacks("(no marker.toml)"))
		}})
	rc.Run(t, rc.Spec{Name: "a generated target, requires_found 5 folders down", Values: fixtureValues,
		Change: genFound5,
		Check: func(c *rc.Case) {
			c.CheckThat("requires_found 5 folders down: skip file", c.LogHas("skip file  "+c.Path("a.txt")+" (no marker.toml)"))
			c.CheckThat("requires_found 5 folders down: not written", c.LogLacks("would update "+c.Path("a.txt")))
		}})
	rc.Run(t, rc.Spec{Name: "a generated target, requires_found 5 folders down, a synced copy", Values: fixtureValues,
		Change: genFound5Synced,
		Check: func(c *rc.Case) {
			c.CheckThat("requires_found 5 folders down, a synced copy: would remove", c.LogHas("would remove "+c.Path("a.txt")))
			c.CheckThat("requires_found 5 folders down, a synced copy: the dry run keeps it", isFile(c.Path("a.txt")))
		}})
	rc.Run(t, rc.Spec{Name: "a generated target, requires_found 5 folders down, a synced copy, a real run", Values: fixtureValues,
		Args: realRun, Change: genFound5Synced,
		Check: func(c *rc.Case) {
			c.CheckThat("requires_found 5 folders down, a synced copy: removed", c.LogHas("removed    "+c.Path("a.txt")))
			c.CheckThat("requires_found 5 folders down, a synced copy: gone", rc.NoFile(c.Path("a.txt")))
		}})
	rc.Run(t, rc.Spec{Name: "a generated target, requires_found 5 folders down, a copy of the repo", Values: fixtureValues,
		Args: realRun,
		Change: func(c *rc.Case) {
			genFound5(c)
			copyMine(c)
			manifestFile(c, "fixture"+tab+"a.txt")
		},
		Check: func(c *rc.Case) {
			c.CheckThat("requires_found 5 folders down, a copy of the repo: skip file", c.LogHas("skip file  "+c.Path("a.txt")+" (no marker.toml)"))
			checkExact(c, "requires_found 5 folders down, a copy of the repo: stays", c.Path("a.txt"), copyOwn+"\n")
		}})
}

// bothLists: a target with requires and requires_found.
func bothLists(c *rc.Case) {
	fixtureTxt(c)
	fixtureToml(c, `[files."a.txt"]`, `requires = [ "need.txt" ]`, `requires_found = [ "marker.toml" ]`)
}

func bothNeed(c *rc.Case) {
	bothLists(c)
	consumerFile(c, "need.txt")
}

func bothMarker(c *rc.Case) {
	bothLists(c)
	markerAt(c, ".")
}

// A target with requires and requires_found: it needs every entry of both,
// and the message names the first entry that is not there.
func TestRequiresBoth(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "requires present, requires_found absent", Values: fixtureValues, Change: bothNeed,
		Check: func(c *rc.Case) {
			c.CheckThat("requires present, requires_found absent", c.LogHas("skip file  "+c.Path("a.txt")+" (no marker.toml)"))
			c.CheckThat("requires present, requires_found absent: not written", c.LogLacks("would update "+c.Path("a.txt")))
		}})
	rc.Run(t, rc.Spec{Name: "requires absent, requires_found present", Values: fixtureValues, Change: bothMarker,
		Check: func(c *rc.Case) {
			c.CheckThat("requires absent, requires_found present", c.LogHas("skip file  "+c.Path("a.txt")+" (no need.txt)"))
			c.CheckThat("requires absent, requires_found present: not written", c.LogLacks("would update "+c.Path("a.txt")))
		}})
	rc.Run(t, rc.Spec{Name: "requires and requires_found absent", Values: fixtureValues, Change: bothLists,
		Check: func(c *rc.Case) {
			c.CheckThat("both absent: the requires entry", c.LogHas("skip file  "+c.Path("a.txt")+" (no need.txt)"))
			c.CheckThat("both absent: not the requires_found entry", c.LogLacks("(no marker.toml)"))
		}})
	rc.Run(t, rc.Spec{Name: "requires and requires_found present", Values: fixtureValues, Args: realRun,
		Change: func(c *rc.Case) {
			bothNeed(c)
			markerAt(c, ".")
		},
		Check: func(c *rc.Case) { c.CheckThat("both present: written", hasLine(c.Path("a.txt"), "a")) }})
	rc.Run(t, rc.Spec{Name: "requires, the file only in a folder", Values: fixtureValues,
		Change: func(c *rc.Case) {
			bothMarker(c)
			consumerFile(c, "a/need.txt")
		},
		Check: func(c *rc.Case) {
			c.CheckThat("requires is an exact path", c.LogHas("skip file  "+c.Path("a.txt")+" (no need.txt)"))
		}})
}

const listValues = `environments = [ "dev" ]
[projects.api]
folder = "apps/api"
[projects.web]
folder = "apps/web"
[tools.fixture]
items = [ "one" ]
run = [ "web" ]`

// listWhen: the tool fixture with a skill that needs an item of a list, and
// a task for each project that a list names.
func listWhen(c *rc.Case) {
	fixtureTool(c)
	fixtureToml(c, `[defaults]`, `items = []`, `on = true`, `run = []`,
		`[choices]`, `items = [ "one", "two" ]`,
		`[files.".claude/skills/one/SKILL.md"]`, `source = "one.md"`, `when = [ "fixture.on", "fixture.items:one" ]`,
		`[tasks."p/{project}/x.py"]`, `each = "projects.{project}"`, `mode = "template"`, `source = "x.py.tmpl"`,
		`when = [ "fixture.run:{project}" ]`)
	fixtureFile(c, "files/one.md", "<!-- Synced from bootstrap: repo/tools/fixture/files/one.md. Do not edit this file.",
		"The next sync writes it again, and each change in this file is lost. -->", "one")
	fixtureFile(c, "tasks/x.py.tmpl", append(append([]string{"#!/usr/bin/env python3"}, fixtureHeader("tasks/x.py.tmpl", "#")...),
		`print("<% .each.project %> <% .each.value.folder %>")`)...)
}

// The list form of when: a test of an item of a list, also with the {name} of
// each. An item that leaves its list removes the file.
func TestWhenList(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "when, an item of a list", Values: listValues, Args: realRun, Change: listWhen,
		Check: func(c *rc.Case) {
			skill, web, api := c.Path(".claude/skills/one/SKILL.md"), c.Path(".config/mise/tasks/p/web/x.py"), c.Path(".config/mise/tasks/p/api/x.py")
			c.CheckThat("when, an item: the skill is written", isFile(skill))
			c.CheckThat("when, an item: the task of a listed project is written", rc.FileHas(web, `print("web apps/web")`))
			c.CheckThat("when, an item: no task of the other project", !exists(api))
			values := harness.ReadFile(c.ToolsValues)
			values = strings.Replace(values, `items = [ "one" ]`, `items = [ "two" ]`, 1)
			values = strings.Replace(values, `run = [ "web" ]`, `run = [ "api" ]`, 1)
			harness.WriteFile(c.T, c.ToolsValues, values)
			c.CheckThat("when, an item leaves the list: exit 0", rerun(c) == 0)
			c.CheckThat("when, an item leaves the list: the skill is removed", !exists(skill))
			c.CheckThat("when, an item leaves the list: the task is removed", !exists(web))
			c.CheckThat("when, an item comes into the list: the task is written", rc.FileHas(api, `print("api apps/api")`))
		}})
	rc.Run(t, rc.Spec{Name: "when, a test of an item in the string form", Code: 2, Values: noToolValues,
		Change: func(c *rc.Case) {
			fixtureTool(c)
			fixtureToml(c, `[files."a.txt"]`, `source = "a.txt"`, `when = "fixture.items:one"`)
			fixtureFile(c, "files/a.txt", "a")
		}, Message: `repo/tools/fixture/tools.toml: [files."a.txt"]: a test of a list item needs the list form of when`})
	rc.Run(t, rc.Spec{Name: "[choices] of a list, a wrong item", Code: 2, Values: strings.Replace(listValues, `"one"`, `"one", "nope"`, 1),
		Change: listWhen, Message: `sets items to a list with "nope", not one of its choices - the choices are "one" and "two"`})
	rc.Run(t, rc.Spec{Name: "[choices] of a list, a string", Code: 2, Values: strings.Replace(listValues, `[ "one" ]`, `"one"`, 1),
		Change: listWhen, Message: `sets items to a string, but it is a list in [defaults] of the tool - write a list there`})
}
