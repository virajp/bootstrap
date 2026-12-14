package repo

import (
	"encoding/json"
	"os"
	"slices"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/scripts"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// The checks of the projects of `bootstrap check`. Contract:
// docs/design/cli.md ("check").

// projectFolders examines the folder of each [projects.<name>] table of
// repo.toml: a folder that does not exist is a problem with code 2.
func (s *state) projectFolders() fail.Code {
	if s.vals == nil {
		return fail.OK
	}
	code := fail.OK
	for _, p := range projects.Listed(s.vals.Raw) {
		if !isDir(s.root + "/" + p.Folder) {
			s.log("[projects." + p.Name + "].folder = " + p.Folder + " in " + s.showRepo + " is not a folder of the repo - create it, or remove [projects." + p.Name + "] and its name from the projects of each tool")
			code = fail.Usage
		}
	}
	return code
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// linkResult is the part of the result of a detect script that the check of
// the projects reads.
type linkResult struct {
	Result   string   `json:"result"`
	Projects []string `json:"projects"`
}

// projectLinks runs the detect script of each selected tool that is not
// root_only and that has a detect script and a projects list, one time, in
// the root, with the candidate folders of the repo and the declared folders
// of the tool. It gives two warnings:
//
//   - the link warning: a project of the list whose folder the script does
//     not report, that is not a member of a workspace of the reader of the
//     tool, and that is not the root of a workspace of a reader with a
//     member that the script reports;
//   - the uncovered warning: a folder that the script reports and that no
//     run folder of the tool covers: a declared folder of the tool, or a
//     workspace of a reader with that member whose root is a declared folder
//     of the tool.
//
// A script that fails or that prints no valid result, and a reader that
// fails, are an error (code 2). A project whose folder is not there gets no
// link warning.
func (s *state) projectLinks() fail.Code {
	if s.idx == nil || s.vals == nil {
		return fail.OK
	}
	folderOf := map[string]string{}
	for _, p := range projects.Listed(s.vals.Raw) {
		folderOf[p.Name] = p.Folder
	}
	tools, ok := s.vals.Raw.Get("tools").(*source.Obj)
	if !ok {
		return fail.OK
	}
	r := s.runner()
	var run []string // The tools whose script runs.
	for _, t := range tools.Keys() {
		m := s.idx.Manifests[t]
		if m == nil || m.RootOnly || !r.Has(t, scripts.Detect) || len(projects.Links(s.vals.Raw, t)) == 0 {
			continue
		}
		run = append(run, t)
	}
	if len(run) == 0 {
		return fail.OK
	}
	dirs, err := projects.Folders(s.root)
	if err != nil {
		dirs = map[string]bool{}
	}
	folders := projects.Candidates(dirs)
	known := map[string]bool{}
	for _, f := range folders {
		known[f] = true
	}
	repo := s.repoInput()
	var jobs []scripts.Job
	for _, t := range run {
		vals, _ := s.vals.User.Get(t).(*source.Obj)
		in := scripts.Input{Tool: t, Values: vals, Repo: repo, Folders: folders, Declared: projects.Declared(s.vals.Raw, t)}
		jobs = append(jobs, scripts.Job{Tool: t, Name: scripts.Detect, Input: in.JSON()})
	}
	got := map[string]linkResult{}
	code := fail.OK
	for _, res := range r.Run(jobs) {
		var lr linkResult
		if res.Code != 0 || json.Unmarshal(res.Stdout, &lr) != nil {
			s.log(r.ShownPath(res.Tool, res.Name) + " gave no result - run bootstrap detect to see its error")
			code = fail.Usage
			continue
		}
		// run holds no root_only tool.
		if why := projects.Refused(lr.Result, lr.Projects, false, known); why != "" {
			s.log(r.ShownPath(res.Tool, res.Name) + " " + why)
			code = fail.Usage
			continue
		}
		got[res.Tool] = lr
	}

	// The links and the reported folders that the scripts alone do not pass
	// need the workspace readers.
	type link struct{ tool, name, folder string }
	var links []link
	need := false
	for _, t := range run {
		lr, ok := got[t]
		if !ok {
			continue
		}
		decl := projects.Declared(s.vals.Raw, t)
		for _, n := range projects.Links(s.vals.Raw, t) {
			f, ok := folderOf[n]
			if !ok || !isDir(s.root+"/"+f) {
				continue
			}
			links = append(links, link{t, n, f})
			if !slices.Contains(lr.Projects, f) {
				need = true
			}
		}
		for _, f := range lr.Projects {
			if !slices.Contains(decl, f) {
				need = true
			}
		}
	}
	ws := map[string][]projects.Workspace{}
	if need {
		var readers []string
		for _, t := range tools.Keys() {
			if _, _, ok := s.idx.WorkspaceReader(t); ok {
				readers = append(readers, t)
			}
		}
		if len(readers) > 0 {
			var msgs []string
			ws, msgs = s.workspaces(readers)
			if len(msgs) > 0 {
				for _, m := range msgs {
					s.log(m)
				}
				return fail.Usage // A reader failed: the error says so.
			}
		}
	}
	var all []projects.Workspace
	for _, t := range tools.Keys() {
		all = append(all, ws[t]...)
	}
	// rootOf tells if <f> is the root of a workspace with a member in
	// <reported>.
	rootOf := func(f string, reported []string) bool {
		for _, w := range all {
			if w.Root == f && slices.ContainsFunc(w.Members, func(m string) bool { return slices.Contains(reported, m) }) {
				return true
			}
		}
		return false
	}
	for _, l := range links {
		reported := got[l.tool].Projects
		if slices.Contains(reported, l.folder) || slices.Contains(projects.MembersOf(ws[l.tool]), l.folder) || rootOf(l.folder, reported) {
			continue
		}
		s.r.Warn("[tools." + l.tool + "].projects in " + s.showTools + " lists " + l.name + ", but the detect script of " + l.tool + " gives no match in " + l.folder + " - remove " + l.name + " from the list, or run bootstrap detect")
	}
	for _, t := range run {
		lr, ok := got[t]
		if !ok {
			continue
		}
		decl := projects.Declared(s.vals.Raw, t)
		for _, f := range lr.Projects {
			covered := slices.Contains(decl, f)
			for _, w := range all {
				if !covered && slices.Contains(decl, w.Root) && slices.Contains(w.Members, f) {
					covered = true
				}
			}
			if covered {
				continue
			}
			shown := f
			if f == projects.Root {
				shown = "the root"
			}
			s.r.Warn("the detect script of " + t + " reports the project folder " + shown + ", but no project of [tools." + t + "].projects in " + s.showTools + " covers it - run bootstrap detect --add")
		}
	}
	return code
}

// workspaces runs the workspace reader of each tool of <tools> in the root,
// with the candidate folders of the repo. It gives the workspaces of each
// tool, and a message for each reader that fails or prints no valid result.
func (s *state) workspaces(tools []string) (map[string][]projects.Workspace, []string) {
	dirs, err := projects.Folders(s.root)
	if err != nil {
		dirs = map[string]bool{}
	}
	folders := projects.Candidates(dirs)
	repo := s.repoInput()
	var jobs []projects.Reader
	for _, t := range tools {
		path, shown, _ := s.idx.WorkspaceReader(t)
		vals, ok := s.vals.User.Get(t).(*source.Obj)
		if !ok {
			vals = source.NewObj()
		}
		in := scripts.Input{Tool: t, Values: vals, Repo: repo, Folders: folders}
		jobs = append(jobs, projects.Reader{Tool: t, Path: path, Shown: shown, Input: in.JSON()})
	}
	run, _ := s.idx.RunnerExec()
	env, _ := s.idx.MainEnv()
	return projects.RunReaders(s.root, run, env, jobs)
}
