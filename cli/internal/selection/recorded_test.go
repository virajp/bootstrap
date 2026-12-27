package selection

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// repoRaw decodes the repo.toml text <text>.
func repoRaw(t *testing.T, text string) *source.Obj {
	t.Helper()
	p := t.TempDir() + "/repo.toml"
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := source.ReadTOML(p)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestCheckRecorded: each recorded name is a pack of the catalog or a table of
// the own packs, also one that is not valid (D5).
func TestCheckRecorded(t *testing.T) {
	bad := func(project, name string) string {
		return "[projects." + project + "].packs in repo.toml names " + name + ", which is not a pack of bootstrap or of this repository - remove it, or add the own pack"
	}
	const own = "[pack.mine]\na = {}\n[pack.odd]\nnope = {}\n"
	for _, c := range []struct {
		name, repo, own string
		want            []string
	}{
		{name: "no projects", own: "[pack.x\n"},
		{name: "no list and an empty list", repo: "[projects.api]\nfolder = \"a\"\n[projects.web]\npacks = []\n", own: "[pack.x\n"},
		{name: "a catalog pack two times, with broken own packs", repo: "[projects.web]\npacks = [ \"cat\", \"cat\" ]\n", own: "[pack.x\n"},
		{name: "an own pack", repo: "[projects.web]\npacks = [ \"mine\", \"cat\" ]\n", own: own},
		{name: "an own pack that is not valid", repo: "[projects.web]\npacks = [ \"odd\" ]\n", own: own},
		{name: "own packs that are not a table", repo: "[projects.web]\npacks = [ \"mine\" ]\n", own: "[pack]\nmine = 1\n", want: []string{bad("web", "mine")}},
		{name: "unknown names", repo: "[projects.api]\npacks = [ \"x\", \"mine\" ]\n[projects.web]\npacks = [ \"x\", \"y\\u001b\", \"x\" ]\n", own: own,
			want: []string{bad("api", "x"), bad("web", "x"), bad("web", `"y\x1b"`)}},
		{name: "a tool is not a pack", repo: "[projects.web]\npacks = [ \"a\" ]\n", own: own, want: []string{bad("web", "a")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			idx, _, file := ownFixture(t, c.own)
			err := CheckRecorded(idx, repoRaw(t, c.repo), "repo.toml", file, "own.toml")
			var got []string
			for _, m := range source.Messages(err) {
				got = append(got, m.Error())
			}
			if !slices.Equal(got, c.want) || (err != nil && fail.CodeOf(err) != fail.Usage) {
				t.Errorf("code %d\n got %q\nwant %q", fail.CodeOf(err), got, c.want)
			}
		})
	}
	// The own packs do not parse, and a name is not in the catalog.
	idx, _, file := ownFixture(t, "[pack.x\n")
	raw := repoRaw(t, "[projects.web]\npacks = [ \"x\", \"y\" ]\n")
	err := CheckRecorded(idx, raw, "repo.toml", file, "own.toml")
	if m := source.Messages(err); len(m) != 1 || fail.CodeOf(err) != fail.Usage || !strings.HasPrefix(m[0].Error(), "cannot read own.toml: toml: ") {
		t.Errorf("broken own packs: %v", err)
	}
}

// TestRecordedBy: the projects whose list has a pack.
func TestRecordedBy(t *testing.T) {
	raw := repoRaw(t, "[projects.web]\npacks = [ \"x\", \"x\" ]\n[projects.api]\npacks = [ \"y\", \"x\" ]\n[projects.site]\npacks = \"x\"\n[projects.cli]\nfolder = \"c\"\n")
	if got := RecordedBy(raw, "x"); !slices.Equal(got, []string{"api", "web"}) {
		t.Errorf("x: %v", got)
	}
	if got := RecordedBy(raw, "z"); got != nil {
		t.Errorf("z: %v", got)
	}
}
