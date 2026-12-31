// Package macostools renders each Mac tool with the sample values file, and
// compares the shared mise values of the two sides. The cases came from
// test:macos-tools (.config/mise/tasks/test/macos-tools, lines 1 to 416).
//
// The seed format case: no [files] table of a tools.toml gives
// `mode = "seed"` to a target of format json, yaml or toml. The render case:
// the first real run exits 4 when a tool has `stage = "init"`, else 0, the
// second run exits 0, the example selects each tool of macos/tools/, and each
// .json, .yaml/.yml and .toml file of the temporary HOME parses. The missing
// question case: the example without the answer `ssh_vault` of 1password
// exits 2. The init case: `bootstrap mac migrate` migrates the old form of the
// example, then `bootstrap mac sync` runs. The git cases: a forge is
// selected when its email is set, the group email needs one, a selected forge
// needs its auth key, <forge>_match and the signing key give its lines, and a
// <forge>_agent that no tool gives stops the sync. The ssh-agent case: each
// ssh-agent contribution gives a socket and a sign_program. The ssh forge
// cases: a Host block for each forge, which ssh -G reads, with the
// IdentityAgent of <forge>_agent, else of the pick. The CHROME_EXECUTABLE
// cases: the mise shell files export the executable of the chromium pick, and
// nothing with no pick. A real sync of the example exits 0, or 1 with only
// the error of the 1Password agent script, because a scratch HOME has no
// agent socket. The drift cases: a mise tool on both sides of repo/tools/ and
// macos/tools/ has one version and one `depends`, a mise setting on both
// sides has one value, and a fixture proves that the check finds a
// difference.
package macostools

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

var (
	// tree is a git copy of cli/ and macos/ of the working tree, so a run can
	// record its commit.
	tree string
	// example is the sample values file.
	example string
	// miseDirs are the real mise folders, so `mise x <tool>@latest`
	// resolves from the mise cache when a case changes HOME and XDG_*.
	miseDirs []string
)

func TestMain(m *testing.M) { harness.Main(m, setup, "macos", "repo") }

func setup() error {
	example = filepath.Join(harness.Root, "macos", "examples", "macos.toml")
	tree = filepath.Join(harness.Tmp, "tree")
	// repo/migrations holds the library of the Mac format steps.
	for _, d := range []string{"cli", "macos", "repo/migrations"} {
		if err := harness.CopyTree(filepath.Join(harness.Root, d), filepath.Join(tree, d)); err != nil {
			return err
		}
	}
	for _, args := range [][]string{{"init", "--quiet", "-b", "main"}, {"add", "-A"},
		{"commit", "--quiet", "--no-verify", "-m", "tree"}} {
		if out, err := harness.GitErr(tree, args...); err != nil {
			return fmt.Errorf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	home := os.Getenv("HOME")
	data := os.Getenv("MISE_DATA_DIR")
	if data == "" {
		x := os.Getenv("XDG_DATA_HOME")
		if x == "" {
			x = filepath.Join(home, ".local", "share")
		}
		data = filepath.Join(x, "mise")
	}
	cache := os.Getenv("MISE_CACHE_DIR")
	if cache == "" {
		x := os.Getenv("XDG_CACHE_HOME")
		if x == "" {
			x = filepath.Join(home, ".cache")
		}
		cache = filepath.Join(x, "mise")
	}
	miseDirs = []string{"MISE_DATA_DIR=" + data, "MISE_CACHE_DIR=" + cache}
	return nil
}

// macCase is one isolated environment with a copy of the example.
type macCase struct {
	t      *testing.T
	name   string
	dir    string
	home   string
	config string
	env    []string
	runs   int
	log    string
	code   int
}

// newCase is setup_case: a new isolated environment with a copy of the
// example in a git config folder.
func newCase(t *testing.T, name string) *macCase {
	dir := harness.Dir(t)
	c := &macCase{t: t, name: name, dir: dir, home: filepath.Join(dir, "home"), config: filepath.Join(dir, "xdg/config/bootstrap")}
	for _, d := range []string{"home", "xdg/cache", "xdg/config", "xdg/state", "xdg/data", "tmp", "xdg/config/bootstrap"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gitconfig := filepath.Join(dir, "gitconfig")
	harness.WriteFile(t, gitconfig, "")
	fakes := fakeBrewBin(t, dir)
	c.env = harness.SetEnv(harness.Env(), append([]string{
		"MISE_ENV", "BOOTSTRAP_URL", "BOOTSTRAP_CLONE", "BOOTSTRAP_VALUES", "MACOS_SETUP_REPO_PATH",
		"HOME=" + c.home,
		"XDG_CACHE_HOME=" + filepath.Join(dir, "xdg/cache"),
		"XDG_CONFIG_HOME=" + filepath.Join(dir, "xdg/config"),
		"XDG_STATE_HOME=" + filepath.Join(dir, "xdg/state"),
		"XDG_DATA_HOME=" + filepath.Join(dir, "xdg/data"),
		"BOOTSTRAP_CACHE=" + filepath.Join(dir, "xdg/cache/bootstrap"),
		"GIT_CONFIG_GLOBAL=" + gitconfig,
		"GIT_CONFIG_NOSYSTEM=1",
		"TMPDIR=" + filepath.Join(dir, "tmp"),
		// The check and before scripts of homebrew run this brew, never the
		// brew of the Mac.
		"BOOTSTRAP_BREW=" + filepath.Join(fakes, "brew"),
	}, miseDirs...)...)
	harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), harness.ReadFile(example))
	c.git("init", "--quiet", c.config)
	c.commitConfig()
	return c
}

// fakeBrewBin makes the folder fakes/ of the case folder <dir> with a fake
// brew and a fake mas. Each logs its arguments to fakes.log of <dir> and
// lists nothing, so no case reads the packages of the Mac that runs it.
func fakeBrewBin(t *testing.T, dir string) string {
	t.Helper()
	bin := filepath.Join(dir, "fakes")
	log := filepath.Join(dir, "fakes.log")
	for _, name := range []string{"brew", "mas"} {
		f := filepath.Join(bin, name)
		harness.WriteFile(t, f, "#!/bin/sh\nprintf '%s %s\\n' \""+name+"\" \"$*\" >> '"+log+"'\n")
		if err := os.Chmod(f, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return bin
}

// git runs git without the config of the user, hooks, signing or identity.
func (c *macCase) git(args ...string) {
	c.t.Helper()
	all := append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com",
		"-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "-c", "init.defaultBranch=main"}, args...)
	cmd := harness.Cmd{Dir: c.dir, Env: harness.SetEnv(c.env, "GIT_CONFIG_GLOBAL=/dev/null"), Args: append([]string{"git"}, all...)}
	if code, out := cmd.Run(); code != 0 {
		c.t.Fatalf("git %s: exit %d\n%s", strings.Join(args, " "), code, out)
	}
}

// commitConfig commits each file of the config folder.
func (c *macCase) commitConfig() {
	c.git("-C", c.config, "add", "-A")
	c.git("-C", c.config, "commit", "--quiet", "--no-verify", "--allow-empty", "-m", "config")
}

// engine runs the engine in <dir>, as its entry task does, with the output
// in the next log file.
func (c *macCase) engine(dir string, args ...string) {
	c.runs++
	c.log = filepath.Join(c.dir, fmt.Sprintf("run-%d.txt", c.runs))
	f, err := os.Create(c.log)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	cmd := harness.Cmd{Dir: dir, Env: harness.SetEnv(c.env, "BOOTSTRAP_CLONE="+tree), Out: f,
		Args: append([]string{harness.Bin}, args...)}
	c.code, _ = cmd.Run()
}

// runReal is run_real: a real run of `bootstrap mac sync`.
func (c *macCase) runReal() {
	c.engine(c.dir, "mac", "sync", "--no-bootstrap")
}

func (c *macCase) logText() string { return harness.ReadFile(c.log) }

func (c *macCase) pass(msg string) { harness.Pass(c.t, c.name+": "+msg) }

func (c *macCase) fail(msg string) { harness.Fail(c.t, c.name+": "+msg, c.logText()) }

func (c *macCase) check(ok bool, passMsg, failMsg string) {
	if ok {
		c.pass(passMsg)
	} else {
		c.fail(failMsg)
	}
}

func (c *macCase) checkExit(want int) {
	c.check(c.code == want, fmt.Sprintf("exit %d", c.code), fmt.Sprintf("exit %d, expected %d", c.code, want))
}

// agentError is the error line of the default-ssh-agent script of 1password,
// the ssh-agent pick of the example: a scratch HOME has no agent socket.
const agentError = "[ERROR] 1password: the 1Password SSH agent is off: in 1Password, open Settings > Developer and turn on Use the SSH agent"

// checkSyncExit passes a real sync of the example: exit 0, or exit 1 when the
// one error line of the run is agentError. The last line of a failed sync
// ("[ERROR] The sync failed with code 1 ...") is no error of its own.
func (c *macCase) checkSyncExit() {
	c.t.Helper()
	var errs []string
	for _, l := range strings.Split(c.logText(), "\n") {
		if strings.HasPrefix(l, "[ERROR] ") && !strings.HasPrefix(l, "[ERROR] The sync failed with code ") {
			errs = append(errs, l)
		}
	}
	switch {
	case c.code == 0:
		c.pass("exit 0")
	case c.code == 1 && len(errs) == 1 && errs[0] == agentError:
		c.pass("exit 1, with the one error of the 1Password agent script")
	default:
		c.fail(fmt.Sprintf("exit %d, expected 0, or 1 with only the error of the 1Password agent script; errors: %q", c.code, errs))
	}
}

// tool runs a tool through `mise x <tool>@latest --` from `/`, and gives its
// exit code and its standard output. The standard error is in the output only
// when the command fails, because mise writes its warnings there, for example
// when it cannot reach its version server.
func tool(name string, args ...string) (int, string) {
	cmd := exec.Command("mise", append([]string{"x", name + "@latest", "--", name}, args...)...)
	cmd.Dir = "/"
	cmd.Env = harness.Env()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err == nil {
		return 0, stdout.String()
	}
	code := 127
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	return code, fmt.Sprintf("%s%s%v\n", stdout.String(), stderr.String(), err)
}

// parallelMap runs <f> for each item of <items>, eight at a time, and gives
// the results in the order of <items>.
func parallelMap[T any](items []string, f func(string) T) []T {
	out := make([]T, len(items))
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i, it := range items {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			out[i] = f(it)
		}()
	}
	wg.Wait()
	return out
}

func TestMacosTools(t *testing.T) {
	t.Run("cases", func(t *testing.T) {
		t.Run("seed format", testSeedFormat)
		t.Run("render", testRender)
		t.Run("missing question", testMissingQuestion)
		t.Run("init", testInit)
		t.Run("git email", testGitEmail)
		t.Run("ssh-agent contributions", testAgentContributions)
		t.Run("ssh forge", testSSHForge)
		t.Run("ssh forge agent", testSSHForgeAgent)
		t.Run("chrome executable", testChromeExecutable)
		t.Run("drift", testDrift)
		t.Run("drift fixture", testDriftFixture)
	})
	if !t.Failed() {
		harness.Pass(t, "Every Mac tool renders with the sample values file")
	}
}

type seedRows struct {
	code int
	out  string
}

// testSeedFormat is case 0: no JSON, YAML or TOML file is a seed.
func testSeedFormat(t *testing.T) {
	t.Parallel()
	tools, err := filepath.Glob(filepath.Join(harness.Root, "macos", "tools", "*", "tools.toml"))
	if err != nil {
		t.Fatal(err)
	}
	rows := parallelMap(tools, func(f string) seedRows {
		code, out := tool("yq", "-p", "toml", "-o", "tsv",
			`.files // {} | to_entries | map(select(.value.mode == "seed")) | .[] | [.key, (.value.format // "")]`, f)
		return seedRows{code, out}
	})
	seeds, bad := 0, 0
	for i, r := range rows {
		rel := strings.TrimPrefix(tools[i], harness.Root+"/")
		if r.code != 0 {
			t.Fatalf("yq %s: exit %d\n%s", rel, r.code, r.out)
		}
		for _, line := range strings.Split(r.out, "\n") {
			target, format, _ := strings.Cut(line, "\t")
			if target == "" {
				continue
			}
			if format == "" {
				format = formatOf(target)
			}
			seeds++
			if format != "text" {
				bad++
				harness.Fail(t, fmt.Sprintf("seed format: %s: %s is a seed of format %s; use mode = \"merge\"", rel, target, format), "")
			}
		}
	}
	if bad == 0 {
		harness.Pass(t, fmt.Sprintf("seed format: no seed of format json, yaml or toml (%d seed files)", seeds))
	}
}

// formatOf gives the format of a target from its extension.
func formatOf(target string) string {
	switch {
	case strings.HasSuffix(target, ".json"):
		return "json"
	case strings.HasSuffix(target, ".yaml"), strings.HasSuffix(target, ".yml"):
		return "yaml"
	case strings.HasSuffix(target, ".toml"):
		return "toml"
	}
	return "text"
}

var toolsLine = regexp.MustCompile(`(?m)^bootstrap: tools:(.*)$`)

// testRender is case 1: each tool renders, and each structured file parses.
func testRender(t *testing.T) {
	t.Parallel()
	c := newCase(t, "render")
	c.runReal()
	c.checkSyncExit()

	selected := ""
	if m := toolsLine.FindStringSubmatch(c.logText()); m != nil {
		selected = m[1]
	}
	selected = " " + selected + " "
	dirs, err := os.ReadDir(filepath.Join(harness.Root, "macos", "tools"))
	if err != nil {
		t.Fatal(err)
	}
	missing := ""
	for _, d := range dirs {
		if d.IsDir() && !strings.Contains(selected, " "+d.Name()+" ") {
			missing += " " + d.Name()
		}
	}
	c.check(missing == "", "macos/examples/macos.toml selects every tool of macos/tools/",
		"macos/examples/macos.toml does not select:"+missing)
	c.check(!strings.Contains(c.logText(), "] added to "),
		"macos/examples/macos.toml has a table for each required member of the pack base",
		"the sync writes a table of a required member into macos/examples/macos.toml")

	c.runReal()
	c.checkSyncExit()

	var files []string
	err = filepath.WalkDir(c.home, func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.Type().IsRegular() && formatOf(p) != "text" {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	results := parallelMap(files, func(f string) seedRows {
		var code int
		var out string
		switch formatOf(f) {
		case "json":
			code, out = tool("jq", "-e", ".", f)
		case "yaml":
			code, out = tool("yq", "-p", "yaml", "-e", ".", f)
		default:
			code, out = tool("yq", "-p", "toml", "-o", "json", ".", f)
		}
		return seedRows{code, out}
	})
	bad := 0
	for i, r := range results {
		if r.code != 0 {
			bad++
			harness.Fail(t, "render: "+strings.TrimPrefix(files[i], c.home+"/")+" does not parse", r.out)
		}
	}
	if bad == 0 {
		c.pass(fmt.Sprintf("all %d .json, .yaml/.yml and .toml files parse", len(files)))
	}
	if len(files) == 0 {
		c.fail("no .json, .yaml/.yml or .toml file was rendered")
	}
}

// testMissingQuestion is case 2: a missing answer.
func testMissingQuestion(t *testing.T) {
	t.Parallel()
	c := newCase(t, "missing question")
	var keep []string
	for _, l := range strings.SplitAfter(harness.ReadFile(example), "\n") {
		if !strings.HasPrefix(l, "ssh_vault = ") {
			keep = append(keep, l)
		}
	}
	harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), strings.Join(keep, ""))
	c.runReal()
	c.checkExit(2)
	c.check(strings.Contains(c.logText(), "the question 1password.ssh_vault has no answer in macos.toml"),
		"the message names the question", "the message does not name the question '1password.ssh_vault'")
}

// hasLine tells whether <text> has the line <line>.
func hasLine(text, line string) bool {
	for _, l := range strings.Split(text, "\n") {
		if l == line {
			return true
		}
	}
	return false
}

// testInit is case 4: mac migrate migrates the old form and, with no
// manifest, writes the first setup (--no-bootstrap: no mise bootstrap, exit
// 0); then mac sync runs.
func testInit(t *testing.T) {
	t.Parallel()
	c := newCase(t, "init")
	var out []string
	for _, l := range strings.SplitAfter(harness.ReadFile(example), "\n") {
		switch strings.TrimSuffix(l, "\n") {
		case "[tools.mise]", "[tools.mise.defaults.features]":
			l = strings.Replace(l, "[tools.mise", "[tools.macos-setup", 1)
		case "format = 4":
			continue
		}
		out = append(out, l)
	}
	values := filepath.Join(c.config, "macos.toml")
	old := strings.Join(out, "")
	misePart := regexp.MustCompile(`(?m)^\[tools\.mise[.\]]`)
	if misePart.MatchString(old) {
		t.Fatal("the old form still has a [tools.mise] table")
	}
	harness.WriteFile(t, values, old)
	c.commitConfig()
	// The package scan of mac migrate runs the fake brew and mas.
	fakes := filepath.Join(c.dir, "fakes")
	c.env = harness.SetEnv(c.env, "PATH="+fakes+string(os.PathListSeparator)+harness.GetEnv(c.env, "PATH"))
	c.engine(c.config, "mac", "migrate", "--yes", "--no-bootstrap")
	c.checkExit(0)
	text := harness.ReadFile(values)
	// The old form has no [tools.mise] table. The migration can write
	// [tools.mise] as the parent of [tools.mise.defaults.features] only.
	c.check(misePart.MatchString(text) && !strings.Contains(text, "macos-setup]") &&
		!strings.Contains(text, "macos-setup."),
		"[tools.macos-setup] becomes [tools.mise]", "macos.toml still has the old form")
	c.check(hasLine(text, "format = 4"),
		"the migration writes format = 4", "macos.toml has no format = 4 after mac migrate")
	c.commitConfig()
	c.runReal()
	c.checkSyncExit()
}

// answer gives the answer of <key> in the example, as sed -n
// 's/^<key> = "\(.*\)"$/\1/p' prints it.
func answer(t *testing.T, key string) string {
	m := regexp.MustCompile(`(?m)^` + key + ` = "(.*)"$`).FindStringSubmatch(harness.ReadFile(example))
	if m == nil {
		t.Fatalf("the example has no answer %s", key)
	}
	return m[1]
}

// setGit writes the copy of the example with each "<key>=<value>" of <kv> in
// [tools.git]: the line of <key> gets the value, else a new line follows
// [tools.git]. Then it commits the copy.
func (c *macCase) setGit(kv ...string) {
	text := harness.ReadFile(example)
	for _, p := range kv {
		k, v, _ := strings.Cut(p, "=")
		line := k + " = " + strconv.Quote(v)
		re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(k) + ` = .*$`)
		if re.MatchString(text) {
			text = re.ReplaceAllLiteralString(text, line)
		} else {
			text = strings.Replace(text, "[tools.git]\n", "[tools.git]\n"+line+"\n", 1)
		}
	}
	harness.WriteFile(c.t, filepath.Join(c.config, "macos.toml"), text)
	c.commitConfig()
}

// checkFile passes <message> when <ok>.
func (c *macCase) checkFile(message string, ok bool) {
	c.check(ok, message, "not: "+message)
}

// signers gives the count of the signer lines of <text>. The header comment
// lines and the empty lines do not count.
func signers(text string) int {
	n := 0
	for _, l := range strings.Split(text, "\n") {
		if l != "" && !strings.HasPrefix(l, "#") {
			n++
		}
	}
	return n
}

// countLines gives the count of the lines of <text> that contain <part>.
func countLines(text, part string) int {
	n := 0
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, part) {
			n++
		}
	}
	return n
}

// gitFiles gives the text of each file of ~/.config/git/ that the git cases
// examine, by name.
func (c *macCase) gitFiles() map[string]string {
	out := map[string]string{}
	for _, f := range []string{"identity", "github.config", "gitlab.config", "allowed_signers"} {
		out[f] = harness.ReadFile(filepath.Join(c.home, ".config/git", f))
	}
	return out
}

// opSign is the sign_program of 1password, the ssh-agent pick of the example.
const opSign = `program = "/Applications/1Password.app/Contents/MacOS/op-ssh-sign"`

// testGitEmail is case 5: the forges of the git tool. A forge is selected
// when its email is set, and the group email needs one.
func testGitEmail(t *testing.T) {
	t.Parallel()
	github, gitlab := answer(t, "github_email"), answer(t, "gitlab_email")
	t.Run("github only", func(t *testing.T) {
		t.Parallel()
		c := newCase(t, "git: only github_email")
		c.setGit("gitlab_email=")
		c.runReal()
		c.checkSyncExit()
		c.runReal()
		c.checkSyncExit()
		f := c.gitFiles()
		c.checkFile("identity has the email "+github, hasLine(f["identity"], "\temail = "+github))
		c.checkFile("identity has the three GitHub includeIf lines", countLines(f["identity"], "[includeIf ") == 3 &&
			countLines(f["identity"], "path = ~/.config/git/github.config") == 3)
		c.checkFile("identity has no GitLab line", !strings.Contains(f["identity"], "gitlab"))
		c.checkFile("gitlab.config is the header only", signers(f["gitlab.config"]) == 0)
		c.checkFile("github.config signs with the 1Password program", hasLine(f["github.config"], "\tgpgsign = true") &&
			hasLine(f["github.config"], "\t"+opSign))
		c.checkFile("allowed_signers has one signer line, of GitHub", signers(f["allowed_signers"]) == 1 &&
			countLines(f["allowed_signers"], github+` namespaces="git" `) == 1)
	})
	t.Run("gitlab only", func(t *testing.T) {
		t.Parallel()
		c := newCase(t, "git: only gitlab_email")
		c.setGit("github_email=")
		c.runReal()
		c.checkSyncExit()
		f := c.gitFiles()
		c.checkFile("identity has the email "+gitlab, hasLine(f["identity"], "\temail = "+gitlab))
		c.checkFile("identity has the three GitLab includeIf lines", countLines(f["identity"], "path = ~/.config/git/gitlab.config") == 3)
		c.checkFile("identity has no GitHub line", !strings.Contains(f["identity"], "github"))
		c.checkFile("github.config is the header only", signers(f["github.config"]) == 0)
		c.checkFile("allowed_signers has no signer line (GitLab has no signing key)", signers(f["allowed_signers"]) == 0)
	})
	t.Run("no email", func(t *testing.T) {
		t.Parallel()
		c := newCase(t, "git: both emails empty")
		c.setGit("github_email=", "gitlab_email=")
		c.runReal()
		c.checkExit(2)
		c.check(strings.Contains(c.logText(), "the group git.email has no answer in macos.toml"),
			"the message names the group", "the message does not name the group 'git.email'")
	})
	t.Run("no auth key", func(t *testing.T) {
		t.Parallel()
		c := newCase(t, "git: github_email with no github_auth_key")
		c.setGit("github_auth_key=")
		c.runReal()
		c.checkExit(2)
		c.check(strings.Contains(c.logText(), "set github_auth_key in [tools.git] of macos.toml"),
			"the message names github_auth_key", "the message does not name 'github_auth_key'")
	})
	t.Run("unknown agent", func(t *testing.T) {
		t.Parallel()
		c := newCase(t, "git: github_agent names no ssh-agent tool")
		c.setGit("github_agent=nosuch")
		c.runReal()
		c.checkExit(2)
		c.check(strings.Contains(c.logText(), "git: github_agent is nosuch, but no selected tool gives the ssh-agent feature with that name - the candidates are 1password, bitwarden"),
			"the message of git names nosuch and the candidates", "no message of git with nosuch and the candidates")
		// The log escapes the quotes around nosuch, so the check skips them.
		c.check(regexp.MustCompile(`ssh: github_agent is \W*nosuch\W* - set one of these tools that give ssh-agent: 1password, bitwarden`).MatchString(c.logText()),
			"the message of ssh names nosuch and the candidates", "no message of ssh with nosuch and the candidates")
	})
	t.Run("match folder", func(t *testing.T) {
		t.Parallel()
		c := newCase(t, "git: github_match folder")
		c.setGit("github_match=folder")
		c.runReal()
		c.checkSyncExit()
		f := c.gitFiles()
		c.checkFile("identity has only the gitdir line of GitHub", countLines(f["identity"], "path = ~/.config/git/github.config") == 1 &&
			countLines(f["identity"], `[includeIf "gitdir:`) == 2 && !strings.Contains(f["identity"], "url:https://github.com") &&
			!strings.Contains(f["identity"], "url:git@github.com"))
		c.checkFile("identity keeps the three GitLab includeIf lines", countLines(f["identity"], "path = ~/.config/git/gitlab.config") == 3)
	})
	t.Run("no signing key", func(t *testing.T) {
		t.Parallel()
		c := newCase(t, "git: github with no github_signing_key")
		c.setGit("github_signing_key=")
		c.runReal()
		c.checkSyncExit()
		f := c.gitFiles()
		c.checkFile("github.config has the email "+github, hasLine(f["github.config"], "\temail = \""+github+"\""))
		c.checkFile("github.config has no gpgsign, signingkey or program", !strings.Contains(f["github.config"], "gpgsign") &&
			!strings.Contains(f["github.config"], "signingkey") && !strings.Contains(f["github.config"], "program"))
		c.checkFile("allowed_signers has no signer line", signers(f["allowed_signers"]) == 0)
	})
}

// testAgentContributions is D7: each ssh-agent contribution of each tool of
// macos/tools/ gives a socket and a sign_program.
func testAgentContributions(t *testing.T) {
	t.Parallel()
	tools, err := filepath.Glob(filepath.Join(harness.Root, "macos", "tools", "*", "tools.toml"))
	if err != nil {
		t.Fatal(err)
	}
	rows := parallelMap(tools, func(f string) seedRows {
		code, out := tool("yq", "-p", "toml", "-o", "tsv",
			`.contributes.mise.features."ssh-agent" // {} | to_entries | .[] | [.key, (.value.socket // ""), (.value.sign_program // "")]`, f)
		return seedRows{code, out}
	})
	agents, bad := 0, 0
	for i, r := range rows {
		rel := strings.TrimPrefix(tools[i], harness.Root+"/")
		if r.code != 0 {
			t.Fatalf("yq %s: exit %d\n%s", rel, r.code, r.out)
		}
		for _, line := range strings.Split(r.out, "\n") {
			if line == "" {
				continue
			}
			agents++
			parts := strings.Split(line, "\t")
			if len(parts) != 3 || parts[1] == "" || parts[2] == "" {
				bad++
				harness.Fail(t, fmt.Sprintf("ssh-agent: %s: the contribution %s needs a socket and a sign_program", rel, parts[0]), line)
			}
		}
	}
	if agents == 0 {
		harness.Fail(t, "ssh-agent: no tool of macos/tools/ gives the ssh-agent feature", "")
	} else if bad == 0 {
		harness.Pass(t, fmt.Sprintf("ssh-agent: each of the %d contributions has a socket and a sign_program", agents))
	}
}

// testSSHForge: the ssh config of the example has a Host block for GitHub
// before Host *, and ssh -G reads it. The Host github.com block and Host *
// both have the IdentityAgent of the pick 1password. ssh -G reads ~ from the
// user account, not from HOME, so it reads a copy with no Include line, and
// IdentityFile matches by its suffix.
func testSSHForge(t *testing.T) {
	t.Parallel()
	c := newCase(t, "ssh forge")
	c.runReal()
	c.checkSyncExit()
	text := harness.ReadFile(filepath.Join(c.home, ".ssh/config"))
	lines := strings.Split(text, "\n")
	host, all := -1, -1
	for i, l := range lines {
		switch l {
		case "Host github.com":
			host = i
		case "Host *":
			all = i
		}
	}
	block := ""
	if host >= 0 && all > host {
		end := host + 1
		for end < all && !strings.HasPrefix(lines[end], "Host ") {
			end++
		}
		block = strings.Join(lines[host:end], "\n")
	}
	c.checkFile("~/.ssh/config has Host github.com before Host *", host >= 0 && all > host)
	c.checkFile("the Host github.com block has IdentityFile ~/.ssh/github.com.pub and IdentitiesOnly yes",
		hasLine(block, "  IdentityFile ~/.ssh/github.com.pub") && hasLine(block, "  IdentitiesOnly yes"))
	agent := `IdentityAgent "` + c.home + `/` + opSocket + `"`
	c.checkFile("the Host github.com block has the IdentityAgent of the pick 1password", countLines(block, agent) == 1)
	c.checkFile("Host * has the IdentityAgent of the pick 1password", all >= 0 &&
		countLines(strings.Join(lines[all:], "\n"), agent) == 1)
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("ssh is not on PATH: the ssh -G check needs it")
	}
	var keep []string
	for _, l := range lines {
		if !strings.HasPrefix(strings.TrimSpace(l), "Include ") {
			keep = append(keep, l)
		}
	}
	copied := filepath.Join(c.dir, "ssh_config")
	harness.WriteFile(t, copied, strings.Join(keep, "\n"))
	cmd := harness.Cmd{Dir: c.dir, Env: c.env, Args: []string{ssh, "-G", "-F", copied, "github.com"}}
	code, out := cmd.Run()
	file, only := false, false
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "identityfile ") && strings.HasSuffix(l, "/.ssh/github.com.pub") {
			file = true
		}
		if l == "identitiesonly yes" {
			only = true
		}
	}
	c.check(code == 0 && file && only, "ssh -G github.com shows the IdentityFile and IdentitiesOnly yes",
		fmt.Sprintf("ssh -G github.com: exit %d, identityfile %v, identitiesonly %v\n%s", code, file, only, out))
}

// opSocket and bwSocket are the agent sockets of 1password and of bitwarden
// (build cask) below HOME.
const (
	opSocket = "Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock"
	bwSocket = ".bitwarden-ssh-agent.sock"
)

// testSSHForgeAgent is D6 and D9: github_agent bitwarden gives the Host
// github.com block the socket of bitwarden, and Host * and Host gitlab.com
// keep the socket of the pick 1password.
func testSSHForgeAgent(t *testing.T) {
	t.Parallel()
	c := newCase(t, "ssh forge agent")
	c.setGit("github_agent=bitwarden")
	c.runReal()
	c.checkSyncExit()
	text := harness.ReadFile(filepath.Join(c.home, ".ssh/config"))
	blocks := map[string]string{}
	name := ""
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "Host ") {
			name = strings.TrimPrefix(l, "Host ")
		}
		if name != "" {
			blocks[name] += l + "\n"
		}
	}
	op := `IdentityAgent "` + c.home + `/` + opSocket + `"`
	bw := `IdentityAgent "` + c.home + `/` + bwSocket + `"`
	c.checkFile("the Host github.com block has the IdentityAgent of bitwarden",
		countLines(blocks["github.com"], bw) == 1 && countLines(blocks["github.com"], op) == 0)
	c.checkFile("the Host gitlab.com block keeps the IdentityAgent of the pick 1password",
		countLines(blocks["gitlab.com"], op) == 1)
	c.checkFile("Host * keeps the IdentityAgent of the pick 1password", countLines(blocks["*"], op) == 1)
	c.checkFile("github.config signs with the program of bitwarden",
		hasLine(harness.ReadFile(filepath.Join(c.home, ".config/git/github.config")),
			"\tprogram = \""+c.home+"/.local/bin/bitwarden-ssh-sign\""))
}

// chromeFiles are the three mise shell files that export CHROME_EXECUTABLE.
var chromeFiles = []string{".config/bash/01b-mise.bash", ".config/zsh/01b-mise.zsh", ".config/fish/conf.d/06-mise.fish"}

// chromiumTools are the tools that give the chromium feature.
var chromiumTools = []string{"brave-browser", "comet", "google-chrome", "microsoft-edge", "opera", "thebrowsercompany-dia"}

// chromeValue gives the value of CHROME_EXECUTABLE in <text>, and whether
// <text> sets it.
func chromeValue(text string) (string, bool) {
	m := regexp.MustCompile(`(?m)^(?:export CHROME_EXECUTABLE=|set --global --export CHROME_EXECUTABLE )"(.*)"$`).FindStringSubmatch(text)
	if m == nil {
		return "", strings.Contains(text, "CHROME_EXECUTABLE")
	}
	return m[1], true
}

// testChromeExecutable is D3: the mise shell files export CHROME_EXECUTABLE
// from the chromium pick, and only when a pick exists.
func testChromeExecutable(t *testing.T) {
	t.Parallel()
	const exe = "Google Chrome.app/Contents/MacOS/Google Chrome"
	for _, tc := range []struct {
		name, prefix string
		edit         func(string) string
	}{
		{"pick", "$HOME/Applications/", func(s string) string { return s }},
		{"appdir", "/Applications/", func(s string) string {
			return s + "\n[overrides.install.google-chrome]\nappdir = \"/Applications\"\n"
		}},
		{"none", "", func(s string) string {
			s = regexp.MustCompile(`(?m)^chromium = .*\n`).ReplaceAllString(s, "")
			for _, tl := range chromiumTools {
				s = strings.Replace(s, "[tools."+tl+"]\n\n", "", 1)
			}
			return s
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newCase(t, "chrome executable: "+tc.name)
			harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), tc.edit(harness.ReadFile(example)))
			c.commitConfig()
			c.runReal()
			c.checkSyncExit()
			for _, f := range chromeFiles {
				v, set := chromeValue(harness.ReadFile(filepath.Join(c.home, f)))
				if tc.prefix == "" {
					c.checkFile(f+" has no CHROME_EXECUTABLE line", !set)
				} else {
					c.checkFile(f+" exports CHROME_EXECUTABLE "+tc.prefix+exe, set && v == tc.prefix+exe)
				}
			}
		})
	}
}

// driftAllowed are the keys that can differ between the two sides, for
// example `tool:python` or `depends:python`. Each entry needs a reason in a
// comment here.
var driftAllowed = map[string]bool{}

const miseRowsExpr = `(.install // {} | to_entries | .[] | select(.value.via == "mise") | "tool:" + .key + "=" + (.value.version // "")), (.install // {} | to_entries | .[] | select(.value.via == "mise") | "depends:" + .key + "=" + ((.value.depends // []) | sort | join(","))), (.mise.settings // {} | .. | select(kind == "scalar") | "setting:" + (path | .[2:] | join(".")) + "=" + (. | tostring))`

// miseRows gives the sorted rows of the mise tools and mise settings of a
// side: `tool:<name>=<version>`, `depends:<name>=<sorted list>` and
// `setting:<path>=<value>`. A mise tool with no `depends` has a row with an
// empty list, because the check compares only the keys of both sides.
func miseRows(t *testing.T, root, side string) []string {
	tools, err := filepath.Glob(filepath.Join(root, side, "tools", "*", "tools.toml"))
	if err != nil {
		t.Fatal(err)
	}
	outs := parallelMap(tools, func(f string) seedRows {
		code, out := tool("yq", "-p", "toml", "-o", "yaml", miseRowsExpr, f)
		return seedRows{code, out}
	})
	set := map[string]bool{}
	for i, o := range outs {
		if o.code != 0 {
			t.Fatalf("yq %s: exit %d\n%s", tools[i], o.code, o.out)
		}
		for _, l := range strings.Split(o.out, "\n") {
			if l != "" {
				set[l] = true
			}
		}
	}
	rows := make([]string, 0, len(set))
	for r := range set {
		rows = append(rows, r)
	}
	sort.Strings(rows)
	return rows
}

// miseDrift gives one line for each key that has two values, and the count
// of the shared keys.
func miseDrift(t *testing.T, root string) ([]string, int) {
	repo := map[string]string{}
	for _, r := range miseRows(t, root, "repo") {
		k, _, _ := strings.Cut(r, "=")
		repo[k] = r
	}
	var drift []string
	shared := 0
	for _, r := range miseRows(t, root, "macos") {
		k, _, _ := strings.Cut(r, "=")
		v, ok := repo[k]
		if !ok {
			continue
		}
		shared++
		if v != r && !driftAllowed[k] {
			drift = append(drift, "repo "+v+", macos "+r)
		}
	}
	return drift, shared
}

// testDrift is case 3: the two sides agree on a shared mise tool and setting.
func testDrift(t *testing.T) {
	t.Parallel()
	drift, shared := miseDrift(t, harness.Root)
	if len(drift) == 0 {
		harness.Pass(t, "drift: the two sides agree on "+strconv.Itoa(shared)+" shared mise versions, depends and settings")
	}
	for _, l := range drift {
		harness.Fail(t, "drift: two values: "+l, "")
	}
}

// testDriftFixture proves that the drift check finds a difference, or the
// pass of the drift case proves nothing.
func testDriftFixture(t *testing.T) {
	t.Parallel()
	fixture := harness.Dir(t)
	harness.WriteFile(t, filepath.Join(fixture, "repo/tools/a/tools.toml"), harness.Lines(
		"[mise.settings]", "a.b = true", `c = "same"`, "[install.x]", `via = "mise"`, `version = "1"`, `depends = ["p"]`,
		"[install.y]", `via = "mise"`, `version = "2"`, `depends = ["p", "q"]`, "[install.z]", `via = "formula"`, `version = "3"`))
	harness.WriteFile(t, filepath.Join(fixture, "macos/tools/a/tools.toml"), harness.Lines(
		"[mise.settings]", "a.b = false", `c = "same"`, "[install.x]", `via = "mise"`, `version = "9"`,
		"[install.y]", `via = "mise"`, `version = "2"`, `depends = ["q", "p"]`, "[install.z]", `via = "mise"`, `version = "4"`))
	lines, _ := miseDrift(t, fixture)
	drift := strings.Join(lines, "\n")
	ok := regexp.MustCompile(`(?s)depends:x=p.*depends:x=`).MatchString(drift) &&
		regexp.MustCompile(`(?s)tool:x=1.*tool:x=9`).MatchString(drift) &&
		regexp.MustCompile(`(?s)setting:a\.b=true.*setting:a\.b=false`).MatchString(drift) &&
		!strings.Contains(drift, ":y") && !strings.Contains(drift, ":z") && !strings.Contains(drift, "setting:c")
	harness.Check(t, "drift fixture: a different version, depends and setting are found, and an equal one is not", ok,
		"wrong result: "+drift)
}
