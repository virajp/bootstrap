package mac

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// TestTime: on a terminal, the last line of mac sync ends with the time of
// the command. No other command shows a time.
func TestTime(t *testing.T) {
	cases := []struct {
		name string
		body func(c *mcase)
	}{
		{"time: mac sync", caseTimeSync},
		{"time: mac check shows none", caseTimeCheck},
		{"time: mac add tool shows none", caseTimeAdd},
	}
	for _, tc := range cases {
		runCase(t, tc.name, func(c *mcase) {
			if _, err := exec.LookPath("script"); err != nil {
				c.t.Skip("no script command: the terminal case needs a pseudo-terminal")
			}
			tc.body(c)
		})
	}
}

var (
	// timeRe is the text of a time (Took of cli/internal/report).
	timeRe = regexp.MustCompile(` \((\d+\.\ds|\d+m \d+s|\d+h \d+m)\)`)
	// ansiRe is an escape sequence of the colors and of the spinner, and the
	// carriage return of a terminal.
	ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]|\r")
)

// timed gives the last line of the log, without its escape sequences, and
// the number of times in the log.
func (c *mcase) timed() (last string, times int) {
	text := strings.TrimSpace(ansiRe.ReplaceAllString(harness.ReadFile(c.log), ""))
	return text[strings.LastIndex(text, "\n")+1:], len(timeRe.FindAllString(text, -1))
}

// lastTimed checks that the last line has <headline> and ends with the only
// time of the log.
func (c *mcase) lastTimed(headline string) {
	c.t.Helper()
	last, times := c.timed()
	loc := timeRe.FindStringIndex(last)
	c.check("only the last line, "+headline+", ends with a time",
		strings.Contains(last, headline) && times == 1 && loc != nil && loc[1] == len(last))
}

// noTime checks that the last line has <headline>, and that the log has no
// time.
func (c *mcase) noTime(headline string) {
	c.t.Helper()
	last, times := c.timed()
	c.check("the last line, "+headline+", and each other line show no time",
		strings.Contains(last, headline) && times == 0)
}

func caseTimeSync(c *mcase) {
	c.useConfig("ok")
	c.runDry()
	c.exit(0)
	c.noTime("Dry run: ")
	c.macTerm(nil, "sync", "--dry-run")
	c.exit(0)
	c.lastTimed("Dry run: ")
	c.macTerm(nil, "sync", "--no-bootstrap")
	c.exit(0)
	c.lastTimed("Synced: ")
	c.runReal()
	c.exit(0)
	c.noTime("Synced: ")
}

func caseTimeCheck(c *mcase) {
	c.useConfig("ok")
	c.macTerm(nil, "check")
	c.exit(0)
	c.noTime("Dry run: ")
}

func caseTimeAdd(c *mcase) {
	c.useConfig("ok")
	c.caseTree(pickTools)
	c.pickValues([]string{"pa"}, `defaults.features.f = "pa"`)
	c.macTerm(nil, "add", "tool", "--yes", "--no-bootstrap", "pb")
	c.exit(0)
	c.noTime("Synced: ")
}
