package values

import (
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// pickIndex gives an index with the owner o, which declares the { from }
// choice "defaults.features.f", and a contributor tool for each name of
// <contributors>. The tool z contributes too, but is never selected.
func pickIndex(contributors ...string) *source.Index {
	ms := map[string]*source.Manifest{
		"o": {Tool: "o", Raw: obj(map[string]any{
			"defaults": map[string]any{"defaults": map[string]any{"features": map[string]any{}}},
			"choices":  map[string]any{"defaults.features.f": map[string]any{"from": "features.f"}},
		})},
	}
	names := []string{"o"}
	for _, c := range append(contributors, "z") {
		ms[c] = &source.Manifest{Tool: c, Raw: obj(map[string]any{
			"contributes": map[string]any{"o": map[string]any{"features": map[string]any{"f": map[string]any{c: map[string]any{"x": c}}}}},
		})}
		names = append(names, c)
	}
	return &source.Index{Names: names, Manifests: ms}
}

func pickMerge(idx *source.Index, selected []string, user map[string]any, noCheck bool) (*Result, error) {
	u := source.NewObj()
	if user != nil {
		u = obj(map[string]any{"o": user})
	}
	return Merge(Input{Index: idx, Selected: selected, User: u, ShownRoot: "macos/tools", ShownValues: "macos.toml", NoPickCheck: noCheck})
}

func pickUser(v any) map[string]any {
	return map[string]any{"defaults": map[string]any{"features": map[string]any{"f": v}}}
}

func pickValue(r *Result) any {
	return getpath(r.Values["o"], []string{"defaults", "features", "f"})
}

// The pick rule of a { from } choice: 0, 1 and 2 candidates, a set pick, a
// wrong pick, a pick that is not a string, a missing from path.
func TestMergePick(t *testing.T) {
	cases := []struct {
		name     string
		idx      *source.Index
		selected []string
		user     map[string]any
		want     any    // The merged pick.
		err      string // A part of the problem.
		pick     Pick
	}{
		{name: "0 candidates", idx: pickIndex(), selected: []string{"o"}, want: "",
			pick: Pick{Owner: "o", Key: "defaults.features.f", From: "features.f"}},
		{name: "1 candidate", idx: pickIndex("a", "b"), selected: []string{"o", "a"}, want: "a",
			pick: Pick{Owner: "o", Key: "defaults.features.f", From: "features.f", Tool: "a", Candidates: []string{"a"}}},
		{name: "1 candidate and an empty value", idx: pickIndex("a"), selected: []string{"o", "a"}, user: pickUser(""), want: "a",
			pick: Pick{Owner: "o", Key: "defaults.features.f", From: "features.f", Tool: "a", Candidates: []string{"a"}}},
		{name: "2 candidates and no pick", idx: pickIndex("a", "b"), selected: []string{"o", "a", "b"},
			err: `[tools.o] of macos.toml has no pick for defaults.features.f - the candidates are "a" and "b" - add defaults.features.f = "a" to [tools.o]`},
		{name: "2 candidates and a pick", idx: pickIndex("a", "b"), selected: []string{"o", "a", "b"}, user: pickUser("b"), want: "b",
			pick: Pick{Owner: "o", Key: "defaults.features.f", From: "features.f", Tool: "b", Candidates: []string{"a", "b"}}},
		{name: "a wrong pick", idx: pickIndex("a", "b"), selected: []string{"o", "a", "b"}, user: pickUser("z"),
			err: `[tools.o] of macos.toml sets defaults.features.f to "z", which is not one of the tools that give features.f - the candidates are "a" and "b"`},
		{name: "a wrong pick with 0 candidates", idx: pickIndex("a"), selected: []string{"o"}, user: pickUser("a"),
			err: `[tools.o] of macos.toml sets defaults.features.f to "a", which is not one of the tools that give features.f - the candidates are none`},
		{name: "a pick that is not a string", idx: pickIndex("a", "b"), selected: []string{"o", "a", "b"}, user: pickUser(int64(1)),
			err: `[tools.o] of macos.toml sets defaults.features.f to 1, which is not one of the tools that give features.f`},
	}
	for _, c := range cases {
		r, err := pickMerge(c.idx, c.selected, c.user, false)
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%s: Merge = %v, want %q", c.name, err, c.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: Merge: %v", c.name, err)
			continue
		}
		if got := pickValue(r); got != c.want {
			t.Errorf("%s: the pick = %v, want %v", c.name, got, c.want)
		}
		if len(r.Picks) != 1 || !reflect.DeepEqual(r.Picks[0], c.pick) {
			t.Errorf("%s: Picks = %+v, want %+v", c.name, r.Picks, c.pick)
		}
	}
}

// A missing from path gives 0 candidates, and the tables of the key path.
func TestMergePickMissingFrom(t *testing.T) {
	idx := &source.Index{Names: []string{"o"}, Manifests: map[string]*source.Manifest{
		"o": {Tool: "o", Raw: obj(map[string]any{
			"choices": map[string]any{"defaults.features.f": map[string]any{"from": "features.f"}},
		})},
	}}
	r, err := pickMerge(idx, []string{"o"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := pickValue(r); got != "" {
		t.Errorf("the pick = %v, want an empty string", got)
	}
	// The defaults of the manifest stay as they are.
	if idx.Manifests["o"].Raw.Has("defaults") {
		t.Errorf("the manifest changed: %s", source.JSON(idx.Manifests["o"].Raw))
	}
}

// NoPickCheck keeps the rule, reports no pick problem, and gives the
// candidates of each pick.
func TestMergePickNoCheck(t *testing.T) {
	idx := pickIndex("a", "b")
	r, err := pickMerge(idx, []string{"o", "a", "b"}, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []Pick{{Owner: "o", Key: "defaults.features.f", From: "features.f", Candidates: []string{"a", "b"}}}
	if !reflect.DeepEqual(r.Picks, want) || !r.Picks[0].Missing() || r.Picks[0].Wrong() {
		t.Errorf("Picks = %+v, want %+v (missing)", r.Picks, want)
	}
	if got := pickValue(r); got != "" {
		t.Errorf("the pick = %v, want an empty string", got)
	}
	r, err = pickMerge(idx, []string{"o", "a", "b"}, pickUser("z"), true)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Picks[0].Wrong() || !r.Picks[0].Missing() || r.Picks[0].Tool != "z" {
		t.Errorf("Picks = %+v, want the wrong pick z", r.Picks)
	}
}

// Two { from } choices of the selected tools must not end in the same
// segment.
func TestMergePickSameSegment(t *testing.T) {
	idx := pickIndex("a")
	idx.Manifests["a"].Raw.Set("choices", obj(map[string]any{"g.f": map[string]any{"from": "x"}}))
	_, err := pickMerge(idx, []string{"o", "a"}, nil, true)
	want := "macos/tools/a/tools.toml [choices] g.f and macos/tools/o/tools.toml [choices] defaults.features.f end in the same segment f - rename one"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Merge = %v, want %q", err, want)
	}
}

// The picks of the selected tools are sorted by owner, then key.
func TestMergePicksOrder(t *testing.T) {
	idx := pickIndex("a")
	idx.Manifests["a"].Raw.Set("choices", obj(map[string]any{"h": map[string]any{"from": "x"}, "g": map[string]any{"from": "x"}}))
	r, err := pickMerge(idx, []string{"o", "a"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range r.Picks {
		got = append(got, p.Owner+":"+p.Key)
	}
	if want := []string{"a:g", "a:h", "o:defaults.features.f"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Picks = %v, want %v", got, want)
	}
}
