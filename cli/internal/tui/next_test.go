package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// nextIndex gives the index of a repo catalog whose tool a has the keys
// <keys>.
func nextIndex(t *testing.T, keys string) *source.Index {
	t.Helper()
	clone := t.TempDir()
	for rel, text := range map[string]string{
		"repo/categories.toml": "[category.core]\ntitle = \"Core\"\n",
		"repo/tools/a/tools.toml": "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n" +
			keys,
	} {
		p := filepath.Join(clone, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := source.Source{Root: clone, Side: source.Repo}.Open()
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return idx
}

// TestNext: the Next line of the review and after a sync is the hint next
// of the catalog, else the command of today (D7).
func TestNext(t *testing.T) {
	m := &Model{state: &core.State{Sel: &core.Selected{Idx: nextIndex(t, "[hints]\nnext = \"run x\"\n")}}}
	if got := m.next(); got != "run x" {
		t.Errorf("declared: %q", got)
	}
	m.state.Sel.Idx = nextIndex(t, "")
	if got := m.next(); got != nextRepo {
		t.Errorf("fallback: %q", got)
	}
	if got := (&Model{}).next(); got != nextRepo {
		t.Errorf("no state: %q", got)
	}
}
