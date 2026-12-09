package source

import "testing"

// TestDefaultScriptOK: a feature script is default-<feature>, with a
// <feature> of the form [a-z0-9][a-z0-9-]*; plain default stays refused.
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
	} {
		if got := scriptOK(name); got != want {
			t.Errorf("scriptOK(%q) = %v, want %v", name, got, want)
		}
	}
}
