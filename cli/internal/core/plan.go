package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/format"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/manifest"
	"github.com/virajp/bootstrap/cli/internal/oldform"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/scripts"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// The first line of a new values file.
const (
	RepoHeader  = "# The values of bootstrap for this repository. See docs/sync/index.md of bootstrap."
	ToolsHeader = "# The tools of bootstrap for this repository, and their values. See docs/sync/index.md of bootstrap."
	MacHeader   = "# The values of the Mac sync of bootstrap. See docs/setup/index.md."
)

// ItemKind is the kind of an item of the change list.
type ItemKind int

// The kinds of an item.
const (
	// AddTool selects the tools of Names and their new dependencies.
	AddTool ItemKind = iota + 1
	// AddPack selects the members of the packs of Names, without the members
	// of Exclude, and their new dependencies.
	AddPack
	// RemoveTool removes the tools of Names, and each dependency that no
	// other tool needs.
	RemoveTool
	// Replace runs the migrate script of New for Old and swaps the tools.
	Replace
	// AddPackage writes Package to the own [mise] tables of macos.toml (Mac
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
	// Backup is the key backup of macos.toml that mac migrate writes
	// (--backup), or empty.
	Backup string
	// Projects are the [projects.<name>] tables to add to repo.toml, and
	// Links the project names to add to the projects list of each tool
	// (detect --add, repo side).
	Projects []projects.Project
	Links    []Link
	// Picks are the answers of the { from } choices of the new selection,
	// which Plan writes to the values file with the other changes.
	Picks []PickAnswer
}

// Skip is a member of a pack that add pack leaves out, and why: "hosts"
// (its hosts leave out this host), "selectable" (selectable = false) or
// "root_only" (the repository is a submodule).
type Skip struct{ Tool, Why string }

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
	// Migrated: init moves the old values file .config/bootstrap.toml into
	// the values folder. Apply writes the folder in one rename, and its
	// restore puts back Old and removes the folder.
	Migrated bool
	// Old holds each old file of the migration, with its content.
	Old   []oldform.Change
	Notes []string
	// Changes are the writes before the sync: the values file first, then
	// the changes of a migration.
	Changes []oldform.Change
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

	// movesAt is the index in Changes of the move of the own test tasks
	// (init): the removal of the known old copies goes there.
	movesAt int
}

// Empty tells if the plan changes nothing.
func (p *PlanResult) Empty() bool {
	return len(p.Changes) == 0 && len(p.Files) == 0 && p.Before == nil
}

// Paths gives each path that the plan writes.
func (p *PlanResult) Paths() []string {
	return append(oldform.Paths(p.Changes), PlanPaths(p.Files)...)
}

// Dirty is the check of the clean-target rule for the plan: each path that
// it writes and that has changes that are not committed.
func (p *PlanResult) Dirty() []string { return DirtyTargets(p.Paths(), nil) }

func join(errs []error) error { return errors.Join(errs...) }

// q is a string as a yq string literal.
func q(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// EditTOML runs the yq expressions <exprs> on the TOML text <in>, so its
// comments stay.
func EditTOML(in []byte, exprs []string) ([]byte, error) {
	if len(exprs) == 0 {
		return in, nil
	}
	dir, err := os.MkdirTemp("", "bootstrap-init.")
	if err != nil {
		return nil, fail.New(fail.Other, "cannot create a temp folder")
	}
	defer func() { _ = os.RemoveAll(dir) }()
	p := dir + "/values.toml"
	if err := os.WriteFile(p, in, 0o600); err != nil {
		return nil, fail.New(fail.Other, "cannot write a temp file")
	}
	out, stderr, err := format.YQ("-p", "toml", "-o", "toml", strings.Join(exprs, " | "), p)
	if err != nil {
		return nil, fail.New(fail.Usage, "cannot change the values file: %s", strings.TrimSpace(stderr))
	}
	// yq drops the comments of a file that has no key: keep its first
	// comment lines.
	var head strings.Builder
	for _, line := range strings.SplitAfter(string(in), "\n") {
		if !strings.HasPrefix(line, "#") {
			break
		}
		head.WriteString(line)
	}
	if h := head.String(); h != "" && !strings.HasPrefix(out, h) {
		out = h + "\n" + out
	}
	return []byte(out), nil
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
func Plan(sd Side, l List, o Options) (*PlanResult, error) {
	p := &PlanResult{Side: sd, MacMigrate: sd.Mac && l.Init}
	p.FirstSetup = p.MacMigrate && macos.NeedsFirstSetup(os.Getenv)
	var st *State
	if l.Init {
		if err := p.initValues(); err != nil {
			return p, err
		}
		if err := p.taskMoves(); err != nil {
			return p, err
		}
		if err := p.renameWorktree(); err != nil {
			return p, err
		}
	} else {
		var err error
		if st, err = Open(sd); err != nil {
			return p, err
		}
		p.Cur, p.Existed, p.Next = st.Cur, true, st.Cur
		p.AskOnly = map[string]bool{}
		if err := p.addProjects(l.Projects); err != nil {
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
	write := func() error {
		if err := os.WriteFile(tmpEdit, p.Next, 0o644); err != nil {
			return problem(fail.Other, "cannot write a temp file", "")
		}
		return nil
	}
	if err := write(); err != nil {
		return p, err
	}

	items := l.Items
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
		pl := &planner{st: st, p: p, o: o, added: map[string]bool{}, removed: map[string]bool{}}
		for _, it := range items {
			if err := pl.item(it); err != nil {
				return p, err
			}
		}
		if len(pl.exprs) > 0 {
			// A [tools] table without a tool goes.
			next, err := EditTOML(p.Next, append(pl.exprs, "del(.tools | select(length == 0))"))
			if err != nil {
				return p, err
			}
			p.Next = next
			if err := write(); err != nil {
				return p, err
			}
		}
	}
	if len(l.Links) > 0 && st != nil {
		var exprs []string
		for _, ln := range l.Links {
			list := projects.Links(st.Raw, ln.Tool)
			for _, n := range ln.Projects {
				if !slices.Contains(list, n) {
					list = append(list, n)
				}
			}
			b, _ := json.Marshal(list)
			exprs = append(exprs, ".tools["+q(ln.Tool)+"].projects = "+string(b))
			p.Notes = append(p.Notes, "link "+ln.Tool+" to "+strings.Join(ln.Projects, ", "))
		}
		next, err := EditTOML(p.Next, exprs)
		if err != nil {
			return p, err
		}
		p.Next = next
		if err := write(); err != nil {
			return p, err
		}
	}
	if l.Init {
		p.AskOnly = nil
	}

	// The questions and the answers.
	sel, err := SelectionOf(sd, tmpValues, sd.Values)
	if err != nil {
		return p, err
	}
	p.Sel = sel
	if l.Init {
		if err := p.dropCopies(sel, true); err != nil {
			return p, err
		}
	}
	given, err := CheckAnswers(sel, l.Answers)
	if err != nil {
		return p, err
	}
	p.Pending = Pending(sel, given, p.AskOnly)
	if sd.Mac && l.Backup != "" {
		if p.Next, err = EditTOML(p.Next, []string{".backup = " + q(l.Backup)}); err != nil {
			return p, err
		}
		p.Notes = append(p.Notes, "set backup")
		if err := write(); err != nil {
			return p, err
		}
	}
	if len(given) > 0 {
		var exprs []string
		for _, qq := range questions.Of(sel.Idx, sel.Tools) {
			if v, ok := given[qq.Name()]; ok {
				exprs = append(exprs, ".tools["+q(qq.Tool)+"]["+q(qq.Key)+"] = "+q(v))
				p.Notes = append(p.Notes, "answer "+qq.Name())
			}
		}
		if p.Next, err = EditTOML(p.Next, exprs); err != nil {
			return p, err
		}
		if err := write(); err != nil {
			return p, err
		}
	}
	if err := p.writePicks(sel, tmpValues, l.Picks, o.PicksOnly, write); err != nil {
		return p, err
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
		p.Changes = append([]oldform.Change{{Path: sd.EditFile(), Content: p.Next, Note: strings.Join(p.Notes, "; ")}}, p.Changes...)
	}

	// The plan of the sync, with the new values file.
	run := frontEnd(sd.Mac)
	envKey, envVal := "BOOTSTRAP_VALUES", tmpValues
	if sd.Mac {
		envVal = tmp
	}
	old, had := os.LookupEnv(envKey)
	_ = os.Setenv(envKey, envVal)
	oldform.Migrating = l.Init
	oldform.Moving = p.moving()
	args := SyncArgs(sd.Mac, true, o.NoBootstrap)
	if p.FirstSetup {
		args = append(args, macos.FirstSetupFlag)
	}
	// A missing pick never stops a plan: the next sync stops on it (D16 b).
	args = append(args, macos.NoPickFlag)
	planned, _, pc := run(args, io.Discard, io.Discard)
	if pc != fail.OK {
		// Again, with the output, so the messages show.
		out, errw := o.writers()
		_, _, pc = run(args, out, errw)
	}
	oldform.Migrating = false
	oldform.Moving = nil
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
	for _, ch := range p.Changes {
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
// problems.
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
	for i, pk := range picks {
		if sel == nil || valueAt(sel.Over, pk.Owner, pk.Key) == nil {
			continue
		}
		over[i] = true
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
	var exprs []string
	for _, ans := range answers {
		i := pickIndex(picks, ans)
		path := strings.Split(ans.Key, ".")
		at := ".tools[" + q(ans.Tool) + "]"
		for _, seg := range path {
			at += "[" + q(seg) + "]"
		}
		if ans.Value != "" {
			picks[i].Tool = ans.Value
			exprs = append(exprs, at+" = "+q(ans.Value))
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
			exprs = append(exprs, at+" = "+q(""))
			p.Notes = append(p.Notes, "clear the pick of "+ans.Key+" of "+ans.Tool)
		case userSets:
			exprs = append(exprs, "del("+at+")")
			// Each table of the key path that is now empty goes; the
			// [tools.<tool>] table stays.
			for n := len(path) - 1; n > 0; n-- {
				parent := ".tools[" + q(ans.Tool) + "]"
				for _, seg := range path[:n] {
					parent += "[" + q(seg) + "]"
				}
				exprs = append(exprs, "del("+parent+" | select(length == 0))")
			}
			p.Notes = append(p.Notes, "remove the pick of "+ans.Key+" of "+ans.Tool)
		default:
			continue
		}
		picks[i].Tool = ""
		if len(picks[i].Candidates) == 1 {
			picks[i].Tool = picks[i].Candidates[0]
		}
	}
	p.Picks = nil
	for _, pk := range picks {
		if pk.Missing() {
			p.Picks = append(p.Picks, pk)
		}
	}
	if len(exprs) == 0 {
		return nil
	}
	if p.Next, err = EditTOML(p.Next, exprs); err != nil {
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
// tables <ps> (detect --add). It changes through EditTOML, so the comments
// stay, and a failed sync puts the file back.
func (p *PlanResult) addProjects(ps []projects.Project) error {
	if len(ps) == 0 || p.Mac {
		return nil
	}
	repoFile := values.RepoFile(p.Values)
	cur, err := os.ReadFile(repoFile)
	if err != nil {
		return problem(fail.Usage, "cannot read "+p.Show(repoFile), "run bootstrap migrate")
	}
	var exprs, names []string
	for _, pr := range ps {
		exprs = append(exprs, ".projects["+q(pr.Name)+"].folder = "+q(pr.Folder))
		names = append(names, pr.Name)
	}
	next, err := EditTOML(cur, exprs)
	if err != nil {
		return err
	}
	p.Changes = append(p.Changes, oldform.Change{
		Path:    repoFile,
		Content: next,
		Edits:   []oldform.Edit{{Path: repoFile, Old: cur, Content: next}},
		Note:    "add the projects " + strings.Join(names, ", "),
	})
	return nil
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
	var exprs []string
	for _, n := range names {
		// An answer can have given the table already: keep its keys.
		exprs = append(exprs, ".tools["+q(n)+"] = (.tools["+q(n)+"] // {})")
		p.Notes = append(p.Notes, "add [tools."+n+"] (required by the base pack)")
	}
	if p.Next, err = EditTOML(p.Next, exprs); err != nil {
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
// comes along; on the repo side, repo.toml (RepoNew when init creates it) and
// releases.toml.
func (p *PlanResult) layout(tmp string) (string, string, error) {
	sd := p.Side
	if sd.Mac {
		v := tmp + "/" + filepath.Base(sd.Values)
		copyOverrides(sd.Values, v)
		return v, v, nil
	}
	dir := tmp + "/bootstrap"
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return "", "", problem(fail.Other, "cannot create a temp folder", "")
	}
	repoText := p.RepoNew
	if repoText == nil {
		b, err := os.ReadFile(values.RepoFile(sd.Values))
		if err != nil {
			return "", "", problem(fail.Usage, "cannot read "+sd.Show(values.RepoFile(sd.Values)), "run bootstrap migrate")
		}
		repoText = b
	}
	// The rename of init (D20) changes repo.toml after the other changes.
	if b := p.renamedRepo(); b != nil {
		repoText = b
	}
	if err := os.WriteFile(values.RepoFile(dir), repoText, 0o644); err != nil {
		return "", "", problem(fail.Other, "cannot write a temp file", "")
	}
	if b, err := os.ReadFile(values.ReleasesFile(sd.Values)); err == nil {
		_ = os.WriteFile(values.ReleasesFile(dir), b, 0o644)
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

// tmpState gives the state of the temporary values <tmpValues> of layout,
// with the edited text p.Next.
func (p *PlanResult) tmpState(tmpValues string) (*State, error) {
	var raw *source.Obj
	if p.Mac {
		var err error
		if raw, err = source.ReadTOML(tmpValues); err != nil {
			return nil, problem(fail.Usage, "cannot read "+p.Show(p.Values), "")
		}
	}
	return stateOf(p.Side, tmpValues, p.Next, raw)
}

// initValues gives the values of init: on the Mac, a new file with the key
// format, or the file migrated from its old form; on the repo side, each
// file of the values folder that is not there, with the key format.
func (p *PlanResult) initValues() error {
	sd := p.Side
	cur, err := os.ReadFile(sd.EditFile())
	p.Cur, p.Existed = cur, err == nil
	p.Next = cur
	if !sd.Mac {
		if !Exists(sd.Values) && Exists(OldValuesOf(sd.Root)) {
			return p.migrateFolder()
		}
		return p.initFolder()
	}
	if !p.Existed {
		if msg := macos.LostValues(os.Getenv, filepath.Dir(sd.Values)); msg != "" {
			return problem(fail.Usage, msg, "")
		}
		format := fmt.Sprintf("%s = %d\n", oldform.FormatKey, oldform.Format)
		p.Next = []byte(MacHeader + "\n\n" + format)
		p.Notes = append(p.Notes, "create the values file")
		return nil
	}
	var migs []oldform.Change
	ch, err := oldform.MigrateMac(sd.Values)
	if err != nil {
		return err
	}
	if ch != nil {
		migs = append(migs, *ch)
	}
	for _, ch := range migs {
		if ch.Path == sd.Values {
			p.Next = ch.Content
			p.Notes = append(p.Notes, ch.Note)
		} else {
			p.Changes = append(p.Changes, ch)
		}
	}
	return nil
}

// initFolder gives the files of the values folder that init creates:
// tools.toml (p.Next) and repo.toml (p.RepoNew), each with format = 3. A new
// repo.toml has the name of the folder as repo_name, the main environment of
// the catalog as its environment (initEnv), and the core branches of
// CoreBranches with the candidates of the catalog (initCandidates).
func (p *PlanResult) initFolder() error {
	sd := p.Side
	format := fmt.Sprintf("%s = %d\n", oldform.FormatKey, values.Format)
	if !p.Existed {
		p.Next = []byte(ToolsHeader + "\n\n" + format)
		p.Notes = append(p.Notes, "create "+values.ToolsName)
	}
	repoFile := values.RepoFile(sd.Values)
	if Exists(repoFile) {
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
	p.Changes = append(p.Changes, oldform.Change{Path: repoFile, Content: p.RepoNew, Note: "create " + values.RepoName})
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

// OldValuesOf gives the old values file of the repository <root>.
func OldValuesOf(root string) string { return strings.TrimSuffix(root, "/") + "/" + oldform.OldValues }

// migrateFolder gives the migration of the old values file of the repo to
// the values folder (D4, D5, D10, D70): first the migration of each older
// form of the file to format = 2, then the split into repo.toml and
// tools.toml with format = 3, the move of the old manifest, and the removal
// of the old values file and its overrides file.
func (p *PlanResult) migrateFolder() error {
	sd := p.Side
	root := strings.TrimSuffix(sd.Root, "/")
	oldValues := OldValuesOf(root)
	in, err := os.ReadFile(oldValues)
	if err != nil {
		return problem(fail.Usage, "cannot read "+sd.Show(oldValues), "")
	}
	p.Old = append(p.Old, oldform.Change{Path: oldValues, Content: in})
	migs, err := oldform.MigrateRepo(root, oldValues)
	if err != nil {
		return err
	}
	var others []oldform.Change
	for _, ch := range migs {
		if ch.Path == oldValues {
			in = ch.Content
			p.Notes = append(p.Notes, ch.Note)
		} else {
			others = append(others, ch)
		}
	}
	overrides := root + "/" + oldform.OldOverrides
	subs := Gitmodules(root)
	split, err := oldform.SplitRepo(in, sd.Show(oldValues), overrides, func(b string) bool { return BranchExists(root, b) }, func(f string) bool { return subs[f] })
	if err != nil {
		return err
	}
	p.Notes = append(p.Notes, "split "+oldform.OldValues+" into "+values.RepoName+" and "+values.ToolsName)
	p.Notes = append(p.Notes, split.Notes...)
	p.Migrated, p.Existed, p.Cur = true, false, nil
	p.Next = toolsHead(split.Tools)
	p.RepoNew = split.Repo
	p.Changes = append(p.Changes, oldform.Change{Path: values.RepoFile(sd.Values), Content: p.RepoNew, Note: "split from " + oldform.OldValues})
	gone := []oldform.Change{{Path: oldValues, Remove: true, Note: "moved to " + values.Folder + "/"}}
	if b, err := os.ReadFile(overrides); err == nil {
		p.Old = append(p.Old, oldform.Change{Path: overrides, Content: b})
		gone = append(gone, oldform.Change{Path: overrides, Remove: true, Note: "moved to [overrides.tools.*] of " + values.ToolsName})
	}
	oldManifest := root + "/" + oldform.OldManifest
	if b, err := os.ReadFile(oldManifest); err == nil {
		p.Old = append(p.Old, oldform.Change{Path: oldManifest, Content: b})
		p.Changes = append(p.Changes, oldform.Change{Path: values.ManifestFile(sd.Values), Content: b, Note: "moved from " + oldform.OldManifest})
		gone = append(gone, oldform.Change{Path: oldManifest, Remove: true, Note: "moved to " + values.Folder + "/" + values.ManifestName})
	}
	p.Changes = append(append(p.Changes, gone...), others...)
	return nil
}

// taskMoves adds the change of init that moves the own test tasks of the
// repo into 50-local parts (D4, D7, D12, D25): one change for all the files.
// A target that exists stops init with code 2, before it moves a file (D8,
// D20).
func (p *PlanResult) taskMoves() error {
	if p.Mac {
		return nil
	}
	p.movesAt = len(p.Changes)
	moves, err := oldform.PlanMoves(p.Root, oldform.Listed(manifestText(p.Side)), p.Show)
	if err != nil || len(moves) == 0 {
		return err
	}
	p.Changes = append(p.Changes, oldform.Change{
		Path:  strings.TrimSuffix(p.Root, "/") + "/" + oldform.TasksDir,
		Moves: moves,
		Note:  oldform.MoveNote + ": " + oldform.MoveDetail(moves, p.Show),
	})
	return nil
}

// knownCopies adds the changes of init that remove the known old copies of
// the parts of the selected tools of <sel> (D4, D5): one change for each
// tool, at the place of the move of the own test tasks, before it. The move
// then does not move such a file. A copy of a tool that is not selected
// stays. It adds no removal of a header copy of a dispatcher, so
// MigrateNeeded, which calls it, does not count one.
func (p *PlanResult) knownCopies(sel *Selected) error { return p.dropCopies(sel, false) }

// dropCopies adds the changes of knownCopies and, with <withHeads>, one more
// change after them that removes the old header copies of the dispatchers
// of the selected tools (oldform.HeaderCopies, D22). Only the plan of init
// sets <withHeads>: sync and tui do not run migrate for such a copy alone.
func (p *PlanResult) dropCopies(sel *Selected, withHeads bool) error {
	if p.Mac {
		return nil
	}
	copies := oldform.KnownCopies(p.Root, oldform.Parts(sel.Idx, sel.Tools))
	var heads []oldform.Copy
	if withHeads {
		heads = oldform.HeaderCopies(p.Root, oldform.Listed(manifestText(p.Side)), sel.Idx, sel.Tools)
	}
	if len(copies) == 0 && len(heads) == 0 {
		return nil
	}
	dropped := map[string]bool{}
	var adds []oldform.Change
	var tools []string
	byTool := map[string][]oldform.Copy{}
	for _, c := range copies {
		if byTool[c.Tool] == nil {
			tools = append(tools, c.Tool)
		}
		byTool[c.Tool] = append(byTool[c.Tool], c)
		dropped[c.Path] = true
	}
	for _, tool := range tools {
		drops, err := oldform.DropsOf(byTool[tool])
		if err != nil {
			return err
		}
		adds = append(adds, oldform.Change{
			Path:  strings.TrimSuffix(p.Root, "/") + "/" + oldform.TasksDir,
			Drops: drops,
			Note:  oldform.CopiesNote(tool) + ": " + oldform.DropDetail(drops, p.Show),
		})
	}
	// The old header copies of the dispatchers go (D22).
	if len(heads) > 0 {
		drops, err := oldform.DropsOf(heads)
		if err != nil {
			return err
		}
		for _, c := range heads {
			dropped[c.Path] = true
		}
		adds = append(adds, oldform.Change{
			Path:  strings.TrimSuffix(p.Root, "/") + "/" + oldform.TasksDir,
			Drops: drops,
			Note:  oldform.HeaderNote + ": " + oldform.DropDetail(drops, p.Show),
		})
	}
	// The move of a removed file goes.
	var rest []oldform.Change
	for _, ch := range p.Changes {
		if len(ch.Moves) == 0 {
			rest = append(rest, ch)
			continue
		}
		var moves []oldform.Move
		for _, m := range ch.Moves {
			if !dropped[m.From] {
				moves = append(moves, m)
			}
		}
		if len(moves) == 0 {
			continue
		}
		ch.Moves = moves
		ch.Note = oldform.MoveNote + ": " + oldform.MoveDetail(moves, p.Show)
		rest = append(rest, ch)
	}
	at := min(p.movesAt, len(rest))
	p.Changes = append(append(append([]oldform.Change{}, rest[:at]...), adds...), rest[at:]...)
	return nil
}

// moving gives the files that the changes of the plan move or remove, for
// the dry run of the sync (oldform.Moving), or nil.
func (p *PlanResult) moving() map[string]bool {
	var out map[string]bool
	for _, ch := range p.Changes {
		for _, d := range ch.Drops {
			if out == nil {
				out = map[string]bool{}
			}
			out[d.Path] = true
		}
		for _, m := range ch.Moves {
			if out == nil {
				out = map[string]bool{}
			}
			out[m.From] = true
		}
	}
	return out
}

// manifestText gives the manifest of the last run of the repo of <sd>: the
// one of the values folder, else the old one that a migration moves.
func manifestText(sd Side) []byte {
	root := strings.TrimSuffix(sd.Root, "/")
	if b, ok := oldform.ManifestText(root, values.ManifestFile(sd.Values)); ok {
		return b
	}
	b, _ := oldform.ManifestText(root, root+"/"+oldform.OldManifest)
	return b
}

// renameWorktree adds the change of init that renames OldWorktreeCmd to
// NewWorktreeCmd in WtFile and in the worktree_install of each member of
// repo.toml (D20): one change for both files, whose note lists each file and
// key. repo.toml is the one that init writes (RepoNew), else the one on disk;
// it changes through EditTOML, the writer of config set, so its comments
// stay. Only the command text changes.
func (p *PlanResult) renameWorktree() error {
	if p.Mac {
		return nil
	}
	root := strings.TrimSuffix(p.Root, "/")
	var edits []oldform.Edit
	var detail []string
	if b, ok := oldform.WtText(root); ok {
		path := root + "/" + oldform.WtFile
		edits = append(edits, oldform.Edit{Path: path, Old: b, Content: []byte(oldform.RenameCmd(string(b)))})
		detail = append(detail, p.Show(path))
	}
	repoFile := values.RepoFile(p.Values)
	cur := p.RepoNew
	if cur == nil {
		if b, err := os.ReadFile(repoFile); err == nil {
			cur = b
		}
	}
	if cur != nil {
		raw, err := rawTOML(cur, p.Show(repoFile))
		if err != nil {
			return err
		}
		names, vals := oldform.OldMembers(raw, "members")
		if len(names) > 0 {
			var exprs, keys []string
			for _, n := range names {
				exprs = append(exprs, ".members["+q(n)+"].worktree_install = "+strings.TrimSpace(source.JSON(oldform.RenameCmd(vals[n]))))
				keys = append(keys, "members."+n+".worktree_install")
			}
			next, err := EditTOML(cur, exprs)
			if err != nil {
				return err
			}
			edits = append(edits, oldform.Edit{Path: repoFile, Old: cur, Content: next})
			detail = append(detail, p.Show(repoFile)+" "+strings.Join(keys, ", "))
		}
	}
	if len(edits) == 0 {
		return nil
	}
	p.Changes = append(p.Changes, oldform.Change{
		Path:  root + "/.config",
		Edits: edits,
		Note:  oldform.RenameNote + ": " + strings.Join(detail, "; "),
	})
	return nil
}

// renamedRepo gives the repo.toml of the rename of init (D20), or nil.
func (p *PlanResult) renamedRepo() []byte {
	repoFile := values.RepoFile(p.Values)
	for _, ch := range p.Changes {
		for _, e := range ch.Edits {
			if e.Path == repoFile {
				return e.Content
			}
		}
	}
	return nil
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

// toolsHead gives the tools.toml <text> of a migration with the header of
// tools.toml in place of its first comment lines: they are the header of the
// old file, or the comment of its first key, and repo.toml keeps them.
func toolsHead(text []byte) []byte {
	lines := strings.SplitAfter(string(text), "\n")
	i := 0
	for i < len(lines) && strings.HasPrefix(lines[i], "#") {
		i++
	}
	rest := strings.TrimLeft(strings.Join(lines[i:], ""), "\n")
	return []byte(ToolsHeader + "\n\n" + rest)
}

// MigrateNeeded tells if bootstrap migrate has a change to make on the side
// <sd>, whose clone is set: an old form of the values, a missing file of the
// values folder, an own test task to move, the old worktree command (in
// oldform.WtFile or in the worktree_install of a member of repo.toml), a
// known old copy of a test part of a selected tool (knownCopies), or, with
// <questions>, a question of a selected tool without an answer. It does not
// count an old header copy of a dispatcher: init alone removes one (D22). A
// side without values (no values file or folder, and no old form) gives
// false: its adoption is an explicit bootstrap migrate. It writes nothing and
// runs no script and no sync, so sync and tui call it first.
func MigrateNeeded(sd Side, questions bool) (bool, error) {
	if sd.Mac && !Exists(sd.Values) {
		return false, nil
	}
	if !sd.Mac && !Exists(sd.Values) && !Exists(OldValuesOf(sd.Root)) {
		return false, nil
	}
	p := &PlanResult{Side: sd}
	if err := p.initValues(); err != nil {
		return false, err
	}
	if err := p.taskMoves(); err != nil {
		return false, err
	}
	if err := p.renameWorktree(); err != nil {
		return false, err
	}
	if len(p.Changes) > 0 || !p.Existed || !bytes.Equal(p.Next, p.Cur) {
		return true, nil
	}
	sel, err := SelectionOf(sd, sd.Values, sd.Values)
	if err != nil {
		return false, err
	}
	if err := p.knownCopies(sel); err != nil {
		return false, err
	}
	if len(p.Changes) > 0 {
		return true, nil
	}
	return questions && len(Pending(sel, nil, nil)) > 0, nil
}

// planner applies the items of a change list to the state of the values
// file. added and removed hold the changes of the items before, so an item
// sees them.
type planner struct {
	st             *State
	p              *PlanResult
	o              Options
	exprs          []string
	added, removed map[string]bool
	// direct holds the tools that an item names and that it selects, when
	// it is not nil (Effect).
	direct map[string]bool
}

func (pl *planner) selected(t string) bool {
	return pl.added[t] || (!pl.removed[t] && pl.st.Selected(t))
}

func (pl *planner) named(t string) bool {
	return pl.added[t] || (!pl.removed[t] && pl.st.Named[t])
}

func (pl *planner) note(expr, note string) {
	pl.exprs = append(pl.exprs, expr)
	pl.p.Notes = append(pl.p.Notes, note)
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
		return pl.addPack(it.Names, it.Exclude)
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
		pl.note(it.Package.expr(), "add "+it.Package.Key+" to "+it.Package.Table())
	case SetValue:
		if len(it.Names) != 1 {
			return problem(fail.Other, "a SetValue item names one tool", "")
		}
		t := it.Names[0]
		at := ".tools[" + q(t) + "]"
		for _, seg := range strings.Split(it.Key, ".") {
			at += "[" + q(seg) + "]"
		}
		pl.note(at+" = "+q(it.Value), "set "+t+"."+it.Key)
	default:
		return problem(fail.Other, fmt.Sprintf("an unknown item kind %d", it.Kind), "")
	}
	return nil
}

// add adds <names> and each tool that they depend on, that the selection
// does not have yet. A dependency with selectable = false gets no table: the
// sync installs it through depends. With <reason>, a name that is selected
// gives the reason "<name> is already selected".
func (pl *planner) add(names []string, reason bool) {
	st := pl.st
	named := map[string]bool{}
	for _, n := range names {
		named[n] = true
		if pl.direct != nil {
			pl.direct[n] = true
		}
		if reason && pl.selected(n) {
			pl.p.Reasons = append(pl.p.Reasons, n+" is already selected")
		}
	}
	// Each name and its dependencies, a dependency before its tool.
	w, _ := selection.Walk(names, func(t string) ([]string, error) {
		return append([]string(nil), st.Manifest(t).Depends...), nil
	}, func(string) error { return nil })
	for _, t := range w.Visited {
		if pl.selected(t) {
			continue
		}
		if m := st.Manifest(t); !named[t] && m != nil && !m.Selectable {
			continue
		}
		pl.added[t] = true
		if pl.p.AskOnly != nil {
			pl.p.AskOnly[t] = true
		}
		pl.note(".tools["+q(t)+"] = {}", "select "+t)
	}
}

// expansion is the expansion of a pack: its tools, its excluded tools, and
// the pack of each member key.
type expansion struct {
	tools, excluded []string
	keys            map[string]string
}

// walk expands the pack <name>: each member in file order, a "pack:<x>"
// member expanded in turn. A member of <ex>, and each tool below it, is
// excluded.
func (e *expansion) walk(packs *source.Packs, name string, ex map[string]bool, dropped bool, seen map[string]bool) {
	if seen[name] {
		return
	}
	seen[name] = true
	defer delete(seen, name)
	for _, o := range packs.Order {
		if o.Pack != name || !packs.HasMember(name, o.Key) {
			continue
		}
		if _, ok := e.keys[o.Key]; !ok {
			e.keys[o.Key] = name
		}
		d := dropped || ex[o.Key]
		if rest, ok := strings.CutPrefix(o.Key, "pack:"); ok {
			e.walk(packs, rest, ex, d, seen)
			continue
		}
		if d {
			e.excluded = append(e.excluded, o.Key)
		} else {
			e.tools = append(e.tools, o.Key)
		}
	}
}

// addPack adds the members of the packs <names> that are not selected yet,
// without the members of <exclude>, and their new dependencies. It leaves
// out a member whose hosts leave out this host, a member with selectable =
// false, and in a submodule a member with root_only.
func (pl *planner) addPack(names, exclude []string) error {
	st := pl.st
	if len(names) > 1 && len(exclude) > 0 {
		return problem(fail.Usage, "--exclude needs exactly one pack name", "run "+CmdName(st.Mac, "add pack")+" once for each pack")
	}
	var errs []error
	for _, n := range names {
		if !st.Packs.HasPack(n) {
			errs = append(errs, problem(fail.Missing, n+" is not a bootstrap pack", ""))
		}
	}
	if err := join(errs); err != nil {
		return err
	}
	ex := map[string]bool{}
	for _, m := range exclude {
		ex[m] = true
	}
	host := source.HostName()
	sub := !st.Mac && values.SubmoduleMember(st.Raw, func() bool { return InSubmodule(st.Root) })
	for _, name := range names {
		e := &expansion{keys: map[string]string{}}
		e.walk(st.Packs, name, ex, false, map[string]bool{})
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
			if !pl.selected(t) {
				news = append(news, t)
			}
		}
		if len(news) == 0 {
			pl.p.Reasons = append(pl.p.Reasons, name+" is already selected")
			continue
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

// remove removes <names>, and each dependency of them that is a
// [tools.<name>] table and that no other selected tool needs. <extra> are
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
		case !pl.named(n) && st.PackOf(n) != "":
			errs = append(errs, problem(fail.Usage, fmt.Sprintf("%s comes from the %s pack, so %s cannot remove it", n, st.PackOf(n), verb), ""))
		case !pl.named(n) && !pl.selected(n):
			errs = append(errs, problem(fail.Usage, n+" is not selected", ""))
		}
	}
	if err := join(errs); err != nil {
		return err
	}
	// The pack tools stay; each other tool stays when it is a [tools.*]
	// table that is not removed.
	var packTools []string
	for _, e := range st.Res.Sel {
		if !strings.HasPrefix(e.Src, "tools.") {
			packTools = append(packTools, e.Tool)
		}
	}
	tables := map[string]bool{}
	for t := range st.Named {
		tables[t] = pl.named(t)
	}
	for t := range pl.added {
		tables[t] = true
	}
	var deps []string
	for _, n := range names {
		deps = append(deps, st.Manifest(n).Depends...)
	}
	cands := map[string]bool{}
	for t := range st.Closure(deps) {
		if tables[t] && !removed[t] {
			cands[t] = true
		}
	}
	kept := map[string]bool{}
	var need map[string]bool
	for {
		start := append(append([]string(nil), packTools...), extra...)
		for t, v := range tables {
			if v && !removed[t] && (!cands[t] || kept[t]) {
				start = append(start, t)
			}
		}
		need = st.Closure(start)
		changed := false
		for t := range cands {
			if need[t] && !kept[t] {
				kept[t] = true
				changed = true
			}
		}
		if !changed {
			break
		}
	}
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
	for _, n := range names {
		if pl.named(n) {
			pl.note("del(.tools["+q(n)+"])", "remove "+n)
		}
	}
	gone := append([]string(nil), names...)
	for _, t := range sortedKeys(cands) {
		if !kept[t] {
			pl.note("del(.tools["+q(t)+"])", "remove "+t+" (a dependency that no tool needs)")
			gone = append(gone, t)
		}
	}
	for _, t := range gone {
		pl.removed[t] = true
		delete(pl.added, t)
		delete(pl.direct, t)
	}
	// The seeds of the removed tools stay; the command lists them.
	for _, t := range gone {
		if need[t] {
			continue
		}
		for _, fe := range st.Manifest(t).Files {
			if p := st.TargetPath(fe); fe.Mode == "seed" && p != "" && Exists(p) {
				pl.p.Seeds = append(pl.p.Seeds, p)
			}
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
			pl.exprs = append(pl.exprs, ".tools["+q(newT)+"].env = "+source.JSON(e.Get("env")))
		}
	}
	pl.p.Before = &Script{Runner: r, Job: scripts.Job{Tool: newT, Name: name, Input: st.Input(newT, oldT)}, Note: "move the files of " + oldT + " to " + newT}
	return nil
}
