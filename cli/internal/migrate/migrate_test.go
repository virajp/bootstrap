package migrate

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// The steps of the tests are small sh scripts. Each one appends its name to
// the file of $LOG, so a test sees the order of the run.

// script gives a step that logs <name>, then runs <body>.
func script(name, body string) string {
	return "#!/bin/sh\necho " + name + " >> \"$LOG\"\n" + body + "\n"
}

// formatStep gives a format step that writes format = <n> into repo.toml of
// the values folder, last.
func formatStep(n string) string {
	return script(n, `printf 'format = `+n+`\n' > "$BOOTSTRAP_VALUES/repo.toml"`)
}

func write(t *testing.T, p, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@x", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@x")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
}

// fixture is a clone, a repository and the options of a run.
type fixture struct {
	clone, root, cache, log string
	o                       Options
}

// newRepo makes a repository at format <format> with a committed file, an
// ignored file and an untracked file, and a clone with the steps <steps>
// (a path below the clone, then its text).
func newRepo(t *testing.T, format string, steps map[string]string) *fixture {
	t.Helper()
	base := t.TempDir()
	f := &fixture{
		clone: filepath.Join(base, "clone"), root: filepath.Join(base, "repo"),
		cache: filepath.Join(base, "cache"), log: filepath.Join(base, "log"),
	}
	for p, text := range steps {
		write(t, filepath.Join(f.clone, p), text, 0o755)
	}
	if err := os.MkdirAll(f.root, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, f.root, "git", "init", "-q")
	write(t, filepath.Join(f.root, ".config/bootstrap/repo.toml"), "format = "+format+"\n", 0o644)
	write(t, filepath.Join(f.root, ".config/bootstrap/repo-generated.tsv"), "# Written by bootstrap.\n", 0o644)
	write(t, filepath.Join(f.root, "run.sh"), "#!/bin/sh\n", 0o755)
	write(t, filepath.Join(f.root, ".gitignore"), "ignored.txt\n", 0o644)
	write(t, filepath.Join(f.root, "ignored.txt"), "secret\n", 0o644)
	run(t, f.root, "git", "add", "-A")
	run(t, f.root, "git", "commit", "-q", "-m", "x")
	write(t, filepath.Join(f.root, "new.txt"), "untracked\n", 0o644)
	f.o = Options{
		Side: Repo, Clone: f.clone, Root: f.root,
		Values:     filepath.Join(f.root, ".config/bootstrap"),
		ValuesFile: filepath.Join(f.root, ".config/bootstrap/repo.toml"),
		Manifest:   filepath.Join(f.root, ".config/bootstrap/repo-generated.tsv"),
		Bin:        "/bin/false", Cache: f.cache, SelectionFrom: 3,
		Environ: append(os.Environ(), "LOG="+f.log),
	}
	return f
}

// ran gives the names that the steps logged.
func (f *fixture) ran(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(f.log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(b))
}

// hashTree gives the hash of each file and link below <root>, with its
// mode, the .git folder included.
func hashTree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		fi, err := os.Lstat(p)
		if err != nil {
			return err
		}
		var b []byte
		if fi.Mode()&os.ModeSymlink != 0 {
			to, _ := os.Readlink(p)
			b = []byte("link:" + to)
		} else if b, err = os.ReadFile(p); err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		rp, _ := filepath.Rel(root, p)
		out[rp] = fi.Mode().String() + " " + hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func emptyCache(t *testing.T, cache string) {
	t.Helper()
	ents, err := os.ReadDir(cache)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if len(ents) != 0 {
		t.Errorf("the cache keeps %d entries, want none", len(ents))
	}
}

func paths(cs []Change) []string {
	var out []string
	for _, c := range cs {
		p := c.Path
		if c.Remove {
			p = "-" + p
		}
		out = append(out, p)
	}
	return out
}

// TestFailureLeavesTree: a failure in step 2 of 3 leaves the real tree
// byte-identical, and the scratch folder goes.
func TestFailureLeavesTree(t *testing.T) {
	f := newRepo(t, "1", map[string]string{
		"repo/migrations/2.py": script("2", `echo changed > run.sh; rm new.txt; printf 'format = 2\n' > "$BOOTSTRAP_VALUES/repo.toml"`),
		"repo/migrations/3.py": script("3", "echo one >&2; echo two >&2; exit 1"),
		"repo/migrations/4.py": formatStep("4"),
	})
	before := hashTree(t, f.root)
	_, err := Run(f.o)
	if fail.CodeOf(err) != fail.Usage {
		t.Fatalf("code = %d (%v), want 2", fail.CodeOf(err), err)
	}
	for _, want := range []string{"repo/migrations/3.py: one", "repo/migrations/3.py: two", "repo/migrations/3.py failed with exit code 1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error %q has no %q", err, want)
		}
	}
	if got := f.ran(t); !reflect.DeepEqual(got, []string{"2", "3"}) {
		t.Errorf("ran %v, want [2 3]", got)
	}
	if after := hashTree(t, f.root); !reflect.DeepEqual(before, after) {
		t.Errorf("the real tree changed")
	}
	emptyCache(t, f.cache)
}

// TestStopFirstStep: exit 6 in step 1 stops the run: step 2 does not run,
// the items come back in order, and no record changes.
func TestStopFirstStep(t *testing.T) {
	f := newRepo(t, "1", map[string]string{
		"repo/migrations/2.py": script("2", `echo changed > run.sh
echo '{"id":"a","file":"run.sh","question":"keep it?"}'
echo '{"id":"b","file":"new.txt","key":"k","question":"why?","instruction":"ask"}'
exit 6`),
		"repo/migrations/3.py": formatStep("3"),
	})
	res, err := Run(f.o)
	if err != nil {
		t.Fatal(err)
	}
	want := []Item{
		{Step: "repo/migrations/2.py", ID: "a", File: "run.sh", Question: "keep it?"},
		{Step: "repo/migrations/2.py", ID: "b", File: "new.txt", Key: "k", Question: "why?", Instruction: "ask"},
	}
	if !reflect.DeepEqual(res.Items, want) {
		t.Errorf("items = %+v, want %+v", res.Items, want)
	}
	if got := f.ran(t); !reflect.DeepEqual(got, []string{"2"}) {
		t.Errorf("ran %v, want [2]", got)
	}
	if !res.Stopped() || res.Format != 1 || res.Versions != nil || len(res.Changes) != 0 {
		t.Errorf("stopped %v, format %d, versions %v, changes %v; want a stop at format 1 with no record and no change",
			res.Stopped(), res.Format, res.Versions, paths(res.Changes))
	}
	emptyCache(t, f.cache)
}

// TestStopSecondStep: exit 6 in step 2 of 3 gives no change, also not
// the changes of step 1 (D73).
func TestStopSecondStep(t *testing.T) {
	f := newRepo(t, "1", map[string]string{
		"repo/migrations/2.py": script("2", `echo two > run.sh; printf 'format = 2\n' > "$BOOTSTRAP_VALUES/repo.toml"`),
		"repo/migrations/3.py": script("3", `echo three > new.txt; echo '{"id":"x","file":"new.txt","question":"q"}'; exit 6`),
		"repo/migrations/4.py": formatStep("4"),
	})
	res, err := Run(f.o)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Changes) != 0 || res.Versions != nil {
		t.Errorf("changes = %v, versions %v; want none", paths(res.Changes), res.Versions)
	}
	if res.Format != 2 || !res.Stopped() {
		t.Errorf("format %d, stopped %v; want 2 and a stop", res.Format, res.Stopped())
	}
}

// TestBadItems: a line that is not an item, an exit 6 with no item, and an
// item with exit 0 are code 2.
func TestBadItems(t *testing.T) {
	for name, body := range map[string]string{
		"not JSON":           "echo nope; exit 6",
		"no id":              `echo '{"file":"a","question":"q"}'; exit 6`,
		"an empty question":  `echo '{"id":"a","file":"a","question":""}'; exit 6`,
		"an unknown key":     `echo '{"id":"a","file":"a","question":"q","x":1}'; exit 6`,
		"a number for a key": `echo '{"id":"a","file":"a","question":"q","key":1}'; exit 6`,
		"two values":         `echo '{"id":"a","file":"a","question":"q"} {}'; exit 6`,
		"no item":            "exit 6",
		"an item and exit 0": `echo '{"id":"a","file":"a","question":"q"}'`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newRepo(t, "1", map[string]string{"repo/migrations/2.py": script("2", body)})
			if _, err := Run(f.o); fail.CodeOf(err) != fail.Usage {
				t.Errorf("code = %d (%v), want 2", fail.CodeOf(err), err)
			}
		})
	}
}

// selection is a Reader of fixed tools.
func selection(tools ...Tool) Reader {
	return func(string) (Selection, error) { return Selection{Tools: tools}, nil }
}

// TestOrder: the format steps, then the tool steps in name order, each from
// its record + 1; a missing <N>.py in the range is skipped; a tool at
// version 1 with file rows runs no step; a new tool runs no step and gets
// its version.
func TestOrder(t *testing.T) {
	f := newRepo(t, "2", map[string]string{
		"repo/migrations/2.py":             formatStep("2"),
		"repo/migrations/3.py":             formatStep("3"),
		"repo/migrations/_lib.py":          "",
		"repo/migrations/prompt.md.tmpl":   "",
		"repo/tools/zeta/migrations/2.py":  script("zeta/2", ""),
		"repo/tools/alpha/migrations/2.py": script("alpha/2", ""),
		"repo/tools/alpha/migrations/4.py": script("alpha/4", ""),
		"repo/tools/beta/migrations/2.py":  script("beta/2", ""),
		"repo/tools/beta/migrations/3.py":  script("beta/3", ""),
		"repo/tools/one/migrations/2.py":   script("one/2", ""),
		"repo/tools/fresh/migrations/2.py": script("fresh/2", ""),
	})
	write(t, f.o.Manifest, "# Written by bootstrap.\nalpha\ta.txt\n#version\tbeta\t2\none\to.txt\nzeta\tz.txt\n", 0o644)
	f.o.Selection = selection(
		Tool{Name: "zeta", Version: 2}, Tool{Name: "beta", Version: 3}, Tool{Name: "alpha", Version: 4},
		Tool{Name: "one"}, Tool{Name: "fresh", Version: 2},
	)
	res, err := Run(f.o)
	if err != nil {
		t.Fatal(err)
	}
	// D59: a file at format 2 runs the step 2 again, then the step 3.
	want := []string{"2", "3", "alpha/2", "alpha/4", "beta/3", "zeta/2"}
	if got := f.ran(t); !reflect.DeepEqual(got, want) {
		t.Errorf("ran %v, want %v", got, want)
	}
	versions := map[string]int{"alpha": 4, "beta": 3, "zeta": 2, "one": 1, "fresh": 2}
	if res.Format != 3 || !reflect.DeepEqual(res.Versions, versions) {
		t.Errorf("format %d, versions %v; want 3 and %v", res.Format, res.Versions, versions)
	}
}

// TestStopToolStep: exit 6 in a tool step gives no record and no change,
// also not of the steps that finished (D73).
func TestStopToolStep(t *testing.T) {
	f := newRepo(t, "2", map[string]string{
		"repo/migrations/2.py":             formatStep("2"),
		"repo/tools/alpha/migrations/2.py": script("alpha/2", ""),
		"repo/tools/alpha/migrations/3.py": script("alpha/3", `echo '{"id":"a","file":"run.sh","question":"q"}'; exit 6`),
		"repo/tools/beta/migrations/2.py":  script("beta/2", ""),
	})
	write(t, f.o.Manifest, "alpha\ta.txt\nbeta\tb.txt\n", 0o644)
	f.o.Selection = selection(Tool{Name: "alpha", Version: 3}, Tool{Name: "beta", Version: 2})
	res, err := Run(f.o)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.ran(t); !reflect.DeepEqual(got, []string{"2", "alpha/2", "alpha/3"}) { // D59: the step 2 again
		t.Errorf("ran %v", got)
	}
	if res.Versions != nil || len(res.Changes) != 0 {
		t.Errorf("versions %v, changes %v; want none", res.Versions, paths(res.Changes))
	}
}

// TestEnvironment: a step gets the variables of the run, and the selection
// only from the format SelectionFrom on.
func TestEnvironment(t *testing.T) {
	dump := `env | grep -E '^(BOOTSTRAP_|GIT_(DIR|WORK_TREE|OPTIONAL_LOCKS)=)' | sed "s|$GIT_WORK_TREE|<cwd>|" | sort > "$LOG.$(basename "$0")"`
	f := newRepo(t, "2", map[string]string{
		"repo/migrations/3.py":             formatStep("3") + dump,
		"repo/migrations/4.py":             formatStep("4") + dump,
		"repo/tools/alpha/migrations/2.py": script("alpha/2", dump),
	})
	f.o.SelectionFrom = 3
	write(t, f.o.Manifest, "alpha\ta.txt\n", 0o644)
	f.o.Selection = selection(Tool{Name: "alpha", Version: 2, Install: []string{"k"}})
	if _, err := Run(f.o); err != nil {
		t.Fatal(err)
	}
	read := func(n string) string {
		b, err := os.ReadFile(f.log + "." + n)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	three, four := read("3.py"), read("4.py")
	if strings.Contains(three, "BOOTSTRAP_SELECTION") || !strings.Contains(four, "BOOTSTRAP_SELECTION") {
		t.Errorf("the selection: step 3\n%s\nstep 4\n%s", three, four)
	}
	for _, want := range []string{
		"BOOTSTRAP_BIN=/bin/false", "BOOTSTRAP_CLONE=" + f.clone, "BOOTSTRAP_SIDE=repo",
		"BOOTSTRAP_VALUES=<cwd>/.config/bootstrap", "BOOTSTRAP_MANIFEST=<cwd>/.config/bootstrap/repo-generated.tsv",
		"GIT_OPTIONAL_LOCKS=0", "GIT_WORK_TREE=<cwd>",
	} {
		if !strings.Contains(three, want+"\n") {
			t.Errorf("step 3 has no %s:\n%s", want, three)
		}
	}
	tool := read("2.py")
	sel := ""
	for _, l := range strings.Split(tool, "\n") {
		if v, ok := strings.CutPrefix(l, "BOOTSTRAP_SELECTION="); ok {
			sel = v
		}
	}
	if sel == "" {
		t.Fatalf("the tool step has no selection:\n%s", tool)
	}
}

// TestSelectionFile: the JSON of BOOTSTRAP_SELECTION.
func TestSelectionFile(t *testing.T) {
	f := newRepo(t, "3", map[string]string{
		"repo/migrations/4.py": formatStep("4") + `cp "$BOOTSTRAP_SELECTION" "$LOG.json"`,
	})
	f.o.Selection = selection(Tool{Name: "b", Install: []string{"npm:x"}, InstallEnv: map[string][]string{"dev": {"y"}}}, Tool{Name: "a"})
	if _, err := Run(f.o); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(f.log + ".json")
	if err != nil {
		t.Fatal(err)
	}
	want := `{"tools":[{"name":"a","install":[],"install_env":{}},{"name":"b","install":["npm:x"],"install_env":{"dev":["y"]}}]}`
	if string(b) != want {
		t.Errorf("got %s, want %s", b, want)
	}
}

// TestApply: Apply writes exactly the change list, with the modes, and a
// delete; the real tree then has the files of the scratch run.
func TestApply(t *testing.T) {
	f := newRepo(t, "1", map[string]string{
		"repo/migrations/2.py": script("2", `printf 'format = 2\n' > "$BOOTSTRAP_VALUES/repo.toml"
mkdir -p d; echo new > d/made.sh; chmod 700 d/made.sh; chmod 600 run.sh; rm new.txt; ln -s run.sh link`),
	})
	before := hashTree(t, f.root)
	res, err := Run(f.o)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		filepath.Join(f.root, ".config/bootstrap/repo.toml"), filepath.Join(f.root, "d/made.sh"),
		filepath.Join(f.root, "link"), "-" + filepath.Join(f.root, "new.txt"), filepath.Join(f.root, "run.sh"),
	}
	if got := paths(res.Changes); !reflect.DeepEqual(got, want) {
		t.Fatalf("changes = %v, want %v", got, want)
	}
	if after := hashTree(t, f.root); !reflect.DeepEqual(before, after) {
		t.Fatal("the run wrote the real tree before Apply")
	}
	if err := res.Apply(); err != nil {
		t.Fatal(err)
	}
	after := hashTree(t, f.root)
	var changed []string
	for p, h := range after {
		if before[p] != h && !strings.HasPrefix(p, ".git/") {
			changed = append(changed, p)
		}
	}
	for p := range before {
		if _, has := after[p]; !has {
			changed = append(changed, "-"+p)
		}
	}
	sort.Strings(changed)
	if w := []string{"-new.txt", ".config/bootstrap/repo.toml", "d/made.sh", "link", "run.sh"}; !reflect.DeepEqual(changed, w) {
		t.Errorf("Apply changed %v, want %v", changed, w)
	}
	for p, mode := range map[string]os.FileMode{"d/made.sh": 0o700, "run.sh": 0o600} {
		if fi, err := os.Stat(filepath.Join(f.root, p)); err != nil || fi.Mode().Perm() != mode {
			t.Errorf("%s: mode %v (%v), want %v", p, fi.Mode().Perm(), err, mode)
		}
	}
	if to, err := os.Readlink(filepath.Join(f.root, "link")); err != nil || to != "run.sh" {
		t.Errorf("link -> %q (%v), want run.sh", to, err)
	}
}

// TestIgnoredPaths: an ignored file is copied only when a # PATHS line of a
// step names it.
func TestIgnoredPaths(t *testing.T) {
	check := func(out string) string {
		return `if [ -f ignored.txt ]; then echo yes > ` + out + `; else echo no > ` + out + `; fi`
	}
	f := newRepo(t, "1", map[string]string{
		"repo/migrations/2.py": script("2", check("seen")+`; printf 'format = 2\n' > "$BOOTSTRAP_VALUES/repo.toml"`),
		"repo/migrations/3.py": "#!/bin/sh\n# PATHS ignored.txt\n" + check("seen3") + "; rm ignored.txt\n",
	})
	res, err := Run(f.o)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range res.Changes {
		got[filepath.Base(c.Path)] = strings.TrimSpace(string(c.Content))
		if c.Remove {
			got[filepath.Base(c.Path)] = "removed"
		}
	}
	if got["seen"] != "no" || got["seen3"] != "yes" || got["ignored.txt"] != "removed" {
		t.Errorf("changes %v, want seen no, seen3 yes and ignored.txt removed", got)
	}
}

// TestBadPaths: a # PATHS line with an absolute path or a .. part is code 2.
func TestBadPaths(t *testing.T) {
	for _, p := range []string{"/etc/x", "../x", "a/../../x", ".."} {
		f := newRepo(t, "1", map[string]string{"repo/migrations/2.py": "#!/bin/sh\n# PATHS " + p + "\n"})
		if _, err := Run(f.o); fail.CodeOf(err) != fail.Usage {
			t.Errorf("%s: code %d (%v), want 2", p, fail.CodeOf(err), err)
		}
	}
}

// TestGitStatus: a step that runs git status leaves .git/index of the real
// repository byte-identical.
func TestGitStatus(t *testing.T) {
	f := newRepo(t, "1", map[string]string{
		"repo/migrations/2.py": script("2", `git status --porcelain > status; git rev-parse --show-toplevel > top
printf 'format = 2\n' > "$BOOTSTRAP_VALUES/repo.toml"`),
	})
	index := filepath.Join(f.root, ".git/index")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Run(f.o)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("git status in a step changed .git/index of the real repository")
	}
	for _, c := range res.Changes {
		if filepath.Base(c.Path) == "status" && !strings.Contains(string(c.Content), "new.txt") {
			t.Errorf("git status in the step: %q, want new.txt", c.Content)
		}
		if filepath.Base(c.Path) == "top" && strings.TrimSpace(string(c.Content)) == f.root {
			t.Errorf("git in the step works in the real tree %s", c.Content)
		}
	}
}

// TestCatalogErrors: a name of a migrations folder that is not a step, and
// a gap in the format steps, are code 2.
func TestCatalogErrors(t *testing.T) {
	for name, steps := range map[string]map[string]string{
		"a bad name":         {"repo/migrations/notes.txt": ""},
		"a leading zero":     {"repo/migrations/02.py": ""},
		"step 1":             {"repo/migrations/1.py": ""},
		"a bad tool name":    {"repo/migrations/2.py": formatStep("2"), "repo/tools/a/migrations/x.py": ""},
		"a gap in the steps": {"repo/migrations/3.py": formatStep("3")},
	} {
		t.Run(name, func(t *testing.T) {
			f := newRepo(t, "1", steps)
			write(t, f.o.Manifest, "a\tx\n", 0o644)
			f.o.Selection = selection(Tool{Name: "a", Version: 2})
			if _, err := Run(f.o); fail.CodeOf(err) != fail.Usage {
				t.Errorf("code %d (%v), want 2", fail.CodeOf(err), err)
			}
		})
	}
}

// TestOldValues: the old values file gives the format when it exists; no
// key format is 1.
func TestOldValues(t *testing.T) {
	f := newRepo(t, "3", map[string]string{
		"repo/migrations/2.py": script("2", ""),
		"repo/migrations/3.py": script("3", "rm .config/bootstrap.toml"),
	})
	write(t, filepath.Join(f.root, ".config/bootstrap.toml"), "[tools.a]\n", 0o644)
	f.o.OldValues = filepath.Join(f.root, ".config/bootstrap.toml")
	if _, err := Run(f.o); err != nil {
		t.Fatal(err)
	}
	if got := f.ran(t); !reflect.DeepEqual(got, []string{"2", "3"}) {
		t.Errorf("ran %v, want [2 3]", got)
	}
}

// TestRemove: the removal script of each dropped tool runs in name order,
// and the versions lose the dropped tools.
func TestRemove(t *testing.T) {
	f := newRepo(t, "3", map[string]string{
		"repo/tools/b/migrations/remove.py": script("b", "echo b > b.txt"),
		"repo/tools/a/migrations/remove.py": script("a", ""),
	})
	write(t, f.o.Manifest, "#version\ta\t2\n#version\tb\t3\n#version\tc\t1\n", 0o644)
	res, err := Remove(f.o, []string{"b", "a", "none"})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.ran(t); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("ran %v, want [a b]", got)
	}
	if !reflect.DeepEqual(res.Versions, map[string]int{"c": 1}) || len(res.Changes) != 1 {
		t.Errorf("versions %v, changes %v", res.Versions, paths(res.Changes))
	}
}

// TestRecords: the version rows of the manifest.
func TestRecords(t *testing.T) {
	if got := VersionRow("alpha", 3); got != "#version\talpha\t3" {
		t.Errorf("VersionRow = %q", got)
	}
	if got := VersionRows(map[string]int{"b": 2, "a": 1}); !reflect.DeepEqual(got, []string{"#version\ta\t1", "#version\tb\t2"}) {
		t.Errorf("VersionRows = %q", got)
	}
	p := filepath.Join(t.TempDir(), "m.tsv")
	write(t, p, "# Written by bootstrap.\na\tx\na\ty\t{}\n#version\tb\t4\n", 0o644)
	r, err := ReadRecords(p)
	if err != nil {
		t.Fatal(err)
	}
	if r.New("a") || r.New("b") || !r.New("c") || r.Version("a") != 1 || r.Version("b") != 4 {
		t.Errorf("records %+v", r)
	}
	for _, bad := range []string{"#version\tb\tx\n", "#version\tb\t0\n", "#version\t\t1\n", "#version\tb\t1\tz\n"} {
		write(t, p, bad, 0o644)
		if _, err := ReadRecords(p); fail.CodeOf(err) != fail.Usage {
			t.Errorf("%q: code %d, want 2", bad, fail.CodeOf(err))
		}
	}
	if r, err := ReadRecords(filepath.Join(t.TempDir(), "none")); err != nil || len(r.Versions) != 0 {
		t.Errorf("a missing manifest: %+v, %v", r, err)
	}
}

// TestPrompt: the prompt renders the items, the clone, the command and the
// root; a missing template is code 2.
func TestPrompt(t *testing.T) {
	clone := t.TempDir()
	write(t, filepath.Join(clone, "repo/migrations/prompt.md.tmpl"),
		"Run <% .command %> in <% .root %> with <% .clone %>.\n<% range .items %>- <% .id %> <% .file %> [<% .key %>] <% .question %> (<% .step %>)<% if .instruction %> <% .instruction %><% end %>\n<% end %>", 0o644)
	got, err := Prompt(clone, Repo, "bootstrap migrate", "/r", []Item{
		{Step: "repo/migrations/4.py", ID: "a", File: "x", Question: "q1"},
		{Step: "repo/tools/t/migrations/2.py", ID: "b", File: "y", Key: "k", Question: "q2", Instruction: "do"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "Run bootstrap migrate in /r with " + clone + ".\n- a x [] q1 (repo/migrations/4.py)\n- b y [k] q2 (repo/tools/t/migrations/2.py) do\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if _, err := Prompt(clone, Macos, "bootstrap mac migrate", "/h", nil); fail.CodeOf(err) != fail.Usage {
		t.Errorf("a missing template: code %d, want 2", fail.CodeOf(err))
	}
}

// newMac makes a HOME with a values folder at format 1, a declared file
// and a declared folder, and a clone with the steps <steps>. With <outside>,
// the values folder is outside HOME, and HOME has a link to it.
func newMac(t *testing.T, outside bool, steps map[string]string) *fixture {
	t.Helper()
	base := t.TempDir()
	f := &fixture{
		clone: filepath.Join(base, "clone"), root: filepath.Join(base, "home"),
		cache: filepath.Join(base, "cache"), log: filepath.Join(base, "log"),
	}
	for p, text := range steps {
		write(t, filepath.Join(f.clone, p), text, 0o755)
	}
	values := filepath.Join(f.root, ".config/bootstrap")
	if outside {
		values = filepath.Join(base, "config-repo/bootstrap")
	}
	write(t, filepath.Join(values, "macos.toml"), "format = 1\n", 0o644)
	write(t, filepath.Join(f.root, ".zshrc"), "old\n", 0o600)
	write(t, filepath.Join(f.root, ".config/app/a.conf"), "a\n", 0o644)
	if outside {
		if err := os.Symlink(values, filepath.Join(f.root, ".config/bootstrap")); err != nil {
			t.Fatal(err)
		}
	}
	f.o = Options{
		Side: Macos, Clone: f.clone, Root: f.root, Values: values,
		ValuesFile: filepath.Join(values, "macos.toml"),
		Manifest:   filepath.Join(f.cache, "macos-generated.tsv"),
		Bin:        "/bin/false", Cache: f.cache, SelectionFrom: 2,
		Environ: append(os.Environ(), "LOG="+f.log),
	}
	return f
}

// macStep gives a Mac format step that declares the paths of the test and
// runs <body>.
func macStep(n, body string) string {
	return "#!/bin/sh\n# PATHS .zshrc .config/app\n# PATHS .new\necho " + n + " >> \"$LOG\"\n" + body + "\n"
}

// TestMacFailure: a step that changes a declared path, deletes one and
// creates one, then fails, puts each back as it was.
func TestMacFailure(t *testing.T) {
	f := newMac(t, false, map[string]string{
		"macos/migrations/2.py": macStep("2", `printf 'format = 2\n' > "$BOOTSTRAP_VALUES/macos.toml"; echo two > .zshrc`),
		"macos/migrations/3.py": macStep("3", `echo three > .zshrc; rm -r .config/app; echo x > .new; exit 3`),
	})
	before := hashTree(t, f.root)
	if _, err := Run(f.o); fail.CodeOf(err) != fail.Usage {
		t.Fatalf("code %d (%v), want 2", fail.CodeOf(err), err)
	}
	if after := hashTree(t, f.root); !reflect.DeepEqual(before, after) {
		t.Errorf("HOME changed:\nbefore %v\nafter  %v", before, after)
	}
	emptyCache(t, f.cache)
}

// TestMacStop: exit 6 puts back each saved path, also the changes of the
// steps before it, and gives no change (D73).
func TestMacStop(t *testing.T) {
	f := newMac(t, false, map[string]string{
		"macos/migrations/2.py": macStep("2", `printf 'format = 2\n' > "$BOOTSTRAP_VALUES/macos.toml"; echo two > .zshrc`),
		"macos/migrations/3.py": macStep("3", `echo three > .zshrc; echo x > .new; echo '{"id":"a","file":".zshrc","question":"q"}'; exit 6`),
	})
	before := hashTree(t, f.root)
	res, err := Run(f.o)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Changes) != 0 || res.Format != 2 || !res.Stopped() {
		t.Errorf("changes %v, format %d; want none and 2", paths(res.Changes), res.Format)
	}
	if after := hashTree(t, f.root); !reflect.DeepEqual(before, after) {
		t.Error("the stop did not put HOME back")
	}
	if err := res.Discard(); err != nil {
		t.Fatal(err)
	}
	if after := hashTree(t, f.root); !reflect.DeepEqual(before, after) {
		t.Error("Discard did not put HOME back")
	}
	emptyCache(t, f.cache)
}

// TestMacApply: a real run keeps the changes in place, and Apply drops the
// save.
func TestMacApply(t *testing.T) {
	f := newMac(t, false, map[string]string{
		"macos/migrations/2.py": macStep("2", `printf 'format = 2\n' > "$BOOTSTRAP_VALUES/macos.toml"; rm -r .config/app; echo x > .new`),
	})
	res, err := Run(f.o)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		filepath.Join(f.root, ".config/app/a.conf") + " removed", filepath.Join(f.root, ".config/bootstrap/macos.toml"),
		filepath.Join(f.root, ".new"),
	}
	var got []string
	for _, c := range res.Changes {
		if c.Remove {
			got = append(got, c.Path+" removed")
		} else {
			got = append(got, c.Path)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("changes %v, want %v", got, want)
	}
	if err := res.Apply(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(f.root, ".new")); string(b) != "x\n" {
		t.Errorf(".new = %q after Apply", b)
	}
	emptyCache(t, f.cache)
}

// TestMacDryRun: a dry run gives the change list and puts each saved path
// back; a values folder outside HOME, behind a link, is saved and put back,
// and the link stays.
func TestMacDryRun(t *testing.T) {
	for _, mode := range []string{"in HOME", "outside HOME", "through the link"} {
		outside := mode != "in HOME"
		f := newMac(t, outside, map[string]string{
			"macos/migrations/2.py": macStep("2", `printf 'format = 2\n' > "$BOOTSTRAP_VALUES/macos.toml"; echo n > "$BOOTSTRAP_VALUES/new.toml"; echo two > .zshrc`),
		})
		if mode == "through the link" {
			f.o.Values = filepath.Join(f.root, ".config/bootstrap")
			f.o.ValuesFile = filepath.Join(f.o.Values, "macos.toml")
		}
		f.o.DryRun = true
		before, values := hashTree(t, f.root), hashTree(t, f.o.Values)
		res, err := Run(f.o)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Changes) != 3 || res.Format != 2 {
			t.Errorf("%s: changes %v, format %d", mode, paths(res.Changes), res.Format)
		}
		if after := hashTree(t, f.root); !reflect.DeepEqual(before, after) {
			t.Errorf("%s: HOME changed", mode)
		}
		if after := hashTree(t, f.o.Values); !reflect.DeepEqual(values, after) {
			t.Errorf("%s: the values folder changed", mode)
		}
		if fi, err := os.Lstat(filepath.Join(f.root, ".config/bootstrap")); outside && (err != nil || fi.Mode()&os.ModeSymlink == 0) {
			t.Errorf("the link of the values folder is gone (%v)", err)
		}
		emptyCache(t, f.cache)
	}
}

// TestMacRestoreFailure: a put back that cannot copy a save never deletes
// the path first, keeps the save, and names it in the error.
func TestMacRestoreFailure(t *testing.T) {
	f := newMac(t, false, map[string]string{
		// The save of .zshrc (entry 2, after the values folder) cannot be read.
		"macos/migrations/2.py": macStep("2", `echo two > .zshrc; chmod 000 "$CACHE"/migrate.*/save/2/x; exit 1`),
	})
	f.o.Environ = append(f.o.Environ, "CACHE="+f.cache)
	t.Cleanup(func() { _ = exec.Command("chmod", "-R", "u+rwx", f.cache).Run() })
	_, err := Run(f.o)
	if err == nil || !strings.Contains(err.Error(), "the save stays in "+f.cache+"/migrate.") {
		t.Fatalf("error %v, want one that names the save", err)
	}
	if b, rerr := os.ReadFile(filepath.Join(f.root, ".zshrc")); rerr != nil || string(b) != "two\n" {
		t.Errorf(".zshrc = %q (%v), want the file of the step: no delete before the copy", b, rerr)
	}
	saves, _ := filepath.Glob(filepath.Join(f.cache, "migrate.*", "save", "2", "x"))
	if len(saves) != 1 {
		t.Errorf("the save of .zshrc is gone: %v", saves)
	}
	if left, _ := filepath.Glob(filepath.Join(f.root, ".zshrc.bootstrap-*")); len(left) != 0 {
		t.Errorf("a stage folder stays: %v", left)
	}
}

// TestMacRestoreSwap: a values folder behind a link with a folder that
// cannot be emptied (mode 0555) comes back whole, and the link stays; only
// the old copy of the swap stays, and the error names it.
func TestMacRestoreSwap(t *testing.T) {
	f := newMac(t, true, map[string]string{
		"macos/migrations/2.py": macStep("2", `printf 'format = 2\n' > "$BOOTSTRAP_VALUES/macos.toml"; exit 1`),
	})
	f.o.Values = filepath.Join(f.root, ".config/bootstrap")
	f.o.ValuesFile = filepath.Join(f.o.Values, "macos.toml")
	real, err := filepath.EvalSymlinks(f.o.Values)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(real, "sub/f"), "f\n", 0o644)
	if err := os.Chmod(filepath.Join(real, "sub"), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = exec.Command("chmod", "-R", "u+rwx", filepath.Dir(real), f.cache).Run() })
	before := hashTree(t, real)
	_, err = Run(f.o)
	if err == nil || !strings.Contains(err.Error(), "is back, but cannot remove") {
		t.Fatalf("error %v, want the leftover of the swap", err)
	}
	if after := hashTree(t, real); !reflect.DeepEqual(before, after) {
		t.Errorf("the values folder is not back:\nbefore %v\nafter  %v", before, after)
	}
	if fi, err := os.Lstat(f.o.Values); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link of the values folder is gone (%v)", err)
	}
}

// TestMacSignal: a SIGINT, SIGTERM or SIGHUP during the in-place run stops
// the step, and each saved path goes back. A step that ignores the signal is
// killed after stopGrace, or at once on a second signal.
func TestMacSignal(t *testing.T) {
	const ignore = `trap '' INT TERM HUP; `
	cases := []struct {
		name  string
		trap  string
		sig   syscall.Signal
		twice bool
		grace time.Duration
	}{
		{"interrupt", "", syscall.SIGINT, false, stopGrace},
		{"hangup", "", syscall.SIGHUP, false, stopGrace},
		{"ignored then killed after the grace", ignore, syscall.SIGTERM, false, 200 * time.Millisecond},
		{"ignored then killed on a second signal", ignore, syscall.SIGINT, true, time.Minute},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			old := stopGrace
			stopGrace = c.grace
			t.Cleanup(func() { stopGrace = old })
			f := newMac(t, false, map[string]string{
				"macos/migrations/2.py": macStep("2", c.trap+`echo two > .zshrc; rm -r .config/app; touch "$CACHE/started"; exec sleep 30`),
			})
			f.o.Environ = append(f.o.Environ, "CACHE="+f.cache)
			before := hashTree(t, f.root)
			done := make(chan error, 1)
			go func() {
				_, err := Run(f.o)
				done <- err
			}()
			for i := 0; ; i++ {
				if _, err := os.Stat(filepath.Join(f.cache, "started")); err == nil {
					break
				}
				if i == 1000 {
					t.Fatal("the step did not start")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := syscall.Kill(os.Getpid(), c.sig); err != nil {
				t.Fatal(err)
			}
			if c.twice {
				time.Sleep(200 * time.Millisecond)
				if err := syscall.Kill(os.Getpid(), c.sig); err != nil {
					t.Fatal(err)
				}
			}
			select {
			case err := <-done:
				if want := "the run stopped on the signal " + c.sig.String(); err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("error %v, want %q", err, want)
				}
			case <-time.After(20 * time.Second):
				t.Fatal("the run did not stop on the signal")
			}
			if after := hashTree(t, f.root); !reflect.DeepEqual(before, after) {
				t.Errorf("HOME is not back:\nbefore %v\nafter  %v", before, after)
			}
			if err := os.Remove(filepath.Join(f.cache, "started")); err != nil {
				t.Fatal(err)
			}
			emptyCache(t, f.cache)
		})
	}
}

// TestMacSignalChild: a forced stop ends the whole process group of the
// step, so a child that ignores the signal and keeps writing to HOME is gone
// before the put back, and HOME stays as it was before the run.
func TestMacSignalChild(t *testing.T) {
	old := stopGrace
	stopGrace = time.Minute
	t.Cleanup(func() { stopGrace = old })
	f := newMac(t, false, map[string]string{
		"macos/migrations/2.py": macStep("2", `trap '' INT TERM HUP
sh -c 'trap "" INT TERM HUP; echo $$ > "$CACHE/child"; while :; do echo late > .zshrc; sleep 0.01; done' &
while [ ! -s "$CACHE/child" ]; do sleep 0.01; done
touch "$CACHE/started"; exec sleep 30`),
	})
	f.o.Environ = append(f.o.Environ, "CACHE="+f.cache)
	before := hashTree(t, f.root)
	done := make(chan error, 1)
	go func() {
		_, err := Run(f.o)
		done <- err
	}()
	for i := 0; ; i++ {
		if _, err := os.Stat(filepath.Join(f.cache, "started")); err == nil {
			break
		}
		if i == 1000 {
			t.Fatal("the step did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for range 2 {
		if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	select {
	case err := <-done:
		if want := "the run stopped on the signal interrupt"; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error %v, want %q", err, want)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the run did not stop on the signal")
	}
	raw, err := os.ReadFile(filepath.Join(f.cache, "child"))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	if err := syscall.Kill(pid, 0); err != syscall.ESRCH {
		t.Errorf("the child %d of the step still runs (%v)", pid, err)
	}
	time.Sleep(100 * time.Millisecond)
	if after := hashTree(t, f.root); !reflect.DeepEqual(before, after) {
		t.Errorf("HOME is not back:\nbefore %v\nafter  %v", before, after)
	}
	for _, n := range []string{"child", "started"} {
		if err := os.Remove(filepath.Join(f.cache, n)); err != nil {
			t.Fatal(err)
		}
	}
	emptyCache(t, f.cache)
}

// TestParanoidTrust: in paranoid mode, mise runs a step through the exec
// prefix in the scratch copy of a repository with a mise config, because the
// step env trusts that scratch tree, after the paths that the env trusts.
func TestParanoidTrust(t *testing.T) {
	mise, err := exec.LookPath("mise")
	if err != nil {
		t.Skip("no mise on PATH")
	}
	f := newRepo(t, "3", map[string]string{
		"repo/migrations/4.py": formatStep("4") + `printf '%s\n' "$MISE_TRUSTED_CONFIG_PATHS" > "$LOG.trust"`,
	})
	write(t, filepath.Join(f.root, ".config/mise.toml"), "[env]\nSTEP_PROBE = \"1\"\n", 0o644)
	run(t, f.root, "git", "add", "-A")
	run(t, f.root, "git", "commit", "-q", "-m", "mise")
	home := t.TempDir()
	var env []string
	for _, kv := range f.o.Environ {
		if !strings.HasPrefix(kv, "MISE_") {
			env = append(env, kv)
		}
	}
	f.o.Environ = append(env, "MISE_PARANOID=1", "MISE_TRUSTED_CONFIG_PATHS=/nowhere",
		"MISE_CONFIG_DIR="+filepath.Join(home, "config"), "MISE_DATA_DIR="+filepath.Join(home, "data"),
		"MISE_STATE_DIR="+filepath.Join(home, "state"), "MISE_CACHE_DIR="+filepath.Join(home, "cache"),
		"MISE_GLOBAL_CONFIG_FILE="+filepath.Join(home, "config", "config.toml"))
	f.o.Exec = []string{mise, "x", "--"}
	if _, err := Run(f.o); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(f.log + ".trust")
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(string(b))
	if !strings.HasPrefix(got, "/nowhere:") || !strings.Contains(got, string(filepath.Separator)+"migrate.") ||
		!strings.HasSuffix(got, string(filepath.Separator)+"tree") {
		t.Errorf("the trusted paths of the step: %s", got)
	}
}

// TestKeepEnv: BOOTSTRAP_KEEP is a JSON list of Options.Keep. With no id, the
// variable is not set, also when the caller has it.
func TestKeepEnv(t *testing.T) {
	for _, c := range []struct {
		keep []string
		want []string
	}{
		{nil, nil},
		{[]string{"a:1", "b \"c\""}, []string{`BOOTSTRAP_KEEP=["a:1","b \"c\""]`}},
	} {
		r := &runner{o: Options{Side: Macos, Keep: c.keep, Environ: []string{"BOOTSTRAP_KEEP=[\"old\"]", "X=1"}}}
		var got []string
		for _, kv := range r.env("") {
			if strings.HasPrefix(kv, "BOOTSTRAP_KEEP=") {
				got = append(got, kv)
			}
		}
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
			t.Errorf("%q: %q, want %q", c.keep, got, c.want)
		}
	}
}
