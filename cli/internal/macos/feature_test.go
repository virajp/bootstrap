package macos

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// TestFeatures: the feature script of each pick runs one after another, in
// the order of the picks, only for a pick that is a candidate; its warnings
// and errors print, each error is an outcome, and the restart reasons come
// back (D6, D7, D15 f, D19 h).
func TestFeatures(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	order := filepath.Join(home, "order")
	script := func(tool, name, body string) {
		p := filepath.Join(root, "macos", "tools", tool, "scripts", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("echo "+tool+"-"+name+" >> \""+order+"\"\n"+body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	script("pb", "default-f", `echo '{"warnings":["w1"],"restart":"a new shell"}'`+"\n")
	script("pa", "default-g", "echo oops >&2\nexit 5\n")
	script("pc", "default-f", "echo '{}'\n")
	var errOut strings.Builder
	s := &state{
		stderr: &errOut,
		r:      report.NewReport(&errOut, report.Options{}),
		src:    source.Source{Root: root, Side: source.Macos},
		home:   home,
		res:    &selection.Resolved{Tools: []string{"own", "pa", "pb", "pc"}},
		all:    source.NewObj(),
		picks: []values.Pick{
			{Owner: "own", Key: "defaults.features.f", From: "features.f", Tool: "pb", Candidates: []string{"pb", "pc"}},
			{Owner: "own", Key: "defaults.features.g", From: "features.g", Tool: "pa", Candidates: []string{"pa"}},
			{Owner: "own", Key: "defaults.features.h", From: "features.h", Tool: "pc", Candidates: []string{"pa"}},
			{Owner: "own", Key: "defaults.features.i", From: "features.i", Tool: "", Candidates: nil},
		},
	}
	var outcomes []report.Result
	s.r.ObserveOutcome = func(o report.Result) { outcomes = append(outcomes, o) }
	restart, errs := s.features()
	if !reflect.DeepEqual(restart, []string{"pb: a new shell"}) || errs != 2 {
		t.Errorf("restart %q errs %d", restart, errs)
	}
	if b, _ := os.ReadFile(order); string(b) != "pb-default-f\npa-default-g\n" {
		t.Errorf("order %q", b)
	}
	out := errOut.String()
	for _, want := range []string{
		"pb: w1",
		"pa: macos/tools/pa/scripts/default-g failed with exit code 5",
		"pa: macos/tools/pa/scripts/default-g: oops",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output has no %q:\n%s", want, out)
		}
	}
	want := []report.Result{
		{Kind: report.Script, Path: "scripts/default-g of pa", Text: "macos/tools/pa/scripts/default-g failed with exit code 5", Feature: true},
		{Kind: report.Script, Path: "scripts/default-g of pa", Text: "macos/tools/pa/scripts/default-g: oops", Feature: true},
	}
	if !reflect.DeepEqual(outcomes, want) {
		t.Errorf("outcomes %+v", outcomes)
	}
}

// TestRecordCommitFailed: a bootstrap_commit that cannot be written is a
// failed outcome, so core.Apply puts the values file back also next to a
// feature-script error (D18 c).
func TestRecordCommitFailed(t *testing.T) {
	config := t.TempDir()
	// A link loop: the write of macos.toml fails.
	if err := os.Symlink("loop", filepath.Join(config, "macos.toml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("macos.toml", filepath.Join(config, "loop")); err != nil {
		t.Fatal(err)
	}
	var errOut strings.Builder
	r := report.NewReport(&errOut, report.Options{})
	var outcomes []report.Result
	r.ObserveOutcome = func(o report.Result) { outcomes = append(outcomes, o) }
	s := &state{stderr: &errOut, r: r, e: &target.Env{Report: r}, config: config, home: config}
	if code := s.recordCommit("abc"); code == 0 {
		t.Fatalf("code %d, want a failure", code)
	}
	if len(outcomes) != 1 || outcomes[0].Kind != report.Failed || outcomes[0].Feature {
		t.Errorf("outcomes %+v", outcomes)
	}
}
