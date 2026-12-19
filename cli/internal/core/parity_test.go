package core

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/oldform"
)

// TestParity (D32 S7, D34): the format scripts repo/migrations/2.py,
// repo/migrations/3.py and macos/migrations/2.py against the Go code of
// today (MigrateRepo, migrateFolder, MigrateMac), on each before/ of their
// fixture sets in e2e/migrations/testdata that oldform can read. Parity:
// tomllib (here BurntSushi) reads the same data from both outputs, each
// comment line of the input that the Go output keeps is in the output of the
// script, and each other file has the same content. A case where the script
// prints an item asserts the item lines of the case instead.
func TestParity(t *testing.T) {
	if _, err := exec.LookPath("uv"); err != nil {
		t.Skip("uv is not on PATH: the parity of the migration scripts runs them with uv")
	}
	clone, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "bootstrap")
	build := exec.Command("go", "build", "-o", bin, "./cmd/bootstrap")
	build.Dir = filepath.Join(clone, "cli")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	t.Setenv("BOOTSTRAP_CLONE", clone)
	for _, set := range []string{"repo-2", "repo-3", "mac-2"} {
		dir := filepath.Join(clone, "e2e", "migrations", "testdata", set)
		cases, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cases {
			if !c.IsDir() {
				continue
			}
			pc := parityCase{set: set, dir: filepath.Join(dir, c.Name()), clone: clone, bin: bin}
			t.Run(set+"/"+c.Name(), pc.run)
		}
	}
}

// parityCase is one fixture case of a format script.
type parityCase struct {
	set, dir, clone, bin string
}

func (pc parityCase) mac() bool { return strings.HasPrefix(pc.set, "mac-") }

// input gives the values file of the case below a tree, relative to it.
func (pc parityCase) input() string {
	if pc.mac() {
		return ".config/bootstrap/macos.toml"
	}
	return oldform.OldValues
}

func (pc parityCase) run(t *testing.T) {
	before := filepath.Join(pc.dir, "before")
	if _, err := os.Stat(filepath.Join(before, pc.input())); err != nil {
		t.Skipf("no %s: oldform cannot read the case", pc.input())
	}
	code := strings.TrimSpace(readText(t, filepath.Join(pc.dir, "code")))
	if code != "0" && code != "6" {
		t.Skipf("the script exits %s: a stop, not a migration", code)
	}
	goRoot, scriptRoot := pc.tree(t, before), pc.tree(t, before)
	goErr := pc.goMigrate(goRoot)
	exit, items := pc.script(t, scriptRoot)
	if exit == 6 {
		want := readText(t, filepath.Join(pc.dir, "items.jsonl"))
		if got := strings.ReplaceAll(items, scriptRoot, "@ROOT@"); got != want {
			t.Errorf("the items:\n%s\nwant:\n%s", got, want)
		}
		return
	}
	if exit != 0 {
		t.Fatalf("the script exits %d", exit)
	}
	if goErr != nil {
		t.Fatalf("the Go code fails where the script migrates: %v", goErr)
	}
	in, goOut, scriptOut := parityFiles(t, before), parityFiles(t, goRoot), parityFiles(t, scriptRoot)
	var paths []string
	for p := range goOut {
		paths = append(paths, p)
	}
	for p := range scriptOut {
		if _, ok := goOut[p]; !ok {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	for _, p := range paths {
		g, inGo := goOut[p]
		s, inScript := scriptOut[p]
		switch {
		case !inGo:
			t.Errorf("%s: only the script writes it", p)
		case !inScript:
			t.Errorf("%s: only the Go code writes it", p)
		case strings.HasSuffix(p, ".toml"):
			if gd, sd := parityDecode(t, p, g), parityDecode(t, p, s); !reflect.DeepEqual(gd, sd) {
				t.Errorf("%s: the data differ\nGo:\n%s\nscript:\n%s", p, g, s)
			}
		case g != s:
			t.Errorf("%s: the content differs\nGo:\n%q\nscript:\n%q", p, g, s)
		}
	}
	// Each comment line of the input that the Go code keeps is in the output
	// of the script.
	goLines, scriptLines := parityComments(goOut), parityComments(scriptOut)
	for p, text := range in {
		if !strings.HasSuffix(p, ".toml") {
			continue
		}
		for _, l := range strings.Split(text, "\n") {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "#") && goLines[l] && !scriptLines[l] {
				t.Errorf("the comment %q of %s is gone", l, p)
			}
		}
	}
}

// tree copies the fixture tree <before> to a new folder, with the fixture
// names of .gitignore and .gitattributes, and on the repo side makes it a git
// repository with the branches of the case.
func (pc parityCase) tree(t *testing.T, before string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "root")
	for p, text := range parityFiles(t, before) {
		parts := strings.Split(p, "/")
		for i, n := range parts {
			if n == "_gitignore" || n == "_gitattributes" {
				parts[i] = "." + n[1:]
			}
		}
		dst := filepath.Join(root, filepath.FromSlash(strings.Join(parts, "/")))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if pc.mac() {
		return root
	}
	branches := []string{"main"}
	if b, err := os.ReadFile(filepath.Join(pc.dir, "branches")); err == nil {
		branches = strings.Fields(string(b))
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = GitEnv()
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	git("init", "-q", "-b", branches[0])
	git("add", "-A")
	git("commit", "-q", "--allow-empty", "-m", "before")
	for _, b := range branches[1:] {
		git("branch", b)
	}
	return root
}

// goMigrate runs the Go code of today on the tree <root>.
func (pc parityCase) goMigrate(root string) error {
	switch pc.set {
	case "repo-2":
		changes, err := oldform.MigrateRepo(root, filepath.Join(root, oldform.OldValues))
		if err != nil {
			return err
		}
		return oldform.Apply(changes)
	case "repo-3":
		sd := Side{Root: root, Values: filepath.Join(root, ".config", "bootstrap"), Clone: pc.clone, Pwd: root}
		if err := CheckLayout(sd, true); err != nil {
			return err
		}
		p := &PlanResult{Side: sd}
		if err := p.migrateFolder(); err != nil {
			return err
		}
		if err := oldform.Apply(p.Changes); err != nil {
			return err
		}
		return oldform.WriteFile(filepath.Join(sd.Values, "tools.toml"), p.Next)
	}
	ch, err := oldform.MigrateMac(filepath.Join(root, pc.input()))
	if err != nil || ch == nil {
		return err
	}
	return oldform.Apply([]oldform.Change{*ch})
}

// script runs the format script of the case on the tree <root>, through its
// shebang, and gives its exit code and its stdout.
func (pc parityCase) script(t *testing.T, root string) (int, string) {
	t.Helper()
	side, folder, n := "repo", "repo", strings.TrimPrefix(pc.set, "repo-")
	if pc.mac() {
		side, folder, n = "macos", "macos", strings.TrimPrefix(pc.set, "mac-")
	}
	values := filepath.Join(root, ".config", "bootstrap")
	manifest := filepath.Join(values, "repo-generated.tsv")
	if pc.mac() {
		manifest = filepath.Join(t.TempDir(), "no-manifest.tsv")
	}
	home := root
	if !pc.mac() {
		home = t.TempDir()
	}
	cmd := exec.Command(filepath.Join(pc.clone, folder, "migrations", n+".py"))
	cmd.Dir = root
	cmd.Env = append(GitEnv(), "HOME="+home, "BOOTSTRAP_SIDE="+side, "BOOTSTRAP_BIN="+pc.bin,
		"BOOTSTRAP_CLONE="+pc.clone, "BOOTSTRAP_VALUES="+values, "BOOTSTRAP_MANIFEST="+manifest,
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "PYTHONDONTWRITEBYTECODE=1")
	if !pc.mac() {
		cmd.Env = append(cmd.Env, "GIT_DIR="+filepath.Join(root, ".git"), "GIT_WORK_TREE="+root)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("%s: %v", cmd.Path, err)
		}
		if ee.ExitCode() != 6 {
			t.Logf("stderr of %s:\n%s", cmd.Path, stderr.String())
		}
		return ee.ExitCode(), stdout.String()
	}
	return 0, stdout.String()
}

// parityFiles reads each file below <root>, but .git, by its path relative to
// <root>.
func parityFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && e.Name() == ".git" {
			return filepath.SkipDir
		}
		if e.IsDir() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// parityDecode reads the TOML text <text> of <p> as JSON data, so two decodes of
// the same data are equal.
func parityDecode(t *testing.T, p, text string) any {
	t.Helper()
	var m map[string]any
	if _, err := toml.Decode(text, &m); err != nil {
		t.Fatalf("%s: %v\n%s", p, err, text)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// parityComments gives each comment line of the TOML files of <tree>.
func parityComments(tree map[string]string) map[string]bool {
	out := map[string]bool{}
	for p, text := range tree {
		if !strings.HasSuffix(p, ".toml") {
			continue
		}
		for _, l := range strings.Split(text, "\n") {
			if l = strings.TrimSpace(l); strings.HasPrefix(l, "#") {
				out[l] = true
			}
		}
	}
	return out
}
