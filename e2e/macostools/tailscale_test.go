package macostools

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// The task upgrade:tailscale of the tailscale tool, with an outdated formula:
// it stops the service, upgrades the formula through Homebrew (D65; mise
// installs no Homebrew entry), cleans up and starts the service again. A
// fake brew, pgrep and mise log each call; the fake sudo runs its command.
func TestTailscaleUpgrade(t *testing.T) {
	t.Parallel()
	c := newCase(t, "tailscale upgrade")
	c.runReal()
	c.checkSyncExit()

	task := filepath.Join(c.home, ".config/mise/tasks/upgrade/tailscale.py")
	bin := filepath.Join(c.dir, "tailscale-bin")
	log := filepath.Join(c.dir, "tailscale.log")
	fakes := map[string]string{
		"brew":  "case \"$1\" in outdated) echo tailscale ;; esac",
		"sudo":  "exec \"$@\"",
		"pgrep": "exit 1",
		"mise":  "",
		// The task finds the keg from the tailscale of PATH: this one is no
		// keg, so the task never changes the owner of a keg of the Mac.
		"tailscale": "",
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
	cmd := harness.Cmd{Dir: c.dir, Env: harness.SetEnv(c.env, "PATH="+path),
		Args: append(python(t), "-B", task)}
	code, out := cmd.Run()
	c.check(code == 0, "the task exits 0", "the task exits "+strconv.Itoa(code)+"\n"+out)

	calls := harness.ReadFile(log)
	want := []string{
		"brew list --formulae tailscale",
		"brew outdated --formulae tailscale",
		"brew services stop tailscale",
		"brew upgrade --formula tailscale",
		"brew cleanup tailscale",
		"brew services start tailscale",
	}
	c.check(calls == strings.Join(want, "\n")+"\n", "the task upgrades the formula through Homebrew",
		"the calls differ\n"+calls+"\n"+out)
	c.check(!strings.Contains(calls, "mise "), "the task runs no mise", "the task runs mise\n"+calls)
}
