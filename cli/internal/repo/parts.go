package repo

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// Moving holds the absolute paths of the files that a migration removes,
// while `bootstrap migrate` plans the sync before it writes them: the dry
// run then does not stop on such a file at the place of a folder.
var Moving map[string]bool

// ValuesAs is the real values folder while `bootstrap migrate` (and each
// command that plans the sync before it writes the values) plans the sync
// with a temporary copy of the values: a message and a written file name
// the real folder, not the copy, so the plan has the bytes of the sync.
var ValuesAs string

// Unchecked is true while `bootstrap migrate` (and each command that plans
// the sync before it writes) plans the sync of a change list with a file
// outside the values folder: a check script reads the files on disk, not the
// files of the plan, so the dry run runs no check script. The sync of the
// apply runs them after the writes, and a failure there puts each written
// file back.
var Unchecked bool

// UnnamedWarning gives the warning of the file <shown> of a group folder
// whose name does not match the part rule of the catalog <idx> (D15).
func UnnamedWarning(idx *source.Index, shown string) string {
	re, tool := idx.PartRule()
	return shown + " has no name that matches " + re.String() + " (part_pattern of " + tool + "), so its dispatcher does not run it"
}

// UnnamedParts gives each executable file of a group folder of the
// repository <root> whose name does not match the part rule of the catalog
// <idx>, relative to <root> and sorted: its dispatcher does not run it. A
// helper file (a name that starts with _) is not a part. With a nil <idx>,
// or a catalog with no part rule or no tasks root, it gives none.
func UnnamedParts(root string, idx *source.Index) []string {
	if idx == nil {
		return nil
	}
	re, _ := idx.PartRule()
	if re == nil {
		return nil
	}
	tasks, declared := idx.TasksRoot()
	if !declared {
		return nil
	}
	root = strings.TrimSuffix(root, "/")
	var out []string
	for _, d := range idx.DispatchGroups() {
		dir := root + "/" + tasks + "/" + d
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		names := map[string]bool{}
		for _, e := range entries {
			names[e.Name()] = true
		}
		for _, e := range entries {
			info, err := os.Stat(filepath.Join(dir, e.Name()))
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			if strings.HasPrefix(e.Name(), "_") || re.MatchString(e.Name()) || re.MatchString(taskName(e.Name(), names)) || info.Mode().Perm()&0o111 == 0 {
				continue
			}
			out = append(out, tasks+"/"+d+"/"+e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// taskName gives the task name of the file <name> of a folder with the
// file names <names>, as mise and own_tasks give it: without `.py` when no
// file of that name without the extension exists, else the file name.
func taskName(name string, names map[string]bool) string {
	if base, ok := strings.CutSuffix(name, ".py"); ok && !names[base] {
		return base
	}
	return name
}
