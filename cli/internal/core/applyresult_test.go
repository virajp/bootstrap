package core

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/scripts"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// TestApplyResult: each state of the result of Apply on the repo side.
func TestApplyResult(t *testing.T) {
	const old = "old\n"
	// lock makes the folder of <p> read-only, so <p> cannot go back.
	lock := func(t *testing.T, p string) {
		if os.Geteuid() == 0 {
			t.Skip("root writes a read-only folder")
		}
		dir := filepath.Dir(p)
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	}
	type paths struct{ repo, tools, gone, made, x string }
	for _, c := range []struct {
		name string
		plan func(p *PlanResult, at paths)
		// sync is the sync, which gives its code. nil: no sync runs.
		sync func(t *testing.T, at paths) fail.Code
		// want gives the result; its Err is not compared.
		want func(at paths) ApplyResult
		errs func(at paths) []string // The start of each problem.
	}{
		{"a sync that passes", func(p *PlanResult, at paths) {
			p.Changes = []Change{{Path: at.repo, Content: []byte("new\n")}}
		}, func(*testing.T, paths) fail.Code { return fail.OK },
			func(paths) ApplyResult { return ApplyResult{Synced: true} }, nil},
		{"only repo.toml changed", func(p *PlanResult, at paths) {
			p.Changes = []Change{{Path: at.repo, Content: []byte("new\n")}}
		}, func(*testing.T, paths) fail.Code { return fail.Other },
			func(at paths) ApplyResult {
				return ApplyResult{Code: fail.Other, Synced: true, PutBack: []string{at.repo}}
			}, nil},
		{"both files changed", func(p *PlanResult, at paths) {
			p.Changes = []Change{{Path: at.tools, Content: []byte("new\n")}, {Path: at.repo, Content: []byte("new\n")}}
		}, func(*testing.T, paths) fail.Code { return fail.Other },
			func(at paths) ApplyResult {
				return ApplyResult{Code: fail.Other, Synced: true, PutBack: []string{at.repo, at.tools}}
			}, nil},
		{"the sync changed the edited file", func(p *PlanResult, at paths) {
			p.Changes = []Change{{Path: at.repo, Content: []byte("new\n")}}
		}, func(_ *testing.T, at paths) fail.Code {
			_ = os.WriteFile(at.tools, []byte("sync\n"), 0o644)
			return fail.Other
		}, func(at paths) ApplyResult {
			return ApplyResult{Code: fail.Other, Synced: true, PutBack: []string{at.repo, at.tools}}
		}, nil},
		{"no change", func(*PlanResult, paths) {}, func(*testing.T, paths) fail.Code { return fail.Other },
			func(paths) ApplyResult { return ApplyResult{Code: fail.Other, Synced: true} }, nil},
		{"a removal script and a new file", func(p *PlanResult, at paths) {
			p.Removal = []Change{{Path: at.gone, Remove: true}, {Path: at.made, Content: []byte("new\n")}}
			p.Changes = []Change{{Path: at.tools, Content: []byte("new\n")}, {Path: at.made, Content: []byte("newer\n")}}
		}, func(*testing.T, paths) fail.Code { return fail.Other },
			func(at paths) ApplyResult {
				return ApplyResult{Code: fail.Other, Synced: true, PutBack: []string{at.tools, at.gone, at.made}}
			}, nil},
		{"a migration", func(p *PlanResult, at paths) {
			p.Migrated = true
			p.Changes = []Change{{Path: at.tools, Content: []byte("new\n")}, {Path: at.gone, Remove: true}}
		}, func(*testing.T, paths) fail.Code { return fail.Other },
			func(at paths) ApplyResult {
				return ApplyResult{Code: fail.Other, Synced: true, PutBack: []string{filepath.Dir(at.tools)}}
			}, nil},
		{"a file that does not go back", func(p *PlanResult, at paths) {
			p.Changes = []Change{{Path: at.x, Content: []byte("new\n")}, {Path: at.tools, Content: []byte("new\n")}}
		}, func(t *testing.T, at paths) fail.Code {
			lock(t, at.x)
			return fail.Network
		}, func(paths) ApplyResult { return ApplyResult{Code: fail.Network, Synced: true} },
			func(at paths) []string { return []string{"cannot put " + at.x + " back"} }},
		{"a write that fails", func(p *PlanResult, at paths) {
			p.Changes = []Change{{Path: at.repo, Content: []byte("new\n")}, {Path: filepath.Join(at.gone, "x"), Content: []byte("new\n")}}
		}, nil, func(paths) ApplyResult { return ApplyResult{Code: fail.Other} },
			func(at paths) []string { return []string{"cannot create " + at.gone} }},
		{"a write that fails, of a file that stays as it was", func(p *PlanResult, at paths) {
			p.Changes = []Change{{Path: at.repo, Content: []byte("new\n")}, {Path: at.x, Content: []byte("new\n")}}
			lock(t, at.x)
		}, nil, func(paths) ApplyResult { return ApplyResult{Code: fail.Other} },
			func(at paths) []string { return []string{"cannot write " + at.x} }},
		{"a script before the sync that fails, and a file that does not go back", func(p *PlanResult, at paths) {
			p.Removal = []Change{{Path: at.x, Content: []byte("new\n")}}
			p.Before = &Script{Runner: scripts.Runner{ToolsDir: filepath.Join(p.Clone, "repo", "tools"), Shown: "repo/tools", Root: p.Root},
				Job: scripts.Job{Tool: "a", Name: "migrate-z", Input: []byte("{}")}}
			writeTest(t, filepath.Join(p.Clone, "repo", "tools", "a", "scripts", "migrate-z"),
				"#!/bin/sh\nchmod 555 '"+filepath.Dir(at.x)+"'\necho 'it broke' >&2\nexit 3\n")
		}, nil, func(paths) ApplyResult { return ApplyResult{Code: fail.Usage} },
			func(at paths) []string {
				return []string{"repo/tools/a/scripts/migrate-z: it broke", "repo/tools/a/scripts/migrate-z failed with exit code 3", "cannot put " + at.x + " back"}
			}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sd := valueFixture(t, "")
			at := paths{values.RepoFile(sd.Values), sd.EditFile(), filepath.Join(sd.Root, "gone"), filepath.Join(sd.Root, "made"), filepath.Join(sd.Root, "locked", "x")}
			for _, f := range []string{at.repo, at.tools, at.gone, at.x} {
				if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(f, []byte(old), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			t.Cleanup(func() { _ = os.Chmod(filepath.Dir(at.x), 0o755) })
			prev := frontEnd
			t.Cleanup(func() { frontEnd = prev })
			frontEnd = func(bool) FrontEnd {
				return func([]string, io.Writer, io.Writer) ([]target.Planned, []report.Result, fail.Code) {
					if c.sync == nil {
						t.Error("a sync ran")
						return nil, nil, fail.OK
					}
					return nil, nil, c.sync(t, at)
				}
			}
			p := &PlanResult{Side: sd}
			c.plan(p, at)
			r := Apply(p, Options{})
			var errs []string
			if c.errs != nil {
				errs = c.errs(at)
			}
			got := problems(r.Err)
			if len(got) != len(errs) {
				t.Fatalf("problems %q, want %q", got, errs)
			}
			for i, want := range errs {
				if !strings.HasPrefix(got[i], want) {
					t.Errorf("problem %q, want %q", got[i], want)
				}
			}
			r.Err = nil
			if want := c.want(at); !reflect.DeepEqual(r, want) {
				t.Errorf("result %+v\nwant   %+v", r, want)
			}
			if r.Code == fail.OK || len(errs) > 1 {
				return
			}
			for _, f := range []string{at.repo, at.tools, at.gone} {
				if b, _ := os.ReadFile(f); string(b) != old {
					t.Errorf("%s: %q, want the old text", f, b)
				}
			}
			if Exists(at.made) {
				t.Errorf("%s stays", at.made)
			}
		})
	}
}
