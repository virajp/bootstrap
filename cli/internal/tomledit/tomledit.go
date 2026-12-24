// Package tomledit changes keys and tables of a TOML file and keeps each
// other line as it is: the comments, the blank lines, the order and the
// layout of the values. A new value has the layout of dprint, for example
// `[ "a", "b" ]`, and a new key goes to its sorted place in its group, as the
// sortKeys of dprint puts it.
//
// The editor knows `[table]` headers, `key = value` lines (also a value on
// more than one line), dotted keys (`a.b = 1`) and quoted keys with dots or
// slashes (`"a/b.c" = 1`). An inline table on the path of the change is
// written again as one inline table, with its keys sorted; the comment after
// it stays. For each other form, an array of tables (`[[x]]`), a dotted key
// that a change would turn into a `[table]`, a value inside an array, or a
// date or a time in the inline table, it gives ok false, and the caller uses
// another method.
package tomledit

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
)

type kind int

const (
	blank kind = iota
	comment
	header
	keyval
)

// stmt is one statement of the file: lines first to last.
type stmt struct {
	kind        kind
	first, last int
	path        []string // the table of a header, or the table of a key
	key         string   // the key of a keyval, unquoted
	hdr         []string // the table of the header above a keyval
	keyText     string   // the key of a keyval as the file writes it
	dotted      bool     // a keyval with a dotted key: path is hdr and its parts
}

type doc struct {
	lines []string // without the newline at the end of the file
	stmts []stmt
}

var bareKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// parse splits <src> into statements. ok is false for a form that the
// editor does not edit.
func parse(src []byte) (*doc, bool) {
	text := strings.TrimSuffix(string(src), "\n")
	d := &doc{}
	if text != "" {
		d.lines = strings.Split(text, "\n")
	}
	var table []string
	for i := 0; i < len(d.lines); i++ {
		t := strings.TrimSpace(d.lines[i])
		switch {
		case t == "":
			d.stmts = append(d.stmts, stmt{kind: blank, first: i, last: i})
		case strings.HasPrefix(t, "#"):
			d.stmts = append(d.stmts, stmt{kind: comment, first: i, last: i})
		case strings.HasPrefix(t, "[["):
			return nil, false
		case strings.HasPrefix(t, "["):
			p, ok := parseHeader(t)
			if !ok {
				return nil, false
			}
			table = p
			d.stmts = append(d.stmts, stmt{kind: header, first: i, last: i, path: p})
		default:
			parts, keyText, rest, ok := parseKeyPath(t)
			if !ok {
				return nil, false
			}
			last, ok := valueEnd(d.lines, i, rest)
			if !ok {
				return nil, false
			}
			path := append(append([]string{}, table...), parts[:len(parts)-1]...)
			d.stmts = append(d.stmts, stmt{
				kind: keyval, first: i, last: last, path: path, key: parts[len(parts)-1],
				hdr: table, keyText: keyText, dotted: len(parts) > 1,
			})
			i = last
		}
	}
	return d, true
}

// parseKeyPath reads `key =` or `a.b."c" =` at the start of <t>. It gives
// the parts of the key, the key as <t> writes it, and the text after `=`.
func parseKeyPath(t string) ([]string, string, string, bool) {
	var parts []string
	rest := t
	for {
		key, r, ok := readKey(rest)
		if !ok {
			return nil, "", "", false
		}
		parts = append(parts, key)
		r = strings.TrimLeft(r, " \t")
		switch {
		case strings.HasPrefix(r, "."):
			rest = strings.TrimLeft(r[1:], " \t")
		case strings.HasPrefix(r, "="):
			keyText := strings.TrimRight(t[:len(t)-len(r)], " \t")
			return parts, keyText, r[1:], true
		default:
			return nil, "", "", false
		}
	}
}

// readKey reads one bare or quoted key at the start of <t>.
func readKey(t string) (string, string, bool) {
	switch {
	case strings.HasPrefix(t, `"`):
		end := 1
		for end < len(t) && t[end] != '"' {
			if t[end] == '\\' {
				end++
			}
			end++
		}
		if end >= len(t) {
			return "", "", false
		}
		k, err := strconv.Unquote(t[:end+1])
		if err != nil {
			return "", "", false
		}
		return k, t[end+1:], true
	case strings.HasPrefix(t, "'"):
		end := strings.Index(t[1:], "'")
		if end < 0 {
			return "", "", false
		}
		return t[1 : end+1], t[end+2:], true
	}
	n := 0
	for n < len(t) && (t[n] == '_' || t[n] == '-' || t[n] >= '0' && t[n] <= '9' || t[n] >= 'a' && t[n] <= 'z' || t[n] >= 'A' && t[n] <= 'Z') {
		n++
	}
	if n == 0 {
		return "", "", false
	}
	return t[:n], t[n:], true
}

// parseHeader reads `[a.b."c"]`, with an optional comment after it.
func parseHeader(t string) ([]string, bool) {
	rest := strings.TrimLeft(t[1:], " \t")
	var path []string
	for {
		k, r, ok := readKey(rest)
		if !ok {
			return nil, false
		}
		path = append(path, k)
		r = strings.TrimLeft(r, " \t")
		switch {
		case strings.HasPrefix(r, "."):
			rest = strings.TrimLeft(r[1:], " \t")
		case strings.HasPrefix(r, "]"):
			tail := strings.TrimSpace(r[1:])
			return path, tail == "" || strings.HasPrefix(tail, "#")
		default:
			return nil, false
		}
	}
}

// valueEnd finds the last line of a value that starts with <rest> on line
// <i>: an array or a string can go on over more lines.
func valueEnd(lines []string, i int, rest string) (int, bool) {
	depth := 0
	inStr := ""
	text := rest
	for {
		for j := 0; j < len(text); j++ {
			c := text[j]
			if inStr != "" {
				switch {
				case inStr == `"` && c == '\\', inStr == `"""` && c == '\\':
					j++
				case strings.HasPrefix(text[j:], inStr):
					j += len(inStr) - 1
					inStr = ""
				}
				continue
			}
			switch {
			case c == '#':
				j = len(text)
			case strings.HasPrefix(text[j:], `"""`), strings.HasPrefix(text[j:], `'''`):
				inStr = text[j : j+3]
				j += 2
			case c == '"' || c == '\'':
				inStr = string(c)
			case c == '[' || c == '{':
				depth++
			case c == ']' || c == '}':
				depth--
			}
		}
		if inStr == `"` || inStr == "'" {
			return 0, false
		}
		if depth <= 0 && inStr == "" {
			return i, true
		}
		i++
		if i >= len(lines) {
			return 0, false
		}
		text = lines[i]
	}
}

func hasPrefix(p, pre []string) bool {
	if len(p) < len(pre) {
		return false
	}
	for i := range pre {
		if p[i] != pre[i] {
			return false
		}
	}
	return true
}

func equal(a, b []string) bool { return len(a) == len(b) && hasPrefix(a, b) }

// section gives the index of the header of <table>, or -1. The top level,
// an empty <table>, has no header and gives -1 too.
func (d *doc) section(table []string) int {
	for i, s := range d.stmts {
		if s.kind == header && equal(s.path, table) {
			return i
		}
	}
	return -1
}

// regionEnd gives the index of the first statement after the region of the
// header at <h>: the next header.
func (d *doc) regionEnd(h int) int {
	for i := h + 1; i < len(d.stmts); i++ {
		if d.stmts[i].kind == header {
			return i
		}
	}
	return len(d.stmts)
}

// gap gives the index of the comment or the key that comes after the header at
// <h> and one or more blank lines, or -1.
func (d *doc) gap(h int) int {
	i := h + 1
	for i < len(d.stmts) && d.stmts[i].kind == blank {
		i++
	}
	if d.stmts[h].kind != header || i == h+1 || i == len(d.stmts) || d.stmts[i].kind == header {
		return -1
	}
	return i
}

// out gives the text of <lines>, the lines of <d> after an edit. dprint keeps
// no blank line between a header and the comment or the key below it, so the
// blank lines of a gap that the edit made go. A gap that the file had stays.
func (d *doc) out(lines []string) []byte {
	if len(lines) == 0 {
		return nil
	}
	had := map[[2]string]bool{}
	for h := range d.stmts {
		if i := d.gap(h); i >= 0 {
			had[[2]string{d.lines[d.stmts[h].first], d.lines[d.stmts[i].first]}] = true
		}
	}
	if n, ok := parse([]byte(strings.Join(lines, "\n") + "\n")); ok {
		for h := len(n.stmts) - 1; h >= 0; h-- {
			if i := n.gap(h); i >= 0 && !had[[2]string{n.lines[n.stmts[h].first], n.lines[n.stmts[i].first]}] {
				lines = splice(lines, n.stmts[h].last+1, n.stmts[i].first, nil)
			}
		}
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// splice gives the lines with lines[from:to] replaced by <with>.
func splice(lines []string, from, to int, with []string) []string {
	out := append([]string{}, lines[:from]...)
	out = append(out, with...)
	return append(out, lines[to:]...)
}

// Set sets the key at <path> to <value>, a value of encoding/json (with
// json.Number for a number). A map value becomes a table, or an inline table
// when the file has a key at the path. ok is false for a form that the
// editor does not edit; out is then nil.
func Set(src []byte, path []string, value any) ([]byte, bool) {
	d, ok := parse(src)
	if !ok || len(path) == 0 {
		return nil, false
	}
	if i := d.inlineAt(path); i >= 0 {
		return d.editInline(src, i, path, func(m map[string]any, sub []string) (bool, bool) {
			for _, k := range sub[:len(sub)-1] {
				next, has := m[k]
				if !has {
					next = map[string]any{}
					m[k] = next
				}
				if m, ok = next.(map[string]any); !ok {
					return false, false
				}
			}
			m[sub[len(sub)-1]] = value
			return true, true
		})
	}
	if m, isMap := value.(map[string]any); isMap {
		if k := d.keyAt(path); k >= 0 {
			text, ok := render(m)
			if !ok {
				return nil, false
			}
			return d.out(d.replaceValue(k, text)), true
		}
		if d.dottedBelow(path) {
			return nil, false // a dotted key outside the table: not this editor
		}
		block, ok := renderTable(path, m)
		if !ok {
			return nil, false
		}
		return d.setTable(path, block), true
	}
	text, ok := render(value)
	if !ok {
		return nil, false
	}
	table, key := path[:len(path)-1], path[len(path)-1]
	for _, s := range d.stmts {
		if s.kind == header && equal(s.path, path) {
			return nil, false // a table becomes a value: not this editor
		}
	}
	if k := d.keyAt(path); k >= 0 {
		return d.out(d.replaceValue(k, text)), true
	}
	if d.dottedBelow(path) {
		return nil, false // a table of dotted keys becomes a value: not this editor
	}
	if d.section(table) < 0 {
		if j := d.dottedTable(table); j >= 0 {
			// A table of dotted keys gets one more dotted key, after its last.
			s := d.stmts[j]
			line := indentOf(d.lines[s.first]) + headerPath(path[len(s.hdr):]) + " = " + text
			return d.out(splice(d.lines, s.last+1, s.last+1, []string{line})), true
		}
	}
	return d.out(d.insertKey(table, key, quoteKey(key)+" = "+text)), true
}

// Append adds <items>, values as Set takes them, at the end of the list at
// <path>, and keeps each other byte. In a list on more lines, each item gets
// its own line before the "]". An inline table that holds the list is written
// again, on one line. ok is false when the file has no list at the path, for a
// form that the editor does not edit, and when the result does not read as the
// old values and the items.
func Append(src []byte, path []string, items []any) ([]byte, bool) {
	d, ok := parse(src)
	if !ok {
		return nil, false
	}
	if i := d.inlineAt(path); i >= 0 {
		return d.editInline(src, i, path, func(m map[string]any, sub []string) (bool, bool) {
			for ; len(sub) > 1; sub = sub[1:] {
				if m, ok = m[sub[0]].(map[string]any); !ok {
					return false, false
				}
			}
			l, ok := m[sub[0]].([]any)
			if !ok {
				return false, false
			}
			m[sub[0]] = append(l, items...)
			return len(items) > 0, true
		})
	}
	k := d.keyAt(path)
	if k < 0 {
		return nil, false
	}
	texts := make([]string, len(items))
	for i, e := range items {
		if texts[i], ok = render(e); !ok {
			return nil, false
		}
	}
	if len(items) == 0 {
		return src, true
	}
	start := 0
	for _, l := range d.lines[:d.stmts[k].first] {
		start += len(l) + 1
	}
	// The value ends the text of its lines, without the spaces of the first.
	start += len(strings.TrimRightFunc(d.lines[d.stmts[k].first], unicode.IsSpace))
	_, _, rest, _ := parseKeyPath(strings.TrimSpace(d.lines[d.stmts[k].first]))
	start -= len(rest)
	text := string(src[start:])
	last, end, ok := listEnd(text)
	if !ok {
		return nil, false
	}
	empty, comma := text[last-1] == '[' && strings.TrimSpace(text[:last]) == "[", text[last-1] == ','
	first, tail := ",", "" // The text after the last item, and after the last new item.
	if empty || comma {
		first = ""
	}
	if comma {
		tail = ","
	}
	between, add := text[last:end], ""
	if n := strings.LastIndex(between, "\n"); n < 0 {
		add = first + " " + strings.Join(texts, ", ") + tail
		if empty && between == "" {
			add += " "
		}
		add += between
	} else {
		nl := "\n"
		if strings.HasSuffix(between[:n], "\r") {
			nl = "\r\n"
		}
		if empty {
			tail = ","
		}
		// The indent of the first line below the "[" that is not blank.
		indent := between[n+1:] + "  "
		for _, l := range strings.Split(text[:last+n], "\n")[1:] {
			if strings.TrimSpace(l) != "" {
				indent = indentOf(l)
				break
			}
		}
		add = first + between[:n+1] + indent + strings.Join(texts, ","+nl+indent) + tail + nl + between[n+1:]
	}
	out := []byte(string(src[:start]) + text[:last] + add + text[end:])
	return out, appended(src, out, path, texts)
}

// listEnd reads the list at the start of <text>. It gives the offset after its
// last item or comma, or after its "[", and the offset of its "]".
func listEnd(text string) (last, end int, ok bool) {
	depth, inStr := 0, ""
	for j := 0; j < len(text); j++ {
		c := text[j]
		if inStr != "" {
			switch {
			case inStr[0] == '"' && c == '\\':
				j++
			case strings.HasPrefix(text[j:], inStr):
				j += len(inStr) - 1
				inStr = ""
			}
			last = j + 1
			continue
		}
		switch {
		case c == '#':
			n := strings.IndexByte(text[j:], '\n')
			if n < 0 {
				return 0, 0, false
			}
			j += n
			continue
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			continue
		case depth == 0 && c != '[':
			return 0, 0, false // not a list
		case strings.HasPrefix(text[j:], `"""`), strings.HasPrefix(text[j:], `'''`):
			inStr = text[j : j+3]
			j += 2
		case c == '"' || c == '\'':
			inStr = string(c)
		case c == '[' || c == '{':
			depth++
		case c == ']' || c == '}':
			if depth--; depth == 0 {
				return last, j, true
			}
		}
		last = j + 1
	}
	return 0, 0, false
}

// appended tells if the TOML text <out> reads as <src> with the values <texts>
// at the end of the list at <path>.
func appended(src, out []byte, path, texts []string) bool {
	var want, got, add map[string]any
	for text, to := range map[string]*map[string]any{
		string(src): &want, string(out): &got, "v = [" + strings.Join(texts, ", ") + "]": &add,
	} {
		if _, err := toml.Decode(text, to); err != nil {
			return false
		}
	}
	m := want
	for _, k := range path[:len(path)-1] {
		m, _ = m[k].(map[string]any)
	}
	old, isList := m[path[len(path)-1]].([]any)
	more, isMore := add["v"].([]any)
	if !isList || !isMore {
		return false
	}
	m[path[len(path)-1]] = append(old, more...)
	return reflect.DeepEqual(want, got)
}

// keyAt gives the index of the keyval at <path>, or -1.
func (d *doc) keyAt(path []string) int {
	for i, s := range d.stmts {
		if s.kind == keyval && equal(full(s), path) {
			return i
		}
	}
	return -1
}

// inlineAt gives the index of the keyval whose value holds <path>: a key
// above <path>, or -1.
func (d *doc) inlineAt(path []string) int {
	for i, s := range d.stmts {
		if f := full(s); s.kind == keyval && len(f) < len(path) && hasPrefix(path, f) {
			return i
		}
	}
	return -1
}

// dottedTable gives the index of the last dotted key that makes <table> a
// table below its header, or -1.
func (d *doc) dottedTable(table []string) int {
	at := -1
	for i, s := range d.stmts {
		if s.kind == keyval && s.dotted && len(table) > len(s.hdr) && hasPrefix(table, s.hdr) && hasPrefix(s.path, table) {
			at = i
		}
	}
	return at
}

// dottedBelow tells if a dotted key outside the tables of <path> makes
// <path>, or a table below it, a table.
func (d *doc) dottedBelow(path []string) bool {
	for _, s := range d.stmts {
		if s.kind == keyval && s.dotted && hasPrefix(s.path, path) && !hasPrefix(s.hdr, path) {
			return true
		}
	}
	return false
}

func full(s stmt) []string { return append(append([]string{}, s.path...), s.key) }

func indentOf(line string) string { return line[:len(line)-len(strings.TrimLeft(line, " \t"))] }

// replaceValue gives the lines with the value of the keyval at <k> set to
// <text>. The key keeps its form, and a comment after the value stays.
func (d *doc) replaceValue(k int, text string) []string {
	s := d.stmts[k]
	line := indentOf(d.lines[s.first]) + s.keyText + " = " + text
	if c := d.comment(k); c != "" {
		line += " " + c
	}
	return splice(d.lines, s.first, s.last+1, []string{line})
}

// valueText gives the text of the value of the keyval at <k>, with its
// lines.
func (d *doc) valueText(k int) string {
	s := d.stmts[k]
	_, _, rest, _ := parseKeyPath(strings.TrimSpace(d.lines[s.first]))
	return strings.Join(append([]string{rest}, d.lines[s.first+1:s.last+1]...), "\n")
}

// comment gives the comment after the value of the keyval at <k>, on its
// last line, or "".
func (d *doc) comment(k int) string {
	inStr, found := "", ""
	for _, text := range strings.Split(d.valueText(k), "\n") {
		found = ""
		for j := 0; j < len(text); j++ {
			c := text[j]
			if inStr != "" {
				switch {
				case inStr == `"` && c == '\\', inStr == `"""` && c == '\\':
					j++
				case strings.HasPrefix(text[j:], inStr):
					j += len(inStr) - 1
					inStr = ""
				}
				continue
			}
			switch {
			case c == '#':
				found = strings.TrimRight(text[j:], " \t")
				j = len(text)
			case strings.HasPrefix(text[j:], `"""`), strings.HasPrefix(text[j:], `'''`):
				inStr = text[j : j+3]
				j += 2
			case c == '"' || c == '\'':
				inStr = string(c)
			}
		}
	}
	return found
}

// editInline changes the inline table of the keyval at <k>, which holds
// <path>: <op> gets the table and the parts of <path> below the key, and
// gives whether it changed the table and ok. The table is written again as
// one inline table.
func (d *doc) editInline(src []byte, k int, path []string, op func(map[string]any, []string) (bool, bool)) ([]byte, bool) {
	var top map[string]any
	if _, err := toml.Decode("v = "+d.valueText(k), &top); err != nil {
		return nil, false
	}
	v, ok := fromTOML(top["v"])
	if !ok {
		return nil, false
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, false // a value inside an array: not this editor
	}
	changed, ok := op(m, path[len(full(d.stmts[k])):])
	if !ok {
		return nil, false
	}
	if !changed {
		return src, true
	}
	text, ok := render(m)
	if !ok {
		return nil, false
	}
	return d.out(d.replaceValue(k, text)), true
}

// fromTOML gives a value of BurntSushi/toml as a value of render: a float
// becomes a json.Number that keeps its point. A date or a time is not ok.
func fromTOML(v any) (any, bool) {
	switch x := v.(type) {
	case string, bool, int64:
		return x, true
	case float64:
		if math.IsInf(x, 0) || math.IsNaN(x) {
			return nil, false
		}
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return json.Number(strconv.FormatFloat(x, 'f', 1, 64)), true
		}
		return json.Number(strconv.FormatFloat(x, 'g', -1, 64)), true
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			c, ok := fromTOML(e)
			if !ok {
				return nil, false
			}
			out[k] = c
		}
		return out, true
	case []map[string]any:
		out := make([]any, len(x))
		for i, e := range x {
			c, ok := fromTOML(e)
			if !ok {
				return nil, false
			}
			out[i] = c
		}
		return out, true
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			c, ok := fromTOML(e)
			if !ok {
				return nil, false
			}
			out[i] = c
		}
		return out, true
	}
	return nil, false
}

// sortParts gives the parts of a key as dprint compares them to sort the keys
// of a group: the text of each part as the file writes it, without its quotes.
func sortParts(keyText string) []string {
	var parts []string
	for rest := keyText; ; {
		_, r, ok := readKey(rest)
		if !ok {
			return parts
		}
		part := rest[:len(rest)-len(r)]
		if part[0] == '"' || part[0] == '\'' {
			part = part[1 : len(part)-1]
		}
		parts = append(parts, part)
		rest = strings.TrimLeft(r, " \t.")
	}
}

// insertKey puts the new line of <key> into <table>: at its sorted place in
// the last group of keys of the table, or after the header when the table
// has no key. The comment directly above the key that follows stays with that
// key, but a comment at the top of the file is the header of the file, and the
// new line goes below it. A table that is not there goes at the end of the
// file.
func (d *doc) insertKey(table []string, key, line string) []string {
	start, end := 0, d.regionEnd(-1)
	if len(table) > 0 {
		h := d.section(table)
		if h < 0 {
			return d.appendBlock([]string{"[" + headerPath(table) + "]", line})
		}
		start, end = h+1, d.regionEnd(h)
	}
	last := -1
	for i := start; i < end; i++ {
		if d.stmts[i].kind == keyval {
			last = i
		}
	}
	if last < 0 {
		if len(table) > 0 {
			with := []string{line}
			if start < end && d.stmts[start].kind == comment {
				with = append(with, "") // The comment does not belong to the table.
			}
			return splice(d.lines, d.stmts[start-1].last+1, d.stmts[start-1].last+1, with)
		}
		// A top level with no key: the key goes before the first table, after
		// the comments at the top.
		at := 0
		for i := 0; i < end && d.stmts[i].kind == comment; i++ {
			at = d.stmts[i].last + 1
		}
		with := []string{line}
		if end < len(d.stmts) {
			with = append(with, "")
		}
		if at > 0 {
			with = append([]string{""}, with...)
		}
		return splice(d.lines, at, at, with)
	}
	first := last
	for first > start && (d.stmts[first-1].kind == keyval || d.stmts[first-1].kind == comment) {
		first--
	}
	for i := first; i <= last; i++ {
		if d.stmts[i].kind != keyval || slices.Compare(sortParts(d.stmts[i].keyText), sortParts(quoteKey(key))) <= 0 {
			continue
		}
		at := i
		for at > start && d.stmts[at-1].kind == comment {
			at--
		}
		if d.stmts[at].first == 0 {
			at = i
		}
		return splice(d.lines, d.stmts[at].first, d.stmts[at].first, []string{line})
	}
	at := d.stmts[last].last + 1
	return splice(d.lines, at, at, []string{line})
}

// appendBlock puts <block> at the end of the file, after one blank line.
func (d *doc) appendBlock(block []string) []string {
	lines := append([]string{}, d.lines...)
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) > 0 {
		lines = append(lines, "")
	}
	return append(lines, block...)
}

// setTable puts <block>, the lines of the table <path> and its sub-tables,
// at the place of the old table, or at the end of the file.
func (d *doc) setTable(path []string, block []string) []byte {
	var keep []string
	at := -1
	for i := 0; i < len(d.stmts); i++ {
		s := d.stmts[i]
		if s.kind == header && hasPrefix(s.path, path) {
			end := d.dropEnd(i, path)
			if at < 0 {
				at = len(keep)
				// The blank lines at the end of the old table stay after the new.
				trail := 0
				for j := end - 1; j > i && d.stmts[j].kind == blank; j-- {
					trail++
				}
				keep = append(keep, block...)
				if trail == 0 && d.stmts[end-1].kind == header && end < len(d.stmts) && d.stmts[end].kind == comment {
					trail = 1 // The comment below an empty table does not belong to it.
				}
				for ; trail > 0; trail-- {
					keep = append(keep, "")
				}
			}
			i = end - 1
			continue
		}
		keep = append(keep, d.lines[s.first:s.last+1]...)
	}
	if at < 0 {
		return d.out(d.appendBlock(block))
	}
	return d.out(trimEnd(keep))
}

// dropEnd gives the end of the lines that go with the header at <h> of the
// table <path> or of its sub-table: also each sub-table that comes directly
// after it. The comment directly above the next header stays, and so does each
// comment after the last key that a blank line separates from the table. In a
// table with no key, each comment stays.
func (d *doc) dropEnd(h int, path []string) int {
	end := d.regionEnd(h)
	for end < len(d.stmts) && hasPrefix(d.stmts[end].path, path) {
		end = d.regionEnd(end)
	}
	if end < len(d.stmts) {
		for d.stmts[end-1].kind == comment {
			end--
		}
	}
	last := end - 1
	for d.stmts[last].kind == blank || d.stmts[last].kind == comment {
		last--
	}
	for i := last + 1; i < end; i++ {
		if d.stmts[i].kind == comment && (d.stmts[i-1].kind == blank || d.stmts[last].kind == header) {
			return i
		}
	}
	return end
}

func trimEnd(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// Delete removes the key or the table at <path>. With <prune>, each table
// above it that is then empty goes too, down to the second level. ok is false
// for a form that the editor does not edit; out is then nil. A path that is
// not there gives <src>.
func Delete(src []byte, path []string, prune bool) ([]byte, bool) {
	d, ok := parse(src)
	if !ok || len(path) == 0 {
		return nil, false
	}
	if i := d.inlineAt(path); i >= 0 {
		at := full(d.stmts[i])
		emptied := false
		out, ok := d.editInline(src, i, path, func(m map[string]any, sub []string) (bool, bool) {
			chain := []map[string]any{m}
			for _, k := range sub[:len(sub)-1] {
				next, ok := m[k].(map[string]any)
				if !ok {
					return false, true // not there
				}
				m = next
				chain = append(chain, m)
			}
			if _, has := m[sub[len(sub)-1]]; !has {
				return false, true
			}
			delete(m, sub[len(sub)-1])
			for n := len(chain) - 1; prune && n > 0 && len(chain[n]) == 0; n-- {
				delete(chain[n-1], sub[n-1])
			}
			emptied = len(chain[0]) == 0
			return true, true
		})
		if ok && prune && emptied {
			// The inline table is empty: it goes, as an empty table goes.
			return Delete(out, at, prune)
		}
		return out, ok
	}
	lines, found := d.remove(path)
	if !found {
		return src, true
	}
	for n := len(path) - 1; prune && n > 0; n-- {
		next, _ := parse(d.out(lines))
		h := next.section(path[:n])
		if h < 0 {
			if next.dottedTable(path[:n]) >= 0 {
				break
			}
			continue
		}
		if !next.empty(h) {
			break
		}
		lines, _ = next.remove(path[:n])
	}
	return d.out(lines), true
}

// empty tells if the table of the header at <h> has no key and no sub-table.
func (d *doc) empty(h int) bool {
	for i := h + 1; i < d.regionEnd(h); i++ {
		if d.stmts[i].kind == keyval {
			return false
		}
	}
	for _, s := range d.stmts {
		if s.kind == header && len(s.path) > len(d.stmts[h].path) && hasPrefix(s.path, d.stmts[h].path) {
			return false
		}
	}
	return true
}

// remove gives the lines without the table <path> and its sub-tables, or
// without the key <path>.
func (d *doc) remove(path []string) ([]string, bool) {
	var keep []string
	found := false
	table, key := path[:len(path)-1], path[len(path)-1]
	for i := 0; i < len(d.stmts); i++ {
		s := d.stmts[i]
		switch {
		case s.kind == header && hasPrefix(s.path, path):
			found = true
			// A comment that stays, above or below the table, does not join the
			// lines above it: a later remove of that table would take it.
			above := len(keep)
			for j := i - 1; j >= 0 && d.stmts[j].kind == comment; j-- {
				above--
			}
			if above > 0 && above < len(keep) && strings.TrimSpace(keep[above-1]) != "" {
				keep = splice(keep, above, above, []string{""})
			}
			i = d.dropEnd(i, path) - 1
			if len(keep) > 0 && strings.TrimSpace(keep[len(keep)-1]) != "" && i+1 < len(d.stmts) && d.stmts[i+1].kind == comment {
				keep = append(keep, "")
			}
			continue
		case s.kind == keyval && (equal(s.path, table) && s.key == key || hasPrefix(s.path, path)):
			found = true
			// A key alone between two blank lines takes one of them with it.
			if len(keep) > 0 && strings.TrimSpace(keep[len(keep)-1]) == "" && i+1 < len(d.stmts) && d.stmts[i+1].kind == blank {
				i++
			}
			continue
		}
		keep = append(keep, d.lines[s.first:s.last+1]...)
	}
	return trimEnd(keep), found
}

// EnsureTable adds an empty table <path> when the file has no table on it:
// after the last table that starts with the first segment of <path>, or at
// the end of the file. A table of dotted keys or an inline table is a table
// too. ok is false for a form that the editor does not edit.
func EnsureTable(src []byte, path []string) ([]byte, bool) {
	d, ok := parse(src)
	if !ok || len(path) == 0 {
		return nil, false
	}
	if i := d.inlineAt(path); i >= 0 {
		return d.editInline(src, i, path, func(m map[string]any, sub []string) (bool, bool) {
			changed := false
			for _, k := range sub {
				next, has := m[k]
				if !has {
					next, changed = map[string]any{}, true
					m[k] = next
				}
				if m, ok = next.(map[string]any); !ok {
					return false, true // a value at the path: not a table, no change
				}
			}
			return changed, true
		})
	}
	after := -1
	for i, s := range d.stmts {
		if s.kind == keyval && (equal(full(s), path) || s.dotted && hasPrefix(s.path, path)) {
			return src, true // a value at the path, or a table of dotted keys: no change
		}
		if s.kind != header {
			continue
		}
		if hasPrefix(s.path, path) {
			return src, true
		}
		if s.path[0] == path[0] {
			after = i
		}
	}
	line := "[" + headerPath(path) + "]"
	if after < 0 {
		return d.out(d.appendBlock([]string{line})), true
	}
	end := d.regionEnd(after)
	if end == len(d.stmts) {
		return d.out(d.appendBlock([]string{line})), true
	}
	// The comment directly above the next header stays there. The loop stops at
	// the header <after>.
	for d.stmts[end-1].kind == comment {
		end--
	}
	if d.stmts[end].kind == comment && d.stmts[end-1].kind == keyval {
		// The comment can belong to the key above it: it does not move.
		return d.out(d.appendBlock([]string{line})), true
	}
	at, with := d.stmts[end].first, []string{line, ""}
	if d.stmts[end].kind == comment && d.stmts[end-1].kind == header {
		with = []string{"", line}
	}
	return d.out(splice(d.lines, at, at, with)), true
}

// renderTable gives the lines of the table <path> with the values of <m>:
// the keys in sorted order, then each sub-table after a blank line.
func renderTable(path []string, m map[string]any) ([]string, bool) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := []string{"[" + headerPath(path) + "]"}
	var subs []string
	for _, k := range keys {
		if _, ok := m[k].(map[string]any); ok {
			subs = append(subs, k)
			continue
		}
		text, ok := render(m[k])
		if !ok {
			return nil, false
		}
		out = append(out, quoteKey(k)+" = "+text)
	}
	for _, k := range subs {
		block, ok := renderTable(append(append([]string{}, path...), k), m[k].(map[string]any))
		if !ok {
			return nil, false
		}
		out = append(out, "")
		out = append(out, block...)
	}
	return out, true
}

// render gives the TOML text of a value, in the layout of dprint.
func render(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return quote(x), true
	case bool:
		return strconv.FormatBool(x), true
	case json.Number:
		return x.String(), true
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10), true
		}
		return strconv.FormatFloat(x, 'g', -1, 64), true
	case int:
		return strconv.Itoa(x), true
	case int64:
		return strconv.FormatInt(x, 10), true
	case []any:
		if len(x) == 0 {
			return "[]", true
		}
		parts := make([]string, len(x))
		for i, e := range x {
			t, ok := render(e)
			if !ok {
				return "", false
			}
			parts[i] = t
		}
		return "[ " + strings.Join(parts, ", ") + " ]", true
	case map[string]any:
		if len(x) == 0 {
			return "{}", true
		}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			t, ok := render(x[k])
			if !ok {
				return "", false
			}
			parts[i] = quoteKey(k) + " = " + t
		}
		return "{ " + strings.Join(parts, ", ") + " }", true
	}
	return "", false
}

// quote gives a TOML basic string.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\f':
			b.WriteString(`\f`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04X`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func quoteKey(k string) string {
	if bareKey.MatchString(k) {
		return k
	}
	return quote(k)
}

func headerPath(path []string) string {
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = quoteKey(p)
	}
	return strings.Join(parts, ".")
}

// Decode reads the JSON text <text> as a value for Set, with json.Number
// for a number. A text with more than one JSON value, or with other text
// after the value, does not decode.
func Decode(text string) (any, bool) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, false
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, false
	}
	return v, true
}
