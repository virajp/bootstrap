package selection

import (
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// Own is the own packs of a repository, the file packs.toml of its values
// folder. A sync reads them only when a project records a pack that the
// catalog does not have (CheckRecorded).
type Own struct {
	// Packs holds the packs that are valid. Its Catalog holds the packs of the
	// clone.
	Packs *source.Packs
	// Bad holds why each other pack of the file is not valid. Code 2.
	Bad map[string]error
	// Err is the error of a file that does not parse, or nil. Code 2.
	Err error
	// Warnings has one line for each problem of the file, and for each own
	// pack with the name of a catalog pack.
	Warnings []string
	// Loops has one error for each loop of own packs, and Others has the lines
	// of Warnings without those of the packs that are not valid only because
	// they are in a loop: check prints these two. A loop whose packs are all in
	// loops of the list is not in it.
	Loops  []error
	Others []string
}

// ReadOwn reads the own packs from <file>, shown as <shown>, and examines each
// pack as CheckPacks and CheckPackValues examine the packs of the catalog.
// <catalog> holds the packs of the clone. With no catalog, <idx> and <catalog>
// are nil: it examines the form, the loops and the form of each name.
func ReadOwn(idx *source.Index, catalog *source.Packs, file, shown string) *Own {
	if catalog == nil {
		catalog = &source.Packs{}
	}
	o := &Own{Packs: &source.Packs{Shown: shown, Catalog: catalog}, Bad: map[string]error{}}
	all, others, err := source.ReadOwnPacks(file, shown, catalog)
	if err != nil {
		o.Err = err
		o.warn(err.Error() + " - the own packs are left out")
		return o
	}
	for _, k := range others {
		o.warn(shown + ": " + source.ShowName(k) + " is not a key of the own packs - it has no effect")
	}
	// onlyLoop holds the packs whose one problem is their loop, and shownIn
	// the packs of the loops of o.Loops.
	onlyLoop, shownIn := map[string]bool{}, map[string]bool{}
	for _, name := range all.Names {
		loop := ownLoop(all, name, idx != nil)
		text := shown + ": a pack loop: " + showLoop(loop)
		if loop != nil && !shownIn[name] {
			o.Loops = append(o.Loops, usage("%s - remove a pack from one of them", text))
			for _, n := range loop {
				shownIn[n] = true
			}
		}
		err := checkOwn(idx, all, name)
		switch {
		case err != nil:
		case loop != nil:
			err, onlyLoop[name] = usage("%s", text), true
		default:
			// The pack names a pack of a loop.
			err = PackLoop(all, name, nil, shown)
		}
		if err != nil {
			o.Bad[name] = err
		}
	}
	// A pack that names a pack that is not valid is not valid too.
	for again := true; again; {
		again = false
		for _, m := range all.Members {
			set, rest, ok := all.Nested(m.Pack, m.Key)
			if ok && set == all && o.Bad[rest] != nil && o.Bad[m.Pack] == nil {
				o.Bad[m.Pack] = usage("%s: [pack.%s] names the own pack %s, which is not valid", shown, source.ShowName(m.Pack), source.ShowName(rest))
				again = true
			}
		}
	}
	o.Packs = all.Keep(func(n string) bool { return o.Bad[n] == nil })
	for _, name := range all.Names {
		switch {
		case o.Bad[name] != nil:
			line := o.Bad[name].Error() + " - the own pack " + source.ShowName(name) + " is left out"
			if onlyLoop[name] {
				o.Warnings = append(o.Warnings, line)
			} else {
				o.warn(line)
			}
		case catalog.HasPack(name):
			o.warn(shown + ": the own pack " + name + " has the name of a catalog pack - the own pack wins")
		}
	}
	return o
}

// warn adds <line> to Warnings and to Others.
func (o *Own) warn(line string) {
	o.Warnings, o.Others = append(o.Warnings, line), append(o.Others, line)
}

// showLoop gives the packs <loop> of a loop for a message.
func showLoop(loop []string) string {
	names := make([]string, len(loop))
	for i, n := range loop {
		names[i] = source.ShowName(n)
	}
	return strings.Join(names, " -> ")
}

// ownLoop gives the loop of the own packs <all> from the pack <name> to itself,
// or nil. With <catalog>, a pack that names its own name is a loop when the
// catalog has no pack of that name.
func ownLoop(all *source.Packs, name string, catalog bool) []string {
	seen := map[string]bool{}
	var walk func(at string) []string
	walk = func(at string) []string {
		if seen[at] {
			return nil
		}
		seen[at] = true
		for _, m := range all.Members {
			if m.Pack != at {
				continue
			}
			set, rest, ok := all.Nested(at, m.Key)
			if !ok {
				continue
			}
			if set != all {
				if catalog && at == name && rest == name && !set.HasPack(name) {
					return []string{name, name}
				}
				continue
			}
			if rest == name {
				return []string{at, name}
			}
			if tail := walk(rest); tail != nil {
				return append([]string{at}, tail...)
			}
		}
		return nil
	}
	return walk(name)
}

// checkOwn gives why the pack <name> of the own packs <all> is not valid, with
// code 2, or nil. It does not examine the loops.
func checkOwn(idx *source.Index, all *source.Packs, name string) error {
	if name == BasePack {
		return usage("%s: [pack.%s] an own pack cannot have the name %s - rename it", all.Shown, name, name)
	}
	if !source.PackNameOK(name) {
		return usage("%s: [pack.%s] is not a name of a pack - rename it", all.Shown, source.ShowName(name))
	}
	one := all.Keep(func(n string) bool { return n == name })
	if err := checkForm(one); err != nil {
		return err
	}
	if idx != nil {
		if err := checkName(idx, all, name); err != nil {
			return err
		}
	}
	for _, m := range one.Members {
		if m.Key == "pack:"+name {
			continue // The catalog pack of that name, or a loop: see ownLoop.
		}
		if err := checkMember(idx, all, m); err != nil {
			return usage("%s: %s", all.Shown, err.Error())
		}
	}
	if idx != nil {
		return CheckPackValues(idx, one)
	}
	return nil
}

// Find gives the packs that have the pack <name>: the own packs, else the
// packs of the catalog. An own pack that is not valid is code 2, and so is an
// unknown name when the file of the own packs does not parse. Another unknown
// name is code 3.
func (o *Own) Find(name string) (*source.Packs, error) {
	switch {
	case o.Packs.HasPack(name):
		return o.Packs, nil
	case o.Bad[name] != nil:
		return nil, o.Bad[name]
	case o.Packs.Catalog.HasPack(name):
		return o.Packs.Catalog, nil
	case o.Err != nil:
		return nil, o.Err
	}
	return nil, fail.New(fail.Missing, "%s is not a bootstrap pack", source.ShowName(name))
}
