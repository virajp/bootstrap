package langtasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// rustCrate is a Cargo.toml of a crate with no workspace.
const rustCrate = "[package]\nname = \"a\"\nversion = \"0.1.0\"\nedition = \"2024\"\n"

// rustProjects declares the projects a and b of the rust tool.
var rustProjects = []string{
	".config/bootstrap/tools.toml", "[tools.rust]\nprojects = [\"a\", \"b\"]\n",
	".config/bootstrap/repo.toml", "[projects.a]\nfolder = \"a\"\n\n[projects.b]\nfolder = \"b\"\n",
}

// rustNoUpgrade is the environment of a case without cargo-upgrade: PATH has
// only the fake bin folder, the mise shim and the system folders, and uv
// gets the python of the tests.
func rustNoUpgrade(c *Consumer) []string {
	python, _ := testTools(c.T)
	return []string{"PATH=" + strings.Join([]string{c.Bin, harness.ShimDir, "/usr/bin", "/bin", "/usr/sbin", "/sbin"},
		string(os.PathListSeparator)), "UV_PYTHON=" + python}
}

// rustCargoFailsOn writes a fake cargo that exits 1 when its first argument
// is <sub>.
func rustCargoFailsOn(c *Consumer, sub string) {
	c.T.Helper()
	script := strings.Replace(fakeScript("cargo"), "exit \"${FAKE_EXIT_CARGO",
		"if [ \"$1\" = "+sub+" ]; then exit 1; fi\nexit \"${FAKE_EXIT_CARGO", 1)
	harness.WriteFile(c.T, filepath.Join(c.Bin, "cargo"), script)
	if err := os.Chmod(filepath.Join(c.Bin, "cargo"), 0o755); err != nil {
		c.T.Fatal(err)
	}
}

// TestRustSetupDeps: setup:deps:55-rust runs in the run folders of the rust
// tool: each folder with a Cargo.toml (the fallback), else the declared
// projects, with the members of a workspace collapsed into its root. It
// fetches with --locked, updates within the ranges with --upgrade, and
// prints the outdated report after the install as a warning only.
func TestRustSetupDeps(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		files []string
		env   []string
		setup func(c *Consumer)
		code  int
		calls string
		has   []string  // lines that the output holds
		hasnt []string  // text that the output does not hold
		after [2]string // when set, the second text comes after the first
	}{
		{
			name:  "the fallback runs in each folder with a Cargo.toml",
			files: []string{"Cargo.toml", rustCrate, "tools/x/Cargo.toml", rustCrate, "docs/readme.md", "x\n"},
			calls: harness.Lines(".: cargo fetch --locked", ".: cargo upgrade --incompatible --dry-run",
				"tools/x: cargo fetch --locked", "tools/x: cargo upgrade --incompatible --dry-run"),
			has: []string{"Installing the Rust dependencies ...", "in the root ...", "in tools/x ...",
				"Checking for outdated Rust dependencies in the root ...",
				"Checking for outdated Rust dependencies in tools/x ..."},
		},
		{
			name: "the declared projects replace the fallback",
			files: append([]string{"Cargo.toml", rustCrate, "a/Cargo.toml", rustCrate, "b/Cargo.toml", rustCrate,
				"c/Cargo.toml", rustCrate}, rustProjects...),
			calls: harness.Lines("a: cargo fetch --locked", "a: cargo upgrade --incompatible --dry-run",
				"b: cargo fetch --locked", "b: cargo upgrade --incompatible --dry-run"),
		},
		{
			name:  "a declared project with no Cargo.toml gives its warning after the header",
			files: append([]string{"a/Cargo.toml", rustCrate, "b/readme.md", "x\n"}, rustProjects...),
			calls: harness.Lines("a: cargo fetch --locked", "a: cargo upgrade --incompatible --dry-run"),
			has:   []string{"Installing the Rust dependencies ...", "the project folder b of [tools.rust] has no"},
			after: [2]string{"Installing the Rust dependencies ...", "the project folder b of [tools.rust] has no"},
		},
		{
			name: "the members of a workspace run one time in its root",
			files: []string{"Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\n",
				"crates/x/Cargo.toml", rustCrate, "crates/y/Cargo.toml", rustCrate},
			calls: harness.Lines(".: cargo fetch --locked", ".: cargo upgrade --incompatible --dry-run"),
		},
		{
			name:  "--upgrade updates Cargo.lock within the ranges",
			files: []string{"Cargo.toml", rustCrate},
			env:   []string{"usage_upgrade=true"},
			calls: harness.Lines(".: cargo update", ".: cargo upgrade --incompatible --dry-run"),
			has:   []string{"Upgrading the Rust dependencies ..."},
		},
		{
			name:  "a failed report is a warning",
			files: []string{"Cargo.toml", rustCrate},
			setup: func(c *Consumer) { rustCargoFailsOn(c, "upgrade") },
			calls: harness.Lines(".: cargo fetch --locked", ".: cargo upgrade --incompatible --dry-run"),
			has:   []string{"cargo upgrade --incompatible --dry-run exited with code 1 in the root."},
		},
		{
			name:  "without cargo-upgrade, one warning and no report",
			files: []string{"Cargo.toml", rustCrate},
			setup: func(c *Consumer) { _ = os.Remove(filepath.Join(c.Bin, "cargo-upgrade")) },
			calls: harness.Lines(".: cargo fetch --locked"),
			has:   []string{"cargo-upgrade of cargo-edit is not installed, so the task prints no outdated report"},
			hasnt: []string{"Checking for outdated"},
		},
		{
			name:  "a declared cargo that mise cannot find stops the task",
			files: []string{"Cargo.toml", rustCrate, "mise.toml", "[tools]\nrust = \"latest\"\n"},
			setup: func(c *Consumer) {
				_ = os.Remove(filepath.Join(c.Bin, "cargo"))
				_ = os.Remove(filepath.Join(c.Bin, "cargo-upgrade"))
			},
			code: 1,
			has:  []string{"rust is declared in the mise config, but mise cannot find cargo."},
		},
		{
			name:  "a failed install stops the task with its code",
			files: []string{"Cargo.toml", rustCrate, "b/Cargo.toml", rustCrate},
			env:   []string{"FAKE_EXIT_CARGO=101"},
			code:  101,
			calls: harness.Lines(".: cargo fetch --locked"),
			has:   []string{"cargo fetch --locked failed in the root with exit code 101."},
		},
		{
			name:  "no Cargo.toml: the task prints nothing",
			files: []string{"readme.md", "x\n"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"rust"}, tc.files...)
			c.Fake("cargo", "cargo-upgrade")
			env := tc.env
			if tc.setup != nil {
				tc.setup(c)
				env = append(env, rustNoUpgrade(c)...)
			}
			got, log := c.Run("setup:deps:55-rust", env...)
			calls := ""
			if _, err := os.Stat(c.Log); err == nil {
				calls = c.CallLines()
			}
			ok := got == tc.code && calls == tc.calls
			for _, line := range tc.has {
				ok = ok && strings.Contains(log, line)
			}
			for _, text := range tc.hasnt {
				ok = ok && !strings.Contains(log, text)
			}
			if tc.after[0] != "" {
				first, second := strings.Index(log, tc.after[0]), strings.Index(log, tc.after[1])
				ok = ok && first != -1 && first < second
			}
			if tc.files[0] == "readme.md" {
				ok = ok && log == ""
			}
			harness.Check(t, "rust setup: "+tc.name, ok,
				fmt.Sprintf("exit %d, want %d\ncalls:\n%s\nwant:\n%s\noutput:\n%s", got, tc.code, calls, tc.calls, log))
		})
	}
}

// TestRustLintCargo: code:lint:92-cargo maps each Cargo.toml and Cargo.lock
// of its list to the nearest run folder of the rust tool and runs
// `cargo metadata --locked` there; a file outside each run folder is not
// checked, and a failed check stops the gate with its code.
func TestRustLintCargo(t *testing.T) {
	t.Parallel()
	files := []string{"a/Cargo.toml", rustCrate, "a/Cargo.lock", "version = 4\n",
		"ws/Cargo.toml", "[workspace]\nmembers = [\"m\"]\n", "ws/m/Cargo.toml", rustCrate,
		"other/Cargo.lock", "version = 4\n"}
	cases := []struct {
		name  string
		env   []string
		code  int
		calls string
		has   []string
		hasnt []string
	}{
		{
			name:  "a file inside a run folder selects it, a file outside selects nothing",
			env:   []string{"usage_files=a/Cargo.lock other/Cargo.lock"},
			calls: harness.Lines("a: cargo metadata --locked --format-version=1"),
			has:   []string{"Linting with cargo ...", "Checking the Cargo.lock in a ..."},
		},
		{
			name:  "a workspace member selects the workspace root",
			env:   []string{"usage_files=ws/m/Cargo.toml"},
			calls: harness.Lines("ws: cargo metadata --locked --format-version=1"),
		},
		{
			name:  "--debug prints one stderr line for each file outside each run folder",
			env:   []string{"usage_debug=true", "usage_files=a/Cargo.lock other/Cargo.lock"},
			calls: harness.Lines("a: cargo metadata --locked --format-version=1"),
			has:   []string{"drop other/Cargo.lock: outside each run folder\n"},
			hasnt: []string{"drop a/Cargo.lock"},
		},
		{
			name: "only a file outside each run folder: the gate prints nothing",
			env:  []string{"usage_files=other/Cargo.lock"},
		},
		{
			name:  "--fix has no fix: one info line",
			env:   []string{"usage_fix=true", "usage_files=a/Cargo.toml"},
			calls: harness.Lines("a: cargo metadata --locked --format-version=1"),
			has:   []string{"cargo has no fix for a Cargo.lock"},
		},
		{
			name:  "a failed check stops the gate with its code",
			env:   []string{"usage_files=a/Cargo.lock", "FAKE_EXIT_CARGO=101"},
			code:  101,
			calls: harness.Lines("a: cargo metadata --locked --format-version=1"),
			has:   []string{"cargo metadata --locked --format-version=1 failed in a with exit code 101."},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"rust"}, files...)
			c.Fake("cargo")
			got, log := c.Run("code:lint:92-cargo", tc.env...)
			calls := ""
			if _, err := os.Stat(c.Log); err == nil {
				calls = c.CallLines()
			}
			ok := got == tc.code && calls == tc.calls
			for _, line := range tc.has {
				ok = ok && strings.Contains(log, line)
			}
			for _, text := range tc.hasnt {
				ok = ok && !strings.Contains(log, text)
			}
			if tc.calls == "" && tc.code == 0 {
				ok = ok && log == ""
			}
			harness.Check(t, "rust lint: "+tc.name, ok,
				fmt.Sprintf("exit %d, want %d\ncalls:\n%s\nwant:\n%s\noutput:\n%s", got, tc.code, calls, tc.calls, log))
		})
	}
}

// rustGateFiles is a repository with the crate a, the workspace ws with the
// member m, and a Rust file outside each run folder.
var rustGateFiles = []string{"a/Cargo.toml", rustCrate, "a/Cargo.lock", "version = 4\n", "a/src/lib.rs", "\n",
	"ws/Cargo.toml", "[workspace]\nmembers = [\"m\"]\n", "ws/m/Cargo.toml", rustCrate, "ws/m/src/lib.rs", "\n",
	"other/x.rs", "\n", "a/readme.md", "x\n"}

// rustGateCase is a case of a gate that compiles each workspace.
type rustGateCase struct {
	name  string
	files []string // files beside rustGateFiles
	env   []string
	code  int
	calls string
	has   []string // text that the output holds
	hasnt []string // text that the output does not hold
}

// runRustGate runs each case of <cases> with the gate <task>. A case with no
// call and the code 0 expects no output.
func runRustGate(t *testing.T, task string, cases []rustGateCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"rust"}, append(append([]string{}, rustGateFiles...), tc.files...)...)
			c.Fake("cargo")
			got, log := c.Run(task, tc.env...)
			calls := ""
			if _, err := os.Stat(c.Log); err == nil {
				calls = c.CallLines()
			}
			ok := got == tc.code && calls == tc.calls
			for _, text := range tc.has {
				ok = ok && strings.Contains(log, text)
			}
			for _, text := range tc.hasnt {
				ok = ok && !strings.Contains(log, text)
			}
			if tc.calls == "" && tc.code == 0 {
				ok = ok && log == ""
			}
			harness.Check(t, task+": "+tc.name, ok,
				fmt.Sprintf("exit %d, want %d\ncalls:\n%s\nwant:\n%s\noutput:\n%s", got, tc.code, calls, tc.calls, log))
		})
	}
}

// rustNoTests is the value check_tests = false of the rust tool.
var rustNoTests = []string{".config/bootstrap/tools.toml", "[tools.rust]\ncheck_tests = false\n"}

// TestRustCheck: code:check:70-cargo runs `cargo check` one time in each run
// folder that holds a file of its list; check_tests = false leaves out
// --all-targets.
func TestRustCheck(t *testing.T) {
	t.Parallel()
	const check = "cargo check --workspace --all-targets --locked"
	runRustGate(t, "code:check:70-cargo", []rustGateCase{
		{
			name:  "--all runs one time in each run folder",
			env:   []string{"usage_all=true"},
			calls: harness.Lines("a: "+check, "ws: "+check),
			has:   []string{"Checking the types with cargo ...", "in a ...", "in ws ..."},
		},
		{
			name:  "a Rust file of a workspace member selects the workspace root",
			env:   []string{"usage_files=ws/m/src/lib.rs ws/m/Cargo.toml"},
			calls: harness.Lines("ws: " + check),
		},
		{
			name:  "check_tests = false leaves out --all-targets",
			files: rustNoTests,
			env:   []string{"usage_files=a/src/lib.rs"},
			calls: harness.Lines("a: cargo check --workspace --locked"),
		},
		{
			name:  "--debug prints one stderr line for each file outside each run folder",
			env:   []string{"usage_debug=true", "usage_files=a/Cargo.lock other/x.rs"},
			calls: harness.Lines("a: " + check),
			has:   []string{"drop other/x.rs: outside each run folder\n"},
			hasnt: []string{"drop a/Cargo.lock"},
		},
		{
			name: "no file in a run folder: the gate prints nothing",
			env:  []string{"usage_files=other/x.rs a/readme.md"},
		},
		{
			name:  "a failed check stops the gate with its code",
			env:   []string{"usage_all=true", "FAKE_EXIT_CARGO=101"},
			code:  101,
			calls: harness.Lines("a: " + check),
			has:   []string{check + " failed in a with exit code 101."},
		},
	})
}

// TestRustClippy: code:lint:75-clippy runs `cargo clippy` one time in each
// run folder that holds a file of its list, with --fix also the fixes, and
// does not read check_tests.
func TestRustClippy(t *testing.T) {
	t.Parallel()
	const clippy = "cargo clippy --workspace --all-targets --locked -- -D warnings"
	runRustGate(t, "code:lint:75-clippy", []rustGateCase{
		{
			name:  "--all runs one time in each run folder",
			env:   []string{"usage_all=true"},
			calls: harness.Lines("a: "+clippy, "ws: "+clippy),
			has:   []string{"Linting with clippy ...", "in a ...", "in ws ..."},
		},
		{
			name:  "a Rust file of a workspace member selects the workspace root",
			env:   []string{"usage_files=ws/m/src/lib.rs ws/m/Cargo.toml"},
			calls: harness.Lines("ws: " + clippy),
		},
		{
			name:  "check_tests = false changes nothing",
			files: rustNoTests,
			env:   []string{"usage_files=a/src/lib.rs"},
			calls: harness.Lines("a: " + clippy),
		},
		{
			name: "--fix fixes the files, also with uncommitted changes",
			env:  []string{"usage_fix=true", "usage_files=a/src/lib.rs"},
			calls: harness.Lines("a: cargo clippy --fix --allow-dirty --allow-staged --workspace --all-targets --locked" +
				" -- -D warnings"),
		},
		{
			name:  "--debug prints one stderr line for each file outside each run folder",
			env:   []string{"usage_debug=true", "usage_files=a/Cargo.lock other/x.rs"},
			calls: harness.Lines("a: " + clippy),
			has:   []string{"drop other/x.rs: outside each run folder\n"},
			hasnt: []string{"drop a/Cargo.lock"},
		},
		{
			name: "no file in a run folder: the gate prints nothing",
			env:  []string{"usage_files=other/x.rs a/readme.md"},
		},
		{
			name:  "a failed gate stops with its code",
			env:   []string{"usage_all=true", "FAKE_EXIT_CARGO=101"},
			code:  101,
			calls: harness.Lines("a: " + clippy),
			has:   []string{clippy + " failed in a with exit code 101."},
		},
	})
}
