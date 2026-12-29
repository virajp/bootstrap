package migrations

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// fixedTime is the time of each file of a scratch tree before a run, so a
// check sees a file that a run wrote with the same content.
var fixedTime = time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)

// fixture is one case of a fixture set.
type fixture struct {
	set    string // the set, for example repo-2 or tools/repo/go/2
	name   string // the name of the case
	dir    string // the folder of the case
	side   string // repo or macos
	script string // the absolute path of the script
}

// testdata gives the absolute path of testdata/.
func testdata() string {
	return filepath.Join(harness.Root, "e2e", "migrations", "testdata")
}

// scriptOf gives the side and the script of the set <set>, or an error for a
// set that names no script.
func scriptOf(set, caseDir string) (string, string, error) {
	parts := strings.Split(set, "/")
	switch {
	case set == "library":
		side := "repo"
		if b, err := os.ReadFile(filepath.Join(caseDir, "side")); err == nil {
			side = strings.TrimSpace(string(b))
		}
		if side != "repo" && side != "macos" {
			return "", "", fmt.Errorf("the side %q is not repo or macos", side)
		}
		return side, filepath.Join(caseDir, "script.py"), nil
	case len(parts) == 1 && strings.HasPrefix(set, "repo-"):
		return "repo", filepath.Join(harness.Root, "repo", "migrations", strings.TrimPrefix(set, "repo-")+".py"), nil
	case len(parts) == 1 && strings.HasPrefix(set, "mac-"):
		return "macos", filepath.Join(harness.Root, "macos", "migrations", strings.TrimPrefix(set, "mac-")+".py"), nil
	case len(parts) == 4 && parts[0] == "tools" && (parts[1] == "repo" || parts[1] == "macos"):
		return parts[1], filepath.Join(harness.Root, parts[1], "tools", parts[2], "migrations", parts[3]+".py"), nil
	}
	return "", "", fmt.Errorf("the set %s names no script: see the package comment", set)
}

// fixtures lists each case below testdata/: each folder with a file code.
func fixtures(t *testing.T) []fixture {
	t.Helper()
	var out []fixture
	err := filepath.WalkDir(testdata(), func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && (e.Name() == "before" || e.Name() == "after") {
			return filepath.SkipDir
		}
		if e.IsDir() || e.Name() != "code" {
			return nil
		}
		dir := filepath.Dir(p)
		rel, _ := filepath.Rel(testdata(), dir)
		rel = filepath.ToSlash(rel)
		set, name := filepath.ToSlash(filepath.Dir(rel)), filepath.Base(rel)
		side, script, serr := scriptOf(set, dir)
		if serr != nil {
			return fmt.Errorf("%s: %w", rel, serr)
		}
		out = append(out, fixture{set: set, name: name, dir: dir, side: side, script: script})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].set+"/"+out[i].name < out[j].set+"/"+out[j].name })
	return out
}

// realName gives the name of a fixture file in the scratch tree.
func realName(name string) string {
	switch name {
	case "_gitignore":
		return ".gitignore"
	case "_gitattributes":
		return ".gitattributes"
	}
	return name
}

// node is one file or link of a tree.
type node struct {
	mode    fs.FileMode
	content string // the bytes of a file, or the target of a link
	mtime   time.Time
}

// readTree reads each file and link below <root>, by the path relative to
// <root>, with the fixture names turned into the real names when <fixture>.
// <skip> is a top-level name that it does not read (.git).
func readTree(t *testing.T, root string, fixture bool, skip string) map[string]node {
	t.Helper()
	out := map[string]node{}
	if _, err := os.Lstat(root); os.IsNotExist(err) {
		return out
	}
	err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if rel == "." {
			return nil
		}
		if skip != "" && rel == skip {
			return filepath.SkipDir
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if e.IsDir() {
			return nil
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if fixture {
			for i := range parts {
				parts[i] = realName(parts[i])
			}
		}
		n := node{mode: info.Mode(), mtime: info.ModTime()}
		if info.Mode()&fs.ModeSymlink != 0 {
			n.content, err = os.Readlink(p)
		} else {
			var b []byte
			b, err = os.ReadFile(p)
			n.content = string(b)
		}
		if err != nil {
			return err
		}
		out[strings.Join(parts, "/")] = n
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// writeTree writes the tree <tree> below <root>, each file with its mode and
// the fixed time.
func writeTree(t *testing.T, root string, tree map[string]node) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	for rel, n := range tree {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if n.mode&fs.ModeSymlink != 0 {
			if err := os.Symlink(n.content, p); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.WriteFile(p, []byte(n.content), n.mode.Perm()); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, n.mode.Perm()); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, fixedTime, fixedTime); err != nil {
			t.Fatal(err)
		}
	}
}

// diffTrees gives each difference of <got> from <want>: a missing, an extra
// or a changed file or link, or a changed mode. With <times>, also a
// changed time.
func diffTrees(want, got map[string]node, times bool) []string {
	var out []string
	for rel, w := range want {
		g, ok := got[rel]
		switch {
		case !ok:
			out = append(out, "missing: "+rel)
		case g.mode != w.mode:
			out = append(out, fmt.Sprintf("mode of %s: %v, want %v", rel, g.mode, w.mode))
		case g.content != w.content:
			out = append(out, fmt.Sprintf("content of %s:\n%s\nwant:\n%s", rel, harness.Indent(g.content), harness.Indent(w.content)))
		case times && w.mode.IsRegular() && !g.mtime.Equal(w.mtime):
			out = append(out, "time of "+rel+": the file was written with the same content")
		}
	}
	for rel := range got {
		if _, ok := want[rel]; !ok {
			out = append(out, "extra: "+rel)
		}
	}
	sort.Strings(out)
	return out
}

// scratch is the scratch run of one case.
type scratch struct {
	f    fixture
	dir  string // the folder of the case
	root string // the compared tree: the repository, or the tree of HOME
	cwd  string // the working folder of the run: root, or HOME on the Mac side
	env  []string
}

// prepare copies before/ to the root of a new scratch folder, and gives the
// environment of the run.
func prepare(t *testing.T, f fixture) *scratch {
	t.Helper()
	dir := harness.Dir(t)
	s := &scratch{f: f, dir: dir, root: filepath.Join(dir, "root")}
	writeTree(t, s.root, readTree(t, filepath.Join(f.dir, "before"), true, ""))
	s.cwd = s.root
	home := filepath.Join(dir, "home")
	if f.side == "macos" {
		home = filepath.Join(s.root, caseFile(t, f, "home", "."))
		s.cwd = home
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	values := filepath.Join(s.cwd, ".config", "bootstrap")
	if v := caseFile(t, f, "values", ""); v != "" {
		values = filepath.Join(s.root, v)
	}
	manifest := filepath.Join(dir, "no-manifest.tsv")
	if f.side == "repo" {
		manifest = filepath.Join(values, "repo-generated.tsv")
	}
	if b, err := os.ReadFile(filepath.Join(f.dir, "manifest.tsv")); err == nil {
		manifest = filepath.Join(dir, "manifest.tsv")
		harness.WriteFile(t, manifest, string(b))
	}
	s.env = harness.SetEnv(harness.Env(),
		"HOME="+home, "BOOTSTRAP_SIDE="+f.side, "BOOTSTRAP_BIN="+harness.Bin,
		"BOOTSTRAP_CLONE="+harness.Root, "BOOTSTRAP_VALUES="+values,
		"BOOTSTRAP_MANIFEST="+manifest, "BOOTSTRAP_SELECTION", "BOOTSTRAP_KEEP", "GIT_OPTIONAL_LOCKS=0",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"XDG_CONFIG_HOME="+filepath.Join(dir, "no-config"), "PYTHONDONTWRITEBYTECODE=1")
	if b, err := os.ReadFile(filepath.Join(f.dir, "selection.json")); err == nil {
		p := filepath.Join(dir, "selection.json")
		harness.WriteFile(t, p, string(b))
		s.env = harness.SetEnv(s.env, "BOOTSTRAP_SELECTION="+p)
	}
	if b, err := os.ReadFile(filepath.Join(f.dir, "keep")); err == nil {
		s.env = harness.SetEnv(s.env, "BOOTSTRAP_KEEP="+strings.TrimSpace(string(b)))
	}
	if _, err := os.Stat(filepath.Join(f.dir, "git")); err == nil && f.side != "repo" {
		t.Fatal("the case file git is for the repo side only")
	}
	if f.side == "repo" {
		s.gitInit(t)
		s.env = harness.SetEnv(s.env, "GIT_DIR="+filepath.Join(s.root, ".git"), "GIT_WORK_TREE="+s.root)
	}
	return s
}

// caseFile gives the first line of the case file <name>, a path relative to
// the tree with no .. part, or <def> when the case has no such file.
func caseFile(t *testing.T, f fixture, name, def string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.dir, name))
	if err != nil {
		return def
	}
	v := strings.TrimSpace(string(b))
	if v == "" || filepath.IsAbs(v) || strings.Contains("/"+v+"/", "/../") {
		t.Fatalf("%s: %q is not a path relative to the tree", name, v)
	}
	return v
}

// gitInit makes the root a git repository with one commit of each file that
// git does not ignore, and the branches of the case.
func (s *scratch) gitInit(t *testing.T) {
	t.Helper()
	branches := []string{"main"}
	if b, err := os.ReadFile(filepath.Join(s.f.dir, "branches")); err == nil {
		branches = strings.Fields(string(b))
	}
	if len(branches) == 0 {
		t.Fatal("branches names no branch")
	}
	env := harness.SetEnv(s.env, "GIT_AUTHOR_NAME=e2e", "GIT_AUTHOR_EMAIL=e2e@example.com",
		"GIT_COMMITTER_NAME=e2e", "GIT_COMMITTER_EMAIL=e2e@example.com",
		"GIT_AUTHOR_DATE=2001-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2001-01-01T00:00:00Z")
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", s.root}, args...)...)
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	run("init", "-q", "-b", branches[0])
	run("add", "-A")
	run("-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "before")
	for _, b := range branches[1:] {
		run("branch", b)
	}
	s.gitSetup(t, env)
}

// gitSetup runs the lines of the case file git (repo side), in order, after
// the branches: see the package comment.
func (s *scratch) gitSetup(t *testing.T, env []string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.f.dir, "git"))
	if err != nil {
		return
	}
	out := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", s.root}, args...)...)
		cmd.Env = env
		o, err := cmd.Output()
		if err != nil {
			msg := ""
			if ee, ok := err.(*exec.ExitError); ok {
				msg = string(ee.Stderr)
			}
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, msg)
		}
		return strings.TrimSpace(string(o))
	}
	for n, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		switch {
		case f[0] == "commit" && len(f) == 2:
			head := "refs/heads/" + f[1]
			parent := out("rev-parse", "--verify", head)
			c := out("commit-tree", parent+"^{tree}", "-p", parent, "-m", fmt.Sprintf("git line %d", n+1))
			out("update-ref", head, c, parent)
		case f[0] == "ref" && len(f) == 3 && strings.HasPrefix(f[1], "refs/"):
			out("update-ref", f[1], out("rev-parse", "--verify", f[2]+"^{commit}"))
		case f[0] == "config" && len(f) == 3:
			out("config", f[1], f[2])
		default:
			t.Fatalf("git line %d: %q is not commit <branch>, ref <ref> <rev> or config <key> <value>", n+1, line)
		}
	}
}

// outcome is the result of one run of a script.
type outcome struct {
	code   int
	items  string
	stderr string
}

// run runs the script of the case with the python3 of PATH, in the root,
// with no stdin.
func (s *scratch) run(t *testing.T) outcome {
	t.Helper()
	cmd := exec.Command("python3", "-B", s.f.script)
	cmd.Dir = s.cwd
	cmd.Env = s.env
	cmd.Stdin = strings.NewReader("")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	o := outcome{stderr: stderr.String()}
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("%s: %v", s.f.script, err)
		}
		o.code = ee.ExitCode()
	}
	var lines []string
	for _, l := range strings.Split(stdout.String(), "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) > 0 {
		o.items = strings.Join(lines, "\n") + "\n"
	}
	return o
}

// token gives <text> with the path of the tree, also in its real form,
// written @ROOT@: an item can name an absolute path of the values folder.
func (s *scratch) token(text string) string {
	if real, err := filepath.EvalSymlinks(s.root); err == nil {
		text = strings.ReplaceAll(text, real, "@ROOT@")
	}
	return strings.ReplaceAll(text, s.root, "@ROOT@")
}

// expected reads the expected code and item lines of the case.
func expected(t *testing.T, f fixture) (int, string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.dir, "code"))
	if err != nil {
		t.Fatal(err)
	}
	code, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatalf("code: %v", err)
	}
	items, err := os.ReadFile(filepath.Join(f.dir, "items.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return code, string(items)
}

// expectedTree gives the expected tree of the case: after/, else before/.
func expectedTree(t *testing.T, f fixture) map[string]node {
	t.Helper()
	after := filepath.Join(f.dir, "after")
	if _, err := os.Stat(after); err != nil {
		after = filepath.Join(f.dir, "before")
	}
	return readTree(t, after, true, "")
}

// TestCases runs each case of testdata/: S5, the run compares the whole
// tree with after/ (each file, each mode, no extra file), the item lines and
// the exit code, and a file with the content of before/ keeps its time; S4,
// a second run on the result changes no file and gives the same item lines
// and the same exit code.
func TestCases(t *testing.T) {
	for _, f := range fixtures(t) {
		t.Run(f.set+"/"+f.name, func(t *testing.T) {
			t.Parallel()
			wantCode, wantItems := expected(t, f)
			s := prepare(t, f)
			skip := ""
			if f.side == "repo" {
				skip = ".git"
			}
			before := readTree(t, s.root, false, skip)
			first := s.run(t)
			detail := "stderr:\n" + harness.Indent(first.stderr)
			harness.Check(t, "S5 exit code", first.code == wantCode, fmt.Sprintf("exit %d, want %d\n%s", first.code, wantCode, detail))
			if want, err := os.ReadFile(filepath.Join(f.dir, "error")); err == nil {
				text := strings.TrimSpace(string(want))
				harness.Check(t, "S5 error", strings.Contains(first.stderr, text), "stderr has no "+text+"\n"+detail)
			}
			first.items = s.token(first.items)
			harness.Check(t, "S5 item lines", first.items == wantItems, "got:\n"+first.items+"want:\n"+wantItems)
			got := readTree(t, s.root, false, skip)
			diff := diffTrees(expectedTree(t, f), got, false)
			harness.Check(t, "S5 tree", len(diff) == 0, strings.Join(diff, "\n"))
			var touched []string
			for rel, b := range before {
				if g, ok := got[rel]; ok && g.content == b.content && g.mode == b.mode && b.mode.IsRegular() && !g.mtime.Equal(b.mtime) {
					touched = append(touched, rel)
				}
			}
			harness.Check(t, "S5 no write of the same content", len(touched) == 0, strings.Join(touched, "\n"))
			second := s.run(t)
			harness.Check(t, "S4 same exit code", second.code == first.code, fmt.Sprintf("exit %d, then %d\nstderr:\n%s", first.code, second.code, harness.Indent(second.stderr)))
			second.items = s.token(second.items)
			harness.Check(t, "S4 same item lines", second.items == first.items, "first:\n"+first.items+"second:\n"+second.items)
			again := diffTrees(got, readTree(t, s.root, false, skip), true)
			harness.Check(t, "S4 no change", len(again) == 0, strings.Join(again, "\n"))
		})
	}
}

// TestNoBytecode: no run writes a __pycache__ folder into the migrations
// folders of the work tree.
func TestNoBytecode(t *testing.T) {
	harness.TrackInputs(t)
	var found []string
	for _, side := range []string{"repo", "macos"} {
		_ = filepath.WalkDir(filepath.Join(harness.Root, side), func(p string, e fs.DirEntry, err error) error {
			if err == nil && e.IsDir() && e.Name() == "__pycache__" && strings.Contains(filepath.ToSlash(p), "/migrations/") {
				found = append(found, p)
			}
			return nil
		})
	}
	harness.Check(t, "no __pycache__ in a migrations folder", len(found) == 0, strings.Join(found, "\n"))
}
