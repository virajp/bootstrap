package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// fakeGh is a fake gh (and glab). It logs "<folder name>|<arguments>" to
// calls of its folder, exits with the code of the file code when it exists,
// and else prints answer-<folder name>.json, else answer.json, else []. A
// create prints nothing.
const fakeGh = `#!/bin/bash
bin=$(cd "$(dirname "$0")" && pwd)
here=$(basename "$(pwd -P)")
printf '%s|%s\n' "$here" "$*" >> "$bin/calls"
if [ -f "$bin/code" ]; then echo "fake gh failed" >&2; exit "$(cat "$bin/code")"; fi
case "$*" in *create*) exit 0 ;; esac
f="$bin/answer-$here.json"
[ -f "$f" ] || f="$bin/answer.json"
if [ -f "$f" ]; then cat "$f"; else echo '[]'; fi
`

// fakeBin writes the fake gh into the folder fakebin of the case, and gives
// the folder.
func fakeBin(c *rc.Case) string {
	bin := filepath.Join(c.Dir, "fakebin")
	mkdir(c, bin)
	writeScript(c, filepath.Join(bin, "gh"), fakeGh)
	return bin
}

// ghAnswer writes the answer of the fake gh: for the folder name <folder>,
// else for each folder when <folder> is empty.
func ghAnswer(c *rc.Case, bin, folder, json string) {
	name := "answer.json"
	if folder != "" {
		name = "answer-" + folder + ".json"
	}
	harness.WriteFile(c.T, filepath.Join(bin, name), json+"\n")
}

// ghCalls gives the calls of the fake gh.
func ghCalls(bin string) string { return harness.ReadFile(filepath.Join(bin, "calls")) }

// bareOrigin makes a bare origin in the folder of the case, adds it to the
// consumer and pushes <branches> with an upstream.
func bareOrigin(c *rc.Case, branches ...string) string {
	origin := filepath.Join(c.Dir, "origin.git")
	git(c, c.Dir, "init", "--quiet", "--bare", "-b", "main", origin)
	git(c, c.Consumer, "remote", "add", "origin", origin)
	git(c, c.Consumer, append([]string{"push", "--quiet", "--no-verify", "-u", "origin"}, branches...)...)
	return origin
}

// withSub makes a repository sub (with an origin, the folder subsrc) and adds
// it as the submodule sub of the consumer. With <nested>, sub has the nested
// submodule inner.
func withSub(c *rc.Case, nested bool) {
	src := filepath.Join(c.Dir, "subsrc")
	git(c, c.Dir, "init", "--quiet", "-b", "main", "--", src)
	git(c, src, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "sub")
	if nested {
		inner := filepath.Join(c.Dir, "innersrc")
		git(c, c.Dir, "init", "--quiet", "-b", "main", "--", inner)
		git(c, inner, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "inner")
		git(c, src, "-c", "protocol.file.allow=always", "submodule", "add", "--quiet", inner, "inner")
		git(c, src, "commit", "--quiet", "--no-verify", "-m", "inner")
	}
	git(c, c.Consumer, "-c", "protocol.file.allow=always", "submodule", "add", "--quiet", src, "sub")
	git(c, c.Consumer, "commit", "--quiet", "--no-verify", "-m", "sub")
}

// subWorktree adds the worktree .worktrees/<b> on the new branch <b> and
// checks out its submodules, and gives its folder.
func subWorktree(c *rc.Case, b string) string {
	wt := c.Path(".worktrees/" + b)
	git(c, c.Consumer, "worktree", "add", "--quiet", "-b", b, wt)
	git(c, wt, "-c", "protocol.file.allow=always", "submodule", "update", "--quiet", "--init", "--recursive")
	return wt
}

// hasRef tells whether the repository of <dir> has the full ref <ref>.
func hasRef(dir, ref string) bool {
	_, err := harness.GitErr(dir, "show-ref", "--verify", "--quiet", ref)
	return err == nil
}

// The guards of git:worktree:delete (D24, D33, D34): each refusal exits 1
// before the removal, so the worktree and the branch stay. The worktree
// branch has no commit of its own, so main has it.
func TestWorktreeDeleteGuards(t *testing.T) {
	syncedCall := synced(func(*rc.Case) int { return 0 })
	stays := func(c *rc.Case, name, wt, b string, got int) {
		c.CheckThat(name+": delete exits 1", got == 1)
		c.CheckThat(name+": the worktree stays", isDir(wt))
		c.CheckThat(name+": the branch stays", hasRef(c.Consumer, "refs/heads/"+b))
	}
	rc.Run(t, rc.Spec{Name: "git:worktree:delete, the submodule guards", Values: bothCore,
		Change: precommitBothBranches, Call: syncedCall,
		Check: func(c *rc.Case) {
			bin := fakeBin(c)
			withSub(c, false)

			// A submodule commit that only the outer branch records.
			wt := subWorktree(c, "rec")
			git(c, filepath.Join(wt, "sub"), "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "only here")
			lost := plainGit(filepath.Join(wt, "sub"), "rev-parse", "HEAD")
			git(c, wt, "add", "sub")
			git(c, wt, "commit", "--quiet", "--no-verify", "-m", "record")
			got := gitTaskPath(c, bin, "git:worktree:delete", "rec")
			stays(c, "recorded commit", wt, "rec", got)
			c.CheckThat("recorded commit: the reason", c.LogHas("HEAD of the submodule sub has 1 commit(s)"))
			c.CheckThat("recorded commit: the commit survives",
				plainGit(filepath.Join(wt, "sub"), "cat-file", "-t", lost) == "commit")

			// A submodule branch with a commit that origin does not have. HEAD
			// goes back to the recorded commit, so the outer worktree is clean.
			wt = subWorktree(c, "sb")
			sub := filepath.Join(wt, "sub")
			git(c, sub, "checkout", "--quiet", "-b", "subwork")
			git(c, sub, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "sub work")
			git(c, sub, "checkout", "--quiet", "--detach", "HEAD~1")
			got = gitTaskPath(c, bin, "git:worktree:delete", "sb")
			stays(c, "submodule branch", wt, "sb", got)
			c.CheckThat("submodule branch: the reason",
				c.LogHas("the branch subwork of the submodule sub has 1 commit(s) that origin does not have"))
			c.CheckThat("submodule branch: gh looks for a merged request in sub",
				strings.Contains(ghCalls(bin), "sub|pr list --head subwork --state merged"))

			// The same branch with a merged request into main of sub.
			tip := plainGit(sub, "rev-parse", "subwork")
			ghAnswer(c, bin, "sub", `[{"headRefOid":"`+tip+`","baseRefName":"main","url":"https://forge/sub/1"}]`)
			got = gitTaskPath(c, bin, "git:worktree:delete", "sb")
			c.CheckThat("submodule branch, merged request: delete exits 0", got == 0)
			c.CheckThat("submodule branch, merged request: the worktree is gone", rc.NoFile(wt))
			_ = os.Remove(filepath.Join(bin, "answer-sub.json"))

			// A submodule stash.
			wt = subWorktree(c, "st")
			harness.WriteFile(c.T, filepath.Join(wt, "sub", "stashed.txt"), "x\n")
			git(c, filepath.Join(wt, "sub"), "stash", "push", "--quiet", "--include-untracked")
			got = gitTaskPath(c, bin, "git:worktree:delete", "st")
			stays(c, "submodule stash", wt, "st", got)
			c.CheckThat("submodule stash: the reason", c.LogHas("the submodule sub has a stash"))

			// A submodule that is not checked out, with no git folder: it passes.
			wt = c.Path(".worktrees/ni")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "ni", wt)
			got = gitTaskPath(c, bin, "git:worktree:delete", "ni")
			c.CheckThat("submodule not checked out: delete exits 0", got == 0)
			c.CheckThat("submodule not checked out: the worktree is gone", rc.NoFile(wt))

			// A submodule that is not checked out, with a git folder: it stays.
			wt = subWorktree(c, "dn")
			git(c, wt, "submodule", "deinit", "--quiet", "--", "sub")
			got = gitTaskPath(c, bin, "git:worktree:delete", "dn")
			stays(c, "deinit submodule with a git folder", wt, "dn", got)
			c.CheckThat("deinit submodule: the reason", c.LogHas("the submodule sub is not checked out but has a git folder"))

			// The folder of a worktree with submodules is gone: the entry stays.
			wt = subWorktree(c, "gs")
			_ = os.RemoveAll(wt)
			got = gitTaskPath(c, bin, "git:worktree:delete", "gs")
			c.CheckThat("gone folder with a submodule: delete exits 1", got == 1)
			c.CheckThat("gone folder with a submodule: the reason names git worktree prune", c.LogHas("git worktree prune"))
			c.CheckThat("gone folder with a submodule: the entry stays",
				strings.Contains(plainGit(c.Consumer, "worktree", "list"), wt))
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:delete, a nested submodule", Values: bothCore,
		Change: precommitBothBranches, Call: syncedCall,
		Check: func(c *rc.Case) {
			bin := fakeBin(c)
			withSub(c, true)
			wt := subWorktree(c, "ns")
			inner := filepath.Join(wt, "sub", "inner")
			git(c, inner, "checkout", "--quiet", "-b", "innerwork")
			git(c, inner, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "inner work")
			git(c, inner, "checkout", "--quiet", "--detach", "HEAD~1")
			got := gitTaskPath(c, bin, "git:worktree:delete", "ns")
			stays(c, "nested submodule", wt, "ns", got)
			c.CheckThat("nested submodule: the reason names sub/inner",
				c.LogHas("the branch innerwork of the submodule sub/inner has 1 commit(s) that origin does not have"))
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:delete, the lock, the gone folder and the copies", Values: bothCore +
		"\n[worktree]\nfiles = [ \".env.local\" ]",
		Change: precommitBothBranches, Call: syncedCall,
		Check: func(c *rc.Case) {
			bin := fakeBin(c)
			harness.WriteFile(c.T, filepath.Join(c.Consumer, ".git", "info", "exclude"), ".env.local\n")

			wt := c.Path(".worktrees/lk")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "lk", wt)
			git(c, c.Consumer, "worktree", "lock", "--reason", "busy run", wt)
			got := gitTaskPath(c, bin, "git:worktree:delete", "lk")
			stays(c, "locked", wt, "lk", got)
			c.CheckThat("locked: the reason", c.LogHas("busy run"))

			wt = c.Path(".worktrees/gone")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "gone", wt)
			_ = os.RemoveAll(wt)
			got = gitTaskPath(c, bin, "git:worktree:delete", "gone")
			c.CheckThat("gone folder: delete exits 0", got == 0)
			c.CheckThat("gone folder: the entry is gone", !strings.Contains(plainGit(c.Consumer, "worktree", "list"), wt))
			c.CheckThat("gone folder: the branch is gone", !hasRef(c.Consumer, "refs/heads/gone"))

			harness.WriteFile(c.T, c.Path(".env.local"), "A=1\n")
			wt = c.Path(".worktrees/cp")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "cp", wt)
			harness.WriteFile(c.T, filepath.Join(wt, ".env.local"), "A=2\n")
			got = gitTaskPath(c, bin, "git:worktree:delete", "cp")
			stays(c, "changed copy", wt, "cp", got)
			c.CheckThat("changed copy: the reason names the file", c.LogHas(".env.local is different from the file in the main checkout"))
			harness.WriteFile(c.T, filepath.Join(wt, ".env.local"), "A=1\n")
			got = gitTaskPath(c, bin, "git:worktree:delete", "cp")
			c.CheckThat("same copy: delete exits 0", got == 0)

			_ = os.Remove(c.Path(".env.local"))
			wt = c.Path(".worktrees/ex")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "ex", wt)
			harness.WriteFile(c.T, filepath.Join(wt, ".env.local"), "A=3\n")
			got = gitTaskPath(c, bin, "git:worktree:delete", "ex")
			stays(c, "extra copy", wt, "ex", got)
			c.CheckThat("extra copy: the reason names the file", c.LogHas(".env.local is in the worktree, and the main checkout does not have it"))
		}})
}

// The proof of git:worktree:delete (D5, D24): a core branch on origin also
// counts when the local core branch is old, and a merged request proves a
// branch only when it is merged into a core branch and its head holds the
// local tip. Without a proof, the worktree goes and the branch stays.
func TestWorktreeDeleteProof(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "git:worktree:delete, the proof of the branch", Values: bothCore,
		Change: precommitBothBranches, Call: synced(func(*rc.Case) int { return 0 }),
		Check: func(c *rc.Case) {
			bin := fakeBin(c)
			bareOrigin(c, "main", "develop")
			work := func(b string) (string, string) {
				wt := c.Path(".worktrees/" + b)
				git(c, c.Consumer, "worktree", "add", "--quiet", "-b", b, wt, "main")
				git(c, wt, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", b)
				return wt, plainGit(wt, "rev-parse", "HEAD")
			}

			// An old local develop with a current origin/develop.
			wt, _ := work("old")
			git(c, c.Consumer, "checkout", "--quiet", "develop")
			git(c, c.Consumer, "merge", "--quiet", "--no-ff", "--no-verify", "-m", "merge old", "old")
			git(c, c.Consumer, "push", "--quiet", "--no-verify", "origin", "develop")
			git(c, c.Consumer, "checkout", "--quiet", "main")
			git(c, c.Consumer, "branch", "--force", "develop", "develop~1")
			got := gitTaskPath(c, bin, "git:worktree:delete", "old")
			c.CheckThat("old local core branch: delete exits 0", got == 0)
			c.CheckThat("old local core branch: the proof is origin/develop", c.LogHas("merged into origin/develop"))
			c.CheckThat("old local core branch: the worktree is gone", rc.NoFile(wt))

			proven := func(name, b, answer string) {
				ghAnswer(c, bin, "", answer)
				got := gitTaskPath(c, bin, "git:worktree:delete", b)
				c.CheckThat(name+": delete exits 0", got == 0)
				c.CheckThat(name+": the branch is gone", !hasRef(c.Consumer, "refs/heads/"+b))
				c.CheckThat(name+": the proof is the request", c.LogHas("merged into https://forge/pr/"+b))
			}
			refused := func(name, b, answer, reason string) {
				ghAnswer(c, bin, "", answer)
				got := gitTaskPath(c, bin, "git:worktree:delete", b)
				c.CheckThat(name+": delete exits 1", got == 1)
				c.CheckThat(name+": the branch stays", hasRef(c.Consumer, "refs/heads/"+b))
				c.CheckThat(name+": the reason", c.LogHas(reason))
				c.CheckThat(name+": the -D command", c.LogHas("git branch -D "+b))
			}
			request := func(b, head, base string) string {
				return `[{"headRefOid":"` + head + `","baseRefName":"` + base + `","url":"https://forge/pr/` + b + `"}]`
			}

			_, tip := work("eq")
			proven("merged request, equal head", "eq", request("eq", tip, "main"))

			wt, _ = work("desc")
			git(c, wt, "checkout", "--quiet", "-b", "desc-more")
			git(c, wt, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "more")
			head := plainGit(wt, "rev-parse", "HEAD")
			git(c, wt, "checkout", "--quiet", "desc")
			proven("merged request, descendant head", "desc", request("desc", head, "develop"))

			_, _ = work("nohold")
			refused("merged request, a head that does not hold the tip", "nohold",
				request("nohold", plainGit(c.Consumer, "rev-parse", "main"), "main"), "does not hold the tip of nohold")

			_, tip = work("base")
			refused("merged request, a base that is no core branch", "base", request("base", tip, "release"),
				"goes into release, which is not a core branch")

			_, _ = work("absent")
			refused("merged request, a head not in the clone", "absent",
				request("absent", "0123456789abcdef0123456789abcdef01234567", "main"), "is not in the local clone")

			_, tip = work("fail")
			harness.WriteFile(c.T, filepath.Join(bin, "code"), "1\n")
			refused("a failed gh", "fail", request("fail", tip, "main"), "gh failed with exit code 1")
			_ = os.Remove(filepath.Join(bin, "code"))
		}})
}

// git:worktree:create pushes a new branch and sets its upstream under the pr
// landing of the default branch only (D19).
func TestWorktreeCreatePush(t *testing.T) {
	syncedCall := synced(func(*rc.Case) int { return 0 })
	upstream := func(c *rc.Case, b string) string {
		out, err := harness.GitErr(c.Consumer, "rev-parse", "--abbrev-ref", b+"@{upstream}")
		if err != nil {
			return ""
		}
		return out
	}
	const prDevelop = bothCore + "\n[branches.develop]\nlanding = \"pr\""
	rc.Run(t, rc.Spec{Name: "git:worktree:create under pr", Values: prDevelop,
		Change: precommitBothBranches, Call: syncedCall,
		Check: func(c *rc.Case) {
			origin := bareOrigin(c, "main", "develop")
			got := gitTask(c, "git:worktree:create", "a", "--no-setup")
			c.CheckThat("pr: create exits 0", got == 0)
			c.CheckThat("pr: origin has the branch", hasRef(origin, "refs/heads/a"))
			c.CheckThat("pr: the upstream is origin/a", upstream(c, "a") == "origin/a")

			got = gitTask(c, "git:worktree:create", "b", "--no-setup", "--no-push")
			c.CheckThat("--no-push: create exits 0", got == 0)
			c.CheckThat("--no-push: origin has no branch", !hasRef(origin, "refs/heads/b"))
			c.CheckThat("--no-push: no upstream", upstream(c, "b") == "")

			git(c, c.Consumer, "branch", "e")
			got = gitTask(c, "git:worktree:create", "e", "--no-setup")
			c.CheckThat("existing branch: create exits 0", got == 0)
			c.CheckThat("existing branch: no push", !hasRef(origin, "refs/heads/e"))

			git(c, c.Consumer, "remote", "set-url", "origin", filepath.Join(c.Dir, "missing.git"))
			got = gitTask(c, "git:worktree:create", "f", "--no-setup")
			c.CheckThat("failed push: create exits 0", got == 0)
			c.CheckThat("failed push: the worktree stays", isDir(c.Path(".worktrees/f")))
			c.CheckThat("failed push: the push command", c.LogHas("push -u origin refs/heads/f:refs/heads/f"))
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:create under pr with no origin", Values: prDevelop,
		Change: precommitBothBranches, Call: syncedCall,
		Check: func(c *rc.Case) {
			got := gitTask(c, "git:worktree:create", "a", "--no-setup")
			c.CheckThat("pr, no origin: create exits 0", got == 0)
			c.CheckThat("pr, no origin: no push", c.LogLacks("Pushing a to origin"))
			c.CheckThat("pr, no origin: no upstream", upstream(c, "a") == "")
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:create under direct-merge", Values: bothCore,
		Change: precommitBothBranches, Call: syncedCall,
		Check: func(c *rc.Case) {
			origin := bareOrigin(c, "main", "develop")
			got := gitTask(c, "git:worktree:create", "a", "--no-setup")
			c.CheckThat("direct-merge: create exits 0", got == 0)
			c.CheckThat("direct-merge: origin has no branch", !hasRef(origin, "refs/heads/a"))
			c.CheckThat("direct-merge: no upstream", upstream(c, "a") == "")
		}})
}

// git:merge:main under pr (D23): with an open request from the source to main,
// the task pushes, prints the URL and opens no second request.
func TestMergeOpenRequest(t *testing.T) {
	prepare := synced(func(c *rc.Case) int {
		_ = os.Remove(c.Path(".config/pre-commit-config.yaml"))
		c.CommitConsumer()
		bareOrigin(c, "main")
		git(c, c.Consumer, "checkout", "--quiet", "-b", "feature")
		git(c, c.Consumer, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "feature")
		return 0
	})
	const prMain = devValues + "\n[branches.main]\nlanding = \"pr\""
	rc.Run(t, rc.Spec{Name: "git:merge:main under pr, no open request", Values: prMain, Call: prepare,
		Check: func(c *rc.Case) {
			bin := fakeBin(c)
			got := gitTaskPath(c, bin, "git:merge:main", "feature")
			c.CheckThat("no open request: merge exits 0", got == 0)
			c.CheckThat("no open request: the list call",
				strings.Contains(ghCalls(bin), "pr list --head feature --base main --state open --json url"))
			c.CheckThat("no open request: the create call", strings.Contains(ghCalls(bin), "pr create --base main --head feature"))
		}})
	rc.Run(t, rc.Spec{Name: "git:merge:main under pr, an open request", Values: prMain, Call: prepare,
		Check: func(c *rc.Case) {
			bin := fakeBin(c)
			origin := filepath.Join(c.Dir, "origin.git")
			ghAnswer(c, bin, "", `[{"url":"https://forge/pr/7"}]`)
			got := gitTaskPath(c, bin, "git:merge:main", "feature")
			c.CheckThat("open request: merge exits 0", got == 0)
			c.CheckThat("open request: the URL", c.LogHas("https://forge/pr/7"))
			c.CheckThat("open request: no create", !strings.Contains(ghCalls(bin), "create"))
			git(c, c.Consumer, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "more")
			got = gitTaskPath(c, bin, "git:merge:main", "feature")
			c.CheckThat("second landing: merge exits 0", got == 0)
			c.CheckThat("second landing: origin has the new commit",
				plainGit(origin, "rev-parse", "feature") == plainGit(c.Consumer, "rev-parse", "feature"))
			c.CheckThat("second landing: no create", !strings.Contains(ghCalls(bin), "create"))
		}})
}

// A run from the shell of a linked worktree with --cd to the main checkout is
// a run of the same repository (D25), for the merge and the delete.
func TestWorktreeShellRunCd(t *testing.T) {
	prepare := synced(func(c *rc.Case) int {
		_ = os.Remove(c.Path(".config/pre-commit-config.yaml"))
		c.CommitConsumer()
		git(c, c.Consumer, "checkout", "--quiet", "-b", "other")
		return 0
	})
	rc.Run(t, rc.Spec{Name: "git:merge:main from the shell of a worktree with --cd", Values: devValues, Call: prepare,
		Check: func(c *rc.Case) {
			wt := c.Path(".worktrees/feature")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "feature", wt, "main")
			git(c, wt, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "feature")
			got := gitTaskIn(c, wt, "--cd", c.Consumer, "git:merge:main", "feature")
			c.CheckThat("worktree shell, merge: exits 0", got == 0)
			c.CheckThat("worktree shell, merge: no stop for another repository", c.LogLacks("is a task of"))
			c.CheckThat("worktree shell, merge: one merge on main", plainGit(c.Consumer, "rev-list", "--merges", "--count", "main") == "1")
		}})
	rc.Run(t, rc.Spec{Name: "git:worktree:delete from the shell of a worktree with --cd", Values: devValues, Call: prepare,
		Check: func(c *rc.Case) {
			a, b := c.Path(".worktrees/a"), c.Path(".worktrees/b")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "a", a, "main")
			git(c, c.Consumer, "worktree", "add", "--quiet", "-b", "b", b, "main")
			got := gitTaskIn(c, b, "--cd", c.Consumer, "git:worktree:delete", "a")
			c.CheckThat("worktree shell, delete: exits 0", got == 0)
			c.CheckThat("worktree shell, delete: no stop for another repository", c.LogLacks("is a task of"))
			c.CheckThat("worktree shell, delete: the worktree is gone", rc.NoFile(a))
		}})
}
