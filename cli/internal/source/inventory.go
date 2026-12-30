package source

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// The folders of a tool folder that hold the sources of its entries.
const (
	FilesDir = "files"
	TasksDir = "tasks"
	// ScriptsDir holds the scripts of a tool, which the sync runs from the
	// clone and never copies.
	ScriptsDir = "scripts"
)

// ScriptNames are the file names of the scripts of a tool. A tool can also
// have a script migrate-<tool> for each tool that it replaces, and a script
// default-<feature> for each { from } choice that can pick it, and a script
// question-<name> that the detect of a question runs.
var ScriptNames = []string{"derive", "check", "after", "detect"}

// MigrationsDir holds the migration steps of a tool: <N>.py, the step to
// version <N>, and remove.py, the step of a removal. The engine runs them
// from the clone and never copies them.
const MigrationsDir = "migrations"

// RemoveScript is the file name of the removal step in MigrationsDir.
const RemoveScript = "remove.py"

// BeforeScript is the name of the before script of a Mac tool: the first
// setup runs it before [runner] bootstrap (D25). The repo side refuses it.
const BeforeScript = "before"

// InventoryScript is the name of the inventory script of a Mac tool: mac
// detect runs it to list the installed package keys. The repo side refuses
// it.
const InventoryScript = "inventory"

// MigratePrefix starts the name of a migrate script: migrate-<old tool>.
const MigratePrefix = "migrate-"

// DefaultPrefix starts the name of a feature script: default-<feature>, where
// <feature> is the last segment of the key of a { from } choice.
const DefaultPrefix = "default-"

// QuestionPrefix starts the name of a question script: question-<name>. The
// sync never runs it; the detect of a question runs it from the folder of its
// tool, which it reads as BOOTSTRAP_TOOL_DIR.
const QuestionPrefix = "question-"

// scriptOK tells if <name> is the name of a script of a tool.
func scriptOK(name string) bool {
	if old, ok := strings.CutPrefix(name, MigratePrefix); ok {
		return NameOK(old)
	}
	if feature, ok := strings.CutPrefix(name, DefaultPrefix); ok {
		return featureRe.MatchString(feature)
	}
	if q, ok := strings.CutPrefix(name, QuestionPrefix); ok {
		return featureRe.MatchString(q)
	}
	return oneOf(name, ScriptNames)
}

// File is one file that a tool ships: one file of an entry, or of a folder
// entry.
type File struct {
	Path   string   // The source, relative to the tool folder: files/<source> or tasks/<source>.
	Target string   // The path in the target.
	Tmpl   bool     // The source is a template: mode template, a seed with render, or merge.
	When   []string // The conditions of `when`, or nil.
	// Perm and DirPerm are the modes of `perm` and `dir_perm`; 0 when unset.
	Perm, DirPerm os.FileMode
	// Each is the value path of `each`, or empty. Vars holds the values of
	// one expanded file: each {name} of Each, and `value`, the table.
	Each string
	Vars map[string]any
	// ConfigRepo: root = "config-repo" of a Mac entry. Target is then relative
	// to the config repo, not to $HOME.
	ConfigRepo bool
}

// Files gives the files that <tool> ships, from the entries of its
// tools.toml, in byte order of the target. A folder entry gives each regular
// file below its folder.
func (x *Index) Files(tool string) []File {
	m := x.Manifests[tool]
	if m == nil {
		return nil
	}
	out := make([]File, 0, len(m.Files))
	for _, fe := range m.Files {
		out = append(out, File{Path: fe.Source, Target: fe.Target, ConfigRepo: fe.ConfigRepo, Tmpl: fe.Tmpl, When: fe.When, Each: fe.Each, Perm: fe.Perm, DirPerm: fe.DirPerm})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Target < out[j].Target })
	return out
}

// AnyTemplate tells if a tool of the index has a template file.
func (x *Index) AnyTemplate() bool {
	for _, m := range x.Manifests {
		for _, fe := range m.Files {
			if fe.Tmpl {
				return true
			}
		}
	}
	return false
}

// regularFiles gives the regular files below <dir>, relative to it, sorted.
// The walk does not follow a link.
func regularFiles(dir string) []string {
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type().IsRegular() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// whenOK tells if <w> is a value path: words joined with dots, with an
// optional ! at the start.
func whenOK(w string) bool {
	w = strings.TrimPrefix(w, "!")
	if w == "" {
		return false
	}
	for _, part := range strings.Split(w, ".") {
		if part == "" || strings.ContainsAny(part, " \t\n!") {
			return false
		}
	}
	return true
}

// whenList reads the list form of `when`: the conditions, and the text of
// each problem. <vars> holds the names of the `each` path of the entry.
func whenList(v any, vars []string, side Side) ([]string, []string) {
	conds, good := checkedList(v)
	if !good {
		return nil, []string{"when must be a non-empty list of conditions"}
	}
	var texts []string
	seen := map[string]bool{}
	for _, c := range conds {
		w := parseCond(c)
		names := EachVars(w.item)
		switch {
		case !whenOK(w.path) || strings.ContainsAny(w.path, "!{}") || w.hasItem && !whenItemRe.MatchString(w.item):
			texts = append(texts, fmt.Sprintf("when: '%s' must be a value path <path> or <path>:<item>, with an optional ! at the start - an item is [a-z0-9][a-z0-9-]* or one {name}", c))
		case seen[c]:
			texts = append(texts, fmt.Sprintf("when has '%s' two times", c))
		case len(names) > 0 && side == Macos:
			texts = append(texts, fmt.Sprintf("when: the {name} of '%s' is for repo tools only", c))
		case len(names) > 0 && !oneOf(names[0], vars):
			texts = append(texts, fmt.Sprintf("when: the {name} of '%s' is not a part of each", c))
		}
		seen[c] = true
	}
	return conds, texts
}

// ParsePerm reads an octal mode string of 3 or 4 digits, for example "700".
func ParsePerm(p string) (os.FileMode, bool) {
	if len(p) < 3 || len(p) > 4 {
		return 0, false
	}
	var m os.FileMode
	for _, c := range p {
		if c < '0' || c > '7' {
			return 0, false
		}
		m = m*8 + os.FileMode(c-'0')
	}
	return m, true
}

// entryKind is the kind of an entry table: [files] or [tasks].
type entryKind struct {
	table  string // "files" or "tasks"
	dir    string // FilesDir or TasksDir
	modes  []string
	keys   []string
	target func(key string) string
}

var filesKind = entryKind{
	table: "files", dir: FilesDir,
	modes:  []string{"copy", "template", "seed", "merge"},
	keys:   []string{"source", "mode", "render", "format", "requires", "requires_found", "when", "perm", "dir_perm"},
	target: func(k string) string { return k },
}

var tasksKind = entryKind{
	table: "tasks", dir: TasksDir,
	modes: []string{"copy", "template"},
	keys:  []string{"source", "mode", "requires", "requires_found", "library", "when", "replaces", "each", "dispatches"},
	// The target relative to the task root; Index.taskKeyOwners moves it
	// below the declared tasks_root.
	target: func(k string) string { return k },
}

// replacesRe is one item of `replaces` of a [tasks] entry.
var replacesRe = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

func oneOf(s string, list []string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func quoted(list []string) string {
	q := make([]string, len(list))
	for i, s := range list {
		q[i] = `"` + s + `"`
	}
	if len(q) == 1 {
		return q[0]
	}
	return strings.Join(q[:len(q)-1], ", ") + " or " + q[len(q)-1]
}

// entries reads the [files] and [tasks] tables of <raw> into typed entries,
// and gives a message for each problem. A folder entry gives one entry for
// each regular file below its folder. <shown> is the tools.toml as a message
// names it, and <dir> the absolute tool folder.
func (s Source) entries(shown, dir string, raw *Obj) ([]FileEntry, []*fail.Error) {
	var out []FileEntry
	var probs []*fail.Error
	add := func(format string, args ...any) {
		probs = append(probs, fail.New(fail.Usage, "%s: %s", shown, fmt.Sprintf(format, args...)))
	}
	// covered holds each source file that an entry ships.
	covered := map[string]bool{}
	for _, kind := range []entryKind{filesKind, tasksKind} {
		v, has := raw.Lookup(kind.table)
		if !has {
			continue
		}
		tbl, ok := v.(*Obj)
		if !ok {
			add("[%s] must be a table of [%s.\"<path>\"] tables", kind.table, kind.table)
			continue
		}
		for _, key := range tbl.Keys() {
			at := fmt.Sprintf("[%s.\"%s\"]", kind.table, key)
			e, ok := tbl.Get(key).(*Obj)
			if !ok {
				add("%s must be a table", at)
				continue
			}
			bad := false
			fail1 := func(format string, args ...any) {
				add("%s %s", at, fmt.Sprintf(format, args...))
				bad = true
			}
			if badRelPath(key) || strings.HasSuffix(key, "/") {
				fail1("must be a path relative to the target root, with no .. part")
			}
			keys := kind.keys
			if s.Side == Macos && kind.table == "files" {
				keys = append(append([]string(nil), keys...), "root")
			}
			for _, k := range e.Keys() {
				if !oneOf(k, keys) {
					fail1("%s is not a key of a %s entry - the keys are %s", k, kind.table, strings.Join(keys, ", "))
				}
			}
			if s.Side == Macos && e.Has("requires_found") {
				fail1("requires_found is for repo tools only")
			}
			fe := FileEntry{Target: kind.target(key), Keys: e, Task: kind.table == "tasks"}
			// root is a key of a Mac [files] entry only: on the repo side,
			// the check of the keys above refuses it.
			if v, has := e.Lookup("root"); has && s.Side == Macos && kind.table == "files" {
				r, isStr := v.(string)
				switch {
				case !isStr || !oneOf(r, []string{"home", "config-repo"}):
					fail1("root must be \"home\" or \"config-repo\"")
				case r == "config-repo":
					fe.ConfigRepo = true
					if path.Clean(key) != key {
						fail1("a target of root = \"config-repo\" needs a clean path, with no empty or . part")
					} else if badConfigRepoPath(key) {
						fail1("a target of root = \"config-repo\" cannot be below dotfiles/ or a .git folder of the config repo")
					}
				}
			}
			src, isStr := e.Get("source").(string)
			if !isStr || badRelPath(src) || strings.HasSuffix(src, "/") {
				fail1("needs source, a path below %s/ with no .. part", kind.dir)
			}
			mode := "copy"
			if v, has := e.Lookup("mode"); has {
				m, isStr := v.(string)
				if !isStr || !oneOf(m, kind.modes) {
					fail1("mode must be %s", quoted(kind.modes))
				} else {
					mode = m
				}
			}
			render := false
			if v, has := e.Lookup("render"); has {
				b, isBool := v.(bool)
				switch {
				case !isBool:
					fail1("render must be true or false")
				case b && mode != "seed":
					fail1("render works only with mode = \"seed\" - a template has mode = \"template\"")
				default:
					render = b
				}
			}
			if v, has := e.Lookup("library"); has {
				if _, isBool := v.(bool); !isBool {
					fail1("library must be true or false")
				}
			}
			if v, has := e.Lookup("format"); has {
				f, isStr := v.(string)
				if !isStr || !oneOf(f, []string{"text", "json", "jsonc", "yaml", "toml"}) {
					fail1("format must be \"text\", \"json\", \"jsonc\", \"yaml\" or \"toml\"")
				} else {
					fe.Format = f
				}
			}
			if v, has := e.Lookup("when"); has {
				if _, isList := v.([]any); isList {
					each, _ := e.Get("each").(string)
					conds, texts := whenList(v, EachVars(each), s.Side)
					for _, t := range texts {
						fail1("%s", t)
					}
					fe.When = conds
				} else if w, isStr := v.(string); isStr && strings.Contains(w, ":") {
					add("%s: a test of a list item needs the list form of when", at)
					bad = true
				} else if !isStr || !whenOK(w) {
					fail1("when must be a value path, for example \"git.branch_pair\", with an optional ! at the start")
				} else {
					fe.When = []string{w}
				}
			}
			for _, k := range []string{"perm", "dir_perm"} {
				v, has := e.Lookup(k)
				if !has {
					continue
				}
				p, isStr := v.(string)
				m, good := ParsePerm(p)
				if !isStr || !good {
					fail1("%s must be an octal mode string, for example \"700\"", k)
				} else if k == "perm" {
					fe.Perm = m
				} else {
					fe.DirPerm = m
				}
			}
			for _, k := range []string{"requires", "requires_found"} {
				v, has := e.Lookup(k)
				if !has {
					continue
				}
				items, good := checkedList(v)
				if !good {
					what := "file names"
					if k == "requires" {
						what = "paths"
					}
					fail1("%s must be a non-empty list of %s", k, what)
					continue
				}
				for _, it := range items {
					if k == "requires" && badRelPath(it) {
						where := "the repository root"
						if fe.ConfigRepo {
							where = "the config repo"
						} else if s.Side == Macos {
							where = "$HOME"
						}
						fail1("requires: '%s' must be a path relative to %s, with no .. part", it, where)
					} else if k == "requires_found" && (it == "" || strings.Contains(it, "/")) {
						fail1("requires_found: '%s' must be a file name, with no /", it)
					}
				}
				if k == "requires" {
					fe.Requires = items
				} else {
					fe.RequiresFound = items
				}
			}
			if v, has := e.Lookup("replaces"); has && kind.table == "tasks" {
				items, good := checkedList(v)
				switch {
				case !good:
					fail1("replaces must be a non-empty list of \"sha256:<64 hex>\" strings")
				case !strings.Contains(key, "/"):
					fail1("replaces is for a part in the folder of its group")
				default:
					for _, it := range items {
						if !replacesRe.MatchString(it) {
							fail1("replaces: '%s' must be \"sha256:<64 hex>\", in lower case", it)
						}
					}
					fe.Replaces = items
				}
			}
			if v, has := e.Lookup("dispatches"); has && kind.table == "tasks" {
				if s.Side == Macos {
					fail1("dispatches is for repo tools only")
				} else if groups, texts := dispatchesOf(v); texts != nil {
					for _, t := range texts {
						fail1("%s", t)
					}
				} else {
					fe.Dispatches = groups
				}
			}
			if v, has := e.Lookup("each"); has {
				w, isStr := v.(string)
				switch {
				case s.Side == Macos:
					fail1("each is for repo tools only")
				case !isStr || !EachOK(w):
					fail1("each must be a value path with {name} parts, for example \"release.{project}.{kind}\"")
				case mode != "template":
					fail1("each needs mode = \"template\"")
				case !sameVars(EachVars(w), EachVars(key)):
					fail1("the path must have each {name} part of each, and no other")
				default:
					fe.Each = w
				}
			} else if len(EachVars(key)) > 0 {
				fail1("a {name} part of the path needs each")
			}
			if mode == "merge" && fe.ConfigRepo {
				fail1("root = \"config-repo\" works only with mode = \"copy\", \"template\" or \"seed\"")
			}
			if mode == "merge" && isStr && !strings.HasSuffix(src, ".merge.toml") {
				fail1("the source of a shared file is a merge spec <name>.merge.toml")
			}
			switch mode {
			case "seed", "merge":
				fe.Mode = mode
			default:
				fe.Mode = "generated"
			}
			fe.Tmpl = mode == "template" || mode == "merge" || render
			rel := kind.dir + "/" + src
			if bad {
				// The source counts as covered, so its file gets no second
				// message.
				if isStr {
					covered[rel] = true
					for _, f := range regularFiles(filepath.Join(dir, rel)) {
						covered[rel+"/"+f] = true
					}
				}
				continue
			}
			abs := filepath.Join(dir, rel)
			st, err := os.Lstat(abs)
			switch {
			case err != nil:
				fail1("source: %s/%s is not there", kind.dir, src)
			case st.Mode().IsRegular():
				fe.Source = rel
				covered[rel] = true
				out = append(out, fe)
			case st.IsDir():
				list := regularFiles(abs)
				if len(list) == 0 {
					fail1("source: the folder %s/%s has no file", kind.dir, src)
				}
				for _, f := range list {
					one := fe
					one.Source = rel + "/" + f
					one.Target = fe.Target + "/" + f
					covered[one.Source] = true
					out = append(out, one)
				}
			default:
				fail1("source: %s/%s is not a file or a folder", kind.dir, src)
			}
		}
	}
	// D1: each file of files/ and tasks/ has an entry. The old form: a file
	// outside these folders.
	for _, f := range regularFiles(dir) {
		top, _, _ := strings.Cut(f, "/")
		switch {
		case f == "tools.toml":
		case top == ScriptsDir:
			name := strings.TrimPrefix(f, ScriptsDir+"/")
			names := ScriptNames
			if s.Side == Macos {
				names = append(append([]string(nil), ScriptNames...), InventoryScript, BeforeScript)
			}
			mac := name == InventoryScript || name == BeforeScript
			switch {
			case mac && s.Side != Macos:
				add("%s is for Mac tools only", f)
			case !mac && !scriptOK(name):
				add("%s is not a script of a tool - the scripts are %s/%s, %s/%s<tool>, %s/%s<feature> and %s/%s<name>", f, ScriptsDir, strings.Join(names, ", "+ScriptsDir+"/"), ScriptsDir, MigratePrefix, ScriptsDir, DefaultPrefix, ScriptsDir, QuestionPrefix)
			}
		case top == MigrationsDir:
			// A name that starts with _ (a library file, __pycache__/) or
			// with . is not a step: the runtime skips it (D51).
			name := strings.TrimPrefix(f, MigrationsDir+"/")
			first, _, _ := strings.Cut(name, "/")
			if strings.HasPrefix(first, "_") || strings.HasPrefix(first, ".") {
				break
			}
			if name != RemoveScript && migrationStep(name) == 0 {
				add("%s is not a migration of a tool - the migrations are %s/<N>.py, with an integer N of 2 or more, and %s/%s; a library file starts with _", f, MigrationsDir, MigrationsDir, RemoveScript)
			}
		case top == FilesDir || top == TasksDir:
			if !covered[f] {
				table := "files"
				if top == TasksDir {
					table = "tasks"
				}
				add("%s has no entry - write a [%s.\"<path>\"] table with source = \"%s\"", f, table, strings.TrimPrefix(f, top+"/"))
			}
		default:
			add("%s is not below files/ or tasks/ - move it, and write an entry for it (the old form of a tool folder is gone)", f)
		}
	}
	return out, probs
}

// migrationStep gives the <N> of the file name <name> of a step,
// <N>.py with N an integer of 2 or more and no leading zero, or 0.
func migrationStep(name string) int64 {
	n, ok := strings.CutSuffix(name, ".py")
	if !ok || n == "" || n[0] == '0' || len(n) > 9 {
		return 0
	}
	var v int64
	for _, r := range n {
		if r < '0' || r > '9' {
			return 0
		}
		v = v*10 + int64(r-'0')
	}
	if v < 2 {
		return 0
	}
	return v
}

// migrationsRule examines the migrations of the tool folder <dir> against the
// version <version> of the tool (D30): its highest step <N>.py must be its
// version.
func (s Source) migrationsRule(shown, dir string, version int64) []*fail.Error {
	var high int64
	for _, f := range regularFiles(filepath.Join(dir, MigrationsDir)) {
		if n := migrationStep(f); n > high {
			high = n
		}
	}
	if high == 0 || high == version {
		return nil
	}
	return []*fail.Error{fail.New(fail.Usage, "%s: the highest migration is %s/%d.py, but the version of the tool is %d - write version = %d", shown, MigrationsDir, high, version, high)}
}
