package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tomledit"
)

// packKey stops a write of all own packs: set and unset take one pack.
func (a *app) packKey(k *valuesKey) fail.Code {
	if len(k.path) == 0 {
		a.fail(k.text+" names each own pack", "set or unset one pack with packs.<name>")
		return fail.Usage
	}
	return fail.OK
}

// setPack writes the JSON object <v> as the whole own pack of the key <k>,
// after the checks of an own pack. The name of a catalog pack or of a tool,
// and a pack that is not valid, are code 2, and nothing is written. A sync
// does not read the file, so the change needs no sync.
func (a *app) setPack(sd core.Side, k *valuesKey, v string) fail.Code {
	if code := a.packKey(k); code != fail.OK {
		return code
	}
	name := k.path[0]
	if !source.PackNameOK(name) {
		a.fail(source.ShowName(name)+" is not a name of a pack", "use one word with no control character, no / and no . at its start")
		return fail.Usage
	}
	val, _ := tomledit.Decode(v)
	obj, ok := val.(map[string]any)
	if !ok {
		a.fail(k.text+" needs a JSON object, not "+source.ShowText(v), "")
		return fail.Usage
	}
	if _, ok := tomledit.Set(nil, k.docPath(), obj); !ok {
		a.fail(k.text+" has a value that TOML cannot hold, for example null", "")
		return fail.Usage
	}
	c, idx, code := a.catalogIndex()
	defer c.Cleanup()
	if code != fail.OK {
		return code
	}
	catalog, err := idx.Source.ReadPacks()
	if err != nil {
		return a.logErr(err)
	}
	if catalog.HasPack(name) {
		a.fail(name+" is a pack of the catalog, so "+k.text+" cannot be set", "use another name")
		return fail.Usage
	}
	if idx.Has(name) {
		a.fail(name+" is a bootstrap tool, so "+k.text+" cannot be set", "use another name")
		return fail.Usage
	}
	if _, code := a.readKey(sd, k); code != fail.OK {
		return code
	}
	path := k.filePath(sd)
	cur, err := os.ReadFile(path)
	if err != nil {
		if core.Exists(path) {
			a.fail("cannot read "+k.shown, "")
			return fail.Other
		}
		cur = []byte(core.PacksHeader + "\n")
	}
	next, ok := tomledit.Set(cur, k.docPath(), obj)
	if !ok {
		if next, err = core.EditTOML(cur, core.EditSet, k.docPath(), k.yqPath()+" = "+core.YQ(obj)); err != nil {
			return a.logErr(err)
		}
	}
	dir, err := os.MkdirTemp("", "bootstrap-config.")
	if err != nil {
		a.errorf("cannot create a temp folder")
		return fail.Other
	}
	defer func() { _ = os.RemoveAll(dir) }()
	tmp := filepath.Join(dir, "packs.toml")
	if err := os.WriteFile(tmp, next, 0o600); err != nil {
		a.errorf("cannot write a temp file")
		return fail.Other
	}
	own := selection.ReadOwn(idx, catalog, tmp, k.shown)
	if _, err := own.Find(name); err != nil {
		return a.logErr(err)
	}
	if _, err := core.WriteChanges([]core.Change{{Path: path, Content: next}}); err != nil {
		return a.logErr(err)
	}
	a.setData(k.text, json.RawMessage(v))
	return fail.OK
}

// unsetPack removes the own pack of the key <k>, also one that is not valid.
// A pack that another own pack names stays, with code 2. A file with no key
// goes.
func (a *app) unsetPack(sd core.Side, k *valuesKey) fail.Code {
	if code := a.packKey(k); code != fail.OK {
		return code
	}
	name := k.path[0]
	raw, code := a.readKey(sd, k)
	if code != fail.OK {
		return code
	}
	if _, ok := lookup(raw, k.docPath()); !ok {
		a.infof("%s is not set", k.text)
		a.setData(k.text, nil)
		return fail.OK
	}
	packs := raw.Get("pack").(*source.Obj)
	var users []string
	for _, n := range packs.Keys() {
		if t, ok := packs.Get(n).(*source.Obj); ok && n != name && t.Has("pack:"+name) {
			users = append(users, source.ShowName(n))
		}
	}
	if len(users) > 0 {
		a.fail("the own pack "+source.ShowName(name)+" is in the own packs "+strings.Join(users, ", ")+", so config unset cannot remove it", "remove "+source.ShowName("pack:"+name)+" from each of them first")
		return fail.Usage
	}
	path := k.filePath(sd)
	change := core.Change{Path: path, Remove: raw.Len() == 1 && packs.Len() == 1}
	if !change.Remove {
		cur, err := os.ReadFile(path)
		if err != nil {
			a.fail("cannot read "+k.shown, "")
			return fail.Other
		}
		next, ok := tomledit.Delete(cur, k.docPath(), true)
		if !ok {
			if next, err = core.EditTOML(cur, core.EditPrune, k.docPath(), "del("+k.yqPath()+")", "del(.pack | select(length == 0))"); err != nil {
				return a.logErr(err)
			}
		}
		change.Content = next
	}
	if _, err := core.WriteChanges([]core.Change{change}); err != nil {
		return a.logErr(err)
	}
	a.setData(k.text, nil)
	return fail.OK
}
