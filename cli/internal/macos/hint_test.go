package macos

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// hintIndex gives the index of a Mac catalog whose tool a has the keys
// <keys>.
func hintIndex(t *testing.T, keys string) *source.Index {
	t.Helper()
	clone := t.TempDir()
	for rel, text := range map[string]string{
		"macos/categories.toml":    "[category.core]\ntitle = \"Core\"\n",
		"macos/tools/a/tools.toml": "summary = \"T\"\ncategory = \"core\"\n" + keys,
	} {
		p := filepath.Join(clone, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := source.Source{Root: clone, Side: source.Macos}.Open()
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return idx
}

// TestRestartLine: the line after a sync that needs a new terminal names
// the hint next of the Mac catalog, else the command of today (D7).
func TestRestartLine(t *testing.T) {
	if got, want := restartLine(hintIndex(t, "[hints]\nnext = \"run x\"\n")), "open a new terminal, then run: run x"; got != want {
		t.Errorf("declared: %q, want %q", got, want)
	}
	if got, want := restartLine(hintIndex(t, "")), "open a new terminal, then run: mise run updateall:configs"; got != want {
		t.Errorf("fallback: %q, want %q", got, want)
	}
}
