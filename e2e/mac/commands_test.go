package mac

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// ---- the commands init and questions ----------------------------------------

// noToken removes each line with "token" from macos.toml, and commits it.
func (c *mcase) noToken() {
	var b strings.Builder
	for _, l := range lines(c.values) {
		if !strings.Contains(l, "token") {
			b.WriteString(l + "\n")
		}
	}
	c.write(c.values, b.String())
	c.commitConfig()
}

func caseQuestionMissing(c *mcase) {
	c.useConfig("contrib")
	c.noToken()
	c.runDry()
	c.exit(2)
	c.has("the question owner.token has no answer in macos.toml - run bootstrap mac migrate")
}

func caseQuestionsJSON(c *mcase) {
	c.useConfig("contrib")
	c.noToken()
	c.mac("questions", "--json")
	c.exit(0)
	c.has(`{"contract":1,"command":"mac questions","ok":true,"code":0,"data":[{`)
	c.has(`"tool":"owner"`)
	c.has(`"key":"token"`)
	c.has(`"question":"Which token does the owner use?"`)
	c.has(`"proposal":"token"`)
	c.has(`"source":"detect"`)
	c.has(`"answer":null`)
	c.useConfig("contrib")
	c.mac("questions", "owner")
	c.exit(0)
	c.has("token   Which token does the owner use?")
	c.has("[OK] token-1")
}

// caseMacJSONRefused: on the Mac side only mac questions takes --json. Each
// other --json is a usage error, with the envelope.
func caseMacJSONRefused(c *mcase) {
	c.useConfig("ok")
	c.mac("add", "tool", "--json", "--no-bootstrap", "merger")
	c.exit(2)
	c.has(`{"contract":1,"command":"mac add","ok":false,"code":2,`)
	c.has(`"message":"mac add has no flag --json"`)
	c.mac("check", "--json")
	c.exit(2)
	c.has(`{"contract":1,"command":"mac check","ok":false,"code":2,`)
	c.has(`"message":"mac check has no flag --json"`)
	c.mac("describe", "--json")
	c.exit(2)
	c.has(`{"contract":1,"command":"","ok":false,"code":2,`)
	c.has(`"message":"mac describe is not a command"`)
}

func caseInitAnswer(c *mcase) {
	c.useConfig("contrib")
	c.noToken()
	c.mac("init", "--yes", "--no-bootstrap", "--answer", "owner.token=abc")
	c.exit(0)
	c.check("the answer is in macos.toml", hasLine(c.values, `token = "abc"`))
	c.has("Next: run bootstrap mac sync")
	c.check("init writes no file of a tool", !exists(c.home+"/.config/owner/data.json"))
	c.check("init sets no bootstrap_commit", !hasStr(c.values, "bootstrap_commit"))
	c.git("-C", c.cfg, "add", "-A")
	c.git("-C", c.cfg, "commit", "--quiet", "--no-verify", "-m", "answered")
	c.runReal()
	c.exit(0)
	c.check("the sync writes the files", isFile(c.home+"/.config/owner/data.json"))
	c.check("the sync sets bootstrap_commit", hasStr(c.values, commitLine()))
	c.runDry()
	c.exit(0)
}

func caseInitYesMissing(c *mcase) {
	c.useConfig("contrib")
	c.noToken()
	c.mac("init", "--yes", "--no-bootstrap")
	c.exit(2)
	c.has("the question owner.token has no answer - give it with --answer owner.token=<value>")
	c.check("nothing written", !exists(c.home+"/.config"))
}

func caseInitNoYes(c *mcase) {
	c.oldMacValues()
	c.mac("init", "--no-bootstrap")
	c.exit(2)
	c.has("changes need --yes")
	c.check("nothing written", !exists(c.home+"/.config"))
}

func caseInitDryRun(c *mcase) {
	c.useConfig("init")
	c.mac("init", "--dry-run")
	c.exit(0)
	c.has("new     " + c.home + "/.config/init/initrc")
	c.lacks(c.home + "/.config/core/values.txt")
	c.has("changes, nothing written")
	c.check("nothing written", !exists(c.home+"/.config"))
}

// oldMacValues: a committed macos.toml with the old [tools.macos-setup].
func (c *mcase) oldMacValues() {
	c.useConfig("-")
	c.write(c.values, harness.Lines("# My Mac.", "", "[tools.macos-setup]", "# The repository of macos.toml.",
		`config_path = "~/macos-setup"`, "", "[tools.opt]"))
	c.git("-C", c.cfg, "add", "-A")
	c.git("-C", c.cfg, "commit", "--quiet", "--no-verify", "-m", "old")
	// mac migrate moves config_path to config_repo: the clone must be a folder.
	c.mkdir(c.home + "/macos-setup")
}

// stopsOnOldForm: a step of mac migrate that did not run stops the sync
// with code 2 and the hint, and the sync writes nothing (D29).
func (c *mcase) stopsOnOldForm() {
	c.t.Helper()
	before := catT(c.values)
	c.runDry()
	c.exit(2)
	c.has("macos.toml has no key format: it is older than format 4")
	c.has("- run bootstrap mac migrate, then bootstrap mac sync")
	c.check("macos.toml is unchanged", catT(c.values) == before)
}

func caseSyncOldForm(c *mcase) {
	c.oldMacValues()
	c.stopsOnOldForm()
}

func caseInitMigrate(c *mcase) {
	c.oldMacValues()
	c.caseTree(scriptsTree)
	c.mac("init", "--yes", "--no-bootstrap")
	c.exit(0)
	c.has("run macos/migrations/2.py; run macos/migrations/3.py; run macos/migrations/4.py")
	c.check("no [tools.macos-setup]", !hasStr(c.values, "macos-setup]"))
	c.check("config_path is the key config_repo", hasLine(c.values, `config_repo = "~/macos-setup"`) && !hasStr(c.values, "config_path"))
	c.check("the [tools.mise] table", hasLine(c.values, "[tools.mise]"))
	c.check("the header comment stays", hasLine(c.values, "# My Mac."))
	c.check("init writes no file of a tool", !exists(c.home+"/.config/opt/opt.txt"))
	c.has("Next: run bootstrap mac sync")
	c.git("-C", c.cfg, "add", "-A")
	c.git("-C", c.cfg, "commit", "--quiet", "--no-verify", "-m", "migrated")
	c.runReal()
	c.exit(0)
	c.check("the sync writes the files", isFile(c.home+"/.config/opt/opt.txt"))
}

func caseInitDirtyValues(c *mcase) {
	c.oldMacValues()
	c.caseTree(scriptsTree)
	harness.AppendFile(c.t, c.values, "# a change that is not committed\n")
	c.mac("init", "--yes", "--no-bootstrap")
	c.exit(2)
	c.has("macos.toml has changes that are not committed")
	c.check("the old form stays", hasStr(c.values, "[tools.macos-setup]"))
}

// caseSyncDirtyValues: the stop of D29 comes first, also on a macos.toml
// with changes that are not committed, and the change stays.
func caseSyncDirtyValues(c *mcase) {
	c.oldMacValues()
	harness.AppendFile(c.t, c.values, "# a change that is not committed\n")
	c.stopsOnOldForm()
	c.check("the change that is not committed stays", hasLine(c.values, "# a change that is not committed"))
	c.check("the sync writes no file", !exists(c.home+"/.config/opt/opt.txt"))
}

// caseInitNew: a new macos.toml has format = 4 and a table for each member
// of the pack base.
func caseInitNew(c *mcase) {
	c.useConfig("-")
	c.caseTree(migrateTree)
	c.mac("init", "--yes", "--no-bootstrap")
	c.exit(0)
	c.check("the header line", hasLine(c.values, "# The values of the Mac sync of bootstrap. See docs/setup/index.md."))
	c.check("format = 4", hasLine(c.values, "format = 4"))
	c.check("core is selected", hasLine(c.values, "[tools.core]"))
	c.check("mise is selected", hasLine(c.values, "[tools.mise]"))
	c.check("merger, a member of base that is not required, is selected", hasLine(c.values, "[tools.merger]"))
	c.check("opt is not selected", !hasStr(c.values, "[tools.opt]"))
	c.check("init writes no file of a tool", !exists(c.home+"/.config/core/values.txt"))
	c.has("Next: run bootstrap mac sync")
}

func caseInitNames(c *mcase) {
	c.useConfig("-")
	c.mac("init", "--yes", "--no-bootstrap", "opt")
	c.exit(2)
	c.has("mac migrate takes no tool names - use: bootstrap mac add tool opt")
	c.check("no macos.toml", !exists(c.values))
}

// caseInitOtherRepo: mac migrate in some other git repository writes
// macos.toml at the fixed path, never in the current folder.
func caseInitOtherRepo(c *mcase) {
	c.remove(c.cfg)
	c.git("init", "--quiet", c.user)
	env := harness.SetEnv(c.env, "BOOTSTRAP_CLONE="+c.clone)
	c.execIn(c.user, env, harness.Bin, "mac", "init", "--yes", "--no-bootstrap")
	c.exit(0)
	c.check("macos.toml at the fixed path", hasLine(c.values, "format = 4"))
	c.check("no macos.toml in the current folder", !exists(c.user+"/macos.toml"))
}

func caseInitNothing(c *mcase) {
	c.useConfig("ok")
	c.runReal()
	c.exit(0)
	c.git("-C", c.cfg, "add", "-A")
	c.git("-C", c.cfg, "commit", "--quiet", "--no-verify", "-m", "synced")
	c.mac("init", "--no-bootstrap")
	c.exit(0)
	c.has("Nothing to change")
}

// ---- the selection commands of the Mac side ----------------------------------

// fakePackages: fake fmlalist, applist and mise commands for the package
// scan of mac detect. The inventory scripts of the fixture backends
// fmlaback and appcmd call fmlalist and applist. The fake mise is at
// .local/bin/mise, and it runs the real mise for each command but ls. With
// <nolist>, PATH has no fmlalist and no applist.
func (c *mcase) fakePackages(nolist bool) {
	fake := c.dir + "/fake/.local/bin"
	c.write(fake+"/mise", harness.Lines("#!/bin/sh",
		`if [ "$1" = ls ]; then echo '{"pkgmise": [], "loosetool": []}'; exit 0; fi`,
		"exec '"+harness.RealMise+`' "$@"`))
	c.chmod(fake+"/mise", 0o755)
	if nolist {
		c.setEnv("PATH=" + fake + ":/usr/bin:/bin")
		return
	}
	c.write(fake+"/fmlalist", harness.Lines("#!/bin/sh",
		`case "$1" in leaves) printf "pkgfmla\nloosefmla\n" ;;`,
		`all) printf "pkgfmla\nloosefmla\ndepfmla\n" ;; casks) printf "loosecask\nchancask@nightly\nchancask@beta\n" ;; esac`))
	c.write(fake+"/applist", harness.Lines("#!/bin/sh", `echo "123  Some App  (1.0)"`))
	c.chmod(fake+"/fmlalist", 0o755)
	c.chmod(fake+"/applist", 0o755)
	c.prependPath(fake)
}

func caseMacDetect(c *mcase) {
	c.useConfig("ok")
	c.fakePackages(false)
	c.mac("detect", "--no-bootstrap")
	c.exit(1)
	c.has("pkgtool is found, but it is not selected")
	c.has("pkgfmla, +1 more: installed")
	c.has(`loosefmla is installed, but no Mac tool has it - add it to [install."loosefmla"] of macos.toml`)
	c.has("loosecask is installed, but no Mac tool has it")
	c.has("chantool is found, but it is not selected")
	c.lacks("chancask@beta is installed")
	c.has("123 is installed, but no Mac tool has it")
	c.has(`loosetool is installed, but no Mac tool has it - add it to [install."loosetool"] of macos.toml`)
	c.lacks("pkgmise is installed")
	c.lacks("pkgfmla is installed")
	c.lacks("depfmla")
}

func caseMacDetectYes(c *mcase) {
	c.useConfig("ok")
	c.fakePackages(false)
	c.mac("detect", "--add", "--yes", "--no-bootstrap")
	c.exit(0)
	c.check("macos.toml selects pkgtool", hasLine(c.values, "[tools.pkgtool]"))
	c.check("macos.toml selects appcmd for the app", hasLine(c.values, "[tools.appcmd]"))
	c.check("macos.toml selects fmlaback for the formula and the cask", hasLine(c.values, "[tools.fmlaback]"))
	c.check("macos.toml has the formula", hasStr(c.values, "[install.loosefmla]\nvia = \"fmla\"\n"))
	c.check("macos.toml has the cask", hasStr(c.values, "[install.loosecask]\nvia = \"fcask\"\n"))
	c.check("macos.toml has the app", hasStr(c.values, "[install.123]\nvia = \"app\"\n"))
	c.check("macos.toml has the mise tool", hasStr(c.values, "[install.loosetool]\nversion = \"latest\"\nvia = \"mise\"\n"))
	// Of two installed channels, the first choice of [choices] wins.
	c.check("macos.toml selects chantool", hasLine(c.values, "[tools.chantool]"))
	c.check("macos.toml has the channel of chantool", hasLine(c.values, `channel = "beta"`))
	c.check("the own mise tool is in the own config", hasStr(c.home+"/.config/mise/conf.d/zz-macos/mise.toml", "[tools.loosetool]\nversion = \"latest\"\n"))
	c.check("an entry of another via is in no mise file", !exists(c.home+"/.config/mise/conf.d/chantool/mise.toml"))
	c.commitConfig()
	c.mac("detect", "--no-bootstrap")
	c.exit(0)
}

// caseMacDetectNobrew: a backend whose inventory script finds no command
// gives a note, and its packages are not offered.
func caseMacDetectNobrew(c *mcase) {
	c.useConfig("ok")
	c.fakePackages(true)
	c.mac("detect", "--no-bootstrap")
	c.exit(1)
	c.has("fmlalist is not installed, so the formulae and casks are not scanned")
	c.has("applist is not installed, so the App Store apps are not scanned")
	c.has("loosetool is installed, but no Mac tool has it")
	c.lacks("loosefmla")
}

// ---- the package scan of mac migrate (D27) -----------------------------------

// caseMigrateScanYes: mac migrate --yes on a new macos.toml runs the package
// scan and selects each offered tool; each installed entry of no tool goes
// to the own [install] table.
func caseMigrateScanYes(c *mcase) {
	c.useConfig("-")
	c.fakePackages(false)
	c.mac("migrate", "--yes", "--no-bootstrap")
	c.exit(0)
	c.check("format = 4", hasLine(c.values, "format = 4"))
	c.check("a catalog key: pkgtool is selected", hasLine(c.values, "[tools.pkgtool]"))
	c.check("a catalog key: chantool is selected", hasLine(c.values, "[tools.chantool]"))
	c.check("the backend fmlaback is selected", hasLine(c.values, "[tools.fmlaback]"))
	c.check("an unknown key: the own formula", hasStr(c.values, "[install.loosefmla]\nvia = \"fmla\"\n"))
	c.check("an unknown key: the own mise tool", hasStr(c.values, "[install.loosetool]\nversion = \"latest\"\nvia = \"mise\"\n"))
}

// caseMigrateScanDecline: on a terminal, mac migrate asks for each offered
// tool; the installed entries of a declined tool go to the own [install]
// table.
func caseMigrateScanDecline(c *mcase) {
	if _, err := exec.LookPath("script"); err != nil {
		c.t.Skip("no script command: the terminal case needs a pseudo-terminal")
	}
	c.useConfig("-")
	c.fakePackages(false)
	c.macTerm([][2]string{{"? chantool is installed", "y\n"}, {"? pkgtool is installed", "n\n"}, {"[y/N]", "y\n"}},
		"migrate", "--no-bootstrap")
	c.exit(0)
	c.check("the accepted chantool is selected", hasLine(c.values, "[tools.chantool]"))
	c.check("the declined pkgtool is not selected", !hasStr(c.values, "[tools.pkgtool]"))
	c.check("the formula of the declined pkgtool is an own entry", hasStr(c.values, "[install.pkgfmla]\nvia = \"fmla\"\n"))
}

// caseMigrateScanDryRun: a dry run of mac migrate runs no package scan.
func caseMigrateScanDryRun(c *mcase) {
	c.useConfig("-")
	c.fakePackages(false)
	c.mac("migrate", "--dry-run", "--no-bootstrap")
	c.exit(0)
	c.lacks("pkgtool")
	c.lacks("loosefmla")
	c.check("no macos.toml", !exists(c.values))
}

// caseMigrateScanFails: an inventory script that fails stops mac migrate
// with code 2, and it writes no macos.toml.
func caseMigrateScanFails(c *mcase) {
	c.useConfig("-")
	c.fakePackages(false)
	c.write(c.dir+"/fake/.local/bin/fmlalist", harness.Lines("#!/bin/sh", "echo 'fmlalist broke' >&2", "exit 1"))
	c.mac("migrate", "--yes", "--no-bootstrap")
	c.exit(2)
	c.has("macos/tools/fmlaback/scripts/inventory failed with exit code 1")
	c.check("no macos.toml", !exists(c.values))
}

// caseMacDetectInventoryFails: an inventory script that exits 1 stops
// detect with code 2.
func caseMacDetectInventoryFails(c *mcase) {
	c.useConfig("ok")
	c.fakePackages(false)
	c.write(c.dir+"/fake/.local/bin/fmlalist", harness.Lines("#!/bin/sh", "echo 'fmlalist broke' >&2", "exit 1"))
	c.mac("detect", "--no-bootstrap")
	c.exit(2)
	c.has("macos/tools/fmlaback/scripts/inventory: fmlalist broke")
	c.has("macos/tools/fmlaback/scripts/inventory failed with exit code 1")
}

// caseMacDetectInventoryBadJSON: an inventory script that prints no JSON
// object stops detect with code 2.
func caseMacDetectInventoryBadJSON(c *mcase) {
	c.useConfig("ok")
	c.caseTree(func(c *mcase) {
		script := filepath.Join(c.work, "tools", "appcmd", "scripts", "inventory")
		c.write(script, harness.Lines("#!/usr/bin/env bash", "cat > /dev/null", "echo 'not json'"))
		c.chmod(script, 0o755)
	})
	c.fakePackages(false)
	c.mac("detect", "--no-bootstrap")
	c.exit(2)
	c.has("macos/tools/appcmd/scripts/inventory did not print a JSON object")
}

func caseMacDetectNotSelectable(c *mcase) {
	c.useConfig("ok")
	c.caseTree(prepend("pkgtool", "selectable = false"))
	c.fakePackages(false)
	c.mac("detect", "--add", "--yes", "--dry-run", "--no-bootstrap")
	c.exit(0)
	c.lacks("select pkgtool")
	c.lacks("[NEW] pkgtool")
	c.check("macos.toml does not select pkgtool", !hasStr(c.values, "[tools.pkgtool]"))
}

// caseMacDetectFlags: --no is gone, --yes needs --add.
func caseMacDetectFlags(c *mcase) {
	c.useConfig("ok")
	c.mac("detect", "--no", "--no-bootstrap")
	c.exit(2)
	c.has("mac detect has no flag --no")
	c.mac("detect", "--yes", "--no-bootstrap")
	c.exit(2)
	c.has("mac detect --yes needs --add - add --add")
}

func caseMacAdd(c *mcase) {
	c.useConfig("ok")
	c.runReal()
	c.commitConfig()
	c.mac("add", "tool", "--yes", "--no-bootstrap", "merger")
	c.exit(0)
	c.has("select merger")
	c.check("merger is selected", hasLine(c.values, "[tools.merger]"))
}

func caseMacRemove(c *mcase) {
	c.useConfig("ok")
	c.runReal()
	c.check("opt synced", isFile(c.home+"/.config/opt/opt.txt"))
	c.commitConfig()
	c.mac("remove", "tool", "--yes", "--no-bootstrap", "opt")
	c.exit(0)
	c.check("opt is not selected", !hasStr(c.values, "[tools.opt]"))
	c.check("the file of opt is gone", !exists(c.home+"/.config/opt/opt.txt"))
}

// caseMacDependency: the dependency initdep of init gets no table, and leaves
// with init, with its files. The remove puts back each byte of macos.toml.
func caseMacDependency(c *mcase) {
	c.useConfig("ok")
	c.runReal()
	c.commitConfig()
	before := catT(c.values)
	c.mac("add", "tool", "--yes", "--no-bootstrap", "init")
	c.exit(0)
	c.has("select initdep (a dependency); select init")
	c.check("only init has a table", catT(c.values) == before+"\n\n[tools.init]")
	c.check("the file of initdep is there", isFile(c.home+"/.config/initdep/dep.txt"))
	c.commitConfig()
	c.mac("remove", "tool", "--yes", "--no-bootstrap", "init")
	c.exit(0)
	c.has("remove init; remove initdep (a dependency that no tool needs)")
	c.lacks("stays: no other tool needs it")
	c.check("macos.toml is as before", catT(c.values) == before)
	c.check("the file of init is gone", !exists(c.home+"/.config/init/initrc"))
	c.check("the file of initdep is gone", !exists(c.home+"/.config/initdep/dep.txt"))
}

// caseMacUnneeded: the table of initdep stays with its file, and one line
// names it.
func caseMacUnneeded(c *mcase) {
	c.useConfig("dep")
	c.runReal()
	c.commitConfig()
	before := catT(c.values)
	c.mac("remove", "tool", "--yes", "--no-bootstrap", "init")
	c.exit(0)
	c.has("initdep stays: no other tool needs it - run bootstrap mac remove tool initdep to remove it")
	c.check("only the table of init is gone", catT(c.values) == strings.Replace(before, "[tools.init]\n\n", "", 1))
	c.check("the file of initdep stays", isFile(c.home+"/.config/initdep/dep.txt"))
}

// caseMacMigrateToolStep: a sync finished, then the catalog gives a tool step
// for opt. mac migrate runs the step, and the dry run of its plan reads the
// planned manifest with the new version row, not the manifest of the cache,
// so it does not stop on the step that it ran. Also with the package scan.
func caseMacMigrateToolStep(c *mcase) {
	c.useConfig("ok")
	c.caseTree(scriptsTree)
	c.runReal()
	c.exit(0)
	c.commitConfig()
	c.check("the manifest has opt at version 1", hasLine(c.manifest, "#version\topt\t1"))
	toml := filepath.Join(c.work, "tools/opt/tools.toml")
	c.write(toml, "version = 2\n"+catT(toml))
	step := filepath.Join(c.work, "tools/opt/migrations/2.py")
	c.write(step, harness.Lines(
		"#!/usr/bin/env python3",
		"import os, sys",
		"sys.path.insert(0, os.path.join(os.environ['BOOTSTRAP_CLONE'], 'repo', 'migrations'))",
		"import _migrate",
		"_migrate.finish()",
	))
	c.chmod(step, 0o755)
	c.fakePackages(false)
	c.mac("migrate", "--dry-run", "--no-bootstrap")
	c.exit(0)
	c.lacks("did not run")
	c.mac("migrate", "--yes", "--no-bootstrap")
	c.exit(0)
	c.lacks("did not run")
	c.check("the manifest has opt at version 2", hasLine(c.manifest, "#version\topt\t2"))
	c.commitConfig()
	c.runDry()
	c.exit(0)
}

// caseMacRemoveKeep: a removal script that needs a decision stops mac
// remove tool with code 6 and writes nothing (D73); the keep answer in
// macos.toml, not committed, then lets it finish (D75).
func caseMacRemoveKeep(c *mcase) {
	c.useConfig("ok")
	c.caseTree(func(c *mcase) {
		scriptsTree(c)
		script := filepath.Join(c.work, "tools/opt/migrations/remove.py")
		c.write(script, harness.Lines(
			"#!/usr/bin/env python3",
			"import os, sys",
			"sys.path.insert(0, os.path.join(os.environ['BOOTSTRAP_CLONE'], 'repo', 'migrations'))",
			"import _migrate",
			"_migrate.item('opt-remove-probe', 'macos.toml', 'keep it?')",
			"_migrate.finish()",
		))
		if err := os.Chmod(script, 0o755); err != nil {
			c.t.Fatal(err)
		}
	})
	c.runReal()
	c.commitConfig()
	c.mac("remove", "tool", "--yes", "--no-bootstrap", "opt")
	c.exit(6)
	c.has("### opt-remove-probe")
	c.check("the stop writes nothing: opt stays selected", hasStr(c.values, "[tools.opt]"))
	c.check("the stop writes nothing: the config folder is clean", c.git("-C", c.cfg, "status", "--porcelain") == "")
	c.execIn(c.cfg, harness.SetEnv(c.env, "BOOTSTRAP_CLONE="+c.clone), harness.Bin, "toml", "set", "macos.toml", "migrations.keep", `["opt-remove-probe"]`)
	c.exit(0)
	c.mac("remove", "tool", "--yes", "--no-bootstrap", "opt")
	c.exit(0)
	c.check("opt is not selected", !hasStr(c.values, "[tools.opt]"))
	c.check("the answer stays", hasStr(c.values, "opt-remove-probe"))
}

func caseMacRemoveRefused(c *mcase) {
	c.useConfig("ok")
	c.mac("remove", "tool", "--yes", "--no-bootstrap", "mise")
	c.exit(2)
	c.has("mise is required by the base pack, so mac remove cannot remove it")
	c.mac("remove", "tool", "--yes", "--no-bootstrap", "merger")
	c.exit(2)
	c.has("merger is not selected")
	c.useConfig("dep")
	c.mac("remove", "tool", "--yes", "--no-bootstrap", "initdep")
	c.exit(2)
	c.has("initdep is needed by init - remove init first")
	c.check("the table of initdep stays", hasLine(c.values, "[tools.initdep]"))
}

// caseMacOldGrammar: the grammar without a kind word stops with code 2 and
// the hint of the new form.
func caseMacOldGrammar(c *mcase) {
	c.useConfig("ok")
	c.mac("add", "--yes", "--no-bootstrap", "merger")
	c.exit(2)
	c.has("mac add needs the kind word tool or pack before the names - use: bootstrap mac add tool merger")
	c.mac("remove", "--yes", "--no-bootstrap", "opt")
	c.exit(2)
	c.has("mac remove needs the kind word tool before the names - use: bootstrap mac remove tool opt")
	c.mac("replace", "--yes", "--no-bootstrap", "opt", "merger")
	c.exit(2)
	c.has("mac replace needs the kind word tool before the names - use: bootstrap mac replace tool opt merger")
	c.check("macos.toml is unchanged", cmpFiles(fixtures+"/config/ok/macos.toml", c.values))
}

// caseMacAddFails: a sync that fails after add tool puts macos.toml back.
func caseMacAddFails(c *mcase) {
	c.useConfig("mise-user")
	before := catT(c.values)
	c.touch(c.home + "/.after-fail")
	c.mac("add", "tool", "--yes", "--no-bootstrap", "scripted")
	c.exit(2)
	c.has("scripted/scripts/after failed with exit code 1")
	c.has("Put back macos.toml as it was before the command")
	c.check("macos.toml is as it was", catT(c.values) == before)
}

func caseMacReplaceRefused(c *mcase) {
	c.useConfig("ok")
	c.mac("replace", "tool", "--yes", "--no-bootstrap", "opt", "merger")
	c.exit(2)
	c.has("mac replace works only between two tools with the same parent")
}

// ---- the entry task updateall:configs ---------------------------------------

// entrySetup is entry_setup: the origin, and an empty macos.toml.
func (c *mcase) entrySetup() {
	c.setEnv("BOOTSTRAP_URL="+entryURL, "_UPDATEALL_CONFIGS_RUNNING", "BOOTSTRAP_CLONE")
	c.repo = c.cache + "/repo"
	c.lock = c.cache + "/lock"
	c.oldCache = c.xdgCache + "/macos-setup"
	c.valuesFile()
}

// entryRun runs the entry task directly, from the case folder. `mise x`
// puts uv and the latest Python on PATH for the shebang of the task.
func (c *mcase) entryRun(args ...string) {
	c.execIn(c.dir, c.env, append(entryCmd(), args...)...)
}

// entryCmd is the command that runs the entry task directly, with uv on
// PATH.
func entryCmd() []string {
	return []string{"mise", "x", "uv@latest", "python@latest", "--", entryTask}
}
func (c *mcase) entryReal() { c.entryRun("--no-bootstrap") }
func (c *mcase) entryDry()  { c.entryRun("--dry-run", "--no-bootstrap") }

// entryMise runs the same task under `mise run`, with the tasks of the tool
// in the temporary $XDG_CONFIG_HOME/mise/tasks/.
func (c *mcase) entryMise(args ...string) {
	c.execIn(c.dir, c.env, append([]string{"mise", "run", "updateall:configs"}, args...)...)
}

// entryOrigin is entry_origin: an origin of this case only, a commit of the
// entry tree after <change> changed it in c.work.
func (c *mcase) entryOrigin(change func(c *mcase)) {
	c.work = c.dir + "/src"
	c.git("clone", "--quiet", "--", entrySrc, c.work)
	if change != nil {
		change(c)
	}
	c.git("-C", c.work, "add", "-A")
	c.git("-C", c.work, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "case")
	c.git("clone", "--quiet", "--bare", "--", c.work, c.dir+"/origin.git")
	c.setEnv("BOOTSTRAP_URL=file://" + c.dir + "/origin.git")
}

// noLeftovers: no lock, and no bootstrap-* temporary copy in TMPDIR.
func (c *mcase) noLeftovers() bool {
	if exists(c.lock) {
		return false
	}
	ents, _ := os.ReadDir(c.tmpdir)
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), "bootstrap-") {
			return false
		}
	}
	return true
}

// startHolder starts `sleep 60`, a live process that holds a lock. The test
// kills it at its end.
func (c *mcase) startHolder() *exec.Cmd {
	h := exec.Command("sleep", "60")
	if err := h.Start(); err != nil {
		c.t.Fatal(err)
	}
	c.t.Cleanup(func() { _ = h.Process.Kill(); _ = h.Wait() })
	return h
}

func caseEntryCloneFirst(c *mcase) {
	c.entrySetup()
	c.entryReal()
	c.exit(0)
	c.has("Cloning into " + c.repo)
	head, _ := gitCmd(c.env, c.dir, "-C", c.repo, "rev-parse", "HEAD")
	c.check("the clone is at the origin commit", head == entryHead)
	c.check("no lock, no temp copy", c.noLeftovers())
}

func caseEntryCloneRefresh(c *mcase) {
	c.entrySetup()
	c.entryOrigin(nil)
	c.entryReal()
	c.exit(0)
	harness.AppendFile(c.t, c.repo+"/macos/packs.toml", "# local edit\n")
	c.write(c.repo+"/untracked.txt", "untracked\n")
	harness.AppendFile(c.t, c.work+"/macos/tools/core/files/.config/core/plain.txt", "new line\n")
	c.git("-C", c.work, "commit", "--quiet", "--no-verify", "-am", "new origin commit")
	c.git("-C", c.dir+"/origin.git", "fetch", "--quiet", "--", c.work, "main:main")
	c.entryReal()
	c.exit(0)
	head, _ := gitCmd(c.env, c.dir, "-C", c.repo, "rev-parse", "HEAD")
	want, _ := gitCmd(c.env, c.dir, "-C", c.work, "rev-parse", "HEAD")
	c.check("the clone is at the new commit", head == want)
	c.check("the local edit is reset", cmpFiles(c.repo+"/macos/packs.toml", c.work+"/macos/packs.toml"))
	c.check("the untracked file is removed", !exists(c.repo+"/untracked.txt"))
	c.check("the new commit is rendered", hasLine(c.home+"/.config/core/plain.txt", "new line"))
}

func caseEntryCloneOtherOrigin(c *mcase) {
	c.entrySetup()
	c.git("clone", "--quiet", "--", entryURL, c.repo)
	c.git("-C", c.repo, "config", "remote.origin.url", "file://"+c.dir+"/other.git")
	c.entryReal()
	c.exit(0)
	c.has("has the origin 'file://" + c.dir + "/other.git', not " + entryURL + " - cloning again")
	url, _ := gitCmd(c.env, c.dir, "-C", c.repo, "config", "--get", "remote.origin.url")
	c.check("the origin is the URL", url == entryURL)
}

// caseEntryCloneSSHHTTPS: insteadOf sends both forms to the local origin, so
// no case needs the network.
func caseEntryCloneSSHHTTPS(c *mcase) {
	c.entrySetup()
	c.git("clone", "--quiet", "--", entryURL, c.repo)
	c.git("-C", c.repo, "config", "remote.origin.url", "git@github.com:virajp/bootstrap.git")
	gc := harness.GetEnv(c.env, "GIT_CONFIG_GLOBAL")
	for _, from := range []string{"https://github.com/virajp/bootstrap.git", "git@github.com:virajp/bootstrap.git"} {
		c.git("config", "--file", gc, "--add", "url."+entryURL+".insteadOf", from)
	}
	c.setEnv("BOOTSTRAP_URL=https://github.com/virajp/bootstrap.git")
	c.entryReal()
	c.exit(0)
	c.lacks("cloning again")
}

func caseEntryCloneNotGit(c *mcase) {
	c.entrySetup()
	c.write(c.repo+"/keep.txt", "keep\n")
	c.entryReal()
	c.exit(2)
	c.has("is not a git clone and not empty")
	ents, _ := os.ReadDir(c.repo)
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	c.check("the folder is unchanged", strings.Join(names, "\n") == "keep.txt")
	c.file(c.repo+"/keep.txt", "keep")
}

func caseEntryCloneFails(c *mcase) {
	c.entrySetup()
	c.setEnv("BOOTSTRAP_URL=file://" + c.dir + "/missing.git")
	c.entryReal()
	c.exit(5)
	c.has("Cannot clone")
}

// caseEntryVerbose: without --verbose only the changes print. The entry task
// consumes the flag: it exports BOOTSTRAP_VERBOSE=1 and does not pass the
// flag to the engine.
func caseEntryVerbose(c *mcase) {
	c.entrySetup()
	c.setEnv("BOOTSTRAP_VERBOSE", "FORCE_COLOR", "NO_COLOR")
	c.entryReal()
	c.exit(0)
	c.has("new ~/.config/core/plain.txt")
	c.lacks("unchanged  ")
	c.entryRun("--verbose", "--no-bootstrap")
	c.exit(0)
	c.has("unchanged  ~/.config/core/plain.txt")
	c.lacks("unknown")
	c.has("Synced: no file changed")
	c.lacks("| Total ")
}

// entryFakeMise puts a fake mise first on PATH, without BOOTSTRAP_BIN: it
// records `mise upgrade` in upgrade.log and exits with UPGRADE_FAIL, else 0,
// and `mise which bootstrap` gives the engine of the test. It passes each
// other call to the mise shim. It returns the path of the log.
func (c *mcase) entryFakeMise() string {
	bin := filepath.Join(c.dir, "fake", ".local", "bin")
	log := filepath.Join(c.dir, "upgrade.log")
	harness.WriteFile(c.t, filepath.Join(bin, "mise"), `#!/usr/bin/env bash
if [[ ${1:-} == upgrade ]]; then
  printf '%s\n' "$*" >> "$UPGRADE_LOG"
  exit "${UPGRADE_FAIL:-0}"
fi
if [[ ${1:-} == which && ${2:-} == bootstrap ]]; then
  printf '%s\n' "$ENGINE"
  exit 0
fi
exec "$HARNESS_SHIM" "$@"
`)
	if err := os.Chmod(filepath.Join(bin, "mise"), 0o755); err != nil {
		c.t.Fatal(err)
	}
	c.prependPath(bin)
	c.setEnv("BOOTSTRAP_BIN", "ENGINE="+harness.Bin, "UPGRADE_LOG="+log,
		"HARNESS_SHIM="+filepath.Join(harness.ShimDir, "mise"))
	return log
}

func caseEntryUpgrade(c *mcase) {
	c.entrySetup()
	log := c.entryFakeMise()
	c.entryReal()
	c.exit(0)
	c.check("one upgrade before the sync", catT(log) == "upgrade --yes --inactive github:virajp/bootstrap")
	c.has("Upgrading the bootstrap engine ...")
	c.has("done: 5/5 files in sync")
}

func caseEntryUpgradeFails(c *mcase) {
	c.entrySetup()
	c.entryFakeMise()
	c.setEnv("UPGRADE_FAIL=1")
	c.entryReal()
	c.exit(0)
	c.has("mise upgrade failed (exit 1): the sync runs with the installed engine")
	c.has("done: 5/5 files in sync")
}

// caseEntryMigrate: --migrate upgrades the engine, then runs mac migrate with
// the other flags, and no sync.
func caseEntryMigrate(c *mcase) {
	c.entrySetup()
	log := c.entryFakeMise()
	engine := filepath.Join(c.dir, "engine")
	harness.WriteFile(c.t, engine, "#!/usr/bin/env bash\necho \"engine: $*\"\nexit 6\n")
	if err := os.Chmod(engine, 0o755); err != nil {
		c.t.Fatal(err)
	}
	c.setEnv("ENGINE=" + engine)
	c.entryRun("--migrate", "--dry-run")
	c.exit(6)
	c.check("one upgrade before the migrate", catT(log) == "upgrade --yes --inactive github:virajp/bootstrap")
	c.has("engine: mac migrate --dry-run")
	c.lacks("engine: mac sync")
}

// updateallTask copies the task updateall and its library into the case, and
// gives the path of the task. The weekly stamp of the copy is weekly.stamp of
// the case folder, not the one of this Mac.
func (c *mcase) updateallTask() string {
	c.t.Helper()
	task := filepath.Join(c.dir, "updateall.py")
	for src, dst := range map[string]string{"updateall.py": task, "helpers.py": c.home + "/.config/mise/tasks/_scripts/helpers.py"} {
		if err := copyFile(filepath.Join(entryTool, "tasks", src), dst); err != nil {
			c.t.Fatal(err)
		}
	}
	const stamp = `"/tmp/mise-updateall-weekly.stamp"`
	text := harness.ReadFile(task)
	if !strings.Contains(text, stamp) {
		c.t.Fatal("updateall.py does not name the stamp " + stamp)
	}
	c.write(task, strings.Replace(text, stamp, strconv.Quote(c.dir+"/weekly.stamp"), 1))
	c.chmod(task, 0o755)
	return task
}

// caseUpdateallMigrate: updateall runs `updateall:configs --migrate` before
// vorssaint:backup and the sync, only on a terminal. A fake mise logs each
// call, gives the code MIGRATE_RC to the migrate, and stops updateall at the
// sync with code 3. `script` gives the terminal.
func caseUpdateallMigrate(c *mcase) {
	bin := filepath.Join(c.dir, "fake", ".local", "bin")
	log := filepath.Join(c.dir, "mise.log")
	harness.WriteFile(c.t, filepath.Join(bin, "mise"), `#!/usr/bin/env bash
case "$*" in
  "x uv@latest"*) exec "$HARNESS_SHIM" "$@" ;;
esac
printf '%s\n' "$*" >> "$MISE_LOG"
case "$*" in
  "run updateall:configs --migrate") exit "${MIGRATE_RC:-0}" ;;
  "run updateall:configs") exit 3 ;;
esac
exit 0
`)
	if err := os.Chmod(filepath.Join(bin, "mise"), 0o755); err != nil {
		c.t.Fatal(err)
	}
	c.prependPath(bin)
	c.setEnv("MISE_LOG="+log, "HARNESS_SHIM="+filepath.Join(harness.ShimDir, "mise"), "XDG_STATE_HOME="+c.dir+"/state")
	// With this marker and no weekly stamp, the weekly backup runs.
	c.write(c.dir+"/state/mise-updateall/defaults-applied", "")
	task := c.updateallTask()
	run := []string{"mise", "x", "uv@latest", "python@latest", "--", task}
	const (
		update  = "self-update --yes"
		migrate = "run updateall:configs --migrate"
		backup  = "tasks info vorssaint:backup\nrun vorssaint:backup"
		sync    = "run updateall:configs"
	)
	step := func(name string, code int, want ...string) {
		c.t.Helper()
		c.exit(code)
		got := catT(log)
		c.check(name+": the calls of mise", got == strings.Join(want, "\n"))
		_ = os.Remove(log)
	}

	c.execIn(c.dir, c.env, run...)
	step("no terminal", 3, update, backup, sync)
	c.lacks("Migrating the Mac setup")

	if _, err := exec.LookPath("script"); err != nil {
		c.t.Log("skip the terminal steps: script is not on PATH")
		return
	}
	tty := append([]string{"script", "-q", "/dev/null"}, run...)
	c.execIn(c.dir, c.env, tty...)
	step("migrate exit 0", 3, update, migrate, backup, sync)
	c.has("Migrating the Mac setup")

	c.setEnv("MIGRATE_RC=2")
	c.execIn(c.dir, c.env, tty...)
	step("migrate exit 2", 3, update, migrate, backup, sync)
	c.has("bootstrap mac migrate failed (exit 2)")

	c.setEnv("MIGRATE_RC=4")
	c.execIn(c.dir, c.env, tty...)
	step("migrate exit 4", 4, update, migrate)

	c.setEnv("MIGRATE_RC=6")
	c.execIn(c.dir, c.env, tty...)
	step("migrate exit 6", 6, update, migrate)
	c.has("a migration step needs a decision")
}

func caseEntryLockWait(c *mcase) {
	c.entrySetup()
	c.mkdir(c.lock)
	holder := c.startHolder()
	pid := strconv.Itoa(holder.Process.Pid)
	c.write(c.lock+"/pid", pid+"\n")
	line := "Waiting for another sync (pid " + pid + ")"
	c.runs++
	c.log = filepath.Join(c.dir, fmt.Sprintf("run-%d.txt", c.runs))
	f, err := os.Create(c.log)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	runner := exec.Command(entryCmd()[0], append(entryCmd()[1:], "--no-bootstrap")...)
	runner.Dir = c.dir
	runner.Env = c.env
	runner.Stdout, runner.Stderr = f, f
	if err := runner.Start(); err != nil {
		c.t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- runner.Wait() }()
	for i := 0; i < 30 && !strings.Contains(harness.ReadFile(c.log), line); i++ {
		time.Sleep(time.Second)
	}
	c.has(line)
	var werr error
	alive := true
	select {
	case werr = <-done:
		alive = false
	default:
	}
	c.check("the run waits while the holder lives", alive)
	c.check("nothing written while waiting", !exists(c.home+"/.config"))
	_ = holder.Process.Kill()
	_ = holder.Wait()
	if alive {
		select {
		case werr = <-done:
		case <-time.After(60 * time.Second):
			_ = runner.Process.Kill()
			werr = <-done
		}
	}
	c.rc = 0
	if werr != nil {
		c.rc = 1
		if ee, ok := werr.(*exec.ExitError); ok {
			c.rc = ee.ExitCode()
		}
	}
	c.exit(0)
	c.check("values.txt written after the takeover", isFile(c.home+"/.config/core/values.txt"))
}

func caseEntryLockDead(c *mcase) {
	c.entrySetup()
	dead := exec.Command("true")
	if err := dead.Run(); err != nil {
		c.t.Fatal(err)
	}
	c.write(c.lock+"/pid", strconv.Itoa(dead.Process.Pid)+"\n")
	c.entryReal()
	c.exit(0)
	c.lacks("Waiting for another sync")
}

// caseEntryBadVersion: the engine reads cli/VERSION of the clone, its
// minimum version. A value that is not MAJOR.MINOR.PATCH stops it.
func caseEntryBadVersion(c *mcase) {
	c.entrySetup()
	c.entryOrigin(func(c *mcase) { c.write(c.work+"/cli/VERSION", "v1.2\n") })
	c.entryReal()
	c.exit(5)
	c.has("cli/VERSION of the clone is not MAJOR.MINOR.PATCH ('v1.2')")
	c.check("no lock, no temp copy", c.noLeftovers())
}

func caseEntryUnknownFlag(c *mcase) {
	c.entrySetup()
	c.entryRun("--bogus")
	c.exit(2)
	c.has("unknown flag '--bogus'")
	c.check("no clone made", !exists(c.repo))
}

// wouldUpdate gives the would-update lines of the log.
func (c *mcase) wouldUpdate() string {
	var out []string
	for _, l := range lines(c.log) {
		if strings.HasPrefix(l, "bootstrap: would update ") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// caseEntryMiseRun: the same dry run directly and under `mise run`. Only
// the would-update lines: `mise run` starts the task in another folder, and
// the line of bootstrap_commit shows macos.toml relative to that folder.
func caseEntryMiseRun(c *mcase) {
	tasks := c.xdgCfg + "/mise/tasks"
	c.entrySetup()
	c.entryDry()
	c.exit(0)
	a := c.wouldUpdate()
	if err := copyFile(entryTask, tasks+"/updateall/configs/_default.py"); err != nil {
		c.t.Fatal(err)
	}
	c.entryMise("--dry-run", "--no-bootstrap")
	c.exit(0)
	b := c.wouldUpdate()
	c.check("mise run prints the same would-update lines", a != "" && a == b)
	c.entryMise("--bogus")
	c.check(fmt.Sprintf("mise run rejects an unknown flag itself (exit %d)", c.rc), c.rc != 0)
}

func caseEntryNested(c *mcase) {
	c.entrySetup()
	c.setEnv("_UPDATEALL_CONFIGS_RUNNING=1")
	c.entryReal()
	c.exit(2)
	c.has("a nested run is refused")
	c.check("no clone made", !exists(c.repo))
}

// caseEntryLegacyMove: the list of the old cache names a stale file, so its
// removal proves the move.
func caseEntryLegacyMove(c *mcase) {
	c.entrySetup()
	c.newHeaderFile(c.home+"/.config/old/stale.txt", "stale")
	c.write(c.oldCache+"/generated.txt", "core\t.config/old/stale.txt\n")
	c.entryReal()
	c.exit(0)
	c.check("the old Mac cache is removed", !exists(c.oldCache))
	c.check("the moved list is the manifest: its stale file is removed", !exists(c.home+"/.config/old/stale.txt"))
	c.check("the manifest exists", isFile(c.manifest))
}

// caseEntryLegacyKeepManifest: a dry run does not write the manifest, so its
// content is the kept one.
func caseEntryLegacyKeepManifest(c *mcase) {
	c.entrySetup()
	c.write(c.oldCache+"/generated.txt", "core\t.config/from-old\n")
	c.seedManifest("core\t.config/core/values.txt")
	c.entryDry()
	c.exit(0)
	c.file(c.manifest, "core\t.config/core/values.txt")
	c.check("the old Mac cache is removed", !exists(c.oldCache))
}

func caseEntryLegacyLive(c *mcase) {
	c.entrySetup()
	holder := c.startHolder()
	pid := strconv.Itoa(holder.Process.Pid)
	c.write(c.oldCache+"/lock/pid", pid+"\n")
	c.entryReal()
	c.exit(0)
	c.has("the old Mac sync runs (pid " + pid + "): keeping " + c.oldCache)
	c.check("the old Mac cache stays", isFile(c.oldCache+"/lock/pid"))
}

func caseEntryLeftovers(c *mcase) {
	c.entrySetup()
	c.entryReal()
	c.exit(0)
	c.check("after a real run: no lock, no temp copy", c.noLeftovers())
	c.entryDry()
	c.exit(0)
	c.check("after a dry run: no lock, no temp copy", c.noLeftovers())
	c.write(c.values, `colour = "blue"`+"\n"+catT(c.values)+"\n")
	c.entryReal()
	c.exit(2)
	c.has("colour is not a key of")
	c.check("after a bad macos.toml: no lock, no temp copy", c.noLeftovers())
}

// caseInitConfigRepo: mac migrate --config-repo writes the key config_repo, and
// the first setup links the files into the clone.
func caseInitConfigRepo(c *mcase) {
	c.useConfig("-")
	clone := filepath.Join(c.dir, "config-repo")
	c.mkdir(clone)
	c.mac("init", "--config-repo", clone, "--yes", "--no-bootstrap")
	c.exit(0)
	c.check("the key config_repo", hasLine(c.values, `config_repo = "`+clone+`"`))
	c.check("~/.config/mise is a link into the clone", linkOf(c.home+"/.config/mise") == clone+"/dotfiles/.config/mise")
}

// ---- the task upgrade:macos:download ------------------------------------------

// downloadRun runs the task upgrade:macos:download directly, with the Mac
// library in $HOME/.config/mise/tasks/_scripts/ and fake arch, softwareupdate
// and mas first on PATH. The fake arch exits ARCH_RC, and the fake
// softwareupdate exits ROSETTA_RC for --install-rosetta, else 0. Each call of
// softwareupdate and mas goes to calls.log. It returns the path of the log.
func (c *mcase) downloadRun(archRC, rosettaRC int) string {
	tasks := filepath.Join(harness.Root, "macos", "tools", "mise", "tasks")
	if err := copyFile(filepath.Join(tasks, "helpers.py"),
		filepath.Join(c.home, ".config", "mise", "tasks", "_scripts", "helpers.py")); err != nil {
		c.t.Fatal(err)
	}
	bin := filepath.Join(c.dir, "fake", "bin")
	log := filepath.Join(c.dir, "calls.log")
	c.write(bin+"/arch", harness.Lines("#!/bin/sh", `exit "$ARCH_RC"`))
	c.write(bin+"/softwareupdate", harness.Lines("#!/bin/sh",
		`echo "softwareupdate $*" >> "$CALLS_LOG"`,
		`if [ "$1" = --install-rosetta ]; then echo "Rosetta 2 update is not available"; exit "$ROSETTA_RC"; fi`))
	c.write(bin+"/mas", harness.Lines("#!/bin/sh", `echo "mas $*" >> "$CALLS_LOG"`))
	for _, f := range []string{"arch", "softwareupdate", "mas"} {
		c.chmod(filepath.Join(bin, f), 0o755)
	}
	c.prependPath(bin)
	c.setEnv("ARCH_RC="+strconv.Itoa(archRC), "ROSETTA_RC="+strconv.Itoa(rosettaRC), "CALLS_LOG="+log)
	c.execIn(c.dir, c.env, "mise", "x", "uv@latest", "python@latest", "--",
		filepath.Join(tasks, "upgrade-macos-download.py"))
	return log
}

// The calls of softwareupdate and mas, in order.
const (
	callRosetta  = "softwareupdate --install-rosetta --agree-to-license"
	callDownload = "softwareupdate --download --all"
	callMas      = "mas upgrade"
)

func caseDownloadRosettaCurrent(c *mcase) {
	log := c.downloadRun(0, 1)
	c.exit(0)
	c.has("Rosetta 2 update failed (exit 1): the task continues")
	c.check("the update of Rosetta, the downloads and mas upgrade run",
		catT(log) == strings.Join([]string{callRosetta, callDownload, callMas}, "\n"))
}

func caseDownloadRosettaMissing(c *mcase) {
	log := c.downloadRun(1, 0)
	c.exit(0)
	c.lacks("the task continues")
	c.check("the install of Rosetta, the downloads and mas upgrade run",
		catT(log) == strings.Join([]string{callRosetta, callDownload, callMas}, "\n"))
}

func caseDownloadRosettaFails(c *mcase) {
	log := c.downloadRun(1, 1)
	c.exit(1)
	c.check("only the install of Rosetta runs", catT(log) == callRosetta)
}

// The answer signed_in of the mas tool reaches the tasks as
// BOOTSTRAP_MAS_SIGNED_IN, which the mise env of the tool sets.
const masSkipped = `Skipping mas upgrade: no Apple ID is signed in (signed_in = "no" of [tools.mas])`

func caseDownloadSignedIn(c *mcase) {
	c.setEnv("BOOTSTRAP_MAS_SIGNED_IN=yes")
	log := c.downloadRun(0, 0)
	c.exit(0)
	c.lacks("no Apple ID is signed in")
	c.check("the update of Rosetta, the downloads and mas upgrade run",
		catT(log) == strings.Join([]string{callRosetta, callDownload, callMas}, "\n"))
}

func caseDownloadNotSignedIn(c *mcase) {
	c.setEnv("BOOTSTRAP_MAS_SIGNED_IN=no")
	log := c.downloadRun(0, 0)
	c.exit(0)
	c.has(masSkipped)
	c.check("mas upgrade does not run", catT(log) == strings.Join([]string{callRosetta, callDownload}, "\n"))
}

// ---- the task upgrade:brew ------------------------------------------------

// brewRun runs the task upgrade:brew of homebrew directly, with the Mac
// library in $HOME/.config/mise/tasks/_scripts/ and a fake brew first on
// PATH. Each call of brew goes to calls.log, and brew bundle install exits
// BUNDLE_RC, else 0. It returns the path of the log.
func (c *mcase) brewRun(signedIn string) string {
	tasks := filepath.Join(harness.Root, "macos", "tools", "mise", "tasks")
	if err := copyFile(filepath.Join(tasks, "helpers.py"),
		filepath.Join(c.home, ".config", "mise", "tasks", "_scripts", "helpers.py")); err != nil {
		c.t.Fatal(err)
	}
	bin := filepath.Join(c.dir, "fake", "bin")
	log := filepath.Join(c.dir, "calls.log")
	c.write(bin+"/brew", harness.Lines("#!/bin/sh", `echo "brew $*" >> "$CALLS_LOG"`,
		`if [ "$1 $2" = "bundle install" ]; then exit "${BUNDLE_RC:-0}"; fi`))
	c.chmod(filepath.Join(bin, "brew"), 0o755)
	c.prependPath(bin)
	c.setEnv("CALLS_LOG="+log, "BOOTSTRAP_MAS_SIGNED_IN="+signedIn)
	c.execIn(c.dir, c.env, "mise", "x", "uv@latest", "python@latest", "--",
		filepath.Join(harness.Root, "macos", "tools", "homebrew", "tasks", "upgrade-brew.py"))
	return log
}

// The bundle install of upgrade:brew, which installs the Brewfile.
func (c *mcase) brewInstalls(log string) {
	c.t.Helper()
	brewfile := filepath.Join(c.home, ".config", "brewfile")
	c.check("brew bundle install runs", slices.Contains(lines(log), "brew bundle install --upgrade --file "+brewfile))
}

func caseBrewSignedIn(c *mcase) {
	log := c.brewRun("yes")
	c.exit(0)
	c.lacks("no Apple ID is signed in")
	c.brewInstalls(log)
}

func caseBrewNotSignedIn(c *mcase) {
	log := c.brewRun("no")
	c.exit(0)
	c.has(`Skipping the App Store apps: no Apple ID is signed in (signed_in = "no" of [tools.mas])`)
	c.brewInstalls(log)
}

// A failed bundle install skips the cleanup, which uninstalls packages.
func caseBrewBundleFails(c *mcase) {
	c.setEnv("BUNDLE_RC=1")
	log := c.brewRun("yes")
	c.exit(1)
	c.brewInstalls(log)
	c.has("brew bundle install failed (exit 1)")
	c.check("no cleanup runs", !strings.Contains(catT(log), "bundle cleanup"))
}

func caseBrewCleanup(c *mcase) {
	log := c.brewRun("yes")
	c.exit(0)
	c.check("the cleanup runs", strings.Contains(catT(log), "brew bundle cleanup --force"))
}

// caseUpdateallBrewFails: exit 1 of upgrade:brew or upgrade:vscode does not
// stop updateall. The later steps run, and updateall exits 1 at the end. Another code stops it. A
// fake mise logs each call and gives BREW_RC to upgrade:brew, through a fake
// fnox, and VSCODE_RC to upgrade:vscode. The copy of the task has a new weekly stamp in the case folder, so no
// weekly step runs.
func caseUpdateallBrewFails(c *mcase) {
	bin := filepath.Join(c.dir, "fake", ".local", "bin")
	log := filepath.Join(c.dir, "mise.log")
	c.write(bin+"/mise", `#!/usr/bin/env bash
case "$*" in
  "x uv@latest"*) exec "$HARNESS_SHIM" "$@" ;;
esac
printf '%s\n' "$*" >> "$MISE_LOG"
case "$*" in
  "run upgrade:brew"*) exit "${BREW_RC:-0}" ;;
  "run upgrade:vscode") exit "${VSCODE_RC:-0}" ;;
esac
exit 0
`)
	c.write(bin+"/fnox", harness.Lines("#!/usr/bin/env bash",
		`while [[ "$1" != -- ]]; do shift; done`, `shift`, `exec "$@"`))
	for _, f := range []string{"mise", "fnox"} {
		c.chmod(filepath.Join(bin, f), 0o755)
	}
	c.prependPath(bin)
	c.setEnv("MISE_LOG="+log, "HARNESS_SHIM="+filepath.Join(harness.ShimDir, "mise"), "XDG_STATE_HOME="+c.dir+"/state")
	task := c.updateallTask()
	c.write(c.dir+"/weekly.stamp", "")
	run := func(rc string) []string {
		_ = os.Remove(log)
		c.setEnv("BREW_RC=" + rc)
		c.execIn(c.dir, c.env, "mise", "x", "uv@latest", "python@latest", "--", task)
		return lines(log)
	}
	const later, last = "bootstrap --skip macos-defaults,packages --yes", "run upgrade:macos:download"

	calls := run("0")
	c.exit(0)
	c.has("Setup complete!")
	c.check("exit 0: the later steps run", slices.Contains(calls, later) && slices.Contains(calls, last))

	calls = run("1")
	c.exit(1)
	c.has("upgrade:brew reported errors (exit 1)")
	c.lacks("Setup complete!")
	c.check("exit 1: the later steps run", slices.Contains(calls, later) && slices.Contains(calls, last))

	c.check("exit 1: upgrade:vscode runs after upgrade:brew",
		slices.Index(calls, "run upgrade:vscode") > slices.Index(calls, "run upgrade:brew"))

	c.setEnv("VSCODE_RC=1")
	calls = run("0")
	c.exit(1)
	c.has("upgrade:vscode reported errors (exit 1)")
	c.check("exit 1 of upgrade:vscode: the later steps run", slices.Contains(calls, later) && slices.Contains(calls, last))

	calls = run("130")
	c.exit(130)
	c.check("exit 130: no later step runs", !slices.Contains(calls, later) && !slices.Contains(calls, last))
}

// caseUpdateallTimes: on a terminal, each step of updateall that ran shows its
// time after its last command, and the end shows the total. Without a
// terminal, no line has a time. A fake mise names each call on stdout, gives
// the exit codes of the variables, and has no task cleanupDS. No weekly stamp
// is there, so the weekly steps run.
func caseUpdateallTimes(c *mcase) {
	bin := filepath.Join(c.dir, "fake", ".local", "bin")
	c.write(bin+"/mise", `#!/usr/bin/env bash
case "$*" in
  "x uv@latest"*) exec "$HARNESS_SHIM" "$@" ;;
  "tasks info cleanupDS") exit 1 ;;
esac
echo "ran: $*"
case "$*" in
  "run updateall:configs --migrate") exit "${MIGRATE_RC:-0}" ;;
  "run updateall:configs") exit "${CONFIGS_RC:-0}" ;;
  "run upgrade:brew"*) exit "${BREW_RC:-0}" ;;
  "run upgrade:vscode") exit "${VSCODE_RC:-0}" ;;
esac
exit 0
`)
	c.write(bin+"/fnox", harness.Lines("#!/usr/bin/env bash",
		`while [[ "$1" != -- ]]; do shift; done`, `shift`, `exec "$@"`))
	for _, f := range []string{"mise", "fnox"} {
		c.chmod(filepath.Join(bin, f), 0o755)
	}
	c.prependPath(bin)
	c.setEnv("HARNESS_SHIM="+filepath.Join(harness.ShimDir, "mise"), "XDG_STATE_HOME="+c.dir+"/state")
	c.write(c.dir+"/state/mise-updateall/defaults-applied", "")
	c.write(c.home+"/.config/dprint/dprint.jsonc", "{}\n")
	run := []string{"mise", "x", "uv@latest", "python@latest", "--", c.updateallTask()}
	const skipped = "Skipping cleanupDS: no such task (its tool is not selected)"
	// updateall runs the task with no weekly stamp, and gives its output without
	// the escape sequences, and each line with a time, which becomes T.
	updateall := func(args ...string) (text string, timed []string) {
		_ = os.Remove(c.dir + "/weekly.stamp")
		c.execIn(c.dir, c.env, args...)
		text = ansiRe.ReplaceAllString(harness.ReadFile(c.log), "")
		text = updateallTimeRe.ReplaceAllString(text, "(T$1)")
		for l := range strings.Lines(text) {
			if strings.Contains(l, "(T") {
				timed = append(timed, strings.TrimSuffix(l, "\n"))
			}
		}
		return text, timed
	}
	same := func(name string, got []string, want ...string) {
		c.t.Helper()
		if !slices.Equal(got, want) {
			c.t.Logf("the lines with a time:\n%s", strings.Join(got, "\n"))
		}
		c.check(name+": the lines with a time", slices.Equal(got, want))
	}

	text, timed := updateall(run...)
	c.exit(0)
	same("no terminal", timed)
	c.check("no terminal: no success line", !strings.Contains(text, "✅"))
	c.check("no terminal: the title of the end", strings.HasSuffix(text, "🚀 Setup complete!\n"))
	c.has(skipped)

	if _, err := exec.LookPath("script"); err != nil {
		c.t.Log("skip the terminal steps: script is not on PATH")
		return
	}
	tty := append([]string{"script", "-q", "/dev/null"}, run...)
	text, timed = updateall(tty...)
	c.exit(0)
	same("each step", timed,
		"✅ Upgrading MISE (T)",
		"✅ Migrating the Mac setup (T)",
		"✅ vorssaint:backup (T)",
		"✅ Rendering the Mac tools (T)",
		"✅ Install MISE tools (T)",
		"✅ Upgrading mise tools (T)",
		"✅ Pruning unused versions of tools (T)",
		"✅ Updating dprint plugins (T)",
		"✅ upgrade:brew (T)",
		"✅ upgrade:vscode (T)",
		"✅ Installing rest using mise (T)",
		"✅ Reshimming mise (T)",
		"✅ Running mise doctor (T)",
		"✅ upgrade:npm (T)",
		"✅ upgrade:ai (T)",
		"✅ Applying macOS system settings (T)",
		"✅ upgrade:power (T)",
		"✅ upgrade:macos:download (T)",
		"✅ tailscale:daemon (T)",
		"🚀 Setup complete! (T total)")
	c.has(skipped)
	c.check("the line of a step comes directly after its command", strings.Contains(text, harness.Lines(
		"ran: bootstrap --only macos-defaults,defaults --yes",
		"✅ Applying macOS system settings (T)",
		"ran: run upgrade:power",
		"✅ upgrade:power (T)")))

	c.setEnv("MIGRATE_RC=2", "CONFIGS_RC=1", "BREW_RC=1", "VSCODE_RC=1")
	text, timed = updateall(tty...)
	c.exit(1)
	same("each error that does not stop updateall", timed[:min(len(timed), 10)],
		"✅ Upgrading MISE (T)",
		"bootstrap mac migrate failed (exit 2): the sync examines the Mac setup next (T)",
		"✅ vorssaint:backup (T)",
		"🚫 updateall:configs reported errors (exit 1): see its output above (T)",
		"✅ Install MISE tools (T)",
		"✅ Upgrading mise tools (T)",
		"✅ Pruning unused versions of tools (T)",
		"✅ Updating dprint plugins (T)",
		"🚫 upgrade:brew reported errors (exit 1): see its output above (T)",
		"🚫 upgrade:vscode reported errors (exit 1): see its output above (T)")
	for _, name := range []string{"Migrating the Mac setup", "Rendering the Mac tools", "upgrade:brew", "upgrade:vscode"} {
		c.check("no success line names "+name, !strings.Contains(text, "✅ "+name))
	}
	c.check("exit 1: the last step has a time, and no end shows",
		len(timed) > 0 && timed[len(timed)-1] == "✅ tailscale:daemon (T)" && !strings.Contains(text, "Setup complete!"))

	c.setEnv("MIGRATE_RC=0", "CONFIGS_RC=3")
	_, timed = updateall(tty...)
	c.exit(3)
	same("an error that stops updateall", timed,
		"✅ Upgrading MISE (T)", "✅ Migrating the Mac setup (T)", "✅ vorssaint:backup (T)")
}

// updateallTimeRe is a time (took of helpers.py), or the total of the end.
var updateallTimeRe = regexp.MustCompile(`\((?:\d+\.\ds|\d+m \d+s|\d+h \d+m)( total)?\)`)

// caseUpdateallTook: took of helpers.py gives the values of TestTook of
// cli/internal/report.
func caseUpdateallTook(c *mcase) {
	c.updateallTask()
	probe := c.dir + "/took.py"
	c.write(probe, `#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.expanduser("~/.config/mise/tasks/_scripts"))
import helpers

for seconds in (0, 0.04, 12.46, 59.96, 60, 221.9, 3599.9, 3600, 3725):
  print(helpers.took(seconds))
`)
	c.chmod(probe, 0o755)
	c.execIn(c.dir, c.env, "mise", "x", "uv@latest", "python@latest", "--", probe)
	c.exit(0)
	c.check("the text of each time", strings.HasSuffix(harness.ReadFile(c.log), harness.Lines(
		"0.0s", "0.0s", "12.4s", "59.9s", "1m 0s", "3m 41s", "59m 59s", "1h 0m", "1h 2m")))
}
