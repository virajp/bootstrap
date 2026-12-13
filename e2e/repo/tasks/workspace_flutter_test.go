package tasks

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// flutterRoot is a scratch git repository with the working tree's helpers.py
// and workspace_flutter.py in _scripts/, and the files <files> (path, content
// pairs), all committed but the ignored ones.
func flutterRoot(t *testing.T, files ...string) string {
	t.Helper()
	root := wsRoot(t, files...)
	copyFile(t, filepath.Join(harness.Root, "repo", "tools", "flutter", "tasks", "workspace_flutter.py"),
		filepath.Join(root, ".config", "mise", "tasks", "_scripts", "workspace_flutter.py"))
	harness.Git(t, root, "add", "-A")
	harness.Git(t, root, "commit", "--quiet", "--no-verify", "-m", "files")
	return root
}

// flutterScript runs workspace_flutter.py of <root> as a script, with the
// stdin JSON of the engine and the folders <folders>.
func flutterScript(t *testing.T, root string, folders []string) (int, string) {
	t.Helper()
	input, err := json.Marshal(map[string]any{
		"tool": "flutter", "values": map[string]any{}, "repo": map[string]any{"root": root}, "folders": folders,
	})
	if err != nil {
		t.Fatal(err)
	}
	reader := filepath.Join(root, ".config", "mise", "tasks", "_scripts", "workspace_flutter.py")
	cmd := &harness.Cmd{Env: harness.Env(), Stdin: string(input), Args: pyTask(t, reader)}
	return cmd.Run()
}

// flutterLibrary imports workspace_flutter of <root> and prints the list of
// workspaces(root, folders).
func flutterLibrary(t *testing.T, root string, folders []string) (int, string) {
	t.Helper()
	list, err := json.Marshal(folders)
	if err != nil {
		t.Fatal(err)
	}
	script := "import workspace_flutter\n" +
		"print(json.dumps(workspace_flutter.workspaces(os.environ['MISE_PROJECT_ROOT'], " + string(list) + ")))\n"
	return wsCall(t, root, script)
}

// TestWorkspaceFlutter: the pub workspace reader of the flutter tool, as a
// script and as a library.
func TestWorkspaceFlutter(t *testing.T) {
	cases := []struct {
		name    string
		check   string
		files   []string
		folders []string
		code    int
		want    string // the list of workspaces, for code 0
	}{
		{
			name:  "three paths",
			check: "a workspace: list of three paths gives the three members, sorted",
			files: []string{
				"pubspec.yaml", "name: ws\nworkspace:\n  - packages/b\n  - packages/a\n  - apps/app\n",
				"packages/a/pubspec.yaml", "name: a\nresolution: workspace\n",
				"packages/b/pubspec.yaml", "name: b\nresolution: workspace\n",
				"apps/app/pubspec.yaml", "name: app\nresolution: workspace\n",
			},
			folders: []string{"."},
			want:    `[{"root": ".", "members": ["apps/app", "packages/a", "packages/b"]}]`,
		},
		{
			name:  "no pubspec",
			check: "a listed path with no pubspec.yaml is no member",
			files: []string{
				"pubspec.yaml", "name: ws\nworkspace:\n  - packages/a\n  - packages/docs\n",
				"packages/a/pubspec.yaml", "name: a\n",
				"packages/docs/README.md", "docs\n",
			},
			folders: []string{"."},
			want:    `[{"root": ".", "members": ["packages/a"]}]`,
		},
		{
			name:  "ignored member",
			check: "an ignored member folder is no member",
			files: []string{
				".gitignore", "packages/gen/\n",
				"pubspec.yaml", "name: ws\nworkspace:\n  - packages/a\n  - packages/gen\n",
				"packages/a/pubspec.yaml", "name: a\n",
				"packages/gen/pubspec.yaml", "name: gen\n",
			},
			folders: []string{"."},
			want:    `[{"root": ".", "members": ["packages/a"]}]`,
		},
		{
			name:  "no workspace",
			check: "a pubspec.yaml without workspace gives no entry; a workspace in a subfolder gives paths from the root",
			files: []string{
				"pubspec.yaml", "name: app\n",
				"tools/ws/pubspec.yaml", "name: ws\nworkspace:\n  - libs/one\n",
				"tools/ws/libs/one/pubspec.yaml", "name: one\n",
			},
			folders: []string{".", "./tools/ws/"},
			want:    `[{"root": "tools/ws", "members": ["tools/ws/libs/one"]}]`,
		},
		{
			name:  "bad yaml",
			check: "a pubspec.yaml that does not parse exits 2",
			files: []string{
				"pubspec.yaml", "name: ws\nworkspace: [packages/a\n",
			},
			folders: []string{"."},
			code:    2,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root := flutterRoot(t, c.files...)
			scriptCode, scriptLog := flutterScript(t, root, c.folders)
			libCode, libLog := flutterLibrary(t, root, c.folders)
			var ok bool
			if c.code == 0 {
				ok = scriptCode == 0 && scriptLog == `{"workspaces": `+c.want+"}\n" && libCode == 0 && libLog == c.want+"\n"
			} else {
				// One error line, with no prefix, that names the file by its path
				// from the repository root.
				ok = scriptCode == c.code && strings.Count(scriptLog, "\n") == 1 &&
					strings.HasPrefix(scriptLog, "[ERROR] pubspec.yaml: mise x -- yq -o json failed with code ") &&
					libCode != 0 && strings.Contains(libLog, "ValueError") && strings.Contains(libLog, "pubspec.yaml")
			}
			if ok {
				harness.Pass(t, "workspace_flutter: "+c.check+", as a script and as a library")
			} else {
				harness.Fail(t, fmt.Sprintf("workspace_flutter: %s: script exit %d, library exit %d, want %d",
					c.check, scriptCode, libCode, c.code), scriptLog+libLog)
			}
		})
	}
}
