package source

import "testing"

// TestDefaultScriptOK: a feature script is default-<feature>, and a question
// script is question-<name>, each with a name of the form
// [a-z0-9][a-z0-9-]*; plain default and plain question stay refused.
func TestDefaultScriptOK(t *testing.T) {
	for name, want := range map[string]bool{
		"default-ssh-agent": true,
		"default-x1":        true,
		"default":           false,
		"default-":          false,
		"default-Bad":       false,
		"default--x":        false,
		"after":             true,
		"migrate-old":       true,
		"question-ssh-key":  true,
		"question":          false,
		"question-":         false,
		"question-Key":      false,
	} {
		if got := scriptOK(name); got != want {
			t.Errorf("scriptOK(%q) = %v, want %v", name, got, want)
		}
	}
}
