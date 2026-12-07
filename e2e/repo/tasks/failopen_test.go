package tasks

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// TestGateTool: helpers.gate_tool. A command that mise finds gives True. A
// tool key that the mise config does not declare gives False: the gate does
// not apply. A declared tool whose command mise cannot find stops the task
// with code 1, because a gate that skips it passes without a check.
func TestGateTool(t *testing.T) {
	python, _ := gfTools(t)
	probe := func(t *testing.T, name, key string) (int, string) {
		dir := harness.Dir(t)
		scripts := filepath.Join(dir, "_scripts")
		copyFile(t, helpersPath(), filepath.Join(scripts, "helpers.py"))
		harness.WriteFile(t, filepath.Join(dir, "mise.toml"), "[tools]\njq = \"latest\"\n")
		code := "import sys; sys.path.insert(0, sys.argv[1]); import helpers; print(helpers.gate_tool(sys.argv[2], sys.argv[3]))"
		cmd := &harness.Cmd{Dir: dir, Args: []string{python, "-B", "-c", code, scripts, name, key}}
		return cmd.Run()
	}
	cases := []struct {
		name, cmd, key, want string
		code                 int
	}{
		{"a command that mise finds", "sh", "no-such-key", "True", 0},
		{"a tool that is not declared", "no-such-command-of-gate-tool", "no-such-key", "False", 0},
		{"a declared tool that is missing", "no-such-command-of-gate-tool", "jq", "jq is declared in the mise config", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, log := probe(t, tc.cmd, tc.key)
			if got == tc.code && strings.Contains(log, tc.want) {
				harness.Pass(t, "gate_tool: "+tc.name)
			} else {
				harness.Fail(t, fmt.Sprintf("gate_tool: %s: exit %d, want %d and %q", tc.name, got, tc.code, tc.want), log)
			}
		})
	}
}

// TestGitleaksStaged: code:sec:10-gitleaks --staged finds a staged secret,
// and its log shows no part of the secret. gitleaks takes the redact flag
// only as one argument: with "--redact" "50", it scans the path 50 and finds
// nothing.
func TestGitleaksStaged(t *testing.T) {
	if _, err := exec.LookPath("gitleaks"); err != nil {
		t.Skip("gitleaks is not on PATH")
	}
	task := filepath.Join(harness.Root, "repo", "tools", "gitleaks", "tasks", "code-sec-gitleaks.py")
	scan := func(t *testing.T, content string, extra ...string) (int, string) {
		dir := harness.Dir(t)
		root := filepath.Join(dir, "repo")
		harness.Git(t, dir, "init", "--quiet", "--", root)
		copyFile(t, helpersPath(), filepath.Join(root, ".config", "mise", "tasks", "_scripts", "helpers.py"))
		harness.WriteFile(t, filepath.Join(root, ".config", "gitleaks.toml"), "[extend]\nuseDefault = true\n")
		harness.WriteFile(t, filepath.Join(root, "app.txt"), content)
		harness.Git(t, root, "add", "app.txt")
		env := harness.SetEnv(harness.Env(), append([]string{"MISE_PROJECT_ROOT=" + root, "usage_staged=true"}, extra...)...)
		cmd := &harness.Cmd{Dir: root, Env: env, Args: []string{task}}
		return cmd.Run()
	}
	t.Run("a staged secret", func(t *testing.T) {
		t.Parallel()
		// The token is built here, so the scan of this repository finds no
		// token in this file.
		key := "AK" + "IA" + "QWERTYUIOPASDFG7"
		// --debug passes --verbose, so gitleaks prints the finding.
		got, log := scan(t, "aws_key = \""+key+"\"\n", "usage_debug=true")
		if got != 0 && strings.Contains(log, "leaks found: 1") {
			harness.Pass(t, "gitleaks --staged: a staged secret fails the scan")
		} else {
			harness.Fail(t, fmt.Sprintf("gitleaks --staged: a staged secret: exit %d, or no leak", got), log)
		}
		if !strings.Contains(log, key) && !strings.Contains(log, key[:len(key)/2]) {
			harness.Pass(t, "gitleaks --staged: the log shows no part of the secret")
		} else {
			harness.Fail(t, "gitleaks --staged: the log shows the secret or its first half", log)
		}
	})
	t.Run("no secret", func(t *testing.T) {
		t.Parallel()
		got, log := scan(t, "hello\n")
		if got == 0 && strings.Contains(log, "no leaks found") && !strings.Contains(log, "fatal") {
			harness.Pass(t, "gitleaks --staged: no secret passes the scan")
		} else {
			harness.Fail(t, fmt.Sprintf("gitleaks --staged: no secret: exit %d, or a fatal line", got), log)
		}
	})
}
