package core

import (
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/target"
)

// TestApplyFeatureErrors: a sync whose failed results are only errors of
// feature scripts keeps the values file; a sync with another failed result
// puts it back (D18 c).
func TestApplyFeatureErrors(t *testing.T) {
	const cur = "format = 4\n"
	feature := report.Result{Kind: report.Script, Path: "scripts/default-f of c", Text: "c: it broke", Feature: true}
	failed := report.Result{Kind: report.Failed, Path: "~/.config/c/x", Text: "cannot write the target"}
	cases := []struct {
		name     string
		outcomes []report.Result
		putBack  bool
	}{
		{"only feature errors", []report.Result{{Kind: report.New, Path: "~/x"}, feature}, false},
		{"a feature error and a failed file", []report.Result{feature, failed}, true},
		{"no feature error", []report.Result{failed}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sd := macFixture(t, cur)
			old := frontEnd
			t.Cleanup(func() { frontEnd = old })
			frontEnd = func(bool) FrontEnd {
				return func(args []string, _, _ io.Writer) ([]target.Planned, []report.Result, fail.Code) {
					if len(args) > 0 && args[0] == "--dry-run" {
						return nil, nil, fail.OK
					}
					_ = os.WriteFile(sd.EditFile(), []byte("synced\n"), 0o644)
					return nil, tc.outcomes, fail.Other
				}
			}
			p, err := Plan(sd, List{Items: []Item{{Kind: AddTool, Names: []string{"c"}}}}, Options{})
			if err != nil {
				t.Fatal(problems(err))
			}
			want := ApplyResult{Code: fail.Other, Synced: true, Feature: !tc.putBack, Outcomes: tc.outcomes}
			if tc.putBack {
				want.PutBack = []string{sd.Values}
			}
			if r := Apply(p, Options{}); !reflect.DeepEqual(r, want) {
				t.Fatalf("result %+v, want %+v", r, want)
			}
			b, _ := os.ReadFile(sd.Values)
			if tc.putBack && string(b) != cur {
				t.Errorf("values %q, want %q", b, cur)
			}
			if !tc.putBack && !strings.Contains(string(b), "synced") {
				t.Errorf("values %q, want the file of the sync", b)
			}
		})
	}
}
