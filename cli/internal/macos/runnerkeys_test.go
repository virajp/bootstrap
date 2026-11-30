package macos

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/target"
)

// runnerIndex opens a Mac clone whose tool m declares [runner] with <runner>.
func runnerIndex(t *testing.T, runner string) *source.Index {
	t.Helper()
	clone := t.TempDir()
	for p, body := range map[string]string{
		"macos/categories.toml":    "[category.core]\ntitle = \"Core\"\n",
		"macos/tools/m/tools.toml": "summary = \"T\"\ncategory = \"core\"\n\n[runner]\n" + runner,
	} {
		p = filepath.Join(clone, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := source.Source{Root: clone, Side: source.Macos}.Open()
	if err != nil {
		t.Fatalf("open: %v", source.Messages(err))
	}
	return idx
}

// TestCheckMiseDeclared: the mise check with path and install_hint of
// [runner].
func TestCheckMiseDeclared(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	idx := runnerIndex(t, "path = \"~/opt/rt/bin/rt\"\ninstall_hint = \"get rt\"\n")
	good := filepath.Join(dir, "home", "opt", "rt", "bin")
	other := filepath.Join(dir, "brew", "bin")
	for _, d := range []string{good, other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "rt"), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	const msg = "[ERROR] rt must be installed with `get rt` at ~/opt/rt/bin/rt, not from a package manager (found: "
	for _, c := range []struct{ path, want string }{
		{good, ""},
		{other, msg + filepath.Join(other, "rt") + ")\n"},
		{filepath.Join(dir, "none"), msg + "no rt on PATH)\n"},
	} {
		var buf bytes.Buffer
		r := report.NewReport(&buf, report.Options{Prefix: Prefix})
		s := &state{r: r, e: &target.Env{Report: r}, pwd: dir, idx: idx,
			getenv: func(k string) string {
				if k == "PATH" {
					return c.path
				}
				return ""
			}}
		code := s.checkMise()
		if buf.String() != c.want || (code == 0) != (c.want == "") {
			t.Errorf("PATH=%s: code %d, output %q, want %q", c.path, code, buf.String(), c.want)
		}
	}
}

// TestBootstrapDeclared: the bootstrap step runs bootstrap of [runner], and
// its texts name the words before the first flag.
func TestBootstrapDeclared(t *testing.T) {
	idx := runnerIndex(t, "bootstrap = [ \"rt\", \"boot\", \"--yes\", \"-q\" ]\nown_folder = \"yy-own\"\n")
	for _, rc := range []string{"0", "3"} {
		bin, home := t.TempDir(), t.TempDir()
		if err := os.WriteFile(filepath.Join(bin, "rt"), []byte("#!/bin/sh\n[ \"$*\" = \"boot --yes -q\" ] || exit 9\nexit "+rc+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		r := report.NewReport(&buf, report.Options{Prefix: Prefix})
		s := &state{r: r, e: &target.Env{Report: r}, idx: idx, stdout: &buf, stderr: &buf,
			getenv: func(k string) string {
				switch k {
				case "PATH":
					return bin
				case "HOME":
					return home
				}
				return ""
			}}
		code := s.bootstrap()
		out := buf.String()
		if !strings.Contains(out, "Running rt boot --yes -q") {
			t.Errorf("rc %s: no step line in %q", rc, out)
		}
		if rc == "0" && (code != 0 || !strings.Contains(out, "rt boot done")) {
			t.Errorf("rc 0: code %d, output %q", code, out)
		}
		if rc == "3" && (code == 0 || !strings.Contains(out, "rt boot failed with exit code 3")) {
			t.Errorf("rc 3: code %d, output %q", code, out)
		}
	}
	if got := (&state{idx: idx}).ownTool(); got != "yy-own" {
		t.Errorf("own tool %q", got)
	}
	if got := (&state{}).ownTool(); got != "zz-macos" {
		t.Errorf("own tool without an index %q", got)
	}
}

// TestBootstrapPath: a bootstrap command given as a path, absolute or under
// ~/, runs that file without a search of PATH.
func TestBootstrapPath(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "rt"), []byte("#!/bin/sh\n[ \"$*\" = \"boot --yes\" ] || exit 9\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ cmd, want string }{
		{"~/.local/bin/rt", "~/.local/bin/rt boot done"},
		{filepath.Join(bin, "rt"), filepath.Join(bin, "rt") + " boot done"},
		{"~/.local/bin/none", "~/.local/bin/none boot failed with exit code 127"},
	} {
		idx := runnerIndex(t, "bootstrap = [ \""+c.cmd+"\", \"boot\", \"--yes\" ]\n")
		var buf bytes.Buffer
		r := report.NewReport(&buf, report.Options{Prefix: Prefix})
		s := &state{r: r, e: &target.Env{Report: r}, idx: idx, stdout: &buf, stderr: &buf,
			getenv: func(k string) string {
				if k == "HOME" {
					return home
				}
				return "" // no PATH: a path command needs no search
			}}
		code := s.bootstrap()
		out := buf.String()
		if !strings.Contains(out, c.want) || (code == 0) != strings.HasSuffix(c.want, "done") {
			t.Errorf("%s: code %d, output %q, want %q", c.cmd, code, out, c.want)
		}
	}
}

// TestBootstrapRelative: a relative bootstrap command with a "/" is found
// and run under HOME, the folder it runs in, not the folder of the engine.
func TestBootstrapRelative(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "bin", "rt"), []byte("#!/bin/sh\n[ \"$*\" = \"boot --yes\" ] || exit 9\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir()) // the engine runs in another folder
	for _, c := range []struct{ cmd, want string }{
		{"bin/rt", "bin/rt boot done"},
		{"./bin/rt", "./bin/rt boot done"},
		{"bin/none", "bin/none boot failed with exit code 127"},
	} {
		idx := runnerIndex(t, "bootstrap = [ \""+c.cmd+"\", \"boot\", \"--yes\" ]\n")
		var buf bytes.Buffer
		r := report.NewReport(&buf, report.Options{Prefix: Prefix})
		s := &state{r: r, e: &target.Env{Report: r}, idx: idx, stdout: &buf, stderr: &buf,
			getenv: func(k string) string {
				if k == "HOME" {
					return home
				}
				return ""
			}}
		code := s.bootstrap()
		out := buf.String()
		if !strings.Contains(out, c.want) || (code == 0) != strings.HasSuffix(c.want, "done") {
			t.Errorf("%s: code %d, output %q, want %q", c.cmd, code, out, c.want)
		}
	}
	if got := (&state{getenv: func(string) string { return "/h" }}).command("./x/y"); got != "" {
		t.Errorf("command of a missing relative path = %q", got)
	}
}

// TestCommandPathAbsolute: a bare name found through an empty or a relative
// PATH entry is made absolute against the folder of the engine, because the
// command runs in HOME.
func TestCommandPathAbsolute(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"rt", filepath.Join("bin", "rb")} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	for _, c := range []struct{ name, path, want string }{
		{"rt", ":/none", filepath.Join(dir, "rt")},
		{"rb", "bin", filepath.Join(dir, "bin", "rb")},
		{"rn", "bin", ""},
	} {
		s := &state{getenv: func(k string) string {
			if k == "PATH" {
				return c.path
			}
			return "/h"
		}}
		if got := s.command(c.name); got != c.want {
			t.Errorf("command(%q) with PATH %q = %q, want %q", c.name, c.path, got, c.want)
		}
	}
}
