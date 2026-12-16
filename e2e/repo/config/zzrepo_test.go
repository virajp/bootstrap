package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

const (
	zzFolder = ".config/mise/conf.d/zz-repo/"
	zzItem   = " (M76 of docs/sync/migrate.md)"
	zzChecks = "check script of mise: "
	// zzSecret is the value of each key that a line must not show.
	zzSecret = "s3cret-value"
)

// zzFile gives the lines <lines> of the file <name> of zz-repo.
func zzFile(name string, lines ...string) func(c *rc.Case) {
	return func(c *rc.Case) { write(c, zzFolder+name, lines...) }
}

// zzShips is the line for a key that the selected tool <tool> ships. <place>
// is the table below mise_env.<env>, and <set> the key after it, or empty.
func zzShips(table, key, env, tool, place, set string) string {
	if set != "" {
		set = " " + set
	}
	return fmt.Sprintf("[%s] %s in %smise.%s.toml: the bootstrap tool %s ships it - remove it, and set the value in [overrides.mise_env.%s.%s]%s of .config/bootstrap/tools.toml%s",
		table, key, zzFolder, env, tool, env, place, set, zzItem)
}

// zzAdd is the line for a pin of the tool <tool>, which is not selected.
func zzAdd(key, env, tool string) string {
	return fmt.Sprintf("[tools] %s in %smise.%s.toml: bootstrap has it in the tool %s - remove it, then run bootstrap add tool %s%s",
		key, zzFolder, env, tool, tool, zzItem)
}

// zzSource is the line for a key that bootstrap sets from repo.toml.
func zzSource(key, env, source string) string {
	return fmt.Sprintf("[env] %s in %smise.%s.toml: bootstrap sets it from %s of .config/bootstrap/repo.toml - remove it, and change %s%s",
		key, zzFolder, env, source, source, zzItem)
}

// zzRefused is a case with a refused key.
type zzRefused struct {
	name   string
	values string
	// env names the file mise.<env>.toml with the lines <own>; empty is dev.
	env string
	own []string
	// change runs after the write of the file.
	change func(c *rc.Case)
	lines  []string
	// fix is the text of tools.toml that replaces the keys, and wrote a yq
	// expression that is true in the file <file> after the fix. An empty fix
	// skips this part.
	fix, file, wrote string
}

// zzLines checks that the log has each of <lines>, in this order, and no
// other line of the check script, and that it shows no value.
func zzLines(c *rc.Case, name string, lines []string) {
	c.T.Helper()
	var got []string
	for _, l := range strings.Split(harness.FlattenLog(c.LogText()), "\n") {
		if _, after, ok := strings.Cut(l, zzChecks); ok {
			got = append(got, after)
		}
	}
	c.CheckThat(name+": the lines", strings.Join(got, "\n") == strings.Join(lines, "\n"))
	checkLogLacks(c, name, zzSecret)
}

// zzNothingWritten checks that the sync wrote no file. The engine adds the
// table of each required tool to tools.toml before it runs a check script.
func zzNothingWritten(c *rc.Case, name string) {
	c.T.Helper()
	status := harness.Git(c.T, c.Consumer, "status", "--porcelain", "--", ".", ":!.config/bootstrap/tools.toml")
	harness.Check(c.T, name+": no written file", status == "", status)
}

func refuse(t *testing.T, z zzRefused) {
	t.Helper()
	if z.env == "" {
		z.env = "dev"
	}
	own := "mise." + z.env + ".toml"
	rc.Run(t, rc.Spec{Name: "zz-repo, " + z.name, Code: 2, Values: z.values, Args: realRun, Change: func(c *rc.Case) {
		write(c, zzFolder+own, z.own...)
		if z.change != nil {
			z.change(c)
		}
	}, Check: func(c *rc.Case) {
		zzLines(c, z.name, z.lines)
		zzNothingWritten(c, z.name)
		if z.fix == "" {
			return
		}
		if err := os.Remove(c.Path(zzFolder + own)); err != nil {
			c.T.Fatal(err)
		}
		harness.AppendFile(c.T, c.ToolsValues, z.fix+"\n")
		c.CommitConsumer()
		cmd := &harness.Cmd{Env: c.Env, Args: []string{harness.Bin, "sync"}}
		code, out := cmd.Run()
		harness.Check(c.T, z.name+": the sync passes with the fix of the line", code == 0, out)
		file := c.Path(".config/mise/conf.d/" + z.file)
		if rc.NoFile(file) {
			harness.Fail(c.T, z.name+": no "+z.file, out)
			return
		}
		harness.Check(c.T, z.name+": the fix writes the value", c.TomlQ(z.wrote, file), harness.ReadFile(file))
	}})
}

// permit runs one dry run that must pass with no line of the check script.
func permit(t *testing.T, name, values string, change func(c *rc.Case)) {
	t.Helper()
	rc.Run(t, rc.Spec{Name: "zz-repo, permitted: " + name, Values: values, Change: change,
		Check: func(c *rc.Case) { zzLines(c, name, nil) }})
}

const (
	zzDev = `environments = [ "dev" ]
`
	zzBoth = `environments = [ "dev", "ci" ]
`
)

func TestZzRepo(t *testing.T) {
	t.Run("tools", testZzTools)
	t.Run("env and settings", testZzValues)
	t.Run("permitted", testZzPermitted)
	t.Run("the script", testZzScript)
}

func testZzTools(t *testing.T) {
	// One literal line, so a change of the helpers of the lines shows.
	refuse(t, zzRefused{name: "a pin of a selected tool", values: zzDev + `[tools.node]`, own: []string{`[tools]`, `node = "` + zzSecret + `"`},
		lines: []string{`[tools] node in .config/mise/conf.d/zz-repo/mise.dev.toml: the bootstrap tool node ships it - remove it, and set the value in [overrides.mise_env.dev.tools.node] version of .config/bootstrap/tools.toml (M76 of docs/sync/migrate.md)`},
		fix:   "[overrides.mise_env.dev.tools.node]\nversion = \"22\"", file: "node/mise.dev.toml", wrote: `.tools.node.version == "22"`})
	refuse(t, zzRefused{name: "the other names of node, sorted by key", values: zzDev + `[tools.node]`,
		own: []string{`[tools]`, `nodejs = "22"`, `"core:node" = { version = "22" }`, `"node[version=` + zzSecret + `]" = "22"`},
		lines: []string{zzShips("tools", "core:node", "dev", "node", "tools.node", "version"),
			zzShips("tools", "node", "dev", "node", "tools.node", "version"),
			zzShips("tools", "nodejs", "dev", "node", "tools.node", "version")}})
	refuse(t, zzRefused{name: "a pin with options that bootstrap ships", values: zzDev + `[tools.cloudflare]`,
		own:   []string{`[tools."npm:cf[minimum_release_age=` + zzSecret + `]"]`, `version = "1"`, `allow_builds = [ "` + zzSecret + `" ]`},
		lines: []string{zzShips("tools", "npm:cf", "dev", "cloudflare", `tools."npm:cf"`, "version")},
		fix:   "[overrides.mise_env.dev.tools.\"npm:cf\"]\nversion = \"1\"", file: "cloudflare/mise.dev.toml", wrote: `.tools["npm:cf"].version == "1"`})
	refuse(t, zzRefused{name: "a pin by a backend name, of a required member", values: zzDev, own: []string{`tools."aqua:jqlang/jq" = "1.7"`},
		lines: []string{zzShips("tools", "aqua:jqlang/jq", "dev", "mise", "tools.jq", "version")},
		fix:   "[overrides.mise_env.dev.tools.jq]\nversion = \"1.7\"", file: "mise/mise.dev.toml", wrote: `.tools.jq.version == "1.7"`})
	refuse(t, zzRefused{name: "a pin of a dependency", values: zzDev + `[tools.kotlin]`, own: []string{`tools.java = "21"`},
		lines: []string{zzShips("tools", "java", "dev", "java", "tools.java", "version")},
		fix:   "[overrides.mise_env.dev.tools.java]\nversion = \"21\"", file: "java/mise.dev.toml", wrote: `.tools.java.version == "21"`})
	refuse(t, zzRefused{name: "a pin of a tool that is not selected", values: zzDev, own: []string{`tools.crane = "0.20"`},
		lines: []string{`[tools] crane in .config/mise/conf.d/zz-repo/mise.dev.toml: bootstrap has it in the tool crane - remove it, then run bootstrap add tool crane (M76 of docs/sync/migrate.md)`},
		fix:   "[tools.crane]\n[overrides.mise_env.dev.tools.crane]\nversion = \"0.20\"", file: "crane/mise.dev.toml", wrote: `.tools.crane.version == "0.20"`})
	refuse(t, zzRefused{name: "aube without pnpm", values: zzDev, own: []string{`tools.aube = "1"`}, lines: []string{zzAdd("aube", "dev", "aube")}})
	refuse(t, zzRefused{name: "two short names with one backend", values: zzDev + `[tools.github]`, own: []string{`tools.github-cli = "2"`},
		lines: []string{zzShips("tools", "github-cli", "dev", "github", "tools.gh", "version")},
		fix:   "[overrides.mise_env.dev.tools.gh]\nversion = \"2\"", file: "github/mise.dev.toml", wrote: `.tools.gh.version == "2"`})
	refuse(t, zzRefused{name: "a short name for a shipped backend name", values: zzDev + `[tools.firebase]`, own: []string{`tools.firebase = "14"`},
		lines: []string{zzShips("tools", "firebase", "dev", "firebase", `tools."npm:firebase-tools"`, "version")},
		fix:   "[overrides.mise_env.dev.tools.\"npm:firebase-tools\"]\nversion = \"14\"", file: "firebase/mise.dev.toml", wrote: `.tools["npm:firebase-tools"].version == "14"`})
	refuse(t, zzRefused{name: "pypi:pyrefly for pipx:pyrefly", values: zzDev + `[tools.python]`, own: []string{`tools."pypi:pyrefly" = "1"`},
		change: func(c *rc.Case) { write(c, "pyproject.toml") },
		lines:  []string{zzShips("tools", "pypi:pyrefly", "dev", "python", `tools."pipx:pyrefly"`, "version")},
		fix:    "[overrides.mise_env.dev.tools.\"pipx:pyrefly\"]\nversion = \"1\"", file: "python/mise.dev.toml", wrote: `.tools["pipx:pyrefly"].version == "1"`})
	refuse(t, zzRefused{name: "a tool of [mise_env.dev.tools], requires_found 4 folders down", values: zzDev + `[tools.node]`,
		own:    []string{`tools."npm:typescript-language-server" = "5"`},
		change: func(c *rc.Case) { write(c, "a/b/c/d/package.json", "{}") },
		lines:  []string{zzShips("tools", "npm:typescript-language-server", "dev", "node", `tools."npm:typescript-language-server"`, "version")},
		fix:    "[overrides.mise_env.dev.tools.\"npm:typescript-language-server\"]\nversion = \"5\"", file: "node/mise.dev.toml", wrote: `.tools["npm:typescript-language-server"].version == "5"`})
}

func testZzValues(t *testing.T) {
	npm := zzShips("settings", "npm.package_manager", "dev", "node", "settings", "")
	npmFix := "[overrides.mise_env.dev.settings]\nnpm.package_manager = \"npm\""
	npmWrote := `.settings.npm.package_manager == "npm"`
	refuse(t, zzRefused{name: "a setting as a dotted key", values: zzDev + `[tools.node]`,
		own: []string{`[settings]`, `npm.package_manager = "npm"`}, lines: []string{npm}, fix: npmFix, file: "node/mise.dev.toml", wrote: npmWrote})
	refuse(t, zzRefused{name: "a setting as a table", values: zzDev + `[tools.node]`,
		own: []string{`[settings.npm]`, `package_manager = "npm"`}, lines: []string{npm}})
	refuse(t, zzRefused{name: "pypi.uvx for pipx.uvx", values: zzDev + `[tools.python]`, own: []string{`settings.pypi.uvx = false`},
		lines: []string{zzShips("settings", "pypi.uvx", "dev", "python", "settings", "pipx.uvx")},
		fix:   "[overrides.mise_env.dev.settings]\npipx.uvx = false", file: "python/mise.dev.toml", wrote: `.settings.pipx.uvx == false`})
	refuse(t, zzRefused{name: "disable_tools of [mise_env.ci]", values: zzBoth, env: "ci", own: []string{`settings.disable_tools = [ "x" ]`},
		lines: []string{zzShips("settings", "disable_tools", "ci", "mise", "settings", "")},
		fix:   "[overrides.mise_env.ci.settings]\ndisable_tools = [ \"x\" ]", file: "mise/mise.ci.toml", wrote: `.settings.disable_tools[0] == "x"`})
	refuse(t, zzRefused{name: "settings.os of two tools", values: zzBoth + "[tools.swift]\nenv = [ \"dev\", \"ci\" ]", env: "ci", own: []string{`settings.os = "linux"`},
		lines: []string{zzShips("settings", "os", "ci", "mise, swift", "settings", "")},
		fix:   "[overrides.mise_env.ci.settings]\nos = \"linux\"", file: "swift/mise.ci.toml", wrote: `.settings.os == "linux"`})
	refuse(t, zzRefused{name: "settings.os with no environments key", values: "", own: []string{`settings.os = "linux"`},
		lines: []string{zzShips("settings", "os", "dev", "mise", "settings", "")},
		fix:   "[overrides.mise_env.dev.settings]\nos = \"linux\"", file: "mise/mise.dev.toml", wrote: `.settings.os == "linux"`})
	refuse(t, zzRefused{name: "gpg_verify of .config/mise.toml", values: zzDev, own: []string{`settings.gpg_verify = false`},
		lines: []string{zzShips("settings", "gpg_verify", "dev", "mise", "settings", "")},
		fix:   "[overrides.mise_env.dev.settings]\ngpg_verify = false", file: "mise/mise.dev.toml", wrote: `.settings.gpg_verify == false`})

	golang := []string{zzShips("env", "GOTOOLCHAIN", "dev", "go", "env", "")}
	golangFix := "[overrides.mise_env.dev.env]\nGOTOOLCHAIN = \"auto\""
	golangWrote := `.env.GOTOOLCHAIN == "auto"`
	refuse(t, zzRefused{name: "an [env] string", values: zzDev + `[tools.go]`, own: []string{`[env]`, `GOTOOLCHAIN = "` + zzSecret + `"`},
		lines: golang, fix: golangFix, file: "go/mise.dev.toml", wrote: golangWrote})
	refuse(t, zzRefused{name: "an [env] table with only value", values: zzDev + `[tools.go]`, own: []string{`[env]`, `GOTOOLCHAIN = { value = "` + zzSecret + `" }`},
		lines: golang})
	refuse(t, zzRefused{name: "an [[env]] list", values: zzDev + `[tools.go]`, own: []string{`[[env]]`, `MINE = "1"`, `[[env]]`, `GOTOOLCHAIN = "` + zzSecret + `"`},
		lines: golang})
	refuse(t, zzRefused{name: "CLOUDSDK_PYTHON, which bootstrap ships as a table", values: zzDev + `[tools.gcloud]`, own: []string{`env.CLOUDSDK_PYTHON = "/x"`},
		lines: []string{zzShips("env", "CLOUDSDK_PYTHON", "dev", "gcloud", "env.CLOUDSDK_PYTHON", "value")},
		fix:   "[overrides.mise_env.dev.env.CLOUDSDK_PYTHON]\nvalue = \"/x\"", file: "gcloud/mise.dev.toml", wrote: `.env.CLOUDSDK_PYTHON.value == "/x"`})
	refuse(t, zzRefused{name: "REPO_NAME and MEMBERS", values: zzDev, env: "ci", own: []string{`[env]`, `REPO_NAME = "` + zzSecret + `"`, `MEMBERS = "` + zzSecret + `"`},
		lines: []string{zzSource("MEMBERS", "ci", "[members.*]"), zzSource("REPO_NAME", "ci", "repo_name")}})

	rc.Run(t, rc.Spec{Name: "zz-repo, gpg_verify with an override for ci only", Args: realRun, Values: zzBoth + `[overrides.mise_env.ci.settings]
gpg_verify = false`, Check: func(c *rc.Case) {
		dev, ci := c.Path(".config/mise/conf.d/mise/mise.dev.toml"), c.Path(".config/mise/conf.d/mise/mise.ci.toml")
		c.CheckThat("gpg_verify: true in dev", c.TomlQ(`.settings.gpg_verify == true`, dev))
		c.CheckThat("gpg_verify: false in ci", c.TomlQ(`.settings.gpg_verify == false`, ci))
	}})
	t.Run("the settings of D11 agree", func(t *testing.T) {
		t.Parallel()
		read := func(expr, file string) string {
			cmd := &harness.Cmd{Args: []string{"yq", "-p", "toml", "-o", "json", "-I0", expr + " | sort_keys(.)", filepath.Join(harness.Root, "repo/tools/mise", file)}}
			code, out := cmd.Run()
			if code != 0 {
				t.Fatalf("yq %s: exit %d\n%s", file, code, out)
			}
			return out
		}
		tool := read(".mise.settings", "tools.toml")
		seed := read(".settings | del(.minimum_release_age_excludes)", "files/.config/mise.toml.tmpl")
		harness.Check(t, "[mise.settings] of tools.toml is [settings] of mise.toml.tmpl", tool == seed && strings.Count(tool, ":") == 6, tool+seed)
	})
}

func testZzPermitted(t *testing.T) {
	permit(t, "no zz-repo folder", zzDev, nil)
	permit(t, "an empty file", zzDev, zzFile("mise.dev.toml"))
	permit(t, "the seeds", zzBoth, func(c *rc.Case) {
		for _, f := range []string{"mise.dev.toml", "mise.ci.toml"} {
			harness.WriteFile(c.T, c.Path(zzFolder+f), harness.ReadFile(c.ClonePath("repo/tools/mise/files/"+zzFolder+f)))
		}
	})
	permit(t, "mise.toml and the personal files", zzDev+`[tools.node]`, func(c *rc.Case) {
		for _, f := range []string{"mise.toml", "mise.local.toml", "mise.dev.local.toml"} {
			zzFile(f, `tools.node = "22"`, `settings.gpg_verify = false`, `env.REPO_NAME = "x"`)(c)
		}
	})
	permit(t, "the own keys of the repository", zzDev+`[tools.node]`, zzFile("mise.dev.toml",
		`[tools]`, `hadolint = "latest"`, `[env]`, `MINE = "1"`, `_.path = [ "bin" ]`,
		`[settings]`, `minimum_release_age_excludes = [ "npm:x" ]`, `experimental = true`, `node.mirror_url = "https://example.com"`,
		`[shell_alias]`, `setup = "x"`))
	permit(t, "an [env] and a [settings] key of a tool that is not selected", zzDev, zzFile("mise.dev.toml",
		`env.GOTOOLCHAIN = "auto"`, `settings.java.shorthand_vendor = "zulu"`))
	permit(t, "disable_tools in dev", zzBoth, zzFile("mise.dev.toml", `settings.disable_tools = [ "x" ]`))
	permit(t, "aube with pnpm", zzDev+`[tools.pnpm]`, zzFile("mise.dev.toml", `tools.aube = "1"`))
	permit(t, "a dev tool and its [env] key in ci", zzBoth+`[tools.fnox]`, zzFile("mise.ci.toml",
		`tools.fnox = "1"`, `tools."github:virajp/bootstrap" = "6"`, `env.FNOX_CONFIG_DIR = "x"`))
	permit(t, "ruff with no pyproject.toml", zzDev+`[tools.python]`, zzFile("mise.dev.toml", `tools.ruff = "1"`))
	permit(t, "ruff with a pyproject.toml 5 folders down", zzDev+`[tools.python]`, func(c *rc.Case) {
		zzFile("mise.dev.toml", `tools.ruff = "1"`)(c)
		write(c, "a/b/c/d/e/pyproject.toml")
	})
	permit(t, "an option as a table", zzDev+`[tools.node]`, zzFile("mise.dev.toml", `tools.node = { version = "22", postinstall = "x" }`))
	permit(t, "an option in the name", zzDev+`[tools.node]`, zzFile("mise.dev.toml", `tools."node[postinstall=x]" = "22"`))
	permit(t, "a list of versions", zzDev+`[tools.node]`, zzFile("mise.dev.toml", `tools.node = [ "22", "20" ]`))
	permit(t, "tools = true over a string", zzDev+`[tools.go]`, zzFile("mise.dev.toml", `env.GOTOOLCHAIN = { value = "auto", tools = true }`))
	permit(t, "settings.os in ci without the environment ci", zzDev, zzFile("mise.ci.toml", `settings.os = "macos"`))
}

// zzRun runs the check script of the clone in the consumer with the bash of
// macOS, where one is at /bin/bash. The fake commands <fakes>, a name and its
// bash body, are first on PATH; the fake bootstrap is BOOTSTRAP_BIN.
func zzRun(fakes map[string]string) func(c *rc.Case) int {
	return func(c *rc.Case) int {
		env := c.Env
		bin := filepath.Join(c.Dir, "fakes")
		for name, body := range fakes {
			file := filepath.Join(bin, name)
			harness.WriteFile(c.T, file, "#!/bin/bash\n"+body+"\n")
			if err := os.Chmod(file, 0o755); err != nil {
				c.T.Fatal(err)
			}
			if name == "bootstrap" {
				env = harness.SetEnv(env, "BOOTSTRAP_BIN="+file)
			}
		}
		c.Env = harness.SetEnv(env, "PATH="+bin+string(os.PathListSeparator)+harness.GetEnv(env, "PATH"))
		return c.Sh(`cd "$consumer"; /bin/bash "$clone/repo/tools/mise/scripts/check" <<< '{}'`)
	}
}

func testZzScript(t *testing.T) {
	// The mise shim of the tests hides the error of mise for a bad file of
	// the active environment, so the bad file is of ci.
	rc.Run(t, rc.Spec{Name: "zz-repo, a file that is not valid TOML", Code: 2, Values: zzBoth, Args: realRun, Change: func(c *rc.Case) {
		zzFile("mise.ci.toml", `[env]`, `TOKEN = "`+zzSecret)(c)
		zzFile("mise.dev.toml", `settings.gpg_verify = false`)(c)
	}, Check: func(c *rc.Case) {
		zzLines(c, "a bad file", []string{"cannot read " + zzFolder + "mise.ci.toml",
			zzShips("settings", "gpg_verify", "dev", "mise", "settings", "")})
		zzNothingWritten(c, "a bad file")
	}})
	check(t, rc.Spec{Name: "zz-repo, bootstrap check with a refused key", Code: 2, Values: zzDev, Change: zzFile("mise.dev.toml", `tools.jq = "1.7"`),
		Check: func(c *rc.Case) {
			zzLines(c, "bootstrap check", []string{zzShips("tools", "jq", "dev", "mise", "tools.jq", "version")})
		}})

	pin := zzFile("mise.dev.toml", `tools.jq = "`+zzSecret+`"`)
	leak := `echo "` + zzSecret + `" >&2; exit `
	script := func(name string, code int, message string, change func(c *rc.Case), fakes map[string]string) {
		t.Helper()
		rc.Run(t, rc.Spec{Name: "zz-repo, the script: " + name, Code: code, Values: zzDev, Change: change, Call: zzRun(fakes), Message: message,
			Check: lacks(name, zzSecret)})
	}
	script("describe fails with code 1", 1, "bootstrap describe --json failed with code 1", pin, map[string]string{"bootstrap": leak + "1"})
	script("describe fails with code 3", 2, "bootstrap describe --json failed - ", pin, map[string]string{"bootstrap": leak + "3"})
	script("describe prints no JSON", 2, "bootstrap describe --json failed - ", pin, map[string]string{"bootstrap": "echo x"})
	script("no match, no describe", 0, "", zzFile("mise.dev.toml", `tools.hadolint = "1"`), map[string]string{"bootstrap": "exit 3"})
	script("yq fails", 2, "cannot read "+zzFolder+"mise.dev.toml", pin, map[string]string{"yq": leak + "1"})
	script("yq prints nothing", 2, "cannot read "+zzFolder+"mise.dev.toml", pin, map[string]string{"yq": "exit 0"})
	script("jq fails", 2, "cannot read "+zzFolder+"mise.dev.toml", pin, map[string]string{"jq": leak + "5"})
	script("yq fails for the catalog", 2, "cannot read the tools.toml files of ", pin, map[string]string{
		"yq": `case "$*" in *filename*) exit 1 ;; *) echo '{"tools":{"jq":"1"}}' ;; esac`})
	selected := `echo '{"data":{"repo":{},"tools":[{"name":"mise"}]}}'`
	script("no registry, the names alone", 2, "[tools] core:jq in ", zzFile("mise.dev.toml", `tools."core:jq" = "1"`, `tools."aqua:jqlang/jq" = "1"`),
		map[string]string{"bootstrap": selected, "mise": "exit 1"})
}
