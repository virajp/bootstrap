package misegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// tableTool is a macos tool with an entry of another via, two mise tools
// and a string setting.
const tableTool = `summary = "T"
category = "core"

[installers.p]
kind = "app"
rank = 1

[install.x]
via = "p"

[mise.settings]
k = "v"

[install.st]
via = "mise"
version = "1"

[install.tt]
via = "mise"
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

// TestOverrideTable: an [overrides.install."<key>"] string is the version,
// and a table merges into the entry (D4). An override of an entry of another
// via is valid and never reaches the mise file. Each [overrides.mise] path
// keeps the rule of today.
func TestOverrideTable(t *testing.T) {
	const note = "  # override: macos.toml"
	for _, c := range []struct {
		name, values, want string
	}{
		{"table leaf", "[overrides.install.st]\nos = [ \"macos\" ]\n", "[tools.st]\nos = [ \"macos\" ]" + note + "\nversion = \"1\"\n"},
		{"version leaf", "[overrides.install.st]\nversion = \"3\"\n", "[tools.st]\nversion = \"3\"" + note + "\n"},
		{"string version", "[overrides.install]\nst = \"3\"\n", "[tools.st]\nversion = \"3\"" + note + "\n"},
		{"another via", "[overrides.install.x]\nappdir = \"/Applications\"\n", "[tools.st]\nversion = \"1\"\n"},
	} {
		msgs, body := overrideTable(t, tableTool, c.values, nil)
		if msgs != nil {
			t.Errorf("%s: messages %v", c.name, msgs)
			continue
		}
		if !strings.Contains(body, c.want) || strings.Contains(body, "appdir") {
			t.Errorf("%s: the mise.toml\n%s\nhas no\n%s", c.name, body, c.want)
		}
	}

	for _, c := range []struct {
		name, values, want string
	}{
		{"an entry that the tool does not have", "[overrides.install.zz]\nversion = \"1\"\n",
			`overrides.install."zz" in macos.toml: no selected tool has [install."zz"] - an override changes an entry of a selected tool; write an own entry [install."zz"] instead`},
		{"a via", "[overrides.install.st]\nvia = \"p\"\n",
			`overrides.install."st".via in macos.toml: the via of an install entry is fixed - an override cannot change it`},
		{"the old path", "[overrides.mise.tools.st]\nversion = \"3\"\n",
			`[overrides.mise.tools] in macos.toml is the old path - write [overrides.install."<key>"]`},
		{"a leaf below a string setting", "[overrides.mise.settings.k]\nleaf = 1\n",
			"overrides.mise.settings.k.leaf in macos.toml: no selected tool has mise.settings.k.leaf - the path after overrides. is the path in macos/tools/<tool>/tools.toml"},
	} {
		msgs, _ := overrideTable(t, tableTool, c.values, nil)
		if len(msgs) != 1 || msgs[0] != c.want {
			t.Errorf("%s: messages %q, want %q", c.name, msgs, c.want)
		}
	}
}

// TestOverrideTableRendered: with the merged values, the check reads the
// rendered tools.toml, so an override at the rendered key of a template key
// is found and applied (D16 d).
func TestOverrideTableRendered(t *testing.T) {
	tool := "summary = \"T\"\ncategory = \"core\"\n\n[defaults]\nchannel = \"beta\"\n\n" +
		"[install.\"npm:app<% with .config.channel %>@<% . %><% end %>\"]\nvia = \"mise\"\nversion = \"latest\"\n"
	cfg := source.NewObj()
	cfg.Set("channel", "beta")
	all := source.NewObj()
	all.Set("m", cfg)
	values := "[overrides.install.\"npm:app@beta\"]\nos = [ \"macos\" ]\n"
	msgs, body := overrideTable(t, tool, values, all)
	if msgs != nil {
		t.Fatalf("messages %v", msgs)
	}
	want := "[tools.\"npm:app@beta\"]\nos = [ \"macos\" ]  # override: macos.toml\nversion = \"latest\"\n"
	if !strings.Contains(body, want) {
		t.Errorf("the mise.toml\n%s\nhas no\n%s", body, want)
	}
	// Without the values, the check reads the raw file: the rendered key is
	// not there.
	msgs, _ = overrideTable(t, tool, values, nil)
	if len(msgs) != 1 || !strings.Contains(msgs[0], `no selected tool has [install."npm:app@beta"]`) {
		t.Errorf("raw check: %v", msgs)
	}
}

// TestOverrideTableMiseEnv: an override of [install_env.<env>] needs the
// entry in that environment, and the old path names the new one.
func TestOverrideTableMiseEnv(t *testing.T) {
	idx := openClone(t, source.Repo, map[string]string{"a/tools.toml": declaredTool + "\n[install_env.base.st]\nvia = \"mise\"\nversion = \"1\"\n"})
	vals := filepath.Join(t.TempDir(), "tools.toml")
	g := &Generator{Side: source.Repo, ToolsDir: idx.Source.ToolsDir(), Shown: "repo/tools", Values: vals, ValuesShown: "tools.toml", Index: idx, Tools: []string{"a"}}
	defer func() { _ = g.Close() }()
	for values, want := range map[string]string{
		"[overrides.install.st]\nos = [ \"macos\" ]\n":             `no selected tool has [install."st"]`,
		"[overrides.install_env.ship.st]\nos = [ \"macos\" ]\n":    `no selected tool has [install_env.ship."st"]`,
		"[overrides.mise_env.base.tools.st]\nos = [ \"macos\" ]\n": `[overrides.mise_env.base.tools] in tools.toml is the old path - write [overrides.install_env.base."<key>"]`,
	} {
		writeFile(t, vals, values)
		m := source.Messages(g.Overrides([]string{"a"}, []string{"base", "ship"}, false))
		if len(m) != 1 || !strings.Contains(m[0].Msg, want) {
			t.Errorf("%q: messages %v", values, m)
		}
	}
	writeFile(t, vals, "[overrides.install_env.base.st]\nos = [ \"macos\" ]\n")
	if m := source.Messages(g.Overrides([]string{"a"}, []string{"base", "ship"}, false)); m != nil {
		t.Errorf("install_env override: %v", m)
	}
}
