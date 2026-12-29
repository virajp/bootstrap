package tui

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The review and Apply (screen 8 of the design): a full screen with one line
// for each change of the list (a pack is one line), the files of the dry
// run of core.Plan, the dirty targets of the clean-target rule, and Apply.
// Apply asks the questions with no answer and the picks that need one,
// releases the terminal, and calls core.Apply, so the output of the sync goes
// to the terminal. A plan that stopped for a decision has no Apply until no item
// is open (decision.go). With an empty change list, the review is of the sync
// (D10), and at the start it can be of a migration (migration.go).

// next gives the next command after a sync of the repo side that passes
// (D12 b): the hint next of the catalog, else "", and then the review shows
// no Next line (D7).
func (m *Model) next() string {
	if s := m.sel(); s != nil && s.Idx != nil {
		if h, ok := s.Idx.Hint("next"); ok {
			return h
		}
	}
	return ""
}

// sel gives the selection of the files, or during the migration the one of the
// plan, or nil.
func (m *Model) sel() *core.Selected {
	if m.state != nil {
		return m.state.Sel
	}
	if m.review != nil {
		return m.review.plan.Sel
	}
	return nil
}

// The review screen.
const (
	filesMax = 6  // The files that show before f.
	opW      = 7  // The column of the kind of a file.
	chgW     = 18 // The column of the name of a change.
)

// reviewKind is what the review is of.
type reviewKind int

const (
	ofList      reviewKind = iota // The change list.
	ofSync                        // The sync, with an empty change list (D10).
	ofMigration                   // The migration at the start (D18).
)

// review is the state of the review screen.
type review struct {
	kind  reviewKind
	plan  *core.PlanResult
	dirty []string
	all   bool // f: each file shows.
	top   int  // The first body line that shows.
	// picks are the picks that the section Answers shows: the ones of the
	// change list, and after the questions of the picks also their answers.
	picks []core.PickAnswer
	// answers are the answers of this Apply of a sync or of a migration. The
	// ones of the change list are in m.list.
	answers []core.Answer
	// back is the review from before the questions of this Apply, or nil. The
	// plan then has answers that live for this Apply only: the picks, and also
	// the other answers of a sync or of a migration.
	back *review
	// items are the items of the section Decision, item is the one under the
	// cursor, and itemAt has the first line of each item and the line after the
	// last one. noKeep tells that the plan stopped again on kept items only: the
	// catalog is older than the kept answers.
	items  []decision
	item   int
	itemAt []int
	noKeep bool
}

// newReview gives the review of the plan <p> with the picks <picks>. A stopped
// plan writes nothing, so it has no dirty target. With an open pick, Apply
// writes the edited file, so it counts from the start.
func newReview(p *core.PlanResult, picks []core.PickAnswer) *review {
	r := &review{plan: p, picks: picks}
	if !p.Stopped() {
		var more []string
		if len(p.OpenPicks()) > 0 {
			more = []string{p.EditFile()}
		}
		r.dirty = p.DirtyFor(false, more...)
	}
	return r
}

// nextReview gives the review of the plan <p>, which follows the review <r>: the
// same kind, the same list of files and the kept items.
func (m *Model) nextReview(r *review, p *core.PlanResult) *review {
	var picks []core.PickAnswer
	if r.kind == ofList {
		picks = m.list.Picks
	}
	next := newReview(p, picks)
	next.kind, next.all = r.kind, r.all
	next.setItems(r)
	return next
}

// canApply tells if Apply is on: no target is dirty, no step stopped the plan,
// and no item is open.
func (r *review) canApply() bool {
	return len(r.dirty) == 0 && !r.plan.Stopped() && r.open() == 0
}

// applied is the end of an Apply: the lines of its result, which show in
// place of the screen until a key.
type applied struct {
	lines []line
	quit  bool // The key ends the TUI: a migration failed.
	sync  bool // The key r opens the review of the sync: the Mac migrated.
}

// planOf plans the change list <list> of the side <sd> with core.Plan. The
// output of a dry run that fails is the message of its problem.
func planOf(sd core.Side, list core.List, noBootstrap bool) (*core.PlanResult, error) {
	var out bytes.Buffer
	p, err := core.Plan(sd, list, core.Options{NoBootstrap: noBootstrap, Stdout: &out, Stderr: &out})
	if err != nil && err.Error() == "" {
		msg := strings.TrimSpace(stripStyle(out.String()))
		if msg == "" {
			msg = fmt.Sprintf("the dry run of the sync failed with exit code %d", fail.CodeOf(err))
		}
		err = &core.Problem{Code: fail.CodeOf(err), Msg: msg}
	}
	return p, err
}

// planMsg is the end of core.Plan: the plan, or its problem, and the step
// that takes the plan. state is the state of the values, when the plan read them
// again, else nil.
type planMsg struct {
	state *core.State
	p     *core.PlanResult
	err   error
	then  func(m *Model, p *core.PlanResult) tea.Cmd
}

// startPlan plans the list <list> in the background, and shows the dialog
// "Planning ..." with a spinner until the plan is done. Then <then> takes
// the plan. With <read>, it first reads the values again, because the user can
// edit them by hand. A problem of core shows in a dialog, and the change list
// stays (D13 b). The dialog takes no key but ctrl+c, which quits.
func (m *Model) startPlan(list core.List, read bool, then func(m *Model, p *core.PlanResult) tea.Cmd) tea.Cmd {
	m.planning = true
	m.modal = m.waitModal("Planning ...", m.planningBody())
	plan, sd, nb := m.plan, m.opt.Side, m.opt.NoBootstrap
	return func() tea.Msg {
		msg := planMsg{then: then}
		if read {
			if msg.state, msg.err = core.Open(sd); msg.err != nil {
				return msg
			}
		}
		msg.p, msg.err = plan(sd, list, nb)
		return msg
	}
}

// planningBody gives the body of the dialog "Planning ...", with the frame
// of the spinner of the tick.
func (m *Model) planningBody() []line {
	f := []rune(spinFrames)
	return []line{{styled(string(f[m.tick%len(f)])+" Running the dry run of the sync", stPlain)}}
}

// planned takes the end of core.Plan. After a problem, the old review shows
// again with no answer of its Apply. With no review of the migration yet, a key
// ends the TUI.
func (m *Model) planned(msg planMsg) tea.Cmd {
	m.planning, m.modal = false, nil
	if msg.err != nil {
		switch {
		case m.review != nil && m.review.back != nil:
			m.review = m.review.back
		case m.review == nil && m.migrating():
			m.modal = m.endModal(msg.err)
			return nil
		}
		m.modal = errModal(msg.err)
		return nil
	}
	if msg.state != nil {
		m.state = msg.state
		m.readAfter()
		m.mergeAnswers()
		m.pruneKeys()
		m.pruneConfig()
		m.syncEdits()
		m.refreshAll()
	}
	return msg.then(m, msg.p)
}

// openReview plans the change list, or the sync when the list is empty, and
// shows the review.
func (m *Model) openReview() tea.Cmd { return m.planAgain(&review{}, true) }

// planAgain plans again for the review <old> with its kept items, and shows the
// new review. The count of the changes tells if it is the review of the list or
// of the sync. With <read>, the values are read again first, but not in a
// migration: core.Open refuses the old format, and core.Plan reads the files.
func (m *Model) planAgain(old *review, read bool) tea.Cmd {
	r := *old
	if r.kind != ofMigration {
		r.kind = ofList
		if m.changes() == 0 {
			r.kind = ofSync
		}
	}
	return m.startPlan(m.planList(&r), read && r.kind != ofMigration, func(m *Model, p *core.PlanResult) tea.Cmd {
		if r.kind != ofMigration && (m.changes() == 0) != (r.kind == ofSync) {
			// The values that the plan read changed the count.
			return m.planAgain(old, false)
		}
		m.review = m.nextReview(&r, p)
		m.showItem()
		return nil
	})
}

// planList gives the list that the review <r> plans, with no answer of its
// Apply.
func (m *Model) planList(r *review) core.List {
	list := m.list
	if r.kind != ofList {
		list = core.List{AskAll: true, Init: r.kind == ofMigration}
	}
	for _, it := range r.items {
		if it.kept {
			list.Keep = append(list.Keep, it.ID)
		}
	}
	return list
}

// reviewKey handles a key of the review.
func (m *Model) reviewKey(k tea.KeyPressMsg) tea.Cmd {
	r := m.review
	switch k.String() {
	case "esc", "q":
		if r.kind == ofMigration {
			return tea.Quit
		}
		m.review = nil
	case "ctrl+c":
		return m.quit()
	case "enter":
		return m.apply()
	case "k":
		return m.keep()
	case "r":
		return m.planAgain(r, true)
	case "f":
		if len(m.planLines()) > filesMax {
			r.all = !r.all
			r.top = 0
		}
	case "up":
		if m.moveItem(-1) {
			break
		}
		r.top = max(r.top-1, 0)
	case "down":
		if m.moveItem(1) {
			break
		}
		r.top = min(r.top+1, max(len(m.reviewBody())-m.reviewH(), 0))
	}
	return nil
}

// apply asks the questions with no answer, one form for each tool in the
// order of the tools, and plans again with the answers. Then it does the same
// one time for the picks (applyPicks), and applies the plan after the consent.
// The answers of the change list go on it. The ones of a sync or of a migration
// live for this Apply only. Cancel in a form stops Apply and keeps the change
// list (D6). A dirty target and an open item refuse Apply (D10 e, D23).
func (m *Model) apply() tea.Cmd {
	r := m.review
	if !r.canApply() {
		return nil
	}
	if len(r.plan.Pending) == 0 {
		return m.applyPicks()
	}
	given := r.answers
	return m.askEach(byTool(r.plan.Pending),
		func(tool string, n int) string { return "Apply · " + tool + " needs " + plural(n, "value") },
		func(m *Model, a []core.Answer) {
			if r.kind == ofList {
				m.setAnswers(a)
				return
			}
			given = withAnswers(given, a)
		},
		func(m *Model) tea.Cmd {
			list := m.planList(r)
			if r.kind != ofList {
				list.Answers = given
			}
			return m.startPlan(list, false, func(m *Model, p *core.PlanResult) tea.Cmd {
				next := m.nextReview(r, p)
				m.review = next
				if r.kind != ofList && next.canApply() {
					next.answers, next.back = given, r.before()
				}
				return m.apply()
			})
		},
		stopApply)
}

// before gives the review from before the questions of the Apply of <r>.
func (r *review) before() *review {
	if r.back != nil {
		return r.back
	}
	return r
}

// stopApply is the Cancel of a form of Apply: the main screen shows, and the
// change list stays. In a migration, its review shows with no answer.
func stopApply(m *Model) tea.Cmd {
	if m.review.kind == ofMigration {
		m.review = m.review.before()
		return nil
	}
	m.review = nil
	return nil
}

// applyPicks asks the picks of the plan that need an answer, one form for each
// owner, clears each wrong pick with no new answer, plans again with the
// answers, and asks for the consent. It asks each pick one time: an empty
// answer means no pick. The answers go into the plan and the review, not into
// the change list, so an Apply that writes nothing leaves the list as it was
// (D12).
func (m *Model) applyPicks() tea.Cmd {
	r := m.review
	open := r.plan.OpenPicks()
	ask, _ := core.SplitPicks(open)
	return m.askPicks(byOwner(ask), nil, func(m *Model, given []core.PickAnswer) tea.Cmd {
		answers := core.PickAnswers(open, given)
		if len(answers) == 0 {
			return m.consent(r)
		}
		list := m.planList(r)
		if r.kind != ofList {
			list.Answers = r.answers
		}
		list.Picks = withPicks(list.Picks, answers)
		return m.startPlan(list, false, func(m *Model, p *core.PlanResult) tea.Cmd {
			next := m.nextReview(r, p)
			m.review = next
			if !next.canApply() {
				return nil
			}
			next.picks, next.answers, next.back = list.Picks, r.answers, r.before()
			return m.consent(next)
		})
	}, stopApply)
}

// consent asks before Apply writes the plan of <r>. A sync with no answer writes
// only what bootstrap sync writes, so it starts with no question (D10).
func (m *Model) consent(r *review) tea.Cmd {
	if r.kind == ofSync && len(r.answers)+len(r.picks) == 0 {
		return m.runApply(r.plan)
	}
	m.modal = m.writeModal(r.plan)
	return nil
}

// writeModal asks "Write <n> changes? [y/N]" before Apply writes, as the
// consent of the CLI (D23): y applies the plan <p>, and any other key goes
// back to the review with the change list kept, and with the plan from before
// the questions of this Apply.
func (m *Model) writeModal(p *core.PlanResult) *modal {
	what := plural(m.changes(), "change")
	switch m.review.kind {
	case ofSync:
		what = "the answers"
	case ofMigration:
		what = "the migration"
	}
	return &modal{
		title: "Apply",
		width: 50,
		body:  []line{{text("Write " + what + "? [y/N]")}},
		keys:  "y write  any other key goes back",
		onKey: func(m *Model, k tea.KeyPressMsg) tea.Cmd {
			m.modal = nil
			if k.String() == "y" {
				return m.runApply(p)
			}
			m.review = m.review.before()
			return nil
		},
	}
}

// applyCmd is core.Apply as a command of tea.Exec: the TUI releases the
// terminal while it runs, so the script before the writes, the sync and its
// output write to the terminal (D12 c).
type applyCmd struct {
	m         *Model
	p         *core.PlanResult
	kind      reviewKind
	n         int // The count of the changes of the list.
	out, errw io.Writer
	res       core.ApplyResult
	ended     bool // core.Apply ended, so res is its result.
}

func (c *applyCmd) SetStdin(io.Reader)    {}
func (c *applyCmd) SetStdout(w io.Writer) { c.out = w }
func (c *applyCmd) SetStderr(w io.Writer) { c.errw = w }

// Run applies the plan, and prints each step before the sync.
func (c *applyCmd) Run() error {
	sd := c.m.opt.Side
	what := "Applying " + plural(c.n, "change")
	switch c.kind {
	case ofSync:
		what = "Syncing"
	case ofMigration:
		what = "Migrating"
	}
	_, _ = fmt.Fprintf(c.out, "\n%s ...\n", what)
	opt := core.Options{NoBootstrap: c.m.opt.NoBootstrap, Stdout: c.out, Stderr: c.errw, Step: func(s core.Step) {
		switch s.Kind {
		case core.Ran:
			_, _ = c.errw.Write(s.Stderr)
			_, _ = fmt.Fprintf(c.out, "  ✓ ran %s\n", showText(s.Path))
		case core.Wrote:
			_, _ = fmt.Fprintf(c.out, "  ✓ wrote %s\n", showText(sd.Show(s.Path)))
		case core.Removed:
			_, _ = fmt.Fprintf(c.out, "  ✓ removed %s\n", showText(sd.Show(s.Path)))
		case core.Moved:
			_, _ = fmt.Fprintf(c.out, "  ✓ moved %s to %s\n", showText(sd.Show(s.Path)), showText(sd.Show(s.To)))
		}
	}}
	c.res = core.Apply(c.p, opt)
	c.ended = true
	return nil
}

// appliedMsg is the end of core.Apply.
type appliedMsg struct {
	c   *applyCmd
	err error
}

// runApply applies the plan <p> with the terminal released.
func (m *Model) runApply(p *core.PlanResult) tea.Cmd {
	c := &applyCmd{m: m, p: p, kind: m.review.kind, n: m.changes()}
	// An empty result leaves the alternate screen before the terminal is
	// released, so the output of the sync stays in the main buffer.
	m.applied = &applied{}
	return tea.Exec(c, func(err error) tea.Msg { return appliedMsg{c: c, err: err} })
}

// afterApply shows the result of Apply (D16). After a sync that passes, and
// after one where only feature scripts failed, the change list is empty and the
// TUI reads the values file again. After each other result, the change list
// stays: Apply stopped before the sync, or the sync failed and core.Apply put
// the files back, or could not. A migration that failed ends the TUI after a key,
// because there are no values that it can read (D18).
func (m *Model) afterApply(msg appliedMsg) {
	next := m.next() // Before the review goes: a migration has no other selection.
	m.review = nil
	sd, res := m.opt.Side, msg.c.res
	sync := core.CmdName(sd.Mac, "sync")
	var out []line
	failed := func(s string) {
		for _, l := range strings.Split(s, "\n") {
			out = append(out, line{styled("  ✗ ", stRemove), text(l)})
		}
	}
	outcomes := func() {
		for _, o := range res.Outcomes {
			// The error of a feature script has the kind Script.
			if o.Kind == report.Failed || o.Feature {
				failed(o.Path + ": " + o.Text)
			}
		}
	}
	kept := ""
	if msg.c.kind == ofList {
		kept = " Your " + plural(m.changes(), "change") + " are kept."
		if m.changes() == 1 {
			kept = " Your 1 change is kept."
		}
	}
	migration := msg.c.kind == ofMigration
	// The migration of the Mac runs no sync.
	noSync := migration && sd.Mac && msg.c.ended && res.Err == nil && res.Code == fail.OK && !res.Synced
	if msg.err != nil {
		// Apply did not start, or the terminal did not come back after it.
		failed(msg.err.Error())
	}
	end, written := "", false
	switch {
	case noSync:
		written = true
		out = append(out, line{styled("  ✓ ", stSel), text("migrated")})
	case !msg.c.ended || !res.Synced:
		if res.Err != nil {
			failed(res.Err.Error())
		}
		end = "Apply stopped before the sync." + kept
		if migration && sd.Mac {
			end = "The migration failed."
		}
	case res.Err != nil:
		failed(res.Err.Error())
		end = "The sync failed, and a file did not go back." + kept
	case res.Code == fail.OK || res.Code == fail.Terminal:
		written = true
		out = append(out, line{styled("  ✓ ", stSel), text(sync + ": done")})
		if res.Code == fail.Terminal {
			outcomes()
		}
	default:
		failed(fmt.Sprintf("%s: exit code %d", sync, res.Code))
		if res.Feature {
			written = true
			outcomes()
			end = "Your changes are written, but a script failed."
			break
		}
		for _, f := range res.PutBack {
			out = append(out, line{styled("  ↺ ", stLock), text("put " + sd.Show(f) + " back as it was before Apply")})
		}
		end = "The sync failed." + kept
	}
	out = append(out, line{})
	quit := migration && !written
	switch {
	case quit:
		m.code = failCode(res.Code)
		out = append(out, line{styled(end+" Press any key to quit.", stLock)})
	case end != "":
		out = append(out, line{styled(end+" Press any key to go back.", stLock)})
	case noSync:
		out = append(out, line{styled("Press r to sync.", stSel), styled(" Any other key goes back.", stDim)})
	default:
		if !sd.Mac && next != "" {
			out = append(out, line{styled("Next: "+next, stDim)}, line{})
		}
		out = append(out, line{styled("Done. Press any key to go back.", stSel)})
	}
	m.applied = &applied{lines: out, quit: quit, sync: noSync}
	if !written {
		return
	}

	st, err := core.Open(sd)
	if err != nil {
		m.modal = errModal(err)
		if migration {
			m.modal = m.endModal(err)
		}
		return
	}
	m.state, m.at, m.eff = st, nil, nil
	m.effs, m.effsBad = nil, false
	m.list = core.List{}
	m.mine, m.asked, m.edits, m.unlinked = nil, nil, nil, nil
	// The detection was of the old values file.
	m.det, m.accepted = nil, nil
	if m.cur == detectedTab {
		m.cur = toolsTab
	}
	m.refreshAll()
}

// appliedView gives the result of Apply in the main buffer of the
// terminal, under the output of the sync.
func (m *Model) appliedView() string {
	out := make([]string, len(m.applied.lines))
	for i, l := range m.applied.lines {
		out[i] = l.render()
	}
	return strings.Join(out, "\n") + "\n"
}

// The lines of the review.

// reviewH gives the lines of the body of the review: the screen without
// the header, two rules and the key line.
func (m *Model) reviewH() int { return m.lay.h - 5 }

// reviewScreen gives the lines of the review.
func (m *Model) reviewScreen() []line {
	r := m.review
	var keys line
	if r.canApply() {
		keys = append(keys, styled("enter apply", stAdd), text("  "))
	}
	more, move, back := "", "↑↓ scroll", "  esc back"
	if len(r.items) > 0 {
		more, move = "k keep  ", "↑↓ move"
	}
	more += "r plan again  "
	switch {
	case len(m.planLines()) <= filesMax:
	case r.all:
		more += "f fewer files  "
	default:
		more += "f all files  "
	}
	if r.kind == ofMigration {
		back = "  esc quit"
	}
	return m.fullScreen(m.reviewBody(), &r.top, append(keys, styled(more+move+back, stDim)))
}

// fullScreen gives the lines of a screen in place of the tabs: the header, the
// lines of <body> from <top>, which it keeps in the body, and the keys <keys>.
func (m *Model) fullScreen(body []line, top *int, keys line) []line {
	w, h := m.lay.w, m.reviewH()
	rule := line{styled(strings.Repeat("─", w), stDim)}
	out := append(m.header(), rule)
	*top = min(*top, max(len(body)-h, 0))
	for i := range h {
		var l line
		if n := *top + i; n < len(body) {
			l = body[n]
		}
		l = clip(l, w-1).pad(w - 1)
		out = append(out, append(l, scrollMark(i, h, *top > 0, *top+h < len(body))))
	}
	return append(out, rule, append(line{text(" ")}, keys...))
}

// reviewBody gives the lines of the body of the review.
func (m *Model) reviewBody() []line {
	r := m.review
	sd := m.opt.Side
	title, answers := " Review · ", r.answerNotes()
	switch r.kind {
	case ofSync:
		title += "sync"
	case ofMigration:
		title += "migration"
	default:
		title += plural(m.changes(), "change")
		answers, _ = m.answerLines(m.itemLines(), r.picks)
	}
	out := []line{{styled(title, stHead)}, {}}
	if r.kind == ofList {
		for i, lines := range m.changeLines() {
			if len(lines) > 0 {
				out = append(out, line{styled(" "+[sections]string{"Packs", "Tools", "Projects", "Config", "Packages"}[i], stHead)})
				out = append(out, lines...)
			}
		}
	}
	if len(answers) > 0 {
		out = append(out, line{styled(" Answers", stHead)})
		out = append(out, answers...)
	}
	warnings := slices.Clone(r.plan.Warnings)
	for _, pk := range r.plan.OpenPicks() {
		warnings = append(warnings, openPickLine(sd, pk))
	}
	for _, t := range r.plan.Unneeded {
		warnings = append(warnings, core.UnneededLine(sd, t))
	}
	if len(warnings) > 0 {
		out = append(out, line{styled(" Warnings", stHead)})
		for _, w := range warnings {
			out = append(out, m.markLines(w)...)
		}
	}
	if len(out) > 2 {
		out = append(out, line{})
	}
	if len(r.dirty) > 0 {
		out = append(out, line{styled(" Not committed", stHead)})
		for _, d := range r.dirty {
			out = append(out, line{styled("   ! ", stLock), text(sd.Show(d)), styled(" has changes that are not committed", stDim)})
		}
		out = append(out, line{styled("   Apply writes nothing. Commit or discard the changes of these targets, then review again.", stLock)}, line{})
	}
	if len(r.items) > 0 {
		out = append(out, m.decisionLines(len(out))...)
		if !r.plan.Stopped() {
			out = append(out, line{})
		}
	}
	if !r.plan.Stopped() {
		verb := "sync"
		if r.kind == ofMigration {
			verb = "migrate"
		}
		out = append(out, line{styled(" Files", stHead), styled("   same as "+core.CmdName(sd.Mac, verb)+" --dry-run", stDim)})
		out = append(out, m.fileLines()...)
	}
	out = append(out, line{})
	if next := m.next(); !sd.Mac && next != "" {
		out = append(out, line{styled(" Next: "+next, stDim)}, line{})
	}
	return append(out, line{text("   "), button("Apply", r.canApply()), text("    "), button("Back", false)})
}

// markLines gives the text <s> with the mark of a warning, wrapped to the
// screen.
func (m *Model) markLines(s string) []line {
	return m.wrapped("   ! ", stLock, s)
}

// openPickLine gives the warning of the pick <pk>, which needs an answer: the
// line of the CLI for a pick with no tool, else what Apply does with the wrong
// pick (D10).
func openPickLine(sd core.Side, pk values.Pick) string {
	if !pk.Wrong() {
		return core.MissingPickLine(sd, pk)
	}
	does := "Apply asks for a new pick"
	if len(pk.Candidates) < 2 {
		does = "Apply clears it"
	}
	return fmt.Sprintf("%s of %s is %s, which is not one of the tools that give %s - %s", pk.Key, pk.Owner, pk.Tool, pk.From, does)
}

// changeLine gives one line of a change: the sign, the name and a note.
func changeLine(sign string, st lipgloss.Style, name, note string) line {
	return line{styled("   "+sign+" ", st), text(fit(name, chgW)), styled(note, stDim)}
}

// itemEffects gives the effect of the change list up to each item, or nil when
// core refuses one, for example when it cannot read repo.toml again. It keeps
// the result until the list changes (m.effs), because each frame counts the
// changes.
func (m *Model) itemEffects() []*core.Effect {
	if len(m.effs) == len(m.list.Items) {
		return m.effs
	}
	if m.effsBad {
		return nil
	}
	effs := make([]*core.Effect, len(m.list.Items))
	for i := range effs {
		eff, err := m.after().Effect(m.list.Items[:i+1], m.list.Answers...)
		if err != nil {
			m.effs, m.effsBad = nil, true
			return nil
		}
		effs[i] = eff
	}
	m.effs = effs
	return effs
}

// The sections of the changes in the review.
const (
	inPacks = iota
	inTools
	inProjects
	inConfig
	inPackages
	sections
)

// itemLines are the lines of one item of the change list. An item with no line
// is not a change (D25).
type itemLines struct {
	section int
	lines   []line
	// named are the tools of an AddTool item, whose lines have their answers and
	// the edits of their keys.
	named []string
}

// changeLines gives the lines of the items, of the edits of the keys of a tool, of
// the accepted projects and of the rows of the tab Config of the change list for each section.
func (m *Model) changeLines() (out [sections][]line) {
	items := m.itemLines()
	for _, it := range items {
		out[it.section] = append(out[it.section], it.lines...)
	}
	out[inTools] = append(out[inTools], m.keyLines(items)...)
	out[inProjects] = m.projectLines()
	out[inConfig], _ = m.configLines()
	return out
}

// projectLines gives one line for each accepted project: its folder and the
// tools that get its link. Each line is one change (D18, D25).
func (m *Model) projectLines() []line {
	var out []line
	for _, p := range m.detProjects() {
		if !slices.Contains(m.accepted, p.Project) {
			continue
		}
		out = append(out, changeLine("+", stAdd, p.Name, m.projectNote(p)))
	}
	return out
}

// projectNote gives the folder of the project <p> of the detection and the tools
// that get its link.
func (m *Model) projectNote(p projProposal) string {
	if l := m.linked(p); len(l) > 0 {
		return p.Folder + " · linked to " + strings.Join(l, ", ")
	}
	return p.Folder + " · no link"
}

// answerLines gives the lines of the section Answers, with the picks <picks>,
// and the count of the tools of m.edits that have a line here or in the section
// Tools (keyLines). An answer of mine for
// a tool that an item adds, for example with a pack, has a line with no count
// when no line of <items> shows it.
func (m *Model) answerLines(items []itemLines, picks []core.PickAnswer) (out []line, edits int) {
	var rest []string
	for _, a := range m.mine {
		if t := answerTool(a); m.effect().Added[t] {
			rest = append(rest, t)
		}
	}
	for i, t := range rest {
		shown := slices.ContainsFunc(items, func(it itemLines) bool { return slices.Contains(it.named, t) })
		if !shown && !slices.Contains(rest[:i], t) && !slices.Contains(m.edits, t) {
			out = append(out, changeLine("~", stLock, t, "answers: "+strings.Join(m.answerKeys(t), ", ")))
		}
	}
	for _, t := range m.edits {
		keys := m.answerKeys(t)
		if len(keys) > 0 {
			out = append(out, changeLine("~", stLock, t, "answers: "+strings.Join(keys, ", ")))
		}
		if len(keys) > 0 || len(m.keyEdits(t)) > 0 || slices.ContainsFunc(picks, func(p core.PickAnswer) bool { return p.Tool == t }) {
			edits++
		}
	}
	return append(out, pickLines(picks)...), edits
}

// pickLines gives one line for each pick of <picks>.
func pickLines(picks []core.PickAnswer) []line {
	var out []line
	for _, p := range picks {
		note := p.Key + " = " + p.Value
		if p.Value == "" {
			note = p.Key + " has no pick"
		}
		out = append(out, changeLine("~", stLock, p.Tool, note))
	}
	return out
}

// changes gives the count of the changes: the items, the edits, the accepted
// projects and the changed rows of the tab Config of the change list that have a line in the review (D25). It needs no
// plan. During the migration, there is none.
func (m *Model) changes() int {
	if m.state == nil {
		return 0
	}
	items := m.itemLines()
	_, n := m.answerLines(items, m.list.Picks)
	_, rows := m.configLines()
	n += len(m.projectLines()) + rows
	for _, it := range items {
		if len(it.lines) > 0 {
			n++
		}
	}
	return n
}

// itemLines gives the lines of each item of the change list: a pack is
// one line with the values that it writes and its new records on projects
// under it, a tool has its new dependencies under it, and an own package is
// one line. A dependency that leaves has a line only when it is not selected
// after the last item, and a tool that the files do not select and that a later
// item drops has no line (D9). A removed record goes under the pack that the
// list adds, else the removed records of a pack are one more change (D26). So an
// item that changes nothing after the whole
// list has none. When core refuses an item, each item has its line, so that no
// change goes away in silence.
func (m *Model) itemLines() []itemLines {
	items := m.list.Items
	effs := m.itemEffects()
	known := effs != nil
	none := &core.Effect{}
	last, prev := none, none
	if n := len(effs); n > 0 {
		last = effs[n-1]
	}
	out := make([]itemLines, len(items))
	for i, it := range items {
		eff := none
		if known {
			eff = effs[i]
		}
		// leaves tells if <n> is not selected after this item or a later one:
		// what this item adds of <n>, also its values, is then gone.
		leaves := func(n string) bool {
			return known && slices.ContainsFunc(effs[i:], func(e *core.Effect) bool {
				return !e.Added[n] && (e.Removed[n] || !m.state.Selected(n))
			})
		}
		// dropped tells if this item adds <n> and a later one drops it.
		dropped := func(n string) bool { return !m.state.Selected(n) && leaves(n) }
		var added, removed []string
		for _, n := range m.state.Sel.Idx.Names {
			// A pack also adds a tool that was only a dependency of an item before
			// it: it gives the tool a table.
			table := it.Kind == core.AddPack && eff.Direct[n] && !prev.Direct[n]
			if eff.Added[n] && (!prev.Added[n] || table) && !leaves(n) {
				added = append(added, n)
			}
			named := slices.Contains(it.Names, n) || it.Old == n
			if eff.Removed[n] && !prev.Removed[n] && (named || last.Removed[n]) {
				removed = append(removed, n)
			}
		}
		var vals []core.ValueChange
		if known && it.Kind == core.AddPack {
			vals = slices.DeleteFunc(slices.Clone(eff.Values[len(prev.Values):]), func(v core.ValueChange) bool { return leaves(v.Tool) })
		}
		prev = eff
		o := &out[i]
		add := func(l ...line) { o.lines = append(o.lines, l...) }
		o.section = inTools
		switch {
		case it.Kind == core.AddPack:
			o.section = inPacks
			var more []line
			for _, v := range vals {
				more = append(more, line{styled("     └─ ", stDim), styled(v.String(), stAdd)})
			}
			for _, n := range it.Names {
				have := selection.RecordedBy(m.state.Raw, n)
				for _, p := range it.Projects {
					if !slices.Contains(have, p) {
						more = append(more, line{styled("     └─ ", stDim), styled("record the pack "+n+" on the project "+p, stAdd)})
					}
				}
			}
			gone := m.unrecordLines(it.Names...)
			if known && len(added) == 0 && len(more) == 0 {
				// Its tools left the list again, and it writes nothing.
				add(gone...)
				break
			}
			for _, x := range it.Exclude {
				more = append(more, line{styled("     └─ ", stDim), styled("leaves out "+x, stLock)})
			}
			note := "adds " + listOr(added)
			switch {
			case !known:
				note = ""
			case len(added) == 0 && len(vals) > 0:
				note = "gives values"
			}
			add(changeLine("+", stAdd, strings.Join(it.Names, ", "), note))
			add(more...)
			add(gone...)
		case it.Kind == core.RemoveTool && it.Pack != "":
			o.section = inPacks
			switch {
			case !known:
				add(changeLine("-", stRemove, it.Pack, ""))
			case len(removed) > 0:
				add(changeLine("-", stRemove, it.Pack, "removes "+listOr(removed)))
				add(m.uninstallNotes(removed)...)
			}
		case it.Kind == core.AddTool:
			// A tool that the files select already, and that no item before
			// removes, is no change. A tool of the files that an item removes
			// and a later item names has both lines.
			names := slices.DeleteFunc(slices.Clone(it.Names), func(n string) bool { return known && !eff.Added[n] || dropped(n) })
			o.named = names
			add(m.toolLines("+", stAdd, names, added)...)
		case it.Kind == core.RemoveTool:
			names := slices.DeleteFunc(slices.Clone(it.Names), func(n string) bool { return known && !m.state.Selected(n) })
			add(m.toolLines("-", stRemove, names, removed)...)
			add(m.uninstallNotes(removed)...)
		case it.Kind == core.Replace:
			if !known || m.state.Selected(it.Old) {
				add(changeLine("-", stRemove, it.Old, "replaced by "+it.New))
			}
			add(dependencyLines(stRemove, []string{it.Old}, removed)...)
			add(m.uninstallNotes(removed)...)
			later := slices.ContainsFunc(items[i+1:], func(o core.Item) bool { return o.Kind == core.Replace })
			switch {
			case !dropped(it.New):
				add(changeLine("+", stAdd, it.New, "replaces "+it.Old+"; its migrate script runs first"))
			case !later:
				// Apply runs the script of the last replacement also when its
				// new tool leaves.
				add(changeLine("~", stLock, it.New, "leaves again, but its migrate script for "+it.Old+" runs first"))
			}
		case it.Kind == core.AddPackage:
			o.section = inPackages
			add(changeLine("+", stAdd, it.Package.Key, it.Package.Table()))
		case it.Kind == core.SetValue:
			if !leaves(it.Names[0]) {
				add(changeLine("+", stAdd, it.Names[0]+"."+it.Key, "= "+strconv.Quote(it.Value)))
			}
		}
	}
	// The packs whose only change is a removed record.
	var packs []string
	for _, r := range m.list.Unrecord {
		if !slices.Contains(packs, r.Pack) && m.addItem(r.Pack) < 0 {
			packs = append(packs, r.Pack)
			out = append(out, itemLines{section: inPacks, lines: m.unrecordLines(r.Pack)})
		}
	}
	return out
}

// unrecordLines gives a line for each record of the packs <packs> that the
// change list removes.
func (m *Model) unrecordLines(packs ...string) []line {
	var out []line
	for _, r := range m.list.Unrecord {
		if slices.Contains(packs, r.Pack) && slices.Contains(selection.RecordedBy(m.state.Raw, r.Pack), r.Project) {
			out = append(out, line{styled("   - ", stRemove), text("record of " + r.Pack + " on " + r.Project)})
		}
	}
	return out
}

// toolLines gives a line for each tool of <names>, and the dependencies of
// <all> that are not in <names> under it. The line of a tool that the list adds
// has its answers: a removal takes them off the list, so the answers of a
// removed tool are of a later item that names it again.
func (m *Model) toolLines(sign string, st lipgloss.Style, names, all []string) []line {
	var out []line
	for _, n := range names {
		note := ""
		if keys := m.answerKeys(n); sign == "+" && len(keys) > 0 {
			note = "answers: " + strings.Join(keys, ", ")
		} else if sign == "-" && m.opt.Side.Mac {
			note = kindName(core.KindOf(m.state, n))
		}
		out = append(out, changeLine(sign, st, n, note))
		if sign == "+" {
			out = append(out, m.keyEditLines(n)...)
		}
	}
	return append(out, dependencyLines(st, names, all)...)
}

// dependencyLines gives a line for each tool of <all> that is not in <names>.
func dependencyLines(st lipgloss.Style, names, all []string) []line {
	var out []line
	for _, d := range all {
		if slices.Contains(names, d) {
			continue
		}
		out = append(out, line{styled("     └─ ", stDim), styled(fit(d, chgW-2), st), styled("dependency", stDim)})
	}
	return out
}

// uninstallNotes gives the lines under a change that removes the Mac tools
// <removed> (ruling 42): one line for each pair of kind and note of the
// removed tools, `<tools> — <kind>: <note>`, from the highest rank down,
// then in the order of the kinds of the side. A kind with no note, a
// config-only tool and the repo side get no line.
func (m *Model) uninstallNotes(removed []string) []line {
	if !m.opt.Side.Mac {
		return nil
	}
	type group struct {
		kind  core.AppKind
		tools []string
	}
	var groups []*group
	for _, t := range removed {
		k := core.KindOf(m.state, t)
		if k.ConfigOnly || k.Note == "" {
			continue
		}
		var g *group
		for _, e := range groups {
			if e.kind.Label == k.Label && e.kind.Note == k.Note {
				g = e
				break
			}
		}
		if g == nil {
			g = &group{kind: k}
			groups = append(groups, g)
		} else if k.Rank > g.kind.Rank || k.Rank == g.kind.Rank && k.Order < g.kind.Order {
			g.kind = k
		}
		g.tools = append(g.tools, t)
	}
	slices.SortStableFunc(groups, func(a, b *group) int {
		switch {
		case a.kind.Rank > b.kind.Rank:
			return -1
		case a.kind.Rank < b.kind.Rank:
			return 1
		}
		return a.kind.Order - b.kind.Order
	})
	var out []line
	for _, g := range groups {
		for _, l := range wrap(andList(g.tools)+" — "+g.kind.Label+": "+g.kind.Note, m.lay.w-7) {
			out = append(out, line{styled("     "+l, stDim)})
		}
	}
	return out
}

// answerKeys gives the keys of the answers of <t> on the change list.
func (m *Model) answerKeys(t string) []string {
	var out []string
	for _, a := range m.list.Answers {
		if answerTool(a) == t {
			out = append(out, strings.TrimPrefix(a.Name, t+"."))
		}
	}
	return out
}

// listOr gives the names <l> joined, or "nothing".
func listOr(l []string) string {
	if len(l) == 0 {
		return "nothing"
	}
	return strings.Join(l, ", ")
}

// fileLines gives the lines of the section Files: the lines of planLines, or
// the text of a plan with no answer for a question, or with no file. Without
// f, only the first filesMax show, with the count of the others.
func (m *Model) fileLines() []line {
	r := m.review
	if n := len(r.plan.Pending); n > 0 {
		var tools []string
		for _, g := range byTool(r.plan.Pending) {
			tools = append(tools, g[0].Tool)
		}
		msg := "The questions of " + strings.Join(tools, ", ") + " have no answer yet. Apply asks them, then plans the files."
		if n == 1 {
			msg = "The question of " + tools[0] + " has no answer yet. Apply asks it, then plans the files."
		}
		return []line{{styled("   "+msg, stDim)}}
	}
	out := m.planLines()
	if open := r.plan.OpenPicks(); r.kind == ofSync && len(out) == 0 && len(r.picks) == 0 && len(open) > 0 {
		// The sync stops on such a pick, so there is no dry run yet.
		var owners []string
		for _, g := range byOwner(open) {
			owners = append(owners, g[0].Owner)
		}
		return []line{{styled("   The picks of "+strings.Join(owners, ", ")+" are open. Apply settles them, then plans the files.", stDim)}}
	}
	if len(out) == 0 && r.kind == ofSync {
		return []line{{styled("   No file to write. The sync still runs.", stDim)}}
	}
	if len(out) == 0 {
		return []line{{styled("   No file changes.", stDim)}}
	}
	if !r.all && len(out) > filesMax {
		more := len(out) - filesMax
		out = append(out[:filesMax-1:filesMax-1], append(out[filesMax-1], styled("   + "+itoa(more)+" more", stDim)))
	}
	return out
}

// planLines gives a line for each file of the plan: the script before the
// writes, the changes of the values file, then the files of the dry run. A
// plan with no answer for a question has no line.
func (m *Model) planLines() []line {
	p := m.review.plan
	sd := m.opt.Side
	if len(p.Pending) > 0 {
		return nil
	}
	var out []line
	if b := p.Before; b != nil {
		out = append(out, line{styled("   "+fit("run", opW), stLock), text(b.Shown()), styled("   "+b.Note, stDim)})
	}
	for _, c := range p.Changes {
		op, st, note := "change", stDim, ""
		switch {
		case c.Remove:
			op, st = "remove", stRemove
		case !core.Exists(c.Path):
			op, st, note = "write", stAdd, "new file"
		}
		out = append(out, fileLine(op, st, sd.Show(c.Path), note))
	}
	for _, f := range p.Files {
		op, st, note := "write", stAdd, ""
		switch f.Kind {
		case report.New:
			note = "new file"
		case report.Seeded:
			note = "seed"
		case report.Removed:
			op, st = "remove", stRemove
		}
		out = append(out, fileLine(op, st, sd.Show(f.Path), note))
	}
	return out
}

// fileLine gives the line of a file: its kind, its path and a note.
func fileLine(op string, st lipgloss.Style, path, note string) line {
	l := line{styled("   "+fit(op, opW), st), text(path)}
	if note != "" {
		l = append(l, styled("   "+note, stDim))
	}
	return l
}
