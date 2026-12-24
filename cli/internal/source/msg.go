package source

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// Logger prints one message line. *report.Report has it. A Logger that also
// has Error(msg string) gets each message of LogAll as an error.
type Logger interface{ Log(msg string) }

// Problems joins the failures of one check. Each part is a *fail.Error whose
// message is one log line of the bash engine, and the code of the whole is the
// highest code of its parts. A nil list gives nil.
func Problems(list []*fail.Error) error {
	if len(list) == 0 {
		return nil
	}
	errs := make([]error, len(list))
	for i, e := range list {
		errs[i] = e
	}
	return errors.Join(errs...)
}

// Messages gives each message of <err> in order, as a flat list.
func Messages(err error) []*fail.Error {
	if err == nil {
		return nil
	}
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		var out []*fail.Error
		for _, e := range j.Unwrap() {
			out = append(out, Messages(e)...)
		}
		return out
	}
	var e *fail.Error
	if errors.As(err, &e) {
		return []*fail.Error{e}
	}
	return []*fail.Error{fail.New(fail.Other, "%s", err.Error())}
}

// LogAll prints each message of <err> and gives its exit code.
func LogAll(l Logger, err error) fail.Code {
	for _, e := range Messages(err) {
		if e.Msg != "" {
			if el, ok := l.(interface{ Error(string) }); ok {
				el.Error(e.Msg)
			} else {
				l.Log(e.Msg)
			}
		}
	}
	return fail.CodeOf(err)
}

// PackNameOK tells if <name> can be a name of a pack: NameOK, with no control
// character and no other character that a terminal does not print.
func PackNameOK(name string) bool { return NameOK(name) && ShowText(name) == name }

// ShowName gives the name <name> of a file of a repository for a message: a
// name that is not valid is quoted, with its control characters escaped.
func ShowName(name string) string {
	if PackNameOK(name) {
		return name
	}
	return strconv.Quote(name)
}

// ShowText gives <s> for a message, on one line: each character that a terminal
// does not print is an escape.
func ShowText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strconv.IsPrint(r) {
			b.WriteRune(r)
		} else {
			b.WriteString(strings.Trim(strconv.QuoteRune(r), "'"))
		}
	}
	return b.String()
}

// ShowLines gives <s> as ShowText does, but keeps its lines and its tabs.
func ShowLines(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '\n' || r == '\t' {
			b.WriteRune(r)
		} else {
			b.WriteString(ShowText(string(r)))
		}
	}
	return b.String()
}

// ShowJSON gives the JSON or YAML text <s> with each character that a terminal
// does not print as a \u escape, so it reads as the same values. Each such
// character is in a double-quoted string. The lines and the tabs stay: a block
// text of YAML has them.
func ShowJSON(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t' || strconv.IsPrint(r):
			b.WriteRune(r)
		case r > 0xffff:
			hi, lo := utf16.EncodeRune(r)
			fmt.Fprintf(&b, `\u%04x\u%04x`, hi, lo)
		default:
			fmt.Fprintf(&b, `\u%04x`, r)
		}
	}
	return b.String()
}

// Show gives the value <v> of a file of a repository for a message, as JSON.
func Show(v any) string { return ShowText(JSON(v)) }
