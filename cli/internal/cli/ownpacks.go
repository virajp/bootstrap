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
	"github.com/virajp/bootstrap/cli/internal/values"
	"github.com/virajp/bootstrap/cli/internal/yqedit"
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
// reads the file only to find a pack that a project records, so the change
// needs no sync.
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
	if code := a.tomlHolds(k.text, k.docPath(), obj); code != fail.OK {
		return code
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
		if next, err = yqedit.EditTOML(cur, yqedit.EditSet, k.docPath(), k.yqPath()+" = "+yqedit.YQ(obj)); err != nil {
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
// A pack that another own pack names, or that a project records (packInUse),
// stays, with code 2. A file with no key goes.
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
	if code := a.packInUse(sd, name); code != fail.OK {
		return code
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
			if next, err = yqedit.EditTOML(cur, yqedit.EditPrune, k.docPath(), "del("+k.yqPath()+")", "del(.pack | select(length == 0))"); err != nil {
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

// packInUse stops the unset of the own pack <name> with code 2 while a
// project records it: the error names those projects (D6). With a catalog pack
// of that name, the name stays a pack, so the unset goes on. It opens the
// clone only when a project records the name.
func (a *app) packInUse(sd core.Side, name string) fail.Code {
	raw, code := a.readValues(sd, values.RepoFile(sd.Values))
	if code != fail.OK {
		return code
	}
	users := selection.RecordedBy(raw, name)
	if len(users) == 0 {
		return fail.OK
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
		return fail.OK
	}
	a.fail("the own pack "+source.ShowName(name)+" is in the packs of the projects "+strings.Join(users, ", ")+", so config unset cannot remove it", "remove "+source.ShowName(name)+" from projects.<project>.packs of each of them first")
	return fail.Usage
}
