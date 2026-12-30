package tui

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// The golden screens: a case of a screens_*_test.go file operates the TUI on
// a small catalog, and compares the screen, its text and its colors, with
// testdata/screens/<name>.golden. A file holds View().Content, with the mark
// ¶ at the end of each line, so cat shows the screen in color. Write the
// files again with updateScreens, then read each changed file.

const (
	screensDir    = "testdata/screens"
	screenMark    = "¶"
	updateScreens = "UPDATE_GOLDEN=1 go test ./internal/tui"
)

// The two sides of openScreen and newScreen.
const (
	repoSide = false
	macSide  = true
)

// The catalog and the values of a case, below the home folder of the case.
// Each name is of no real tool.
var repoFiles = map[string]string{
	"clone/repo/categories.toml": `[category.core]
title = "Core"
[category.build]
title = "Build"
[category.checks]
title = "Checks"
`,
	// fenn is required and needs orrin, so orrin cannot leave.
	"clone/repo/packs.toml": `[pack.base]
description = "The tools of each repository."
fenn = { required = true }
[pack.kit]
description = "The glim and sorrel tools."
glim = {}
sorrel = {}
`,
	"clone/repo/tools/fenn/tools.toml": repoTool("core", "The frame of the repository", `depends = [ "orrin" ]
description = "The frame of the repository. It runs the setup of each other tool."
env_names = [ "dev", "ci" ]
main_env = "dev"
[hints]
next = "fenn run setup"
`),
	"clone/repo/tools/orrin/tools.toml": repoTool("core", "The config reader of fenn", "depends = []\n"),
	"clone/repo/tools/glim/tools.toml": repoTool("core", "A lamp for the logs", `depends = [ "pell" ]
description = "A lamp for the logs: it colors each line of a log by its level."
`),
	// tarn runs on another host only.
	"clone/repo/tools/tarn/tools.toml": repoTool("core", "A lake of cached files", "depends = []\nhosts = [ \"linux\" ]\n"),
	// pell is only a dependency.
	"clone/repo/tools/pell/tools.toml": repoTool("core", "The shared parser", "depends = []\nselectable = false\n"),
	// The alternatives of the parent vask: only mott-west has a migrate
	// script for mott-east.
	"clone/repo/tools/vask/tools.toml":                     repoTool("build", "The build runner", "depends = []\n"),
	"clone/repo/tools/mott-east/tools.toml":                repoTool("build", "The east planner of vask", mott("mott-east")),
	"clone/repo/tools/mott-east/files/mott-east.conf":      "# mott-east\n",
	"clone/repo/tools/mott-north/tools.toml":               repoTool("build", "The north planner of vask", mott("mott-north")),
	"clone/repo/tools/mott-north/files/mott-north.conf":    "# mott-north\n",
	"clone/repo/tools/mott-west/tools.toml":                repoTool("build", "The west planner of vask", "depends = [ \"vask\" ]\nparent = \"vask\"\n"),
	"clone/repo/tools/mott-west/scripts/migrate-mott-east": "#!/bin/sh\nexit 1\n",
	"clone/repo/tools/sorrel/tools.toml":                   repoTool("checks", "The check of the red files", "depends = [ \"brill\" ]\n"),
	"clone/repo/tools/brill/tools.toml":                    repoTool("checks", "The base of the checks", "depends = [ \"dapple\" ]\n"),
	"clone/repo/tools/dapple/tools.toml":                   repoTool("checks", "The color table of the checks", "depends = []\n"),
	"clone/repo/tools/hobb/tools.toml":                     repoTool("checks", "The check of the file names", "depends = []\n"),
	"repo/mott-east.conf":                                  "# mott-east\n",
	"repo/.config/bootstrap/repo.toml":                     "format = 4\nrepo_name = \"sample\"\ncore_branches = [ \"main\" ]\n[projects.web]\nfolder = \"apps/web\"\n",
	"repo/.config/bootstrap/tools.toml":                    "format = 4\n[tools.fenn]\n[tools.orrin]\n[tools.vask]\n[tools.mott-east]\n[tools.brill]\n[tools.dapple]\n[tools.hobb]\n[tools.sorrel]\n",
}

var macFiles = map[string]string{
	"clone/macos/categories.toml": `[category.shell]
title = "Shell"
[category.apps]
title = "Apps"
`,
	"clone/macos/packs.toml": `[pack.base]
description = "The tools of each Mac."
kegger = { required = true }
`,
	// kegger declares the two kinds of a package.
	"clone/macos/tools/kegger/tools.toml": `category = "shell"
summary = "The installer of kegs and crates"
description = "The installer of kegs and crates."
[installers.keg]
kind = "keg"
note = "the next upgrade removes it."
rank = 1
[installers.crate]
kind = "crate"
note = "the next upgrade moves it to the bin."
rank = 2
`,
	"clone/macos/tools/lomp/tools.toml": `category = "shell"
summary = "A prompt with a clock"
description = "A prompt with a clock."
depends = [ "kegger" ]
[install.lomp]
via = "keg"
`,
	"clone/macos/tools/pondview/tools.toml": `category = "apps"
summary = "A viewer of ponds"
description = "A viewer of ponds."
depends = [ "kegger" ]
[install.pondview]
via = "crate"
`,
	"clone/macos/tools/wisp/tools.toml": `category = "shell"
summary = "The aliases of the shell"
description = "The aliases of the shell. It installs no package."
`,
	"mac/macos.toml": "format = 4\n[tools.kegger]\n[tools.pondview]\n",
}

// repoTool gives the tools.toml of a repo tool with the lines <more>, which
// hold its depends.
func repoTool(category, summary, more string) string {
	return fmt.Sprintf("category = %q\nsummary = %q\ndefault_envs = [ \"dev\" ]\nroot_only = false\n%s", category, summary, more)
}

// mott gives the lines of the alternative <name> of vask, with a seed file.
func mott(name string) string {
	return fmt.Sprintf("depends = [ \"vask\" ]\nparent = \"vask\"\n[files.%q]\nmode = \"seed\"\nsource = %q\n", name+".conf", name+".conf")
}

// screen is the TUI of a case. m is the model, and home is the home folder:
// it holds the clone and the repository repo, or on the Mac the folder mac of
// macos.toml. cmd is the command that the last message gave.
type screen struct {
	t    *testing.T
	m    *Model
	home string
	cmd  tea.Cmd
}

// openScreen gives the TUI of newScreen after its start.
func openScreen(t *testing.T, mac bool, files map[string]string) *screen {
	t.Helper()
	s := newScreen(t, mac, files)
	s.open()
	return s
}

// ownHome gives the case its own home folder <home>: no case reads or writes the
// cache, the config or the manifest of this Mac.
func ownHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	for name, path := range map[string]string{
		"XDG_CACHE_HOME": ".cache", "XDG_CONFIG_HOME": ".config", "XDG_STATE_HOME": ".state",
		"BOOTSTRAP_CACHE": "cache", "BOOTSTRAP_CONFIG": "no-config.toml",
	} {
		t.Setenv(name, filepath.Join(home, path))
	}
}

// newScreen gives the TUI of a side before it has a size: the case can change
// a file with write, then calls open. <files> maps a path below the home
// folder to a text: it adds a file, or replaces the file of the helper. The
// repository and the folder of macos.toml are git repositories with one commit
// of each file. A case that plans sets m.plan.
func newScreen(t *testing.T, mac bool, files map[string]string) *screen {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ownHome(t, home)
	// No git config of the user or of the host changes a case.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	goos := source.GOOS
	source.GOOS = "darwin"
	t.Cleanup(func() { source.GOOS = goos })

	s := &screen{t: t, home: home}
	base, root := repoFiles, filepath.Join(home, "repo")
	if mac {
		base, root = macFiles, filepath.Join(home, "mac")
	}
	for _, set := range []map[string]string{base, files} {
		for path, text := range set {
			s.write(path, text)
		}
	}
	gitIn(t, root, "init", "-q")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "start")

	sd := core.Side{Root: root, Values: filepath.Join(root, ".config/bootstrap"), Clone: filepath.Join(home, "clone"), Pwd: root}
	if mac {
		sd.Mac, sd.Values, sd.Pwd = true, filepath.Join(root, "macos.toml"), home
	}
	s.m = newModel(Options{Side: sd, Home: home})
	s.m.plan = func(core.Side, core.List, bool) (*core.PlanResult, error) {
		return nil, errors.New("the case sets no plan")
	}
	return s
}

// write writes <text> to <path>, relative to the home folder.
func (s *screen) write(path, text string) {
	s.t.Helper()
	file := filepath.Join(s.home, path)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		s.t.Fatal(err)
	}
}

// open gives the model the size of the smallest terminal, and runs the
// command that loads the values.
func (s *screen) open() {
	s.t.Helper()
	s.send(tea.WindowSizeMsg{Width: screenW, Height: screenH})
	s.run()
	if s.m.err != nil {
		s.t.Fatalf("the TUI does not open: %v", s.m.err)
	}
}

// send gives <msg> to the model, and keeps its command in cmd. It does not run
// the command.
func (s *screen) send(msg tea.Msg) {
	_, s.cmd = s.m.Update(msg)
}

// press sends each key of <keys> by its name, for example "enter", "space",
// "shift+tab", "ctrl+n" or "r".
func (s *screen) press(keys ...string) {
	s.t.Helper()
	for _, k := range keys {
		s.send(keyOf(s.t, k))
	}
}

// typeText sends each character of <text> as a key.
func (s *screen) typeText(text string) {
	s.t.Helper()
	for _, r := range text {
		if r == ' ' {
			s.press("space")
			continue
		}
		s.press(string(r))
	}
}

// run runs the command of the last message, and sends its message: the load
// of the values, the plan after a key that starts it, the picks after e, or the
// check after c.
func (s *screen) run() {
	s.t.Helper()
	if s.cmd == nil {
		s.t.Fatal("the last message gave no command")
	}
	msg := s.cmd()
	switch msg.(type) {
	case loadedMsg, planMsg, picksMsg, checkMsg:
		s.send(msg)
	default:
		s.t.Fatalf("run: the command gave %T, not the load, the plan, the picks or the check", msg)
	}
}

// gave fails when the last message gave no command (<want> true), or gave one
// (<want> false).
func (s *screen) gave(want bool) {
	s.t.Helper()
	if got := s.cmd != nil; got != want {
		s.t.Errorf("a command: %v, want %v", got, want)
	}
}

// golden compares the screen with the golden file <name>. A case gives <name>
// as one full literal: TestScreenFiles searches for it.
func (s *screen) golden(name string) {
	s.t.Helper()
	content := s.m.View().Content
	if strings.Contains(stripStyle(content), s.home) {
		s.t.Errorf("%s: the screen shows the temporary folder", name)
		return
	}
	file := filepath.Join(screensDir, name+".golden")
	got := goldenText(content)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(screensDir, 0o755); err != nil {
			s.t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			s.t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		s.t.Errorf("%s: %v\nwrite the files again: %s", file, err, updateScreens)
		return
	}
	if d := goldenDiff(string(want), got); d != "" {
		s.t.Errorf("%s: %s\nwrite the files again: %s", file, d, updateScreens)
	}
}

// keyOf gives the key with the name <name>.
func keyOf(t *testing.T, name string) tea.KeyPressMsg {
	t.Helper()
	var mod tea.KeyMod
	base := name
	if b, ok := strings.CutPrefix(base, "ctrl+"); ok {
		mod, base = tea.ModCtrl, b
	} else if b, ok := strings.CutPrefix(base, "shift+"); ok {
		mod, base = tea.ModShift, b
	}
	var k tea.KeyPressMsg
	switch base {
	case "left":
		k.Code = tea.KeyLeft
	case "right":
		k.Code = tea.KeyRight
	case "backspace":
		k.Code = tea.KeyBackspace
	default:
		k = press(base)
	}
	if k.Mod = mod; mod != 0 {
		k.Text = ""
	}
	if k.String() != name {
		t.Fatalf("no key %q: it gives %q", name, k.String())
	}
	return k
}

// goldenText gives the text of the golden file of the screen <content>: the
// mark at the end of each line, and one line break at the end.
func goldenText(content string) string {
	return strings.ReplaceAll(content, "\n", screenMark+"\n") + screenMark + "\n"
}

// goldenDiff gives the first line that differs between the golden texts
// <want> and <got>, or "".
func goldenDiff(want, got string) string {
	if want == got {
		return ""
	}
	w := strings.Split(strings.TrimSuffix(want, "\n"), "\n")
	g := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	at := func(l []string, i int) string {
		if i < len(l) {
			return fmt.Sprintf("%q", l[i])
		}
		return "no line"
	}
	for i := range max(len(w), len(g)) {
		if a, b := at(w, i), at(g, i); a != b {
			return fmt.Sprintf("line %d differs\n  file:   %s\n  screen: %s", i+1, a, b)
		}
	}
	return "the line break at the end differs"
}

// TestScreenFiles: each file of the folder of the golden screens is the file
// of a case. UPDATE_GOLDEN deletes no file.
func TestScreenFiles(t *testing.T) {
	tests, err := filepath.Glob("screens_*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, file := range tests {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
				if v, err := strconv.Unquote(l.Value); err == nil {
					names[v] = true
				}
			}
			return true
		})
	}
	files, err := os.ReadDir(screensDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !names[strings.TrimSuffix(f.Name(), ".golden")] {
			t.Errorf("%s: no case has this name - delete the file", filepath.Join(screensDir, f.Name()))
		}
	}
}

// TestGoldenDiff: a changed character, a changed color, a missing line and an
// extra line each give a difference, with the first line that differs.
func TestGoldenDiff(t *testing.T) {
	screenOf := func(s string, color line) string {
		return goldenText("first\n" + s + color.render() + "\nlast")
	}
	want := screenOf("text ", line{styled("x", stAdd)})
	if d := goldenDiff(want, want); d != "" {
		t.Errorf("the same screen: %s", d)
	}
	for name, c := range map[string]struct{ got, has string }{
		"character": {screenOf("test ", line{styled("x", stAdd)}), "line 2 differs"},
		"color":     {screenOf("text ", line{styled("x", stRemove)}), "line 2 differs"},
		"less":      {goldenText("first"), "screen: no line"},
		"more":      {want + goldenText("more"), "file:   no line"},
		"end":       {strings.TrimSuffix(want, "\n"), "the line break at the end differs"},
	} {
		if d := goldenDiff(want, c.got); !strings.Contains(d, c.has) {
			t.Errorf("%s: %q does not have %q", name, d, c.has)
		}
	}
	if got := goldenText("a \n"); got != "a ¶\n¶\n" {
		t.Errorf("a line break at the end: %q", got)
	}
}

// TestScreenHelper: the two sides open with no dialog, a key gives its
// command, the plan runs only on request, and a file that changes after the
// commit opens the dialog "Not committed".
func TestScreenHelper(t *testing.T) {
	for _, mac := range []bool{repoSide, macSide} {
		s := openScreen(t, mac, nil)
		if s.m.modal != nil || s.m.tick != 0 {
			t.Fatalf("mac %v: a dialog %v, tick %d", mac, s.m.modal != nil, s.m.tick)
		}
		s.press("down")
		s.gave(false)
		s.press("q")
		s.gave(true)
	}

	s := openScreen(t, repoSide, nil)
	s.m.plan = func(sd core.Side, list core.List, _ bool) (*core.PlanResult, error) {
		return &core.PlanResult{Side: sd, Warnings: []string{plural(len(list.Items), "item")}}, nil
	}
	s.press("right", "down", "down", "space", "r")
	s.gave(true)
	if !s.m.planning || s.m.review != nil {
		t.Fatalf("before the plan: planning %v, review %v", s.m.planning, s.m.review != nil)
	}
	s.run()
	if s.m.review == nil || strings.Join(s.m.review.plan.Warnings, "") != "1 item" {
		t.Fatalf("after the plan: review %+v", s.m.review)
	}

	s = newScreen(t, macSide, map[string]string{"mac/macos.toml": "format = 4\nconfig_repo = \"~/mac\"\n[tools.kegger]\n", "mac/notes.txt": "a\n"})
	s.write("mac/notes.txt", "b\n")
	s.open()
	if s.m.modal == nil || !strings.Contains(plainLines(s.m.modal.body), "|! ~/mac/notes.txt|") {
		t.Fatalf("a changed file: %+v", s.m.modal)
	}
}
