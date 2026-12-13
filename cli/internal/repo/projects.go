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
// a link reads.
type linkResult struct {
	Result   string   `json:"result"`
	Evidence []string `json:"evidence"`
}

func (r linkResult) in() bool { return r.Result == "match" && projects.InFolder(r.Evidence) }

// projectLinks examines each name of the projects list of each tool, with
// the clone: its detect script still gives match in the folder of the
// project, or, for a tool with a workspace reader, the reader still gives
// the folder as a member of a workspace. A link that passes neither test is
// a warning. A reader that fails is an error (code 2). A root_only tool, and
// a project whose folder is not there, are skipped.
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
	type link struct{ tool, name, folder string }
	var links []link
	var jobs []scripts.Job
	queued := map[string]bool{}
	repo := s.repoInput()
	queue := func(tool, dir string) {
		if queued[tool+"\x00"+dir] {
			return
		}
		queued[tool+"\x00"+dir] = true
		vals, _ := s.vals.User.Get(tool).(*source.Obj)
		in := scripts.Input{Tool: tool, Values: vals, Repo: repo}
		jobs = append(jobs, scripts.Job{Tool: tool, Name: scripts.Detect, Input: in.JSON(), Dir: dir})
	}
	for _, t := range tools.Keys() {
		m := s.idx.Manifests[t]
		if m == nil || m.RootOnly || !r.Has(t, scripts.Detect) {
			continue
		}
		for _, n := range projects.Links(s.vals.Raw, t) {
			f, ok := folderOf[n]
			if !ok || !isDir(s.root+"/"+f) {
				continue
			}
			links = append(links, link{t, n, f})
			queue(t, f)
		}
	}
	if len(links) == 0 {
		return fail.OK
	}
	got := map[string]linkResult{}
	code := fail.OK
	for i, res := range r.Run(jobs) {
		dir := jobs[i].Dir
		var lr linkResult
		if res.Code != 0 || json.Unmarshal(res.Stdout, &lr) != nil {
			s.log(r.ShownPath(res.Tool, res.Name) + " in " + dir + " gave no result - run bootstrap detect to see its error")
			code = fail.Usage
			continue
		}
		got[res.Tool+"\x00"+dir] = lr
	}
	// The links that their detect script does not pass, of a tool with a
	// workspace reader, pass when that reader gives the folder as a member.
	var readTools []string
	for _, l := range links {
		if got[l.tool+"\x00"+l.folder].in() || slices.Contains(readTools, l.tool) {
			continue
		}
		if _, _, ok := s.idx.WorkspaceReader(l.tool); ok {
			readTools = append(readTools, l.tool)
		}
	}
	members := map[string][]string{}
	read := map[string]bool{} // The tools whose reader gave a result.
	if len(readTools) > 0 {
		ws, msgs := s.workspaces(readTools)
		for _, m := range msgs {
			s.log(m)
			code = fail.Usage
		}
		for t, w := range ws {
			members[t] = projects.MembersOf(w)
			read[t] = true
		}
	}
	for _, l := range links {
		if got[l.tool+"\x00"+l.folder].in() {
			continue
		}
		if slices.Contains(readTools, l.tool) && !read[l.tool] {
			continue // Its reader failed: the error says so.
		}
		ok := slices.Contains(members[l.tool], l.folder)
		if !ok {
			s.r.Warn("[tools." + l.tool + "].projects in " + s.showTools + " lists " + l.name + ", but the detect script of " + l.tool + " gives no match in " + l.folder + " - remove " + l.name + " from the list, or run bootstrap detect")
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
