package macostools

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// The task vorssaint:backup of the vorssaint tool: it writes the own
// Vorssaint keys into the table [mise.bootstrap.macos.defaults."com.vorssaint.utils"]
// of macos.toml, and the next sync writes that table into conf.d/zz-macos/.
func TestVorssaintBackup(t *testing.T) {
	t.Parallel()
	c := newCase(t, "vorssaint backup")
	clone := c.withConfigRepo()
	// The sync stops on a change of the clone that is not committed.
	commitClone := func() {
		c.git("-C", clone, "add", "-A")
		c.git("-C", clone, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "config repo")
	}
	c.runReal()
	c.checkSyncExit()

	task := filepath.Join(c.home, ".config/mise/tasks/vorssaint/backup.py")
	fi, err := os.Stat(task)
	c.checkFile("the task vorssaint/backup.py has mode 755", err == nil && fi.Mode().Perm() == 0o755)
	c.checkFile("the task has the rendered skip list", strings.Contains(harness.ReadFile(task), `  "NS*",`))

	values := filepath.Join(c.config, "macos.toml")
	before, _ := os.Lstat(values)

	// The settings of Vorssaint: a changed key, two unchanged keys (one a
	// list in another order), a new key, a changed key with a dot, a key
	// that a default pattern skips, two values that mise cannot write and an
	// own state key.
	harness.WriteFile(t, filepath.Join(c.dir, "vorssaint.plist"), `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>appUpdatesCheckFrequency</key><string>weekly</string>
	<key>autoQuitEnabled</key><true/>
	<key>windowMaximizeExcludedApps</key><array><string>dev.warp.Warp-Stable</string><string>com.stablyai.orca</string></array>
	<key>dockPreviewEnabled</key><true/>
	<key>featureAvailable.dockPreview</key><true/>
	<key>clipboardHistoryWindowX</key><real>10.5</real>
	<key>hasOnboarded</key><true/>
	<key>shelfItems</key><data>AAEC</data>
	<key>keepAwakeSessionEnd</key><dict><key>a</key><integer>1</integer></dict>
	<key>myState</key><integer>7</integer>
</dict>
</plist>
`)
	bin := filepath.Join(c.dir, "fake-bin")
	harness.WriteFile(t, filepath.Join(bin, "defaults"),
		"#!/bin/sh\n[ \"$1 $2 $3\" = \"export com.vorssaint.utils -\" ] || exit 2\ncat '"+filepath.Join(c.dir, "vorssaint.plist")+"'\n")
	if err := os.Chmod(filepath.Join(bin, "defaults"), 0o755); err != nil {
		t.Fatal(err)
	}

	run := func() (int, string) {
		path := bin
		for _, e := range c.env {
			if v, ok := strings.CutPrefix(e, "PATH="); ok {
				path += ":" + v
			}
		}
		cmd := harness.Cmd{Dir: c.dir, Env: harness.SetEnv(c.env, "PATH="+path),
			Args: append(python(t), "-B", task)}
		return cmd.Run()
	}

	code, out := run()
	c.check(code == 0, "the task exits 0", "the task exits "+strconv.Itoa(code)+"\n"+out)
	text := harness.ReadFile(values)
	for _, line := range []string{
		`[mise.bootstrap.macos.defaults."com.vorssaint.utils"]`,
		`appUpdatesCheckFrequency = "weekly"`,
		`dockPreviewEnabled = true`,
		`"featureAvailable.dockPreview" = true`,
		`myState = 7`,
	} {
		c.check(hasLine(text, line), "macos.toml has "+line, "macos.toml has no "+line+"\n"+text)
	}
	for _, key := range []string{"autoQuitEnabled", "windowMaximizeExcludedApps", "clipboardHistoryWindowX", "hasOnboarded", "shelfItems", "keepAwakeSessionEnd"} {
		c.check(!strings.Contains(text, key), "macos.toml has no "+key, "macos.toml has "+key+"\n"+text)
	}
	c.check(strings.Contains(out, "new key dockPreviewEnabled = true"), "the task names the new key", "no new key line\n"+out)
	c.check(strings.Contains(out, "skipped shelfItems"), "the task names the data value", "no skip line\n"+out)
	after, _ := os.Lstat(values)
	c.checkFile("macos.toml keeps its file type", before != nil && after != nil && before.Mode().Type() == after.Mode().Type())

	// The comment is inside the table, right after its header.
	header := `[mise.bootstrap.macos.defaults."com.vorssaint.utils"]`
	comment := "# The own Vorssaint settings: the keys that differ from the vorssaint tool.\n" +
		"# The task vorssaint:backup writes this table again on each run.\n"
	c.check(strings.Contains(text, header+"\n"+comment) && strings.Count(text, comment) == 1,
		"the comment is right after the header", "the comment is not right after the header\n"+text)

	// A second run with the same settings changes nothing.
	code, out = run()
	c.check(code == 0 && harness.ReadFile(values) == text, "a second run changes nothing", "a second run changed macos.toml\n"+out)

	// The yq edit of bootstrap moves a comment above a header to above the
	// header of an empty table before it: the task puts the comment back.
	moved := strings.Replace(text, header+"\n"+comment, header+"\n", 1)
	moved = strings.Replace(moved, "[tools.vorssaint]\n", comment+"[tools.vorssaint]\n", 1)
	harness.WriteFile(t, values, moved)
	code, out = run()
	c.check(moved != text, "the comment moves", "the comment did not move")
	c.check(code == 0 && harness.ReadFile(values) == text, "the task puts a moved comment back", "the comment stays moved\n"+out+"\n"+harness.ReadFile(values))

	// A formatter (dprint) removes the blank line before the table and adds a
	// comment: the values stay the same, so the task changes nothing.
	formatted := strings.Replace(text, "\n\n"+header, "\n"+header, 1)
	formatted = strings.Replace(formatted, `"featureAvailable.dockPreview" = true`, "\"featureAvailable.dockPreview\" = true # own", 1)
	harness.WriteFile(t, values, formatted)
	code, out = run()
	c.check(formatted != text, "the format changes the text", "the format did not change the text")
	c.check(code == 0 && harness.ReadFile(values) == formatted, "a format change changes nothing", "the task wrote a format change\n"+out)
	text = formatted

	// The sync writes the own table into conf.d/zz-macos/.
	commitClone()
	c.runReal()
	c.checkSyncExit()
	own := harness.ReadFile(filepath.Join(c.home, ".config/mise/conf.d/zz-macos/mise.toml"))
	c.check(strings.Contains(own, "dockPreviewEnabled = true"), "zz-macos has the own key", "zz-macos has no own key\n"+own)

	// An own skip pattern removes the key from the table at the next run.
	harness.WriteFile(t, values, strings.Replace(text, "[tools.vorssaint]\n", "[tools.vorssaint]\nbackup_skip = [ \"myState\" ]\n", 1))
	commitClone()
	c.runReal()
	c.checkSyncExit()
	code, out = run()
	text = harness.ReadFile(values)
	c.check(code == 0 && !strings.Contains(text, "myState =") && strings.Contains(out, "removed myState"),
		"an own skip pattern removes the key", "the key stays\n"+out+"\n"+text)
	c.check(hasLine(text, `dockPreviewEnabled = true`), "the other keys stay", "a key is gone\n"+text)

	// With no settings (a new Mac), the task changes nothing.
	harness.WriteFile(t, filepath.Join(c.dir, "vorssaint.plist"), `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict/>
</plist>
`)
	code, out = run()
	c.check(code == 0 && harness.ReadFile(values) == text, "no settings change nothing", "no settings changed macos.toml\n"+out)
}

// python gives the command that runs the latest python of mise: python3 of
// PATH, else uv run --quiet --no-project python.
func python(t *testing.T) []string {
	t.Helper()
	if p, err := exec.LookPath("python3"); err == nil {
		return []string{p}
	}
	uv, err := exec.LookPath("uv")
	if err != nil {
		t.Fatal("the vorssaint backup case needs python3 or uv on PATH")
	}
	return []string{uv, "run", "--quiet", "--no-project", "python"}
}
