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
	clone := t.TempDir()
	for rel, text := range map[string]string{
		"repo/categories.toml": "[category.core]\ntitle = \"Core\"\n",
		"repo/tools/m/tools.toml": "summary = \"A tool\"\ncategory = \"core\"\ndefault_envs = [ \"dev\" ]\ndepends = []\nroot_only = false\n" +
			"tasks_root = \"t/tasks\"\npart_pattern = \"^p[0-9]-\"\n\n" +
			"[tasks.\"grp/_default.py\"]\nsource = \"grp.py\"\ndispatches = [ \"grp\", \"other/deps\" ]\n",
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
	if got, want := UnnamedWarning(nil, "f"), "f has no NN- name, so its dispatcher does not run it - rename it to NN-<name>"; got != want {
		t.Errorf("fallback warning %q, want %q", got, want)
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
