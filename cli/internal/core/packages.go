package core

// The package scan of `bootstrap mac detect`. The Mac side runs no detect
// script. It runs the inventory script of each Mac tool that has one, lists
// the installed global mise tools, and maps each package to the Mac tool
// that ships it, through the keys of [mise.bootstrap.packages] and
// [mise.tools] of each tools.toml. See docs/design/cli.md ("detect").

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/scripts"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tmpl"
)

// The kinds of a package: a key of [mise.bootstrap.packages], or a key of
// [mise.tools].
const (
	kindPackage = "package"
	kindTool    = "tool"
)

// Package is one installed package: its kind and its key.
type Package struct{ Kind, Key string }

// Table gives the [mise] table of macos.toml that holds <p>.
func (p Package) Table() string {
	if p.Kind == kindTool {
		return "[mise.tools]"
	}
	return "[mise.bootstrap.packages]"
}

// expr gives the yq expression that adds <p> to macos.toml.
func (p Package) expr() string {
	if p.Kind == kindTool {
		return ".mise.tools[" + q(p.Key) + "].version = \"latest\""
	}
	return ".mise.bootstrap.packages[" + q(p.Key) + "] = \"latest\""
}

// packageKeys gives the keys of the [mise.bootstrap.packages] and the
// [mise.tools] tables of a tools.toml or of the values file.
func packageKeys(raw *source.Obj) []Package {
	var out []Package
	m, _ := raw.Get("mise").(*source.Obj)
	if m == nil {
		return nil
	}
	if b, ok := m.Get("bootstrap").(*source.Obj); ok {
		if p, ok := b.Get("packages").(*source.Obj); ok {
			for _, k := range p.Keys() {
				out = append(out, Package{kindPackage, k})
			}
		}
	}
	if t, ok := m.Get("tools").(*source.Obj); ok {
		for _, k := range t.Keys() {
			out = append(out, Package{kindTool, k})
		}
	}
	return out
}

// parseMiseTools gives the tool names of the output of
// `mise ls --global --installed --json`.
func parseMiseTools(out []byte) ([]string, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(out, &m); err != nil {
		return nil, err
	}
	var names []string
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, nil
}

// run runs <name> with <args> in <dir>, and gives its stdout. A failure
// gives an error with the stderr of the command.
func run(dir, name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		msg := err.Error()
		var ee *exec.ExitError
		if errors.As(err, &ee) && len(ee.Stderr) > 0 {
			msg = strings.TrimSpace(string(ee.Stderr))
		}
		return nil, fmt.Errorf("%s %s failed: %s", name, strings.Join(args, " "), msg)
	}
	return out, nil
}

// inventory is the result of the inventory scripts and of the mise tools
// of the Mac.
type inventory struct {
	// installed are the package keys that the user installed, and the
	// installed global mise tools: each one can be an offer.
	installed []Package
	// present are the other package keys on the machine: they match a Mac
	// tool, but they are never an offer.
	present []Package
	// reporter is the tool whose inventory script reported each key of
	// installed: the first one in the order of the tools of the side.
	reporter map[Package]string
	notes    []string
}

// installedPackages runs the inventory script of each Mac tool of <s> that
// has one, also of a tool that is not selected, in the folder of the
// runner, and lists the installed global mise tools. A key that two scripts
// report is listed once, and installed wins over present. A script that
// fails, or that prints no valid result, gives a problem with code 2.
func installedPackages(s *State) (inventory, error) {
	inv := inventory{reporter: map[Package]string{}}
	pkgs := []string{}
	seenKey := map[string]bool{}
	for _, t := range s.Sel.Idx.Names {
		for _, k := range toolKeys(s.Manifest(t).Raw, s.Home()) {
			if k.Kind == kindPackage && !seenKey[k.Key] {
				seenKey[k.Key] = true
				pkgs = append(pkgs, k.Key)
			}
		}
	}
	r := s.Runner()
	var jobs []scripts.Job
	for _, t := range s.Sel.Idx.Names {
		if !r.Has(t, scripts.Inventory) {
			continue
		}
		vals := source.NewObj()
		if v, ok := s.Sel.User.Get(t).(*source.Obj); ok {
			vals = v
		}
		in := scripts.Input{Tool: t, Values: vals, Home: os.Getenv("HOME"), Packages: pkgs}
		jobs = append(jobs, scripts.Job{Tool: t, Name: scripts.Inventory, Input: in.JSON()})
	}
	var errs []error
	var present []string
	for _, res := range r.Run(jobs) {
		l, probs := r.Listing(res)
		for _, p := range probs {
			errs = append(errs, problem(p.Code, p.Msg, ""))
		}
		if probs != nil {
			continue
		}
		inv.notes = append(inv.notes, l.Notes...)
		for _, k := range l.Installed {
			p := Package{kindPackage, k}
			if _, ok := inv.reporter[p]; !ok {
				inv.reporter[p] = res.Tool
				inv.installed = append(inv.installed, p)
			}
		}
		present = append(present, l.Present...)
	}
	if err := join(errs); err != nil {
		return inv, err
	}
	seen := map[Package]bool{}
	for _, k := range present {
		p := Package{kindPackage, k}
		if _, ok := inv.reporter[p]; !ok && !seen[p] {
			seen[p] = true
			inv.present = append(inv.present, p)
		}
	}
	j, err := run(s.Home(), "mise", "ls", "--global", "--installed", "--json")
	if err != nil {
		return inv, err
	}
	names, err := parseMiseTools(j)
	if err != nil {
		return inv, fmt.Errorf("mise ls --global --installed --json did not print a JSON object: %w", err)
	}
	for _, n := range names {
		inv.installed = append(inv.installed, Package{kindTool, n})
	}
	return inv, nil
}

// macScan is the result of the package scan.
type macScan struct {
	tools   []string            // The Mac tools with a package key, sorted.
	found   map[string]Detected // The result of each tool of tools.
	unknown []Package           // The installed packages of no tool and of no [mise] table of macos.toml.
	owner   map[Package]string  // The tool of each package key.
	choice  map[string]Choice   // The installed choice of each tool of found that is not its default.
}

// Choice is a value of a tool that detect writes: the [choices] value whose
// rendered package key is installed.
type Choice struct{ Key, Value string }

// choiceKey is a package key of a tool, rendered for one choice. A key
// without <% has no choice and is a default key.
type choiceKey struct {
	Package
	choice Choice
	def    bool // Rendered with the [defaults] of the tool.
}

// toolKeys gives the package keys of the tools.toml <raw>. A key that holds
// <% is a template: it is rendered with the [defaults] of the tool, then
// once for each other value of each [choices] key. The context is the one
// of the mise generator, with no other selected tool. A key whose render
// fails is left out.
func toolKeys(raw *source.Obj, home string) []choiceKey {
	var out []choiceKey
	var defs map[string]any
	for _, p := range packageKeys(raw) {
		if !strings.Contains(p.Key, "<%") {
			out = append(out, choiceKey{Package: p, def: true})
			continue
		}
		if defs == nil {
			defs = map[string]any{}
			if d, ok := raw.Get("defaults").(*source.Obj); ok {
				if v, err := tmpl.DecodeJSON([]byte(source.JSON(d))); err == nil {
					if m, ok := v.(map[string]any); ok {
						defs = m
					}
				}
			}
		}
		if k, ok := renderKey(p.Key, defs, home); ok {
			out = append(out, choiceKey{Package: Package{p.Kind, k}, def: true})
		}
		choices := source.Choices(raw)
		names := make([]string, 0, len(choices))
		for n := range choices {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			path := strings.Split(n, ".")
			for _, c := range choices[n] {
				if d, ok := mapPath(defs, path).(string); ok && d == c {
					continue
				}
				cfg := withPath(defs, path, c)
				if k, ok := renderKey(p.Key, cfg, home); ok {
					out = append(out, choiceKey{Package: Package{p.Kind, k}, choice: Choice{n, c}})
				}
			}
		}
	}
	return out
}

// mapPath gives the value at the dotted key path <path> of <m>, or nil.
func mapPath(m map[string]any, path []string) any {
	var v any = m
	for _, k := range path {
		o, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = o[k]
	}
	return v
}

// withPath gives a copy of <m> with <val> at the dotted key path <path>:
// each map of the path is a copy, and a missing one is a new map.
func withPath(m map[string]any, path []string, val any) map[string]any {
	out := maps.Clone(m)
	if out == nil {
		out = map[string]any{}
	}
	if len(path) == 1 {
		out[path[0]] = val
		return out
	}
	next, _ := out[path[0]].(map[string]any)
	out[path[0]] = withPath(next, path[1:], val)
	return out
}

// renderKey renders the package key <key> with the values <cfg> of its tool.
func renderKey(key string, cfg map[string]any, home string) (string, bool) {
	ctx := map[string]any{"config": cfg, "all": map[string]any{}, "env": map[string]any{"HOME": home, "USER": os.Getenv("USER")}}
	out, err := tmpl.Render("package key", []byte(key), ctx, &tmpl.Options{MissingKey: "default"})
	if err != nil || strings.Contains(string(out), "<no value>") {
		return "", false
	}
	return string(out), true
}

// installedChoice gives the choice of the installed keys of <keys>, when no
// default key is installed: the first installed key in the order of
// [choices]. An installed default key wins, and gives no choice.
func installedChoice(keys []choiceKey, have map[Package]bool) (Choice, bool) {
	var first *Choice
	for _, k := range keys {
		if !have[k.Package] {
			continue
		}
		if k.def {
			return Choice{}, false
		}
		if first == nil {
			c := k.choice
			first = &c
		}
	}
	if first == nil {
		return Choice{}, false
	}
	return *first, true
}

// scanMac maps the installed and present packages of <inv> to the Mac
// tools of <s>. Only the installed packages give the offers of the
// packages of no tool.
func scanMac(s *State, inv inventory) macScan {
	r := macScan{found: map[string]Detected{}, owner: map[Package]string{}, choice: map[string]Choice{}}
	keys := map[string][]Package{}
	rendered := map[string][]choiceKey{}
	for t, m := range s.Sel.Idx.Manifests {
		if ks := toolKeys(m.Raw, s.Home()); len(ks) > 0 {
			rendered[t] = ks
			r.tools = append(r.tools, t)
			for _, k := range ks {
				keys[t] = append(keys[t], k.Package)
				r.owner[k.Package] = t
			}
		}
	}
	sort.Strings(r.tools)
	own := map[Package]bool{}
	for _, k := range packageKeys(s.Raw) {
		own[k] = true
	}
	have := map[Package]bool{}
	for _, p := range append(append([]Package(nil), inv.installed...), inv.present...) {
		have[p] = true
	}
	for _, t := range r.tools {
		var ev []string
		for _, k := range keys[t] {
			if have[k] {
				ev = append(ev, k.Key)
			}
		}
		if len(ev) == 0 {
			r.found[t] = Detected{Result: "none", Message: "no package installed"}
			continue
		}
		sort.Strings(ev)
		r.found[t] = Detected{Result: "match", Evidence: ev, Message: "installed"}
		if c, ok := installedChoice(rendered[t], have); ok {
			r.choice[t] = c
		}
	}
	seen := map[Package]bool{}
	for _, p := range inv.installed {
		if _, ok := r.owner[p]; ok || own[p] || seen[p] {
			continue
		}
		seen[p] = true
		r.unknown = append(r.unknown, p)
	}
	sort.Slice(r.unknown, func(i, j int) bool { return r.unknown[i].Key < r.unknown[j].Key })
	return r
}

// AppKind is the kind of a Mac tool: the [kinds] entry of the side that its
// package keys match.
type AppKind struct {
	// ConfigOnly: no package key of the tool matches a kind. The other
	// fields are then empty.
	ConfigOnly bool
	Label      string // The text of the kind.
	Note       string // The line for a removed tool; empty for none.
	Rank       int64
	// Order is the place of the entry in the kinds of the side: in the
	// order of the tools of the side, then of the file.
	Order int
}

// KindOf gives the kind of the Mac tool <tool> of <s>. A [kinds] entry
// matches each package key of the tool that starts with its prefix, as
// toolKeys renders it with [defaults]; the entry MiseToolsKind matches each
// key of [mise.tools]. Of two kinds, the higher rank wins; a tie takes the
// first entry of the side.
func KindOf(s *State, tool string) AppKind {
	out := AppKind{ConfigOnly: true}
	m := s.Manifest(tool)
	if m == nil {
		return out
	}
	kinds := s.Sel.Idx.Kinds()
	for _, k := range toolKeys(m.Raw, s.Home()) {
		if !k.def {
			continue
		}
		for i, e := range kinds {
			hit := e.Prefix == source.MiseToolsKind
			if k.Kind == kindPackage {
				hit = !hit && strings.HasPrefix(k.Key, e.Prefix)
			}
			if !hit || (!out.ConfigOnly && (e.Rank < out.Rank || e.Rank == out.Rank && i >= out.Order)) {
				continue
			}
			out = AppKind{Label: e.Label, Note: e.Note, Rank: e.Rank, Order: i}
		}
	}
	return out
}
