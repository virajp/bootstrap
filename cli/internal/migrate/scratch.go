package migrate

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// git runs git in the folder <dir> and gives its stdout.
func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fail.New(fail.Other, "git %s in %s failed: %s", strings.Join(args, " "), dir, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// copyRepo copies the tracked and the untracked, not ignored files of the
// repository into the scratch tree, with their modes; a link stays a link.
// A gitlink (a member) and a tracked file that the work tree deleted are not
// copied. A .git file names the real git folder.
func (r *runner) copyRepo() error {
	dir, err := git(r.o.Root, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return err
	}
	r.gitDir = strings.TrimSpace(string(dir))
	list, err := git(r.o.Root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return err
	}
	r.copied = map[string]bool{}
	if err := os.MkdirAll(r.cwd, 0o755); err != nil {
		return fail.Wrap(fail.Other, err, "cannot create the scratch copy")
	}
	for _, p := range strings.Split(string(list), "\x00") {
		if p == "" || strings.HasSuffix(p, "/") || r.copied[p] {
			continue
		}
		if err := r.copyFile(p); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(r.cwd, ".git"), []byte("gitdir: "+r.gitDir+"\n"), 0o644)
}

// copyFile copies the file or the link <p> of the real root into the
// scratch tree. A missing path and a folder are skipped.
func (r *runner) copyFile(p string) error {
	src := filepath.Join(r.o.Root, filepath.FromSlash(p))
	fi, err := os.Lstat(src)
	if err != nil || fi.IsDir() {
		return nil
	}
	if err := copyEntry(src, filepath.Join(r.cwd, filepath.FromSlash(p)), fi); err != nil {
		return err
	}
	r.copied[filepath.ToSlash(p)] = true
	return nil
}

// copyPath copies the path <p> of a # PATHS line (a file, a link, or a
// folder with all its files) into the scratch tree when it exists in the
// real root and is not there yet.
func (r *runner) copyPath(p string) error {
	src := filepath.Join(r.o.Root, p)
	fi, err := os.Lstat(src)
	if err != nil {
		return nil
	}
	if !fi.IsDir() {
		if r.copied[filepath.ToSlash(p)] {
			return nil
		}
		return r.copyFile(p)
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rp, _ := filepath.Rel(r.o.Root, path)
		if r.copied[filepath.ToSlash(rp)] {
			return nil
		}
		return r.copyFile(rp)
	})
}

// copyEntry copies the file or the link <src>, with the info <fi>, to
// <dst>, with its mode.
func copyEntry(src, dst string, fi os.FileInfo) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fail.Wrap(fail.Other, err, "cannot create %s", filepath.Dir(dst))
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		to, err := os.Readlink(src)
		if err != nil {
			return fail.Wrap(fail.Other, err, "cannot read the link %s", src)
		}
		return os.Symlink(to, dst)
	}
	if !fi.Mode().IsRegular() {
		return nil
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return fail.Wrap(fail.Other, err, "cannot read %s", src)
	}
	if err := os.WriteFile(dst, b, fi.Mode().Perm()); err != nil {
		return fail.Wrap(fail.Other, err, "cannot write %s", dst)
	}
	return os.Chmod(dst, fi.Mode().Perm())
}

// state is a file or a link as a change list compares it.
type state struct {
	link    string
	mode    os.FileMode
	content []byte
	isLink  bool
}

func readState(p string) (state, bool) {
	fi, err := os.Lstat(p)
	if err != nil || fi.IsDir() {
		return state{}, false
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		to, err := os.Readlink(p)
		if err != nil {
			return state{}, false
		}
		return state{link: to, isLink: true}, true
	}
	if !fi.Mode().IsRegular() {
		return state{}, false
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return state{}, false
	}
	return state{mode: fi.Mode().Perm(), content: b}, true
}

func (a state) same(b state) bool {
	return a.isLink == b.isLink && a.link == b.link && a.mode == b.mode && bytes.Equal(a.content, b.content)
}

func (s state) change(path string) Change {
	return Change{Path: path, Mode: s.mode, Content: s.content, Link: s.link}
}

// files gives each file and link below <dir>, relative to it, in slash
// form. A link to a folder is a link, not a folder. A missing <dir> has
// none.
func files(dir string) (map[string]bool, error) {
	out := map[string]bool{}
	if _, err := os.Stat(dir); err != nil {
		return out, nil
	}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rp, _ := filepath.Rel(dir, p)
			out[filepath.ToSlash(rp)] = true
		}
		return nil
	})
	if err != nil {
		return nil, fail.Wrap(fail.Other, err, "cannot read %s", dir)
	}
	return out, nil
}

// diffRepo gives the change list of the scratch tree against the real
// root: each file that differs, each new file, and each copied file that a
// step deleted.
func (r *runner) diffRepo() ([]Change, error) {
	now, err := files(r.cwd)
	if err != nil {
		return nil, err
	}
	delete(now, ".git")
	var out []Change
	for p := range now {
		real := filepath.Join(r.o.Root, filepath.FromSlash(p))
		got, ok := readState(filepath.Join(r.cwd, filepath.FromSlash(p)))
		if !ok {
			continue
		}
		if was, has := readState(real); has && was.same(got) {
			continue
		}
		out = append(out, got.change(real))
	}
	for p := range r.copied {
		if !now[p] {
			out = append(out, Change{Path: filepath.Join(r.o.Root, filepath.FromSlash(p)), Remove: true})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// Apply writes the change list <changes> into the real tree: each file
// atomically (a temp file in its folder, then a rename) with its mode, each
// link, and each delete; a folder is made as necessary.
func Apply(changes []Change) error {
	for _, c := range changes {
		if c.Remove {
			if err := os.Remove(c.Path); err != nil && !os.IsNotExist(err) {
				return fail.Wrap(fail.Other, err, "cannot remove %s", c.Path)
			}
			continue
		}
		if err := writeAtomic(c); err != nil {
			return err
		}
	}
	return nil
}

func writeAtomic(c Change) error {
	dir := filepath.Dir(c.Path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fail.Wrap(fail.Other, err, "cannot create %s", dir)
	}
	f, err := os.CreateTemp(dir, ".bootstrap-*")
	if err != nil {
		return fail.Wrap(fail.Other, err, "cannot write %s", c.Path)
	}
	tmp := f.Name()
	if c.Link != "" {
		_ = f.Close()
		_ = os.Remove(tmp)
		if err := os.Symlink(c.Link, tmp); err != nil {
			return fail.Wrap(fail.Other, err, "cannot write the link %s", c.Path)
		}
	} else {
		_, werr := f.Write(c.Content)
		cerr := f.Close()
		if werr == nil {
			werr = cerr
		}
		if werr == nil {
			werr = os.Chmod(tmp, c.Mode)
		}
		if werr != nil {
			_ = os.Remove(tmp)
			return fail.Wrap(fail.Other, werr, "cannot write %s", c.Path)
		}
	}
	if err := os.Rename(tmp, c.Path); err != nil {
		_ = os.Remove(tmp)
		return fail.Wrap(fail.Other, err, "cannot write %s", c.Path)
	}
	return nil
}
