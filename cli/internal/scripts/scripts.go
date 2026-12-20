// Package scripts runs the scripts of a tool: the files `derive`, `check`,
// `after`, `detect`, `inventory`, `migrate-<tool>` and `default-<feature>` in
// `<side>/tools/<tool>/scripts/` of
// the clone. The engine never copies them. Each one runs as `bash <path>`
// with the environment of the exec prefix of [runner] (`mise x`) in its
// folder, which mise resolves once
// for each folder of a Run, in the target root, with one JSON object on
// stdin. The jobs run in parallel, and the
// results come back in the order of the jobs. A job can run in a folder
// below the root (Job.Dir); detect runs one time, in the root, with the
// candidate folders of the repo in its input.
// Contract: docs/design/cli.md ("The scripts of a tool").
package scripts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// The names of the scripts.
const (
	Derive = "derive"
	Check  = "check"
	After  = "after"
	Detect = "detect"
	// Inventory lists the installed install entries of a Mac tool (mac
	// detect).
	Inventory = source.InventoryScript
	// Before runs in the first setup of a Mac, before [runner] bootstrap
	// (D25).
	Before = source.BeforeScript
)

// Entry is an install entry as a script gets it and prints it: its key and
// its via (D43).
type Entry struct {
	Key string `json:"key"`
	Via string `json:"via"`
}

// Dir is the folder of the scripts in a tool folder.
const Dir = source.ScriptsDir

// Member is one member of a repository, as a script gets it.
type Member struct {
	Name   string `json:"name"`
	Folder string `json:"folder"`
	Type   string `json:"type"`
}

// Repo is the `repo` object of the input on the repo side.
type Repo struct {
	Root    string   `json:"root"`
	Name    string   `json:"name"`
	Members []Member `json:"members"`
}

// Input is the JSON object on stdin. Repo is for the repo side, Home for the
// Mac side.
type Input struct {
	Tool   string
	Values *source.Obj
	Repo   *Repo
	Home   string
	// Folders are the candidate folders of a workspace reader and of a
	// detect script; nil leaves the key out.
	Folders []string
	// Declared are the folders of the declared projects of the tool, for a
	// detect script; nil leaves the key out.
	Declared []string
	// Install are the [install] entries of the catalog, for an inventory
	// script; nil leaves the key out.
	Install []Entry
}

// JSON gives the text of the input.
func (in Input) JSON() []byte {
	var b strings.Builder
	tool, _ := json.Marshal(in.Tool)
	b.WriteString(`{"tool":` + string(tool) + `,"values":`)
	if in.Values == nil {
		b.WriteString("{}")
	} else {
		b.WriteString(source.JSON(in.Values))
	}
	if in.Repo != nil {
		if in.Repo.Members == nil {
			in.Repo.Members = []Member{}
		}
		r, _ := json.Marshal(in.Repo)
		b.WriteString(`,"repo":` + string(r))
	} else {
		h, _ := json.Marshal(in.Home)
		b.WriteString(`,"home":` + string(h))
	}
	if in.Folders != nil {
		f, _ := json.Marshal(in.Folders)
		b.WriteString(`,"folders":` + string(f))
	}
	if in.Declared != nil {
		f, _ := json.Marshal(in.Declared)
		b.WriteString(`,"declared":` + string(f))
	}
	if in.Install != nil {
		p, _ := json.Marshal(in.Install)
		b.WriteString(`,"install":` + string(p))
	}
	b.WriteString("}")
	return []byte(b.String())
}

// Job is one script to run. Dir is the folder where it runs, relative to
// the Root of the runner; empty is the Root.
type Job struct {
	Tool  string
	Name  string
	Input []byte
	Dir   string
}

// Result is the result of one job. Ran is false when the tool has no such
// script.
type Result struct {
	Tool   string
	Name   string
	Ran    bool
	Code   int // The exit code; -1 when the script could not start.
	Stdout []byte
	Stderr []byte
}

// Runner holds what each job of a run shares.
type Runner struct {
	ToolsDir string // The absolute folder of the tools of the side.
	Shown    string // That folder in a message, for example repo/tools.
	Root     string // The folder where each script runs, below which a job can name its Dir.
	Jobs     int    // The number of jobs at a time; 0 is BOOTSTRAP_JOBS, else 2 × the CPU count.
	// Exec is the prefix of each tool call, exec of [runner] of the side;
	// nil: each script runs with bash and the environment of the engine
	// (D7).
	Exec []string

	envs *envCache // The mise environment of each folder of one Run.
}

// envCache holds the mise environment of each folder of one Run, so that
// mise resolves a folder once and not once for each script.
type envCache struct {
	mu   sync.Mutex
	dirs map[string]*dirEnv
}

// dirEnv is the environment of one folder: the variables and the bash of
// its PATH. env is nil when `<prefix> env -0` failed.
type dirEnv struct {
	once sync.Once
	env  []string
	bash string
}

// env gives the environment that the exec prefix <prefix> gives in <dir>,
// and the bash of its PATH. It runs `<prefix> env -0` once for each folder,
// so mise also installs the missing tools, as for `<prefix> bash`. On a
// failure it gives nil.
func (c *envCache) env(dir string, prefix []string) ([]string, string) {
	c.mu.Lock()
	d := c.dirs[dir]
	if d == nil {
		d = &dirEnv{}
		c.dirs[dir] = d
	}
	c.mu.Unlock()
	d.once.Do(func() {
		cmd := command(prefix, "env", "-0")
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			return
		}
		d.env = strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
		d.bash = "bash"
		for _, kv := range d.env {
			if path, ok := strings.CutPrefix(kv, "PATH="); ok {
				d.bash = findBash(path)
			}
		}
	})
	return d.env, d.bash
}

// command is the command <args> after <prefix>.
func command(prefix []string, args ...string) *exec.Cmd {
	full := append(append([]string(nil), prefix...), args...)
	return exec.Command(full[0], full[1:]...)
}

// findBash gives the first executable bash of <path>, else "bash".
func findBash(path string) string {
	for _, p := range filepath.SplitList(path) {
		b := filepath.Join(p, "bash")
		if st, err := os.Stat(b); err == nil && st.Mode().IsRegular() && st.Mode()&0o111 != 0 {
			return b
		}
	}
	return "bash"
}

// Path gives the absolute path of the script <name> of <tool>.
func (r Runner) Path(tool, name string) string {
	return filepath.Join(r.ToolsDir, tool, Dir, name)
}

// ShownPath gives the script as a message names it.
func (r Runner) ShownPath(tool, name string) string {
	return r.Shown + "/" + tool + "/" + Dir + "/" + name
}

// Has tells if <tool> has the script <name>.
func (r Runner) Has(tool, name string) bool {
	st, err := os.Stat(r.Path(tool, name))
	return err == nil && st.Mode().IsRegular()
}

// Run runs the jobs, at most Jobs at a time, and gives their results in the
// order of the jobs.
func (r Runner) Run(jobs []Job) []Result {
	out := make([]Result, len(jobs))
	limit := r.Jobs
	if limit <= 0 {
		// --jobs of the command sets BOOTSTRAP_JOBS.
		limit, _ = strconv.Atoi(os.Getenv("BOOTSTRAP_JOBS"))
	}
	if limit <= 0 {
		limit = 2 * runtime.NumCPU()
	}
	if r.envs == nil {
		r.envs = &envCache{dirs: map[string]*dirEnv{}}
	}
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, j := range jobs {
		out[i] = Result{Tool: j.Tool, Name: j.Name}
		if !r.Has(j.Tool, j.Name) {
			continue
		}
		wg.Add(1)
		go func(i int, j Job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i] = r.one(j)
		}(i, j)
	}
	wg.Wait()
	return out
}

func (r Runner) one(j Job) Result {
	res := Result{Tool: j.Tool, Name: j.Name, Ran: true}
	dir := r.Root
	if j.Dir != "" && j.Dir != "." {
		dir = filepath.Join(r.Root, j.Dir)
	}
	// Without the environment of the folder, the job runs as `<prefix>
	// bash`, so the error of the runner stays the same. Without a prefix,
	// it runs with bash and the environment of the engine (D7).
	var cmd *exec.Cmd
	if len(r.Exec) == 0 {
		cmd = exec.Command("bash", r.Path(j.Tool, j.Name))
	} else if env, bash := r.envs.env(dir, r.Exec); env != nil {
		cmd = exec.Command(bash, r.Path(j.Tool, j.Name))
		cmd.Env = env
	} else {
		cmd = command(r.Exec, "bash", r.Path(j.Tool, j.Name))
	}
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(j.Input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res.Stdout, res.Stderr = stdout.Bytes(), stderr.Bytes()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			res.Code = ee.ExitCode()
		} else {
			res.Code = -1
			res.Stderr = append(res.Stderr, []byte(err.Error()+"\n")...)
		}
	}
	return res
}

// Stream runs the job <j> alone, with bash and the environment of the
// engine (no exec prefix: a before script runs before [runner] bootstrap
// installs the tools of the prefix, D25), its stdout and stderr streamed to
// <stdout> and <stderr>. It gives the exit code (-1 when the script did not
// start, with the error on <stderr>), and false when the tool has no such
// script.
func (r Runner) Stream(j Job, stdout, stderr io.Writer) (int, bool) {
	if !r.Has(j.Tool, j.Name) {
		return 0, false
	}
	cmd := exec.Command("bash", r.Path(j.Tool, j.Name))
	cmd.Dir = r.Root
	if j.Dir != "" && j.Dir != "." {
		cmd.Dir = filepath.Join(r.Root, j.Dir)
	}
	cmd.Stdin = bytes.NewReader(j.Input)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode(), true
		}
		_, _ = fmt.Fprintln(stderr, err.Error())
		return -1, true
	}
	return 0, true
}

// lines gives the lines of <b> that are not empty.
func lines(b []byte) []string {
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

// failed gives the message of a script that failed in a way that its kind
// does not allow, with code 2, and the stderr lines of the script.
func (r Runner) failed(res Result, what string) []*fail.Error {
	var probs []*fail.Error
	for _, l := range lines(res.Stderr) {
		probs = append(probs, fail.New(fail.Usage, "%s: %s", r.ShownPath(res.Tool, res.Name), l))
	}
	return append(probs, fail.New(fail.Usage, "%s %s", r.ShownPath(res.Tool, res.Name), what))
}

// Derived reads the result of a derive script: a JSON object. It gives nil
// and no problem when the script did not run.
func (r Runner) Derived(res Result) (*source.Obj, []*fail.Error) {
	if !res.Ran {
		return nil, nil
	}
	if res.Code != 0 {
		return nil, r.failed(res, fmt.Sprintf("failed with exit code %d", res.Code))
	}
	o, err := FromJSON(res.Stdout)
	if err != nil {
		return nil, r.failed(res, "did not print a JSON object: "+err.Error())
	}
	return o, nil
}

// Checked reads the result of a check script: exit 0, or the lines of
// stdout as messages and exit 2. Each message has code 2.
func (r Runner) Checked(res Result) []*fail.Error {
	if !res.Ran || res.Code == 0 {
		return nil
	}
	if res.Code == 2 {
		var probs []*fail.Error
		for _, l := range lines(res.Stdout) {
			probs = append(probs, fail.New(fail.Usage, "check script of %s: %s", res.Tool, l))
		}
		if len(probs) == 0 {
			probs = append(probs, fail.New(fail.Usage, "%s found a problem and printed no message", r.ShownPath(res.Tool, res.Name)))
		}
		return probs
	}
	return r.failed(res, fmt.Sprintf("failed with exit code %d", res.Code))
}

// Restart reads the result of an after script: `{ "restart": "<reason>" }`
// asks for a new terminal. It gives the reason, or empty.
func (r Runner) Restart(res Result) (string, []*fail.Error) {
	if !res.Ran {
		return "", nil
	}
	if res.Code != 0 {
		return "", r.failed(res, fmt.Sprintf("failed with exit code %d", res.Code))
	}
	if strings.TrimSpace(string(res.Stdout)) == "" {
		return "", nil
	}
	o, err := FromJSON(res.Stdout)
	if err != nil {
		return "", r.failed(res, "did not print a JSON object: "+err.Error())
	}
	v, has := o.Lookup("restart")
	if !has || v == nil {
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", r.failed(res, "printed a restart that is not a string")
	}
	return s, nil
}

// Listed is the result of an inventory script: the entries that the user
// installed, the other entries on the machine, and the lines for the user.
type Listed struct {
	Installed, Present []Entry
	Notes              []string
}

// Listing reads the result of an inventory script: one JSON object with the
// optional keys installed and present, each a list of {"key", "via"}
// objects of strings, and notes, a list of strings (D43); a missing list is
// empty. An exit code that is not 0, or stdout that is not
// such an object, gives problems with code 2. A script that did not run
// gives nothing.
func (r Runner) Listing(res Result) (Listed, []*fail.Error) {
	var out Listed
	if !res.Ran {
		return out, nil
	}
	if res.Code != 0 {
		return out, r.failed(res, fmt.Sprintf("failed with exit code %d", res.Code))
	}
	o, err := FromJSON(res.Stdout)
	if err != nil {
		return out, r.failed(res, "did not print a JSON object: "+err.Error())
	}
	for _, k := range o.Keys() {
		var dst *[]Entry
		switch k {
		case "installed":
			dst = &out.Installed
		case "present":
			dst = &out.Present
		case "notes":
		default:
			return Listed{}, r.failed(res, "printed the key "+k+" - the keys are installed, present and notes")
		}
		list, ok := o.Get(k).([]any)
		if k == "notes" {
			for _, e := range list {
				s, isStr := e.(string)
				if !isStr {
					ok = false
					break
				}
				out.Notes = append(out.Notes, s)
			}
			if !ok {
				return Listed{}, r.failed(res, "printed notes that is not a list of strings")
			}
			continue
		}
		bad := r.failed(res, "printed "+k+" that is not a list of {\"key\", \"via\"} objects of strings")
		if !ok {
			return Listed{}, bad
		}
		for _, e := range list {
			m, isObj := e.(*source.Obj)
			if !isObj || m.Len() != 2 {
				return Listed{}, bad
			}
			key, kok := m.Get("key").(string)
			via, vok := m.Get("via").(string)
			if !kok || !vok || key == "" || via == "" {
				return Listed{}, bad
			}
			*dst = append(*dst, Entry{Key: key, Via: via})
		}
	}
	return out, nil
}

// Feature reads the result of a feature script (default-<feature>). A
// feature script never stops the sync: each problem is one of its errors.
// Its stdout is empty or one JSON object with the optional keys warnings and
// errors (lists of strings) and restart (a string). An exit code that is not
// 0 gives one error that names the script and one error for each stderr
// line; stdout that is not such an object gives one error that names the
// script. A script that did not run gives nothing. The caller writes the
// stderr of a script with exit code 0.
func (r Runner) Feature(res Result) (warnings, errors []string, restart string) {
	if !res.Ran {
		return nil, nil, ""
	}
	shown := r.ShownPath(res.Tool, res.Name)
	if res.Code != 0 {
		errors = append(errors, fmt.Sprintf("%s failed with exit code %d", shown, res.Code))
		for _, l := range lines(res.Stderr) {
			errors = append(errors, shown+": "+l)
		}
		return nil, errors, ""
	}
	if strings.TrimSpace(string(res.Stdout)) == "" {
		return nil, nil, ""
	}
	bad := func(reason string) ([]string, []string, string) {
		return nil, []string{shown + " did not print a valid result: " + reason}, ""
	}
	o, err := FromJSON(res.Stdout)
	if err != nil {
		return bad(err.Error())
	}
	for _, k := range o.Keys() {
		v := o.Get(k)
		switch k {
		case "warnings", "errors":
			list, ok := v.([]any)
			if !ok {
				return bad(k + " is not a list of strings")
			}
			var out []string
			for _, e := range list {
				s, ok := e.(string)
				if !ok {
					return bad(k + " is not a list of strings")
				}
				out = append(out, s)
			}
			if k == "warnings" {
				warnings = out
			} else {
				errors = out
			}
		case "restart":
			s, ok := v.(string)
			if !ok {
				return bad("restart is not a string")
			}
			restart = s
		default:
			return bad("the key " + k + " is not warnings, errors or restart")
		}
	}
	return warnings, errors, restart
}

// FromJSON decodes a JSON object into an object with sorted keys. A whole
// number becomes an int64.
func FromJSON(b []byte) (*source.Obj, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("more than one JSON value")
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("not an object")
	}
	o, _ := source.FromMap(numbers(m)).(*source.Obj)
	return o, nil
}

func numbers(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			x[k] = numbers(e)
		}
		return x
	case []any:
		for i, e := range x {
			x[i] = numbers(e)
		}
		return x
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i
		}
		f, _ := x.Float64()
		return f
	}
	return v
}
