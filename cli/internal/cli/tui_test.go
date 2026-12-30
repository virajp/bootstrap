package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
)

// TestTUIStart: a step of migrate that did not run opens the TUI with the
// migration (D18). A change that is not committed, a missing file of the values
// folder and a Mac with no manifest stop with code 2.
func TestTUIStart(t *testing.T) {
	const (
		folder = ".config/bootstrap/"
		old    = "format = 1\n"
		first  = "has a change to make"
	)
	for name, c := range map[string]struct {
		mac      bool
		files    map[string]string // The committed files, below the home folder.
		dirty    string            // The file that changes after the commit.
		manifest bool
		want     bool
		code     fail.Code
		text     []string // The texts of stderr; nil for none.
	}{
		"a step":            {files: map[string]string{folder + "repo.toml": old, folder + "tools.toml": old}, want: true},
		"the values change": {files: map[string]string{folder + "repo.toml": old, folder + "tools.toml": old}, dirty: folder + "tools.toml", want: true},
		"another change": {files: map[string]string{folder + "repo.toml": old, folder + "tools.toml": old, "a.txt": "a\n"}, dirty: "a.txt", want: true, code: fail.Usage,
			text: []string{"a.txt has changes that are not committed", "nothing written", "Commit or discard the changes, then run bootstrap tui again"}},
		"no tools.toml": {files: map[string]string{folder + "repo.toml": old}, code: fail.Usage, text: []string{first, "Run bootstrap migrate, then bootstrap tui again"}},
		"only the old file": {files: map[string]string{".config/bootstrap.toml": old}, code: fail.Usage,
			text: []string{first}},
		"mac, a step":                              {mac: true, manifest: true, files: map[string]string{"macos.toml": old}, want: true},
		"mac, no config repo":                      {mac: true, manifest: true, files: map[string]string{"macos.toml": old, "a.txt": "a\n"}, dirty: "a.txt", want: true},
		"mac, the config repo change":              {mac: true, manifest: true, files: map[string]string{"macos.toml": "config_repo = \"~\"\n" + old, "a.txt": "a\n"}, dirty: "a.txt", want: true, code: fail.Usage, text: []string{"a.txt has changes that are not committed", "then run bootstrap mac tui again"}},
		"mac, the change below the old key backup": {mac: true, manifest: true, files: map[string]string{"macos.toml": "backup = \"~\"\n" + old, "a.txt": "a\n"}, dirty: "a.txt", want: true, code: fail.Usage, text: []string{"a.txt has changes that are not committed", "then run bootstrap mac tui again"}},
		"mac, no manifest":                         {mac: true, files: map[string]string{"macos.toml": old}, code: fail.Usage, text: []string{first, "Run bootstrap mac migrate, then bootstrap mac tui again"}},
	} {
		t.Run(name, func(t *testing.T) {
			root := realTemp(t)
			t.Setenv("HOME", root)
			// The manifest of the case, never the one of this Mac.
			cache := filepath.Join(root, "cache")
			t.Setenv("BOOTSTRAP_CACHE", cache)
			t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
			git := func(args ...string) {
				t.Helper()
				cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
				cmd.Env = core.GitEnv()
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v: %s", args, err, out)
				}
			}
			write := func(path, text string) {
				t.Helper()
				file := filepath.Join(root, path)
				if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for p, text := range c.files {
				write(p, text)
			}
			if c.manifest {
				write("cache/macos-generated.tsv", "")
				if got := macos.ManifestFile(os.Getenv); got != filepath.Join(cache, "macos-generated.tsv") {
					t.Fatalf("the manifest is %s", got)
				}
			}
			git("init", "-q")
			git("add", "-A")
			git("commit", "-q", "-m", "start")
			if c.dirty != "" {
				write(c.dirty, c.files[c.dirty]+"# changed\n")
			}
			sd := core.Side{Root: root, Values: filepath.Join(root, ".config/bootstrap"), Pwd: root}
			if c.mac {
				sd.Mac, sd.Values = true, filepath.Join(root, "macos.toml")
			}
			var stdout, stderr bytes.Buffer
			a := &app{stdout: &stdout, stderr: &stderr, getenv: os.Getenv, pwd: root}
			got, code := a.tuiStart(sd)
			if got != c.want || code != c.code {
				t.Errorf("the migration %v, code %d, want %v, code %d", got, code, c.want, c.code)
			}
			out := stdout.String() + stderr.String()
			for _, want := range c.text {
				if !strings.Contains(out, want) {
					t.Errorf("no %q in:\n%s", want, out)
				}
			}
			if c.text == nil && out != "" {
				t.Errorf("the output %q", out)
			}
		})
	}
}
