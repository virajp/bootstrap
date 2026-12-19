package source

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The grep rule: the engine code names no tool, no value of the git tool and
// no package kind. The tests read each string literal of each Go file of cli/
// that is not a test (not the import paths). They take each word of a
// literal in lower case, whole and also each part of it split on "-" (a ":"
// already splits words).
//
// TestEngineNamesNoTool fails a word that is the name of a tool, in any case:
// each folder of repo/tools/ and macos/tools/ is a tool. The allow lists
// below can let a word.
//
// TestEngineNamesNoGitValue fails a word that equals a value of the git tool
// (each string leaf and list item of core_branch_candidates, [defaults] and
// [choices] of repo/tools/git/tools.toml and macos/tools/git/tools.toml), or
// the via of an [installers.<via>] table of a tool of macos/tools/: the engine
// names no via but the frame value mise (D6). Its own allow list can let a
// word. It fails when it finds no git value, so a moved key cannot make it
// pass empty; the installers source can be empty.
//
// The engine knows these tools by its frame: mise (it generates and writes the
// mise config, and runs mise x and mise bootstrap), git (the repository, the
// members and the clone) and bash (it runs each tool script with bash).
var frameTools = map[string]bool{"mise": true, "git": true, "bash": true}

// englishWords are tool names that are also English words in a message.
var englishWords = map[string]bool{"go": true, "tree": true}

// exempt holds the files that both tests skip: the migration of the old form
// of a values file names the old tools, keys and values.
var exempt = map[string]bool{
	"internal/oldform/oldform.go": true,
	"internal/oldform/folder.go":  true,
}

// allowed holds the tool names that a file can use, by file.
var allowed = map[string][]string{
	// The clone URL and the mise backend of bootstrap.
	"internal/core/clone.go": {"github"},
	// The SSH command of git.
	"internal/core/git.go": {"ssh"},
	// The messages of the old keys extensions and precommit name the new
	// places of their values.
	"internal/source/check.go": {"vscode", "pre-commit"},
	// The folder of the engine code in a clone is cli/, also the name of a
	// Mac tool.
	"internal/source/source.go": {"cli"},
	// The message of the old list form of [tools] has an example tool.
	"internal/values/values.go": {"node"},
	// The JSON parser keeps the error text of jq, which the old code used.
	"internal/format/jsonparse.go": {"jq"},
}

// allowedValues holds the git values and installer vias that a file can use,
// by file.
var allowedValues = map[string][]string{
	// The Mac stage main of a tool.
	"internal/selection/repo.go": {"main"},
	"internal/macos/macos.go":    {"main"},
	"internal/macos/plan.go":     {"main"},
	// The branch of the clone of bootstrap itself.
	"internal/core/clone.go": {"main"},
}

// gitStopValues are git values that are also common words of the engine.
var gitStopValues = map[string]bool{"remote": true, "folder": true, "both": true}

// lets tells whether the file <rel> can use the lower-case word <w> by the
// allow map <allow>.
func lets(allow map[string][]string, rel, w string) bool {
	for _, x := range allow[rel] {
		if strings.ToLower(x) == w {
			return true
		}
	}
	return false
}

// wordRe finds the words of a literal. A tool name has letters, digits, "-"
// and "_".
var wordRe = regexp.MustCompile(`[A-Za-z0-9_][A-Za-z0-9_-]*`)

// words gives the words of <text> in lower case: each word whole, then each
// part of it split on "-", with no repeat.
func words(text string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(w string) {
		if w != "" && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	for _, w := range wordRe.FindAllString(text, -1) {
		w = strings.ToLower(w)
		add(w)
		for _, p := range strings.Split(w, "-") {
			add(p)
		}
	}
	return out
}

// toolNames gives the lower-case names of the tool folders of both sides.
func toolNames(t *testing.T, root string) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	for _, side := range []string{"repo", "macos"} {
		entries, err := os.ReadDir(filepath.Join(root, side, "tools"))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.IsDir() && !frameTools[e.Name()] {
				names[strings.ToLower(e.Name())] = true
			}
		}
	}
	if len(names) == 0 {
		t.Fatal("found no tool folders")
	}
	return names
}

// stringLeaves adds each string leaf and list item of <v> to <out>, in
// lower case.
func stringLeaves(v any, out map[string]bool) {
	switch x := v.(type) {
	case string:
		if x != "" {
			out[strings.ToLower(x)] = true
		}
	case []any:
		for _, e := range x {
			stringLeaves(e, out)
		}
	case *Obj:
		for _, k := range x.Keys() {
			stringLeaves(x.Get(k), out)
		}
	}
}

// gitValues gives the values of core_branch_candidates, [defaults] and
// [choices] of the git tool of both sides, without the stop list.
func gitValues(t *testing.T, root string) map[string]bool {
	t.Helper()
	values := map[string]bool{}
	for _, side := range []string{"repo", "macos"} {
		m, err := readTOML(filepath.Join(root, side, "tools", "git", "tools.toml"))
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"core_branch_candidates", "defaults", "choices"} {
			stringLeaves(m.Get(key), values)
		}
	}
	for w := range gitStopValues {
		delete(values, w)
	}
	if len(values) == 0 {
		t.Fatal("found no value of the git tool")
	}
	return values
}

// installerVias gives the via of each [installers.<via>] table of each
// <dir>/*/tools.toml, in lower case. It can be empty.
func installerVias(t *testing.T, dir string) map[string]bool {
	t.Helper()
	vias := map[string]bool{}
	files, err := filepath.Glob(filepath.Join(dir, "*", "tools.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		m, err := readTOML(f)
		if err != nil {
			t.Fatal(err)
		}
		ks, _ := m.Get("installers").(*Obj)
		if ks == nil {
			continue
		}
		for _, p := range ks.Keys() {
			if p = strings.ToLower(p); p != "" && p != MiseVia {
				vias[p] = true
			}
		}
	}
	return vias
}

// literalWord is one word of a string literal of the engine code.
type literalWord struct {
	pos  string // The position of the literal, relative to cli/.
	rel  string // The file, relative to cli/, with "/".
	word string // The word in lower case.
}

// engineWords gives the folder cli/ and the words of each string literal of
// each Go file of it that is not a test and not exempt.
func engineWords(t *testing.T) (string, []literalWord) {
	t.Helper()
	engine, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	var out []literalWord
	err = filepath.WalkDir(engine, func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && e.Name() == "testdata" {
			return filepath.SkipDir
		}
		if e.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(engine, p)
		rel = filepath.ToSlash(rel)
		if exempt[rel] {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ImportSpec:
				return false
			case *ast.BasicLit:
				if x.Kind != token.STRING {
					return true
				}
				text, err := strconv.Unquote(x.Value)
				if err != nil {
					text = x.Value
				}
				pos := strings.TrimPrefix(fset.Position(x.Pos()).String(), engine+"/")
				for _, w := range words(text) {
					out = append(out, literalWord{pos: pos, rel: rel, word: w})
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return engine, out
}

// report fails the test once for each finding, in sorted order.
func report(t *testing.T, what string, found []string) {
	t.Helper()
	sort.Strings(found)
	for _, f := range found {
		t.Errorf("the engine names the %s %s", what, f)
	}
}

func TestEngineNamesNoTool(t *testing.T) {
	engine, lits := engineWords(t)
	names := toolNames(t, filepath.Dir(engine))
	var found []string
	for _, l := range lits {
		if names[l.word] && !englishWords[l.word] && !lets(allowed, l.rel, l.word) {
			found = append(found, l.pos+": "+l.word)
		}
	}
	report(t, "tool", found)
}

func TestEngineNamesNoGitValue(t *testing.T) {
	engine, lits := engineWords(t)
	root := filepath.Dir(engine)
	values := gitValues(t, root)
	vias := installerVias(t, filepath.Join(root, "macos", "tools"))
	var found []string
	for _, l := range lits {
		if lets(allowedValues, l.rel, l.word) {
			continue
		}
		if values[l.word] {
			found = append(found, l.pos+": "+l.word)
		} else if vias[l.word] {
			found = append(found, l.pos+": "+l.word+" (a via)")
		}
	}
	report(t, "git value", found)
}

// TestInstallerVias reads the vias of the [installers] tables of a fixture
// catalog.
func TestInstallerVias(t *testing.T) {
	dir := t.TempDir()
	write := func(tool, text string) {
		if err := os.MkdirAll(filepath.Join(dir, tool), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, tool, "tools.toml"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pkg", "[installers.Cask]\nkind = \"a desktop app\"\n[installers.formula]\nkind = \"a terminal app\"\n")
	write("plain", "description = \"no installers\"\n")
	got := installerVias(t, dir)
	if len(got) != 2 || !got["cask"] || !got["formula"] {
		t.Errorf("installerVias gave %v, want cask and formula", got)
	}
	if w := words("Brew-Cask:x"); strings.Join(w, " ") != "brew-cask brew cask x" {
		t.Errorf("words gave %v, want brew-cask brew cask x", w)
	}
	if len(installerVias(t, t.TempDir())) != 0 {
		t.Error("an empty catalog gave a via")
	}
}
