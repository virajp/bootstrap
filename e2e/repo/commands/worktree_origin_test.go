package commands

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// git:worktree:create trusts and sets up a branch that exists only on origin
// only with consent (D7): --trust, or a yes to the question on a terminal.
// Without consent, it creates the worktree, runs neither step, and prints the
// two commands. A local branch still trusts and sets up with no question. A
// fake mise logs each trust and each setup call and runs the real mise for
// each other call.
func TestWorktreeFromOriginOnly(t *testing.T) {
	prepare := synced(func(c *rc.Case) int {
		origin := filepath.Join(c.Dir, "origin.git")
		other := filepath.Join(c.Dir, "other")
		git(c, c.Dir, "init", "--quiet", "--bare", "-b", "main", origin)
		git(c, c.Consumer, "remote", "add", "origin", origin)
		git(c, c.Consumer, "push", "--quiet", "--no-verify", "-u", "origin", "main")
		// A second clone pushes one branch for each case.
		git(c, c.Dir, "clone", "--quiet", origin, other)
		for _, b := range []string{"plain", "trusted", "trustnosetup", "nosetup", "ttyyes", "ttyno"} {
			git(c, other, "checkout", "--quiet", "-b", b, "main")
			git(c, other, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", b)
			git(c, other, "push", "--quiet", "--no-verify", "origin", b)
		}
		git(c, c.Consumer, "fetch", "--quiet", "origin")
		git(c, c.Consumer, "branch", "local", "main")
		return 0
	})
	rc.Run(t, rc.Spec{Name: "git:worktree:create, a branch only on origin", Values: devValues, Call: prepare,
		Check: func(c *rc.Case) {
			fake := filepath.Join(c.Dir, "fakebin")
			mkdir(c, fake)
			calls := filepath.Join(c.Dir, "mise-calls.log")
			writeScript(c, filepath.Join(fake, "mise"), `#!/bin/bash
if [ "${1:-}" = trust ]; then
  echo "trust $PWD" >> `+shellQ(calls)+`
  exit 0
fi
if [ "${1:-}" = run ] && [ "${2:-}" = --cd ] && [ "${4:-}" = git:worktree:setup ]; then
  echo "setup $3" >> `+shellQ(calls)+`
  exit 0
fi
exec `+shellQ(harness.RealMise)+` "$@"
`)
			// count gives the number of trust and setup lines of the calls
			// log, and empties it for the next run.
			count := func() (trust, setup int) {
				for _, l := range strings.Split(harness.ReadFile(calls), "\n") {
					switch {
					case strings.HasPrefix(l, "trust "):
						trust++
					case strings.HasPrefix(l, "setup "):
						setup++
					}
				}
				_ = os.Remove(calls)
				return trust, setup
			}

			got := gitTaskPath(c, fake, "git:worktree:create", "plain")
			trust, setup := count()
			c.CheckThat("no terminal: exits 0", got == 0)
			c.CheckThat("no terminal: the worktree exists", isDir(c.Path(".worktrees/plain")))
			c.CheckThat("no terminal: plain tracks origin/plain",
				plainGit(c.Consumer, "rev-parse", "--abbrev-ref", "plain@{upstream}") == "origin/plain")
			c.CheckThat("no terminal: no trust and no setup", trust == 0 && setup == 0)
			c.CheckThat("no terminal: the skip line", c.LogHas("Skipped mise trust and git:worktree:setup"))
			c.CheckThat("no terminal: the trust command", c.LogHas("mise -C "))
			c.CheckThat("no terminal: the setup command", c.LogHas("mise run --cd "))
			c.CheckThat("no terminal: no question", c.LogLacks("[y/N]"))
			c.CheckThat("no terminal: no other warning", c.LogLacks("which another person can push"))

			got = gitTaskPath(c, fake, "git:worktree:create", "trusted", "--trust")
			trust, setup = count()
			c.CheckThat("--trust: exits 0", got == 0)
			c.CheckThat("--trust: one trust and one setup", trust == 1 && setup == 1)
			c.CheckThat("--trust: the warning", c.LogHas("which another person can push"))
			c.CheckThat("--trust: no skip line", c.LogLacks("Skipped mise trust"))

			got = gitTaskPath(c, fake, "git:worktree:create", "trustnosetup", "--trust", "--no-setup")
			trust, setup = count()
			c.CheckThat("--trust --no-setup: exits 0", got == 0)
			c.CheckThat("--trust --no-setup: one trust and no setup", trust == 1 && setup == 0)

			got = gitTaskPath(c, fake, "git:worktree:create", "nosetup", "--no-setup")
			trust, setup = count()
			c.CheckThat("--no-setup: exits 0", got == 0)
			c.CheckThat("--no-setup: no trust and no setup", trust == 0 && setup == 0)
			c.CheckThat("--no-setup: the skip line names the trust", c.LogHas("Skipped mise trust"))
			c.CheckThat("--no-setup: the trust command", c.LogHas("mise -C "))
			checkLogLacks(c, "--no-setup: the skip lines", "git:worktree:setup")

			got = gitTaskPath(c, fake, "git:worktree:create", "local")
			trust, setup = count()
			c.CheckThat("local branch: exits 0", got == 0)
			c.CheckThat("local branch: one trust and one setup", trust == 1 && setup == 1)
			c.CheckThat("local branch: no question and no skip", c.LogLacks("[y/N]") && c.LogLacks("Skipped"))

			if _, err := exec.LookPath("script"); err != nil {
				c.T.Skip("no script command: the terminal cases need a pseudo-terminal")
			}
			got = scriptTaskPath(c, fake, "y\n", "git:worktree:create", "ttyyes")
			trust, setup = count()
			c.CheckThat("terminal yes: exits 0", got == 0)
			c.CheckThat("terminal yes: the question", c.LogHas("Trust the mise config of origin/ttyyes and run git:worktree:setup? [y/N]"))
			c.CheckThat("terminal yes: one trust and one setup", trust == 1 && setup == 1)

			got = scriptTaskPath(c, fake, "n\n", "git:worktree:create", "ttyno")
			trust, setup = count()
			c.CheckThat("terminal no: exits 0", got == 0)
			c.CheckThat("terminal no: the worktree exists", isDir(c.Path(".worktrees/ttyno")))
			c.CheckThat("terminal no: no trust and no setup", trust == 0 && setup == 0)
			c.CheckThat("terminal no: the trust command", c.LogHas("mise -C "))
			c.CheckThat("terminal no: the setup command", c.LogHas("mise run --cd "))
		}})
}

// scriptTaskPath runs `mise run <args>` as gitTaskPath does, under
// `script -q /dev/null`, which gives the task a pseudo-terminal. It types
// <answer> once the log shows the question: script sends an EOF to the
// terminal when its stdin ends, so a piped answer that comes before the
// question is lost. The stdin stays open until the run ends. The log gets the
// output.
func scriptTaskPath(c *rc.Case, dir, answer string, args ...string) int {
	env := harness.SetEnv(harness.Env(), "MISE_ENV", "MISE_ORIGINAL_CWD", "MISE_TASK_NAME", "MISE_TASK_DIR",
		"MISE_TASK_FILE", "MISE_CONFIG_ROOT", "FORCE_COLOR", "BOOTSTRAP_BIN="+harness.Bin, "MISE_PROJECT_ROOT="+c.Consumer)
	env = prependPath(env, dir)
	f, err := os.Create(c.Log)
	if err != nil {
		c.T.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	in, typer, err := os.Pipe()
	if err != nil {
		c.T.Fatal(err)
	}
	defer func() { _ = typer.Close() }()
	cmd := exec.Command("script", append([]string{"-q", "/dev/null", "mise", "run"}, args...)...)
	cmd.Dir = c.Consumer
	cmd.Env = env
	cmd.Stdin = in
	cmd.Stdout = f
	cmd.Stderr = f
	if err := cmd.Start(); err != nil {
		_ = in.Close()
		c.T.Fatal(err)
	}
	_ = in.Close()
	done := make(chan struct{})
	go func() {
		deadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(deadline) {
			select {
			case <-done:
				return
			case <-time.After(100 * time.Millisecond):
			}
			if strings.Contains(harness.ReadFile(c.Log), "[y/N]") {
				_, _ = typer.WriteString(answer)
				return
			}
		}
	}()
	err = cmd.Wait()
	close(done)
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return 127
}

// shellQ quotes <s> for bash.
func shellQ(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
