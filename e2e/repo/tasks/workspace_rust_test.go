package tasks

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// rustReaderPath is the working tree's reader of the rust tool.
func rustReaderPath() string {
	return filepath.Join(harness.Root, "repo", "tools", "rust", "tasks", "workspace_rust.py")
}

// errLine passes when <log> is one line that holds <prefix> and does not
// name the absolute <root>.
func errLine(log, prefix, root string) bool {
	return strings.Count(log, "\n") == 1 && strings.Contains(log, prefix) && !strings.Contains(log, root)
}

// TestWorkspaceRust: the reader of the rust tool, as a script (stdin JSON,
// stdout JSON and the exit code) and as a library (workspaces()).
func TestWorkspaceRust(t *testing.T) {
	cases := []struct {
		name  string
		check string
		files []string
		// the folders of the stdin JSON and of the workspaces() call
		folders string
		code    int
		want    string // the workspaces list, for code 0
		err     string // the start of the error line, for code 2
	}{
		{
			name:  "members and exclude",
			check: "workspace_rust: members crates/* without the exclude crates/old",
			files: []string{
				"Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\nexclude = [\"crates/old\"]\n",
				"crates/a/Cargo.toml", "[package]\nname = \"a\"\n",
				"crates/b/Cargo.toml", "[package]\nname = \"b\"\n",
				"crates/old/Cargo.toml", "[package]\nname = \"old\"\n",
			},
			folders: `["."]`,
			want:    `[{"root": ".", "members": ["crates/a", "crates/b"]}]`,
		},
		{
			name:  "nested exclude",
			check: "workspace_rust: an exclude path drops each member at or below it (crates/** without crates/legacy)",
			files: []string{
				"Cargo.toml", "[workspace]\nmembers = [\"crates/**\"]\nexclude = [\"crates/legacy\"]\n",
				"crates/a/Cargo.toml", "[package]\nname = \"a\"\n",
				"crates/legacy/Cargo.toml", "[package]\nname = \"legacy\"\n",
				"crates/legacy/sub/Cargo.toml", "[package]\nname = \"sub\"\n",
				"crates/legacyx/Cargo.toml", "[package]\nname = \"legacyx\"\n",
			},
			folders: `["."]`,
			want:    `[{"root": ".", "members": ["crates/a", "crates/legacyx"]}]`,
		},
		{
			name:  "explicit member",
			check: "workspace_rust: a plain members entry wins over an exclude path (crates/legacy/sub with exclude crates/legacy)",
			files: []string{
				"Cargo.toml", "[workspace]\nmembers = [\"crates/legacy/sub\"]\nexclude = [\"crates/legacy\"]\n",
				"crates/legacy/Cargo.toml", "[package]\nname = \"legacy\"\n",
				"crates/legacy/sub/Cargo.toml", "[package]\nname = \"sub\"\n",
			},
			folders: `["."]`,
			want:    `[{"root": ".", "members": ["crates/legacy/sub"]}]`,
		},
		{
			name:  "no marker",
			check: "workspace_rust: a member folder with no Cargo.toml is not a member",
			files: []string{
				"Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\n",
				"crates/a/Cargo.toml", "[package]\nname = \"a\"\n",
				"crates/docs/README.md", "docs\n",
			},
			folders: `["."]`,
			want:    `[{"root": ".", "members": ["crates/a"]}]`,
		},
		{
			name:  "ignored member",
			check: "workspace_rust: a member folder that git ignores is not a member",
			files: []string{
				".gitignore", "crates/ignored/\n",
				"Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\n",
				"crates/a/Cargo.toml", "[package]\nname = \"a\"\n",
				"crates/ignored/Cargo.toml", "[package]\nname = \"ignored\"\n",
			},
			folders: `["."]`,
			want:    `[{"root": ".", "members": ["crates/a"]}]`,
		},
		{
			name:  "no workspace",
			check: "workspace_rust: a Cargo.toml without [workspace] gives no entry",
			files: []string{
				"Cargo.toml", "[package]\nname = \"root\"\n",
				"crates/a/Cargo.toml", "[package]\nname = \"a\"\n",
			},
			folders: `[".", "crates/a"]`,
			want:    `[]`,
		},
		{
			name:  "bad toml",
			check: "workspace_rust: a Cargo.toml that does not parse exits 2 with one error line that names Cargo.toml",
			files: []string{
				"Cargo.toml", "[workspace\nmembers = \n",
			},
			folders: `["."]`,
			code:    2,
			err:     "Cargo.toml cannot be read: ",
		},
		{
			name:  "bad toml in a folder",
			check: "workspace_rust: a sub/Cargo.toml that does not parse exits 2 with one error line that names sub/Cargo.toml",
			files: []string{
				"sub/Cargo.toml", "[workspace\nmembers = \n",
			},
			folders: `["sub"]`,
			code:    2,
			err:     "sub/Cargo.toml cannot be read: ",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root := wsRoot(t, c.files...)
			scripts := filepath.Join(root, ".config", "mise", "tasks", "_scripts")
			reader := filepath.Join(scripts, "workspace_rust.py")
			copyFile(t, rustReaderPath(), reader)
			harness.Git(t, root, "add", "-A")
			harness.Git(t, root, "commit", "--quiet", "--no-verify", "-m", "files")

			// As a script: stdin JSON, stdout JSON.
			stdin := fmt.Sprintf(`{"tool": "rust", "values": {}, "repo": {"root": %q}, "folders": %s}`, root, c.folders)
			cmd := &harness.Cmd{Dir: root, Stdin: stdin, Args: pyTask(t, reader)}
			got, log := cmd.Run()
			scriptOK := got == c.code && (c.code != 0 || log == `{"workspaces": `+c.want+"}\n") &&
				(c.code == 0 || errLine(log, c.err, root))

			// As a library: import workspace_rust.
			script := fmt.Sprintf(`import workspace_rust
try:
  print(json.dumps(workspace_rust.workspaces(os.environ["MISE_PROJECT_ROOT"], %s)))
except ValueError as error:
  print(error)
  sys.exit(2)
`, c.folders)
			libGot, libLog := wsCall(t, root, script)
			libOK := libGot == c.code && (c.code != 0 || libLog == c.want+"\n") &&
				(c.code == 0 || errLine(libLog, c.err, root))

			if scriptOK && libOK {
				harness.Pass(t, c.check)
			} else {
				harness.Fail(t, fmt.Sprintf("%s: script exit %d, library exit %d, want %d and %s",
					c.check, got, libGot, c.code, c.want), log+libLog)
			}
		})
	}
}
