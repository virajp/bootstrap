package oldform

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// declaredIndex gives the index of a catalog whose tool m declares the
// tasks root t/tasks, the part pattern ^p[0-9]- and the task grp/_default.py,
// which dispatches the groups grp and other/deps.
func declaredIndex(t *testing.T) *source.Index {
	t.Helper()
	return declaredIndexWith(t, "^p[0-9]-", "")
}

// declaredIndexWith gives the index of declaredIndex with the part pattern
// <pattern>, and <extra> at the end of the tools.toml of m.
func declaredIndexWith(t *testing.T, pattern, extra string) *source.Index {
	t.Helper()
	clone := t.TempDir()
	for rel, text := range map[string]string{
		"repo/categories.toml": "[category.core]\ntitle = \"Core\"\n",
		"repo/tools/m/tools.toml": "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n" +
			"tasks_root = \"t/tasks\"\npart_pattern = \"" + pattern + "\"\n\n" +
			"[tasks.\"grp/_default.py\"]\nsource = \"grp.py\"\ndispatches = [ \"grp\", \"other/deps\" ]\n" + extra,
		"repo/tools/m/tasks/grp.py": "#!/usr/bin/env python3\n",
	} {
		p := filepath.Join(clone, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := source.Source{Root: clone, Side: source.Repo}.Open()
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return idx
}

// openCatalog gives the index of a repo catalog with the tools <tools>: each
// a name and the text after the keys that a tool needs. Each tool has the
// task source x.
func openCatalog(t *testing.T, tools map[string]string) *source.Index {
	t.Helper()
	clone := t.TempDir()
	files := map[string]string{"repo/categories.toml": "[category.core]\ntitle = \"Core\"\n"}
	for name, rest := range tools {
		files["repo/tools/"+name+"/tools.toml"] = "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n" + rest
		files["repo/tools/"+name+"/tasks/x"] = "#!/bin/bash\n"
	}
	for rel, text := range files {
		rootFile(t, clone, rel, text, 0o644)
	}
	idx, err := source.Source{Root: clone, Side: source.Repo}.Open()
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return idx
}

// rootFile writes the file <rel> below <root>.
func rootFile(t *testing.T, root, rel, text string, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestUnnamedPartsDeclared: with a catalog that declares dispatches,
// tasks_root and part_pattern, UnnamedParts reads the declared groups below
// the declared root with the declared rule (D6, D10), and the warning names
// the pattern and its tool.
func TestUnnamedPartsDeclared(t *testing.T) {
	idx := declaredIndex(t)
	root := t.TempDir()
	rootFile(t, root, "t/tasks/grp/p1-ok", "#!/bin/bash\n", 0o755)
	rootFile(t, root, "t/tasks/grp/10-old", "#!/bin/bash\n", 0o755)
	rootFile(t, root, "t/tasks/grp/_lib", "#!/bin/bash\n", 0o755)
	rootFile(t, root, "t/tasks/grp/notes", "text\n", 0o644)
	rootFile(t, root, "t/tasks/other/deps/x", "#!/bin/bash\n", 0o755)
	// Not a declared group, and not below the declared root.
	rootFile(t, root, "t/tasks/code/lint/mylint", "#!/bin/bash\n", 0o755)
	taskFile(t, root, "grp/mylint", "#!/bin/bash\n", 0o755)
	want := []string{"t/tasks/grp/10-old", "t/tasks/other/deps/x"}
	if got := UnnamedParts(root, idx); !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed %v, want %v", got, want)
	}
	if got, want := UnnamedWarning(idx, "f"), "f has no name that matches ^p[0-9]- (part_pattern of m), so its dispatcher does not run it"; got != want {
		t.Errorf("warning %q, want %q", got, want)
	}
}

// TestHeaderCopiesDeclared: with a catalog that declares dispatches,
// HeaderCopies reads the groups of the selected tools below the declared
// root; a group with no shipped _default (other/deps) gives no copy (D10).
func TestHeaderCopiesDeclared(t *testing.T) {
	idx := declaredIndex(t)
	root := t.TempDir()
	p := rootFile(t, root, "t/tasks/grp/_default", syncedTask, 0o755)
	rootFile(t, root, "t/tasks/other/deps/_default", syncedTask, 0o755)
	rootFile(t, root, "t/tasks/other/_default", syncedTask, 0o755)
	taskFile(t, root, "test/_default", syncedTask, 0o755)
	want := []Copy{{Tool: "m", Task: "grp/_default.py", Path: p}}
	if got := HeaderCopies(root, nil, idx, []string{"m"}); !reflect.DeepEqual(got, want) {
		t.Errorf("copies %v, want %v", got, want)
	}
	if got := HeaderCopies(root, nil, idx, nil); got != nil {
		t.Errorf("no selected tool: %v", got)
	}
}

// TestUnnamedPartsPyName: the declared pattern reads the task name of a
// `.py` file, its file name without `.py`, as mise and own_tasks do.
func TestUnnamedPartsPyName(t *testing.T) {
	idx := declaredIndexWith(t, "^p[0-9]-[a-z]+$", "")
	root := t.TempDir()
	rootFile(t, root, "t/tasks/grp/p1-ok.py", "#!/bin/bash\n", 0o755)
	rootFile(t, root, "t/tasks/grp/p2-ok", "#!/bin/bash\n", 0o755)
	rootFile(t, root, "t/tasks/grp/p3-bad.sh", "#!/bin/bash\n", 0o755)
	want := []string{"t/tasks/grp/p3-bad.sh"}
	if got := UnnamedParts(root, idx); !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed %v, want %v", got, want)
	}
}

// TestUnnamedPartsPyBeside: a `.py` file next to a file of the same name
// without the extension keeps `.py` in its task name, as mise and own_tasks
// give it, so p1-ok.py does not match a pattern that p1-ok matches.
func TestUnnamedPartsPyBeside(t *testing.T) {
	idx := declaredIndexWith(t, "^p[0-9]-[a-z]+$", "")
	root := t.TempDir()
	rootFile(t, root, "t/tasks/grp/p1-ok", "#!/bin/bash\n", 0o755)
	rootFile(t, root, "t/tasks/grp/p1-ok.py", "#!/bin/bash\n", 0o755)
	want := []string{"t/tasks/grp/p1-ok.py"}
	if got := UnnamedParts(root, idx); !reflect.DeepEqual(got, want) {
		t.Errorf("unnamed %v, want %v", got, want)
	}
}

// TestPartsDeclaredRoot: the task of a part is its target below the declared
// tasks root (D21), and its old copies stay below the old TasksDir (D13).
func TestPartsDeclaredRoot(t *testing.T) {
	idx := declaredIndexWith(t, "^p[0-9]-", "\n[tasks.\"grp/p4-m.py\"]\nsource = \"grp.py\"\nreplaces = [ \""+sum(oldCopy)+"\" ]\n")
	parts := Parts(idx, []string{"m"})
	want := []Part{{Tool: "m", Task: "grp/p4-m.py", Replaces: []string{sum(oldCopy)}}}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("parts %v, want %v", parts, want)
	}
	root := t.TempDir()
	p := taskFile(t, root, "grp", oldCopy, 0o755)
	if got := KnownCopies(root, parts); len(got) != 1 || got[0].Path != p {
		t.Errorf("copies %v, want %s", got, p)
	}
}
