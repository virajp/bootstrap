package commands

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// In the paranoid mode of mise, each config file and each task file needs its
// own trust, and `mise trust` trusts one config file. git:worktree:create
// trusts each mise file of the worktree when no trusted path holds it, and it
// trusts no file of the main checkout. The real mise runs with its own state
// folder, so the trust of the user does not change.
func TestWorktreeParanoidTrust(t *testing.T) {
	prepare := synced(func(c *rc.Case) int {
		origin := filepath.Join(c.Dir, "origin.git")
		git(c, c.Dir, "init", "--quiet", "--bare", "-b", "main", origin)
		git(c, c.Consumer, "remote", "add", "origin", origin)
		git(c, c.Consumer, "push", "--quiet", "--no-verify", "-u", "origin", "main", "main:remote")
		git(c, c.Consumer, "fetch", "--quiet", "origin")
		return 0
	})
	rc.Run(t, rc.Spec{Name: "git:worktree:create, the paranoid mode of mise", Values: devValues, Call: prepare,
		Check: func(c *rc.Case) {
			env := harness.SetEnv(harness.Env(), "MISE_ORIGINAL_CWD", "MISE_TASK_NAME", "MISE_TASK_DIR",
				"MISE_TASK_FILE", "MISE_CONFIG_ROOT", "FORCE_COLOR", "BOOTSTRAP_BIN="+harness.Bin,
				"MISE_PROJECT_ROOT="+c.Consumer, "MISE_PARANOID=1", "MISE_TRUSTED_CONFIG_PATHS=",
				"MISE_STATE_DIR="+filepath.Join(c.Dir, "mise-state"))
			mise := func(dir string, args ...string) (string, bool) {
				cmd := exec.Command(harness.RealMise, args...)
				cmd.Dir, cmd.Env = dir, env
				out, err := cmd.CombinedOutput()
				return string(out), err == nil
			}
			trustAll := func(dir string) {
				for _, f := range strings.Fields(plainGit(dir, "ls-files", "--", ".config/mise.toml", ".config/mise")) {
					if out, ok := mise(dir, "trust", f); !ok {
						c.T.Fatalf("mise trust %s: %s", f, out)
					}
				}
			}
			trustAll(c.Consumer)
			if out, ok := mise(c.Consumer, "tasks", "ls"); !ok {
				c.T.Fatalf("the main checkout is not trusted: %s", out)
			}
			create := func(args ...string) int {
				return run{dir: c.Consumer, env: env, trunc: true}.do(c,
					append([]string{"mise", "run", "git:worktree:create"}, args...)...)
			}

			got := create("work", "--no-setup")
			c.CheckThat("new branch: exits 0", got == 0)
			out, ok := mise(c.Path(".worktrees/work"), "tasks", "ls")
			c.CheckThat("new branch: mise trusts each file of the worktree: "+out, ok)

			got = create("remote", "--no-setup")
			c.CheckThat("no consent: exits 0", got == 0)
			c.CheckThat("no consent: the command for each file", c.LogHas("| xargs -0 -n 1 mise -C "))
			_, ok = mise(c.Path(".worktrees/remote"), "tasks", "ls")
			c.CheckThat("no consent: the worktree has no trust", !ok)
			var line string
			for _, l := range strings.Split(c.LogText(), "\n") {
				if i := strings.Index(l, "git -C "); i >= 0 && strings.Contains(l, "| xargs") {
					line = l[i:]
				}
			}
			cmd := exec.Command("bash", "-c", line)
			cmd.Dir, cmd.Env = c.Dir, env
			msg, err := cmd.CombinedOutput()
			c.CheckThat("no consent: the printed command runs: "+string(msg), line != "" && err == nil)
			out, ok = mise(c.Path(".worktrees/remote"), "tasks", "ls")
			c.CheckThat("no consent: the printed command trusts each file: "+out, ok)
		}})
}
