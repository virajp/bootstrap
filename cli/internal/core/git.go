package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// GitEnv is the environment of a git call: without the variables of a git
// hook, and with no prompt for a network call.
func GitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if k == "GIT_DIR" || k == "GIT_WORK_TREE" || k == "GIT_INDEX_FILE" {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "GIT_TERMINAL_PROMPT=0", "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
}

// Git runs git with <args> and gives its stdout without the last newline.
func Git(args ...string) (string, bool) {
	cmd := exec.Command("git", args...)
	cmd.Env = GitEnv()
	out, err := cmd.Output()
	return strings.TrimRight(string(out), "\n"), err == nil
}

// Toplevel gives the root of the git work tree of the folder <dir>.
func Toplevel(dir string) (string, bool) {
	top, ok := Git("-C", dir, "rev-parse", "--show-toplevel")
	return top, ok && top != ""
}

// InSubmodule tells if the repository <root> is a git submodule.
func InSubmodule(root string) bool {
	sub, _ := Git("-C", root, "rev-parse", "--show-superproject-working-tree")
	return sub != ""
}

// Exists tells if the path <p> exists.
func Exists(p string) bool { _, err := os.Stat(p); return err == nil }

// realDir gives the real path of the nearest folder of <p> that exists, and
// the rest of <p> below it.
func realDir(p string) (string, string) {
	dir, rest := filepath.Dir(p), filepath.Base(p)
	for !Exists(dir) && dir != "/" && dir != "." {
		rest = filepath.Join(filepath.Base(dir), rest)
		dir = filepath.Dir(dir)
	}
	if r, err := filepath.EvalSymlinks(dir); err == nil {
		dir = r
	}
	return dir, rest
}

// DirtyTargets is the check of the clean-target rule: it gives each path of
// <paths> that is inside a git work tree and has changes that are not
// committed there: modified, staged or untracked. A path of <skip> is not
// examined.
func DirtyTargets(paths []string, skip map[string]bool) []string {
	tops := map[string]string{}            // A real folder to its work tree.
	status := map[string]map[string]bool{} // A work tree to its dirty paths.
	seen := map[string]bool{}
	var out []string
	for _, p := range paths {
		if skip[p] || seen[p] {
			continue
		}
		seen[p] = true
		dir, rest := realDir(p)
		top, ok := tops[dir]
		if !ok {
			top, _ = Toplevel(dir)
			if r, err := filepath.EvalSymlinks(top); err == nil {
				top = r
			}
			tops[dir] = top
		}
		if top == "" {
			continue
		}
		set, ok := status[top]
		if !ok {
			set = statusSet(top)
			status[top] = set
		}
		rel, err := filepath.Rel(top, filepath.Join(dir, rest))
		if err == nil && set[rel] {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// DirtyBesides tells if the work tree of <root> has a change that is not
// committed in a path that is not in <skip>.
func DirtyBesides(root string, skip map[string]bool) bool {
	top, ok := Toplevel(root)
	if !ok {
		return false
	}
	if r, err := filepath.EvalSymlinks(top); err == nil {
		top = r
	}
	for p := range statusSet(top) {
		if !skip[top+"/"+p] {
			return true
		}
	}
	return false
}

// ValuesSkip gives the values file and its real path: sync writes only
// bootstrap_commit and the tables of the required tools there, so the
// clean-target rule skips it. For a values folder, it gives its repo.toml and
// tools.toml.
func ValuesSkip(vals string) map[string]bool {
	files := []string{vals}
	if st, err := os.Stat(vals); err == nil && st.IsDir() {
		files = []string{values.RepoFile(vals), values.ToolsFile(vals)}
	}
	skip := map[string]bool{}
	for _, f := range files {
		skip[f] = true
		if r, err := filepath.EvalSymlinks(f); err == nil {
			skip[r] = true
		}
	}
	return skip
}

// KeepOnlySkip gives each values file of <files>, and its real path, whose
// only change that is not committed (staged or not) is in the list keep of
// [migrations] (D69), and whose lines outside that table are the lines of
// HEAD: the answer of a decision item that the prompt of
// migrate has the AI write. migrate takes it into its result, so its
// clean-target rule skips such a file. A file that HEAD does not have, that
// does not parse, or that has another change is not skipped.
func KeepOnlySkip(files ...string) map[string]bool {
	skip := map[string]bool{}
	for _, f := range files {
		if keepOnly(f) {
			skip[f] = true
			if r, err := filepath.EvalSymlinks(f); err == nil {
				skip[r] = true
			}
		}
	}
	return skip
}

// keepOnly tells if the values file <f> differs from its HEAD version only
// in [migrations] keep.
func keepOnly(f string) bool {
	dir, rest := realDir(f)
	top, ok := Toplevel(dir)
	if !ok {
		return false
	}
	if r, err := filepath.EvalSymlinks(top); err == nil {
		top = r
	}
	rel, err := filepath.Rel(top, filepath.Join(dir, rest))
	if err != nil || !filepath.IsLocal(rel) {
		return false
	}
	head, ok := Git("-C", top, "show", "HEAD:"+filepath.ToSlash(rel))
	if !ok {
		return false
	}
	work, err := os.ReadFile(f)
	if err != nil {
		return false
	}
	a, okA := withoutKeep([]byte(head))
	b, okB := withoutKeep(work)
	return okA && okB && reflect.DeepEqual(a, b) &&
		slices.Equal(outsideMigrations(head), outsideMigrations(string(work)))
}

// outsideMigrations gives the lines of the TOML <text> that are not blank
// and not in the table [migrations], so a change of a comment outside it
// counts as a change.
func outsideMigrations(text string) []string {
	var out []string
	in := false
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			in = t == "[migrations]" || strings.HasPrefix(t, "[migrations]#") || strings.HasPrefix(t, "[migrations] ")
		}
		if t != "" && !in {
			out = append(out, l)
		}
	}
	return out
}

// withoutKeep parses the TOML <text> without the key keep of [migrations],
// and without that table when nothing else is in it.
func withoutKeep(text []byte) (map[string]any, bool) {
	m := map[string]any{}
	if err := toml.Unmarshal(text, &m); err != nil {
		return nil, false
	}
	if mt, ok := m["migrations"].(map[string]any); ok {
		delete(mt, "keep")
		if len(mt) == 0 {
			delete(m, "migrations")
		}
	}
	return m, true
}

// CoreBranches gives the core branches of a new repo.toml of the repository
// <root>: each branch of <candidates> (core_branch_candidates of the
// catalog), in that order, that exists locally or on origin; with none, the
// current branch, born or unborn. A HEAD that is not on a branch gives a
// problem with code 2.
func CoreBranches(root string, candidates []string) ([]string, error) {
	var out []string
	for _, b := range candidates {
		if BranchExists(root, b) {
			out = append(out, b)
		}
	}
	if len(out) > 0 {
		return out, nil
	}
	if b, ok := Git("-C", root, "symbolic-ref", "--quiet", "--short", "HEAD"); ok && b != "" {
		return []string{b}, nil
	}
	const fix = "check out a branch, then run bootstrap migrate again"
	if len(candidates) > 0 {
		return nil, problem(fail.Usage, root+" has no branch of core_branch_candidates, and HEAD is not on a branch", fix)
	}
	return nil, problem(fail.Usage, root+": HEAD is not on a branch", fix)
}

// Gitmodules gives the paths of the git submodules in the .gitmodules file
// of the repository <root>, or none when it has no such file.
func Gitmodules(root string) map[string]bool {
	out := map[string]bool{}
	text, ok := Git("-C", root, "config", "--file", ".gitmodules", "--get-regexp", `^submodule\..*\.path$`)
	if !ok {
		return out
	}
	for _, l := range strings.Split(text, "\n") {
		if _, path, ok := strings.Cut(l, " "); ok && path != "" {
			out[strings.TrimSuffix(path, "/")] = true
		}
	}
	return out
}

// BranchExists tells if the branch <b> of the repository <root> exists,
// locally or on origin.
func BranchExists(root, b string) bool {
	for _, ref := range []string{"refs/heads/" + b, "refs/remotes/origin/" + b} {
		if _, ok := Git("-C", root, "rev-parse", "--verify", "--quiet", ref); ok {
			return true
		}
	}
	return false
}

// DirtyRepo gives each path of the work tree of <root> that has changes that
// are not committed, without the changes of its submodules and the paths of
// <skip>. A folder that is not in a work tree gives nothing.
func DirtyRepo(root string, skip map[string]bool) []string {
	top, ok := Toplevel(root)
	if !ok {
		return nil
	}
	if r, err := filepath.EvalSymlinks(top); err == nil {
		top = r
	}
	var out []string
	for p := range statusSet(top, "--ignore-submodules=all") {
		if abs := filepath.Join(top, p); !skip[abs] {
			out = append(out, abs)
		}
	}
	sort.Strings(out)
	return out
}

// statusSet gives the paths with changes that are not committed in the work
// tree <top>, relative to it. <extra> are more flags of git status.
func statusSet(top string, extra ...string) map[string]bool {
	set := map[string]bool{}
	out, ok := Git(append([]string{"-C", top, "status", "--porcelain=v1", "-z", "--untracked-files=all"}, extra...)...)
	if !ok {
		return set
	}
	entries := strings.Split(out, "\x00")
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		if len(e) < 4 {
			continue
		}
		set[e[3:]] = true
		// A rename or a copy: the next entry is the old path.
		if e[0] == 'R' || e[0] == 'C' {
			i++
			if i < len(entries) {
				set[entries[i]] = true
			}
		}
	}
	return set
}
