package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
)

// hostile are values of a repository that try to end the quotes of a command. They have
// no space, so a test can take the line breaks and the spaces of a copy out again.
var hostile = map[string]string{
	"a plain text":       strings.Repeat("$abcdefg", 12),
	"quotes":             strings.Repeat("ab';./evil;'cd", 8),
	"backslashes":        strings.Repeat(`ab\';./evil;\\'cd`, 8),
	"only quotes":        strings.Repeat("'", 30),
	"substitutions":      strings.Repeat("$(./evil)`./evil`;./evil;", 6),
	"wide characters":    strings.Repeat("漢字';./evil;'漢字漢字漢字", 6),
	"emojis":             strings.Repeat("👍🏽🇮🇳❤️1️⃣';./evil;'👩🏽🏽", 6),
	"combining":          strings.Repeat("e\u0301\u0301a';./evil;'", 8),
	"a path at each cut": strings.Repeat("./evil;", 20),
}

// inQuotes is the part of a command before a correct cut: whole words and quoted texts,
// then a quoted text with no end that has a character.
var inQuotes = regexp.MustCompile(`^(?:[^'\\]|\\.|'[^']*')*'[^']+$`)

// lineBreak is a line break of a copy, with the spaces of the pane.
var lineBreak = regexp.MustCompile(` *\n *`)

// runCopy runs the copied text <script> in each shell, with a function bootstrap that
// only prints its arguments, and fails when they are not <want> or when another command
// starts. A shell that is not on PATH is left out.
func runCopy(t *testing.T, script string, want []string) {
	t.Helper()
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "evil"), []byte("#!/bin/sh\necho EVIL\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	const posix, fish = "bootstrap() { printf '<%s>' \"$@\"; }\n", "function bootstrap; printf '<%s>' $argv; end\n"
	for _, sh := range [][]string{{posix, "sh", "-c"}, {posix, "bash", "--noprofile", "--norc", "-c"}, {posix, "zsh", "-f", "-c"}, {fish, "fish", "--no-config", "-c"}} {
		bin, err := exec.LookPath(sh[1])
		if err != nil {
			continue
		}
		cmd := exec.Command(bin, append(sh[2:], sh[0]+script+"\nbootstrap end\n")...)
		cmd.Dir = home
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"), "HOME=" + home, "XDG_CONFIG_HOME=" + home + "/config", "XDG_CACHE_HOME=" + home + "/cache",
			"XDG_STATE_HOME=" + home + "/state", "XDG_DATA_HOME=" + home + "/data", "XDG_RUNTIME_DIR=" + home, "LC_ALL=en_US.UTF-8",
		}
		out, err := cmd.CombinedOutput()
		if got, w := lineBreak.ReplaceAllString(string(out), ""), "<"+strings.Join(append(want, "end"), "><")+">"; err != nil || got != w {
			t.Errorf("%s: %v\n%s\nprints %q\nwant   %q", sh[1], err, script, got, w)
		}
	}
}

// TestCommandLines: at each width, no line is wider, the lines give the command, and
// each cut is inside a quoted text. Each shell reads the lines as the one command.
func TestCommandLines(t *testing.T) {
	for name, value := range hostile {
		cmd := "bootstrap config set key " + shellWord(value)
		full := lipgloss.Width(cmd)
		cuts := 0
		for w := 4; w <= full+20; w++ {
			lines := commandLines(cmd, w)
			if lines == nil {
				continue
			}
			if got := strings.Join(lines, ""); got != cmd {
				t.Fatalf("%s at %d: the lines give %s", name, w, got)
			}
			before := ""
			for i, l := range lines {
				if n := lipgloss.Width(l); n > w {
					t.Errorf("%s at %d: the line %q has %d columns", name, w, l, n)
				}
				if i > 0 && (!inQuotes.MatchString(before) || l[0] == '\'') {
					t.Errorf("%s at %d: a cut after %s", name, w, before)
				}
				before += l
			}
			if len(lines) > 1 {
				if cuts++; cuts%25 == 1 {
					runCopy(t, strings.Join(lines, "\n     "), []string{"config", "set", "key", value})
				}
			}
		}
		if none := name == "only quotes"; (cuts == 0) != none {
			t.Errorf("%s: %d widths with a cut", name, cuts)
		}
		// An emoji of more than one character can count as its single characters.
		if lines := commandLines(cmd, 2*full); len(lines) != 1 {
			t.Errorf("%s: a command that fits has the lines %q", name, lines)
		}
	}
	// A command with no place for a cut, and a character that is wider than the line.
	for _, in := range []string{"bootstrap add tool abcdefghijkl", "bootstrap add tool '' '' '' '' ''", "漢"} {
		if got := commandLines(in, 1); got != nil {
			t.Errorf("%s: the lines %q", in, got)
		}
	}
}

// TestCommandBlock: a command that cannot show in full shows no part, and the next one
// shows.
func TestCommandBlock(t *testing.T) {
	long := "bootstrap add tool '" + strings.Repeat("x", 60) + "'"
	for _, c := range []struct {
		cmd  string
		w, h int
		want string
	}{
		{long, 50, 3, "Same as: bootstrap add tool 'xxxxxxxxxxxxxxxxxxxxx|" + strings.Repeat("x", 39) + "'|bootstrap b"},
		{long, 50, 1, sameMark + tooLongText + "|bootstrap b"},
		{"bootstrap add tool " + strings.Repeat("x", 60), 50, 3, sameMark + tooLongText + "|bootstrap b"},
	} {
		if got := plainLines(commandBlock(sameMark, []string{c.cmd, "bootstrap b"}, c.w, c.h)); got != c.want {
			t.Errorf("%s in %d × %d: %s, want %s", c.cmd, c.w, c.h, got, c.want)
		}
	}
}

// copyBottom scrolls the bottom pane of the tab <tab> through each position, and fails
// when a copy of the commands of a position does not run as whole commands. Each command
// of <want>, the arguments of the commands in their order, must show in full in one
// position.
func copyBottom(t *testing.T, m *Model, tab int, want [][]string) {
	t.Helper()
	b := m.tabs[tab]
	seen := make([]bool, len(want))
	for top := 0; top <= max(0, len(b.bottom)-m.lay.bottom); top++ {
		b.bottomTop = top
		var script, args []string
		next := -1 // The command of the line, counted in the whole pane.
		for i, l := range b.bottom {
			if len(l) == 0 || l[0].parts == 0 {
				continue
			}
			if l[0].part == 1 {
				next++
			}
			if i < top || i >= top+m.lay.bottom {
				continue
			}
			shown := b.bottomLines(m.lay.w, m.lay.bottom)[i-top]
			if n := shown.width(); n != m.lay.w {
				t.Errorf("the line %q has %d columns", shown.plain(), n)
			}
			if shown[0].parts == 0 {
				if text := plainLines([]line{shown[:len(shown)-1]}); text != "" && text != scrollText {
					t.Errorf("the pane shows %q for a part of a command", text)
				}
				continue
			}
			if shown[0].text != l[0].text {
				t.Errorf("the pane cuts %q to %q", l[0].text, shown[0].text)
			}
			script = append(script, strings.TrimPrefix(shown[:len(shown)-1].plain(), " "+sameMark))
			if l[0].part == l[0].parts {
				args = append(args, want[next]...)
				seen[next] = true
			}
		}
		runCopy(t, strings.Join(script, "\n"), args)
	}
	for i, ok := range seen {
		if !ok {
			t.Errorf("the command %q never shows in full", want[i])
		}
	}
}

// TestCopyTools: two edited keys of one tool, the first with a long value.
func TestCopyTools(t *testing.T) {
	for name, value := range hostile {
		if name == "only quotes" {
			continue
		}
		s := fields(t, "")
		s.m.list.Config = []core.ConfigEdit{
			{File: core.ToolValues, Path: []string{"tools", "hobb", "label"}, Value: value},
			{File: core.ToolValues, Path: []string{"tools", "hobb", "lamp", "size"}, Value: "a'b"},
		}
		s.m.refreshAll()
		copyBottom(t, s.m, toolsTab, [][]string{{"config", "set", "tools.hobb.label", value}, {"config", "set", "tools.hobb.lamp.size", "a'b"}})
	}
}

// TestCopyPacks: two removed records of one pack, the first with a long list.
func TestCopyPacks(t *testing.T) {
	long := hostile["wide characters"]
	m := projectsModel(t, "[projects.api]\nfolder = \"apps/api\"\npacks = [ \"p\", \""+long+"\" ]\n[projects.web]\nfolder = \"apps/web\"\npacks = [ \"p\", \"x';./evil;'\" ]\n")
	m.w, m.h = screenW, screenH
	m.resize()
	m.list.Unrecord = []core.Record{{Pack: "p", Project: "api"}, {Pack: "p", Project: "web"}}
	m.readAfter()
	m.refreshAll()
	for i := range m.packNames() {
		m.tabs[packsTab].left.cursor = i
		if p, _ := m.curPack(); p.name == "p" {
			break
		}
	}
	m.refreshPacks()
	copyBottom(t, m, packsTab, [][]string{
		{"config", "set", "repo.projects.api.packs", `["` + long + `"]`},
		{"config", "set", "repo.projects.web.packs", `["x';./evil;'"]`},
	})
}

// TestCopyConfig: a long item of a list.
func TestCopyConfig(t *testing.T) {
	for _, name := range []string{"wide characters", "emojis", "backslashes"} {
		s := openConfig(t, nil)
		s.toRow("Repository", "commits.scopes")
		s.m.list.Config = []core.ConfigEdit{{File: core.RepoValues, Path: []string{"commits", "scopes"}, Value: []any{hostile[name]}}}
		s.m.refreshAll()
		copyBottom(t, s.m, configTab, [][]string{{"config", "set", "repo.commits.scopes", `["` + strings.ReplaceAll(hostile[name], `\`, `\\`) + `"]`}})
	}
}

// TestCommandBehindDialog: a dialog that covers a line of a command hides the command,
// and another command stays in full.
func TestCommandBehindDialog(t *testing.T) {
	lay := layoutFor(screenW, screenH)
	long := "bootstrap add tool '" + strings.Repeat("e\u0301", 120) + "'"
	bg := make([]line, screenH)
	d := &modal{width: 72, body: make([]line, 9)}
	box := len(d.box())
	last := modalTop + (modalMax-box)/2 + box - 1 // The last line of the dialog.
	block := commandBlock(" "+sameMark, []string{long, "bootstrap b"}, screenW-2, bottomH)
	if len(block) != 3 {
		t.Fatalf("the lines %q", plainLines(block))
	}
	copy(bg[last:], block)
	out := d.over(bg, lay)
	if got := plainLines(out[last+1 : last+3]); got != "|bootstrap b" {
		t.Errorf("a covered command: %q", got)
	}
	copy(bg[last:], append([]line{{}}, block...))
	out = d.over(bg, lay)
	if got, want := plainLines(out[last+1:last+4]), plainLines(block); got != want {
		t.Errorf("a command below the dialog: %q, want %q", got, want)
	}
}
