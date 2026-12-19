package values

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// contribIndex gives an index with the owner o and the contributing tool c,
// whose manifest is <c>.
func contribIndex(c map[string]any) *source.Index {
	return &source.Index{Names: []string{"c", "o"}, Manifests: map[string]*source.Manifest{
		"o": {Tool: "o", Raw: obj(map[string]any{"defaults": map[string]any{"path": "none"}})},
		"c": {Tool: "c", Raw: obj(c)},
	}}
}

// contribClone writes the owner o and the contributing tool c, whose
// tools.toml is <c>, into a new Mac clone and opens it: an [install] entry
// needs the reader of the source.
func contribClone(t *testing.T, c map[string]any) *source.Index {
	t.Helper()
	clone := t.TempDir()
	write := func(p string, m map[string]any) {
		var b strings.Builder
		if err := toml.NewEncoder(&b).Encode(m); err != nil {
			t.Fatal(err)
		}
		full := filepath.Join(clone, "macos", p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("categories.toml", map[string]any{"category": map[string]any{"core": map[string]any{"title": "Core"}}})
	write("tools/o/tools.toml", map[string]any{"summary": "O", "category": "core", "defaults": map[string]any{"path": "none"}})
	cm := map[string]any{"summary": "C", "category": "core"}
	for k, v := range c {
		cm[k] = v
	}
	write("tools/c/tools.toml", cm)
	idx, err := source.Source{Root: clone, Side: source.Macos}.Open()
	if err != nil {
		t.Fatalf("open: %v", source.Messages(err))
	}
	return idx
}

// The render of a contribution with the values and the install entries of
// the selected tools (D6).
func TestMergeContributionRender(t *testing.T) {
	inst := map[string]any{"x<% with .config.channel %>@<% . %><% end %>": map[string]any{"via": "cask"}}
	installers := map[string]any{"cask": map[string]any{"kind": "app", "rank": int64(1)}}
	const appdir = `<% $p := index .install.cask "x@beta" %><% if has $p "appdir" %><% $p.appdir %><% else %>~/Applications<% end %>`
	cases := []struct {
		name  string
		c     map[string]any
		over  map[string]any // [overrides.install]
		want  any            // The value path of o.
		err   string
		other map[string]any // Other values of o to examine.
	}{
		{name: "config", c: map[string]any{
			"defaults":    map[string]any{"channel": "beta"},
			"contributes": map[string]any{"o": map[string]any{"path": "/x/<% .config.channel %>"}},
		}, want: "/x/beta"},
		{name: "a list item and a plain string", c: map[string]any{
			"defaults":    map[string]any{"channel": "beta"},
			"contributes": map[string]any{"o": map[string]any{"path": "plain", "list": []any{"<% .config.channel %>", "b"}}},
		}, want: "plain", other: map[string]any{"list": []any{"beta", "b"}}},
		{name: "install without an override", c: map[string]any{
			"defaults":    map[string]any{"channel": "beta"},
			"install":     inst,
			"installers":  installers,
			"contributes": map[string]any{"o": map[string]any{"path": appdir}},
		}, want: "~/Applications"},
		{name: "install with a table override", c: map[string]any{
			"defaults":    map[string]any{"channel": "beta"},
			"install":     inst,
			"installers":  installers,
			"contributes": map[string]any{"o": map[string]any{"path": appdir}},
		}, over: map[string]any{"x@beta": map[string]any{"appdir": "/Applications"}},
			want: "/Applications"},
		{name: "install with a string override", c: map[string]any{
			"defaults":    map[string]any{"channel": "beta"},
			"install":     inst,
			"installers":  installers,
			"contributes": map[string]any{"o": map[string]any{"path": `<% (index .install.cask "x@beta").version %>`}},
		}, over: map[string]any{"x@beta": "1.2"},
			want: "1.2"},
		{name: "install with a table value and an override", c: map[string]any{
			"install":     map[string]any{"y": map[string]any{"via": "cask", "version": "latest", "appdir": "~/Apps"}},
			"installers":  installers,
			"contributes": map[string]any{"o": map[string]any{"path": `<% (index .install.cask "y").appdir %>-<% (index .install.cask "y").version %>`}},
		}, over: map[string]any{"y": map[string]any{"appdir": "/Applications"}},
			want: "/Applications-latest"},
		{name: "a missing key", c: map[string]any{
			"contributes": map[string]any{"o": map[string]any{"path": "<% .config.nope %>"}},
		}, err: "macos/tools/c/tools.toml: [contributes.o] path: cannot render: an expression has no value - a key is missing"},
		{name: "a render error", c: map[string]any{
			"contributes": map[string]any{"o": map[string]any{"path": "<% test.Fail \"bad\" %>"}},
		}, err: "macos/tools/c/tools.toml: [contributes.o] path: cannot render: template generation failed: bad"},
		{name: "no template", c: map[string]any{
			"contributes": map[string]any{"o": map[string]any{"path": "/plain"}},
		}, want: "/plain"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := Input{Index: contribClone(t, tc.c), Selected: []string{"o", "c"}, User: source.NewObj(), ShownRoot: "macos/tools", ShownValues: "macos.toml"}
			if tc.over != nil {
				in.InstallValues = obj(map[string]any{"overrides": map[string]any{"install": tc.over}})
			}
			res, err := Merge(in)
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("error %v, want %q", err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := res.Values["o"].Get("path"); got != tc.want {
				t.Errorf("path %v, want %v", got, tc.want)
			}
			for k, w := range tc.other {
				if got := res.Values["o"].Get(k); !reflect.DeepEqual(got, w) {
					t.Errorf("%s %v, want %v", k, got, w)
				}
			}
		})
	}
}

// Pass 1 runs the derive scripts once; pass 2 reuses their output, and a
// contribution reads the derived value of its tool.
func TestMergeContributionDeriveOnce(t *testing.T) {
	idx := contribIndex(map[string]any{
		"contributes": map[string]any{"o": map[string]any{"path": "<% .config.d %>"}},
	})
	calls := 0
	res, err := Merge(Input{Index: idx, Selected: []string{"o", "c"}, User: source.NewObj(), ShownRoot: "macos/tools", ShownValues: "macos.toml",
		Derive: func(tools []string, base map[string]*source.Obj) (map[string]*source.Obj, error) {
			calls++
			return map[string]*source.Obj{"c": obj(map[string]any{"d": "derived"})}, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("derive ran %d times, want 1", calls)
	}
	if got := res.Values["o"].Get("path"); got != "derived" {
		t.Errorf("path %v, want derived", got)
	}
	if res.Derived["c"] == nil {
		t.Error("no derived values of c")
	}
}

// Two templates that render to the same value give no conflict; two that
// render to different values give the conflict message of today.
func TestMergeContributionConflict(t *testing.T) {
	mk := func(v string) *source.Manifest {
		return &source.Manifest{Raw: obj(map[string]any{
			"defaults":    map[string]any{"v": v},
			"contributes": map[string]any{"o": map[string]any{"path": "<% .config.v %>"}},
		})}
	}
	for _, tc := range []struct{ a, b, err string }{{"x", "x", ""}, {"x", "y", "set [contributes.o] path to different values"}} {
		idx := &source.Index{Names: []string{"a", "b", "o"}, Manifests: map[string]*source.Manifest{
			"o": {Tool: "o", Raw: obj(map[string]any{})}, "a": mk(tc.a), "b": mk(tc.b),
		}}
		_, err := Merge(Input{Index: idx, Selected: []string{"o", "a", "b"}, User: source.NewObj(), ShownRoot: "macos/tools", ShownValues: "macos.toml"})
		if tc.err == "" && err != nil {
			t.Errorf("%s/%s: %v", tc.a, tc.b, err)
		}
		if tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
			t.Errorf("%s/%s: error %v, want %q", tc.a, tc.b, err, tc.err)
		}
	}
}

// The render reads .env and env.Getenv through Input.Getenv, as misegen
// does with its Getenv.
func TestMergeContributionGetenv(t *testing.T) {
	idx := contribIndex(map[string]any{
		"contributes": map[string]any{"o": map[string]any{"path": `<% .env.HOME %>-<% .env.USER %>-<% env.Getenv "T_VAR" %>`}},
	})
	env := map[string]string{"HOME": "/h", "USER": "u", "T_VAR": "v"}
	res, err := Merge(Input{Index: idx, Selected: []string{"o", "c"}, User: source.NewObj(), ShownRoot: "macos/tools", ShownValues: "macos.toml",
		Getenv: func(n string) string { return env[n] }})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Values["o"].Get("path"); got != "/h-u-v" {
		t.Errorf("path %v, want /h-u-v", got)
	}
}

// A { from } choice whose parent segment holds a value that is not a table
// is a code-2 problem, also with NoPickCheck: the pick rule never replaces
// that value.
func TestPickRuleNonTableParent(t *testing.T) {
	idx := &source.Index{Names: []string{"o"}, Manifests: map[string]*source.Manifest{
		"o": {Tool: "o", Raw: obj(map[string]any{
			"defaults": map[string]any{"defaults": "x", "features": map[string]any{}},
			"choices":  map[string]any{"defaults.features.f": map[string]any{"from": "features.f"}},
		})},
	}}
	for _, noPick := range []bool{false, true} {
		_, err := Merge(Input{Index: idx, Selected: []string{"o"}, User: source.NewObj(), ShownRoot: "macos/tools", ShownValues: "macos.toml", NoPickCheck: noPick})
		const want = `the values of o set defaults to "x", which is not a table - the [choices] key defaults.features.f needs a table there`
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("NoPickCheck %v: error %v, want %q", noPick, err, want)
		}
	}
}
