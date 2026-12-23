package source

import (
	"errors"
	"strconv"
	"strings"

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

// Show gives the value <v> of a file of a repository for a message, as JSON.
func Show(v any) string { return ShowText(JSON(v)) }
