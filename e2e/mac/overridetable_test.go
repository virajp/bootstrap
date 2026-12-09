package mac

import (
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// TestOverrideTable: an [overrides.mise.<path>] leaf below a string package
// changes the string to a table with version and the leaf (D5).
func TestOverrideTable(t *testing.T) {
	runCase(t, "mise: an override changes a string package to a table", caseOverrideTable)
}

func caseOverrideTable(c *mcase) {
	file := c.home + "/.config/mise/conf.d/core/mise.toml"
	c.useConfig("ok")
	c.caseTree(appendTo("core", "[mise.bootstrap.packages]", `"brew-cask:x" = "latest"`))
	c.write(c.values, harness.Lines(
		"format = 2",
		"",
		`[overrides.mise.bootstrap.packages."brew-cask:x"]`,
		`appdir = "/Applications"`,
		"",
		"[tools.core]",
		"",
		"[tools.mise]",
	))
	c.commitConfig()
	c.runReal()
	c.exit(0)
	c.check("the package is a table with the leaf, its note and the version",
		hasStr(file, "[bootstrap.packages.\"brew-cask:x\"]\nappdir = \"/Applications\"  # override: macos.toml\nversion = \"latest\"\n"))
}
