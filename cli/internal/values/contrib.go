package values

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tmpl"
)

// The render of the contributions (D10): a string of a [contributes.<owner>]
// table can be a template. It renders with the values of its own tool, the
// contributing tool: .config holds the values of that tool after pass 1 of
// the merge, .env holds HOME and USER, and .packages the packages of that
// tool (Packages). Pass 2 merges the rendered contributions.

// isTemplate tells if <s> holds a template.
func isTemplate(s string) bool { return strings.Contains(s, "<%") }

// hasTemplate tells if a string of <v> holds a template.
func hasTemplate(v any) bool {
	switch x := v.(type) {
	case string:
		return isTemplate(x)
	case *source.Obj:
		for _, k := range x.Keys() {
			if hasTemplate(x.Get(k)) {
				return true
			}
		}
	case []any:
		for _, e := range x {
			if hasTemplate(e) {
				return true
			}
		}
	}
	return false
}

// contributionsOf gives the [contributes.<owner>] tables of the manifest
// <raw>, as Merge reads them: the owners whose value is a table.
func contributionsOf(raw *source.Obj) *source.Obj {
	c := source.NewObj()
	if co, ok := raw.Get("contributes").(*source.Obj); ok {
		for _, k := range co.Keys() {
			if _, ok := co.Get(k).(*source.Obj); ok {
				c.Set(k, co.Get(k))
			}
		}
	}
	return c
}

// needsRender tells if a contribution of a selected tool holds a template.
func needsRender(in Input) bool {
	if in.Index == nil {
		return false
	}
	for _, n := range sortedUnique(in.Selected) {
		if m, ok := in.Index.Manifests[n]; ok && hasTemplate(contributionsOf(m.Raw)) {
			return true
		}
	}
	return false
}

// renderMerge is Merge with a contribution that holds a template. Pass 1
// merges the contributions as they are, and runs the derive scripts; pass 2
// merges the rendered contributions and reuses their output (D15 h).
func renderMerge(in Input) (*Result, error) {
	first := in
	first.NoPickCheck = true
	var derived map[string]*source.Obj
	if in.Derive != nil {
		first.Derive = func(tools []string, base map[string]*source.Obj) (map[string]*source.Obj, error) {
			d, err := in.Derive(tools, base)
			derived = d
			return d, err
		}
	}
	r1, err := mergePass(first, pass{first: true})
	if err != nil {
		return nil, err
	}
	getenv := in.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	rendered := map[string]*source.Obj{}
	var probs []*fail.Error
	for _, t := range r1.Tools {
		m := in.Index.Manifests[t]
		c := contributionsOf(m.Raw)
		if !hasTemplate(c) {
			continue
		}
		at := fmt.Sprintf("%s/%s/tools.toml: ", in.ShownRoot, t)
		config, err := toTemplate(r1.Values[t])
		if err != nil {
			probs = append(probs, fail.New(fail.Usage, "%scannot build the context of the render", at))
			continue
		}
		ctx := map[string]any{"config": config, "env": renderEnv(getenv)}
		pkgs, err := Packages(m.Raw, ctx, in.MiseOverrides, getenv)
		if err != nil {
			probs = append(probs, fail.New(fail.Usage, "%s[mise.bootstrap.packages] %s", at, err))
			continue
		}
		ctx["packages"] = pkgs
		out := source.NewObj()
		for _, owner := range c.Keys() {
			v, msgs := renderValue(c.Get(owner), ctx, getenv, nil)
			for _, msg := range msgs {
				probs = append(probs, fail.New(fail.Usage, "%s[contributes.%s] %s", at, owner, msg))
			}
			out.Set(owner, v)
		}
		rendered[t] = out
	}
	if len(probs) > 0 {
		return nil, source.Problems(probs)
	}
	second := in
	if in.Derive != nil {
		second.Derive = func([]string, map[string]*source.Obj) (map[string]*source.Obj, error) { return derived, nil }
	}
	return mergePass(second, pass{contribs: rendered})
}

// renderEnv is the .env of a render: HOME and USER of <getenv>.
func renderEnv(getenv func(string) string) map[string]any {
	return map[string]any{"HOME": getenv("HOME"), "USER": getenv("USER")}
}

// toTemplate gives <v> with the types of a template context.
func toTemplate(v any) (any, error) {
	if v == nil {
		return map[string]any{}, nil
	}
	return tmpl.DecodeJSON([]byte(source.JSON(v)))
}

// render renders the template <s> with <ctx>, as misegen renders a
// tools.toml: a missing key gives "<no value>", which is an error here.
// env.Getenv reads <getenv>.
func render(s string, ctx any, getenv func(string) string) (string, error) {
	out, err := tmpl.Render("contribution", []byte(s), ctx, &tmpl.Options{MissingKey: "default", Env: getenv})
	if err != nil {
		return "", fmt.Errorf("%s", tmpl.Message(err))
	}
	if bytes.Contains(out, []byte("<no value>")) {
		return "", fmt.Errorf("an expression has no value - a key is missing")
	}
	return string(out), nil
}

// renderValue renders each string of <v> that holds a template, with <ctx>.
// <path> is the key path of <v>; a list item is <key>[<i>]. It gives the
// rendered value and a "<path>: cannot render: <reason>" message for each
// string whose render fails.
func renderValue(v any, ctx any, getenv func(string) string, path []string) (any, []string) {
	switch x := v.(type) {
	case string:
		if !isTemplate(x) {
			return x, nil
		}
		s, err := render(x, ctx, getenv)
		if err != nil {
			return x, []string{fmt.Sprintf("%s: cannot render: %s", strings.Join(path, "."), err)}
		}
		return s, nil
	case *source.Obj:
		out := source.NewObj()
		var msgs []string
		for _, k := range x.Keys() {
			e, m := renderValue(x.Get(k), ctx, getenv, append(append([]string(nil), path...), k))
			out.Set(k, e)
			msgs = append(msgs, m...)
		}
		return out, msgs
	case []any:
		out := make([]any, len(x))
		var msgs []string
		for i, e := range x {
			p := append([]string(nil), path...)
			if len(p) > 0 {
				p[len(p)-1] += "[" + strconv.Itoa(i) + "]"
			}
			r, m := renderValue(e, ctx, getenv, p)
			out[i] = r
			msgs = append(msgs, m...)
		}
		return out, msgs
	}
	return v, nil
}

// Packages gives the .packages of a render of the tool of the manifest
// <raw>: each key of its [mise.bootstrap.packages], rendered with <ctx>
// when it holds a template, to its value with the override of the
// [overrides.mise] table <over> at bootstrap.packages.<key> (D5: a table
// over a string makes the string { version = <string> }, then the tables
// merge; any other override replaces the value). A value is a string or a
// table, with the types of a template context. env.Getenv of a key reads
// <getenv> (nil: the process environment). The error names the key whose
// render fails.
func Packages(raw *source.Obj, ctx map[string]any, over *source.Obj, getenv func(string) string) (map[string]any, error) {
	out := map[string]any{}
	pkgs, ok := getpath(raw, []string{"mise", "bootstrap", "packages"}).(*source.Obj)
	if !ok {
		return out, nil
	}
	var ovs *source.Obj
	if over != nil {
		ovs, _ = getpath(over, []string{"bootstrap", "packages"}).(*source.Obj)
	}
	for _, k := range pkgs.Keys() {
		key := k
		if isTemplate(k) {
			s, err := render(k, ctx, getenv)
			if err != nil {
				return nil, fmt.Errorf("%s: cannot render: %s", k, err)
			}
			key = s
		}
		v := pkgs.Get(k)
		if ovs != nil && ovs.Has(key) {
			v = liftMerge(v, ovs.Get(key))
		}
		tv, err := toTemplate(v)
		if err != nil {
			return nil, fmt.Errorf("%s: cannot build the context of the render", k)
		}
		out[key] = tv
	}
	return out, nil
}

// liftMerge merges the override <o> into the package value <v> (D5).
func liftMerge(v, o any) any {
	if _, ok := o.(*source.Obj); !ok {
		return o
	}
	if s, ok := v.(string); ok {
		t := source.NewObj()
		t.Set("version", s)
		v = t
	}
	return replaceMerge(v, o)
}

// MiseOverridesOf gives the [overrides.mise] table of the values <raw>, or
// nil.
func MiseOverridesOf(raw *source.Obj) *source.Obj {
	if raw == nil {
		return nil
	}
	o, _ := getpath(raw, []string{"overrides", "mise"}).(*source.Obj)
	return o
}

// MiseOverridesFile gives the [overrides.mise] table of the values file
// <path>, or nil: also for no file, or a file that does not parse (its
// reader reports that).
func MiseOverridesFile(path string) *source.Obj {
	if path == "" {
		return nil
	}
	raw, err := source.ReadTOML(path)
	if err != nil {
		return nil
	}
	return MiseOverridesOf(raw)
}
