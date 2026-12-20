package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestKeepOnlySkip: a values file whose one change that is not committed is
// in [migrations] keep, staged or not, is skipped (D69), and so is a file
// with no change; a file with another change, also of a comment outside
// [migrations], and a file that HEAD does not have are not.
func TestKeepOnlySkip(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@x", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@x")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	write := func(name, text string) string {
		p := filepath.Join(root, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	git("init", "-q")
	base := "format = 4\nrepo_name = \"a\"\n"
	keepOnly := write("keep.toml", base)
	other := write("other.toml", base)
	comment := write("comment.toml", base)
	same := write("same.toml", base)
	staged := write("staged.toml", base+"\n[migrations]\nkeep = [ \"x\" ]\n")
	git("add", "-A")
	git("commit", "-q", "-m", "x")
	write("keep.toml", base+"\n[migrations] # the answer\nkeep = [ \"repo-4-a\" ]\n")
	write("other.toml", "format = 4\nrepo_name = \"b\"\n\n[migrations]\nkeep = [ \"repo-4-a\" ]\n")
	write("comment.toml", base+"# a comment\n[migrations]\nkeep = [ \"repo-4-a\" ]\n")
	write("staged.toml", base+"\n[migrations]\nkeep = [ \"x\", \"y\" ]\n")
	git("add", "staged.toml")
	untracked := write("new.toml", base)
	skip := KeepOnlySkip(keepOnly, other, comment, same, staged, untracked)
	for p, want := range map[string]bool{keepOnly: true, other: false, comment: false, same: true, staged: true, untracked: false} {
		if skip[p] != want {
			t.Errorf("%s: skip %v, want %v", filepath.Base(p), skip[p], want)
		}
	}
}
