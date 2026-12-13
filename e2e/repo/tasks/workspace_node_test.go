package tasks

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// TestWorkspaceNode: the workspace readers of the pnpm and aube tools, each
// case once as a script (JSON on stdin) and once as a library.
func TestWorkspaceNode(t *testing.T) {
	type wsCase struct {
		name    string
		files   []string // path, content pairs; MANIFEST is the manifest of the tool
		folders string   // the folders list, as JSON
		want    string   // the workspaces list, as Python json.dumps prints it; "" for an error
		bad     string   // for an error: the file that the stderr line names
	}
	cases := []wsCase{
		{
			name: "packages with a ! pattern",
			files: []string{
				"MANIFEST", "packages: [\"apps/*\", \"!apps/legacy\"]\n",
				"package.json", "{}\n",
				"apps/web/package.json", "{}\n",
				"apps/api/package.json", "{}\n",
				"apps/legacy/package.json", "{}\n",
			},
			folders: `["."]`,
			want:    `[{"root": ".", "members": ["apps/api", "apps/web"]}]`,
		},
		{
			name: "a member with no package.json",
			files: []string{
				"MANIFEST", "packages:\n  - apps/*\n",
				"apps/web/package.json", "{}\n",
				"apps/docs/README.md", "docs\n",
			},
			folders: `["."]`,
			want:    `[{"root": ".", "members": ["apps/web"]}]`,
		},
		{
			name: "an ignored member",
			files: []string{
				".gitignore", "apps/ignored/\n",
				"MANIFEST", "packages:\n  - apps/*\n",
				"apps/web/package.json", "{}\n",
				"apps/ignored/package.json", "{}\n",
			},
			folders: `["."]`,
			want:    `[{"root": ".", "members": ["apps/web"]}]`,
		},
		{
			name: "an empty packages",
			files: []string{
				"MANIFEST", "packages: []\n",
				"apps/web/package.json", "{}\n",
				"other/MANIFEST", "# no packages\n",
			},
			folders: `[".", "./other/"]`,
			want:    `[{"root": ".", "members": []}, {"root": "other", "members": []}]`,
		},
		{
			name: "a nested workspace in apps/mobile",
			files: []string{
				"MANIFEST", "packages:\n  - apps/*\n",
				"apps/web/package.json", "{}\n",
				"apps/mobile/package.json", "{}\n",
				"apps/mobile/MANIFEST", "packages:\n  - libs/*\n",
				"apps/mobile/libs/one/package.json", "{}\n",
			},
			folders: `[".", "apps/mobile", "."]`,
			want: `[{"root": ".", "members": ["apps/mobile", "apps/web"]}, ` +
				`{"root": "apps/mobile", "members": ["apps/mobile/libs/one"]}]`,
		},
		{
			name: "a folder 5 levels down is not a candidate",
			files: []string{
				"a/b/c/d/MANIFEST", "packages:\n  - x/*\n",
				"a/b/c/d/x/one/package.json", "{}\n",
				"a/b/c/d/e/MANIFEST", "packages:\n  - x/*\n",
				"a/b/c/d/e/x/one/package.json", "{}\n",
			},
			folders: `["a/b/c/d/e", "a/b/c/d"]`,
			want:    `[{"root": "a/b/c/d", "members": ["a/b/c/d/x/one"]}]`,
		},
		{
			name: "a YAML file that does not parse",
			files: []string{
				"bad/MANIFEST", "packages: [\n",
			},
			folders: `["bad"]`,
			bad:     "bad/MANIFEST",
		},
	}
	for _, tool := range []string{"pnpm", "aube"} {
		manifest := tool + "-workspace.yaml"
		reader := filepath.Join(harness.Root, "repo", "tools", tool, "tasks", "workspace_"+tool+".py")
		for _, c := range cases {
			t.Run(tool+" "+c.name, func(t *testing.T) {
				t.Parallel()
				files := make([]string, len(c.files))
				for i, f := range c.files {
					files[i] = strings.ReplaceAll(f, "MANIFEST", manifest)
				}
				bad := strings.ReplaceAll(c.bad, "MANIFEST", manifest)
				root := wsRoot(t, files...)
				scripts := filepath.Join(root, ".config", "mise", "tasks", "_scripts")
				script := filepath.Join(scripts, "workspace_"+tool+".py")
				copyFile(t, reader, script)
				name := fmt.Sprintf("workspace_%s: %s", tool, c.name)

				// As a script.
				rootJSON, _ := json.Marshal(root)
				stdin := fmt.Sprintf(`{"tool": %q, "values": {}, "repo": {"root": %s}, "folders": %s}`,
					tool, rootJSON, c.folders)
				cmd := &harness.Cmd{Dir: root, Stdin: stdin, Args: pyTask(t, script)}
				got, log := cmd.Run()
				if c.bad == "" {
					wsCheck(t, name+" (script)", got, log, 0, `{"workspaces": `+c.want+`}`)
				} else if got == 2 && strings.Count(log, "\n") == 1 && strings.Contains(log, bad) {
					harness.Pass(t, name+" (script): exit 2 and one stderr line that names "+bad)
				} else {
					harness.Fail(t, fmt.Sprintf("%s (script): exit %d, want 2 and one line that names %s", name, got, bad),
						log)
				}

				// As a library.
				lib := fmt.Sprintf(`import workspace_%s
try:
  print(json.dumps(workspace_%s.workspaces(os.environ["MISE_PROJECT_ROOT"], json.loads(sys.argv[2]))))
except ValueError as error:
  print("ValueError:", error)
`, tool, tool)
				python, _ := gfTools(t)
				src := "import json\nimport os\nimport sys\n\nsys.dont_write_bytecode = True\n" +
					"sys.path.insert(0, sys.argv[1])\n" + lib
				vars := harness.SetEnv(harness.Env(), "MISE_PROJECT_ROOT="+root)
				cmd = &harness.Cmd{Env: vars, Args: []string{python, "-B", "-c", src, scripts, c.folders}}
				got, log = cmd.Run()
				if c.bad == "" {
					wsCheck(t, name+" (library)", got, log, 0, c.want)
				} else if got == 0 && strings.HasPrefix(log, "ValueError: ") && strings.Count(log, "\n") == 1 &&
					strings.Contains(log, bad) {
					harness.Pass(t, name+" (library): a ValueError that names "+bad)
				} else {
					harness.Fail(t, fmt.Sprintf("%s (library): exit %d, want a ValueError that names %s", name, got, bad),
						log)
				}
			})
		}
	}
}
