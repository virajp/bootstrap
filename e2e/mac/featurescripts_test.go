package mac

import (
	"path/filepath"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// TestFeatureScripts: the sync runs the default-<feature> script of the
// picked tool of each { from } choice, after the after scripts; a script
// never stops the sync, its errors give exit 1 after all steps, and a
// restart wins with exit 4 (D6, D7, D8, D9).
func TestFeatureScripts(t *testing.T) {
	cases := []struct {
		name string
		body func(c *mcase)
	}{
		{"feature scripts: a warning", caseFeatureWarn},
		{"feature scripts: an error", caseFeatureError},
		{"feature scripts: an exit code and stderr", caseFeatureExit},
		{"feature scripts: an error and a restart", caseFeatureRestart},
		{"feature scripts: a dry run runs no script", caseFeatureDry},
	}
	for _, tc := range cases {
		runCase(t, tc.name, tc.body)
	}
}

// featureTools adds the owner tool featowner, with the { from } choice
// "defaults.features.f", and the tools fa and fb, which contribute to its
// from path. The script default-f of each writes the marker ~/.ran-<tool>;
// the one of fa prints what ~/.feat-mode names.
func featureTools(c *mcase) {
	c.write(c.toolsToml("featowner"), harness.Lines(
		`summary = "x"`,
		`category = "dev"`,
		"",
		"[defaults.defaults.features]",
		"",
		"[choices]",
		`"defaults.features.f" = { from = "features.f" }`,
	))
	for _, n := range []string{"fa", "fb"} {
		c.write(c.toolsToml(n), harness.Lines(
			`summary = "x"`,
			`category = "dev"`,
			"",
			"[contributes.featowner.features.f."+n+"]",
			`x = "`+n+`"`,
		))
	}
	c.write(filepath.Join(c.work, "tools", "fa", "scripts", "default-f"), harness.Lines(
		"#!/usr/bin/env bash",
		"set -euo pipefail",
		"cat > /dev/null",
		`touch "$HOME/.ran-fa"`,
		`mode=$(cat "$HOME/.feat-mode" 2>/dev/null || true)`,
		`case "$mode" in`,
		`warn) echo '{"warnings": ["the agent is off"]}' ;;`,
		`error) echo '{"errors": ["the agent is broken"]}' ;;`,
		`exit) echo "the agent crashed" >&2; exit 5 ;;`,
		`restart) echo '{"errors": ["the agent is broken"], "restart": "a new shell"}' ;;`,
		"esac",
	))
	c.write(filepath.Join(c.work, "tools", "fb", "scripts", "default-f"), harness.Lines(
		"#!/usr/bin/env bash",
		"cat > /dev/null",
		`touch "$HOME/.ran-fb"`,
	))
}

// featureCase is the tree of featureTools, a macos.toml that selects
// featowner, fa and fb and picks fa, and the mode <mode> of the script of fa.
func (c *mcase) featureCase(mode string) {
	c.useConfig("ok")
	c.caseTree(featureTools)
	c.write(c.values, harness.Lines("format = 2", "", "[tools.core]", "", "[tools.mise]", "",
		"[tools.featowner]", `defaults.features.f = "fa"`, "", "[tools.fa]", "", "[tools.fb]"))
	c.commitConfig()
	if mode != "" {
		c.write(c.home+"/.feat-mode", mode+"\n")
	}
}

func caseFeatureWarn(c *mcase) {
	c.featureCase("warn")
	c.runReal()
	c.exit(0)
	c.has("[WARN] fa: the agent is off")
	c.check("the script of the pick ran", exists(c.home+"/.ran-fa"))
	c.check("the script of a tool that is not the pick did not run", !exists(c.home+"/.ran-fb"))
	c.check("bootstrap_commit is set", hasStr(c.values, "bootstrap_commit"))
	c.syncWith([]string{"FORCE_COLOR=1"}, "--no-bootstrap")
	c.exit(0)
	c.has("\033[0;33m!\033[0m fa: the agent is off")
}

func caseFeatureError(c *mcase) {
	c.featureCase("error")
	c.runReal()
	c.exit(1)
	c.has("[ERROR] fa: the agent is broken")
	c.check("the files are synced", isFile(c.home+"/.config/core/values.txt"))
	c.check("bootstrap_commit is set", hasStr(c.values, "bootstrap_commit"))
	c.syncWith([]string{"FORCE_COLOR=1"}, "--no-bootstrap")
	c.exit(1)
	c.has("\033[0;31m✗ fa: the agent is broken\033[0m")
}

func caseFeatureExit(c *mcase) {
	c.featureCase("exit")
	c.runReal()
	c.exit(1)
	c.has("[ERROR] fa: macos/tools/fa/scripts/default-f failed with exit code 5")
	c.has("[ERROR] fa: macos/tools/fa/scripts/default-f: the agent crashed")
	c.check("bootstrap_commit is set", hasStr(c.values, "bootstrap_commit"))
}

func caseFeatureRestart(c *mcase) {
	c.featureCase("restart")
	c.runReal()
	c.exit(4)
	c.has("[ERROR] fa: the agent is broken")
	c.has("[WARN] fa: a new shell")
	c.has("open a new terminal")
	c.check("no bootstrap_commit after a restart", !hasStr(c.values, "bootstrap_commit"))
}

func caseFeatureDry(c *mcase) {
	c.featureCase("error")
	c.runDry()
	c.exit(0)
	c.check("a dry run runs no feature script", !exists(c.home+"/.ran-fa"))
}
