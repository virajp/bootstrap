// Package tui is the full-screen TUI of `bootstrap tui` and `bootstrap mac
// tui`, which `migrate` and `mac migrate` open in a terminal. It is for a person;
// the command line is for an agent. internal/cli parses the arguments, does
// the preflight and takes the clone, then calls Run.
//
// The TUI builds the change list of internal/core one key at a time, and
// calls core for each read and each write. It never imports internal/cli,
// and no string literal of it names a tool: each text of a tool comes from
// the data.
//
// Contract: docs/design/cli.md.
package tui

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/projects"
)

// Options are the inputs of Run.
type Options struct {
	// Side is the side, its values file and its clone, after the preflight.
	Side core.Side
	// NoBootstrap skips each mise bootstrap step of the Mac sync at Apply.
	NoBootstrap bool
	// Migrate: a step of bootstrap migrate did not run. The TUI asks to show the
	// migration before it reads the values (D18).
	Migrate bool
	// Home is the home folder, shown as ~ in the header.
	Home   string
	Stdin  io.Reader
	Stdout io.Writer
}

// Run runs the TUI to its end and gives its exit code. A quit by the user
// gives code 0. A problem before the TUI opens (the size of the terminal,
// the values file) gives its code and the error, which the caller prints. A
// migration that failed gives its code: the TUI showed the problem.
// Run never exits the process.
func Run(o Options) (fail.Code, error) {
	m := newModel(o)
	p := tea.NewProgram(m, tea.WithInput(o.Stdin), tea.WithOutput(o.Stdout))
	end, err := p.Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return fail.OK, nil
	}
	if err != nil {
		return fail.Other, &core.Problem{Code: fail.Other, Msg: "the TUI stopped: " + err.Error()}
	}
	fm, ok := end.(*Model)
	switch {
	case !ok:
		return fail.OK, nil
	case fm.err != nil:
		return fail.CodeOf(fm.err), fm.err
	}
	return fm.code, nil
}

// The phases of the TUI.
type phase int

const (
	starting phase = iota // No size of the terminal yet.
	loading               // The size is good; the values file loads.
	ready                 // The screen shows.
)

// Model is the Bubble Tea model of the TUI.
type Model struct {
	opt   Options
	keys  keyMap
	help  help.Model
	phase phase
	w, h  int
	lay   layout // The size of the screen: the terminal, at least screenW × screenH.
	err   error  // The problem that stops the TUI before it opens.
	// code is the exit code after a migration that failed.
	code fail.Code

	// The change list of core: the items, the answers and the picks. The picks
	// that Apply asks are not in it: they are in the review (review.picks).
	// Its answers come from mine and asked (mergeAnswers).
	// Its projects and links come from accepted (syncProjects).
	list core.List
	// accepted are the projects of the detection that the user accepted.
	accepted []projects.Project
	// unlinked are the links of the accepted projects that the form of e took
	// away.
	unlinked []toolLink
	// mine are the answers of e, and the ones of Apply for a tool of the files.
	// asked are the ones of the form of a select or of Apply for a tool that an
	// item adds. An answer of asked wins, and leaves with that item, so the
	// answer of mine comes back.
	mine, asked []core.Answer
	// edits are the tools with an answer of mine that changes the files, or with
	// a pick of e, when no item of the list adds them: each one is a change.
	edits []string
	// state is the values file and its selection. It is nil before the load and
	// during the migration.
	state *core.State
	// at is state with the edits, the accepted projects and the removed records
	// of the change list, or nil (after).
	at *core.State
	// cfg are the values files as the tab Config reads them (fileKeys).
	cfg fileCache
	// cfgAt are the values files of at (coreKeys).
	cfgAt fileCache
	// said is a message of the last key, at the top of the bottom pane (say).
	said string

	// eff is what the items of the list do to the selection of state.
	eff *core.Effect
	// effs is the effect of the list up to each item (itemEffects), and
	// effsBad tells that core refused one. A change of the list clears them.
	effs    []*core.Effect
	effsBad bool
	// search is the search of the Tools tab, with its text.
	search bool
	query  string
	// hints are the categories with a proposal of the detection.
	hints map[string]bool
	// det is the last detection of the Detected tab. detecting tells that
	// the dialog "Detecting ..." shows, and detSeq drops a result that
	// arrives after esc (D12 d).
	det       *core.Detection
	detecting bool
	detSeq    int
	// reading tells that the dialog "Reading the picks ..." shows, and readSeq
	// drops a result that arrives after esc.
	reading bool
	readSeq int
	// picksOf gives the picks of a selection: core.PicksOf, or the function of
	// a test.
	picksOf func(sd core.Side, list core.List, o core.Options) ([]core.PickState, error)
	// planning tells that the dialog "Planning ..." shows.
	planning bool
	// plan plans the change list: planOf, or the function of a test.
	plan func(sd core.Side, list core.List, noBootstrap bool) (*core.PlanResult, error)
	// checking tells that the dialog "Checking ..." shows, and check runs the
	// check: core.Check, or the function of a test.
	checking bool
	check    func(sd core.Side, noBootstrap bool) core.CheckResult

	tabs  [tabCount]*tab // By the id of the tab.
	order []int          // The ids of the tabs of the side, in their order.
	cur   int            // The id of the tab that shows.
	modal *modal         // The modal dialog over the screen, or nil.
	form  *form          // The questions form of the modal dialog, or nil.
	// review is the review screen (r), or nil; applied is the result of
	// Apply until a key, or nil.
	review  *review
	applied *applied
	// checked is the screen of the check (c), or nil.
	checked *checked
	// readOnly is read-only mode: a target had changes that are not
	// committed at the start (startDirty), and the user continued.
	readOnly   bool
	startDirty []string
	tick       int // The ticks since the cursor moved: the scroll of its text.
}

// tickInterval is the time of one step of the scroll of a long text.
const tickInterval = 160 * time.Millisecond

// The ids of the tabs. An id does not tell the place of its tab (sideTabs).
const (
	toolsTab = iota
	packsTab
	configTab
	detectedTab
	tabCount
)

// tabNames are the names of the tabs by their ids.
var tabNames = [tabCount]string{toolsTab: "Tools", packsTab: "Packs", configTab: "Config", detectedTab: "Detected"}

// sideTabs gives the tabs of a side in their order. The two sides have the same
// ones.
func sideTabs() []int {
	return []int{toolsTab, packsTab, configTab, detectedTab}
}

func newModel(o Options) *Model {
	h := help.New()
	h.ShortSeparator = "  "
	h.FullSeparator = "  "
	h.Styles.ShortKey, h.Styles.ShortDesc, h.Styles.ShortSeparator = stDim, stDim, stDim
	h.Styles.FullKey, h.Styles.FullDesc, h.Styles.FullSeparator = stHint, stPlain, stDim
	h.Styles.Ellipsis = stDim
	m := &Model{opt: o, keys: newKeyMap(), help: h, list: core.List{}, plan: planOf, picksOf: core.PicksOf, check: core.Check}
	m.order = sideTabs()
	for id, n := range tabNames {
		t := &tab{name: n}
		t.left.title = "Categories"
		switch id {
		case packsTab:
			t.left.title = "Packs"
		case configTab:
			t.left.title = "Values"
		}
		m.tabs[id] = t
	}
	return m
}

// Messages of the model.
type (
	loadedMsg struct {
		state *core.State
		err   error
	}
	tickMsg   struct{}
	detectMsg struct {
		seq int
		d   *core.Detection
		err error
	}
)

// Init is a part of tea.Model. The TUI waits for the size of the terminal.
func (m *Model) Init() tea.Cmd { return nil }

// load reads the values file, which has the new form: with a step of bootstrap
// migrate that did not run, the TUI opens with the migration (Options.Migrate).
func (m *Model) load() tea.Msg {
	st, err := core.Open(m.opt.Side)
	return loadedMsg{state: st, err: err}
}

func (m *Model) tickCmd() tea.Cmd {
	return tea.Tick(tickInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

// small tells if the terminal is smaller than the screen.
func (m *Model) small() bool { return m.w < screenW || m.h < screenH }

// resize gives the screen the size of the terminal, and builds the panes
// again, so that a long text wraps at the new width.
func (m *Model) resize() {
	m.lay = layoutFor(m.w, m.h)
	for _, t := range m.tabs {
		t.left.height, t.right.height = m.lay.paneH, m.lay.paneH
	}
	if m.phase == ready {
		m.refreshAll()
	}
}

// sizeText gives the first line of the size message of <cmd>.
func (m *Model) sizeText(cmd string) string {
	return fmt.Sprintf("%s needs a terminal of %d × %d or larger. This terminal is %d × %d.", cmd, screenW, screenH, m.w, m.h)
}

// command gives the command of the TUI.
func (m *Model) command() string { return core.CmdName(m.opt.Side.Mac, "tui") }

// Update is a part of tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.resize()
		if m.phase != starting {
			return m, nil
		}
		if m.small() {
			// The TUI does not start in a small terminal (ruling 17).
			cmd := m.command()
			fix := "make the terminal larger, then run " + cmd + " again"
			m.err = &core.Problem{Code: fail.Usage, Msg: m.sizeText(cmd), Fix: fix}
			return m, tea.Quit
		}
		if m.opt.Migrate {
			m.phase, m.modal = ready, m.migrateModal()
			return m, m.tickCmd()
		}
		m.phase = loading
		return m, m.load
	case loadedMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, tea.Quit
		}
		m.state = msg.state
		m.phase = ready
		m.refreshTools()
		m.refreshPacks()
		m.refreshConfig()
		m.checkStart(m.state.Side)
		return m, m.tickCmd()
	case tickMsg:
		m.tick++
		if m.detecting && m.modal != nil {
			m.modal.body = m.detectingBody()
		}
		if m.planning && m.modal != nil {
			m.modal.body = m.planningBody()
		}
		if m.checking && m.modal != nil {
			m.modal.body = m.checkingBody()
		}
		if m.reading && m.modal != nil {
			m.modal.body = m.readingBody()
		}
		return m, m.tickCmd()
	case detectMsg:
		m.detected(msg)
		return m, nil
	case planMsg:
		return m, m.planned(msg)
	case checkMsg:
		m.checkEnded(msg)
		return m, nil
	case picksMsg:
		m.picksRead(msg)
		return m, nil
	case appliedMsg:
		m.afterApply(msg)
		return m, nil
	case tea.KeyPressMsg:
		if m.phase != ready {
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			return m, nil
		}
		if m.applied != nil {
			// Any key goes back to the main screen (screen 8). After a migration
			// that failed, it quits, and after one of the Mac, r syncs.
			a := m.applied
			if a.quit {
				return m, tea.Quit
			}
			m.applied = nil
			if a.sync && m.modal == nil && key.Matches(msg, m.keys.Review) {
				return m, m.openReview()
			}
			return m, nil
		}
		if m.modal != nil {
			return m, m.modal.key(m, msg)
		}
		if m.small() {
			if key.Matches(msg, m.keys.Quit) {
				return m, m.quit()
			}
			return m, nil
		}
		if m.review != nil {
			return m, m.reviewKey(msg)
		}
		if m.checked != nil {
			return m, m.checkKey(msg)
		}
		return m, m.mainKey(msg)
	default:
		// The paste and the other messages of the field of a form.
		if m.form != nil && m.modal != nil {
			return m, m.formInput(m.form, msg)
		}
	}
	return m, nil
}

// mainKey handles a key of the main screen.
func (m *Model) mainKey(msg tea.KeyPressMsg) tea.Cmd {
	if m.refused(msg) {
		return nil
	}
	if m.said != "" && !key.Matches(msg, m.keys.Scroll) {
		m.said = ""
		m.refreshAll()
	}
	t := m.tabs[m.cur]
	if m.cur == toolsTab {
		if cmd, done := m.toolsKey(msg); done {
			return cmd
		}
		defer m.afterKey(msg)
	}
	if m.cur == packsTab {
		if cmd, done := m.packsKey(msg); done {
			return cmd
		}
		defer m.afterPacksKey(msg)
	}
	if m.cur == configTab {
		if cmd, done := m.configKey(msg); done {
			return cmd
		}
		defer m.afterConfigKey(msg)
	}
	if m.cur == detectedTab {
		if cmd, done := m.detectedKey(msg); done {
			return cmd
		}
		defer m.afterDetectedKey(msg)
	}
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m.quit()
	case key.Matches(msg, m.keys.Help):
		m.modal = m.helpModal()
	case key.Matches(msg, m.keys.Review):
		return m.openReview()
	case key.Matches(msg, m.keys.Check):
		return m.startCheck()
	case key.Matches(msg, m.keys.Scroll):
		if msg.String() == "shift+up" {
			t.scrollBottom(-1, m.lay.bottom)
		} else {
			t.scrollBottom(1, m.lay.bottom)
		}
	case key.Matches(msg, m.keys.Move):
		if msg.String() == "up" {
			t.active().move(-1)
		} else {
			t.active().move(1)
		}
		m.tick = 0
	case key.Matches(msg, m.keys.Pane):
		t.onRight = msg.String() == "right"
		m.tick = 0
	case key.Matches(msg, m.keys.Tab):
		next := m.order[(slices.Index(m.order, m.cur)+1)%len(m.order)]
		if next == detectedTab {
			return m.startDetect()
		}
		m.cur = next
		m.tick = 0
	}
	return nil
}

// quit ends the TUI with an empty change list, else asks "Discard N
// changes? [y/N]" (rulings 23 and 24).
func (m *Model) quit() tea.Cmd {
	n := m.changes()
	if n == 0 {
		return tea.Quit
	}
	m.modal = &modal{
		title: "Quit",
		width: 50,
		body:  []line{{text("Discard " + plural(n, "change") + "? [y/N]")}},
		keys:  "y discard and quit  any other key goes back",
		onKey: func(m *Model, k tea.KeyPressMsg) tea.Cmd {
			m.modal = nil
			if k.String() == "y" {
				return tea.Quit
			}
			return nil
		},
	}
	return nil
}

// helpModal gives the help dialog: each key of the screen, one line for
// each key, with the full view of the help component (D4).
func (m *Model) helpModal() *modal {
	var body []line
	for _, l := range strings.Split(m.help.FullHelpView(m.keysNow().FullHelp()), "\n") {
		body = append(body, line{{text: l, raw: true}})
	}
	return &modal{
		title: "Keys",
		width: 50,
		body:  body,
		keys:  "↑↓ scroll  esc close",
		onKey: func(m *Model, k tea.KeyPressMsg) tea.Cmd {
			switch k.String() {
			case "esc":
				m.modal = nil
			case "up":
				m.modal.scroll(-1)
			case "down":
				m.modal.scroll(1)
			}
			return nil
		},
	}
}

// View is a part of tea.Model.
func (m *Model) View() tea.View {
	if m.phase != ready {
		return tea.NewView("")
	}
	if m.applied != nil {
		// The result of Apply shows under the output of the sync, in the
		// main buffer of the terminal (D12 c).
		return tea.NewView(m.appliedView())
	}
	var lines []line
	switch {
	case m.small():
		lines = m.smallLines()
	default:
		lines = m.screen()
		if m.checked != nil {
			lines = m.checkScreen()
		}
		if m.review != nil {
			lines = m.reviewScreen()
		}
		if m.modal != nil {
			lines = m.modal.over(lines, m.lay)
		}
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l.render()
	}
	v := tea.NewView(strings.Join(out, "\n"))
	v.AltScreen = true
	return v
}

// smallLines gives the message of a terminal that became too small during
// a run: the change list stays (ruling 17).
func (m *Model) smallLines() []line {
	kept := "Make the terminal larger to continue."
	if n := m.changes(); n > 0 {
		kept += " Your " + plural(n, "change") + " are kept."
		if n == 1 {
			kept = "Make the terminal larger to continue. Your 1 change is kept."
		}
	}
	last := line{styled(" q quit", stDim)}
	if m.modal != nil && len(m.modal.body) > 0 {
		last = append(line{text(" ")}, m.modal.body[len(m.modal.body)-1]...)
	}
	return []line{
		{},
		{styled(" "+m.sizeText(core.CmdName(m.opt.Side.Mac, "tui")), stRemove)},
		{styled(" "+kept, stDim)},
		{},
		last,
	}
}

// screen gives the lines of the main screen.
func (m *Model) screen() []line {
	t := m.tabs[m.cur]
	lw, rw := m.lay.left, m.lay.right
	out := m.header()
	out = append(out, line{styled(strings.Repeat("─", lw)+"┬"+strings.Repeat("─", rw), stDim)})
	titleStyle := func(on bool) lipgloss.Style {
		if on {
			return stHead
		}
		return stDim
	}
	out = append(out, line{
		styled(" "+fit(t.left.title, lw-1), titleStyle(!t.onRight)),
		styled("│", stDim),
		styled(" "+fit(t.right.title, rw-1), titleStyle(t.onRight)),
	})
	left := t.left.lines(lw, !t.onRight, m.tick)
	right := t.right.lines(rw, t.onRight, m.tick)
	for i := range m.lay.paneH {
		l := append(line{}, left[i]...)
		l = append(l, styled("│", stDim))
		out = append(out, append(l, right[i]...))
	}
	out = append(out, line{styled(strings.Repeat("─", lw)+"┴"+strings.Repeat("─", rw), stDim)})
	out = append(out, t.bottomLines(m.lay.w, m.lay.bottom)...)
	out = append(out, line{styled(strings.Repeat("─", m.lay.w), stDim)})
	// The key line: a space, the key of Review, two spaces, the help.
	first := m.applyKey()
	m.help.SetWidth(m.lay.w - 3 - first.width())
	keys := append(first, text("  "), seg{text: m.help.ShortHelpView(m.keysNow().ShortHelp()), raw: true})
	if m.cur == toolsTab && m.search {
		hint := "type to search  ↑↓ move  space select  esc close search"
		if m.readOnly {
			hint = "type to search  ↑↓ move  esc close search"
		}
		keys = line{styled(hint, stDim)}
	}
	out = append(out, append(line{text(" ")}, keys...))
	return out
}

// keysNow gives the keys of the tab that shows.
func (m *Model) keysNow() keyMap {
	k := m.keys.keysFor(m.cur, m.readOnly, m.changes() == 0)
	if m.opt.Side.Mac {
		// The Mac has no projects and no own packs.
		k.Projects.SetEnabled(false)
		k.Members.SetEnabled(false)
	}
	return k
}

// applyKey gives the key of Review and Apply, the first key of the key line:
// bright green when the change list has a change, else dim, as r is then the
// sync.
func (m *Model) applyKey() line {
	if m.readOnly {
		return line{styled("read-only", stLock)}
	}
	h := m.keysNow().Review.Help()
	st := stDim
	if m.changes() > 0 {
		st = stAdd
	}
	return line{styled(h.Key+" "+h.Desc, st)}
}

// header gives the two lines of the header: the command, the folder and
// the count of the changes; then the tabs and the values file.
func (m *Model) header() []line {
	sd := m.opt.Side
	left := " " + core.CmdName(sd.Mac, "tui") + " · "
	where := sd.Root
	if !sd.Mac {
		left += "repo · "
	} else {
		where = sd.Values
	}
	left += showText(m.home(where))
	right := ""
	if n := m.changes(); n > 0 {
		right = plural(n, "change") + " "
	}
	// A long folder is cut, so the count of the changes shows.
	w := m.lay.w
	left = strings.TrimRight(fit(left, min(len([]rune(left)), w-len([]rune(right))-1)), " ")
	gap := max(1, w-len([]rune(left))-len([]rune(right)))
	first := line{styled(left, stHead), text(strings.Repeat(" ", gap)), styled(right, stAdd)}

	tabs := line{text(" ")}
	for i, id := range m.order {
		t := m.tabs[id]
		if i > 0 {
			tabs = append(tabs, styled(" | ", stDim))
		}
		if id == m.cur {
			tabs = append(tabs, styled("["+t.name+"]", stHead))
		} else {
			tabs = append(tabs, styled(t.name, stDim))
		}
	}
	file := showText(strings.TrimPrefix(strings.TrimPrefix(sd.Values, strings.TrimSuffix(sd.Root, "/")), "/")) + " "
	gap = max(1, w-tabs.width()-len([]rune(file)))
	tabs = append(tabs, text(strings.Repeat(" ", gap)), styled(file, stDim))
	return []line{clip(first, w), clip(tabs, w)}
}

// home gives <p> with the home folder as ~.
func (m *Model) home(p string) string {
	h := strings.TrimSuffix(m.opt.Home, "/")
	if h != "" && (p == h || strings.HasPrefix(p, h+"/")) {
		return "~" + strings.TrimPrefix(p, h)
	}
	return p
}
