package tasks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// wsPythonRoot is a scratch git repository with the working tree's helpers.py
// and workspace_python.py in _scripts/, and the files <files> (path, content
// pairs).
func wsPythonRoot(t *testing.T, files ...string) (string, string) {
	t.Helper()
	root := wsRoot(t, files...)
	reader := filepath.Join(root, ".config", "mise", "tasks", "_scripts", "workspace_python.py")
	copyFile(t, filepath.Join(harness.Root, "repo", "tools", "python", "tasks", "workspace_python.py"), reader)
	return root, reader
}

// wsPythonScript runs the reader as a script, with uv as its shebang does, and
// the JSON input of the engine with <folders> on stdin. It gives the exit
// code, stdout and stderr.
func wsPythonScript(t *testing.T, root, reader string, folders []string) (int, string, string) {
	t.Helper()
	python, uv := gfTools(t)
	in, err := json.Marshal(map[string]any{
		"tool":    "python",
		"values":  map[string]any{},
		"repo":    map[string]any{"root": root},
		"folders": folders,
	})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(uv, "run", "--quiet", "--python", python, "--script", reader)
	cmd.Dir = root
	cmd.Env = harness.Env()
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	return code, string(out), stderr.String()
}

// wsPythonLibrary imports workspace_python as a library and prints the JSON
// of workspaces(root, folders).
func wsPythonLibrary(t *testing.T, root string, folders []string) (int, string) {
	t.Helper()
	list, err := json.Marshal(folders)
	if err != nil {
		t.Fatal(err)
	}
	return wsCall(t, root, fmt.Sprintf("import workspace_python\nprint(json.dumps(workspace_python.workspaces(%q, %s)))\n",
		root, list))
}

// TestWorkspacePython: the workspace reader of the python tool, as a script
// and as a library.
func TestWorkspacePython(t *testing.T) {
	const ws = "[project]\nname = \"ws\"\n\n[tool.uv.workspace]\nmembers = [\"packages/*\"]\nexclude = [\"packages/seeds\"]\n"
	const member = "[project]\nname = \"m\"\n"
	cases := []struct {
		name    string
		files   []string
		folders []string
		code    int
		want    string // the workspaces list, for code 0
	}{
		{
			name: "members and exclude",
			files: []string{
				"pyproject.toml", ws,
				"packages/a/pyproject.toml", member,
				"packages/b/pyproject.toml", member,
				"packages/seeds/pyproject.toml", member,
			},
			folders: []string{"."},
			want:    `[{"root": ".", "members": ["packages/a", "packages/b"]}]`,
		},
		{
			name: "a member with no pyproject.toml",
			files: []string{
				"pyproject.toml", ws,
				"packages/a/pyproject.toml", member,
				"packages/docs/README.md", "docs\n",
			},
			folders: []string{"."},
			want:    `[{"root": ".", "members": ["packages/a"]}]`,
		},
		{
			name: "an ignored member",
			files: []string{
				".gitignore", "packages/ignored/\n",
				"pyproject.toml", ws,
				"packages/a/pyproject.toml", member,
				"packages/ignored/pyproject.toml", member,
			},
			folders: []string{"."},
			want:    `[{"root": ".", "members": ["packages/a"]}]`,
		},
		{
			name: "a pyproject.toml without the table",
			files: []string{
				"pyproject.toml", member,
				"packages/a/pyproject.toml", member,
			},
			folders: []string{"."},
			want:    `[]`,
		},
		{
			name: "a TOML file that does not parse",
			files: []string{
				"pyproject.toml", "[tool.uv.workspace\nmembers = [\n",
			},
			folders: []string{"."},
			code:    2,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root, reader := wsPythonRoot(t, c.files...)

			code, out, errOut := wsPythonScript(t, root, reader, c.folders)
			libCode, log := wsPythonLibrary(t, root, c.folders)
			var ok bool
			if c.code == 0 {
				ok = code == 0 && out == `{"workspaces": `+c.want+"}\n" && libCode == 0 && log == c.want+"\n"
			} else {
				// The library raises ValueError, so python exits 1 with the
				// traceback.
				// The script prints one helpers.print_error line that names the
				// file by its path relative to the repository root.
				ok = code == c.code && out == "" && strings.Count(errOut, "\n") == 1 &&
					strings.Contains(errOut, "pyproject.toml cannot be read") && !strings.Contains(errOut, root) && libCode == 1 && strings.Contains(log, "ValueError: pyproject.toml cannot be read")
			}
			name := "workspace_python as a script and as a library: " + c.name
			if ok {
				harness.Pass(t, name)
			} else {
				harness.Fail(t, name, fmt.Sprintf("script: exit %d\n%s%s\nlibrary: exit %d\n%s", code, out, errOut, libCode, log))
			}
		})
	}
}
