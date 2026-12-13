package projects

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

func write(t *testing.T, p, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// gitRepo gives a git repository with the files <files> (path: text).
func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	if out, err := exec.Command("git", "-C", root, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("git init: %s", out)
	}
	for p, text := range files {
		write(t, filepath.Join(root, p), text)
	}
	return root
}

// TestNormalize: a name is lowercase kebab case (D16).
func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{"My_App": "my-app", "web": "web", "a.b--c": "a-b-c", "___": "", "API2": "api2"} {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
		if want != "" && !NameRule.MatchString(want) {
			t.Errorf("%q breaks the name rule", want)
		}
	}
	for _, bad := range []string{"My", "a_b", "-a", "a-", ""} {
		if NameRule.MatchString(bad) {
			t.Errorf("%q passes the name rule", bad)
		}
	}
}

// TestCleanFolder: a folder is relative to the root; . is the root (D7).
func TestCleanFolder(t *testing.T) {
	for in, want := range map[string]string{".": ".", "./apps/web/": "apps/web", "a//b": "a/b"} {
		if got, ok := CleanFolder(in); !ok || got != want {
			t.Errorf("CleanFolder(%q) = %q %v", in, got, ok)
		}
	}
	for _, bad := range []string{"", "/abs", "../x", "a/../../b"} {
		if _, ok := CleanFolder(bad); ok {
			t.Errorf("CleanFolder(%q) passes", bad)
		}
	}
}

// TestInFolder: a match counts in a folder only with an evidence path in
// that folder itself (D27).
func TestInFolder(t *testing.T) {
	if !InFolder([]string{"app/build.gradle", "go.mod"}) || !InFolder([]string{"./go.mod"}) || !InFolder([]string{".github/"}) {
		t.Error("a path in the folder does not count")
	}
	if InFolder([]string{"app/build.gradle"}) || InFolder(nil) {
		t.Error("a path below the folder counts")
	}
}

// TestInside: the root holds no other project (D15).
func TestInside(t *testing.T) {
	if !Inside("apps/web/src", "apps/web") || !Inside("apps/web", "apps/web") || Inside("apps/webx", "apps/web") || Inside("apps", Root) {
		t.Error("Inside")
	}
}

// TestFolders: the folders of the files that git tracks or does not ignore,
// without .git, .config, node_modules, vendor and the gitignored paths (D8).
func TestFolders(t *testing.T) {
	root := gitRepo(t, map[string]string{
		".config/mise/tasks/test":     "",
		"a/.config/x/go.mod":          "",
		".gitignore":                  "ignored/\n",
		"a/b/c.txt":                   "",
		"ignored/x/go.mod":            "",
		"node_modules/p/package.json": "",
		"x/vendor/y/go.mod":           "",
		"top.txt":                     "",
	})
	got, err := Folders(root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"a": true, "a/b": true, "x": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("folders %v", got)
	}
}

// TestListedAndLinks reads the projects of repo.toml and the projects list
// of a tool.
func TestListedAndLinks(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "v.toml")
	write(t, p, "[projects.web]\nfolder = \"./apps/web\"\n[projects.api]\nfolder = \"apps/api\"\n[tools.go]\nprojects = [\"api\"]\n")
	raw, err := source.ReadTOML(p)
	if err != nil {
		t.Fatal(err)
	}
	want := []Project{{"api", "apps/api"}, {"web", "apps/web"}}
	if got := Listed(raw); !reflect.DeepEqual(got, want) {
		t.Errorf("listed %v", got)
	}
	if got := Links(raw, "go"); !reflect.DeepEqual(got, []string{"api"}) || Links(raw, "node") != nil {
		t.Errorf("links %v", got)
	}
}
