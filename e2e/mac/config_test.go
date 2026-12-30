package mac

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// TestConfig: bootstrap mac config reads and writes macos.toml.
func TestConfig(t *testing.T) {
	cases := []struct {
		name string
		body func(c *mcase)
	}{
		{"config: set and unset of config_repo", caseConfigSetRepo},
		{"config: set and unset of an own package", caseConfigSetInstall},
		{"config: set and unset of a key of a tool", caseConfigSetTool},
		{"config: a via that no selected tool gives", caseConfigSetVia},
		{"config: a new config_repo with links", caseConfigSetRepoLinks},
		{"config: get of a default, a derived value and a file value", caseConfigGet},
		{"config: show", caseConfigShow},
	}
	for _, tc := range cases {
		runCase(t, tc.name, tc.body)
	}
}

const configApply = "run bootstrap mac sync to apply it"

// config runs mac config with <args>, which exits 0.
func (c *mcase) config(args ...string) {
	c.t.Helper()
	c.mac(append([]string{"config"}, args...)...)
	c.exit(0)
}

func caseConfigSetRepo(c *mcase) {
	c.useConfig("ok")
	before := harness.ReadFile(c.values)
	c.config("set", "config_repo", "~/files")
	c.has(configApply)
	c.lacks("the links of $HOME")
	c.check("only the line of config_repo is new",
		strings.Replace(harness.ReadFile(c.values), "config_repo = \"~/files\"\n", "", 1) == before)
	c.config("unset", "config_repo")
	c.has(configApply)
	c.same(c.values, before)
}

func caseConfigSetInstall(c *mcase) {
	c.useConfig("ok")
	before := harness.ReadFile(c.values)
	c.config("set", "install.jq", `{"via":"mise"}`)
	c.check("the other lines stay, and the entry has a version",
		harness.ReadFile(c.values) == before+"\n[install.jq]\nversion = \"latest\"\nvia = \"mise\"\n")
	c.config("set", "install.jq.version", "1.7")
	c.same(c.values, before+"\n[install.jq]\nversion = \"1.7\"\nvia = \"mise\"\n")
	c.config("unset", "install.jq.version")
	c.same(c.values, before+"\n[install.jq]\nversion = \"latest\"\nvia = \"mise\"\n")
	c.config("unset", "install.jq")
	c.same(c.values, before)
}

func caseConfigSetTool(c *mcase) {
	c.useConfig("ok")
	before := harness.ReadFile(c.values)
	c.config("set", "tools.core.name", "mine")
	c.same(c.values, strings.Replace(before, `name = "override-name"`, `name = "mine"`, 1))
	c.config("unset", "tools.core.name")
	c.same(c.values, strings.Replace(before, "name = \"override-name\"\n", "", 1))
}

func caseConfigSetVia(c *mcase) {
	c.useConfig("ok")
	before := harness.ReadFile(c.values)
	c.mac("config", "set", "install.x", `{"via":"fmla"}`)
	c.exit(2)
	c.has(`macos.toml: [install."x"] has via = "fmla", but no selected tool declares [installers.fmla] - select the tool that declares it`)
	c.same(c.values, before)
	// The tool that declares it is selected.
	c.valuesFile("[tools.fmlaback]")
	c.config("set", "install.x", `{"via":"fmla"}`)
	c.check("the entry is in macos.toml", hasStr(c.values, "[install.x]\nvia = \"fmla\"\n"))
}

// A new config_repo prints the note, and the sync then stops at the links into
// the old folder and changes nothing (D9).
func caseConfigSetRepoLinks(c *mcase) {
	root := c.useConfigRepo()
	c.runReal()
	c.exit(0)
	old, next := filepath.Join(c.dir, "config-repo"), filepath.Join(c.dir, "next")
	c.mkdir(next)
	c.config("set", "config_repo", next)
	c.has("the links of $HOME into " + old + " stop the next sync - it names each one, replace it by hand")
	c.has("the link that holds macos.toml must point to the new folder, and the new folder must have the file")
	c.has(configApply)
	c.runReal()
	c.exit(2)
	c.has("~/.config/context is a link to " + root + "/.config/context")
	c.has("fix it by hand, then run the sync again")
	c.check("the link stays", linkOf(c.home+"/.config/context") == root+"/.config/context")
	left, err := os.ReadDir(next)
	c.check("the new folder stays empty", err == nil && len(left) == 0)
}

func caseConfigGet(c *mcase) {
	c.useConfig("scripted")
	c.config("get", "tools.core.name")
	c.has(`{"key":"tools.core.name","value":"default-name","source":"default"}`)
	c.config("get", "tools.scripted.derived")
	c.has(`{"key":"tools.scripted.derived","value":"from-default","source":"derived"}`)
	c.config("get", "tools.scripted.word")
	c.has(`{"key":"tools.scripted.word","value":"user","source":"file"}`)
	c.config("get", "config_repo")
	c.has(`{"key":"config_repo","value":null,"source":"default"}`)
}

func caseConfigShow(c *mcase) {
	c.useConfig("scripted")
	c.config("show", "--format", "toml")
	c.has("[tools.scripted]")
	c.has(`word = "user"`)
	c.config("show", "--json")
	c.has(`"command":"mac config show"`)
	c.has(`"scripted":{"word":"user"}`)
}
