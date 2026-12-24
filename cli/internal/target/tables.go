package target

import (
	"os"
	"path/filepath"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/tomledit"
	"github.com/virajp/bootstrap/cli/internal/yqedit"
)

// AddTables writes an empty `[tools.<name>]` table into the values file
// <file> for each name of <names>, so its comments stay (the yq edit of the
// migration). A <file> that is not there is created from <head>; without
// <head>, that is an error. Through a symlink, the real file is written. It
// logs one line for each table. With a dry run, or with <listOnly> (check), it
// writes nothing and only logs the tables; a dry run also plans the file. It
// gives the code of editTOML when it cannot write.
func (e *Env) AddTables(file string, names []string, head string, listOnly bool) fail.Code {
	if len(names) == 0 {
		return fail.OK
	}
	r := e.Report
	show := e.Show(file)
	line := func(name, verb string) {
		text := "[tools." + name + "] " + verb + " " + show
		if r.Verbose() {
			r.Log(text)
		} else {
			r.Info(text)
		}
	}
	if listOnly || e.DryRun {
		if e.DryRun && !listOnly {
			real := file
			if p, err := filepath.EvalSymlinks(file); err == nil {
				real = p
			}
			e.Plan(real, report.Changed)
			e.Edited = true
		}
		for _, n := range names {
			line(n, "would be added to")
		}
		return fail.OK
	}
	var edits []yqedit.Edit
	for _, n := range names {
		edits = append(edits, yqedit.TableEdit("tools", n))
	}
	if code := e.editTOML(file, head, edits); code != fail.OK {
		return code
	}
	e.Edited = true
	for _, n := range names {
		line(n, "added to")
	}
	return fail.OK
}

// editTOML applies <edits> to the TOML file <file> (see yqedit.Apply). A <file>
// that is not there is created from <head>; without <head>, that is an error.
// Through a symlink, the real file is written. It gives 2 for an edit that
// would change another value, and 1 when it cannot write, each after a log
// line, and then the file stays as it is.
func (e *Env) editTOML(file, head string, edits []yqedit.Edit) fail.Code {
	show := e.Show(file)
	cannot := func() fail.Code {
		e.Report.Error("cannot write " + show)
		return fail.Other
	}
	real := file
	if p, err := filepath.EvalSymlinks(file); err == nil {
		real = p
	}
	in, err := os.ReadFile(real)
	mode := os.FileMode(0o644)
	switch {
	case os.IsNotExist(err) && head != "":
		in = []byte(head)
	case err != nil:
		return cannot()
	default:
		if m, err := Mode(real); err == nil {
			mode = m
		}
	}
	out, err := yqedit.Apply(in, edits)
	if err != nil {
		e.Report.Error(show + ": " + err.Error())
		return fail.CodeOf(err)
	}
	tmp, err := e.Temps.CreateNext(real)
	if err != nil || !writeMoved(tmp, real, out, mode) {
		return cannot()
	}
	return fail.OK
}

// writeMoved writes <out> to the temp file <tmp> with <mode>, then moves it
// to <real>. It tells if the write succeeded.
func writeMoved(tmp, real string, out []byte, mode os.FileMode) bool {
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		_ = os.Remove(tmp)
		return false
	}
	if err := os.Chmod(tmp, mode); err != nil {
		_ = os.Remove(tmp)
		return false
	}
	if err := Move(tmp, real); err != nil {
		_ = os.Remove(tmp)
		return false
	}
	return true
}

// SetTable sets the top-level table <key> of the TOML file <file> to the
// JSON object <value>, so each other line of the file stays. It logs one line.
// With a dry run, it writes nothing and plans the file. It gives the code of
// editTOML when it cannot write.
func (e *Env) SetTable(file, key, value string) fail.Code {
	r := e.Report
	show := e.Show(file)
	line := func(verb string) {
		text := "[" + key + "] " + verb + " in " + show
		if r.Verbose() {
			r.Log(text)
		} else {
			r.Info(text)
		}
	}
	if e.DryRun {
		real := file
		if p, err := filepath.EvalSymlinks(file); err == nil {
			real = p
		}
		e.Plan(real, report.Changed)
		e.Edited = true
		line("would change")
		return fail.OK
	}
	v, ok := tomledit.Decode(value)
	if !ok {
		r.Error("cannot write " + show)
		return fail.Other
	}
	if code := e.editTOML(file, "", []yqedit.Edit{yqedit.SetEdit(v, key)}); code != fail.OK {
		return code
	}
	e.Edited = true
	line("changed")
	return fail.OK
}
