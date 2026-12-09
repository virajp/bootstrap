package misegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// ctxTool is a macos tool whose [contributes] template reads .packages: the
// render of its tools.toml gives .packages too (D16 e).
const ctxTool = `summary = "T"
category = "core"

[defaults]
channel = "beta"

[mise.bootstrap.packages]
"brew-cask:x<% with .config.channel %>@<% . %><% end %>" = "latest"

[contributes.o]
path = '<% $p := index .packages "brew-cask:x@beta" %><% if test.IsKind "map" $p %><% $p.appdir %><% else %>~/Applications<% end %>'
`

// A tool whose contribution reads .packages renders its [mise], also with a
// table override of its rendered package key.
func TestRenderContributionPackages(t *testing.T) {
	for _, values := range []string{
		"format = 2\n",
		"format = 2\n\n[overrides.mise.bootstrap.packages.\"brew-cask:x@beta\"]\nappdir = \"/Applications\"\n",
	} {
		idx := openClone(t, source.Macos, map[string]string{"m/tools.toml": ctxTool})
		vals := filepath.Join(t.TempDir(), "macos.toml")
		writeFile(t, vals, values)
		all := source.FromMap(map[string]any{"m": map[string]any{"channel": "beta"}}).(*source.Obj)
		g := &Generator{Side: source.Macos, ToolsDir: idx.Source.ToolsDir(), Shown: "macos/tools", Values: vals, ValuesShown: "macos.toml", Index: idx, Tools: []string{"m"}, All: all}
		if err := g.Overrides([]string{"m"}, nil, false); err != nil {
			t.Fatalf("overrides: %v", source.Messages(err))
		}
		confd := t.TempDir()
		if _, err := g.Render("m", confd); err != nil {
			t.Fatalf("render: %v", source.Messages(err))
		}
		_ = g.Close()
		b, err := os.ReadFile(filepath.Join(confd, "m", "mise.toml"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"brew-cask:x@beta"`) {
			t.Errorf("no rendered package key in:\n%s", b)
		}
	}
}

// A package key that cannot render names the key, as the merge does.
func TestRenderContributionPackagesError(t *testing.T) {
	bad := strings.Replace(ctxTool, `"brew-cask:x<% with .config.channel %>@<% . %><% end %>"`, `"brew-cask:x<% .config.nope %>"`, 1)
	idx := openClone(t, source.Macos, map[string]string{"m/tools.toml": bad})
	vals := filepath.Join(t.TempDir(), "macos.toml")
	writeFile(t, vals, "format = 2\n")
	all := source.FromMap(map[string]any{"m": map[string]any{"channel": "beta"}}).(*source.Obj)
	g := &Generator{Side: source.Macos, ToolsDir: idx.Source.ToolsDir(), Shown: "macos/tools", Values: vals, ValuesShown: "macos.toml", Index: idx, Tools: []string{"m"}, All: all}
	defer func() { _ = g.Close() }()
	_, err := g.Render("m", t.TempDir())
	const want = "macos/tools/m/tools.toml: [mise.bootstrap.packages] brew-cask:x<% .config.nope %>: cannot render: an expression has no value - a key is missing"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error %v, want %q", err, want)
	}
}
