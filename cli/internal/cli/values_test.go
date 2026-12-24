package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/format"
)

// valuesRepo makes the fixture of the config tests: a clone with the tools
// a (selected, with defaults and a question) and b (not selected), and a
// repository with a values folder. It gives the folder and a function that
// runs bootstrap with the clone.
func valuesRepo(t *testing.T) (string, func(args ...string) (fail.Code, string, string)) {
	t.Helper()
	dir, _, run := valuesRepoClone(t)
	return dir, run
}

// valuesRepoClone is valuesRepo, and it also gives the clone.
func valuesRepoClone(t *testing.T) (string, string, func(args ...string) (fail.Code, string, string)) {
	t.Helper()
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	clone, root := t.TempDir(), t.TempDir()
	const keys = catalogKeys + "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"
	writeFile(t, filepath.Join(clone, "cli", "VERSION"), "0.0.1\n", 0o644)
	writeFile(t, filepath.Join(clone, "repo", "categories.toml"), catalogFile, 0o644)
	writeFile(t, filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\na = { required = true }\n", 0o644)
	writeFile(t, filepath.Join(clone, "repo", "tools", "a", "tools.toml"), keys+envKeys+"\n[defaults]\nflag = true\ncount = 1\nlist = [ \"x\" ]\n\n[questions.name]\nquestion = \"N?\"\n"+runnerTOML, 0o644)
	writeFile(t, filepath.Join(clone, "repo", "tools", "b", "tools.toml"), keys+"\n[defaults]\nflag = true\n", 0o644)
	dir := filepath.Join(root, ".config", "bootstrap")
	writeFile(t, filepath.Join(dir, "repo.toml"), "# Head.\nformat = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n\n[branches.main]\n# The landing.\nlanding = \"pr\"\n", 0o644)
	writeFile(t, filepath.Join(dir, "tools.toml"), "format = 4\n\n[tools.a]\nflag = false\n", 0o644)
	if out, err := exec.Command("git", "-C", root, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("git init: %s", out)
	}
	t.Setenv("MISE_PROJECT_ROOT", root)
	t.Setenv("BOOTSTRAP_VALUES", "")
	t.Setenv("PWD", root)
	return dir, clone, func(args ...string) (fail.Code, string, string) {
		var stdout, stderr bytes.Buffer
		code := Run("dev", append(args, "--clone", clone), strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}
}

func TestConfigGet(t *testing.T) {
	_, run := valuesRepo(t)
	cases := []struct {
		args []string
		out  string
	}{
		{[]string{"repo.repo_name"}, `{"key":"repo.repo_name","value":"x","source":"file"}`},
		{[]string{"repo.branches.main.landing"}, `{"key":"repo.branches.main.landing","value":"pr","source":"file"}`},
		{[]string{"repo.branches.develop.landing"}, `{"key":"repo.branches.develop.landing","value":"direct-merge","source":"default"}`},
		{[]string{`repo.branches."release.1".landing`}, `{"key":"repo.branches.\"release.1\".landing","value":"direct-merge","source":"default"}`},
		{[]string{"repo.branches"}, `{"key":"repo.branches","value":{"main":{"landing":"pr"}},"source":"file"}`},
		{[]string{"repo.core_branches"}, `{"key":"repo.core_branches","value":["main"],"source":"file"}`},
		{[]string{"repo.environments"}, `{"key":"repo.environments","value":null,"source":"default"}`},
		{[]string{"repo.commits.style"}, `{"key":"repo.commits.style","value":"conventional","source":"default"}`},
		{[]string{"repo.product_name"}, `{"key":"repo.product_name","value":null,"source":"default"}`},
		{[]string{"releases.web"}, `{"key":"releases.web","value":"NONE","source":"default"}`},
		{[]string{"tools.a.flag"}, `{"key":"tools.a.flag","value":false,"source":"file"}`},
		{[]string{"tools.a.count"}, `{"key":"tools.a.count","value":1,"source":"default"}`},
		{[]string{"tools.a.name"}, `{"key":"tools.a.name","value":null,"source":"default"}`},
		{[]string{"tools.a.env"}, `{"key":"tools.a.env","value":["dev"],"source":"default"}`},
		{[]string{"tools.b.flag"}, `{"key":"tools.b.flag","value":null,"source":"unselected"}`},
		{[]string{"tools.b.env"}, `{"key":"tools.b.env","value":null,"source":"unselected"}`},
		{[]string{"tools.nope.key"}, `{"key":"tools.nope.key","value":null,"source":"unselected"}`},
		{[]string{"repo.repo_name", "--format", "toml"}, "key = \"repo.repo_name\"\nvalue = \"x\"\nsource = \"file\""},
		{[]string{"repo.repo_name", "--format", "yaml"}, "key: repo.repo_name\nvalue: x\nsource: file"},
		{[]string{"repo.product_name", "--format", "toml"}, "key = \"repo.product_name\"\nsource = \"default\""},
	}
	for _, c := range cases {
		code, out, errText := run(append([]string{"config", "get"}, c.args...)...)
		if code != fail.OK || strings.TrimSpace(out) != c.out {
			t.Errorf("%v: code %d, out %q, want %q (%s)", c.args, code, out, c.out, errText)
		}
	}
	for _, key := range []string{"repo.nope", "repo", "other.x", "repo..x", `repo."a`} {
		if code, _, errText := run("config", "get", key); code != fail.Usage || !strings.Contains(errText, "is not a key of the values") {
			t.Errorf("%s: code %d, %s", key, code, errText)
		}
	}
	// A file that does not parse is a read failure.
	dir := os.Getenv("MISE_PROJECT_ROOT") + "/.config/bootstrap"
	writeFile(t, dir+"/releases.toml", "web = \n", 0o644)
	if code, _, _ := run("config", "get", "releases.web"); code != fail.Other {
		t.Errorf("a bad file: code %d", code)
	}
}

// contribRepo makes the fixture of the contributed values: the tool a
// (base) with a list default, and the tool c (selected) that contributes to
// a list item and a key that a does not have. The values file sets the list
// of a when <list> is not empty.
func contribRepo(t *testing.T, list string) (string, string) {
	t.Helper()
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	clone, root := t.TempDir(), t.TempDir()
	const keys = catalogKeys + "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"
	writeFile(t, filepath.Join(clone, "cli", "VERSION"), "0.0.1\n", 0o644)
	writeFile(t, filepath.Join(clone, "repo", "categories.toml"), catalogFile, 0o644)
	writeFile(t, filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\na = { required = true }\n", 0o644)
	writeFile(t, filepath.Join(clone, "repo", "tools", "a", "tools.toml"), keys+envKeys+"\n[defaults]\nlist = [ \"x\" ]\nflag = true\n"+runnerTOML, 0o644)
	writeFile(t, filepath.Join(clone, "repo", "tools", "c", "tools.toml"), keys+"\n[contributes.a]\nlist = [ \"y\" ]\n\n[contributes.a.extra]\nk = \"v\"\n", 0o644)
	dir := filepath.Join(root, ".config", "bootstrap")
	writeFile(t, filepath.Join(dir, "repo.toml"), "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\n", 0o644)
	tools := "format = 4\n\n[tools.c]\n"
	if list != "" {
		tools += "\n[tools.a]\nlist = " + list + "\n"
	}
	writeFile(t, filepath.Join(dir, "tools.toml"), tools, 0o644)
	if out, err := exec.Command("git", "-C", root, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("git init: %s", out)
	}
	t.Setenv("MISE_PROJECT_ROOT", root)
	t.Setenv("BOOTSTRAP_VALUES", "")
	t.Setenv("PWD", root)
	return clone, root
}

// getOut runs bootstrap config get <args> and gives the code and stdout.
func getOut(args ...string) (fail.Code, string, string) {
	var stdout, stderr bytes.Buffer
	code := Run("dev", append([]string{"config", "get"}, args...), strings.NewReader(""), &stdout, &stderr)
	return code, strings.TrimSpace(stdout.String()), stderr.String()
}

// TestConfigGetContributed: a tools.* key gives the merged value, with the
// contributions of the selected tools (D15, D20), from --clone or
// BOOTSTRAP_CLONE (D27).
func TestConfigGetContributed(t *testing.T) {
	clone, _ := contribRepo(t, "")
	cases := []struct{ key, out string }{
		{"tools.a.extra", `{"key":"tools.a.extra","value":{"k":"v"},"source":"contributed","contributed_by":["c"]}`},
		{"tools.a.extra.k", `{"key":"tools.a.extra.k","value":"v","source":"contributed","contributed_by":["c"]}`},
		{"tools.a.list", `{"key":"tools.a.list","value":["x","y"],"source":"contributed","contributed_by":["c"]}`},
		{"tools.a.flag", `{"key":"tools.a.flag","value":true,"source":"default"}`},
		{"tools.a", `{"key":"tools.a","value":{"flag":true,"list":["x","y"],"extra":{"k":"v"},"env":["dev"]},"source":"contributed","contributed_by":["c"]}`},
		{"tools.c", `{"key":"tools.c","value":{"env":["dev"]},"source":"file"}`},
	}
	for _, c := range cases {
		if code, out, errText := getOut(c.key, "--clone", clone); code != fail.OK || out != c.out {
			t.Errorf("--clone %s: code %d, out %s, want %s (%s)", c.key, code, out, c.out, errText)
		}
		t.Setenv("BOOTSTRAP_CLONE", clone)
		if code, out, errText := getOut(c.key); code != fail.OK || out != c.out {
			t.Errorf("BOOTSTRAP_CLONE %s: code %d, out %s, want %s (%s)", c.key, code, out, c.out, errText)
		}
		t.Setenv("BOOTSTRAP_CLONE", "")
	}
	// A value of the file with contributed entries: source file, and the
	// contributing tools.
	clone, _ = contribRepo(t, `[ "z" ]`)
	want := `{"key":"tools.a.list","value":["x","y","z"],"source":"file","contributed_by":["c"]}`
	if code, out, errText := getOut("tools.a.list", "--clone", clone); code != fail.OK || out != want {
		t.Errorf("file and contributed: code %d, out %s, want %s (%s)", code, out, want, errText)
	}
}

// TestConfigGetEngine: get gives the value that a sync uses (D34): an
// engine key round-trips through set, and an override of the values file
// wins over the merge, with source file.
func TestConfigGetEngine(t *testing.T) {
	clone, root := contribRepo(t, "")
	run := func(args ...string) (fail.Code, string, string) {
		var stdout, stderr bytes.Buffer
		code := Run("dev", append(args, "--clone", clone), strings.NewReader(""), &stdout, &stderr)
		return code, strings.TrimSpace(stdout.String()), stderr.String()
	}
	if code, out, errText := run("config", "get", "tools.c.env"); code != fail.OK || out != `{"key":"tools.c.env","value":["dev"],"source":"default"}` {
		t.Errorf("env default: code %d, out %s (%s)", code, out, errText)
	}
	if code, _, errText := run("config", "set", "tools.c.env", `["dev","ci"]`); code != fail.OK {
		t.Fatalf("set env: code %d (%s)", code, errText)
	}
	if code, out, errText := run("config", "get", "tools.c.env"); code != fail.OK || out != `{"key":"tools.c.env","value":["dev","ci"],"source":"file"}` {
		t.Errorf("env after set: code %d, out %s (%s)", code, out, errText)
	}
	tools := filepath.Join(root, ".config", "bootstrap", "tools.toml")
	writeFile(t, tools, "format = 4\n\n[tools.c]\n\n[overrides.tools.a]\nlist = [ \"o\" ]\nflag = false\n", 0o644)
	cases := []struct{ key, out string }{
		{"tools.a.list", `{"key":"tools.a.list","value":["o"],"source":"file"}`},
		{"tools.a.flag", `{"key":"tools.a.flag","value":false,"source":"file"}`},
		{"tools.a.extra.k", `{"key":"tools.a.extra.k","value":"v","source":"contributed","contributed_by":["c"]}`},
	}
	for _, c := range cases {
		if code, out, errText := run("config", "get", c.key); code != fail.OK || out != c.out {
			t.Errorf("override %s: code %d, out %s, want %s (%s)", c.key, code, out, c.out, errText)
		}
	}
}

// TestConfigGetDerived: get runs the derive scripts of the catalog, in the
// order of the merge of a sync (D35): a value that a derive script gives has
// the source derived, the file wins over it, and the mise tables of a derive
// script are not values. The whole table has its env (D36).
func TestConfigGetDerived(t *testing.T) {
	clone, root := contribRepo(t, "")
	derive := filepath.Join(clone, "repo", "tools", "a", "scripts", "derive")
	writeFile(t, derive, "cat > /dev/null\n"+`printf '{"flag": false, "made": "%s", "mise": {"settings": {"x": 1}}}\n' "$(basename "$PWD")"`+"\n", 0o644)
	made := filepath.Base(root)
	cases := []struct{ key, out string }{
		{"tools.a.made", `{"key":"tools.a.made","value":"` + made + `","source":"derived"}`},
		{"tools.a.flag", `{"key":"tools.a.flag","value":false,"source":"derived"}`},
		{"tools.a.list", `{"key":"tools.a.list","value":["x","y"],"source":"contributed","contributed_by":["c"]}`},
		{"tools.a.mise", `{"key":"tools.a.mise","value":null,"source":"default"}`},
		{"tools.a", `{"key":"tools.a","value":{"flag":false,"list":["x","y"],"extra":{"k":"v"},"made":"` + made + `","env":["dev"]},"source":"derived","contributed_by":["c"]}`},
		{"tools.c", `{"key":"tools.c","value":{"env":["dev"]},"source":"file"}`},
	}
	for _, c := range cases {
		if code, out, errText := getOut(c.key, "--clone", clone); code != fail.OK || out != c.out {
			t.Errorf("derived %s: code %d, out %s, want %s (%s)", c.key, code, out, c.out, errText)
		}
	}
	// The file wins over a derive script; its env is in the table.
	writeFile(t, filepath.Join(root, ".config", "bootstrap", "tools.toml"), "format = 4\n\n[tools.c]\n\n[tools.a]\nflag = true\nenv = [ \"dev\", \"ci\" ]\n", 0o644)
	cases = []struct{ key, out string }{
		{"tools.a.flag", `{"key":"tools.a.flag","value":true,"source":"file"}`},
		{"tools.a", `{"key":"tools.a","value":{"flag":true,"list":["x","y"],"extra":{"k":"v"},"made":"` + made + `","env":["dev","ci"]},"source":"file","contributed_by":["c"]}`},
		{"tools.a.env", `{"key":"tools.a.env","value":["dev","ci"],"source":"file"}`},
	}
	for _, c := range cases {
		if code, out, errText := getOut(c.key, "--clone", clone); code != fail.OK || out != c.out {
			t.Errorf("file over derived %s: code %d, out %s, want %s (%s)", c.key, code, out, c.out, errText)
		}
	}
	// A derive script that fails stops get, as it stops a sync.
	writeFile(t, derive, "cat > /dev/null\necho broken >&2\nexit 1\n", 0o644)
	if code, out, errText := getOut("tools.c", "--clone", clone); code != fail.Usage || out != "" || !strings.Contains(errText, "broken") {
		t.Errorf("failed derive: code %d, out %s (%s)", code, out, errText)
	}
}

// TestConfigGetNoCatalog: with no clone and no cache clone, get of a
// tools.* key stops with code 2, prints no value and fetches nothing (D23,
// D34). A repo.* key needs no catalog. A cache clone is read with no fetch.
func TestConfigGetNoCatalog(t *testing.T) {
	clone, _ := contribRepo(t, `[ "z" ]`)
	cache := t.TempDir()
	t.Setenv("BOOTSTRAP_CACHE", cache)
	// A fetch from this URL fails.
	url := "file://" + t.TempDir() + "/no-such-origin"
	t.Setenv("BOOTSTRAP_URL", url)
	for _, key := range []string{"tools.a.list", "tools.a.extra", "tools.a.env"} {
		if code, out, errText := getOut(key); code != fail.Usage || out != "" || !strings.Contains(errText, "needs the catalog") {
			t.Errorf("no catalog %s: code %d, out %s (%s)", key, code, out, errText)
		}
	}
	if code, out, errText := getOut("tools.a.list", "--json"); code != fail.Usage || !strings.Contains(out, `"data":null`) || !strings.Contains(out, "needs the catalog") {
		t.Errorf("no catalog --json: code %d, out %s (%s)", code, out, errText)
	}
	if code, out, errText := getOut("repo.repo_name"); code != fail.OK || out != `{"key":"repo.repo_name","value":"x","source":"file"}` {
		t.Errorf("no catalog, repo key: code %d, out %s (%s)", code, out, errText)
	}
	if entries, _ := os.ReadDir(cache); len(entries) != 0 {
		t.Errorf("no catalog: the cache has %d entries, want none (no fetch)", len(entries))
	}
	// A cache clone with the origin of the URL: read as it is, with no fetch.
	repo := filepath.Join(cache, "repo")
	if out, err := exec.Command("cp", "-R", clone+"/.", repo).CombinedOutput(); err != nil {
		t.Fatalf("cp: %s", out)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"remote", "add", "origin", url}} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	want := `{"key":"tools.a.list","value":["x","y","z"],"source":"file","contributed_by":["c"]}`
	if code, out, errText := getOut("tools.a.list"); code != fail.OK || out != want {
		t.Errorf("cache clone: code %d, out %s, want %s (%s)", code, out, want, errText)
	}
	if _, err := os.Stat(filepath.Join(cache, "fetched")); err == nil {
		t.Errorf("cache clone: get fetched")
	}
}

func TestConfigShow(t *testing.T) {
	_, run := valuesRepo(t)
	code, out, _ := run("config", "show", "--format", "json")
	if code != fail.OK || !strings.Contains(out, `"repo": {`) || !strings.Contains(out, `"tools": {`) || !strings.Contains(out, `"releases": {}`) {
		t.Errorf("show: %d\n%s", code, out)
	}
	code, out, _ = run("config", "show", "repo", "--format", "toml")
	if code != fail.OK || !strings.Contains(out, "repo_name = \"x\"") || strings.Contains(out, "[repo]") {
		t.Errorf("show repo: %d\n%s", code, out)
	}
	if code, out, _ := run("config", "show", "releases", "--format", "yaml"); code != fail.OK || strings.TrimSpace(out) != "{}" {
		t.Errorf("show releases: %d %q", code, out)
	}
	if code, _, _ := run("config", "show", "nope"); code != fail.Usage {
		t.Errorf("show nope: %d", code)
	}
}

func TestConfigSet(t *testing.T) {
	dir, run := valuesRepo(t)
	read := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		return string(b)
	}
	// A repo key: comments stay, and the sync line shows (D9, D26).
	code, _, errText := run("config", "set", "repo.product_name", "P")
	if code != fail.OK || !strings.Contains(errText, "run bootstrap sync to apply it") {
		t.Errorf("set product_name: %d %s", code, errText)
	}
	if r := read("repo.toml"); !strings.Contains(r, `product_name = "P"`) || !strings.Contains(r, "# The landing.") || !strings.HasPrefix(r, "# Head.") {
		t.Errorf("repo.toml:\n%s", r)
	}
	// A key without a sync: no sync line (D90).
	if code, _, errText := run("config", "set", "repo.topology", "multi-repo"); code != fail.OK || strings.Contains(errText, "sync") {
		t.Errorf("set topology: %d %s", code, errText)
	}
	if code, _, _ := run("config", "set", "repo.core_branches", `["main","develop"]`); code != fail.OK {
		t.Errorf("set core_branches: %d", code)
	}
	if code, _, errText := run("config", "set", "repo.core_branches", "main"); code != fail.Usage || !strings.Contains(errText, "needs a JSON value") {
		t.Errorf("set a list as text: %d %s", code, errText)
	}
	// A result that breaks a rule writes nothing (D27).
	before := read("repo.toml")
	if code, _, errText := run("config", "set", "repo.branches.feature.landing", "pr"); code != fail.Usage || !strings.Contains(errText, "not in core_branches") {
		t.Errorf("set a branch that is not core: %d %s", code, errText)
	}
	if code, _, _ := run("config", "set", "repo.branches.main.landing", "fast"); code != fail.Usage {
		t.Errorf("set a value outside the enum: %d", code)
	}
	if read("repo.toml") != before {
		t.Error("a refused set wrote repo.toml")
	}
	// tools keys: typed by the catalog (D23, D86).
	for _, c := range []struct{ key, value, want string }{
		{"tools.a.count", "3", "count = 3"},
		{"tools.a.flag", "true", "flag = true"},
		{"tools.a.name", "n", `name = "n"`},
		{"tools.a.list", `["y"]`, `list = [ "y" ]`},
		{"tools.a.env", `["dev"]`, `env = [ "dev" ]`},
		{"tools.a.files", `{".gitignore":{"x":{"$mode":"remove"}}}`, `[tools.a.files.".gitignore".x]`},
	} {
		code, _, errText := run("config", "set", c.key, c.value)
		if code != fail.OK || !strings.Contains(errText, "run bootstrap sync to apply it") || !strings.Contains(read("tools.toml"), c.want) {
			t.Errorf("set %s: %d %s\n%s", c.key, code, errText, read("tools.toml"))
		}
	}
	for _, c := range []struct{ key, value, msg string }{
		{"tools.a.count", "x", "needs an integer"},
		{"tools.a.bogus", "1", "bogus is not a key of the tool a"},
		{"tools.zz.k", "1", "zz is not a bootstrap tool"},
		{"tools.b.flag", "true", "Run bootstrap add tool b"},
		{"tools.a", "{}", "names the table of a tool"},
	} {
		if code, _, errText := run("config", "set", c.key, c.value); code != fail.Usage || !strings.Contains(errText, c.msg) {
			t.Errorf("set %s: %d %s", c.key, code, errText)
		}
	}
}

func TestConfigReleases(t *testing.T) {
	dir, run := valuesRepo(t)
	file := filepath.Join(dir, "releases.toml")
	steps := []struct{ level, info, want string }{
		{"PATCH", "releases.web = PATCH", "web = \"PATCH\""},
		{"MAJOR", "releases.web = MAJOR", "web = \"MAJOR\""},
		{"MINOR", "releases.web stays MAJOR: it is higher than MINOR", "web = \"MAJOR\""},
	}
	for _, s := range steps {
		code, _, errText := run("config", "set", "releases.web", s.level)
		b, _ := os.ReadFile(file)
		if code != fail.OK || !strings.Contains(errText, s.info) || strings.Contains(errText, "sync") || !strings.Contains(string(b), s.want) || !strings.HasPrefix(string(b), "format = 4") {
			t.Errorf("set %s: %d %s\n%s", s.level, code, errText, b)
		}
	}
	if code, _, _ := run("config", "set", "releases.web", "HUGE"); code != fail.Usage {
		t.Errorf("a bad level: %d", code)
	}
	if code, _, _ := run("config", "unset", "releases.web"); code != fail.OK {
		t.Errorf("unset: %d", code)
	}
	if b, _ := os.ReadFile(file); strings.Contains(string(b), "web") {
		t.Errorf("unset left:\n%s", b)
	}
}

func TestConfigUnset(t *testing.T) {
	dir, run := valuesRepo(t)
	if code, _, errText := run("config", "unset", "repo.repo_name"); code != fail.Usage || !strings.Contains(errText, "required key") {
		t.Errorf("unset a required key: %d %s", code, errText)
	}
	if code, _, _ := run("config", "unset", "repo.branches.main"); code != fail.OK {
		t.Errorf("unset a table: %d", code)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "repo.toml"))
	if strings.Contains(string(b), "[branches") {
		t.Errorf("repo.toml:\n%s", b)
	}
	if code, _, errText := run("config", "unset", "repo.product_name"); code != fail.OK || !strings.Contains(errText, "is not set") {
		t.Errorf("unset an absent key: %d %s", code, errText)
	}
	if code, _, _ := run("config", "unset", "tools.a.flag"); code != fail.OK {
		t.Errorf("unset a tool key: %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "tools.toml")); strings.Contains(string(b), "flag") || !strings.Contains(string(b), "[tools.a]") {
		t.Errorf("tools.toml:\n%s", b)
	}
}

func TestConfigLayout(t *testing.T) {
	dir, run := valuesRepo(t)
	root := filepath.Dir(filepath.Dir(dir))
	// D24: no values folder.
	if err := os.Rename(dir, root+"/kept"); err != nil {
		t.Fatal(err)
	}
	if code, _, errText := run("config", "get", "repo.repo_name"); code != fail.Usage || !strings.Contains(errText, "Run bootstrap migrate") {
		t.Errorf("no folder: %d %s", code, errText)
	}
	// D28: the old file alone.
	writeFile(t, root+"/.config/bootstrap.toml", "format = 2\n", 0o644)
	if code, _, errText := run("config", "get", "repo.repo_name"); code != fail.Usage || !strings.Contains(errText, "has format = 2, and this bootstrap needs format = 4") {
		t.Errorf("old form: %d %s", code, errText)
	}
	// D19: BOOTSTRAP_VALUES skips the stop of the old form.
	t.Setenv("BOOTSTRAP_VALUES", root+"/kept")
	if code, out, errText := run("config", "get", "repo.repo_name"); code != fail.OK || !strings.Contains(out, `"x"`) {
		t.Errorf("BOOTSTRAP_VALUES: %d %s %s", code, out, errText)
	}
	t.Setenv("BOOTSTRAP_VALUES", "")
	// D29: both.
	if err := os.Rename(root+"/kept", dir); err != nil {
		t.Fatal(err)
	}
	if code, _, errText := run("config", "get", "repo.repo_name"); code != fail.Usage || !strings.Contains(errText, "Remove one") {
		t.Errorf("both: %d %s", code, errText)
	}
	// D88: a folder without tools.toml.
	_ = os.Remove(root + "/.config/bootstrap.toml")
	_ = os.Remove(dir + "/tools.toml")
	if code, _, errText := run("config", "get", "repo.repo_name"); code != fail.Usage || !strings.Contains(errText, "has no tools.toml") {
		t.Errorf("no tools.toml: %d %s", code, errText)
	}
	// settings needs no values.
	if code, _, _ := run("settings"); code != fail.OK {
		t.Errorf("settings: %d", code)
	}
}

// TestConfigProjects: config set writes a [projects.<name>] table and a
// projects list of a tool; a name of no project is code 2; config unset of
// a project that a tool lists is code 2 and names the tools (D5, D7, D12).
func TestConfigProjects(t *testing.T) {
	dir, run := valuesRepo(t)
	code, out, errText := run("config", "set", "repo.projects.web", `{"folder":"apps/web"}`, "--json")
	if e := readEnvelope(t, out); code != fail.OK || string(e.Data) != `{"key":"repo.projects.web","value":{"folder":"apps/web"}}` {
		t.Fatalf("set a project: %d %+v %s", code, e, errText)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "repo.toml")); !strings.Contains(string(b), "[projects.web]\nfolder = \"apps/web\"") || !strings.Contains(string(b), "# The landing.") {
		t.Errorf("repo.toml:\n%s", b)
	}
	if code, _, errText := run("config", "set", "repo.projects.web.folder", "apps/site"); code != fail.OK || !strings.Contains(errText, "run bootstrap sync to apply it") {
		t.Errorf("set a project folder: %d %s", code, errText)
	}
	if code, _, errText := run("config", "set", "repo.projects.Web", `{"folder":"w"}`); code != fail.Usage || !strings.Contains(errText, "lowercase kebab case") {
		t.Errorf("a bad name: %d %s", code, errText)
	}
	if code, _, errText := run("config", "set", "tools.a.projects", `["api"]`); code != fail.Usage || !strings.Contains(errText, "names api, which is not a [projects.<name>] table") {
		t.Errorf("an unknown project: %d %s", code, errText)
	}
	if code, _, errText := run("config", "set", "tools.a.projects", `["web"]`); code != fail.OK {
		t.Fatalf("link a: %d %s", code, errText)
	}
	if code, out, _ := run("config", "get", "tools.a.projects"); code != fail.OK || strings.TrimSpace(out) != `{"key":"tools.a.projects","value":["web"],"source":"file"}` {
		t.Errorf("get: %d %s", code, out)
	}
	if code, _, errText := run("config", "unset", "repo.projects.web"); code != fail.Usage || !strings.Contains(errText, "the project web is in the projects of the tools a") {
		t.Errorf("unset a listed project: %d %s", code, errText)
	}
	if code, _, errText := run("config", "unset", "repo.projects"); code != fail.Usage || !strings.Contains(errText, "tools a") {
		t.Errorf("unset the projects: %d %s", code, errText)
	}
	if code, _, errText := run("config", "unset", "tools.a.projects"); code != fail.OK {
		t.Fatalf("unlink a: %d %s", code, errText)
	}
	if code, _, errText := run("config", "unset", "repo.projects.web"); code != fail.OK {
		t.Errorf("unset a free project: %d %s", code, errText)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "repo.toml")); strings.Contains(string(b), "projects") {
		t.Errorf("repo.toml:\n%s", b)
	}
	if code, out, _ := run("config", "get", "tools.a.projects"); code != fail.OK || strings.TrimSpace(out) != `{"key":"tools.a.projects","value":[],"source":"default"}` {
		t.Errorf("get the default: %d %s", code, out)
	}
}

// TestConfigSetNull: TOML has no null, so a null in the value gives code 2 and
// no write.
func TestConfigSetNull(t *testing.T) {
	dir, run := valuesRepo(t)
	file := filepath.Join(dir, "tools.toml")
	before, _ := os.ReadFile(file)
	for _, c := range []struct{ key, value string }{
		{"tools.a.list", `["y", null]`},
		{"tools.a.list", `null`},
		{"tools.a.files", `{".gitignore":{"x":null,"y":1}}`},
		{"tools.a.files.x", `null`},
	} {
		if code, _, errText := run("config", "set", c.key, c.value); code != fail.Usage || !strings.Contains(errText, "null") {
			t.Errorf("set %s %s: %d %s", c.key, c.value, code, errText)
		}
		if got, _ := os.ReadFile(file); !bytes.Equal(got, before) {
			t.Fatalf("set %s %s: the file changed:\n%s", c.key, c.value, got)
		}
	}
}

// TestShowControl: no command writes a character of a key or of a value that
// controls the terminal, and an output in a format still reads as the values.
func TestShowControl(t *testing.T) {
	const name, bad = "k\u009b\u202e", "v\x1b\u009b\u202ey"
	dir, run := valuesRepo(t)
	clean := func(what, out string) {
		t.Helper()
		if i := strings.IndexFunc(out, func(r rune) bool { return r != '\n' && r != '\t' && !strconv.IsPrint(r) }); i >= 0 {
			t.Errorf("%s: a raw character at %d: %q", what, i, out)
		}
	}
	file := filepath.Join(dir, "repo.toml")
	base, _ := os.ReadFile(file)
	head := strings.Replace(string(base), `repo_name = "x"`, `repo_name = "`+"v\\u001b\u009b\u202ey"+`"`, 1)
	writeFile(t, file, head+"\n[members.\""+name+"\"]\nfolder = \"a\u202eb\"\ntype = \"sibling\"\nurl = \"u\\n\u009b\"\n\n[projects.p]\nfolder = \"l\\n\\tm\"\n", 0o644)
	for _, form := range []string{"json", "yaml", "toml"} {
		code, out, errText := run("config", "show", "repo", "--format", form)
		if code != fail.OK {
			t.Fatalf("%s: %d %s", form, code, errText)
		}
		clean("config show "+form, out)
		p := filepath.Join(t.TempDir(), "out")
		writeFile(t, p, out, 0o644)
		text, stderr, err := format.YQ("-p", form, "-o", "json", ".", p)
		if err != nil {
			t.Fatalf("%s: %s", form, stderr)
		}
		var got struct {
			Name     string `json:"repo_name"`
			Members  map[string]struct{ Folder, URL string }
			Projects map[string]struct{ Folder string }
		}
		if err := json.Unmarshal([]byte(text), &got); err != nil || got.Name != bad || got.Members[name].Folder != "a\u202eb" || got.Members[name].URL != "u\n\u009b" || got.Projects["p"].Folder != "l\n\tm" {
			t.Errorf("%s: %v, got %+v", form, err, got)
		}
		if form == "toml" {
			if _, err := toml.Decode(out, &map[string]any{}); err != nil || strings.Contains(out, `\x`) {
				t.Errorf("not TOML 1.0: %v\n%s", err, out)
			}
		}
	}
	// A member name with other characters stops describe.
	writeFile(t, file, head+"\n[members.m]\nfolder = \"a\u202eb\"\ntype = \"sibling\"\nurl = \"u\u009b\"\n", 0o644)
	for _, args := range [][]string{{"config", "get", "repo.repo_name"}, {"config", "get", "repo.repo_name", "--json"}, {"describe"}, {"describe", "--json"}} {
		code, out, errText := run(args...)
		if code != fail.OK {
			t.Fatalf("%v: %d %s", args, code, errText)
		}
		clean(strings.Join(args, " "), out+errText)
	}

	// The errors name the key on one line. A file that does not parse names it
	// in the text of the parser.
	const key = "\"k\\n\\u001b\u009b\u202e\""
	tools := filepath.Join(dir, "tools.toml")
	for _, c := range []struct {
		file, text string
		args       []string
		code       fail.Code
	}{
		{file, string(base) + "\n[" + key + "]\n", []string{"check"}, fail.Usage},
		{tools, "format = 4\n" + key + " = 1\n", []string{"check"}, fail.Usage},
		{tools, "format = 4\n[tools." + key + "]\n", []string{"check"}, fail.Missing},
		{tools, "format = 4\n[overrides.tools]\n" + key + " = 1\n", []string{"check"}, fail.Usage},
		{file, string(base) + "\n[x]\n" + key + " = 1\n" + key + " = 2\n", []string{"config", "show", "repo"}, fail.Other},
	} {
		old, _ := os.ReadFile(c.file)
		writeFile(t, c.file, c.text, 0o644)
		code, out, errText := run(c.args...)
		if code != c.code || !strings.Contains(errText, `k\n`) {
			t.Errorf("%v with %q: code %d: %s", c.args, c.text, code, errText)
		}
		clean(strings.Join(c.args, " ")+" with "+c.text, out+errText)
		writeFile(t, c.file, string(old), 0o644)
	}
	code, out, errText := run("add", "tool", "k\n\x1b\u202e", "--yes")
	if code != fail.Missing || !strings.Contains(errText, `k\n`) {
		t.Errorf("add tool: code %d: %s", code, errText)
	}
	clean("add tool", out+errText)
}
