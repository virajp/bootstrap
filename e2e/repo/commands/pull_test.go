package commands

import (
	"path/filepath"
	"testing"

	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// pullOrigin gives the consumer a bare origin with main and develop, and a
// second clone of it at <dir>/other, as TestGitPull does.
func pullOrigin(c *rc.Case) (origin, other string) {
	origin = filepath.Join(c.Dir, "origin.git")
	other = filepath.Join(c.Dir, "other")
	git(c, c.Dir, "init", "--quiet", "--bare", "-b", "main", origin)
	git(c, c.Consumer, "remote", "add", "origin", origin)
	git(c, c.Consumer, "branch", "--force", "develop", "main")
	git(c, c.Consumer, "push", "--quiet", "--no-verify", "-u", "origin", "main", "develop")
	git(c, c.Dir, "clone", "--quiet", origin, other)
	return origin, other
}

// git:pull with a branch of origin that git reads as an option, and with a tag
// of origin that differs from the local tag of the same name: the bad name is
// skipped, and a failed fetch shows the git message and the fix.
func TestGitPullFailures(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:pull --all, a branch name that starts with -", Values: bothCore,
		Change: precommitBothBranches, Call: synced(func(c *rc.Case) int {
			_, other := pullOrigin(c)
			git(c, other, "checkout", "--quiet", "-b", "feature")
			git(c, other, "push", "--quiet", "--no-verify", "origin", "feature", "HEAD:refs/heads/-f")
			return 0
		}),
		Check: func(c *rc.Case) {
			origin := filepath.Join(c.Dir, "origin.git")
			got := gitTask(c, "git:pull", "--all")
			c.CheckThat("dash branch: exits 0", got == 0)
			c.CheckThat("dash branch: the skip line", c.LogHas("-f: skipped, not a valid branch name"))
			c.CheckThat("dash branch: no local -f", plainGit(c.Consumer, "for-each-ref", "refs/heads/-f") == "")
			c.CheckThat("dash branch: feature is created from origin",
				plainGit(c.Consumer, "rev-parse", "feature") == plainGit(origin, "rev-parse", "feature"))
		}})
	rc.Run(t, rc.Spec{Name: "git:pull, a tag of origin that clobbers a local tag", Values: bothCore,
		Change: precommitBothBranches, Call: synced(func(c *rc.Case) int {
			_, other := pullOrigin(c)
			git(c, other, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "remote tag")
			git(c, other, "tag", "v1")
			git(c, other, "push", "--quiet", "--no-verify", "origin", "v1")
			git(c, c.Consumer, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "local tag")
			git(c, c.Consumer, "tag", "v1")
			return 0
		}),
		Check: func(c *rc.Case) {
			got := gitTask(c, "git:pull")
			c.CheckThat("tag clash: exits 1", got == 1)
			c.CheckThat("tag clash: the FAILED line", c.LogHas("FAILED to fetch origin!"))
			c.CheckThat("tag clash: the git line", c.LogHas("would clobber existing tag"))
			c.CheckThat("tag clash: the explanation", c.LogHas("A tag on origin differs from the local tag of the same name."))
			c.CheckThat("tag clash: the fetch fix", c.LogHas("git fetch origin --force tag v1"))
			c.CheckThat("tag clash: the delete fix", c.LogHas("git tag -d v1"))
		}})
}
