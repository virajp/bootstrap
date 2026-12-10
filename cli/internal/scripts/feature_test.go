package scripts

import (
	"reflect"
	"testing"
)

// TestFeature: the result of a feature script gives warnings, errors and a
// restart, and never a problem (D7).
func TestFeature(t *testing.T) {
	r := Runner{Shown: "macos/tools"}
	shown := "macos/tools/t/scripts/default-f"
	cases := []struct {
		name     string
		res      Result
		warnings []string
		errors   []string
		restart  string
	}{
		{name: "not run", res: Result{Ran: false, Code: 3}},
		{name: "empty stdout", res: Result{Ran: true, Stdout: []byte(" \n"), Stderr: []byte("a note\n")}},
		{name: "warnings and errors",
			res:      Result{Ran: true, Stdout: []byte(`{"warnings":["w1","w2"],"errors":["e1"]}`)},
			warnings: []string{"w1", "w2"}, errors: []string{"e1"}},
		{name: "a restart",
			res:     Result{Ran: true, Stdout: []byte(`{"restart":"a new shell"}`)},
			restart: "a new shell"},
		{name: "exit 3",
			res:    Result{Ran: true, Code: 3, Stdout: []byte(`{"warnings":["w"]}`), Stderr: []byte("first\n\nsecond\n")},
			errors: []string{shown + " failed with exit code 3", shown + ": first", shown + ": second"}},
		{name: "bad JSON",
			res:    Result{Ran: true, Stdout: []byte(`{"warnings":`)},
			errors: []string{shown + " did not print a valid result: unexpected EOF"}},
		{name: "not an object",
			res:    Result{Ran: true, Stdout: []byte(`["w"]`)},
			errors: []string{shown + " did not print a valid result: not an object"}},
		{name: "an unknown key",
			res:    Result{Ran: true, Stdout: []byte(`{"warnings":["w"],"info":"x"}`)},
			errors: []string{shown + " did not print a valid result: the key info is not warnings, errors or restart"}},
		{name: "a list that is not of strings",
			res:    Result{Ran: true, Stdout: []byte(`{"errors":["e",1]}`)},
			errors: []string{shown + " did not print a valid result: errors is not a list of strings"}},
		{name: "a restart that is not a string",
			res:    Result{Ran: true, Stdout: []byte(`{"restart":true}`)},
			errors: []string{shown + " did not print a valid result: restart is not a string"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.res.Tool, tc.res.Name = "t", "default-f"
			w, e, rs := r.Feature(tc.res)
			if !reflect.DeepEqual(w, tc.warnings) || !reflect.DeepEqual(e, tc.errors) || rs != tc.restart {
				t.Errorf("Feature() = %q, %q, %q; want %q, %q, %q", w, e, rs, tc.warnings, tc.errors, tc.restart)
			}
		})
	}
}
