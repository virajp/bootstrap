// Package core is the shared core of the selection commands: the preflight
// of a side, the values file and its selection, the change list with Plan
// and Apply, the scan of detect, and the check of the clean-target rule. The
// command line (internal/cli) and the TUI call it.
//
// A function of core gives values and errors only: it never prints, never
// prompts and never reads a terminal. The one output that it passes on is
// the output of the sync front-end, to the writers of Options.
//
// Contract: docs/design/cli.md.
package core

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/repo"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// Problem is a failure with its exit code, its message and the line of its
// fix. A Problem with no message is a failure that the output of the sync
// front-end already shows.
type Problem struct {
	Code fail.Code
	Msg  string
	Fix  string
}

func (p *Problem) Error() string {
	if p.Fix == "" {
		return p.Msg
	}
	return p.Msg + " - " + p.Fix
}

// Unwrap gives the problem as a *fail.Error, so fail.CodeOf finds its code.
func (p *Problem) Unwrap() error { return &fail.Error{Code: p.Code, Msg: p.Msg} }

func problem(code fail.Code, msg, fix string) *Problem {
	return &Problem{Code: code, Msg: msg, Fix: fix}
}

// Side is the folder and the values file of a command, and its clone.
type Side struct {
	Mac    bool
	Root   string // The repository; on the Mac, the repository of macos.toml.
	Values string // The values file macos.toml; on the repo side, the values folder.
	Clone  string // The folder of the clone of bootstrap.
	Pwd    string // The current folder: a message shows a path relative to it.
	// configRepo is the absolute path of the config repo (the key config_repo of
	// macos.toml); empty on the repo side and when the key is unset. Open
	// sets it.
	configRepo string
}

// EditFile gives the file that a selection command edits: macos.toml on the
// Mac, else tools.toml of the values folder.
func (sd Side) EditFile() string {
	if sd.Mac {
		return sd.Values
	}
	return values.ToolsFile(sd.Values)
}

// Present tells if the values of the side exist: macos.toml on the Mac, else
// the values folder.
func (sd Side) Present() bool { return Exists(sd.Values) }

// Show gives <p> relative to the current folder when it is below it.
func (sd Side) Show(p string) string { return target.Show(p, sd.Pwd) }

// Home gives the folder where the scripts and the detect scan run: $HOME on
// the Mac, else the repository.
func (sd Side) Home() string {
	if sd.Mac {
		return os.Getenv("HOME")
	}
	return sd.Root
}

// ConfigRepo gives the absolute path of the config repo of the Mac (the key
// config_repo of macos.toml), or "" when the key is unset or on the repo side.
func (sd Side) ConfigRepo() string { return sd.configRepo }

// TargetPath gives the absolute path of the target of the [files] entry
// <fe>, with the resolve function of the Mac sync: below Home(), or below
// the config repo for root = "config-repo". It gives "" for a target in the
// config repo when the key config_repo is unset or the clone is not a folder.
func (sd Side) TargetPath(fe source.FileEntry) string {
	p := macos.TargetPath(sd.Home(), sd.configRepo, fe.Target, fe.ConfigRepo)
	if fi, err := os.Stat(sd.configRepo); fe.ConfigRepo && (err != nil || !fi.IsDir()) {
		return ""
	}
	return p
}

// CmdName gives the command as the user types it.
func CmdName(mac bool, verb string) string { return "bootstrap " + CmdWord(mac, verb) }

// CmdWord gives the command word, with mac on the Mac side.
func CmdWord(mac bool, cmd string) string {
	if mac {
		return "mac " + cmd
	}
	return cmd
}

// Prepare is the preflight of a command of the side: it finds its folder and
// its values file. <initCmd> is init. On the repo side, it sets
// MISE_PROJECT_ROOT, which the front-end reads. On the Mac, the folder is the
// fixed folder of macos.toml (macos.ValuesDir).
func Prepare(mac, initCmd bool, pwd string, getenv func(string) string) (Side, error) {
	sd := Side{Mac: mac, Pwd: pwd}
	if _, err := exec.LookPath("mise"); err != nil {
		return sd, problem(fail.Usage, "mise is not available", "install it from https://mise.run")
	}
	if mac {
		// macos.toml has one fixed place on the Mac, from any folder.
		dir := macos.ValuesDir(getenv)
		if dir == "" {
			return sd, problem(fail.Usage, "HOME is not set", "")
		}
		sd.Root, sd.Values = dir, dir+"/macos.toml"
		return sd, nil
	}
	root := getenv("MISE_PROJECT_ROOT")
	dir := root
	if dir == "" {
		dir = pwd
	}
	top, ok := Toplevel(dir)
	if !ok {
		if initCmd {
			return sd, problem(fail.Usage, dir+" is not a git repository", "create one with git init, then run bootstrap migrate again")
		}
		return sd, problem(fail.Usage, dir+" is not a git repository", "")
	}
	if root == "" {
		root = top
		_ = os.Setenv("MISE_PROJECT_ROOT", root)
	}
	sd.Root = root
	sd.Values = strings.TrimSuffix(getenv("BOOTSTRAP_VALUES"), "/")
	if sd.Values == "" {
		sd.Values = values.FolderOf(root)
	}
	return sd, CheckLayout(sd, initCmd)
}

// CheckLayout examines the values of the repo side <sd> (D28, D29, D88):
// the old values file next to the values folder stops each command; the old
// file alone, and a values folder without repo.toml or tools.toml, stop each
// command but init, which migrates the file or creates the missing file.
func CheckLayout(sd Side, initCmd bool) error {
	if sd.Mac {
		return nil
	}
	old := OldValuesOf(sd.Root)
	switch hasOld, hasFolder := Exists(old), Exists(sd.Values); {
	case hasOld && hasFolder:
		return problem(fail.Usage, sd.Show(old)+" and "+sd.Show(sd.Values)+" both hold the values of the repository", folderHint)
	case initCmd:
		return nil
	case hasOld:
		// D29: the stop of the format step that did not run, as sync gives it.
		format, err := migrate.FormatOf(old, "")
		if err != nil {
			return err
		}
		msg := migrate.FormatStop(sd.Show(old), format, newestFormat(false))
		if msg == "" {
			msg = sd.Show(old) + " is the old form of the values of the repository"
		}
		return problem(fail.Usage, msg, migrate.Hint(migrate.Repo))
	case hasFolder:
		for _, f := range []string{values.RepoFile(sd.Values), values.ToolsFile(sd.Values)} {
			if !Exists(f) {
				return problem(fail.Usage, sd.Show(sd.Values)+" has no "+filepath.Base(f), "run bootstrap migrate")
			}
		}
	}
	return nil
}

// Options are the options of Plan and Apply.
type Options struct {
	// DryRun: the command writes nothing. replace then gives a warning for
	// a work tree that is not clean, not a problem.
	DryRun bool
	// NoBootstrap skips the mise bootstrap of the first setup of a Mac.
	NoBootstrap bool
	// PicksOnly: the plan is for the picks only, as detect --add with no
	// tool to add. A pick merge that fails is an error also with no answer,
	// and with no answer, Plan stops after the pick merge, with no sync.
	PicksOnly bool
	// allPicks: Plan stops after the pick merge with each pick in
	// PlanResult.states, and runs no removal script (PicksOf).
	allPicks bool
	// check: Plan stops after the answers and the rules of List.Config, and
	// runs no script (CheckList).
	check bool
	// Stdout and Stderr take the output of the sync front-end: the sync of
	// Apply, and the dry run of a plan that fails. Nil discards it.
	Stdout, Stderr io.Writer
	// Step tells each step of Apply before the sync, when it is not nil.
	Step func(Step)
}

func (o Options) writers() (io.Writer, io.Writer) {
	out, errw := o.Stdout, o.Stderr
	if out == nil {
		out = io.Discard
	}
	if errw == nil {
		errw = io.Discard
	}
	return out, errw
}

// FrontEnd is the sync of a side, with its change list and its outcomes.
type FrontEnd func(args []string, stdout, stderr io.Writer) ([]target.Planned, []report.Result, fail.Code)

// FrontEndOf gives the sync of the side.
func FrontEndOf(mac bool) FrontEnd {
	if mac {
		return macos.RunWith
	}
	return repo.RunWith
}

// frontEnd gives the sync that Plan and Apply run. Tests replace it.
var frontEnd = FrontEndOf

// SyncArgs are the arguments of the front-end.
func SyncArgs(mac, dryRun, noBootstrap bool) []string {
	var args []string
	if dryRun {
		args = append(args, "--dry-run")
	}
	if mac && noBootstrap {
		args = append(args, "--no-bootstrap")
	}
	return args
}

// PlanPaths gives the path of each file of a change list.
func PlanPaths(list []target.Planned) []string {
	paths := make([]string, len(list))
	for i, p := range list {
		paths[i] = p.Path
	}
	return paths
}
