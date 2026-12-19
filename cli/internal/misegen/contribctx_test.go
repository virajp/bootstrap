package misegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// ctxTool is a macos tool whose [mise.env] template reads .install: the
// render of its tools.toml gives .install too (D6).
const ctxTool = `summary = "T"
category = "core"

[defaults]
channel = "beta"

[installers.c]
kind = "app"
rank = 1

[install."x<% with .config.channel %>@<% . %><% end %>"]
via = "c"

[mise.env]
APPDIR = '<% $p := index .install.c "x@beta" %><% if has $p "appdir" %><% $p.appdir %><% else %>~/Applications<% end %>'
`

// A tool whose template reads .install renders its [mise], also with a
// table override of its rendered key.
func TestRenderContributionInstall(t *testing.T) {
	for values, want := range map[string]string{
		"format = 2\n": `APPDIR = "~/Applications"`,
		"format = 2\n\n[overrides.install.\"x@beta\"]\nappdir = \"/Applications\"\n": `APPDIR = "/Applications"`,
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
		if !strings.Contains(string(b), want) || strings.Contains(string(b), "x@beta") {
			t.Errorf("want %s and no entry of via c in:\n%s", want, b)
		}
	}
}

// A key that cannot render names the key.
func TestRenderContributionInstallError(t *testing.T) {
	bad := strings.Replace(ctxTool, `"x<% with .config.channel %>@<% . %><% end %>"`, `"x<% .config.nope %>"`, 1)
	idx := openClone(t, source.Macos, map[string]string{"m/tools.toml": bad})
	vals := filepath.Join(t.TempDir(), "macos.toml")
	writeFile(t, vals, "format = 2\n")
	all := source.FromMap(map[string]any{"m": map[string]any{"channel": "beta"}}).(*source.Obj)
	g := &Generator{Side: source.Macos, ToolsDir: idx.Source.ToolsDir(), Shown: "macos/tools", Values: vals, ValuesShown: "macos.toml", Index: idx, Tools: []string{"m"}, All: all}
	defer func() { _ = g.Close() }()
	_, err := g.Render("m", t.TempDir())
	const want = `[install."x<% .config.nope %>"]: cannot render the key: an expression has no value - a key is missing`
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error %v, want %q", err, want)
	}
}

// An entry with a via that no selected tool declares stops the render.
func TestInstallUndeclaredVia(t *testing.T) {
	tool := strings.Replace(ctxTool, "[installers.c]\nkind = \"app\"\nrank = 1\n", "", 1)
	tool = strings.Replace(tool, "summary", "depends = [ \"d\" ]\nsummary", 1)
	idx := openClone(t, source.Macos, map[string]string{"m/tools.toml": tool, "d/tools.toml": "summary = \"T\"\ncategory = \"core\"\n[installers.c]\nkind = \"app\"\nrank = 1\n"})
	all := source.FromMap(map[string]any{"m": map[string]any{"channel": "beta"}}).(*source.Obj)
	// The tool d declares via c, but it is not selected.
	g := &Generator{Side: source.Macos, ToolsDir: idx.Source.ToolsDir(), Shown: "macos/tools", Index: idx, Tools: []string{"m"}, All: all}
	defer func() { _ = g.Close() }()
	_, err := g.Install()
	const want = `macos/tools/m/tools.toml: [install."x@beta"] has via = "c", but no selected tool declares [installers.c] - select the tool that declares it`
	if got := source.Messages(err); len(got) != 1 || got[0].Msg != want || got[0].Code != 2 {
		t.Fatalf("messages %v, want %q", got, want)
	}
}
