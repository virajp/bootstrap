package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
)

// dirtyRepo gives a git work tree with the untracked files <files>.
func dirtyRepo(t *testing.T, files ...string) string {
	t.Helper()
	root := t.TempDir()
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	cmd := exec.Command("git", "init", "-q", root)
	cmd.Env = core.GitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	for _, f := range files {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func press(k string) tea.KeyPressMsg {
	switch k {
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	}
	r := []rune(k)[0]
	return tea.KeyPressMsg{Code: r, Text: k}
}

// gitIn runs git in <dir>.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "protocol.file.allow=always"}, args...)...)
	cmd.Env = core.GitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// TestStartCheck: at the start, a change that is not committed in the work
// tree of the repository opens the dialog of read-only mode. The values
// files and the changes of a submodule are not examined. y continues in
// read-only mode, and each other key quits.
func TestStartCheck(t *testing.T) {
	root := dirtyRepo(t, ".config/bootstrap/tools.toml")
	vals := filepath.Join(root, ".config/bootstrap")
	sub := dirtyRepo(t, "s.txt")
	gitIn(t, sub, "add", "s.txt")
	gitIn(t, sub, "commit", "-q", "-m", "s")
	gitIn(t, root, "submodule", "add", "-q", sub, "sub")
	gitIn(t, root, "commit", "-q", "-m", "sub")
	if err := os.WriteFile(filepath.Join(root, "sub", "s.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sd := core.Side{Root: root, Values: vals}
	newM := func() *Model {
		m := newModel(Options{Side: sd})
		m.phase = ready
		return m
	}

	m := newM()
	m.checkStart(sd)
	if m.modal != nil || m.readOnly {
		t.Fatalf("clean: modal %v, startDirty %v", m.modal != nil, m.startDirty)
	}

	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = newM()
	m.checkStart(sd)
	if m.modal == nil {
		t.Fatal("no dialog for a dirty file")
	}
	if got := m.startDirty; !reflect.DeepEqual(got, []string{filepath.Join(root, "a.txt")}) {
		t.Errorf("dirty: %v", got)
	}
	if cmd := m.modal.key(m, press("y")); cmd != nil || m.modal != nil || !m.readOnly {
		t.Errorf("y: readOnly %v, modal %v", m.readOnly, m.modal != nil)
	}

	m = newM()
	m.checkStart(sd)
	cmd := m.modal.key(m, press("n"))
	if cmd == nil {
		t.Fatal("n: no quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Errorf("n: %T, not a quit", cmd())
	}
}

// TestReadOnlyKeys: read-only mode refuses each key that changes the
// change list (space, e, a, n, d, m, p), the review (r) and its key k; the other keys,
// the check (c) and the text of a search work.
func TestReadOnlyKeys(t *testing.T) {
	m := newModel(Options{})
	for _, k := range []string{"space", "e", "a", "n", "d", "m", "p", "k", "r", "c", "up", "tab", "q", "/"} {
		if m.refused(press(k)) {
			t.Errorf("writable: %s refused", k)
		}
	}
	m.readOnly = true
	for _, k := range []string{"space", "e", "a", "n", "d", "m", "p", "k", "r"} {
		if !m.refused(press(k)) {
			t.Errorf("read-only: %s not refused", k)
		}
	}
	for _, k := range []string{"c", "up", "tab", "q", "/", "?"} {
		if m.refused(press(k)) {
			t.Errorf("read-only: %s refused", k)
		}
	}
	m.search = true
	if !m.refused(press("space")) {
		t.Error("search: space not refused")
	}
	for _, k := range []string{"e", "a", "n", "d", "m", "p", "k", "r", "c"} {
		if m.refused(press(k)) {
			t.Errorf("search: the text %s refused", k)
		}
	}
}
