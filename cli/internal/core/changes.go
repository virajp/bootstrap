package core

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"syscall"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/migrate"
)

// Change is one file that a plan writes before the sync: its new content
// (or a link), or its removal.
type Change struct {
	Path    string // Absolute.
	Content []byte
	// Mode is the mode of the file; 0 keeps the mode of a file that exists,
	// else 0o644.
	Mode   os.FileMode
	Link   string // The target of a link; "" for a file.
	Remove bool
	Note   string // What changes, for the change list.
}

// Paths gives the path of each change, sorted.
func Paths(changes []Change) []string {
	out := make([]string, 0, len(changes))
	for _, c := range changes {
		out = append(out, c.Path)
	}
	sort.Strings(out)
	return out
}

// saved is a path as it was before WriteChanges.
type saved struct {
	path    string
	exists  bool
	link    string
	content []byte
	mode    os.FileMode
}

func save(p string) (saved, error) {
	s := saved{path: p}
	fi, err := os.Lstat(p)
	// ENOTDIR: a parent is a file, which a change before this one removes,
	// for example a task file that moves into its new folder.
	if os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) {
		return s, nil
	}
	if err != nil {
		return s, problem(fail.Other, "cannot read "+p, "")
	}
	s.exists = true
	switch {
	case fi.Mode()&os.ModeSymlink != 0:
		if s.link, err = os.Readlink(p); err != nil {
			return s, problem(fail.Other, "cannot read "+p, "")
		}
	case fi.Mode().IsRegular():
		if s.content, err = os.ReadFile(p); err != nil {
			return s, problem(fail.Other, "cannot read "+p, "")
		}
		s.mode = fi.Mode().Perm()
	default:
		return s, problem(fail.Usage, p+" is not a file", "")
	}
	return s, nil
}

func (s saved) restore() error {
	if !s.exists {
		err := os.Remove(s.path)
		if errors.Is(err, syscall.ENOTDIR) {
			// The parent is a file, which stays: nothing was written here.
			return nil
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		// A folder that the write created, and that is now empty, goes.
		_ = os.Remove(filepath.Dir(s.path))
		return nil
	}
	// A path that no write changed is not a problem, also when its folder is
	// read-only.
	if now, err := save(s.path); err == nil && reflect.DeepEqual(now, s) {
		return nil
	}
	return migrate.Apply([]migrate.Change{{Path: s.path, Content: s.content, Mode: s.mode, Link: s.link}})
}

// WriteChanges writes <changes> in order: each file atomically with its mode,
// each link, and each removal, whose folder also goes when it is then empty.
// It gives the undo, which puts back each path of <changes> and of <keep>
// as it was before, also after a failed write.
func WriteChanges(changes []Change, keep ...string) (func() error, error) {
	var before []saved
	seen := map[string]bool{}
	paths := append([]string(nil), keep...)
	for _, c := range changes {
		paths = append(paths, c.Path)
	}
	for _, p := range paths {
		if seen[p] {
			continue
		}
		seen[p] = true
		s, err := save(p)
		if err != nil {
			return func() error { return nil }, err
		}
		before = append(before, s)
	}
	undo := func() error {
		var first error
		for i := len(before) - 1; i >= 0; i-- {
			if err := before[i].restore(); err != nil && first == nil {
				first = problem(fail.Other, "cannot put "+before[i].path+" back", "")
			}
		}
		return first
	}
	for _, c := range changes {
		if c.Remove {
			if err := os.Remove(c.Path); err != nil && !os.IsNotExist(err) {
				return undo, problem(fail.Other, "cannot remove "+c.Path, "")
			}
			_ = os.Remove(filepath.Dir(c.Path))
			continue
		}
		mode := c.Mode
		if mode == 0 {
			mode = 0o644
			if st, err := os.Stat(c.Path); err == nil {
				mode = st.Mode().Perm()
			}
		}
		if err := migrate.Apply([]migrate.Change{{Path: c.Path, Content: c.Content, Mode: mode, Link: c.Link}}); err != nil {
			return undo, err
		}
	}
	return undo, nil
}

// realPaths gives <err> with each path below the temporary copy <tmp> of
// the values named by its real path below <real> (D60). It keeps the exit
// code of each part.
func realPaths(err error, tmp, real string) error {
	if err == nil || tmp == "" {
		return err
	}
	froms := []string{tmp}
	if r, rerr := filepath.EvalSymlinks(tmp); rerr == nil && r != tmp {
		froms = append(froms, r)
	}
	fix := func(s string) string {
		for _, f := range froms {
			s = strings.ReplaceAll(s, f, real)
		}
		return s
	}
	var walk func(error) error
	walk = func(e error) error {
		switch x := e.(type) {
		case interface{ Unwrap() []error }:
			var parts []error
			for _, part := range x.Unwrap() {
				parts = append(parts, walk(part))
			}
			return errors.Join(parts...)
		case *Problem:
			return &Problem{Code: x.Code, Msg: fix(x.Msg), Fix: fix(x.Fix)}
		case *fail.Error:
			out := &fail.Error{Code: x.Code, Msg: fix(x.Msg)}
			if x.Err != nil {
				out.Err = walk(x.Err)
			}
			return out
		}
		if text := e.Error(); fix(text) != text {
			return &fail.Error{Code: fail.CodeOf(e), Msg: fix(text)}
		}
		return e
	}
	return walk(err)
}
