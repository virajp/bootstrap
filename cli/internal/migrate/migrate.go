// Package migrate is the runtime of the migration steps: the format steps of
// bootstrap (<side>/migrations/<N>.py of the clone) and the version steps of
// each tool (<side>/tools/<tool>/migrations/<N>.py), and the removal script
// of a tool (<side>/tools/<tool>/migrations/remove.py). It plans the steps of
// a run, runs each step through its shebang, protects the real files (a
// scratch copy of the repository, or a save of the declared paths of the
// Mac), and gives the change list, the records and the items of a step that
// needs a decision. It names no tool and no format number: it reads them.
//
// The caller asks the consent, applies the change list, and writes the
// records. Contract: docs/design/cli.md ("migrate").
package migrate

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// The sides of a run: the folder of the side in the clone.
const (
	Repo  = "repo"
	Macos = "macos"
)

// Step is one script of a run.
type Step struct {
	Tool  string // The tool of a tool step or a removal; "" for a format step.
	N     int    // The number of the script; 0 for a removal.
	Path  string // The absolute path of the script.
	Shown string // The path of the script relative to the clone.
}

// Item is an open point that a step prints when it exits 6.
type Item struct {
	Step        string `json:"step"` // The script, relative to the clone.
	ID          string `json:"id"`
	File        string `json:"file"`
	Key         string `json:"key,omitempty"`
	Question    string `json:"question"`
	Instruction string `json:"instruction,omitempty"`
}

// Tool is one selected tool of a values file.
type Tool struct {
	Name string `json:"name"`
	// Version is the version key of the tool in the catalog: 1 when it has
	// none.
	Version int `json:"-"`
	// Install and InstallEnv are the keys of the [install] and the
	// [install_env.<env>] entries of the tool.
	Install    []string            `json:"install"`
	InstallEnv map[string][]string `json:"install_env"`
}

// Selection is the selected tools of a values file.
type Selection struct {
	Tools []Tool `json:"tools"`
}

// Reader reads the selection of the values folder <values>: the [tools.*]
// tables, the packs and the members, with the keys of the catalog. It never
// reads an install table. The caller gives it (D31).
type Reader func(values string) (Selection, error)

// Options are the inputs of a run. Each path is absolute.
type Options struct {
	Side  string // Repo or Macos.
	Clone string // The clone of bootstrap.
	// Root is the working folder of each step: the root of the repository,
	// or HOME on the Mac side.
	Root string
	// Values is the values folder. On the repo side it is below Root. On
	// the Mac side it can be a link, and can be outside HOME: it is then a
	// second root of the run.
	Values string
	// ValuesFile is the file with the key format at the newest layout:
	// repo.toml of the values folder, or macos.toml.
	ValuesFile string
	// OldValues is the old values file of the repo side (formats 1 and 2):
	// when it exists, its format wins. "" for none.
	OldValues string
	// Manifest is the manifest of the side; OldManifest is read when it is
	// missing (repo side, before a step moves it). "" for none.
	Manifest, OldManifest string
	Exec                  []string // The runner exec prefix of the catalog; nil for none.
	Bin                   string   // BOOTSTRAP_BIN: the engine.
	Cache                 string   // The folder of the scratch folders.
	// SelectionFrom is the lowest input format of a format step that gets
	// BOOTSTRAP_SELECTION.
	SelectionFrom int
	Selection     Reader
	// DryRun: on the Mac side, each saved path goes back after the run.
	DryRun bool
	// Keep holds the ids of the items that the user keeps and that are not in
	// [migrations] keep of the values file yet: BOOTSTRAP_KEEP of each script.
	Keep []string
	// Environ is the environment of a step before the variables of the run;
	// nil is os.Environ().
	Environ []string
}

// Change is one file that a run changes: its new content and mode, or a
// link, or a delete.
type Change struct {
	Path    string // The absolute path in the real tree.
	Mode    os.FileMode
	Content []byte
	Link    string // The target of a link; "" for a file.
	Remove  bool
}

// stepName matches the name of a numbered step.
func stepNumber(name string) (int, bool) {
	base, ok := strings.CutSuffix(name, ".py")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(base)
	if err != nil || n < 2 || strconv.Itoa(n) != base {
		return 0, false
	}
	return n, true
}

// ignored tells if the runtime skips the name <name> of a migrations folder:
// a library file, the cache of Python, or a hidden name.
func ignored(name string) bool {
	return strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".")
}

// scan reads the migrations folder <dir>: the numbered steps, by number.
// <extra> are the other names that the folder can hold. A missing folder has
// no step. Each other name is a catalog error (code 2).
func scan(clone, dir string, extra ...string) (map[int]Step, error) {
	ents, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return map[int]Step{}, nil
	}
	if err != nil {
		return nil, fail.Wrap(fail.Other, err, "cannot read %s", rel(clone, dir))
	}
	out := map[int]Step{}
	for _, e := range ents {
		name := e.Name()
		if ignored(name) || contains(extra, name) {
			continue
		}
		n, ok := stepNumber(name)
		if !ok || e.IsDir() {
			return nil, fail.New(fail.Usage, "%s is not a step of %s: a step is <N>.py, with N from 2", name, rel(clone, dir))
		}
		p := filepath.Join(dir, name)
		out[n] = Step{N: n, Path: p, Shown: rel(clone, p)}
	}
	return out, nil
}

// FormatSteps gives the format steps of the side, by number, and the newest
// format: the highest number, or 0 when the side has no step.
func FormatSteps(clone, side string) (map[int]Step, int, error) {
	steps, err := scan(clone, filepath.Join(clone, side, "migrations"), promptName, "packs-v2")
	if err != nil {
		return nil, 0, err
	}
	newest := 0
	for n := range steps {
		newest = max(newest, n)
	}
	return steps, newest, nil
}

// ToolSteps gives the version steps of the tool <tool>, by number, and its
// removal script ("" when it has none).
func ToolSteps(clone, side, tool string) (map[int]Step, string, error) {
	dir := filepath.Join(clone, side, "tools", tool, "migrations")
	steps, err := scan(clone, dir, removeName)
	if err != nil {
		return nil, "", err
	}
	for n, s := range steps {
		s.Tool = tool
		steps[n] = s
	}
	remove := filepath.Join(dir, removeName)
	if _, err := os.Stat(remove); err != nil {
		remove = ""
	}
	return steps, remove, nil
}

const (
	promptName = "prompt.md.tmpl"
	removeName = "remove.py"
)

// FormatOf gives the format of the values file of a run: the old values
// file when it exists (no key format is 1), else <file> (on the Mac side,
// no key format is 1 too). It gives 0 when no file exists.
func FormatOf(oldFile, file string) (int, error) {
	for _, f := range []string{oldFile, file} {
		if f == "" {
			continue
		}
		b, err := os.ReadFile(f)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return 0, fail.Wrap(fail.Other, err, "cannot read %s", f)
		}
		var doc map[string]any
		if _, err := toml.Decode(string(b), &doc); err != nil {
			return 0, fail.Wrap(fail.Usage, err, "cannot read %s", f)
		}
		v, has := doc["format"]
		if !has {
			return 1, nil
		}
		n, ok := v.(int64)
		if !ok || n < 1 {
			return 0, fail.New(fail.Usage, "the format of %s is not a number above 0", f)
		}
		return int(n), nil
	}
	return 0, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// rel gives <p> relative to <base>, or <p> when it is not below it.
func rel(base, p string) string {
	r, err := filepath.Rel(base, p)
	if err != nil || r == ".." || strings.HasPrefix(r, "../") {
		return p
	}
	return filepath.ToSlash(r)
}
