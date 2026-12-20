package source

import (
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"
)

// The [install] model of a tool (D1): one [install."<key>"] table for each
// thing that the tool installs, with via = "mise" or a via that a Mac tool
// declares in [installers.<via>]; [install_env.<env>."<key>"] for an entry of
// one environment (repo side). The engine names no via but the frame value
// MiseVia.

// BasePack is the frame pack name: each repo and each Mac gets its required
// members.
const BasePack = "base"

// MiseVia is the frame value of via: mise installs the entry, and the engine
// renders it into [tools] of the mise config.
const MiseVia = "mise"

// The keys of an install entry that the engine reads. Each other key passes
// through: to [tools] of the mise config for via = "mise", to .install for
// each via.
const (
	ViaKey           = "via"
	EnvsKey          = "envs"
	RequiresFoundKey = "requires_found"
)

// MiseInstaller is the installer of the frame value MiseVia: its kind, rank
// and note, as an [installers.<via>] table of a tool gives them for another
// via.
var MiseInstaller = Installer{Via: MiseVia, Label: "mise tool", Rank: 1}

// InstallEntry is one [install."<key>"] entry, or one
// [install_env.<env>."<key>"] entry, of a tool, as the file has it (a key or
// a via can be a template).
type InstallEntry struct {
	Key string
	Via string
	// Env is the <env> of an [install_env.<env>] entry; empty for [install].
	Env string
	// Envs is `envs` of a via = "mise" entry of [install]; nil when unset.
	Envs          []string
	RequiresFound []string
	// Props is the table of the entry, via included.
	Props *Obj
}

// Literal tells if neither the key nor the via of the entry is a template.
func (e InstallEntry) Literal() bool {
	return !strings.Contains(e.Key, "<%") && !strings.Contains(e.Via, "<%")
}

// Installer is one [installers.<via>] table of a Mac tool: the kind of each
// entry with that via (D6).
type Installer struct {
	Via   string
	Label string // `kind`: the text of the kind.
	Rank  int64  // `rank`: the higher rank wins when a tool has two kinds.
	Note  string // `note`: the line for a removed tool; empty for none.
	Tool  string // The tool that declares it; empty for MiseInstaller.
}

// installOrder gives the keys of the [install] entries of the TOML file
// <path>, in the order of the file.
func installOrder(path string) []string {
	var m map[string]any
	md, err := toml.DecodeFile(path, &m)
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, k := range md.Keys() {
		if len(k) >= 2 && k[0] == "install" && !seen[k[1]] {
			seen[k[1]] = true
			out = append(out, k[1])
		}
	}
	return out
}

// installerOrder gives the names of the [installers] tables of the TOML file
// <path>, in the order of the file.
func installerOrder(path string) []string {
	var m map[string]any
	md, err := toml.DecodeFile(path, &m)
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, k := range md.Keys() {
		if len(k) >= 2 && k[0] == "installers" && !seen[k[1]] {
			seen[k[1]] = true
			out = append(out, k[1])
		}
	}
	return out
}

// oldInstallTables gives a message for each table of the model before
// [install] that the manifest <raw> has: [mise.tools], [mise_env.<env>.tools],
// [mise.bootstrap.packages], [mise.bootstrap.brew] and [kinds].
func oldInstallTables(raw *Obj) []string {
	var bad []string
	if mise, ok := raw.Get("mise").(*Obj); ok {
		if mise.Has("tools") {
			bad = append(bad, "[mise.tools] is the old table - write each mise tool as [install.\"<key>\"] with via = \"mise\"")
		}
		if b, ok := mise.Get("bootstrap").(*Obj); ok {
			if b.Has("packages") {
				bad = append(bad, "[mise.bootstrap.packages] is the old table - write each package as [install.\"<key>\"] with its via")
			}
			if b.Has("brew") {
				bad = append(bad, "[mise.bootstrap.brew] is the old table - the key of an [install.\"<key>\"] entry names its tap")
			}
		}
	}
	if me, ok := raw.Get("mise_env").(*Obj); ok {
		for _, env := range me.Keys() {
			if b, ok := me.Get(env).(*Obj); ok && b.Has("tools") {
				bad = append(bad, fmt.Sprintf("[mise_env.%s.tools] is the old table - write each mise tool as [install_env.%s.\"<key>\"] with via = \"mise\"", env, env))
			}
		}
	}
	if raw.Has("kinds") {
		bad = append(bad, "[kinds] is the old table - write [installers.<via>] with kind, rank and note")
	}
	return bad
}

// installKeys reads [install], [install_env] and [installers] of the manifest
// into its fields, and gives the text of each problem. Only a valid entry is
// kept. <order> is the order of the [install] keys in the file, and
// <installers> the order of the [installers] names.
func (m *Manifest) installKeys(side Side, order, installers []string) []string {
	var bad []string
	add := func(format string, args ...any) { bad = append(bad, fmt.Sprintf(format, args...)) }
	bad = append(bad, oldInstallTables(m.Raw)...)
	if v, has := m.Raw.Lookup("install"); has {
		t, ok := v.(*Obj)
		if !ok {
			add("[install] must be a table of [install.\"<key>\"] tables")
		} else {
			keys := append([]string(nil), order...)
			for _, k := range t.Keys() {
				if !oneOf(k, keys) {
					keys = append(keys, k)
				}
			}
			for _, k := range keys {
				if !t.Has(k) {
					continue
				}
				if e, ok := m.installEntry(side, "", k, t.Get(k), add); ok {
					m.Install = append(m.Install, e)
				}
			}
		}
	}
	if v, has := m.Raw.Lookup("install_env"); has {
		switch t, ok := v.(*Obj); {
		case side == Macos:
			add("install_env is for repo tools only - the Mac side has no environments; write [install.\"<key>\"]")
		case !ok:
			add("[install_env] must be a table of [install_env.<env>] tables")
		default:
			for _, env := range t.Keys() {
				b, ok := t.Get(env).(*Obj)
				if !ok {
					add("[install_env.%s] must be a table of [install_env.%s.\"<key>\"] tables", env, env)
					continue
				}
				for _, k := range b.Keys() {
					if e, ok := m.installEntry(side, env, k, b.Get(k), add); ok {
						m.InstallEnv = append(m.InstallEnv, e)
					}
				}
			}
		}
	}
	bad = append(bad, m.installerKeys(side, installers)...)
	for _, e := range m.Install {
		if e.Via != MiseVia {
			continue
		}
		mt := MiseTool{Name: e.Key, Envs: e.Envs, RequiresFound: e.RequiresFound}
		m.Mise = append(m.Mise, mt)
		m.MiseOrder = append(m.MiseOrder, e.Key)
	}
	for _, e := range m.InstallEnv {
		if e.Via == MiseVia && e.RequiresFound != nil {
			m.MiseEnv = append(m.MiseEnv, MiseEnvTool{Env: e.Env, Name: e.Key, RequiresFound: e.RequiresFound})
		}
	}
	return bad
}

// installEntry reads one entry of [install] (<env> empty) or of
// [install_env.<env>]. It reports each problem with <add>, and gives false
// for an entry that is not valid.
func (m *Manifest) installEntry(side Side, env, key string, v any, add func(string, ...any)) (InstallEntry, bool) {
	where := fmt.Sprintf("[install.%s]", JSON(key))
	if env != "" {
		where = fmt.Sprintf("[install_env.%s.%s]", env, JSON(key))
	}
	t, ok := v.(*Obj)
	if !ok {
		add("%s must be a table with via, for example via = \"%s\"", where, MiseVia)
		return InstallEntry{}, false
	}
	e := InstallEntry{Key: key, Env: env, Props: t}
	good := true
	via, isStr := t.Get(ViaKey).(string)
	switch {
	case !t.Has(ViaKey) || !isStr || via == "":
		add("%s needs via, a string: \"%s\" or the via of an [installers.<via>] table", where, MiseVia)
		return e, false
	case side == Repo && via != MiseVia && !strings.Contains(via, "<%"):
		add("%s via = %s - a repo tool installs only through \"%s\"", where, JSON(via), MiseVia)
		good = false
	case env != "" && via != MiseVia:
		add("%s via = %s - an [install_env] entry installs only through \"%s\"", where, JSON(via), MiseVia)
		good = false
	}
	e.Via = via
	if t.Has("depends") {
		add("depends of %s - the sync computes it from depends and parent of the tool; remove it", where)
		good = false
	}
	for _, k := range []string{"requires", "files"} {
		if t.Has(k) {
			add("%s %s is not a key of an install entry - write requires_found = [...] with the file names", where, k)
			good = false
		}
	}
	if v, has := t.Lookup(EnvsKey); has {
		l, isList := asList(v)
		switch {
		case env != "":
			add("%s envs is valid only in [install]", where)
			good = false
		case side == Macos:
			add("%s envs is for repo tools only - the Mac side has no environments", where)
			good = false
		case via != MiseVia:
			add("%s envs is only for via = \"%s\"", where, MiseVia)
			good = false
		case !isList:
			add("%s envs must be a list of env names", where)
			good = false
		default:
			e.Envs = strList(l)
			if e.Envs == nil {
				e.Envs = []string{}
			}
		}
	}
	if v, has := t.Lookup(RequiresFoundKey); has {
		items, ok := checkedList(v)
		switch {
		case side == Macos:
			add("%s requires_found is for repo tools only", where)
			good = false
		case via != MiseVia:
			add("%s requires_found is only for via = \"%s\"", where, MiseVia)
			good = false
		case !ok:
			add("%s requires_found must be a non-empty list of file names", where)
			good = false
		default:
			for _, it := range items {
				if it == "" || strings.Contains(it, "/") {
					add("%s requires_found: '%s' must be a file name, with no /", where, it)
					good = false
				}
			}
			e.RequiresFound = items
		}
	}
	return e, good
}

// installerKeys reads the [installers] table of the manifest into Installers
// (Mac side), in the order <order> of the file, and gives the text of each
// problem. The repo side refuses the table.
func (m *Manifest) installerKeys(side Side, order []string) []string {
	v, has := m.Raw.Lookup("installers")
	if !has {
		return nil
	}
	if side == Repo {
		return []string{"installers is for Mac tools only"}
	}
	ks, ok := v.(*Obj)
	if !ok {
		return []string{"[installers] must be a table of [installers.<via>] tables"}
	}
	var bad []string
	add := func(format string, args ...any) { bad = append(bad, fmt.Sprintf(format, args...)) }
	names := append([]string(nil), order...)
	for _, p := range ks.Keys() {
		if !oneOf(p, names) {
			names = append(names, p)
		}
	}
	for _, p := range names {
		if !ks.Has(p) {
			continue
		}
		if p == MiseVia {
			add("[installers.%s] - %s is the frame installer of the engine; remove the table", p, p)
			continue
		}
		if !featureRe.MatchString(p) {
			add("[installers.%s] - the via of an installer matches [a-z0-9][a-z0-9-]*", JSON(p))
			continue
		}
		e, ok := ks.Get(p).(*Obj)
		if !ok {
			add("[installers.%s] must be a table", p)
			continue
		}
		k, good := Installer{Via: p, Tool: m.Tool}, true
		for _, key := range e.Keys() {
			if !oneOf(key, []string{"kind", "rank", "note"}) {
				add("[installers.%s] %s is not a key of an installer - the keys are kind, rank and note", p, key)
				good = false
			}
		}
		if s, ok := e.Get("kind").(string); ok && s != "" {
			k.Label = s
		} else {
			add("[installers.%s] kind must be a string that is not empty", p)
			good = false
		}
		if r, ok := e.Get("rank").(int64); ok {
			k.Rank = r
		} else {
			add("[installers.%s] rank must be an integer", p)
			good = false
		}
		if n, has := e.Lookup("note"); has {
			if s, ok := n.(string); ok {
				k.Note = s
			} else {
				add("[installers.%s] note must be a string", p)
				good = false
			}
		}
		if good {
			m.Installers = append(m.Installers, k)
		}
	}
	return bad
}

// versionKey reads the top-level key version of the manifest (D30): an
// integer of 1 or more. No key is version 1.
func (m *Manifest) versionKey() []string {
	m.Version = 1
	v, has := m.Raw.Lookup("version")
	if !has {
		return nil
	}
	n, ok := v.(int64)
	if !ok || n < 1 {
		return []string{fmt.Sprintf("version = %s - the version of a tool is an integer of 1 or more", strings.TrimSpace(JSON(v)))}
	}
	m.Version = n
	return nil
}

// PinsMise tells if the tool has an entry with via = "mise" with the key
// <name>, in [install] or in [install_env.<env>] (repo side).
func (m *Manifest) PinsMise(name string) bool {
	for _, e := range m.Install {
		if e.Via == MiseVia && e.Key == name {
			return true
		}
	}
	for _, e := range m.InstallEnv {
		if e.Via == MiseVia && e.Key == name {
			return true
		}
	}
	return false
}

// HasInstall tells if the tool has an [install] entry with the key <key> and
// the via <via>.
func (m *Manifest) HasInstall(key, via string) bool {
	for _, e := range m.Install {
		if e.Key == key && e.Via == via {
			return true
		}
	}
	return false
}
