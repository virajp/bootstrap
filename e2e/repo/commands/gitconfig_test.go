package commands

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// code:git-config removes a forbidden key of the local git config on each git
// version (D1): an old git without `git config unset`, a key with two values,
// and the check without --fix.
func TestGitConfig(t *testing.T) {
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	// oldGit refuses `git config unset`, as git 2.45 does, and runs the real
	// git for each other call.
	oldGit := "#!/usr/bin/env bash\n" +
		"if [[ $1 == config && $2 == unset ]]; then\n" +
		"  echo \"error: unknown subcommand: 'unset'\" >&2\n" +
		"  exit 129\n" +
		"fi\n" +
		"exec '" + strings.ReplaceAll(realGit, "'", `'\''`) + "' \"$@\"\n"
	hasName := func(c *rc.Case) bool {
		return strings.Contains(plainGit(c.Consumer, "config", "--local", "--list"), "user.name=")
	}

	rc.Run(t, rc.Spec{Name: "code:git-config --fix with an old git", Values: devValues,
		Call: synced(func(c *rc.Case) int {
			fakeDir := filepath.Join(c.Dir, "oldgit")
			writeScript(c, filepath.Join(fakeDir, "git"), oldGit)
			git(c, c.Consumer, "config", "--local", "user.name", "Local Name")
			return gitTaskPath(c, fakeDir, "code:git-config", "--fix")
		}),
		Check: func(c *rc.Case) {
			c.CheckThat("code:git-config, old git: no user.name stays", !hasName(c))
		}})

	rc.Run(t, rc.Spec{Name: "code:git-config --fix with a key of two values", Values: devValues,
		Call: synced(func(c *rc.Case) int {
			git(c, c.Consumer, "config", "--local", "user.name", "First Name")
			git(c, c.Consumer, "config", "--local", "--add", "user.name", "Second Name")
			return gitTask(c, "code:git-config", "--fix")
		}),
		Check: func(c *rc.Case) {
			c.CheckThat("code:git-config, two values: no user.name stays", !hasName(c))
		}})

	rc.Run(t, rc.Spec{Name: "code:git-config without --fix", Values: devValues, Code: 1,
		Call: synced(func(c *rc.Case) int {
			git(c, c.Consumer, "config", "--local", "user.name", "Local Name")
			return gitTask(c, "code:git-config")
		}),
		Check: func(c *rc.Case) {
			c.CheckThat("code:git-config, check only: user.name stays", hasName(c))
		}})
}
