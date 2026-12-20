package files

import (
	"testing"

	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

const (
	msgOldSeed     = `repo/tools/fixture/tools.toml: seed is not supported; use [files."<target>"] with mode = "seed"`
	msgOldTable    = `repo/tools/fixture/tools.toml: [seed_requires] is not supported; use requires in [files."<target>"]`
	msgOldRequires = `fixture/tools.toml: [install."fixture-x"] requires is not a key of an install entry - write requires_found = [...] with the file names`
	msgOldFiles    = `fixture/tools.toml: [install."fixture-x"] files is not a key of an install entry - write requires_found = [...] with the file names`
)

// fixtureWith gives a change: the tool fixture with these lines in its
// tools.toml.
func fixtureWith(lines ...string) func(c *rc.Case) {
	return func(c *rc.Case) {
		fixtureTool(c)
		fixtureToml(c, lines...)
	}
}

// The old keys. The tool `fixture` is not selected: the sync examines each
// tool of the clone.
func TestOldKeys(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "the old seed key, a tool that is not selected", Code: 2, Values: noToolValues,
		Change: fixtureWith(`seed = [ "a.txt" ]`), Message: msgOldSeed})
	rc.Run(t, rc.Spec{Name: "the old [seed_requires], a tool that is not selected", Code: 2, Values: noToolValues,
		Change: fixtureWith(`[seed_requires]`, `"a.txt" = "package.json"`), Message: msgOldTable})
	rc.Run(t, rc.Spec{Name: "the old requires of an install entry", Code: 2, Values: noToolValues,
		Change: fixtureWith(`[install.fixture-x]`, `requires = "x.toml"`, `version = "latest"`, `via = "mise"`), Message: msgOldRequires})
	rc.Run(t, rc.Spec{Name: "the old files of an install entry", Code: 2, Values: noToolValues,
		Change: fixtureWith(`[install.fixture-x]`, `files = [ "a.txt" ]`, `version = "latest"`, `via = "mise"`), Message: msgOldFiles})
	rc.Run(t, rc.Spec{Name: "the old [mise.tools] table", Code: 2, Values: noToolValues,
		Change: fixtureWith(`[mise.tools.fixture-x]`, `version = "latest"`), Message: `fixture/tools.toml: [mise.tools] is the old table - write each mise tool as [install."<key>"] with via = "mise"`})
	rc.Run(t, rc.Spec{Name: "an old requires and an old files in one entry", Code: 2, Values: noToolValues,
		Change: fixtureWith(`[install.fixture-x]`, `files = [ "a.txt" ]`, `requires = "x.toml"`, `version = "latest"`, `via = "mise"`),
		Check: func(c *rc.Case) {
			c.CheckThat("an old requires and an old files: the requires message", c.LogHas(msgOldRequires))
			c.CheckThat("an old requires and an old files: the files message", c.LogHas(msgOldFiles))
		}})
	rc.Run(t, rc.Spec{Name: "seed and [seed_requires]", Code: 2, Values: noToolValues,
		Change: fixtureWith(`seed = [ "a.txt" ]`, `[seed_requires]`, `"a.txt" = "package.json"`), Message: msgOldSeed,
		Check: func(c *rc.Case) {
			c.CheckThat("seed and [seed_requires]: the second message", c.LogHas(msgOldTable))
		}})
}

// The generated config of the tool fixture already exists in the consumer,
// so the dry run shows its diff.
func fixtureConf(c *rc.Case) {
	consumerFile(c, ".config/mise/conf.d/fixture/mise.dev.toml", "# x")
}

func miseFoundTwo(c *rc.Case) {
	fixtureTool(c)
	fixtureToml(c, `[install.fixture-x]`, `requires_found = [ "marker.toml", "other.toml" ]`, `version = "latest"`, `via = "mise"`)
	fixtureConf(c)
	markerAt(c, ".")
}

func miseEnvFound(c *rc.Case) {
	fixtureTool(c)
	fixtureToml(c, `[install_env.dev.fixture-x]`, `requires_found = [ "marker.toml", "other.toml" ]`, `version = "latest"`, `via = "mise"`)
	fixtureConf(c)
}

// The keys of an install entry, and requires_found of an install entry, also
// in [install_env.<env>] (D40).
func TestMiseKeys(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "[install_env.dev] envs", Code: 2, Values: noToolValues,
		Change:  fixtureWith(`[install_env.dev.fixture-x]`, `envs = [ "dev" ]`, `version = "latest"`, `via = "mise"`),
		Message: `fixture/tools.toml: [install_env.dev."fixture-x"] envs is valid only in [install]`})
	// requires_found of an [install_env.<env>] entry (D40): any-of, and the
	// written entry has no requires_found key.
	rc.Run(t, rc.Spec{Name: "[install_env.dev] requires_found, one of two names found", Values: fixtureValues,
		Change: func(c *rc.Case) {
			miseEnvFound(c)
			consumerFile(c, "other.toml")
		}, Message: "[tools.fixture-x]",
		Check: func(c *rc.Case) {
			checkLogLacks(c, "[install_env.dev] requires_found, one of two names found", "requires_found")
		}})
	rc.Run(t, rc.Spec{Name: "[install_env.dev] requires_found, no name found", Values: fixtureValues,
		Change: miseEnvFound,
		Check: func(c *rc.Case) {
			checkLogLacks(c, "[install_env.dev] requires_found, no name found", "fixture-x")
		}})
	rc.Run(t, rc.Spec{Name: "[install_env.dev] requires_found, an empty list", Code: 2, Values: noToolValues,
		Change:  fixtureWith(`[install_env.dev.fixture-x]`, `requires_found = []`, `version = "latest"`, `via = "mise"`),
		Message: `fixture/tools.toml: [install_env.dev."fixture-x"] requires_found must be a non-empty list of file names`})
	rc.Run(t, rc.Spec{Name: "requires_found of a mise entry, a name with a /", Code: 2, Values: noToolValues,
		Change:  fixtureWith(`[install.fixture-x]`, `requires_found = [ "a/x.toml" ]`, `version = "latest"`, `via = "mise"`),
		Message: `fixture/tools.toml: [install."fixture-x"] requires_found: 'a/x.toml' must be a file name, with no /`})
	rc.Run(t, rc.Spec{Name: "requires_found of a mise entry, an empty list", Code: 2, Values: noToolValues,
		Change:  fixtureWith(`[install.fixture-x]`, `requires_found = []`, `version = "latest"`, `via = "mise"`),
		Message: `fixture/tools.toml: [install."fixture-x"] requires_found must be a non-empty list of file names`})
	// requires_found is any-of (D38): one of the two names is enough.
	rc.Run(t, rc.Spec{Name: "requires_found of a mise entry, one of two names found", Values: fixtureValues,
		Change: miseFoundTwo, Message: "[tools.fixture-x]",
		Check: func(c *rc.Case) {
			checkLogLacks(c, "requires_found of a mise entry, one of two names found", "requires_found")
		}})
	rc.Run(t, rc.Spec{Name: "requires_found of a mise entry, both names found", Values: fixtureValues,
		Change: func(c *rc.Case) {
			miseFoundTwo(c)
			consumerFile(c, "other.toml")
		}, Message: "[tools.fixture-x]",
		Check: func(c *rc.Case) {
			checkLogLacks(c, "requires_found of a mise entry, both names found", "requires_found")
		}})
}

// filesTable gives a change: the tool fixture with a.txt and a
// [files."a.txt"] table with these lines.
func filesTable(lines ...string) func(c *rc.Case) {
	return func(c *rc.Case) {
		fixtureTxt(c)
		fixtureToml(c, append([]string{`[files."a.txt"]`}, lines...)...)
	}
}

// The rules of a [files] table. The tool `fixture` is not selected.
func TestFilesTable(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "[files], an unknown key", Code: 2, Values: noToolValues,
		Change: filesTable(`owner = "me"`), Message: `fixture/tools.toml: [files."a.txt"] owner is not a key of a files entry`})
	rc.Run(t, rc.Spec{Name: "[files], a table without a source", Code: 2, Values: noToolValues,
		Change: func(c *rc.Case) {
			fixtureTxt(c)
			fixtureToml(c, `[files."nope.txt"]`, `mode = "seed"`)
		}, Message: `fixture/tools.toml: [files."nope.txt"] needs source, a path below files/ with no .. part`})
	rc.Run(t, rc.Spec{Name: "[files], a source that is not there", Code: 2, Values: noToolValues,
		Change:  fixtureWith(`[files."nope.txt"]`, `source = "nope.txt"`),
		Message: `fixture/tools.toml: [files."nope.txt"] source: files/nope.txt is not there`})
	rc.Run(t, rc.Spec{Name: "[files], a source with a .. part", Code: 2, Values: noToolValues,
		Change:  fixtureWith(`[files."up.txt"]`, `source = "../tools.toml"`),
		Message: `fixture/tools.toml: [files."up.txt"] needs source, a path below files/ with no .. part`})
	rc.Run(t, rc.Spec{Name: "a file below files/ without an entry", Code: 2, Values: noToolValues,
		Change: func(c *rc.Case) {
			fixtureTool(c)
			fixtureFile(c, "files/x.txt", "x")
		}, Message: `fixture/tools.toml: files/x.txt has no entry - write a [files."<path>"] table with source = "x.txt"`})
	rc.Run(t, rc.Spec{Name: "the old form: a file outside files/ and tasks/", Code: 2, Values: noToolValues, OldForm: true,
		Change:  fixtureTxt,
		Message: "fixture/tools.toml: a.txt is not below files/ or tasks/ - move it, and write an entry for it (the old form of a tool folder is gone)"})
	rc.Run(t, rc.Spec{Name: "[files], a target that is not a table", Code: 2, Values: noToolValues, OldForm: true,
		Change: func(c *rc.Case) {
			fixtureTxt(c)
			fixtureToml(c, `[files]`, `"a.txt" = 1`)
		}, Message: `fixture/tools.toml: [files."a.txt"] must be a table`})
	rc.Run(t, rc.Spec{Name: "[files], an unknown mode", Code: 2, Values: noToolValues,
		Change: filesTable(`mode = "owned"`), Message: `fixture/tools.toml: [files."a.txt"] mode must be "copy", "template", "seed" or "merge"`})
	rc.Run(t, rc.Spec{Name: "[files], an unknown format", Code: 2, Values: noToolValues,
		Change: filesTable(`format = "ini"`), Message: `fixture/tools.toml: [files."a.txt"] format must be "text", "json", "jsonc", "yaml" or "toml"`})
	rc.Run(t, rc.Spec{Name: "[files], requires with a .. part at the start", Code: 2, Values: noToolValues,
		Change:  filesTable(`requires = [ "../a" ]`),
		Message: `fixture/tools.toml: [files."a.txt"] requires: '../a' must be a path relative to the repository root, with no .. part`})
	rc.Run(t, rc.Spec{Name: "[files], requires with a .. part inside", Code: 2, Values: noToolValues,
		Change:  filesTable(`requires = [ "x/../a" ]`),
		Message: `fixture/tools.toml: [files."a.txt"] requires: 'x/../a' must be a path relative to the repository root, with no .. part`})
	rc.Run(t, rc.Spec{Name: "[files], requires with an absolute path", Code: 2, Values: noToolValues,
		Change:  filesTable(`requires = [ "/a" ]`),
		Message: `fixture/tools.toml: [files."a.txt"] requires: '/a' must be a path relative to the repository root, with no .. part`})
	rc.Run(t, rc.Spec{Name: "[files], requires an empty list", Code: 2, Values: noToolValues,
		Change: filesTable(`requires = []`), Message: `fixture/tools.toml: [files."a.txt"] requires must be a non-empty list of paths`})
	rc.Run(t, rc.Spec{Name: "[files], requires not a list", Code: 2, Values: noToolValues,
		Change: filesTable(`requires = 1`), Message: `fixture/tools.toml: [files."a.txt"] requires must be a non-empty list of paths`})
	rc.Run(t, rc.Spec{Name: "[files], requires_found with a /", Code: 2, Values: noToolValues,
		Change:  filesTable(`requires_found = [ "a/b" ]`),
		Message: `fixture/tools.toml: [files."a.txt"] requires_found: 'a/b' must be a file name, with no /`})
	rc.Run(t, rc.Spec{Name: "[files], requires_found an empty list", Code: 2, Values: noToolValues,
		Change:  filesTable(`requires_found = []`),
		Message: `fixture/tools.toml: [files."a.txt"] requires_found must be a non-empty list of file names`})
	rc.Run(t, rc.Spec{Name: "[files], two errors in one table", Code: 2, Values: noToolValues,
		Change: filesTable(`format = "ini"`, `mode = "owned"`), Message: `[files."a.txt"] format must be`,
		Check: func(c *rc.Case) {
			c.CheckThat("two errors in a [files] table: the second message", c.LogHas(`[files."a.txt"] mode must be`))
		}})
}
