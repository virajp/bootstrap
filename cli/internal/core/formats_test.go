package core

import (
	"path/filepath"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/migrate"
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
