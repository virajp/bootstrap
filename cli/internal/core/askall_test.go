package core

import (
	"io"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// TestPlanAskAll: AskAll asks the open question of a tool that the files
// select. A plan and an Apply with no change pass no NoPickFlag, and with a
// change they pass it.
func TestPlanAskAll(t *testing.T) {
	sd := configFixture(t, "", "[tools.n]\n")
	f := &fakeSync{}
	f.install(t, sd)
	p, err := Plan(sd, List{}, Options{})
	if err != nil || len(p.Pending) != 0 {
		t.Fatalf("no AskAll: %v, pending %v", problems(err), p.Pending)
	}
	if !slices.Contains(f.last, macos.NoPickFlag) {
		t.Errorf("no AskAll: args %v", f.last)
	}
	if p, err = Plan(sd, List{AskAll: true}, Options{}); err != nil || len(p.Pending) != 1 || p.Pending[0].Name() != "n.who" {
		t.Fatalf("AskAll: %v, pending %v", problems(err), p.Pending)
	}
	answers := []Answer{{Name: "n.who", Value: "me"}}
	for _, c := range []struct {
		name string
		list List
		flag bool
	}{
		{"answers only", List{AskAll: true, Answers: answers}, false},
		{"a change", List{AskAll: true, Answers: answers, Items: []Item{{Kind: AddTool, Names: []string{"m"}}}}, true},
	} {
		if p, err = Plan(sd, c.list, Options{}); err != nil {
			t.Fatal(c.name, problems(err))
		}
		if got := slices.Contains(f.last, macos.NoPickFlag); got != c.flag {
			t.Errorf("%s: the plan has %v", c.name, f.last)
		}
		if r := Apply(p, Options{}); r.Code != fail.OK || !r.Synced {
			t.Fatalf("%s: %+v", c.name, r)
		}
		if got := slices.Contains(f.last, macos.NoPickFlag); got != c.flag {
			t.Errorf("%s: the sync has %v", c.name, f.last)
		}
	}
	// With nothing to write, the sync still runs.
	if p, err = Plan(sd, List{AskAll: true}, Options{}); err != nil || len(p.Changes) != 0 {
		t.Fatalf("again: %v %+v", problems(err), p.Changes)
	}
	runs := f.runs
	if r := Apply(p, Options{}); !r.Synced || f.runs != runs+1 {
		t.Errorf("no sync: %+v", r)
	}
}

// TestPlanAskAllPicks: the plan of a sync gives an open pick with no dry run.
// After an answer, or with a pick of the overrides file that no answer changes,
// the dry run runs with no NoPickFlag.
func TestPlanAskAllPicks(t *testing.T) {
	const text = "[tools.o]\n[tools.a]\n[tools.b]\n"
	answer := []PickAnswer{{Tool: "o", Key: "defaults.features.f", Value: "a"}}
	for _, c := range []struct {
		name, overrides string
		picks           []PickAnswer
		open, runs      int
	}{
		{"open", "", nil, 1, 0},
		{"answered", "", answer, 0, 1},
		{"overridden", "[tools.o.defaults.features]\nf = \"z\"\n", nil, 0, 1},
	} {
		sd := pickFixture(t, "", text, c.overrides)
		var calls [][]string
		frontEnd = func(bool) FrontEnd {
			return func(args []string, _, _ io.Writer) ([]target.Planned, []report.Result, fail.Code) {
				calls = append(calls, args)
				return nil, nil, fail.OK
			}
		}
		p, err := Plan(sd, List{AskAll: true, Picks: c.picks}, Options{})
		if err != nil {
			t.Fatal(c.name, problems(err))
		}
		if len(p.OpenPicks()) != c.open || len(calls) != c.runs {
			t.Errorf("%s: open %v, runs %v", c.name, p.OpenPicks(), calls)
		}
		// Apply with a pick that is still open leaves the stop to the sync.
		Apply(p, Options{})
		if len(calls) != c.runs+1 {
			t.Errorf("%s: no sync: %v", c.name, calls)
		}
		for _, args := range calls {
			if slices.Contains(args, macos.NoPickFlag) {
				t.Errorf("%s: %v", c.name, args)
			}
		}
	}
}

// TestDirtyFor: the clean-target rule of each kind of plan, with repo.toml and
// tools.toml in the state that <repo> and <tools> give.
func TestDirtyFor(t *testing.T) {
	sd := configFixture(t, "", "[tools.n]\n")
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "x"}} {
		cmd := exec.Command("git", append([]string{"-C", sd.Root}, args...)...)
		cmd.Env = GitEnv()
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git: %s", out)
		}
	}
	repoFile, tools := values.RepoFile(sd.Values), values.ToolsFile(sd.Values)
	(&fakeSync{}).install(t, sd)
	pending, err := Plan(sd, List{AskAll: true}, Options{})
	if err != nil || len(pending.Pending) == 0 {
		t.Fatalf("pending: %v", problems(err))
	}
	clean, _ := os.ReadFile(repoFile)
	keep := string(clean) + "\n[migrations]\nkeep = [ \"x\" ]\n"
	files := []target.Planned{{Path: tools}, {Path: repoFile}}
	pick := []values.Pick{{Owner: "o", Key: "k", Candidates: []string{"a", "b"}}}
	change := []Change{{Path: tools}}
	for _, c := range []struct {
		name string
		p    PlanResult
		sync bool
		keep bool // Only [migrations] keep of repo.toml changed.
		want []string
	}{
		{name: "a list", p: PlanResult{Files: files}, want: []string{repoFile, tools}},
		{name: "a list, keep only", p: PlanResult{Files: files}, keep: true, want: []string{repoFile, tools}},
		{name: "a removal, keep only", p: PlanResult{Files: files, removes: true}, keep: true, want: []string{tools}},
		{name: "a removal", p: PlanResult{Files: files, removes: true}, want: []string{repoFile, tools}},
		{name: "migrate, keep only", p: PlanResult{Files: files, init: true}, keep: true, want: []string{tools}},
		{name: "migrate that sync starts", p: PlanResult{Files: files, init: true}, sync: true, keep: true, want: []string{tools}},
		{name: "a pending question", p: PlanResult{Pending: pending.Pending}, want: []string{tools}},
		{name: "the files of sync", p: PlanResult{Files: files}, sync: true},
		{name: "an empty list", p: PlanResult{Files: files, syncOnly: true}},
		{name: "an empty list with a question", p: *pending, want: []string{repoFile, tools}},
		{name: "an empty list with a pick", p: PlanResult{syncOnly: true, Picks: pick}, want: []string{repoFile, tools}},
		{name: "an empty list with an answer", p: PlanResult{syncOnly: true, Changes: change}, want: []string{tools}},
	} {
		text := string(clean) + "# mine\n"
		if c.keep {
			text = keep
		}
		writeTest(t, repoFile, text)
		writeTest(t, tools, "format = 4\n[tools.n]\n# mine\n")
		c.p.Side = sd
		if got := c.p.DirtyFor(c.sync); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// TestPlanKind: Plan gives the kind that DirtyFor and Apply read.
func TestPlanKind(t *testing.T) {
	remove := List{Items: []Item{{Kind: AddTool}, {Kind: RemoveTool}}}
	for _, c := range []struct {
		l           List
		sync, drops bool
	}{
		{List{}, false, false},
		{List{AskAll: true, Answers: []Answer{{}}, Picks: []PickAnswer{{}}, Keep: []string{"x"}}, true, false},
		{List{AskAll: true, Init: true}, false, false},
		{List{AskAll: true, Unrecord: []Record{{}}}, false, false},
		{List{AskAll: true, Config: []ConfigEdit{{}}}, false, false},
		{remove, false, true},
	} {
		if c.l.syncOnly() != c.sync || c.l.removes() != c.drops {
			t.Errorf("%+v: %v %v", c.l, c.l.syncOnly(), c.l.removes())
		}
	}
	mac := fixture(t, source.Macos, map[string]string{"a": ""}, "", "format = 3\n")
	if got := (&PlanResult{Side: mac, init: true, Files: []target.Planned{{Path: mac.Values}}}).DirtyFor(true); len(got) != 0 {
		t.Errorf("the migrate of mac sync: %q", got)
	}
}
