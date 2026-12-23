package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// partScript is a part of a setup group: the mise shim logs its run, so the
// part itself never runs.
const partScript = "#!/usr/bin/env bash\nexit 0\n"

// addParts writes the executable parts <names> into the group folder <group>
// of the consumer, and a file "notes" that is not a part.
func addParts(c *rc.Case, group string, names ...string) {
	dir := c.Path(tasksPath + "/" + group)
	mkdir(c, dir)
	for _, n := range names {
		writeScript(c, filepath.Join(dir, n), partScript)
	}
	harness.WriteFile(c.T, filepath.Join(dir, "notes"), "not a part\n")
}

// The dispatchers setup:deps and setup:secrets run each part of their group
// in the order of its number, with the arguments unchanged. The first failed
// part stops the dispatcher with its code. With no part, a dispatcher prints
// nothing and exits 0.
func TestSetupDispatchers(t *testing.T) {
	for _, g := range []struct{ group, task string }{{"setup/deps", "setup:deps"}, {"setup/secrets", "setup:secrets"}} {
		rc.Run(t, rc.Spec{Name: g.task + ": each part in order, with the arguments", Values: devValues,
			Call: synced(func(c *rc.Case) int {
				addParts(c, g.group, "20-b.py", "10-a")
				return scanTaskArgs(c, g.group+"/_default.py", 1, 0, nil, []string{"--upgrade", "x y"})
			}),
			Check: func(c *rc.Case) {
				lines := runLines(scanRuns(c, 1))
				a, b := indexOf(lines, "run "+g.task+":10-a --upgrade x y"), indexOf(lines, "run "+g.task+":20-b --upgrade x y")
				c.CheckThat(g.task+": runs 10-a, then 20-b, with each argument", a >= 0 && a < b)
				c.CheckThat(g.task+": runs no file without a number prefix", indexOf(lines, "run "+g.task+":notes --upgrade x y") < 0)
			}})

		rc.Run(t, rc.Spec{Name: g.task + ": a failed part stops it with its code", Code: 3, Values: devValues,
			Call: synced(func(c *rc.Case) int {
				addParts(c, g.group, "10-a", "20-b")
				return scanTaskArgs(c, g.group+"/_default.py", 1, 0, []string{"SCAN_FAIL=" + g.task + ":10-a"}, nil)
			}),
			Check: func(c *rc.Case) {
				lines := runLines(scanRuns(c, 1))
				c.CheckThat(g.task+": no part runs after the failed part", indexOf(lines, "run "+g.task+":20-b") < 0)
			}})

		rc.Run(t, rc.Spec{Name: g.task + ": no part, no output", Values: devValues,
			Call: synced(func(c *rc.Case) int {
				dir := c.Path(tasksPath + "/" + g.group)
				for _, p := range partLinesOf(c, dir) {
					if err := os.Remove(filepath.Join(dir, p)); err != nil {
						c.T.Fatal(err)
					}
				}
				out := filepath.Join(c.Dir, "dispatch.out")
				bin := filepath.Join(c.Dir, "scan", "bin")
				writeScript(c, filepath.Join(bin, "mise"), scanMise)
				env := prependPath(harness.SetEnv(c.Env, "SCAN_RUNS="+scanRuns(c, 1)), bin)
				code := run{dir: c.Consumer, env: env, out: out, trunc: true}.do(c, c.Path(tasksPath+"/"+g.group+"/_default.py"))
				if harness.ReadFile(out) != "" {
					harness.Fail(c.T, g.task+": the dispatcher with no part prints nothing", harness.ReadFile(out))
				}
				return code
			}),
			Check: func(c *rc.Case) {
				_, err := os.Stat(scanRuns(c, 1))
				c.CheckThat(g.task+": with no part, the dispatcher runs nothing", os.IsNotExist(err))
			}})
	}
}

// partLinesOf gives the names of the parts that the sync wrote into <dir>.
func partLinesOf(c *rc.Case, dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		c.T.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && len(e.Name()) > 2 && e.Name()[0] >= '0' && e.Name()[0] <= '9' {
			out = append(out, e.Name())
		}
	}
	return out
}
