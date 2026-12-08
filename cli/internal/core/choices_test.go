package core

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

func readRaw(t *testing.T, text string) *source.Obj {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tools.toml")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := source.ReadTOML(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

const channelTool = `[defaults]
channel = ""

[choices]
channel = [ "", "beta", "nightly" ]

[mise.bootstrap.packages]
"brew-cask:app<% with .config.channel %>@<% . %><% end %>" = "latest"
"brew:tool" = "latest"
`

// A template key is rendered with the defaults, then once for each other
// choice.
func TestToolKeys(t *testing.T) {
	got := toolKeys(readRaw(t, channelTool), "/home")
	want := []choiceKey{
		{Package: Package{kindPackage, "brew-cask:app"}, def: true},
		{Package: Package{kindPackage, "brew-cask:app@beta"}, choice: Choice{"channel", "beta"}},
		{Package: Package{kindPackage, "brew-cask:app@nightly"}, choice: Choice{"channel", "nightly"}},
		{Package: Package{kindPackage, "brew:tool"}, def: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("toolKeys = %+v, want %+v", got, want)
	}
}

// The default wins; else the first installed choice in the order of
// [choices].
func TestInstalledChoice(t *testing.T) {
	raw := readRaw(t, `[defaults]
channel = ""

[choices]
channel = [ "", "beta", "nightly" ]

[mise.bootstrap.packages]
"brew-cask:app<% with .config.channel %>@<% . %><% end %>" = "latest"
`)
	keys := toolKeys(raw, "/home")
	have := func(names ...string) map[Package]bool {
		m := map[Package]bool{}
		for _, n := range names {
			m[Package{kindPackage, n}] = true
		}
		return m
	}
	cases := []struct {
		name string
		have map[Package]bool
		want Choice
		ok   bool
	}{
		{"default only", have("brew-cask:app"), Choice{}, false},
		{"default and beta", have("brew-cask:app", "brew-cask:app@beta"), Choice{}, false},
		{"beta", have("brew-cask:app@beta"), Choice{"channel", "beta"}, true},
		{"nightly and beta", have("brew-cask:app@nightly", "brew-cask:app@beta"), Choice{"channel", "beta"}, true},
		{"none", have(), Choice{}, false},
	}
	for _, c := range cases {
		got, ok := installedChoice(keys, c.have)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: installedChoice = %v %v, want %v %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

// Items writes the installed choice of an added tool.
func TestItemsChoice(t *testing.T) {
	d := &Detection{State: &State{}, Choices: map[string]Choice{"app": {"channel", "beta"}, "other": {"channel", "nightly"}}}
	got := d.Items([]string{"app"}, nil)
	want := []Item{
		{Kind: AddTool, Names: []string{"app"}},
		{Kind: SetValue, Names: []string{"app"}, Key: "channel", Value: "beta"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Items = %+v, want %+v", got, want)
	}
}
