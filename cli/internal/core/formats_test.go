package core

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// TestFormats: the format constant of each side is the highest format step
// of the migrations folder of the work tree.
func TestFormats(t *testing.T) {
	tree, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	for side, want := range map[string]int{migrate.Repo: values.Format, migrate.Macos: macos.Format} {
		_, newest, err := migrate.FormatSteps(tree, side)
		if err != nil {
			t.Fatal(err)
		}
		if newest != want {
			t.Errorf("%s: the highest format step is %d, the format constant is %d", side, newest, want)
		}
	}
}

// TestScanDue: the package scan of mac migrate is due when its steps move
// macos.toml to the format of the [install] table, and not from that format to
// a newer one.
func TestScanDue(t *testing.T) {
	step := func(from, to string) string {
		return "#!/usr/bin/env python3\nimport os\n" +
			"p = os.path.join(os.environ['BOOTSTRAP_VALUES'], 'macos.toml')\n" +
			"t = open(p).read()\nopen(p, 'w').write(t.replace('format = " + from + "', 'format = " + to + "'))\n"
	}
	for from, want := range map[string]bool{"2": true, "3": false} {
		sd := fixture(t, source.Macos, map[string]string{"a": ""}, "[pack.base]\na = { required = true }\n", "format = "+from+"\n\n[tools.a]\n")
		t.Setenv("HOME", sd.Root)
		writeScript(t, filepath.Join(sd.Clone, "macos/migrations/3.py"), step("2", "3"))
		writeScript(t, filepath.Join(sd.Clone, "macos/migrations/4.py"), step("3", "4"))
		(&fakeSync{}).install(t, sd)
		p, err := Plan(sd, List{Init: true}, Options{})
		if err != nil {
			t.Fatalf("format %s: %v", from, problems(err))
		}
		if !strings.Contains(string(p.Next), "format = 4\n") {
			t.Errorf("format %s: no format = 4 in\n%s", from, p.Next)
		}
		if p.scanDue != want {
			t.Errorf("format %s: scanDue = %v, want %v", from, p.scanDue, want)
		}
	}
}
