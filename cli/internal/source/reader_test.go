package source

import (
	"reflect"
	"strings"
	"testing"
)

// readerFiles is a repo tool with tasks_root, the key workspace_reader
// <key> and the [tasks] entry <entry> of the reader file tasks/ws.
func readerFiles(key, entry string) map[string]string {
	return map[string]string{
		"a/tools.toml": lspTool("tasks_root = \".config/mise/tasks\"\n" + key + entry),
		"a/tasks/ws":   "#!/bin/bash\n",
	}
}

// TestWorkspaceReader: workspace_reader names a [tasks] entry with library =
// true; the engine runs its source from the clone (D12 1).
func TestWorkspaceReader(t *testing.T) {
	x, got := openSide(t, Repo, readerFiles("workspace_reader = \"_scripts/ws\"\n", "[tasks.\"_scripts/ws\"]\nlibrary = true\nsource = \"ws\"\n"))
	if got != nil {
		t.Fatalf("open: %v", got)
	}
	path, shown, ok := x.WorkspaceReader("a")
	if !ok || !strings.HasSuffix(path, "/repo/tools/a/tasks/ws") || shown != "repo/tools/a/tasks/ws" {
		t.Errorf("reader %q %q %v", path, shown, ok)
	}
	if got := x.Readers(); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("readers %v", got)
	}
}

// TestWorkspaceReaderBad: a workspace_reader that names no [tasks] entry
// with library = true stops the open with code 2 (D12 1).
func TestWorkspaceReaderBad(t *testing.T) {
	const want = "repo/tools/a/tools.toml: workspace_reader must be the key of a [tasks.\"<path>\"] entry with library = true"
	for name, c := range map[string][2]string{
		"not a string":  {"workspace_reader = 1\n", "[tasks.\"_scripts/ws\"]\nlibrary = true\nsource = \"ws\"\n"},
		"no such entry": {"workspace_reader = \"_scripts/x\"\n", "[tasks.\"_scripts/ws\"]\nlibrary = true\nsource = \"ws\"\n"},
		"not a library": {"workspace_reader = \"_scripts/ws\"\n", "[tasks.\"_scripts/ws\"]\nsource = \"ws\"\n"},
	} {
		t.Run(name, func(t *testing.T) {
			x, got := openSide(t, Repo, readerFiles(c[0], c[1]))
			if !reflect.DeepEqual(got, []string{want}) {
				t.Errorf("messages %q", got)
			}
			if x != nil && x.Readers() != nil {
				t.Errorf("readers %v", x.Readers())
			}
		})
	}
}

// TestWorkspaceReaderMacos: the Mac side refuses workspace_reader (D12 5).
func TestWorkspaceReaderMacos(t *testing.T) {
	_, got := openSide(t, Macos, map[string]string{"a/tools.toml": macTool("workspace_reader = \"_scripts/ws\"\n")})
	if !reflect.DeepEqual(got, []string{"macos/tools/a/tools.toml: workspace_reader is for repo tools only"}) {
		t.Errorf("messages %q", got)
	}
}
