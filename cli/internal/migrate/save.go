package migrate

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// The Mac side runs the steps in place (D20). The saver keeps a copy of the
// values folder and of each path of a # PATHS line before the first step
// that names it, and a snapshot of all of them before each step, so a
// failure, a stop, a dry run or a decline can put them back.

// entry is the copy of one saved path.
type entry struct {
	path    string // The real path.
	existed bool
	copy    string // The folder of the copy: the path itself is <copy>/x.
	follow  bool   // The path is the values folder: a link to it stays.
}

type saver struct {
	dir   string
	n     int
	roots []entry // The saved paths, as the call of add makes them.
	orig  []entry // The copy of each path before the run.
}

// add saves the path <p>, when it is not saved yet. <follow> keeps a link
// at <p> and saves the folder it names.
func (sv *saver) add(p string, follow bool) error {
	for _, e := range sv.roots {
		if e.path == p {
			return nil
		}
	}
	e, err := sv.copyOf(entry{path: p, follow: follow})
	if err != nil {
		return err
	}
	sv.roots = append(sv.roots, entry{path: p, follow: follow})
	sv.orig = append(sv.orig, e)
	return nil
}

// copyOf copies the path of <e> as it is now.
func (sv *saver) copyOf(e entry) (entry, error) {
	sv.n++
	e.copy = filepath.Join(sv.dir, strconv.Itoa(sv.n))
	fi, err := os.Lstat(e.path)
	if err != nil {
		e.existed = false
		return e, nil
	}
	e.existed = true
	if e.follow && fi.Mode()&os.ModeSymlink != 0 {
		if fi, err = os.Stat(e.path); err != nil {
			return e, fail.Wrap(fail.Other, err, "cannot read %s", e.path)
		}
	}
	if err := copyTree(e.path, filepath.Join(e.copy, "x"), fi); err != nil {
		return e, err
	}
	return e, nil
}

// snapshot copies each saved path as it is now.
func (sv *saver) snapshot() ([]entry, error) {
	out := make([]entry, 0, len(sv.roots))
	for _, r := range sv.roots {
		e, err := sv.copyOf(r)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// restore puts each path of <set> back as its copy holds it, and deletes a
// path that did not exist. A link of a followed path stays, and its folder
// gets the files of the copy.
func (sv *saver) restore(set []entry) error {
	for _, e := range set {
		if err := restoreEntry(e); err != nil {
			return err
		}
	}
	return nil
}

// restoreEntry puts the path of <e> back. It never deletes the path first:
// it stages the copy in a folder beside the path, moves the path into that
// folder and the staged copy to the path, each with a rename, and only then
// deletes the folder. A failure before the swap leaves the path as it is,
// and the copy stays in the save.
func restoreEntry(e entry) error {
	target := e.path
	src := filepath.Join(e.copy, "x")
	fi, err := os.Lstat(e.path)
	exists := err == nil
	if exists && e.follow && fi.Mode()&os.ModeSymlink != 0 {
		// The link stays: its folder is the path that goes back.
		if target, err = filepath.EvalSymlinks(e.path); err != nil {
			return fail.Wrap(fail.Other, err, "cannot read the link %s; its save is in %s", e.path, src)
		}
	}
	if !exists && !e.existed {
		return nil
	}
	parent := filepath.Dir(target)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fail.Wrap(fail.Other, err, "cannot put back %s; its save is in %s", e.path, src)
	}
	stage, err := os.MkdirTemp(parent, "."+filepath.Base(target)+".bootstrap-")
	if err != nil {
		return fail.Wrap(fail.Other, err, "cannot put back %s; its save is in %s", e.path, src)
	}
	staged, old := filepath.Join(stage, "new"), filepath.Join(stage, "old")
	if e.existed {
		sfi, err := os.Lstat(src)
		if err == nil {
			err = copyTree(src, staged, sfi)
		}
		if err != nil {
			_ = os.RemoveAll(stage)
			return fail.Wrap(fail.Other, err, "cannot put back %s; its save is in %s", e.path, src)
		}
	}
	if exists {
		if err := os.Rename(target, old); err != nil {
			_ = os.RemoveAll(stage)
			return fail.Wrap(fail.Other, err, "cannot put back %s; its save is in %s", e.path, src)
		}
	}
	if e.existed {
		if err := os.Rename(staged, target); err != nil {
			if exists {
				_ = os.Rename(old, target)
			}
			return fail.Wrap(fail.Other, err, "cannot put back %s; its save is in %s", e.path, src)
		}
	}
	if err := os.RemoveAll(stage); err != nil {
		return fail.Wrap(fail.Other, err, "%s is back, but cannot remove %s", e.path, stage)
	}
	return nil
}

// copyTree copies <src> (a file, a link, or a folder with all its files)
// with the info <fi> to <dst>, with the modes.
func copyTree(src, dst string, fi os.FileInfo) error {
	if !fi.IsDir() {
		return copyEntry(src, dst, fi)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return fail.Wrap(fail.Other, err, "cannot create %s", dst)
	}
	ents, err := os.ReadDir(src)
	if err != nil {
		return fail.Wrap(fail.Other, err, "cannot read %s", src)
	}
	for _, x := range ents {
		xfi, err := os.Lstat(filepath.Join(src, x.Name()))
		if err != nil {
			return fail.Wrap(fail.Other, err, "cannot read %s", src)
		}
		if err := copyTree(filepath.Join(src, x.Name()), filepath.Join(dst, x.Name()), xfi); err != nil {
			return err
		}
	}
	return os.Chmod(dst, fi.Mode().Perm())
}

// diff gives the change list of each saved path against its copy before
// the run.
func (sv *saver) diff() ([]Change, error) {
	var out []Change
	for _, e := range sv.orig {
		was, err := entriesOf(filepath.Join(e.copy, "x"), false)
		if err != nil {
			return nil, err
		}
		now, err := entriesOf(e.path, e.follow)
		if err != nil {
			return nil, err
		}
		for p := range now {
			real := join(e.path, p)
			got, ok := readState(real)
			if !ok {
				continue
			}
			if was[p] {
				if ws, _ := readState(join(filepath.Join(e.copy, "x"), p)); ws.same(got) {
					continue
				}
			}
			out = append(out, got.change(real))
		}
		for p := range was {
			if _, has := now[p]; !has {
				out = append(out, Change{Path: join(e.path, p), Remove: true})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// entriesOf gives each file and link of the path <p>: "" for <p> itself
// when it is a file or a link. With <follow>, a link to a folder is the
// folder.
func entriesOf(p string, follow bool) (map[string]bool, error) {
	out := map[string]bool{}
	fi, err := os.Lstat(p)
	if err != nil {
		return out, nil
	}
	root := p
	switch {
	case fi.Mode()&os.ModeSymlink != 0:
		dir, err := filepath.EvalSymlinks(p)
		if !follow || err != nil {
			out[""] = true
			return out, nil
		}
		if dfi, err := os.Stat(dir); err != nil || !dfi.IsDir() {
			out[""] = true
			return out, nil
		}
		root = dir
	case !fi.IsDir():
		out[""] = true
		return out, nil
	}
	err = filepath.WalkDir(root, func(x string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rp, _ := filepath.Rel(root, x)
			out[rp] = true
		}
		return nil
	})
	if err != nil {
		return nil, fail.Wrap(fail.Other, err, "cannot read %s", p)
	}
	return out, nil
}

func join(base, p string) string {
	if p == "" {
		return base
	}
	return filepath.Join(base, p)
}
