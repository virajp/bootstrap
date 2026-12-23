package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
)

// packsModel gives the Packs tab of a repository with the tools.toml lines
// <tools>, with the cursor on the pack p, which gives values to the tool n.
func packsModel(t *testing.T, tools string) *Model {
	t.Helper()
	root := dirtyRepo(t)
	clone := t.TempDir()
	keys := "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = []\ndepends = []\nroot_only = false\n"
	for path, text := range map[string]string{
		filepath.Join(clone, "repo/categories.toml"):        "[category.core]\ntitle = \"Core\"\n",
		filepath.Join(clone, "repo/packs.toml"):             "[pack.p]\nn = { kind = \"web\", skills = [ \"x\" ], who = \"pack\" }\no = {}\n",
		filepath.Join(clone, "repo/tools/n/tools.toml"):     keys + "[defaults]\nkind = \"\"\nskills = []\n[questions.who]\nquestion = \"Who?\"\n",
		filepath.Join(clone, "repo/tools/o/tools.toml"):     keys,
		filepath.Join(root, ".config/bootstrap/repo.toml"):  "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n",
		filepath.Join(root, ".config/bootstrap/tools.toml"): "format = 4\n" + tools,
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sd := core.Side{Root: root, Values: filepath.Join(root, ".config/bootstrap"), Clone: clone, Pwd: root}
	st, err := core.Open(sd)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(Options{Side: sd})
	m.lay = layoutFor(screenW, screenH)
	m.state, m.phase, m.cur = st, ready, packsTab
	m.refreshAll()
	return m
}

func packMarkOf(t *testing.T, m *Model) (string, string) {
	t.Helper()
	p, ok := m.curPack()
	if !ok {
		t.Fatal("no pack")
	}
	return p.mark, m.packStatus(p.name, p.mark)
}

// TestPackValues: a pack is selected when add pack changes nothing for it,
// and a second space takes back only its own change.
func TestPackValues(t *testing.T) {
	expect := func(m *Model, where, mark, status string) {
		t.Helper()
		if mk, st := packMarkOf(t, m); mk != mark || st != status {
			t.Errorf("%s: %s %q, want %s %q", where, mk, st, mark, status)
		}
	}

	// No member is selected. The value of the pack answers the question.
	m := packsModel(t, "")
	expect(m, "new", packOff, "not selected")
	m.packSpace()
	if m.modal != nil {
		t.Fatalf("a dialog: %s", m.modal.title)
	}
	expect(m, "new, space", packAdd, "will add 2 tools, 3 values")
	m.packSpace()
	expect(m, "new, space again", packOff, "not selected")

	// Each tool is selected, with a part of the values: a different value of
	// the file stays.
	m = packsModel(t, "[tools.n]\nkind = \"own\"\nwho = \"me\"\n[tools.o]\n")
	expect(m, "a part", packSome, "some values are not set")
	m.packSpace()
	expect(m, "a part, space", packAdd, "will add 0 tools, 1 value")
	packs, _, _ := m.changeLines()
	var lines []string
	for _, l := range packs {
		lines = append(lines, strings.Join(strings.Fields(l.plain()), " "))
	}
	if got := strings.Join(lines, "|"); got != `+ p gives values|└─ add "x" to n.skills` {
		t.Errorf("review: %s", got)
	}
	m.packSpace()
	expect(m, "a part, space again", packSome, "some values are not set")
	if len(m.list.Items) != 0 {
		t.Errorf("items %v", m.list.Items)
	}

	// The file has each value: space removes nothing.
	m = packsModel(t, "[tools.n]\nkind = \"own\"\nskills = [ \"y\", \"x\" ]\nwho = \"me\"\n[tools.o]\n")
	expect(m, "full", packOn, "installed")
	m.packSpace()
	if len(m.list.Items) != 0 || m.modal != nil {
		t.Errorf("full, space: items %v, modal %v", m.list.Items, m.modal != nil)
	}
}
