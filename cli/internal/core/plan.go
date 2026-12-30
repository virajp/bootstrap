package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/manifest"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/repo"
	"github.com/virajp/bootstrap/cli/internal/scripts"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
	"github.com/virajp/bootstrap/cli/internal/yqedit"
)

// The first line of a new values file.
const (
	RepoHeader  = "# The values of bootstrap for this repository. See docs/sync/index.md of bootstrap."
	ToolsHeader = "# The tools of bootstrap for this repository, and their values. See docs/sync/index.md of bootstrap."
	PacksHeader = "# The own packs of bootstrap for this repository. See docs/sync/index.md of bootstrap."
	MacHeader   = "# The values of the Mac sync of bootstrap. See docs/setup/index.md."
)

// ItemKind is the kind of an item of the change list.
type ItemKind int

// The kinds of an item.
const (
	// AddTool selects the tools of Names and their new dependencies.
	AddTool ItemKind = iota + 1
	// AddPack selects the members of the packs of Names, without the members
	// of Exclude, and their new dependencies, and records the packs on the
	// projects of Projects.
	AddPack
	// RemoveTool removes the tools of Names, and each dependency with no
	// table that no other tool needs.
	RemoveTool
	// Replace runs the migrate script of New for Old and swaps the tools.
	Replace
	// AddPackage writes Package to the own [install] of macos.toml (Mac
	// only).
	AddPackage
	// SetValue writes Value to the key Key of the table of the tool of Names
	// in the values file: detect writes the installed choice of a tool.
	SetValue
)

// Item is one item of the change list.
type Item struct {
	Kind     ItemKind
	Names    []string // AddTool, RemoveTool: the tools; AddPack: the packs.
	Exclude  []string // AddPack: the member keys that the pack does not add.
	Projects []string // AddPack, repo side: the projects that record the packs.
	Old, New string   // Replace.
	Package  Package  // AddPackage.
	// Key and Value: SetValue.
	Key, Value string
	// Pack is the pack whose deselect a RemoveTool item is, or empty. Plan
	// does not read it; the TUI shows the item as one change of the pack.
	Pack string
}

// Answer is the answer of a question <tool>.<key>; "" is an empty answer.
// Flag is the text of the --answer flag that gives it: Plan reads the name
// and the value from it, and examines it. An answer with no Flag (the answer
// of a field) is not examined.
type Answer struct {
	Name, Value string
	Flag        string
}

// FlagAnswer gives the answer of the flag --answer <text>.
func FlagAnswer(text string) Answer {
	name, value, _ := strings.Cut(text, "=")
	return Answer{Name: name, Value: value, Flag: text}
}

// List is the change list of a command.
type List struct {
	// Init creates the values file, or migrates its old form, and asks the
	// questions of each selected tool. A new values file gets the key format
	// and a table for each member of the pack base (add pack base).
	Init    bool
	Items   []Item
	Answers []Answer
	// ConfigRepo is the key config_repo of macos.toml that mac migrate writes
	// (--config-repo), or empty.
	ConfigRepo string
	// Projects are the [projects.<name>] tables to add to repo.toml, and
	// Links the project names to add to the projects list of each tool
	// (detect --add, repo side).
	Projects []projects.Project
	Links    []Link
	// Picks are the answers of the { from } choices of the new selection,
	// which Plan writes to the values file with the other changes.
	Picks []PickAnswer
	// Scan: mac migrate runs the package scan of mac detect after the
	// format steps, when its run moves macos.toml to the format of the
	// [install] table or makes a new macos.toml (D27). Plan then gives the
	// result in PlanResult.Detection, and plans no more: the caller asks the
	// offers, and plans again with their items and no Scan.
	Scan bool
	// Config are the edits of the values files, which bootstrap config makes
	// one by one. Plan applies the edits of repo.toml, releases.toml and
	// packs.toml, and the ones of MacValues, before Projects and Items, and the edits of a tool after
	// Items, before Links, Answers and Picks. A plan with Init does not read
	// them.
	Config []ConfigEdit
	// Unrecord are the records of packs on projects that go from repo.toml,
	// after Projects and before Items; no tool leaves with a record. A record
	// that is not there is no problem. A plan with Init does not read them.
	Unrecord []Record
	// AskAll asks each open question of a selected tool, not only the ones of
	// the tools that the list adds. With no change in the list, the plan is of
	// bootstrap sync (syncOnly): a pick that is still missing stops it.
	AskAll bool
	// Keep holds the ids of the open points that the user keeps. The steps and
	// the removal scripts give no item for them, and a plan that does not stop
	// adds them to [migrations] keep of repo.toml (macos.toml on the Mac).
	Keep []string
}

// Record is the record of the pack Pack on the project Project of repo.toml.
type Record struct{ Pack, Project string }

// syncOnly tells if <l> is the list of a sync: AskAll with no change. Its
// answers and its picks are no change of the list.
func (l List) syncOnly() bool {
	return l.AskAll && !l.Init && len(l.Items) == 0 && len(l.Projects) == 0 && len(l.Links) == 0 &&
		len(l.Config) == 0 && len(l.Unrecord) == 0
}

// removes tells if an item of <l> can drop a tool, whose removal script can
// ask for a decision.
func (l List) removes() bool {
	return !l.Init && slices.ContainsFunc(l.Items, func(it Item) bool { return it.Kind == RemoveTool || it.Kind == Replace })
}

// Skip is a member of a pack that add pack leaves out, and why: "hosts"
// (its hosts leave out this host), "selectable" (selectable = false) or
// "root_only" (the repository is a submodule).
type Skip struct{ Tool, Why string }

// ValueChange is a value that a pack writes into the values file: Value goes
// to the key Key of the table of the tool Tool. Pack is the pack whose member
// has the value. For a list, Value holds only the items that it adds.
type ValueChange struct {
	Pack, Tool, Key string
	Value           any
}

// String gives the change as the plan shows it.
func (v ValueChange) String() string {
	l, ok := v.Value.([]any)
	if !ok {
		return "set " + v.Tool + "." + v.Key + " = " + source.Show(v.Value)
	}
	items := make([]string, len(l))
	for i, e := range l {
		items[i] = source.Show(e)
	}
	return "add " + strings.Join(items, ", ") + " to " + v.Tool + "." + v.Key
}

// Script is one script of a tool that Apply runs before the writes.
type Script struct {
	Runner scripts.Runner
	Job    scripts.Job
	Note   string
}

// Shown gives the path of the script for a message.
func (s *Script) Shown() string { return s.Runner.ShownPath(s.Job.Tool, s.Job.Name) }

// PlanResult is the result of Plan.
type PlanResult struct {
	Side
	Cur     []byte // The edited file (Side.EditFile) before the command.
	Existed bool
	Next    []byte // The edited file after the command, with the answers.
	// RepoNew is the new repo.toml of init, or nil when it exists.
	RepoNew []byte
	// Migrated: migrate ran the steps of a migration (D7).
	Migrated bool
	Notes    []string
	// Changes are the writes before the sync: the values file first, then
	// the changes of a migration.
	Changes []Change
	// Removal holds the changes of the removal scripts of the dropped
	// tools (D17): Apply writes them first.
	Removal []Change
	// Items are the open points of a step that stopped for a decision
	// (D9): the plan then holds the changes of the steps before it, and has
	// no sync.
	Items []migrate.Item
	// Detection is the package scan of mac migrate (List.Scan), or nil.
	Detection *Detection
	// Sel is the selection of the new values file, before the answers.
	Sel *Selected
	// AskOnly holds the tools whose questions the command asks; nil for
	// each tool.
	AskOnly map[string]bool
	// Pending are the questions with no answer. Plan runs no dry run while
	// a question is pending: the caller asks them, and plans again with the
	// answers.
	Pending []questions.Question
	// Picks are the picks of the { from } choices of the new selection that
	// need an answer (values.Pick.Missing), after the answers of List.Picks.
	Picks []values.Pick
	// Overridden are the picks of Picks that the overrides file sets and
	// that need an answer (a wrong pick, or no pick with 2 or more
	// candidates): no answer changes them, so the caller asks no question for them.
	Overridden []values.Pick
	// MacMigrate: the plan is of mac migrate, which runs no sync. On a Mac
	// with no manifest, FirstSetup is true, and Apply runs the first setup
	// of the Mac (macos.FirstSetupFlag) in place of the sync.
	MacMigrate bool
	FirstSetup bool
	// Files are the files that the sync writes, changes or removes, sorted.
	// For mac migrate, they are the files of the first setup, or none.
	Files    []target.Planned
	Before   *Script  // A script that runs after the consent, before the writes.
	Seeds    []string // The seeds of the removed tools that stay.
	Reasons  []string // Why the command has nothing to add.
	Warnings []string // The lines that the caller shows first.
	Skipped  []Skip   // The members of a pack that add pack leaves out.
	// Unneeded are the tools with a [tools.<name>] table that no other tool
	// needs after a RemoveTool or a Replace item, sorted: UnneededLine gives
	// the line of each one. It is empty for a list with no such item.
	Unneeded []string
	// PackValues are the values that the packs write into the values file.
	PackValues []ValueChange

	// scanDue: the run of the steps moved macos.toml to scanFormat, or
	// makes a new macos.toml (D27).
	scanDue bool
	// states holds each pick of the selection, after the answers of
	// List.Picks (PicksOf).
	states []PickState
	// config: the list has config edits. The plan then reads its values
	// between two steps without the rule of the projects of the tools, because
	// checkConfig examines the end state (D20).
	config bool
	// The kind of the list, for DirtyFor: init is List.Init, syncOnly and
	// removes are the functions of List. Apply reads syncOnly too.
	init, syncOnly, removes bool
	// keep is List.Keep.
	keep []string
	// records are the calls of recordPack, which rebase makes again.
	records []packRecord
}

// packRecord is a pack that an item records on projects.
type packRecord struct {
	pack     string
	projects []string
}

// Stopped tells if a step stopped the plan for a decision (D9).
func (p *PlanResult) Stopped() bool { return len(p.Items) > 0 }

// Empty tells if the plan changes nothing.
func (p *PlanResult) Empty() bool {
	return len(p.Changes) == 0 && len(p.Removal) == 0 && len(p.Files) == 0 && p.Before == nil
}

// Paths gives each path that the plan writes.
func (p *PlanResult) Paths() []string {
	return append(append(Paths(p.Removal), Paths(p.Changes)...), PlanPaths(p.Files)...)
}

// Dirty is the check of the clean-target rule for the plan: each path that
// it writes and that has changes that are not committed.
func (p *PlanResult) Dirty() []string { return DirtyTargets(p.Paths(), nil) }

// DirtyFor is Dirty with the exceptions of each kind of plan:
//
//   - a plan of migrate, and a plan that removes a tool, skip a values file
//     whose one change that is not committed is in [migrations] keep: they
//     take the answer (D69, D75).
//   - a sync skips the values files (ValuesSkip): the plan of a list with
//     AskAll and no change, and with <sync> the files of a sync, or the
//     migrate that the Mac sync starts, which edits only keys of macos.toml.
//
// The rule applies before the first question, so that no answer is lost: with
// a pending question, the edited file counts too. In the plan of a sync, a
// pending question or an open pick makes each values file count. <more> are
// more paths to examine.
func (p *PlanResult) DirtyFor(sync bool, more ...string) []string {
	paths := append(p.Paths(), more...)
	open := len(p.Pending) > 0
	if open {
		paths = append(paths, p.EditFile())
	}
	var skip map[string]bool
	switch {
	case p.syncOnly:
		if open || len(p.OpenPicks()) > 0 {
			paths = append(paths, p.EditFile())
			if !p.Mac {
				paths = append(paths, values.RepoFile(p.Values))
			}
		} else if len(p.Changes) == 0 && len(p.Removal) == 0 {
			skip = ValuesSkip(p.Values)
		}
	case sync && (p.Mac || !p.init):
		skip = ValuesSkip(p.Values)
	case p.init || p.removes:
		file := p.Values
		if !p.Mac {
			file = values.RepoFile(p.Values)
		}
		skip = KeepOnlySkip(file)
	}
	return DirtyTargets(paths, skip)
}

// edit applies <edits> to p.Next.
func (p *PlanResult) edit(edits []yqedit.Edit) error {
	next, err := yqedit.Apply(p.Next, edits)
	if err == nil {
		p.Next = next
	}
	return err
}

func join(errs []error) error { return errors.Join(errs...) }

// q is a string as a TOML string. For an expression of EditTOML, use YQ.
func q(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func tmpDir() string {
	if d := os.Getenv("TMPDIR"); d != "" {
		return d
	}
	return "/tmp"
}

// Plan plans the change list <l> on the side <sd>: it applies the items in
// order to a temporary copy of the values file, examines the answers, finds
// the questions with no answer, and runs the dry run of the sync with the new
// values file. It writes nothing. It gives each problem as an error; the
// result also comes with an error, for its Warnings.
func Plan(sd Side, l List, o Options) (_ *PlanResult, planErr error) {
	p := &PlanResult{Side: sd, MacMigrate: sd.Mac && l.Init, init: l.Init, syncOnly: l.syncOnly(), removes: l.removes(), keep: l.Keep}
	unrecorded := false // A record left, so repo.toml changes.
	p.FirstSetup = p.MacMigrate && macos.NeedsFirstSetup(os.Getenv)
	var st *State
	var cfg *configRules // The rules of List.Config, or nil with no edit.
	if l.Init {
		if err := p.initValues(); err != nil || p.Stopped() {
			return p, err
		}
	} else {
		var err error
		if st, err = Open(sd); err != nil {
			return p, err
		}
		p.Cur, p.Existed, p.Next = st.Cur, true, st.Cur
		p.AskOnly = map[string]bool{}
		if len(l.Config) > 0 {
			cfg, p.config = p.configRules(st.Sel.Idx), true
			if err := p.configEdits(cfg, l.Config, false); err != nil {
				return p, err
			}
		}
		if err := p.addProjects(l.Projects); err != nil {
			return p, err
		}
		if unrecorded, err = p.unrecord(l.Unrecord); err != nil {
			return p, err
		}
	}

	// A temporary copy of the values, with the overrides, for the selection
	// and the plan.
	tmp, err := os.MkdirTemp(tmpDir(), "bootstrap-init.")
	if err != nil {
		return p, problem(fail.Other, "cannot create a temp folder", "")
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	tmpValues, tmpEdit, err := p.layout(tmp)
	if err != nil {
		return p, err
	}
	// D60: a message names the real values, not their temporary copy.
	defer func() { planErr = realPaths(planErr, tmpValues, sd.Values) }()
	write := func() error {
		if err := os.WriteFile(tmpEdit, p.Next, 0o644); err != nil {
			return problem(fail.Other, "cannot write a temp file", "")
		}
		return nil
	}
	if err := write(); err != nil {
		return p, err
	}
	// The package scan of mac migrate (D27), on the migrated values.
	if l.Init && l.Scan && p.scanDue {
		st, err := p.tmpState(tmpValues)
		if err != nil {
			return p, err
		}
		d, err := DetectState(st)
		if err != nil {
			return p, err
		}
		p.Detection = d
		return p, nil
	}

	// The items see the edits of repo.toml, releases.toml and packs.toml, and
	// the removed records.
	if cfg != nil && len(cfg.touched) > 0 || unrecorded {
		if st, err = p.tmpState(tmpValues); err != nil {
			return p, err
		}
	}
	items := l.Items
	var dropped []string
	newFile := l.Init && !p.Existed && !p.Migrated
	if len(items) > 0 || newFile {
		if st == nil {
			if st, err = p.tmpState(tmpValues); err != nil {
				return p, err
			}
		}
		// A new values file gets the members of base, as add pack base does
		// (D6, D16 c).
		if newFile && st.Packs.HasPack(selection.BasePack) {
			items = append([]Item{{Kind: AddPack, Names: []string{selection.BasePack}}}, items...)
		}
		pl := newPlanner(st, p, o, l.Answers)
		pl.noOwn = l.Init
		for _, it := range items {
			if err := pl.item(it); err != nil {
				return p, err
			}
		}
		if pl.recorded {
			text, _ := p.content(values.RepoFile(sd.Values))
			if err := os.WriteFile(values.RepoFile(tmpValues), text, 0o644); err != nil {
				return p, problem(fail.Other, "cannot write a temp file", "")
			}
		}
		var edits []yqedit.Edit
		if edits, dropped, err = pl.finish(); err != nil {
			return p, err
		}
		if len(edits) > 0 {
			// A [tools] table without a tool goes.
			if err := p.edit(append(edits, yqedit.PruneEdit("tools"))); err != nil {
				return p, err
			}
			if err := write(); err != nil {
				return p, err
			}
		}
	}
	if cfg != nil && slices.ContainsFunc(l.Config, func(e ConfigEdit) bool { return e.File == ToolValues }) {
		cfg.selected = func(*source.Index) ([]string, error) {
			sel, err := p.selection(tmpValues)
			if err != nil {
				return nil, err
			}
			tools := sel.Tools
			cfg.selected = func(*source.Index) ([]string, error) { return tools, nil }
			return tools, nil
		}
		if err := p.configEdits(cfg, l.Config, true); err != nil {
			return p, err
		}
		if err := write(); err != nil {
			return p, err
		}
	}
	if len(l.Links) > 0 && st != nil {
		var edits []yqedit.Edit
		raw, err := rawTOML(p.Next, p.Show(p.EditFile()))
		if err != nil {
			return p, err
		}
		for _, ln := range l.Links {
			have := projects.Links(raw, ln.Tool)
			_, inFile := keyOf(raw.Get("tools"), ln.Tool, "projects").([]any)
			var news []any
			for _, n := range ln.Projects {
				if !slices.Contains(have, n) && !slices.Contains(news, any(n)) {
					news = append(news, n)
				}
			}
			switch {
			case !inFile:
				edits = append(edits, yqedit.SetEdit(news, "tools", ln.Tool, "projects"))
			case len(news) > 0:
				edits = append(edits, yqedit.AddEdit(news, "tools", ln.Tool, "projects"))
			}
			p.Notes = append(p.Notes, "link "+ln.Tool+" to "+strings.Join(ln.Projects, ", "))
		}
		if err := p.edit(edits); err != nil {
			return p, err
		}
		if err := write(); err != nil {
			return p, err
		}
	}
	if l.Init || l.AskAll {
		p.AskOnly = nil
	}

	// The questions and the answers.
	sel, err := p.selection(tmpValues)
	if err != nil {
		return p, err
	}
	p.Sel = sel
	// The removal scripts of the dropped tools, and the overrides of the
	// keys that no selected tool ships after the removal (D17).
	if len(dropped) > 0 {
		if !o.allPicks && !o.check {
			if err := p.runRemoval(dropped); err != nil || p.Stopped() {
				return p, err
			}
			if err := p.rebase(l, sel.Idx, tmpValues); err != nil {
				return p, err
			}
		}
		if err := p.dropOverrides(sel, write); err != nil {
			return p, err
		}
	}
	if err := p.writeKeep(tmpValues, write); err != nil {
		return p, err
	}
	given, err := CheckAnswers(sel, l.Answers)
	if err != nil {
		return p, err
	}
	p.Pending = Pending(sel, given, p.AskOnly)
	if sd.Mac && l.ConfigRepo != "" {
		if err := p.edit([]yqedit.Edit{yqedit.SetEdit(l.ConfigRepo, "config_repo")}); err != nil {
			return p, err
		}
		p.Notes = append(p.Notes, "set config_repo")
		if err := write(); err != nil {
			return p, err
		}
	}
	if len(given) > 0 {
		var edits []yqedit.Edit
		for _, qq := range questions.Of(sel.Idx, sel.Tools) {
			if v, ok := given[qq.Name()]; ok {
				edits = append(edits, yqedit.SetEdit(v, "tools", qq.Tool, qq.Key))
				p.Notes = append(p.Notes, "answer "+qq.Name())
			}
		}
		if err := p.edit(edits); err != nil {
			return p, err
		}
		if err := write(); err != nil {
			return p, err
		}
	}
	if o.check {
		if cfg == nil {
			return p, nil
		}
		if err := p.checkConfig(cfg); err != nil {
			return p, err
		}
		return p, p.checkChoices(sel, l.Config)
	}
	if err := p.writePicks(sel, tmpValues, l.Picks, o.PicksOnly, write); err != nil {
		return p, err
	}
	if cfg != nil {
		if err := p.checkConfig(cfg); err != nil {
			return p, err
		}
	}
	if o.allPicks {
		return p, nil
	}
	// With no pick answer, a plan of the picks only ends here: the caller
	// asks the picks or prints their lines, and with an answer plans again.
	if o.PicksOnly && len(l.Picks) == 0 {
		return p, nil
	}
	if len(p.Pending) > 0 {
		return p, nil
	}
	// A command that writes the values file also adds the missing tables of
	// the required members of base, so the sync of Apply finds none and the
	// values file is written one time (D21 d). A command that does not write
	// it leaves them to the sync (D14 d).
	if !p.Existed || !bytes.Equal(p.Next, p.Cur) {
		if err := p.requiredTables(sel, write); err != nil {
			return p, err
		}
	}
	if !p.Existed || !bytes.Equal(p.Next, p.Cur) {
		p.Changes = append([]Change{{Path: sd.EditFile(), Content: p.Next, Note: strings.Join(p.Notes, "; ")}}, p.Changes...)
	} else if len(p.Notes) > 0 && len(p.Changes) > 0 {
		// The steps of a migration that leave the values file as it is: the
		// first change carries their notes, so the change list names them.
		p.Changes[0].Note = strings.Join(append(append([]string{}, p.Notes...), p.Changes[0].Note), "; ")
	}

	// The sync of bootstrap sync stops on a missing pick, so its plan runs no
	// dry run before the first answer to an open pick: the caller asks the
	// picks, and plans again with the answers.
	if p.syncOnly && len(l.Picks) == 0 && len(p.OpenPicks()) > 0 {
		return p, nil
	}

	// The plan of the sync, with the new values file.
	run := frontEnd(sd.Mac)
	envKey, envVal := "BOOTSTRAP_VALUES", tmpValues
	if sd.Mac {
		envVal = tmp
	}
	old, had := os.LookupEnv(envKey)
	_ = os.Setenv(envKey, envVal)
	repo.Moving = p.moving()
	repo.ValuesAs = sd.Values
	repo.Unchecked = !sd.Mac && p.writesOutside()
	if sd.Mac {
		macos.PlannedManifest = p.plannedManifest(tmp)
	}
	args := SyncArgs(sd.Mac, true, o.NoBootstrap)
	if p.FirstSetup {
		args = append(args, macos.FirstSetupFlag)
	}
	if !p.syncOnly {
		// A missing pick never stops the plan of a change: the next sync stops
		// on it (D16 b).
		args = append(args, macos.NoPickFlag)
	}
	planned, _, pc := run(args, io.Discard, io.Discard)
	if pc != fail.OK {
		// Again, with the output, so the messages show.
		out, errw := o.writers()
		_, _, pc = run(args, out, errw)
	}
	repo.Moving, repo.ValuesAs, repo.Unchecked = nil, "", false
	macos.PlannedManifest = ""
	if had {
		_ = os.Setenv(envKey, old)
	} else {
		_ = os.Unsetenv(envKey)
	}
	if pc != fail.OK {
		return p, &Problem{Code: pc}
	}
	// The temporary copy is not a change; the sync can show it by its real
	// path.
	realTmp := tmp
	if r, err := filepath.EvalSymlinks(tmp); err == nil {
		realTmp = r
	}
	// A file of the changes (the manifest that a migration moves) shows
	// once.
	seen := map[string]bool{}
	for _, ch := range append(append([]Change(nil), p.Removal...), p.Changes...) {
		seen[ch.Path] = true
	}
	if p.MacMigrate && !p.FirstSetup {
		// mac migrate writes no file of a tool: bootstrap mac sync does.
		planned = nil
	}
	for _, f := range planned {
		if strings.HasPrefix(f.Path, tmp+"/") || strings.HasPrefix(f.Path, realTmp+"/") || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		p.Files = append(p.Files, f)
	}
	sort.Slice(p.Files, func(i, j int) bool { return p.Files[i].Path < p.Files[j].Path })
	return p, nil
}

// writePicks examines the pick answers <answers> against the picks of the
// selection <sel> of the values <file>, adds each one to p.Next and writes
// the temporary copy again with <write>, and keeps in p.Picks the picks that
// still need an answer. An empty answer clears a wrong pick: it removes the
// pick of the values file, or sets it to "" when a layer below the values
// file (a default, a contribution or a derive script) gives the wrong pick.
// A pick that the overrides file sets wins over each answer: an answer to it
// is a problem with code 2, and when it needs an answer (a wrong pick, or no
// pick with 2 or more candidates) it goes in p.Overridden too, with a
// warning that names that file. A merge that fails stops the answers, and
// with <picksOnly> the plan: else, with no answer, the sync reports its
// problems. It also keeps each pick in p.states.
func (p *PlanResult) writePicks(sel *Selected, file string, answers []PickAnswer, picksOnly bool, write func() error) error {
	pm := &pickMerge{sd: p.Side, sel: sel, file: file}
	picks, err := pm.picks(nil)
	if err != nil && (len(answers) > 0 || picksOnly) {
		return err
	}
	if err := CheckPicks(picks, answers); err != nil {
		return err
	}
	p.Overridden = nil
	over := map[int]bool{}
	p.states = make([]PickState, len(picks))
	for i, pk := range picks {
		p.states[i] = PickState{Pick: pk, Set: setIn(pk.Owner, pk.Key, append([]*source.Obj{sel.Over, sel.User}, pm.lower...)...)}
		if valueAt(sel.Over, pk.Owner, pk.Key) == nil {
			continue
		}
		over[i], p.states[i].Overridden = true, true
		if !pk.Missing() {
			continue
		}
		p.Overridden = append(p.Overridden, pk)
		if pk.Wrong() {
			p.Warnings = append(p.Warnings, fmt.Sprintf("%s of %s is %s in %s, which wins over %s, and it is not one of the tools that give %s - change it there",
				pk.Key, pk.Owner, pk.Tool, p.overridesShown(), p.overriddenShown(pk.Owner), pk.From))
		} else {
			p.Warnings = append(p.Warnings, fmt.Sprintf("%s of %s has no pick in %s, which wins over %s - the candidates are %s - change it there",
				pk.Key, pk.Owner, p.overridesShown(), p.overriddenShown(pk.Owner), source.ChoiceList(pk.Candidates)))
		}
	}
	var errs []error
	for _, ans := range answers {
		if over[pickIndex(picks, ans)] {
			errs = append(errs, problem(fail.Usage, fmt.Sprintf("%s of %s is set in %s, which wins over each answer", ans.Key, ans.Tool, p.overridesShown()), "change it there"))
		}
	}
	if err := join(errs); err != nil {
		return err
	}
	// The picks of the user values that an empty answer clears: the merge
	// without them tells if a lower layer gives a wrong pick.
	var lower []values.Pick
	var cleared []PickAnswer
	for _, ans := range answers {
		if ans.Value == "" && sel != nil && valueAt(sel.User, ans.Tool, ans.Key) != nil {
			cleared = append(cleared, ans)
		}
	}
	if len(cleared) > 0 {
		user := sel.User
		for _, ans := range cleared {
			user = without(user, append([]string{ans.Tool}, strings.Split(ans.Key, ".")...))
		}
		if lower, err = pm.picks(user); err != nil {
			return err
		}
	}
	var edits []yqedit.Edit
	for _, ans := range answers {
		i := pickIndex(picks, ans)
		path := strings.Split(ans.Key, ".")
		at := append([]string{"tools", ans.Tool}, path...)
		if ans.Value != "" {
			picks[i].Tool = ans.Value
			p.states[i].Tool, p.states[i].Set = ans.Value, true
			edits = append(edits, yqedit.SetEdit(ans.Value, at...))
			p.Notes = append(p.Notes, "pick "+ans.Value+" for "+ans.Key+" of "+ans.Tool)
			continue
		}
		userSets := valueAt(sel.User, ans.Tool, ans.Key) != nil
		lowerWrong := !userSets && picks[i].Wrong()
		if userSets {
			if j := pickIndex(lower, ans); j >= 0 {
				lowerWrong = lower[j].Wrong()
			}
		}
		switch {
		case lowerWrong:
			// The values file clears the wrong pick of a lower layer.
			edits = append(edits, yqedit.SetEdit("", at...))
			p.Notes = append(p.Notes, "clear the pick of "+ans.Key+" of "+ans.Tool)
		case userSets:
			edits = append(edits, yqedit.DelEdit(at...))
			// Each table of the key path that is now empty goes; the
			// [tools.<tool>] table stays.
			for n := len(path) - 1; n > 0; n-- {
				edits = append(edits, yqedit.PruneEdit(at[:2+n]...))
			}
			p.Notes = append(p.Notes, "remove the pick of "+ans.Key+" of "+ans.Tool)
		default:
			continue
		}
		picks[i].Tool = ""
		if len(picks[i].Candidates) == 1 {
			picks[i].Tool = picks[i].Candidates[0]
		}
		p.states[i].Tool, p.states[i].Set = picks[i].Tool, false
		if j := pickIndex(lower, ans); j >= 0 && !lowerWrong {
			// The pick of a lower layer is the pick again.
			p.states[i].Tool, p.states[i].Set = lower[j].Tool, setIn(ans.Tool, ans.Key, pm.lower...)
		}
	}
	p.Picks = nil
	for _, pk := range picks {
		if pk.Missing() {
			p.Picks = append(p.Picks, pk)
		}
	}
	if len(edits) == 0 {
		return nil
	}
	if err := p.edit(edits); err != nil {
		return err
	}
	return write()
}

// overridesShown gives the overrides file of the side in a message:
// macos.overrides.toml next to macos.toml, or the [overrides.tools.*]
// tables of tools.toml.
func (p *PlanResult) overridesShown() string {
	if p.Mac {
		return p.Show(values.OverridesPath(p.Values))
	}
	return "[overrides.tools] of " + p.Show(values.ToolsFile(p.Values))
}

// overriddenShown gives the place of the values of <owner> that the
// overrides file wins over in a message: macos.toml, or the [tools.<owner>]
// table of tools.toml.
func (p *PlanResult) overriddenShown(owner string) string {
	if p.Mac {
		return p.Show(p.EditFile())
	}
	return "[tools." + owner + "] of " + p.Show(values.ToolsFile(p.Values))
}

// pickIndex gives the index in <picks> of the pick of the answer <ans>, or
// -1.
func pickIndex(picks []values.Pick, ans PickAnswer) int {
	return slices.IndexFunc(picks, func(pk values.Pick) bool { return pk.Owner == ans.Tool && pk.Key == ans.Key })
}

// valueAt gives the value of the dotted key <key> of the table <tool> of
// <o>, or nil.
func valueAt(o *source.Obj, tool, key string) any {
	if o == nil {
		return nil
	}
	cur := o.Get(tool)
	for _, seg := range strings.Split(key, ".") {
		t, ok := cur.(*source.Obj)
		if !ok {
			return nil
		}
		cur = t.Get(seg)
	}
	return cur
}

// without gives a copy of <o> without the value at <path>; each table of
// the path is a copy.
func without(o *source.Obj, path []string) *source.Obj {
	out := source.NewObj()
	if o == nil {
		return out
	}
	for _, k := range o.Keys() {
		v := o.Get(k)
		if k == path[0] {
			if len(path) == 1 {
				continue
			}
			if t, ok := v.(*source.Obj); ok {
				v = without(t, path[1:])
			}
		}
		out.Set(k, v)
	}
	return out
}

// addProjects adds the change of repo.toml that adds the [projects.<name>]
// tables <ps> (detect --add). A failed sync puts the file back.
func (p *PlanResult) addProjects(ps []projects.Project) error {
	if len(ps) == 0 || p.Mac {
		return nil
	}
	repoFile := values.RepoFile(p.Values)
	cur, ok := p.content(repoFile)
	if !ok {
		return problem(fail.Usage, "cannot read "+p.Show(repoFile), "run bootstrap migrate")
	}
	var edits []yqedit.Edit
	var names []string
	for _, pr := range ps {
		edits = append(edits, yqedit.SetEdit(pr.Folder, "projects", pr.Name, "folder"))
		names = append(names, pr.Name)
	}
	next, err := yqedit.Apply(cur, edits)
	if err != nil {
		return err
	}
	p.joinChange(Change{
		Path:    repoFile,
		Content: next,
		Note:    "add the projects " + strings.Join(names, ", "),
	})
	return nil
}

// recordPack adds the pack <pack> at the end of the packs list of each project
// of <names> that does not have it, in the one change of repo.toml of the
// plan. It tells if it adds a record. A failed sync puts the file back.
func (p *PlanResult) recordPack(pack string, names []string) (bool, error) {
	p.records = append(p.records, packRecord{pack, names})
	repoFile := values.RepoFile(p.Values)
	cur, raw, err := p.repoValues()
	if err != nil {
		return false, err
	}
	have := selection.RecordedBy(raw, pack)
	var edits []yqedit.Edit
	var notes []string
	for _, n := range names {
		if slices.Contains(have, n) {
			continue
		}
		have = append(have, n)
		e := yqedit.SetEdit([]any{pack}, "projects", n, "packs")
		if _, ok := keyOf(raw.Get("projects"), n, "packs").([]any); ok {
			// The name goes into the list of the file, so its comments stay.
			e = yqedit.AddEdit([]any{pack}, "projects", n, "packs")
		}
		edits = append(edits, e)
		notes = append(notes, "record the pack "+pack+" on the project "+n)
	}
	if len(edits) == 0 {
		return false, nil
	}
	next, err := yqedit.Apply(cur, edits)
	if err != nil {
		return false, err
	}
	p.joinChange(Change{Path: repoFile, Content: next, Note: strings.Join(notes, "; ")})
	return true, nil
}

// unrecord removes each record of <records> from the packs lists of repo.toml,
// in the one change of the file, and tells if a record left. A record that is
// not there is no problem. A list with no pack goes; the table of the project
// stays.
func (p *PlanResult) unrecord(records []Record) (bool, error) {
	if len(records) == 0 || p.Mac {
		return false, nil
	}
	done := false
	for _, r := range records {
		text, raw, err := p.repoValues()
		if err != nil {
			return done, err
		}
		if !slices.Contains(selection.RecordedBy(raw, r.Pack), r.Project) {
			continue
		}
		have, _ := keyOf(raw.Get("projects"), r.Project, "packs").([]any)
		rest := slices.DeleteFunc(slices.Clone(have), func(v any) bool { return v == any(r.Pack) })
		path := []string{"projects", r.Project, "packs"}
		var next []byte
		if len(rest) == 0 {
			next, err = unsetText(text, path, false)
		} else {
			next, err = setText(text, path, rest, true)
		}
		if err != nil {
			return done, err
		}
		p.configChange(values.RepoFile(p.Values), next, false, "remove the record of the pack "+r.Pack+" on the project "+r.Project)
		done = true
	}
	return done, nil
}

// repoValues gives the text and the keys of repo.toml after the changes of
// the plan.
func (p *PlanResult) repoValues() ([]byte, *source.Obj, error) {
	shown := p.Show(values.RepoFile(p.Values))
	text, ok := p.content(values.RepoFile(p.Values))
	if !ok {
		return nil, nil, problem(fail.Usage, "cannot read "+shown, "run bootstrap migrate")
	}
	raw, err := rawTOML(text, shown)
	return text, raw, err
}

// requiredTables adds to p.Next an empty [tools.<name>] table for each
// required member of base that has no table in the selection <sel>, as the
// sync does, and writes the temporary copy again with <write>.
func (p *PlanResult) requiredTables(sel *Selected, write func() error) error {
	named := map[string]bool{}
	for _, it := range sel.Items {
		if it.Kind == "tools" {
			named[it.Name] = true
		}
	}
	names, err := selection.MissingTables(sel.Idx, selection.BasePack, named, !p.Mac && values.SubmoduleMember(sel.Raw, func() bool { return InSubmodule(p.Root) }))
	if err != nil || len(names) == 0 {
		return err
	}
	var edits []yqedit.Edit
	for _, n := range names {
		// An answer can have given the table already: keep its keys.
		edits = append(edits, yqedit.TableEdit("tools", n))
		p.Notes = append(p.Notes, "add [tools."+n+"] (required by the base pack)")
	}
	if err := p.edit(edits); err != nil {
		return err
	}
	return write()
}

// copyOverrides copies the overrides file of <file> next to <to>.
func copyOverrides(file, to string) {
	if b, err := os.ReadFile(values.OverridesPath(file)); err == nil {
		_ = os.WriteFile(values.OverridesPath(to), b, 0o644)
	}
}

// layout writes the values of the plan into the temp folder <tmp>, all but
// the edited file, and gives the values there (macos.toml, or the values
// folder) and the path of the edited file. On the Mac, the overrides file
// comes along; on the repo side, repo.toml (RepoNew when init creates it),
// releases.toml and packs.toml.
func (p *PlanResult) layout(tmp string) (string, string, error) {
	sd := p.Side
	if sd.Mac {
		v := tmp + "/" + filepath.Base(sd.Values)
		copyOverrides(sd.Values, v)
		return v, v, nil
	}
	// The copy has the path of the values folder below the root, so the
	// files that name the values (the header of an own entry, the note of
	// an override) are as the sync writes them (repo.ValuesAs).
	dir := tmp + "/bootstrap"
	if rel, err := filepath.Rel(sd.Root, sd.Values); err == nil && filepath.IsLocal(rel) {
		dir = filepath.Join(tmp, rel)
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return "", "", problem(fail.Other, "cannot create a temp folder", "")
	}
	// repo.toml, releases.toml and packs.toml after the changes of the plan.
	repoText, ok := p.content(values.RepoFile(sd.Values))
	if !ok {
		return "", "", problem(fail.Usage, "cannot read "+sd.Show(values.RepoFile(sd.Values)), "run bootstrap migrate")
	}
	if err := os.WriteFile(values.RepoFile(dir), repoText, 0o644); err != nil {
		return "", "", problem(fail.Other, "cannot write a temp file", "")
	}
	if b, ok := p.content(values.ReleasesFile(sd.Values)); ok {
		_ = os.WriteFile(values.ReleasesFile(dir), b, 0o644)
	}
	if b, ok := p.content(values.PacksFile(sd.Values)); ok {
		_ = os.WriteFile(values.PacksFile(dir), b, 0o644)
	}
	p.copyManifest(dir)
	return dir, values.ToolsFile(dir), nil
}

// copyManifest puts the manifest of the last run into the temp values
// folder <dir>, where the dry run of the sync reads it (D94): the manifest
// that a migration moves, or the one of the values folder. A manifest that
// is a link, below a linked folder or not a regular file stays one in the
// copy, so the dry run stops as the sync does.
func (p *PlanResult) copyManifest(dir string) {
	from, to := values.ManifestFile(p.Values), values.ManifestFile(dir)
	for _, ch := range p.Changes {
		if ch.Path == from && !ch.Remove {
			_ = os.WriteFile(to, ch.Content, 0o644)
			return
		}
	}
	root := strings.TrimSuffix(p.Root, "/")
	if manifest.Linked(root, strings.TrimPrefix(from, root+"/")) {
		_ = os.Symlink(from, to)
		return
	}
	if info, err := os.Stat(from); err == nil && !info.Mode().IsRegular() {
		_ = os.Mkdir(to, 0o777)
		return
	}
	if b, err := os.ReadFile(from); err == nil {
		_ = os.WriteFile(to, b, 0o644)
	}
}

// plannedManifest writes the manifest of the Mac that the plan changes (the
// version rows of its tool steps) into the temp folder <tmp>, and gives its
// path for the dry run of the sync. With no change of the manifest it gives
// "": the dry run reads the manifest of the cache.
func (p *PlanResult) plannedManifest(tmp string) string {
	from := manifestOf(p.Side)
	for _, ch := range p.Changes {
		if ch.Path != from || ch.Remove {
			continue
		}
		to := tmp + "/" + filepath.Base(from)
		if os.WriteFile(to, ch.Content, 0o644) != nil {
			return ""
		}
		return to
	}
	return ""
}

// selection gives the selection of the temporary values <tmpValues> of
// layout.
func (p *PlanResult) selection(tmpValues string) (*Selected, error) {
	if p.config {
		return selectionAs(p.Side, tmpValues, p.Values, p.Show(p.Values), values.ReadRepoSteps)
	}
	return SelectionOf(p.Side, tmpValues, p.Values)
}

// tmpState gives the state of the temporary values <tmpValues> of layout,
// with the edited text p.Next. After a config edit, its own packs are the ones
// of <tmpValues>.
func (p *PlanResult) tmpState(tmpValues string) (*State, error) {
	var raw *source.Obj
	if p.Mac {
		var err error
		if raw, err = source.ReadTOML(tmpValues); err != nil {
			return nil, problem(fail.Usage, "cannot read "+p.Show(p.Values), "")
		}
	}
	sel, err := p.selection(tmpValues)
	if err != nil {
		return nil, err
	}
	st, err := stateOf(p.Side, sel, p.Next, raw)
	if err == nil && p.config {
		st.ownFile = values.PacksFile(tmpValues)
	}
	return st, err
}

// initValues gives the values of migrate (init): on the Mac, a new file at
// the newest format; on the repo side, with no values, a new values folder
// at the newest format (initFolder). Else it runs the pending steps of the
// migration (runSteps), and then, on the repo side, creates each file of the
// values folder that is still not there.
func (p *PlanResult) initValues() error {
	sd := p.Side
	cur, err := os.ReadFile(sd.EditFile())
	p.Cur, p.Existed = cur, err == nil
	p.Next = cur
	if sd.Mac && !p.Existed {
		if msg := macos.LostValues(os.Getenv, filepath.Dir(sd.Values)); msg != "" {
			return problem(fail.Usage, msg, "")
		}
		p.Next = []byte(fmt.Sprintf("%s\n\nformat = %d\n", MacHeader, macos.Format))
		p.Notes = append(p.Notes, "create the values file")
		p.scanDue = true
		return nil
	}
	if !sd.Mac && !Exists(sd.Values) && !Exists(OldValuesOf(sd.Root)) {
		return p.initFolder()
	}
	if err := p.runSteps(); err != nil || p.Stopped() || sd.Mac {
		return err
	}
	return p.initFolder()
}

// initFolder gives the files of the values folder that migrate creates when
// they are not there after the steps: tools.toml (p.Next) and repo.toml,
// each at the newest format. A new repo.toml has the name of the folder as
// repo_name, the main environment of the catalog as its environment
// (initEnv), and the core branches of CoreBranches with the candidates of
// the catalog (initCandidates).
func (p *PlanResult) initFolder() error {
	sd := p.Side
	format := fmt.Sprintf("format = %d\n", values.Format)
	if p.Next == nil {
		p.Next = []byte(ToolsHeader + "\n\n" + format)
		p.Notes = append(p.Notes, "create "+values.ToolsName)
	}
	repoFile := values.RepoFile(sd.Values)
	if _, ok := p.content(repoFile); ok {
		return nil
	}
	branches, err := CoreBranches(sd.Root, initCandidates(sd.Clone))
	if err != nil {
		return err
	}
	list := make([]string, len(branches))
	for i, b := range branches {
		list[i] = q(b)
	}
	// The templates need repo_name: the name of the folder. A blank line
	// after format keeps it first: the dprint sortKeys of a consumer sorts
	// only the keys of one block.
	envLine := ""
	if main := initEnv(sd.Clone); main != "" {
		envLine = "environments = [ " + q(main) + " ]\n"
	}
	p.RepoNew = []byte(RepoHeader + "\n\n" + format + "\ncore_branches = [ " + strings.Join(list, ", ") + " ]\n" + envLine + "repo_name = " + q(filepath.Base(sd.Root)) + "\n")
	p.Changes = append(p.Changes, Change{Path: repoFile, Content: p.RepoNew, Note: "create " + values.RepoName})
	return nil
}

// initEnv gives the environment of a new repo.toml: main_env of the catalog
// of the clone <clone> when its index declares one, also an index that
// opened with a problem when one tool declares env_names and main_env
// (PairedEnvs), else "": init then writes no environments line (D8).
func initEnv(clone string) string {
	if clone != "" {
		if x, err := (source.Source{Root: clone, Side: source.Repo}).Open(); x != nil {
			if _, _, paired := x.PairedEnvs(); err == nil || paired {
				if m, ok := x.MainEnv(); ok {
					return m
				}
			}
		}
	}
	return ""
}

// initCandidates gives core_branch_candidates of the catalog of the clone
// <clone>; none with no clone or with an index that opened with a problem:
// CoreBranches then gives the current branch (D6).
func initCandidates(clone string) []string {
	if clone == "" {
		return nil
	}
	x, err := (source.Source{Root: clone, Side: source.Repo}).Open()
	if x == nil || err != nil {
		return nil
	}
	return x.CoreBranchCandidates()
}

// moving gives the files that the changes of the plan remove, for the dry
// run of the sync (repo.Moving), or nil.
func (p *PlanResult) moving() map[string]bool {
	var out map[string]bool
	for _, ch := range append(append([]Change(nil), p.Removal...), p.Changes...) {
		if ch.Remove {
			if out == nil {
				out = map[string]bool{}
			}
			out[ch.Path] = true
		}
	}
	return out
}

// writesOutside tells if the plan changes a file outside the values folder,
// for the dry run of the sync (repo.Unchecked): a check script reads such a
// file on disk, where it is still the old one, so it runs in the sync of
// Apply, after the writes.
func (p *PlanResult) writesOutside() bool {
	dir := strings.TrimSuffix(p.Values, "/") + "/"
	for _, ch := range append(append([]Change(nil), p.Removal...), p.Changes...) {
		if !strings.HasPrefix(ch.Path, dir) {
			return true
		}
	}
	return false
}

// rawTOML gives the keys of the TOML text <text>, shown as <shown>.
func rawTOML(text []byte, shown string) (*source.Obj, error) {
	dir, err := os.MkdirTemp("", "bootstrap-init.")
	if err != nil {
		return nil, problem(fail.Other, "cannot create a temp folder", "")
	}
	defer func() { _ = os.RemoveAll(dir) }()
	f := dir + "/values.toml"
	if err := os.WriteFile(f, text, 0o600); err != nil {
		return nil, problem(fail.Other, "cannot write a temp file", "")
	}
	raw, err := source.ReadTOML(f)
	if err != nil {
		return nil, problem(fail.Usage, "cannot read "+shown, "")
	}
	return raw, nil
}

// MigrateNeeded tells if bootstrap migrate has a change to make on the side
// <sd>, whose clone is set: a step that did not run (StepsPending), a
// missing file of the values folder, or, with <questions>, a question of a
// selected tool without an answer. A side without values (no values file or
// folder, and no old values file) gives false: its adoption is an explicit
// bootstrap migrate. It writes nothing and runs no script and no sync, so
// sync and tui call it first; sync stops on a pending step (D29).
func MigrateNeeded(sd Side, questions bool) (bool, error) {
	if sd.Mac && !Exists(sd.Values) {
		return false, nil
	}
	if !sd.Mac && !Exists(sd.Values) && !Exists(OldValuesOf(sd.Root)) {
		return false, nil
	}
	if msg, err := StepsPending(sd); err != nil || msg != "" {
		return msg != "", err
	}
	if !sd.Mac {
		for _, f := range []string{values.RepoFile(sd.Values), values.ToolsFile(sd.Values)} {
			if !Exists(f) {
				return true, nil
			}
		}
	}
	if !questions {
		return false, nil
	}
	sel, err := SelectionOf(sd, sd.Values, sd.Values)
	if err != nil {
		return false, err
	}
	return len(Pending(sel, nil, nil)) > 0, nil
}

// planner applies the items of a change list to the state of the values
// file. tables holds the tables after the items before, so an item sees
// their changes. finish gives the result of the items.
type planner struct {
	st    *State
	p     *PlanResult
	o     Options
	edits []planEdit
	notes []planNote
	// tables holds the tools with a [tools.<name>] table after the items
	// before. The selection is these tools, the tools of a pack, and each
	// tool that one of them needs.
	tables map[string]bool
	// fresh holds the tools whose table an item writes, and cleared the
	// tools whose table of the values file an item removes.
	fresh, cleared map[string]bool
	// direct holds the tools that an item names or that a pack adds.
	direct map[string]bool
	// removes: an item removes or replaces a tool.
	removes bool
	// noOwn: an item names only the packs of the catalog, and the planner does
	// not read the own packs (migrate).
	noOwn bool
	// answered holds the questions <tool>.<key> with an answer in the change
	// list: a pack gives no value for them.
	answered map[string]bool
	// written holds the values that the items before wrote, by the tool and
	// the key, and given the first pack value of each key.
	written map[string]map[string]any
	given   map[string]map[string]packValue
	// recorded: an item recorded a pack on a project, so repo.toml changes.
	recorded bool
}

// planEdit is an edit of the values file. tool is the tool whose table it
// changes, or empty.
type planEdit struct {
	tool string
	edit yqedit.Edit
}

// planNote is a line of the change list. tool is its tool, or empty.
type planNote struct {
	tool, text string
	kind       noteKind
}

// noteKind tells when finish keeps a note.
type noteKind int

const (
	noteAlways noteKind = iota
	noteNeeded          // A new dependency: only when the list selects it.
	noteLeaves          // A dependency that no tool needs: only when it leaves.
)

func newPlanner(st *State, p *PlanResult, o Options, answers []Answer) *planner {
	pl := &planner{st: st, p: p, o: o, tables: map[string]bool{}, fresh: map[string]bool{}, cleared: map[string]bool{},
		direct: map[string]bool{}, answered: map[string]bool{}, written: map[string]map[string]any{}, given: map[string]map[string]packValue{}}
	for t := range st.Named {
		pl.tables[t] = true
	}
	for _, ans := range answers {
		pl.answered[ans.Name] = true
	}
	return pl
}

// value gives the value of the key <key> of the table of <tool> in the
// values file after the items before, or nil.
func (pl *planner) value(tool, key string) any {
	if v, ok := pl.written[tool][key]; ok {
		return v
	}
	if pl.cleared[tool] {
		return nil
	}
	return keyOf(pl.st.Raw.Get("tools"), tool, key)
}

// keyOf gives the value of the key <key> of the table <tool> of the tables
// <tables>, or nil. The key is one segment.
func keyOf(tables any, tool, key string) any {
	t, ok := tables.(*source.Obj)
	if !ok || t == nil {
		return nil
	}
	if e, ok := t.Get(tool).(*source.Obj); ok {
		return e.Get(key)
	}
	return nil
}

// write notes the value <v> that an item writes to the key <key> of <tool>.
func (pl *planner) write(tool, key string, v any) {
	if pl.written[tool] == nil {
		pl.written[tool] = map[string]any{}
	}
	pl.written[tool][key] = v
}

// packTools gives the tools that a pack selects with no table: the required
// members of base.
func (pl *planner) packTools() []string {
	var out []string
	for _, e := range pl.st.Res.Sel {
		if !strings.HasPrefix(e.Src, "tools.") {
			out = append(out, e.Tool)
		}
	}
	return out
}

// selection gives the selected tools after the items before, with <extra>:
// the tools of the packs, the tools with a table, and each tool that one of
// them needs.
func (pl *planner) selection(extra ...string) map[string]bool {
	return pl.st.Closure(slices.Concat(pl.packTools(), sortedKeys(pl.tables), extra))
}

func (pl *planner) selected(t string) bool { return pl.selection()[t] }

// held tells if <t> is selected by its table or by a pack, not only as a
// dependency.
func (pl *planner) held(t string) bool { return pl.tables[t] || slices.Contains(pl.packTools(), t) }

// note notes the edit <e> of the table of <tool>, with its line <text>.
func (pl *planner) note(tool string, e yqedit.Edit, text string) {
	pl.edits = append(pl.edits, planEdit{tool, e})
	pl.notes = append(pl.notes, planNote{tool: tool, text: text})
}

// forget removes each trace of <t> in the items before: its table, its edits,
// its lines and its values.
func (pl *planner) forget(t string) {
	pl.edits = slices.DeleteFunc(pl.edits, func(e planEdit) bool { return e.tool == t })
	pl.notes = slices.DeleteFunc(pl.notes, func(n planNote) bool { return n.tool == t })
	pl.p.PackValues = slices.DeleteFunc(pl.p.PackValues, func(v ValueChange) bool { return v.Tool == t })
	delete(pl.tables, t)
	delete(pl.fresh, t)
	delete(pl.direct, t)
	delete(pl.written, t)
	delete(pl.given, t)
}

// isNew tells if the list selects <t>, which the selection <after> has: a
// tool that the files do not select, or a tool whose table is new. A
// dependency with selectable = false is never new.
func (pl *planner) isNew(t string, after map[string]bool) bool {
	if !after[t] || (pl.st.Selected(t) && !pl.fresh[t] && !pl.cleared[t]) {
		return false
	}
	m := pl.st.Manifest(t)
	return pl.tables[t] || m == nil || m.Selectable
}

// added gives the tools that the list selects, with their new dependencies.
func (pl *planner) added() map[string]bool {
	out, after := map[string]bool{}, pl.selection()
	for t := range after {
		if pl.isNew(t, after) {
			out[t] = true
		}
	}
	return out
}

// dropped gives the removed tools, sorted: each tool that the files select
// and that is not selected after the items.
func (pl *planner) dropped() []string {
	out, after := map[string]bool{}, pl.selection()
	for _, t := range pl.st.Res.Tools {
		out[t] = !after[t]
	}
	return sortedKeys(out)
}

// finish ends the items: it puts the lines, the seeds of the removed tools,
// the unneeded tools and the tools to ask into the result, and gives the edits
// of the values file and the removed tools.
func (pl *planner) finish() ([]yqedit.Edit, []string, error) {
	p, after, dropped := pl.p, pl.selection(), pl.dropped()
	for _, n := range pl.notes {
		if (n.kind == noteNeeded && !pl.isNew(n.tool, after)) || (n.kind == noteLeaves && after[n.tool]) {
			continue
		}
		p.Notes = append(p.Notes, n.text)
	}
	if p.AskOnly != nil {
		for t := range pl.added() {
			p.AskOnly[t] = true
		}
	}
	// The seeds of the removed tools stay; the command lists them.
	for _, t := range dropped {
		for _, fe := range pl.st.Manifest(t).Files {
			if f := pl.st.TargetPath(fe); fe.Mode == "seed" && f != "" && Exists(f) {
				p.Seeds = append(p.Seeds, f)
			}
		}
	}
	var err error
	if p.Unneeded, err = pl.unneeded(); err != nil {
		return nil, nil, err
	}
	edits := make([]yqedit.Edit, len(pl.edits))
	for i, e := range pl.edits {
		edits[i] = e.edit
	}
	return edits, dropped, nil
}

// unneeded gives the tools of PlanResult.Unneeded (D6): each tool with a
// table that at least one tool of the catalog names in depends, and that no
// other selected tool needs. It leaves out a required tool, a member of a
// pack that a project records, and a tool that the list selects.
func (pl *planner) unneeded() ([]string, error) {
	if !pl.removes {
		return nil, nil
	}
	after := pl.selection()
	named, needed := map[string]bool{}, map[string]bool{}
	for t, m := range pl.st.Sel.Idx.Manifests {
		if m == nil {
			continue
		}
		for _, d := range m.Depends {
			if d != t {
				named[d] = true
				needed[d] = needed[d] || after[t]
			}
		}
	}
	var out []string
	for _, t := range sortedKeys(pl.tables) {
		if named[t] && !needed[t] && !pl.st.Required(t) && !pl.isNew(t, after) {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	members, err := pl.recordedMembers()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(out, func(t string) bool { return members[t] }), nil
}

// recordedMembers gives the members of each pack that a project of repo.toml
// records, also of a nested pack. It skips a pack that is unknown or not
// valid: check and the sync report it.
func (pl *planner) recordedMembers() (map[string]bool, error) {
	out := map[string]bool{}
	if pl.st.Mac {
		return out, nil
	}
	raw := pl.st.Raw
	if pl.recorded {
		var err error
		if _, raw, err = pl.p.repoValues(); err != nil {
			return nil, err
		}
	}
	for _, pr := range projects.Listed(raw) {
		list, _ := keyOf(raw.Get("projects"), pr.Name, "packs").([]any)
		for _, x := range list {
			name, _ := x.(string)
			set, err := pl.packs(name)
			if err != nil {
				continue
			}
			e := &expansion{keys: map[string]string{}}
			e.walk(source.Ref{Set: set, Name: name}, nil, false, map[source.Ref]bool{})
			for _, t := range e.tools {
				out[t] = true
			}
		}
	}
	return out, nil
}

// UnneededLine gives the line of the tool <tool> of PlanResult.Unneeded.
func UnneededLine(sd Side, tool string) string {
	return fmt.Sprintf("%s stays: no other tool needs it - run %s %s to remove it", tool, CmdName(sd.Mac, "remove tool"), tool)
}

// item applies one item of the change list.
func (pl *planner) item(it Item) error {
	st := pl.st
	switch it.Kind {
	case AddTool:
		if err := st.Known(it.Names); err != nil {
			return err
		}
		if err := Refuse(st.Sel.Idx, it.Names); err != nil {
			return err
		}
		pl.add(it.Names, true)
	case AddPack:
		return pl.addPack(it.Names, it.Exclude, it.Projects)
	case RemoveTool:
		if err := st.Known(it.Names); err != nil {
			return err
		}
		return pl.remove(it.Names, nil)
	case Replace:
		return pl.replace(it.Old, it.New)
	case AddPackage:
		if !st.Mac {
			return problem(fail.Usage, "a package of macos.toml is only for the Mac side", "")
		}
		for _, e := range it.Package.edits() {
			pl.edits = append(pl.edits, planEdit{edit: e})
		}
		pl.notes = append(pl.notes, planNote{text: "add " + it.Package.Key + " to " + it.Package.Table()})
	case SetValue:
		if len(it.Names) != 1 {
			return problem(fail.Other, "a SetValue item names one tool", "")
		}
		t := it.Names[0]
		pl.note(t, yqedit.SetEdit(it.Value, append([]string{"tools", t}, strings.Split(it.Key, ".")...)...), "set "+t+"."+it.Key)
		pl.write(t, it.Key, it.Value)
		pl.tables[t] = true
	default:
		return problem(fail.Other, fmt.Sprintf("an unknown item kind %d", it.Kind), "")
	}
	return nil
}

// add writes a table for each tool of <names> that has none and that no pack
// selects, also for a tool that is selected only as a dependency. A new
// dependency gets no table, only its line: the sync installs it through
// depends. A dependency with selectable = false gets no line. With <reason>, a
// name that needs no table gives the reason "<name> is already selected".
func (pl *planner) add(names []string, reason bool) {
	st := pl.st
	named := map[string]bool{}
	for _, n := range names {
		named[n], pl.direct[n] = true, true
		if reason && pl.held(n) {
			pl.p.Reasons = append(pl.p.Reasons, n+" is already selected")
		}
	}
	before := pl.selection()
	// Each name and its dependencies, a dependency before its tool.
	w, _ := selection.Walk(names, func(t string) ([]string, error) {
		return append([]string(nil), st.Manifest(t).Depends...), nil
	}, func(string) error { return nil })
	for _, t := range w.Visited {
		m := st.Manifest(t)
		switch {
		case named[t]:
			if pl.held(t) {
				continue
			}
			// The line of an item before, which added it as a dependency, goes.
			pl.notes = slices.DeleteFunc(pl.notes, func(n planNote) bool { return n.tool == t && n.kind != noteAlways })
			pl.note(t, yqedit.TableEdit("tools", t), "select "+t)
			pl.tables[t], pl.fresh[t] = true, true
		case !before[t] && (m == nil || m.Selectable):
			pl.notes = append(pl.notes, planNote{t, "select " + t + " (a dependency)", noteNeeded})
		}
	}
}

// packValue is a value that the member <tool> of the pack <pack> has.
type packValue struct {
	pack, tool, key string
	value           any
	own             bool // The pack is an own pack of the repository.
}

// from gives the words that tell an own pack and a catalog pack apart.
func (v packValue) from() string {
	if v.own {
		return "the own"
	}
	return "the catalog"
}

// expansion is the expansion of a pack: its tools, its excluded tools, the
// pack of each member key, and the values of the members, a pack before its
// nested packs.
type expansion struct {
	tools, excluded []string
	keys            map[string]string
	values          []packValue
}

// walk expands the pack <at>: each member in the order of its packs, a
// "pack:<x>" member expanded in turn. A member of <ex>, and each tool below it,
// is excluded.
func (e *expansion) walk(at source.Ref, ex map[string]bool, dropped bool, seen map[source.Ref]bool) {
	if seen[at] {
		return
	}
	seen[at] = true
	defer delete(seen, at)
	packs, name := at.Set, at.Name
	for _, o := range packs.Order {
		if o.Pack != name {
			continue
		}
		if vals := packs.MemberValues(name, o.Key); vals != nil {
			for _, k := range vals.Keys() {
				e.values = append(e.values, packValue{name, o.Key, k, vals.Get(k), packs.Catalog != nil})
			}
		}
	}
	for _, o := range packs.Order {
		if o.Pack != name || !packs.HasMember(name, o.Key) {
			continue
		}
		if _, ok := e.keys[o.Key]; !ok {
			e.keys[o.Key] = name
		}
		d := dropped || ex[o.Key]
		if set, rest, ok := packs.Nested(name, o.Key); ok {
			e.walk(source.Ref{Set: set, Name: rest}, ex, d, seen)
			continue
		}
		if d {
			e.excluded = append(e.excluded, o.Key)
		} else {
			e.tools = append(e.tools, o.Key)
		}
	}
}

// packs gives the packs that have the pack <name> (selection.Own.Find).
func (pl *planner) packs(name string) (*source.Packs, error) {
	if pl.noOwn && pl.st.Packs.HasPack(name) {
		return pl.st.Packs, nil
	}
	if pl.noOwn {
		return nil, problem(fail.Missing, name+" is not a bootstrap pack", "")
	}
	return pl.st.Own().Find(name)
}

// addPack adds the members of the packs <names> that are not selected yet, or
// only as a dependency, without the members of <exclude>, and writes
// the values that the packs give to their members (giveValue). It leaves out
// a member whose hosts leave out this host, a member with selectable =
// false, and in a submodule a member with root_only. It records each pack of
// <names>, not a nested pack, on each project of <projs>.
func (pl *planner) addPack(names, exclude, projs []string) error {
	st := pl.st
	if len(names) > 1 && len(exclude) > 0 {
		return problem(fail.Usage, "--exclude needs exactly one pack name", "run "+CmdName(st.Mac, "add pack")+" once for each pack")
	}
	var errs []error
	sets := map[string]*source.Packs{}
	for _, n := range names {
		set, err := pl.packs(n)
		sets[n] = set
		errs = append(errs, err)
	}
	errs = append(errs, pl.knownProjects(projs))
	if err := join(errs); err != nil {
		return err
	}
	if !pl.noOwn {
		for _, w := range st.Own().Warnings {
			if !slices.Contains(pl.p.Warnings, w) {
				pl.p.Warnings = append(pl.p.Warnings, w)
			}
		}
	}
	ex := map[string]bool{}
	for _, m := range exclude {
		ex[m] = true
	}
	host := source.HostName()
	sub := st.submodule()
	for _, name := range names {
		e := &expansion{keys: map[string]string{}}
		e.walk(source.Ref{Set: sets[name], Name: name}, ex, false, map[source.Ref]bool{})
		for _, m := range exclude {
			pack, ok := e.keys[m]
			switch {
			case !ok:
				errs = append(errs, problem(fail.Usage, m+" is not a member of the pack "+name, ""))
			case st.Packs.Required[pack+"/"+m]:
				errs = append(errs, problem(fail.Usage, m+" is required in the pack "+pack+", so "+CmdWord(st.Mac, "add pack")+" cannot exclude it", ""))
			}
		}
		if err := join(errs); err != nil {
			return err
		}
		out := map[string]bool{}
		for _, t := range e.excluded {
			out[t] = true
		}
		var news []string
		members := map[string]bool{}
		seen := map[string]bool{}
		for _, t := range e.tools {
			if out[t] || seen[t] {
				continue
			}
			seen[t] = true
			m := st.Manifest(t)
			switch {
			case m == nil:
			case !m.RunsOn(host):
				pl.p.Skipped = append(pl.p.Skipped, Skip{t, "hosts"})
				continue
			case !m.Selectable:
				pl.p.Skipped = append(pl.p.Skipped, Skip{t, "selectable"})
				continue
			case sub && m.RootOnly:
				pl.p.Skipped = append(pl.p.Skipped, Skip{t, "root_only"})
				continue
			}
			members[t] = true
			if !pl.held(t) {
				news = append(news, t)
			}
		}
		// An excluded tool that a tool of the pack needs.
		for _, x := range sortedKeys(out) {
			if pl.selected(x) {
				continue
			}
			var by []string
			for _, t := range news {
				if t != x && st.Closure([]string{t})[x] {
					by = append(by, t)
				}
			}
			if len(by) > 0 {
				sort.Strings(by)
				list := strings.Join(by, ", ")
				errs = append(errs, problem(fail.Usage, x+" is needed by "+list, "exclude "+list+" too, or keep "+x))
			}
		}
		if err := join(errs); err != nil {
			return err
		}
		pl.add(news, false)
		before := len(pl.p.PackValues)
		for _, v := range e.values {
			if members[v.tool] {
				errs = append(errs, pl.giveValue(v))
			}
		}
		if err := join(errs); err != nil {
			return err
		}
		recorded := false
		if len(projs) > 0 {
			var err error
			if recorded, err = pl.p.recordPack(name, projs); err != nil {
				return err
			}
			pl.recorded = pl.recorded || recorded
		}
		if len(news) == 0 && len(pl.p.PackValues) == before && !recorded {
			pl.p.Reasons = append(pl.p.Reasons, name+" is already selected")
		}
	}
	return nil
}

// knownProjects gives a problem for each name of <names> with no
// [projects.<name>] table in repo.toml.
func (pl *planner) knownProjects(names []string) error {
	if len(names) == 0 {
		return nil
	}
	_, raw, err := pl.p.repoValues()
	if err != nil {
		return err
	}
	var errs []error
	for _, n := range names {
		if !slices.ContainsFunc(projects.Listed(raw), func(pr projects.Project) bool { return pr.Name == n }) {
			errs = append(errs, problem(fail.Usage, source.ShowName(n)+" is not a project of "+pl.p.Show(values.RepoFile(pl.p.Values)),
				"add it with bootstrap config set repo.projects."+source.ShowName(n)+".folder <folder>"))
		}
	}
	return join(errs)
}

// giveValue writes the value <v> of a pack into the table of its tool. A list
// adds each item that the list of the values file does not have, at its end.
// Another value is written only when the file has no value at the key: a
// different value of the file, or of a pack before, stays, with a warning. A
// question with an answer in the change list gets no value of a pack.
func (pl *planner) giveValue(v packValue) error {
	p, name := pl.p, v.tool+"."+v.key
	if pl.answered[name] {
		return nil
	}
	file := "[tools." + v.tool + "] of " + p.Show(p.EditFile())
	cur := pl.value(v.tool, v.key)
	first, claimed := pl.given[v.tool][v.key]
	if !claimed {
		if pl.given[v.tool] == nil {
			pl.given[v.tool] = map[string]packValue{}
		}
		pl.given[v.tool][v.key] = v
	}
	change, e := v.value, yqedit.SetEdit(v.value, "tools", v.tool, v.key)
	if list, ok := v.value.([]any); ok {
		have, isList := cur.([]any)
		if cur != nil && !isList {
			return problem(fail.Usage, fmt.Sprintf("%s is %s in %s, but the pack %s gives a list", v.key, source.Show(cur), file, v.pack), "make it a list there")
		}
		next := slices.Clone(have)
		for _, e := range list {
			if !slices.Contains(next, e) {
				next = append(next, e)
			}
		}
		if len(next) == len(have) {
			return nil
		}
		pl.write(v.tool, v.key, next)
		items := next[len(have):]
		change, e = items, yqedit.SetEdit(items, "tools", v.tool, v.key)
		if isList {
			// The items go into the list of the file, so its comments stay.
			e = yqedit.AddEdit(items, "tools", v.tool, v.key)
		}
	} else {
		switch {
		case claimed:
			// A different value of the file stays: it has its warning already.
			if source.Equal(first.value, cur) && !source.Equal(first.value, v.value) {
				a, b, wins := "the pack "+first.pack, "the pack "+v.pack, first.pack
				if first.pack == v.pack {
					// An own pack includes the catalog pack of its name.
					a, b = first.from()+" pack "+first.pack, v.from()+" pack "+v.pack
					wins = a
				}
				p.Warnings = append(p.Warnings, fmt.Sprintf("%s gives %s for %s and %s gives %s - the value of %s wins",
					a, source.Show(first.value), name, b, source.Show(v.value), wins))
			}
			return nil
		case cur != nil:
			if !source.Equal(cur, v.value) {
				p.Warnings = append(p.Warnings, fmt.Sprintf("%s is %s in %s, but the pack %s gives %s - the value of the file stays",
					v.key, source.Show(cur), file, v.pack, source.Show(v.value)))
			}
			return nil
		}
		pl.write(v.tool, v.key, v.value)
	}
	c := ValueChange{Pack: v.pack, Tool: v.tool, Key: v.key, Value: change}
	p.PackValues = append(p.PackValues, c)
	pl.note(v.tool, e, c.String())
	if keyOf(pl.st.Sel.Over, v.tool, v.key) != nil {
		p.Warnings = append(p.Warnings, fmt.Sprintf("%s of %s is set in %s, which wins over the value of the pack %s", v.key, v.tool, p.overridesShown(), v.pack))
	}
	return nil
}

// sortedKeys gives the keys of <m> with a true value, sorted.
func sortedKeys(m map[string]bool) []string {
	var out []string
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// remove removes <names>, and each dependency with no table that no other
// selected tool needs then. The table of another tool stays (D5). <extra> are
// tools that stay selected too (replace: the new tool). It refuses a
// required tool, a tool that only a pack selects, a tool that is not
// selected, and a tool that another selected tool needs (code 2).
func (pl *planner) remove(names, extra []string) error {
	st := pl.st
	verb := CmdWord(st.Mac, "remove")
	var errs []error
	removed := map[string]bool{}
	for _, n := range names {
		removed[n] = true
	}
	for _, n := range names {
		switch {
		case st.Required(n):
			pack := st.PackOf(n)
			if pack == "" {
				pack = selection.BasePack
			}
			errs = append(errs, problem(fail.Usage, fmt.Sprintf("%s is required by the %s pack, so %s cannot remove it", n, pack, verb), ""))
		case !pl.tables[n] && st.PackOf(n) != "":
			errs = append(errs, problem(fail.Usage, fmt.Sprintf("%s comes from the %s pack, so %s cannot remove it", n, st.PackOf(n), verb), ""))
		case !pl.selected(n):
			errs = append(errs, problem(fail.Usage, n+" is not selected", ""))
		}
	}
	if err := join(errs); err != nil {
		return err
	}
	before := pl.selection()
	tables := pl.tables
	pl.tables = maps.Clone(tables)
	for _, n := range names {
		delete(pl.tables, n)
	}
	need := pl.selection(extra...)
	pl.tables = tables
	for _, n := range names {
		if !need[n] {
			continue
		}
		var by []string
		for t := range need {
			if removed[t] {
				continue
			}
			for _, d := range st.Manifest(t).Depends {
				if d == n {
					by = append(by, t)
				}
			}
		}
		sort.Strings(by)
		errs = append(errs, problem(fail.Usage, n+" is needed by "+strings.Join(by, ", "), "remove "+strings.Join(by, ", ")+" first"))
	}
	if err := join(errs); err != nil {
		return err
	}
	pl.removes = true
	for _, n := range names {
		pl.forget(n)
		if st.Named[n] {
			pl.edits = append(pl.edits, planEdit{n, yqedit.DelEdit("tools", n)})
			pl.cleared[n] = true
		}
		// A tool that only an item before selects leaves with no line.
		if st.Selected(n) {
			pl.notes = append(pl.notes, planNote{tool: n, text: "remove " + n})
		}
	}
	for _, t := range sortedKeys(before) {
		if need[t] || removed[t] {
			continue
		}
		pl.forget(t)
		if pl.cleared[t] {
			// An item before removed its table by its name: the edit and its
			// line stay.
			pl.note(t, yqedit.DelEdit("tools", t), "remove "+t)
			continue
		}
		if m := st.Manifest(t); st.Selected(t) && (m == nil || m.Selectable) {
			pl.notes = append(pl.notes, planNote{t, "remove " + t + " (a dependency that no tool needs)", noteLeaves})
		}
	}
	return nil
}

// replace runs the migrate script of <newT> for <oldT> after the consent,
// and swaps the tools. The new tool gets the env of the old tool.
func (pl *planner) replace(oldT, newT string) error {
	st := pl.st
	verb := CmdWord(st.Mac, "replace")
	if err := st.Known([]string{oldT, newT}); err != nil {
		return err
	}
	if err := Refuse(st.Sel.Idx, []string{newT}); err != nil {
		return err
	}
	mo, mn := st.Manifest(oldT), st.Manifest(newT)
	if mo.Parent == "" || mo.Parent != mn.Parent {
		return problem(fail.Usage, fmt.Sprintf("%s works only between two tools with the same parent (%s has the parent '%s', %s has '%s')", verb, oldT, mo.Parent, newT, mn.Parent), "")
	}
	if pl.selected(newT) {
		return problem(fail.Usage, newT+" is already selected", "")
	}
	r := st.Runner()
	name := source.MigratePrefix + oldT
	if !r.Has(newT, name) {
		return problem(fail.Usage, fmt.Sprintf("%s has no script %s, so %s cannot replace %s with it", newT, r.ShownPath(newT, name), verb, oldT), "")
	}
	// The migrate script can change any file: the work tree must be clean.
	if !st.Mac && DirtyBesides(st.Root, nil) {
		if !pl.o.DryRun {
			return problem(fail.Usage, "the work tree has changes that are not committed", "commit or discard them, then run the command again")
		}
		pl.p.Warnings = append(pl.p.Warnings, "the work tree has changes that are not committed; a run without --dry-run stops")
	}
	if err := pl.remove([]string{oldT}, []string{newT}); err != nil {
		return err
	}
	pl.add([]string{newT}, true)
	if t, ok := st.Raw.Get("tools").(*source.Obj); ok {
		if e, ok := t.Get(oldT).(*source.Obj); ok && e.Has("env") {
			pl.edits = append(pl.edits, planEdit{newT, yqedit.SetEdit(e.Get("env"), "tools", newT, "env")})
		}
	}
	pl.p.Before = &Script{Runner: r, Job: scripts.Job{Tool: newT, Name: name, Input: st.Input(newT, oldT)}, Note: "move the files of " + oldT + " to " + newT}
	return nil
}
