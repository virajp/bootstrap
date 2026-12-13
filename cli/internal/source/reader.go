package source

import "path/filepath"

// ReaderKey is the top-level key of a repo tool that names its workspace
// reader: the key of a [tasks] entry with library = true. detect and check
// run the source of that entry from the clone. Contract:
// docs/design/tools.md ("Workspace readers").
const ReaderKey = "workspace_reader"

// readerEntry gives the source of the [tasks] entry that workspace_reader of
// <raw> names, and a problem text when the key is set and names no [tasks]
// entry with library = true and a source string. It gives two empty strings
// when the key is not set.
func readerEntry(raw *Obj) (src, problem string) {
	v, has := raw.Lookup(ReaderKey)
	if !has {
		return "", ""
	}
	bad := ReaderKey + " must be the key of a [tasks.\"<path>\"] entry with library = true"
	key, isStr := v.(string)
	if !isStr || key == "" {
		return "", bad
	}
	tasks, _ := raw.Get("tasks").(*Obj)
	if tasks == nil {
		return "", bad
	}
	e, _ := tasks.Get(key).(*Obj)
	if e == nil {
		return "", bad
	}
	if lib, _ := e.Get("library").(bool); !lib {
		return "", bad
	}
	src, isStr = e.Get("source").(string)
	if !isStr || src == "" {
		return "", bad
	}
	return src, ""
}

// WorkspaceReader gives the absolute path of the workspace reader of the repo
// tool <tool> in the clone, and its path as a message names it. ok is false
// when the tool has no valid workspace_reader.
func (x *Index) WorkspaceReader(tool string) (path, shown string, ok bool) {
	m := x.Manifests[tool]
	if m == nil || x.Source.Side != Repo {
		return "", "", false
	}
	src, problem := readerEntry(m.Raw)
	if src == "" || problem != "" {
		return "", "", false
	}
	return filepath.Join(x.Source.ToolDir(tool), TasksDir, src), x.Source.ToolsShown() + "/" + tool + "/" + TasksDir + "/" + src, true
}

// Readers gives the tools of the index that have a workspace reader, in
// name order.
func (x *Index) Readers() []string {
	var out []string
	for _, tool := range x.Names {
		if _, _, ok := x.WorkspaceReader(tool); ok {
			out = append(out, tool)
		}
	}
	return out
}
