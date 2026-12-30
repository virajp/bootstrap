package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// The text of macos.toml of macConfig.
const macConfigText = "# Head.\nformat = 4\n\n# The package.\n[install.jq]\nvia = \"mise\"\nversion = \"1.7\"\n\n[tools.a]\nflag = false\n"

// macConfig is a scratch HOME with macos.toml, and a clone with the Mac tools
// a, b and back, which declares the via app. It gives the path of macos.toml,
// and a function that runs `bootstrap mac config <args> --clone <clone>`.
func macConfig(t *testing.T, text string) (string, func(args ...string) (fail.Code, string, string)) {
	t.Helper()
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	home, clone := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("PWD", home)
	file := filepath.Join(home, ".config", "bootstrap", "macos.toml")
	if text != "" {
		writeFile(t, file, text, 0o644)
	}
	writeFile(t, filepath.Join(clone, "cli", "VERSION"), "0.0.1\n", 0o644)
	writeFile(t, filepath.Join(clone, "macos", "categories.toml"), catalogFile, 0o644)
	writeFile(t, filepath.Join(clone, "macos", "packs.toml"), "[pack.base]\na = { required = true }\n", 0o644)
	writeFile(t, filepath.Join(clone, "macos", "tools", "a", "tools.toml"),
		catalogKeys+"\n[defaults]\nflag = true\ncount = 1\nlist = [ \"x\" ]\n\n[questions.name]\nquestion = \"N?\"\n"+macRunnerTOML, 0o644)
	writeFile(t, filepath.Join(clone, "macos", "tools", "b", "tools.toml"), catalogKeys+"\n[contributes.a]\nlist = [ \"y\" ]\n", 0o644)
	writeFile(t, filepath.Join(clone, "macos", "tools", "back", "tools.toml"), catalogKeys+"\n[installers.app]\nkind = \"desktop app\"\nrank = 1\n", 0o644)
	return file, func(args ...string) (fail.Code, string, string) {
		return runArgs(append(append([]string{"mac", "config"}, args...), "--clone", clone)...)
	}
}

func TestMacConfigGet(t *testing.T) {
	_, run := macConfig(t, macConfigText+"\n[tools.b]\n")
	for _, c := range []struct{ key, out string }{
		{"config_repo", `{"key":"config_repo","value":null,"source":"default"}`},
		{"install", `{"key":"install","value":{"jq":{"version":"1.7","via":"mise"}},"source":"file"}`},
		{"install.jq", `{"key":"install.jq","value":{"version":"1.7","via":"mise"},"source":"file"}`},
		{"install.jq.version", `{"key":"install.jq.version","value":"1.7","source":"file"}`},
		{`install."a.b".env.X`, `{"key":"install.\"a.b\".env.X","value":null,"source":"default"}`},
		{"tools.a.flag", `{"key":"tools.a.flag","value":false,"source":"file"}`},
		{"tools.a.count", `{"key":"tools.a.count","value":1,"source":"default"}`},
		{"tools.a.list", `{"key":"tools.a.list","value":["x","y"],"source":"contributed","contributed_by":["b"]}`},
		{"tools.a", `{"key":"tools.a","value":{"count":1,"flag":false,"list":["x","y"]},"source":"file","contributed_by":["b"]}`},
		{"tools.back.x", `{"key":"tools.back.x","value":null,"source":"unselected"}`},
	} {
		if code, out, errs := run("get", c.key, "--format", "json"); code != fail.OK || out != c.out+"\n" {
			t.Errorf("get %s: code %d, %s%s, want %s", c.key, code, out, errs, c.out)
		}
		code, out, errs := run("get", c.key, "--json")
		if e := readEnvelope(t, out); code != fail.OK || errs != "" || e.Command != "mac config get" || string(e.Data) != c.out {
			t.Errorf("get %s --json: code %d, %+v, %s", c.key, code, e, errs)
		}
	}
	if code, out, _ := run("get", "install.jq.version", "--format", "toml"); code != fail.OK || !strings.Contains(out, `value = "1.7"`) {
		t.Errorf("toml: code %d, %s", code, out)
	}
	// get never fetches: with no clone, a key of a tool stops, and each other
	// key does not need the catalog. The flag --clone sets the variable.
	t.Setenv("BOOTSTRAP_CLONE", "")
	if code, _, errs := runArgs("mac", "config", "get", "tools.a.flag"); code != fail.Usage || !strings.Contains(errs, "mac config get tools.a.flag needs the catalog") {
		t.Errorf("no clone: code %d, %s", code, errs)
	}
	if code, out, errs := runArgs("mac", "config", "get", "install.jq.via"); code != fail.OK || !strings.Contains(out, `"mise"`) {
		t.Errorf("no clone, install: code %d, %s%s", code, out, errs)
	}
}

// TestMacConfigKeys: each key that is not a key of the Mac is code 2, and
// nothing is written.
func TestMacConfigKeys(t *testing.T) {
	file, run := macConfig(t, macConfigText)
	const keys = "A key of the Mac is config_repo, install.<key> or tools.<tool>.<key>"
	const toolKeys = "Its keys are files, and its questions and defaults"
	all, edit := []string{"get", "set", "unset"}, []string{"set", "unset"}
	for _, c := range []struct {
		key   string
		verbs []string
		msgs  []string
	}{
		{"repo.repo_name", all, []string{"the first segment is not config_repo, install or tools", keys}},
		{"format", all, []string{keys}},
		{"bootstrap_commit", all, []string{keys}},
		{"overrides.install.x", all, []string{keys}},
		{"mise.settings", all, []string{keys}},
		{"migrations.keep", all, []string{keys}},
		{"config_repo.x", all, []string{keys}},
		{"tools", all, []string{keys}},
		{"install.", all, []string{"it is not a key path", keys}},
		{"install", edit, []string{"install names each own package", "install.<key>"}},
		{"tools.a", edit, []string{"tools.a names the table of a tool, not a key", "bootstrap mac add tool or bootstrap mac remove tool"}},
		{"tools.a.env", all, []string{"env is not a key of the tool a", toolKeys}},
		{"tools.a.projects", all, []string{"projects is not a key of the tool a", toolKeys}},
		{"tools.a.nope", edit, []string{"nope is not a key of the tool a", toolKeys}},
	} {
		for _, v := range c.verbs {
			args := []string{v, c.key}
			if v == "set" {
				args = append(args, `["x"]`)
			}
			code, _, errs := run(args...)
			for _, m := range c.msgs {
				if code != fail.Usage || !strings.Contains(errs, m) {
					t.Errorf("%s %s: code %d, %q lacks %q", v, c.key, code, errs, m)
				}
			}
		}
	}
	if code, _, errs := run("set", "tools.b.x", "y"); code != fail.Usage || !strings.Contains(errs, "x is not a key of the tool b") {
		t.Errorf("tools.b.x: code %d, %s", code, errs)
	}
	if b, _ := os.ReadFile(file); string(b) != macConfigText {
		t.Errorf("macos.toml changed:\n%s", b)
	}
}

func TestMacConfigSet(t *testing.T) {
	file, run := macConfig(t, macConfigText)
	const apply = "run bootstrap mac sync to apply it"
	for _, c := range []struct {
		args  []string
		data  string
		lines []string // stderr, without apply.
		text  string   // A part of macos.toml, or "-" and a part that is not there.
	}{
		{[]string{"set", "config_repo", "~/one"}, `{"key":"config_repo","value":"~/one"}`, nil, "config_repo = \"~/one\"\n"},
		{[]string{"set", "config_repo", "~/one"}, `{"key":"config_repo","value":"~/one"}`, nil, "config_repo = \"~/one\"\n"},
		{[]string{"set", "config_repo", "/two"}, `{"key":"config_repo","value":"/two"}`, []string{
			"the links of $HOME into ~/one stop the next sync - it names each one, replace it by hand",
			"the link that holds macos.toml must point to the new folder, and the new folder must have the file",
		}, "config_repo = \"/two\"\n"},
		{[]string{"unset", "config_repo"}, `{"key":"config_repo"}`, nil, "-config_repo"},
		{[]string{"set", "install.x", `{"via":"mise"}`}, `{"key":"install.x","value":{"version":"latest","via":"mise"}}`, nil, "[install.x]\nversion = \"latest\"\nvia = \"mise\"\n"},
		{[]string{"set", "install.x.version", "2"}, `{"key":"install.x.version","value":"2"}`, nil, "version = \"2\"\n"},
		{[]string{"set", "install.x.os", `["macos"]`}, `{"key":"install.x.os","value":["macos"]}`, nil, "os = [ \"macos\" ]\n"},
		{[]string{"unset", "install.x.version"}, `{"key":"install.x.version"}`, nil, "version = \"latest\"\n"},
		{[]string{"unset", "install.x"}, `{"key":"install.x"}`, nil, "-[install.x]"},
		{[]string{"set", "tools.a.count", "3"}, `{"key":"tools.a.count","value":3}`, nil, "count = 3\n"},
		{[]string{"unset", "tools.a.count"}, `{"key":"tools.a.count"}`, nil, "-count"},
	} {
		code, out, errs := run(append(c.args, "--json")...)
		e := readEnvelope(t, out)
		if code != fail.OK || e.Command != "mac config "+c.args[0] || string(e.Data) != c.data {
			t.Errorf("%q: code %d, %+v, data %s", c.args, code, e, e.Data)
		}
		var lines []string
		for _, l := range strings.Split(strings.TrimSpace(errs), "\n") {
			lines = append(lines, strings.TrimSpace(strings.TrimPrefix(l, "[INFO]")))
		}
		if want := append(append([]string{}, c.lines...), apply); !reflect.DeepEqual(lines, want) {
			t.Errorf("%q: stderr %q, want %q", c.args, lines, want)
		}
		b, _ := os.ReadFile(file)
		part, not := strings.CutPrefix(c.text, "-")
		if strings.Contains(string(b), part) == not {
			t.Errorf("%q: macos.toml, want %q:\n%s", c.args, c.text, b)
		}
	}
	if b, _ := os.ReadFile(file); string(b) != macConfigText {
		t.Errorf("the other lines changed:\n%s", b)
	}
	if code, _, errs := run("unset", "install.zz"); code != fail.OK || !strings.Contains(errs, "install.zz is not set") {
		t.Errorf("unset of no key: code %d, %s", code, errs)
	}
	if code, _, errs := run("set", "install.x", `{"via":"app"}`); code != fail.Usage || !strings.Contains(errs, `macos.toml: [install."x"] has via = "app", but no selected tool declares [installers.app]`) {
		t.Errorf("a bad via: code %d, %s", code, errs)
	}
}

func TestMacConfigShow(t *testing.T) {
	_, run := macConfig(t, macConfigText)
	const data = `{"format":4,"install":{"jq":{"version":"1.7","via":"mise"}},"tools":{"a":{"flag":false}}}`
	code, out, _ := run("show", "--json")
	if e := readEnvelope(t, out); code != fail.OK || e.Command != "mac config show" || string(e.Data) != data {
		t.Errorf("--json: code %d, %+v, %s", code, e, e.Data)
	}
	for form, want := range map[string]string{"json": `"flag": false`, "yaml": "flag: false", "toml": "flag = false"} {
		if code, out, errs := run("show", "--format", form); code != fail.OK || !strings.Contains(out, want) {
			t.Errorf("%s: code %d, %s%s", form, code, out, errs)
		}
	}
}

// TestMacConfigStops: no file, an older format and the old key stop each verb
// with code 2. Another problem stops only the writes.
func TestMacConfigStops(t *testing.T) {
	verbs := [][]string{{"get", "config_repo"}, {"set", "config_repo", "/x"}, {"unset", "config_repo"}, {"show"}}
	for _, c := range []struct {
		name, text string
		msgs       []string
		reads      bool // get and show pass.
	}{
		{"no file", "", []string{"macos.toml is not there", "Run bootstrap mac migrate"}, false},
		{"an older format", "format = 3\nbackup = \"/x\"\n", []string{"macos.toml has format = 3, and this bootstrap needs format = 4", "Run bootstrap mac migrate, then bootstrap mac sync"}, false},
		{"the key backup", "format = 4\nbackup = \"/x\"\n", []string{"macos.toml has the new name config_repo", "ename the key"}, false},
		{"another problem", "format = 4\nconfig_repo = \"/r\"\nnope = 1\n", []string{"nope is not a key of"}, true},
	} {
		file, run := macConfig(t, c.text)
		for _, v := range verbs {
			code, _, errs := run(v...)
			if c.reads && (v[0] == "get" || v[0] == "show") {
				if code != fail.OK {
					t.Errorf("%s: %s: code %d, %s", c.name, v[0], code, errs)
				}
				continue
			}
			for _, m := range c.msgs {
				if code != fail.Usage || !strings.Contains(errs, m) {
					t.Errorf("%s: %s: code %d, %q lacks %q", c.name, v[0], code, errs, m)
				}
			}
		}
		if b, _ := os.ReadFile(file); string(b) != c.text {
			t.Errorf("%s: macos.toml changed:\n%s", c.name, b)
		}
	}
	// A key of a tool also reads a file with another problem.
	_, run := macConfig(t, "format = 4\nnope = 1\n[tools.a]\ncount = 2\n")
	if code, out, errs := run("get", "tools.a.count"); code != fail.OK || !strings.Contains(out, `"value":2`) {
		t.Errorf("get of a tool key: code %d, %s%s", code, out, errs)
	}
}
