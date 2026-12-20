package migrate

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// Result is the outcome of a run. The caller calls Apply after the consent,
// else Discard, and exactly one of them.
type Result struct {
	// Changes is the change list of the steps that finished with exit 0,
	// sorted by path.
	Changes []Change
	// Items holds the open points of the step that exited 6, in the order of
	// its lines; empty when no step stopped.
	Items []Item
	// Format is the format after the steps that finished; 0 when the run
	// has no values file.
	Format int
	// Versions is the version record of each selected tool after the steps
	// that finished; nil when no tool step was planned.
	Versions map[string]int
	// Ran lists the steps that finished with exit 0, in order.
	Ran []string

	side string
	tmp  string // The Mac save, until Apply or Discard; "" on the repo side.
	sv   *saver
}

// Stopped tells if a step stopped the run for a decision (exit 6).
func (r *Result) Stopped() bool { return len(r.Items) > 0 }

// Apply writes the change list: into the real repository on the repo side;
// on the Mac side the changes are in place, and the save goes.
func (r *Result) Apply() error {
	if r.side == Macos {
		return r.close()
	}
	return Apply(r.Changes)
}

// Discard drops the change list: on the Mac side, each saved path goes back
// as it was before the run. The repo side wrote nothing.
func (r *Result) Discard() error {
	if r.side != Macos || r.sv == nil {
		return r.close()
	}
	if err := r.sv.restore(r.sv.orig); err != nil {
		return kept(err, r.tmp)
	}
	return r.close()
}

// kept gives the error <err> of a put back that failed: the save of the run
// stays in <tmp>, and the error names it.
func kept(err error, tmp string) error {
	return fail.Wrap(fail.Other, err, "the files of the run are not all back: the save stays in %s", filepath.Join(tmp, "save"))
}

func (r *Result) close() error {
	if r.tmp == "" {
		return nil
	}
	err := os.RemoveAll(r.tmp)
	r.tmp, r.sv = "", nil
	return err
}

// runner is the state of one run.
type runner struct {
	o        Options
	tmp      string // The folder of the run, below the cache.
	cwd      string // The working folder of a step.
	values   string // The values folder, as a step sees it.
	manifest string // The manifest, as a step sees it.
	oldMan   string
	gitDir   string // Repo side: the real git folder.
	copied   map[string]bool
	sv       *saver // Mac side.
	// sig gets SIGINT, SIGTERM and SIGHUP during the in-place run of the
	// Mac side, so the put back still runs; got is the first signal.
	sig   chan os.Signal
	got   os.Signal
	paths map[string]bool
	// stopped is the change list of the repo side before the step that
	// exited 6.
	stopped []Change
}

// start makes the folder of the run: the scratch copy of the repository, or
// the save of the values folder of the Mac.
func start(o Options) (*runner, error) {
	if o.Side != Repo && o.Side != Macos {
		return nil, fail.New(fail.Other, "the side %q is not %s or %s", o.Side, Repo, Macos)
	}
	if err := os.MkdirAll(o.Cache, 0o755); err != nil {
		return nil, fail.Wrap(fail.Other, err, "cannot create %s", o.Cache)
	}
	tmp, err := os.MkdirTemp(o.Cache, "migrate.")
	if err != nil {
		return nil, fail.Wrap(fail.Other, err, "cannot create a scratch folder")
	}
	r := &runner{o: o, tmp: tmp, paths: map[string]bool{}}
	if o.Side == Macos {
		r.cwd, r.values, r.manifest = o.Root, o.Values, o.Manifest
		r.sv = &saver{dir: filepath.Join(tmp, "save")}
		r.sig = make(chan os.Signal, 1)
		signal.Notify(r.sig, stopSignals()...)
		if err := r.sv.add(o.Values, true); err != nil {
			signal.Stop(r.sig)
			_ = os.RemoveAll(tmp)
			return nil, err
		}
		return r, nil
	}
	r.cwd = filepath.Join(tmp, "tree")
	if err := r.copyRepo(); err != nil {
		_ = os.RemoveAll(tmp)
		return nil, err
	}
	var ok bool
	if r.values, ok = r.inTree(o.Values); !ok {
		_ = os.RemoveAll(tmp)
		return nil, fail.New(fail.Usage, "the values folder %s is not below %s", o.Values, o.Root)
	}
	r.manifest, _ = r.inTree(o.Manifest)
	r.oldMan, _ = r.inTree(o.OldManifest)
	return r, nil
}

// inTree gives the path of the real path <p> as a step sees it: in the
// scratch copy on the repo side. "" stays "".
func (r *runner) inTree(p string) (string, bool) {
	if p == "" || r.o.Side == Macos {
		return p, true
	}
	rp, err := filepath.Rel(r.o.Root, p)
	if err != nil || rp == ".." || strings.HasPrefix(rp, "../") {
		return "", false
	}
	return filepath.Join(r.cwd, rp), true
}

// Run runs the steps of a migration: the format steps from the format of
// the values file + 1 (the format itself when it is above 1, D59) to the
// newest, then, from the values in their newest form, the steps of each
// selected tool in name order, each from its recorded version + 1 to its
// version (D7, D16, D31, D44). A failure of a step leaves the real files as
// they were (code 2). A step that exits 6 stops the run: the result holds
// its items and the changes of the steps before it.
func Run(o Options) (*Result, error) {
	r, err := start(o)
	if err != nil {
		return nil, err
	}
	res, err := r.migrate()
	return r.end(res, err)
}

// Remove runs the removal script of each tool of <tools> that has one, in
// name order, with the protocol of a step (D17). The versions of the result
// are the records of the manifest without the dropped tools.
func Remove(o Options, tools []string) (*Result, error) {
	r, err := start(o)
	if err != nil {
		return nil, err
	}
	res, err := r.remove(tools)
	return r.end(res, err)
}

// end gives the result of a run: the change list, and on the Mac side the
// put back of a stopped step or of a failure.
func (r *runner) end(res *Result, err error) (*Result, error) {
	if r.o.Side == Repo {
		switch {
		case err == nil && res.Stopped():
			res.Changes = r.stopped
		case err == nil:
			res.Changes, err = r.diffRepo()
		}
		if res != nil {
			res.side = Repo
		}
		if rerr := os.RemoveAll(r.tmp); err == nil && rerr != nil {
			err = fail.Wrap(fail.Other, rerr, "cannot remove %s", r.tmp)
		}
		if err != nil {
			return nil, err
		}
		return res, nil
	}
	defer signal.Stop(r.sig)
	if err == nil {
		err = r.interrupted()
	}
	if err == nil {
		res.Changes, err = r.sv.diff()
	}
	if err != nil || r.o.DryRun {
		if rerr := r.sv.restore(r.sv.orig); rerr != nil {
			return nil, errors.Join(err, kept(rerr, r.tmp))
		}
		_ = os.RemoveAll(r.tmp)
		if err != nil {
			return nil, err
		}
		res.side = Macos
		return res, nil
	}
	res.side, res.tmp, res.sv = Macos, r.tmp, r.sv
	return res, nil
}

// stopSignals gives the signals that stop the in-place run: SIGINT, SIGTERM
// and SIGHUP, but not SIGHUP when it is ignored (nohup), because Notify
// would undo that.
func stopSignals() []os.Signal {
	sigs := []os.Signal{os.Interrupt, syscall.SIGTERM}
	if !signal.Ignored(syscall.SIGHUP) {
		sigs = append(sigs, syscall.SIGHUP)
	}
	return sigs
}

// stopGrace is the time a step has to end after the run sends it the
// signal; then the run kills it.
var stopGrace = 5 * time.Second

// interrupted gives the error of a signal that came during the run, or nil.
func (r *runner) interrupted() error {
	if r.got == nil {
		select {
		case r.got = <-r.sig:
		default:
		}
	}
	if r.got == nil {
		return nil
	}
	return fail.New(fail.Other, "the run stopped on the signal %s", r.got)
}

func (r *runner) migrate() (*Result, error) {
	steps, newest, err := FormatSteps(r.o.Clone, r.o.Side)
	if err != nil {
		return nil, err
	}
	oldValues, _ := r.inTree(r.o.OldValues)
	valuesFile, _ := r.inTree(r.o.ValuesFile)
	format, err := FormatOf(oldValues, valuesFile)
	if err != nil {
		return nil, err
	}
	res := &Result{Format: format}
	if format == 0 {
		return res, nil
	}
	// D59: a file at format N > 1 runs the step N again, then each step
	// above it. A clean file finishes the step N unchanged (D54), and a file
	// with leftovers of an older form gets them migrated.
	first := format + 1
	if format > 1 && format <= newest {
		first = format
	}
	for n := first; n <= newest; n++ {
		s, ok := steps[n]
		if !ok && n == format {
			continue // A clone with no step of the format of the file: nothing to run again.
		}
		if !ok {
			return nil, fail.New(fail.Usage, "the clone has no format step %s/migrations/%d.py", r.o.Side, n)
		}
		sel := ""
		if n-1 >= r.o.SelectionFrom && r.o.Selection != nil {
			if sel, err = r.selection(); err != nil {
				return nil, err
			}
		}
		items, err := r.step(s, sel)
		if err != nil {
			return nil, err
		}
		if len(items) > 0 {
			res.Items = items
			return res, nil
		}
		res.Format = n
		res.Ran = append(res.Ran, s.Shown)
	}
	if r.o.Selection == nil {
		return res, nil
	}
	selected, err := r.o.Selection(r.values)
	if err != nil {
		return nil, err
	}
	recs, err := r.records()
	if err != nil {
		return nil, err
	}
	sel, err := r.writeSelection(selected)
	if err != nil {
		return nil, err
	}
	tools := append([]Tool{}, selected.Tools...)
	sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })
	res.Versions = map[string]int{}
	for _, t := range tools {
		version := max(t.Version, 1)
		if recs.New(t.Name) {
			res.Versions[t.Name] = version
		} else {
			res.Versions[t.Name] = recs.Version(t.Name)
		}
	}
	for _, t := range tools {
		if recs.New(t.Name) {
			continue
		}
		steps, _, err := ToolSteps(r.o.Clone, r.o.Side, t.Name)
		if err != nil {
			return nil, err
		}
		version := max(t.Version, 1)
		for n := recs.Version(t.Name) + 1; n <= version; n++ {
			s, ok := steps[n]
			if !ok {
				continue // D15: a tool has one catch-up script for its version.
			}
			items, err := r.step(s, sel)
			if err != nil {
				return nil, err
			}
			if len(items) > 0 {
				res.Items = items
				return res, nil
			}
			res.Ran = append(res.Ran, s.Shown)
			res.Versions[t.Name] = n
		}
		res.Versions[t.Name] = max(res.Versions[t.Name], version)
	}
	return res, nil
}

func (r *runner) remove(tools []string) (*Result, error) {
	oldValues, _ := r.inTree(r.o.OldValues)
	valuesFile, _ := r.inTree(r.o.ValuesFile)
	format, err := FormatOf(oldValues, valuesFile)
	if err != nil {
		return nil, err
	}
	res := &Result{Format: format}
	recs, err := r.records()
	if err != nil {
		return nil, err
	}
	sel := ""
	if r.o.Selection != nil {
		selected, err := r.o.Selection(r.values)
		if err != nil {
			return nil, err
		}
		if sel, err = r.writeSelection(selected); err != nil {
			return nil, err
		}
	}
	names := append([]string{}, tools...)
	sort.Strings(names)
	for _, t := range names {
		_, script, err := ToolSteps(r.o.Clone, r.o.Side, t)
		if err != nil {
			return nil, err
		}
		if script == "" {
			continue
		}
		s := Step{Tool: t, Path: script, Shown: rel(r.o.Clone, script)}
		items, err := r.step(s, sel)
		if err != nil {
			return nil, err
		}
		if len(items) > 0 {
			res.Items = items
			return res, nil
		}
		res.Ran = append(res.Ran, s.Shown)
	}
	res.Versions = map[string]int{}
	for t, n := range recs.Versions {
		if !contains(names, t) {
			res.Versions[t] = n
		}
	}
	return res, nil
}

// records reads the manifest as a step sees it, or the old manifest when it
// is missing.
func (r *runner) records() (Records, error) {
	p := r.manifest
	if _, err := os.Stat(p); err != nil && r.oldMan != "" {
		p = r.oldMan
	}
	if p == "" {
		return Records{Versions: map[string]int{}, Files: map[string]bool{}}, nil
	}
	return ReadRecords(p)
}

// selection reads the selection of the values as a step sees them, and
// writes it into the file of BOOTSTRAP_SELECTION.
func (r *runner) selection() (string, error) {
	s, err := r.o.Selection(r.values)
	if err != nil {
		return "", err
	}
	return r.writeSelection(s)
}

func (r *runner) writeSelection(s Selection) (string, error) {
	for i := range s.Tools {
		if s.Tools[i].Install == nil {
			s.Tools[i].Install = []string{}
		}
		if s.Tools[i].InstallEnv == nil {
			s.Tools[i].InstallEnv = map[string][]string{}
		}
	}
	if s.Tools == nil {
		s.Tools = []Tool{}
	}
	sort.Slice(s.Tools, func(i, j int) bool { return s.Tools[i].Name < s.Tools[j].Name })
	b, err := json.Marshal(s)
	if err != nil {
		return "", fail.Wrap(fail.Other, err, "cannot write the selection")
	}
	p := filepath.Join(r.tmp, "selection.json")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		return "", fail.Wrap(fail.Other, err, "cannot write the selection")
	}
	return p, nil
}

// pathsOf reads the # PATHS header lines of the script <path>: each path
// relative to the root, with no .. part.
func pathsOf(s Step) ([]string, error) {
	f, err := os.Open(s.Path)
	if err != nil {
		return nil, fail.Wrap(fail.Other, err, "cannot read %s", s.Shown)
	}
	defer func() { _ = f.Close() }()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		t := strings.TrimSpace(sc.Text())
		if t != "" && !strings.HasPrefix(t, "#") {
			break
		}
		rest, ok := strings.CutPrefix(t, "# PATHS")
		if !ok {
			rest, ok = strings.CutPrefix(t, "#PATHS")
		}
		if !ok || rest != "" && rest[0] != ' ' && rest[0] != '\t' {
			continue
		}
		for _, p := range strings.Fields(rest) {
			c := filepath.Clean(p)
			if filepath.IsAbs(p) || c == "." || c == ".." || strings.HasPrefix(c, "../") || strings.Contains(p, "/../") || strings.HasSuffix(p, "/..") {
				return nil, fail.New(fail.Usage, "%s: the path %s of # PATHS is not a relative path with no .. part", s.Shown, p)
			}
			out = append(out, c)
		}
	}
	return out, sc.Err()
}

// step runs the step <s>: first the save or the copy of its # PATHS. It
// gives the items of an exit 6.
func (r *runner) step(s Step, selection string) ([]Item, error) {
	paths, err := pathsOf(s)
	if err != nil {
		return nil, err
	}
	for _, p := range paths {
		if r.paths[p] {
			continue
		}
		r.paths[p] = true
		if r.o.Side == Repo {
			err = r.copyPath(p)
		} else {
			err = r.sv.add(filepath.Join(r.o.Root, p), false)
		}
		if err != nil {
			return nil, err
		}
	}
	// D9: the changes of a step that stops go. On the Mac side its paths go
	// back; on the repo side the change list is the one before the step.
	var before []entry
	var changes []Change
	if r.sv != nil {
		before, err = r.sv.snapshot()
	} else {
		changes, err = r.diffRepo()
	}
	if err != nil {
		return nil, err
	}
	items, err := r.exec(s, selection)
	if err == nil && len(items) > 0 {
		if r.sv != nil {
			err = r.sv.restore(before)
		} else {
			r.stopped = changes
		}
	}
	return items, err
}

// env gives the environment of a step.
func (r *runner) env(selection string) []string {
	base := r.o.Environ
	if base == nil {
		base = os.Environ()
	}
	drop := []string{
		"BOOTSTRAP_BIN", "BOOTSTRAP_CLONE", "BOOTSTRAP_VALUES", "BOOTSTRAP_SIDE",
		"BOOTSTRAP_MANIFEST", "BOOTSTRAP_SELECTION", "GIT_OPTIONAL_LOCKS",
		"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR",
	}
	var out []string
	for _, kv := range base {
		name, _, _ := strings.Cut(kv, "=")
		if !contains(drop, name) {
			out = append(out, kv)
		}
	}
	out = append(out,
		"BOOTSTRAP_BIN="+r.o.Bin, "BOOTSTRAP_CLONE="+r.o.Clone,
		"BOOTSTRAP_VALUES="+r.values, "BOOTSTRAP_SIDE="+r.o.Side,
		"BOOTSTRAP_MANIFEST="+r.manifest, "GIT_OPTIONAL_LOCKS=0",
	)
	if selection != "" {
		out = append(out, "BOOTSTRAP_SELECTION="+selection)
	}
	if r.o.Side == Repo {
		out = append(out, "GIT_DIR="+r.gitDir, "GIT_WORK_TREE="+r.cwd)
		out = trustTree(out, r.cwd)
	}
	return out
}

// trustVar is the mise setting of the paths that mise trusts by path, also
// in paranoid mode.
const trustVar = "MISE_TRUSTED_CONFIG_PATHS"

// trustTree adds the scratch tree <tree> to the trusted paths of mise in
// <env>, after the paths that <env> already trusts: the tree is a copy of the
// repository that the engine made, and the exec prefix runs mise in it. The
// global trust does not change, and no other path is trusted.
func trustTree(env []string, tree string) []string {
	var paths []string
	out := env[:0:0]
	for _, kv := range env {
		if old, ok := strings.CutPrefix(kv, trustVar+"="); ok {
			if old != "" {
				paths = append(paths, old)
			}
			continue
		}
		out = append(out, kv)
	}
	paths = append(paths, tree)
	return append(out, trustVar+"="+strings.Join(paths, string(filepath.ListSeparator)))
}

// exec runs the script of <s> through its shebang, after the exec prefix,
// with no stdin. Exit 0 is done, exit 6 with item lines is a stop, and each
// other exit is a failure with code 2.
func (r *runner) exec(s Step, selection string) ([]Item, error) {
	args := append(append([]string{}, r.o.Exec...), s.Path)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = r.cwd
	cmd.Env = r.env(selection)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := r.wait(cmd)
	if serr := r.interrupted(); serr != nil {
		return nil, fail.Wrap(fail.Other, serr, "%s", s.Shown)
	}
	code := 0
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return nil, fail.Wrap(fail.Usage, err, "%s could not start", s.Shown)
		}
		code = ee.ExitCode()
	}
	var lines []string
	for _, l := range strings.Split(stdout.String(), "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	switch code {
	case 0:
		if len(lines) > 0 {
			return nil, fail.New(fail.Usage, "%s exited 0 and printed %q: a step prints items only with exit 6", s.Shown, lines[0])
		}
		return nil, nil
	case int(fail.Decision):
		if len(lines) == 0 {
			return nil, fail.New(fail.Usage, "%s exited 6 and printed no item", s.Shown)
		}
		items := make([]Item, 0, len(lines))
		for _, l := range lines {
			it, err := parseItem(l)
			if err != nil {
				return nil, fail.New(fail.Usage, "%s printed a line that is not an item: %s", s.Shown, err)
			}
			it.Step = s.Shown
			items = append(items, it)
		}
		return items, nil
	}
	var errs []error
	for _, l := range strings.Split(stderr.String(), "\n") {
		if strings.TrimSpace(l) != "" {
			errs = append(errs, fail.New(fail.Usage, "%s: %s", s.Shown, l))
		}
	}
	errs = append(errs, fail.New(fail.Usage, "%s failed with exit code %d", s.Shown, code))
	return nil, errors.Join(errs...)
}

// wait runs <cmd>. On the Mac side, the step runs in its own process group,
// and a stop signal during the run goes on to that group, so the run then
// stops and the put back runs. A step that has not ended after stopGrace, or
// after a second signal, is killed with its group. After a signal, wait
// returns only when each process of the group is gone, so no child of the
// step writes to HOME during the put back.
func (r *runner) wait(cmd *exec.Cmd) error {
	if r.sig == nil {
		return cmd.Run()
	}
	if err := r.interrupted(); err != nil {
		return err
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = stopGrace
	if err := cmd.Start(); err != nil {
		return err
	}
	pgid := cmd.Process.Pid
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case r.got = <-r.sig:
		if s, ok := r.got.(syscall.Signal); ok {
			_ = syscall.Kill(-pgid, s)
		}
	}
	timer := time.NewTimer(stopGrace)
	defer timer.Stop()
	var err error
	ended := false
	select {
	case err = <-done:
		ended = true
	case <-timer.C:
	case <-r.sig:
	}
	if !ended {
		_ = syscall.Kill(-pgid, syscall.SIGKILL)
		err = <-done
	}
	for syscall.Kill(-pgid, syscall.SIGKILL) == nil {
		time.Sleep(10 * time.Millisecond)
	}
	return err
}

// parseItem reads one item line: a JSON object with the strings id, file
// and question (not empty), and the optional strings key and instruction.
func parseItem(line string) (Item, error) {
	dec := json.NewDecoder(strings.NewReader(line))
	dec.DisallowUnknownFields()
	var raw struct {
		ID          *string `json:"id"`
		File        *string `json:"file"`
		Key         *string `json:"key"`
		Question    *string `json:"question"`
		Instruction *string `json:"instruction"`
	}
	if err := dec.Decode(&raw); err != nil {
		return Item{}, fmt.Errorf("%q: %w", line, err)
	}
	if dec.More() {
		return Item{}, fmt.Errorf("%q: more than one JSON value", line)
	}
	it := Item{}
	for _, f := range []struct {
		name string
		v    *string
		to   *string
	}{{"id", raw.ID, &it.ID}, {"file", raw.File, &it.File}, {"question", raw.Question, &it.Question}} {
		if f.v == nil || *f.v == "" {
			return Item{}, fmt.Errorf("%q: no %s", line, f.name)
		}
		*f.to = *f.v
	}
	if raw.Key != nil {
		it.Key = *raw.Key
	}
	if raw.Instruction != nil {
		it.Instruction = *raw.Instruction
	}
	return it, nil
}
