package misegen

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tmpl"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The [install] model in the mise config (D1, D3, D6). The templates of the
// generator read the [mise] and [mise_env] tables of a tools.toml: each
// [install."<key>"] entry with via = "mise" is their [tools] entry, and each
// [install_env.<env>."<key>"] entry their [mise_env.<env>.tools] entry, with
// the keys of bootstrap left out. An entry of another via never reaches a mise
// file.

// bootstrapKeys are the keys of an install entry that the engine reads and
// that a mise file never gets. requires_found and envs go in the template.
var bootstrapKeys = []string{source.ViaKey}

// miseEntries gives the [tools] table of the entries of <install> (a table
// of [install."<key>"] tables, as the template reads TOML) with via =
// "mise", without the keys of bootstrap; nil for none.
func miseEntries(install any) map[string]any {
	t, ok := install.(map[string]any)
	if !ok {
		return nil
	}
	var out map[string]any
	for k, v := range t {
		e, ok := v.(map[string]any)
		if !ok || e[source.ViaKey] != source.MiseVia {
			continue
		}
		c := map[string]any{}
		for p, x := range e {
			if !oneOfKeys(p, bootstrapKeys) {
				c[p] = x
			}
		}
		if out == nil {
			out = map[string]any{}
		}
		out[k] = c
	}
	return out
}

func oneOfKeys(s string, list []string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// installView sets the [mise.tools] and [mise_env.<env>.tools] tables of the
// tools.toml <m> from its [install] and [install_env] tables. The reader of
// the source refuses the old tables, so the view replaces nothing.
func installView(m map[string]any) {
	mise, _ := m["mise"].(map[string]any)
	if tools := miseEntries(m["install"]); tools != nil {
		if mise == nil {
			mise = map[string]any{}
			m["mise"] = mise
		}
		mise["tools"] = tools
	} else if mise != nil {
		delete(mise, "tools")
	}
	if ie, ok := m["install_env"].(map[string]any); ok {
		me, _ := m["mise_env"].(map[string]any)
		for env, b := range ie {
			tools := miseEntries(b)
			if tools == nil {
				continue
			}
			if me == nil {
				me = map[string]any{}
				m["mise_env"] = me
			}
			eb, _ := me[env].(map[string]any)
			if eb == nil {
				eb = map[string]any{}
				me[env] = eb
			}
			eb["tools"] = tools
		}
	}
	delete(m, "install")
	delete(m, "install_env")
}

// overridesView gives the values file <o> (as the template reads TOML) with
// [overrides.install."<key>"] as [overrides.mise.tools."<key>"] and
// [overrides.install_env.<env>."<key>"] as
// [overrides.mise_env.<env>.tools."<key>"]: a string is the version (D4),
// and via never changes.
func overridesView(o any) any {
	m, ok := o.(map[string]any)
	if !ok {
		return o
	}
	ov, ok := m["overrides"].(map[string]any)
	if !ok {
		return o
	}
	lift := func(v any) (any, bool) {
		switch x := v.(type) {
		case string:
			return map[string]any{"version": x}, true
		case map[string]any:
			c := map[string]any{}
			for k, e := range x {
				if k != source.ViaKey {
					c[k] = e
				}
			}
			return c, true
		}
		return nil, false
	}
	out := map[string]any{}
	for k, v := range m {
		out[k] = v
	}
	nov := map[string]any{}
	for k, v := range ov {
		if k != "install" && k != "install_env" {
			nov[k] = v
		}
	}
	if in, ok := ov["install"].(map[string]any); ok {
		tools := map[string]any{}
		for k, v := range in {
			if l, ok := lift(v); ok {
				tools[k] = l
			}
		}
		if len(tools) > 0 {
			mise, _ := nov["mise"].(map[string]any)
			c := map[string]any{}
			for k, v := range mise {
				c[k] = v
			}
			c["tools"] = tools
			nov["mise"] = c
		}
	}
	if ie, ok := ov["install_env"].(map[string]any); ok {
		me, _ := nov["mise_env"].(map[string]any)
		c := map[string]any{}
		for k, v := range me {
			c[k] = v
		}
		for env, b := range ie {
			bm, ok := b.(map[string]any)
			if !ok {
				continue
			}
			tools := map[string]any{}
			for k, v := range bm {
				if l, ok := lift(v); ok {
					tools[k] = l
				}
			}
			if len(tools) == 0 {
				continue
			}
			eb := map[string]any{}
			if old, ok := c[env].(map[string]any); ok {
				for k, v := range old {
					eb[k] = v
				}
			}
			eb["tools"] = tools
			c[env] = eb
		}
		if len(c) > 0 {
			nov["mise_env"] = c
		}
	}
	out["overrides"] = nov
	return out
}

// withoutInstallOverrides gives the values file <o> without
// [overrides.install] and [overrides.install_env], and without the old paths
// that installChecks refuses, for the override check of the template.
func withoutInstallOverrides(o any) any {
	m, ok := o.(map[string]any)
	if !ok {
		return o
	}
	ov, ok := m["overrides"].(map[string]any)
	if !ok {
		return o
	}
	out := map[string]any{}
	for k, v := range m {
		out[k] = v
	}
	nov := map[string]any{}
	for k, v := range ov {
		switch k {
		case "install", "install_env":
		case "mise":
			mm, ok := v.(map[string]any)
			if !ok {
				nov[k] = v
				break
			}
			c := map[string]any{}
			for mk, mv := range mm {
				if mk == "tools" {
					continue
				}
				if mk == "bootstrap" {
					if b, ok := mv.(map[string]any); ok {
						bc := map[string]any{}
						for bk, bv := range b {
							if bk != "packages" {
								bc[bk] = bv
							}
						}
						if len(bc) == 0 {
							continue
						}
						mv = bc
					}
				}
				c[mk] = mv
			}
			if len(c) > 0 {
				nov[k] = c
			}
		case "mise_env":
			me, ok := v.(map[string]any)
			if !ok {
				nov[k] = v
				break
			}
			c := map[string]any{}
			for env, b := range me {
				bm, ok := b.(map[string]any)
				if !ok {
					c[env] = b
					continue
				}
				bc := map[string]any{}
				for bk, bv := range bm {
					if bk != "tools" {
						bc[bk] = bv
					}
				}
				if len(bc) > 0 {
					c[env] = bc
				}
			}
			if len(c) > 0 {
				nov[k] = c
			}
		default:
			nov[k] = v
		}
	}
	out["overrides"] = nov
	return out
}

// lockKeys are the keys of an install entry that an override cannot change.
var lockKeys = []string{source.EnvsKey, "depends", "requires", source.RequiresFoundKey, "files"}

// installChecks examines [overrides.install] and [overrides.install_env] of
// the values file <o> against the rendered tools.toml of each selected tool
// (<tools>, by name), and refuses the old override paths of the mise tools
// and of the packages (D4). <envw> holds the environments of the values file (repo). <local>
// skips the check of each key. It gives the messages, without the code.
func (g *Generator) installChecks(o any, tools map[string]map[string]any, envw string, local bool) []string {
	m, ok := o.(map[string]any)
	if !ok {
		return nil
	}
	ov, ok := m["overrides"].(map[string]any)
	if !ok {
		return nil
	}
	show := g.ValuesShown
	var out []string
	add := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }
	if mm, ok := ov["mise"].(map[string]any); ok {
		if _, has := mm["tools"]; has {
			add("[overrides.mise.tools] in %s is the old path - write [overrides.install.\"<key>\"]", show)
		}
		if b, ok := mm["bootstrap"].(map[string]any); ok {
			if _, has := b["packages"]; has {
				add("[overrides.mise.bootstrap.packages] in %s is the old path - write [overrides.install.\"<key>\"]", show)
			}
		}
	}
	if me, ok := ov["mise_env"].(map[string]any); ok && g.Side == source.Repo {
		for _, env := range sortedKeys(me) {
			if b, ok := me[env].(map[string]any); ok {
				if _, has := b["tools"]; has {
					add("[overrides.mise_env.%s.tools] in %s is the old path - write [overrides.install_env.%s.\"<key>\"]", env, show, env)
				}
			}
		}
	}
	// ships tells if a selected tool has an entry <key> in [install] (env
	// empty) or in [install_env.<env>].
	ships := func(env, key string) bool {
		for _, t := range tools {
			table := t["install"]
			if env != "" {
				ie, _ := t["install_env"].(map[string]any)
				table = ie[env]
			}
			if e, ok := table.(map[string]any); ok {
				if _, has := e[key]; has {
					return true
				}
			}
		}
		return false
	}
	entry := func(path, env, key string, v any) {
		switch x := v.(type) {
		case string:
		case map[string]any:
			if _, has := x[source.ViaKey]; has {
				add("%s.via in %s: the via of an install entry is fixed - an override cannot change it", path, show)
				return
			}
			for _, k := range sortedKeys(x) {
				if oneOfKeys(k, lockKeys) {
					add("%s.%s in %s: the envs, the depends, the requires, the requires_found and the files of an install entry cannot be overridden", path, k, show)
					return
				}
			}
		default:
			add("%s in %s must be a table or a string, the version", path, show)
			return
		}
		if !local && !ships(env, key) {
			where := fmt.Sprintf("[install.%s]", jsonText(key))
			if env != "" {
				where = fmt.Sprintf("[install_env.%s.%s]", env, jsonText(key))
			}
			add("%s in %s: no selected tool has %s - an override changes an entry of a selected tool; write an own entry %s instead", path, show, where, where)
		}
	}
	if v, has := ov["install"]; has {
		in, ok := v.(map[string]any)
		if !ok {
			add("overrides.install in %s must be a table", show)
		} else {
			for _, k := range sortedKeys(in) {
				entry(fmt.Sprintf("overrides.install.%s", jsonText(k)), "", k, in[k])
			}
		}
	}
	if v, has := ov["install_env"]; has {
		ie, ok := v.(map[string]any)
		switch {
		case g.Side == source.Macos:
			add("overrides.install_env in %s: the macos side has no environments - use [overrides.install.\"<key>\"]", show)
		case !ok:
			add("overrides.install_env in %s must be a table", show)
		default:
			names := Names(g.Index)
			for _, env := range sortedKeys(ie) {
				path := "overrides.install_env." + env
				switch {
				case strings.ReplaceAll(envw, " ", "") != "" && g.Index != nil && !EnvName(names, env):
					add("%s in %s: '%s' is not one of %s", path, show, env, strings.Join(names, ", "))
					continue
				case strings.ReplaceAll(envw, " ", "") != "" && !strings.Contains(envw, " "+env+" "):
					add("%s in %s: '%s' is not in environments:%s", path, show, env, strings.TrimSuffix(envw, " "))
					continue
				}
				b, ok := ie[env].(map[string]any)
				if !ok {
					add("%s in %s must be a table", path, show)
					continue
				}
				for _, k := range sortedKeys(b) {
					entry(fmt.Sprintf("%s.%s", path, jsonText(k)), env, k, b[k])
				}
			}
		}
	}
	return out
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func jsonText(s string) string { return source.JSON(s) }

// Install gives the .install of the templates (values.Install) with the
// merged values g.All and the values file, once for the generator. The
// error (code 2) holds the problems of the entries.
func (g *Generator) Install() (map[string]any, error) {
	if g.installDone {
		return g.install, g.installErr
	}
	g.installDone = true
	configs := map[string]any{}
	if g.All != nil {
		v, err := tmpl.DecodeJSON([]byte(source.JSON(g.All)))
		if m, ok := v.(map[string]any); ok && err == nil {
			configs = m
		}
	}
	var vals *source.Obj
	if g.Values != "" {
		vals = values.InstallValuesFile(g.Values)
	}
	g.install, g.installErr = values.Install(values.InstallInput{
		Index: g.Index, Tools: g.Tools, Configs: configs, Values: vals,
		ShownValues: g.ValuesShown, Getenv: g.getenv,
	})
	if g.install == nil {
		g.install = map[string]any{}
	}
	return g.install, g.installErr
}

// ownInstallMissing is the error of own entries with via = "mise" and no
// selected tool that declares own_install_folder of [runner].
func (g *Generator) ownInstallMissing() error {
	return usage("%s has [install] entries with via = \"%s\", but no selected tool of %s declares [runner] own_install_folder - declare it, or remove the entries", g.ValuesShown, source.MiseVia, g.Shown)
}

// OwnInstall writes the own [install] and [install_env] entries of the
// values file with via = "mise" (repo side, D3) into
// <confd>/<own_install_folder>/: an entry with no envs into mise.toml, which
// mise loads in each environment, an entry with envs into mise.<env>.toml of
// each of its environments that the values file selects, and each
// [install_env.<env>] entry into mise.<env>.toml. Each file has only [tools],
// without the keys of bootstrap. With own entries and no own_install_folder,
// or an empty <confd> (the tool that declares it is not selected), it gives
// an error. It gives the written files as `<folder>/<name>`.
func (g *Generator) OwnInstall(confd string) ([]string, error) {
	if g.Side != source.Repo {
		return nil, usage("misegen: the own install folder is only for the side repo")
	}
	raw, err := source.ReadTOML(g.Values)
	if err != nil {
		return nil, usage("cannot read %s", g.ValuesShown)
	}
	files := map[string]map[string]any{}
	addTo := func(name, key string, e *source.Obj) {
		c := map[string]any{}
		for _, p := range e.Keys() {
			if p == source.ViaKey || p == source.EnvsKey || p == source.RequiresFoundKey {
				continue
			}
			v, err := tmpl.DecodeJSON([]byte(source.JSON(e.Get(p))))
			if err == nil {
				c[p] = v
			}
		}
		if files[name] == nil {
			files[name] = map[string]any{}
		}
		files[name][key] = c
	}
	var selected []string
	if g.Envs != nil {
		selected = g.Envs.Selected
	}
	isSel := func(env string) bool {
		for _, e := range selected {
			if e == env {
				return true
			}
		}
		return false
	}
	if t, ok := raw.Get("install").(*source.Obj); ok {
		for _, k := range t.Keys() {
			e, ok := t.Get(k).(*source.Obj)
			if !ok || e.Get(source.ViaKey) != source.MiseVia {
				continue
			}
			l, has := e.Get(source.EnvsKey).([]any)
			if !has {
				addTo("mise.toml", k, e)
				continue
			}
			for _, x := range l {
				if env, ok := x.(string); ok && isSel(env) {
					addTo("mise."+env+".toml", k, e)
				}
			}
		}
	}
	if t, ok := raw.Get("install_env").(*source.Obj); ok {
		for _, env := range t.Keys() {
			b, ok := t.Get(env).(*source.Obj)
			if !ok || !isSel(env) {
				continue
			}
			for _, k := range b.Keys() {
				if e, ok := b.Get(k).(*source.Obj); ok && e.Get(source.ViaKey) == source.MiseVia {
					addTo("mise."+env+".toml", k, e)
				}
			}
		}
	}
	if len(files) == 0 || confd == "" {
		if len(files) > 0 {
			return nil, g.ownInstallMissing()
		}
		return nil, nil
	}
	own, ok := "", false
	if g.Index != nil {
		own, ok = g.Index.OwnInstallFolder()
	}
	if !ok {
		return nil, g.ownInstallMissing()
	}
	var names []string
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	var written []string
	for _, n := range names {
		body, err := tmpl.Render("<arg>", []byte(`<% dict "tools" .t | data.ToTOMLFlat %>`), map[string]any{"t": files[n]}, &tmpl.Options{Env: g.getenv})
		if err != nil {
			return written, &fail.Error{Code: fail.Other, Err: err}
		}
		w, err := put(g.ValuesShown+" [install]", filepath.Join(confd, own), n, body)
		if err != nil {
			return written, err
		}
		written = append(written, w)
	}
	return written, nil
}
