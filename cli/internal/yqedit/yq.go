// Package yqedit edits a TOML file with the line editor of tomledit, and with
// yq for a form that the line editor refuses. It compares all the values after
// an edit with yq, so an edit never changes another value.
//
// Contract: docs/design/cli.md ("The layout of a values file").
package yqedit

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/format"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tomledit"
)

// This file is the one place that writes a text into an expression of EditTOML. yq has no
// raw string: it reads each string literal as an expression, and evaluates a
// "\(...)" in it, which can read a file or an environment variable, and can
// change another key.

// Edit is one edit of the values file: a yq expression, and the same edit with
// the line editor, which gives false for a form that it does not edit.
type Edit struct {
	kind EditKind
	path []string
	expr string
	line func([]byte) ([]byte, bool)
}

// SetEdit sets the key at <path> to <v>.
func SetEdit(v any, path ...string) Edit {
	expr := YQPath(path...) + " = " + YQ(v)
	return Edit{EditSet, path, expr, func(in []byte) ([]byte, bool) { return tomledit.Set(in, path, v) }}
}

// AddEdit adds <items> at the end of the list at <path>.
func AddEdit(items []any, path ...string) Edit {
	expr := YQPath(path...) + " += " + YQ(items)
	return Edit{EditAdd, path, expr, func(in []byte) ([]byte, bool) { return tomledit.Append(in, path, items) }}
}

// DelEdit removes the key at <path>.
func DelEdit(path ...string) Edit {
	return Edit{EditDelete, path, "del(" + YQPath(path...) + ")", func(in []byte) ([]byte, bool) { return tomledit.Delete(in, path, false) }}
}

// PruneEdit removes the table at <path> when it is empty.
func PruneEdit(path ...string) Edit {
	return Edit{EditDelete, path, "del(" + YQPath(path...) + " | select(length == 0))", func(in []byte) ([]byte, bool) {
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

// TableEdit adds an empty table <path>, next to the other tables of its first
// key, when the file has no table there.
func TableEdit(path ...string) Edit {
	at := YQPath(path...)
	return Edit{EditTable, path, at + " = (" + at + " // {})", func(in []byte) ([]byte, bool) { return tomledit.EnsureTable(in, path) }}
}

// Apply applies <edits> to the TOML text <in>, one by one, with the line
// editor. yq writes the whole file again and does not keep each comment, so it
// does only an edit that the line editor refuses, or that gives no valid TOML.
func Apply(in []byte, edits []Edit) ([]byte, error) {
	for _, e := range edits {
		if next, ok := e.line(in); ok {
			var raw map[string]any
			if _, err := toml.Decode(string(next), &raw); err == nil {
				in = next
				continue
			}
		}
		next, err := EditTOML(in, e.kind, e.path, e.expr)
		if err != nil {
			return nil, err
		}
		in = next
	}
	return in, nil
}

// EditTOML runs the yq expressions <exprs> on the TOML text <in>, so its
// comments stay. Together they are one edit of the kind <kind> at <path>. Each
// value and each key of an expression comes from YQ or YQPath. yq reads some
// keys of <in> as a pattern or as a merge key, and drops others, so a result
// that changes a value outside the edit stops with code 2.
func EditTOML(in []byte, kind EditKind, path []string, exprs ...string) ([]byte, error) {
	before := map[string]any{}
	if _, err := toml.Decode(string(in), &before); err != nil {
		return nil, fail.New(fail.Usage, "cannot change %s: the file is not valid TOML: %s - edit the file by hand", showPath(path), err)
	}
	dir, err := os.MkdirTemp("", "bootstrap-init.")
	if err != nil {
		return nil, fail.New(fail.Other, "cannot create a temp folder")
	}
	defer func() { _ = os.RemoveAll(dir) }()
	p := dir + "/values.toml"
	if err := os.WriteFile(p, in, 0o600); err != nil {
		return nil, fail.New(fail.Other, "cannot write a temp file")
	}
	out, stderr, err := format.YQ("-p", "toml", "-o", "toml", strings.Join(exprs, " | "), p)
	if err != nil {
		return nil, fail.New(fail.Usage, "cannot change the values file: %s", strings.TrimSpace(stderr))
	}
	out = format.TOMLEscapes(out)
	// yq drops the comments of a file that has no key: keep its first
	// comment lines.
	var head strings.Builder
	for _, line := range strings.SplitAfter(string(in), "\n") {
		if !strings.HasPrefix(line, "#") {
			break
		}
		head.WriteString(line)
	}
	// yq also drops the blank line that ends them, and bootstrap_commit
	// goes after the header comments only when a blank line ends them.
	if h := head.String(); h != "" {
		blank := strings.HasPrefix(strings.TrimLeft(string(in)[len(h):], " \t"), "\n")
		switch {
		case !strings.HasPrefix(out, h):
			out = h + "\n" + out
		case blank && !strings.HasPrefix(out[len(h):], "\n"):
			out = h + "\n" + out[len(h):]
		}
	}
	after := map[string]any{}
	if _, err := toml.Decode(out, &after); err != nil {
		return nil, fail.New(fail.Usage, "cannot change %s in this form of the file: the result is not valid TOML - edit the file by hand", showPath(path))
	}
	if !onlyEdit(before, after, kind, path) {
		return nil, fail.New(fail.Usage, "cannot change %s in this form of the file: another value would also change - edit the file by hand", showPath(path))
	}
	return []byte(out), nil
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
