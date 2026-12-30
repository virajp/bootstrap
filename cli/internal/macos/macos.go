// Package macos is the Mac front-end of the sync engine: the subcommand
// `bootstrap mac sync`. It renders the selected tools of `macos/tools/` of a
// clone of bootstrap into $HOME, then runs `mise bootstrap`.
//
// Run reads this environment: BOOTSTRAP_CLONE,
// BOOTSTRAP_CACHE, BOOTSTRAP_VALUES, BOOTSTRAP_VERBOSE, HOME, USER,
// TMPDIR, XDG_CACHE_HOME, XDG_CONFIG_HOME, PATH, PWD and the style variables FORCE_COLOR,
// NO_COLOR and TERM.
//
// Contract: docs/design/mac.md.
package macos

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/manifest"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/misegen"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/report"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/target"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// Prefix is the name at the start of each log line (_SE_PREFIX).
const Prefix = "bootstrap"

// The names of the Mac side in a message.
const (
	valuesName = "macos.toml"
	tilde      = "~"
	confTarget = ".config/mise/conf.d"
	// valuesHeader is the first line of a new macos.toml.
	valuesHeader = "# The values of the Mac sync of bootstrap. See docs/setup/index.md."
)

// ownTool gives the tool name of the own config of macos.toml: own_folder
// of [runner], else "" (D7).
func (s *state) ownTool() string {
	if s.idx != nil {
		if f, ok := s.idx.OwnFolder(); ok {
			return f
		}
	}
	return ""
}

// Usage is the help text of `bootstrap mac sync`.
const Usage = `usage: bootstrap mac sync [--dry-run] [--no-bootstrap]

  --dry-run       show the changes without writing them
  --no-bootstrap  skip the mise bootstrap of a first setup (mac migrate)
  -h, --help      show this help

exit codes: 0 done, 1 other failure, 2 usage or config error, 3 a tool or a
pack that macos/ does not have, 4 open a new terminal (after a first setup,
or when a script asks for it)
`

// FirstSetupFlag is the flag of the front-end that mac migrate passes on a
// Mac with no manifest: the first setup, in place of the sync.
const FirstSetupFlag = "--first-setup"

// NoPickFlag is the hidden flag of the front-end that the sync of a write
// command passes: the merge applies the pick rule of the { from } choices,
// but a missing or a wrong pick does not stop the sync.
const NoPickFlag = "--no-pick-check"

// Format is the value of the key format of macos.toml: the highest format
// step of macos/migrations of the clone (TestFormats). bootstrap config
// checks it with no clone, so it is a constant.
const Format = 4

// versionRows gives the version row of each selected tool, at its version
// of the catalog (D31, D44): a sync runs only when no tool step is pending.
func (s *state) versionRows() []manifest.Row {
	return manifest.VersionRows(migrate.Versions(s.idx, s.res.Tools))
}

// PlannedManifest is the manifest that the dry run of a plan reads in place
// of the manifest of the cache: the manifest after the changes of the plan,
// with the version rows of its tool steps. Empty for each other run.
var PlannedManifest string

// ManifestFile is the path of the manifest of the Mac: macos-generated.tsv
// of the cache.
func ManifestFile(getenv func(string) string) string {
	cache := getenv("BOOTSTRAP_CACHE")
	if cache == "" {
		xdg := getenv("XDG_CACHE_HOME")
		if xdg == "" {
			xdg = getenv("HOME") + "/.cache"
		}
		cache = xdg + "/bootstrap"
	}
	return cache + "/macos-generated.tsv"
}

// ValuesDir is the folder of macos.toml: BOOTSTRAP_VALUES, else
// $XDG_CONFIG_HOME/bootstrap, else ~/.config/bootstrap. It is empty when
// HOME is not set. The engine sets BOOTSTRAP_VALUES for the plan of a change.
func ValuesDir(getenv func(string) string) string {
	if v := getenv("BOOTSTRAP_VALUES"); v != "" {
		return strings.TrimSuffix(v, "/")
	}
	if x := getenv("XDG_CONFIG_HOME"); x != "" {
		return strings.TrimSuffix(x, "/") + "/bootstrap"
	}
	if h := getenv("HOME"); h != "" {
		return strings.TrimSuffix(h, "/") + "/.config/bootstrap"
	}
	return ""
}

// LostValues gives the message of a Mac where a sync finished (it has a
// manifest) but the folder <dir> has no macos.toml, or "". A missing file
// then selects only the members of base, and the stale rule would remove the
// files of each other tool: the file moved, for example from the old place in
// a clone.
func LostValues(getenv func(string) string, dir string) string {
	if NeedsFirstSetup(getenv) || isFile(dir+"/"+valuesName) {
		return ""
	}
	return "a sync finished on this Mac, but " + dir + "/" + valuesName + " does not exist - move your " + valuesName + " to " + dir + ", then run bootstrap mac migrate"
}

// NeedsFirstSetup tells if no sync finished on this Mac: it has no manifest.
func NeedsFirstSetup(getenv func(string) string) bool {
	_, err := os.Stat(ManifestFile(getenv))
	return err != nil
}

// genFile is one generated mise file: a line of _SS_GEN.
type genFile struct{ tool, file, target string }

// badTool is a tool whose mise config cannot generate: a line of _SS_MISE_BAD.
type badTool struct {
	tool string
	code fail.Code
}

// planItem is one file of the plan: a line of _SS_PLAN.
type planItem struct {
	tool       string
	path       string // Relative to the tool folder, or absolute for a generated file.
	target     string // Relative to $HOME, or to the config repo with configRepo.
	configRepo bool   // root = "config-repo": the target is in the config repo.
	mode       string // generated, seed or merge.
	format     string // The `format` key, or "-".
	tmpl       bool   // The source is a template.
}

// state is the state of one run, as the _SS_* variables of bash.
type state struct {
	stdout, stderr io.Writer
	r              *report.Report
	e              *target.Env
	getenv         func(string) string
	pwd            string

	dir      string // _SS_DIR: the clone.
	src      source.Source
	config   string // _SS_CONFIG
	home     string // _SS_HOME
	homeReal string // _SS_HOME_REAL
	work     string // _SS_WORK
	// clone is the absolute path of the config repo, and cloneReal its real
	// path; empty when macos.toml has no config_repo.
	clone, cloneReal string

	values  *values.Macos
	valFile string // _SS_VALUES: empty when there is no macos.toml.
	idx     *source.Index
	res     *selection.Resolved
	all     *source.Obj // _SS_ALL_VALUES
	ctx     map[string]any
	// install is the .install of a file render (D6): of each selected
	// tool, and installInit of the init-stage tools only, for the first
	// setup (D25). initRender: the run renders the init stage only.
	install, installInit map[string]any
	initRender           bool
	derived              map[string]*source.Obj // The derived mise tables of each tool.
	gen                  []genFile
	miseBad              []badTool
	plan                 []planItem
	handled              []string // _SS_HANDLED

	ok, total int
	failed    string
	rows      []manifest.Row
	oldRows   []manifest.Row
	merged    map[string]bool // The shared files that this run merged.
	dirDone   map[string]bool // The folders at their dir_perm.
	show      string          // _SS_SHOW
	noPick    bool            // NoPickFlag: the merge reports no pick problem.
	picks     []values.Pick   // The picks of the { from } choices, in the order of the merge.
}

// Run runs `bootstrap mac sync <args>` and gives its exit code. The usage of
// -h goes to <stdout>; each other line goes to <stderr>.
func Run(args []string, stdout, stderr io.Writer) fail.Code {
	_, _, code := RunWith(args, stdout, stderr)
	return code
}

// RunWith is Run, and it also gives the change list of a dry run: the
// absolute path of each file that the run would write, change or remove; and
// the outcomes of the run: one for each call of report.Outcome, in order.
func RunWith(args []string, stdout, stderr io.Writer) ([]target.Planned, []report.Result, fail.Code) {
	s := &state{stdout: stdout, stderr: stderr, getenv: os.Getenv, dirDone: map[string]bool{}, derived: map[string]*source.Obj{}}
	isTerm := false
	if f, ok := stderr.(*os.File); ok {
		isTerm = report.IsTerminal(f)
	}
	s.r = report.NewReport(stderr, report.Options{
		Prefix:  Prefix,
		Style:   report.StyleFromEnv(s.getenv, isTerm),
		Verbose: report.VerboseFromEnv(s.getenv),
	})
	var outcomes []report.Result
	s.r.ObserveOutcome = func(o report.Result) { outcomes = append(outcomes, o) }
	s.pwd = pwd(s.getenv)
	s.e = &target.Env{Report: s.r, Stderr: stderr, Pwd: s.pwd}

	// The traps of common: remove the temp files, then exit 130 or 143.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	done := make(chan struct{})
	defer func() {
		signal.Stop(sig)
		close(done)
	}()
	go func() {
		select {
		case got := <-sig:
			s.e.Temps.Cleanup()
			if got == syscall.SIGINT {
				os.Exit(130)
			}
			os.Exit(143)
		case <-done:
		}
	}()
	defer s.e.Temps.Cleanup()
	code := s.run(args)
	return s.e.Planned, outcomes, code
}

// log prints an error message: the problem and, after " - ", its fix.
func (s *state) log(format string, args ...any) { s.r.Error(fmt.Sprintf(format, args...)) }

// verbose prints a log line that shows only with --verbose.
func (s *state) verbose(format string, args ...any) { s.r.Log(fmt.Sprintf(format, args...)) }

// logAll prints each message of <err> and gives its code.
func (s *state) logAll(err error) fail.Code { return source.LogAll(s.r, err) }

// run is `bootstrap mac sync`.
func (s *state) run(args []string) fail.Code {
	dryRun, bootstrap, firstSetup := false, true, false
	for _, arg := range args {
		switch arg {
		case "--dry-run":
			dryRun = true
		case "--no-bootstrap":
			bootstrap = false
		case FirstSetupFlag:
			firstSetup = true
		case NoPickFlag:
			s.noPick = true
		case "-h", "--help":
			_, _ = fmt.Fprint(s.stdout, Usage)
			return fail.OK
		default:
			s.log("unknown flag '%s'", arg)
			_, _ = fmt.Fprint(s.stderr, Usage)
			return fail.Usage
		}
	}

	clone := s.getenv("BOOTSTRAP_CLONE")
	if clone == "" || !isDir(clone+"/"+source.CLIDir) || !isDir(clone+"/macos/tools") {
		s.log("BOOTSTRAP_CLONE is not a clone of bootstrap - set it to a clone of bootstrap")
		return fail.Usage
	}
	cfg := ValuesDir(s.getenv)
	if cfg == "" {
		s.log("HOME is not set")
		return fail.Usage
	}
	if msg := LostValues(s.getenv, cfg); msg != "" {
		s.log("%s", msg)
		return fail.Usage
	}

	// Each path is absolute, as for the tool wrappers of bash.
	s.dir = strings.TrimSuffix(s.abs(clone), "/")
	s.src = source.Source{Root: s.dir, Side: source.Macos}
	s.config = strings.TrimSuffix(s.abs(cfg), "/")
	s.home = strings.TrimSuffix(s.getenv("HOME"), "/")
	real, ok := manifest.Real(s.home)
	if !ok {
		s.log("cannot resolve %s: a symlink loop", s.home)
		return fail.Other
	}
	s.homeReal = real
	manifestFile := ManifestFile(s.getenv)
	if PlannedManifest != "" {
		manifestFile = PlannedManifest
	}
	work, err := os.MkdirTemp(target.DryRunDir(s.getenv), "bootstrap-mac.")
	if err != nil {
		s.log("cannot create a temp folder")
		return fail.Other
	}
	s.work = work
	s.e.Temps.Add(work)

	if code := s.readValues(); code != fail.OK {
		return code
	}
	s.clone = ConfigRepoDir(s.values.ConfigRepo, s.home, s.pwd)
	idx, err := s.src.Open()
	if err != nil {
		return s.logAll(err)
	}
	s.idx = idx
	if code := s.checkMise(); code != fail.OK {
		return code
	}
	res, err := selection.ResolveMacos(idx, s.values)
	if err != nil {
		return s.logAll(err)
	}
	s.res = res
	// A tool step that did not run stops the sync (D29). A Mac whose
	// manifest is gone has new tools only (D44).
	recs, err := migrate.ReadRecords(manifestFile)
	if err != nil {
		return s.logAll(err)
	}
	if msg := migrate.ToolsStop(migrate.Pending(migrate.Versions(idx, res.Tools), recs)); msg != "" {
		s.log("%s - %s", msg, migrate.Hint(migrate.Macos))
		return fail.Usage
	}
	if code := s.toolValues(); code != fail.OK {
		return code
	}
	if code := s.checks(); code != fail.OK {
		return code
	}
	g := &misegen.Generator{
		Side:        source.Macos,
		ToolsDir:    s.src.ToolsDir(),
		Shown:       s.src.ToolsShown(),
		Values:      s.valFile,
		ValuesShown: s.e.Show(s.valFile),
		All:         s.all,
		Getenv:      s.getenv,
		Index:       s.idx,
		Tools:       s.res.Tools,
		Derived:     s.derived,
	}
	defer func() { _ = g.Close() }()
	if s.valFile != "" {
		if err := g.Overrides(s.res.Tools, nil, false); err != nil {
			return s.logAll(err)
		}
	}
	s.miseGenerate(g)
	if code := s.makePlan(); code != fail.OK {
		return code
	}

	commit := gitHead(s.dir)
	s.r.Start(dryRun)
	s.e.DryRun = false
	if s.r.Verbose() {
		shown := commit
		if shown == "" {
			shown = "an unknown commit"
		}
		s.verbose("using bootstrap at %s", shown)
		s.verbose("tools: %s", strings.Join(s.res.Tools, " "))
	} else {
		short := commit
		if len(short) > 7 {
			short = short[:7]
		}
		if short == "" {
			short = "an unknown commit"
		}
		s.r.Clone("bootstrap " + short + " · " + strconv.Itoa(len(s.res.Tools)) + " tools")
	}
	// The tables of the required members of the pack base, before the files.
	// A new Mac has no folder of macos.toml yet.
	if !dryRun && os.MkdirAll(s.config, 0o755) != nil {
		s.log("cannot create the folder %s", s.e.Show(s.config))
		s.r.Summary(1)
		return fail.Other
	}
	s.e.DryRun = dryRun
	code := s.requiredTables()
	s.e.DryRun = false
	if code != fail.OK {
		s.r.Summary(int(code))
		return code
	}
	// The links of the config repo, before any file: the render writes
	// through them.
	if code := s.linkConfigRepo(dryRun); code != fail.OK {
		return code
	}
	firstRun := !exists(manifestFile)
	s.oldRows, _ = manifest.Read(s.e, manifest.Macos, manifestFile, "")
	s.merged = map[string]bool{}
	if firstSetup {
		return s.firstSetup(dryRun, bootstrap, manifestFile)
	}
	if firstRun {
		s.r.Warn("no sync finished on this Mac yet: run bootstrap mac migrate first, so that mise bootstrap installs the tools of the init stage")
	}

	// The sync writes the configs of each selected tool in one pass. It
	// installs nothing: updateall runs mise bootstrap.
	s.e.DryRun = dryRun
	worst := s.render("all")
	if rc := s.stale("all"); rc != fail.OK {
		s.failed += " stale files"
		worst = max(worst, rc)
	}
	if worst != fail.OK {
		s.reportFailed()
		s.r.Summary(int(worst))
		return worst
	}
	if dryRun {
		if commit != "" {
			s.recordCommit(commit)
		}
		if s.r.Verbose() {
			s.verbose("dry run: %d/%d files checked, nothing written", s.ok, s.total)
		}
		s.r.Summary(0)
		return fail.OK
	}
	if manifest.Write(s.e, manifestFile, append(append(append(s.rows, s.keptItems()...), s.keptConfigRepo()...), s.versionRows()...)) != fail.OK {
		s.r.Summary(1)
		return fail.Other
	}
	restart, code := s.after("all")
	if code != fail.OK {
		s.r.Summary(int(code))
		return code
	}
	// The feature scripts never stop the sync: their errors give exit 1
	// after all steps, and a restart wins (exit 4).
	more, errs := s.features()
	restart = append(restart, more...)
	if len(restart) > 0 {
		for _, r := range restart {
			s.r.Warn(r)
		}
		s.r.Warn(restartLine(s.idx))
		return fail.Terminal
	}
	if commit != "" && s.recordCommit(commit) != fail.OK {
		s.r.Summary(1)
		return fail.Other
	}
	if errs > 0 {
		s.r.Summary(1)
		return fail.Other
	}
	if s.r.Verbose() {
		s.verbose("done: %d/%d files in sync", s.ok, s.total)
	}
	s.r.Summary(0)
	return fail.OK
}

// restartLine gives the line after a sync that needs a new terminal, with
// the hint next of the Mac catalog <idx>; with no hint, it names no
// command (D7).
func restartLine(idx *source.Index) string {
	if h, ok := idx.Hint("next"); ok {
		return "open a new terminal, then run: " + h
	}
	return "open a new terminal"
}

// firstSetup is the first setup of a Mac, which mac migrate runs when no
// sync finished on the Mac (no manifest). It writes the files of the init
// stage (the shells and their depends: Homebrew, mise, uv, python), writes
// their manifest rows, runs the before script of each tool of the init stage
// (D25), then the bootstrap command of [runner], which installs them and
// sets the login shell. Then it runs the after scripts of the init stage
// and stops with fail.Terminal: the rest needs a new terminal, then
// bootstrap mac sync. Without <bootstrap>, or when no tool declares
// bootstrap of [runner] (D7), it runs no before script, no bootstrap step,
// no after script, prints no new-terminal warning, and gives fail.OK. It sets no
// bootstrap_commit: only a sync of each tool does.
func (s *state) firstSetup(dryRun, bootstrap bool, manifestFile string) fail.Code {
	s.e.DryRun = dryRun
	s.initRender = true
	worst := s.render("init")
	if worst != fail.OK {
		s.reportFailed()
		s.r.Summary(int(worst))
		return worst
	}
	if dryRun {
		s.r.Summary(0)
		return fail.OK
	}
	if manifest.Write(s.e, manifestFile, append(s.rows, s.versionRows()...)) != fail.OK {
		s.r.Summary(1)
		return fail.Other
	}
	// No bootstrap of [runner]: no bootstrap step, as --no-bootstrap (D7).
	if _, declared := s.idx.RunnerBootstrap(); !bootstrap || !declared {
		s.r.Summary(0)
		return fail.OK
	}
	if s.before() != fail.OK {
		s.r.Summary(1)
		return fail.Other
	}
	if s.bootstrap() != fail.OK {
		s.r.Summary(1)
		return fail.Other
	}
	restart, code := s.after("init")
	if code != fail.OK {
		s.r.Summary(int(code))
		return code
	}
	for _, r := range restart {
		s.r.Warn(r)
	}
	s.r.Warn("the first setup is done: open a new terminal, then run: bootstrap mac sync")
	return fail.Terminal
}

// abs is the path <p> made absolute with $PWD, as the bash `$PWD/$p`.
func (s *state) abs(p string) string {
	if strings.HasPrefix(p, "/") {
		return p
	}
	return s.pwd + "/" + p
}

// readValues is `_ss_read_values`.
func (s *state) readValues() fail.Code {
	file := s.config + "/" + valuesName
	if isFile(file) {
		// A format step that did not run stops the sync (D29). A file that
		// does not parse: its reader reports it.
		format, err := migrate.FormatOf("", file)
		if msg := migrate.FormatStop(s.e.Show(file), format, Format); err == nil && msg != "" {
			s.log("%s - %s", msg, migrate.Hint(migrate.Macos))
			return fail.Usage
		}
	}
	v, err := values.ReadMacos(file, s.e.Show(file))
	if err != nil {
		return s.logAll(err)
	}
	s.values = v
	if v.Exists {
		s.valFile = file
	}
	return fail.OK
}

// Derive gives the derive step of the merge of a sync, for the picks of a
// write command: values.Input.Derive with the index <idx> of the clone, the
// scripts run in <home> with the input of a sync. Their stderr goes to
// <stderr>.
func Derive(home string, idx *source.Index, stderr io.Writer) func([]string, map[string]*source.Obj) (map[string]*source.Obj, error) {
	s := &state{stdout: io.Discard, stderr: stderr, getenv: os.Getenv, dirDone: map[string]bool{}, derived: map[string]*source.Obj{}}
	s.home, s.idx, s.src = strings.TrimSuffix(home, "/"), idx, idx.Source
	return s.derive
}

// toolValues is `_ss_tool_values`: the values of each selected tool.
func (s *state) toolValues() fail.Code {
	overrides := values.OverridesPath(s.config + "/" + valuesName)
	over, err := values.ReadOverrides(overrides, s.e.Show(overrides))
	if err != nil {
		return s.logAll(err)
	}
	in := values.Input{
		Index:       s.idx,
		Selected:    s.res.Tools,
		Keep:        s.res.Keep,
		User:        s.values.User,
		ShownRoot:   s.src.ToolsShown(),
		ShownValues: valuesName,
		Overrides:   over,
		Derive:      s.derive,
		NoPickCheck: s.noPick,
		// The [install] and [overrides.install] tables of macos.toml, for
		// .install of a contribution render (D6).
		InstallValues: values.InstallValuesFile(s.valFile),
		Getenv:        s.getenv,
	}
	m, err := values.Merge(in)
	if err != nil {
		return s.logAll(err)
	}
	// The .install of the file renders: a templated key or via is examined
	// here, in each sync and check (D6).
	if s.install, err = values.InstallOf(in, m, nil); err != nil {
		return s.logAll(err)
	}
	var initTools []string
	for _, t := range m.Tools {
		if s.res.Init[t] {
			initTools = append(initTools, t)
		}
	}
	if s.installInit, err = values.InstallOf(in, m, initTools); err != nil {
		return s.logAll(err)
	}
	if missing := questions.Missing(s.idx, s.res.Tools, s.values.User, over); len(missing) > 0 {
		for _, g := range missing {
			what := "question"
			if g.Group {
				what = "group"
			}
			s.log("the %s %s has no answer in %s - %s", what, g.Name(), valuesName, "run bootstrap mac migrate")
		}
		return fail.Usage
	}
	s.all = m.All()
	s.picks = m.Picks
	s.ctx = map[string]any{}
	return fail.OK
}

// miseGenerate is `_ss_mise_generate`: the mise config of each selected tool
// and the own config, into the work folder.
func (s *state) miseGenerate(g *misegen.Generator) {
	confd := s.work + "/conf.d"
	add := func(tool string, written []string, err error) {
		for _, w := range written {
			s.gen = append(s.gen, genFile{tool, confd + "/" + w, confTarget + "/" + w})
		}
		if err != nil {
			if code := s.logAll(err); code != fail.OK {
				s.miseBad = append(s.miseBad, badTool{tool, code})
			}
		}
	}
	for _, tool := range s.res.Tools {
		w, err := g.Render(tool, confd)
		add(tool, w, err)
	}
	if s.valFile == "" {
		return
	}
	w, err := g.OwnConfig(confd, s.res.Tools)
	add(s.ownTool(), w, err)
}

// inStage is `_ss_in_stage`: <tool> is in the stage init, main or all.
func (s *state) inStage(stage, tool string) bool {
	switch stage {
	case "init":
		return s.res.Init[tool]
	case "main":
		return !s.res.Init[tool]
	}
	return true
}

// render is `_ss_render`: it syncs each file of <stage> and gives the highest
// code.
func (s *state) render(stage string) fail.Code {
	worst := fail.OK
	for _, b := range s.miseBad {
		if !s.inStage(stage, b.tool) {
			continue
		}
		if b.tool == s.ownTool() {
			s.failed += " " + valuesName + "[mise]"
		} else {
			s.failed += " " + s.src.ToolsShown() + "/" + b.tool + "/tools.toml[mise]"
		}
		worst = max(worst, b.code)
	}
	for _, it := range s.plan {
		if !s.inStage(stage, it.tool) {
			continue
		}
		s.total++
		rc := s.file(it)
		if rc == fail.OK {
			s.ok++
			continue
		}
		s.r.Outcome(report.Failed, s.show, "cannot write the target", "")
		if strings.HasPrefix(it.path, "/") {
			s.failed += " " + tilde + "/" + it.target
		} else {
			s.failed += " " + s.src.ToolsShown() + "/" + it.tool + "/" + it.path
		}
		worst = max(worst, rc)
	}
	return worst
}

// keptItems gives the item rows of the last run for each shared file that
// this run did not merge, so a later run can still remove those items.
func (s *state) keptItems() []manifest.Row {
	var out []manifest.Row
	for _, r := range s.oldRows {
		if r.Item != "" && !s.merged[r.Path] {
			out = append(out, r)
		}
	}
	return out
}

// keptConfigRepo gives the old rows of the targets in the config repo when
// macos.toml has no config_repo: the run cannot find these files, so it keeps
// their rows, and a later run with config_repo can still remove the files.
func (s *state) keptConfigRepo() []manifest.Row {
	if s.clone != "" {
		return nil
	}
	var out []manifest.Row
	for _, r := range s.oldRows {
		if _, ok := cutConfigRepo(r.Path); ok && r.Item == "" {
			out = append(out, r)
		}
	}
	return out
}

// oldRowsOf is `_ss_old_rows`: the old rows whose tool is in <stage>.
func (s *state) oldRowsOf(stage string) []manifest.Row {
	var out []manifest.Row
	for _, row := range s.oldRows {
		if s.inStage(stage, row.Tool) {
			out = append(out, row)
		}
	}
	return out
}

// stale is `_ss_stale`: the stale rule for the old rows of <stage>. The
// rows of $HOME use $HOME as the root. The @config-repo/ rows use the config
// repo as the root; without config_repo, these rows stay and the rule removes
// none of their files.
func (s *state) stale(stage string) fail.Code {
	var homeRows, cloneRows []manifest.Row
	for _, r := range s.oldRowsOf(stage) {
		if rel, ok := cutConfigRepo(r.Path); ok {
			r.Path = rel
			cloneRows = append(cloneRows, r)
		} else {
			homeRows = append(homeRows, r)
		}
	}
	var homeHandled, cloneHandled []string
	for _, h := range s.handled {
		if rel, ok := cutConfigRepo(h); ok {
			cloneHandled = append(cloneHandled, rel)
		} else {
			homeHandled = append(homeHandled, h)
		}
	}
	rc := manifest.Stale(s.e, manifest.Macos, homeRows, homeHandled, s.home)
	if s.clone != "" && len(cloneRows) > 0 {
		rc = max(rc, manifest.Stale(s.e, manifest.Macos, cloneRows, cloneHandled, s.clone))
	}
	return rc
}

// ConfigRepoDir gives the absolute path of the config repo from the value
// <configRepo> of the key config_repo of macos.toml: a ~ at the start is $HOME
// <home>, and a relative path is below <pwd>. It gives "" when <configRepo> is
// empty.
func ConfigRepoDir(configRepo, home, pwd string) string {
	if configRepo == "" {
		return ""
	}
	clone := configRepo
	if clone == "~" || strings.HasPrefix(clone, "~/") {
		clone = home + clone[1:]
	}
	if !strings.HasPrefix(clone, "/") {
		clone = pwd + "/" + clone
	}
	return strings.TrimSuffix(clone, "/")
}

// TargetPath gives the absolute path of the target <target> of a [files]
// entry: below $HOME <home>, or with <configRepo> below the config repo
// <clone>. It gives "" for a target in the config repo when <clone> is empty.
func TargetPath(home, clone, target string, configRepo bool) string {
	if !configRepo {
		return home + "/" + target
	}
	if clone == "" {
		return ""
	}
	return clone + "/" + target
}

// rowPath gives the path of the manifest row of a target: the target, or
// @config-repo/<target> for a target in the config repo.
func rowPath(target string, configRepo bool) string {
	if configRepo {
		return source.ConfigRepoRow + "/" + target
	}
	return target
}

// cutConfigRepo gives the target of the row path <p> of a target in the config
// repo, and true; else <p> and false.
func cutConfigRepo(p string) (string, bool) {
	return strings.CutPrefix(p, source.ConfigRepoRow+"/")
}

// showPath gives the absolute path <p> as an output line shows it: ~/...
// below $HOME, else the absolute path.
func (s *state) showPath(p string) string {
	if r, ok := strings.CutPrefix(p, s.home+"/"); ok {
		return tilde + "/" + r
	}
	return p
}

// recordCommit is `_ss_record_commit`. A sync that changed no file keeps a
// commit that is set, so it adds no commit to the repository of macos.toml.
// A failure is a failed outcome of macos.toml, so a write command that sees
// it puts its values file back, also next to a feature-script error (D18 c).
func (s *state) recordCommit(commit string) fail.Code {
	file := s.config + "/" + valuesName
	if s.r.Changes() == 0 && !s.e.Edited && target.HasValue(file, "bootstrap_commit") {
		return fail.OK
	}
	code := s.e.RecordCommit(file, "bootstrap_commit", commit, "", newValues)
	if code != fail.OK && s.r.ObserveOutcome != nil {
		s.r.ObserveOutcome(report.Result{Kind: report.Failed, Path: s.e.Show(file), Text: "cannot write bootstrap_commit"})
	}
	return code
}

// newValues is the start of a macos.toml that a sync creates: the header and
// the key format of the new form.
var newValues = valuesHeader + "\n\n" + "format = " + strconv.Itoa(Format)

// requiredTables writes an empty [tools.<name>] table into macos.toml for
// each required member of the pack base that has no table, so a user can add
// values to it. A dry run writes nothing and lists the tables.
func (s *state) requiredTables() fail.Code {
	named := map[string]bool{}
	for _, n := range values.Names(s.values.Sel, "tools") {
		named[n] = true
	}
	names, err := selection.MissingTables(s.idx, selection.BasePack, named, false)
	if err != nil {
		return s.logAll(err)
	}
	return s.e.AddTables(s.config+"/"+valuesName, names, newValues+"\n", false)
}

// reportFailed is `_ss_report_failed`.
func (s *state) reportFailed() {
	s.r.Info("FAILED:" + s.failed)
	if s.r.Verbose() {
		s.verbose("%d/%d files in sync; existing copies of the rest were left untouched", s.ok, s.total)
	}
}
