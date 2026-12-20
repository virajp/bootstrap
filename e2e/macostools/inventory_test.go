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

// entry is one install entry of the output of an inventory script.
type entry struct {
	Key string `json:"key"`
	Via string `json:"via"`
}

// inventory is the output object of an inventory script.
type inventory struct {
	Installed []entry  `json:"installed"`
	Present   []entry  `json:"present"`
	Notes     []string `json:"notes"`
}

// entries gives an entry with the via <via> for each key of <keys>.
func entries(via string, keys ...string) []entry {
	out := make([]entry, len(keys))
	for i, k := range keys {
		out[i] = entry{Key: k, Via: via}
	}
	return out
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

// The inventory script of homebrew: each leaf formula (also a dependency that
// no formula needs now) and each cask are installed, each formula is present,
// and a brew name matches each catalog entry of its via with the same short
// name.
func TestInventoryHomebrew(t *testing.T) {
	t.Parallel()
	brew := `case "$*" in
  "leaves") printf 'git\nterraform\nx/tap/tool\ndup\njson-c\n' ;;
  "list --formula") printf 'git\nterraform\nx/tap/tool\ndup\njson-c\nopenssl@3\n' ;;
  "list --cask --full-name") printf 'iterm2\nsome/tap/font-x\nfirefox\n' ;;
  *) echo "unknown: $*" >&2; exit 9 ;;
esac
`
	stdin := `{"tool": "homebrew", "values": {}, "home": "/h", "install": [
		{"key": "git", "via": "formula"}, {"key": "hashicorp/tap/terraform", "via": "formula"},
		{"key": "a/tap/dup", "via": "formula"}, {"key": "b/tap/dup", "via": "formula"},
		{"key": "iterm2", "via": "cask"}, {"key": "font-x", "via": "cask"}, {"key": "git", "via": "cask"},
		{"key": "1", "via": "mas"}, {"key": "terraform", "via": "mise"}]}`

	t.Run("installed and present", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		bin := inventoryBin(t, dir, map[string]string{"brew": brew})
		code, out, errOut := runInventory(t, dir, "homebrew", bin, stdin)
		harness.Check(t, "exits 0", code == 0, errOut)
		inv := decode(t, "brew", out)
		installed := append(entries("formula",
			"git",
			"hashicorp/tap/terraform", // a tapped catalog key matches its short brew name
			"x/tap/tool",              // a tapped brew line with no catalog key keeps its tap
			"a/tap/dup", "b/tap/dup",  // two catalog keys with one short name
			"json-c", // a leaf that was installed as a dependency
		), entries("cask",
			"iterm2",
			"font-x", // a tapped cask line matches a catalog key with its short name
			"firefox",
		)...)
		present := entries("formula",
			"git", "hashicorp/tap/terraform", "x/tap/tool",
			"a/tap/dup", "b/tap/dup", "json-c", "openssl@3")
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
// gives the entry with the key <id> and the via mas in installed.
func TestInventoryMas(t *testing.T) {
	t.Parallel()
	stdin := `{"tool": "mas", "values": {}, "home": "/h", "install": [{"key": "497799835", "via": "mas"}]}`

	t.Run("apps", func(t *testing.T) {
		t.Parallel()
		dir := harness.Dir(t)
		bin := inventoryBin(t, dir, map[string]string{"mas": `printf '  497799835  Xcode  (15.0)\n409183694 Keynote (13.1)\nWarning: 2 apps were not found\n12ab Not an id\n'
`})
		code, out, errOut := runInventory(t, dir, "mas", bin, stdin)
		harness.Check(t, "exits 0", code == 0, errOut)
		inv := decode(t, "mas", out)
		harness.Check(t, "an indented line and a line with a name after the id give their id; a line with no leading number is skipped",
			reflect.DeepEqual(inv.Installed, entries("mas", "497799835", "409183694")), out)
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
