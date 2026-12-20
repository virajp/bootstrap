package macostools

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// The Brewfile of the homebrew tool, rendered from the example with an own
// trusted cask: the cask_args line, the tap line of a key with two slashes,
// one brew, cask and mas line for each entry, the appdir and the trust of an
// entry, and no via word and no old key prefix. Each key is a single-quoted
// Ruby string, so Ruby interpolates no #{...} of a key.
func TestBrewfile(t *testing.T) {
	t.Parallel()
	c := newCase(t, "brewfile")
	values := filepath.Join(c.config, "macos.toml")
	harness.WriteFile(t, values, harness.ReadFile(example)+"\n[install.\"my-app\"]\ntrusted = true\nvia = \"cask\"\n")
	c.commitConfig()
	c.runReal()
	c.checkSyncExit()
	text := harness.ReadFile(filepath.Join(c.home, ".config", "brewfile"))
	has := func(line string) {
		c.check(hasLine(text, line), "the Brewfile has "+line, "the Brewfile has no line "+line+"\n"+text)
	}
	has(`cask_args appdir: "~/Applications", adopt: true`)
	has(`tap 'virajp/tap', trusted: true`)
	has(`brew 'virajp/tap/claude-status'`)
	has(`brew 'git'`)
	has(`cask '1password', args: { appdir: '/Applications' }`)
	has(`cask 'my-app', trusted: true`)
	has(`cask 'visual-studio-code'`)
	has(`mas 'Xcode', id: 497799835`)
	c.check(countLines(text, `tap 'virajp/tap'`) == 1, "one tap line for virajp/tap", "not one tap line for virajp/tap\n"+text)
	c.check(strings.Contains(text, "\nvscode \""), "the Brewfile has the vscode lines", "the Brewfile has no vscode line\n"+text)
	for _, bad := range []string{"via", "brew:", "brew-cask:", "mas:"} {
		c.check(!strings.Contains(text, bad), "the Brewfile has no "+bad, "the Brewfile has "+bad+"\n"+text)
	}
}

// The Brewfile with crafted own keys: a key or an appdir with #{...}, a
// quote and a backslash is a single-quoted Ruby string with the quote and
// the backslash escaped, so Ruby interpolates nothing.
func TestBrewfileCraftedKeys(t *testing.T) {
	t.Parallel()
	c := newCase(t, "brewfile-quoted")
	harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), harness.ReadFile(example)+
		"\n[install.\"x#{system('id')}\"]\nvia = \"formula\"\n"+
		"\n[install.\"a'b\\\\c\"]\nvia = \"cask\"\nappdir = \"/A'pp#{1}\"\n")
	c.commitConfig()
	c.runReal()
	c.checkSyncExit()
	text := harness.ReadFile(filepath.Join(c.home, ".config", "brewfile"))
	for _, line := range []string{
		`brew 'x#{system(\'id\')}'`,
		`cask 'a\'b\\c', args: { appdir: '/A\'pp#{1}' }`,
	} {
		c.check(hasLine(text, line), "the Brewfile has "+line, "the Brewfile has no line "+line+"\n"+text)
	}
	c.check(!strings.Contains(text, `"x#{`), "no key in a double-quoted string", "a key in a double-quoted string\n"+text)
}

// The Brewfile with an own mas entry (D6): a via of a selected tool that is
// not in the init stage. An all-digit id gives one mas line with the name of
// the entry; a key that is not all digits stops the render.
func TestBrewfileOwnMas(t *testing.T) {
	t.Parallel()
	c := newCase(t, "brewfile-own-mas")
	harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), harness.ReadFile(example)+
		"\n[install.\"361285480\"]\nname = \"Keynote\"\nvia = \"mas\"\n")
	c.commitConfig()
	c.runReal()
	c.checkSyncExit()
	text := harness.ReadFile(filepath.Join(c.home, ".config", "brewfile"))
	c.check(hasLine(text, `mas 'Keynote', id: 361285480`), "the Brewfile has the own mas line", "the Brewfile has no own mas line\n"+text)

	bad := newCase(t, "brewfile-own-mas-bad")
	harness.WriteFile(t, filepath.Join(bad.config, "macos.toml"), harness.ReadFile(example)+
		"\n[install.\"keynote\"]\nvia = \"mas\"\n")
	bad.commitConfig()
	bad.runReal()
	// The render error is a JSON log line, with each quote escaped.
	log := strings.ReplaceAll(bad.logText(), `\"`, `"`)
	bad.check(bad.code == 2 && strings.Contains(log, `the mas key "keynote" of [install] is not an App Store id of digits only`),
		"the render stops on the mas key", fmt.Sprintf("exit %d, expected 2 and the error of the mas key", bad.code))
	bad.check(!strings.Contains(log, "no selected tool declares"), "no via error", "the via check refuses the own mas entry")
}

// runBrewScript runs the script <name> of homebrew with BOOTSTRAP_BREW at
// <brew> and a scratch HOME, and gives its exit code and output.
func runBrewScript(t *testing.T, dir, name, brew string) (int, string) {
	t.Helper()
	home := filepath.Join(dir, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/bash", filepath.Join(harness.Root, "macos", "tools", "homebrew", "scripts", name))
	cmd.Dir = home
	cmd.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin", "BOOTSTRAP_BREW=" + brew}
	cmd.Stdin = strings.NewReader(`{"tool": "homebrew", "values": {}, "home": "` + home + `"}`)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	return code, string(out)
}

// fakeBrew writes a brew that logs its arguments to brew.log of <dir> and
// exits with <code>. It gives the path of brew and of the log.
func fakeBrew(t *testing.T, dir, code string) (string, string) {
	t.Helper()
	brew, log := filepath.Join(dir, "bin", "brew"), filepath.Join(dir, "brew.log")
	harness.WriteFile(t, brew, "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '"+log+"'\nexit "+code+"\n")
	if err := os.Chmod(brew, 0o755); err != nil {
		t.Fatal(err)
	}
	return brew, log
}

// The check script of homebrew: no brew stops the sync with one line that
// names the official installer; a brew passes and is not run.
func TestHomebrewCheck(t *testing.T) {
	t.Parallel()
	const installer = `/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`
	t.Run("no brew", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		code, out := runBrewScript(t, dir, "check", filepath.Join(dir, "missing", "brew"))
		harness.Check(t, "exits 2", code == 2, out)
		harness.Check(t, "one line that names the installer",
			strings.Count(strings.TrimSuffix(out, "\n"), "\n") == 0 && strings.Contains(out, installer), out)
	})
	t.Run("a brew", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		brew, log := fakeBrew(t, dir, "0")
		code, out := runBrewScript(t, dir, "check", brew)
		harness.Check(t, "exits 0 and prints nothing", code == 0 && out == "", out)
		_, err := os.Stat(log)
		harness.Check(t, "brew does not run", os.IsNotExist(err), "")
	})
}

// The before script of homebrew: it installs the Brewfile of HOME with brew,
// and exits with the code of brew.
func TestHomebrewBefore(t *testing.T) {
	t.Parallel()
	t.Run("no brew", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		code, out := runBrewScript(t, dir, "before", filepath.Join(dir, "missing", "brew"))
		harness.Check(t, "fails", code != 0, out)
	})
	for _, code := range []string{"0", "3"} {
		t.Run("brew exits "+code, func(t *testing.T) {
			t.Parallel()
			dir := harness.Dir(t)
			brew, log := fakeBrew(t, dir, code)
			got, out := runBrewScript(t, dir, "before", brew)
			harness.Check(t, "exits "+code, code == strconv.Itoa(got), out)
			want := "bundle install --file " + filepath.Join(dir, "home", ".config", "brewfile") + "\n"
			harness.Check(t, "brew bundle install with the Brewfile of HOME", harness.ReadFile(log) == want, harness.ReadFile(log))
		})
	}
}
