package source

import (
	"regexp"
	"strings"
)

// whenItemRe is the <item> of a condition <path>:<item>: a literal item, or
// one whole {name} part of the `each` path of the entry.
var whenItemRe = regexp.MustCompile(`^(?:[a-z0-9][a-z0-9-]*|\{[a-z][a-z0-9_]*\})$`)

// whenCond is one condition of `when`.
type whenCond struct {
	neg     bool // A ! at the start.
	path    string
	item    string // The item after the first colon.
	hasItem bool
}

// parseCond cuts the condition <c> at its first colon.
func parseCond(c string) whenCond {
	var w whenCond
	c, w.neg = strings.CutPrefix(c, "!")
	w.path, w.item, w.hasItem = strings.Cut(c, ":")
	return w
}

// When tells if an entry with the `when` conditions <conds> applies: each
// condition is true in <all>, the values of all the tools by tool name. A
// condition <path> is true when the value at that path is true, and
// <path>:<item> when the value is a list that holds the string <item>. A ! at
// the start negates it. No condition always applies. An <item> {name} is the
// name of <vars>, the Vars of an expanded file. Without <vars>, a condition
// with a {name} is not tested: the caller tests it after Expand.
func When(all *Obj, conds []string, vars map[string]any) bool {
	for _, c := range conds {
		w := parseCond(c)
		if names := EachVars(w.item); len(names) > 0 {
			if vars == nil {
				continue
			}
			w.item, _ = vars[names[0]].(string)
		}
		v := valueAt(all, w.path)
		is := false
		if w.hasItem {
			l, _ := v.([]any)
			for _, e := range l {
				if s, ok := e.(string); ok && s == w.item {
					is = true
				}
			}
		} else {
			is, _ = v.(bool)
		}
		if is == w.neg {
			return false
		}
	}
	return true
}

// valueAt gives the value at the dotted <path> of <o>, or nil.
func valueAt(o *Obj, path string) any {
	var v any = o
	for _, k := range strings.Split(path, ".") {
		o, ok := v.(*Obj)
		if !ok || o == nil {
			return nil
		}
		v = o.Get(k)
	}
	return v
}
