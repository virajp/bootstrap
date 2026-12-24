package yqedit

import (
	"math"
	"strings"
	"time"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// EditKind tells what an edit of EditTOML changes at its path.
type EditKind int

const (
	EditSet    EditKind = iota // sets the key
	EditAdd                    // adds items at the end of the list
	EditDelete                 // removes the key
	EditPrune                  // removes the key, and each table above it that is then empty
	EditTable                  // adds an empty table when the file has none there
)

// showPath gives the key <path> for a message.
func showPath(path []string) string {
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = source.ShowName(p)
	}
	return strings.Join(parts, ".")
}

// onlyEdit tells if the edit <kind> at <path> is the only difference between
// the TOML values <before> and <after>. It changes both.
func onlyEdit(before, after map[string]any, kind EditKind, path []string) bool {
	b, had := cut(before, path)
	a, has := cut(after, path)
	if has != (kind != EditDelete && kind != EditPrune) {
		return false
	}
	switch kind {
	case EditAdd:
		old, isOld := list(b)
		cur, isCur := list(a)
		if had && (!isOld || !isCur || len(cur) < len(old) || !sameTOML(old, cur[:len(old)])) {
			return false
		}
	case EditTable:
		if had && !sameTOML(b, a) {
			return false
		}
	}
	// A table above the key can come or go with it, but only an empty one.
	for n := len(path) - 1; n > 0; n-- {
		b, had := cut(before, path[:n])
		a, has := cut(after, path[:n])
		if had && has {
			put(before, path[:n], b)
			put(after, path[:n], a)
			break
		}
		if had && (kind != EditPrune || !emptyTable(b)) || has && !emptyTable(a) {
			return false
		}
	}
	return sameTOML(before, after)
}

// cut removes the key <path> from the table <m>, and gives its value.
func cut(m map[string]any, path []string) (any, bool) {
	for _, k := range path[:len(path)-1] {
		m, _ = m[k].(map[string]any)
	}
	last := path[len(path)-1]
	v, ok := m[last]
	delete(m, last)
	return v, ok
}

// put is the inverse of cut.
func put(m map[string]any, path []string, v any) {
	for _, k := range path[:len(path)-1] {
		m = m[k].(map[string]any)
	}
	m[path[len(path)-1]] = v
}

func emptyTable(v any) bool {
	m, ok := v.(map[string]any)
	return ok && len(m) == 0
}

// list gives a list or an array of tables of a TOML file as a list.
func list(v any) ([]any, bool) {
	if t, ok := v.([]map[string]any); ok {
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = e
		}
		return out, true
	}
	l, ok := v.([]any)
	return l, ok
}

// sameTOML tells if two values of a TOML file are equal, with the same type.
// An array of tables is equal to a list of inline tables.
func sameTOML(a, b any) bool {
	if x, ok := list(a); ok {
		y, ok := list(b)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !sameTOML(x[i], y[i]) {
				return false
			}
		}
		return true
	}
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, v := range x {
			if w, ok := y[k]; !ok || !sameTOML(v, w) {
				return false
			}
		}
		return true
	case time.Time:
		// The name of the location tells a local date or time.
		y, ok := b.(time.Time)
		return ok && x.Equal(y) && x.Location().String() == y.Location().String()
	case float64:
		y, ok := b.(float64)
		return ok && (x == y || math.IsNaN(x) && math.IsNaN(y))
	}
	return a == b
}
