package core

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/manifest"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
	"github.com/virajp/bootstrap/cli/internal/yqedit"
)

// The migration of bootstrap migrate and bootstrap mac migrate: the format
// steps and the tool steps of cli/internal/migrate, run in a scratch copy
// (repo side) or with a save of the paths (Mac side, as a dry run), whose
// change list the plan writes after the consent (D7, D9, D16, D20, D31).

const (
	// The lowest input format of a format step that gets
	// BOOTSTRAP_SELECTION (D31): the [tools.*] tables, the packs and the
	// members have the newest form from it.
	repoSelectionFrom = 3
	macSelectionFrom  = 2
	// scanFormat is the Mac format of the [install] table: mac migrate runs
	// the package scan of mac detect when its run moves macos.toml to it,
	// or when it makes a new macos.toml (D27).
	scanFormat = 3
	// The old values file of a repository (formats 1 and 2), its overrides
	// file and its manifest, before the values folder.
	oldValuesName   = ".config/bootstrap.toml"
	oldManifestName = ".config/repo-generated.tsv"
	// folderHint is the fix of a repository with the old values file and
	// the values folder.
	folderHint = "remove one: compare .config/bootstrap.toml with .config/bootstrap/"
)

// OldValuesOf gives the old values file of the repository <root>.
func OldValuesOf(root string) string { return strings.TrimSuffix(root, "/") + "/" + oldValuesName }

// newestFormat gives the format of the values of the side: the highest
// format step of its migrations folder (TestFormats).
func newestFormat(mac bool) int {
	if mac {
		return macos.Format
	}
	return values.Format
}

// manifestOf gives the manifest of the side <sd>.
func manifestOf(sd Side) string {
	if sd.Mac {
		return macos.ManifestFile(os.Getenv)
	}
	return values.ManifestFile(sd.Values)
}

// formatNow gives the format of the values of <sd> (migrate.FormatOf): the
// old values file of a repository when the values folder is not there, else
// repo.toml (macos.toml on the Mac); 0 for no values. It also gives the file
// as a message shows it.
func formatNow(sd Side) (int, string, error) {
	file, old := sd.EditFile(), ""
	if !sd.Mac {
		file = values.RepoFile(sd.Values)
		if !Exists(sd.Values) {
			old = OldValuesOf(sd.Root)
		}
	}
	n, err := migrate.FormatOf(old, file)
	if old != "" && Exists(old) {
		file = old
	}
	return n, sd.Show(file), err
}

// StepsPending gives the message of a step of bootstrap migrate that did
// not run (D29): a format step of the values (also an old values file, and a
// values file with no key format), or a tool step of a selected tool. It
// gives "" when no step is pending, or when the side has no values.
func StepsPending(sd Side) (string, error) {
	format, shown, err := formatNow(sd)
	if err != nil || format == 0 {
		return "", err
	}
	if msg := migrate.FormatStop(shown, format, newestFormat(sd.Mac)); msg != "" {
		return msg, nil
	}
	if !sd.Mac {
		for _, f := range []string{values.RepoFile(sd.Values), values.ToolsFile(sd.Values)} {
			if !Exists(f) {
				return "", nil
			}
		}
	}
	sel, err := SelectionOf(sd, sd.Values, sd.Values)
	if err != nil {
		return "", err
	}
	recs, err := migrate.ReadRecords(manifestOf(sd))
	if err != nil {
		return "", err
	}
	return migrate.ToolsStop(migrate.Pending(migrate.Versions(sel.Idx, sel.Tools), recs)), nil
}

// PendingProblem gives the stop of D29 for <sd>, with the hint of its side,
// or nil.
func PendingProblem(sd Side) error {
	msg, err := StepsPending(sd)
	if err != nil || msg == "" {
		return err
	}
	side := migrate.Repo
	if sd.Mac {
		side = migrate.Macos
	}
	return problem(fail.Usage, msg, migrate.Hint(side))
}

// runOptions gives the options of a run of the steps of the plan.
func (p *PlanResult) runOptions() migrate.Options {
	sd := p.Side
	side, from := migrate.Repo, repoSelectionFrom
	o := migrate.Options{
		Clone: sd.Clone, Bin: os.Getenv("BOOTSTRAP_BIN"), Cache: tmpDir(),
		Selection: selectionReader(sd), Manifest: manifestOf(sd), Keep: p.keep,
	}
	if sd.Mac {
		side, from = migrate.Macos, macSelectionFrom
		o.Root, o.Values, o.ValuesFile = sd.Home(), filepath.Dir(sd.Values), sd.Values
		// The plan writes nothing: each saved path goes back after the run.
		o.DryRun = true
	} else {
		root := strings.TrimSuffix(sd.Root, "/")
		o.Root, o.Values, o.ValuesFile = root, sd.Values, values.RepoFile(sd.Values)
		o.OldValues, o.OldManifest = OldValuesOf(root), root+"/"+oldManifestName
	}
	o.Side, o.SelectionFrom = side, from
	if idx, err := (source.Source{Root: sd.Clone, Side: sourceSide(sd.Mac)}).Open(); idx != nil && err == nil {
		o.Exec, _ = idx.RunnerExec()
	}
	return o
}

func sourceSide(mac bool) source.Side {
	if mac {
		return source.Macos
	}
	return source.Repo
}

// selectionReader gives the reader of BOOTSTRAP_SELECTION for <sd> (D31):
// the [tools.*] tables, the packs and the members of the values folder, at
// any format from repoSelectionFrom (macSelectionFrom on the Mac), with the
// keys of the catalog of the clone, rendered with the values. It reads no
// install table.
func selectionReader(sd Side) migrate.Reader {
	return func(dir string) (migrate.Selection, error) {
		idx, err := source.Source{Root: sd.Clone, Side: sourceSide(sd.Mac)}.Open()
		if err != nil {
			return migrate.Selection{}, err
		}
		var res *selection.Resolved
		var user, over *source.Obj
		if sd.Mac {
			file := dir + "/" + filepath.Base(sd.Values)
			v, err := values.ReadMacosSelection(file, sd.Show(sd.Values))
			if err != nil {
				return migrate.Selection{}, err
			}
			if res, err = selection.ResolveMacos(idx, v); err != nil {
				return migrate.Selection{}, err
			}
			ov := values.OverridesPath(file)
			if over, err = values.ReadOverrides(ov, sd.Show(values.OverridesPath(sd.Values))); err != nil {
				return migrate.Selection{}, err
			}
			user = v.User
		} else {
			v, err := values.ReadRepoSelection(dir, sd.Show(sd.Values))
			if err != nil {
				return migrate.Selection{}, err
			}
			if res, err = selection.ResolveRepo(idx, v, values.SubmoduleMember(v.Raw, func() bool { return InSubmodule(sd.Root) })); err != nil {
				return migrate.Selection{}, err
			}
			user, over = v.User, v.Over
		}
		return selectionKeys(idx, res, user, over)
	}
}

// selectionKeys gives the selection <res> with the version of each tool and
// the keys of its [install] and [install_env] entries, rendered with the
// merged values of the user values <user> and the overrides <over>.
func selectionKeys(idx *source.Index, res *selection.Resolved, user, over *source.Obj) (migrate.Selection, error) {
	m, err := values.Merge(values.Input{
		Index: idx, Selected: res.Tools, Keep: res.Keep, User: user, Overrides: over,
		ShownRoot: idx.Source.ToolsShown(), NoPickCheck: true,
	})
	if err != nil {
		return migrate.Selection{}, err
	}
	install, installEnv, err := values.InstallKeys(idx, m, nil)
	if err != nil {
		return migrate.Selection{}, err
	}
	versions := migrate.Versions(idx, res.Tools)
	out := migrate.Selection{Tools: []migrate.Tool{}}
	for _, t := range res.Tools {
		out.Tools = append(out.Tools, migrate.Tool{Name: t, Version: versions[t], Install: install[t], InstallEnv: installEnv[t]})
	}
	return out, nil
}

// content gives the content of <path> after the changes of the plan, and
// whether it exists then.
func (p *PlanResult) content(path string) ([]byte, bool) {
	for i := len(p.Changes) - 1; i >= 0; i-- {
		if c := p.Changes[i]; c.Path == path {
			return c.Content, !c.Remove
		}
	}
	b, ok, err := p.under(path)
	return b, ok && err == nil
}

// under gives the text of <path> below p.Changes, which Apply writes last: the
// change of a removal script, else the file on disk. It tells if the file is
// there.
func (p *PlanResult) under(path string) ([]byte, bool, error) {
	for _, c := range p.Removal {
		if c.Path == path {
			return c.Content, !c.Remove, nil
		}
	}
	return readFile(path)
}

// rebase makes the changes of repo.toml, releases.toml and packs.toml of the
// list <l> again when a removal script changed one of these files, so that the
// plan keeps the change of the script. When both change one key, the list
// wins. It writes the copies of the files in <tmpValues> again. It does nothing
// for a migration (List.Init), whose steps also give changes.
func (p *PlanResult) rebase(l List, idx *source.Index, tmpValues string) error {
	files := []ConfigFile{RepoValues, ReleaseLevels, OwnPacks}
	if p.Mac || p.init || !slices.ContainsFunc(files, func(f ConfigFile) bool {
		return slices.ContainsFunc(p.Removal, func(c Change) bool { return c.Path == f.pathOf(p.Side) })
	}) {
		return nil
	}
	// Before the values file joins them, the changes of a plan with no
	// migration are only of these files. The notes of the first time stay.
	notes, records := slices.Clone(p.Notes), p.records
	p.Changes, p.records = nil, nil
	if err := p.configEdits(p.configRules(idx), l.Config, false); err != nil {
		return err
	}
	if err := p.addProjects(l.Projects); err != nil {
		return err
	}
	if _, err := p.unrecord(l.Unrecord); err != nil {
		return err
	}
	for _, r := range records {
		if _, err := p.recordPack(r.pack, r.projects); err != nil {
			return err
		}
	}
	p.Notes = notes
	at := Side{Values: tmpValues}
	for _, f := range files {
		text, ok := p.content(f.pathOf(p.Side))
		var err error
		if ok {
			err = os.WriteFile(f.pathOf(at), text, 0o644)
		} else if err = os.Remove(f.pathOf(at)); os.IsNotExist(err) {
			err = nil
		}
		if err != nil {
			return problem(fail.Other, "cannot write a temp file", "")
		}
	}
	return nil
}

// sameFile tells if the paths <a> and <b> name one file.
func sameFile(a, b string) bool {
	if a == b {
		return true
	}
	fa, err1 := os.Stat(a)
	fb, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(fa, fb)
}

// runSteps runs the pending steps of the values of the side, when a step is
// pending (StepsPending), and adds their change list to the plan: the
// edited file goes to p.Next, each other file to p.Changes, with the version
// rows of the manifest (D31). A step that stops for a decision gives
// p.Items and no change: the stop writes nothing (D73).
func (p *PlanResult) runSteps() error {
	sd := p.Side
	msg, err := StepsPending(sd)
	if err != nil || msg == "" {
		return err
	}
	from, _, err := formatNow(sd)
	if err != nil {
		return err
	}
	res, err := migrate.Run(p.runOptions())
	if err != nil {
		return err
	}
	p.Migrated = true
	if res.Stopped() {
		p.Items = res.Items
		return nil
	}
	for _, s := range res.Ran {
		p.Notes = append(p.Notes, "run "+s)
	}
	for _, c := range res.Changes {
		if !c.Remove && sameFile(c.Path, sd.EditFile()) {
			p.Next = c.Content
			continue
		}
		p.Changes = append(p.Changes, Change{Path: c.Path, Content: c.Content, Mode: c.Mode, Link: c.Link, Remove: c.Remove, Note: "migrated"})
	}
	if err := p.versionChange(res.Versions); err != nil {
		return err
	}
	p.scanDue = sd.Mac && from < scanFormat && res.Format >= scanFormat
	return nil
}

// versionChange sets the version rows of the manifest of the side to
// <versions> in the change list (D31). A manifest that is not there after
// the changes gets none: the sync writes it.
func (p *PlanResult) versionChange(versions map[string]int) error {
	if versions == nil {
		return nil
	}
	path := manifestOf(p.Side)
	cur, ok := p.content(path)
	if !ok {
		return nil
	}
	set := map[string]bool{}
	var lines []string
	for _, l := range strings.Split(string(cur), "\n") {
		if l == "" || l == manifest.FirstLine || strings.HasPrefix(l, migrate.VersionTag+"\t") || set[l] {
			continue
		}
		set[l] = true
		lines = append(lines, l)
	}
	for _, r := range manifest.VersionRows(versions) {
		lines = append(lines, r.String())
	}
	sort.Strings(lines)
	next := []byte(manifest.FirstLine + "\n" + strings.Join(lines, "\n") + "\n")
	if bytes.Equal(next, cur) {
		return nil
	}
	for i := range p.Changes {
		if p.Changes[i].Path == path {
			p.Changes[i].Content = next
			return nil
		}
	}
	p.Changes = append(p.Changes, Change{Path: path, Content: next, Note: "record the tool versions"})
	return nil
}

// runRemoval runs the removal script of each tool of <dropped> that has
// one, in name order, before the sync (D17). Its changes go to p.Removal,
// and a stop for a decision gives p.Items and no change (D73).
func (p *PlanResult) runRemoval(dropped []string) error {
	sd := p.Side
	side := migrate.Repo
	if sd.Mac {
		side = migrate.Macos
	}
	var tools []string
	for _, t := range dropped {
		_, script, err := migrate.ToolSteps(sd.Clone, side, t)
		if err != nil {
			return err
		}
		if script != "" {
			tools = append(tools, t)
		}
	}
	if len(tools) == 0 {
		return nil
	}
	sort.Strings(tools)
	res, err := migrate.Remove(p.runOptions(), tools)
	if err != nil {
		return err
	}
	if res.Stopped() {
		p.Items = res.Items
		return nil
	}
	for _, s := range res.Ran {
		p.Notes = append(p.Notes, "run "+s)
	}
	for _, c := range res.Changes {
		p.Removal = append(p.Removal, Change{Path: c.Path, Content: c.Content, Mode: c.Mode, Link: c.Link, Remove: c.Remove, Note: "removal"})
	}
	return nil
}

// writeKeep adds each id of List.Keep that is not there to [migrations] keep
// of repo.toml (macos.toml on the Mac), after the changes of the steps, so the
// file is as after the answer in the prompt of the CLI. <write> writes the
// temporary copy of the edited file again, and <tmpValues> has the copy of
// repo.toml.
func (p *PlanResult) writeKeep(tmpValues string, write func() error) error {
	if len(p.keep) == 0 {
		return nil
	}
	path, cur := p.EditFile(), p.Next
	if !p.Mac {
		path = values.RepoFile(p.Values)
		var ok bool
		if cur, ok = p.content(path); !ok {
			return problem(fail.Usage, "cannot read "+p.Show(path), "run bootstrap migrate")
		}
	}
	raw, err := rawTOML(cur, p.Show(path))
	if err != nil {
		return err
	}
	have, inFile := keyOf(raw, "migrations", "keep").([]any)
	var news []any
	var notes []string
	for _, id := range p.keep {
		if !slices.Contains(have, any(id)) && !slices.Contains(news, any(id)) {
			news = append(news, id)
			notes = append(notes, "keep "+id)
		}
	}
	if len(news) == 0 {
		return nil
	}
	e := yqedit.SetEdit(news, "migrations", "keep")
	if inFile {
		// The ids go into the list of the file, so its comments stay.
		e = yqedit.AddEdit(news, "migrations", "keep")
	}
	next, err := yqedit.Apply(cur, []yqedit.Edit{e})
	if err != nil {
		return err
	}
	if p.Mac {
		p.Next = next
		p.Notes = append(p.Notes, notes...)
		return write()
	}
	p.joinChange(Change{Path: path, Content: next, Note: strings.Join(notes, "; ")})
	if err := os.WriteFile(values.RepoFile(tmpValues), next, 0o644); err != nil {
		return problem(fail.Other, "cannot write a temp file", "")
	}
	return nil
}

// dropOverrides removes from p.Next each [overrides.install."<key>"] and
// [overrides.install_env.<env>."<key>"] of a key that no tool of the
// selection <sel> ships (D17).
func (p *PlanResult) dropOverrides(sel *Selected, write func() error) error {
	raw, err := rawTOML(p.Next, p.Show(p.EditFile()))
	if err != nil {
		return err
	}
	o, _ := raw.Get("overrides").(*source.Obj)
	if o == nil || (!o.Has("install") && !o.Has("install_env")) {
		return nil
	}
	keys, err := selectionKeys(sel.Idx, sel.Res, sel.User, sel.Over)
	if err != nil {
		return err
	}
	ships, shipsEnv := map[string]bool{}, map[string]bool{}
	for _, t := range keys.Tools {
		for _, k := range t.Install {
			ships[k] = true
		}
		for env, ks := range t.InstallEnv {
			for _, k := range ks {
				shipsEnv[env+"\x00"+k] = true
			}
		}
	}
	var edits []yqedit.Edit
	if t, ok := o.Get("install").(*source.Obj); ok {
		for _, k := range t.Keys() {
			if !ships[k] {
				edits = append(edits, yqedit.DelEdit("overrides", "install", k))
				p.Notes = append(p.Notes, "remove [overrides.install."+q(k)+"] (no selected tool ships it)")
			}
		}
	}
	if t, ok := o.Get("install_env").(*source.Obj); ok {
		for _, env := range t.Keys() {
			b, ok := t.Get(env).(*source.Obj)
			if !ok {
				continue
			}
			for _, k := range b.Keys() {
				if !shipsEnv[env+"\x00"+k] {
					edits = append(edits, yqedit.DelEdit("overrides", "install_env", env, k))
					p.Notes = append(p.Notes, "remove [overrides.install_env."+env+"."+q(k)+"] (no selected tool ships it)")
				}
			}
			edits = append(edits, yqedit.PruneEdit("overrides", "install_env", env))
		}
	}
	if len(edits) == 0 {
		return nil
	}
	edits = append(edits, yqedit.PruneEdit("overrides", "install"), yqedit.PruneEdit("overrides", "install_env"), yqedit.PruneEdit("overrides"))
	if err := p.edit(edits); err != nil {
		return err
	}
	return write()
}
