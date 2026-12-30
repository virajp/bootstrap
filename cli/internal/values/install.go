package values

import (
	"fmt"
	"os"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// The .install of a render (D6): each [install."<key>"] entry of the selected
// tools, with its key, via and values rendered, the overrides of the values
// file applied, and the own entries of the values file, as a map from the
// via to a map from the rendered key to the properties of the entry (via
// left out).

// InstallInput is the input of Install.
type InstallInput struct {
	Index *source.Index
	Tools []string // The tools whose entries .install holds.
	// Selected is each selected tool, for the check of a via (D6): a subset
	// in Tools (the init stage) still checks the own entries against the
	// whole selection. Nil: Tools.
	Selected []string
	// Configs holds the values of each selected tool, with the types of a
	// template context; nil: no values. A key or a value of an entry renders
	// with .config (the values of its tool), .all (Configs) and .env.
	Configs map[string]any
	// Values is the values file: its own [install] and [install_env]
	// tables, and [overrides.install]; nil for none.
	Values *source.Obj
	// ShownValues names the values file in a message.
	ShownValues string
	// Getenv reads HOME and USER of .env and each env.Getenv of a render. Nil
	// reads the process environment.
	Getenv func(string) string
}

// installItem is one entry of Install, rendered.
type installItem struct {
	tool, env, key, via string
	props               *source.Obj
}

// envSet is the environments of an install entry (D68): every env when all
// is true, else the envs of the list.
type envSet struct {
	all  bool
	envs map[string]bool
}

// entryEnvs gives the environments of an entry: the one env of an
// [install_env.<env>] entry; for an [install] entry, the names of its envs
// list (an empty list names no env), else every env.
func entryEnvs(it installItem) envSet {
	if it.env != "" {
		return envSet{envs: map[string]bool{it.env: true}}
	}
	l, has := it.props.Get(source.EnvsKey).([]any)
	if !has {
		return envSet{all: true}
	}
	set := envSet{envs: map[string]bool{}}
	for _, e := range l {
		if name, ok := e.(string); ok {
			set.envs[name] = true
		}
	}
	return set
}

// overlaps tells if the two sets have an env in common.
func (a envSet) overlaps(b envSet) bool {
	if a.all {
		return b.all || len(b.envs) > 0
	}
	if b.all {
		return len(a.envs) > 0
	}
	for e := range a.envs {
		if b.envs[e] {
			return true
		}
	}
	return false
}

// Install gives the .install of a render, and an error (code 2) for each
// problem: a key, a via or a value that cannot render, a via that no
// selected tool declares, two selected tools with one key and one via
// (D33), and on the repo side an own entry with the key and the via of an
// entry of a selected tool in either scope whose environments overlap its
// own (D45, D67, D68). On the Mac side an own entry wins over the
// entry of a tool with the same key and via (D4, D47).
func Install(in InstallInput) (map[string]any, error) {
	getenv := in.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	out := map[string]any{}
	if in.Index == nil {
		return out, nil
	}
	if in.Values == nil {
		in.Values = source.NewObj()
	}
	side := in.Index.Source.Side
	shown := in.Index.Source.ToolsShown()
	all := in.Configs
	if all == nil {
		all = map[string]any{}
	}
	selected := map[string]bool{}
	if in.Selected == nil {
		in.Selected = in.Tools
	}
	for _, t := range in.Selected {
		selected[t] = true
	}
	var probs []*fail.Error
	bad := func(format string, args ...any) { probs = append(probs, fail.New(fail.Usage, format, args...)) }
	render1 := func(s string, ctx map[string]any) (string, error) {
		if !isTemplate(s) {
			return s, nil
		}
		return render(s, ctx, getenv)
	}
	// renderEntry renders the key, the via and the values of one entry.
	renderEntry := func(at, env, key string, e *source.Obj, ctx map[string]any) (installItem, bool) {
		where := fmt.Sprintf("[install.%s]", source.JSON(key))
		if env != "" {
			where = fmt.Sprintf("[install_env.%s.%s]", env, source.JSON(key))
		}
		k, err := render1(key, ctx)
		if err != nil {
			bad("%s%s: cannot render the key: %s", at, where, err)
			return installItem{}, false
		}
		via, _ := e.Get(source.ViaKey).(string)
		if via, err = render1(via, ctx); err != nil {
			bad("%s%s: cannot render via: %s", at, where, err)
			return installItem{}, false
		}
		props := source.NewObj()
		ok := true
		for _, p := range e.Keys() {
			if p == source.ViaKey {
				continue
			}
			v, msgs := renderValue(e.Get(p), ctx, getenv, []string{p})
			for _, m := range msgs {
				bad("%s%s %s", at, where, m)
				ok = false
			}
			props.Set(p, v)
		}
		return installItem{env: env, key: k, via: via, props: props}, ok
	}
	toolCtx := func(tool string) map[string]any {
		cfg := all[tool]
		if cfg == nil {
			cfg = map[string]any{}
		}
		return map[string]any{"config": cfg, "all": all, "env": renderEnv(getenv)}
	}
	var items []installItem
	owner := map[string]string{}
	// shipped maps the key and the via of each entry of a selected tool to
	// the scopes that ship it, across [install] and [install_env.<env>]
	// (D67): the env ("" for [install]), the tool and the environments of
	// the entry (D68), in the order found.
	type scope struct {
		env, tool string
		envs      envSet
	}
	shipped := map[string][]scope{}
	tools := sortedUnique(in.Tools)
	for _, tool := range tools {
		m := in.Index.Manifests[tool]
		if m == nil {
			continue
		}
		at := fmt.Sprintf("%s/%s/tools.toml: ", shown, tool)
		ctx := toolCtx(tool)
		for _, e := range append(append([]source.InstallEntry(nil), m.Install...), m.InstallEnv...) {
			it, ok := renderEntry(at, e.Env, e.Key, e.Props, ctx)
			if !ok {
				continue
			}
			it.tool = tool
			id := source.InstallID(it.env, it.key, it.via)
			if other, dup := owner[id]; dup {
				bad("%s with via = %s is in %s/%s and in %s/%s - keep one", entryName(it.env, it.key), source.JSON(it.via), shown, other, shown, tool)
				continue
			}
			owner[id] = tool
			kv := it.key + "\x00" + it.via
			shipped[kv] = append(shipped[kv], scope{it.env, tool, entryEnvs(it)})
			if msg := UndeclaredVia(in.Index, selected, at, it.env, it.key, it.via); msg != "" {
				bad("%s", msg)
				continue
			}
			items = append(items, it)
		}
	}
	// The overrides change the entries of the selected tools (D4, D47).
	over, _ := getpath(in.Values, []string{"overrides", "install"}).(*source.Obj)
	envOver, _ := getpath(in.Values, []string{"overrides", "install_env"}).(*source.Obj)
	for i, it := range items {
		var o any
		if it.env == "" && over != nil {
			o = over.Get(it.key)
		} else if it.env != "" && envOver != nil {
			if b, ok := envOver.Get(it.env).(*source.Obj); ok {
				o = b.Get(it.key)
			}
		}
		if o == nil {
			continue
		}
		items[i].props = OverrideEntry(it.props, o)
	}
	// The own entries.
	ownCtx := map[string]any{"all": all, "env": renderEnv(getenv)}
	ownAt := in.ShownValues + ": "
	var own []installItem
	if t, ok := getpath(in.Values, []string{"install"}).(*source.Obj); ok {
		for _, k := range t.Keys() {
			if e, ok := t.Get(k).(*source.Obj); ok {
				if it, ok := renderEntry(ownAt, "", k, e, ownCtx); ok {
					own = append(own, it)
				}
			}
		}
	}
	if t, ok := getpath(in.Values, []string{"install_env"}).(*source.Obj); ok && side == source.Repo {
		for _, env := range t.Keys() {
			b, ok := t.Get(env).(*source.Obj)
			if !ok {
				continue
			}
			for _, k := range b.Keys() {
				if e, ok := b.Get(k).(*source.Obj); ok {
					if it, ok := renderEntry(ownAt, env, k, e, ownCtx); ok {
						own = append(own, it)
					}
				}
			}
		}
	}
	for _, it := range own {
		if msg := UndeclaredVia(in.Index, selected, ownAt, it.env, it.key, it.via); msg != "" {
			if side == source.Repo {
				bad("%s%s has via = %s - an own entry of a repo installs only through \"%s\"", ownAt, entryName(it.env, it.key), source.JSON(it.via), source.MiseVia)
			} else {
				bad("%s", msg)
			}
			continue
		}
		id := source.InstallID(it.env, it.key, it.via)
		if side == source.Repo {
			// D45, D67, D68: an own repo entry with the key and the via of
			// an entry of a selected tool, in either scope, stops when the
			// environments of the two entries overlap. The same scope wins,
			// else [install], else the first env.
			mine := entryEnvs(it)
			var scopes []scope
			for _, sc := range shipped[it.key+"\x00"+it.via] {
				if mine.overlaps(sc.envs) {
					scopes = append(scopes, sc)
				}
			}
			if len(scopes) > 0 {
				pick := scopes[0]
				for _, sc := range scopes {
					if sc.env == it.env {
						pick = sc
						break
					}
					if sc.env == "" && pick.env != "" {
						pick = sc
					}
				}
				fix := fmt.Sprintf("[overrides.install.%s]", source.JSON(it.key))
				if pick.env != "" {
					fix = fmt.Sprintf("[overrides.install_env.%s.%s]", pick.env, source.JSON(it.key))
				}
				where := ""
				if pick.env != it.env {
					where = " in " + entryName(pick.env, it.key)
				}
				bad("%s%s: the selected tool %s/%s ships it%s - use %s", ownAt, entryName(it.env, it.key), shown, pick.tool, where, fix)
				continue
			}
		}
		_, shipped := owner[id]
		switch {
		case shipped && side == source.Repo:
			// D68: an [install] entry of a tool and an own [install] entry
			// with disjoint envs both install, each in its envs; .install
			// keeps the entry of the tool.
			continue
		case shipped:
			for i := range items {
				if source.InstallID(items[i].env, items[i].key, items[i].via) == id {
					items[i] = it
				}
			}
			continue
		}
		items = append(items, it)
	}
	if len(probs) > 0 {
		return nil, source.Problems(probs)
	}
	for _, it := range items {
		if it.env != "" {
			continue
		}
		byKey, _ := out[it.via].(map[string]any)
		if byKey == nil {
			byKey = map[string]any{}
			out[it.via] = byKey
		}
		v, err := toTemplate(it.props)
		if err != nil {
			return nil, source.Problems([]*fail.Error{fail.New(fail.Usage, "%s: cannot build the context of the render", entryName("", it.key))})
		}
		byKey[it.key] = v
	}
	return out, nil
}

// UndeclaredVia gives the message of the install entry <key> (<env> as for
// entryName) whose via <via> is not mise and is of no installer that a tool of
// <selected> declares, else "". <at> starts the message: the file and ": ".
// The sync and config use this one rule.
func UndeclaredVia(idx *source.Index, selected map[string]bool, at, env, key, via string) string {
	if via == source.MiseVia {
		return ""
	}
	if k, ok := idx.Installer(via); ok && selected[k.Tool] {
		return ""
	}
	return fmt.Sprintf("%s%s has via = %s, but no selected tool declares [installers.%s] - select the tool that declares it", at, entryName(env, key), source.JSON(via), via)
}

// entryName names the entry <key> of [install], or of [install_env.<env>]
// when <env> is set.
func entryName(env, key string) string {
	if env != "" {
		return fmt.Sprintf("[install_env.%s.%s]", env, source.JSON(key))
	}
	return fmt.Sprintf("[install.%s]", source.JSON(key))
}

// OverrideEntry gives the properties <props> of an entry with the override
// <o>: a string is the version, { version = <string> } (the lift of D4); a
// table merges over the properties; via never changes.
func OverrideEntry(props *source.Obj, o any) *source.Obj {
	switch x := o.(type) {
	case string:
		t := source.NewObj()
		t.Set("version", x)
		o = t
	case *source.Obj:
		if x.Has(source.ViaKey) {
			c := source.NewObj()
			for _, k := range x.Keys() {
				if k != source.ViaKey {
					c.Set(k, x.Get(k))
				}
			}
			o = c
		}
	default:
		return props
	}
	if r, ok := replaceMerge(props, o).(*source.Obj); ok {
		return r
	}
	return props
}

// InstallValuesOf gives the tables of the values <raw> that Install reads:
// [install], [install_env], [overrides.install] and
// [overrides.install_env]; nil when <raw> is nil.
func InstallValuesOf(raw *source.Obj) *source.Obj {
	if raw == nil {
		return nil
	}
	out := source.NewObj()
	for _, k := range []string{"install", "install_env"} {
		if raw.Has(k) {
			out.Set(k, raw.Get(k))
		}
	}
	if o, ok := raw.Get("overrides").(*source.Obj); ok {
		ov := source.NewObj()
		for _, k := range []string{"install", "install_env"} {
			if o.Has(k) {
				ov.Set(k, o.Get(k))
			}
		}
		if ov.Len() > 0 {
			out.Set("overrides", ov)
		}
	}
	return out
}

// InstallValuesFile is InstallValuesOf of the values file <path>: nil also
// for no file, or a file that does not parse (its reader reports that).
func InstallValuesFile(path string) *source.Obj {
	if path == "" {
		return nil
	}
	raw, err := source.ReadTOML(path)
	if err != nil {
		return nil
	}
	return InstallValuesOf(raw)
}

// InstallOf gives the .install of a file render (D6): Install with the
// selected tools <tools> (nil: the tools of <res>) and the merged values of
// <res>, for the input <in> of the merge.
func InstallOf(in Input, res *Result, tools []string) (map[string]any, error) {
	if tools == nil {
		tools = res.Tools
	}
	configs := map[string]any{}
	for _, n := range res.Tools {
		if c, err := toTemplate(res.Values[n]); err == nil {
			configs[n] = c
		}
	}
	return Install(InstallInput{Index: in.Index, Tools: tools, Selected: res.Tools, Configs: configs, Values: in.InstallValues, ShownValues: in.ShownValues, Getenv: in.Getenv})
}

// InstallKeys gives the keys of the [install] entries (install) and of the
// [install_env.<env>] entries (installEnv, by env) of each tool of <tools>
// of <idx>, rendered as Install renders them with the merged values <res>,
// and without the values file: the keys of BOOTSTRAP_SELECTION (D31, D50).
// A key that cannot render is a problem (code 2).
func InstallKeys(idx *source.Index, res *Result, getenv func(string) string) (install map[string][]string, installEnv map[string]map[string][]string, err error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	install, installEnv = map[string][]string{}, map[string]map[string][]string{}
	all := map[string]any{}
	for _, n := range res.Tools {
		if c, err := toTemplate(res.Values[n]); err == nil {
			all[n] = c
		}
	}
	var probs []*fail.Error
	for _, tool := range res.Tools {
		m := idx.Manifests[tool]
		if m == nil {
			continue
		}
		cfg := all[tool]
		if cfg == nil {
			cfg = map[string]any{}
		}
		ctx := map[string]any{"config": cfg, "all": all, "env": renderEnv(getenv)}
		install[tool], installEnv[tool] = []string{}, map[string][]string{}
		for _, e := range append(append([]source.InstallEntry(nil), m.Install...), m.InstallEnv...) {
			k := e.Key
			if isTemplate(k) {
				if k, err = render(k, ctx, getenv); err != nil {
					probs = append(probs, fail.New(fail.Usage, "%s/%s/tools.toml: %s: cannot render the key: %s", idx.Source.ToolsShown(), tool, entryName(e.Env, e.Key), err))
					continue
				}
			}
			if e.Env == "" {
				install[tool] = append(install[tool], k)
			} else {
				installEnv[tool][e.Env] = append(installEnv[tool][e.Env], k)
			}
		}
	}
	if len(probs) > 0 {
		return nil, nil, source.Problems(probs)
	}
	return install, installEnv, nil
}
