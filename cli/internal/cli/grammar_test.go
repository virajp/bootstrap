package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
)

// TestGrammar: add takes the kind word tool or pack, remove and replace take
// tool (D1). A name with no kind word is the old form, with the hint of the
// new form (D8). --exclude is for add pack only (D2). add pack of the repo side
// needs --project, which no other command takes. migrate takes no names
// (D17 i). detect has no --no, and --yes and --answer need --add (D7, D17 d).
func TestGrammar(t *testing.T) {
	cases := []struct {
		name string
		args []string
		msgs []string
	}{
		{"add with no kind", []string{"add", "node"}, []string{"add needs the kind word tool or pack before the names", "-> Use: bootstrap add tool node"}},
		{"mac add with no kind", []string{"mac", "add", "node", "uv"}, []string{"-> Use: bootstrap mac add tool node uv"}},
		{"remove with no kind", []string{"remove", "node"}, []string{"remove needs the kind word tool before the names", "-> Use: bootstrap remove tool node"}},
		{"mac remove with no kind", []string{"mac", "remove", "node"}, []string{"-> Use: bootstrap mac remove tool node"}},
		{"replace with no kind", []string{"replace", "a", "b"}, []string{"-> Use: bootstrap replace tool a b"}},
		{"remove pack", []string{"remove", "pack", "dev"}, []string{"remove takes the kind word tool only - there is no remove pack"}},
		{"replace pack", []string{"mac", "replace", "pack", "a", "b"}, []string{"mac replace takes the kind word tool only"}},
		{"add alone", []string{"add"}, []string{"add needs the kind word tool or pack", "usage: bootstrap add tool|pack <name...>"}},
		{"add tool alone", []string{"add", "tool"}, []string{"add tool needs at least one tool"}},
		{"add pack alone", []string{"mac", "add", "pack"}, []string{"mac add pack needs at least one pack"}},
		{"remove tool alone", []string{"remove", "tool"}, []string{"remove tool needs at least one tool"}},
		{"replace tool with one name", []string{"replace", "tool", "a"}, []string{"replace tool needs two tools", "usage: bootstrap replace tool <old> <new>"}},
		{"exclude of add tool", []string{"add", "tool", "a", "--exclude", "b"}, []string{"--exclude is only for add pack"}},
		{"exclude of remove", []string{"remove", "tool", "a", "--exclude", "b"}, []string{"remove has no flag --exclude"}},
		{"exclude with no value", []string{"add", "pack", "a", "--exclude="}, []string{"--exclude needs a value"}},
		{"add pack with no project", []string{"add", "pack", "a"}, []string{"add pack needs --project <name>", "-> Name the project of the pack, or the project of the root (folder = \".\") for a pack of the whole repository"}},
		{"add pack with no project, a dry run", []string{"add", "pack", "a", "--dry-run"}, []string{"add pack needs --project <name>"}},
		{"add pack with no project, --json", []string{"add", "pack", "a", "--json", "--yes"}, []string{"add pack needs --project <name>"}},
		{"project with no value", []string{"add", "pack", "a", "--project="}, []string{"--project needs a value", "[--exclude <member>] [--project <name>]"}},
		{"project of add tool", []string{"add", "tool", "a", "--project", "b"}, []string{"--project is only for add pack"}},
		{"project of remove", []string{"remove", "tool", "a", "--project", "b"}, []string{"remove has no flag --project"}},
		{"project of replace", []string{"replace", "tool", "a", "b", "--project", "c"}, []string{"replace has no flag --project"}},
		{"project of mac add pack", []string{"mac", "add", "pack", "a", "--project", "b"}, []string{"mac add pack has no flag --project"}},
		{"project of mac add tool", []string{"mac", "add", "tool", "a", "--project", "b"}, []string{"mac add tool has no flag --project"}},
		{"init, the alias of migrate, with names", []string{"init", "node", "uv"}, []string{"migrate takes no tool names", "-> Use: bootstrap add tool node uv"}},
		{"mac migrate with names", []string{"mac", "migrate", "a"}, []string{"-> Use: bootstrap mac add tool a"}},
		{"detect --no", []string{"detect", "--no"}, []string{"detect has no flag --no"}},
		{"detect --yes", []string{"detect", "--yes"}, []string{"detect --yes needs --add", "-> Add --add"}},
		{"mac detect --answer", []string{"mac", "detect", "--answer", "a.b=c"}, []string{"mac detect --answer needs --add"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupEnv(t, "/nonexistent/bootstrap/config.toml")
			var stdout, stderr bytes.Buffer
			if code := Run("dev", c.args, strings.NewReader(""), &stdout, &stderr); code != fail.Usage {
				t.Errorf("code %d, want %d; stderr %q", code, fail.Usage, stderr.String())
			}
			for _, m := range c.msgs {
				if !strings.Contains(stderr.String(), m) {
					t.Errorf("stderr %q lacks %q", stderr.String(), m)
				}
			}
		})
	}
}

// TestEndOfFlags: the first word -- ends the flags, and each word after it is a
// name, also when it starts with -.
func TestEndOfFlags(t *testing.T) {
	for _, c := range []struct {
		name  string
		args  []string
		names []string
		json  bool
	}{
		{"a value", []string{"set", "k", "--", "-3"}, []string{"set", "k", "-3"}, false},
		{"a flag before it", []string{"set", "--json", "k", "--", "-3"}, []string{"set", "k", "-3"}, true},
		{"a flag after it", []string{"set", "k", "--", "--json"}, []string{"set", "k", "--json"}, false},
		{"the help after it", []string{"set", "k", "--", "-h"}, []string{"set", "k", "-h"}, false},
		{"a second one", []string{"set", "k", "--", "--"}, []string{"set", "k", "--"}, false},
		{"the last word", []string{"get", "k", "--"}, []string{"get", "k"}, false},
	} {
		o, err := parse("config", c.args, "format json", true)
		if err != nil || !reflect.DeepEqual(o.names, c.names) || o.json != c.json || o.help {
			t.Errorf("%s: %v %+v", c.name, err, o)
		}
	}
	for _, c := range []struct {
		name string
		args []string
		msg  string
		json bool
	}{
		{"after a flag that needs a value", []string{"config", "get", "k", "--format", "--", "json"}, "--format needs a value", false},
		{"no argument", []string{"sync", "--", "-x"}, "sync takes no argument -x", false},
		{"no argument, --json after it", []string{"sync", "--", "--json"}, "sync takes no argument --json", false},
		{"no argument, --json before it", []string{"sync", "--json", "--", "-x"}, "sync takes no argument -x", true},
		{"the last word, no argument", []string{"sync", "--bogus", "--"}, "sync has no flag --bogus", false},
		{"before the command", []string{"--", "sync"}, "-- is not a command", false},
		{"mac, before the command", []string{"mac", "--", "sync"}, "mac -- is not a command", false},
		{"toml, --json after it", []string{"toml", "--", "--json"}, "bootstrap toml needs set", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			setupEnv(t, "/nonexistent/bootstrap/config.toml")
			var stdout, stderr bytes.Buffer
			if code := Run("dev", c.args, strings.NewReader(""), &stdout, &stderr); code != fail.Usage || !strings.Contains(stderr.String(), c.msg) {
				t.Errorf("code %d; stderr %q lacks %q", code, stderr.String(), c.msg)
			}
			if got := stdout.Len() > 0; got != c.json {
				t.Errorf("an envelope: %v, want %v: %q", got, c.json, stdout.String())
			}
		})
	}
	// A last -- has no effect: the command runs.
	var stdout, stderr bytes.Buffer
	if code := Run("dev", []string{"version", "--"}, strings.NewReader(""), &stdout, &stderr); code != fail.OK || stdout.String() != "dev\n" {
		t.Errorf("version --: code %d stdout %q stderr %q", code, stdout.String(), stderr.String())
	}
}

// TestParseKind: the kind word, the names after it, --exclude, --project and
// the flags of init and detect.
func TestParseKind(t *testing.T) {
	var stderr bytes.Buffer
	a := &app{stderr: &stderr}
	o, err := parse("add", []string{"pack", "dev", "--exclude", "uv", "--exclude=pack:security", "--project", "web", "--project=api"}, "dry-run yes exclude project answer jobs verbose", true)
	if err != nil {
		t.Fatal(err)
	}
	if code := a.kindWord(false, "add", "", &o); code != fail.OK {
		t.Fatalf("code %d: %s", code, stderr.String())
	}
	want := core.Item{Kind: core.AddPack, Names: []string{"dev"}, Exclude: []string{"uv", "pack:security"}, Projects: []string{"web", "api"}}
	if got := itemOf("add", o); !reflect.DeepEqual(got, want) {
		t.Errorf("item %+v, want %+v", got, want)
	}
	for _, c := range []struct {
		cmd  string
		args []string
		want core.Item
	}{
		{"add", []string{"tool", "a", "b"}, core.Item{Kind: core.AddTool, Names: []string{"a", "b"}}},
		{"remove", []string{"tool", "a"}, core.Item{Kind: core.RemoveTool, Names: []string{"a"}}},
		{"replace", []string{"tool", "a", "b"}, core.Item{Kind: core.Replace, Old: "a", New: "b"}},
	} {
		o, err := parse(c.cmd, c.args, "", true)
		if err != nil {
			t.Fatal(err)
		}
		if code := a.kindWord(false, c.cmd, "", &o); code != fail.OK {
			t.Fatalf("%s: code %d", c.cmd, code)
		}
		if got := itemOf(c.cmd, o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: item %+v, want %+v", c.cmd, got, c.want)
		}
	}
	// mac add pack needs no --project, and its usage line does not have it.
	o, err = parse("mac add", []string{"pack", "dev"}, "exclude project", true)
	if err != nil {
		t.Fatal(err)
	}
	if code := a.kindWord(true, "add", "", &o); code != fail.OK {
		t.Errorf("mac add pack: code %d: %s", code, stderr.String())
	}
	var usage bytes.Buffer
	if Run("dev", []string{"mac", "add"}, strings.NewReader(""), &usage, &usage); strings.Contains(usage.String(), "--project") {
		t.Errorf("mac add: %s", usage.String())
	}
	// --no-tui of migrate is an old flag that does nothing.
	if _, err = parse("migrate", []string{"--no-tui"}, "dry-run yes no-tui", false); err != nil {
		t.Errorf("migrate --no-tui: %v", err)
	}
	o, err = parse("detect", []string{"--add", "-y"}, "dry-run add yes answer", false)
	if err != nil || !o.add || !o.yes {
		t.Errorf("detect --add -y: %v %+v", err, o)
	}
}

// detectRepo makes the fixture of the detect tests: a clone with the tools a
// (a required member of base) and c, whose detect scripts match, and a
// repository whose values folder selects a. It gives the tools.toml of the
// folder, its first text and a function that runs bootstrap with the clone.
func detectRepo(t *testing.T) (string, string, func(args ...string) (fail.Code, string, string)) {
	t.Helper()
	if _, err := exec.LookPath("mise"); err != nil {
		t.Skip("mise is not available")
	}
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	clone, root := t.TempDir(), t.TempDir()
	const keys = catalogKeys + "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"
	writeFile(t, filepath.Join(clone, "cli", "VERSION"), "0.0.1\n", 0o644)
	writeFile(t, filepath.Join(clone, "repo", "categories.toml"), catalogFile, 0o644)
	writeFile(t, filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\na = { required = true }\n", 0o644)
	for tool, out := range map[string]string{
		"a": `{"result":"match","evidence":["f"],"message":"m","projects":["."]}`,
		"c": `{"result":"match","evidence":["g"],"message":"n"}`,
	} {
		body := keys
		if tool == "a" {
			body += envKeys + runnerTOML
		}
		writeFile(t, filepath.Join(clone, "repo", "tools", tool, "tools.toml"), body, 0o644)
		writeFile(t, filepath.Join(clone, "repo", "tools", tool, "scripts", "detect"), "#!/bin/bash\necho '"+out+"'\n", 0o755)
	}
	dir := filepath.Join(root, ".config", "bootstrap")
	writeFile(t, filepath.Join(dir, "repo.toml"), "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n", 0o644)
	values := filepath.Join(dir, "tools.toml")
	const text = "format = 4\n\n[tools.a]\n"
	writeFile(t, values, text, 0o644)
	// The sync copies a clone with a commit, and writes only to a clean tree.
	for _, dir := range []string{clone, root} {
		for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--no-gpg-sign", "-m", "c"}} {
			if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %s", args, out)
			}
		}
	}
	t.Setenv("MISE_PROJECT_ROOT", root)
	t.Setenv("BOOTSTRAP_VALUES", "")
	t.Chdir(root)
	t.Setenv("PWD", root)
	return values, text, func(args ...string) (fail.Code, string, string) {
		var stdout, stderr bytes.Buffer
		code := Run("dev", append(args, "--clone", clone), strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}
}

// writeFile writes <text> to <p> with the mode <mode>, and makes its folder.
func writeFile(t *testing.T, p, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

// TestDetectList: detect with no flag lists the tools, and exits 1 when a
// detected tool is not selected; it writes nothing (D7).
func TestDetectList(t *testing.T) {
	values, text, run := detectRepo(t)
	code, out, errs := run("detect")
	if code != fail.Other || !strings.Contains(out, "c") || !strings.Contains(errs, "c is found, but it is not selected") ||
		!strings.Contains(errs, "Run bootstrap add tool c, or bootstrap detect --add") {
		t.Errorf("code %d stdout %q stderr %q", code, out, errs)
	}
	// --dry-run without --add lists too.
	if code, _, errs := run("detect", "--dry-run"); code != fail.Other {
		t.Errorf("--dry-run: code %d stderr %q", code, errs)
	}
	if b, _ := os.ReadFile(values); string(b) != text {
		t.Errorf("detect wrote the values file: %q", b)
	}
	// Each detected tool selected: exit 0. The root project x is still to
	// write: it prints under Projects, not written, with the info line, and
	// the code stays 0 (D33).
	writeFile(t, values, text+"[tools.c]\n", 0o644)
	if code, out, errs := run("detect"); code != fail.OK || !strings.Contains(out, "No tool to add") ||
		!strings.Contains(out, "Projects, not written") || !strings.Contains(out+errs, "run bootstrap detect --add to write the projects") {
		t.Errorf("selected: code %d stdout %q stderr %q", code, out, errs)
	}
	if b, _ := os.ReadFile(values); string(b) != text+"[tools.c]\n" {
		t.Errorf("detect wrote the values file: %q", b)
	}
}

// TestDetectAdd: detect --add asks the consent, and --yes answers it; it
// writes a table for each detected tool that is not selected, and syncs one
// time (D7, D9). --add --dry-run writes nothing.
func TestDetectAdd(t *testing.T) {
	values, text, run := detectRepo(t)
	if code, _, errs := run("detect", "--add", "--dry-run"); code != fail.OK {
		t.Errorf("--add --dry-run: code %d stderr %q", code, errs)
	}
	if b, _ := os.ReadFile(values); string(b) != text {
		t.Errorf("--add --dry-run wrote the values file: %q", b)
	}
	// No terminal and no --yes: no consent, nothing written.
	if code, _, errs := run("detect", "--add"); code != fail.Usage || !strings.Contains(errs, "changes need --yes") {
		t.Errorf("--add with no consent: code %d stderr %q", code, errs)
	}
	if b, _ := os.ReadFile(values); string(b) != text {
		t.Errorf("--add with no consent wrote the values file: %q", b)
	}
	code, out, errs := run("detect", "--add", "--yes")
	if code != fail.OK {
		t.Fatalf("--add --yes: code %d stdout %q stderr %q", code, out, errs)
	}
	b, _ := os.ReadFile(values)
	if !strings.Contains(string(b), "[tools.c]") || !strings.Contains(string(b), "[tools.a]") {
		t.Errorf("--add --yes: values file %q", b)
	}
	// Then each detected tool is selected.
	if code, out, errs := run("detect"); code != fail.OK || !strings.Contains(out, "No tool to add") {
		t.Errorf("after --add: code %d stdout %q stderr %q", code, out, errs)
	}
}

// TestMacDetectAdd: mac detect --add --yes writes a table for each detected
// Mac tool, and each installed package of no Mac tool as an AddPackage item
// to the own [mise] tables of macos.toml, in one write and one sync (D7,
// D16 f). The inventory scripts of fmlaback and appcmd and the fake mise
// give the installed entries; an offered entry also adds the tool of the
// script that reported it, and goes into the own [install] of macos.toml. The fake mise runs the real one for each
// command but ls.
func TestMacDetectAdd(t *testing.T) {
	mise, err := exec.LookPath("mise")
	if err != nil {
		t.Skip("mise is not available")
	}
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	// The sync needs mise at ~/.local/bin/mise: the fake one is there.
	clone, cfg, home := t.TempDir(), filepath.Join(t.TempDir(), "bootstrap"), t.TempDir()
	bin := filepath.Join(home, ".local", "bin")
	writeFile(t, filepath.Join(clone, "cli", "VERSION"), "0.0.1\n", 0o644)
	writeFile(t, filepath.Join(clone, "macos", "categories.toml"), catalogFile, 0o644)
	writeFile(t, filepath.Join(clone, "macos", "packs.toml"), "[pack.base]\n", 0o644)
	writeFile(t, filepath.Join(clone, "macos", "tools", "pkgtool", "tools.toml"),
		"depends = [ \"fmlaback\" ]\n"+catalogKeys+"\n[install.pkgfmla]\nvia = \"fmla\"\n", 0o644)
	writeFile(t, filepath.Join(clone, "macos", "tools", "fmlaback", "tools.toml"),
		catalogKeys+"\n[installers.fmla]\nkind = \"terminal app\"\nrank = 1\n\n[installers.fcask]\nkind = \"desktop app\"\nrank = 2\n", 0o644)
	writeFile(t, filepath.Join(clone, "macos", "tools", "fmlaback", "scripts", "inventory"),
		"cat > /dev/null\necho '{\"installed\": [{\"key\": \"pkgfmla\", \"via\": \"fmla\"}, {\"key\": \"loosefmla\", \"via\": \"fmla\"}, {\"key\": \"loosecask\", \"via\": \"fcask\"}]}'\n", 0o755)
	writeFile(t, filepath.Join(clone, "macos", "tools", "appcmd", "tools.toml"),
		catalogKeys+macRunnerTOML+"\n[installers.app]\nkind = \"desktop app\"\nrank = 2\n", 0o644)
	writeFile(t, filepath.Join(clone, "macos", "tools", "appcmd", "scripts", "inventory"),
		"cat > /dev/null\necho '{\"installed\": [{\"key\": \"123\", \"via\": \"app\"}]}'\n", 0o755)
	writeFile(t, filepath.Join(bin, "mise"), "#!/bin/sh\nif [ \"$1\" = ls ]; then echo '{\"loosetool\": []}'; exit 0; fi\n"+
		"exec '"+mise+"' \"$@\"\n", 0o755)
	values := filepath.Join(cfg, "macos.toml")
	const text = "format = 4\n"
	writeFile(t, values, text, 0o644)
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--no-gpg-sign", "-m", "c"}} {
		if out, err := exec.Command("git", append([]string{"-C", cfg}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Dir(cfg))
	t.Chdir(cfg)
	t.Setenv("PWD", cfg)
	run := func(args ...string) (fail.Code, string, string) {
		var stdout, stderr bytes.Buffer
		code := Run("dev", append(append([]string{"mac"}, args...), "--no-bootstrap", "--clone", clone), strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}
	code, out, errs := run("detect", "--add", "--yes")
	if code != fail.OK {
		t.Fatalf("mac detect --add --yes: code %d stdout %q stderr %q", code, out, errs)
	}
	b, _ := os.ReadFile(values)
	for _, line := range []string{
		"[tools.pkgtool]", "[tools.appcmd]", "[tools.fmlaback]",
		"[install.loosetool]\nversion = \"latest\"\nvia = \"mise\"",
		"[install.loosefmla]\nvia = \"fmla\"", "[install.loosecask]\nvia = \"fcask\"", "[install.123]\nvia = \"app\"",
	} {
		if !strings.Contains(string(b), line+"\n") {
			t.Errorf("macos.toml has no line %s: %q", line, b)
		}
	}
	// The own mise entry goes into the own config; an entry of another via
	// never reaches a mise file.
	own, err := os.ReadFile(filepath.Join(home, ".config", "mise", "conf.d", "zz-macos", "mise.toml"))
	if err != nil || !strings.Contains(string(own), "[tools.loosetool]") || strings.Contains(string(own), "loosefmla") {
		t.Errorf("the own config: %v %q", err, own)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "mise", "conf.d", "pkgtool", "mise.toml")); err == nil {
		t.Error("the sync wrote a mise file for pkgtool, which has no mise entry")
	}
	if code, out, errs := run("detect"); code != fail.OK || !strings.Contains(out, "No tool to add") {
		t.Errorf("after --add: code %d stdout %q stderr %q", code, out, errs)
	}
}

// TestSkipText: the info line of a member of a pack that add pack leaves out
// (D16 d, D17 g).
func TestSkipText(t *testing.T) {
	for _, c := range []struct {
		s    core.Skip
		want string
	}{
		{core.Skip{Tool: "x", Why: "hosts"}, "x is left out: its hosts leave out this host"},
		{core.Skip{Tool: "x", Why: "selectable"}, "x is left out: it is not selectable; a tool that needs it selects it"},
		{core.Skip{Tool: "x", Why: "root_only"}, "x is left out: it is root_only, and this repository is a submodule"},
	} {
		if got := skipText(c.s); got != c.want {
			t.Errorf("skipText(%v) = %q, want %q", c.s, got, c.want)
		}
	}
}
