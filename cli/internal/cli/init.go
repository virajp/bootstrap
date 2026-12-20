package cli

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/field"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/tui"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// init is `bootstrap [mac] migrate` (init is its old name). It never opens
// the TUI: it migrates an old form, or creates the values file with a table
// for each member of the pack base, asks the questions without an answer,
// and syncs. mac migrate runs no sync: on a Mac with no manifest it runs the
// first setup, and then it names bootstrap mac sync as the next step.
func (a *app) init(mac bool, o opts) fail.Code {
	sd, c, code := a.side(mac, true, mac)
	if c != nil {
		defer c.Cleanup()
	}
	if code != fail.OK {
		return code
	}
	// mac migrate asks its consent before any step: its steps run in place
	// (D27).
	if mac && !o.dryRun && !o.yes && !a.interactive() {
		msg, err := core.StepsPending(sd)
		if err != nil {
			return a.logErr(err)
		}
		if msg != "" || !core.Exists(sd.Values) {
			a.fail("changes need --yes", "run the command in a terminal, or add --yes")
			return fail.Usage
		}
	}
	// The package scan of mac migrate (D27): a dry run runs none.
	code = a.finish(sd, o, core.List{Init: true, Backup: o.backup, Scan: mac && !o.dryRun})
	if mac && code == fail.OK && !o.dryRun {
		a.infof("Next: run bootstrap mac sync")
	}
	return code
}

// tui is `bootstrap [mac] tui`: the TUI on the values file of the side. It
// needs a terminal, and stops when migrate has a change to make.
func (a *app) tui(mac bool, o opts) fail.Code {
	if !a.interactive() {
		a.fail(cmdName(mac, "tui")+" needs a terminal", "use: "+cmdName(mac, "add tool")+", "+cmdName(mac, "remove tool")+" or "+cmdName(mac, "migrate"))
		return fail.Usage
	}
	sd, err := core.Prepare(mac, false, a.pwd, a.getenv)
	if err != nil {
		return a.logErr(err)
	}
	return a.runTUI(sd, o)
}

// runTUI takes the clone of the side <sd> and runs the TUI on it. When
// migrate has a change to make, it stops with code 2 and the hint to run
// migrate first.
func (a *app) runTUI(sd core.Side, o opts) fail.Code {
	c, code := a.openClone(sd.Mac, false)
	defer c.Cleanup()
	if code != fail.OK {
		return code
	}
	sd.Clone = c.Dir
	// The TUI asks a question without an answer at Apply.
	need, err := core.MigrateNeeded(sd, false)
	if err != nil {
		return a.logErr(err)
	}
	if need {
		a.fail(cmdName(sd.Mac, "migrate")+" has a change to make", "run "+cmdName(sd.Mac, "migrate")+", then "+cmdName(sd.Mac, "tui")+" again")
		return fail.Usage
	}
	code, err = tui.Run(tui.Options{
		Side: sd, NoBootstrap: o.noBootstrap,
		Home: a.getenv("HOME"), Stdin: a.stdin, Stdout: a.stdout,
	})
	if err != nil {
		a.printErr(err)
	}
	return code
}

// side does the preflight of a command of the side and takes its clone. The
// caller defers c.Cleanup when c is not nil. With <hold>, the lock of the
// clone stays held to the end.
func (a *app) side(mac, initCmd, hold bool) (core.Side, *core.Clone, fail.Code) {
	sd, code := a.prepare(mac, initCmd)
	if code != fail.OK {
		return sd, nil, code
	}
	c, code := a.openClone(hold, true)
	sd.Clone = c.Dir
	return sd, c, code
}

// finish plans the change list <l> with core.Plan, asks the questions
// without an answer, shows the change list, and after the consent applies it
// with core.Apply: it writes the changes and syncs. With --json, it keeps the
// plan and the outcomes in the data of the envelope, and asks nothing.
func (a *app) finish(sd core.Side, o opts, l core.List) fail.Code {
	for _, ans := range o.answers {
		l.Answers = append(l.Answers, core.FlagAnswer(ans))
	}
	opt := core.Options{DryRun: o.dryRun, NoBootstrap: o.noBootstrap, PicksOnly: o.picksOnly, Stdout: a.stdout, Stderr: a.stderr}
	plan := func() (*core.PlanResult, error) {
		stop := a.spin("Planning ...")
		defer stop()
		po := opt
		po.Stdout, po.Stderr = a.stdout, a.stderr
		return core.Plan(sd, l, po)
	}
	// The warnings of each plan, each one once: a plan again gives the
	// warnings of the first plan too.
	warned := map[string]bool{}
	warn := func(p *core.PlanResult) {
		for _, w := range p.Warnings {
			if !warned[w] {
				warned[w] = true
				a.warnf("%s", w)
			}
		}
	}
	p, err := plan()
	warn(p)
	if err != nil {
		return a.logErr(err)
	}
	if p.Stopped() {
		return a.stopped(sd, o, l, p, opt)
	}
	// The offers of the package scan of mac migrate, then the plan with
	// their items (D27).
	if p.Detection != nil {
		items := a.scanItems(p.Detection, o)
		l.Items, l.Scan = items, false
		p, err = plan()
		warn(p)
		if err != nil {
			return a.logErr(err)
		}
		if p.Stopped() {
			return a.stopped(sd, o, l, p, opt)
		}
	}
	// The clean-target rule. The migrate that the Mac sync starts edits only
	// keys of macos.toml, as the sync does, so it does not examine that file.
	// migrate also skips a values file whose one change that is not
	// committed is in [migrations] keep: it takes the answer (D69).
	var skip map[string]bool
	if o.auto && sd.Mac {
		skip = core.ValuesSkip(sd.Values)
	} else if l.Init {
		skip = keepSkip(sd)
	}
	dirty := func(p *core.PlanResult, more ...string) []string {
		return core.DirtyTargets(append(p.Paths(), more...), skip)
	}
	// A pick that the overrides file sets needs no answer here.
	overridden := func(p *core.PlanResult) func(values.Pick) bool {
		return func(pk values.Pick) bool {
			return slices.ContainsFunc(p.Overridden, func(ov values.Pick) bool { return ov.Owner == pk.Owner && ov.Key == pk.Key })
		}
	}
	if o.picksOnly && len(slices.DeleteFunc(slices.Clone(p.Picks), overridden(p))) == 0 {
		return fail.OK
	}
	if o.json {
		a.data = writeData{Plan: planDataOf(p), Outcomes: outcomesOf(nil)}
		if len(p.Pending) > 0 {
			return a.pendingJSON(p, o)
		}
	}
	// The rule applies before the first question, so that no answer is lost.
	// An answer goes to the file of the selection commands.
	if !o.dryRun && (len(p.Pending) > 0 || a.asksPick(slices.DeleteFunc(slices.Clone(p.Picks), overridden(p)), o)) {
		if code := a.stopDirty(dirty(p, sd.EditFile())); code != fail.OK {
			return code
		}
	}
	if len(p.Pending) > 0 {
		answered, code := a.ask(sd.Mac, p.Sel, o, p.AskOnly)
		if code != fail.OK {
			return code
		}
		l.Answers = nil
		for _, ans := range answered {
			l.Answers = append(l.Answers, core.Answer{Name: ans[0] + "." + ans[1], Value: ans[2]})
		}
		p, err = plan()
		warn(p)
		if err != nil {
			return a.logErr(err)
		}
	}
	// The picks of the { from } choices: the questions, or the line of each
	// one that stays without a pick. Their answers join the change list.
	// A pick that the overrides file sets gets no question: the warning of
	// the plan names that file.
	ask := slices.DeleteFunc(slices.Clone(p.Picks), overridden(p))
	if picks, code := a.askPicks(ask, o); code != fail.OK {
		return code
	} else if o.picksOnly && len(picks) == 0 {
		// No answer: the command prints the line of each pick and writes
		// nothing.
		a.pickLines(sd.Mac, ask)
		return fail.OK
	} else if len(picks) > 0 {
		l.Picks = picks
		p, err = plan()
		warn(p)
		if err != nil {
			return a.logErr(err)
		}
		if o.json {
			a.data = writeData{Plan: planDataOf(p), Outcomes: outcomesOf(nil)}
		}
	}
	// A pick that the overrides file sets gets no line either: a config set
	// does not change it.
	a.pickLines(sd.Mac, slices.DeleteFunc(slices.Clone(p.Picks), overridden(p)))
	a.reasons = append(a.reasons, p.Reasons...)
	for _, s := range p.Skipped {
		a.infof("%s", skipText(s))
	}

	if p.Empty() {
		a.nothingToChange()
		return fail.OK
	}
	entries := a.changeEntries(p)
	for _, f := range p.Files {
		entries = append(entries, entry{kind: f.Kind, path: a.show(f.Path)})
	}
	for _, r := range a.reasons {
		a.infof("%s", r)
	}
	a.printChanges(entries)
	if o.dryRun {
		a.warnDirty(dirty(p))
		a.keptSeeds(p.Seeds)
		a.printer().Success("Dry run: " + count(len(entries), "change") + ", nothing written")
		return fail.OK
	}
	if code := a.stopDirty(dirty(p)); code != fail.OK {
		return code
	}
	if done, code := a.consent(o.yes || o.auto, len(entries)); done {
		return code
	}
	opt.Step = a.step
	stop := a.syncSpin(p.FirstSetup && !o.noBootstrap)
	opt.Stdout, opt.Stderr = a.stdout, a.stderr
	code, putBack, outcomes, err := core.Apply(p, opt)
	stop()
	if o.json {
		a.data = writeData{Plan: planDataOf(p), Outcomes: outcomesOf(outcomes)}
	}
	if err != nil {
		a.logErr(err)
		return code
	}
	if putBack {
		a.infof("Put back %s as it was before the command", a.show(p.RestoredFile()))
	}
	a.keptSeeds(p.Seeds)
	return code
}

// changeEntries gives the lines of the change list of the writes of <p>
// before the sync: the removal scripts, the script before the writes, and
// each change.
func (a *app) changeEntries(p *core.PlanResult) []entry {
	var entries []entry
	add := func(changes []core.Change) {
		for _, c := range changes {
			kind := report.Changed
			switch {
			case c.Remove:
				kind = report.Removed
			case !core.Exists(c.Path):
				kind = report.New
			}
			entries = append(entries, entry{kind: kind, path: a.show(c.Path), note: c.Note})
		}
	}
	add(p.Removal)
	if p.Before != nil {
		entries = append(entries, entry{step: true, path: p.Before.Shown(), note: p.Before.Note})
	}
	add(p.Changes)
	return entries
}

// stopped ends a command whose plan a step stopped for a decision (D9): it
// shows the changes of the steps before it; a dry run writes nothing, else
// after the consent it writes them, with their records, and runs no sync.
// Then it prints the prompt, and gives code 6.
func (a *app) stopped(sd core.Side, o opts, l core.List, p *core.PlanResult, opt core.Options) fail.Code {
	command, side, root := cmdName(sd.Mac, "migrate"), migrate.Repo, sd.Root
	if sd.Mac {
		side, root = migrate.Macos, sd.Home()
	}
	if !l.Init && len(l.Items) > 0 {
		switch l.Items[0].Kind {
		case core.RemoveTool:
			command = cmdName(sd.Mac, "remove tool")
		case core.Replace:
			command = cmdName(sd.Mac, "replace tool")
		}
	}
	entries := a.changeEntries(p)
	if len(entries) > 0 {
		a.printChanges(entries)
	}
	data := writeData{Plan: planDataOf(p), Outcomes: outcomesOf(nil)}
	if !o.dryRun && len(entries) > 0 {
		var skip map[string]bool
		if l.Init {
			skip = keepSkip(sd)
		}
		if code := a.stopDirty(core.DirtyTargets(p.Paths(), skip)); code != fail.OK {
			return code
		}
		if done, code := a.consent(o.yes || o.auto, len(entries)); done {
			return code
		}
		opt.Step = a.step
		code, _, _, err := core.Apply(p, opt)
		if err != nil {
			a.logErr(err)
			return code
		}
	}
	return a.decision(sd.Clone, side, command, root, p.Items, data)
}

// keepSkip gives the values file of <sd> with [migrations] keep (repo.toml,
// or macos.toml on the Mac) when its one change that is not committed is in
// that list (D69).
func keepSkip(sd core.Side) map[string]bool {
	if sd.Mac {
		return core.KeepOnlySkip(sd.Values)
	}
	return core.KeepOnlySkip(values.RepoFile(sd.Values))
}

// scanItems gives the items of the package scan <d> of mac migrate (D27):
// each offered tool that the user accepts (each one with --yes), and as own
// [install] entries the installed entries of each declined tool and each
// installed entry of no tool.
func (a *app) scanItems(d *core.Detection, o opts) []core.Item {
	for _, n := range d.Notes {
		a.infof("%s", n)
	}
	var tools []string
	var pkgs []core.Package
	for _, t := range d.Offers {
		if o.yes || !a.interactive() {
			tools = append(tools, t)
			continue
		}
		var keys []string
		for _, p := range d.Installed[t] {
			keys = append(keys, p.Key)
		}
		_, _ = fmt.Fprintf(a.stdout, "? %s is installed (%s): select it? [Y/n] ", t, strings.Join(keys, ", "))
		line, _ := a.readLine()
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "", "y", "yes":
			tools = append(tools, t)
		default:
			pkgs = append(pkgs, d.Installed[t]...)
		}
	}
	pkgs = append(pkgs, d.Unknown...)
	return d.Items(tools, pkgs)
}

// skipText gives the line of a member of a pack that the command leaves out.
func skipText(s core.Skip) string {
	switch s.Why {
	case "hosts":
		return s.Tool + " is left out: its hosts leave out this host"
	case "selectable":
		return s.Tool + " is left out: it is not selectable; a tool that needs it selects it"
	case "root_only":
		return s.Tool + " is left out: it is root_only, and this repository is a submodule"
	}
	return s.Tool + " is left out"
}

// step prints a step of core.Apply.
func (a *app) step(s core.Step) {
	switch s.Kind {
	case core.Ran:
		_, _ = a.stderr.Write(s.Stderr)
		a.infof("Ran %s", s.Path)
	case core.Wrote:
		a.infof("Wrote %s", a.show(s.Path))
	case core.Removed:
		a.infof("Removed %s", a.show(s.Path))
	case core.Moved:
		a.infof("Moved %s to %s", a.show(s.Path), a.show(s.To))
	}
}

// entry is one line of the change list.
type entry struct {
	kind report.Kind
	step bool // A script that runs before the writes.
	path string
	note string
}

// migrateEntries gives the lines of the change list of a migration run:
// each file that it creates, changes or deletes.
func (a *app) migrateEntries(changes []migrate.Change) []entry {
	out := make([]entry, 0, len(changes))
	for _, c := range changes {
		kind := report.Changed
		switch {
		case c.Remove:
			kind = report.Removed
		case !core.Exists(c.Path):
			kind = report.New
		}
		out = append(out, entry{kind: kind, path: a.show(c.Path)})
	}
	return out
}

// decision ends a migration run that a step stopped for a decision (D9):
// it renders the prompt of the side with the items, prints it in one block
// (with --json, the prompt and the items go into the data of the envelope),
// and gives code 6. <data> is the data of the write command so far.
func (a *app) decision(clone, side, command, root string, items []migrate.Item, data writeData) fail.Code {
	prompt, err := migrate.Prompt(clone, side, command, root, items)
	if err != nil {
		return a.logErr(err)
	}
	if a.json {
		a.data = decisionDataOf(data, prompt, items)
	}
	a.printer().Warn(fmt.Sprintf("%s needs a decision: paste this prompt into your AI app", command))
	_, _ = fmt.Fprintln(a.stdout)
	_, _ = fmt.Fprint(a.stdout, strings.TrimRight(prompt, "\n")+"\n")
	_, _ = fmt.Fprintln(a.stdout)
	return fail.Decision
}

// printChanges prints the change list: a blank line, the header, one line for
// each entry with its glyph, the notes in one column, and a blank line.
func (a *app) printChanges(entries []entry) {
	width := 0
	for _, e := range entries {
		width = max(width, utf8.RuneCountInString(e.path))
	}
	_, _ = fmt.Fprintln(a.stdout)
	_, _ = fmt.Fprintln(a.stdout, "Changes")
	for _, e := range entries {
		mark := report.Mark(e.kind, a.styled)
		if e.step {
			mark = "▸"
			if !a.styled {
				mark = "run    "
			}
		}
		line := "  " + mark + " " + e.path
		if e.note != "" {
			line += strings.Repeat(" ", width-utf8.RuneCountInString(e.path)+2) + e.note
		}
		_, _ = fmt.Fprintln(a.stdout, line)
	}
	_, _ = fmt.Fprintln(a.stdout)
}

// nothingToChange ends a command that has nothing to do. The reasons of the
// command follow the first words.
func (a *app) nothingToChange() {
	text := "Nothing to change"
	for _, r := range a.reasons {
		text += " · " + r
	}
	a.printer().Success(text)
}

// keptSeeds lists each seed of a removed tool: the seed stays.
func (a *app) keptSeeds(seeds []string) {
	for _, p := range seeds {
		if !core.Exists(p) {
			continue
		}
		a.infof("kept seed %s of a removed tool - it is yours now; remove it when you do not need it", a.show(p))
	}
}

// ask gives the answer of each question of the selected tools that has no
// answer, and of each --answer, as (tool, key, value). An empty --answer is
// only for an optional or a group question. With --yes, a question without a
// key and an --answer is an error, and a group without an answer that is not
// empty, too. Without a terminal, too. In a terminal, it asks each such
// question in a field that starts with its proposal, and each question of a
// group without an answer that is not empty, until the group has one. With
// <only>, it asks only the questions of those tools.
func (a *app) ask(mac bool, sel *core.Selected, o opts, only map[string]bool) ([][3]string, fail.Code) {
	all := questions.Of(sel.Idx, sel.Tools)
	var flags []core.Answer
	for _, ans := range o.answers {
		flags = append(flags, core.FlagAnswer(ans))
	}
	given, err := core.CheckAnswers(sel, flags)
	if err != nil {
		return nil, a.logErr(err)
	}
	rc := fail.OK
	dir := a.home(mac)
	terminal := !o.yes && a.interactive()
	// The answers that the command writes: the flags, then the fields.
	answers := map[string]string{}
	for name, v := range given {
		answers[name] = v
	}
	filled := func(q questions.Question) bool {
		if v, ok := answers[q.Name()]; ok {
			return v != ""
		}
		v, ok := questions.Answer(sel.User, sel.Over, q)
		return ok && !questions.Empty(v)
	}
	groupEmpty := func(q questions.Question) bool {
		for _, m := range questions.Members(all, q) {
			if filled(m) {
				return false
			}
		}
		return true
	}
	// The groups without an answer that is not empty in the files and the
	// flags, and the last question of each group.
	open := map[string]bool{}
	last := map[string]int{}
	for i, qq := range all {
		if qq.Group != "" {
			open[qq.GroupName()] = groupEmpty(qq)
			last[qq.GroupName()] = i
		}
	}
	for i, qq := range all {
		if only != nil && !only[qq.Tool] {
			continue
		}
		name := qq.Name()
		inOpen := qq.Group != "" && open[qq.GroupName()]
		_, flagged := given[name]
		_, inFiles := questions.Answer(sel.User, sel.Over, qq)
		if !flagged && (!inFiles || inOpen) {
			switch {
			case terminal:
				v, code := a.askField(qq, dir)
				if code != fail.OK {
					return nil, code
				}
				answers[name] = v
			case !inOpen:
				hint := fmt.Sprintf("give it with --answer %s=<value>", name)
				if !qq.Necessary() {
					hint += fmt.Sprintf(", or leave it empty with --answer %s=", name)
				}
				a.fail(fmt.Sprintf("the question %s has no answer", name), hint)
				rc = fail.Usage
			}
		}
		if !inOpen || last[qq.GroupName()] != i {
			continue
		}
		members := questions.Members(all, qq)
		var keys []string
		for _, m := range members {
			keys = append(keys, m.Key)
		}
		if !terminal {
			a.fail(fmt.Sprintf("the group %s has no answer", qq.GroupName()), "give at least one with --answer <tool>.<key>=<value>: "+strings.Join(keys, ", "))
			rc = fail.Usage
			continue
		}
		for groupEmpty(qq) {
			_, _ = fmt.Fprintf(a.stdout, "Give at least one answer: %s\n", strings.Join(keys, ", "))
			for _, m := range members {
				v, code := a.askField(m, dir)
				if code != fail.OK {
					return nil, code
				}
				answers[m.Name()] = v
			}
		}
	}
	if rc != fail.OK {
		return nil, rc
	}
	var out [][3]string
	for _, qq := range all {
		if v, ok := answers[qq.Name()]; ok {
			out = append(out, [3]string{qq.Tool, qq.Key, v})
		}
	}
	return out, fail.OK
}

// askField asks <qq> in a field that starts with its proposal. An interrupt
// gives code 2.
func (a *app) askField(qq questions.Question, dir string) (string, fail.Code) {
	// The field starts with the detected value only, else it is empty. The
	// example is a part of the question line, never a start text: Enter on
	// an example writes a value that is not real. A detect with 2 or more
	// candidates gives a list.
	spec := field.Spec{Question: qq.Text + " (" + qq.Name() + ")", Note: qq.Note, Necessary: qq.Necessary()}
	cs := questions.Candidates(qq, dir)
	if v, from := questions.Proposal(qq, cs); from == "detect" {
		spec.Proposal = v
	}
	if len(cs) >= 2 {
		for _, c := range cs {
			spec.Choices = append(spec.Choices, field.Choice{Value: c.Value, Label: c.Label})
		}
	}
	if qq.Example != "" {
		spec.Question += " Example: " + qq.Example
	}
	ask := a.prompt
	if ask == nil {
		ask = func(s field.Spec) (string, error) { return field.Ask(a.stdin, a.stdout, s) }
	}
	v, err := ask(spec)
	if err != nil {
		a.errorf("the question %s has no answer", qq.Name())
		return "", fail.Usage
	}
	return v, fail.OK
}

// home gives the folder where the proposals of the questions come from:
// $HOME on the Mac, else the repository.
func (a *app) home(mac bool) string {
	if mac {
		return a.getenv("HOME")
	}
	return a.getenv("MISE_PROJECT_ROOT")
}

// questions is `bootstrap [mac] questions [tool...]`.
func (a *app) questions(mac bool, o opts) fail.Code {
	sd, c, code := a.side(mac, false, false)
	if c != nil {
		defer c.Cleanup()
	}
	if code != fail.OK {
		return code
	}
	if sd.Present() {
		if _, err := core.ReadRaw(sd, sd.Values); err != nil {
			return a.logErr(err)
		}
	}
	sel, err := core.SelectionOf(sd, sd.Values, sd.Values)
	if err != nil {
		return a.logErr(err)
	}
	return a.printQuestions(mac, sel, o)
}

// printQuestions prints the questions of the tools of <sel>, or of the tools
// that <o> names, as JSON or as text.
func (a *app) printQuestions(mac bool, sel *core.Selected, o opts) fail.Code {
	tools := sel.Tools
	if len(o.names) > 0 {
		for _, n := range o.names {
			if sel.Idx.Manifests[n] == nil {
				a.errorf("%s is not a bootstrap tool", n)
				return fail.Missing
			}
		}
		tools = o.names
	}
	type row struct {
		Tool     string  `json:"tool"`
		Key      string  `json:"key"`
		Question string  `json:"question"`
		Proposal *string `json:"proposal"`
		Source   *string `json:"source"`
		// Candidates are the lines of the detect, in their order; empty
		// without a detect or with a detect that fails.
		Candidates []questions.Candidate `json:"candidates"`
		Answer     any                   `json:"answer"`
		Group      string                `json:"group"`
		Note       string                `json:"note"`
		Optional   bool                  `json:"optional"`
		// state is the text state of a question without an answer that is
		// not an error: "optional" or "group".
		state string
		// gone: a question of a group without an answer that is not empty.
		gone bool
	}
	rows := []row{}
	dir := a.home(mac)
	all := questions.Of(sel.Idx, tools)
	for _, qq := range all {
		r := row{Tool: qq.Tool, Key: qq.Key, Question: qq.Text, Group: qq.Group, Note: qq.Note, Optional: qq.Optional, Candidates: []questions.Candidate{}}
		if qq.Group != "" {
			r.gone = !questions.GroupAnswered(all, qq, sel.User, sel.Over)
			if !r.gone {
				r.state = "group"
			}
		} else if qq.Optional {
			r.state = "optional"
		}
		if cs := questions.Candidates(qq, dir); len(cs) > 0 {
			r.Candidates = cs
		}
		if v, from := questions.Proposal(qq, r.Candidates); from != "" {
			r.Proposal, r.Source = &v, &from
		}
		if v, ok := questions.Answer(sel.User, sel.Over, qq); ok {
			r.Answer = v
		}
		rows = append(rows, r)
	}
	if o.json {
		// Run prints the envelope with the rows in data.
		a.data = rows
		return fail.OK
	}
	out := report.NewPrinter(a.stdout, a.styled)
	if len(rows) == 0 {
		out.Success("No questions")
		return fail.OK
	}
	width := 0
	for _, r := range rows {
		width = max(width, utf8.RuneCountInString(r.Key))
	}
	pad := strings.Repeat(" ", width+5)
	tool, answered, others := "", 0, 0
	for _, r := range rows {
		if r.Tool != tool {
			if tool != "" {
				_, _ = fmt.Fprintln(a.stdout)
			}
			tool = r.Tool
			_, _ = fmt.Fprintln(a.stdout, tool)
		}
		_, _ = fmt.Fprintf(a.stdout, "  %-*s   %s\n", width, r.Key, r.Question)
		answer := ""
		switch {
		case r.Answer != nil && !r.gone:
			answered++
			answer = fmt.Sprint(r.Answer)
			line := pad + report.Glyph("ok", a.styled)
			if answer != "" {
				line += " " + shortValue(answer)
			}
			_, _ = fmt.Fprintln(a.stdout, line)
		case r.state == "optional":
			others++
			_, _ = fmt.Fprintf(a.stdout, "%s%s no answer (optional)\n", pad, report.Glyph("info", a.styled))
		case r.state == "group":
			others++
			_, _ = fmt.Fprintf(a.stdout, "%s%s no answer (group %s has an answer)\n", pad, report.Glyph("info", a.styled), r.Group)
		default:
			_, _ = fmt.Fprintf(a.stdout, "%s%s no answer\n", pad, report.Glyph("error", a.styled))
		}
		if len(r.Candidates) >= 2 {
			for _, c := range r.Candidates {
				_, _ = fmt.Fprintf(a.stdout, "%s%s candidate: %s\n", pad, report.Glyph("info", a.styled), c.Label)
			}
		} else if r.Proposal != nil && *r.Proposal != answer {
			_, _ = fmt.Fprintf(a.stdout, "%s%s proposal (%s): %s\n", pad, report.Glyph("info", a.styled), *r.Source, shortValue(*r.Proposal))
		}
	}
	_, _ = fmt.Fprintln(a.stdout)
	text := count(len(rows), "question")
	if answered > 0 {
		text += fmt.Sprintf(" · %d answered", answered)
	}
	if without := len(rows) - answered - others; without > 0 {
		text += fmt.Sprintf(" · %d without an answer", without)
	}
	out.Info(text)
	return fail.OK
}

// shortValue gives <v>, or for a value longer than 40 characters its first
// 20 characters, "…" and its last 4 characters.
func shortValue(v string) string {
	r := []rune(v)
	if len(r) <= 40 {
		return v
	}
	return string(r[:20]) + "…" + string(r[len(r)-4:])
}
