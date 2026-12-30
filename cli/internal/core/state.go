package core

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/scripts"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// Selected is the selection of a values file of the side.
type Selected struct {
	Idx   *source.Index
	Tools []string
	User  *source.Obj // The [tools.<name>] tables of the values file.
	Over  *source.Obj // The [tools.<name>] tables of its overrides ([overrides.tools.*] of a repo).
	Raw   *source.Obj // The repo side: the values, values.Combine of the folder.
	Res   *selection.Resolved
	Items []values.Item // The [tools.*] and [packs.*] entries of the values file.
	// ConfigRepo is the key config_repo of macos.toml as the file has it; empty on
	// the repo side.
	ConfigRepo string
}

// SelectionOf reads the values <file> of the side <sd> and resolves its
// tools from the clone. On the Mac, <file> is the values file and the
// overrides file is next to <overridesOf>; on the repo side, <file> is the
// values folder, which holds the overrides, and a folder that is not there
// gives an empty selection.
func SelectionOf(sd Side, file, overridesOf string) (*Selected, error) {
	return selectionAs(sd, file, overridesOf, sd.Show(file), values.ReadRepo)
}

// selectionAs is SelectionOf with <shown>, the values as a message names them,
// and <read>, the reader of the values folder of the repo side.
func selectionAs(sd Side, file, overridesOf, shown string, read func(dir, shown, main string) (*values.Repo, error)) (*Selected, error) {
	side := source.Repo
	if sd.Mac {
		side = source.Macos
	}
	idx, err := source.Source{Root: sd.Clone, Side: side}.Open()
	if err != nil {
		return nil, err
	}
	s := &Selected{Idx: idx}
	var res *selection.Resolved
	if sd.Mac {
		v, err := values.ReadMacos(file, shown)
		if err != nil {
			return nil, err
		}
		s.User, s.Items, s.ConfigRepo = v.User, v.Sel, v.ConfigRepo
		if res, err = selection.ResolveMacos(idx, v); err != nil {
			return nil, err
		}
	} else {
		v := &values.Repo{Path: file, Raw: source.NewObj(), User: source.NewObj()}
		if Exists(file) {
			main, _ := idx.MainEnv()
			if v, err = read(file, shown, main); err != nil {
				return nil, err
			}
		}
		s.User, s.Items, s.Over, s.Raw = v.User, v.Sel, v.Over, v.Raw
		if res, err = selection.ResolveRepo(idx, v, values.SubmoduleMember(v.Raw, func() bool { return InSubmodule(sd.Root) })); err != nil {
			return nil, err
		}
		s.Tools, s.Res = res.Tools, res
		return s, nil
	}
	s.Tools, s.Res = res.Tools, res
	ov := values.OverridesPath(overridesOf)
	if s.Over, err = values.ReadOverrides(ov, sd.Show(ov)); err != nil {
		return nil, err
	}
	return s, nil
}

// MacSelection gives the selection of the Mac <sd> for a read command: it
// examines no rule of macos.toml, so another problem of the file does not stop
// the command.
func MacSelection(sd Side) (*Selected, error) {
	idx, err := source.Source{Root: sd.Clone, Side: source.Macos}.Open()
	if err != nil {
		return nil, err
	}
	v, err := values.ReadMacosSelection(sd.Values, sd.Show(sd.Values))
	if err != nil {
		return nil, err
	}
	res, err := selection.ResolveMacos(idx, v)
	if err != nil {
		return nil, err
	}
	s := &Selected{Idx: idx, Tools: res.Tools, Res: res, User: v.User, Items: v.Sel, ConfigRepo: v.ConfigRepo}
	ov := values.OverridesPath(sd.Values)
	if s.Over, err = values.ReadOverrides(ov, sd.Show(ov)); err != nil {
		return nil, err
	}
	return s, nil
}

// FormatStop gives the stop of D29 for the values file <f> of <sd>, when it is
// at an older format, or nil. A format that cannot be read is no stop.
func FormatStop(sd Side, f string) error {
	side := migrate.Repo
	if sd.Mac {
		side = migrate.Macos
	}
	if n, err := migrate.FormatOf("", f); err == nil {
		if msg := migrate.FormatStop(sd.Show(f), n, newestFormat(sd.Mac)); msg != "" {
			return problem(fail.Usage, msg, migrate.Hint(side))
		}
	}
	return nil
}

// State is what each selection command reads first: the values file and its
// selection.
type State struct {
	Side
	Cur   []byte      // The file that the command edits (Side.EditFile).
	Raw   *source.Obj // The values file; on the repo side, values.Combine of the folder.
	Sel   *Selected
	Res   *selection.Resolved
	Named map[string]bool // The [tools.<name>] tables of the values file.
	Packs *source.Packs   // The packs of the clone.
	own   *selection.Own  // The result of Own, after its first call.
	sub   *bool           // The result of submodule, after its first call.
	// ownFile is the file of the own packs of a state after config edits, or
	// empty for the file of the values folder.
	ownFile string
	// changes are the changes of the values files that StateOf made: an item
	// of Effect sees them.
	changes []Change
}

// Open reads the values of <sd> and its selection. The values must exist and
// have the new form.
func Open(sd Side) (*State, error) {
	if !sd.Present() {
		return nil, problem(fail.Usage, sd.Show(sd.Values)+" is not there", "run "+CmdName(sd.Mac, "migrate")+" first")
	}
	raw, err := ReadRaw(sd, sd.Values)
	if err != nil {
		return nil, err
	}
	cur, err := os.ReadFile(sd.EditFile())
	if err != nil {
		return nil, problem(fail.Usage, sd.Show(sd.EditFile())+" is not there", "run "+CmdName(sd.Mac, "migrate")+" first")
	}
	sel, err := SelectionOf(sd, sd.Values, sd.Values)
	if err != nil {
		return nil, err
	}
	return stateOf(sd, sel, cur, raw)
}

// ReadRaw reads the values <file> of <sd> (the values folder of a repo).
// A values file at an older format is the stop of D29.
func ReadRaw(sd Side, file string) (*source.Obj, error) {
	f := file
	if !sd.Mac {
		f = values.RepoFile(file)
	}
	if err := FormatStop(sd, f); err != nil {
		return nil, err
	}
	if !sd.Mac {
		// No catalog index is open here (D9, D13): main is "", so the usage
		// text has no example of env (D8).
		v, err := values.ReadRepo(file, sd.Show(file), "")
		if err != nil {
			return nil, err
		}
		return v.Raw, nil
	}
	raw, err := source.ReadTOML(file)
	if err != nil {
		return nil, problem(fail.Usage, "cannot read "+sd.Show(file), "")
	}
	return raw, nil
}

// stateOf gives the state of the edited text <cur> with the selection <sel>.
// <raw> can be nil on the repo side: the selection gives it.
func stateOf(sd Side, sel *Selected, cur []byte, raw *source.Obj) (*State, error) {
	if !sd.Mac {
		raw = sel.Raw
	}
	if sd.Mac {
		sd.configRepo = macos.ConfigRepoDir(sel.ConfigRepo, sd.Home(), sd.Pwd)
	}
	s := &State{Side: sd, Cur: cur, Raw: raw, Sel: sel, Res: sel.Res, Named: map[string]bool{}}
	for _, it := range sel.Items {
		if it.Kind == "tools" {
			s.Named[it.Name] = true
		}
	}
	var err error
	if s.Packs, err = sel.Idx.Source.ReadPacks(); err != nil {
		return nil, err
	}
	return s, nil
}

// ReadOwnPacks reads the own packs of the repository of <sd>. The catalog is
// <idx>, with its packs <packs>. The Mac has no own packs.
func ReadOwnPacks(sd Side, idx *source.Index, packs *source.Packs) *selection.Own {
	if sd.Mac {
		return &selection.Own{Packs: &source.Packs{Catalog: packs}}
	}
	file := values.PacksFile(sd.Values)
	return selection.ReadOwn(idx, packs, file, sd.Show(file))
}

// Own gives the own packs of the repository. It reads the file at its first
// call only, so a command that does not call it never reads the file.
func (s *State) Own() *selection.Own {
	if s.own == nil && s.ownFile != "" {
		s.own = selection.ReadOwn(s.Sel.Idx, s.Packs, s.ownFile, s.Show(values.PacksFile(s.Values)))
	}
	if s.own == nil {
		s.own = ReadOwnPacks(s.Side, s.Sel.Idx, s.Packs)
	}
	return s.own
}

// submodule tells if the repository leaves out its root_only tools
// (values.SubmoduleMember). It runs git one time.
func (s *State) submodule() bool {
	if s.sub == nil {
		sub := !s.Mac && values.SubmoduleMember(s.Raw, func() bool { return InSubmodule(s.Root) })
		s.sub = &sub
	}
	return *s.sub
}

// Manifest gives the manifest of <tool>, or nil.
func (s *State) Manifest(tool string) *source.Manifest { return s.Sel.Idx.Manifests[tool] }

// Selected tells if <tool> is in the selection.
func (s *State) Selected(tool string) bool {
	for _, t := range s.Res.Tools {
		if t == tool {
			return true
		}
	}
	return false
}

// PackOf gives the pack that selects <tool>, or empty.
func (s *State) PackOf(tool string) string {
	for _, e := range s.Res.Sel {
		if e.Tool != tool || strings.HasPrefix(e.Src, "tools.") {
			continue
		}
		if e.Src == "default" {
			return selection.BasePack
		}
		return strings.TrimPrefix(e.Src, "packs.")
	}
	return ""
}

// Required tells if <tool> has required = true in a pack.
func (s *State) Required(tool string) bool {
	for k, v := range s.Packs.Required {
		if v && strings.HasSuffix(k, "/"+tool) {
			return true
		}
	}
	return false
}

// Closure gives <start> and each tool that they depend on, transitively.
func (s *State) Closure(start []string) map[string]bool {
	out := map[string]bool{}
	queue := append([]string(nil), start...)
	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		if out[t] {
			continue
		}
		out[t] = true
		if m := s.Manifest(t); m != nil {
			queue = append(queue, m.Depends...)
		}
	}
	return out
}

// Runner gives the script runner of the side: the scripts run in the
// repository, or in $HOME on the Mac.
func (s *State) Runner() scripts.Runner {
	src := s.Sel.Idx.Source
	run, _ := s.Sel.Idx.RunnerExec()
	return scripts.Runner{ToolsDir: src.ToolsDir(), Shown: src.ToolsShown(), Root: s.Home(), Exec: run}
}

// Input gives the JSON input of a script of <tool>: the [tools.<from>]
// table of the values file as its values.
func (s *State) Input(tool, from string) []byte {
	return s.input(tool, from).JSON()
}

// input is the input of Input, before its JSON form.
func (s *State) input(tool, from string) scripts.Input {
	vals := source.NewObj()
	if v, ok := s.Sel.User.Get(from).(*source.Obj); ok {
		vals = v
	}
	in := scripts.Input{Tool: tool, Values: vals}
	if s.Mac {
		in.Home = os.Getenv("HOME")
	} else {
		in.Repo = s.repoInput()
	}
	return in
}

// repoInput gives the repo object of a script input: the root, the
// repo_name, and the [members.<name>] tables of repo.toml.
func (s *State) repoInput() *scripts.Repo {
	r := &scripts.Repo{Root: s.Root, Name: filepath.Base(s.Root), Members: []scripts.Member{}}
	if n, ok := s.Raw.Get("repo_name").(string); ok && n != "" {
		r.Name = n
	}
	if m, ok := s.Raw.Get("members").(*source.Obj); ok {
		for _, name := range m.Keys() {
			e, _ := m.Get(name).(*source.Obj)
			mem := scripts.Member{Name: name, Folder: name}
			if e != nil {
				if f, ok := e.Get("folder").(string); ok {
					mem.Folder = f
				}
				mem.Type, _ = e.Get("type").(string)
			}
			r.Members = append(r.Members, mem)
		}
	}
	return r
}

// Known gives code 3, with a problem for each name of <names> that is not a
// tool of the side.
func (s *State) Known(names []string) error {
	var errs []error
	for _, n := range names {
		if !source.NameOK(n) || s.Manifest(n) == nil {
			errs = append(errs, problem(fail.Missing, source.ShowName(n)+" is not a bootstrap tool", ""))
		}
	}
	return join(errs)
}

// Refuse gives code 2, with a problem for each name of <names> that a
// command cannot select by its name: a tool with selectable = false, and a
// tool whose hosts leave out this host. It examines only the names, not
// their dependencies.
func Refuse(idx *source.Index, names []string) error {
	var errs []error
	host := source.HostName()
	for _, n := range names {
		m := idx.Manifests[n]
		if m == nil {
			continue
		}
		if !m.Selectable {
			errs = append(errs, problem(fail.Usage, idx.NotSelectable(n), ""))
		}
		if !m.RunsOn(host) {
			errs = append(errs, problem(fail.Usage, m.HostMessage(host), ""))
		}
	}
	return join(errs)
}

// Proposable tells if detect can propose <m>: it is selectable and runs on
// this host.
func Proposable(m *source.Manifest) bool {
	return m != nil && m.Selectable && m.RunsOn(source.HostName())
}
