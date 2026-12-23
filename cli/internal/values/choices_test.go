package values

import (
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// A value of a key of [choices] must be one of its choices.
func TestMergeChoices(t *testing.T) {
	idx := &source.Index{Names: []string{"a"}, Manifests: map[string]*source.Manifest{
		"a": {Tool: "a", Raw: obj(map[string]any{
			"defaults": map[string]any{"channel": ""},
			"choices":  map[string]any{"channel": []any{"", "beta"}},
		})},
	}}
	merge := func(user map[string]any) error {
		_, err := Merge(Input{Index: idx, Selected: []string{"a"}, User: obj(map[string]any{"a": user}),
			ShownRoot: "macos/tools", ShownValues: "macos.toml"})
		return err
	}
	for _, ok := range []map[string]any{{}, {"channel": "beta"}} {
		if err := merge(ok); err != nil {
			t.Errorf("Merge of %v: %v", ok, err)
		}
	}
	cases := []struct {
		user map[string]any
		want string
	}{
		{map[string]any{"channel": "rc"}, `[tools.a] of macos.toml sets channel to "rc", which is not one of its choices - the choices are "" and "beta"`},
		{map[string]any{"channel": 1}, `[tools.a] of macos.toml sets channel to 1, which is not one of its choices - the choices are "" and "beta"`},
	}
	for _, c := range cases {
		err := merge(c.user)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Merge of %v = %v, want %q", c.user, err, c.want)
		}
	}
}

// Each item of a list must be one of the choices, and the value has the shape
// of the default.
func TestMergeChoicesList(t *testing.T) {
	merge := func(defs, user map[string]any) error {
		idx := &source.Index{Names: []string{"a"}, Manifests: map[string]*source.Manifest{
			"a": {Tool: "a", Raw: obj(map[string]any{"defaults": defs,
				"choices": map[string]any{"items": []any{"one", "two"}, "s": []any{"x", "y"}}})},
		}}
		_, err := Merge(Input{Index: idx, Selected: []string{"a"}, User: obj(map[string]any{"a": user}),
			ShownRoot: "repo/tools", ShownValues: "tools.toml"})
		return err
	}
	defs := map[string]any{"items": []any{"one"}, "s": "x"}
	for _, c := range []struct {
		defs, user map[string]any
		want       string // Empty: no error.
	}{
		{defs, nil, ""},
		{defs, map[string]any{"items": []any{"two"}}, ""},
		{map[string]any{"items": []any{}}, nil, ""},
		{nil, map[string]any{"items": []any{"two"}}, ""},
		{defs, map[string]any{"items": []any{"two", "nope", 3}}, `[tools.a] of tools.toml sets items to a list with "nope", 3, not one of its choices - the choices are "one" and "two"`},
		{nil, map[string]any{"items": []any{"nope"}}, `[tools.a] of tools.toml sets items to a list with "nope", not one of its choices - the choices are "one" and "two"`},
		{defs, map[string]any{"items": "one"}, "[tools.a] of tools.toml sets items to a string, but it is a list in [defaults] of the tool - write a list there"},
		{defs, map[string]any{"s": []any{"x"}}, "[tools.a] of tools.toml sets s to a list, but it is a string in [defaults] of the tool - write a string there"},
		{map[string]any{"items": []any{"one", "bad"}}, nil, `repo/tools/a/tools.toml: [defaults] items has "bad", not one of its choices - the choices are "one" and "two"`},
	} {
		err := merge(c.defs, c.user)
		if c.want == "" && err != nil || c.want != "" && (err == nil || err.Error() != c.want) {
			t.Errorf("Merge of %v over %v = %v, want %q", c.user, c.defs, err, c.want)
		}
	}
}

// The shape of [choices].
func TestChoicesMessages(t *testing.T) {
	cases := []struct {
		v    any
		want []string
	}{
		{obj(map[string]any{"channel": []any{"", "beta"}}), nil},
		{"x", []string{"[choices] must be a table of lists of strings"}},
		{obj(map[string]any{"channel": []any{}}), []string{"[choices] channel must be a list of strings that is not empty"}},
		{obj(map[string]any{"channel": "beta"}), []string{"[choices] channel must be a list of strings that is not empty"}},
		{obj(map[string]any{"channel": []any{"beta", 1, "beta"}}), []string{"[choices] channel has 1 - each choice is a string", `[choices] channel has "beta" two times`}},
	}
	for _, c := range cases {
		got := source.ChoicesMessages(c.v)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("ChoicesMessages(%v) = %q, want %q", source.JSON(c.v), got, c.want)
		}
	}
}

// A dotted list choice key names a value below a table of the tool.
func TestMergeChoicesDotted(t *testing.T) {
	idx := &source.Index{Names: []string{"a"}, Manifests: map[string]*source.Manifest{
		"a": {Tool: "a", Raw: obj(map[string]any{
			"defaults": map[string]any{"browser": map[string]any{"channel": ""}},
			"choices":  map[string]any{"browser.channel": []any{"", "beta"}},
		})},
	}}
	merge := func(user map[string]any) error {
		_, err := Merge(Input{Index: idx, Selected: []string{"a"}, User: obj(map[string]any{"a": user}),
			ShownRoot: "macos/tools", ShownValues: "macos.toml"})
		return err
	}
	for _, ok := range []map[string]any{{}, {"browser": map[string]any{"channel": "beta"}}} {
		if err := merge(ok); err != nil {
			t.Errorf("Merge of %v: %v", ok, err)
		}
	}
	want := `[tools.a] of macos.toml sets browser.channel to "rc", which is not one of its choices - the choices are "" and "beta"`
	if err := merge(map[string]any{"browser": map[string]any{"channel": "rc"}}); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Merge = %v, want %q", err, want)
	}
}
