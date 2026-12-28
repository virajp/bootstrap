package tui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/target"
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
// with the plan. It does not run.
func reviewApply(t *testing.T, s *screen) *applyCmd {
	t.Helper()
	s.press("r")
	s.run()
	p := s.m.review.plan
	s.press("enter", "y")
	s.gave(true)
	return &applyCmd{m: s.m, p: p, n: s.m.changes()}
}

// TestApplied: a sync that passes shows the hint next of the catalog, and the
// TUI reads the values file again.
func TestApplied(t *testing.T) {
	s := reviewAdd(t)
	c := reviewApply(t, s)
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
