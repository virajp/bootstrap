package core

import (
	"reflect"
	"slices"
	"testing"
)

func TestEffect(t *testing.T) {
	sd := macFixture(t, "format = 3\n[tools.a]\n[tools.b]\n")
	st, err := Open(sd)
	if err != nil {
		t.Fatal(problems(err))
	}
	// A removal takes the dependency with no table that no tool needs; the
	// values file does not change.
	e, err := st.Effect([]Item{{Kind: RemoveTool, Names: []string{"b"}}})
	if err != nil {
		t.Fatal(problems(err))
	}
	if got := sortedKeys(e.Removed); !reflect.DeepEqual(got, []string{"b", "e"}) || len(e.Added) != 0 || len(e.Unneeded) != 0 {
		t.Errorf("removed %v added %v unneeded %v", got, sortedKeys(e.Added), e.Unneeded)
	}
	// An add after the removal: b starts with an empty table, e stays the
	// dependency that it was, and no tool is a removed tool (D9).
	e, err = st.Effect([]Item{{Kind: RemoveTool, Names: []string{"b"}}, {Kind: AddTool, Names: []string{"b"}}})
	if err != nil {
		t.Fatal(problems(err))
	}
	if !reflect.DeepEqual(sortedKeys(e.Added), []string{"b"}) || !reflect.DeepEqual(sortedKeys(e.Direct), []string{"b"}) || len(e.Removed) != 0 {
		t.Errorf("added %v direct %v removed %v", sortedKeys(e.Added), sortedKeys(e.Direct), sortedKeys(e.Removed))
	}
	// A new tool: it is direct, its dependency is not.
	st, err = Open(macFixture(t, "format = 3\n[tools.a]\n"))
	if err != nil {
		t.Fatal(problems(err))
	}
	if e, err = st.Effect([]Item{{Kind: AddTool, Names: []string{"b"}}}); err != nil {
		t.Fatal(problems(err))
	}
	if !reflect.DeepEqual(sortedKeys(e.Added), []string{"b", "e"}) || !reflect.DeepEqual(sortedKeys(e.Direct), []string{"b"}) {
		t.Errorf("added %v direct %v", sortedKeys(e.Added), sortedKeys(e.Direct))
	}
	// The problem of an item that Plan refuses.
	if _, err := st.Effect([]Item{{Kind: AddTool, Names: []string{"b"}}, {Kind: RemoveTool, Names: []string{"e"}}}); !slices.Equal(problems(err), []string{"e is needed by b - remove b first"}) {
		t.Errorf("problems %q", problems(err))
	}
}

// TestEffectReasons: an item with nothing to add has the reason that Plan gives. A
// pack that gives a table to a dependency of another item has something to add.
func TestEffectReasons(t *testing.T) {
	for _, c := range []struct {
		name  string
		items []Item
		want  []string
	}{
		{"a tool of the file", []Item{{Kind: AddTool, Names: []string{"a"}}}, []string{"a is already selected"}},
		{"a new tool", []Item{{Kind: AddTool, Names: []string{"b"}}}, nil},
		{"the same tool again", []Item{{Kind: AddTool, Names: []string{"b"}}, {Kind: AddTool, Names: []string{"b"}}}, []string{"b is already selected"}},
		{"a table for a dependency", []Item{{Kind: AddTool, Names: []string{"b"}}, {Kind: AddTool, Names: []string{"e"}}}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := macFixture(t, "format = 3\n[tools.a]\n")
			(&fakeSync{}).install(t, sd)
			st, err := Open(sd)
			if err != nil {
				t.Fatal(problems(err))
			}
			e, err := st.Effect(c.items)
			if err != nil {
				t.Fatal(problems(err))
			}
			p, err := Plan(sd, List{Items: c.items}, Options{DryRun: true})
			if err != nil {
				t.Fatal(problems(err))
			}
			if !slices.Equal(e.Reasons, c.want) || !slices.Equal(p.Reasons, c.want) {
				t.Errorf("the effect %q, the plan %q, want %q", e.Reasons, p.Reasons, c.want)
			}
		})
	}
}
