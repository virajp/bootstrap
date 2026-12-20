package macos

import (
	"slices"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/scripts"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// runner gives the script runner of the run: the scripts run in $HOME.
func (s *state) runner() scripts.Runner {
	var run []string
	if s.idx != nil {
		run, _ = s.idx.RunnerExec()
	}
	return scripts.Runner{ToolsDir: s.src.ToolsDir(), Shown: s.src.ToolsShown(), Root: s.home, Exec: run}
}

// jobs gives one job of the script <name> for each tool of <tools>, with
// the values of <vals>.
func (s *state) jobs(name string, tools []string, vals func(string) *source.Obj) []scripts.Job {
	var out []scripts.Job
	for _, t := range tools {
		in := scripts.Input{Tool: t, Values: vals(t), Home: s.home}
		out = append(out, scripts.Job{Tool: t, Name: name, Input: in.JSON()})
	}
	return out
}

// derive runs the derive script of each tool of <tools> with the values of
// levels 1 and 2 in <base>. It keeps the derived `mise` and `mise_env`
// tables for the generator, and gives the other values.
func (s *state) derive(tools []string, base map[string]*source.Obj) (map[string]*source.Obj, error) {
	r := s.runner()
	results := r.Run(s.jobs(scripts.Derive, tools, func(t string) *source.Obj { return base[t] }))
	out := map[string]*source.Obj{}
	var probs []*fail.Error
	for _, res := range results {
		o, p := r.Derived(res)
		if p != nil {
			probs = append(probs, p...)
			continue
		}
		if res.Ran && len(res.Stderr) > 0 {
			_, _ = s.stderr.Write(res.Stderr)
		}
		if o != nil {
			out[res.Tool] = splitMise(o, res.Tool, s.derived)
		}
	}
	return out, source.Problems(probs)
}

// splitMise moves the `mise` and `mise_env` keys of the derived values <o>
// of <tool> into <into>, and gives the rest.
func splitMise(o *source.Obj, tool string, into map[string]*source.Obj) *source.Obj {
	rest, mise := source.NewObj(), source.NewObj()
	for _, k := range o.Keys() {
		if k == "mise" || k == "mise_env" {
			mise.Set(k, o.Get(k))
		} else {
			rest.Set(k, o.Get(k))
		}
	}
	if mise.Len() > 0 {
		into[tool] = mise
	}
	return rest
}

// toolVals gives the merged values of <tool>.
func (s *state) toolVals(tool string) *source.Obj {
	if v, ok := s.all.Get(tool).(*source.Obj); ok {
		return v
	}
	return source.NewObj()
}

// checks runs the check script of each selected tool. It gives 2, after the
// messages, when a script finds a problem.
func (s *state) checks() fail.Code {
	r := s.runner()
	results := r.Run(s.jobs(scripts.Check, s.res.Tools, s.toolVals))
	var probs []*fail.Error
	for _, res := range results {
		if p := r.Checked(res); p != nil {
			probs = append(probs, p...)
		} else if res.Ran && len(res.Stderr) > 0 {
			_, _ = s.stderr.Write(res.Stderr)
		}
	}
	return s.logAll(source.Problems(probs))
}

// after runs the after script of each selected tool of <stage>. It gives the
// restart reasons, as `<tool>: <reason>`, and 2 when a script fails.
func (s *state) after(stage string) ([]string, fail.Code) {
	var tools []string
	for _, t := range s.res.Tools {
		if s.inStage(stage, t) {
			tools = append(tools, t)
		}
	}
	r := s.runner()
	results := r.Run(s.jobs(scripts.After, tools, s.toolVals))
	var probs []*fail.Error
	var restart []string
	for _, res := range results {
		reason, p := r.Restart(res)
		if p != nil {
			probs = append(probs, p...)
			continue
		}
		if res.Ran && len(res.Stderr) > 0 {
			_, _ = s.stderr.Write(res.Stderr)
		}
		if reason != "" {
			restart = append(restart, res.Tool+": "+reason)
		}
	}
	return restart, s.logAll(source.Problems(probs))
}

// before runs the before script of each selected tool of the init stage
// (D25), one at a time in the order of the after scripts, with the input of
// an after script and the output streamed to the terminal. A script that
// exits with a code that is not 0 stops the run: it gives fail.Other.
func (s *state) before() fail.Code {
	r := s.runner()
	var tools []string
	for _, t := range s.res.Tools {
		if s.inStage("init", t) {
			tools = append(tools, t)
		}
	}
	for _, j := range s.jobs(scripts.Before, tools, s.toolVals) {
		if !r.Has(j.Tool, j.Name) {
			continue
		}
		s.r.Step("Running " + r.ShownPath(j.Tool, j.Name))
		code, _ := r.Stream(j, s.stdout, s.stderr)
		if code != 0 {
			s.log("%s failed with exit code %d", r.ShownPath(j.Tool, j.Name), code)
			return fail.Other
		}
	}
	return fail.OK
}

// features runs the feature script default-<feature> of the picked tool of
// each { from } choice, one after another, in the order of the picks, with
// the input of an after script. <feature> is the last segment of the key of
// the choice. A pick that is not a candidate, and a tool with no such
// script, run nothing. It prints each warning and each error, and gives the
// restart reasons, as `<tool>: <reason>`, and the count of the errors.
func (s *state) features() (restart []string, errs int) {
	r := s.runner()
	r.Jobs = 1
	for _, p := range s.picks {
		// Only a candidate runs: a selected tool that gives the from path.
		if !slices.Contains(p.Candidates, p.Tool) {
			continue
		}
		name := source.DefaultPrefix + source.LastSegment(p.Key)
		res := r.Run(s.jobs(name, []string{p.Tool}, s.toolVals))[0]
		if res.Ran && res.Code == 0 && len(res.Stderr) > 0 {
			_, _ = s.stderr.Write(res.Stderr)
		}
		warnings, errors, reason := r.Feature(res)
		for _, w := range warnings {
			s.r.Warn(p.Tool + ": " + w)
		}
		path := source.ScriptsDir + "/" + name + " of " + p.Tool
		for _, e := range errors {
			s.r.Error(p.Tool + ": " + e)
			if s.r.ObserveOutcome != nil {
				s.r.ObserveOutcome(report.Result{Kind: report.Script, Path: path, Text: e, Feature: true})
			}
		}
		errs += len(errors)
		if reason != "" {
			restart = append(restart, p.Tool+": "+reason)
		}
	}
	return restart, errs
}
