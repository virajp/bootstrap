package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/projects"
	"github.com/virajp/bootstrap/cli/internal/schema"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tomledit"
	"github.com/virajp/bootstrap/cli/internal/values"
	"github.com/virajp/bootstrap/cli/internal/yqedit"
)

// The rules of a config edit: what bootstrap config set and unset permit and
// write. The command line uses them for one edit (SetConfig, UnsetConfig), and
// Plan for the edits of List.Config. Contract: docs/design/cli.md ("config").

// ConfigFile is a values file that a config edit changes.
type ConfigFile int

// The files of a config edit.
const (
	RepoValues    ConfigFile = iota + 1 // repo.toml.
	ReleaseLevels                       // releases.toml.
	OwnPacks                            // packs.toml.
	ToolValues                          // tools.toml; on the Mac, macos.toml.
)

// word gives the first segment of a key of the file, as config writes it.
func (f ConfigFile) word() string {
	switch f {
	case RepoValues:
		return "repo"
	case ReleaseLevels:
		return "releases"
	case OwnPacks:
		return "packs"
	}
	return "tools"
}

// pathOf gives the path of the file on the side <sd>.
func (f ConfigFile) pathOf(sd Side) string {
	switch f {
	case RepoValues:
		return values.RepoFile(sd.Values)
	case ReleaseLevels:
		return values.ReleasesFile(sd.Values)
	case OwnPacks:
		return values.PacksFile(sd.Values)
	}
	return sd.EditFile()
}

// ConfigEdit is one edit of the values of the change list. Path is the path in
// the file, for example ["projects","web","folder"], ["pack","acme"] or
// ["tools","go","env"]. Value is a decoded value: string, bool, int64,
// float64, []any or map[string]any. On the Mac, only ToolValues is permitted.
type ConfigEdit struct {
	File  ConfigFile
	Path  []string
	Value any
	Unset bool
}

// Key gives the key of the edit as config writes it, for example
// repo.projects.web.folder. A segment with a dot is in quotes.
func (e ConfigEdit) Key() string {
	segs := e.Path
	if (e.File == ToolValues || e.File == OwnPacks) && len(segs) > 0 {
		segs = segs[1:] // The key names the table by the word of the file.
	}
	out := e.File.word()
	for _, s := range segs {
		if strings.Contains(s, ".") {
			s = `"` + s + `"`
		}
		out += "." + s
	}
	return out
}

// ConfigKey is a key of config: its file, its path in the file, and its text
// for a message.
type ConfigKey struct {
	File ConfigFile
	Path []string
	Text string
}

// ConfigNoKey is why a key that names only a file is not valid.
const ConfigNoKey = "it names a file and no key"

// BadConfigKey is the problem of the key <text>, which is not a key of the
// values because of <why>.
func BadConfigKey(text, why string) error {
	return problem(fail.Usage, text+" is not a key of the values: "+why, "a key starts with repo., tools., releases. or packs., for example repo.repo_name")
}

// Schema gives the key of the schema, or nil: a key of tools.toml and of
// packs.toml has none.
func (k ConfigKey) Schema() *schema.Key {
	switch k.File {
	case RepoValues:
		return schema.Find(schema.Repo, k.Path)
	case ReleaseLevels:
		return schema.Find(schema.Releases, k.Path)
	}
	return nil
}

// Check examines the key without the catalog. A key that is not valid is
// code 2.
func (k ConfigKey) Check() error {
	switch k.File {
	case ToolValues:
		if len(k.Path) < 2 || k.Path[0] != "tools" {
			return BadConfigKey(k.Text, ConfigNoKey)
		}
	case OwnPacks:
		if len(k.Path) == 0 || len(k.Path) > 2 || k.Path[0] != "pack" {
			return BadConfigKey(k.Text, "a key of the own packs is packs or packs.<name>")
		}
	default:
		if len(k.Path) == 0 {
			return BadConfigKey(k.Text, ConfigNoKey)
		}
		if k.Schema() == nil {
			return BadConfigKey(k.Text, "the schema of "+k.File.word()+".toml has no such key")
		}
	}
	return nil
}

// checkTool examines a key of tools.toml against the catalog <idx> (D86):
// env, files.* and projects are always keys of a tool; any other key is a
// question or a default of the tool.
func (k ConfigKey) checkTool(idx *source.Index) error {
	if len(k.Path) < 3 {
		return problem(fail.Usage, k.Text+" names the table of a tool, not a key", "select or remove a tool with bootstrap add tool or bootstrap remove tool")
	}
	tool, key := k.Path[1], k.Path[2]
	if idx.Manifests[tool] == nil {
		return problem(fail.Usage, k.Text+" is not a key of the values: "+tool+" is not a bootstrap tool", "")
	}
	if !schema.ToolKey(idx, tool, key) {
		return problem(fail.Usage, k.Text+" is not a key of the values: "+key+" is not a key of the tool "+tool, "its keys are env, files, projects, and its questions and defaults")
	}
	return nil
}

// valueKind is how config set reads the text of a value.
type valueKind int

const (
	kindText    valueKind = iota // The text as it is.
	kindAny                      // JSON when it is JSON, else the text.
	kindInteger                  // An integer.
	kindBool                     // true or false.
	kindNumber                   // A number.
	kindJSON                     // A JSON value.
)

// kind gives the kind of the value of the key, by the schema (repo.toml,
// releases.toml) or by the catalog <idx> (tools.toml).
func (k ConfigKey) kind(idx *source.Index) valueKind {
	if s := k.Schema(); s != nil {
		switch s.Type {
		case schema.String:
			return kindText
		case schema.Integer:
			return kindInteger
		}
		return kindJSON
	}
	tool, key := k.Path[1], k.Path[2]
	if len(k.Path) > 3 {
		return kindAny
	}
	if key == "env" || key == "files" || key == "projects" {
		return kindJSON
	}
	var def any
	if m := idx.Manifests[tool]; m != nil && m.Raw != nil {
		if d, ok := m.Raw.Get("defaults").(*source.Obj); ok {
			def = d.Get(key)
		}
	}
	switch def.(type) {
	case nil, string:
		return kindText
	case bool:
		return kindBool
	case int64:
		return kindInteger
	case float64:
		return kindNumber
	}
	return kindJSON
}

// literal gives the text <v> of a value of the kind <kind> as a JSON literal.
func (k ConfigKey) literal(kind valueKind, v string) (string, error) {
	needs := func(what string) error {
		return problem(fail.Usage, fmt.Sprintf("%s needs %s, not %s", k.Text, what, v), "")
	}
	switch kind {
	case kindInteger:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return "", needs("an integer")
		}
		return strconv.FormatInt(n, 10), nil
	case kindBool:
		b, err := strconv.ParseBool(v)
		if err != nil {
			return "", needs("true or false")
		}
		return strconv.FormatBool(b), nil
	case kindNumber:
		if _, err := strconv.ParseFloat(v, 64); err != nil {
			return "", needs("a number")
		}
		return v, nil
	case kindJSON:
		if !json.Valid([]byte(v)) {
			return "", needs("a JSON value, for example '[\"trunk\",\"next\"]'")
		}
		return v, nil
	case kindAny:
		if json.Valid([]byte(v)) {
			return v, nil
		}
	}
	return strings.TrimSpace(source.JSON(v)), nil
}

// configValue is the value of a set: the text of the command line, or the
// decoded value of a ConfigEdit.
type configValue struct {
	cli  bool
	text string
	val  any
}

// shown gives the value for a message.
func (v configValue) shown() string {
	if v.cli {
		return v.text
	}
	if s, ok := v.val.(string); ok {
		return s
	}
	b, _ := json.Marshal(v.val)
	return string(b)
}

// of gives the value for the key <k>, and its JSON literal for a value of the
// command line. <decoded> is false for a number that is not JSON, for example
// .5. A decoded value that has the kind of the key stays as it is; another
// one is read as its text on the command line.
func (v configValue) of(k ConfigKey, idx *source.Index) (val any, lit string, decoded bool, err error) {
	kind := k.kind(idx)
	if !v.cli {
		keep := false
		switch v.val.(type) {
		case string:
			keep = kind == kindText || kind == kindAny
		case bool:
			keep = kind != kindInteger && kind != kindNumber
		case int64:
			keep = kind != kindBool
		case float64:
			keep = kind != kindBool && kind != kindInteger
		default:
			keep = kind == kindText || kind == kindAny || kind == kindJSON
		}
		if keep {
			return v.val, "", true, nil
		}
	}
	if lit, err = k.literal(kind, v.shown()); err != nil {
		return nil, "", false, err
	}
	if val, decoded = tomledit.Decode(lit); !decoded {
		val = json.Number(lit)
	}
	return val, lit, decoded, nil
}

// TOMLHolds gives code 2, with a problem that names the key <text>, for a
// value <v> at <path> that TOML cannot hold.
func TOMLHolds(text string, path []string, v any) error {
	if _, ok := tomledit.Set(nil, path, v); !ok {
		return problem(fail.Usage, text+" has a value that TOML cannot hold, for example null", "")
	}
	return nil
}

// The release levels, lowest first (D10).
var levels = []string{"NONE", "PATCH", "MINOR", "MAJOR"}

// LevelRank gives the place of the release level <l>, or -1.
func LevelRank(l string) int { return slices.Index(levels, l) }

// configRules applies config edits to the texts of the values files, one by
// one (set, unset), and then examines their end state (check). It writes no
// file of the user.
type configRules struct {
	sd Side
	// read gives the text of a file after the edits before, and tells if the
	// file is there.
	read func(ConfigFile) ([]byte, bool, error)
	// write takes the new text of a file, or its removal, with the line of the
	// change.
	write func(f ConfigFile, next []byte, remove bool, note string)
	// catalog opens the catalog. The rules call it only when they need it.
	catalog func() (*source.Index, error)
	// selected gives the selected tools, for the edit of a tool.
	selected func(*source.Index) ([]string, error)

	touched map[ConfigFile]bool // The files that an edit names.
	// setPacks holds the own packs that a set names. gonePacks and
	// goneProjects hold the names that an unset removed.
	setPacks, gonePacks, goneProjects []string
}

func (c *configRules) shown(f ConfigFile) string { return c.sd.Show(f.pathOf(c.sd)) }

func (c *configRules) touch(f ConfigFile) {
	if c.touched == nil {
		c.touched = map[ConfigFile]bool{}
	}
	c.touched[f] = true
}

// decodeTOML gives the keys of the TOML text <text>, as source.ReadTOML gives
// them.
func decodeTOML(text []byte) (*source.Obj, error) {
	var m map[string]any
	if _, err := toml.Decode(string(text), &m); err != nil {
		return nil, err
	}
	if m == nil {
		return source.NewObj(), nil
	}
	return source.FromMap(m).(*source.Obj), nil
}

// tempFile writes <text> to the file <name> of a temporary folder for <use>.
func tempFile(name string, text []byte, use func(file string) error) error {
	dir, err := os.MkdirTemp("", "bootstrap-config.")
	if err != nil {
		return problem(fail.Other, "cannot create a temp folder", "")
	}
	defer func() { _ = os.RemoveAll(dir) }()
	file := filepath.Join(dir, name)
	if err := os.WriteFile(file, text, 0o600); err != nil {
		return problem(fail.Other, "cannot write a temp file", "")
	}
	return use(file)
}

// raw gives the keys of the file <f>; a missing file is an empty table. A
// file that does not parse is code 1, and a packs.toml code 2.
func (c *configRules) raw(f ConfigFile) (*source.Obj, error) {
	text, ok, err := c.read(f)
	if err == nil && !ok {
		return source.NewObj(), nil
	}
	if err == nil && f == OwnPacks {
		var raw *source.Obj
		err := tempFile(values.PacksName, text, func(file string) error {
			var err error
			raw, err = source.ReadOwnFile(file, c.shown(f))
			return err
		})
		return raw, err
	}
	var raw *source.Obj
	if err == nil {
		raw, err = decodeTOML(text)
	}
	if err != nil {
		code := fail.Other
		if f == OwnPacks {
			code = fail.Usage
		}
		return nil, problem(code, "cannot read "+c.shown(f)+": "+source.ShowText(err.Error()), "")
	}
	return raw, nil
}

// cur gives the text of the file <f> to edit. A missing releases.toml (D24)
// and packs.toml start with their first line.
func (c *configRules) cur(f ConfigFile) ([]byte, error) {
	text, ok, err := c.read(f)
	switch {
	case err == nil && ok:
		return text, nil
	case err == nil && f == ReleaseLevels:
		return []byte("format = " + strconv.Itoa(values.Format) + "\n"), nil
	case err == nil && f == OwnPacks:
		return []byte(PacksHeader + "\n"), nil
	}
	return nil, problem(fail.Other, "cannot read "+c.shown(f), "")
}

// lookup gives the value at <path> of <raw>.
func lookup(raw *source.Obj, path []string) (any, bool) {
	var cur any = raw
	for _, s := range path {
		o, ok := cur.(*source.Obj)
		if !ok {
			return nil, false
		}
		if cur, ok = o.Lookup(s); !ok {
			return nil, false
		}
	}
	return cur, true
}

// setText sets the key at <path> of the text <cur> to <val>. The line editor
// keeps each other line of the file; yq is for a form that it does not edit,
// and for a number that is not <decoded>.
func setText(cur []byte, path []string, val any, decoded bool) ([]byte, error) {
	if decoded {
		if next, ok := tomledit.Set(cur, path, val); ok {
			return next, nil
		}
	}
	return yqedit.EditTOML(cur, yqedit.EditSet, path, yqedit.YQPath(path...)+" = "+yqedit.YQ(val))
}

// unsetText removes the key at <path> of the text <cur>. With <prune>, each
// table that is then empty goes too.
func unsetText(cur []byte, path []string, prune bool) ([]byte, error) {
	if next, ok := tomledit.Delete(cur, path, prune); ok {
		return next, nil
	}
	kind, exprs := yqedit.EditDelete, []string{"del(" + yqedit.YQPath(path...) + ")"}
	if prune {
		kind = yqedit.EditPrune
		for n := len(path) - 1; n > 0; n-- {
			exprs = append(exprs, "del("+yqedit.YQPath(path[:n]...)+" | select(length == 0))")
		}
	}
	return yqedit.EditTOML(cur, kind, path, exprs...)
}

// configSet is the result of a set: the JSON literal of a value of the
// command line, or the level <stays> of the file, which is higher, with its
// line <note>.
type configSet struct {
	lit   string
	stays any
	note  string
}

// set applies the set of the key <k> to <v>, after the rules of the command
// config set for one key.
func (c *configRules) set(k ConfigKey, v configValue) (configSet, error) {
	var res configSet
	c.touch(k.File)
	if err := k.Check(); err != nil {
		return res, err
	}
	if k.File == OwnPacks {
		res.lit = v.text
		return res, c.setPack(k, v)
	}
	var idx *source.Index
	if k.File == ToolValues {
		var err error
		if idx, err = c.catalog(); err != nil {
			return res, err
		}
		if err := k.checkTool(idx); err != nil {
			return res, err
		}
		tools, err := c.selected(idx)
		if err != nil {
			return res, err
		}
		if tool := k.Path[1]; !slices.Contains(tools, tool) {
			return res, problem(fail.Usage, tool+" is not selected, so "+k.Text+" cannot be set", "run "+CmdName(c.sd.Mac, "add tool")+" "+tool)
		}
	}
	val, lit, decoded, err := v.of(k, idx)
	if err != nil {
		return res, err
	}
	res.lit = lit
	cur, err := c.cur(k.File)
	if err != nil {
		return res, err
	}
	if k.File == ReleaseLevels {
		raw, err := c.raw(k.File)
		if err != nil {
			return res, err
		}
		if old, ok := lookup(raw, k.Path); ok {
			o, n := LevelRank(fmt.Sprint(old)), LevelRank(v.shown())
			if o >= 0 && n >= 0 && o > n {
				res.stays = old
				res.note = fmt.Sprintf("%s stays %s: it is higher than %s", k.Text, old, v.shown())
				return res, nil
			}
		}
	}
	if decoded {
		if err := TOMLHolds(k.Text, k.Path, val); err != nil {
			return res, err
		}
	}
	next, err := setText(cur, k.Path, val, decoded)
	if err != nil {
		return res, err
	}
	c.write(k.File, next, false, "set "+k.Text)
	return res, nil
}

// unset removes the key <k>, after the rules of the command config unset for
// one key. A required key stays; a whole table can go. It tells if the key was
// there.
func (c *configRules) unset(k ConfigKey) (bool, error) {
	c.touch(k.File)
	if err := k.Check(); err != nil {
		return false, err
	}
	if k.File == OwnPacks {
		return c.unsetPack(k)
	}
	if k.File == ToolValues {
		idx, err := c.catalog()
		if err != nil {
			return false, err
		}
		if err := k.checkTool(idx); err != nil {
			return false, err
		}
	}
	if s := k.Schema(); s != nil && s.Required {
		return false, problem(fail.Usage, k.Text+" is a required key of "+k.File.word()+".toml, so config unset cannot remove it", "set another value with bootstrap config set "+k.Text+" <value>")
	}
	raw, err := c.raw(k.File)
	if err != nil {
		return false, err
	}
	if _, ok := lookup(raw, k.Path); !ok {
		return false, nil
	}
	if k.File == RepoValues && k.Path[0] == "projects" && len(k.Path) < 3 {
		for _, p := range projects.Listed(raw) {
			if len(k.Path) == 1 || p.Name == k.Path[1] {
				c.goneProjects = append(c.goneProjects, p.Name)
			}
		}
	}
	cur, err := c.cur(k.File)
	if err != nil {
		return false, err
	}
	// A table that the unset leaves empty goes too. In tools.toml, an empty
	// [tools.<name>] table selects the tool, so it stays.
	next, err := unsetText(cur, k.Path, k.File != ToolValues)
	if err != nil {
		return false, err
	}
	c.write(k.File, next, false, "unset "+k.Text)
	return true, nil
}

// onePack stops an edit of all own packs: set and unset take one pack.
func (k ConfigKey) onePack() error {
	if len(k.Path) < 2 {
		return problem(fail.Usage, k.Text+" names each own pack", "set or unset one pack with packs.<name>")
	}
	return nil
}

// setPack writes the table <v> as the whole own pack of the key <k>. The name
// of a catalog pack or of a tool is code 2; check examines the pack itself. A
// sync reads the file only to find a pack that a project records, so the
// change needs no sync.
func (c *configRules) setPack(k ConfigKey, v configValue) error {
	if err := k.onePack(); err != nil {
		return err
	}
	name := k.Path[1]
	if !source.PackNameOK(name) {
		return problem(fail.Usage, source.ShowName(name)+" is not a name of a pack", "use one word with no control character, no / and no . at its start")
	}
	val := v.val
	if v.cli {
		val, _ = tomledit.Decode(v.text)
	}
	obj, ok := val.(map[string]any)
	if !ok {
		return problem(fail.Usage, k.Text+" needs a JSON object, not "+source.ShowText(v.shown()), "")
	}
	if err := TOMLHolds(k.Text, k.Path, obj); err != nil {
		return err
	}
	idx, err := c.catalog()
	if err != nil {
		return err
	}
	packs, err := idx.Source.ReadPacks()
	if err != nil {
		return err
	}
	if packs.HasPack(name) {
		return problem(fail.Usage, name+" is a pack of the catalog, so "+k.Text+" cannot be set", "use another name")
	}
	if idx.Has(name) {
		return problem(fail.Usage, name+" is a bootstrap tool, so "+k.Text+" cannot be set", "use another name")
	}
	if _, err := c.raw(OwnPacks); err != nil {
		return err
	}
	cur, err := c.cur(OwnPacks)
	if err != nil {
		return err
	}
	next, err := setText(cur, k.Path, obj, true)
	if err != nil {
		return err
	}
	c.setPacks = append(c.setPacks, name)
	c.write(OwnPacks, next, false, "set "+k.Text)
	return nil
}

// unsetPack removes the own pack of the key <k>, also one that is not valid.
// It tells if the pack was there. A file with no key goes.
func (c *configRules) unsetPack(k ConfigKey) (bool, error) {
	if err := k.onePack(); err != nil {
		return false, err
	}
	raw, err := c.raw(OwnPacks)
	if err != nil {
		return false, err
	}
	if _, ok := lookup(raw, k.Path); !ok {
		return false, nil
	}
	c.gonePacks = append(c.gonePacks, k.Path[1])
	if raw.Len() == 1 && raw.Get("pack").(*source.Obj).Len() == 1 {
		c.write(OwnPacks, nil, true, "unset "+k.Text)
		return true, nil
	}
	cur, err := c.cur(OwnPacks)
	if err != nil {
		return false, err
	}
	next, err := unsetText(cur, k.Path, true)
	if err != nil {
		return false, err
	}
	c.write(OwnPacks, next, false, "unset "+k.Text)
	return true, nil
}

// check examines the end state of each file that an edit names, and in
// packs.toml only the packs that an edit names, with the in-use rules. A
// problem is code 2.
func (c *configRules) check() error {
	if err := c.projectsInUse(); err != nil {
		return err
	}
	if c.touched[RepoValues] {
		if err := c.checkRepo(); err != nil {
			return err
		}
	}
	if c.touched[ReleaseLevels] {
		raw, err := c.newRaw(ReleaseLevels)
		if err == nil {
			err = schema.CheckReleases(raw, c.shown(ReleaseLevels))
		}
		if err != nil {
			return err
		}
	}
	if c.touched[OwnPacks] {
		if err := c.checkPacks(); err != nil {
			return err
		}
	}
	if c.touched[ToolValues] {
		return c.checkTools()
	}
	return nil
}

// newRaw gives the keys of the new text of the file <f>. A text that does not
// parse is code 2.
func (c *configRules) newRaw(f ConfigFile) (*source.Obj, error) {
	text, err := c.cur(f)
	if err != nil {
		return nil, err
	}
	raw, err := decodeTOML(text)
	if err != nil {
		return nil, problem(fail.Usage, "cannot read the new "+c.shown(f)+": "+err.Error(), "")
	}
	return raw, nil
}

// checkRepo examines the new repo.toml: the projects of the tools still name
// projects of repo.toml. checkTools examines them when an edit names
// tools.toml too.
func (c *configRules) checkRepo() error {
	raw, err := c.newRaw(RepoValues)
	if err != nil {
		return err
	}
	if err := schema.CheckRepo(raw, c.shown(RepoValues)); err != nil || c.touched[ToolValues] {
		return err
	}
	tools, err := c.raw(ToolValues)
	if err != nil {
		return err
	}
	return schema.CheckProjects(nil, raw, tools, c.shown(ToolValues))
}

// checkTools examines the new tools.toml with the catalog. On the Mac, it
// examines macos.toml with the rules of its sync, which accepts an unknown
// key of a tool.
func (c *configRules) checkTools() error {
	shown := c.shown(ToolValues)
	if c.sd.Mac {
		text, err := c.cur(ToolValues)
		if err != nil {
			return err
		}
		return tempFile(filepath.Base(c.sd.Values), text, func(file string) error {
			_, err := values.ReadMacos(file, shown)
			return err
		})
	}
	raw, err := c.newRaw(ToolValues)
	if err != nil {
		return err
	}
	if err := schema.CheckToolsShape(raw, shown); err != nil {
		return err
	}
	idx, err := c.catalog()
	if err != nil {
		return err
	}
	if err := schema.CheckTools(idx, raw, shown); err != nil {
		return err
	}
	repoRaw, err := c.raw(RepoValues)
	if err != nil {
		return err
	}
	return schema.CheckProjects(idx, repoRaw, raw, shown)
}

// projectsInUse gives a problem for each project that an unset removed and
// that a tool lists: it names those tools (D12).
func (c *configRules) projectsInUse() error {
	if len(c.goneProjects) == 0 {
		return nil
	}
	tools, err := c.raw(ToolValues)
	if err != nil {
		return err
	}
	raw, err := c.raw(RepoValues)
	if err != nil {
		return err
	}
	var errs []error
	for _, n := range c.goneProjects {
		if _, ok := lookup(raw, []string{"projects", n}); ok {
			continue // A set after the unset gives it again.
		}
		var users []string
		if t, ok := tools.Get("tools").(*source.Obj); ok {
			for _, tool := range t.Keys() {
				if slices.Contains(projects.Links(tools, tool), n) {
					users = append(users, tool)
				}
			}
		}
		if len(users) > 0 {
			errs = append(errs, problem(fail.Usage, "the project "+n+" is in the projects of the tools "+strings.Join(users, ", ")+", so config unset cannot remove [projects."+n+"]",
				"remove "+n+" from tools.<tool>.projects of each of them first"))
		}
	}
	return join(errs)
}

// checkPacks examines the own packs that the edits name: a pack that a set
// names is valid, and no own pack names a pack that an unset removed, and no
// project records it.
func (c *configRules) checkPacks() error {
	raw, err := c.raw(OwnPacks)
	if err != nil {
		return err
	}
	packs, _ := raw.Get("pack").(*source.Obj)
	if packs == nil {
		packs = source.NewObj()
	}
	for _, name := range c.gonePacks {
		if packs.Has(name) {
			continue // A set after the unset gives it again.
		}
		var users []string
		for _, n := range packs.Keys() {
			if t, ok := packs.Get(n).(*source.Obj); ok && t.Has("pack:"+name) {
				users = append(users, source.ShowName(n))
			}
		}
		if len(users) > 0 {
			return problem(fail.Usage, "the own pack "+source.ShowName(name)+" is in the own packs "+strings.Join(users, ", ")+", so config unset cannot remove it", "remove "+source.ShowName("pack:"+name)+" from each of them first")
		}
		if err := c.packInUse(name); err != nil {
			return err
		}
	}
	names := slices.DeleteFunc(slices.Clone(c.setPacks), func(n string) bool { return !packs.Has(n) })
	if len(names) == 0 {
		return nil
	}
	idx, err := c.catalog()
	if err != nil {
		return err
	}
	catalog, err := idx.Source.ReadPacks()
	if err != nil {
		return err
	}
	text, err := c.cur(OwnPacks)
	if err != nil {
		return err
	}
	return tempFile(values.PacksName, text, func(file string) error {
		own := selection.ReadOwn(idx, catalog, file, c.shown(OwnPacks))
		for _, n := range names {
			if _, err := own.Find(n); err != nil {
				return err
			}
		}
		return nil
	})
}

// packInUse stops the unset of the own pack <name> while a project records
// it: the problem names those projects (D6). With a catalog pack of that name,
// the name stays a pack, so the unset goes on. It opens the catalog only when
// a project records the name.
func (c *configRules) packInUse(name string) error {
	raw, err := c.raw(RepoValues)
	if err != nil {
		return err
	}
	users := selection.RecordedBy(raw, name)
	if len(users) == 0 {
		return nil
	}
	idx, err := c.catalog()
	if err != nil {
		return err
	}
	catalog, err := idx.Source.ReadPacks()
	if err != nil {
		return err
	}
	if catalog.HasPack(name) {
		return nil
	}
	return problem(fail.Usage, "the own pack "+source.ShowName(name)+" is in the packs of the projects "+strings.Join(users, ", ")+", so config unset cannot remove it", "remove "+source.ShowName(name)+" from projects.<project>.packs of each of them first")
}

// ConfigResult is the result of SetConfig.
type ConfigResult struct {
	// Literal is the value of the set as JSON.
	Literal string
	// Stays is the higher release level that the file keeps, with its line
	// Note, or nil: the set then writes nothing.
	Stays any
	Note  string
}

// commandRules gives the rules for one edit of the values files of <sd>, and
// the function that writes it. <open> opens the catalog.
func commandRules(sd Side, open func() (*source.Index, error)) (*configRules, func() error) {
	var change *Change
	var file ConfigFile
	c := &configRules{sd: sd, catalog: open}
	c.read = func(f ConfigFile) ([]byte, bool, error) {
		if change != nil && f == file {
			return change.Content, !change.Remove, nil
		}
		return readFile(f.pathOf(sd))
	}
	c.write = func(f ConfigFile, next []byte, remove bool, _ string) {
		file, change = f, &Change{Path: f.pathOf(sd), Content: next, Remove: remove}
	}
	c.selected = func(idx *source.Index) ([]string, error) {
		at := sd
		at.Clone = idx.Source.Root
		sel, err := SelectionOf(at, sd.Values, sd.Values)
		if err != nil {
			return nil, err
		}
		return sel.Tools, nil
	}
	return c, func() error {
		if err := c.check(); err != nil {
			return err
		}
		_, err := WriteChanges([]Change{*change})
		return err
	}
}

// readFile gives the text of the file <path>, and tells if it is there.
func readFile(path string) ([]byte, bool, error) {
	b, err := os.ReadFile(path)
	if err != nil && !Exists(path) {
		return nil, false, nil
	}
	return b, err == nil, err
}

// SetConfig is bootstrap config set: it writes the text <v> at the key <k> of
// the values of <sd> (D9, D10, D24-D27). A value that breaks a rule is code 2,
// and nothing is written. <open> opens the catalog; SetConfig calls it only
// for a key of a tool and for an own pack.
func SetConfig(sd Side, k ConfigKey, v string, open func() (*source.Index, error)) (ConfigResult, error) {
	c, write := commandRules(sd, open)
	res, err := c.set(k, configValue{cli: true, text: v})
	out := ConfigResult{Literal: res.lit, Stays: res.stays, Note: res.note}
	if err != nil || res.stays != nil {
		return out, err
	}
	return out, write()
}

// UnsetConfig is bootstrap config unset: it removes the key <k> of the values
// of <sd> (D27), and tells if the key was there. <open> opens the catalog;
// UnsetConfig calls it only when a rule needs it.
func UnsetConfig(sd Side, k ConfigKey, open func() (*source.Index, error)) (bool, error) {
	c, write := commandRules(sd, open)
	found, err := c.unset(k)
	if err != nil || !found {
		return false, err
	}
	return true, write()
}

// configRules gives the rules of the edits of List.Config with the catalog
// <idx>: they read and change the texts of the plan.
func (p *PlanResult) configRules(idx *source.Index) *configRules {
	return &configRules{
		sd: p.Side,
		read: func(f ConfigFile) ([]byte, bool, error) {
			if f == ToolValues {
				return p.Next, true, nil
			}
			path := f.pathOf(p.Side)
			if slices.ContainsFunc(p.Changes, func(ch Change) bool { return ch.Path == path }) {
				b, ok := p.content(path)
				return b, ok, nil
			}
			return p.under(path)
		},
		write: func(f ConfigFile, next []byte, remove bool, note string) {
			if f == ToolValues {
				p.Next = next
				p.Notes = append(p.Notes, note)
				return
			}
			p.configChange(f.pathOf(p.Side), next, remove, note)
		},
		catalog: func() (*source.Index, error) { return idx, nil },
	}
}

// configChange puts the new text <next> of the file <path>, or its removal,
// into the one change of the file, with the line <note>. A file that is as
// before the change (under) has no change: its lines go to the notes of the
// plan.
func (p *PlanResult) configChange(path string, next []byte, remove bool, note string) {
	old, there, _ := p.under(path)
	i := slices.IndexFunc(p.Changes, func(ch Change) bool { return ch.Path == path })
	if remove && !there || !remove && there && bytes.Equal(next, old) {
		if i >= 0 {
			p.Notes = append(p.Notes, p.Changes[i].Note)
			p.Changes = slices.Delete(p.Changes, i, i+1)
		}
		p.Notes = append(p.Notes, note)
		return
	}
	p.joinChange(Change{Path: path, Content: next, Remove: remove, Note: note})
}

// joinChange adds the change <ch>, or joins it with the change of its file.
func (p *PlanResult) joinChange(ch Change) {
	for i := range p.Changes {
		if have := &p.Changes[i]; have.Path == ch.Path {
			have.Content, have.Remove, have.Note = ch.Content, ch.Remove, have.Note+"; "+ch.Note
			return
		}
	}
	p.Changes = append(p.Changes, ch)
}

// configEdits applies the edits of <edits> to the plan, in the order of the
// list: the edits of a tool with <tools>, else each other edit.
func (p *PlanResult) configEdits(c *configRules, edits []ConfigEdit, tools bool) error {
	for _, e := range edits {
		if (e.File == ToolValues) != tools {
			continue
		}
		if e.File < RepoValues || e.File > ToolValues {
			return problem(fail.Other, fmt.Sprintf("an unknown config file %d", e.File), "")
		}
		if p.Mac && e.File != ToolValues {
			return problem(fail.Usage, "a value of "+e.File.word()+".toml is only for the repo side", "")
		}
		k := ConfigKey{File: e.File, Path: e.Path, Text: e.Key()}
		if e.Unset {
			found, err := c.unset(k)
			if err != nil {
				return err
			}
			if !found {
				p.Notes = append(p.Notes, k.Text+" is not set")
			}
			continue
		}
		res, err := c.set(k, configValue{val: e.Value})
		if err != nil {
			return err
		}
		if res.stays != nil {
			p.Notes = append(p.Notes, res.note)
		}
	}
	return nil
}

// checkConfig examines the end state of the values of the plan after the
// edits of List.Config. An edit that names neither repo.toml nor tools.toml
// leaves the rule of the projects of the tools as each other plan has it.
func (p *PlanResult) checkConfig(c *configRules) error {
	if err := c.check(); err != nil {
		return err
	}
	if p.Mac || c.touched[RepoValues] || c.touched[ToolValues] {
		return nil
	}
	repoRaw, err := c.raw(RepoValues)
	if err != nil {
		return err
	}
	tools, err := c.raw(ToolValues)
	if err != nil {
		return err
	}
	return schema.CheckProjects(nil, repoRaw, tools, c.shown(ToolValues))
}

// checkChoices applies the rule of [choices] of a sync to each tool key that
// an edit of <edits> sets, in the values of the plan (D21). <sel> gives the
// catalog and the overrides.
func (p *PlanResult) checkChoices(sel *Selected, edits []ConfigEdit) error {
	raw, err := decodeTOML(p.Next)
	if err != nil {
		return problem(fail.Usage, "cannot read "+p.Show(p.EditFile())+": "+err.Error(), "")
	}
	user, _ := raw.Get("tools").(*source.Obj)
	shown := p.Show(p.EditFile())
	if p.Mac {
		shown = filepath.Base(p.Values) // As the Mac sync names the file.
	}
	for _, e := range edits {
		if e.File != ToolValues || e.Unset {
			continue
		}
		if err := values.CheckChoices(sel.Idx, user, sel.Over, e.Path[1], e.Path[2:], shown); err != nil {
			return err
		}
	}
	return nil
}
