package files

import (
	"regexp"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

const oldFormat = "is the old format - write each member as <tool> = {}"

// packsLines gives a change: these lines after an empty line at the end of
// the packs of the scratch clone.
func packsLines(lines ...string) func(c *rc.Case) {
	return func(c *rc.Case) {
		harness.AppendFile(c.T, c.ClonePath("repo/packs.toml"), harness.Lines(append([]string{""}, lines...)...))
	}
}

var (
	packsExtra   = packsLines("[pack.extra]", "java = {}", "pulumi = {}")
	packsFlutter = packsLines("[pack.mobile]", "flutter = {}", "android = {}", "go = {}")
)

func packsOuter(c *rc.Case) {
	packsExtra(c)
	packsLines("[pack.outer]", "go = {}", `"pack:extra" = {}`)(c)
}

// packsValues gives a change: the pack vals with labels, which gives the
// skills <items> and the kind "k" to the tool fixture.
func packsValues(items string) func(c *rc.Case) {
	return func(c *rc.Case) {
		fixtureTool(c)
		fixtureToml(c, "[defaults]", `kind = ""`, "skills = []", "", "[choices]", `skills = [ "one", "two", "three" ]`)
		packsLines("[pack.vals]", `labels = { x = "a", y = [ "b" ] }`, "fixture = { kind = \"k\", skills = [ "+items+" ] }")(c)
	}
}

// addProject adds the project of the root, which records each pack, to
// repo.toml.
func addProject(c *rc.Case) {
	harness.AppendFile(c.T, c.RepoValues, harness.Lines("", "[projects.root]", `folder = "."`))
}

// addPack adds a project, syncs and commits the consumer, then runs
// `bootstrap add pack --yes --project root <args>`.
func addPack(args ...string) func(c *rc.Case) int {
	return func(c *rc.Case) int {
		addProject(c)
		if code := c.Synced(); code != 0 {
			return code
		}
		return c.Engine(append([]string{"add", "pack", "--yes", "--project", "root"}, args...)...)
	}
}

func hasTool(c *rc.Case, tool string) bool { return c.TomlQ(`.tools | has("`+tool+`")`, "") }

func checkAddPackKept(c *rc.Case) {
	c.CheckThat("add pack: the values file stays", notGrep("pulumi", c.ToolsValues))
}

// The packs model: each member of a pack is a default, and a pack is a
// shortcut of add (D2, D4). The sync examines each pack of the file.
func TestPackRules(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "[pack.*], the old depends", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.odd]", `depends = [ "p:security" ]`), Message: "repo/packs.toml: [pack.odd] depends " + oldFormat})
	rc.Run(t, rc.Spec{Name: "[pack.*], the old required", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.odd]", `required = [ "_security_base" ]`), Message: "repo/packs.toml: [pack.odd] required " + oldFormat})
	rc.Run(t, rc.Spec{Name: "[pack.*], the old tools", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.odd]", `tools = [ "node" ]`), Message: "repo/packs.toml: [pack.odd] tools " + oldFormat})
	rc.Run(t, rc.Spec{Name: "[pack.*], the old default list", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.odd]", `default = [ "node" ]`), Message: "repo/packs.toml: [pack.odd] default " + oldFormat})
	rc.Run(t, rc.Spec{Name: "[pack.*], a key with the old prefix p:", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.odd]", `"p:x" = {}`), Message: `repo/packs.toml: [pack.odd] "p:x" is the old form - write "pack:x" = {}`})
	rc.Run(t, rc.Spec{Name: "[pack.*], a value key that the tool does not have", Code: 2, Values: noToolValues,
		Change:  packsLines("[pack.odd]", `node = { version = "1" }`),
		Message: "repo/packs.toml: [pack.odd] node: version is not a value key of the tool node - its value keys are its questions and defaults"})
	rc.Run(t, rc.Spec{Name: "[pack.*], the key env of a member", Code: 2, Values: noToolValues,
		Change:  packsLines("[pack.odd]", `node = { env = [ "dev" ] }`),
		Message: "repo/packs.toml: [pack.odd] node: env is not a value that a pack can give"})
	rc.Run(t, rc.Spec{Name: "[pack.*], a value of a nested pack", Code: 2, Values: noToolValues,
		Change:  packsLines("[pack.odd]", `"pack:base" = { x = "1" }`),
		Message: "repo/packs.toml: [pack.odd] pack:base has the entry key 'x' - a member is {}"})
	rc.Run(t, rc.Spec{Name: "[pack.*], a value that is not one of the choices", Code: 2, Values: noToolValues, Change: packsValues(`"nope"`),
		Message: `repo/packs.toml: [pack.vals] fixture: skills has "nope", not one of its choices - the choices are "one", "two" and "three"`})
	rc.Run(t, rc.Spec{Name: "[pack.*], labels and values", Values: noToolValues, Change: packsValues(`"one"`), Message: "Dry run: "})
	rc.Run(t, rc.Spec{Name: "[pack.*], labels that are not a table", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.odd]", `labels = "x"`, "node = {}"), Message: "repo/packs.toml: [pack.odd] labels must be a table"})
	rc.Run(t, rc.Spec{Name: "[pack.*], the key default", Code: 2, Values: noToolValues,
		Change:  packsLines("[pack.odd]", `node = { default = true }`),
		Message: "repo/packs.toml: [pack.odd] node has the entry key 'default', the old form - each member is a default: write node = {}"})
	rc.Run(t, rc.Spec{Name: "[pack.*], required = true in a pack other than base", Code: 2, Values: noToolValues,
		Change:  packsLines("[pack.odd]", `node = { required = true }`),
		Message: "repo/packs.toml: [pack.odd] node: required = true is only for a tool of pack base"})
	rc.Run(t, rc.Spec{Name: "[pack.*], a member that is a string", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.odd]", `node = "x"`), Message: "repo/packs.toml: [pack.odd] node must be a table, {} or { required = true }"})
	rc.Run(t, rc.Spec{Name: "[pack.*], a loop through nested packs", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.x]", `"pack:y" = {}`, "", "[pack.y]", `"pack:x" = {}`), Message: "repo/packs.toml: a pack loop: x -> y -> x"})
	rc.Run(t, rc.Spec{Name: "[pack.*], an unknown tool in a pack", Code: 3, Values: noToolValues,
		Change: packsLines("[pack.odd]", "nope = {}"), Message: "nope is not a bootstrap tool (named in pack odd)"})
	rc.Run(t, rc.Spec{Name: "[pack.*], an unknown pack in a pack", Code: 3, Values: noToolValues,
		Change: packsLines("[pack.odd]", `"pack:nope" = {}`), Message: "nope is not a bootstrap pack (named in pack odd)"})
	rc.Run(t, rc.Spec{Name: "[pack.*], a member on two lines", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.odd]", "node = {", "}"), Message: "repo/packs.toml: [pack.odd] node must be on one line"})
	rc.Run(t, rc.Spec{Name: "[pack.*], a member as its own table", Code: 2, Values: noToolValues,
		Change: packsLines("[pack.odd.node]"), Message: "repo/packs.toml: [pack.odd] node must be on one line"})
}

// add pack: a table for each member that is not selected and for its new
// dependencies; --exclude leaves out a member (D2, D16 e, D17 f). The members
// of the pack extra are outside the pack base and its depends. No tool is
// selected by a pack only.
func TestAddPack(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "a pack is not a selection", Values: devValues, Change: packsExtra,
		Check: func(c *rc.Case) {
			c.CheckThat("a pack: its members are not selected by a sync", !toolsHas(c, "pulumi"))
			c.CheckThat("a pack: no table of its member", notGrep("pulumi", c.ToolsValues))
		}})
	rc.Run(t, rc.Spec{Name: "add pack extra", Values: devValues, Change: packsExtra, Call: addPack("extra"), Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack extra: the table of java", hasTool(c, "java"))
			c.CheckThat("add pack extra: the table of pulumi", hasTool(c, "pulumi"))
			c.CheckThat("add pack extra: no table of a pack", notGrep(`^\[packs\.`, c.ToolsValues))
		}})
	rc.Run(t, rc.Spec{Name: "add pack extra --exclude java", Values: devValues, Change: packsExtra,
		Call: addPack("extra", "--exclude", "java"), Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack --exclude: no table of java", notGrep("java", c.ToolsValues))
			c.CheckThat("add pack --exclude: the table of pulumi", hasTool(c, "pulumi"))
		}})
	rc.Run(t, rc.Spec{Name: "add pack again adds only the members that are not selected", Values: devValues + `
[tools.java]
env = [ "dev" ]`, Change: packsExtra, Call: addPack("extra"), Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack again: java keeps its env", c.TomlQ(`.tools.java.env[0] == "dev"`, ""))
			c.CheckThat("add pack again: the table of pulumi", hasTool(c, "pulumi"))
		}})
	rc.Run(t, rc.Spec{Name: "add pack: a nested pack", Values: devValues, Change: packsOuter, Call: addPack("outer"), Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack outer: the table of go", hasTool(c, "go"))
			c.CheckThat("add pack outer: the nested pack: java", hasTool(c, "java"))
			c.CheckThat("add pack outer: the nested pack: pulumi", hasTool(c, "pulumi"))
		}})
	rc.Run(t, rc.Spec{Name: "add pack --exclude of a nested pack", Values: devValues, Change: packsOuter,
		Call: addPack("outer", "--exclude", "pack:extra"), Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack --exclude pack:extra: the table of go", hasTool(c, "go"))
			c.CheckThat("add pack --exclude pack:extra: no table of java", notGrep("java", c.ToolsValues))
		}})
	rc.Run(t, rc.Spec{Name: "add pack --exclude of a member of a nested pack", Values: devValues, Change: packsOuter,
		Call: addPack("outer", "--exclude", "java"), Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack --exclude of a member of a nested pack: no table of java", notGrep("java", c.ToolsValues))
			c.CheckThat("add pack --exclude of a member of a nested pack: the table of pulumi", hasTool(c, "pulumi"))
		}})
	// The values of the members (D5).
	rc.Run(t, rc.Spec{Name: "add pack: the values of a new tool", Values: devValues, Change: packsValues(`"one", "two"`),
		Call: addPack("vals"), Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack vals: the list", c.TomlQ(`.tools.fixture.skills | join(",") == "one,two"`, ""))
			c.CheckThat("add pack vals: the string", c.TomlQ(`.tools.fixture.kind == "k"`, ""))
			c.CheckThat("add pack vals: the plan shows each value", c.LogHas(`set fixture.kind = "k"; add "one", "two" to fixture.skills`))
		}})
	rc.Run(t, rc.Spec{Name: "add pack: the values of a selected tool", Values: fixtureValues + `
kind = "own"
# my skills
skills = [ "three", "two" ]`, Change: packsValues(`"one", "two"`),
		Call: addPack("vals"), Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack vals: only the missing item, at the end", c.TomlQ(`.tools.fixture.skills | join(",") == "three,two,one"`, ""))
			c.CheckThat("add pack vals: the string of the file stays", c.TomlQ(`.tools.fixture.kind == "own"`, ""))
			c.CheckThat("add pack vals: the comment stays", countLine(c.ToolsValues, "# my skills") == 1)
			c.CheckThat("add pack vals: the warning", c.LogHas(`but the pack vals gives "k" - the value of the file stays`))
			c.CheckThat("add pack vals: not already selected", c.LogLacks("vals is already selected"))
		}})
	rc.Run(t, rc.Spec{Name: "add pack: no new value", Values: fixtureValues + `
kind = "k"
skills = [ "two", "one" ]`, Change: packsValues(`"one", "two"`), Call: func(c *rc.Case) int {
		if code := addPack("vals")(c); code != 0 {
			return code
		}
		c.CommitConsumer()
		return c.Engine("add", "pack", "--yes", "vals", "--project", "root")
	}, Message: "vals is already selected"})
	rc.Run(t, rc.Spec{Name: "add pack: a value that is not a list", Code: 2, Values: fixtureValues + `
skills = "one"`, Change: func(c *rc.Case) {
		fixtureTool(c)
		fixtureToml(c, "[defaults]", "skills = []")
		packsLines("[pack.vals]", `fixture = { skills = [ "two" ] }`)(c)
		addProject(c)
	}, Call: func(c *rc.Case) int {
		return c.Engine("add", "pack", "--yes", "vals", "--project", "root")
	},
		Message: "but the pack vals gives a list - make it a list there"})
	rc.Run(t, rc.Spec{Name: "add pack --exclude of a name that is not a member", Code: 2, Values: devValues, Change: packsExtra,
		Call: addPack("extra", "--exclude", "nope"), Message: "nope is not a member of the pack extra", Check: checkAddPackKept})
	rc.Run(t, rc.Spec{Name: "add pack --exclude of a required member", Code: 2, Values: devValues,
		Call: addPack("base", "--exclude", "mise"), Message: "mise is required in the pack base, so add pack cannot exclude it"})
	rc.Run(t, rc.Spec{Name: "add pack of two packs with --exclude", Code: 2, Values: devValues, Change: packsOuter,
		Call:    addPack("extra", "outer", "--exclude", "java"),
		Message: "--exclude needs exactly one pack name - run bootstrap add pack once for each pack", Check: checkAddPackKept})
	rc.Run(t, rc.Spec{Name: "add pack of two packs without --exclude", Values: devValues, Change: packsOuter,
		Call: addPack("extra", "outer"), Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack of two packs: the table of go", hasTool(c, "go"))
			c.CheckThat("add pack of two packs: the table of pulumi once", countLine(c.ToolsValues, "[tools.pulumi]") == 1)
		}})
	rc.Run(t, rc.Spec{Name: "add pack --exclude of a member that another member needs", Code: 2, Values: devValues,
		Change: packsFlutter, Call: addPack("mobile", "--exclude", "android"),
		Message: "android is needed by flutter - exclude flutter too, or keep android"})
	rc.Run(t, rc.Spec{Name: "add pack of an unknown pack", Code: 3, Values: devValues, Call: addPack("nope"),
		Message: "nope is not a bootstrap pack"})
	rc.Run(t, rc.Spec{Name: "add pack without a pack", Code: 2, Values: devValues,
		Call: func(c *rc.Case) int {
			if code := c.Synced(); code != 0 {
				return code
			}
			return c.Engine("add", "pack")
		}, Message: "add pack needs at least one pack"})
}

// baseLacksSecurity: the scratch pack base without the scanners, so a
// scanner comes only from the case.
func baseLacksSecurity(c *rc.Case) {
	p := c.ClonePath("repo/packs.toml")
	re := regexp.MustCompile(`(?m)^(gitleaks|grype|osv-scanner) = .*$\n?`)
	harness.WriteFile(c.T, p, re.ReplaceAllString(harness.ReadFile(p), ""))
}

// The tool order, as at 3b199d2, the commit before the merged packs model.
// The tools before the security tools stay. At that commit _security_base
// came after the scanners; it now comes before them, as a dependency of each
// one.
const orderTools = "mise git python pre-commit dprint node linter _security_base gitleaks grype osv-scanner"

func TestScannersAndOrder(t *testing.T) {
	// One scanner brings _security_base through its depends, without the
	// others.
	rc.Run(t, rc.Spec{Name: "[tools.gitleaks], a pack base without the scanners", Values: `environments = [ "dev" ]
[tools.gitleaks]`, Change: baseLacksSecurity,
		Check: func(c *rc.Case) {
			c.CheckThat("[tools.gitleaks], no scanner in base: a file of _security_base",
				c.LogHas("would update "+c.Path(".config/mise/tasks/code/sec/_default.py")))
			c.CheckThat("[tools.gitleaks], no scanner in base: no other scanner", !toolsHas(c, "grype"))
		}})
	rc.Run(t, rc.Spec{Name: "no scanner, a pack base without the scanners", Values: noToolValues, Change: baseLacksSecurity,
		Check: func(c *rc.Case) {
			c.CheckThat("no scanner in base: no _security_base", !toolsHas(c, "_security_base"))
		}})
	rc.Run(t, rc.Spec{Name: "the tool order does not change", Values: noToolValues,
		Check: func(c *rc.Case) {
			c.CheckThat("the order of the pack base: the tools", hasLine(c.Log, "bootstrap: tools: "+orderTools))
		}})
}
