package files

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// toolsLine finds the one `# MISE tools={...}` line of a task file.
var toolsLine = regexp.MustCompile(`(?m)^#\s?MISE tools=\{([^}\n]*)\}`)

// TestTaskHeadersNamePython examines that no task file of repo/tools/ names
// python in its `# MISE tools` line. A tool of that line replaces the Python
// of the repository for the task, so a task with python there runs on another
// Python than the pin of the repository. python is a required member of the
// pack base, so the mise config of each repository has it.
func TestTaskHeadersNamePython(t *testing.T) {
	var found []string
	root := filepath.Join(harness.Root, "repo", "tools")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.Contains(filepath.ToSlash(path), "/tasks/") {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range toolsLine.FindAllStringSubmatch(string(body), -1) {
			if regexp.MustCompile(`(^|[\s,])"?python"?\s*=`).MatchString(m[1]) {
				rel, _ := filepath.Rel(harness.Root, path)
				found = append(found, rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("CHECK no task header of repo/tools/ names python")
	if len(found) > 0 {
		t.Errorf("FAIL these task headers name python, so they do not run on the Python of the repository:\n%s",
			strings.Join(found, "\n"))
	}
}
