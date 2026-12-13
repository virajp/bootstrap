package projects

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// reader writes the bash reader <body> to <dir>/<name>, executable, and
// gives its path.
func reader(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/bash\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestCandidates: the root first, then the folders in byte order.
func TestCandidates(t *testing.T) {
	got := Candidates(map[string]bool{"b": true, "a/c": true, "a": true})
	if !reflect.DeepEqual(got, []string{".", "a", "a/c", "b"}) {
		t.Errorf("candidates %v", got)
	}
}

// TestRunReaders: each reader runs in the root, through its shebang, with
// its input on stdin and MISE_ENV set to the main env; a reader that fails
// or prints no valid result gives its messages and no workspaces (D12 1, 2).
func TestRunReaders(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	t.Setenv("MISE_ENV", "other")
	good := reader(t, dir, "good", `in=$(cat)
case "$in" in *'"folders":[".","a"]'*) ;; *) echo "bad input $in" >&2; exit 3;; esac
[ "$MISE_ENV" = dev ] || { echo "MISE_ENV $MISE_ENV" >&2; exit 3; }
[ "$(pwd -P)" = "$(cd "$ROOT" && pwd -P)" ] || { echo "pwd $PWD" >&2; exit 3; }
echo '{"workspaces":[{"root":".","members":["./a","b/"]},{"root":"c","members":[]}]}'
`)
	failed := reader(t, dir, "failed", "cat >/dev/null\necho 'pnpm-workspace.yaml cannot be read' >&2\nexit 2\n")
	t.Setenv("ROOT", root)
	ws, msgs := RunReaders(root, nil, "dev", []Reader{
		{Tool: "g", Path: good, Shown: "repo/tools/g/tasks/good", Input: []byte(`{"tool":"g","folders":[".","a"]}`)},
		{Tool: "f", Path: failed, Shown: "repo/tools/f/tasks/failed", Input: []byte(`{}`)},
	})
	want := []Workspace{{Root: ".", Members: []string{"a", "b"}}, {Root: "c", Members: []string{}}}
	if !reflect.DeepEqual(ws["g"], want) {
		t.Errorf("workspaces %+v", ws)
	}
	if _, has := ws["f"]; has {
		t.Errorf("a failed reader gives workspaces: %+v", ws["f"])
	}
	wantMsgs := []string{
		"repo/tools/f/tasks/failed: pnpm-workspace.yaml cannot be read",
		"repo/tools/f/tasks/failed failed with exit code 2",
	}
	if !reflect.DeepEqual(msgs, wantMsgs) {
		t.Errorf("messages %q", msgs)
	}
	if got := MembersOf(ws["g"]); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("members %v", got)
	}
}

// TestRunReadersPrefix: the exec prefix comes before the reader.
func TestRunReadersPrefix(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	r := reader(t, dir, "r", "cat >/dev/null\necho '{\"workspaces\":[]}'\n")
	prefix := reader(t, dir, "prefix", "[ \"$1\" = -- ] || exit 9\nshift\nexec \"$@\"\n")
	ws, msgs := RunReaders(root, []string{prefix, "--"}, "", []Reader{{Tool: "r", Path: r, Shown: "r", Input: []byte("{}")}})
	if got, has := ws["r"]; msgs != nil || !has || len(got) != 0 {
		t.Errorf("workspaces %+v, messages %q", ws, msgs)
	}
}

// TestParseReader: the output must be the D9 shape of plan 1.
func TestParseReader(t *testing.T) {
	for _, bad := range []string{
		``,
		`[]`,
		`null`,
		`{}`,
		`{"workspaces":[]} {}`,
		`{"workspaces":[],"x":1}`,
		`{"workspaces":{}}`,
		`{"workspaces":[1]}`,
		`{"workspaces":[null]}`,
		`{"workspaces":[{"members":[]}]}`,
		`{"workspaces":[{"root":".","members":null}]}`,
		`{"workspaces":[{"root":".","members":[1]}]}`,
		`{"workspaces":[{"root":".","members":[],"x":1}]}`,
		`{"workspaces":[{"root":"/abs","members":[]}]}`,
		`{"workspaces":[{"root":".","members":["../x"]}]}`,
		`{"workspaces":[{"root":".","members":["."]}]}`,
		`{"workspaces":[{"root":"","members":[]}]}`,
	} {
		if ws, err := parseReader([]byte(bad)); err == nil {
			t.Errorf("%s passes: %+v", bad, ws)
		}
	}
	ws, err := parseReader([]byte(`{"workspaces":[{"root":"a/./b","members":["a/b/c"]}]}` + "\n"))
	if err != nil || !reflect.DeepEqual(ws, []Workspace{{Root: "a/b", Members: []string{"a/b/c"}}}) {
		t.Errorf("workspaces %+v, %v", ws, err)
	}
	if _, err := parseReader([]byte(`{"workspaces":[{"root":".","members":[],"x":1}]}`)); err == nil || !strings.Contains(err.Error(), "the key x") {
		t.Errorf("error %v", err)
	}
}
