package macostools

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// The task upgrade:vscode of the visual-studio-code tool: one call of code
// installs each extension of the selected tools, with the trust of the macOS
// keychain. A failed code gives exit 1, and so does a missing code.
func TestUpgradeVSCode(t *testing.T) {
	t.Parallel()
	c := newCase(t, "upgrade vscode")
	harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), strings.Replace(harness.ReadFile(example),
		"[tools.visual-studio-code]\n", "[tools.visual-studio-code]\nextensions = [ \"own.extension\" ]\n", 1))
	c.commitConfig()
	c.runReal()
	c.checkSyncExit()
	task := filepath.Join(c.home, ".config/mise/tasks/upgrade/vscode.py")

	bin := filepath.Join(c.dir, "fake-bin")
	log := filepath.Join(c.dir, "code.log")
	harness.WriteFile(t, filepath.Join(bin, "code"), harness.Lines("#!/bin/sh",
		`echo "ca=$NODE_USE_SYSTEM_CA $*" >> "$CODE_LOG"`, `exit "$CODE_RC"`))
	if err := os.Chmod(filepath.Join(bin, "code"), 0o755); err != nil {
		t.Fatal(err)
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal(err)
	}
	run := func(path, rc string) (int, string) {
		_ = os.Remove(log)
		cmd := exec.Command(python, task)
		cmd.Dir = c.home
		cmd.Env = append(os.Environ(), "HOME="+c.home, "PATH="+path, "CODE_LOG="+log, "CODE_RC="+rc)
		out, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Fatal(err)
		}
		return cmd.ProcessState.ExitCode(), string(out)
	}

	code, out := run(bin+":/usr/bin:/bin", "0")
	c.check(code == 0, "exit 0", "not exit 0\n"+out)
	calls := strings.Split(strings.TrimSpace(harness.ReadFile(log)), "\n")
	c.check(len(calls) == 1 && strings.HasPrefix(calls[0], "ca=1 ") && strings.HasSuffix(calls[0], " --force"),
		"one call of code, with the keychain trust and --force", "wrong calls of code\n"+strings.Join(calls, "\n"))
	for _, id := range []string{"own.extension", "dprint.dprint", "bmalehorn.vscode-fish"} {
		c.check(strings.Count(calls[0], "--install-extension "+id+" ") == 1, "installs "+id, "no "+id+"\n"+calls[0])
	}

	code, out = run(bin+":/usr/bin:/bin", "3")
	c.check(code == 1 && strings.Contains(out, "code --install-extension failed (exit 3)"),
		"a failed code gives exit 1", "a failed code gives another result\n"+out)

	code, out = run("/usr/bin:/bin", "0")
	c.check(code == 1 && strings.Contains(out, "code is not on PATH"),
		"a missing code gives exit 1", "a missing code gives another result\n"+out)
}
