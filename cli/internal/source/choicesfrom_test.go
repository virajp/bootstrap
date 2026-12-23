package source

import (
	"reflect"
	"strings"
	"testing"
)

func choicesObj(m map[string]any) *Obj { return FromMap(m).(*Obj) }

// The { from } entries of [choices] and their shape.
func TestChoicesFrom(t *testing.T) {
	cases := []struct {
		name string
		v    map[string]any
		msgs []string
		from map[string]string
		list map[string][]string
	}{
		{
			name: "valid from",
			v:    map[string]any{"defaults.features.f": map[string]any{"from": "features.f"}},
			from: map[string]string{"defaults.features.f": "features.f"},
			list: map[string][]string{},
		},
		{
			name: "dotted list key",
			v:    map[string]any{"a.channel": []any{"", "beta"}},
			from: map[string]string{},
			list: map[string][]string{"a.channel": {"", "beta"}},
		},
		{
			name: "empty from",
			v:    map[string]any{"f": map[string]any{"from": ""}},
			msgs: []string{"[choices] f: a table must have only the key from, a dotted path"},
			from: map[string]string{},
			list: map[string][]string{},
		},
		{
			name: "from with an empty segment",
			v:    map[string]any{"f": map[string]any{"from": "features..f"}},
			msgs: []string{"[choices] f: a table must have only the key from, a dotted path"},
			from: map[string]string{},
			list: map[string][]string{},
		},
		{
			name: "another key",
			v:    map[string]any{"f": map[string]any{"from": "features.f", "to": "x"}},
			msgs: []string{"[choices] f: a table must have only the key from, a dotted path"},
			from: map[string]string{},
			list: map[string][]string{},
		},
		{
			name: "a key with an empty segment",
			v:    map[string]any{"defaults..f": map[string]any{"from": "features.f"}},
			msgs: []string{`[choices] "defaults..f": each segment of a dotted key must not be empty`},
			from: map[string]string{},
			list: map[string][]string{},
		},
		{
			name: "a last segment out of form",
			v:    map[string]any{"defaults.Feature_F": map[string]any{"from": "features.f"}},
			msgs: []string{"[choices] defaults.Feature_F: the last segment of the key of a { from } choice must match [a-z0-9][a-z0-9-]*"},
			from: map[string]string{"defaults.Feature_F": "features.f"},
			list: map[string][]string{},
		},
	}
	for _, c := range cases {
		raw := choicesObj(map[string]any{"choices": c.v})
		got := ChoicesMessages(raw.Get("choices"))
		if strings.Join(got, "|") != strings.Join(c.msgs, "|") {
			t.Errorf("%s: ChoicesMessages = %q, want %q", c.name, got, c.msgs)
		}
		if f := ChoicesFrom(raw); !reflect.DeepEqual(f, c.from) {
			t.Errorf("%s: ChoicesFrom = %v, want %v", c.name, f, c.from)
		}
		if l := Choices(raw); !reflect.DeepEqual(l, c.list) {
			t.Errorf("%s: Choices = %v, want %v", c.name, l, c.list)
		}
	}
	if got := ChoicesFrom(nil); len(got) != 0 {
		t.Errorf("ChoicesFrom(nil) = %v", got)
	}
}

// Each item of a list of [defaults] must be one of the [choices] of its key.
func TestDefaultsChoices(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"macos/categories.toml": "[category.core]\ntitle = \"Core\"\n",
		"macos/tools/a/tools.toml": "summary = \"A\"\ncategory = \"core\"\n[defaults]\ngood = [ \"x\" ]\n[defaults.sub]\nbad = [ \"x\", \"z\", 1 ]\n" +
			"[choices]\ngood = [ \"x\" ]\n\"sub.bad\" = [ \"x\", \"y\" ]\n",
	})
	_, err := Source{Root: root, Side: Macos}.Open()
	want := `macos/tools/a/tools.toml: [defaults] sub.bad has "z", 1, not one of its choices - the choices are "x" and "y"`
	if m := Messages(err); len(m) != 1 || m[0].Msg != want || m[0].Code != 2 {
		t.Errorf("messages %+v, want %q", m, want)
	}
}
