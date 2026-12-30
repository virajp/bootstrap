package source

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// NameOK tells if <name> can be a tool or pack name: one word, not a path.
func NameOK(name string) bool {
	return name != "" && !strings.Contains(name, "/") && !strings.HasPrefix(name, ".") &&
		strings.IndexFunc(name, func(r rune) bool {
			return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f'
		}) < 0
}

// Index is the checked set of the tools.toml files of the clone: every tool,
// selected or not.
type Index struct {
	Source    Source
	Names     []string // The tools with a tools.toml, sorted.
	Manifests map[string]*Manifest
	// InstallOwner maps each literal entry of [install] and of
	// [install_env.<env>], by InstallID, to the tool that defines it (D33).
	InstallOwner map[string]string
	// LSPOwner maps an [lsp.<server>] name to the tool that defines it (repo
	// side).
	LSPOwner map[string]string
	// StageInit is the set of the tools with `stage = "init"` (Mac side).
	StageInit map[string]bool
	// Categories is the categories file of the side.
	Categories *Categories
	// PortOwner maps each task port of `ports` to the tool that declares it
	// (repo side).
	PortOwner map[string]string
	// TasksRootOwner is the tool that declares `tasks_root`, or empty.
	TasksRootOwner string
	// CandidatesOwner is the tool that declares `core_branch_candidates`, or
	// empty (repo side).
	CandidatesOwner string
	// PartPatternOwner is the tool that declares `part_pattern`, or empty
	// (repo side).
	PartPatternOwner string
	// HintOwner maps each key of [hints] to the tool that declares it.
	HintOwner map[string]string
	// Dispatch maps each group of `dispatches` to the task entries that name
	// it (repo side).
	Dispatch map[string][]Dispatcher
	// EnvNamesOwner and MainEnvOwner are the tools that declare env_names
	// and main_env, or empty (repo side).
	EnvNamesOwner, MainEnvOwner string
	// RunnerOwner maps each key of [runner] to the tool that declares it.
	RunnerOwner map[string]string

	tasksRoot  string
	candidates []string
	installers []Installer
	envNames   []string
	mainEnv    string
	runner     Runner
	partRe     *regexp.Regexp
	hints      map[string]string
}

// Has tells if the index has the tool <name>.
func (x *Index) Has(name string) bool { _, ok := x.Manifests[name]; return ok }

// Open reads and checks the tools.toml files of the clone for the side of the
// source. It is `_rs_mise_index` on the repo side and `_ss_manifests` on the
// Mac side. The error carries each message, in the order of bash, and the
// highest code. The index is complete also after an error, as far as it was
// read.
func (s Source) Open() (*Index, error) {
	if s.Side == Macos {
		return s.openMacos()
	}
	return s.openRepo()
}

func lessThan(a, b string) bool { return a < b }

// firstFrom gives the first name that is not less than <limit>.
func firstFrom(names []string, limit string) string {
	for _, n := range names {
		if !lessThan(n, limit) {
			return n
		}
	}
	return ""
}

func (s Source) openRepo() (*Index, error) {
	x := &Index{Source: s, Manifests: map[string]*Manifest{}, InstallOwner: map[string]string{}, LSPOwner: map[string]string{}}
	shown := s.ToolsShown()
	folders, err := s.ToolFolders()
	if err != nil {
		return x, fail.New(fail.Usage, "cannot list the tool folders of the clone")
	}
	for _, f := range folders {
		if _, err := os.Stat(filepath.Join(s.ToolDir(f), "tools.toml")); err == nil {
			x.Names = append(x.Names, f)
		}
	}
	var loadErr error
	for _, tool := range x.Names {
		m, err := s.LoadManifest(tool)
		if err != nil {
			loadErr = err
			break
		}
		x.Manifests[tool] = m
	}
	if loadErr != nil {
		// Bash reads each file alone, to name the first one that fails. The
		// loop above stops at that file.
		return x, loadErr
	}
	owners := x.runnerOwners()
	// No own_folder: no sort check (D7).
	if own, ok := x.OwnFolder(); ok {
		if late := firstFrom(folders, own); late != "" {
			return x, x.lateProblems(shown, late, own, owners)
		}
	}
	cats, probs := s.ReadCategories()
	x.Categories = cats
	probs = append(probs, x.taskKeyOwners()...)
	probs = append(probs, owners...)
	// Each default_envs needs main_env only when one tool declares
	// env_names and main_env (D7): a catalog without them has no envs, and
	// a value that is not valid leaves no main env, so the check waits for
	// the problems of that tool.
	names, main, checkMain := x.PairedEnvs()
	for _, tool := range x.Names {
		m := x.Manifests[tool]
		if checkMain && !oneOf(main, m.DefaultEnvs) {
			probs = append(probs, fail.New(fail.Usage, "default_envs of %s/%s/tools.toml has no %s - each tool must be in %s, for example default_envs = [\"%s\"]", shown, tool, main, main, strings.Join(names, "\", \"")))
			return x, Problems(probs)
		}
		if dup := x.installOwners(tool); dup != nil {
			probs = append(probs, dup...)
			return x, Problems(probs)
		}
		for _, srv := range m.LSP {
			if other, dup := x.LSPOwner[srv.Name]; dup {
				probs = append(probs, fail.New(fail.Usage, "language server '%s' is defined in %s/%s and in %s/%s - keep one", srv.Name, shown, other, shown, tool))
				continue
			}
			x.LSPOwner[srv.Name] = tool
		}
		probs = append(probs, x.repoRules(tool, m)...)
		probs = append(probs, x.contribItemsRules(tool)...)
		probs = append(probs, x.catalogRules(tool)...)
		probs = append(probs, x.categoryRule(tool)...)
		probs = append(probs, m.probs...)
		probs = append(probs, x.parentRule(tool)...)
	}
	probs = append(probs, x.viaRules()...)
	return x, Problems(probs)
}

// lateFolder is the error of a tool folder <late> that sorts after the own
// folder <own> of the side, or has its name.
func lateFolder(shown, late, own string) *fail.Error {
	return fail.New(fail.Usage, "tool folder %s/%s sorts after %s or is named %s - rename it, because conf.d/%s/ must load last", shown, late, own, own, own)
}

// lateProblems gives the problems of a tool folder <late> that sorts after
// <own>: the own_folder problems of each tool, the owners, then the late
// folder. A second owner of own_folder makes <own> uncertain: the late
// folder is then not named.
func (x *Index) lateProblems(shown, late, own string, owners []*fail.Error) error {
	var probs []*fail.Error
	for _, tool := range x.Names {
		m := x.Manifests[tool]
		if m == nil {
			continue
		}
		for _, text := range m.keyBad {
			if strings.HasPrefix(text, "[runner] own_folder ") {
				probs = append(probs, fail.New(fail.Usage, "%s: %s", x.Source.ManifestShown(tool), text))
			}
		}
	}
	probs = append(probs, owners...)
	if x.ownFolderTwice() {
		return Problems(probs)
	}
	if len(probs) > 0 {
		return Problems(append(probs, lateFolder(shown, late, own)))
	}
	return lateFolder(shown, late, own)
}

// ownFolderTwice tells whether two tools of the index declare [runner]
// own_folder.
func (x *Index) ownFolderTwice() bool {
	n := 0
	for _, tool := range x.Names {
		if m := x.Manifests[tool]; m != nil && m.Runner.Declared["own_folder"] {
			n++
		}
	}
	return n > 1
}

// runnerOwners collects env_names, main_env and the keys of [runner] of the
// tools of the index, each with the tool that declares it. A second owner of
// one of them is an error that names both tools. env_names and main_env
// come together, in one tool.
func (x *Index) runnerOwners() []*fail.Error {
	shown := x.Source.ToolsShown()
	var out []*fail.Error
	x.RunnerOwner = map[string]string{}
	x.runner = Runner{Declared: map[string]bool{}}
	dup := func(what, first, second string) {
		out = append(out, fail.New(fail.Usage, "%s is declared in %s/%s and in %s/%s - keep one", what, shown, first, shown, second))
	}
	var namesAt, mainAt string // The first tools that have the keys, valid or not.
	for _, tool := range x.Names {
		m := x.Manifests[tool]
		if m == nil {
			continue
		}
		if x.Source.Side == Repo && namesAt == "" && m.Raw.Has("env_names") {
			namesAt = tool
		}
		if x.Source.Side == Repo && mainAt == "" && m.Raw.Has("main_env") {
			mainAt = tool
		}
		if m.EnvNames != nil {
			if x.EnvNamesOwner != "" {
				dup("env_names", x.EnvNamesOwner, tool)
			} else {
				x.EnvNamesOwner, x.envNames = tool, m.EnvNames
			}
		}
		if m.MainEnv != "" {
			if x.MainEnvOwner != "" {
				dup("main_env", x.MainEnvOwner, tool)
			} else {
				x.MainEnvOwner, x.mainEnv = tool, m.MainEnv
			}
		}
		for _, k := range RunnerKeys[x.Source.Side] {
			if !m.Runner.Declared[k] {
				continue
			}
			if other, taken := x.RunnerOwner[k]; taken {
				dup("[runner] "+k, other, tool)
				continue
			}
			x.RunnerOwner[k] = tool
			x.runner.Declared[k] = true
			switch k {
			case "exec":
				x.runner.Exec = m.Runner.Exec
			case "tasks":
				x.runner.Tasks = m.Runner.Tasks
			case "bootstrap":
				x.runner.Bootstrap = m.Runner.Bootstrap
			case "path":
				x.runner.Path = m.Runner.Path
			case "install_hint":
				x.runner.InstallHint = m.Runner.InstallHint
			case "own_folder":
				x.runner.OwnFolder = m.Runner.OwnFolder
			case "own_install_folder":
				x.runner.OwnInstallFolder = m.Runner.OwnInstallFolder
			}
		}
	}
	switch {
	case namesAt != "" && mainAt != "" && namesAt != mainAt:
		out = append(out, fail.New(fail.Usage, "env_names and main_env must be in the same tool: %s/%s declares env_names, %s/%s declares main_env", shown, namesAt, shown, mainAt))
	case namesAt != "" && mainAt == "":
		out = append(out, fail.New(fail.Usage, "%s: env_names needs main_env in the same tool - declare both", x.Source.ManifestShown(namesAt)))
	case namesAt == "" && mainAt != "":
		out = append(out, fail.New(fail.Usage, "%s: main_env needs env_names in the same tool - declare both", x.Source.ManifestShown(mainAt)))
	}
	return out
}

// repoRules is `_rs_manifest_rules`: the old keys, the `[files]` tables,
// `requires_found` of a mise entry, `workspace_reader` and the source of each
// [lsp] server of one tool.
func (x *Index) repoRules(tool string, m *Manifest) []*fail.Error {
	at := x.Source.ManifestShown(tool)
	var out []*fail.Error
	add := func(format string, args ...any) { out = append(out, fail.New(fail.Usage, format, args...)) }
	seen := map[string]bool{}
	for _, l := range m.lines {
		switch l.field {
		case "bad":
			add("%s: %s", at, l.a)
		case "old":
			if seen[l.a] {
				continue
			}
			seen[l.a] = true
			switch l.a {
			case "seed":
				add("%s: seed is not supported; use [files.\"<target>\"] with mode = \"seed\"", at)
			case "seed_requires":
				add("%s: [seed_requires] is not supported; use requires in [files.\"<target>\"]", at)
			case "extensions":
				add("%s: extensions is the old key - write extensions = [...] in [contributes.vscode]", at)
			case "precommit":
				add("%s: [[precommit]] is the old form - write [[contributes.pre-commit.repos]] with an id", at)
			}
		}
	}
	for _, text := range m.keyBad {
		add("%s: %s", at, text)
	}
	if _, text := readerEntry(m.Raw); text != "" {
		add("%s: %s", at, text)
	}
	for _, srv := range m.LSP {
		if srv.Source != "host" && !m.PinsMise(srv.Source) {
			add("%s: source '%s' of [lsp.%s] is not a mise tool of this tool - name the key of its [install] or [install_env.<env>] entry with via = \"mise\", or write \"host\"", at, srv.Source, srv.Name)
		}
	}
	return out
}

// badRelPath is the case `” | /* | .. | ../* | */../* | */..` of bash. It
// also refuses a path whose first segment is @config-repo (or @backup, its old
// name): that segment starts the manifest row of a target in the config repo.
func badRelPath(p string) bool {
	return p == "" || strings.HasPrefix(p, "/") || p == ".." || strings.HasPrefix(p, "../") ||
		strings.Contains(p, "/../") || strings.HasSuffix(p, "/..") ||
		p == ConfigRepoRow || strings.HasPrefix(p, ConfigRepoRow+"/") ||
		p == OldConfigRepoRow || strings.HasPrefix(p, OldConfigRepoRow+"/")
}

// ConfigRepoRow is the first segment of the manifest row of a target in the
// config repo: @config-repo/<target>.
const ConfigRepoRow = "@config-repo"

// OldConfigRepoRow is the old name of ConfigRepoRow: a manifest can still
// have it.
const OldConfigRepoRow = "@backup"

// badConfigRepoPath tells if the target <p> of a root = "config-repo" entry is
// not permitted: its first segment is dotfiles (the links of the $HOME targets),
// or a segment is .git (the git folder of the clone). The check ignores case.
// The caller first makes sure that <p> is a clean path (path.Clean), so
// that an empty or . segment cannot hide the first segment.
func badConfigRepoPath(p string) bool {
	segs := strings.Split(p, "/")
	if strings.EqualFold(segs[0], "dotfiles") {
		return true
	}
	for _, seg := range segs {
		if strings.EqualFold(seg, ".git") {
			return true
		}
	}
	return false
}

func (s Source) openMacos() (*Index, error) {
	x := &Index{Source: s, Manifests: map[string]*Manifest{}, StageInit: map[string]bool{}, InstallOwner: map[string]string{}}
	shown := s.ToolsShown()
	folders, err := s.ToolFolders()
	if err != nil {
		folders = nil
	}
	for _, name := range folders {
		if !NameOK(name) {
			return x, fail.New(fail.Usage, "%s/%s: a tool folder name has no whitespace and does not start with a dot", shown, name)
		}
		if !s.HasManifest(name) {
			return x, fail.New(fail.Usage, "%s/%s has no tools.toml - each tool folder needs its manifest", shown, name)
		}
	}
	x.Names = folders
	if len(x.Names) == 0 {
		return x, fail.New(fail.Usage, "the clone has no tool in %s", shown)
	}
	for _, name := range x.Names {
		m, err := s.LoadManifest(name)
		if err != nil {
			return x, err
		}
		x.Manifests[name] = m
	}
	owners := x.runnerOwners()
	// No own_folder: no sort check (D7).
	if own, ok := x.OwnFolder(); ok {
		if late := firstFrom(x.Names, own); late != "" {
			return x, x.lateProblems(shown, late, own, owners)
		}
	}
	cats, probs := s.ReadCategories()
	x.Categories = cats
	probs = append(probs, x.taskKeyOwners()...)
	probs = append(probs, owners...)
	probs = append(probs, x.installerOwners()...)
	for _, name := range x.Names {
		probs = append(probs, x.installOwners(name)...)
		probs = append(probs, x.macosRules(name)...)
		probs = append(probs, x.catalogRules(name)...)
		probs = append(probs, x.categoryRule(name)...)
		probs = append(probs, x.Manifests[name].probs...)
		probs = append(probs, x.parentRule(name)...)
	}
	probs = append(probs, x.viaRules()...)
	return x, Problems(probs)
}

// macosRules is the template and the loop of `_ss_manifests` for one tool.
func (x *Index) macosRules(tool string) []*fail.Error {
	m := x.Manifests[tool]
	at := x.Source.ManifestShown(tool)
	var out []*fail.Error
	add := func(format string, args ...any) { out = append(out, fail.New(fail.Usage, format, args...)) }
	bad := func(format string, args ...any) { add("%s: %s", at, fmt.Sprintf(format, args...)) }
	for _, k := range m.Raw.Keys() {
		v := m.Raw.Get(k)
		switch k {
		case "depends":
			l, ok := v.([]any)
			if !ok {
				bad("depends must be a list of tool names")
				break
			}
			for _, e := range l {
				if _, ok := e.(string); !ok {
					bad("depends must be a list of tool names")
				}
			}
		case "stage":
			s, ok := v.(string)
			switch {
			case !ok:
				bad("stage must be a string - the only stage is \"init\"")
			case s == "init":
				x.StageInit[tool] = true
			case s == "shell":
				bad("stage = \"shell\" is the old name - write stage = \"init\"")
			default:
				bad("stage = \"%s\" - the only stage is \"init\"", s)
			}
		case "description":
			if _, ok := v.(string); !ok {
				bad("description must be a string")
			}
		case "summary", "category", "selectable":
			// See catalogRules.
		case "runtime":
			l, ok := v.([]any)
			if !ok {
				bad("runtime must be a list of paths relative to $HOME")
				break
			}
			for _, e := range l {
				if p, ok := e.(string); !ok || !RuntimePathOK(p) {
					bad("runtime has %s - each entry is a path relative to $HOME, with no ~, no .. and no / at the start or the end", JSON(e))
				}
			}
		case "defaults":
			if _, ok := v.(*Obj); !ok {
				bad("[defaults] must be a table")
			}
		case "mise":
			if _, ok := v.(*Obj); !ok {
				bad("[mise] must be a table")
			}
		case "install", "installers", "version":
			// See installKeys and versionKey.
		case "choices":
			for _, text := range append(ChoicesMessages(v), DefaultsMessages(m.Raw)...) {
				bad("%s", text)
			}
		case "questions":
			qs, ok := v.(*Obj)
			if !ok {
				bad("[questions] must be a table of [questions.<key>] tables")
				break
			}
			for _, q := range qs.Keys() {
				e, ok := qs.Get(q).(*Obj)
				if !ok {
					bad("[questions.%s] must be a table", q)
					continue
				}
				for _, qk := range e.Keys() {
					if !QuestionKey(qk) {
						bad("[questions.%s] %s is not a key of a question - the keys are %s", q, qk, QuestionKeys)
					}
				}
				for _, text := range QuestionTypes(q, e) {
					bad("%s", text)
				}
				if !e.Has("question") {
					bad("[questions.%s] needs a question string", q)
				} else if _, ok := e.Get("question").(string); !ok {
					bad("[questions.%s] question must be a string", q)
				}
				if e.Has("detect") {
					if _, ok := e.Get("detect").(string); !ok {
						bad("[questions.%s] detect must be a string (a shell command)", q)
					}
				}
			}
		case "contributes":
			cs, ok := v.(*Obj)
			if !ok {
				bad("[contributes] must be a table of [contributes.<tool>] tables")
				break
			}
			for _, o := range cs.Keys() {
				if _, ok := cs.Get(o).(*Obj); !ok {
					bad("[contributes.%s] must be a table", o)
				}
			}
		case "files", "tasks":
			// The entries: see entries.
		case "parent":
			// See parentRule.
		case "extensions", "precommit":
			bad("%s is the old key - the values go in [contributes.vscode] and [[contributes.pre-commit.repos]]", k)
		case "seed":
			bad("seed is the old key - write a [files.\"<target>\"] table with mode = \"seed\" for each seed")
		case "seed_requires":
			bad("[seed_requires] is the old table - write requires = [...] in the [files.\"<target>\"] table of the seed")
		case "tasks_root", "hints":
			// See taskKeys.
		case "runner":
			// See runnerKeys.
		case "kinds", "install_env":
			// See installKeys.
		case "default_envs", "root_only", "mise_env", "formatter", "hosts", "ports", "part_pattern", "env_names", "main_env", "core_branch_candidates", ReaderKey:
			bad("%s is for repo tools only", k)
		default:
			bad("%s is not a key of tools.toml - the keys are description, summary, category, selectable, stage, depends, parent, runtime, tasks_root, version, [defaults], [choices], [questions], [contributes], [files], [tasks], [install], [installers], [mise], [runner] and [hints]", k)
		}
	}
	for _, text := range m.keyBad {
		bad("%s", text)
	}
	return out
}

// installerOwners collects the [installers] tables of the tools of the
// index, in the order of the tools, then of each file. A via that two tools
// declare is an error that names both tools.
func (x *Index) installerOwners() []*fail.Error {
	var out []*fail.Error
	owner := map[string]string{}
	x.installers = nil
	for _, tool := range x.Names {
		m := x.Manifests[tool]
		if m == nil {
			continue
		}
		for _, k := range m.Installers {
			if other, has := owner[k.Via]; has {
				shown := x.Source.ToolsShown()
				out = append(out, fail.New(fail.Usage, "[installers.%s] is declared in %s/%s and in %s/%s - keep one", k.Via, shown, other, shown, tool))
				continue
			}
			owner[k.Via] = tool
			x.installers = append(x.installers, k)
		}
	}
	return out
}

// Installers gives the [installers] tables of the tools of the side (Mac
// side), in the order of the tools, then of each file. The frame installer
// MiseInstaller is not in the list.
func (x *Index) Installers() []Installer {
	return x.installers
}

// Installer gives the installer of <via>: MiseInstaller for the frame
// value, else the [installers.<via>] table of a tool of the side.
func (x *Index) Installer(via string) (Installer, bool) {
	if via == MiseVia {
		return MiseInstaller, true
	}
	for _, k := range x.installers {
		if k.Via == via {
			return k, true
		}
	}
	return Installer{}, false
}

// InstallID is the identity of an install entry (D47): its key, its via and,
// for an [install_env.<env>] entry, its env.
func InstallID(env, key, via string) string { return env + "\x00" + key + "\x00" + via }

// installOwners records the literal entries of [install] and
// [install_env.<env>] of <tool> in InstallOwner. An entry that another tool
// has, with the same key and the same via, is an error that names both
// tools (D33).
func (x *Index) installOwners(tool string) []*fail.Error {
	m := x.Manifests[tool]
	if m == nil {
		return nil
	}
	shown := x.Source.ToolsShown()
	var out []*fail.Error
	for _, e := range append(append([]InstallEntry(nil), m.Install...), m.InstallEnv...) {
		if !e.Literal() {
			continue
		}
		id := InstallID(e.Env, e.Key, e.Via)
		other, dup := x.InstallOwner[id]
		switch {
		case dup && e.Env != "":
			out = append(out, fail.New(fail.Usage, "[install_env.%s.%s] with via = %s is defined in %s/%s and in %s/%s - keep one", e.Env, JSON(e.Key), JSON(e.Via), shown, other, shown, tool))
		case dup:
			out = append(out, fail.New(fail.Usage, "[install.%s] with via = %s is defined in %s/%s and in %s/%s - keep one", JSON(e.Key), JSON(e.Via), shown, other, shown, tool))
		default:
			x.InstallOwner[id] = tool
		}
	}
	return out
}

// viaRules is the catalog check of D6: each literal via of an [install]
// entry of a tool, other than the frame value, must be declared by a tool in
// the closure of the depends of the tool (the tool itself included) or by a
// required member of the pack base.
func (x *Index) viaRules() []*fail.Error {
	base := map[string]bool{}
	if packs, err := x.Source.ReadPacks(); err == nil && packs != nil {
		for k, req := range packs.Required {
			if name, ok := strings.CutPrefix(k, BasePack+"/"); ok && req {
				base[name] = true
			}
		}
	}
	declares := func(tool, via string) bool {
		m := x.Manifests[tool]
		if m == nil {
			return false
		}
		for _, k := range m.Installers {
			if k.Via == via {
				return true
			}
		}
		return false
	}
	var out []*fail.Error
	for _, tool := range x.Names {
		m := x.Manifests[tool]
		if m == nil {
			continue
		}
		var closure []string
		seen := map[string]bool{}
		var walk func(string)
		walk = func(t string) {
			if seen[t] {
				return
			}
			seen[t] = true
			closure = append(closure, t)
			if dm := x.Manifests[t]; dm != nil {
				for _, d := range dm.Depends {
					walk(d)
				}
			}
		}
		walk(tool)
		for b := range base {
			walk(b)
		}
		for _, e := range m.Install {
			if e.Via == MiseVia || strings.Contains(e.Via, "<%") {
				continue
			}
			found := false
			for _, t := range closure {
				if declares(t, e.Via) {
					found = true
					break
				}
			}
			if !found {
				out = append(out, fail.New(fail.Usage, "%s: [install.%s] has via = %s, but no tool in its depends or in the required members of the pack %s declares [installers.%s] - add the tool that declares it to depends", x.Source.ManifestShown(tool), JSON(e.Key), JSON(e.Via), BasePack, e.Via))
			}
		}
	}
	return out
}

// parentRule examines `parent`: the name of another tool of the clone.
func (x *Index) parentRule(tool string) []*fail.Error {
	m := x.Manifests[tool]
	v, has := m.Raw.Lookup("parent")
	if !has {
		return nil
	}
	p, ok := v.(string)
	if !ok || p == tool || !x.Has(p) {
		return []*fail.Error{fail.New(fail.Usage, "%s: parent must be the name of another tool of %s", x.Source.ManifestShown(tool), x.Source.ToolsShown())}
	}
	return nil
}

// QuestionKeys names the keys of a `[questions.<key>]` table, as a message
// lists them.
const QuestionKeys = "question, detect, example, group, note and optional"

// QuestionKey tells if <k> is a key of a `[questions.<key>]` table.
func QuestionKey(k string) bool {
	switch k {
	case "question", "detect", "example", "group", "note", "optional":
		return true
	}
	return false
}

// QuestionTypes gives a message for each wrong value of the keys group,
// note and optional of the question <q>, and for a question that has a
// group and optional = true.
func QuestionTypes(q string, e *Obj) []string {
	var out []string
	if e.Has("group") {
		if _, ok := e.Get("group").(string); !ok {
			out = append(out, fmt.Sprintf("[questions.%s] group must be a string", q))
		}
	}
	if e.Has("note") {
		if _, ok := e.Get("note").(string); !ok {
			out = append(out, fmt.Sprintf("[questions.%s] note must be a string", q))
		}
	}
	if e.Has("optional") {
		b, ok := e.Get("optional").(bool)
		if !ok {
			out = append(out, fmt.Sprintf("[questions.%s] optional must be true or false", q))
		} else if b && e.Has("group") {
			out = append(out, fmt.Sprintf("[questions.%s] has a group, so it cannot be optional", q))
		}
	}
	return out
}

// RuntimePathOK tells if <p> is a path of `runtime`: relative to $HOME, not
// empty, with no ~, no . or .. part, and no / at the start or the end.
func RuntimePathOK(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") || strings.HasPrefix(p, "~") {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// Choices gives the [choices] table of the manifest <raw>: the permitted
// values of each value key, by its full dotted key. A key whose entry is not
// a list of strings is left out: ChoicesMessages reports it, and ChoicesFrom
// gives a { from } entry.
func Choices(raw *Obj) map[string][]string {
	out := map[string][]string{}
	if raw == nil {
		return out
	}
	t, ok := raw.Get("choices").(*Obj)
	if !ok {
		return out
	}
	for _, k := range t.Keys() {
		l, ok := t.Get(k).([]any)
		if !ok || len(l) == 0 {
			continue
		}
		var vs []string
		for _, e := range l {
			s, ok := e.(string)
			if !ok {
				vs = nil
				break
			}
			vs = append(vs, s)
		}
		if vs != nil {
			out[k] = vs
		}
	}
	return out
}

// ChoicesFrom gives the { from = "<path>" } entries of the [choices] table of
// the manifest <raw>: the from path of each value key, by its full dotted
// key. An entry that is not a valid { from } table is left out:
// ChoicesMessages reports it.
func ChoicesFrom(raw *Obj) map[string]string {
	out := map[string]string{}
	if raw == nil {
		return out
	}
	t, ok := raw.Get("choices").(*Obj)
	if !ok {
		return out
	}
	for _, k := range t.Keys() {
		if from, ok := fromOf(t.Get(k)); ok && DottedOK(k) {
			out[k] = from
		}
	}
	return out
}

// fromOf gives the from path of the [choices] entry <v> when it is a table
// with only the key from, a dotted path.
func fromOf(v any) (string, bool) {
	o, ok := v.(*Obj)
	if !ok || o.Len() != 1 {
		return "", false
	}
	from, ok := o.Get("from").(string)
	if !ok || !DottedOK(from) {
		return "", false
	}
	return from, true
}

// DottedOK tells if <p> is a dotted path: one or more segments, separated
// by dots, none of them empty.
func DottedOK(p string) bool {
	if p == "" {
		return false
	}
	for _, s := range strings.Split(p, ".") {
		if s == "" {
			return false
		}
	}
	return true
}

// featureRe is the form of the last segment of the key of a { from } choice.
var featureRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// LastSegment gives the last segment of the dotted key <k>.
func LastSegment(k string) string { return k[strings.LastIndex(k, ".")+1:] }

// ChoicesMessages gives a message for each problem of the [choices] value
// <v>: it must be a table, each key a dotted path, and each entry a list of
// distinct strings that is not empty, or a table { from = "<path>" } whose
// key ends in a segment of the form [a-z0-9][a-z0-9-]*.
func ChoicesMessages(v any) []string {
	t, ok := v.(*Obj)
	if !ok {
		return []string{"[choices] must be a table of lists of strings"}
	}
	var out []string
	for _, k := range t.Keys() {
		if !DottedOK(k) {
			out = append(out, fmt.Sprintf("[choices] %s: each segment of a dotted key must not be empty", JSON(k)))
			continue
		}
		if _, isTable := t.Get(k).(*Obj); isTable {
			if _, ok := fromOf(t.Get(k)); !ok {
				out = append(out, fmt.Sprintf("[choices] %s: a table must have only the key from, a dotted path", k))
				continue
			}
			if !featureRe.MatchString(LastSegment(k)) {
				out = append(out, fmt.Sprintf("[choices] %s: the last segment of the key of a { from } choice must match [a-z0-9][a-z0-9-]*", k))
			}
			continue
		}
		l, ok := t.Get(k).([]any)
		if !ok || len(l) == 0 {
			out = append(out, fmt.Sprintf("[choices] %s must be a list of strings that is not empty", k))
			continue
		}
		seen := map[string]bool{}
		for _, e := range l {
			s, ok := e.(string)
			if !ok {
				out = append(out, fmt.Sprintf("[choices] %s has %s - each choice is a string", k, JSON(e)))
				continue
			}
			if seen[s] {
				out = append(out, fmt.Sprintf("[choices] %s has %s two times", k, JSON(s)))
			}
			seen[s] = true
		}
	}
	return out
}

// DefaultsMessages gives a message for each list of [defaults] of the manifest
// <raw> that has an item that is not one of the [choices] of its key.
func DefaultsMessages(raw *Obj) []string {
	defs, ok := raw.Get("defaults").(*Obj)
	if !ok {
		return nil
	}
	choices := Choices(raw)
	keys := make([]string, 0, len(choices))
	for k := range choices {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		l, _ := valueAt(defs, k).([]any)
		if wrong := NotChoices(l, choices[k]); len(wrong) > 0 {
			out = append(out, fmt.Sprintf("[defaults] %s has %s, not one of its choices - the choices are %s", k, strings.Join(wrong, ", "), ChoiceList(choices[k])))
		}
	}
	return out
}

// NotChoices gives each item of <l> that is not one of the strings <choices>,
// as a message shows it.
func NotChoices(l []any, choices []string) []string {
	var out []string
	for _, e := range l {
		if s, ok := e.(string); !ok || !oneOf(s, choices) {
			out = append(out, Show(e))
		}
	}
	return out
}

// ChoiceList gives the choices <vs> as a message lists them: "a", "b" and "c".
func ChoiceList(vs []string) string {
	var q []string
	for _, v := range vs {
		q = append(q, JSON(v))
	}
	return andList(q)
}
