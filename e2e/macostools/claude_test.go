package macostools

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// The Claude files of the Mac tools (plan 2026-11-27-tool-skills, D8, D9,
// D13 c, D15, D17 d): the skills secrets and git-workflow and the npm hook
// below $HOME, the skills mac-setup and git-identity in the config repo, and
// the hook itself. Plan 2026-12-24-git-workflow (D1, D22): the seed local.md of
// git-workflow keeps a change of the user, skills = false ships no skill file,
// and the source files of git-workflow obey the line limits.
func TestClaudeFiles(t *testing.T) {
	t.Run("config repo", testClaudeConfigRepo)
	t.Run("no config repo", testClaudeNoConfigRepo)
	t.Run("no skills", testClaudeNoSkills)
	t.Run("skill limits", testSkillLimits)
	t.Run("hook", testClaudeHook)
}

// workflowFiles are the files of the skill git-workflow, below
// .claude/skills/git-workflow/.
var workflowFiles = []string{"SKILL.md", "references/conventions.md", "references/landing.md",
	"references/long-runs.md", "references/plain-git.md", "references/local.md"}

const hookCommand = "$HOME/.claude/hooks/npm-normalize.sh"

// withConfigRepo writes the copy of the example with the key config_repo set to
// a new git repository, and gives the folder of that clone.
func (c *macCase) withConfigRepo() string {
	clone := filepath.Join(c.dir, "config-repo")
	c.git("init", "--quiet", clone)
	harness.WriteFile(c.t, filepath.Join(c.config, "macos.toml"), "config_repo = \""+clone+"\"\n"+harness.ReadFile(example))
	c.commitConfig()
	return clone
}

func isRegular(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode().IsRegular()
}

func isRealDir(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.IsDir()
}

func statOK(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// hasHookItem: settings.json has a PreToolUse item with the matcher Bash and
// the command of the npm hook.
func hasHookItem(path string) bool {
	var s struct {
		Hooks struct {
			PreToolUse []struct {
				Matcher string `json:"matcher"`
				Hooks   []struct {
					Command string `json:"command"`
					Type    string `json:"type"`
				} `json:"hooks"`
			} `json:"PreToolUse"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(harness.ReadFile(path)), &s); err != nil {
		return false
	}
	for _, it := range s.Hooks.PreToolUse {
		for _, h := range it.Hooks {
			if it.Matcher == "Bash" && h.Command == hookCommand && h.Type == "command" {
				return true
			}
		}
	}
	return false
}

// checkHomeFiles: the skills secrets and git-workflow, the hook and its
// settings item below $HOME.
func (c *macCase) checkHomeFiles() {
	c.checkFile("~/.claude/skills/secrets/SKILL.md exists", statOK(filepath.Join(c.home, ".claude/skills/secrets/SKILL.md")))
	c.checkFile("~/.claude/skills/secrets/references/local.md exists",
		statOK(filepath.Join(c.home, ".claude/skills/secrets/references/local.md")))
	for _, f := range workflowFiles {
		c.checkFile("~/.claude/skills/git-workflow/"+f+" exists", statOK(filepath.Join(c.home, ".claude/skills/git-workflow", f)))
	}
	c.checkFile("~/.claude/hooks/npm-normalize.sh exists", statOK(filepath.Join(c.home, ".claude/hooks/npm-normalize.sh")))
	c.checkFile("~/.claude/settings.json has the PreToolUse item of the hook",
		hasHookItem(filepath.Join(c.home, ".claude/settings.json")))
}

// testClaudeConfigRepo: with config_repo, the two skills of the config repo are
// real files in the clone, and a foreign item of ~/.claude/skills/ stays a real
// item in $HOME.
func testClaudeConfigRepo(t *testing.T) {
	t.Parallel()
	c := newCase(t, "claude config repo")
	clone := c.withConfigRepo()
	foreign := filepath.Join(c.home, ".claude/skills/foreign")
	harness.WriteFile(t, filepath.Join(foreign, "SKILL.md"), "foreign\n")
	c.runReal()
	c.checkSyncExit()
	c.checkHomeFiles()
	for _, skill := range []string{"mac-setup", "git-identity"} {
		c.checkFile(".claude/skills/"+skill+"/SKILL.md is a real file in the clone",
			isRegular(filepath.Join(clone, ".claude/skills", skill, "SKILL.md")))
		c.checkFile(".claude/skills/"+skill+"/ is not below $HOME", !statOK(filepath.Join(c.home, ".claude/skills", skill)))
	}
	c.checkFile("~/.claude/skills is a real folder", isRealDir(filepath.Join(c.home, ".claude/skills")))
	c.checkFile("~/.claude/hooks is a real folder", isRealDir(filepath.Join(c.home, ".claude/hooks")))
	c.checkFile("the foreign item of ~/.claude/skills/ stays a real folder", isRealDir(foreign) &&
		isRegular(filepath.Join(foreign, "SKILL.md")))
	c.checkFile("the foreign item is not moved into the clone", !statOK(filepath.Join(clone, "dotfiles/.claude/skills/foreign")))
	wide := wideListLines(c.home, clone)
	c.check(len(wide) == 0, "each list line of a rendered SKILL.md is at most 80 characters wide",
		"a list line of a rendered SKILL.md is wider than 80 characters, and dprint wraps it:\n"+strings.Join(wide, "\n"))
	c.runReal()
	c.checkSyncExit()
}

// wideListLines gives each list line, "- " or a two-space continuation, of a
// SKILL.md below <roots> that is wider than 80 characters. The Mac sync has
// no formatter, so a skill line of a tool must have the wrap of dprint
// (lineWidth 80), else the synced file fails code:format of the config repo.
func wideListLines(roots ...string) []string {
	var wide []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
			if err != nil || e.Name() != "SKILL.md" || !e.Type().IsRegular() {
				return nil
			}
			for i, line := range strings.Split(harness.ReadFile(p), "\n") {
				list := strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "  ")
				if list && len([]rune(line)) > 80 {
					wide = append(wide, fmt.Sprintf("%s:%d: %s", strings.TrimPrefix(p, root+"/"), i+1, line))
				}
			}
			return nil
		})
	}
	return wide
}

// testClaudeNoConfigRepo: without config_repo, the two skills of the config repo
// are skipped.
func testClaudeNoConfigRepo(t *testing.T) {
	t.Parallel()
	c := newCase(t, "claude no config repo")
	c.runReal()
	c.checkSyncExit()
	c.checkHomeFiles()
	for _, skill := range []string{"mac-setup", "git-identity"} {
		c.check(strings.Contains(c.logText(), "skip file  @config-repo/.claude/skills/"+skill+"/SKILL.md (no config_repo in macos.toml)"),
			"the skill "+skill+" is skipped", "no skip line for the skill "+skill)
		c.checkFile("no skill "+skill+" below $HOME", !statOK(filepath.Join(c.home, ".claude/skills", skill)))
	}
	local := filepath.Join(c.home, ".claude/skills/git-workflow/references/local.md")
	const own = "# Local rules\n\n- An own rule of the user.\n"
	harness.WriteFile(t, local, own)
	c.runReal()
	c.checkSyncExit()
	c.checkFile("the seed local.md of git-workflow keeps the change of the user", harness.ReadFile(local) == own)
}

// testClaudeNoSkills: with skills = false of the claude tool, the sync ships
// no file of a skill below $HOME.
func testClaudeNoSkills(t *testing.T) {
	t.Parallel()
	c := newCase(t, "claude no skills")
	text := harness.ReadFile(example)
	if !strings.Contains(text, "[tools.claude]\n") {
		t.Fatal("the example has no [tools.claude] table")
	}
	harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), strings.Replace(text, "[tools.claude]\n", "[tools.claude]\nskills = false\n", 1))
	c.commitConfig()
	c.runReal()
	c.checkSyncExit()
	for _, skill := range []string{"secrets", "git-workflow"} {
		c.checkFile("no skill "+skill+" below $HOME", !statOK(filepath.Join(c.home, ".claude/skills", skill)))
	}
}

// skillLimits are the line limits of the source files of git-workflow (D22 of
// plan 2026-12-24-git-workflow). The frontmatter and the header lines do not
// count.
var skillLimits = map[string]int{"SKILL.md.tmpl": 60, "references/conventions.md": 25, "references/landing.md": 40,
	"references/long-runs.md": 40, "references/plain-git.md": 40, "references/local.md": 40}

// countedLines gives the lines of <text> without the frontmatter of a
// SKILL.md (from the first "---" line to the next) and without the header
// comment of a reference file (from a first "<!--" line to the next "-->").
func countedLines(text string) []string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if len(lines) > 0 && (lines[0] == "---" || lines[0] == "<!--") {
		end := "---"
		if lines[0] == "<!--" {
			end = "-->"
		}
		for i := 1; i < len(lines); i++ {
			if lines[i] == end {
				return lines[i+1:]
			}
		}
	}
	return lines
}

// testSkillLimits: each source file of git-workflow obeys its line limit, and
// each counted line is at most 80 characters wide.
func testSkillLimits(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(harness.Root, "macos/tools/git/files/.claude/skills/git-workflow")
	for name, limit := range skillLimits {
		lines := countedLines(harness.ReadFile(filepath.Join(dir, name)))
		if len(lines) > limit {
			harness.Fail(t, fmt.Sprintf("git-workflow/%s has %d lines, the limit is %d", name, len(lines), limit), "")
		} else {
			harness.Pass(t, fmt.Sprintf("git-workflow/%s has %d lines, at most %d", name, len(lines), limit))
		}
		for i, l := range lines {
			if len([]rune(l)) > 80 {
				harness.Fail(t, fmt.Sprintf("git-workflow/%s: counted line %d is wider than 80 characters: %s", name, i+1, l), "")
			}
		}
	}
}

// runHook runs the synced hook with <input> on stdin and a PATH of the
// folder of jq, the system folders and, with <pnpm>, a fake pnpm.
func runHook(t *testing.T, hook, dir, input string, pnpm bool) string {
	jq, err := exec.LookPath("jq")
	if err != nil {
		t.Fatal("the hook test needs jq on PATH")
	}
	path := filepath.Dir(jq) + ":/usr/bin:/bin"
	if pnpm {
		bin := filepath.Join(dir, "pnpm-bin")
		harness.WriteFile(t, filepath.Join(bin, "pnpm"), "#!/bin/sh\nexit 0\n")
		if err := os.Chmod(filepath.Join(bin, "pnpm"), 0o755); err != nil {
			t.Fatal(err)
		}
		path = bin + ":" + path
	}
	cmd := exec.Command(hook)
	cmd.Env = []string{"PATH=" + path, "HOME=" + dir}
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("the hook: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// sameJSON: <got> and <want> are the same JSON value.
func sameJSON(got, want string) bool {
	var g, w any
	if json.Unmarshal([]byte(got), &g) != nil || json.Unmarshal([]byte(want), &w) != nil {
		return false
	}
	gb, _ := json.Marshal(g)
	wb, _ := json.Marshal(w)
	return string(gb) == string(wb)
}

// testClaudeHook: the synced npm hook changes npm only when pnpm is on PATH,
// gives no permission decision, keeps the other keys of tool_input, and
// changes no command with a newline, a quote or a backslash.
func testClaudeHook(t *testing.T) {
	t.Parallel()
	c := newCase(t, "claude hook")
	c.runReal()
	c.checkSyncExit()
	hook := filepath.Join(c.home, ".claude/hooks/npm-normalize.sh")
	fi, err := os.Stat(hook)
	c.checkFile("the hook has mode 755", err == nil && fi.Mode().Perm() == 0o755)
	if err != nil {
		return
	}
	input := `{"tool_name":"Bash","tool_input":{"command":"npm ci && npx tsc && npm install x","timeout":5000,"description":"d"}}`
	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":` +
		`{"command":"pnpm install --frozen-lockfile && pnpm exec tsc && pnpm install x","timeout":5000,"description":"d"}}}`
	for _, tc := range []struct {
		name, input, want string
		pnpm              bool
	}{
		{"pnpm on PATH: npm, npx and npm ci change, the other keys stay, no decision", input, want, true},
		{"no pnpm on PATH: {}", input, `{}`, false},
		{"no npm in the command: {}", `{"tool_input":{"command":"ls -la"}}`, `{}`, true},
		{"a command with a newline: {}", `{"tool_input":{"command":"npm ci\nnpx tsc"}}`, `{}`, true},
		{"npm ci before ; with no space", `{"tool_input":{"command":"npm ci;npm test"}}`,
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"pnpm install --frozen-lockfile;pnpm test"}}}`, true},
		{"npm ci with two spaces", `{"tool_input":{"command":"npm  ci"}}`,
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"pnpm install --frozen-lockfile"}}}`, true},
		{"a quoted ; npm: {}", `{"tool_input":{"command":"git commit -m \"docs; npm install gone\""}}`, `{}`, true},
		{"a backslash: {}", `{"tool_input":{"command":"echo a\\; npm i"}}`, `{}`, true},
		{"npx becomes pnpm exec", `{"tool_input":{"command":"npx tsc"}}`,
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"pnpm exec tsc"}}}`, true},
		{"npx keeps its flags", `{"tool_input":{"command":"npx -y tsc"}}`,
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"pnpm exec -y tsc"}}}`, true},
		{"two npm ci with no space", `{"tool_input":{"command":"npm ci;npm ci"}}`,
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"pnpm install --frozen-lockfile;pnpm install --frozen-lockfile"}}}`, true},
		{"npm ci before >", `{"tool_input":{"command":"npm ci>log"}}`,
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"pnpm install --frozen-lockfile>log"}}}`, true},
		{"npm ci before && with no space", `{"tool_input":{"command":"npm ci&&npm test"}}`,
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"pnpm install --frozen-lockfile&&pnpm test"}}}`, true},
		{"npm ci in $( )", `{"tool_input":{"command":"x=$(npm ci)"}}`,
			`{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"command":"x=$(pnpm install --frozen-lockfile)"}}}`, true},
		{"a single-quoted npx: {}", `{"tool_input":{"command":"echo 'x | npx foo'"}}`, `{}`, true},
	} {
		got := runHook(t, hook, c.dir, tc.input, tc.pnpm)
		c.check(sameJSON(got, tc.want), "hook: "+tc.name, "hook: "+tc.name+": got "+got)
	}
}
