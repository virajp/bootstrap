package macostools

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// inventory is the output object of an inventory script.
type inventory struct {
	Installed []string `json:"installed"`
	Present   []string `json:"present"`
	Notes     []string `json:"notes"`
}

// inventoryBin makes a bin folder with a link to the jq of PATH and the fake
// commands of <fakes> (name to script body).
func inventoryBin(t *testing.T, dir string, fakes map[string]string) string {
	t.Helper()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	jq, err := exec.LookPath("jq")
	if err != nil {
		t.Skip("jq is not on PATH")
	}
	if err := os.Symlink(jq, filepath.Join(bin, "jq")); err != nil {
		t.Fatal(err)
	}
	for name, body := range fakes {
		f := filepath.Join(bin, name)
		harness.WriteFile(t, f, "#!/bin/sh\n"+body)
		if err := os.Chmod(f, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return bin
}

// runInventory runs the inventory script of <tool> with <stdin>, the bin
// folder <bin> and the system folders on PATH (no brew and no mas of the
// Mac), and a scratch HOME. It gives the exit code, stdout and stderr.
func runInventory(t *testing.T, dir, tool, bin, stdin string) (int, string, string) {
	t.Helper()
	home := filepath.Join(dir, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(harness.Root, "macos", "tools", tool, "scripts", "inventory")
	cmd := exec.Command("/bin/bash", script)
	cmd.Dir = home
	cmd.Env = []string{"HOME=" + home, "PATH=" + bin + ":/usr/bin:/bin"}
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	code := 0
	if err := cmd.Run(); err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = ee.ExitCode()
	}
	return code, out.String(), errb.String()
}

// decode reads the output object of an inventory script.
func decode(t *testing.T, name, out string) inventory {
	t.Helper()
	var inv inventory
	harness.Check(t, name+": prints one JSON object", json.Unmarshal([]byte(out), &inv) == nil, "\n"+out)
	return inv
}

// The inventory script of homebrew: the formulas that the user installed and
// the casks are installed, each formula is present, and a brew name matches
// each catalog key of its prefix with the same short name.
func TestInventoryHomebrew(t *testing.T) {
	t.Parallel()
	brew := `case "$*" in
  "leaves --installed-on-request") printf 'git\nterraform\nx/tap/tool\ndup\n' ;;
  "list --formula") printf 'git\nterraform\nx/tap/tool\ndup\nopenssl@3\n' ;;
  "list --cask") printf 'iterm2\nfont-x\nfirefox\n' ;;
  *) echo "unknown: $*" >&2; exit 9 ;;
esac
`
	stdin := `{"tool": "homebrew", "values": {}, "home": "/h", "packages": [
		"brew:git", "brew:hashicorp/tap/terraform", "brew:a/tap/dup", "brew:b/tap/dup",
		"brew-cask:iterm2", "brew-cask:some/tap/font-x", "brew-cask:git", "mas:1"]}`

	t.Run("installed and present", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		bin := inventoryBin(t, dir, map[string]string{"brew": brew})
		code, out, errOut := runInventory(t, dir, "homebrew", bin, stdin)
		harness.Check(t, "exits 0", code == 0, errOut)
		inv := decode(t, "brew", out)
		installed := []string{
			"brew:git",
			"brew:hashicorp/tap/terraform",     // a tapped catalog key matches its short brew name
			"brew:x/tap/tool",                  // a tapped brew line with no catalog key keeps its tap
			"brew:a/tap/dup", "brew:b/tap/dup", // two catalog keys with one short name
			"brew-cask:iterm2",
			"brew-cask:some/tap/font-x",
			"brew-cask:firefox",
		}
		present := []string{
			"brew:git", "brew:hashicorp/tap/terraform", "brew:x/tap/tool",
			"brew:a/tap/dup", "brew:b/tap/dup", "brew:openssl@3",
		}
		harness.Check(t, "installed: the leaves and the casks, as catalog keys", reflect.DeepEqual(inv.Installed, installed), out)
		harness.Check(t, "present: each formula, the dependencies included", reflect.DeepEqual(inv.Present, present), out)
		harness.Check(t, "no note", len(inv.Notes) == 0, out)
	})

	t.Run("no brew", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		bin := inventoryBin(t, dir, nil)
		code, out, errOut := runInventory(t, dir, "homebrew", bin, stdin)
		harness.Check(t, "exits 0", code == 0, errOut)
		inv := decode(t, "no brew", out)
		harness.Check(t, "empty lists and one note",
			len(inv.Installed) == 0 && len(inv.Present) == 0 &&
				reflect.DeepEqual(inv.Notes, []string{"brew is not installed, so Homebrew packages are not scanned"}), out)
	})

	t.Run("failing brew", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		bin := inventoryBin(t, dir, map[string]string{"brew": `case "$*" in
  "list --formula") echo "Error: the formula list broke" >&2; exit 3 ;;
  *) echo git ;;
esac
`})
		code, out, errOut := runInventory(t, dir, "homebrew", bin, stdin)
		harness.Check(t, "exits 1", code == 1, out+errOut)
		harness.Check(t, "stderr has the error of brew", strings.Contains(errOut, "the formula list broke"), errOut)
		harness.Check(t, "prints nothing on stdout", out == "", out)
	})
}

// The inventory script of mas: the leading number of each mas list line
// gives mas:<id> in installed.
func TestInventoryMas(t *testing.T) {
	t.Parallel()
	stdin := `{"tool": "mas", "values": {}, "home": "/h", "packages": ["mas:497799835"]}`

	t.Run("apps", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		bin := inventoryBin(t, dir, map[string]string{"mas": `printf '  497799835  Xcode  (15.0)\n409183694 Keynote (13.1)\nWarning: 2 apps were not found\n12ab Not an id\n'
`})
		code, out, errOut := runInventory(t, dir, "mas", bin, stdin)
		harness.Check(t, "exits 0", code == 0, errOut)
		inv := decode(t, "mas", out)
		harness.Check(t, "an indented line and a line with a name after the id give their id; a line with no leading number is skipped",
			reflect.DeepEqual(inv.Installed, []string{"mas:497799835", "mas:409183694"}), out)
		harness.Check(t, "no present and no note", len(inv.Present) == 0 && len(inv.Notes) == 0, out)
	})

	t.Run("no installed apps", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		bin := inventoryBin(t, dir, map[string]string{"mas": `echo "Error: No installed apps found" >&2
exit 1
`})
		code, out, errOut := runInventory(t, dir, "mas", bin, stdin)
		harness.Check(t, "exits 0", code == 0, errOut)
		inv := decode(t, "no apps", out)
		harness.Check(t, "an empty list", len(inv.Installed) == 0 && len(inv.Notes) == 0, out)
	})

	t.Run("failing mas", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		bin := inventoryBin(t, dir, map[string]string{"mas": `echo "Error: the App Store is not signed in" >&2
exit 1
`})
		code, out, errOut := runInventory(t, dir, "mas", bin, stdin)
		harness.Check(t, "exits 1", code == 1, out+errOut)
		harness.Check(t, "stderr has the error of mas", strings.Contains(errOut, "not signed in"), errOut)
	})

	t.Run("no mas", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		bin := inventoryBin(t, dir, nil)
		code, out, errOut := runInventory(t, dir, "mas", bin, stdin)
		harness.Check(t, "exits 0", code == 0, errOut)
		inv := decode(t, "no mas", out)
		harness.Check(t, "empty lists and one note",
			len(inv.Installed) == 0 && len(inv.Present) == 0 &&
				reflect.DeepEqual(inv.Notes, []string{"mas is not installed, so App Store apps are not scanned"}), out)
	})
}
