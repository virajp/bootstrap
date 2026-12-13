package projects

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
)

// The workspace readers of the tools. A repo tool with a native workspace
// names its reader with workspace_reader: a library in _scripts/ that detect
// and check run from the clone. The engine gives it the input of a script
// with the candidate folders, and reads the workspace roots and their
// members from its stdout. Contract: docs/design/tools.md ("Workspace
// readers").

// Reader is one run of the workspace reader of a tool.
type Reader struct {
	Tool  string // The tool of the reader.
	Path  string // The absolute path of the reader in the clone.
	Shown string // The path of the reader as a message names it.
	Input []byte // The JSON object on stdin.
}

// Workspace is one workspace that a reader gives: its root folder and its
// member folders, relative to the root of the repo.
type Workspace struct {
	Root    string   `json:"root"`
	Members []string `json:"members"`
}

// Candidates gives the candidate folders of a reader: the root, then the
// folders <dirs> (see Folders) in byte order.
func Candidates(dirs map[string]bool) []string {
	out := make([]string, 0, len(dirs)+1)
	for f := range dirs {
		out = append(out, f)
	}
	sort.Strings(out)
	return append([]string{Root}, out...)
}

// RunReaders runs each reader of <jobs> in the folder <root>, in parallel,
// through its shebang after the exec prefix <prefix> (none when empty), with
// MISE_ENV set to <env> when it is not empty. It gives the workspaces of
// each tool, and a message for each reader that exits with a code that is
// not 0 (each stderr line of the reader, then the code) or that prints no
// valid result.
func RunReaders(root string, prefix []string, env string, jobs []Reader) (map[string][]Workspace, []string) {
	type result struct {
		ws   []Workspace
		msgs []string
	}
	results := make([]result, len(jobs))
	environ := os.Environ()
	if env != "" {
		kept := environ[:0:0]
		for _, kv := range environ {
			if !strings.HasPrefix(kv, "MISE_ENV=") {
				kept = append(kept, kv)
			}
		}
		environ = append(kept, "MISE_ENV="+env)
	}
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Add(1)
		go func(i int, j Reader) {
			defer wg.Done()
			ws, msgs := runReader(root, prefix, environ, j)
			results[i] = result{ws, msgs}
		}(i, j)
	}
	wg.Wait()
	out := map[string][]Workspace{}
	var msgs []string
	for i, j := range jobs {
		msgs = append(msgs, results[i].msgs...)
		if results[i].msgs == nil {
			out[j.Tool] = append(out[j.Tool], results[i].ws...)
		}
	}
	return out, msgs
}

func runReader(root string, prefix, environ []string, j Reader) ([]Workspace, []string) {
	args := append(append([]string(nil), prefix...), j.Path)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = root
	cmd.Env = environ
	cmd.Stdin = bytes.NewReader(j.Input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		var msgs []string
		for _, l := range strings.Split(stderr.String(), "\n") {
			if strings.TrimSpace(l) != "" {
				msgs = append(msgs, j.Shown+": "+l)
			}
		}
		if ee, ok := err.(*exec.ExitError); ok {
			msgs = append(msgs, fmt.Sprintf("%s failed with exit code %d", j.Shown, ee.ExitCode()))
		} else {
			msgs = append(msgs, j.Shown+" could not start: "+err.Error())
		}
		return nil, msgs
	}
	ws, err := parseReader(stdout.Bytes())
	if err != nil {
		return nil, []string{j.Shown + " did not print a valid result: " + err.Error()}
	}
	return ws, nil
}

// parseReader reads the stdout of a reader: one JSON object with the one key
// workspaces, a list of objects with the keys root (a folder) and members (a
// list of folders). A folder is a path of the repo: not empty, not absolute,
// with no .. part.
func parseReader(b []byte) ([]Workspace, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	var top map[string]json.RawMessage
	if err := dec.Decode(&top); err != nil {
		return nil, fmt.Errorf("not one JSON object: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("more than one JSON value")
	}
	if top == nil {
		return nil, fmt.Errorf("not one JSON object")
	}
	for k := range top {
		if k != "workspaces" {
			return nil, fmt.Errorf("the key %s is not workspaces", k)
		}
	}
	raw, has := top["workspaces"]
	if !has {
		return nil, fmt.Errorf("no workspaces list")
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil || items == nil {
		return nil, fmt.Errorf("workspaces is not a list of objects")
	}
	out := make([]Workspace, 0, len(items))
	for _, it := range items {
		if it == nil {
			return nil, fmt.Errorf("workspaces is not a list of objects")
		}
		for k := range it {
			if k != "root" && k != "members" {
				return nil, fmt.Errorf("the key %s of a workspace is not root or members", k)
			}
		}
		var w Workspace
		if err := json.Unmarshal(it["root"], &w.Root); err != nil {
			return nil, fmt.Errorf("a workspace has no root string")
		}
		if err := json.Unmarshal(it["members"], &w.Members); err != nil || w.Members == nil {
			return nil, fmt.Errorf("the members of the workspace %s are not a list of strings", w.Root)
		}
		c, ok := CleanFolder(w.Root)
		if !ok {
			return nil, fmt.Errorf("the root %q is not a folder of the repo", w.Root)
		}
		w.Root = c
		for i, m := range w.Members {
			c, ok := CleanFolder(m)
			if !ok || c == Root {
				return nil, fmt.Errorf("the member %q of the workspace %s is not a folder below the root", m, w.Root)
			}
			w.Members[i] = c
		}
		out = append(out, w)
	}
	return out, nil
}

// MembersOf gives the member folders of the workspaces <ws>, each once, in
// byte order.
func MembersOf(ws []Workspace) []string {
	seen := map[string]bool{}
	var out []string
	for _, w := range ws {
		for _, m := range w.Members {
			if !seen[m] {
				seen[m] = true
				out = append(out, m)
			}
		}
	}
	sort.Strings(out)
	return out
}
