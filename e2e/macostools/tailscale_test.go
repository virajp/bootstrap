package macostools

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// The task upgrade:tailscale of the tailscale tool. With an outdated formula,
// it stops the service, gives each keg back to the user, upgrades the formula
// through Homebrew (D65; mise installs no Homebrew entry), cleans up and starts
// the service again. With a current formula, it gives back and removes only the
// old kegs, and does not touch the service. A fake brew, chown, pgrep and mise
// log each call. The fake brew refuses root, as Homebrew does: the fake sudo
// sets FAKE_ROOT, and only `brew services` accepts it.
func TestTailscaleUpgrade(t *testing.T) {
	t.Parallel()
	c := newCase(t, "tailscale upgrade")
	c.runReal()
	c.checkSyncExit()

	task := filepath.Join(c.home, ".config/mise/tasks/upgrade/tailscale.py")
	bin := filepath.Join(c.dir, "tailscale-bin")
	log := filepath.Join(c.dir, "tailscale.log")
	flag := filepath.Join(c.dir, "tailscale-outdated")
	root, err := filepath.EvalSymlinks(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	rack := filepath.Join(root, "brew/Cellar/tailscale")
	opt := filepath.Join(root, "brew/opt/tailscale")
	for _, v := range []string{"1.0.0", "1.1.0", "1.2.0"} {
		harness.WriteFile(t, filepath.Join(rack, v, "bin/tailscaled"), "")
	}
	if err := os.MkdirAll(filepath.Dir(opt), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(rack, "1.2.0"), opt); err != nil {
		t.Fatal(err)
	}
	fakes := map[string]string{
		"brew": "if [ -n \"$FAKE_ROOT\" ] && [ \"$1\" != services ]; then exit 1; fi\n" +
			"case \"$1\" in\n" +
			"outdated) if [ -e '" + flag + "' ]; then echo tailscale; fi ;;\n" +
			"--prefix) echo '" + opt + "' ;;\n" +
			"--cellar) echo '" + rack + "' ;;\n" +
			"esac",
		"sudo":  "FAKE_ROOT=1 exec \"$@\"",
		"chown": "",
		"pgrep": "",
		"mise":  "",
	}
	for name, body := range fakes {
		f := filepath.Join(bin, name)
		logLine := ""
		if name != "sudo" {
			logLine = "printf '%s %s\\n' \"" + name + "\" \"$*\" >> '" + log + "'\n"
		}
		harness.WriteFile(t, f, "#!/bin/sh\n"+logLine+body+"\n")
		if err := os.Chmod(f, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	path := bin
	for _, e := range c.env {
		if v, ok := strings.CutPrefix(e, "PATH="); ok {
			path += ":" + v
		}
	}
	uid := strconv.Itoa(os.Getuid())
	keg := func(v string) string { return filepath.Join(rack, v) }
	head := []string{
		"brew list --formulae tailscale",
		"brew --prefix tailscale",
		"brew --cellar tailscale",
		"brew outdated --formulae tailscale",
	}
	check := func(name string, want ...string) {
		if err := os.RemoveAll(log); err != nil {
			t.Fatal(err)
		}
		cmd := harness.Cmd{Dir: c.dir, Env: harness.SetEnv(c.env, "PATH="+path),
			Args: append(python(t), "-B", task)}
		code, out := cmd.Run()
		c.check(code == 0, name+": the task exits 0", name+": the task exits "+strconv.Itoa(code)+"\n"+out)
		calls := harness.ReadFile(log)
		all := append(append([]string{}, head...), want...)
		c.check(calls == strings.Join(all, "\n")+"\n", name+": the calls are correct",
			name+": the calls differ\n"+calls+"\n"+out)
	}

	check("current formula, old kegs",
		"chown -R "+uid+" "+keg("1.0.0")+" "+keg("1.1.0"),
		"brew cleanup tailscale",
		"pgrep -x tailscaled")

	harness.WriteFile(t, flag, "")
	check("outdated formula",
		"brew services stop tailscale",
		"chown -R "+uid+" "+keg("1.0.0")+" "+keg("1.1.0")+" "+keg("1.2.0"),
		"brew upgrade --formula tailscale",
		"brew cleanup tailscale",
		"brew services start tailscale")

	for _, f := range []string{flag, keg("1.0.0"), keg("1.1.0")} {
		if err := os.RemoveAll(f); err != nil {
			t.Fatal(err)
		}
	}
	check("current formula, no old keg", "pgrep -x tailscaled")
}
