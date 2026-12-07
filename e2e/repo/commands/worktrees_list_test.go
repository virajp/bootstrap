package commands

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// listRepo pushes main of the synced consumer to a bare origin, so the main
// branch has an upstream.
func listRepo(c *rc.Case) {
	origin := filepath.Join(c.Dir, "origin.git")
	git(c, c.Dir, "init", "--quiet", "--bare", "-b", "main", origin)
	git(c, c.Consumer, "remote", "add", "origin", origin)
	git(c, c.Consumer, "push", "--quiet", "--no-verify", "-u", "origin", "main")
}

// listCommands gives the command and fix values of the JSON lines of the log.
func listCommands(c *rc.Case) []string {
	var cmds []string
	for _, line := range strings.Split(c.LogText(), "\n") {
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			c.T.Fatalf("not JSON: %s: %v", line, err)
		}
		for _, key := range []string{"command", "fix"} {
			if s, ok := obj[key].(string); ok && s != "" {
				cmds = append(cmds, s)
			}
		}
	}
	return cmds
}

// shellWords splits <value> into words as a shell does. The placeholder
// <name> becomes x first, because the shell reads it as a redirect (D21).
func shellWords(c *rc.Case, value string) []string {
	value = strings.ReplaceAll(value, "<name>", "x")
	out, err := exec.Command("sh", "-c", "set -- "+value+"; printf '%s\\n' \"$@\"").Output()
	if err != nil {
		c.T.Fatalf("sh: %s: %v", value, err)
	}
	return strings.Split(strings.TrimRight(string(out), "\n"), "\n")
}

// forEachRefCalls counts the for-each-ref calls of the git log <path>.
func forEachRefCalls(path string) int {
	n := 0
	for _, line := range strings.Split(harness.ReadFile(path), "\n") {
		if slices.Contains(strings.Fields(line), "for-each-ref") {
			n++
		}
	}
	return n
}

// git:worktree:list quotes each value of its commands (D10), reads the facts
// of all branches with one for-each-ref call (D11 a), and stops a git call
// after 30 s (D11 b). Under gitTaskPath, stdout is not a terminal, so the
// task prints JSON Lines.
func TestWorktreeList(t *testing.T) {
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	quoted := "'" + strings.ReplaceAll(realGit, "'", `'\''`) + "'"

	rc.Run(t, rc.Spec{Name: "git:worktree:list quotes the path and the branch of a command", Values: devValues,
		Call: synced(func(c *rc.Case) int {
			listRepo(c)
			git(c, c.Consumer, "branch", "feat$x")
			git(c, c.Consumer, "worktree", "add", "--quiet", "--detach", "../wt dir")
			return gitTask(c, "git:worktree:list")
		}),
		Check: func(c *rc.Case) {
			var switchWords, deleteWords []string
			for _, cmd := range listCommands(c) {
				words := shellWords(c, cmd)
				if slices.Contains(words, "switch") {
					switchWords = words
				}
				if slices.Contains(words, "-d") {
					deleteWords = words
				}
			}
			c.CheckThat("worktree list: the path is one word", slices.Contains(switchWords, "../wt dir"))
			c.CheckThat("worktree list: the branch is one word", slices.Contains(deleteWords, "feat$x"))
		}})

	var one, six int
	rc.Run(t, rc.Spec{Name: "git:worktree:list reads the branches with one for-each-ref", Values: devValues,
		Call: synced(func(c *rc.Case) int {
			listRepo(c)
			fakeDir := filepath.Join(c.Dir, "loggit")
			gitLog := filepath.Join(c.Dir, "git.log")
			writeScript(c, filepath.Join(fakeDir, "git"), "#!/usr/bin/env bash\n"+
				"printf '%s\\n' \"$*\" >> '"+gitLog+"'\n"+
				"exec "+quoted+" \"$@\"\n")
			if code := gitTaskPath(c, fakeDir, "git:worktree:list"); code != 0 {
				return code
			}
			one = forEachRefCalls(gitLog)
			for _, b := range []string{"b1", "b2", "b3", "b4", "b5"} {
				git(c, c.Consumer, "branch", b)
			}
			harness.WriteFile(c.T, gitLog, "")
			code := gitTaskPath(c, fakeDir, "git:worktree:list")
			six = forEachRefCalls(gitLog)
			return code
		}),
		Check: func(c *rc.Case) {
			c.CheckThat("worktree list: the task calls for-each-ref", one > 0)
			c.CheckThat("worktree list: 6 branches make no more for-each-ref calls than 1", six == one)
		}})

	var took time.Duration
	rc.Run(t, rc.Spec{Name: "git:worktree:list stops a git call after 30 s", Values: devValues,
		Call: synced(func(c *rc.Case) int {
			listRepo(c)
			fakeDir := filepath.Join(c.Dir, "slowgit")
			// exec, so the kill of the timeout stops the sleep, and no child
			// holds the pipe of stdout open.
			writeScript(c, filepath.Join(fakeDir, "git"), "#!/usr/bin/env bash\n"+
				"if [[ $1 == -C && $3 == stash && $4 == list ]]; then exec sleep 60; fi\n"+
				"exec "+quoted+" \"$@\"\n")
			start := time.Now()
			code := gitTaskPath(c, fakeDir, "git:worktree:list")
			took = time.Since(start)
			return code
		}),
		Check: func(c *rc.Case) {
			c.CheckThat("worktree list: the task ends before the sleep", took < 60*time.Second)
			c.CheckThat("worktree list: the timeout warning", c.LogHas("timed out after 30 s"))
		}})
}
