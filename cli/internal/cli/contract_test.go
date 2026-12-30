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
	"time"

	"github.com/virajp/bootstrap/cli/internal/contract"
	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
)

// envelope is the envelope of a --json command, as a test reads it.
type envelope struct {
	Contract int             `json:"contract"`
	Command  string          `json:"command"`
	OK       bool            `json:"ok"`
	Code     fail.Code       `json:"code"`
	Data     json.RawMessage `json:"data"`
	Errors   []contract.Item `json:"errors"`
	Warnings []contract.Item `json:"warnings"`
}

// readEnvelope parses <out>: one line of JSON, then a newline.
func readEnvelope(t *testing.T, out string) envelope {
	t.Helper()
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("stdout = %q, want one line", out)
	}
	var e envelope
	if err := json.Unmarshal([]byte(out), &e); err != nil {
		t.Fatalf("stdout = %q: %v", out, err)
	}
	if e.Contract != contract.Version || e.OK != (e.Code == fail.OK) {
		t.Errorf("envelope = %+v", e)
	}
	return e
}

func runArgs(args ...string) (fail.Code, string, string) {
	var stdout, stderr bytes.Buffer
	code := Run("dev", args, strings.NewReader(""), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// portsClone writes a clone that needs the engine <need>, with the tools
// a and b, whose ports lists are <a> and <b> (no key when empty). It gives
// the clone.
func portsClone(t *testing.T, need, a, b string) string {
	t.Helper()
	clone := t.TempDir()
	keys := catalogKeys + "default_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n"
	writeFile(t, filepath.Join(clone, "cli", "VERSION"), need+"\n", 0o644)
	writeFile(t, filepath.Join(clone, "repo", "categories.toml"), catalogFile, 0o644)
	writeFile(t, filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\na = { required = true }\n", 0o644)
	for name, ports := range map[string]string{"a": a, "b": b} {
		body := keys
		if ports != "" {
			body += "ports = " + ports + "\n"
		}
		if name == "a" {
			body += envKeys + runnerTOML
		}
		writeFile(t, filepath.Join(clone, "repo", "tools", name, "tools.toml"), body, 0o644)
	}
	return clone
}

// catalogPorts are the 21 ports that the tools of repo/tools/ declare,
// sorted by name (D14).
const catalogPorts = `["code:check","code:format","code:lint","code:lsp:check","code:precommit","code:sec","git:land:abandon","git:land:close","git:land:finish","git:land:open","git:merge:<branch>","git:worktree:clean","git:worktree:create","git:worktree:delete","git:worktree:setup","git:worktree:update","p:<id>:deploy","setup","test","test:e2e","test:golden"]`

// thisClone gives the root of this repository, a clone whose catalog is
// repo/tools/.
func thisClone(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestContractJSON(t *testing.T) {
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	// The catalog of this repository: its declared ports, sorted, and no
	// warning.
	code, out, errText := runArgs("contract", "--json", "--clone", thisClone(t))
	if code != fail.OK || errText != "" {
		t.Fatalf("code %d, stderr %q", code, errText)
	}
	e := readEnvelope(t, out)
	if e.Command != "contract" || e.Code != fail.OK || len(e.Warnings) != 0 {
		t.Errorf("envelope = %+v", e)
	}
	want := `{"versions":[1],"cli_version":"dev","commands":["contract","catalog","describe","lsp","migrate","sync","check","questions","add","remove","replace","detect","config get","config set","config unset","config show","mac questions","mac config get","mac config set","mac config unset","mac config show"],` +
		`"ports":` + catalogPorts + `}`
	if string(e.Data) != want {
		t.Errorf("data = %s, want %s", e.Data, want)
	}
	// A clone whose tools declare no ports: an empty list, no warning (D16).
	code, out, errText = runArgs("contract", "--json", "--clone", portsClone(t, "0.0.1", "", ""))
	e = readEnvelope(t, out)
	if code != fail.OK || errText != "" || len(e.Warnings) != 0 || !strings.HasSuffix(string(e.Data), `"ports":[]}`) {
		t.Errorf("no ports: code %d, envelope %+v, data %s, stderr %q", code, e, e.Data, errText)
	}
}

func TestContractText(t *testing.T) {
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	code, out, errText := runArgs("contract", "--clone", portsClone(t, "0.0.1", "", ""))
	if code != fail.OK || errText != "" || !strings.HasPrefix(out, "versions  1\nversion   dev\ncommands  contract, catalog, describe, lsp, migrate, sync, check, questions, add, remove, replace, detect,") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errText)
	}
}

// TestContractDeclaredPorts: the ports of contract are the ports that the
// tools of the catalog declare, sorted, each once (D3, D14); with --json and
// as text.
func TestContractDeclaredPorts(t *testing.T) {
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	clone := portsClone(t, "0.0.1", `[ "test", "code:lint" ]`, `[ "p:<id>:deploy" ]`)
	code, out, errText := runArgs("contract", "--json", "--clone", clone)
	e := readEnvelope(t, out)
	if code != fail.OK || errText != "" || len(e.Warnings) != 0 || !strings.HasSuffix(string(e.Data), `"ports":["code:lint","p:<id>:deploy","test"]}`) {
		t.Errorf("code %d, envelope %+v, data %s, stderr %q", code, e, e.Data, errText)
	}
	code, out, errText = runArgs("contract", "--clone", clone)
	if code != fail.OK || errText != "" || !strings.HasSuffix(out, "ports     code:lint, p:<id>:deploy, test\n") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errText)
	}
	// The config file gives the clone too.
	t.Setenv("BOOTSTRAP_CONFIG", writeConfig(t, "clone = \""+clone+"\"\n"))
	if code, out, _ := runArgs("contract", "--json"); code != fail.OK || !strings.Contains(out, `"ports":["code:lint","p:<id>:deploy","test"]`) {
		t.Errorf("config file: code %d, stdout %q", code, out)
	}
}

// TestContractNoCatalog: a clone that does not open is no error of contract
// (D4): exit 0, an empty list of ports and one warning, in the envelope with
// --json, else one line on stderr. A config file that does not parse stops
// it with code 2.
func TestContractNoCatalog(t *testing.T) {
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	empty := `"ports":[]}`
	newer := portsClone(t, "9.0.0", `[ "test" ]`, "")
	bad := portsClone(t, "0.0.1", `[ "test" ]`, `[ "test" ]`)
	cases := []struct {
		name, clone, message string
	}{
		{"a clone that needs a newer engine", newer, "bootstrap 1.0.0 is older than 9.0.0, the version that the clone needs"},
		{"a missing clone", filepath.Join(t.TempDir(), "none"), "VERSION of the clone is not MAJOR.MINOR.PATCH"},
		{"a catalog that does not open", bad, "task port 'test' is declared in"},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		code := Run("1.0.0", []string{"contract", "--json", "--clone", c.clone}, strings.NewReader(""), &stdout, &stderr)
		e := readEnvelope(t, stdout.String())
		if code != fail.OK || stderr.String() != "" || !strings.HasSuffix(string(e.Data), empty) || len(e.Errors) != 0 ||
			len(e.Warnings) != 1 || !strings.HasPrefix(e.Warnings[0].Message, "the clone of bootstrap did not open, so the list of ports is empty: ") ||
			!strings.Contains(e.Warnings[0].Message, c.message) {
			t.Errorf("%s: code %d, envelope %+v, data %s, stderr %q", c.name, code, e, e.Data, stderr.String())
		}
		stdout.Reset()
		code = Run("1.0.0", []string{"contract", "--clone", c.clone}, strings.NewReader(""), &stdout, &stderr)
		if code != fail.OK || !strings.HasSuffix(strings.TrimRight(stdout.String(), " \n"), "\nports") ||
			strings.Count(stderr.String(), "\n") != 1 || !strings.Contains(stderr.String(), c.message) {
			t.Errorf("%s: text: code %d, stdout %q, stderr %q", c.name, code, stdout.String(), stderr.String())
		}
	}
	t.Setenv("BOOTSTRAP_CONFIG", writeConfig(t, "jobs = \n"))
	if code, out, _ := runArgs("contract", "--json"); code != fail.Usage || !strings.Contains(out, `"data":null`) {
		t.Errorf("a bad config file: code %d, stdout %q", code, out)
	}
}

// TestContractLockWait checks that contract stops its wait for a lock that
// another sync holds: an empty list of ports and the one warning (D22).
func TestContractLockWait(t *testing.T) {
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	cache := t.TempDir()
	if err := os.Mkdir(cache+"/lock", 0o777); err != nil {
		t.Fatal(err)
	}
	writeFile(t, cache+"/lock/pid", strconv.Itoa(os.Getpid())+"\n", 0o644)
	old := contractLockWait
	contractLockWait = time.Millisecond
	t.Cleanup(func() { contractLockWait = old })
	var stdout, stderr bytes.Buffer
	code := Run("1.0.0", []string{"contract", "--json", "--cache-dir", cache}, strings.NewReader(""), &stdout, &stderr)
	e := readEnvelope(t, stdout.String())
	if code != fail.OK || stderr.String() != "" || !strings.HasSuffix(string(e.Data), `"ports":[]}`) || len(e.Warnings) != 1 ||
		e.Warnings[0].Message != "the clone of bootstrap did not open, so the list of ports is empty: another sync holds the clone" {
		t.Errorf("code %d, envelope %+v, stderr %q", code, e, stderr.String())
	}
}

// TestContractFetchWarning checks that a fetch that failed before a cached
// clone that does not open gives one warning with both reasons.
func TestContractFetchWarning(t *testing.T) {
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	cache := t.TempDir()
	url := filepath.Join(t.TempDir(), "none.git")
	if out, err := exec.Command("git", "init", "-q", "-b", "main", cache+"/repo").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if out, err := exec.Command("git", "-C", cache+"/repo", "remote", "add", "origin", url).CombinedOutput(); err != nil {
		t.Fatalf("git remote: %v %s", err, out)
	}
	last := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	writeFile(t, cache+"/"+core.FetchedName, last+"\n", 0o644)
	var stdout, stderr bytes.Buffer
	code := Run("1.0.0", []string{"contract", "--json", "--cache-dir", cache, "--url", url}, strings.NewReader(""), &stdout, &stderr)
	e := readEnvelope(t, stdout.String())
	if code != fail.OK || stderr.String() != "" || len(e.Warnings) != 1 ||
		!strings.Contains(e.Warnings[0].Message, "VERSION of the clone is not MAJOR.MINOR.PATCH") ||
		!strings.HasSuffix(e.Warnings[0].Message, "; the fetch of the clone failed") {
		t.Errorf("code %d, envelope %+v, stderr %q", code, e, stderr.String())
	}
}

func TestJSONUsageErrors(t *testing.T) {
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	cases := []struct {
		args    []string
		command string
		message string
	}{
		{[]string{"--json"}, "", "--json is not a command"},
		{[]string{"repo", "--json"}, "", "repo is not a command"},
		{[]string{"list", "--json"}, "list", "list has no flag --json"},
		{[]string{"tui", "--json"}, "tui", "tui has no flag --json"},
		{[]string{"version", "--json"}, "version", "version has no flag --json"},
		{[]string{"contract", "--json", "--yes"}, "contract", "contract has no flag --yes"},
		{[]string{"contract", "x", "--json"}, "contract", "contract takes no argument x"},
		{[]string{"mac", "add", "tool", "x", "--json"}, "mac add", "mac add has no flag --json"},
		{[]string{"mac", "check", "--json"}, "mac check", "mac check has no flag --json"},
		{[]string{"mac", "contract", "--json"}, "", "mac contract is not a command"},
		{[]string{"mac", "describe", "--json"}, "", "mac describe is not a command"},
		{[]string{"mac", "config", "get", "--json"}, "mac config get", "mac config get takes the wrong number of arguments"},
		{[]string{"mac", "config", "show", "tools", "--json"}, "mac config show", "mac config show takes the wrong number of arguments"},
		{[]string{"mac", "config", "show", "--format=json", "--json"}, "mac config show", "mac config show takes --json or --format, not both"},
		{[]string{"config", "--json"}, "config", "config needs get, set, unset or show"},
		{[]string{"config", "get", "--json"}, "config get", "config get takes the wrong number of arguments"},
		{[]string{"config", "get", "repo.repo_name", "--json", "--format", "toml"}, "config get", "config get takes --json or --format, not both"},
		{[]string{"config", "show", "--format=json", "--json"}, "config show", "config show takes --json or --format, not both"},
	}
	for _, c := range cases {
		code, out, errText := runArgs(c.args...)
		if code != fail.Usage {
			t.Errorf("%v: code %d, want 2", c.args, code)
			continue
		}
		e := readEnvelope(t, out)
		if e.Code != fail.Usage || e.Command != c.command || string(e.Data) != "null" || len(e.Errors) != 1 ||
			e.Errors[0].Code != fail.Usage || !strings.HasPrefix(e.Errors[0].Message, c.message) {
			t.Errorf("%v: envelope %+v, want command %q and the error %q", c.args, e, c.command, c.message)
		}
		if !strings.Contains(errText, c.message) {
			t.Errorf("%v: stderr %q, want the human line", c.args, errText)
		}
	}
}

func TestJSONHelpOnStderr(t *testing.T) {
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	code, out, errText := runArgs("contract", "--json", "-h")
	if code != fail.OK || !strings.HasPrefix(errText, "usage:") {
		t.Fatalf("code %d, stderr %q", code, errText)
	}
	if e := readEnvelope(t, out); e.Command != "contract" || string(e.Data) != "null" {
		t.Errorf("envelope = %+v", e)
	}
}

func TestConfigJSON(t *testing.T) {
	_, run := valuesRepo(t)
	code, out, errText := run("config", "get", "repo.repo_name", "--json")
	if code != fail.OK {
		t.Fatalf("code %d, stderr %q", code, errText)
	}
	e := readEnvelope(t, out)
	if e.Command != "config get" || string(e.Data) != `{"key":"repo.repo_name","value":"x","source":"file"}` {
		t.Errorf("envelope = %+v, data %s", e, e.Data)
	}
	code, out, _ = run("config", "show", "tools", "--json")
	if e := readEnvelope(t, out); code != fail.OK || e.Command != "config show" || string(e.Data) != `{"format":4,"tools":{"a":{"flag":false}}}` {
		t.Errorf("code %d, envelope %+v, data %s", code, e, e.Data)
	}
	// An error of the command: data null, the error with its code.
	code, out, _ = run("config", "get", "repo.nope", "--json")
	e = readEnvelope(t, out)
	if code != fail.Usage || string(e.Data) != "null" || len(e.Errors) != 1 || e.Errors[0].Code != fail.Usage ||
		!strings.Contains(e.Errors[0].Message, "is not a key of the values") {
		t.Errorf("code %d, envelope %+v", code, e)
	}
	// Without --json, the output stays.
	code, out, _ = run("config", "get", "repo.repo_name")
	if code != fail.OK || out != `{"key":"repo.repo_name","value":"x","source":"file"}`+"\n" {
		t.Errorf("code %d, stdout %q", code, out)
	}
}

func TestConfigSetUnsetJSON(t *testing.T) {
	_, run := valuesRepo(t)
	cases := []struct {
		args []string
		data string
	}{
		{[]string{"config", "set", "repo.product_name", "P"}, `{"key":"repo.product_name","value":"P"}`},
		{[]string{"config", "set", "repo.core_branches", `[ "main", "develop" ]`}, `{"key":"repo.core_branches","value":["main","develop"]}`},
		{[]string{"config", "set", "tools.a.flag", "true"}, `{"key":"tools.a.flag","value":true}`},
		{[]string{"config", "set", "releases.web", "MAJOR"}, `{"key":"releases.web","value":"MAJOR"}`},
		// The file keeps the higher level, so data holds it.
		{[]string{"config", "set", "releases.web", "MINOR"}, `{"key":"releases.web","value":"MAJOR"}`},
		{[]string{"config", "unset", "repo.product_name"}, `{"key":"repo.product_name"}`},
		// A key that is not set: the same data.
		{[]string{"config", "unset", "repo.product_name"}, `{"key":"repo.product_name"}`},
	}
	for _, c := range cases {
		code, out, errText := run(append(c.args, "--json")...)
		e := readEnvelope(t, out)
		if code != fail.OK || e.Command != c.args[0]+" "+c.args[1] || string(e.Data) != c.data || len(e.Warnings) != 0 {
			t.Errorf("%v: code %d, envelope %+v, data %s, stderr %q", c.args, code, e, e.Data, errText)
		}
	}
	// The info lines stay on stderr, out of the warnings (D48).
	code, out, errText := run("config", "set", "releases.web", "PATCH", "--json")
	if e := readEnvelope(t, out); code != fail.OK || len(e.Warnings) != 0 || !strings.Contains(errText, "releases.web stays MAJOR") {
		t.Errorf("code %d, envelope %+v, stderr %q", code, e, errText)
	}
	// A failure: data null.
	code, out, _ = run("config", "set", "repo.core_branches", "main", "--json")
	if e := readEnvelope(t, out); code != fail.Usage || string(e.Data) != "null" || len(e.Errors) != 1 {
		t.Errorf("code %d, envelope %+v", code, e)
	}
	code, out, _ = run("config", "unset", "repo.repo_name", "--json")
	if e := readEnvelope(t, out); code != fail.Usage || string(e.Data) != "null" || len(e.Errors) != 1 {
		t.Errorf("code %d, envelope %+v", code, e)
	}
	// Without --json, stdout stays empty.
	if code, out, _ := run("config", "set", "repo.product_name", "Q"); code != fail.OK || out != "" {
		t.Errorf("code %d, stdout %q", code, out)
	}
}

func TestQuestionsRunJSON(t *testing.T) {
	_, run := valuesRepo(t)
	code, out, errText := run("questions", "--json")
	if code != fail.OK {
		t.Fatalf("code %d, stderr %q", code, errText)
	}
	e := readEnvelope(t, out)
	var rows []map[string]any
	if err := json.Unmarshal(e.Data, &rows); err != nil || e.Command != "questions" || len(rows) != 1 || rows[0]["key"] != "name" {
		t.Errorf("envelope %+v, data %s (%v)", e, e.Data, err)
	}
	code, out, _ = run("questions", "nope", "--json")
	if e := readEnvelope(t, out); code != fail.Missing || e.Code != fail.Missing || len(e.Errors) != 1 || e.Errors[0].Code != fail.Missing {
		t.Errorf("code %d, envelope %+v", code, e)
	}
}

func TestCheckJSON(t *testing.T) {
	dir, run := valuesRepo(t)
	code, out, errText := run("check", "--json")
	e := readEnvelope(t, out)
	var data struct {
		Valid  bool `json:"valid"`
		Checks []struct {
			Name     string `json:"name"`
			Status   string `json:"status"`
			Findings []struct {
				Code     fail.Code `json:"code"`
				Severity string    `json:"severity"`
				Message  string    `json:"message"`
				Path     string    `json:"path"`
			} `json:"findings"`
		} `json:"checks"`
	}
	if err := json.Unmarshal(e.Data, &data); err != nil {
		t.Fatalf("data %s: %v", e.Data, err)
	}
	if code != e.Code || e.Command != "check" || data.Valid != (code == fail.OK) || len(data.Checks) != 12 || data.Checks[0].Name != "envs" {
		t.Errorf("code %d, envelope %+v, data %s, stderr %q", code, e, e.Data, errText)
	}
	// An unknown key: the values stage fails with one finding of the file.
	writeFile(t, filepath.Join(dir, "repo.toml"), "format = 4\nrepo_name = \"x\"\ncore_branches = [ \"main\" ]\nunknown_key = 1\n", 0o644)
	code, out, errText = run("check", "--json")
	e = readEnvelope(t, out)
	data.Checks = nil
	if err := json.Unmarshal(e.Data, &data); err != nil {
		t.Fatalf("data %s: %v", e.Data, err)
	}
	if code != fail.Usage || e.Code != fail.Usage || data.Valid || len(data.Checks) != 12 {
		t.Fatalf("code %d, envelope %+v, data %s, stderr %q", code, e, e.Data, errText)
	}
	v := data.Checks[1]
	if v.Name != "values" || v.Status != "fail" || len(v.Findings) != 1 || v.Findings[0].Path != ".config/bootstrap/repo.toml" ||
		!strings.Contains(v.Findings[0].Message, "unknown_key") || v.Findings[0].Code != fail.Usage {
		t.Errorf("values stage %+v", v)
	}
	for _, i := range []int{2, 3, 9} {
		if data.Checks[i].Status != "skipped" {
			t.Errorf("stage %+v, want skipped", data.Checks[i])
		}
	}
	// Without --json, stdout stays empty and the lines stay on stderr.
	code, out, plain := run("check")
	if code != fail.Usage || out != "" || !strings.Contains(plain, "unknown_key") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, plain)
	}
}

func TestCheckJSONEarlyFailure(t *testing.T) {
	setupEnv(t, "/nonexistent/bootstrap/config.toml")
	root := t.TempDir()
	t.Setenv("MISE_PROJECT_ROOT", root)
	t.Setenv("PWD", root)
	t.Chdir(root)
	code, out, _ := runArgs("check", "--json")
	e := readEnvelope(t, out)
	if code == fail.OK || e.Command != "check" || string(e.Data) != `{"valid":false,"checks":[]}` || len(e.Errors) == 0 {
		t.Errorf("code %d, envelope %+v, data %s", code, e, e.Data)
	}
}
