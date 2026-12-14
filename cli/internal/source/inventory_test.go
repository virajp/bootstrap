package source

import (
	"reflect"
	"strings"
	"testing"
)

// TestKinds: the [kinds] entries of the Mac side, in the order of the tools,
// then of each file.
func TestKinds(t *testing.T) {
	x, got := openSide(t, Macos, map[string]string{
		"a/tools.toml":        macTool("[kinds.\"p:\"]\nkind = \"terminal app\"\nrank = 1\nnote = \"stays.\"\n[kinds.\"[mise.tools]\"]\nkind = \"terminal app\"\nrank = 1\n"),
		"b/tools.toml":        macTool("[kinds.\"q:\"]\nkind = \"desktop app\"\nrank = 2\nnote = \"uninstall it.\"\n"),
		"b/scripts/inventory": "#!/bin/bash\n",
	})
	if got != nil {
		t.Fatalf("open: %v", got)
	}
	want := []PackageKind{
		{Prefix: "p:", Label: "terminal app", Rank: 1, Note: "stays.", Tool: "a"},
		{Prefix: MiseToolsKind, Label: "terminal app", Rank: 1, Tool: "a"},
		{Prefix: "q:", Label: "desktop app", Rank: 2, Note: "uninstall it.", Tool: "b"},
	}
	if k := x.Kinds(); !reflect.DeepEqual(k, want) {
		t.Errorf("kinds = %+v, want %+v", k, want)
	}
}

func TestKindsBad(t *testing.T) {
	const at = "macos/tools/a/tools.toml: "
	cases := []struct {
		name string
		side Side
		tree map[string]string
		want []string
	}{
		{"not a table", Macos, map[string]string{"a/tools.toml": macTool("kinds = 1\n")},
			[]string{at + "[kinds] must be a table of [kinds.\"<prefix>\"] tables"}},
		{"entry not a table", Macos, map[string]string{"a/tools.toml": macTool("[kinds]\n\"p:\" = 1\n")},
			[]string{at + "[kinds.\"p:\"] must be a table"}},
		{"bad keys", Macos, map[string]string{"a/tools.toml": macTool("[kinds.\"p:\"]\nkind = \"\"\nrank = \"1\"\nnote = 2\ncolour = 1\n")}, []string{
			at + "[kinds.\"p:\"] colour is not a key of a kind - the keys are kind, rank and note",
			at + "[kinds.\"p:\"] kind must be a string that is not empty",
			at + "[kinds.\"p:\"] rank must be an integer",
			at + "[kinds.\"p:\"] note must be a string",
		}},
		{"missing keys", Macos, map[string]string{"a/tools.toml": macTool("[kinds.\"p:\"]\n")}, []string{
			at + "[kinds.\"p:\"] kind must be a string that is not empty",
			at + "[kinds.\"p:\"] rank must be an integer",
		}},
		{"two owners", Macos, map[string]string{
			"a/tools.toml": macTool("[kinds.\"p:\"]\nkind = \"k\"\nrank = 1\n"),
			"b/tools.toml": macTool("[kinds.\"p:\"]\nkind = \"k\"\nrank = 2\n"),
		}, []string{"[kinds.\"p:\"] is declared in macos/tools/a and in macos/tools/b - keep one"}},
		{"repo kinds", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, "[kinds.\"p:\"]\nkind = \"k\"\nrank = 1\n")},
			[]string{"repo/tools/a/tools.toml: kinds is for Mac tools only"}},
		{"repo inventory", Repo, map[string]string{"a/tools.toml": envTool(`[ "dev" ]`, ""), "a/scripts/inventory": "#!/bin/bash\n"},
			[]string{"repo/tools/a/tools.toml: scripts/inventory is for Mac tools only"}},
		{"mac script list", Macos, map[string]string{"a/tools.toml": macTool(""), "a/scripts/build": "#!/bin/bash\n"},
			[]string{at + "scripts/build is not a script of a tool - the scripts are scripts/derive, scripts/check, scripts/after, scripts/detect, scripts/inventory, scripts/migrate-<tool>, scripts/default-<feature> and scripts/question-<name>"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got := openSide(t, c.side, c.tree)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("messages:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}
