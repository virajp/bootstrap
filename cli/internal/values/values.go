// Package values reads the values files (the folder `.config/bootstrap/` of
// a repo and `macos.toml` of the Mac) as far as the engine reads them, and
// merges the values of the selected tools: defaults, then contributes, then
// the values file. Contract: docs/design/cli.md ("The values of a tool").
package values

import (
	"os"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/schema"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// The values of a repo are the files of the folder Folder, below the root of
// the repo. BOOTSTRAP_VALUES names another folder.
const (
	Folder       = ".config/bootstrap"
	RepoName     = "repo.toml"     // The repo-level facts.
	ToolsName    = "tools.toml"    // The tool selection, the tool values and the overrides.
	ReleasesName = "releases.toml" // The release level of each project.
	PacksName    = "packs.toml"    // The own packs. A sync reads it only for a recorded pack.
	ManifestName = "repo-generated.tsv"
	// Format is the value of the key format of each TOML file of the folder,
	// except packs.toml, which has no format.
	Format = schema.Format
)

// FolderOf gives the values folder of the repo <root>.
func FolderOf(root string) string { return strings.TrimSuffix(root, "/") + "/" + Folder }

// RepoFile gives the file repo.toml of the values folder <dir>.
func RepoFile(dir string) string { return dir + "/" + RepoName }

// ToolsFile gives the file tools.toml of the values folder <dir>.
func ToolsFile(dir string) string { return dir + "/" + ToolsName }

// ReleasesFile gives the file releases.toml of the values folder <dir>.
func ReleasesFile(dir string) string { return dir + "/" + ReleasesName }

// PacksFile gives the file packs.toml of the values folder <dir>.
func PacksFile(dir string) string { return dir + "/" + PacksName }

// ManifestFile gives the sync manifest of the values folder <dir>.
func ManifestFile(dir string) string { return dir + "/" + ManifestName }

// Item is one `[tools.<name>]` or `[packs.<name>]` entry of a values file.
type Item struct {
	Kind string // "tools" or "packs".
	Name string
	// Envs is the `env` list joined with commas, or "-" when the entry has no
	// `env`. The Mac side always has "-".
	Envs string
	// Env is the `env` list. It is nil when the entry has no `env`.
	Env []string
}

// Repo is the values of a repo: the files repo.toml and tools.toml of its
// values folder.
type Repo struct {
	Path string // The values folder.
	// Raw holds the keys of repo.toml, and the [tools.*] and [overrides.*]
	// tables of tools.toml without [overrides.tools.*], with sorted keys.
	Raw *source.Obj
	// Sel holds the `[tools.*]` entries and then the `[packs.*]` entries, each
	// group in name order.
	Sel []Item
	// User holds each `[tools.<name>]` table without `env`.
	User *source.Obj
	// Over holds the `[overrides.tools.<name>]` tables of tools.toml, or nil.
	Over *source.Obj
}

func usage(format string, args ...any) *fail.Error { return fail.New(fail.Usage, format, args...) }

// ReadFolder reads the files repo.toml and tools.toml of the values folder
// <dir>, shown as <shown>, and examines them with the schema (repo.toml) and
// the shape rules (tools.toml). Each file must exist and have format = Format.
// The error holds a message (code 2) for each problem.
func ReadFolder(dir, shown string) (repo, tools *source.Obj, err error) {
	if repo, tools, err = readSteps(dir, shown); err != nil {
		return nil, nil, err
	}
	// The projects of the tools name the projects of repo.toml.
	if err := schema.CheckProjects(nil, repo, tools, shown+"/"+ToolsName); err != nil {
		return nil, nil, err
	}
	return repo, tools, nil
}

// readSteps is ReadFolder without the rule of the projects of the tools
// (schema.CheckProjects): a plan reads the values with it between two steps,
// when a later step can still give or remove a project.
func readSteps(dir, shown string) (repo, tools *source.Obj, err error) {
	var probs []*fail.Error
	var raws [2]*source.Obj
	for i, name := range []string{RepoName, ToolsName} {
		p := dir + "/" + name
		if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
			probs = append(probs, usage("%s has no %s - run bootstrap migrate", shown, name))
			continue
		}
		raw, err := source.ReadTOML(p)
		if err != nil {
			probs = append(probs, usage("cannot read %s/%s", shown, name))
			continue
		}
		raws[i] = raw
	}
	if len(probs) > 0 {
		return nil, nil, source.Problems(probs)
	}
	repo, tools = raws[0], raws[1]
	repoShown, toolsShown := shown+"/"+RepoName, shown+"/"+ToolsName
	if _, ok := repo.Lookup("format"); !ok {
		probs = append(probs, usage("%s without format = %d is not valid - run bootstrap migrate", repoShown, Format))
	}
	if _, ok := tools.Lookup("format"); !ok {
		probs = append(probs, usage("%s without format = %d is not valid - run bootstrap migrate", toolsShown, Format))
	}
	if len(probs) > 0 {
		return nil, nil, source.Problems(probs)
	}
	err = source.Problems(append(source.Messages(schema.CheckRepo(repo, repoShown)), source.Messages(schema.CheckToolsShape(tools, toolsShown))...))
	if err != nil {
		return nil, nil, err
	}
	return repo, tools, nil
}

// ReadRepo reads the values folder <dir> of a repo (see ReadFolder) and
// checks the shape of the `[tools]` and `[packs]` tables of tools.toml, as
// `_rs_values_sel` does. <shown> is the folder as a message names it. The
// error is the first problem, with code 2. The `env` names are not checked
// here: they need the environments of the repo. <main> is the main
// environment of the catalog, for the examples of a message; empty: no
// example of env (D8).
func ReadRepo(dir, shown, main string) (*Repo, error) {
	return readRepo(ReadFolder, dir, shown, main)
}

// ReadRepoSteps is ReadRepo between two steps of a plan: it does not examine
// the projects of the tools (readSteps). The caller examines the end state.
func ReadRepoSteps(dir, shown, main string) (*Repo, error) {
	return readRepo(readSteps, dir, shown, main)
}

func readRepo(read func(dir, shown string) (repo, tools *source.Obj, err error), dir, shown, main string) (*Repo, error) {
	example := ""
	if main != "" {
		example = " env = [\"" + main + "\"]"
	}
	repo, tools, err := read(dir, shown)
	if err != nil {
		return nil, err
	}
	return repoOf(dir, shown, main, example, repo, tools)
}

// ReadRepoSelection reads the selection of the values folder <dir> at any
// format from 3: the [tools.*] and [packs.*] tables of tools.toml, its
// [overrides.tools.*] tables and the keys of repo.toml, without the schema
// and the shape rules of the newest format (D31). It reads no install
// table.
func ReadRepoSelection(dir, shown string) (*Repo, error) {
	var raws [2]*source.Obj
	for i, name := range []string{RepoName, ToolsName} {
		raw, err := source.ReadTOML(dir + "/" + name)
		if err != nil {
			return nil, usage("cannot read %s/%s", shown, name)
		}
		raws[i] = raw
	}
	return repoOf(dir, shown, "", "", raws[0], raws[1])
}

// repoOf gives the values of the files <repo> and <tools> of the values
// folder <dir>, and the first problem of their [tools] and [packs] tables.
func repoOf(dir, shown, main, example string, repo, tools *source.Obj) (*Repo, error) {
	shown += "/" + ToolsName
	v := &Repo{Path: dir, Raw: Combine(repo, tools), User: source.NewObj()}
	raw := tools
	for _, kind := range []string{"tools", "packs"} {
		if !raw.Has(kind) {
			continue
		}
		table, ok := raw.Get(kind).(*source.Obj)
		if !ok {
			name := "security"
			if kind == "tools" {
				name = "node"
			}
			return nil, usage("%s in %s is a list, the old format - write one table for each entry, for example [%s.%s]%s; the pack base is always added", kind, shown, kind, name, example)
		}
		for _, name := range table.Keys() {
			e, ok := table.Get(name).(*source.Obj)
			if !ok {
				return nil, usage("[%s.%s] in %s: must be a table", kind, name, shown)
			}
			if kind == "packs" {
				for _, ek := range e.Keys() {
					if ek != "env" {
						return nil, usage("[%s.%s] in %s: '%s' is not a key of a pack entry; the only key of a pack entry is env, a list", kind, name, shown, ek)
					}
				}
			}
			it := Item{Kind: kind, Name: name, Envs: "-"}
			if e.Has("env") {
				l, ok := e.Get("env").([]any)
				if !ok {
					if main == "" {
						return nil, usage("[%s.%s] in %s: env must be a list", kind, name, shown)
					}
					return nil, usage("[%s.%s] in %s: env must be a list, for example%s", kind, name, shown, example)
				}
				it.Env = make([]string, len(l))
				for i, x := range l {
					it.Env[i] = stringOf(x)
				}
				it.Envs = strings.Join(it.Env, ",")
			}
			v.Sel = append(v.Sel, it)
			if kind == "tools" {
				u := e.Clone()
				omit(u, EngineKeys...)
				v.User.Set(name, u)
			}
		}
	}
	if o, ok := tools.Get("overrides").(*source.Obj); ok {
		v.Over, _ = o.Get("tools").(*source.Obj)
	}
	return v, nil
}

// Combine gives the keys of the repo.toml <repo>, then the [tools.*],
// [install], [install_env] and [overrides.*] tables of the tools.toml
// <tools>, without [overrides.tools.*].
func Combine(repo, tools *source.Obj) *source.Obj {
	out := repo.Clone()
	for _, k := range []string{"tools", "install", "install_env"} {
		if tools.Has(k) {
			out.Set(k, tools.Get(k))
		}
	}
	if o, ok := tools.Get("overrides").(*source.Obj); ok {
		rest := source.NewObj()
		for _, k := range o.Keys() {
			if k != "tools" {
				rest.Set(k, o.Get(k))
			}
		}
		if rest.Len() > 0 {
			out.Set("overrides", rest)
		}
	} else if tools.Has("overrides") {
		out.Set("overrides", tools.Get("overrides"))
	}
	out.Sort()
	return out
}

// SubmoduleMember tells if the repo with the values <raw> (the keys of
// repo.toml) leaves out its root_only tools: its [home] has type submodule.
// A sibling member is its own root, so it keeps them. A repo without
// [home].type gives <git>, the git test of a submodule (D57, D79).
func SubmoduleMember(raw *source.Obj, git func() bool) bool {
	if raw == nil {
		return git()
	}
	if h, ok := raw.Get("home").(*source.Obj); ok {
		if t, ok := h.Get("type").(string); ok {
			return t == "submodule"
		}
	}
	return git()
}

// omit removes the keys <keys> from <o>.
func omit(o *source.Obj, keys ...string) {
	drop := map[string]bool{}
	for _, k := range keys {
		if o.Has(k) {
			drop[k] = true
		}
	}
	if len(drop) == 0 {
		return
	}
	c := source.NewObj()
	for _, k := range o.Keys() {
		if !drop[k] {
			c.Set(k, o.Get(k))
		}
	}
	*o = *c
}

func stringOf(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return strings.TrimSpace(source.JSON(v))
}

// Macos is the values file of the Mac, `macos.toml`.
type Macos struct {
	// Exists is false when the file is not there: the selection is empty.
	Exists bool
	Path   string
	// Sel holds the `[packs.*]` entries and then the `[tools.*]` entries, each
	// group in name order. Every Envs is "-".
	Sel []Item
	// User holds the `[tools.<name>]` tables.
	User *source.Obj
	// ConfigRepo is the key `config_repo`: the clone that holds the synced
	// files, as the file has it (a ~ at the start is not expanded). Empty: no
	// config repo.
	ConfigRepo string
}

const macosKeys = "config_repo, bootstrap_commit, format, [tools.<name>], [install.\"<key>\"], [migrations], [overrides.install.\"<key>\"], [overrides.mise.<path>] and [mise.*]"

// BackupMessage is the problem of the key backup in the Mac values file
// <shown>.
func BackupMessage(shown string) string {
	return "backup in " + shown + " has the new name config_repo - rename the key"
}

// ReadMacos reads the Mac values file <path> if it exists, as `_ss_read_values`
// does. <shown> is the path as a message names it. The error holds each message
// of bash in order; its code is 3 when a name is not in bootstrap, else 2.
func ReadMacos(path, shown string) (*Macos, error) {
	v := &Macos{Path: path, User: source.NewObj()}
	st, err := os.Stat(path)
	if err != nil {
		return v, nil
	}
	if !st.Mode().IsRegular() {
		return v, usage("%s is not a file", shown)
	}
	raw, err := source.ReadTOML(path)
	if err != nil {
		return v, usage("cannot read %s", shown)
	}
	v.Exists = true
	var probs []*fail.Error
	bad := func(format string, args ...any) { probs = append(probs, usage(format, args...)) }
	named := func(kind, name string) {
		if !source.NameOK(name) {
			probs = append(probs, fail.New(fail.Missing, "%s is not a bootstrap %s (named in %s)", name, kind, shown))
			return
		}
		v.Sel = append(v.Sel, Item{Kind: kind + "s", Name: name, Envs: "-"})
	}
	typeBad := func(name string) {
		switch name {
		case "packs":
			bad("packs in %s must be [packs.<name>] tables - the top-level keys are %s", shown, macosKeys)
		case "bootstrap_commit", "config_repo":
			bad("%s in %s must be a string", name, shown)
		default:
			bad("%s in %s must be a table - the top-level keys are %s", name, shown, macosKeys)
		}
	}
	for _, k := range raw.Keys() {
		x := raw.Get(k)
		switch k {
		case "bootstrap_commit":
			if _, ok := x.(string); !ok {
				typeBad(k)
			}
		case "backup":
			// The name of config_repo before format 4.
			bad("%s", BackupMessage(shown))
		case "config_repo":
			if s, ok := x.(string); !ok || s == "" {
				typeBad(k)
			} else {
				v.ConfigRepo = s
			}
		case "format":
			// FormatOf and FormatStop of the package migrate examine its value.
		case "tools":
			t, ok := x.(*source.Obj)
			if !ok {
				bad("tools = [...] is the old format - write a [tools.<name>] table for each tool")
				break
			}
			for _, n := range t.Keys() {
				e, ok := t.Get(n).(*source.Obj)
				if !ok {
					bad("[tools.%s] in %s must be a table", n, shown)
					continue
				}
				named("tool", n)
				if e.Has("env") {
					bad("[tools.%s] env is for repo tools only - the Mac side has no environments", n)
				}
			}
		case "packs":
			t, ok := x.(*source.Obj)
			if !ok {
				typeBad(k)
				break
			}
			for _, n := range t.Keys() {
				e, ok := t.Get(n).(*source.Obj)
				if !ok {
					bad("[packs.%s] in %s must be an empty table", n, shown)
					continue
				}
				named("pack", n)
				for _, ek := range e.Keys() {
					bad("[packs.%s] in %s has the key '%s' - a pack entry is an empty table", n, shown, ek)
				}
			}
		case "overrides":
			t, ok := x.(*source.Obj)
			if !ok {
				typeBad(k)
				break
			}
			for _, ok := range t.Keys() {
				switch ok {
				case "mise", "install":
				case "mise_env":
					bad("[overrides.mise_env] in %s: the Mac side has no environments - use [overrides.mise.<path>]", shown)
				case "install_env":
					bad("[overrides.install_env] in %s: the Mac side has no environments - use [overrides.install.\"<key>\"]", shown)
				default:
					bad("[overrides.%s] in %s is not valid - write [tools.<name>] for template values, [overrides.install.\"<key>\"] for an install entry and [overrides.mise.<path>] for mise config", ok, shown)
				}
			}
		case "mise":
			m, ok := x.(*source.Obj)
			if !ok {
				typeBad(k)
				break
			}
			if m.Has("tools") {
				bad("[mise.tools] in %s is the old table - write each mise tool as [install.\"<key>\"] with via = \"mise\"", shown)
			}
			if b, ok := m.Get("bootstrap").(*source.Obj); ok {
				if b.Has("packages") {
					bad("[mise.bootstrap.packages] in %s is the old table - write each package as [install.\"<key>\"] with its via", shown)
				}
				if b.Has("brew") {
					bad("[mise.bootstrap.brew] in %s is the old table - the key of an [install.\"<key>\"] entry names its tap", shown)
				}
			}
		case "install":
			for _, text := range schema.OwnInstallMessages(x, "", shown) {
				bad("%s", text)
			}
		case "install_env":
			bad("[install_env] in %s: the Mac side has no environments - write [install.\"<key>\"]", shown)
		case "migrations":
			for _, text := range schema.MigrationsMessages(x, shown) {
				bad("%s", text)
			}
		default:
			bad("%s is not a key of %s - the top-level keys are %s", k, shown, macosKeys)
		}
	}
	if len(probs) > 0 {
		return v, source.Problems(probs)
	}
	if t, ok := raw.Get("tools").(*source.Obj); ok {
		v.User = t
	}
	return v, nil
}

// ConfigRepoOf gives the key config_repo of the Mac values file <raw> at any
// format, else the key backup, its name before format 4.
func ConfigRepoOf(raw *source.Obj) string {
	if s, _ := raw.Get("config_repo").(string); s != "" {
		return s
	}
	s, _ := raw.Get("backup").(string)
	return s
}

// ReadMacosSelection reads the selection of the Mac values file <path> at
// any format from 2: its [tools.*] and [packs.*] tables and the key
// config_repo (ConfigRepoOf), without the rules of the newest format (D31). It
// reads no install table.
// A missing file has an empty selection.
func ReadMacosSelection(path, shown string) (*Macos, error) {
	v := &Macos{Path: path, User: source.NewObj()}
	if _, err := os.Stat(path); err != nil {
		return v, nil
	}
	raw, err := source.ReadTOML(path)
	if err != nil {
		return v, usage("cannot read %s", shown)
	}
	v.Exists = true
	v.ConfigRepo = ConfigRepoOf(raw)
	for _, kind := range []string{"packs", "tools"} {
		t, ok := raw.Get(kind).(*source.Obj)
		if !ok {
			continue
		}
		for _, n := range t.Keys() {
			if !source.NameOK(n) {
				return v, fail.New(fail.Missing, "%s is not a bootstrap %s (named in %s)", n, strings.TrimSuffix(kind, "s"), shown)
			}
			v.Sel = append(v.Sel, Item{Kind: kind, Name: n, Envs: "-"})
		}
		if kind == "tools" {
			v.User = t
		}
	}
	return v, nil
}

// Names gives the names of <items> of <kind>, in the order of the items.
func Names(items []Item, kind string) []string {
	var out []string
	for _, it := range items {
		if it.Kind == kind {
			out = append(out, it.Name)
		}
	}
	return out
}

// OverridesPath gives the overrides file of the Mac values file <path>: the
// same folder and name, with `.overrides.toml` in place of `.toml`, for
// example `macos.overrides.toml`. A repo has its overrides in tools.toml.
func OverridesPath(path string) string {
	return strings.TrimSuffix(path, ".toml") + ".overrides.toml"
}

// ReadOverrides reads the overrides file <path>, when it exists, and gives
// its `[tools.<name>]` tables. It wins over all the other values. Its only
// key is `tools`. <shown> is the path as a message names it.
func ReadOverrides(path, shown string) (*source.Obj, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, nil
	}
	raw, err := source.ReadTOML(path)
	if err != nil {
		return nil, usage("cannot read %s", shown)
	}
	for _, k := range raw.Keys() {
		if k != "tools" {
			return nil, usage("%s is not a key of %s - its only key is [tools.<name>]", k, shown)
		}
	}
	t, ok := raw.Get("tools").(*source.Obj)
	if !ok {
		if raw.Has("tools") {
			return nil, usage("tools in %s must be [tools.<name>] tables", shown)
		}
		return nil, nil
	}
	for _, n := range t.Keys() {
		if _, ok := t.Get(n).(*source.Obj); !ok {
			return nil, usage("[tools.%s] in %s must be a table", n, shown)
		}
	}
	return t, nil
}
