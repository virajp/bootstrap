package macostools

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// withSignedIn gives the example with the line signed_in of [tools.mas]
// replaced by <line>, or removed when <line> is empty.
func withSignedIn(t *testing.T, line string) string {
	t.Helper()
	var out []string
	found := false
	for _, l := range strings.SplitAfter(harness.ReadFile(example), "\n") {
		if strings.HasPrefix(l, "signed_in = ") {
			found = true
			if line != "" {
				out = append(out, line+"\n")
			}
			continue
		}
		out = append(out, l)
	}
	if !found {
		t.Fatal("the example has no line signed_in")
	}
	return strings.Join(out, "")
}

// The answer signed_in of mas: "no" gives a Brewfile with no mas line and
// BOOTSTRAP_MAS_SIGNED_IN = "no" in the mise env of mas; "yes" gives the mas
// lines and "yes". A missing answer and a value that is not a choice stop the
// sync with code 2.
func TestMasSignedIn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ answer, envLine string }{
		{"no", `BOOTSTRAP_MAS_SIGNED_IN = "no"`},
		{"yes", `BOOTSTRAP_MAS_SIGNED_IN = "yes"`},
	} {
		t.Run(tc.answer, func(t *testing.T) {
			t.Parallel()
			c := newCase(t, "mas signed_in "+tc.answer)
			harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), withSignedIn(t, `signed_in = "`+tc.answer+`"`))
			c.commitConfig()
			c.runReal()
			c.checkSyncExit()
			brewfile := harness.ReadFile(filepath.Join(c.home, ".config", "brewfile"))
			hasMas := strings.Contains(brewfile, "\nmas '")
			c.check(hasMas == (tc.answer == "yes"), fmt.Sprintf("the Brewfile has mas lines: %v", hasMas),
				"the mas lines of the Brewfile do not follow signed_in\n"+brewfile)
			env := harness.ReadFile(filepath.Join(c.home, ".config", "mise", "conf.d", "mas", "mise.toml"))
			c.check(hasLine(env, tc.envLine), "the mise env of mas has "+tc.envLine,
				"the mise env of mas has no line "+tc.envLine+"\n"+env)
		})
	}
	t.Run("missing", func(t *testing.T) {
		t.Parallel()
		c := newCase(t, "mas signed_in missing")
		harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), withSignedIn(t, ""))
		c.runReal()
		c.checkExit(2)
		c.check(strings.Contains(c.logText(), "the question mas.signed_in has no answer in macos.toml"),
			"the message names the question", "the message does not name the question 'mas.signed_in'")
	})
	t.Run("not a choice", func(t *testing.T) {
		t.Parallel()
		c := newCase(t, "mas signed_in maybe")
		harness.WriteFile(t, filepath.Join(c.config, "macos.toml"), withSignedIn(t, `signed_in = "maybe"`))
		c.runReal()
		c.checkExit(2)
		c.check(strings.Contains(c.logText(), "which is not one of its choices"),
			"the message names the choices", "the message does not name the choices")
	})
}
