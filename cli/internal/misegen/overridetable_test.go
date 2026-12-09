package misegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// tableTool is a macos tool with a string package, a string tool, a table
// tool and a string setting.
const tableTool = `summary = "T"
category = "core"

[mise.bootstrap.packages]
"brew-cask:x" = "latest"

[mise.settings]
k = "v"

[mise.tools]
st = "1"

[mise.tools.tt]
version = "2"
`

// overrideTable runs the override check and the render of the tool m of
// <tool> with the values file <values>. It gives the messages of the check
// and the body of the written mise.toml, below its header.
func overrideTable(t *testing.T, tool, values string, all *source.Obj) ([]string, string) {
	t.Helper()
	idx := openClone(t, source.Macos, map[string]string{"m/tools.toml": tool})
	vals := filepath.Join(t.TempDir(), "macos.toml")
	writeFile(t, vals, values)
	g := &Generator{Side: source.Macos, ToolsDir: idx.Source.ToolsDir(), Shown: "macos/tools", Values: vals, ValuesShown: "macos.toml", Index: idx, Tools: []string{"m"}, All: all}
	defer func() { _ = g.Close() }()
	var msgs []string
	for _, m := range source.Messages(g.Overrides([]string{"m"}, nil, false)) {
		msgs = append(msgs, m.Msg)
	}
	if msgs != nil {
		return msgs, ""
	}
	confd := t.TempDir()
	if _, err := g.Render("m", confd); err != nil {
		t.Fatalf("render: %v", source.Messages(err))
	}
	b, err := os.ReadFile(filepath.Join(confd, "m", "mise.toml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if i := strings.Index(s, "\n\n"); i >= 0 {
		s = s[i+2:]
	}
	return nil, s
}

// TestOverrideTable: an [overrides.mise.<path>] leaf below a string package
// or a string tool of [mise] changes the string to a table with version and
// the leaf (D5). Each other path keeps the rule of today.
func TestOverrideTable(t *testing.T) {
	const note = "  # override: macos.toml"
	for _, c := range []struct {
		name, tool, values, want string
	}{
		{
			name:   "string package",
			tool:   tableTool,
			values: "[overrides.mise.bootstrap.packages.\"brew-cask:x\"]\nappdir = \"/Applications\"\n",
			want:   "[bootstrap]\n[bootstrap.packages]\n[bootstrap.packages.\"brew-cask:x\"]\nappdir = \"/Applications\"" + note + "\nversion = \"latest\"\n",
		},
		{
			name:   "string tool",
			tool:   tableTool,
			values: "[overrides.mise.tools.st]\nos = [ \"macos\" ]\n",
			want:   "[tools.st]\nos = [ \"macos\" ]" + note + "\nversion = \"1\"\n",
		},
		{
			name:   "version leaf",
			tool:   tableTool,
			values: "[overrides.mise.tools.st]\nversion = \"3\"\n",
			want:   "[tools.st]\nversion = \"3\"" + note + "\n",
		},
		{
			name:   "two leaves of one string",
			tool:   tableTool,
			values: "[overrides.mise.bootstrap.packages.\"brew-cask:x\"]\nadopt = true\nappdir = \"/Applications\"\n",
			want:   "[bootstrap]\n[bootstrap.packages]\n[bootstrap.packages.\"brew-cask:x\"]\nadopt = true" + note + "\nappdir = \"/Applications\"" + note + "\nversion = \"latest\"\n",
		},
	} {
		msgs, body := overrideTable(t, c.tool, c.values, nil)
		if msgs != nil {
			t.Errorf("%s: messages %v", c.name, msgs)
			continue
		}
		if !strings.Contains(body, c.want) {
			t.Errorf("%s: the mise.toml\n%s\nhas no\n%s", c.name, body, c.want)
		}
	}

	none := func(path, arg string) string {
		return "overrides.mise." + path + " in macos.toml: no selected tool has mise." + arg + " - the path after overrides. is the path in macos/tools/<tool>/tools.toml"
	}
	for _, c := range []struct {
		name, values, want string
	}{
		{"a path that the tool does not have", "[overrides.mise.tools.zz]\nappdir = \"/Applications\"\n", none("tools.zz.appdir", "tools.zz.appdir")},
		{"a package that the tool does not have", "[overrides.mise.bootstrap.packages.\"brew-cask:y\"]\nappdir = \"/Applications\"\n", none("bootstrap.packages.brew-cask:y.appdir", "bootstrap.packages.brew-cask:y.appdir")},
		{"a new leaf of a table tool", "[overrides.mise.tools.tt]\nappdir = \"/Applications\"\n", none("tools.tt.appdir", "tools.tt.appdir")},
		{"a leaf below a string setting", "[overrides.mise.settings.k]\nleaf = 1\n", none("settings.k.leaf", "settings.k.leaf")},
		{"a leaf two levels below a string tool", "[overrides.mise.tools.st.a]\nb = 1\n", none("tools.st.a.b", "tools.st.a.b")},
	} {
		msgs, _ := overrideTable(t, tableTool, c.values, nil)
		if len(msgs) != 1 || msgs[0] != c.want {
			t.Errorf("%s: messages %q, want %q", c.name, msgs, c.want)
		}
	}
}

// TestOverrideTableRendered: with the merged values, the check reads the
// rendered tools.toml, so an override at the rendered key of a template
// package key is found and applied (D16 d).
func TestOverrideTableRendered(t *testing.T) {
	tool := "summary = \"T\"\ncategory = \"core\"\n\n[defaults]\nchannel = \"beta\"\n\n[mise.bootstrap.packages]\n" +
		"\"brew-cask:app<% with .config.channel %>@<% . %><% end %>\" = \"latest\"\n"
	cfg := source.NewObj()
	cfg.Set("channel", "beta")
	all := source.NewObj()
	all.Set("m", cfg)
	values := "[overrides.mise.bootstrap.packages.\"brew-cask:app@beta\"]\nappdir = \"/Applications\"\n"
	msgs, body := overrideTable(t, tool, values, all)
	if msgs != nil {
		t.Fatalf("messages %v", msgs)
	}
	want := "[bootstrap.packages.\"brew-cask:app@beta\"]\nappdir = \"/Applications\"  # override: macos.toml\nversion = \"latest\"\n"
	if !strings.Contains(body, want) {
		t.Errorf("the mise.toml\n%s\nhas no\n%s", body, want)
	}
	// Without the values, the check reads the raw file: the rendered key is
	// not there.
	msgs, _ = overrideTable(t, tool, values, nil)
	if len(msgs) != 1 || !strings.Contains(msgs[0], "no selected tool has mise.bootstrap.packages.brew-cask:app@beta.appdir") {
		t.Errorf("raw check: %v", msgs)
	}
}

// TestOverrideTableMiseEnv: the change is only for [mise]: a string only in
// [mise_env.<env>] keeps the none message (D15 j).
func TestOverrideTableMiseEnv(t *testing.T) {
	idx := openClone(t, source.Repo, map[string]string{"a/tools.toml": declaredTool + "\n[mise_env.base.tools]\nst = \"1\"\n"})
	vals := filepath.Join(t.TempDir(), "tools.toml")
	g := &Generator{Side: source.Repo, ToolsDir: idx.Source.ToolsDir(), Shown: "repo/tools", Values: vals, ValuesShown: "tools.toml", Index: idx, Tools: []string{"a"}}
	defer func() { _ = g.Close() }()
	for _, values := range []string{
		"[overrides.mise.tools.st]\nos = [ \"macos\" ]\n",
		"[overrides.mise_env.base.tools.st]\nos = [ \"macos\" ]\n",
	} {
		writeFile(t, vals, values)
		m := source.Messages(g.Overrides([]string{"a"}, []string{"base"}, false))
		if len(m) != 1 || !strings.Contains(m[0].Msg, ": no selected tool has ") {
			t.Errorf("%q: messages %v", values, m)
		}
	}
}
