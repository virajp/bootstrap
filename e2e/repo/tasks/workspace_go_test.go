package tasks

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// goReaderPath is the workspace reader of the go tool in the working tree's
// repo/.
func goReaderPath() string {
	return filepath.Join(harness.Root, "repo", "tools", "go", "tasks", "workspace_go.py")
}

// goReaderRoot is wsRoot with the go reader beside helpers.py in _scripts/.
func goReaderRoot(t *testing.T, files ...string) (string, string) {
	t.Helper()
	root := wsRoot(t, files...)
	reader := filepath.Join(root, ".config", "mise", "tasks", "_scripts", "workspace_go.py")
	copyFile(t, goReaderPath(), reader)
	return root, reader
}

// TestWorkspaceGo: the go reader, once as a script (the stdin JSON of the
// engine with folders) and once as a library (workspace_go.workspaces).
func TestWorkspaceGo(t *testing.T) {
	cases := []struct {
		name  string
		files []string
		want  string // the list of workspaces, as JSON
	}{
		{
			name: "go.work: the one-line form, the block form, a comment and use .",
			files: []string{
				"go.work", "go 1.22\n\nuse ./svc/a // the a service\nuse (\n\t./svc/b\n\t.\n)\n",
				"svc/a/go.mod", "module a\n",
				"svc/b/go.mod", "module b\n",
			},
			want: `[{"root": ".", "members": ["svc/a", "svc/b"]}]`,
		},
		{
			name: "go.work: a go.work that the .gitignore ignores gives no entry",
			files: []string{
				".gitignore", "go.work\n",
				"go.work", "go 1.22\n\nuse ./a\n",
				"a/go.mod", "module a\n",
			},
			want: `[]`,
		},
		{
			name: "go.work: a used folder with no go.mod is no member",
			files: []string{
				"go.work", "go 1.22\n\nuse (\n\t./a\n\t./b\n)\n",
				"a/go.mod", "module a\n",
				"b/README.md", "b\n",
			},
			want: `[{"root": ".", "members": ["a"]}]`,
		},
		{
			name: "go.work: an ignored member is no member",
			files: []string{
				".gitignore", "b/\n",
				"go.work", "go 1.22\n\nuse ./a\nuse ./b\n",
				"a/go.mod", "module a\n",
				"b/go.mod", "module b\n",
			},
			want: `[{"root": ".", "members": ["a"]}]`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root, reader := goReaderRoot(t, c.files...)
			input := fmt.Sprintf(`{"tool": "go", "values": {}, "repo": {"root": %q}, "folders": ["."]}`, root)
			cmd := &harness.Cmd{Dir: root, Stdin: input, Args: pyTask(t, reader)}
			gotScript, logScript := cmd.Run()

			python, _ := gfTools(t)
			src := `import json
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, sys.argv[1])
import workspace_go

print(json.dumps(workspace_go.workspaces(sys.argv[2], ["."])))
`
			lib := &harness.Cmd{Dir: root, Args: []string{python, "-B", "-c", src, filepath.Dir(reader), root}}
			gotLib, logLib := lib.Run()
			if gotScript == 0 && logScript == `{"workspaces": `+c.want+"}\n" && gotLib == 0 && logLib == c.want+"\n" {
				harness.Pass(t, c.name)
			} else {
				harness.Fail(t, fmt.Sprintf("%s: script exit %d, library exit %d, want 0 and %s", c.name, gotScript, gotLib, c.want),
					"script:\n"+logScript+"library:\n"+logLib)
			}
		})
	}
}
