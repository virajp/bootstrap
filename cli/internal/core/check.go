package core

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/repo"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// CheckResult is the result of Check.
type CheckResult struct {
	Code fail.Code
	// Stages are the stages of the check of the repo side, in order, and Loose
	// the error and warning lines outside a stage. Both are nil on the Mac.
	Stages []repo.Stage
	Loose  []repo.Finding
	// Lines are the lines of stdout and stderr of the dry run of the Mac sync,
	// in the order of the output. They are nil on the repo side.
	Lines []string
	// Warnings are the lines of NotSelectable.
	Warnings []string
}

// Check runs bootstrap check on the side <sd>, whose clone is set: the checks
// of the repo side, or the dry run of the Mac sync. It examines the files on
// disk and writes nothing. <noBootstrap> is the flag --no-bootstrap of the Mac
// side. It sets the environment that the front-end reads, and puts it back, so
// it does not run at the same time as Plan or Apply.
func Check(sd Side, noBootstrap bool) CheckResult {
	r := CheckResult{Warnings: NotSelectable(sd)}
	folder := sd.Values
	if sd.Mac {
		folder = filepath.Dir(sd.Values)
	}
	defer setEnv("BOOTSTRAP_CLONE", sd.Clone, true)()
	defer setEnv("BOOTSTRAP_VALUES", folder, true)()
	defer setEnv("MISE_PROJECT_ROOT", sd.Root, !sd.Mac)()
	if !sd.Mac {
		r.Stages, r.Loose, r.Code = repo.Check(io.Discard, io.Discard)
		return r
	}
	var out bytes.Buffer
	r.Code = macos.Run(SyncArgs(true, true, noBootstrap), &out, &out)
	if text := strings.TrimRight(out.String(), "\n"); text != "" {
		r.Lines = strings.Split(text, "\n")
	}
	return r
}

// NotSelectable gives a warning line for each tool with selectable = false
// that the edited file of <sd> names in its [tools] table. A problem of the
// clone or of the file shows in the check itself.
func NotSelectable(sd Side) []string {
	file := sd.EditFile()
	raw, err := source.ReadTOML(file)
	if err != nil {
		return nil
	}
	tools, ok := raw.Get("tools").(*source.Obj)
	if !ok {
		return nil
	}
	idx, _ := source.Source{Root: sd.Clone, Side: sourceSide(sd.Mac)}.Open()
	if idx == nil {
		return nil
	}
	var out []string
	for _, t := range tools.Keys() {
		if m := idx.Manifests[t]; m != nil && !m.Selectable {
			out = append(out, t+" is not selectable - remove [tools."+t+"] from "+sd.Show(file)+"; a tool that needs it selects it")
		}
	}
	return out
}
