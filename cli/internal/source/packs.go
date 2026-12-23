package source

import (
	"bufio"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Member is one key of a `[pack.<name>]` table. State is empty for a valid
// member table, or `bad:key <key>` or `bad:required <kind>`. Values holds the
// value keys of the member, or is nil with no value.
type Member struct {
	Pack, Key, State string
	Values           *Obj
}

// BadValue is a key of a pack table whose value is not a table. Kind is the
// kind of the value: `bool`, `string`, `slice`, `int64`, `float64`.
type BadValue struct {
	Pack, Key, Kind string
}

// Order is a member that the line scan found on one line, in file order.
type Order struct {
	Pack, Key string
}

// Packs is the shape of a packs file, as `_se_selected` of the bash engine
// reads it.
type Packs struct {
	Shown   string
	Names   []string   // The packs, sorted.
	Members []Member   // The table members, sorted by pack and key.
	Bad     []BadValue // The keys that are not tables, sorted.
	Order   []Order    // The one-line members, in file order.
	// Required holds `<pack>/<key>` for each member with `required = true`.
	Required map[string]bool
	// Descriptions holds the `description` of each pack that has one.
	Descriptions map[string]string
	// BadDescriptions holds the packs whose `description` is not a string,
	// sorted.
	BadDescriptions []string
	// Labels holds the `labels` table of each pack, empty with none. The
	// engine only passes it on.
	Labels map[string]*Obj
	// Catalog holds the packs of the clone when these are the own packs of a
	// repository. It is nil for the packs of the clone.
	Catalog *Packs
}

// DescriptionKey is the reserved key of a `[pack.<name>]` table: the text of
// the pack, not a member.
const DescriptionKey = "description"

// LabelsKey is the reserved key of a `[pack.<name>]` table: a table of labels
// of the pack, not a member.
const LabelsKey = "labels"

// packPrefix is the prefix of a member that is a nested pack.
const packPrefix = "pack:"

// valueOK tells if a pack can give a value at the key <key> of the member
// <member> of <pack>: a member of the pack base and a nested pack have no
// value, and default is the old form of a member.
func valueOK(pack, member, key string) bool {
	switch key {
	case "env", "files", "projects", "default":
		return false
	}
	return pack != BasePack && !strings.HasPrefix(member, packPrefix)
}

// HasPack tells if the packs file has the pack <name>.
func (p *Packs) HasPack(name string) bool {
	for _, n := range p.Names {
		if n == name {
			return true
		}
	}
	return false
}

// HasMember tells if <pack> has the member <key>.
func (p *Packs) HasMember(pack, key string) bool {
	for _, m := range p.Members {
		if m.Pack == pack && m.Key == key {
			return true
		}
	}
	return false
}

// Nested gives the pack that the member <key> of the pack <pack> names, and
// the packs that hold it. ok is false when the member is not "pack:<name>". A
// pack of the catalog names a pack of the catalog. An own pack names the own
// pack first, but the catalog pack when it names its own name.
func (p *Packs) Nested(pack, key string) (set *Packs, name string, ok bool) {
	name, ok = strings.CutPrefix(key, packPrefix)
	if !ok {
		return nil, "", false
	}
	if p.Catalog != nil && (name == pack || !p.HasPack(name)) {
		return p.Catalog, name, true
	}
	return p, name, true
}

// Ref is the pack <Name> of the packs <Set>: an own pack and a catalog pack
// can have one name.
type Ref struct {
	Set  *Packs
	Name string
}

// GivesValues tells if a member of the pack <name>, or of a pack that it
// includes, has a value.
func (p *Packs) GivesValues(name string) bool {
	seen := map[Ref]bool{}
	var gives func(Ref) bool
	gives = func(r Ref) bool {
		if seen[r] {
			return false
		}
		seen[r] = true
		for _, m := range r.Set.Members {
			if m.Pack != r.Name {
				continue
			}
			set, n, nested := r.Set.Nested(r.Name, m.Key)
			if m.Values != nil || (nested && gives(Ref{set, n})) {
				return true
			}
		}
		return false
	}
	return gives(Ref{p, name})
}

// Keep gives the own packs of <p> whose name <ok> takes. An own pack has no
// required member.
func (p *Packs) Keep(ok func(name string) bool) *Packs {
	out := newPacks(p.Shown)
	out.Catalog = p.Catalog
	for _, n := range p.Names {
		if !ok(n) {
			continue
		}
		out.Names = append(out.Names, n)
		if d, has := p.Descriptions[n]; has {
			out.Descriptions[n] = d
		}
		if l, has := p.Labels[n]; has {
			out.Labels[n] = l
		}
	}
	for _, m := range p.Members {
		if ok(m.Pack) {
			out.Members = append(out.Members, m)
		}
	}
	for _, b := range p.Bad {
		if ok(b.Pack) {
			out.Bad = append(out.Bad, b)
		}
	}
	for _, o := range p.Order {
		if ok(o.Pack) {
			out.Order = append(out.Order, o)
		}
	}
	for _, n := range p.BadDescriptions {
		if ok(n) {
			out.BadDescriptions = append(out.BadDescriptions, n)
		}
	}
	return out
}

// MemberValues gives the values of the member <key> of <pack>, or nil.
func (p *Packs) MemberValues(pack, key string) *Obj {
	for _, m := range p.Members {
		if m.Pack == pack && m.Key == key {
			return m.Values
		}
	}
	return nil
}

// HasOrder tells if the line scan found the member on one line.
func (p *Packs) HasOrder(pack, key string) bool {
	for _, o := range p.Order {
		if o.Pack == pack && o.Key == key {
			return true
		}
	}
	return false
}

// kindOf gives the kind name that gomplate `test.Kind` gives.
func kindOf(v any) string {
	switch v.(type) {
	case bool:
		return "bool"
	case string:
		return "string"
	case int64:
		return "int64"
	case float64:
		return "float64"
	case []any:
		return "slice"
	case *Obj:
		return "map"
	case time.Time:
		return "struct"
	}
	return "invalid"
}

// newPacks gives an empty Packs of the file <shown>.
func newPacks(shown string) *Packs {
	return &Packs{Shown: shown, Required: map[string]bool{}, Descriptions: map[string]string{}, Labels: map[string]*Obj{}}
}

// ReadPacks reads the packs file. A missing file gives no pack. It returns the
// message `cannot read <shown>` (code 2) when the file does not parse.
func (s Source) ReadPacks() (*Packs, error) {
	p := newPacks(s.PacksShown())
	file := s.PacksFile()
	st, err := os.Stat(file)
	if err != nil || !st.Mode().IsRegular() {
		return p, nil
	}
	bad := readErr("cannot read %s", p.Shown)
	root, err := readTOML(file)
	if err != nil {
		return nil, bad
	}
	if root.Has("pack") {
		packs, ok := root.Get("pack").(*Obj)
		if !ok {
			return nil, bad
		}
		for _, name := range packs.Keys() {
			table, ok := packs.Get(name).(*Obj)
			if !ok {
				return nil, bad
			}
			p.add(name, table)
		}
	}
	order, err := scanOrder(file)
	if err != nil {
		return nil, bad
	}
	for _, o := range order {
		// The labels are not a member, also in the form labels.<key> = {}.
		if o.Key != LabelsKey && !strings.HasPrefix(o.Key, LabelsKey+".") {
			p.Order = append(p.Order, o)
		}
	}
	sort.Strings(p.Names)
	return p, nil
}

// add adds the table <table> of the pack <name>, without the order of its
// members. An own pack has no required member.
func (p *Packs) add(name string, table *Obj) {
	own := p.Catalog != nil
	p.Names = append(p.Names, name)
	p.Labels[name] = NewObj()
	for _, key := range table.Keys() {
		v := table.Get(key)
		if key == DescriptionKey {
			if d, ok := v.(string); ok {
				p.Descriptions[name] = d
			} else {
				p.BadDescriptions = append(p.BadDescriptions, name)
			}
			continue
		}
		e, ok := v.(*Obj)
		if !ok {
			p.Bad = append(p.Bad, BadValue{name, key, kindOf(v)})
			continue
		}
		if key == LabelsKey {
			p.Labels[name] = e
			continue
		}
		// Each member is a default: its table is {}, the values of
		// the tool, or { required = true } in the pack base.
		state := ""
		var vals *Obj
		if e.Has("required") && !own {
			r := e.Get("required")
			if b, ok := r.(bool); ok {
				p.Required[name+"/"+key] = b
			} else {
				state = "bad:required " + kindOf(r)
			}
		}
		for _, ek := range e.Keys() {
			switch {
			case ek == "required" && !own:
			case ek == "required" || !valueOK(name, key, ek):
				state = "bad:key " + ek
			default:
				if vals == nil {
					vals = NewObj()
				}
				vals.Set(ek, e.Get(ek))
			}
		}
		p.Members = append(p.Members, Member{name, key, state, vals})
	}
}

// ReadOwnFile reads the file <file> of the own packs of a repository, shown
// as <shown>. A missing file is an empty table. A file that does not parse, or
// whose key pack is not a table, is code 2.
func ReadOwnFile(file, shown string) (*Obj, error) {
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return NewObj(), nil
	}
	raw, err := readTOML(file)
	if err != nil {
		return nil, readErr("cannot read %s: %s", shown, ShowText(err.Error()))
	}
	if _, ok := raw.Get("pack").(*Obj); raw.Has("pack") && !ok {
		return nil, readErr("cannot read %s: pack must be a table", shown)
	}
	return raw, nil
}

// ReadOwnPacks reads the own packs of a repository from <file>, shown as
// <shown>, and the other top-level keys of the file. <catalog> holds the packs
// of the clone. The members are in name order, and a member can be on more
// than one line. A pack that is not a table is in Bad with an empty key.
func ReadOwnPacks(file, shown string, catalog *Packs) (*Packs, []string, error) {
	p := newPacks(shown)
	p.Catalog = catalog
	raw, err := ReadOwnFile(file, shown)
	if err != nil {
		return nil, nil, err
	}
	var others []string
	for _, k := range raw.Keys() {
		if k != "pack" {
			others = append(others, k)
		}
	}
	if packs, ok := raw.Get("pack").(*Obj); ok {
		for _, name := range packs.Keys() {
			if table, ok := packs.Get(name).(*Obj); ok {
				p.add(name, table)
				continue
			}
			p.Names = append(p.Names, name)
			p.Bad = append(p.Bad, BadValue{Pack: name, Kind: kindOf(packs.Get(name))})
		}
	}
	for _, m := range p.Members {
		p.Order = append(p.Order, Order{m.Pack, m.Key})
	}
	return p, others, nil
}

var (
	reTableLine = regexp.MustCompile(`^[ \t]*\[`)
	rePackHead  = regexp.MustCompile(`^[ \t]*\[pack\.[^].]+\][ \t]*(#.*)?$`)
	reMemberRow = regexp.MustCompile(`^[ \t]*[^#= \t][^=]*=[ \t]*\{.*\}[ \t]*(#.*)?$`)
)

// bare removes each quote, as the awk function `bare` does.
func bare(s string) string {
	return strings.NewReplacer(`"`, "", `'`, "").Replace(s)
}

// scanOrder is the line scan of the bash engine: the members of the
// `[pack.<name>]` tables that are on one line, in file order.
func scanOrder(file string) ([]Order, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []Order
	name := ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if reTableLine.MatchString(line) {
			name = ""
			if rePackHead.MatchString(line) {
				n := strings.TrimLeft(line, " \t")
				n = strings.TrimPrefix(n, "[pack.")
				n = n[:strings.Index(n, "]")]
				name = bare(n)
			}
			continue
		}
		if name != "" && reMemberRow.MatchString(line) {
			key := strings.TrimLeft(line, " \t")
			key = strings.TrimRight(key[:strings.Index(key, "=")], " \t")
			out = append(out, Order{name, bare(key)})
		}
	}
	return out, sc.Err()
}
