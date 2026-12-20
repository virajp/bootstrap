package core

import (
	"fmt"
	"os"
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

// Apply applies the plan <p>: it writes the changes of the removal scripts,
// runs the script that comes before the writes, writes the values file and
// the changes of a migration, and runs the sync. A plan that a step stopped
// for a decision (D9), and mac migrate, run no sync: on a Mac with no
// manifest mac migrate runs the first setup in its place, else nothing.
// When the sync fails, it puts each file that it wrote before the sync back
// as it was before Apply (and removes a file that did not exist), and gives
// the code of the sync and true; the other files stay as the sync left them.
// A sync that stops with fail.Terminal (a new terminal is necessary) did its
// work, so the values file stays and Apply gives that code and false. A
// problem before the sync gives its code and an error, after it puts back
// what it wrote. It also gives the outcomes of the sync, one for each call
// of report.Outcome, also when the sync fails. A sync whose failed results
// are only errors of feature scripts also did its work: the values file
// stays, and Apply gives the code and false.
func Apply(p *PlanResult, o Options) (fail.Code, bool, []report.Result, error) {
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
	undoRemoval, err := WriteChanges(p.Removal)
	if err != nil {
		_ = undoRemoval()
		return fail.CodeOf(err), false, nil, err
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
			_ = undoRemoval()
			return fail.Usage, false, nil, join(errs)
		}
		step(Step{Kind: Ran, Path: shown, Stderr: res.Stderr})
	}
	// The edited file comes back after a failed sync, also when the plan
	// does not change it: the sync can write it.
	undo, err := WriteChanges(p.Changes, p.EditFile())
	if err != nil {
		_ = undo()
		_ = undoRemoval()
		return fail.CodeOf(err), false, nil, err
	}
	p.undo = func() error {
		err := undo()
		if rerr := undoRemoval(); err == nil {
			err = rerr
		}
		return err
	}
	steps(p.Changes)
	if p.Stopped() || p.MacMigrate && !p.FirstSetup {
		// A stop for a decision runs no sync, and mac migrate neither: the
		// user runs bootstrap mac sync next.
		return fail.OK, false, nil, nil
	}
	args := SyncArgs(p.Mac, false, o.NoBootstrap)
	if p.FirstSetup {
		args = append(args, macos.FirstSetupFlag)
	}
	// A missing pick does not undo the change: the next sync stops on it
	// (D18 a).
	args = append(args, macos.NoPickFlag)
	out, errw := o.writers()
	// The scripts of the sync read the values with bootstrap config (D19).
	restoreEnv := setEnv("BOOTSTRAP_VALUES", p.Values, !p.Mac)
	_, outcomes, code := frontEnd(p.Mac)(args, out, errw)
	restoreEnv()
	if code != fail.OK && code != fail.Terminal && !onlyFeatureErrors(outcomes) {
		if err := p.restore(); err != nil {
			return code, false, outcomes, err
		}
		return code, true, outcomes, nil
	}
	return code, false, outcomes, nil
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

// RestoredFile gives the file that a failed Apply put back: the values
// folder after a migration, else the edited file.
func (p *PlanResult) RestoredFile() string {
	if p.Migrated && !p.Mac {
		return p.Values
	}
	return p.EditFile()
}

// restore puts each file that Apply wrote before the sync back as it was
// before Apply, and removes each file that did not exist.
func (p *PlanResult) restore() error {
	if p.undo == nil {
		return nil
	}
	if err := p.undo(); err != nil {
		return problem(fail.Other, err.Error(), "")
	}
	return nil
}
