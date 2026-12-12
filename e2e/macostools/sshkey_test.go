package macostools

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// The question script question-ssh-key of the git tool: it lists the keys of
// an SSH agent and of ~/.ssh/*.pub, one line `<key line><tab><label>` for
// each key, the keys that the forge knows first. It always exits 0.
func TestQuestionSSHKey(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"ssh-agent", "ssh-add", "ssh-keygen"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Skipf("%s is not on PATH", p)
		}
	}
	dir := harness.Dir(t)
	script := filepath.Join(harness.Root, "macos", "tools", "git", "scripts", "question-ssh-key")
	home := filepath.Join(dir, "home")
	keys := filepath.Join(dir, "keys")
	for _, d := range []string{filepath.Join(home, ".ssh"), keys} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	keygen := func(name, comment string) string {
		f := filepath.Join(keys, name)
		if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", comment, "-f", f).CombinedOutput(); err != nil {
			t.Fatalf("ssh-keygen: %v %s", err, out)
		}
		return strings.TrimSpace(harness.ReadFile(f + ".pub"))
	}
	inAgent := keygen("a", "agent key")
	onForge := keygen("b", "forge key")
	// ~/.ssh holds a copy of the agent key and the forge key, which no agent
	// holds.
	harness.WriteFile(t, filepath.Join(home, ".ssh", "a.pub"), inAgent+"\n")
	harness.WriteFile(t, filepath.Join(home, ".ssh", "b.pub"), onForge+"\n")

	// A short socket path: a unix socket path has a limit of about 100 bytes.
	sockDir, err := os.MkdirTemp("", "sk")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sock := filepath.Join(sockDir, "s")
	agent := exec.Command("ssh-agent", "-D", "-a", sock)
	if err := agent.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = agent.Process.Kill(); _ = agent.Wait() })
	var added bool
	for range 50 {
		add := exec.Command("ssh-add", filepath.Join(keys, "a"))
		add.Env = append(os.Environ(), "SSH_AUTH_SOCK="+sock)
		if add.Run() == nil {
			added = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !added {
		t.Fatal("ssh-add did not add the key to the scratch agent")
	}

	// A fake gh: the login u, and the forge key as the one auth key of u.
	bin := filepath.Join(dir, "bin")
	harness.WriteFile(t, filepath.Join(bin, "gh"), `#!/bin/sh
case "$*" in
  "api user --jq .login") echo u ;;
  "api users/u/keys --jq .[].key") echo '`+onForge+`' ;;
  *) exit 1 ;;
esac
`)
	if err := os.Chmod(filepath.Join(bin, "gh"), 0o755); err != nil {
		t.Fatal(err)
	}

	run := func(name string, env []string, args ...string) string {
		cmd := exec.Command(script, args...)
		cmd.Env = env
		out, err := cmd.Output()
		harness.Check(t, name+": exits 0", err == nil, "")
		return string(out)
	}
	path := "PATH=" + bin + ":" + os.Getenv("PATH")
	base := []string{"HOME=" + home, path}

	out := run("agent and files", append(base, "SSH_AUTH_SOCK="+sock), "github", "auth")
	want := onForge + "\tforge key · ssh-ed25519 · ~/.ssh/b.pub · on GitHub · not in an agent\n" +
		inAgent + "\tagent key · ssh-ed25519 · SSH_AUTH_SOCK, ~/.ssh/a.pub\n"
	harness.Check(t, "the forge key comes first, then the agent key with each source", out == want, "\n"+out)

	out = run("signing use", append(base, "SSH_AUTH_SOCK="+sock), "github", "signing")
	harness.Check(t, "a key that the forge does not know for the use has no mark",
		!strings.Contains(out, "on GitHub") && strings.Count(out, "\n") == 2, "\n"+out)

	empty := filepath.Join(dir, "empty")
	if err := os.MkdirAll(empty, 0o700); err != nil {
		t.Fatal(err)
	}
	out = run("no key", []string{"HOME=" + empty, path}, "github", "auth")
	harness.Check(t, "no agent and no key file print nothing", out == "", "\n"+out)

	out = run("wrong arguments", base, "forge", "x")
	harness.Check(t, "wrong arguments print nothing on stdout", out == "", "\n"+out)
}
