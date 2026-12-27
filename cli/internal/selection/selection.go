// Package selection expands the packs, checks them, and walks the `depends` of
// the selected tools depth first, as `select` of the bash engine does. It also
// resolves a whole selection for a side: the repo side and the Mac side.
// Contract: docs/design/packs.md.
package selection

import (
	"fmt"
	"os"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// Entry is one selected tool: `<tool> <env,...|-> <source>`. Src is `default`
// for a required member of the pack base, and `tools.<name>` for a tool that
// the values file names. A tool can be in the list more than once.
type Entry struct {
	Tool, Envs, Src string
}

// Line gives the entry as the bash engine prints it.
func (e Entry) Line() string { return e.Tool + " " + e.Envs + " " + e.Src }

func usage(format string, args ...any) *fail.Error { return fail.New(fail.Usage, format, args...) }
func missing(format string, args ...any) *fail.Error {
	return fail.New(fail.Missing, format, args...)
}

// Select is `_se_selected`: the required members of the pack <base>, then
// each `tools` item of <sel>. The packs that a project records select no tool
// (CheckRecorded), so a `packs` item adds nothing. It examines every pack of
// the packs file first. A packs file without the pack <base> selects no pack
// member: it is no error. No packs file stops it with code 3. The error is one
// message, with code 2 or 3.
func Select(idx *source.Index, base string, sel []values.Item) ([]Entry, error) {
	src := idx.Source
	packs, err := src.ReadPacks()
	if err != nil {
		return nil, err
	}
	if err := CheckPacks(idx, packs); err != nil {
		return nil, err
	}
	if err := CheckPackValues(idx, packs); err != nil {
		return nil, err
	}
	if st, err := os.Stat(src.PacksFile()); err != nil || !st.Mode().IsRegular() {
		return nil, missing("%s is not a bootstrap pack (named in %s)", base, packs.Shown)
	}
	var out []Entry
	for _, t := range Required(packs, base) {
		out = append(out, Entry{t, "-", "default"})
	}
	for _, it := range sel {
		if it.Kind == "tools" {
			out = append(out, Entry{it.Name, it.Envs, "tools." + it.Name})
		}
	}
	return out, nil
}

// Required gives the members of the pack <base> with `required = true`, in
// file order.
func Required(p *source.Packs, base string) []string {
	var out []string
	for _, o := range p.Order {
		if o.Pack == base && p.Required[base+"/"+o.Key] {
			out = append(out, o.Key)
		}
	}
	return out
}

// Expand is `_se_pack`: the tools of the pack <name> as entries: each member
// in file order, a `pack:<x>` member expanded in turn. Code 3 for an unknown
// pack.
func Expand(p *source.Packs, name, envs, srcName string) ([]Entry, error) {
	if !p.HasPack(name) {
		return nil, missing("%s is not a bootstrap pack", name)
	}
	var out []Entry
	for _, o := range p.Order {
		if o.Pack != name || !p.HasMember(name, o.Key) {
			continue
		}
		if rest, ok := strings.CutPrefix(o.Key, "pack:"); ok {
			more, err := Expand(p, rest, envs, srcName)
			if err != nil {
				return nil, err
			}
			out = append(out, more...)
			continue
		}
		out = append(out, Entry{o.Key, envs, srcName})
	}
	return out, nil
}

// PackLoop is `_se_pack_loop`: stop on a loop through the pack <name> over each
// `pack:<x>` member. <chain> holds the packs that include this one. Code 2.
func PackLoop(p *source.Packs, name string, chain []string, shown string) error {
	for i, c := range chain {
		if c == name {
			loop := source.ShowName(name)
			for _, w := range chain[i+1:] {
				loop += " -> " + source.ShowName(w)
			}
			return usage("%s: a pack loop: %s -> %s", shown, loop, source.ShowName(name))
		}
	}
	chain = append(chain[:len(chain):len(chain)], name)
	for _, m := range p.Members {
		if m.Pack != name {
			continue
		}
		// A pack of the catalog names no own pack, so it is in no loop of them.
		if set, rest, ok := p.Nested(name, m.Key); ok && set == p {
			if err := PackLoop(p, rest, chain, shown); err != nil {
				return err
			}
		}
	}
	return nil
}

// CheckPacks is `_se_pack_check`: it examines every `[pack.*]` table, expanded
// or not. The error is the first problem, with code 2 or 3.
func CheckPacks(idx *source.Index, p *source.Packs) error {
	if err := checkForm(p); err != nil {
		return err
	}
	for _, name := range p.Names {
		if err := checkName(idx, p, name); err != nil {
			return err
		}
	}
	for _, m := range p.Members {
		if err := checkMember(idx, p, m); err != nil {
			return err
		}
	}
	for _, name := range p.Names {
		if err := PackLoop(p, name, nil, p.Shown); err != nil {
			return err
		}
	}
	return nil
}

// checkName stops on a pack with the name of a tool.
func checkName(idx *source.Index, p *source.Packs, name string) error {
	if idx.Has(name) {
		return usage("%s: pack '%s' is also a tool folder - rename one", p.Shown, source.ShowName(name))
	}
	return nil
}

// checkMember stops on a member that is not a tool of the catalog <idx> and not
// a pack. With no catalog, <idx> is nil: it stops only on a name that no tool
// and no pack can have. Code 3.
func checkMember(idx *source.Index, p *source.Packs, m source.Member) error {
	if set, rest, ok := p.Nested(m.Pack, m.Key); ok {
		if !set.HasPack(rest) && (idx != nil || !source.PackNameOK(rest)) {
			return missing("%s is not a bootstrap pack (named in pack %s)", source.ShowName(rest), source.ShowName(m.Pack))
		}
		return nil
	}
	if (idx == nil && !source.PackNameOK(m.Key)) || (idx != nil && !idx.Has(m.Key)) {
		return noTool(m)
	}
	return nil
}

// noTool is the error of the member <m>, which is not a tool.
func noTool(m source.Member) error {
	return missing("%s is not a bootstrap tool (named in pack %s)", source.ShowName(m.Key), source.ShowName(m.Pack))
}

// checkForm examines the form of each table of <p>, with no catalog.
func checkForm(p *source.Packs) error {
	shown, show := p.Shown, source.ShowName
	// The forms of a member: an own pack has no required member.
	orForm, form := ", {} or { required = true }", "{}, or { required = true } in pack "+BasePack
	if p.Catalog != nil {
		orForm, form = "", "{}"
	}
	if len(p.BadDescriptions) > 0 {
		return usage("%s: [pack.%s] description must be a string", shown, show(p.BadDescriptions[0]))
	}
	if len(p.Bad) > 0 {
		b := p.Bad[0]
		if b.Key == "" && p.Catalog != nil {
			return usage("%s: [pack.%s] must be a table", shown, show(b.Pack))
		}
		if b.Key == source.LabelsKey {
			return usage("%s: [pack.%s] labels must be a table", shown, show(b.Pack))
		}
		switch b.Key + ":" + b.Kind {
		case "depends:slice", "required:slice", "tools:slice", "default:slice":
			return usage("%s: [pack.%s] %s is the old format - write each member as <tool> = {}", shown, show(b.Pack), show(b.Key))
		}
		return usage("%s: [pack.%s] %s must be a table%s", shown, show(b.Pack), show(b.Key), orForm)
	}
	for _, m := range p.Members {
		if rest, ok := strings.CutPrefix(m.Key, "p:"); ok {
			return usage("%s: [pack.%s] \"%s\" is the old form - write \"pack:%s\" = {}", shown, show(m.Pack), source.ShowText(m.Key), source.ShowText(rest))
		}
	}
	for _, m := range p.Members {
		if v, ok := strings.CutPrefix(m.State, "bad:key "); ok {
			if v == "default" {
				return usage("%s: [pack.%s] %s has the entry key 'default', the old form - each member is a default: write %s = {}", shown, show(m.Pack), show(m.Key), show(m.Key))
			}
			if m.Pack != BasePack && !strings.HasPrefix(m.Key, "pack:") {
				return usage("%s: [pack.%s] %s: %s is not a value that a pack can give", shown, show(m.Pack), show(m.Key), show(v))
			}
			return usage("%s: [pack.%s] %s has the entry key '%s' - a member is %s", shown, show(m.Pack), show(m.Key), show(v), form)
		}
		if v, ok := strings.CutPrefix(m.State, "bad:required "); ok {
			return usage("%s: [pack.%s] %s: required must be true or false, not %s", shown, show(m.Pack), show(m.Key), show(v))
		}
		if p.Required[m.Pack+"/"+m.Key] && (m.Pack != BasePack || strings.HasPrefix(m.Key, "pack:")) {
			return usage("%s: [pack.%s] %s: required = true is only for a tool of pack %s", shown, show(m.Pack), show(m.Key), BasePack)
		}
		if m.Values != nil {
			for _, k := range m.Values.Keys() {
				if !packValueOK(m.Values.Get(k)) {
					return usage("%s: [pack.%s] %s: %s must be a string, a boolean, an integer or a list of strings", shown, show(m.Pack), show(m.Key), show(k))
				}
			}
		}
	}
	for _, m := range p.Members {
		if !p.HasOrder(m.Pack, m.Key) {
			return usage("%s: [pack.%s] %s must be on one line", shown, show(m.Pack), show(m.Key))
		}
	}
	return nil
}

// packValueOK tells if <v> has a type that a member of a pack can give: a
// string, a boolean, an integer or a list of strings.
func packValueOK(v any) bool {
	switch x := v.(type) {
	case string, bool, int64:
		return true
	case []any:
		for _, e := range x {
			if _, ok := e.(string); !ok {
				return false
			}
		}
		return true
	}
	return false
}

// CheckPackValues examines each value that a pack gives to a member against
// the manifest of the tool in the catalog <idx>, after CheckPacks: the key is
// a default, a question or a { from } choice of the tool and has no dot (a
// { from } choice can have a path as its key, which is no key of
// [tools.<tool>]), the type is the one
// of [defaults] (a string with no default), and each value is one of the
// [choices]. The error is the first problem, with code 2.
func CheckPackValues(idx *source.Index, p *source.Packs) error {
	for _, m := range p.Members {
		man := idx.Manifests[m.Key]
		if strings.HasPrefix(m.Key, "pack:") {
			continue
		}
		if man == nil {
			return noTool(m)
		}
		if m.Values == nil || man.Raw == nil {
			continue
		}
		defs, ok := man.Raw.Get("defaults").(*source.Obj)
		if !ok {
			defs = source.NewObj()
		}
		asks, ok := man.Raw.Get("questions").(*source.Obj)
		if !ok {
			asks = source.NewObj()
		}
		from, choices := source.ChoicesFrom(man.Raw), source.Choices(man.Raw)
		for _, k := range m.Values.Keys() {
			at := fmt.Sprintf("%s: [pack.%s] %s: ", p.Shown, source.ShowName(m.Pack), source.ShowName(m.Key))
			v, key := m.Values.Get(k), source.ShowName(k)
			def, hasDef := defs.Lookup(k)
			_, isFrom := from[k]
			if strings.Contains(k, ".") || (!hasDef && !asks.Has(k) && !isFrom) {
				return usage("%s%s is not a value key of the tool %s - its value keys are its questions and defaults", at, key, m.Key)
			}
			if !hasDef {
				def = ""
			}
			if source.Kind(v) != source.Kind(def) {
				if !hasDef {
					return usage("%s%s must be a string - the tool has no default for it", at, key)
				}
				return usage("%s%s is a %s, but it is a %s in [defaults] of the tool", at, key, kindWord(v), kindWord(def))
			}
			vs, has := choices[k]
			if !has {
				continue
			}
			l, isList := v.([]any)
			if !isList {
				l = []any{v}
			}
			if wrong := source.NotChoices(l, vs); len(wrong) > 0 {
				return usage("%s%s has %s, not one of its choices - the choices are %s", at, key, strings.Join(wrong, ", "), source.ChoiceList(vs))
			}
		}
	}
	return nil
}

// kindWord gives the TOML word of the type of <v> for a message.
func kindWord(v any) string {
	switch k := source.Kind(v); k {
	case "array":
		return "list"
	case "object":
		return "table"
	default:
		return k
	}
}

// DepRow is a tool and its dependencies, as a line of `_SE_WALK_DEPS`.
type DepRow struct {
	Tool string
	Deps []string
}

// Walked is the result of Walk.
type Walked struct {
	Visited []string // The finished tools, in visit order: a dependency before its tool.
	Deps    []DepRow // The tools that have dependencies, in visit order.
}

// Walk is `_se_walk`: it walks <start> depth first, so each dependency
// finishes before the tool that named it. A loop of `depends` is not an error:
// the walk finishes the tool that it met first. <deps> gives the dependency
// names of a tool, or an error that stops the walk. <done> runs when the walk
// finishes a tool.
func Walk(start []string, deps func(tool string) ([]string, error), done func(tool string) error) (*Walked, error) {
	w := &Walked{}
	visited := map[string]bool{}
	visiting := map[string]bool{}
	pending := append([]string(nil), start...)
	for len(pending) > 0 {
		tool := pending[0]
		pending = pending[1:]
		if tool == "" || visited[tool] {
			continue
		}
		all, err := deps(tool)
		if err != nil {
			return w, err
		}
		var open []string
		for _, d := range all {
			if !visited[d] {
				open = append(open, d)
			}
		}
		if len(open) > 0 && !visiting[tool] {
			visiting[tool] = true
			pending = append(append(open, tool), pending...)
			continue
		}
		if len(all) > 0 {
			w.Deps = append(w.Deps, DepRow{tool, all})
		}
		if err := done(tool); err != nil {
			return w, err
		}
		visited[tool] = true
		w.Visited = append(w.Visited, tool)
	}
	return w, nil
}

func entryTools(sel []Entry) []string {
	out := make([]string, len(sel))
	for i, e := range sel {
		out[i] = e.Tool
	}
	return out
}

// keepTools gives the required base tools (source `default`) and each
// dependency.
func keepTools(sel []Entry, deps []DepRow) []string {
	var out []string
	for _, e := range sel {
		if e.Src == "default" {
			out = append(out, e.Tool)
		}
	}
	for _, r := range deps {
		out = append(out, r.Deps...)
	}
	return out
}

// MissingTables gives the required members of the pack <base> that have no
// `[tools.<name>]` table in <named>, in file order: the tables that a sync
// writes into the values file. It skips a member whose hosts leave out this
// host, a member with `selectable = false`, and, when <sub> is true (a git
// submodule), a `root_only` member.
func MissingTables(idx *source.Index, base string, named map[string]bool, sub bool) ([]string, error) {
	packs, err := idx.Source.ReadPacks()
	if err != nil {
		return nil, err
	}
	host := source.HostName()
	var out []string
	for _, t := range Required(packs, base) {
		m := idx.Manifests[t]
		if named[t] || m == nil || !m.Selectable || !m.RunsOn(host) || (sub && m.RootOnly) {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}
