package tui

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The golden screens of the review, of the result of Apply and of mac tui, on
// the catalog of screens_test.go. Each plan is prepared: no case runs the dry
// run of a sync.

const reviewTools = "repo/.config/bootstrap/tools.toml"

// reviewPlan makes the next plans give the changes of the files <changes> and
// the files <files> of a sync, each path relative to the home folder, with the
// lines <warnings>.
func reviewPlan(s *screen, changes []string, files []target.Planned, warnings ...string) {
	s.m.plan = func(sd core.Side, _ core.List, _ bool) (*core.PlanResult, error) {
		p := &core.PlanResult{Side: sd, Existed: true, Warnings: warnings}
		for _, c := range changes {
			p.Changes = append(p.Changes, core.Change{Path: filepath.Join(s.home, c)})
		}
		for _, f := range files {
			p.Files = append(p.Files, target.Planned{Path: filepath.Join(s.home, f.Path), Kind: f.Kind})
		}
		return p, nil
	}
}

// reviewAdd opens the repo side with the tool glim on the change list and the
// plan of its files.
func reviewAdd(t *testing.T) *screen {
	t.Helper()
	s := openScreen(t, repoSide, nil)
	s.press("right", "down", "down", "space")
	reviewPlan(s, []string{reviewTools}, []target.Planned{
		{Path: "repo/.config/glim.toml", Kind: report.New},
		{Path: "repo/mott-east.conf", Kind: report.Changed},
	})
	return s
}

// TestReview: the dialog of the plan, then a review with a pack, a tool with a
// dependency, a removed tool, a warning and more files than the short list
// shows, at its start and at its end, then each file after f.
func TestReview(t *testing.T) {
	const overrides = "[overrides.tools.quill]\ncolor = \"black\"\n"
	s := openScreen(t, repoSide, packsWith(map[string]string{
		reviewTools:                        repoFiles[reviewTools] + overrides,
		"clone/repo/tools/glim/tools.toml": repoTool("core", "A lamp for the logs", "depends = [ \"wend\" ]\n"),
	}))
	s.press("right", "down", "down", "space", "left", "down", "down", "right", "down", "down", "down", "space")
	s.press("tab", "down", "down", "down", "down", "space")
	if n := s.m.changes(); n != 3 {
		t.Fatalf("%d changes, want 3", n)
	}
	reviewPlan(s, []string{reviewTools, "repo/.config/bootstrap/repo.toml"}, []target.Planned{
		{Path: "repo/.config/glim.toml", Kind: report.New},
		{Path: "repo/.config/hobb.toml", Kind: report.Removed},
		{Path: "repo/.config/quill.toml", Kind: report.Seeded},
		{Path: "repo/.config/quill/nibs.txt", Kind: report.New},
		{Path: "repo/.config/wend.toml", Kind: report.New},
		{Path: "repo/mott-east.conf", Kind: report.Changed},
	}, "color of quill is set in [overrides.tools] of .config/bootstrap/tools.toml, which wins over the value of the pack ink")
	s.press("r")
	s.gave(true)
	s.golden("review-planning")
	s.run()
	s.golden("review-list")
	for range 20 {
		s.press("down")
	}
	s.golden("review-list-end")
	s.press("f")
	if s.m.review.top != 0 {
		t.Errorf("f: the review starts at line %d", s.m.review.top)
	}
	for range 20 {
		s.press("down")
	}
	s.golden("review-all-files")
}

// TestReviewFilesKey: the key line names f only when the plan has more files
// than the short list shows. Without it, f changes nothing.
func TestReviewFilesKey(t *testing.T) {
	for _, c := range []struct {
		files, pending int
		before, after  string
	}{
		{filesMax, 0, "", ""},
		{filesMax + 1, 0, "f all files  ", "f fewer files  "},
		{filesMax + 1, 1, "", ""},
		{0, 0, "", ""},
	} {
		s := reviewAdd(t)
		s.m.plan = func(sd core.Side, _ core.List, _ bool) (*core.PlanResult, error) {
			p := &core.PlanResult{Side: sd, Existed: true, Pending: make([]questions.Question, c.pending)}
			for i := range c.files {
				p.Files = append(p.Files, target.Planned{Path: filepath.Join(s.home, "repo", itoa(i)+".conf"), Kind: report.New})
			}
			return p, nil
		}
		s.press("r")
		s.run()
		keyLine := func(when, want string) {
			t.Helper()
			l := s.m.reviewScreen()
			if got := l[len(l)-1].plain(); got != " enter apply  "+want+"↑↓ scroll  esc back" {
				t.Errorf("%d files, %d questions, %s: the key line %q", c.files, c.pending, when, got)
			}
		}
		keyLine("at the start", c.before)
		s.press("f")
		keyLine("after f", c.after)
		if s.m.review.all != (c.after != "") {
			t.Errorf("%d files, %d questions: f sets all files to %v", c.files, c.pending, s.m.review.all)
		}
		s.press("f")
		keyLine("after f and f", c.before)
	}
}

// TestReviewQuestions: the text counts the questions with no answer, not
// their tools.
func TestReviewQuestions(t *testing.T) {
	q := func(tool, key string) questions.Question { return questions.Question{Tool: tool, Key: key} }
	for want, qs := range map[string][]questions.Question{
		"The question of glim has no answer yet. Apply asks it, then plans the files.":            {q("glim", "oil")},
		"The questions of glim have no answer yet. Apply asks them, then plans the files.":        {q("glim", "oil"), q("glim", "wick")},
		"The questions of glim, orrin have no answer yet. Apply asks them, then plans the files.": {q("glim", "oil"), q("orrin", "seal")},
	} {
		s := reviewAdd(t)
		s.m.review = &review{plan: &core.PlanResult{Side: s.m.opt.Side, Pending: qs}}
		if got := plainLines(s.m.fileLines()); got != want {
			t.Errorf("%d questions: %q, want %q", len(qs), got, want)
		}
	}
}

// TestReviewDirty: a target that is not committed refuses Apply, and the
// change list stays.
func TestReviewDirty(t *testing.T) {
	s := reviewAdd(t)
	s.write("repo/mott-east.conf", "# changed\n")
	s.press("r")
	s.run()
	s.golden("review-dirty")
	s.press("enter")
	s.gave(false)
	if s.m.modal != nil || s.m.review == nil || s.m.changes() != 1 {
		t.Errorf("enter: a dialog %v, the review %v, %d changes", s.m.modal != nil, s.m.review != nil, s.m.changes())
	}
}

// TestReviewWrite: the consent of Apply. y starts Apply, and another key goes
// back to the review.
func TestReviewWrite(t *testing.T) {
	s := reviewAdd(t)
	s.press("r")
	s.run()
	s.press("enter")
	s.gave(false)
	s.golden("review-write")
	s.press("n")
	s.gave(false)
	if s.m.modal != nil || s.m.review == nil {
		t.Fatalf("n: a dialog %v, the review %v", s.m.modal != nil, s.m.review != nil)
	}
	s.press("enter", "y")
	s.gave(true)
	if s.m.applied == nil {
		t.Error("y does not start Apply")
	}
}

// TestReviewPending: a removal takes dapple, and dapple comes back with a
// question that has no answer. Apply asks it, plans again, and asks for the
// consent.
func TestReviewPending(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{
		"repo/.config/bootstrap/tools.toml":  noTableOfDapple,
		"clone/repo/tools/dapple/tools.toml": repoTool("checks", "The color table of the checks", "depends = []\n[questions.hue]\nquestion = \"Which hue has the table?\"\nexample = \"red\"\n"),
	})
	s.press("down", "down", "right", "space", "y", "down", "down", "space")
	if n := s.m.changes(); n != 2 {
		t.Fatalf("%d changes, want 2", n)
	}
	s.m.plan = func(sd core.Side, list core.List, _ bool) (*core.PlanResult, error) {
		p := &core.PlanResult{Side: sd, Existed: true, Changes: []core.Change{{Path: sd.EditFile()}}}
		if len(list.Answers) == 0 {
			p.Pending = questions.Of(s.m.state.Sel.Idx, []string{"dapple"})
		}
		return p, nil
	}
	s.press("r")
	s.run()
	s.golden("review-pending")
	s.press("enter")
	s.golden("review-form")
	s.typeText("teal")
	s.press("enter")
	s.gave(true)
	s.run()
	if s.m.modal == nil || s.m.modal.title != "Apply" || !strings.Contains(plainLines(s.m.reviewBody()), "answers: hue") {
		t.Errorf("after the answer: %s", plainLines(s.m.reviewBody()))
	}
}

// TestReviewError: a plan that fails shows its problem, and the change list
// stays.
func TestReviewError(t *testing.T) {
	s := reviewAdd(t)
	s.m.plan = func(core.Side, core.List, bool) (*core.PlanResult, error) {
		return nil, &core.Problem{Code: fail.Usage, Msg: "glim/scripts/check failed with exit code 3", Fix: "make the folder logs"}
	}
	s.press("r")
	s.run()
	s.golden("review-error")
	s.press("esc")
	if s.m.modal != nil || s.m.review != nil || s.m.changes() != 1 {
		t.Errorf("after a key: a dialog %v, the review %v, %d changes", s.m.modal != nil, s.m.review != nil, s.m.changes())
	}
}

// TestReviewSmall: a terminal that becomes too small keeps the change list. A
// terminal that is too small at the start stops the TUI with code 2.
func TestReviewSmall(t *testing.T) {
	s := reviewAdd(t)
	s.send(tea.WindowSizeMsg{Width: 90, Height: 20})
	s.golden("review-small")

	s = newScreen(t, repoSide, nil)
	s.send(tea.WindowSizeMsg{Width: screenW, Height: screenH - 1})
	s.gave(true)
	if _, ok := s.cmd().(tea.QuitMsg); !ok {
		t.Error("a small terminal at the start does not quit")
	}
	if s.m.err == nil {
		t.Fatal("a small terminal at the start gives no error")
	}
	if c := fail.CodeOf(s.m.err); c != fail.Usage {
		t.Errorf("a small terminal at the start: code %d, want %d", c, fail.Usage)
	}
	if want := "bootstrap tui needs a terminal of 100 × 25 or larger"; !strings.Contains(s.m.err.Error(), want) {
		t.Errorf("a small terminal at the start: %q, want %q", s.m.err, want)
	}
}

// reviewApply starts Apply on the review of reviewAdd, and gives its command
// with the plan, as after an Apply that ended with no result yet. It does not
// run.
func reviewApply(t *testing.T, s *screen) *applyCmd {
	t.Helper()
	s.press("r")
	s.run()
	p := s.m.review.plan
	s.press("enter", "y")
	s.gave(true)
	return &applyCmd{m: s.m, p: p, n: s.m.changes(), ended: true}
}

// TestApplied: a sync that passes shows the hint next of the catalog, and the
// TUI reads the values file again.
func TestApplied(t *testing.T) {
	s := reviewAdd(t)
	c := reviewApply(t, s)
	c.res = core.ApplyResult{Synced: true}
	s.write(reviewTools, repoFiles[reviewTools]+"[tools.glim]\n[tools.pell]\n")
	s.send(appliedMsg{c: c})
	s.golden("applied-done")
	s.press("space")
	if s.m.applied != nil || s.m.changes() != 0 || !s.m.state.Selected("glim") {
		t.Errorf("after a key: the result %v, %d changes, glim selected %v", s.m.applied != nil, s.m.changes(), s.m.state.Selected("glim"))
	}
}

// TestAppliedFailed: a failed sync put the values file back, and the change
// list is there after a key.
func TestAppliedFailed(t *testing.T) {
	s := reviewAdd(t)
	c := reviewApply(t, s)
	c.res = core.ApplyResult{Code: fail.Other, Synced: true, PutBack: []string{c.p.EditFile()}}
	s.send(appliedMsg{c: c})
	s.golden("applied-failed")
	s.press("space")
	if s.m.applied != nil || s.m.changes() != 1 {
		t.Errorf("after a key: the result %v, %d changes", s.m.applied != nil, s.m.changes())
	}
	s.golden("applied-failed-back")
}

// TestAppliedStopped: a problem before the sync, and an error of the start of
// Apply, are not a failed sync. The change list stays.
func TestAppliedStopped(t *testing.T) {
	s := reviewAdd(t)
	c := reviewApply(t, s)
	c.res = core.ApplyResult{Code: fail.Other, Err: errors.New("cannot write .config/bootstrap/tools.toml\ncannot put .config/bootstrap/repo.toml back")}
	s.send(appliedMsg{c: c})
	s.golden("applied-stopped")
	s.press("space")
	if s.m.applied != nil || s.m.changes() != 1 {
		t.Errorf("after a key: the result %v, %d changes", s.m.applied != nil, s.m.changes())
	}

	s = reviewAdd(t)
	c = reviewApply(t, s)
	c.ended = false
	s.send(appliedMsg{c: c, err: errors.New("no terminal")})
	want := "✗ no terminal||Apply stopped before the sync. Your 1 change is kept. Press any key to go back."
	if got := plainLines(s.m.applied.lines); got != want {
		t.Errorf("Apply did not start: %q, want %q", got, want)
	}
}

// TestAppliedNotBack: a failed sync, and a file that did not go back.
func TestAppliedNotBack(t *testing.T) {
	s := reviewAdd(t)
	c := reviewApply(t, s)
	c.res = core.ApplyResult{Code: fail.Other, Synced: true, Err: errors.New("cannot put .config/bootstrap/tools.toml back")}
	s.send(appliedMsg{c: c})
	s.golden("applied-not-back")
	if s.m.changes() != 1 {
		t.Errorf("%d changes, want 1", s.m.changes())
	}
}

// macApply opens the Mac side with the tool lomp on the change list, and gives
// the command of its Apply. The values file then selects lomp.
func macApply(t *testing.T) (*screen, *applyCmd) {
	t.Helper()
	s := openScreen(t, macSide, nil)
	s.press("right", "down", "space")
	if !s.m.selected("lomp") {
		t.Fatal("lomp is not on the change list")
	}
	reviewPlan(s, []string{"mac/macos.toml"}, nil)
	c := reviewApply(t, s)
	s.write("mac/macos.toml", macFiles["mac/macos.toml"]+"[tools.lomp]\n")
	return s, c
}

// TestAppliedScript: only a feature script failed, so the changes are written:
// the change list is empty, and the TUI reads the values file again.
func TestAppliedScript(t *testing.T) {
	outcomes := []report.Result{
		{Kind: report.New, Path: "~/.config/lomp.toml"},
		{Kind: report.Script, Path: "scripts/default-prompt of lomp", Text: "the clock does not start", Feature: true},
	}
	s, c := macApply(t)
	c.res = core.ApplyResult{Code: fail.Other, Synced: true, Feature: true, Outcomes: outcomes}
	s.send(appliedMsg{c: c})
	s.golden("applied-script")
	if s.m.changes() != 0 || !s.m.state.Selected("lomp") {
		t.Errorf("%d changes, lomp selected %v", s.m.changes(), s.m.state.Selected("lomp"))
	}

	// With the code of a new terminal, the success shows each failed outcome,
	// and an error of the terminal is the first line.
	s, c = macApply(t)
	c.res = core.ApplyResult{Code: fail.Terminal, Synced: true, Outcomes: append(outcomes, report.Result{Kind: report.Failed, Path: "~/.lomprc", Text: "cannot write the target"})}
	s.send(appliedMsg{c: c, err: errors.New("no terminal")})
	want := "✗ no terminal|✓ bootstrap mac sync: done|✗ scripts/default-prompt of lomp: the clock does not start|✗ ~/.lomprc: cannot write the target||Done. Press any key to go back."
	if got := plainLines(s.m.applied.lines); got != want {
		t.Errorf("a new terminal: %q, want %q", got, want)
	}
	if s.m.changes() != 0 {
		t.Errorf("a new terminal: %d changes", s.m.changes())
	}
}

// The picks of the cases: kegger has no default prompt, and its default viewer
// is a tool that does not give one.
var (
	promptPick = values.Pick{Owner: "kegger", Key: "defaults.prompt", From: "features.prompt", Candidates: []string{"lomp", "wisp"}}
	viewerPick = values.Pick{Owner: "kegger", Key: "defaults.viewer", From: "features.viewer", Tool: "wisp", Candidates: []string{"lomp", "pondview"}}
	clockPick  = values.Pick{Owner: "wisp", Key: "defaults.clock", From: "features.clock", Tool: "pondview", Candidates: []string{"lomp"}}
)

// reviewPicks opens the review of the Mac side with the tools lomp and wisp on
// the change list, and with a plan that has the open picks <picks>. A plan with
// answers takes them. The lists of the plans go to the result.
func reviewPicks(t *testing.T, picks ...values.Pick) (*screen, *[]core.List) {
	t.Helper()
	s := openScreen(t, macSide, nil)
	s.press("right", "down", "space", "down", "down", "space")
	if !s.m.selected("lomp") || !s.m.selected("wisp") {
		t.Fatal("lomp and wisp are not on the change list")
	}
	var lists []core.List
	s.m.plan = func(sd core.Side, l core.List, _ bool) (*core.PlanResult, error) {
		lists = append(lists, l)
		p := &core.PlanResult{Side: sd, Existed: true, Changes: []core.Change{{Path: sd.EditFile()}}}
		for _, pk := range picks {
			for _, a := range l.Picks {
				if a.Tool == pk.Owner && a.Key == pk.Key {
					pk.Tool = a.Value
				}
			}
			if pk.Missing() {
				p.Picks = append(p.Picks, pk)
			}
		}
		return p, nil
	}
	s.press("r")
	s.run()
	return s, &lists
}

// title gives the title of the dialog, or "".
func (s *screen) title() string {
	if s.m.modal == nil {
		return ""
	}
	return s.m.modal.title
}

// TestReviewPicks: the review names each pick that needs an answer, and Apply
// asks the ones with 2 or more candidates, then clears the others. After a no,
// the picks leave, and the next Apply asks again.
func TestReviewPicks(t *testing.T) {
	s, lists := reviewPicks(t, promptPick, viewerPick, clockPick)
	s.golden("review-picks")
	s.press("enter")
	s.golden("review-pick-form")
	s.typeText("kegger")
	s.press("enter")
	s.golden("review-pick-refused")
	s.press("ctrl+n", "tab", "ctrl+n", "ctrl+n")
	if a := s.m.form.picks(); a[0].Value != "lomp" || a[1].Value != "pondview" {
		t.Fatalf("ctrl+n: %+v", a)
	}
	s.press("enter")
	s.gave(true)
	s.run()
	s.golden("review-picked")
	want := []core.PickAnswer{
		{Tool: "kegger", Key: "defaults.prompt", Value: "lomp"},
		{Tool: "kegger", Key: "defaults.viewer", Value: "pondview"},
		{Tool: "wisp", Key: "defaults.clock"},
	}
	if got := (*lists)[1].Picks; !slices.Equal(got, want) {
		t.Errorf("the picks of the plan: %+v, want %+v", got, want)
	}
	if n := s.m.changes(); n != 2 || len(s.m.list.Picks) != 0 {
		t.Errorf("%d changes, the picks %+v on the list", n, s.m.list.Picks)
	}
	s.press("n")
	if body := plainLines(s.m.reviewBody()); s.m.modal != nil || strings.Contains(body, "Answers") || !strings.Contains(body, "Apply clears it") {
		t.Errorf("after a no: %s", body)
	}
	s.press("enter")
	if s.title() != "Apply · kegger needs 2 picks" {
		t.Errorf("the next Apply: the dialog %q", s.title())
	}
}

// TestReviewPickEmpty: an empty answer means no pick, and the same Apply does
// not ask again. An empty answer to a wrong pick clears it.
func TestReviewPickEmpty(t *testing.T) {
	s, lists := reviewPicks(t, promptPick)
	s.press("enter")
	if s.title() != "Apply · kegger needs 1 pick" {
		t.Fatalf("the dialog %q", s.title())
	}
	s.press("enter")
	s.gave(false)
	if s.title() != "Apply" || len(*lists) != 1 {
		t.Fatalf("no answer: the dialog %q, %d plans", s.title(), len(*lists))
	}
	s.press("n", "enter")
	if s.title() != "Apply · kegger needs 1 pick" {
		t.Errorf("the next Apply: the dialog %q", s.title())
	}

	s, lists = reviewPicks(t, viewerPick)
	s.press("enter", "enter")
	s.run()
	// The cleared pick is open again in the plan, with no question.
	if s.title() != "Apply" || !slices.Equal((*lists)[1].Picks, []core.PickAnswer{{Tool: "kegger", Key: "defaults.viewer"}}) {
		t.Errorf("a wrong pick with no answer: the dialog %q, the plans %+v", s.title(), *lists)
	}
	if body := plainLines(s.m.reviewBody()); !strings.Contains(body, "defaults.viewer has no pick|") {
		t.Errorf("a cleared pick: %s", body)
	}
}

// TestReviewPickNoWrite: an Apply that writes nothing leaves the picks of the
// list as they were, also a pick of e that Apply replaced.
func TestReviewPickNoWrite(t *testing.T) {
	// e cleared the pick, so it still needs an answer.
	mine := []core.PickAnswer{{Tool: "kegger", Key: "defaults.prompt"}}
	answered := func(t *testing.T) *screen {
		s, _ := reviewPicks(t, promptPick)
		s.press("esc")
		s.m.list.Picks = slices.Clone(mine)
		s.m.syncEdits()
		if n := s.m.changes(); n != 3 {
			t.Fatalf("%d changes, want 3", n)
		}
		s.press("r")
		s.run()
		s.press("enter", "ctrl+n")
		return s
	}
	same := func(t *testing.T, s *screen, review bool) {
		t.Helper()
		if !slices.Equal(s.m.list.Picks, mine) || s.m.changes() != 3 || (s.m.review != nil) != review {
			t.Errorf("the picks %+v, %d changes, the review %v", s.m.list.Picks, s.m.changes(), s.m.review != nil)
		}
	}
	const cleared, open = "defaults.prompt has no pick|", "defaults.prompt of kegger has no pick - "
	t.Run("cancel", func(t *testing.T) {
		s := answered(t)
		s.press("esc")
		same(t, s, false)
	})
	t.Run("no", func(t *testing.T) {
		s := answered(t)
		s.press("enter")
		s.run()
		if body := plainLines(s.m.reviewBody()); !strings.Contains(body, "defaults.prompt = lomp|") || strings.Contains(body, cleared) {
			t.Errorf("the consent: %s", body)
		}
		s.press("n")
		same(t, s, true)
		if body := plainLines(s.m.reviewBody()); !strings.Contains(body, cleared) || !strings.Contains(body, open) {
			t.Errorf("after a no: %s", body)
		}
	})
	t.Run("a plan that fails", func(t *testing.T) {
		s := answered(t)
		s.m.plan = func(core.Side, core.List, bool) (*core.PlanResult, error) { return nil, errors.New("no plan") }
		s.press("enter")
		s.run()
		if s.title() != "Not possible" || !strings.Contains(plainLines(s.m.reviewBody()), open) {
			t.Errorf("the dialog %q over %s", s.title(), plainLines(s.m.reviewBody()))
		}
		same(t, s, true)
	})
	t.Run("not committed", func(t *testing.T) {
		s := answered(t)
		s.write("mac/macos.toml", macFiles["mac/macos.toml"]+"# changed\n")
		s.press("enter")
		s.run()
		s.gave(false)
		if body := plainLines(s.m.reviewBody()); s.m.modal != nil || !strings.Contains(body, "Not committed") || strings.Contains(body, open) || !strings.Contains(body, cleared) {
			t.Errorf("the dialog %q over %s", s.title(), body)
		}
		same(t, s, true)
	})
	t.Run("a failed sync", func(t *testing.T) {
		s := answered(t)
		s.press("enter")
		s.run()
		p := s.m.review.plan
		s.press("y")
		s.send(appliedMsg{c: &applyCmd{m: s.m, p: p, ended: true, res: core.ApplyResult{Code: fail.Other, Synced: true}}})
		same(t, s, false)
	})
}

// TestReviewPickOverridden: a pick that the overrides file sets gets no
// question and no line of its own.
func TestReviewPickOverridden(t *testing.T) {
	s, _ := reviewPicks(t)
	s.m.review.plan.Picks = []values.Pick{promptPick}
	s.m.review.plan.Overridden = s.m.review.plan.Picks
	if body := plainLines(s.m.reviewBody()); strings.Contains(body, "Warnings") {
		t.Errorf("the review: %s", body)
	}
	s.press("enter")
	if s.title() != "Apply" {
		t.Errorf("the dialog %q", s.title())
	}
}

// TestReviewStopped: a removal script that needs a decision. The review shows
// the open item and the command of each removal, Apply is off, and the change
// list stays. A tool that the files do not select gets no command.
func TestReviewStopped(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.press("down", "down", "right", "down", "down", "down", "space")
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"glim"}})
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"glim"}})
	s.m.push(core.Item{Kind: core.Replace, Old: "mott-east", New: "mott-west"})
	// The two items of glim cancel each other.
	if n := s.m.changes(); n != 2 {
		t.Fatalf("%d changes, want 2", n)
	}
	stop := &core.PlanResult{Side: s.m.opt.Side, Existed: true, Items: []migrate.Item{{
		Step: "repo/tools/mott-east/migrations/remove.py", ID: "mott-east-map", File: "maps/east.map", Key: "north",
		Question: "bootstrap did not write this map. Delete the file?",
	}}}
	s.m.plan = func(core.Side, core.List, bool) (*core.PlanResult, error) { return stop, nil }
	s.press("r")
	s.run()
	s.golden("review-stopped")
	s.press("enter")
	s.gave(false)
	if s.m.modal != nil || s.m.review == nil || s.m.changes() != 2 {
		t.Errorf("enter: a dialog %v, the review %v, %d changes", s.m.modal != nil, s.m.review != nil, s.m.changes())
	}

	// A plan that stops after the questions of Apply shows the same review.
	s.m.review.plan = &core.PlanResult{Side: s.m.opt.Side, Pending: []questions.Question{{Tool: "glim", Key: "oil", Text: "Which oil?"}}}
	s.press("enter")
	s.typeText("fish")
	s.press("enter")
	s.run()
	if body := plainLines(s.m.reviewBody()); s.m.modal != nil || !strings.Contains(body, "|Decision|") {
		t.Errorf("after the question: the dialog %q over %s", s.title(), body)
	}
}

// TestReviewBack: a dependency that leaves with a removal, and that a later
// item needs again, has no line under the removal. A tool that an item removes
// by its name has both lines.
func TestReviewBack(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{reviewTools: noTableOfDapple})
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"brill", "sorrel"}})
	tools := func() string {
		return strings.Join(strings.Fields(plainLines(s.m.changeLines()[inTools])), " ")
	}
	if got, want := tools(), "- brill|- sorrel|└─ dapple dependency"; got != want {
		t.Errorf("a removal: %q, want %q", got, want)
	}
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"brill"}})
	if got, want := tools(), "- brill|- sorrel|+ brill"; got != want {
		t.Errorf("a removal, then the tool again: %q, want %q", got, want)
	}
}

// TestReviewDropped: a tool that a pack of the list adds and that a later item
// removes has no line, and a value of the pack for it neither. The tool has
// its line again when a later item names it.
func TestReviewDropped(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{
		"clone/repo/packs.toml":            strings.Replace(repoFiles["clone/repo/packs.toml"], "glim = {}", "glim = { color = \"red\" }", 1),
		"clone/repo/tools/glim/tools.toml": repoFiles["clone/repo/tools/glim/tools.toml"] + "[defaults]\ncolor = \"blue\"\n",
	})
	s.m.push(core.Item{Kind: core.AddPack, Names: []string{"kit"}, Projects: []string{"web"}})
	lines := func() string {
		l := s.m.changeLines()
		return strings.Join(strings.Fields(plainLines(l[inPacks])+" # "+plainLines(l[inTools])), " ")
	}
	const record = "|└─ record the pack kit on the project web #"
	if got, want := lines(), "+ kit adds glim|└─ set glim.color = \"red\""+record; got != want {
		t.Fatalf("the pack: %q, want %q", got, want)
	}
	s.press("right", "down", "down", "space")
	if s.m.modal != nil || s.m.selected("glim") || len(s.m.effect().Removed) != 0 {
		t.Fatalf("space on glim: the dialog %q, selected %v, removed %v", s.title(), s.m.selected("glim"), s.m.effect().Removed)
	}
	if got, want := lines(), "+ kit adds nothing"+record; got != want {
		t.Errorf("without glim: %q, want %q", got, want)
	}
	s.press("space")
	if got, want := lines(), "+ kit adds nothing"+record+" + glim"; got != want {
		t.Errorf("glim again: %q, want %q", got, want)
	}
}

// TestReviewDroppedValue: a detected tool with a value comes on the list, then
// the removal of a tool that it needs drops it. No line of it stays: no value,
// no answer and no pick. When it comes back, only its last lines show.
func TestReviewDroppedValue(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{
		"clone/repo/tools/zed/tools.toml": repoTool("checks", "The last check", "depends = [ \"hobb\" ]\n[defaults]\nvia = \"y\"\n[questions.ink]\nquestion = \"Which ink?\"\noptional = true\n"),
	})
	zed := core.Item{Kind: core.AddTool, Names: []string{"zed"}}
	value := core.Item{Kind: core.SetValue, Names: []string{"zed"}, Key: "via", Value: "x"}
	ink := []core.Answer{{Name: "zed.ink", Value: "blue"}}
	s.m.push(zed, value)
	s.m.setAnswers(ink)
	s.m.setPicks([]core.PickAnswer{{Tool: "zed", Key: "p", Value: "hobb"}}, nil)
	check := func(what, want string) {
		t.Helper()
		s.m.review = newReview(&core.PlanResult{Side: s.m.opt.Side}, s.m.list.Picks)
		got, _, _ := strings.Cut(plainLines(s.m.reviewBody()), "||Files")
		_, got, _ = strings.Cut(got, "||")
		if got = strings.Join(strings.Fields(got), " "); got != want {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
		s.m.review = nil
	}
	check("zed", `Tools|+ zed answers: ink|+ zed.via = "x"|Answers|~ zed p = hobb`)
	s.press("down", "down", "right")
	for r, _ := s.m.curTool(); r.tool != "hobb" || r.group != "" || r.glyphs != ""; r, _ = s.m.curTool() {
		s.press("down")
	}
	s.press("space")
	if s.title() != "Remove hobb?" {
		t.Fatalf("space on hobb: the dialog %q", s.title())
	}
	s.press("y")
	check("without hobb", "Tools|- hobb")
	s.m.push(zed)
	s.m.setAnswers(ink)
	check("zed again", "Tools|- hobb|+ zed answers: ink|└─ hobb dependency")
	// The answers of a tool of the files are of its new line only.
	s.m.setItems([]core.Item{{Kind: core.RemoveTool, Names: []string{"hobb"}}, zed})
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"zed"}}, core.Item{Kind: core.AddTool, Names: []string{"hobb"}})
	s.m.list.Answers = []core.Answer{{Name: "hobb.k", Value: "v"}}
	check("hobb again", "Tools|- hobb|+ hobb answers: k")
}

// TestReviewReplace: a dependency with no table that leaves with the old tool
// of a replacement has a line. The old tool has none when only the list
// selected it.
func TestReviewReplace(t *testing.T) {
	east := strings.Replace(repoFiles["clone/repo/tools/mott-east/tools.toml"], `"vask" ]`, `"vask", "umbel" ]`, 1)
	files := map[string]string{
		"clone/repo/tools/mott-east/tools.toml": east,
		"clone/repo/tools/umbel/tools.toml":     repoTool("build", "The map of the east", "depends = []\n"),
	}
	swap := core.Item{Kind: core.Replace, Old: "mott-east", New: "mott-west"}
	check := func(want string, items ...core.Item) {
		t.Helper()
		s := openScreen(t, repoSide, files)
		if !s.m.push(items...) {
			t.Fatalf("core refuses the list: %s", plainLines(s.m.modal.body))
		}
		if got := strings.Join(strings.Fields(plainLines(s.m.changeLines()[inTools])), " "); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
	const west = "+ mott-west replaces mott-east; its migrate script runs first"
	check("- mott-east replaced by mott-west|└─ umbel dependency|"+west, swap)
	check("- mott-east replaced by mott-west|"+west+"|+ umbel", swap, core.Item{Kind: core.AddTool, Names: []string{"umbel"}})
	files[reviewTools] = strings.Replace(repoFiles[reviewTools], "[tools.mott-east]\n", "", 1)
	east2 := core.Item{Kind: core.AddTool, Names: []string{"mott-east"}}
	check(west, east2, swap)
	// The new tool leaves again, but Apply still runs its migrate script.
	check("~ mott-west leaves again, but its migrate script for mott-east runs first", east2, swap, core.Item{Kind: core.RemoveTool, Names: []string{"mott-west"}})
}

// counted fails when the header, the review and Discard or r do not have the
// count <want>.
func (s *screen) counted(what string, want int) {
	s.t.Helper()
	if n := s.m.changes(); n != want {
		s.t.Errorf("%s: %d changes, want %d", what, n, want)
	}
	header := s.m.header()[0].plain()
	s.press("q")
	if want > 0 {
		if !strings.Contains(header, plural(want, "change")) || s.title() != "Quit" || !strings.Contains(plainLines(s.m.modal.body), "Discard "+plural(want, "change")+"?") {
			s.t.Errorf("%s: the header %q, q: the dialog %q", what, header, s.title())
		}
		s.press("n")
		return
	}
	s.gave(true)
	if _, ok := s.cmd().(tea.QuitMsg); !ok || s.m.modal != nil || strings.Contains(header, "change") {
		s.t.Errorf("%s: q does not quit at once, the dialog %q, the header %q", what, s.title(), header)
	}
	s.press("r")
	s.gave(false)
	if s.m.planning || s.m.modal != nil {
		s.t.Errorf("%s: r plans", what)
	}
}

// TestCountPack: a pack of the list counts while it writes something: a tool, a
// value or a record. The removal of its new tool has no line, so it is no
// change.
func TestCountPack(t *testing.T) {
	glim := core.Item{Kind: core.RemoveTool, Names: []string{"glim"}}
	kit := core.Item{Kind: core.AddPack, Names: []string{"kit"}, Projects: []string{"web"}}
	s := openScreen(t, repoSide, map[string]string{reviewTools: strings.Replace(repoFiles[reviewTools], "[tools.sorrel]\n", "", 1)})
	s.m.push(kit)
	s.counted("the pack", 1)
	s.m.push(glim)
	s.counted("without glim", 1)
	reviewPlan(s, []string{reviewTools}, nil)
	s.press("r")
	s.run()
	if body := plainLines(s.m.reviewBody()); !strings.HasPrefix(body, "Review · 1 change||Packs|") || strings.Contains(body, "- glim") {
		t.Errorf("the review: %s", body)
	}
	s.press("enter")
	if body := plainLines(s.m.modal.body); !strings.Contains(body, "Write 1 change?") {
		t.Errorf("the consent: %s", body)
	}
	s.press("n", "esc")
	// The record of the pack stays a change with no tool.
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"sorrel"}})
	s.counted("only the record", 1)

	// With the record in repo.toml, nothing is left.
	s = openScreen(t, repoSide, map[string]string{
		"repo/.config/bootstrap/repo.toml": repoFiles["repo/.config/bootstrap/repo.toml"] + "packs = [ \"kit\" ]\n",
	})
	s.m.push(kit)
	s.counted("a recorded pack", 1)
	s.m.push(glim)
	s.counted("a recorded pack without glim", 0)
}

// TestCountCancel: the items of a list that cancel each other are no change, on
// the two sides. A tool of the files that leaves and comes back starts with an
// empty table, so it is a change.
func TestCountCancel(t *testing.T) {
	item := func(k core.ItemKind, n string) core.Item { return core.Item{Kind: k, Names: []string{n}} }
	s := openScreen(t, macSide, nil)
	s.m.push(item(core.AddTool, "lomp"), item(core.RemoveTool, "lomp"))
	s.counted("add, then remove", 0)
	s.m.push(core.Item{Kind: core.AddPackage, Package: core.Package{Via: "keg", Key: "frond"}})
	s.counted("a package", 1)

	s = openScreen(t, macSide, nil)
	s.m.push(item(core.RemoveTool, "pondview"), item(core.AddTool, "pondview"))
	s.counted("remove, then add", 2)
	s.m.setItems(s.m.list.Items[1:])
	s.counted("add a tool of the files", 0)
}

// cursorTo puts the cursor of the Tools tab on the row of <tool>.
func (s *screen) cursorTo(tool string) {
	s.t.Helper()
	s.press("left")
	for range 10 {
		s.press("up")
	}
	for range 5 {
		s.press("right")
		for range 20 {
			if r, ok := s.m.curTool(); ok && r.tool == tool && r.group == "" && r.glyphs == "" {
				return
			}
			s.press("down")
		}
		s.press("left", "down")
	}
	s.t.Fatalf("no row of %s", tool)
}

// answer clears the first field of the open form, types <text> and accepts.
func (s *screen) answer(text string) {
	s.t.Helper()
	if s.m.form == nil {
		s.t.Fatalf("no form, the dialog %q", s.title())
	}
	for range 10 {
		s.press("backspace")
	}
	s.typeText(text)
	s.press("enter")
}

// answersShown fails when the review does not show the answers of <tool> one
// time as <want>, or when the list does not have the answer <value> for the
// question hue.
func (s *screen) answersShown(what, tool, want, value string) {
	s.t.Helper()
	items := s.m.itemLines()
	answers, _ := s.m.answerLines(items, s.m.list.Picks)
	for _, it := range items {
		answers = append(answers, it.lines...)
	}
	got := plainLines(answers)
	if n := strings.Count(got, "answers: "); want == "" && n != 0 || want != "" && (n != 1 || !strings.Contains(got, want)) {
		s.t.Errorf("%s: the lines %q, want the answers %q one time", what, got, want)
	}
	if v := s.m.given()[tool+".hue"]; v != value {
		s.t.Errorf("%s: the answer %q, want %q", what, v, value)
	}
}

// TestCountAnswer: a tool that the files have only as a dependency, on the two
// sides. The answers of the form of its select leave with the select, and the
// answers of e stay. The answers show and count one time.
func TestCountAnswer(t *testing.T) {
	const questionsOf = "[questions.hue]\nquestion = \"Which hue?\"\n"
	for _, side := range []struct {
		mac    bool
		tool   string
		parent string // The tool of the files that needs it.
		files  map[string]string
	}{
		{repoSide, "dapple", "brill", map[string]string{
			reviewTools:                          noTableOfDapple,
			"clone/repo/tools/dapple/tools.toml": repoTool("checks", "The color table of the checks", "depends = []\n"+questionsOf),
			"clone/repo/packs.toml":              repoFiles["clone/repo/packs.toml"] + "[pack.hues]\ndescription = \"The hues.\"\ndapple = {}\n",
		}},
		{macSide, "glow", "lomp", map[string]string{
			"mac/macos.toml":                    macFiles["mac/macos.toml"] + "[tools.lomp]\n",
			"clone/macos/tools/glow/tools.toml": "category = \"shell\"\nsummary = \"A light\"\ndescription = \"A light.\"\n" + questionsOf,
			"clone/macos/tools/lomp/tools.toml": strings.Replace(macFiles["clone/macos/tools/lomp/tools.toml"], `"kegger" ]`, `"kegger", "glow" ]`, 1),
			"clone/macos/packs.toml":            macFiles["clone/macos/packs.toml"] + "[pack.hues]\ndescription = \"The hues.\"\nglow = {}\n",
		}},
	} {
		open := func(t *testing.T) *screen {
			t.Helper()
			s := openScreen(t, side.mac, side.files)
			s.cursorTo(side.tool)
			return s
		}
		plus, edit := "+ "+side.tool, "~ "+side.tool
		shown := func(s *screen, what string, n int, sign, value string) {
			t.Helper()
			s.counted(what, n)
			line := ""
			if sign != "" {
				line = sign + " answers: hue"
			}
			s.answersShown(what, side.tool, line, value)
		}
		t.Run(side.tool+" select", func(t *testing.T) {
			s := open(t)
			s.press("space")
			s.answer("teal")
			shown(s, "select", 1, plus, "teal")
			s.press("space")
			shown(s, "take back", 0, "", "")
			if len(s.m.list.Answers) != 0 {
				t.Errorf("take back: the answers %+v", s.m.list.Answers)
			}
			s.press("space")
			s.answer("pink")
			shown(s, "select again", 1, plus, "pink")
		})
		t.Run(side.tool+" e", func(t *testing.T) {
			s := open(t)
			s.press("e")
			s.answer("blue")
			shown(s, "e", 1, edit, "blue")
			s.press("space")
			if s.m.form != nil {
				t.Fatalf("a form asks an answer of e: %q", s.title())
			}
			shown(s, "e, select", 1, plus, "blue")
			// A form that asks the question again wins, until its item leaves.
			s.m.setAnswers([]core.Answer{{Name: side.tool + ".hue", Value: "teal"}})
			shown(s, "e, select, the form", 1, plus, "teal")
			s.press("space")
			shown(s, "e, select, take back", 1, edit, "blue")
		})
		t.Run(side.tool+" select, e", func(t *testing.T) {
			s := open(t)
			s.press("space")
			s.answer("teal")
			s.press("e")
			s.answer("blue")
			shown(s, "select, e", 1, plus, "blue")
			s.press("space")
			shown(s, "select, e, take back", 1, edit, "blue")
		})
		t.Run(side.tool+" pack", func(t *testing.T) {
			pack := core.Item{Kind: core.AddPack, Names: []string{"hues"}}
			s := open(t)
			s.m.selectHook(pack)
			s.answer("teal")
			s.counted("a pack", 1)
			s.m.setItems(nil)
			shown(s, "the pack leaves", 0, "", "")
			s.press("e")
			s.answer("blue")
			s.m.selectHook(pack)
			shown(s, "e, a pack", 1, edit, "blue")
			s.m.setItems(nil)
			shown(s, "e, the pack leaves", 1, edit, "blue")
			// The tool leaves with the tool that needs it.
			s.m.push(core.Item{Kind: core.RemoveTool, Names: func() []string {
				if side.mac {
					return []string{"lomp"}
				}
				return []string{"brill", "sorrel"}
			}()})
			shown(s, "e, the tool leaves", 1, "", "")
		})
		t.Run(side.tool+" pick", func(t *testing.T) {
			s := open(t)
			pick := []core.PickAnswer{{Tool: side.tool, Key: "p", Value: side.parent}}
			s.m.setPicks(pick, nil)
			for i, what := range []string{"a pick", "a pick, select", "a pick, take back"} {
				if i > 0 {
					s.press("space")
					if s.m.form != nil {
						s.answer("teal")
					}
				}
				s.counted(what, 1)
				if l, _ := s.m.answerLines(s.m.itemLines(), s.m.list.Picks); strings.Count(plainLines(l), "p = "+side.parent) != 1 || !slices.Equal(s.m.list.Picks, pick) {
					t.Errorf("%s: %q, the picks %+v", what, plainLines(l), s.m.list.Picks)
				}
			}
		})
	}
}

// applyAsks opens a screen where hobb has a question, and its tables are
// <tables>. The plan asks each question with no answer, as core.Plan does.
func applyAsks(t *testing.T, question, tables string) *screen {
	t.Helper()
	s := openScreen(t, repoSide, map[string]string{
		reviewTools:                        strings.Replace(repoFiles[reviewTools], "[tools.hobb]\n", tables, 1),
		"clone/repo/tools/hobb/tools.toml": repoTool("checks", "The check of the file names", "depends = []\n"+question),
		"clone/repo/tools/glim/tools.toml": repoFiles["clone/repo/tools/glim/tools.toml"] + "[questions.hue]\nquestion = \"Which hue?\"\noptional = true\n",
	})
	s.m.plan = func(sd core.Side, list core.List, _ bool) (*core.PlanResult, error) {
		sel := *s.m.state.Sel
		if s.m.selected("glim") {
			sel.Tools = append(slices.Clone(sel.Tools), "glim")
		}
		given := map[string]string{}
		for _, a := range list.Answers {
			given[a.Name] = a.Value
		}
		return &core.PlanResult{Side: sd, Existed: true, Pending: core.Pending(&sel, given, nil), Changes: []core.Change{{Path: sd.EditFile()}}}, nil
	}
	return s
}

// TestCountApplyAnswer: an answer that Apply asked for a tool of the files is a
// change of that tool, one time. It stays when the items change, so the next
// Apply does not ask it again, and it leaves with its tool.
func TestCountApplyAnswer(t *testing.T) {
	const line = "~ hobb answers: hue"
	s := applyAsks(t, "[questions.hue]\nquestion = \"Which hue?\"\n", "[tools.hobb]\n")
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"sorrel"}})
	s.press("r")
	s.run()
	s.press("enter")
	s.answer("teal")
	s.run()
	if body := plainLines(s.m.modal.body); s.title() != "Apply" || !strings.Contains(body, "Write 2 changes?") {
		t.Fatalf("the consent %q: %s", s.title(), body)
	}
	s.press("n", "esc")
	s.counted("the answer of Apply", 2)
	s.answersShown("the answer of Apply", "hobb", line, "teal")

	// Another tool comes and goes.
	s.cursorTo("glim")
	s.press("space")
	s.answer("")
	s.counted("another tool", 3)
	if v := s.m.given()["hobb.hue"]; v != "teal" {
		t.Errorf("another tool: the answer %q", v)
	}
	s.press("r")
	s.run()
	s.press("enter")
	if s.title() != "Apply" || s.m.form != nil {
		t.Errorf("the next Apply: the dialog %q", s.title())
	}
	s.press("n", "esc", "space")
	s.counted("the other tool leaves", 2)
	s.answersShown("the other tool leaves", "hobb", line, "teal")

	// e gives another answer in its place.
	s.cursorTo("hobb")
	s.press("e")
	s.answer("blue")
	s.counted("e", 2)
	s.answersShown("e", "hobb", line, "blue")
	s.m.setItems(nil)
	s.counted("no item", 1)

	// hobb leaves, and comes back.
	s.press("space")
	s.counted("hobb leaves", 1)
	s.answersShown("hobb leaves", "hobb", "", "")
	s.press("space")
	s.counted("hobb comes back", 0)
	s.answersShown("hobb comes back", "hobb", "", "")
}

// TestCountApplyAdded: an answer that Apply asked for a tool that an item adds
// is no change of its own, and leaves with that item.
func TestCountApplyAdded(t *testing.T) {
	s := applyAsks(t, "", "[tools.hobb]\n")
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"glim"}})
	s.press("r")
	s.run()
	s.press("enter")
	s.answer("teal")
	s.run()
	s.press("n", "esc")
	s.counted("the answer of Apply", 1)
	s.answersShown("the answer of Apply", "glim", "+ glim answers: hue", "teal")
	s.cursorTo("glim")
	s.press("space")
	s.counted("glim leaves", 0)
	s.answersShown("glim leaves", "glim", "", "")
}

// TestCountOverride: an answer of e is no change when it is the value of the
// overrides, or the value of the values file below it.
func TestCountOverride(t *testing.T) {
	s := applyAsks(t, "[questions.hue]\nquestion = \"Which hue?\"\n", "[tools.hobb]\nhue = \"red\"\n[overrides.tools.hobb]\nhue = \"over\"\n")
	s.cursorTo("hobb")
	for _, c := range []struct {
		value string
		want  int
	}{{"over", 0}, {"red", 0}, {"blue", 1}, {"red", 0}, {"blue", 1}, {"over", 0}} {
		s.press("e")
		s.answer(c.value)
		s.counted(c.value, c.want)
		line, given := "", ""
		if c.want > 0 {
			line, given = "~ hobb answers: hue", c.value
		}
		s.answersShown(c.value, "hobb", line, given)
	}
}

// TestCountGroupOverride: Apply asks a group that the overrides empty. The
// value of the values file is a good answer: it is no change, and Apply does not
// ask it again.
func TestCountGroupOverride(t *testing.T) {
	s := applyAsks(t, "[questions.hue]\nquestion = \"Which hue?\"\ngroup = \"tint\"\n", "[tools.hobb]\nhue = \"red\"\n[overrides.tools.hobb]\nhue = \"\"\n")
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"sorrel"}})
	s.press("r")
	s.run()
	s.press("enter")
	s.answer("red")
	s.run()
	if s.title() != "Apply" || s.m.form != nil {
		t.Fatalf("after the answer: the dialog %q", s.title())
	}
	s.press("n", "esc")
	s.counted("the value of the file", 1)
	s.answersShown("the value of the file", "hobb", "", "red")
}

// TestCountReplaceAnswer: the new tool of a replace has its answers of e one
// time, and all its answers leave with the replace.
func TestCountReplaceAnswer(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{
		"clone/repo/tools/mott-west/tools.toml": repoFiles["clone/repo/tools/mott-west/tools.toml"] + "[questions.hue]\nquestion = \"Which hue?\"\n",
	})
	s.m.selectHook(core.Item{Kind: core.Replace, Old: "mott-east", New: "mott-west"})
	s.answer("teal")
	s.counted("replace", 1)
	s.m.editAnswers([]core.Answer{{Name: "mott-west.hue", Value: "blue"}})
	s.counted("replace, e", 1)
	s.answersShown("replace, e", "mott-west", "~ mott-west answers: hue", "blue")
	s.m.setItems(nil)
	s.counted("no replace", 0)
	s.answersShown("no replace", "mott-west", "", "")
}

// TestCountSameAnswer: an answer of e that is the answer of the file again is
// no change.
func TestCountSameAnswer(t *testing.T) {
	s := openScreen(t, repoSide, map[string]string{
		reviewTools:                        strings.Replace(repoFiles[reviewTools], "[tools.hobb]\n", "[tools.hobb]\nhue = \"red\"\n", 1),
		"clone/repo/tools/hobb/tools.toml": repoTool("checks", "The check of the file names", "depends = []\n[questions.hue]\nquestion = \"Which hue?\"\n"),
	})
	s.cursorTo("hobb")
	s.press("e")
	s.answer("blue")
	s.counted("another answer", 1)
	s.press("e")
	s.answer("red")
	s.counted("the answer of the file", 0)
	if len(s.m.list.Answers) != 0 {
		t.Errorf("the answers %+v", s.m.list.Answers)
	}
}

// TestCountError: when core refuses the list, each item keeps its line and its
// count, so q asks, and r shows the problem.
func TestCountError(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.m.push(core.Item{Kind: core.AddPack, Names: []string{"kit"}, Projects: []string{"web"}}, core.Item{Kind: core.RemoveTool, Names: []string{"glim"}})
	s.counted("before", 1)
	s.write("repo/.config/bootstrap/repo.toml", "not toml [")
	s.m.setAnswers(nil)
	s.counted("a list that core refuses", 2)
	if got := s.m.changeLines(); plainLines(got[inPacks]) == "" || !strings.HasPrefix(plainLines(got[inTools]), "- glim") {
		t.Errorf("the lines %q and %q", plainLines(got[inPacks]), plainLines(got[inTools]))
	}
	s.m.plan = func(core.Side, core.List, bool) (*core.PlanResult, error) {
		return nil, errors.New("cannot read repo.toml")
	}
	s.press("r")
	s.run()
	if s.title() != "Not possible" {
		t.Errorf("r: the dialog %q", s.title())
	}
	s.press("esc")
	s.counted("after the problem", 2)
}

// TestMacTools: the start screen of mac tui, a tool with its kind, and the
// review of its removal with the note of the kind.
func TestMacTools(t *testing.T) {
	s := openScreen(t, macSide, nil)
	s.golden("mac-start")
	s.press("down", "right")
	s.golden("mac-details")
	s.press("space")
	reviewPlan(s, []string{"mac/macos.toml"}, []target.Planned{
		{Path: ".config/kegger/Kegfile", Kind: report.Changed},
		{Path: ".config/pondview.toml", Kind: report.Removed},
	})
	s.press("r")
	s.run()
	s.golden("mac-review-remove")
}

// TestMacDetected: the package scan proposes a tool, and a package that no
// tool has.
func TestMacDetected(t *testing.T) {
	s := openScreen(t, macSide, nil)
	s.press("tab", "tab")
	s.gave(true)
	s.send(detectMsg{seq: s.m.detSeq, d: &core.Detection{
		State:   s.m.state,
		Tools:   []string{"lomp"},
		Found:   map[string]core.Detected{"lomp": {Result: "match", Evidence: []string{"lomp"}, Message: "installed"}},
		Offers:  []string{"lomp"},
		Unknown: []core.Package{{Via: "keg", Key: "frond"}},
	}})
	s.press("down", "right")
	s.golden("mac-detected-package")
}
