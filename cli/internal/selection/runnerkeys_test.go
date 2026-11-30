package selection

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// TestDefaultEnvsDeclared: a name of default_envs that is not in env_names
// of the catalog stops the resolve, with the declared names.
func TestDefaultEnvsDeclared(t *testing.T) {
	clone := t.TempDir()
	for p, body := range map[string]string{
		"repo/categories.toml":    "[category.core]\ntitle = \"Core\"\n",
		"repo/packs.toml":         "[pack.base]\n",
		"repo/tools/a/tools.toml": "summary = \"T\"\ncategory = \"core\"\ndefault_envs = [ \"base\", \"dev\" ]\ndepends = []\nroot_only = false\nenv_names = [ \"base\", \"ship\" ]\nmain_env = \"base\"\n",
	} {
		p = filepath.Join(clone, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := source.Source{Root: clone, Side: source.Repo}.Open()
	if err != nil {
		t.Fatalf("open: %v", source.Messages(err))
	}
	v := &values.Repo{Raw: source.NewObj(), User: source.NewObj(), Sel: []values.Item{{Kind: "tools", Name: "a", Envs: "-"}}}
	_, err = ResolveRepo(idx, v, false)
	if m := source.Messages(err); len(m) != 1 || m[0].Msg != "default_envs of repo/tools/a/tools.toml: 'dev' is not one of base, ship" {
		t.Errorf("resolve: %v", m)
	}
}
