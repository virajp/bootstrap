package commands

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// The mise shim of the scan cases: it logs each `mise run` to SCAN_RUNS,
// `mise run code:sec` exits with SCAN_SEC_CODE, and `mise run <SCAN_FAIL>`
// exits 3.
const scanMise = `#!/usr/bin/env bash
[[ $1 == run ]] || exit 0
printf '%s\n' "$*" >> "$SCAN_RUNS"
[[ -z $SCAN_FAIL || $2 != "$SCAN_FAIL" ]] || exit 3
[[ $* != "run code:sec" ]] || exit "${SCAN_SEC_CODE:-0}"
`

// The values of the scan cases: setup:ai is synced, and the sibling api is a
// member of setup.
const scanMemberValues = aiValues + `
[members.api]
folder = "../api"
type = "sibling"
url = "https://example.com/api"`

// scanRuns is the log of the runs of the run <n>.
func scanRuns(c *rc.Case, n int) string {
	return filepath.Join(c.Dir, "scan", fmt.Sprintf("runs%d", n))
}

// scanTask runs the synced task file <task> with the mise shim, as the run
// <n>, with the code <secCode> of code:sec and the extra variables <vars>.
func scanTask(c *rc.Case, task string, n int, secCode int, vars ...string) int {
	return scanTaskArgs(c, task, n, secCode, vars, nil)
}

// scanTaskArgs is scanTask with the arguments <args> of the task.
func scanTaskArgs(c *rc.Case, task string, n int, secCode int, vars, args []string) int {
	bin := filepath.Join(c.Dir, "scan", "bin")
	writeScript(c, filepath.Join(bin, "mise"), scanMise)
	env := harness.SetEnv(c.Env, append([]string{"SCAN_RUNS=" + scanRuns(c, n),
		fmt.Sprintf("SCAN_SEC_CODE=%d", secCode), "BOOTSTRAP_BIN=" + harness.Bin}, vars...)...)
	env = prependPath(env, bin)
	return run{dir: c.Consumer, env: env}.do(c, append([]string{c.Path(tasksPath + "/" + task)}, args...)...)
}

// hasPartRun tells whether a line of <lines> runs a part of setup:deps or of
// setup:secrets directly, not through its dispatcher.
func hasPartRun(lines []string) bool {
	for _, l := range lines {
		if strings.HasPrefix(l, "run setup:deps:") || strings.HasPrefix(l, "run setup:secrets:") {
			return true
		}
	}
	return false
}

// runLines gives the lines of the log of runs <path>.
func runLines(path string) []string {
	return strings.Split(strings.TrimRight(harness.ReadFile(path), "\n"), "\n")
}

// indexOf gives the index of the first line that is <line>, else -1.
func indexOf(lines []string, line string) int {
	for i, l := range lines {
		if l == line {
			return i
		}
	}
	return -1
}

// setup runs setup:ai in each run, with --upgrade only when setup has it
// (D8), and code:sec as its last own step, with and without --upgrade (D7).
// A failed code:sec still runs the member, and setup exits with its code
// (D17 i, D18 a). git:worktree:setup runs code:sec last (D19 j, D20 a).
func TestSetupScan(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "setup: setup:ai in each run, code:sec last", Values: aiValues,
		Call: synced(func(c *rc.Case) int {
			if code := scanTask(c, "setup/_default.py", 1, 0, "usage_upgrade=false"); code != 0 {
				return code
			}
			return scanTask(c, "setup/_default.py", 2, 0, "usage_upgrade=true")
		}),
		Message: "Setup complete!",
		Check: func(c *rc.Case) {
			plain, up := runLines(scanRuns(c, 1)), runLines(scanRuns(c, 2))
			c.CheckThat("setup: a plain run runs setup:ai without --upgrade (D8)", indexOf(plain, "run setup:ai") >= 0)
			c.CheckThat("setup: --upgrade runs setup:ai --upgrade (D8)", indexOf(up, "run setup:ai --upgrade") >= 0)
			c.CheckThat("setup: a plain run runs code:sec last (D7)", plain[len(plain)-1] == "run code:sec")
			c.CheckThat("setup: --upgrade runs code:sec last, with no --upgrade (D7)", up[len(up)-1] == "run code:sec")
			c.CheckThat("setup: code:sec comes after setup:ai (D7)",
				indexOf(plain, "run setup:ai") < indexOf(plain, "run code:sec"))
			c.CheckThat("setup: runs the setup:secrets dispatcher, then the setup:deps dispatcher",
				indexOf(plain, "run setup:secrets") >= 0 && indexOf(plain, "run setup:secrets") < indexOf(plain, "run setup:deps"))
			c.CheckThat("setup: --upgrade runs setup:deps --upgrade and setup:secrets with no argument",
				indexOf(up, "run setup:deps --upgrade") >= 0 && indexOf(up, "run setup:secrets") >= 0)
			c.CheckThat("setup: runs no part of setup:deps or setup:secrets directly", !hasPartRun(plain) && !hasPartRun(up))
		}})

	rc.Run(t, rc.Spec{Name: "setup: a failed code:sec runs the member, then exits 1", Code: 1, Values: scanMemberValues,
		Change: func(c *rc.Case) { mkdir(c, filepath.Join(c.Dir, "api")) },
		Call: synced(func(c *rc.Case) int {
			return scanTask(c, "setup/_default.py", 1, 1, "usage_upgrade=false", "usage_all=true")
		}),
		Message: "Setup failed: code:sec",
		Check: func(c *rc.Case) {
			lines := runLines(scanRuns(c, 1))
			member := "run --cd " + c.Consumer + "/../api setup"
			c.CheckThat("setup: the member runs after a failed code:sec (D18 a)",
				indexOf(lines, member) > indexOf(lines, "run code:sec") && indexOf(lines, "run code:sec") >= 0)
			checkLogLacks(c, "setup: a failed code:sec (D18 a)", "Setup complete!")
		}})

	rc.Run(t, rc.Spec{Name: "git:worktree:setup: code:sec last", Values: devValues,
		Call:    synced(func(c *rc.Case) int { return scanTask(c, "git/worktree/setup.py", 1, 0) }),
		Message: "Worktree ready!",
		Check: func(c *rc.Case) {
			lines := runLines(scanRuns(c, 1))
			c.CheckThat("git:worktree:setup: code:sec is the last step (D19 j)", lines[len(lines)-1] == "run code:sec")
			c.CheckThat("git:worktree:setup: runs the setup:secrets dispatcher, then the setup:deps dispatcher",
				indexOf(lines, "run setup:secrets") >= 0 && indexOf(lines, "run setup:secrets") < indexOf(lines, "run setup:deps"))
			c.CheckThat("git:worktree:setup: runs no part of setup:deps or setup:secrets directly", !hasPartRun(lines))
		}})

	rc.Run(t, rc.Spec{Name: "git:worktree:setup: a failed code:sec exits 1", Code: 1, Values: devValues,
		Call:    synced(func(c *rc.Case) int { return scanTask(c, "git/worktree/setup.py", 1, 1) }),
		Message: "Worktree setup failed: code:sec",
		Check: func(c *rc.Case) {
			checkLogLacks(c, "git:worktree:setup: a failed code:sec (D20 a)", "Worktree ready!")
		}})
}
