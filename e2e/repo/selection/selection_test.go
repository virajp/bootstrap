// Package selection tests the old grammar of the selection commands, the
// clean-target rule of a sync, questions, list and ls, the user config file,
// the config verb (get, set, unset and show) and settings. The cases came
// from test:repo, lines 3756 to 4112.
package selection

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

func TestMain(m *testing.M) { rc.Main(m) }

const devValues = `environments = [ "dev" ]`

// rootProject is the project of the root, for add pack.
const rootProject = "\n[projects.root]\nfolder = \".\"\n"

const dirtyLine = "# a change that is not committed"

// engineSeq runs the engine with each argument list in order. It stops at the
// first exit code that is not 0 and gives that code (cmd || exit).
func engineSeq(c *rc.Case, calls ...[]string) int {
	for _, a := range calls {
		if code := c.Engine(a...); code != 0 {
			return code
		}
	}
	return 0
}

// unsetSettings removes the variables of the settings of the engine from the
// environment of the case.
func unsetSettings(c *rc.Case) {
	c.Env = harness.SetEnv(c.Env, "BOOTSTRAP_CACHE", "BOOTSTRAP_CLONE", "BOOTSTRAP_JOBS")
}

// configHas tells whether a line of the output, with each run of spaces as
// one space, is the words of <words> joined by one space (config_has).
func configHas(c *rc.Case, words ...string) bool {
	want := strings.Join(words, " ")
	sp := regexp.MustCompile(` +`)
	for _, l := range strings.Split(c.LogText(), "\n") {
		if sp.ReplaceAllString(l, " ") == want {
			return true
		}
	}
	return false
}

// logIs tells whether the output, without the newlines at the end, is <s>.
func logIs(c *rc.Case, s string) bool {
	return strings.TrimRight(c.LogText(), "\n") == s
}

// logJSON decodes the output of the case as one JSON value.
func logJSON(c *rc.Case) (map[string]any, bool) {
	var m map[string]any
	if err := json.Unmarshal([]byte(c.LogText()), &m); err != nil {
		return nil, false
	}
	return m, true
}

// fileHasLine tells whether a line of the file <path> is <line>.
func fileHasLine(path, line string) bool {
	for _, l := range strings.Split(harness.ReadFile(path), "\n") {
		if l == line {
			return true
		}
	}
	return false
}

func oldGrammar(args string) func(c *rc.Case) int {
	return func(c *rc.Case) int { return c.Engine(strings.Fields(args)...) }
}

func TestOldGrammar(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "the old grammar: add node", Code: 2, Values: devValues, Call: oldGrammar("add node"),
		Message: "add needs the kind word tool or pack before the names - use: bootstrap add tool node"})
	rc.Run(t, rc.Spec{Name: "the old grammar: remove node", Code: 2, Values: devValues, Call: oldGrammar("remove node"),
		Message: "remove needs the kind word tool before the names - use: bootstrap remove tool node"})
	rc.Run(t, rc.Spec{Name: "the old grammar: replace pnpm aube", Code: 2, Values: devValues, Call: oldGrammar("replace pnpm aube"),
		Message: "replace needs the kind word tool before the names - use: bootstrap replace tool pnpm aube"})
	rc.Run(t, rc.Spec{Name: "remove pack is not a command", Code: 2, Values: devValues, Call: oldGrammar("remove pack base"),
		Message: "remove takes the kind word tool only - there is no remove pack"})
}

// syncDirty syncs, commits the consumer, changes a target and syncs with
// <args>.
func syncDirty(args ...string) func(c *rc.Case) int {
	return func(c *rc.Case) int {
		if code := c.Synced(); code != 0 {
			return code
		}
		harness.AppendFile(c.T, c.Path(".config/mise.toml"), dirtyLine+"\n")
		return c.Engine(append([]string{"sync"}, args...)...)
	}
}

func checkDirtyKept(c *rc.Case) {
	c.CheckThat("the dirty target keeps its change", fileHasLine(c.Path(".config/mise.toml"), dirtyLine))
}

func listBase(c *rc.Case) int { return c.Engine("list") }

func TestSyncAndList(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "sync stops on a target with changes that are not committed", Code: 2, Values: devValues,
		Call: syncDirty(), Message: ".config/mise.toml has changes that are not committed", Check: checkDirtyKept})
	rc.Run(t, rc.Spec{Name: "sync --dry-run names a target with changes that are not committed", Values: devValues,
		Call:    syncDirty("--dry-run"),
		Message: ".config/mise.toml has changes that are not committed; a run without --dry-run stops", Check: checkDirtyKept})
	rc.Run(t, rc.Spec{Name: "sync with a values file with changes that are not committed", Values: devValues,
		Call: func(c *rc.Case) int {
			harness.AppendFile(c.T, c.ToolsValues, dirtyLine+"\n")
			return c.Engine("sync")
		}, Message: "Synced: "})
	rc.Run(t, rc.Spec{Name: "sync --jobs 1", Values: devValues,
		Call: func(c *rc.Case) int { return c.Engine("sync", "--dry-run", "--jobs", "1") }, Message: "Dry run: "})
	rc.Run(t, rc.Spec{Name: "questions --json without questions", Values: devValues,
		Call:    func(c *rc.Case) int { return c.Engine("questions", "--json") },
		Message: `{"contract":1,"command":"questions","ok":true,"code":0,"data":[],"errors":[],"warnings":[]}`})
	rc.Run(t, rc.Spec{Name: "list: a dependency below its tool", Values: devValues, Call: listBase, Message: "└── python"})
	rc.Run(t, rc.Spec{Name: "list: a required member of base with no table is a root", Values: devValues, Call: listBase,
		Message: "dprint              * required",
		Check:   func(c *rc.Case) { c.CheckThat("list: no root of a pack", c.LogLacks("(pack)")) }})
	rc.Run(t, rc.Spec{Name: "ls: a required tool", Values: devValues,
		Call: func(c *rc.Case) int { return c.Engine("ls") }, Message: "* required"})
}

// TestNoBasePack: a catalog with no pack base is no error, selects no pack
// automatically, and a new values file gets no add pack base (D7).
func TestNoBasePack(t *testing.T) {
	// noBase renames the pack base to first, without its required marks.
	noBase := func(c *rc.Case) {
		f := c.ClonePath("repo/packs.toml")
		text := strings.Replace(harness.ReadFile(f), "[pack.base]", "[pack.first]", 1)
		harness.WriteFile(c.T, f, regexp.MustCompile(`\{ *required = true *\}`).ReplaceAllString(text, "{}"))
	}
	rc.Run(t, rc.Spec{Name: "no pack base: a new values file gets no pack", Values: devValues, Change: noBase,
		Call: func(c *rc.Case) int {
			if err := os.RemoveAll(c.Values); err != nil {
				c.T.Fatal(err)
			}
			c.CommitConsumer()
			return c.Engine("migrate", "--yes")
		},
		Check: func(c *rc.Case) {
			c.CheckThat("no pack base: no add pack base", c.LogLacks("pack base"))
			c.CheckThat("no pack base: no required table", c.LogLacks("required by the base pack"))
			c.CheckThat("no pack base: no tool table", c.TomlQ(`(.tools // {}) | length == 0`, ""))
		}})
	rc.Run(t, rc.Spec{Name: "no pack base: a required member of another pack is an error", Code: 2, Values: devValues,
		Change: func(c *rc.Case) {
			noBase(c)
			harness.AppendFile(c.T, c.ClonePath("repo/packs.toml"), harness.Lines("", "[pack.odd]", "node = { required = true }"))
		},
		Message: "repo/packs.toml: [pack.odd] node: required = true is only for a tool of pack base"})
}

// configBad writes a config file with <lines> and points BOOTSTRAP_CONFIG at
// it.
func configBad(c *rc.Case, lines ...string) {
	harness.WriteFile(c.T, filepath.Join(c.Dir, "config.toml"), harness.Lines(lines...))
	c.Env = harness.SetEnv(c.Env, "BOOTSTRAP_CONFIG="+filepath.Join(c.Dir, "config.toml"))
}

// engineSplit runs the engine with stdout to the log of the case and stderr
// to the file <stderr>.
func engineSplit(c *rc.Case, stderr string, args ...string) int {
	logf, err := os.OpenFile(c.Log, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		c.T.Fatal(err)
	}
	defer func() { _ = logf.Close() }()
	errf, err := os.Create(stderr)
	if err != nil {
		c.T.Fatal(err)
	}
	defer func() { _ = errf.Close() }()
	cmd := exec.Command(harness.Bin, args...)
	cmd.Dir = harness.Root
	cmd.Env = c.Env
	cmd.Stdout, cmd.Stderr = logf, errf
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		return 127
	}
	return 0
}

func TestConfigFile(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "config: the source of each value", Values: devValues,
		Call: func(c *rc.Case) int {
			harness.WriteFile(c.T, filepath.Join(c.Dir, "config.toml"), harness.Lines(
				"jobs = 3", `cache_dir = "~/cache-from-file"`, `url = "https://example.com/file.git"`))
			unsetSettings(c)
			c.Env = harness.SetEnv(c.Env, "BOOTSTRAP_CONFIG="+filepath.Join(c.Dir, "config.toml"),
				"BOOTSTRAP_URL=https://example.com/variable.git")
			return c.Engine("settings", "--jobs", "5")
		},
		Check: func(c *rc.Case) {
			home := harness.GetEnv(c.Env, "HOME")
			c.CheckThat("config: the file and its source", configHas(c, "file", filepath.Join(c.Dir, "config.toml"), "variable", "BOOTSTRAP_CONFIG"))
			c.CheckThat("config: a flag over the file", configHas(c, "jobs", "5", "flag", "--jobs"))
			c.CheckThat("config: a value of the file, ~/ expanded", configHas(c, "cache_dir", home+"/cache-from-file", "file"))
			c.CheckThat("config: a variable over the file", configHas(c, "url", "https://example.com/variable.git", "variable", "BOOTSTRAP_URL"))
			c.CheckThat("config: a default with no value", configHas(c, "clone", "-", "default"))
		}})
	rc.Run(t, rc.Spec{Name: "config --config over BOOTSTRAP_CONFIG", Values: devValues,
		Call: func(c *rc.Case) int {
			harness.WriteFile(c.T, filepath.Join(c.Dir, "other.toml"), "jobs = 7\n")
			c.Env = harness.SetEnv(c.Env, "BOOTSTRAP_JOBS")
			return c.Engine("settings", "--config", filepath.Join(c.Dir, "other.toml"))
		},
		Check: func(c *rc.Case) {
			c.CheckThat("config --config: the file and its source", configHas(c, "file", filepath.Join(c.Dir, "other.toml"), "flag", "--config"))
			c.CheckThat("config --config: a value of that file", configHas(c, "jobs", "7", "file"))
		}})
	rc.Run(t, rc.Spec{Name: "config: a missing file gives the defaults", Values: devValues,
		Call: func(c *rc.Case) int {
			unsetSettings(c)
			c.Env = harness.SetEnv(c.Env, "BOOTSTRAP_CONFIG="+filepath.Join(c.Dir, "missing", "config.toml"))
			return engineSplit(c, filepath.Join(c.Dir, "stderr"), "settings")
		},
		Check: func(c *rc.Case) {
			cache := harness.GetEnv(c.Env, "XDG_CACHE_HOME")
			if cache == "" {
				cache = harness.GetEnv(c.Env, "HOME") + "/.cache"
			}
			fi, err := os.Stat(filepath.Join(c.Dir, "stderr"))
			c.CheckThat("config, a missing file: (missing)",
				configHas(c, "file", filepath.Join(c.Dir, "missing", "config.toml")+" (missing)", "variable", "BOOTSTRAP_CONFIG"))
			c.CheckThat("config, a missing file: the default jobs",
				regexp.MustCompile(`(?m)^jobs +[0-9]+ +default$`).MatchString(c.LogText()))
			c.CheckThat("config, a missing file: the default cache_dir", configHas(c, "cache_dir", cache+"/bootstrap", "default"))
			c.CheckThat("config, a missing file: the default url", configHas(c, "url", "https://github.com/virajp/bootstrap.git", "default"))
			c.CheckThat("config, a missing file: the default clone", configHas(c, "clone", "-", "default"))
			c.CheckThat("config, a missing file: no message", err == nil && fi.Size() == 0)
		}})
	rc.Run(t, rc.Spec{Name: "a config file with a verbose key", Code: 2, Values: devValues,
		Call: func(c *rc.Case) int {
			configBad(c, "verbose = true")
			return c.Engine("sync", "--dry-run")
		}, Message: "verbose: unknown key",
		Check: func(c *rc.Case) {
			c.CheckThat("a verbose key: names the file and the key",
				c.LogHas("[ERROR] "+filepath.Join(c.Dir, "config.toml")+": verbose: unknown key"))
			c.CheckThat("a verbose key: the sync does not start", c.LogLacks("Dry run: "))
		}})
	rc.Run(t, rc.Spec{Name: "a config file with jobs as a string", Code: 2, Values: devValues,
		Call: func(c *rc.Case) int {
			configBad(c, `jobs = "4"`)
			return c.Engine("settings")
		}, Message: "jobs: needs a number above 0",
		Check: func(c *rc.Case) {
			c.CheckThat("jobs as a string: names the file and the key",
				c.LogHas("[ERROR] "+filepath.Join(c.Dir, "config.toml")+": jobs: needs a number above 0, not a string"))
		}})
	rc.Run(t, rc.Spec{Name: "a config file that is not TOML", Code: 2, Values: devValues,
		Call: func(c *rc.Case) int {
			configBad(c, "jobs = = 4")
			return c.Engine("settings")
		}, Message: "not valid TOML",
		Check: func(c *rc.Case) {
			c.CheckThat("not TOML: names the file", c.LogHas("[ERROR] "+filepath.Join(c.Dir, "config.toml")+": not valid TOML"))
		}})
	// clone in the file: the sync uses that clone. The URL names no remote,
	// so a fetch into the cache fails.
	rc.Run(t, rc.Spec{Name: "clone in the config file, without BOOTSTRAP_CLONE", Values: devValues,
		Call: func(c *rc.Case) int {
			harness.WriteFile(c.T, filepath.Join(c.Dir, "config.toml"), `clone = "`+c.Clone+`"`+"\n")
			c.Env = harness.SetEnv(c.Env, "BOOTSTRAP_CLONE", "BOOTSTRAP_CONFIG="+filepath.Join(c.Dir, "config.toml"),
				"BOOTSTRAP_URL=file://"+filepath.Join(c.Dir, "no-such-remote"))
			return c.Engine("sync", "--dry-run")
		}, Message: "Dry run: "})
}

// configCmd runs `bootstrap config <args>` with BOOTSTRAP_BIN at the engine
// of the test (config_cmd).
func configCmd(args string) func(c *rc.Case) int {
	return func(c *rc.Case) int {
		c.Env = harness.SetEnv(c.Env, "BOOTSTRAP_BIN="+harness.Bin)
		return c.Engine(append([]string{"config"}, strings.Fields(args)...)...)
	}
}

// configNoCatalog is configCmd with no clone and no cache.
func configNoCatalog(args string) func(c *rc.Case) int {
	return func(c *rc.Case) int {
		c.Env = harness.SetEnv(c.Env, "BOOTSTRAP_CLONE", "BOOTSTRAP_CACHE="+filepath.Join(c.Dir, "no-cache"),
			"BOOTSTRAP_URL=file://"+filepath.Join(c.Dir, "no-such-remote"))
		return configCmd(args)(c)
	}
}

func valueJSON(c *rc.Case) {
	c.CheckThat("config get --format json: the envelope", logIs(c, `{"key":"repo.repo_name","value":"test","source":"file"}`))
}

func valueTOML(c *rc.Case) {
	c.CheckThat("config get --format toml: the envelope", logIs(c, "key = \"repo.repo_name\"\nvalue = \"test\"\nsource = \"file\""))
}

func valueYAML(c *rc.Case) {
	c.CheckThat("config get --format yaml: the envelope", logIs(c, "key: repo.repo_name\nvalue: test\nsource: file"))
}

func TestConfigGet(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "config get --format json", Values: devValues, Call: configCmd("get repo.repo_name --format json"), Check: valueJSON})
	rc.Run(t, rc.Spec{Name: "config get, json by default", Values: devValues, Call: configCmd("get repo.repo_name"), Check: valueJSON})
	rc.Run(t, rc.Spec{Name: "config get --format toml", Values: devValues, Call: configCmd("get repo.repo_name --format toml"), Check: valueTOML})
	rc.Run(t, rc.Spec{Name: "config get --format yaml", Values: devValues, Call: configCmd("get repo.repo_name --format yaml"), Check: valueYAML})
	rc.Run(t, rc.Spec{Name: "config get of a key that is not set", Values: devValues, Call: configCmd("get repo.product_name --format json"),
		Message: `{"key":"repo.product_name","value":null,"source":"default"}`})
	rc.Run(t, rc.Spec{Name: "config get of a key with a default", Values: devValues, Call: configCmd("get repo.commits.style --format yaml"),
		Message: "source: default"})
	rc.Run(t, rc.Spec{Name: "config get, a quoted segment and a default", Values: devValues, Call: configCmd(`get repo.branches."main".landing`),
		Message: `"value":"direct-merge","source":"default"}`})
	rc.Run(t, rc.Spec{Name: "config get of a table", Values: devValues + "\n[branches.main]\nlanding = \"pr\"", Call: configCmd("get repo.branches.main"),
		Message: `{"key":"repo.branches.main","value":{"landing":"pr"},"source":"file"}`})
	// A whole tool table carries env: the file value, else default_envs.
	rc.Run(t, rc.Spec{Name: "config get of a tool table, with env", Values: devValues + "\n[tools.node]", Call: configCmd("get tools.node"),
		Message: `{"key":"tools.node","value":{"icons":[],"skills":[],"env":["dev","ci"]},"source":"file"}`})
	rc.Run(t, rc.Spec{Name: "config get of env, default_envs", Values: devValues + "\n[tools.node]", Call: configCmd("get tools.node.env"),
		Message: `{"key":"tools.node.env","value":["dev","ci"],"source":"default"}`})
	// A tool that the catalog does not have, or that is not selected: value
	// null, source unselected.
	rc.Run(t, rc.Spec{Name: "config get of a tool that bootstrap does not have", Values: devValues, Call: configCmd("get tools.nope.x"),
		Message: `{"key":"tools.nope.x","value":null,"source":"unselected"}`})
	rc.Run(t, rc.Spec{Name: "config get of a tool that is not selected", Values: devValues, Call: configCmd("get tools.go.env"),
		Message: `{"key":"tools.go.env","value":null,"source":"unselected"}`})
	// A value whose winner is a derive script, here the git script of the
	// base pack, which reads repo.core_branches.
	rc.Run(t, rc.Spec{Name: "config get of a derived value", Values: devValues, Call: configCmd("get tools.git.branch_pair"),
		Message: `{"key":"tools.git.branch_pair","value":false,"source":"derived"}`})
	rc.Run(t, rc.Spec{Name: "config get of a derived list", Values: "environments = [ \"dev\" ]\ncore_branches = [ \"main\", \"develop\" ]",
		Call:    configCmd("get tools.git.protected_branches"),
		Message: `{"key":"tools.git.protected_branches","value":["main","develop"],"source":"derived"}`})
	// No catalog: a tools.* get exits 2 with no value; a repo.* get needs
	// none.
	rc.Run(t, rc.Spec{Name: "config get of a tools key, no catalog", Code: 2, Values: devValues + "\n[tools.node]",
		Call: configNoCatalog("get tools.node.env"), Message: "config get tools.node.env needs the catalog, and no clone is cached",
		Check: func(c *rc.Case) {
			c.CheckThat("config get, no catalog: no envelope", !strings.Contains(c.LogText(), `"value"`))
		}})
	rc.Run(t, rc.Spec{Name: "config get of a repo key, no catalog", Values: devValues, Call: configNoCatalog("get repo.repo_name"),
		Message: `{"key":"repo.repo_name","value":"test","source":"file"}`})
	// A value that virajp-plugins contributes to the claude tool: with no
	// file entry, its source is contributed; with a file entry too, it is
	// file, and contributed_by names the contributor.
	rc.Run(t, rc.Spec{Name: "config get of a contributed tools value", Values: devValues + "\n[tools.virajp-plugins]",
		Call:    configCmd("get tools.claude.plugins.user --format json"),
		Message: `{"key":"tools.claude.plugins.user","value":{"vwf@virajp-plugins":"virajp/claude-plugins"},"source":"contributed","contributed_by":["virajp-plugins"]}`})
	rc.Run(t, rc.Spec{Name: "config get of a tools value with file and contributed entries",
		Values: devValues + "\n[tools.virajp-plugins]\n[tools.claude.plugins.user]\n\"own@acme\" = \"acme/own\"",
		Call:   configCmd("get tools.claude.plugins.user --format json"), Message: `"source":"file","contributed_by":["virajp-plugins"]}`,
		Check: func(c *rc.Case) {
			m, ok := logJSON(c)
			want := map[string]any{"own@acme": "acme/own", "vwf@virajp-plugins": "virajp/claude-plugins"}
			c.CheckThat("config get: the file entry and the contributed entry", ok && reflect.DeepEqual(m["value"], want))
		}})
	rc.Run(t, rc.Spec{Name: "config get of a release level, no releases.toml", Values: devValues, Call: configCmd("get releases.api"),
		Message: `{"key":"releases.api","value":"NONE","source":"default"}`})
	rc.Run(t, rc.Spec{Name: "config get of an unknown key", Code: 2, Values: devValues, Call: configCmd("get repo.nope"),
		Message: "repo.nope is not a key of the values"})
	rc.Run(t, rc.Spec{Name: "config get without a values folder", Code: 2, Values: devValues,
		Change: func(c *rc.Case) { _ = os.RemoveAll(c.Values) }, Call: configCmd("get repo.repo_name"), Message: "run bootstrap migrate"})
	rc.Run(t, rc.Spec{Name: "config alone", Code: 2, Values: devValues, Call: configCmd(""),
		Message: "config needs get, set, unset or show; the settings of the engine are bootstrap settings"})
}

// keepRepo copies repo.toml before a refused write.
func keepRepo(c *rc.Case) {
	harness.WriteFile(c.T, filepath.Join(c.Dir, "repo.before"), harness.ReadFile(c.RepoValues))
}

func refused(args ...string) func(c *rc.Case) int {
	return func(c *rc.Case) int {
		keepRepo(c)
		return c.Engine(args...)
	}
}

func checkUnchanged(c *rc.Case) {
	before, err1 := os.ReadFile(filepath.Join(c.Dir, "repo.before"))
	after, err2 := os.ReadFile(c.RepoValues)
	c.CheckThat("a refused set: repo.toml stays", err1 == nil && err2 == nil && string(before) == string(after))
}

func TestConfigSet(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "config set, then get", Values: devValues,
		Call: func(c *rc.Case) int {
			return engineSeq(c, []string{"config", "set", "repo.product_name", "acme"},
				[]string{"config", "get", "repo.product_name", "--format", "json"})
		}, Message: `{"key":"repo.product_name","value":"acme","source":"file"}`,
		Check: func(c *rc.Case) {
			c.CheckThat("config set: the sync line", c.LogHas("run bootstrap sync to apply it"))
			c.CheckThat("config set: the value in repo.toml", c.TomlQ(`.product_name == "acme"`, c.RepoValues))
		}})
	rc.Run(t, rc.Spec{Name: "config set of an unknown key", Code: 2, Values: devValues,
		Call: refused("config", "set", "repo.nope", "x"), Message: "repo.nope is not a key of the values", Check: checkUnchanged})
	rc.Run(t, rc.Spec{Name: "config set that breaks a rule between keys", Code: 2, Values: devValues,
		Call:    refused("config", "set", "repo.branches.feature.landing", "pr"),
		Message: "feature is not in core_branches - add it there, or remove the table", Check: checkUnchanged})
	rc.Run(t, rc.Spec{Name: "config set of a value outside its enum", Code: 2, Values: devValues,
		Call:    refused("config", "set", "repo.branches.main.landing", "merge"),
		Message: "is not one of pr, direct-merge, direct-commit", Check: checkUnchanged})
	rc.Run(t, rc.Spec{Name: "config unset of a required key", Code: 2, Values: devValues,
		Call:    refused("config", "unset", "repo.repo_name"),
		Message: "repo.repo_name is a required key of repo.toml, so config unset cannot remove it", Check: checkUnchanged})
	rc.Run(t, rc.Spec{Name: "config unset, then get", Values: "environments = [ \"dev\" ]\nproduct_name = \"acme\"",
		Call: func(c *rc.Case) int {
			return engineSeq(c, []string{"config", "unset", "repo.product_name"}, []string{"config", "get", "repo.product_name"})
		}, Message: `{"key":"repo.product_name","value":null,"source":"default"}`,
		Check: func(c *rc.Case) {
			c.CheckThat("config unset: the key is gone", !strings.Contains(harness.ReadFile(c.RepoValues), "product_name"))
		}})
	rc.Run(t, rc.Spec{Name: "config set of a tools key, then get", Values: devValues + "\n[tools.node]",
		Call: func(c *rc.Case) int {
			if code := c.Engine("config", "set", "tools.node.env", `["dev"]`); code != 0 {
				return code
			}
			c.Env = harness.SetEnv(c.Env, "BOOTSTRAP_BIN="+harness.Bin)
			return c.Engine("config", "get", "tools.node.env")
		}, Message: `{"key":"tools.node.env","value":["dev"],"source":"file"}`})
	rc.Run(t, rc.Spec{Name: "config set of a tool that is not selected", Code: 2, Values: devValues,
		Call:    func(c *rc.Case) int { return c.Engine("config", "set", "tools.go.env", `["dev"]`) },
		Message: "go is not selected, so tools.go.env cannot be set - run bootstrap add tool go"})
	rc.Run(t, rc.Spec{Name: "config set of a key that the tool does not have", Code: 2, Values: devValues + "\n[tools.node]",
		Call: configCmd("set tools.node.version 1"), Message: "version is not a key of the tool node"})
}

func TestConfigReleases(t *testing.T) {
	// set keeps the higher level, unset clears it, and the first set creates
	// releases.toml with format = 4.
	rc.Run(t, rc.Spec{Name: "config set releases.x PATCH, MINOR, PATCH keeps MINOR", Values: devValues,
		Call: func(c *rc.Case) int {
			return engineSeq(c, []string{"config", "set", "releases.api", "PATCH"}, []string{"config", "set", "releases.api", "MINOR"},
				[]string{"config", "set", "releases.api", "PATCH"}, []string{"config", "get", "releases.api"})
		}, Message: `{"key":"releases.api","value":"MINOR","source":"file"}`,
		Check: func(c *rc.Case) {
			f := filepath.Join(c.Values, "releases.toml")
			c.CheckThat("releases: the file has format = 4", c.TomlQ(".format == 4", f))
			c.CheckThat("releases: MINOR stays", c.TomlQ(`.api == "MINOR"`, f))
			c.CheckThat("releases: the info line", c.LogHas("releases.api stays MINOR: it is higher than PATCH"))
		}})
	rc.Run(t, rc.Spec{Name: "config unset of a release level", Values: devValues,
		Call: func(c *rc.Case) int {
			return engineSeq(c, []string{"config", "set", "releases.api", "MAJOR"}, []string{"config", "unset", "releases.api"},
				[]string{"config", "get", "releases.api"})
		}, Message: `{"key":"releases.api","value":"NONE","source":"default"}`})
	rc.Run(t, rc.Spec{Name: "config set of a release level outside its enum", Code: 2, Values: devValues,
		Call: configCmd("set releases.api BIG"), Message: "is not one of NONE, PATCH, MINOR, MAJOR"})
}

// emptyValue tells whether <v> is null, an empty table or an empty list.
func emptyValue(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case map[string]any:
		return len(x) == 0
	case []any:
		return len(x) == 0
	}
	return false
}

func TestConfigShow(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "config show repo --format json", Values: devValues, Call: configCmd("show repo --format json"),
		Check: func(c *rc.Case) {
			m, ok := logJSON(c)
			c.CheckThat("config show repo --format json", ok && m["repo_name"] == "test" && m["format"] == float64(4))
		}})
	rc.Run(t, rc.Spec{Name: "config show tools --format toml", Values: devValues + "\n[tools.node]", Call: configCmd("show tools --format toml"),
		Message: "[tools.node]"})
	rc.Run(t, rc.Spec{Name: "config show releases, no releases.toml", Values: devValues, Call: configCmd("show releases --format yaml"),
		Check: func(c *rc.Case) { c.CheckThat("config show releases: an empty table", logIs(c, "{}")) }})
	rc.Run(t, rc.Spec{Name: "config show, all the files", Values: devValues + "\n[tools.node]", Call: configCmd("show --format json"),
		Check: func(c *rc.Case) {
			m, ok := logJSON(c)
			repo, _ := m["repo"].(map[string]any)
			tools, _ := m["tools"].(map[string]any)
			inner, _ := tools["tools"].(map[string]any)
			_, node := inner["node"]
			c.CheckThat("config show: the three files", ok && repo["repo_name"] == "test" && node && emptyValue(m["releases"]))
		}})
	rc.Run(t, rc.Spec{Name: "config show of an unknown file", Code: 2, Values: devValues, Call: configCmd("show nope"),
		Message: "config show takes repo, tools, releases or packs, not nope"})
	rc.Run(t, rc.Spec{Name: "settings prints the settings of the engine", Values: devValues,
		Call: func(c *rc.Case) int {
			unsetSettings(c)
			return c.Engine("settings")
		}, Message: "cache_dir "})
}

// TestOwnPacks: add pack of the own packs of the repository, and a sync that
// does not read them.
func TestOwnPacks(t *testing.T) {
	own := func(lines ...string) func(c *rc.Case) {
		return func(c *rc.Case) {
			harness.WriteFile(c.T, filepath.Join(c.Values, "packs.toml"), harness.Lines(lines...))
		}
	}
	add := func(args ...string) func(c *rc.Case) int {
		return func(c *rc.Case) int {
			return c.Engine(append([]string{"add", "pack", "--project", "root"}, args...)...)
		}
	}
	has := func(tool string, want bool) func(c *rc.Case) {
		return func(c *rc.Case) {
			c.CheckThat("add pack: "+tool, c.TomlQ(`(.tools // {}) | has("`+tool+`")`, "") == want)
		}
	}
	both := func(c *rc.Case) {
		harness.AppendFile(c.T, c.ClonePath("repo/packs.toml"), harness.Lines("", "[pack.extra]", "go = {}"))
	}
	rc.Run(t, rc.Spec{Name: "add pack of an own pack, a dry run", Values: devValues + rootProject, Change: own("[pack.mine]", "go = {}"),
		Call: add("mine", "--dry-run"), Message: "select go", Check: has("go", false)})
	rc.Run(t, rc.Spec{Name: "add pack of an own pack", Values: devValues + rootProject, Change: own("[pack.mine]", "go = {}"),
		Call: add("mine", "--yes"), Message: "select go",
		Check: func(c *rc.Case) {
			has("go", true)(c)
			c.CheckThat("the own packs stay", harness.ReadFile(filepath.Join(c.Values, "packs.toml")) == "[pack.mine]\ngo = {}\n")
		}})
	rc.Run(t, rc.Spec{Name: "add pack of an own pack that names a catalog pack", Values: devValues + rootProject,
		Change: func(c *rc.Case) { both(c); own("[pack.mine]", `"pack:extra" = {}`)(c) },
		Call:   add("mine", "--yes"), Message: "select go", Check: has("go", true)})
	rc.Run(t, rc.Spec{Name: "add pack of a name that both have", Values: devValues + rootProject,
		Change: func(c *rc.Case) { both(c); own("[pack.extra]", "rust = {}")(c) },
		Call:   add("extra", "--dry-run"), Message: "the own pack extra has the name of a catalog pack - the own pack wins",
		Check: func(c *rc.Case) {
			c.CheckThat("add pack: the own pack", c.LogHas("select rust") && c.LogLacks("select go"))
			c.CheckThat("add pack: one warning", strings.Count(c.LogText(), "the own pack wins") == 1)
		}})
	rc.Run(t, rc.Spec{Name: "add pack of an own pack that is not valid", Code: 2, Values: devValues + rootProject, Change: own("[pack.mine]", "nope = {}"),
		Call: add("mine", "--yes"), Message: "nope is not a bootstrap tool (named in pack mine)"})
	rc.Run(t, rc.Spec{Name: "add pack of an own pack with a value that yq can read as an expression", Values: devValues + rootProject,
		Change: own("[pack.mine]", `vscode = { extensions = [ 'a\(strenv(HOME))', 'b\\(strenv(HOME))' ] }`),
		Call:   add("mine", "--yes"),
		Check: func(c *rc.Case) {
			c.CheckThat("add pack: each text exactly", strings.Contains(harness.ReadFile(filepath.Join(c.Values, "tools.toml")), `[ "a\\(strenv(HOME))", "b\\\\(strenv(HOME))" ]`))
		}})
	const list = "[tools.go]\n\n[tools.vscode]\nextensions = [\n  \"a.b\", # one\n  # two\n"
	rc.Run(t, rc.Spec{Name: "add pack that adds to a list with comments, two times", Values: devValues + rootProject,
		Change: func(c *rc.Case) {
			harness.WriteFile(c.T, filepath.Join(c.Values, "tools.toml"), "format = 4\n\n"+list+"] # three\n")
			own("[pack.mine]", `vscode = { extensions = [ "c.d" ] }`)(c)
		},
		Call: func(c *rc.Case) int {
			if code := add("mine", "--yes")(c); code != 0 {
				return code
			}
			harness.WriteFile(c.T, filepath.Join(c.Dir, "tools.before"), harness.ReadFile(filepath.Join(c.Values, "tools.toml")))
			return add("mine", "--yes")(c)
		},
		Check: func(c *rc.Case) {
			text := harness.ReadFile(filepath.Join(c.Values, "tools.toml"))
			c.CheckThat("add pack: the comments stay", strings.Contains(text, list+"  \"c.d\",\n] # three\n"))
			c.CheckThat("add pack: the second time changes nothing", text == harness.ReadFile(filepath.Join(c.Dir, "tools.before")))
		}})
	rc.Run(t, rc.Spec{Name: "add pack of an own pack with a folder of a tool", Code: 2, Values: devValues + rootProject, Change: own("[pack.mine]", `"node/tasks" = {}`),
		Call: add("mine", "--yes"), Message: `"node/tasks" is not a bootstrap tool (named in pack mine)`})
	for _, name := range []string{"one", "outside"} {
		rc.Run(t, rc.Spec{Name: "add pack of an own pack with a loop: " + name, Code: 2, Values: devValues + rootProject,
			Change: own("[pack.one]", "go = {}", `"pack:two" = {}`, "[pack.two]", `"pack:one" = {}`, "[pack.outside]", "go = {}", `"pack:one" = {}`),
			Call: func(c *rc.Case) int {
				c.CommitConsumer()
				return add(name, "--yes")(c)
			}, Message: "a pack loop: one -> two -> one",
			Check: func(c *rc.Case) {
				c.CheckThat("add pack: nothing written", harness.Git(c.T, c.Consumer, "status", "--porcelain") == "")
			}})
	}
	rc.Run(t, rc.Spec{Name: "add pack of an unknown name with broken own packs", Code: 2, Values: devValues + rootProject, Change: own("[pack.mine"),
		Call: add("mine", "--yes"), Message: "packs.toml: toml: "})
	rc.Run(t, rc.Spec{Name: "add pack of a catalog pack with broken own packs", Values: devValues + rootProject,
		Change: func(c *rc.Case) { both(c); own("[pack.mine")(c) },
		Call:   add("extra", "--dry-run"), Message: "the own packs are left out",
		Check: func(c *rc.Case) { c.CheckThat("add pack: the catalog pack", c.LogHas("select go")) }})
	rc.Run(t, rc.Spec{Name: "a sync with a loop of own packs", Values: devValues,
		Change: own("[pack.one]", `"pack:two" = {}`, "[pack.two]", `"pack:one" = {}`),
		Call:   func(c *rc.Case) int { return c.Engine("sync") }, Message: "Synced: ",
		Check: func(c *rc.Case) { c.CheckThat("sync: no line of the loop", c.LogLacks("loop")) }})
	rc.Run(t, rc.Spec{Name: "a sync with broken own packs", Values: devValues, Change: own("[pack.mine"),
		Call: func(c *rc.Case) int { return c.Engine("sync") }, Message: "Synced: ",
		Check: func(c *rc.Case) {
			c.CheckThat("sync: no line of the own packs", c.LogLacks("packs.toml"))
			c.CheckThat("sync: the own packs stay", harness.ReadFile(filepath.Join(c.Values, "packs.toml")) == "[pack.mine\n")
		}})
}

// TestPackProjects: add pack --project records each named pack at the end of the
// packs list of each project (D2, D4, D8, D21).
func TestPackProjects(t *testing.T) {
	const values = devValues + "\n\n# The site.\n[projects.web]\nfolder = \"web\" # here\n\n[projects.api]\nfolder = \"api\"\npacks = [\n  \"base\", # one\n]\n"
	packs := func(c *rc.Case) {
		harness.AppendFile(c.T, c.ClonePath("repo/packs.toml"), harness.Lines("", "[pack.extra]", "go = {}", "", "[pack.outer]", `"pack:extra" = {}`))
	}
	// call syncs, commits and keeps the two values files, then runs the engine
	// with each argument list, in order.
	call := func(calls ...string) func(c *rc.Case) int {
		return func(c *rc.Case) int {
			if code := c.Synced(); code != 0 {
				return code
			}
			keepRepo(c)
			harness.WriteFile(c.T, filepath.Join(c.Dir, "tools.before"), harness.ReadFile(c.ToolsValues))
			for _, a := range calls {
				if code := c.Engine(strings.Fields(a)...); code != 0 {
					return code
				}
			}
			return 0
		}
	}
	// recorded: repo.toml is the file before the command with each old text of
	// <pairs> changed to the new one.
	recorded := func(c *rc.Case, pairs ...string) {
		want := strings.NewReplacer(pairs...).Replace(harness.ReadFile(filepath.Join(c.Dir, "repo.before")))
		c.CheckThat("the record, and the rest of repo.toml", harness.ReadFile(c.RepoValues) == want)
	}
	toolsStay := func(c *rc.Case) {
		c.CheckThat("tools.toml stays", harness.ReadFile(c.ToolsValues) == harness.ReadFile(filepath.Join(c.Dir, "tools.before")))
	}
	stays := func(c *rc.Case) {
		c.CheckThat("no change of a file", harness.Git(c.T, c.Consumer, "status", "--porcelain") == "")
	}
	const web, webExtra = "# here\n", "# here\npacks = [ \"extra\" ]\n"
	const goValues = values + "\n[tools.go]"

	rc.Run(t, rc.Spec{Name: "--project: the tools and the record", Values: values, Change: packs,
		Call: call("add pack extra --project web --yes"), Message: "record the pack extra on the project web",
		Check: func(c *rc.Case) {
			recorded(c, web, webExtra)
			c.CheckThat("the table of go", c.TomlQ(`.tools | has("go")`, ""))
			c.CheckThat("no projects list of the tool", c.TomlQ(`.tools.go | has("projects") | not`, ""))
		}})
	rc.Run(t, rc.Spec{Name: "--project: the same command again", Values: values, Change: packs,
		Call: func(c *rc.Case) int {
			if code := call("add pack extra --project web --yes")(c); code != 0 {
				return code
			}
			c.CommitConsumer()
			return c.Engine("add", "pack", "extra", "--project", "web", "--yes")
		}, Message: "extra is already selected", Check: stays})
	rc.Run(t, rc.Spec{Name: "--project: only the record", Values: goValues, Change: packs,
		Call: call("add pack extra --project web --yes"), Message: "record the pack extra on the project web",
		Check: func(c *rc.Case) {
			recorded(c, web, webExtra)
			toolsStay(c)
			c.CheckThat("not already selected", c.LogLacks("extra is already selected"))
		}})
	rc.Run(t, rc.Spec{Name: "--project: two packs and two projects", Values: values, Change: packs,
		Call: call("add pack outer extra --project web --project=api --yes"),
		Check: func(c *rc.Case) {
			recorded(c, web, "# here\npacks = [ \"outer\", \"extra\" ]\n", "# one\n", "# one\n  \"outer\",\n  \"extra\",\n")
		}})
	rc.Run(t, rc.Spec{Name: "--project: a nested pack", Values: values, Change: packs, Call: call("add pack outer --project web --yes"),
		Check: func(c *rc.Case) { recorded(c, web, "# here\npacks = [ \"outer\" ]\n") }})
	rc.Run(t, rc.Spec{Name: "--project: an own pack that names a catalog pack", Values: values,
		Change: func(c *rc.Case) {
			packs(c)
			harness.WriteFile(c.T, filepath.Join(c.Values, "packs.toml"), harness.Lines("[pack.mine]", `"pack:extra" = {}`))
			// check needs the folder of each project.
			harness.WriteFile(c.T, c.Path("web/x"), "")
			harness.WriteFile(c.T, c.Path("api/x"), "")
		},
		Call: call("add pack mine --project web --yes", "check"),
		Check: func(c *rc.Case) {
			recorded(c, web, "# here\npacks = [ \"mine\" ]\n")
			c.CheckThat("the table of go", c.TomlQ(`.tools | has("go")`, ""))
		}})
	rc.Run(t, rc.Spec{Name: "--project: the project of the root", Values: devValues + rootProject, Change: packs,
		Call: call("add pack extra --project root --yes"),
		Check: func(c *rc.Case) {
			c.CheckThat("the record", c.TomlQ(`.projects.root.packs | join(",") == "extra"`, c.RepoValues))
		}})
	rc.Run(t, rc.Spec{Name: "--project: a dry run", Values: values, Change: packs,
		Call: call("add pack extra --project web --dry-run"), Message: "record the pack extra on the project web", Check: stays})
	rc.Run(t, rc.Spec{Name: "--project: a dry run with --json", Values: values, Change: packs,
		Call: func(c *rc.Case) int {
			if code := call()(c); code != 0 {
				return code
			}
			return engineSplit(c, filepath.Join(c.Dir, "stderr"), "add", "pack", "extra", "--project", "web", "--dry-run", "--json")
		},
		Check: func(c *rc.Case) {
			stays(c)
			env, ok := logJSON(c)
			data, _ := env["data"].(map[string]any)
			plan, _ := data["plan"].(map[string]any)
			changes, _ := plan["changes"].([]any)
			found := false
			for _, x := range changes {
				ch, _ := x.(map[string]any)
				text, _ := ch["content"].(string)
				found = found || ch["path"] == c.RepoValues && ch["note"] == "record the pack extra on the project web" && strings.Contains(text, webExtra)
			}
			c.CheckThat("data.plan.changes has the change of repo.toml", ok && found)
		}})

	const need = `add pack needs --project <name> - name the project of the pack, or the project of the root (folder = ".") for a pack of the whole repository`
	for _, r := range []struct{ name, values, args, message string }{
		{"no --project", values, "add pack extra --yes", need},
		{"no --project with one project", devValues + rootProject, "add pack extra --yes", need},
		{"no --project with a dry run", values, "add pack extra --dry-run", need},
		{"no --project with --json", values, "add pack extra --yes --json", "add pack needs --project <name>"},
		{"an unknown project", values, "add pack extra --project nope --yes", "add it with bootstrap config set repo.projects.nope.folder <folder>"},
		{"an empty value", values, "add pack extra --project= --yes", "--project needs a value"},
		{"add tool", values, "add tool go --project web --yes", "--project is only for add pack"},
		{"mac add pack", values, "mac add pack extra --project web --yes", "mac add pack has no flag --project"},
	} {
		rc.Run(t, rc.Spec{Name: "--project refused: " + r.name, Code: 2, Values: r.values, Change: packs, Call: call(r.args), Message: r.message, Check: stays})
	}

	rc.Run(t, rc.Spec{Name: "--project: a repo.toml with a change that is not committed", Code: 2, Values: values, Change: packs,
		Call: func(c *rc.Case) int {
			if code := call()(c); code != 0 {
				return code
			}
			harness.AppendFile(c.T, c.RepoValues, dirtyLine+"\n")
			return c.Engine("add", "pack", "extra", "--project", "web", "--yes")
		},
		Check: func(c *rc.Case) {
			c.CheckThat("repo.toml keeps its change", harness.ReadFile(c.RepoValues) == harness.ReadFile(filepath.Join(c.Dir, "repo.before"))+dirtyLine+"\n")
			toolsStay(c)
		}})
	rc.Run(t, rc.Spec{Name: "--project: a sync that fails", Code: 1, Values: values, Change: packs,
		Call: func(c *rc.Case) int {
			if code := call()(c); code != 0 {
				return code
			}
			conf := c.Path(".config/mise/conf.d")
			if err := os.Chmod(conf, 0o555); err != nil {
				c.T.Fatal(err)
			}
			code := c.Engine("add", "pack", "extra", "--project", "web", "--yes")
			_ = os.Chmod(conf, 0o755)
			return code
		}, Message: "as it was before the command",
		Check: func(c *rc.Case) {
			recorded(c)
			toolsStay(c)
		}})
}

// TestStackPacks: add pack of the packs of a stack, on a repository that has
// node already.
func TestStackPacks(t *testing.T) {
	const values = devValues + rootProject + "\n[tools.claude]\n[tools.node]"
	// add syncs, then runs add pack with each argument list, each from a clean
	// work tree.
	add := func(calls ...[]string) func(c *rc.Case) int {
		return func(c *rc.Case) int {
			if code := c.Synced(); code != 0 {
				return code
			}
			for _, a := range calls {
				if code := c.Engine(append([]string{"add", "pack", "--yes", "--project", "root"}, a...)...); code != 0 {
					return code
				}
				c.CommitConsumer()
			}
			return 0
		}
	}
	rc.Run(t, rc.Spec{Name: "add pack typescript-library-effect, then cloudflare-d1", Values: values,
		Call: add([]string{"typescript-library-effect"}, []string{"cloudflare-d1"}),
		Check: func(c *rc.Case) {
			c.CheckThat("typescript-library-effect: node gets the skill effect", c.TomlQ(`(.tools.node.skills | join(",")) == "effect"`, ""))
			c.CheckThat("typescript-library-effect: pnpm is selected", c.TomlQ(`.tools | has("pnpm")`, ""))
			c.CheckThat("typescript-library-effect: the effect skill", rc.FileHas(c.Path(".claude/skills/effect/SKILL.md"), "name: effect"))
			c.CheckThat("cloudflare-d1: cloudflare gets the service d1", c.TomlQ(`(.tools.cloudflare.services | join(",")) == "d1"`, ""))
			c.CheckThat("cloudflare-d1: the d1 reference", !rc.NoFile(c.Path(".claude/skills/cloudflare/references/d1.md")))
		}})
	rc.Run(t, rc.Spec{Name: "add pack typescript-library-effect --exclude pnpm, with aube", Values: values + "\n[tools.aube]",
		Call: add([]string{"typescript-library-effect", "--exclude", "pnpm"}),
		Check: func(c *rc.Case) {
			c.CheckThat("--exclude pnpm: node gets the skill effect", c.TomlQ(`(.tools.node.skills | join(",")) == "effect"`, ""))
			c.CheckThat("--exclude pnpm: aube and no pnpm", c.TomlQ(`(.tools | has("aube")) and (.tools | has("pnpm") | not)`, ""))
		}})
}

// TestEachCatalogPack: each pack of repo/packs.toml can be added to a scratch
// repository in a dry run. The names come from the file, so a new pack needs
// no change of the test.
func TestEachCatalogPack(t *testing.T) {
	text := harness.ReadFile(filepath.Join(harness.Root, "repo", "packs.toml"))
	names := regexp.MustCompile(`(?m)^\[pack\.([^\]]+)\]`).FindAllStringSubmatch(text, -1)
	if len(names) == 0 {
		t.Fatal("repo/packs.toml has no pack")
	}
	for _, m := range names {
		name := m[1]
		rc.Run(t, rc.Spec{Name: "add pack " + name + " --dry-run", Values: devValues + rootProject,
			Call: func(c *rc.Case) int { return c.Engine("add", "pack", name, "--project", "root", "--dry-run") }})
	}
}

// TestPackNames: each pack of repo/packs.toml follows the convention
// <tool>[-<type>] (<tech>). The label title is the shown name, and the name of
// the pack is the title with " (" changed to "-" and ")" removed. Only base has
// no labels.
func TestPackNames(t *testing.T) {
	cmd := &harness.Cmd{Args: []string{"yq", "-p", "toml", "-o", "json", ".pack", filepath.Join(harness.Root, "repo", "packs.toml")}}
	code, out := cmd.Run()
	if code != 0 {
		t.Fatalf("yq: code %d: %s", code, out)
	}
	var packs map[string]struct {
		Labels map[string]any `json:"labels"`
	}
	if err := json.Unmarshal([]byte(out), &packs); err != nil {
		t.Fatal(err)
	}
	if _, ok := packs["base"]; !ok {
		t.Error("repo/packs.toml has no pack base")
	}
	form := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*( \([a-z0-9]+(-[a-z0-9]+)*\))?$`)
	command := strings.NewReplacer(" (", "-", ")", "")
	for name, p := range packs {
		if name == "base" || p.Labels == nil {
			if (name == "base") != (p.Labels == nil) {
				t.Errorf("[pack.%s]: only base has no labels", name)
			}
			continue
		}
		title, _ := p.Labels["title"].(string)
		if !form.MatchString(title) {
			t.Errorf("[pack.%s]: the title %q does not have the form <tool>[-<type>] (<tech>)", name, title)
		}
		if got := command.Replace(title); got != name {
			t.Errorf("[pack.%s]: the title %q is the name %s", name, title, got)
		}
	}
}
