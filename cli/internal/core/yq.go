package core

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tomledit"
)

// The one place that writes a text into an expression of EditTOML. yq has no
// raw string: it reads each string literal as an expression, and evaluates a
// "\(...)" in it, which can read a file or an environment variable, and can
// change another key.

// edit is one edit of the values file: a yq expression, and the same edit with
// the line editor, which gives false for a form that it does not edit.
type edit struct {
	expr string
	line func([]byte) ([]byte, bool)
}

// setEdit sets the key at <path> to <v>.
func setEdit(v any, path ...string) edit {
	expr := YQPath(path...) + " = " + YQ(v)
	return edit{expr, func(in []byte) ([]byte, bool) { return tomledit.Set(in, path, v) }}
}

// addEdit adds <items> at the end of the list at <path>.
func addEdit(items []any, path ...string) edit {
	expr := YQPath(path...) + " += " + YQ(items)
	return edit{expr, func(in []byte) ([]byte, bool) { return tomledit.Append(in, path, items) }}
}

// delEdit removes the key at <path>.
func delEdit(path ...string) edit {
	return edit{"del(" + YQPath(path...) + ")", func(in []byte) ([]byte, bool) { return tomledit.Delete(in, path, false) }}
}

// pruneEdit removes the table at <path> when it is empty.
func pruneEdit(path ...string) edit {
	return edit{"del(" + YQPath(path...) + " | select(length == 0))", func(in []byte) ([]byte, bool) {
		raw := map[string]any{}
		if _, err := toml.Decode(string(in), &raw); err != nil {
			return nil, false
		}
		var v any = raw
		for _, k := range path {
			t, _ := v.(map[string]any)
			v = t[k]
		}
		if t, ok := v.(map[string]any); !ok || len(t) > 0 {
			return in, true
		}
		return tomledit.Delete(in, path, false)
	}}
}

// tableEdit adds an empty table <path>, next to the other tables of its first
// key, when the file has no table there.
func tableEdit(path ...string) edit {
	at := YQPath(path...)
	return edit{at + " = (" + at + " // {})", func(in []byte) ([]byte, bool) { return tomledit.EnsureTable(in, path) }}
}

// edit applies <edits> to p.Next.
func (p *PlanResult) edit(edits []edit) error {
	next, err := applyEdits(p.Next, edits)
	if err == nil {
		p.Next = next
	}
	return err
}

// applyEdits applies <edits> to the TOML text <in>, one by one, with the line
// editor. yq writes the whole file again and does not keep each comment, so it
// does only an edit that the line editor refuses, or that gives no valid TOML.
func applyEdits(in []byte, edits []edit) ([]byte, error) {
	for _, e := range edits {
		if next, ok := e.line(in); ok {
			var raw map[string]any
			if _, err := toml.Decode(string(next), &raw); err == nil {
				in = next
				continue
			}
		}
		next, err := EditTOML(in, []string{e.expr})
		if err != nil {
			return nil, err
		}
		in = next
	}
	return in, nil
}

// yqText gives <s> as a string literal that yq reads as <s> exactly. yq reads
// a literal two times. The lexer makes one backslash of two, but keeps the
// two before a "(", and it knows no \u escape. The interpolation then makes
// one backslash of two again, and evaluates a "\(". So each backslash of <s>
// is four, and the last one before a "(" is two.
func yqText(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && i+1 < len(s) && s[i+1] == '(':
			b.WriteString(`\\`)
		case s[i] == '\\':
			b.WriteString(`\\\\`)
		case s[i] == '"':
			b.WriteString(`\"`)
		default:
			b.WriteByte(s[i])
		}
	}
	b.WriteByte('"')
	return b.String()
}

// badKey tells if yq reads the key <k> as a pattern or as a merge key.
func badKey(k string) bool { return k == "<<" || strings.ContainsAny(k, "*?") }

// badKeyIn gives the first key of the value <v>, at any depth and in sorted
// order, that yq does not read as a key.
func badKeyIn(v any) (string, bool) {
	switch x := v.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(x)) {
			if badKey(k) {
				return k, true
			}
			if b, bad := badKeyIn(x[k]); bad {
				return b, true
			}
		}
	case []map[string]any:
		for _, e := range x {
			if b, bad := badKeyIn(e); bad {
				return b, true
			}
		}
	case []any:
		for _, e := range x {
			if b, bad := badKeyIn(e); bad {
				return b, true
			}
		}
	}
	return "", false
}

func badKeyText(k string) string {
	return "cannot change the key " + source.ShowText(source.JSON(k)) + " in this form of the file - change it in the file"
}

// yqBadKey is a yq expression that stops the edit with an error that names the
// key <k>.
func yqBadKey(k string) string { return "error(" + yqText(badKeyText(k)) + ")" }

// YQ gives the value <v> of a TOML or JSON file as a yq expression that gives
// <v> exactly.
func YQ(v any) string {
	switch x := v.(type) {
	case string:
		return yqText(x)
	case []string:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = yqText(e)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = YQ(e)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case json.Number:
		return x.String()
	case map[string]any:
		return YQ(source.FromMap(x))
	case *source.Obj:
		parts := make([]string, len(x.Keys()))
		for i, k := range x.Keys() {
			if k == "<<" {
				return yqBadKey(k) // yq reads it as a merge key, and loses it.
			}
			parts[i] = yqText(k) + ":" + YQ(x.Get(k))
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	return source.JSON(v)
}

// YQPath gives the yq path of the keys <path>. yq reads a "*" and a "?" of a
// key as a pattern, also in a quoted key, so an edit of such a key could change
// other keys. The path then stops the edit.
func YQPath(path ...string) string {
	b := "."
	for _, p := range path {
		if badKey(p) {
			b += "[" + yqBadKey(p) + "]"
			continue
		}
		b += "[" + yqText(p) + "]"
	}
	return b
}

var (
	// reTOMLToken is a string or a comment of the TOML that yq writes: each
	// string is a basic string on one line.
	reTOMLToken = regexp.MustCompile(`"(?:[^"\\\n]|\\.)*"|#[^\n]*`)
	reGoEscape  = regexp.MustCompile(`\\(?:x[0-9a-f]{2}|.)`)
)

// tomlEscapes changes the escapes of Go that yq writes into its TOML text
// <out>, and that TOML 1.0 does not have, for example \x1b, to \u escapes.
func tomlEscapes(out string) string {
	return reTOMLToken.ReplaceAllStringFunc(out, func(t string) string {
		if t[0] == '#' {
			return t
		}
		return reGoEscape.ReplaceAllStringFunc(t, func(e string) string {
			switch e[1] {
			case 'a':
				return `\u0007`
			case 'v':
				return `\u000b`
			case 'x':
				return `\u00` + e[2:]
			}
			return e
		})
	})
}
