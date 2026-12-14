package source

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// FileEntry is one file of a `[files."<target>"]` or `[tasks."<path>"]`
// table of a tools.toml. A folder entry gives one FileEntry for each file
// below its folder. A key that the table does not have is nil. Values are as
// the TOML gives them.
type FileEntry struct {
	Target        string // The path in the target.
	Source        string // Relative to the tool folder: files/<source> or tasks/<source>.
	Task          bool   // A [tasks] entry.
	Tmpl          bool   // The source is a template.
	Mode          string // "generated" (copy, template), "seed" or "merge".
	Format        string // "text", "json", "yaml" or "toml"; empty when unset or not valid.
	Requires      []string
	RequiresFound []string
	Keys          *Obj
	// When is the value path of `when`: the sync writes the entry only when
	// that value is true. A ! at the start negates it. Empty: always.
	When string
	// Perm and DirPerm are the modes of `perm` and `dir_perm`; 0 when unset.
	Perm, DirPerm os.FileMode
	// Replaces holds the `sha256:<hex>` items of `replaces` of a [tasks]
	// entry: the old copies of the task that init removes; nil when unset.
	Replaces []string
	// Each is the value path of `each` of a [tasks] entry, with {name}
	// parts: the sync renders the entry one time for each table at that
	// path. Empty: one file.
	Each string
	// Backup: the key root = "backup" of a Mac [files] entry. The target is
	// then relative to the backup clone, not to $HOME.
	Backup bool
	// Dispatches holds the groups of `dispatches` of a [tasks] entry (repo
	// side): the folders, relative to the task root, whose parts the task
	// runs; nil when unset.
	Dispatches []string
}

// Formatter is the formatter of a tool: the sync formats each rendered file
// with it before the compare.
type Formatter struct {
	Command string   // A shell command; it gets the paths of the files on stdin, one per line.
	Configs []string // The config files of the repository that the stage gets.
}

// LSPServer is one `[lsp.<server>]` table of a repo tool: a language server
// that the tool provides for an editor.
type LSPServer struct {
	Name    string   // The <server> of the table.
	Command string   // One binary, with no whitespace.
	Args    []string // The arguments of the command; empty when unset.
	// Extensions maps each ".<ext>" to its language id; never empty.
	Extensions map[string]string
	// StartupTimeout is startup_timeout in milliseconds, or 0 when unset.
	StartupTimeout int64
	// InitOptions is initialization_options, the options that the editor
	// sends in the initialize request, as plain JSON values; nil when unset.
	InitOptions map[string]any
	// Source is the mise tool of the same tool that provides the command, or
	// "host".
	Source string
}

// MiseTool is one `[mise.tools.<name>]` entry (repo side).
type MiseTool struct {
	Name          string
	Envs          []string // nil when the entry has no envs.
	RequiresFound []string
}

// MiseEnvTool is one `[mise_env.<env>.tools.<name>]` entry (repo side) with
// requires_found.
type MiseEnvTool struct {
	Env, Name     string
	RequiresFound []string
}

// Manifest is the tools.toml of one tool.
type Manifest struct {
	Tool        string
	Raw         *Obj // The whole file, with sorted keys.
	Description string
	// Summary is the one-line text of the tool (47 characters or fewer), or
	// empty.
	Summary string
	// Category is the id of a category of the categories file of the side,
	// or empty.
	Category string
	// Selectable is false when the tool has `selectable = false`: a command
	// does not select it by its name, only as a dependency.
	Selectable bool
	// Hosts are the hosts of `hosts` (repo side): macos, linux or windows.
	// Nil means each host.
	Hosts []string
	Stage string // Mac side: "init", or empty.
	// Runtime holds the paths of `runtime` (Mac side), relative to $HOME:
	// the files that the program of the tool writes, which the backup clone
	// must not hold.
	Runtime     []string
	Depends     []string // The tool names of `depends`.
	DefaultEnvs []string // Repo side.
	// Formatter is the [formatter] table of a repo tool, or nil.
	Formatter *Formatter
	// LSP holds the [lsp.<server>] tables of a repo tool, sorted by name.
	LSP      []LSPServer
	RootOnly bool   // Repo side: `root_only = true`.
	Parent   string // The parent tool, or empty.
	Files    []FileEntry
	Mise     []MiseTool // Repo side.
	// MiseEnv holds the [mise_env.<env>.tools] entries with requires_found
	// (repo side), sorted by env, then by name.
	MiseEnv []MiseEnvTool
	// MiseOrder holds the names of the [mise.tools] entries in the order of
	// the file. A mise tool depends on the mise tools above it.
	MiseOrder []string
	// Ports holds the task ports of `ports` (repo side), in the order of the
	// file; nil when unset or not valid.
	Ports []string
	// TasksRoot is `tasks_root`: the folder of the task files in a target;
	// empty when unset or not valid.
	TasksRoot string
	// CoreBranchCandidates is `core_branch_candidates` (repo side): the
	// branches that a new repo.toml gets as core branches when they exist,
	// in the order of the file; nil when unset or not valid.
	CoreBranchCandidates []string
	// PartPattern is `part_pattern` (repo side): the regular expression of
	// the name of a part of a group; empty when unset or not valid.
	PartPattern string
	// partRe is the compiled PartPattern; nil when PartPattern is empty.
	partRe *regexp.Regexp
	// Hints holds the keys of [hints]; nil when the table is unset or empty.
	Hints map[string]string
	// EnvNames is `env_names` (repo side): the env names in the order of the
	// files; nil when unset or not valid.
	EnvNames []string
	// MainEnv is `main_env` (repo side), a name of EnvNames; empty when
	// unset or not valid.
	MainEnv string
	// Runner holds the keys of [runner].
	Runner Runner
	// Kinds holds the [kinds."<prefix>"] entries (Mac side), in the order
	// of the file; nil when unset. Only a valid entry is kept.
	Kinds []PackageKind

	// keyBad holds the texts of the problems of the task keys.
	keyBad []string

	// probs are the problems of the [files] and [tasks] tables.
	probs []*fail.Error

	// lines is the flat form that the rules read (repo side).
	lines []mline
}

// Runner is the [runner] table of a tool: the commands of the runner that
// the engine calls. A key that the table does not have, or whose value is
// not valid, is empty, and Declared does not hold it.
type Runner struct {
	Exec        []string // The prefix of each tool call.
	Tasks       []string // The command that lists the tasks (repo side).
	Bootstrap   []string // The step after a sync (Mac side).
	Path        string   // The path of the runner, ~/<path> (Mac side).
	InstallHint string   // The install command of the runner (Mac side).
	OwnFolder   string   // The config folder that loads last.
	// Declared holds each key of the table whose value the manifest kept.
	Declared map[string]bool
}

// mline is one line of the flat manifest form of `_RS_MANIFEST_TEMPLATE`.
type mline struct {
	field, a, b, c string
}

func asList(v any) ([]any, bool) {
	l, ok := v.([]any)
	return l, ok
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return strings.TrimSpace(strings.ReplaceAll(fmt.Sprint(v), "\n", " "))
}

func strList(l []any) []string {
	out := make([]string, len(l))
	for i, e := range l {
		out[i] = str(e)
	}
	return out
}

// listOf reads a key that must be a list or absent (the template ranges over
// it). It gives false for another type.
func listOf(o *Obj, key string) ([]string, bool) {
	v, ok := o.Lookup(key)
	if !ok || v == nil {
		return nil, true
	}
	l, ok := asList(v)
	if !ok {
		return nil, false
	}
	return strList(l), true
}

// LoadManifest reads the tools.toml of <tool> and types it for the side of the
// source. It returns the message `cannot read <side>/tools/<tool>/tools.toml`
// (code 2) when the file does not parse or a key has a type that the sync
// cannot read. The rules of the shape are in the checks (CheckRepoIndex and
// CheckMacosIndex), not here.
func (s Source) LoadManifest(tool string) (*Manifest, error) {
	bad := readErr("cannot read %s", s.ManifestShown(tool))
	raw, err := readTOML(s.ToolDir(tool) + "/tools.toml")
	if err != nil {
		return nil, bad
	}
	m := &Manifest{Tool: tool, Raw: raw, Selectable: true}
	if v, ok := raw.Get("description").(string); ok {
		m.Description = v
	}
	if v, ok := raw.Get("summary").(string); ok {
		m.Summary = v
	}
	if v, ok := raw.Get("category").(string); ok {
		m.Category = v
	}
	if v, ok := raw.Get("selectable").(bool); ok {
		m.Selectable = v
	}
	if l, ok := raw.Get("hosts").([]any); ok {
		for _, e := range l {
			if h, ok := e.(string); ok {
				m.Hosts = append(m.Hosts, h)
			}
		}
	}
	if v, ok := raw.Get("stage").(string); ok {
		m.Stage = v
	}
	if l, ok := raw.Get("runtime").([]any); ok {
		for _, e := range l {
			if p, ok := e.(string); ok {
				m.Runtime = append(m.Runtime, p)
			}
		}
	}
	if s.Side == Repo {
		if err := m.repoLines(); err != nil {
			return nil, bad
		}
	} else if l, ok := raw.Get("depends").([]any); ok {
		for _, e := range l {
			if d, ok := e.(string); ok {
				m.Depends = append(m.Depends, d)
			}
		}
	}
	if v, ok := raw.Get("parent").(string); ok {
		m.Parent = v
	}
	m.keyBad = m.taskKeys(s.Side)
	m.keyBad = append(m.keyBad, m.runnerKeys(s.Side)...)
	m.keyBad = append(m.keyBad, m.kindKeys(s.Side, kindsOrder(s.ToolDir(tool)+"/tools.toml"))...)
	m.Files, m.probs = s.entries(s.ManifestShown(tool), s.ToolDir(tool), raw)
	m.MiseOrder = miseOrder(s.ToolDir(tool) + "/tools.toml")
	m.probs = append(m.probs, miseDependsKeys(s.ManifestShown(tool), raw)...)
	return m, nil
}

// repoLines is the port of `_RS_MANIFEST_TEMPLATE`. It gives an error when the
// template would fail.
func (m *Manifest) repoLines() error {
	t := m.Raw
	// The template of bash fails for a key that is not there.
	for _, k := range []string{"default_envs", "depends", "root_only"} {
		if !t.Has(k) {
			return fmt.Errorf("%s", k)
		}
	}
	var ok bool
	if m.DefaultEnvs, ok = listOf(t, "default_envs"); !ok {
		return fmt.Errorf("default_envs")
	}
	if m.Depends, ok = listOf(t, "depends"); !ok {
		return fmt.Errorf("depends")
	}
	if b, isBool := t.Get("root_only").(bool); isBool {
		m.RootOnly = b
	}
	add := func(field, a, b, c string) { m.lines = append(m.lines, mline{field: field, a: a, b: b, c: c}) }
	for _, e := range m.DefaultEnvs {
		add("default_env", e, "", "")
	}
	for _, e := range m.Depends {
		add("depends", e, "", "")
	}
	for _, k := range []string{"extensions", "precommit"} {
		if t.Has(k) {
			add("old", k, "", "")
		}
	}
	if f, has := t.Get("formatter").(*Obj); has {
		cmd, ok1 := f.Get("command").(string)
		cfg, ok2 := listOf(f, "configs")
		if !ok1 || cmd == "" || !ok2 || f.Len() != 2 {
			add("bad", "[formatter] must have exactly command (a string) and configs (a list of file names)", "", "")
		} else {
			m.Formatter = &Formatter{Command: cmd, Configs: cfg}
		}
	} else if t.Has("formatter") {
		add("bad", "[formatter] must be a table", "", "")
	}
	m.lspLines(add)
	if t.Has("seed") {
		add("old", "seed", "", "")
	}
	if t.Has("seed_requires") {
		add("old", "seed_requires", "", "")
	}
	if mise, has := t.Get("mise").(*Obj); has {
		if tools, has := mise.Get("tools").(*Obj); has {
			for _, k := range tools.Keys() {
				v := tools.Get(k)
				mt := MiseTool{Name: k}
				ve, isMap := v.(*Obj)
				if isMap {
					if v, has := ve.Lookup("envs"); has {
						l, isList := asList(v)
						if !isList {
							return fmt.Errorf("envs")
						}
						mt.Envs = strList(l)
						if mt.Envs == nil {
							mt.Envs = []string{}
						}
					}
				}
				envs := "-"
				if mt.Envs != nil {
					envs = strings.Join(mt.Envs, ",")
				}
				m.lines = append(m.lines, mline{field: "mise", a: k, b: envs})
				if isMap {
					if v, has := ve.Lookup("requires_found"); has {
						items, good := checkedList(v)
						if good {
							for _, it := range items {
								add("mise_found", k, it, "")
							}
							mt.RequiresFound = items
						} else {
							add("bad", fmt.Sprintf("requires_found of mise tool %s must be a non-empty list of file names", k), "", "")
						}
					}
					if v, has := ve.Lookup("requires"); has {
						add("old", "requires", k, str(v))
					}
					if ve.Has("files") {
						add("old", "files", k, "")
					}
				}
				m.Mise = append(m.Mise, mt)
			}
		}
	} else if t.Has("mise") {
		return fmt.Errorf("mise")
	}
	if me, has := t.Get("mise_env").(*Obj); has {
		for _, en := range me.Keys() {
			b, isMap := me.Get(en).(*Obj)
			if !isMap {
				continue
			}
			tools, isMap := b.Get("tools").(*Obj)
			if !isMap {
				continue
			}
			for _, k := range tools.Keys() {
				v, isMap := tools.Get(k).(*Obj)
				if !isMap {
					continue
				}
				if rf, has := v.Lookup("requires_found"); has {
					items, good := checkedList(rf)
					if good {
						for _, it := range items {
							add("mise_found", k, it, "")
						}
						m.MiseEnv = append(m.MiseEnv, MiseEnvTool{Env: en, Name: k, RequiresFound: items})
					} else {
						add("bad", fmt.Sprintf("requires_found of mise tool %s in [mise_env.%s.tools] must be a non-empty list of file names", k, en), "", "")
					}
				}
				for _, key := range []string{"requires", "files"} {
					if v.Has(key) {
						add("mise_env_key", key, k, en)
					}
				}
			}
		}
	}
	return nil
}

// lspLines reads the [lsp.<server>] tables into m.LSP, and adds a "bad" line
// for each wrong shape: a table needs command (one word), extensions (a
// table of ".<ext>" = "<language id>", not empty) and source (a string), and
// can have args (a list of strings), startup_timeout (an integer above 0) and
// initialization_options (a table).
func (m *Manifest) lspLines(add func(field, a, b, c string)) {
	t := m.Raw
	if !t.Has("lsp") {
		return
	}
	servers, ok := t.Get("lsp").(*Obj)
	if !ok {
		add("bad", "[lsp] must be a table of [lsp.<server>] tables", "", "")
		return
	}
	for _, name := range servers.Keys() {
		e, ok := servers.Get(name).(*Obj)
		if !ok {
			add("bad", fmt.Sprintf("[lsp.%s] must be a table", name), "", "")
			continue
		}
		bad := func(text string) { add("bad", fmt.Sprintf("[lsp.%s] %s", name, text), "", "") }
		good := true
		srv := LSPServer{Name: name, Args: []string{}, Extensions: map[string]string{}}
		for _, k := range e.Keys() {
			switch k {
			case "command", "args", "extensions", "startup_timeout", "initialization_options", "source":
			default:
				bad(k + " is not a key of a server - the keys are command, args, extensions, startup_timeout, initialization_options and source")
				good = false
			}
		}
		cmd, isStr := e.Get("command").(string)
		switch {
		case !e.Has("command") || !isStr || cmd == "":
			bad("needs command, the binary of the server (a string)")
			good = false
		case strings.IndexFunc(cmd, unicode.IsSpace) >= 0:
			bad(fmt.Sprintf("command '%s' has whitespace - command is one binary; put the rest in args", cmd))
			good = false
		default:
			srv.Command = cmd
		}
		if e.Has("args") {
			l, isList := asList(e.Get("args"))
			for _, a := range l {
				if s, isStr := a.(string); isStr {
					srv.Args = append(srv.Args, s)
				} else {
					isList = false
				}
			}
			if !isList {
				bad("args must be a list of strings")
				good = false
			}
		}
		exts, isMap := e.Get("extensions").(*Obj)
		switch {
		case !e.Has("extensions") || !isMap || exts.Len() == 0:
			bad("needs extensions, a table of \".<ext>\" = \"<language id>\" that is not empty")
			good = false
		default:
			for _, x := range exts.Keys() {
				lang, isStr := exts.Get(x).(string)
				if len(x) < 2 || !strings.HasPrefix(x, ".") || !isStr || lang == "" {
					bad(fmt.Sprintf("extensions: '%s' must be \".<ext>\" = \"<language id>\"", x))
					good = false
					continue
				}
				srv.Extensions[x] = lang
			}
		}
		if e.Has("startup_timeout") {
			n, isInt := e.Get("startup_timeout").(int64)
			if !isInt || n <= 0 {
				bad("startup_timeout must be an integer of milliseconds above 0")
				good = false
			}
			srv.StartupTimeout = n
		}
		if e.Has("initialization_options") {
			opts, isMap := e.Get("initialization_options").(*Obj)
			if !isMap {
				bad("initialization_options must be a table")
				good = false
			} else {
				srv.InitOptions = plainJSON(opts).(map[string]any)
			}
		}
		src, isStr := e.Get("source").(string)
		if !e.Has("source") || !isStr || src == "" {
			bad("needs source, the mise tool of this tool that provides the command, or \"host\"")
			good = false
		}
		srv.Source = src
		if good {
			m.LSP = append(m.LSP, srv)
		}
	}
}

// plainJSON gives <v> with each *Obj as a map[string]any, so encoding/json
// writes it; the other JSON values stay.
func plainJSON(v any) any {
	switch x := v.(type) {
	case *Obj:
		m := make(map[string]any, x.Len())
		for _, k := range x.Keys() {
			m[k] = plainJSON(x.Get(k))
		}
		return m
	case []any:
		l := make([]any, len(x))
		for i, e := range x {
			l[i] = plainJSON(e)
		}
		return l
	}
	return v
}

// PinsMise tells if the tool pins the mise tool <name>, in [mise.tools] or in
// [mise_env.<env>.tools] (repo side).
func (m *Manifest) PinsMise(name string) bool {
	for _, mt := range m.Mise {
		if mt.Name == name {
			return true
		}
	}
	if me, ok := m.Raw.Get("mise_env").(*Obj); ok {
		for _, env := range me.Keys() {
			if b, ok := me.Get(env).(*Obj); ok {
				if tools, ok := b.Get("tools").(*Obj); ok && tools.Has(name) {
					return true
				}
			}
		}
	}
	return false
}

// checkedList tells if <v> is a non-empty list of strings, and gives the items.
func checkedList(v any) ([]string, bool) {
	l, ok := asList(v)
	if !ok || len(l) == 0 {
		return nil, false
	}
	out := make([]string, len(l))
	for i, e := range l {
		s, ok := e.(string)
		if !ok {
			return nil, false
		}
		out[i] = s
	}
	return out, true
}

// miseOrder gives the names of the [mise.tools] entries of the TOML file
// <path>, in the order of the file.
func miseOrder(path string) []string {
	var m map[string]any
	md, err := toml.DecodeFile(path, &m)
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, k := range md.Keys() {
		if len(k) >= 3 && k[0] == "mise" && k[1] == "tools" && !seen[k[2]] {
			seen[k[2]] = true
			out = append(out, k[2])
		}
	}
	return out
}

// miseDependsKeys gives a message for each `depends` of a mise tool: the
// engine computes it from the depends and the parent of the tool.
func miseDependsKeys(shown string, raw *Obj) []*fail.Error {
	var out []*fail.Error
	check := func(where string, tools any) {
		t, ok := tools.(*Obj)
		if !ok {
			return
		}
		for _, k := range t.Keys() {
			if e, ok := t.Get(k).(*Obj); ok && e.Has("depends") {
				out = append(out, fail.New(fail.Usage, "%s: depends of mise tool %s in [%s] - the sync computes it from depends and parent of the tool; remove it", shown, k, where))
			}
		}
	}
	if mise, ok := raw.Get("mise").(*Obj); ok {
		check("mise.tools", mise.Get("tools"))
	}
	if me, ok := raw.Get("mise_env").(*Obj); ok {
		for _, env := range me.Keys() {
			if b, ok := me.Get(env).(*Obj); ok {
				check("mise_env."+env+".tools", b.Get("tools"))
			}
		}
	}
	return out
}

// RunnerKeys are the keys of [runner] on each side.
var RunnerKeys = map[Side][]string{
	Repo:  {"exec", "tasks", "own_folder"},
	Macos: {"exec", "path", "install_hint", "bootstrap", "own_folder"},
}

// envNameRe is an env name of env_names.
var envNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// ownFolderRe is the value of own_folder: one path segment.
var ownFolderRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// andList joins <items> as "a, b and c".
func andList(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// runnerKeys reads env_names and main_env (repo side) and the [runner]
// table into the fields of the manifest, and gives the text of each problem.
// Only a valid value is kept. env_names and main_env are read on the repo
// side only: macosRules refuses them on the Mac side. Whether env_names and
// main_env, or path and install_hint, come together is a rule of the index
// and of this table: see runnerOwners.
func (m *Manifest) runnerKeys(side Side) []string {
	t := m.Raw
	var bad []string
	add := func(format string, args ...any) { bad = append(bad, fmt.Sprintf(format, args...)) }
	if side == Repo {
		if v, has := t.Lookup("env_names"); has {
			items, good := checkedList(v)
			if !good {
				add("env_names must be a non-empty list of env names")
			} else {
				seen, ok := map[string]bool{}, true
				for _, n := range items {
					switch {
					case !envNameRe.MatchString(n):
						add("env_names: '%s' is not an env name - a name is [a-z][a-z0-9-]*", n)
						ok = false
					case seen[n]:
						add("env_names has '%s' twice", n)
						ok = false
					}
					seen[n] = true
				}
				if ok {
					m.EnvNames = items
				}
			}
		}
		if v, has := t.Lookup("main_env"); has {
			s, isStr := v.(string)
			switch {
			case !isStr || s == "":
				add("main_env must be the name of an env of env_names")
			case m.EnvNames != nil && !oneOf(s, m.EnvNames):
				add("main_env '%s' is not one of env_names (%s)", s, strings.Join(m.EnvNames, ", "))
			case m.EnvNames != nil:
				m.MainEnv = s
			}
		}
	}
	v, has := t.Lookup("runner")
	if !has {
		return bad
	}
	r, isMap := v.(*Obj)
	if !isMap {
		add("[runner] must be a table")
		return bad
	}
	keys, other := RunnerKeys[side], RunnerKeys[Macos]
	otherSide := "Mac"
	if side == Macos {
		other, otherSide = RunnerKeys[Repo], "repo"
	}
	m.Runner.Declared = map[string]bool{}
	for _, k := range r.Keys() {
		if !oneOf(k, keys) {
			if oneOf(k, other) {
				add("[runner] %s is for %s tools only", k, otherSide)
			} else {
				add("[runner] %s is not a key of [runner] - the keys are %s", k, andList(keys))
			}
			continue
		}
		val := r.Get(k)
		switch k {
		case "exec", "tasks", "bootstrap":
			items, good := checkedList(val)
			if !good || oneOf("", items) {
				add("[runner] %s must be a non-empty list of strings that are not empty", k)
				continue
			}
			switch k {
			case "exec":
				m.Runner.Exec = items
			case "tasks":
				m.Runner.Tasks = items
			default:
				m.Runner.Bootstrap = items
			}
		case "path":
			s, isStr := val.(string)
			if !isStr || !runnerPathOK(s) {
				add("[runner] path must be a string that starts with ~/ and names a file below it")
				continue
			}
			m.Runner.Path = s
		case "install_hint":
			s, isStr := val.(string)
			if !isStr || s == "" {
				add("[runner] install_hint must be a string that is not empty")
				continue
			}
			m.Runner.InstallHint = s
		case "own_folder":
			s, isStr := val.(string)
			if !isStr || !ownFolderRe.MatchString(s) {
				add("[runner] own_folder must be one folder name [a-z0-9][a-z0-9-]*")
				continue
			}
			m.Runner.OwnFolder = s
		}
		m.Runner.Declared[k] = true
	}
	if side == Macos && r.Has("path") != r.Has("install_hint") {
		if r.Has("path") {
			add("[runner] has path but no install_hint - declare both")
		} else {
			add("[runner] has install_hint but no path - declare both")
		}
	}
	return bad
}

// runnerPathOK tells whether <s> starts with ~/ and names a file below it:
// the part after ~/ is clean (no ., .. or empty segment and no trailing
// slash), is not . or .., and does not start with .. or /.
func runnerPathOK(s string) bool {
	rest, ok := strings.CutPrefix(s, "~/")
	if !ok || path.Clean(rest) != rest {
		return false
	}
	return rest != "." && rest != ".." && !strings.HasPrefix(rest, "../") && !strings.HasPrefix(rest, "/")
}

// MiseToolsKind is the reserved name of a [kinds] entry that matches each
// key of [mise.tools], not a prefix of a key of [mise.bootstrap.packages].
const MiseToolsKind = "[mise.tools]"

// PackageKind is one [kinds."<prefix>"] entry of a Mac tool: the kind of each
// package key that starts with Prefix, or of each key of [mise.tools] when
// Prefix is MiseToolsKind.
type PackageKind struct {
	Prefix string
	Label  string // `kind`: the text of the kind.
	Rank   int64  // `rank`: the higher rank wins when a tool has two kinds.
	Note   string // `note`: the line for a removed tool; empty for none.
	Tool   string // The tool that declares it.
}

// kindsOrder gives the names of the [kinds] entries of the TOML file
// <path>, in the order of the file.
func kindsOrder(path string) []string {
	var m map[string]any
	md, err := toml.DecodeFile(path, &m)
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, k := range md.Keys() {
		if len(k) >= 2 && k[0] == "kinds" && !seen[k[1]] {
			seen[k[1]] = true
			out = append(out, k[1])
		}
	}
	return out
}

// kindKeys reads the [kinds] table of the manifest into Kinds (Mac side),
// in the order <order> of the file, and gives the text of each problem. The
// repo side refuses the table.
func (m *Manifest) kindKeys(side Side, order []string) []string {
	v, has := m.Raw.Lookup("kinds")
	if !has {
		return nil
	}
	if side == Repo {
		return []string{"kinds is for Mac tools only"}
	}
	ks, ok := v.(*Obj)
	if !ok {
		return []string{"[kinds] must be a table of [kinds.\"<prefix>\"] tables"}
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
		e, ok := ks.Get(p).(*Obj)
		if !ok {
			add("[kinds.\"%s\"] must be a table", p)
			continue
		}
		k, good := PackageKind{Prefix: p, Tool: m.Tool}, true
		for _, key := range e.Keys() {
			if !oneOf(key, []string{"kind", "rank", "note"}) {
				add("[kinds.\"%s\"] %s is not a key of a kind - the keys are kind, rank and note", p, key)
				good = false
			}
		}
		if s, ok := e.Get("kind").(string); ok && s != "" {
			k.Label = s
		} else {
			add("[kinds.\"%s\"] kind must be a string that is not empty", p)
			good = false
		}
		if r, ok := e.Get("rank").(int64); ok {
			k.Rank = r
		} else {
			add("[kinds.\"%s\"] rank must be an integer", p)
			good = false
		}
		if n, has := e.Lookup("note"); has {
			if s, ok := n.(string); ok {
				k.Note = s
			} else {
				add("[kinds.\"%s\"] note must be a string", p)
				good = false
			}
		}
		if good {
			m.Kinds = append(m.Kinds, k)
		}
	}
	return bad
}
