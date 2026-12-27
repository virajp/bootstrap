package sync

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

var (
	// timeRe is the text of a time (Took of cli/internal/report).
	timeRe = regexp.MustCompile(` \((\d+\.\ds|\d+m \d+s|\d+h \d+m)\)`)
	// ansiRe is an escape sequence of the colors and of the spinner, and the
	// carriage return of a terminal.
	ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]|\r")
)

// TestTime: on a terminal, the last line of a sync ends with the time of the
// command. A sync without a terminal and a check show no time.
func TestTime(t *testing.T) {
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("no script command: the terminal cases need a pseudo-terminal")
	}
	rc.Run(t, rc.Spec{Name: "the time in the last line", Values: devValues, Check: func(c *rc.Case) {
		noTime(c, "dry run, no terminal", c.LogText(), "Dry run: ")
		lastTimed(c, "dry run, terminal", onTerminal(c, "sync", "--dry-run"), "Dry run: ")
		lastTimed(c, "sync, terminal", onTerminal(c, "sync"), "Synced: ")
		c.CommitConsumer()
		cmd := &harness.Cmd{Env: c.Env, Args: []string{harness.Bin, "sync"}}
		code, out := cmd.Run()
		harness.Check(c.T, "sync, no terminal: exits 0", code == 0, out)
		noTime(c, "sync, no terminal", out, "Synced: ")
		noTime(c, "check, terminal", onTerminal(c, "check"), "")
	}})
}

// timed gives the last line of <out>, without its escape sequences, and the
// number of times in <out>.
func timed(out string) (last string, times int) {
	text := strings.TrimSpace(ansiRe.ReplaceAllString(out, ""))
	return text[strings.LastIndex(text, "\n")+1:], len(timeRe.FindAllString(text, -1))
}

// lastTimed checks that the last line of <out> has <headline> and ends with
// the only time of <out>.
func lastTimed(c *rc.Case, name, out, headline string) {
	c.T.Helper()
	last, times := timed(out)
	loc := timeRe.FindStringIndex(last)
	harness.Check(c.T, name+": only the last line ends with a time",
		strings.Contains(last, headline) && times == 1 && loc != nil && loc[1] == len(last), out)
}

// noTime checks that the last line of <out> has <headline>, and that <out>
// has no time.
func noTime(c *rc.Case, name, out, headline string) {
	c.T.Helper()
	last, times := timed(out)
	harness.Check(c.T, name+": no line shows a time",
		last != "" && strings.Contains(last, headline) && times == 0, out)
}

// onTerminal runs the engine with <args> under `script -q /dev/null`, which
// gives it a pseudo-terminal, checks that it exits 0, and gives its output.
// script sends an EOF to the terminal when its stdin ends, so the stdin stays
// open until the run ends. A run that waits for input is killed after 60 s.
func onTerminal(c *rc.Case, args ...string) string {
	c.T.Helper()
	log := filepath.Join(c.Dir, "terminal-log")
	f, err := os.Create(log)
	if err != nil {
		c.T.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	in, hold, err := os.Pipe()
	if err != nil {
		c.T.Fatal(err)
	}
	defer func() { _ = hold.Close() }()
	cmd := exec.Command("script", append([]string{"-q", "/dev/null", harness.Bin}, args...)...)
	cmd.Dir = harness.Root
	cmd.Env = c.Env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, f, f
	// Its own process group, so the kill at the deadline ends script.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	err = cmd.Start()
	_ = in.Close()
	if err != nil {
		c.T.Fatal(err)
	}
	timer := time.AfterFunc(60*time.Second, func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) })
	err = cmd.Wait()
	timer.Stop()
	out := harness.ReadFile(log)
	harness.Check(c.T, strings.Join(args, " ")+", terminal: exits 0", err == nil, out)
	return out
}
