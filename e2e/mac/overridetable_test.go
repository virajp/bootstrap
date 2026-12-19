package mac

import (
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// TestOverrideTable: an [overrides.install."<key>"] table merges into the
// entry of a tool, and the mise file shows each changed leaf (D4).
func TestOverrideTable(t *testing.T) {
	runCase(t, "mise: an override changes an install entry", caseOverrideTable)
}

func caseOverrideTable(c *mcase) {
	file := c.home + "/.config/mise/conf.d/core/mise.toml"
	c.useConfig("ok")
	c.caseTree(appendTo("core", `[install."npm:x"]`, `via = "mise"`, `version = "latest"`))
	c.write(c.values, harness.Lines(
		"format = 2",
		"",
		`[overrides.install."npm:x"]`,
		`os = [ "macos" ]`,
		"",
		"[tools.core]",
		"",
		"[tools.mise]",
	))
	c.commitConfig()
	c.runReal()
	c.exit(0)
	c.check("the entry has the leaf, its note and the version",
		hasStr(file, "[tools.\"npm:x\"]\nos = [ \"macos\" ]  # override: macos.toml\nversion = \"latest\"\n"))
}
