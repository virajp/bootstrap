package tui

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/repo"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The golden screens of the runs of the TUI: the sync with an empty change list,
// the decision, the migration at the start and the check.

// quits fails when the last message did not end the TUI with the code <code>.
func (s *screen) quits(what string, code fail.Code) {
	s.t.Helper()
	if s.cmd == nil {
		s.t.Errorf("%s: no quit", what)
		return
	}
	if msg, ok := s.cmd().(tea.QuitMsg); !ok || s.m.code != code || s.m.err != nil {
		s.t.Errorf("%s: %T, code %d, error %v; want a quit with code %d", what, msg, s.m.code, s.m.err, code)
	}
}

// ended gives the end of the Apply that the last key started, with the result
// <res>. It does not run Apply.
func (s *screen) ended(res core.ApplyResult) {
	s.t.Helper()
	s.gave(true)
	if s.m.applied == nil {
		s.t.Fatal("no Apply")
	}
	s.send(appliedMsg{c: &applyCmd{m: s.m, p: s.m.review.plan, kind: s.m.review.kind, n: s.m.changes(), ended: true, res: res}})
}

// lists makes each plan the result of <plan>, and gives the lists of the plans.
func (s *screen) lists(plan func(p *core.PlanResult, l core.List) error) *[]core.List {
	var out []core.List
	s.m.plan = func(sd core.Side, l core.List, _ bool) (*core.PlanResult, error) {
		out = append(out, l)
		p := &core.PlanResult{Side: sd, Existed: true}
		return p, plan(p, l)
	}
	return &out
}

// body gives the text of the review.
func (s *screen) body() string { return plainLines(s.m.reviewBody()) }

// TestScreenSync: r with an empty change list shows the files of the sync, and
// enter runs it with no question. A success shows its result.
func TestScreenSync(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	files := []target.Planned{
		{Path: filepath.Join(s.home, "repo/.config/fenn.toml"), Kind: report.New},
		{Path: filepath.Join(s.home, "repo/mott-east.conf"), Kind: report.Changed},
	}
	lists := s.lists(func(p *core.PlanResult, _ core.List) error { p.Files = files; return nil })
	s.press("r")
	s.run()
	s.golden("sync-files")
	if !reflect.DeepEqual(*lists, []core.List{{AskAll: true}}) {
		t.Errorf("the lists %+v", *lists)
	}
	s.press("enter")
	if s.m.modal != nil {
		t.Fatalf("enter: the dialog %q", s.title())
	}
	s.ended(core.ApplyResult{Synced: true})
	s.golden("sync-done")
	s.press("space")
	if s.m.applied != nil || s.m.review != nil {
		t.Error("a key does not go back")
	}

	files = nil
	s.press("r")
	s.run()
	s.golden("sync-no-files")
	s.press("enter")
	s.ended(core.ApplyResult{Code: fail.Other, Synced: true, PutBack: []string{filepath.Join(s.home, "repo/mott-east.conf")}})
	s.golden("sync-failed")
	s.press("space")
	s.gave(false)
	if s.m.code != fail.OK {
		t.Errorf("a failed sync sets the code %d", s.m.code)
	}
}

// TestScreenSyncText: Apply names the sync, and a sync that did not start has no
// sentence on kept changes.
func TestScreenSyncText(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.lists(func(*core.PlanResult, core.List) error { return nil })
	for kind, want := range map[reviewKind]string{ofList: "\nApplying 2 changes ...\n", ofSync: "\nSyncing ...\n", ofMigration: "\nMigrating ...\n"} {
		var out strings.Builder
		// A plan of mac migrate with no change writes nothing, and runs no sync.
		c := &applyCmd{m: s.m, p: &core.PlanResult{Side: s.m.opt.Side, MacMigrate: true}, kind: kind, n: 2, out: &out, errw: &out}
		_ = c.Run()
		if !strings.HasPrefix(out.String(), want) {
			t.Errorf("%d: %q, want %q", kind, out.String(), want)
		}
	}
	s.press("r")
	s.run()
	s.press("enter")
	s.ended(core.ApplyResult{Code: fail.Usage, Err: errors.New("no pick")})
	if got, want := plainLines(s.m.applied.lines), "✗ no pick||Apply stopped before the sync. Press any key to go back."; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

const (
	hobbHue   = "[questions.hue]\nquestion = \"Which hue has each name?\"\n"
	hobbQuest = "clone/repo/tools/hobb/tools.toml"
)

// syncAsks opens a screen whose sync asks the question hue of hobb, then the pick
// of fenn. Each plan with the answers has one file.
func syncAsks(t *testing.T) (*screen, *[]core.List) {
	t.Helper()
	s := openScreen(t, repoSide, map[string]string{hobbQuest: repoTool("checks", "The check of the file names", "depends = []\n"+hobbHue)})
	pick := values.Pick{Owner: "fenn", Key: "defaults.lamp", From: "features.lamp", Candidates: []string{"orrin", "vask"}}
	return s, s.lists(func(p *core.PlanResult, l core.List) error {
		p.Sel = s.m.state.Sel
		if len(l.Answers) == 0 {
			p.Pending = questions.Of(p.Sel.Idx, []string{"hobb"})
			return nil
		}
		p.Changes = []core.Change{{Path: p.EditFile()}}
		if len(l.Picks) == 0 {
			p.Picks = []values.Pick{pick}
		}
		return nil
	})
}

// TestScreenSyncAsks: a sync asks a question and a pick, then asks for the
// consent. Its answers live for this Apply only: after a no, a Cancel, a failure
// of the plan and a failed sync, the next one asks again.
func TestScreenSyncAsks(t *testing.T) {
	s, lists := syncAsks(t)
	first := func() {
		t.Helper()
		if s.m.review == nil {
			s.press("r")
			s.run()
		}
		s.press("enter")
		if s.title() != "Apply · hobb needs 1 value" {
			t.Fatalf("the dialog %q, not the question", s.title())
		}
	}
	dropped := func(what string) {
		t.Helper()
		if s.m.changes() != 0 || !reflect.DeepEqual(s.m.list, core.List{}) || len(s.m.mine)+len(s.m.asked) != 0 {
			t.Errorf("%s: %d changes, the list %+v", what, s.m.changes(), s.m.list)
		}
		if s.m.review != nil && strings.Contains(s.body(), "Answers") {
			t.Errorf("%s: %s", what, s.body())
		}
	}
	s.press("r")
	s.run()
	s.golden("sync-question")
	first()
	s.typeText("teal")
	s.press("enter")
	s.run()
	if s.title() != "Apply · fenn needs 1 pick" {
		t.Fatalf("the dialog %q, not the pick", s.title())
	}
	s.press("ctrl+n", "enter")
	s.run()
	s.golden("sync-answers")
	want := core.List{AskAll: true, Answers: []core.Answer{{Name: "hobb.hue", Value: "teal"}},
		Picks: []core.PickAnswer{{Tool: "fenn", Key: "defaults.lamp", Value: "orrin"}}}
	if got := (*lists)[len(*lists)-1]; !reflect.DeepEqual(got, want) {
		t.Errorf("the list %+v, want %+v", got, want)
	}
	s.press("n")
	dropped("a no")

	first()
	s.typeText("teal")
	s.press("enter")
	s.run()
	s.press("esc")
	if s.m.review != nil {
		t.Error("a Cancel does not close the review")
	}
	dropped("a Cancel")

	first()
	s.typeText("teal")
	s.press("enter")
	s.run()
	plan := s.m.plan
	s.m.plan = func(core.Side, core.List, bool) (*core.PlanResult, error) { return nil, errors.New("no plan") }
	s.press("ctrl+n", "enter")
	s.run()
	if s.title() != "Not possible" {
		t.Errorf("a plan that fails: the dialog %q", s.title())
	}
	s.press("esc")
	dropped("a plan that fails")
	s.m.plan = plan

	first()
	s.typeText("teal")
	s.press("enter")
	s.run()
	s.press("ctrl+n", "enter")
	s.run()
	s.press("y")
	s.ended(core.ApplyResult{Code: fail.Other, Synced: true})
	s.press("space")
	dropped("a failed sync")
	first()
}

// TestScreenSyncOpenPick: with an open pick, the edited file counts as not
// committed from the start, and the review does not say that there is no file.
func TestScreenSyncOpenPick(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.lists(func(p *core.PlanResult, _ core.List) error {
		p.Picks = []values.Pick{{Owner: "fenn", Key: "defaults.lamp", From: "features.lamp", Candidates: []string{"orrin", "vask"}}}
		return nil
	})
	s.press("r")
	s.run()
	if b := s.body(); strings.Contains(b, "No file") || !strings.Contains(b, "The picks of fenn are open. Apply settles them") || !s.m.review.canApply() {
		t.Errorf("committed: %s", b)
	}
	s.write(reviewTools, repoFiles[reviewTools]+"# changed\n")
	s.press("r")
	s.run()
	if b := s.body(); !strings.Contains(b, "|Not committed|! .config/bootstrap/tools.toml") || s.m.review.canApply() {
		t.Errorf("not committed: %s", b)
	}
}

// TestScreenReadAgain: r reads the values again, on the main screen and in the
// review. A problem of the read shows in a dialog, and the old review stays.
func TestScreenReadAgain(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.lists(func(*core.PlanResult, core.List) error { return nil })
	s.write(reviewTools, repoFiles[reviewTools]+"[tools.glim]\n")
	s.press("r")
	s.run()
	if !s.m.state.Selected("glim") {
		t.Error("r on the main screen does not read the values")
	}
	s.write(reviewTools, repoFiles[reviewTools])
	s.press("r")
	s.run()
	if s.m.state.Selected("glim") {
		t.Error("r in the review does not read the values")
	}
	old := s.m.review
	s.write(reviewTools, "not toml [")
	s.press("r")
	s.run()
	if s.title() != "Not possible" || s.m.review != old {
		t.Errorf("a bad file: the dialog %q, the old review %v", s.title(), s.m.review == old)
	}
	s.press("esc")

	// The user adds by hand what the list adds, so the list is empty.
	s = openScreen(t, repoSide, nil)
	lists := s.lists(func(*core.PlanResult, core.List) error { return nil })
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"glim"}})
	s.write(reviewTools, repoFiles[reviewTools]+"[tools.glim]\n[tools.pell]\n")
	s.press("r")
	s.run()
	s.run()
	if n := len(*lists); n != 2 || s.m.review == nil || s.m.review.kind != ofSync || len((*lists)[1].Items) != 0 {
		t.Errorf("a list with no change any more: %d plans, the review %+v", n, s.m.review)
	}
}

// The items of a removal script that stops a plan.
var stopItems = []migrate.Item{
	{Step: "s", ID: "map", File: "maps/east.map", Key: "north", Question: "bootstrap did not write this map. Delete the file?",
		Instruction: "Delete the file when no other program reads it. Keep it when it has your own points."},
	{Step: "s", ID: "log", File: "maps/east.log", Question: "Is this log yours?", Instruction: "Delete the log."},
	{Step: "s", ID: "late", File: "maps/west.map", Question: "Is this map yours?", Instruction: "Delete the map."},
}

// stops makes each plan stop with the items of <stages> in order: a plan stops
// at the first stage that has an item that is not in <gone> or kept. It gives
// only those items.
func (s *screen) stops(gone map[string]bool, stages ...[]migrate.Item) *[]core.List {
	return s.lists(func(p *core.PlanResult, l core.List) error {
		for _, st := range stages {
			for _, it := range st {
				if !gone[it.ID] && !slices.Contains(l.Keep, it.ID) {
					p.Items = append(p.Items, it)
				}
			}
			if p.Stopped() {
				return nil
			}
		}
		p.Changes = []core.Change{{Path: p.EditFile()}}
		return nil
	})
}

// TestScreenDecision: a removal that stops shows its items. k keeps one, and the
// last k plans again with the ids. A new stop shows its new item as open, and a
// change by hand with r ends it.
func TestScreenDecision(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"hobb"}})
	gone := map[string]bool{}
	lists := s.stops(gone, stopItems[:2], stopItems[2:])
	s.press("r")
	s.run()
	s.golden("decision-open")
	s.press("enter")
	s.gave(false)
	if s.m.modal != nil {
		t.Errorf("enter: the dialog %q", s.title())
	}
	s.press("k")
	s.gave(false)
	s.press("down")
	s.golden("decision-one-kept")
	s.press("k")
	s.gave(true)
	s.run()
	if got := (*lists)[1].Keep; !slices.Equal(got, []string{"map", "log"}) {
		t.Errorf("the ids %q", got)
	}
	s.golden("decision-again")
	if s.m.review.item != 2 {
		t.Errorf("the cursor is on the item %d, not on the new one", s.m.review.item)
	}
	gone["late"] = true
	s.press("r")
	s.run()
	s.golden("decision-done")
	if s.m.changes() != 1 || !s.m.review.canApply() {
		t.Errorf("%d changes, Apply %v", s.m.changes(), s.m.review.canApply())
	}

	// A no keeps the marks. An item that opens again stops Apply.
	s.press("enter", "n")
	if n := len(s.m.review.items); n != 2 || s.m.review.open() != 0 {
		t.Fatalf("a no: %d items, %d open", n, s.m.review.open())
	}
	s.press("k")
	s.gave(false)
	if s.m.review.canApply() {
		t.Error("an open item does not stop Apply")
	}
	s.press("k")
	s.gave(true)
	s.run()

	// esc drops the marks, and the list has no id.
	s.press("esc", "r")
	s.run()
	if s.m.review.open() != 2 || len(s.m.list.Keep) != 0 || len((*lists)[len(*lists)-1].Keep) != 0 {
		t.Errorf("after esc: %d open, the ids %q", s.m.review.open(), s.m.list.Keep)
	}
}

// TestScreenDecisionOldCatalog: a plan that stops on kept items only is of a
// catalog that does not know k.
func TestScreenDecisionOldCatalog(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"hobb"}})
	s.lists(func(p *core.PlanResult, _ core.List) error { p.Items = stopItems[:1]; return nil })
	s.press("r")
	s.run()
	s.press("k")
	s.run()
	if b := s.body(); !strings.Contains(b, "Decision · 0 open|") || !strings.Contains(b, "This catalog does not know k. Change the file by hand, then press r.") || s.m.review.canApply() {
		t.Errorf("the review: %s", b)
	}
}

// TestScreenDecisionScroll: the item under the cursor shows, and past the last
// item the review scrolls.
func TestScreenDecisionScroll(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	s.m.push(core.Item{Kind: core.RemoveTool, Names: []string{"hobb"}})
	var items []migrate.Item
	for i := range 12 {
		items = append(items, migrate.Item{ID: itoa(i), File: "f" + itoa(i), Question: "Item " + itoa(i) + "?", Instruction: "Look."})
	}
	s.stops(nil, items)
	s.press("r")
	s.run()
	shows := func(text string) bool {
		return slices.ContainsFunc(s.m.reviewScreen(), func(l line) bool { return strings.Contains(l.plain(), text) })
	}
	for i := range items {
		if !shows("Item " + itoa(i) + "?") {
			t.Errorf("the item %d does not show", i)
		}
		s.press("down")
	}
	for range 20 {
		s.press("down")
	}
	if !shows("Back") {
		t.Error("the end of the review does not show")
	}
	for range items {
		s.press("up")
	}
	for range 40 {
		s.press("up")
	}
	if !shows("Review · ") {
		t.Error("the start of the review does not show")
	}
}

// openMigration opens the side <mac> with a step that did not run, on the old
// format. Each plan is <plan>.
func openMigration(t *testing.T, mac bool, plan func(s *screen, p *core.PlanResult, l core.List) error) (*screen, *[]core.List) {
	t.Helper()
	files := map[string]string{
		"repo/.config/bootstrap/repo.toml": strings.Replace(repoFiles["repo/.config/bootstrap/repo.toml"], "format = 4", "format = 3", 1),
		hobbQuest:                          repoTool("checks", "The check of the file names", "depends = []\n"+hobbHue),
	}
	if mac {
		files = map[string]string{"mac/macos.toml": strings.Replace(macFiles["mac/macos.toml"], "format = 4", "format = 3", 1)}
	}
	s := newScreen(t, mac, files)
	s.m.opt.Migrate = true
	lists := s.lists(func(p *core.PlanResult, l core.List) error { p.MacMigrate = mac; return plan(s, p, l) })
	s.send(tea.WindowSizeMsg{Width: screenW, Height: screenH})
	return s, lists
}

// migrated writes the new format of the side.
func (s *screen) migrated() {
	if s.m.opt.Side.Mac {
		s.write("mac/macos.toml", macFiles["mac/macos.toml"])
		return
	}
	s.write("repo/.config/bootstrap/repo.toml", repoFiles["repo/.config/bootstrap/repo.toml"])
}

// oldFiles is a plan of a migration that writes the edited file.
func oldFiles(s *screen, p *core.PlanResult, _ core.List) error {
	p.Changes = []core.Change{{Path: p.EditFile()}}
	if !p.Mac {
		p.Changes = append(p.Changes, core.Change{Path: filepath.Join(s.home, "repo/.config/bootstrap/repo.toml")})
		p.Files = []target.Planned{{Path: filepath.Join(s.home, "repo/.config/fenn.toml"), Kind: report.New}}
	}
	return nil
}

// TestScreenMigration: the dialog, the review, the consent and the result of a
// migration on the repo side, then the main screen with the new values.
func TestScreenMigration(t *testing.T) {
	s, lists := openMigration(t, repoSide, oldFiles)
	s.golden("migration-dialog")
	s.press("y")
	s.run()
	s.golden("migration-review")
	if !reflect.DeepEqual(*lists, []core.List{{Init: true, AskAll: true}}) {
		t.Errorf("the lists %+v", *lists)
	}
	s.press("enter")
	s.golden("migration-write")
	s.press("n")
	if s.m.modal != nil || s.m.review == nil {
		t.Fatal("a no does not go back to the review")
	}
	s.press("enter", "y")
	// The migration leaves a change that is not committed.
	s.migrated()
	s.ended(core.ApplyResult{Synced: true})
	s.golden("migration-done")
	s.press("space")
	s.gave(false)
	if s.m.state == nil || s.m.modal != nil || s.m.readOnly || !strings.Contains(plainLines(s.m.screen()), "Core") {
		t.Errorf("after a key: the state %v, the dialog %q", s.m.state != nil, s.title())
	}
	s.press("q")
	s.quits("q on the main screen", fail.OK)
}

// TestScreenMigrationMac: the Mac side runs no sync, and r then opens it. A
// failure ends the TUI with the code of the Apply.
func TestScreenMigrationMac(t *testing.T) {
	s, _ := openMigration(t, macSide, oldFiles)
	s.golden("migration-mac-dialog")
	s.press("y")
	s.run()
	s.golden("migration-mac-review")
	s.press("enter", "y")
	s.migrated()
	s.ended(core.ApplyResult{})
	s.golden("migration-mac-done")
	s.press("r")
	s.gave(true)
	if s.title() != "Planning ..." || s.m.applied != nil {
		t.Errorf("r: the dialog %q, the result %v", s.title(), s.m.applied != nil)
	}

	s, _ = openMigration(t, macSide, oldFiles)
	s.press("y")
	s.run()
	s.press("enter", "y")
	s.ended(core.ApplyResult{Code: fail.Usage, Err: errors.New("cannot write macos.toml")})
	s.golden("migration-mac-failed")
	s.press("r")
	s.quits("a key after a failure", fail.Usage)
}

// TestScreenMigrationAsks: with no state, the forms take the questions, the
// manifests and the values from the plan. A Cancel goes back to the review with
// no answer.
func TestScreenMigrationAsks(t *testing.T) {
	s, lists := openMigration(t, repoSide, func(s *screen, p *core.PlanResult, l core.List) error {
		// The selection of the plan is of the migrated values.
		old, err := os.ReadFile(filepath.Join(s.home, "repo/.config/bootstrap/repo.toml"))
		if err != nil {
			return err
		}
		s.migrated()
		p.Sel, err = core.SelectionOf(p.Side, p.Values, p.Values)
		s.write("repo/.config/bootstrap/repo.toml", string(old))
		if err != nil {
			return err
		}
		if len(l.Answers) == 0 {
			p.Pending = questions.Of(p.Sel.Idx, []string{"hobb"})
			return nil
		}
		if len(l.Picks) == 0 {
			p.Picks = []values.Pick{{Owner: "fenn", Key: "defaults.lamp", From: "features.lamp", Candidates: []string{"orrin", "vask"}}}
		}
		return oldFiles(s, p, l)
	})
	s.press("y")
	s.run()
	s.press("enter")
	s.typeText("teal")
	s.press("enter")
	s.run()
	if s.title() != "Apply · fenn needs 1 pick" {
		t.Fatalf("the dialog %q", s.title())
	}
	s.press("esc")
	s.gave(false)
	if s.m.review == nil || s.m.modal != nil || strings.Contains(s.body(), "Answers") || len(s.m.review.plan.Pending) != 1 {
		t.Fatalf("a Cancel: %s", s.body())
	}
	s.press("enter")
	s.typeText("teal")
	s.press("enter")
	s.run()
	s.press("ctrl+n", "enter")
	s.run()
	if b := s.body(); !strings.Contains(b, "|Answers|~ hobb") || !strings.Contains(b, "defaults.lamp = orrin") || !strings.Contains(plainLines(s.m.modal.body), "Write the migration? [y/N]") {
		t.Errorf("the consent: %s", b)
	}
	if l := (*lists)[len(*lists)-1]; !l.Init || !l.AskAll || len(l.Answers) != 1 || len(l.Picks) != 1 {
		t.Errorf("the list %+v", l)
	}
	s.press("y")
	s.ended(core.ApplyResult{Code: fail.Other, Synced: true, PutBack: []string{s.m.opt.Side.EditFile()}})
	if got := plainLines(s.m.applied.lines); !strings.HasSuffix(got, "The sync failed. Press any key to quit.") {
		t.Errorf("a failed sync: %q", got)
	}
	s.press("space")
	s.quits("a key after a failed sync", fail.Other)
}

// TestScreenMigrationDecision: a step that stops has no selection. r plans again
// without a read of the values, which have the old format.
func TestScreenMigrationDecision(t *testing.T) {
	gone := map[string]bool{}
	s, _ := openMigration(t, repoSide, oldFiles)
	lists := s.stops(gone, stopItems[:1])
	s.press("y")
	s.run()
	if b := s.body(); !strings.HasPrefix(b, "Review · migration||Decision · 1 open|[ ] ") {
		t.Errorf("the review: %s", b)
	}
	s.press("r")
	s.run()
	if s.m.modal != nil || s.m.state != nil || len(*lists) != 2 {
		t.Errorf("r: the dialog %q, %d plans", s.title(), len(*lists))
	}
	s.press("k")
	s.run()
	if l := (*lists)[2]; !l.Init || !slices.Equal(l.Keep, []string{"map"}) || !s.m.review.canApply() {
		t.Errorf("k: the list %+v, Apply %v", l, s.m.review.canApply())
	}

	// A later plan that fails closes to the old review.
	s.m.plan = func(core.Side, core.List, bool) (*core.PlanResult, error) { return nil, errors.New("no plan") }
	s.press("r")
	s.run()
	if s.title() != "Not possible" || s.m.review == nil {
		t.Errorf("a later plan that fails: the dialog %q", s.title())
	}
	s.press("space")
	s.gave(false)
	if s.m.review == nil || s.m.modal != nil {
		t.Error("a key does not go back to the review")
	}
}

// TestScreenMigrationQuit: each quit of the migration, with its code.
func TestScreenMigrationQuit(t *testing.T) {
	for _, k := range []string{"n", "esc", "enter", "q", "ctrl+c"} {
		s, _ := openMigration(t, repoSide, oldFiles)
		s.press(k)
		s.quits(k+" in the dialog", fail.OK)
	}
	for _, k := range []string{"esc", "q", "ctrl+c"} {
		s, _ := openMigration(t, repoSide, oldFiles)
		s.press("y")
		s.run()
		s.press(k)
		s.quits(k+" in the review", fail.OK)
	}
	s, _ := openMigration(t, repoSide, func(*screen, *core.PlanResult, core.List) error {
		return &core.Problem{Code: fail.Usage, Msg: "step 4 failed"}
	})
	s.press("y")
	s.run()
	s.gave(false)
	if !strings.Contains(plainLines(s.m.modal.body), "step 4 failed") {
		t.Errorf("the first plan fails: %s", plainLines(s.m.modal.body))
	}
	s.press("space")
	s.quits("the first plan fails", fail.Usage)

	// The code 4 and a failed feature script are a success.
	for _, res := range []core.ApplyResult{{Code: fail.Terminal, Synced: true}, {Code: fail.Other, Synced: true, Feature: true}} {
		s, _ := openMigration(t, repoSide, oldFiles)
		s.press("y")
		s.run()
		s.press("enter", "y")
		s.migrated()
		s.ended(res)
		s.press("space")
		s.gave(false)
		if s.m.state == nil || s.m.code != fail.OK {
			t.Errorf("%+v: the state %v, code %d", res, s.m.state != nil, s.m.code)
		}
	}

	// Values that do not read after the migration end the TUI.
	s, _ = openMigration(t, repoSide, oldFiles)
	s.press("y")
	s.run()
	s.press("enter", "y")
	s.ended(core.ApplyResult{Synced: true})
	s.press("space")
	s.press("space")
	s.quits("values that do not read", fail.Usage)
}

// The results of a check of the repo side.
var (
	checkPassed = core.CheckResult{Stages: []repo.Stage{
		{Name: "values", Status: repo.StagePass}, {Name: "templates", Status: repo.StagePass}, {Name: "projects", Status: repo.StagePass}}}
	checkFailed = core.CheckResult{Code: fail.Usage,
		Warnings: []string{"pell is not selectable - remove [tools.pell] from .config/bootstrap/tools.toml; a tool that needs it selects it"},
		Loose:    []repo.Finding{{Severity: repo.SevWarning, Message: "the folder apps/web is not there"}},
		Stages: []repo.Stage{
			{Name: "values", Status: repo.StageFail, Findings: []repo.Finding{
				{Code: fail.Usage, Severity: repo.SevError, Message: "hue of hobb in .config/bootstrap/tools.toml is not a text", Path: ".config/bootstrap/tools.toml"},
				{Code: fail.Usage, Severity: repo.SevError, Message: "fenn has no branch"},
			}},
			{Name: "templates", Status: repo.StageSkipped},
			{Name: "projects", Status: repo.StagePass, Findings: []repo.Finding{{Severity: repo.SevWarning, Message: "apps/api is no project"}}},
		}}
)

// checks opens the side and makes each check give <res>.
func (s *screen) checks(res core.CheckResult) *int {
	n := 0
	s.m.check = func(core.Side, bool) core.CheckResult { n++; return res }
	return &n
}

// TestScreenCheck: the check of the repo side that passes and that fails, also
// with a change on the list.
func TestScreenCheck(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	n := s.checks(checkPassed)
	s.press("c")
	s.golden("check-running")
	// The dialog takes no key but ctrl+c, so no plan and no other check starts.
	for _, k := range []string{"c", "r", "esc", "q", "enter", "space"} {
		s.send(keyOf(t, k))
		s.gave(false)
		if s.title() != "Checking ..." || s.m.planning {
			t.Fatalf("%s: the dialog %q", k, s.title())
		}
	}
	s.press("ctrl+c")
	s.quits("ctrl+c", fail.OK)
	s.press("esc")
	s.send(checkMsg{res: s.m.check(s.m.opt.Side, false)})
	s.golden("check-passed")
	s.press("r")
	s.gave(false)
	s.press("c")
	s.run()
	if *n != 2 || s.m.checked == nil {
		t.Errorf("c again: %d checks", *n)
	}
	s.press("esc")
	if s.m.checked != nil {
		t.Error("esc does not go back")
	}

	s.checks(checkFailed)
	s.press("c")
	s.run()
	s.golden("check-failed")
	s.press("esc")
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"glim"}})
	s.press("c")
	s.run()
	s.golden("check-with-changes")
}

// TestScreenCheckMac: the check of the Mac shows the lines of the dry run.
func TestScreenCheckMac(t *testing.T) {
	var lines []string
	for i := range 24 {
		lines = append(lines, "  would write ~/.config/kegger/file"+itoa(i))
	}
	s := openScreen(t, macSide, nil)
	s.checks(core.CheckResult{Lines: lines})
	s.press("c")
	s.run()
	s.golden("check-mac-passed")
	for range 40 {
		s.press("down")
	}
	if last := s.m.checkScreen(); !strings.Contains(last[len(last)-3].plain(), "file23") {
		t.Errorf("the last line %q", last[len(last)-3].plain())
	}
	s.press("esc")
	s.checks(core.CheckResult{Code: fail.Usage, Lines: []string{"✗ macos.toml has format = 2 - run bootstrap mac migrate"}, Warnings: []string{"kegger is not selectable"}})
	s.press("c")
	s.run()
	s.golden("check-mac-failed")
	s.press("esc")
	s.m.push(core.Item{Kind: core.AddTool, Names: []string{"lomp"}})
	s.press("c")
	s.run()
	s.golden("check-mac-with-changes")
}

// TestScreenCheckKeys: in a search c is text, and in read-only mode it works.
func TestScreenCheckKeys(t *testing.T) {
	s := openScreen(t, repoSide, nil)
	n := s.checks(checkPassed)
	s.press("/", "c")
	s.gave(false)
	if s.m.query != "c" || s.m.checking {
		t.Errorf("a search: the text %q", s.m.query)
	}
	s.press("esc")
	s.m.readOnly = true
	s.press("r")
	s.gave(false)
	s.press("c")
	s.run()
	if *n != 1 || s.m.checked == nil {
		t.Errorf("read-only: %d checks", *n)
	}
}

// TestScreenKeyLine: the key line of each tab has each of its keys in 100
// columns, with an empty list, with a change and in read-only mode.
func TestScreenKeyLine(t *testing.T) {
	for _, mac := range []bool{repoSide, macSide} {
		s := openScreen(t, mac, nil)
		tool := "glim"
		if mac {
			tool = "lomp"
		}
		for _, state := range []string{"r sync", "r apply", "read-only"} {
			switch state {
			case "r apply":
				s.m.push(core.Item{Kind: core.AddTool, Names: []string{tool}})
			case "read-only":
				s.m.readOnly = true
			}
			for _, i := range s.m.order {
				name := tabNames[i]
				s.m.cur = i
				l := s.m.screen()
				got := strings.TrimRight(l[len(l)-1].plain(), " ")
				if len([]rune(got)) > screenW || strings.Contains(got, "…") || !strings.HasPrefix(got, " "+state+"  ") ||
					!strings.Contains(got, "  c check  ") || !strings.HasSuffix(got, "  q quit") {
					t.Errorf("mac %v, %s, %s: %d columns: %q", mac, name, state, len([]rune(got)), got)
				}
			}
		}
	}
}
