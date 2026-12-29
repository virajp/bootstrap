package core

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/scripts"
)

// StepKind is the kind of a step of Apply.
type StepKind int

// The steps of Apply before the sync.
const (
	// Ran: the script Path ran; Stderr is its output on stderr.
	Ran StepKind = iota + 1
	// Wrote: Apply wrote the file Path.
	Wrote
	// Removed: Apply removed the file Path.
	Removed
	// Moved: Apply moved the file Path to To.
	Moved
)

// Step is one step of Apply before the sync.
type Step struct {
	Kind   StepKind
	Path   string // The shown path of a script; the absolute path of a file.
	To     string // Moved: the absolute path that the file moved to.
	Stderr []byte
}

// ApplyResult is the result of Apply.
type ApplyResult struct {
	// Code is the code of the sync, or of the problem before it.
	Code fail.Code
	// Synced: the sync or the first setup ran.
	Synced bool
	// Feature: the code is not OK or Terminal, and only feature scripts gave
	// errors, so the changes stay.
	Feature bool
	// PutBack holds the absolute path of each file that went back after a
	// failed sync, sorted: each path that Apply wrote or removed before the
	// sync, and the edited file when the sync changed it. After a migration
	// of the repo side, it holds the values folder only. It is empty when a
	// step before the sync failed, and when a file did not go back.
	PutBack []string
	// Outcomes has one result for each call of report.Outcome of the sync,
	// also when the sync fails.
	Outcomes []report.Result
	// Err is a problem before the sync, or a file that did not go back.
	Err error
}

// Apply applies the plan <p>: it writes the changes of the removal scripts,
// runs the script that comes before the writes, writes the values file and
// the changes of a migration, and runs the sync. A plan that a step stopped
// for a decision (D9), and mac migrate, run no sync: on a Mac with no
// manifest mac migrate runs the first setup in its place, else nothing.
// When the sync fails, it puts each file that it wrote before the sync back
// as it was before Apply (and removes a file that did not exist); the other
// files stay as the sync left them. A sync that stops with fail.Terminal (a
// new terminal is necessary) did its work, so the values file stays. A sync
// whose failed results are only errors of feature scripts also did its work,
// so the values file stays too. After a problem before the sync, Apply puts
// back what it wrote; Err also holds each problem of that.
func Apply(p *PlanResult, o Options) ApplyResult {
	step := func(s Step) {
		if o.Step != nil {
			o.Step(s)
		}
	}
	steps := func(changes []Change) {
		for _, ch := range changes {
			if ch.Remove {
				step(Step{Kind: Removed, Path: ch.Path})
			} else {
				step(Step{Kind: Wrote, Path: ch.Path})
			}
		}
	}
	// failed ends Apply before the sync: <undos> put the changes back.
	failed := func(err error, undos ...func() error) ApplyResult {
		errs := []error{err}
		for _, undo := range undos {
			errs = append(errs, undo())
		}
		return ApplyResult{Code: fail.CodeOf(err), Err: join(errs)}
	}
	undoRemoval, err := WriteChanges(p.Removal)
	if err != nil {
		return failed(err, undoRemoval)
	}
	steps(p.Removal)
	if sc := p.Before; sc != nil {
		res := sc.Runner.Run([]scripts.Job{sc.Job})[0]
		shown := sc.Runner.ShownPath(res.Tool, res.Name)
		if res.Code != 0 {
			var errs []error
			for _, l := range strings.Split(strings.TrimSpace(string(res.Stderr)), "\n") {
				if l != "" {
					errs = append(errs, problem(fail.Usage, shown+": "+l, ""))
				}
			}
			errs = append(errs, problem(fail.Usage, fmt.Sprintf("%s failed with exit code %d", shown, res.Code), ""))
			return failed(join(errs), undoRemoval)
		}
		step(Step{Kind: Ran, Path: shown, Stderr: res.Stderr})
	}
	// The edited file comes back after a failed sync, also when the plan
	// does not change it: the sync can write it.
	undo, err := WriteChanges(p.Changes, p.EditFile())
	if err != nil {
		return failed(err, undo, undoRemoval)
	}
	steps(p.Changes)
	if p.Stopped() || p.MacMigrate && !p.FirstSetup {
		// A stop for a decision runs no sync, and mac migrate neither: the
		// user runs bootstrap mac sync next.
		return ApplyResult{}
	}
	args := SyncArgs(p.Mac, false, o.NoBootstrap)
	if p.FirstSetup {
		args = append(args, macos.FirstSetupFlag)
	}
	if !p.syncOnly {
		// A missing pick does not undo the change: the next sync stops on it
		// (D18 a).
		args = append(args, macos.NoPickFlag)
	}
	out, errw := o.writers()
	edited, _ := save(p.EditFile())
	// The scripts of the sync read the values with bootstrap config (D19).
	restoreEnv := setEnv("BOOTSTRAP_VALUES", p.Values, !p.Mac)
	_, outcomes, code := frontEnd(p.Mac)(args, out, errw)
	restoreEnv()
	r := ApplyResult{Code: code, Synced: true, Outcomes: outcomes}
	if code == fail.OK || code == fail.Terminal {
		return r
	}
	if r.Feature = onlyFeatureErrors(outcomes); r.Feature {
		return r
	}
	synced, serr := save(p.EditFile())
	err = undo()
	if rerr := undoRemoval(); err == nil {
		err = rerr
	}
	if err != nil {
		r.Err = err
		return r
	}
	r.PutBack = p.putBack(serr != nil || !reflect.DeepEqual(edited, synced))
	return r
}

// putBack gives ApplyResult.PutBack after a failed sync. <edited>: the sync
// changed the edited file.
func (p *PlanResult) putBack(edited bool) []string {
	if p.Migrated && !p.Mac {
		return []string{p.Values}
	}
	out := slices.Concat(Paths(p.Removal), Paths(p.Changes))
	if edited {
		out = append(out, p.EditFile())
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// onlyFeatureErrors tells if the failed results of a sync are only errors of
// feature scripts: the sync did its work, so the values file stays (D18 c).
func onlyFeatureErrors(outcomes []report.Result) bool {
	feature := false
	for _, o := range outcomes {
		switch {
		case o.Feature:
			feature = true
		case o.Kind == report.Failed:
			return false
		}
	}
	return feature
}

// setEnv sets the variable <key> to <value> when <on>, and gives the
// function that puts its old value back.
func setEnv(key, value string, on bool) func() {
	if !on {
		return func() {}
	}
	old, had := os.LookupEnv(key)
	_ = os.Setenv(key, value)
	return func() {
		if had {
			_ = os.Setenv(key, old)
		} else {
			_ = os.Unsetenv(key)
		}
	}
}
