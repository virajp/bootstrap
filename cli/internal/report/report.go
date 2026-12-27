// Package report prints the output of a run: the list lines, the verbose log
// lines, the status lines (success, error, warning, info, clone and step) and
// the last line with the counts.
//
// Contract: docs/design/cli.md ("The output of a run").
package report

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// Kind is the outcome of one target.
type Kind int

// The outcome kinds, in the order of the table rows.
const (
	Changed Kind = iota
	New
	Seeded
	Removed
	Unchanged
	Kept
	Skipped
	Failed
	// Script is an error of a script that does not stop the run. It has no
	// list line and no count in the last line.
	Script
	nKinds
)

// names are the words of the kinds in the JSON contract.
var names = [nKinds]string{
	Changed: "changed", New: "new", Seeded: "seeded", Removed: "removed",
	Unchanged: "unchanged", Kept: "kept", Skipped: "skipped", Failed: "failed",
	Script: "script",
}

// String gives the lower-case word of the kind, for example "changed".
func (k Kind) String() string {
	if k < 0 || k >= nKinds {
		return "unknown"
	}
	return names[k]
}

// Result is one call of Report.Outcome: the kind of the target, its path as
// the run shows it, and the reason of a failed target.
type Result struct {
	Kind Kind
	Path string
	Text string
	// Feature marks an error of a feature script (default-<feature>), with
	// the kind Script: it does not undo the change of a write command.
	Feature bool
}

const (
	yellow = "\033[0;33m"
	green  = "\033[0;32m"
	blue   = "\033[0;34m"
	red    = "\033[0;31m"
	dim    = "\033[2m"
	bold   = "\033[1m"
	reset  = "\033[0m"
)

// The look of each kind: the color, the glyph and the word of its list line,
// the word of a dry run, and the label of its count in the last line. A kind
// without a word has no list line.
var kinds = [nKinds]struct {
	color, glyph, word, dryWord, label string
}{
	Changed:   {yellow, "✎", "changed", "would change", "changed"},
	New:       {green, "✚", "new", "would add", "new"},
	Seeded:    {blue, "❋", "seeded", "would seed", "seeded"},
	Removed:   {red, "✖", "removed", "would remove", "removed"},
	Unchanged: {"", "", "", "", "unchanged"},
	Kept:      {"", "", "", "", "kept seeds"},
	Skipped:   {"", "", "", "", "skipped"},
	Failed:    {red, "✗", "failed", "failed", "failed"},
	Script:    {"", "", "", "", ""},
}

// CloneShown is true when the command already printed its clone line. Then the
// clone line of a front-end does not print again, so a command shows one clone
// line. internal/cli sets it.
var CloneShown bool

// Since is the start time of the command whose last line shows its time. The
// zero value shows no time. internal/cli sets it.
var Since time.Time

// Clone prints the clone line of a front-end, unless CloneShown.
func (r *Report) Clone(text string) {
	if !CloneShown {
		r.Printer.Clone(text)
	}
}

// Options sets the look of a Report.
type Options struct {
	// Prefix is the name at the start of each log line. Empty gives
	// "bootstrap".
	Prefix string
	// Style turns the glyphs and the colors on. See StyleFromEnv.
	Style bool
	// Verbose prints the log line of each target in place of its list line.
	// See VerboseFromEnv.
	Verbose bool
}

// Report counts the outcomes of a run and prints its lines to one writer,
// the stderr of the engine.
type Report struct {
	Printer
	// Observe, when not nil, gets each error and warning line of the report:
	// <warn> is true for a warning, and <msg> is the text of the line, with
	// its fix after " - ". It changes no line.
	Observe func(warn bool, msg string)
	// ObserveOutcome, when not nil, gets each call of Outcome, also the
	// second report of a target that prints only its log line. It changes no
	// line and no count.
	ObserveOutcome func(Result)

	w      io.Writer
	opt    Options
	dryRun bool
	counts [nKinds]int
	seen   map[string]bool
	listed bool
}

// NewReport gives a Report that writes to <w>. It starts as a real run.
func NewReport(w io.Writer, opt Options) *Report {
	if opt.Prefix == "" {
		opt.Prefix = "bootstrap"
	}
	r := &Report{Printer: Printer{W: w, Style: opt.Style}, w: w, opt: opt}
	r.Start(false)
	return r
}

// StyleFromEnv applies the style rule: FORCE_COLOR (not "0") turns the style
// on, NO_COLOR turns it off, else it needs a terminal on stderr and a TERM
// that is not "dumb". <getenv> is os.Getenv in the engine.
func StyleFromEnv(getenv func(string) string, stderrIsTerminal bool) bool {
	if v := getenv("FORCE_COLOR"); v != "" && v != "0" {
		return true
	}
	if getenv("NO_COLOR") != "" {
		return false
	}
	term := getenv("TERM")
	if term == "" {
		term = "dumb"
	}
	return stderrIsTerminal && term != "dumb"
}

// IsTerminal reports whether <f> is a character device, as the bash test
// `-t 2` does for a terminal. Another character device, for example
// /dev/null, also gives true, but no output of the engine there can be seen.
func IsTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// VerboseFromEnv is true when BOOTSTRAP_VERBOSE is "1".
func VerboseFromEnv(getenv func(string) string) bool {
	return getenv("BOOTSTRAP_VERBOSE") == "1"
}

// Start starts the counts of a run. <dryRun> gives the words of a dry run.
func (r *Report) Start(dryRun bool) {
	r.dryRun = dryRun
	r.counts = [nKinds]int{}
	r.seen = map[string]bool{}
	r.listed = false
}

// Count gives the count of <kind>.
func (r *Report) Count(kind Kind) int { return r.counts[kind] }

// Verbose is true when the report prints the log line of each target.
func (r *Report) Verbose() bool { return r.opt.Verbose }

// Error prints an error message, as Printer.Error does, and gives it to
// Observe.
func (r *Report) Error(msg string) {
	if r.Observe != nil {
		r.Observe(false, msg)
	}
	r.Printer.Error(msg)
}

// ErrorFix prints an error line and its fix, as Printer.ErrorFix does, and
// gives them to Observe.
func (r *Report) ErrorFix(problem, fix string) {
	if r.Observe != nil {
		msg := problem
		if fix != "" {
			msg += " - " + fix
		}
		r.Observe(false, msg)
	}
	r.Printer.ErrorFix(problem, fix)
}

// Warn prints a warning line, as Printer.Warn does, and gives it to Observe.
func (r *Report) Warn(text string) {
	if r.Observe != nil {
		r.Observe(true, text)
	}
	r.Printer.Warn(text)
}

// Log prints a log line with the prefix.
func (r *Report) Log(msg string) {
	_, _ = fmt.Fprintf(r.w, "%s: %s\n", r.opt.Prefix, source.ShowLines(msg))
}

// Outcome reports one target: it counts <kind> and prints its line. <text> is
// the reason of a failed target, and it does not repeat <path>. <line> is the
// log line that prints with verbose; without it, verbose prints nothing. A
// target counts once as failed and once as removed: a later report of it
// prints only its <line>.
func (r *Report) Outcome(kind Kind, path, text, line string) {
	if r.ObserveOutcome != nil {
		r.ObserveOutcome(Result{Kind: kind, Path: path, Text: text})
	}
	seen := false
	if kind == Failed || kind == Removed {
		key := fmt.Sprintf("%d %s", kind, path)
		seen = r.seen[key]
		r.seen[key] = true
	}
	if !seen {
		r.counts[kind]++
	}
	if r.opt.Verbose {
		if line != "" {
			r.Log(line)
		}
	} else if !seen {
		r.listLine(kind, path, text)
	}
}

// listLine prints the list line of <kind>, when the list has that kind.
func (r *Report) listLine(kind Kind, path, text string) {
	k := kinds[kind]
	if k.word == "" {
		return
	}
	path, text = source.ShowLines(path), source.ShowLines(text)
	word, width := k.word, 8
	if kind != Failed && r.dryRun {
		word, width = k.dryWord, 12
	}
	if !r.opt.Style {
		if kind == Failed {
			_, _ = fmt.Fprintf(r.w, "%s %s: %s\n", word, path, text)
		} else {
			_, _ = fmt.Fprintf(r.w, "%s %s\n", word, path)
		}
		return
	}
	if kind == Failed {
		_, _ = fmt.Fprintf(r.w, "%s%s %-*s %s: %s%s\n", k.color, k.glyph, width, word, path, text, reset)
	} else {
		_, _ = fmt.Fprintf(r.w, "%s%s %-*s %s%s\n", k.color, k.glyph, width, word, path, reset)
	}
}

// Changes gives the count of the targets that the run changed, added, seeded
// or removed (with a dry run: would change).
func (r *Report) Changes() int {
	return r.counts[Changed] + r.counts[New] + r.counts[Seeded] + r.counts[Removed]
}

// Summary prints the last line of a run that ended with <rc>: the headline
// and, after it, the count of each kind that is not zero. A run that failed
// lists the failed count first. When Since is set, the line ends with the time
// from Since.
func (r *Report) Summary(rc int) {
	n := r.Changes()
	files := "files"
	if n == 1 {
		files = "file"
	}
	var b strings.Builder
	order := []Kind{New, Seeded, Removed, Unchanged, Kept, Skipped, Failed}
	if rc != 0 {
		fmt.Fprintf(&b, "The sync failed with code %d", rc)
		order = []Kind{Failed, Changed, New, Seeded, Removed, Unchanged, Kept, Skipped}
	} else {
		switch {
		case r.dryRun && n == 0:
			b.WriteString("Dry run: no file would change")
		case r.dryRun:
			fmt.Fprintf(&b, "Dry run: %d %s would change", n, files)
		case n == 0:
			b.WriteString("Synced: no file changed")
		default:
			fmt.Fprintf(&b, "Synced: %d %s changed", n, files)
		}
	}
	for _, kind := range order {
		if c := r.counts[kind]; c > 0 {
			fmt.Fprintf(&b, " · %d %s", c, kinds[kind].label)
		}
	}
	if !Since.IsZero() {
		fmt.Fprintf(&b, " (%s)", Took(time.Since(Since)))
	}
	if rc != 0 {
		r.Error(b.String())
	} else {
		r.Success(b.String())
	}
}
