package core

// The package scan of `bootstrap mac detect`. The Mac side runs no detect
// script. It runs the inventory script of each Mac tool that has one, lists
// the installed global mise tools, and maps each installed entry to the Mac
// tool that ships it, through the key and the via of each [install] entry of
// each tools.toml (D43, D47). See docs/design/cli.md ("detect").

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/scripts"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tmpl"
	"github.com/virajp/bootstrap/cli/internal/yqedit"
)

// Package is one install entry: its via and its key. An entry is its key
// and its via together (D47).
type Package struct{ Via, Key string }

// Table gives the table of macos.toml that holds <p>.
func (p Package) Table() string {
	return "[install." + q(p.Key) + "]"
}

// edits gives the edits that add <p> to the own [install] of macos.toml: its
// via, and version = "latest" for a mise tool.
func (p Package) edits() []yqedit.Edit {
	out := []yqedit.Edit{yqedit.SetEdit(p.Via, "install", p.Key, source.ViaKey)}
	if p.Via == source.MiseVia {
		out = append(out, yqedit.SetEdit("latest", "install", p.Key, "version"))
	}
	return out
}

// packageKeys gives the [install] entries of a tools.toml or of the values
// file, with their key and their via as the file writes them. An entry with
// no string via is left out: the reader of the file refuses it.
func packageKeys(raw *source.Obj) []Package {
	var out []Package
	t, _ := raw.Get("install").(*source.Obj)
	if t == nil {
		return nil
	}
	for _, k := range t.Keys() {
		e, _ := t.Get(k).(*source.Obj)
		if e == nil {
			continue
		}
		if via, ok := e.Get(source.ViaKey).(string); ok {
			out = append(out, Package{via, k})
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
	// installed are the entries that the user installed, and the installed
	// global mise tools (via = "mise"): each one can be an offer.
	installed []Package
	// present are the other entries on the machine: they match a Mac tool,
	// but they are never an offer.
	present []Package
	// reporter is the tool whose inventory script reported each entry of
	// installed: the first one in the order of the tools of the side.
	reporter map[Package]string
	notes    []string
}

// installedPackages runs the inventory script of each Mac tool of <s> that
// has one, also of a tool that is not selected, in the folder of the
// runner, and lists the installed global mise tools. Its input has the
// [install] entries of the catalog, each rendered as toolKeys renders it. An
// entry that two scripts report is listed once, and installed wins over
// present. A script that fails, or that prints no valid result, gives a
// problem with code 2.
func installedPackages(s *State) (inventory, error) {
	inv := inventory{reporter: map[Package]string{}}
	entries := []scripts.Entry{}
	seenKey := map[Package]bool{}
	for _, t := range s.Sel.Idx.Names {
		for _, k := range toolKeys(s.Manifest(t).Raw, s.Home()) {
			if !seenKey[k.Package] {
				seenKey[k.Package] = true
				entries = append(entries, scripts.Entry{Key: k.Key, Via: k.Via})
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
		in := scripts.Input{Tool: t, Values: vals, Home: os.Getenv("HOME"), Install: entries}
		jobs = append(jobs, scripts.Job{Tool: t, Name: scripts.Inventory, Input: in.JSON()})
	}
	var errs []error
	var present []scripts.Entry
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
			p := Package{k.Via, k.Key}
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
		p := Package{k.Via, k.Key}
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
		inv.installed = append(inv.installed, Package{source.MiseVia, n})
	}
	return inv, nil
}

// macScan is the result of the package scan.
type macScan struct {
	tools   []string            // The Mac tools with an [install] entry, sorted.
	found   map[string]Detected // The result of each tool of tools.
	unknown []Package           // The installed entries of no tool and of no own [install] entry of macos.toml.
	owner   map[Package]string  // The tool of each entry.
	choice  map[string]Choice   // The installed choice of each tool of found that is not its default.
	// installed holds the installed entries of each tool, in the order of
	// the inventory.
	installed map[string][]Package
}

// Choice is a value of a tool that detect writes: the [choices] value whose
// rendered entry is installed.
type Choice struct{ Key, Value string }

// choiceKey is an entry of a tool, rendered for one choice. An entry whose
// key and via have no <% has no choice and is a default entry.
type choiceKey struct {
	Package
	choice Choice
	def    bool // Rendered with the [defaults] of the tool.
}

// toolKeys gives the [install] entries of the tools.toml <raw>. An entry
// whose key or via holds <% is a template: it is rendered with the
// [defaults] of the tool, then once for each other value of each [choices]
// key. The context is the one of the mise generator, with no other selected
// tool. An entry whose render fails is left out.
func toolKeys(raw *source.Obj, home string) []choiceKey {
	var out []choiceKey
	var defs map[string]any
	for _, p := range packageKeys(raw) {
		if !strings.Contains(p.Key, "<%") && !strings.Contains(p.Via, "<%") {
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
		if k, ok := renderEntry(p, defs, home); ok {
			out = append(out, choiceKey{Package: k, def: true})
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
				if k, ok := renderEntry(p, cfg, home); ok {
					out = append(out, choiceKey{Package: k, choice: Choice{n, c}})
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

// renderEntry renders the key and the via of <p> with the values <cfg> of
// its tool.
func renderEntry(p Package, cfg map[string]any, home string) (Package, bool) {
	k, ok := renderKey(p.Key, cfg, home)
	if !ok {
		return Package{}, false
	}
	v, ok := renderKey(p.Via, cfg, home)
	return Package{v, k}, ok
}

// renderKey renders the text <key> with the values <cfg> of its tool.
func renderKey(key string, cfg map[string]any, home string) (string, bool) {
	if !strings.Contains(key, "<%") {
		return key, true
	}
	ctx := map[string]any{"config": cfg, "all": map[string]any{}, "env": map[string]any{"HOME": home, "USER": os.Getenv("USER")}}
	out, err := tmpl.Render("package key", []byte(key), ctx, &tmpl.Options{MissingKey: "default"})
	if err != nil || strings.Contains(string(out), "<no value>") {
		return "", false
	}
	return string(out), true
}

// installedChoice gives the choice of the installed entries of <keys>, when
// no default entry is installed: the first installed entry in the order of
// [choices]. An installed default entry wins, and gives no choice.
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

// scanMac maps the installed and present entries of <inv> to the Mac tools
// of <s>, by key and via (D47). Only the installed entries give the offers
// of the entries of no tool.
func scanMac(s *State, inv inventory) macScan {
	r := macScan{found: map[string]Detected{}, owner: map[Package]string{}, choice: map[string]Choice{}, installed: map[string][]Package{}}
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
		if t, ok := r.owner[p]; ok && !own[p] && !slices.Contains(r.installed[t], p) {
			r.installed[t] = append(r.installed[t], p)
		}
		if _, ok := r.owner[p]; ok || own[p] || seen[p] {
			continue
		}
		seen[p] = true
		r.unknown = append(r.unknown, p)
	}
	sort.Slice(r.unknown, func(i, j int) bool { return r.unknown[i].Key < r.unknown[j].Key })
	return r
}

// AppKind is the kind of a Mac tool: the installer of the via of its
// [install] entries.
type AppKind struct {
	// ConfigOnly: the tool has no [install] entry. The other fields are
	// then empty.
	ConfigOnly bool
	Label      string // The text of the kind.
	Note       string // The line for a removed tool; empty for none.
	Rank       int64
	// Order is the place of the installer in the installers of the side: in
	// the order of the tools of the side, then of the file; the frame
	// installer mise comes after them.
	Order int
}

// KindOf gives the kind of the Mac tool <tool> of <s>: the installer
// ([installers.<via>], or the frame installer of mise) of the via of each
// [install] entry of the tool, as toolKeys renders it with [defaults]. Of two
// kinds, the higher rank wins; a tie takes the first installer of the side.
func KindOf(s *State, tool string) AppKind {
	out := AppKind{ConfigOnly: true}
	m := s.Manifest(tool)
	if m == nil {
		return out
	}
	list := s.Sel.Idx.Installers()
	order := func(via string) int {
		for i, k := range list {
			if k.Via == via {
				return i
			}
		}
		return len(list)
	}
	for _, k := range toolKeys(m.Raw, s.Home()) {
		if !k.def {
			continue
		}
		e, ok := s.Sel.Idx.Installer(k.Via)
		if !ok {
			continue
		}
		i := order(k.Via)
		if !out.ConfigOnly && (e.Rank < out.Rank || e.Rank == out.Rank && i >= out.Order) {
			continue
		}
		out = AppKind{Label: e.Label, Note: e.Note, Rank: e.Rank, Order: i}
	}
	return out
}
