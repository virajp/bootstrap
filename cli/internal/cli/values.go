package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/format"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/repo"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/schema"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
	"github.com/virajp/bootstrap/cli/internal/yqedit"
)

// The files of the values folder, by the first segment of a key.
const (
	fileRepo     = "repo"
	fileTools    = "tools"
	fileReleases = "releases"
	filePacks    = "packs"
	// fileMac is macos.toml, for its keys that are not of a tool: such a key
	// has no word of a file before it.
	fileMac = ""
)

// configFiles gives the file of core for the first segment of a key.
var configFiles = map[string]core.ConfigFile{
	fileRepo:     core.RepoValues,
	fileTools:    core.ToolValues,
	fileReleases: core.ReleaseLevels,
	filePacks:    core.OwnPacks,
	fileMac:      core.MacValues,
}

// fileNames are the files of config show with no name. The own packs show
// only with their name.
var fileNames = []string{fileRepo, fileTools, fileReleases}

// needsSync tells if a change of a key of <file> (schema key <k>) needs a
// sync (D26, D90): each tools.toml key, each macos.toml key, and each
// repo.toml key with Sync in the schema.
func needsSync(file string, k *schema.Key) bool {
	switch file {
	case fileTools, fileMac:
		return true
	case fileRepo:
		return k != nil && k.Sync
	}
	return false
}

// The usage lines of config, of the repo side and of the Mac side.
const (
	configUsage    = "bootstrap config get <key> | set <key> <value> | unset <key> | show [repo|tools|releases|packs] [--format json|yaml|toml] [--json]"
	macConfigUsage = "bootstrap mac config get <key> | set <key> <value> | unset <key> | show [--format json|yaml|toml] [--json]"
)

// configCmd is `bootstrap config get|set|unset|show`: it reads and writes
// the values of the repo in .config/bootstrap/ (D3, D21-D27), and with <mac>
// macos.toml (`bootstrap mac config`).
func (a *app) configCmd(mac bool, o opts) fail.Code {
	word, usage := cmdWord(mac, "config"), configUsage
	if mac {
		usage = macConfigUsage
	}
	if len(o.names) == 0 {
		a.usageErr(word+" needs get, set, unset or show; the settings of the engine are bootstrap settings", usage)
		return fail.Usage
	}
	sub, args := o.names[0], o.names[1:]
	want := map[string][2]int{"get": {1, 1}, "set": {2, 2}, "unset": {1, 1}, "show": {0, 1}}
	if mac {
		want["show"] = [2]int{0, 0}
	}
	n, ok := want[sub]
	if !ok {
		a.usageErr(word+" has no subcommand "+sub+" - use get, set, unset or show; the settings of the engine are bootstrap settings", usage)
		return fail.Usage
	}
	word += " " + sub
	a.command = word
	if len(args) < n[0] || len(args) > n[1] {
		a.usageErr(word+" takes the wrong number of arguments", usage)
		return fail.Usage
	}
	if o.format != "" && (sub == "set" || sub == "unset") {
		a.usageErr(word+" has no flag --format", usage)
		return fail.Usage
	}
	if o.json && o.format != "" {
		a.usageErr(word+" takes --json or --format, not both", usage)
		return fail.Usage
	}
	switch o.format {
	case "":
		if o.json {
			// Run prints the envelope; printDoc keeps the data.
			o.format = "json"
			break
		}
		o.format = "json"
		if f, ok := a.stdout.(*os.File); ok && report.IsTerminal(f) {
			o.format = "toml"
		}
	case "json", "yaml", "toml":
	default:
		a.usageErr("--format needs json, yaml or toml, not "+o.format, usage)
		return fail.Usage
	}
	side := a.valuesSide
	if mac {
		side = a.macSide
	}
	sd, code := side()
	if code != fail.OK {
		return code
	}
	switch sub {
	case "get":
		return a.configGet(sd, args[0], o.format)
	case "show":
		file := ""
		if len(args) == 1 {
			file = args[0]
		}
		return a.configShow(sd, file, o.format)
	case "set":
		return a.configSet(sd, args[0], args[1])
	}
	return a.configUnset(sd, args[0])
}

// valuesSide finds the values folder of config: BOOTSTRAP_VALUES, which
// skips the stop of the old form (D19), else .config/bootstrap/ of the
// repository. A repository without the folder stops with code 2 (D24).
func (a *app) valuesSide() (core.Side, fail.Code) {
	sd := core.Side{Pwd: a.pwd}
	if v := strings.TrimSuffix(a.getenv("BOOTSTRAP_VALUES"), "/"); v != "" {
		sd.Root, sd.Values = a.getenv("MISE_PROJECT_ROOT"), v
	} else {
		root := a.getenv("MISE_PROJECT_ROOT")
		if root == "" {
			top, ok := core.Toplevel(a.pwd)
			if !ok {
				a.fail(a.pwd+" is not a git repository", "")
				return sd, fail.Usage
			}
			root = top
		}
		sd.Root, sd.Values = root, values.FolderOf(root)
		if err := core.CheckLayout(sd, false); err != nil {
			return sd, a.logErr(err)
		}
	}
	if !core.Exists(sd.Values) {
		a.fail(sd.Show(sd.Values)+" is not there", "run bootstrap migrate")
		return sd, fail.Usage
	}
	for _, f := range []string{values.RepoFile(sd.Values), values.ToolsFile(sd.Values)} {
		if !core.Exists(f) {
			a.fail(sd.Show(sd.Values)+" has no "+filepath.Base(f), "run bootstrap migrate")
			return sd, fail.Usage
		}
	}
	return sd, fail.OK
}

// macSide finds macos.toml of mac config. No file, a file at an older format
// and the old key backup stop with code 2. Another problem of the file does
// not stop here (D12).
func (a *app) macSide() (core.Side, fail.Code) {
	sd := core.Side{Mac: true, Pwd: a.pwd}
	dir := macos.ValuesDir(a.getenv)
	if dir == "" {
		a.fail("HOME is not set", "")
		return sd, fail.Usage
	}
	sd.Root, sd.Values = dir, dir+"/macos.toml"
	if !sd.Present() {
		a.fail(sd.Show(sd.Values)+" is not there", "run "+cmdName(true, "migrate"))
		return sd, fail.Usage
	}
	if err := core.FormatStop(sd, sd.Values); err != nil {
		return sd, a.logErr(err)
	}
	if raw, err := source.ReadTOML(sd.Values); err == nil && raw.Has("backup") {
		a.fail(values.BackupMessage(sd.Show(sd.Values)), "")
		return sd, fail.Usage
	}
	return sd, fail.OK
}

// splitKey splits the key <key> into its segments. A segment with a dot is
// double-quoted, as in yq: repo.branches."release.1".landing (D49).
func splitKey(key string) ([]string, bool) {
	var segs []string
	for len(key) > 0 {
		var seg string
		if strings.HasPrefix(key, `"`) {
			end := strings.Index(key[1:], `"`)
			if end < 0 {
				return nil, false
			}
			seg, key = key[1:1+end], key[2+end:]
			if key != "" && !strings.HasPrefix(key, ".") {
				return nil, false
			}
		} else {
			i := strings.Index(key, ".")
			if i < 0 {
				i = len(key)
			}
			seg, key = key[:i], key[i:]
		}
		if seg == "" {
			return nil, false
		}
		segs = append(segs, seg)
		if key != "" {
			key = key[1:]
			if key == "" {
				return nil, false
			}
		}
	}
	return segs, len(segs) > 0
}

// valuesKey is a key of config: its file, its path in the file, and its
// schema key (nil for a tools.toml key).
type valuesKey struct {
	text  string
	file  string
	path  []string
	key   *schema.Key
	shown string // The path of the file for a message.
}

// keyOf parses and checks the key path <text>, with no catalog (D23). An
// invalid key is code 2.
func (a *app) keyOf(sd core.Side, text string) (*valuesKey, fail.Code) {
	segs, ok := splitKey(text)
	bad := func(why string) (*valuesKey, fail.Code) {
		return nil, a.logErr(core.BadConfigKey(sd.Mac, text, why))
	}
	if !ok {
		return bad("it is not a key path")
	}
	k := &valuesKey{text: text, file: segs[0], path: segs[1:]}
	if sd.Mac {
		switch k.file {
		case fileTools:
		case "config_repo", "install":
			k.file, k.path = fileMac, segs
		default:
			return bad("the first segment is not config_repo, install or tools")
		}
	} else {
		if len(k.path) == 0 && k.file != filePacks {
			return bad(core.ConfigNoKey)
		}
		if _, ok := configFiles[k.file]; !ok {
			return bad("the first segment is not repo, tools, releases or packs")
		}
	}
	key := k.config()
	if err := key.Check(sd.Mac); err != nil {
		return nil, a.logErr(err)
	}
	k.key = key.Schema()
	k.shown = sd.Show(k.filePath(sd))
	return k, fail.OK
}

// config gives the key for the rules of core.
func (k *valuesKey) config() core.ConfigKey {
	return core.ConfigKey{File: configFiles[k.file], Path: k.docPath(), Text: k.text}
}

// filePath gives the file of the key <k>.
func (k *valuesKey) filePath(sd core.Side) string {
	if sd.Mac {
		return sd.Values
	}
	switch k.file {
	case fileRepo:
		return values.RepoFile(sd.Values)
	case fileTools:
		return values.ToolsFile(sd.Values)
	case filePacks:
		return values.PacksFile(sd.Values)
	}
	return values.ReleasesFile(sd.Values)
}

// docPath gives the path of the key in its file: below [tools] for a key of
// tools.toml, and below [pack] for a key of packs.toml.
func (k *valuesKey) docPath() []string {
	switch k.file {
	case fileTools:
		return append([]string{"tools"}, k.path...)
	case filePacks:
		return append([]string{"pack"}, k.path...)
	}
	return k.path
}

// readValues reads the file <path>; a missing file is an empty table. A
// file that does not parse is code 1.
func (a *app) readValues(sd core.Side, path string) (*source.Obj, fail.Code) {
	if !core.Exists(path) {
		return source.NewObj(), fail.OK
	}
	raw, err := source.ReadTOML(path)
	if err != nil {
		a.fail("cannot read "+sd.Show(path)+": "+source.ShowText(err.Error()), "")
		return nil, fail.Other
	}
	return raw, fail.OK
}

// readKey reads the file of the key <k>. A packs.toml that does not parse is
// code 2.
func (a *app) readKey(sd core.Side, k *valuesKey) (*source.Obj, fail.Code) {
	path := k.filePath(sd)
	if k.file != filePacks {
		return a.readValues(sd, path)
	}
	raw, err := source.ReadOwnFile(path, sd.Show(path))
	if err != nil {
		return nil, a.logErr(err)
	}
	return raw, fail.OK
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

// configGet prints the envelope of the key <text>: its value and its
// source, file, default, contributed, derived or unselected (D21, D22,
// D33, D34, D35, D41, D50, D51). Only an invalid key
// and a tools.* key with no catalog (code 2), and a read failure (code 1),
// are errors.
func (a *app) configGet(sd core.Side, text, form string) fail.Code {
	k, code := a.keyOf(sd, text)
	if code != fail.OK {
		return code
	}
	raw, code := a.readKey(sd, k)
	if code != fail.OK {
		return code
	}
	env := source.NewObj()
	env.Set("key", text)
	if k.file == fileTools {
		return a.toolsGet(sd, k, raw, env, form)
	}
	if v, ok := lookup(raw, k.docPath()); ok {
		env.Set("value", v)
		env.Set("source", "file")
	} else {
		var def any
		if k.key != nil {
			def = k.key.Default
		}
		env.Set("value", def)
		env.Set("source", "default")
	}
	return a.printDoc(env, form, true)
}

// toolsGet completes the envelope <env> of the tools.toml key <k> with the
// value that the engine uses (D34): the merged value of a selected tool, in
// the order of the merge of a sync (the defaults, the contributions of the
// catalog, the derive scripts of the catalog, the file and its overrides;
// D15, D20, D33, D35), or, for an engine key such as env, the file value,
// else the engine default. The whole table of a tool also has its env
// (D36). On the Mac, a tool has no engine key. A tool that is not selected
// gives null with the source "unselected". The catalog is --clone or
// BOOTSTRAP_CLONE, else the cache clone; get never fetches (D23, D27). With
// no catalog, get stops with code 2 (D34).
func (a *app) toolsGet(sd core.Side, k *valuesKey, raw, env *source.Obj, form string) fail.Code {
	c, err := core.OpenClone(core.CloneOptions{
		Getenv: a.getenv, Version: a.version, CacheOnly: true,
		Note: func(s string) { a.infof("%s", s) }, Stderr: a.stderr,
	})
	defer c.Cleanup()
	if err != nil {
		return a.logErr(err)
	}
	if c.Dir == "" {
		a.fail(cmdWord(sd.Mac, "config get")+" "+k.text+" needs the catalog, and no clone is cached (get never fetches)", "run bootstrap catalog to fetch the clone, or pass --clone <path>")
		return fail.Usage
	}
	sd.Clone = c.Dir
	var sel *core.Selected
	if sd.Mac {
		sel, err = core.MacSelection(sd)
	} else {
		sel, err = core.SelectionOf(sd, sd.Values, sd.Values)
	}
	if err != nil {
		return a.logErr(err)
	}
	tool := k.path[0]
	selected := false
	for _, t := range sel.Tools {
		selected = selected || t == tool
	}
	if !selected {
		env.Set("value", nil)
		env.Set("source", "unselected")
		return a.printDoc(env, form, true)
	}
	entry, _ := lookup(raw, []string{"tools", tool})
	entryObj, _ := entry.(*source.Obj)
	if o, ok := values.EngineOrigin(sel.Idx.Manifests[tool], entryObj, k.path[1:]); ok && !sd.Mac {
		env.Set("value", o.Value)
		env.Set("source", o.Source)
		return a.printDoc(env, form, true)
	}
	derive := repo.Derive(sd.Root, sd.Values, sel.Idx, a.stderr)
	if sd.Mac {
		derive = macos.Derive(sd.Home(), sel.Idx, a.stderr)
	}
	res, err := values.Merge(values.Input{
		Index:       sel.Idx,
		Selected:    sel.Tools,
		Keep:        sel.Res.Keep,
		User:        sel.User,
		ShownRoot:   sel.Idx.Source.ToolsShown(),
		ShownValues: k.shown,
		Overrides:   sel.Over,
		Derive:      derive,
		// A read command never stops on a missing pick (D19 d).
		NoPickCheck:   true,
		InstallValues: values.InstallValuesOf(raw),
		Getenv:        a.getenv,
	})
	if err != nil {
		return a.logErr(err)
	}
	o := values.OriginOf(sel.Idx, res, sel.User, sel.Over, sel.Tools, tool, k.path[1:])
	if t, ok := o.Value.(*source.Obj); ok && len(k.path) == 1 && sd.Mac {
		own := source.NewObj()
		for _, key := range t.Keys() {
			if !slices.Contains(values.EngineKeys, key) {
				own.Set(key, t.Get(key))
			}
		}
		o.Value = own
	} else if ok && len(k.path) == 1 {
		// The whole table: its env, as get of tools.<tool>.env gives it
		// (D36). The source stays the one of the table.
		e, _ := values.EngineOrigin(sel.Idx.Manifests[tool], entryObj, []string{"env"})
		t = t.Clone()
		t.Set("env", e.Value)
		if entryObj != nil && entryObj.Has("projects") {
			t.Set("projects", entryObj.Get("projects"))
			t.Sort()
		}
		o.Value = t
	}
	env.Set("value", o.Value)
	env.Set("source", o.Source)
	if len(o.ContributedBy) > 0 {
		by := make([]any, len(o.ContributedBy))
		for i, t := range o.ContributedBy {
			by[i] = t
		}
		env.Set("contributed_by", by)
	}
	return a.printDoc(env, form, true)
}

// configShow prints the file <file> (repo, tools, releases or packs), or the
// files of fileNames as one table by file name. A missing releases.toml or
// packs.toml is an empty table (D24). On the Mac, it prints macos.toml.
func (a *app) configShow(sd core.Side, file, form string) fail.Code {
	if sd.Mac {
		raw, code := a.readValues(sd, sd.Values)
		if code != fail.OK {
			return code
		}
		return a.printDoc(raw, form, false)
	}
	files := fileNames
	if file != "" {
		if file != filePacks && !slices.Contains(fileNames, file) {
			a.usageErr("config show takes repo, tools, releases or packs, not "+file, configUsage)
			return fail.Usage
		}
		files = []string{file}
	}
	doc := source.NewObj()
	for _, f := range files {
		raw, code := a.readKey(sd, &valuesKey{file: f})
		if code != fail.OK {
			return code
		}
		if file != "" {
			return a.printDoc(raw, form, false)
		}
		doc.Set(f, raw)
	}
	return a.printDoc(doc, form, false)
}

// printDoc prints <doc> on stdout in the format <form>. <compact> prints
// JSON on one line. Under --json, <doc> is the data of the envelope. A
// character that a terminal does not print is an escape of the format.
func (a *app) printDoc(doc *source.Obj, form string, compact bool) fail.Code {
	text := source.JSON(doc)
	if a.json {
		// Run prints the envelope with <doc> in data.
		a.data = json.RawMessage(text)
		return fail.OK
	}
	if form == "json" && compact {
		_, _ = fmt.Fprintln(a.stdout, source.ShowJSON(text))
		return fail.OK
	}
	dir, err := os.MkdirTemp("", "bootstrap-config.")
	if err != nil {
		a.errorf("cannot create a temp folder")
		return fail.Other
	}
	defer func() { _ = os.RemoveAll(dir) }()
	p := filepath.Join(dir, "doc.json")
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		a.errorf("cannot write a temp file")
		return fail.Other
	}
	expr := "."
	if form == "yaml" {
		// Only a double-quoted text can hold an escape.
		expr = "(.. | (., key) | select(tag == \"!!str\" and test(" + yqedit.YQ(`[^\p{L}\p{M}\p{N}\p{P}\p{S} \n\t]`) + "))) style = \"double\""
	}
	out, stderr, err := format.YQ("-p", "json", "-o", form, expr, p)
	if err != nil {
		a.errorf("cannot print the values as %s: %s", form, strings.TrimSpace(stderr))
		return fail.Other
	}
	if form == "toml" {
		out = format.TOMLEscapes(out)
	} else {
		out = source.ShowJSON(out)
	}
	_, _ = fmt.Fprint(a.stdout, out)
	return fail.OK
}

// catalogIndex opens the clone and the index of the side <side> for a catalog
// read: a set or an unset of a config key, catalog and describe. The
// clone follows the fetch rule of the catalog reads (D5, D6), and a fetch
// that failed before the cached clone is a warning. The caller defers
// Cleanup.
func (a *app) catalogIndex(side source.Side) (*core.Clone, *source.Index, fail.Code) {
	stop := func() {}
	if a.getenv("BOOTSTRAP_CLONE") == "" {
		stop = a.spin("Updating the clone of bootstrap ...")
	}
	c, err := core.OpenClone(core.CloneOptions{
		Getenv: a.getenv, Version: a.version, Catalog: true,
		Note: func(s string) { a.infof("%s", s) }, Stderr: a.stderr,
	})
	stop()
	if err != nil {
		return c, nil, a.logErr(err)
	}
	if c.Warning != "" {
		a.warnf("%s", c.Warning)
	}
	idx, err := source.Source{Root: c.Dir, Side: side}.Open()
	if err != nil {
		return c, nil, a.logErr(err)
	}
	return c, idx, fail.OK
}

// openIndex gives catalogIndex of the side <sd> as the function that the
// rules of core call when they need the catalog, and the function that
// removes its clone. A problem of the catalog is already printed, so its
// error has no message.
func (a *app) openIndex(sd core.Side) (func() (*source.Index, error), func()) {
	side := source.Repo
	if sd.Mac {
		side = source.Macos
	}
	var c *core.Clone
	var idx *source.Index
	open := func() (*source.Index, error) {
		if idx != nil {
			return idx, nil
		}
		var code fail.Code
		if c, idx, code = a.catalogIndex(side); code != fail.OK {
			return nil, &core.Problem{Code: code}
		}
		return idx, nil
	}
	return open, func() {
		if c != nil {
			c.Cleanup()
		}
	}
}

// configSet writes <v> at the key <text> with the rules of core.SetConfig
// (D9, D10, D24-D27).
func (a *app) configSet(sd core.Side, text, v string) fail.Code {
	k, code := a.keyOf(sd, text)
	if code != fail.OK {
		return code
	}
	open, cleanup := a.openIndex(sd)
	defer cleanup()
	res, err := core.SetConfig(sd, k.config(), v, open)
	if err != nil {
		return a.logErr(err)
	}
	if res.Stays != nil {
		a.infof("%s", res.Note)
		// The file keeps the old level, so data holds it (D47).
		a.setData(text, json.RawMessage(strings.TrimSpace(source.JSON(res.Stays))))
		return fail.OK
	}
	if k.file == fileReleases {
		a.infof("%s = %s", text, v)
	}
	for _, line := range res.Links {
		a.infof("%s", line)
	}
	if needsSync(k.file, k.key) {
		a.infof("run %s to apply it", cmdName(sd.Mac, "sync"))
	}
	a.setData(text, json.RawMessage(res.Literal))
	return fail.OK
}

// tomlHolds gives code 2, with an error that names the key <text>, for a value
// <v> at <path> that TOML cannot hold.
func (a *app) tomlHolds(text string, path []string, v any) fail.Code {
	return a.logErr(core.TOMLHolds(text, path, v))
}

// setData keeps the data of config set and config unset for the envelope
// (D47): the key, and for a set the value the file holds after it. <value>
// is nil for an unset.
func (a *app) setData(key string, value json.RawMessage) {
	if !a.json {
		return
	}
	if value == nil {
		a.data = struct {
			Key string `json:"key"`
		}{key}
		return
	}
	a.data = struct {
		Key   string          `json:"key"`
		Value json.RawMessage `json:"value"`
	}{key, value}
}

// configUnset removes the key <text> with the rules of core.UnsetConfig (D27).
func (a *app) configUnset(sd core.Side, text string) fail.Code {
	k, code := a.keyOf(sd, text)
	if code != fail.OK {
		return code
	}
	open, cleanup := a.openIndex(sd)
	defer cleanup()
	found, err := core.UnsetConfig(sd, k.config(), open)
	if err != nil {
		return a.logErr(err)
	}
	switch {
	case !found:
		a.infof("%s is not set", text)
	case needsSync(k.file, k.key):
		a.infof("run %s to apply it", cmdName(sd.Mac, "sync"))
	}
	a.setData(text, nil)
	return fail.OK
}
