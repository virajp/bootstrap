package core

import (
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/scripts"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// The project pass of detect on the repo side. Contract:
// docs/design/cli.md ("detect").
//
// The detect scripts ran one time, in the root, and each one reported the
// folders that are projects of its tool. The project folders are the
// reported folders of the selected and the offered tools, and the members of
// the workspaces that the workspace reader of each tool gives (a member
// inside a listed project, or inside an earlier member, is not a new
// project). A folder that repo.toml lists is never proposed again, and a
// member of a workspace whose root is listed or proposed is not a project of
// its own. The engine walks no folder.

// counts tells if the result of <tool> counts for the projects and the
// links: the tool is selected, or detect offers it.
func (d *Detection) counts(tool string) bool {
	return d.Selected(tool) || slices.Contains(d.Offers, tool)
}

// detectProjects runs the project pass: it runs the workspace readers and
// sets Projects.
func (d *Detection) detectProjects() error {
	st := d.State
	listed := projects.Listed(st.Raw)
	listedAt := map[string]bool{}
	used := map[string]bool{}
	var found []string // The folders of the projects, for the nesting rule of the members.
	for _, p := range listed {
		listedAt[p.Folder] = true
		used[p.Name] = true
		found = append(found, p.Folder)
	}
	inside := func(f string) bool {
		for _, p := range found {
			if projects.Inside(f, p) {
				return true
			}
		}
		return false
	}
	fresh := map[string]bool{}

	// 1. The folders that the detect scripts of the selected and the
	// offered tools report.
	for _, t := range d.Tools {
		if !d.counts(t) {
			continue
		}
		for _, f := range d.Found[t].Projects {
			if !listedAt[f] {
				fresh[f] = true
			}
		}
	}

	// 2. The members of the workspaces that the readers of the tools give.
	ws, err := d.workspaces()
	if err != nil {
		return err
	}
	d.ws = ws
	var all []projects.Workspace
	for _, t := range d.Sel.Idx.Readers() {
		all = append(all, ws[t]...)
	}
	for _, f := range projects.MembersOf(all) {
		if inside(f) {
			continue
		}
		found = append(found, f)
		if !listedAt[f] {
			fresh[f] = true
		}
	}

	// 3. A member of a workspace whose root is listed or proposed is not a
	// project of its own.
	drop := map[string]bool{}
	for _, w := range all {
		if listedAt[w.Root] || fresh[w.Root] {
			for _, m := range w.Members {
				drop[m] = true
			}
		}
	}
	var others []string
	for f := range fresh {
		if !drop[f] && f != projects.Root {
			others = append(others, f)
		}
	}
	sort.Strings(others)

	// 4. The names: the basename, else the path with each / as -.
	count := map[string]int{}
	for _, f := range others {
		count[projects.Normalize(filepath.Base(f))]++
	}
	for _, f := range others {
		n := projects.Normalize(filepath.Base(f))
		if n == "" || count[n] > 1 || used[n] {
			n = projects.Normalize(strings.ReplaceAll(f, "/", "-"))
		}
		if n == "" || used[n] {
			d.Warnings = append(d.Warnings, "the folder "+f+" is not proposed as a project: it has no name of its own - add [projects.<name>] with folder = \""+f+"\" to repo.toml")
			continue
		}
		used[n] = true
		d.Projects = append(d.Projects, projects.Project{Name: n, Folder: f})
	}

	// 5. The root, beside the other projects: repo_name, else the basename
	// of the root; root when that name is in use.
	if fresh[projects.Root] && !drop[projects.Root] {
		name, _ := st.Raw.Get("repo_name").(string)
		if name == "" {
			name = filepath.Base(st.Root)
		}
		n := projects.Normalize(name)
		switch {
		case n == "":
			d.Warnings = append(d.Warnings, "the root is not proposed as a project: its name "+name+" has no letter or digit - add [projects.<name>] with folder = \".\" to repo.toml")
		case used[n] && used[projects.RootName]:
			d.Warnings = append(d.Warnings, "the root is not proposed as a project: the names "+n+" and "+projects.RootName+" are the names of other projects - run bootstrap config set repo.projects.<name>.folder . with a free name")
		default:
			if used[n] {
				n = projects.RootName
			}
			d.Projects = append([]projects.Project{{Name: n, Folder: projects.Root}}, d.Projects...)
		}
	}
	return nil
}

// workspaces runs the workspace reader of each tool of the clone that has
// one, selected or not, in the root, with the candidate folders of the run.
// A reader that fails, or that prints no valid result, is a problem with
// code 2.
func (d *Detection) workspaces() (map[string][]projects.Workspace, error) {
	idx := d.Sel.Idx
	repo := d.repoInput()
	var jobs []projects.Reader
	for _, t := range idx.Readers() {
		path, shown, _ := idx.WorkspaceReader(t)
		vals := source.NewObj()
		if v, ok := d.Sel.User.Get(t).(*source.Obj); ok {
			vals = v
		}
		in := scripts.Input{Tool: t, Values: vals, Repo: repo, Folders: d.folders}
		jobs = append(jobs, projects.Reader{Tool: t, Path: path, Shown: shown, Input: in.JSON()})
	}
	run, _ := idx.RunnerExec()
	env, _ := idx.MainEnv()
	ws, msgs := projects.RunReaders(d.Root, run, env, jobs)
	var errs []error
	for _, m := range msgs {
		errs = append(errs, problem(fail.Usage, m, ""))
	}
	return ws, join(errs)
}

// allProjects gives the projects that repo.toml lists, then the proposed
// ones.
func (d *Detection) allProjects() []projects.Project {
	return append(projects.Listed(d.Raw), d.Projects...)
}

// links sets Links: for each selected or offered tool that is not
// root_only, the projects that it serves and that its projects list does
// not name yet.
//
//   - A project whose folder the detect script of the tool reports links to
//     the tool.
//   - A tool with a workspace reader links to the projects that are members
//     of the workspaces of its reader.
//   - A project that is the root of a workspace of a reader, with a member
//     that the detect script of the tool reports, links to the tool.
func (d *Detection) links() {
	st := d.State
	all := d.allProjects()
	for _, t := range d.Tools {
		if !d.counts(t) {
			continue
		}
		m := st.Manifest(t)
		if m == nil || m.RootOnly {
			continue
		}
		reported := d.Found[t].Projects
		members := projects.MembersOf(d.ws[t])
		var names []string
		for _, p := range all {
			if slices.Contains(reported, p.Folder) || slices.Contains(members, p.Folder) || d.rootOf(p.Folder, reported) {
				if !slices.Contains(names, p.Name) {
					names = append(names, p.Name)
				}
			}
		}
		have := projects.Links(st.Raw, t)
		var adds []string
		for _, n := range names {
			if !slices.Contains(have, n) {
				adds = append(adds, n)
			}
		}
		if len(adds) > 0 {
			d.Links = append(d.Links, Link{Tool: t, Projects: adds})
		}
	}
}

// rootOf tells if the folder <f> is the root of a workspace of a reader of
// this run with a member in <reported>.
func (d *Detection) rootOf(f string, reported []string) bool {
	for _, list := range d.ws {
		for _, w := range list {
			if w.Root != f {
				continue
			}
			for _, m := range w.Members {
				if slices.Contains(reported, m) {
					return true
				}
			}
		}
	}
	return false
}
