package source

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// The task keys of a tools.toml: ports, tasks_root, part_pattern,
// core_branch_candidates and [hints] at the top level, and dispatches on a
// [tasks] entry. Contract: docs/design/tools.md.

// portRe is a task port: segments joined by ':', each a name or a <name>
// part that core.PortMatch matches with one segment of a task.
var portRe = regexp.MustCompile(`^(?:[a-z0-9][a-z0-9-]*|<[a-z][a-z-]*>)(?::(?:[a-z0-9][a-z0-9-]*|<[a-z][a-z-]*>))*$`)

// groupRe is a group of dispatches: a folder relative to the task root.
var groupRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*(?:/[a-z0-9][a-z0-9-]*)*$`)

// HintKeys are the keys of [hints].
var HintKeys = []string{"next"}

// Dispatcher is one task entry that names a group in its dispatches.
type Dispatcher struct {
	Tool   string
	Target string // The path of the task in the target.
}

// tasksRootOK tells if <p> is a value of tasks_root: a clean relative path,
// with no . or .. part.
func tasksRootOK(p string) bool {
	return !badRelPath(p) && p != "." && path.Clean(p) == p
}

// taskKeys reads the top-level task keys of the manifest into its fields,
// and gives the text of each problem. Only a valid value is kept. ports,
// part_pattern and core_branch_candidates are read on the repo side only:
// macosRules refuses them on the Mac side.
func (m *Manifest) taskKeys(side Side) []string {
	t := m.Raw
	var bad []string
	add := func(format string, args ...any) { bad = append(bad, fmt.Sprintf(format, args...)) }
	if side == Repo {
		if v, has := t.Lookup("ports"); has {
			items, good := checkedList(v)
			if !good {
				add("ports must be a non-empty list of task ports - omit the key for none")
			} else {
				seen, ok := map[string]bool{}, true
				for _, p := range items {
					switch {
					case !portRe.MatchString(p):
						add("ports: '%s' is not a task port - a port is segments joined by :, each [a-z0-9][a-z0-9-]* or <[a-z][a-z-]*>", p)
						ok = false
					case seen[p]:
						add("ports has '%s' twice", p)
						ok = false
					}
					seen[p] = true
				}
				if ok {
					m.Ports = items
				}
			}
		}
		if v, has := t.Lookup("part_pattern"); has {
			p, isStr := v.(string)
			if !isStr || p == "" {
				add("part_pattern must be a regular expression that is not empty")
			} else if re, err := regexp.Compile(p); err != nil {
				add("part_pattern '%s' is not a regular expression: %v", p, err)
			} else {
				m.PartPattern, m.partRe = p, re
			}
		}
		if v, has := t.Lookup("core_branch_candidates"); has {
			items, good := checkedList(v)
			if !good {
				add("core_branch_candidates must be a non-empty list of branch names")
			} else {
				seen, ok := map[string]bool{}, true
				for _, b := range items {
					switch {
					case b == "":
						add("core_branch_candidates has an empty name - each item is a branch name")
						ok = false
					case seen[b]:
						add("core_branch_candidates has '%s' twice", b)
						ok = false
					}
					seen[b] = true
				}
				if ok {
					m.CoreBranchCandidates = items
				}
			}
		}
	}
	if v, has := t.Lookup("tasks_root"); has {
		r, isStr := v.(string)
		if !isStr || !tasksRootOK(r) {
			add("tasks_root must be a clean path relative to the target root, with no . or .. part")
		} else {
			m.TasksRoot = r
		}
	}
	if v, has := t.Lookup("hints"); has {
		h, isMap := v.(*Obj)
		if !isMap {
			add("[hints] must be a table")
		} else {
			for _, k := range h.Keys() {
				if !oneOf(k, HintKeys) {
					add("[hints] %s is not a key of [hints] - the keys are %s", k, strings.Join(HintKeys, ", "))
					continue
				}
				s, isStr := h.Get(k).(string)
				if !isStr || s == "" {
					add("[hints] %s must be a string that is not empty", k)
					continue
				}
				if m.Hints == nil {
					m.Hints = map[string]string{}
				}
				m.Hints[k] = s
			}
		}
	}
	return bad
}

// dispatchesOf reads the value of dispatches of a [tasks] entry. It gives
// the groups, or the text of each problem.
func dispatchesOf(v any) ([]string, []string) {
	items, good := checkedList(v)
	if !good {
		return nil, []string{"dispatches must be a non-empty list of group folders - omit the key for none"}
	}
	var bad []string
	seen := map[string]bool{}
	for _, g := range items {
		switch {
		case !groupRe.MatchString(g):
			bad = append(bad, fmt.Sprintf("dispatches: '%s' must be a folder relative to the task root, of segments [a-z0-9][a-z0-9-]* joined by /", g))
		case seen[g]:
			bad = append(bad, fmt.Sprintf("dispatches has '%s' twice", g))
		}
		seen[g] = true
	}
	if bad != nil {
		return nil, bad
	}
	return items, nil
}

// taskKeyOwners collects the task keys of the tools of the index: the owner
// of each port, of tasks_root, of part_pattern, of core_branch_candidates
// and of each hint, and the task entries of each group of dispatches. A
// second owner of one of them is an error that names both tools. When a
// tool declares tasks_root, each [tasks] target moves below it; else each
// [tasks] entry is an error (D16).
func (x *Index) taskKeyOwners() []*fail.Error {
	shown := x.Source.ToolsShown()
	var out []*fail.Error
	x.PortOwner = map[string]string{}
	x.HintOwner = map[string]string{}
	x.hints = map[string]string{}
	x.Dispatch = map[string][]Dispatcher{}
	dup := func(what, first, second string) {
		out = append(out, fail.New(fail.Usage, "%s is declared in %s/%s and in %s/%s - keep one", what, shown, first, shown, second))
	}
	for _, tool := range x.Names {
		m := x.Manifests[tool]
		if m == nil {
			continue
		}
		for _, p := range m.Ports {
			if other, has := x.PortOwner[p]; has {
				dup(fmt.Sprintf("task port '%s'", p), other, tool)
				continue
			}
			x.PortOwner[p] = tool
		}
		if m.TasksRoot != "" {
			if x.TasksRootOwner != "" {
				dup("tasks_root", x.TasksRootOwner, tool)
			} else {
				x.TasksRootOwner, x.tasksRoot = tool, m.TasksRoot
			}
		}
		if m.CoreBranchCandidates != nil {
			if x.CandidatesOwner != "" {
				dup("core_branch_candidates", x.CandidatesOwner, tool)
			} else {
				x.CandidatesOwner, x.candidates = tool, m.CoreBranchCandidates
			}
		}
		if m.PartPattern != "" {
			if x.PartPatternOwner != "" {
				dup("part_pattern", x.PartPatternOwner, tool)
			} else {
				x.PartPatternOwner, x.partRe = tool, m.partRe
			}
		}
		for _, k := range HintKeys {
			v, has := m.Hints[k]
			if !has {
				continue
			}
			if other, taken := x.HintOwner[k]; taken {
				dup("the hint "+k, other, tool)
				continue
			}
			x.HintOwner[k], x.hints[k] = tool, v
		}
	}
	for _, tool := range x.Names {
		m := x.Manifests[tool]
		if m == nil {
			continue
		}
		for i := range m.Files {
			if !m.Files[i].Task {
				continue
			}
			if x.TasksRootOwner == "" {
				out = append(out, fail.New(fail.Usage, "%s: [tasks.\"%s\"] has no task root, because no tool declares tasks_root - the clone is older than the engine, or the mise tool lacks tasks_root", x.Source.ManifestShown(tool), m.Files[i].Target))
				continue
			}
			m.Files[i].Target = x.tasksRoot + "/" + m.Files[i].Target
		}
	}
	for _, tool := range x.Names {
		m := x.Manifests[tool]
		if m == nil {
			continue
		}
		for _, fe := range m.Files {
			for _, g := range fe.Dispatches {
				x.Dispatch[g] = append(x.Dispatch[g], Dispatcher{Tool: tool, Target: fe.Target})
			}
		}
	}
	return out
}

// Ports gives the task ports that the tools of the side declare, sorted by
// name, each once, and tells if a tool declares ports.
func (x *Index) Ports() ([]string, bool) {
	if len(x.PortOwner) == 0 {
		return nil, false
	}
	out := make([]string, 0, len(x.PortOwner))
	for p := range x.PortOwner {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, true
}

// DispatchGroups gives the groups of dispatches of all tools of the side,
// sorted.
func (x *Index) DispatchGroups() []string {
	out := make([]string, 0, len(x.Dispatch))
	for g := range x.Dispatch {
		out = append(out, g)
	}
	sort.Strings(out)
	return out
}

// DispatchGroupsOf gives the groups of dispatches of the tools <tools>,
// sorted, each once.
func (x *Index) DispatchGroupsOf(tools []string) []string {
	var out []string
	for g, list := range x.Dispatch {
		for _, d := range list {
			if oneOf(d.Tool, tools) {
				out = append(out, g)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

// TasksRoot gives the folder of the task files in a target: the tasks_root
// that a tool of the side declares, else "". It tells if a tool declares
// it.
func (x *Index) TasksRoot() (string, bool) {
	return x.tasksRoot, x.TasksRootOwner != ""
}

// CoreBranchCandidates gives the core_branch_candidates that a tool of the
// side declares, in the order of its list, else nil.
func (x *Index) CoreBranchCandidates() []string {
	return x.candidates
}

// PartRule gives the compiled part_pattern and the tool that declares it, or
// nil and "" when no tool declares it.
func (x *Index) PartRule() (*regexp.Regexp, string) {
	return x.partRe, x.PartPatternOwner
}

// Hint gives the value of the hint <key> of [hints] that a tool of the side
// declares, and tells if one does.
func (x *Index) Hint(key string) (string, bool) {
	v, has := x.hints[key]
	return v, has
}
