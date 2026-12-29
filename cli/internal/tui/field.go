package tui

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tomledit"
)

// The types of a field that is not a question (D13): the text of a value, the
// value of a text, the choices and the errors. Nothing here knows a file. A text
// of the user is a value, so an empty text always means that the key is not set.
//
// A field refuses only a text that has no value of its type. core tells if the
// value is good, also if it is one of the [choices] (D36).

// fieldKind is the kind of a typed field.
type fieldKind int

const (
	textKind   fieldKind = iota // A string.
	boolKind                    // true or false.
	numberKind                  // An integer or a decimal number.
	listKind                    // A list, with a comma between the items.
	jsonKind                    // Each other value, as JSON.
)

// fieldType is the type of a field. choices are the values that ctrl+n and
// ctrl+p give: of the text, or of each item of a list.
type fieldType struct {
	kind    fieldKind
	choices []string
}

// boolChoices are the texts of a field of true or false.
var boolChoices = []string{"true", "false"}

// typeOf gives the type of the value <v>, also of a default. A value that is not
// there is a text.
func typeOf(v any) fieldType {
	switch v.(type) {
	case nil, string:
		return fieldType{kind: textKind}
	case bool:
		return fieldType{kind: boolKind, choices: boolChoices}
	case int64, float64:
		return fieldType{kind: numberKind}
	case []any:
		return fieldType{kind: listKind}
	}
	return fieldType{kind: jsonKind}
}

// label gives the type or the choices, for the line under the label of the field.
func (t fieldType) label() string {
	texts := make([]string, len(t.choices))
	for i, c := range t.choices {
		texts[i], _ = t.choiceText(c)
	}
	all := strings.Join(texts, ", ")
	switch {
	case t.kind == boolKind:
		return "true or false"
	case t.kind == numberKind:
		return "number"
	case t.kind == listKind && all != "":
		return "list of: " + all
	case t.kind == listKind:
		return "list"
	case t.kind == jsonKind:
		return "JSON"
	case all != "":
		return "one of: " + all
	}
	return "text"
}

// choiceText gives the text of the choice <c>, of the text or of an item of a list,
// and tells if the field can hold it: a list with an item that needs JSON is JSON
// as a whole.
func (t fieldType) choiceText(c string) (s string, ok bool) {
	if t.kind != listKind {
		return t.text(c), true
	}
	if t.text([]any{c}) == c {
		return c, true
	}
	return jsonText(c), false
}

// hides tells if a text field cannot hold <s> as it is: it drops a control
// character, and value drops the spaces at the ends.
func hides(s string) bool {
	return strings.TrimSpace(s) != s || strings.ContainsFunc(s, dropped)
}

// dropped tells if the text input drops or changes the character <r>.
func dropped(r rune) bool { return unicode.IsControl(r) || r == utf8.RuneError }

// text gives the text of the value <v> in the field. Its value is <v> again.
func (t fieldType) text(v any) string {
	switch x := v.(type) {
	case string:
		if t.kind != jsonKind && x != "" && !hides(x) && !strings.HasPrefix(x, `"`) {
			return x
		}
	case []any:
		if t.kind == jsonKind || len(x) == 0 {
			break
		}
		items := make([]string, len(x))
		for i, e := range x {
			s, ok := e.(string)
			if !ok || s == "" || hides(s) || strings.Contains(s, ",") || strings.HasPrefix(s, "[") {
				return jsonText(v)
			}
			items[i] = s
		}
		return strings.Join(items, ", ")
	}
	return jsonText(v)
}

// valueText gives the text of the value <v> as a field of its type shows it.
func valueText(v any) string { return typeOf(v).text(v) }

// value gives the value of the text <s>, which is not empty and has no space at
// its ends, or why the text has none.
func (t fieldType) value(s string) (v any, refused string) {
	switch t.kind {
	case textKind:
		if !strings.HasPrefix(s, `"`) {
			return s, ""
		}
		if v, ok := jsonValue(s); ok {
			if x, isText := v.(string); isText {
				return x, ""
			}
		}
		return nil, `Give a JSON string, for example "a b"`
	case boolKind:
		if !slices.Contains(boolChoices, s) {
			return nil, "Give one of: " + strings.Join(boolChoices, ", ")
		}
		return s == "true", ""
	case numberKind:
		if v, ok := numberOf(s); ok {
			return v, ""
		}
		return nil, "Give a number"
	case listKind:
		if strings.HasPrefix(s, "[") {
			if v, ok := jsonValue(s); ok {
				if x, isList := v.([]any); isList {
					return x, ""
				}
			}
			return nil, `Give a JSON list, for example ["a", "b"]`
		}
		items := listItems(s)
		if slices.Contains(items, "") {
			return nil, "Give a text between the commas"
		}
		out := make([]any, len(items))
		for i, e := range items {
			out[i] = e
		}
		return out, ""
	}
	if v, ok := jsonValue(s); ok {
		return v, ""
	}
	return nil, `Give a JSON value, for example "a", ["a"] or {"a": 1}`
}

// listItems gives the items of the text <s> of a list.
func listItems(s string) []string {
	items := strings.Split(s, ",")
	for i := range items {
		items[i] = strings.TrimSpace(items[i])
	}
	return items
}

// next gives the text after ctrl+n (or, with <forward> false, ctrl+p) in the
// text <s>: the next choice, and in a list the next one that the list does not
// have, in place of the text after the last comma. It leaves out a choice that needs
// a list as JSON. With no such choice, and in a list that is JSON, the text stays.
func (t fieldType) next(s string, forward bool) string {
	head, last := "", strings.TrimSpace(s)
	var have []string
	if t.kind == listKind {
		if strings.HasPrefix(last, "[") {
			if v, _ := t.value(last); v == nil || len(v.([]any)) > 0 {
				return s
			}
			last = ""
		}
		if i := strings.LastIndex(last, ","); i >= 0 {
			before := strings.TrimSpace(last[:i])
			if last = strings.TrimSpace(last[i+1:]); before != "" {
				head, have = before+", ", listItems(before)
			}
		}
	}
	var texts []string
	for _, c := range t.choices {
		if x, ok := t.choiceText(c); ok {
			texts = append(texts, x)
		}
	}
	n := len(texts)
	at, step := slices.Index(texts, last), 1
	if !forward {
		step = -1
		if at < 0 {
			at = n
		}
	}
	for range n {
		at = (at + step + n) % n
		if c := texts[at]; !slices.Contains(have, c) {
			return head + c
		}
	}
	return s
}

// numberOf gives the number of the text <s>.
func numberOf(s string) (any, bool) {
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n, true
	}
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
}

// jsonValue gives the value of the JSON text <s>, with int64 and float64 for a
// number.
func jsonValue(s string) (any, bool) {
	v, ok := tomledit.Decode(s)
	if !ok {
		return nil, false
	}
	return withNumbers(v)
}

// withNumbers gives <v> with an int64 or a float64 for each json.Number.
func withNumbers(v any) (any, bool) {
	var ok bool
	switch x := v.(type) {
	case json.Number:
		return numberOf(x.String())
	case []any:
		for i := range x {
			if x[i], ok = withNumbers(x[i]); !ok {
				return nil, false
			}
		}
	case map[string]any:
		for k := range x {
			if x[k], ok = withNumbers(x[k]); !ok {
				return nil, false
			}
		}
	}
	return v, true
}

// jsonText gives the JSON text of <v>. It has an escape for each character that
// the text input drops, and the shortest text of a number.
func jsonText(v any) string {
	switch x := source.FromMap(v).(type) {
	case float64:
		s := strconv.FormatFloat(x, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eIN") {
			s += ".0"
		}
		return s
	case []any:
		items := make([]string, len(x))
		for i, e := range x {
			items[i] = jsonText(e)
		}
		return "[" + strings.Join(items, ", ") + "]"
	case *source.Obj:
		items := make([]string, 0, x.Len())
		for _, k := range x.Keys() {
			items = append(items, jsonText(k)+": "+jsonText(x.Get(k)))
		}
		return "{" + strings.Join(items, ", ") + "}"
	case string:
		var b strings.Builder
		for _, r := range source.JSON(x) {
			if dropped(r) {
				b.WriteString(`\u` + strconv.FormatInt(0x10000+int64(r), 16)[1:])
				continue
			}
			b.WriteRune(r)
		}
		return b.String()
	default:
		return source.JSON(x)
	}
}
