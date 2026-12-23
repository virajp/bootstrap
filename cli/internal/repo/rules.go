package repo

import (
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/format"
	"github.com/virajp/bootstrap/cli/internal/misegen"
	"github.com/virajp/bootstrap/cli/internal/schema"
	"github.com/virajp/bootstrap/cli/internal/selection"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tmpl"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// ds is one datasource of a gomplate call: `-c <name>=<path>`. Kind is
// "toml", "json" or "yaml".
type ds struct{ name, path, kind string }

// load reads the file of <d> as gomplate reads a datasource.
func load(d ds) (any, error) {
	if d.kind == "yaml" {
		out, _, err := format.YQ("-o", "json", d.path)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(out) == "" {
			return nil, nil
		}
		return tmpl.DecodeJSON([]byte(out))
	}
	b, err := os.ReadFile(d.path)
	if err != nil {
		return nil, err
	}
	if d.kind == "json" {
		return tmpl.DecodeJSON(b)
	}
	return tmpl.DecodeTOML(b)
}

// valuesDS gives the values folder as the datasource of a gomplate call: the
// keys of repo.toml, then the [tools.*] and [overrides.*] tables of
// tools.toml without [overrides.tools.*], and `member`, the old name of
// [members.*], which the templates read. The files are read once.
func (s *state) valuesDS() (any, error) {
	if s.valDS == nil && s.valErr == nil {
		s.valDS, s.valErr = valuesOf(s.values)
	}
	return s.valDS, s.valErr
}

// valuesOf reads the values folder <dir> as valuesDS gives it.
func valuesOf(dir string) (map[string]any, error) {
	out := map[string]any{}
	repo, err := load(ds{"v", values.RepoFile(dir), "toml"})
	if err != nil {
		return nil, err
	}
	if m, ok := repo.(map[string]any); ok {
		for k, v := range m {
			out[k] = v
		}
	}
	tools, err := load(ds{"v", values.ToolsFile(dir), "toml"})
	if err != nil {
		return nil, err
	}
	if m, ok := tools.(map[string]any); ok {
		if t, ok := m["tools"]; ok {
			out["tools"] = t
		}
		if o, ok := m["overrides"].(map[string]any); ok {
			rest := map[string]any{}
			for k, v := range o {
				if k != "tools" {
					rest[k] = v
				}
			}
			if len(rest) > 0 {
				out["overrides"] = rest
			}
		} else if o, ok := m["overrides"]; ok {
			out["overrides"] = o
		}
	}
	if m, ok := out["members"]; ok {
		out["member"] = m
	}
	return out, nil
}

// gomplate is `_se_gomplate -c <sources> -i <text>`: it renders the inline
// template <text>. <ctx> holds contexts that are already read. <env> holds
// the variables of the call, for env.Getenv. A failure prints the log line of
// gomplate to stderr, unless <quiet> (a call with `2> /dev/null`).
func (s *state) gomplate(text string, ctx map[string]any, sources []ds, env map[string]string, quiet bool) (string, bool) {
	fails := func(msg string) (string, bool) {
		if !quiet {
			gomplateError(s.stderr, msg)
		}
		return "", false
	}
	c := map[string]any{}
	for k, v := range ctx {
		c[k] = v
	}
	for _, d := range sources {
		v, err := load(d)
		if err != nil {
			return fails("failed to read datasource " + d.name + " (" + d.path + "): " + err.Error())
		}
		c[d.name] = v
	}
	out, err := tmpl.Render("<arg>", []byte(text), c, &tmpl.Options{Env: func(name string) string {
		if v, ok := env[name]; ok {
			return v
		}
		return s.getenv(name)
	}})
	if err != nil {
		return fails("renderTemplate: failed to render template <arg>: " + err.Error())
	}
	return string(out), true
}

// onValues is a gomplate call with the values file as `.v`.
func (s *state) onValues(text string, quiet bool) (string, bool) {
	v, err := s.valuesDS()
	if err != nil {
		if !quiet {
			gomplateError(s.stderr, "failed to read datasource v ("+s.values+"): "+err.Error())
		}
		return "", false
	}
	return s.gomplate(text, map[string]any{"v": v}, nil, nil, quiet)
}

// listTemplate is the template of `_rs_list` for <key>.
func listTemplate(key string) string {
	return `<% if has .v "` + key + `" %><% range (index .v "` + key + `") %><% . %>
<% end %><% end %>`
}

// list is `_rs_list <values> <key>`: the items of the list <key>, one per
// line, without the trailing newlines.
func (s *state) list(key string) (string, bool) {
	out, ok := s.onValues(listTemplate(key), false)
	return strings.TrimRight(out, "\n"), ok
}

// envNames gives the environment names of the repo side (misegen.Names).
func (s *state) envNames() []string { return misegen.Names(s.envIdx) }

// mainEnv gives the main environment of the repo side (misegen.Main).
func (s *state) mainEnv() string { return misegen.Main(s.envIdx) }

// readEnvs is `_rs_envs`: it sets envs to the environments of the values
// file, in the order of the environment names. Without the key, only the
// main environment. It gives 2, after a message, for a name that is not an
// environment name, or no main environment. Without an index (envIdx nil,
// D9), environments is only a list of strings, in its own order. With an
// index and no main_env, an empty list gives no environment, and no name is
// an environment name (D7).
func (s *state) readEnvs() fail.Code {
	list, ok := s.list("environments")
	if !ok {
		s.log("cannot read " + s.show)
		return fail.Usage
	}
	if s.envIdx == nil {
		s.envs = nil
		for _, n := range fields(list) {
			if !s.hasEnv(n) {
				s.envs = append(s.envs, n)
			}
		}
		return fail.OK
	}
	known, main := s.envNames(), s.mainEnv()
	if strings.Trim(list, "\n ") == "" && main != "" {
		s.r.Warn(s.showRepo + " lists no environments - using " + main + " only; add environments = [\"" + main + "\", ...]")
		list = main
	}
	names := fields(list)
	for _, name := range names {
		if !misegen.EnvName(known, name) {
			s.log("environment '" + name + "' in " + s.showRepo + " is not one of " + strings.Join(known, ", "))
			return fail.Usage
		}
	}
	has := func(n string) bool {
		for _, x := range names {
			if x == n {
				return true
			}
		}
		return false
	}
	if main != "" && !has(main) {
		s.log("environments in " + s.showRepo + " must include " + main)
		return fail.Usage
	}
	s.envs = nil
	for _, n := range known {
		if has(n) {
			s.envs = append(s.envs, n)
		}
	}
	return fail.OK
}

func (s *state) hasEnv(env string) bool {
	for _, e := range s.envs {
		if e == env {
			return true
		}
	}
	return false
}

// readSel is `_rs_values_sel`: the `[tools.*]` and `[packs.*]` entries of
// the values folder, after the schema of its files.
func (s *state) readSel() ([]values.Item, error) {
	v, err := values.ReadRepo(s.values, s.show, s.mainEnv())
	if err != nil {
		return nil, err
	}
	s.vals = v
	return v.Sel, nil
}

// envRules is `_rs_env_rules`: an `env` of the values file names only
// environments of this repo, and always the main environment: each tool must
// be in it. It gives 2, after a message, at the first problem. Without an
// index (envIdx nil, D9), it runs no name and no main environment rule.
func (s *state) envRules(sel []values.Item) fail.Code {
	known, main := s.envNames(), s.mainEnv()
	lenient := s.envIdx == nil
	for _, it := range sel {
		// `read -r kind name envs` drops the blanks at the start and the end.
		envs := strings.Trim(it.Envs, " \t")
		if envs == "-" {
			continue
		}
		if envs == "" {
			s.log("env of [" + it.Kind + "." + it.Name + "] in " + s.showTools + " is empty - name an environment, or remove env to use default_envs")
			return fail.Usage
		}
		hasMain := main == "" || strings.Contains(","+envs+",", ","+main+",")
		// Split on commas only, so an item with a space fails the name check.
		for _, env := range strings.Split(envs, ",") {
			if !lenient && !misegen.EnvName(known, env) {
				s.log("env of [" + it.Kind + "." + it.Name + "] in " + s.showTools + ": '" + env + "' is not one of " + strings.Join(known, ", "))
				return fail.Usage
			}
			if !s.hasEnv(env) {
				s.log("env '" + env + "' of [" + it.Kind + "." + it.Name + "] in " + s.showTools + " is not in environments: " + strings.Join(s.envs, " "))
				return fail.Usage
			}
		}
		if !hasMain {
			s.log("env of [" + it.Kind + "." + it.Name + "] in " + s.showTools + " has no " + main + " - each tool must be in " + main + ", for example env = [\"" + strings.Join(known, "\", \"") + "\"]")
			return fail.Usage
		}
	}
	return fail.OK
}

// overrides is `_rs_overrides`. It examines `[overrides]` of the values file:
// misegen examines the `mise` and `mise_env` keys, and this function the
// rest. An old form stops the run.
// <local> is for `repo_sync --check`: it reads no clone, and it skips the
// problems that need the tools or the shipped files. It gives 2, after a
// message for each problem.
func (s *state) overrides(g *misegen.Generator, local bool) fail.Code {
	rc := fail.OK
	v, err := s.valuesDS()
	if err != nil {
		gomplateError(s.stderr, "failed to read datasource o ("+s.values+"): "+err.Error())
		s.log("cannot read [overrides] of " + s.showTools)
		return fail.Usage
	}
	if m, ok := v.(map[string]any); ok && m["overrides"] != nil {
		o, isMap := m["overrides"].(map[string]any)
		if !isMap {
			s.log("overrides in " + s.showTools + " must be a table")
			rc = fail.Usage
		}
		var keys []string
		for k := range o {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			switch k {
			case "mise", "mise_env", "tools", "install", "install_env":
			case "gitignore":
				s.log("[overrides.gitignore] in " + s.showTools + " is the old form - run bootstrap migrate")
				rc = fail.Usage
			case "graphifyignore":
				s.log("overrides." + k + " in " + s.showTools + " is no longer used: bootstrap does not ship .graphifyignore - run bootstrap migrate")
				rc = fail.Usage
			default:
				s.log("overrides." + k + " in " + s.showTools + ": the only keys of [overrides] are tools, install, install_env, mise and mise_env")
				rc = fail.Usage
			}
		}
	}
	var tools []string
	if s.res != nil {
		tools = s.res.Tools
	}
	if s.logAll(g.Overrides(tools, s.envs, local)) != fail.OK {
		rc = fail.Usage
	}
	return rc
}

// coreTools is `_rs_core_tools`: a warning for `core_tools`, a key that is no
// longer used.
func (s *state) coreTools() {
	old, ok := s.list("core_tools")
	if ok && strings.Trim(old, "\n ") != "" {
		s.log("core_tools in " + s.showRepo + " is no longer used - delete it; the env of each [tools.*] entry, else default_envs, decides its environments")
	}
}

// submodules gives the paths of the git submodules, one per line. The
// submodules of the root are the gitlinks of its index (`git ls-files
// --stage`, mode 160000), so a submodule that is not initialized, as in a
// new worktree, is also in the list. After each one come its nested
// submodules from `git submodule --quiet foreach --recursive 'echo
// $displaypath'`, which finds only the initialized ones.
func (s *state) submodules() string {
	nested, _ := git(s.root, "submodule", "--quiet", "foreach", "--recursive", "echo $displaypath")
	var out []string
	for _, path := range s.gitlinks() {
		out = append(out, path)
		for _, n := range bashLines(nested) {
			if strings.HasPrefix(n, path+"/") {
				out = append(out, n)
			}
		}
	}
	return strings.Join(out, "\n")
}

// gitlinks gives the paths of the gitlinks of the index of the root (`git
// ls-files --stage`, mode 160000), in the order of the index.
func (s *state) gitlinks() []string {
	index, ok := git(s.root, "ls-files", "-z", "--stage")
	if !ok {
		return nil
	}
	var out []string
	for _, entry := range strings.Split(index, "\x00") {
		meta, path, found := strings.Cut(entry, "\t")
		if found && strings.HasPrefix(meta, "160000 ") {
			out = append(out, path)
		}
	}
	return out
}

// gitmodule is one `[submodule "<name>"]` section of .gitmodules.
type gitmodule struct{ name, path, url string }

// configSubmodules reads the `submodule.<name>.<key>` values of `git config
// <args>` into sections, in the order of the file.
func (s *state) configSubmodules(args ...string) []gitmodule {
	out, _ := git(s.root, append([]string{"config", "-z"}, append(args, "--get-regexp", `^submodule\.`)...)...)
	var list []gitmodule
	at := map[string]int{}
	for _, entry := range strings.Split(out, "\x00") {
		key, value, _ := strings.Cut(entry, "\n")
		rest, ok := strings.CutPrefix(key, "submodule.")
		dot := strings.LastIndex(rest, ".")
		if !ok || dot < 0 {
			continue
		}
		name, field := rest[:dot], rest[dot+1:]
		i, seen := at[name]
		if !seen {
			i = len(list)
			at[name] = i
			list = append(list, gitmodule{name: name})
		}
		switch field {
		case "path":
			list[i].path = value
		case "url":
			list[i].url = value
		}
	}
	return list
}

// checkSubmodules examines the git submodules of the root: each gitlink of
// the index has an entry in .gitmodules, each entry has a gitlink, a url and
// a path that is its name, and the url of an initialized submodule in
// .git/config is the url of .gitmodules. A relative url of .gitmodules is
// not compared, because git makes it absolute at the init. A submodule that
// is not initialized is valid. <name> starts each message. It gives 2, after
// a message for each problem, when a submodule breaks a rule.
func (s *state) checkSubmodules(name string) fail.Code {
	links := s.gitlinks()
	var modules []gitmodule
	if isFile(s.root + "/.gitmodules") {
		modules = s.configSubmodules("-f", ".gitmodules")
	}
	if len(links) == 0 && len(modules) == 0 {
		return fail.OK
	}
	code := fail.OK
	bad := func(text string) {
		s.log(name + ": " + text)
		code = fail.Usage
	}
	paths := map[string]bool{}
	for _, m := range modules {
		paths[m.path] = true
	}
	for _, link := range links {
		if !paths[link] {
			bad("the submodule " + link + " is not in .gitmodules - add it with git submodule add, or remove the gitlink with git rm --cached " + link)
		}
	}
	local := map[string]string{}
	for _, m := range s.configSubmodules("--local") {
		local[m.name] = m.url
	}
	for _, m := range modules {
		switch {
		case m.path == "":
			bad("the submodule '" + m.name + "' of .gitmodules has no path - add the path, or remove the entry")
			continue
		case !slices.Contains(links, m.path):
			bad("the submodule '" + m.name + "' of .gitmodules has the path " + m.path + ", but the index has no submodule there - add it with git submodule add, or remove the entry")
			continue
		}
		if m.name != m.path {
			bad("the submodule '" + m.name + "' of .gitmodules has the path " + m.path + " - the name and the path of a submodule must be the same")
		}
		if m.url == "" {
			bad("the submodule '" + m.name + "' of .gitmodules has no url - add the url")
			continue
		}
		relative := strings.HasPrefix(m.url, "./") || strings.HasPrefix(m.url, "../")
		if u, ok := local[m.name]; ok && !relative && u != m.url {
			bad("the submodule '" + m.name + "' has the url " + u + " in .git/config, but " + m.url + " in .gitmodules - run git submodule sync")
		}
	}
	return code
}

// lineIn is `grep -qxF -- <s> <<< <list>`.
func lineIn(s, list string) bool {
	for _, l := range strings.Split(list, "\n") {
		if l == s {
			return true
		}
	}
	return false
}

// member is one member of the repo: a line of `_rs_members`.
type member struct{ name, folder, kind string }

// memberURL gives the url of the [members.<name>] table of repo.toml, or "".
func (s *state) memberURL(name string) string {
	v, _ := s.valuesDS()
	m, _ := v.(map[string]any)
	ms, _ := m["members"].(map[string]any)
	e, _ := ms[name].(map[string]any)
	u, _ := e["url"].(string)
	return u
}

// members is `_rs_members`: the members of the repo, the git submodules
// first, then the other `[members.<name>]` tables of repo.toml: the folder
// members and the sibling members, each in its own folder. A sibling member
// whose folder is not there is left out, after an info line. <name> starts
// each message. It gives 2, after a message, when a member breaks a rule.
func (s *state) members(name string) ([]member, fail.Code) {
	if code := s.checkSubmodules(name); code != fail.OK {
		return nil, code
	}
	submodules := ""
	if isFile(s.root + "/.gitmodules") {
		submodules = s.submodules()
	}
	rowsText, ok := s.onValues(tmplMembers, false)
	if !ok {
		return nil, fail.Usage
	}
	var rows []member
	for _, line := range bashLines(rowsText) {
		key, folder, kind := readTabs(line)
		rows = append(rows, member{key, folder, kind})
	}
	show := s.showRepo
	missing := map[string]bool{}
	for _, r := range rows {
		if r.name == "" {
			continue
		}
		folder := strings.TrimSuffix(r.folder, "/")
		if folder == "." || folder == "" {
			s.log(name + ": [members." + r.name + "] in " + show + " has the folder of the repo itself - a member is a submodule, a folder below the root or a sibling repo")
			return nil, fail.Usage
		}
		switch r.kind {
		case "", "submodule", "folder", "sibling":
		default:
			s.log(name + ": [members." + r.name + "] in " + show + " has the type '" + r.kind + "' - use submodule, folder or sibling")
			return nil, fail.Usage
		}
		switch {
		case lineIn(folder, submodules):
			if r.kind == "folder" || r.kind == "sibling" {
				s.log(name + ": [members." + r.name + "] in " + show + " has type " + r.kind + ", but " + folder + " is a submodule")
				return nil, fail.Usage
			}
		case r.kind == "submodule":
			s.log(name + ": [members." + r.name + "] in " + show + " has type submodule, but " + folder + " is not in .gitmodules")
			return nil, fail.Usage
		case r.kind == "sibling":
			// The folder of a sibling is relative to the root, and may
			// start with ../.
			if info, err := os.Stat(s.root + "/" + folder); err != nil || !info.IsDir() {
				s.r.Info("member " + r.name + " skipped: " + folder + " is not there - clone " + s.memberURL(r.name) + " into it")
				missing[r.name] = true
			}
		default:
			if info, err := os.Stat(s.root + "/" + folder); err != nil || !info.IsDir() {
				s.log(name + ": [members." + r.name + "] in " + show + " is not a submodule or a folder of the repo")
				return nil, fail.Usage
			}
		}
	}
	// The submodules, each with the name of its table, else the `repo_name`
	// of its own values file, else its path with each `/` changed to `_`.
	var out []member
	for _, path := range strings.Split(submodules, "\n") {
		if path == "" {
			continue
		}
		found := ""
		for _, r := range rows {
			if r.name != "" && strings.TrimSuffix(r.folder, "/") == path {
				found = r.name
			}
		}
		sub := values.RepoFile(values.FolderOf(s.root + "/" + path))
		if found == "" && isFile(sub) {
			found, _ = s.gomplate(tmplRepoName, nil, []ds{{"v", sub, "toml"}}, nil, false)
		}
		if found == "" {
			found = strings.ReplaceAll(path, "/", "_")
		}
		out = append(out, member{found, path, "submodule"})
	}
	// Then the folder and the sibling members.
	for _, r := range rows {
		if r.name == "" || missing[r.name] {
			continue
		}
		folder := strings.TrimSuffix(r.folder, "/")
		if lineIn(folder, submodules) {
			continue
		}
		kind := "folder"
		if r.kind == "sibling" {
			kind = "sibling"
		}
		out = append(out, member{r.name, folder, kind})
	}
	// A name is a flag (`--<name>`) and a part of a shell variable of the
	// tasks.
	seen := map[string]bool{}
	for _, m := range out {
		if m.name == "" {
			continue
		}
		if !schema.MemberName.MatchString(m.name) {
			s.log(name + ": the member " + m.folder + " has the name '" + m.name + "' - a member name has only letters, digits, - and _; use a [members.<name>] table with such a name in " + show)
			return nil, fail.Usage
		}
		if seen[m.name] {
			s.log(name + ": two members have the name '" + m.name + "' - write a [members.<name>] table with another name for one of them in " + show)
			return nil, fail.Usage
		}
		seen[m.name] = true
	}
	return out, fail.OK
}

// hasFile is `_rs_has_file`: see HasFile.
func (s *state) hasFile(name string) bool { return HasFile(s.root, name) }

// HasFile tells if the repository <root> has a file named <name>, at the root
// or down to 4 folders below it, that git tracks or does not ignore. A git
// submodule is not searched. It is the test of `requires_found`.
func HasFile(root, name string) bool {
	out, _ := git(root, "ls-files", "--cached", "--others", "--exclude-standard", "--", name, "*/"+name)
	for _, l := range strings.Split(out, "\n") {
		parts := strings.Split(l, "/")
		if l != "" && parts[len(parts)-1] == name && len(parts) <= 5 {
			return true
		}
	}
	return false
}

// inSubmodule is the git test of asSubmodule: this repo is a git submodule.
func (s *state) inSubmodule() bool {
	out, _ := git(s.root, "rev-parse", "--show-superproject-working-tree")
	return out != ""
}

// checkScripts is the part of `bootstrap check` that needs the clone: the
// selection, the values and the check script of each selected tool. Without
// BOOTSTRAP_CLONE, it skips them after a line that says so; the line also
// says that the old-forms stage skipped the NN- check (D10).
func (s *state) checkScripts() fail.Code {
	clone := s.getenv("BOOTSTRAP_CLONE")
	if clone == "" || !exists(clone+"/repo/tools") {
		s.r.Warn("no clone of bootstrap - the check scripts of the tools and the NN- check of the task groups were skipped")
		return fail.OK
	}
	s.dir = clone
	s.src = source.Source{Root: clone, Side: source.Repo}
	idx, err := s.openIndex(clone)
	s.idx = idx
	if err != nil {
		return s.logAll(err)
	}
	if code := s.resolve(); code != fail.OK {
		return code
	}
	if code := s.requiredTables(true); code != fail.OK {
		return code
	}
	if code := s.toolValues(); code != fail.OK {
		return code
	}
	return s.checks()
}

// openIndex opens the index of the repo side of the clone <clone> once for
// check: the old-forms stage and the scripts stage share it.
func (s *state) openIndex(clone string) (*source.Index, error) {
	if s.openedAt != clone {
		s.openedAt = clone
		s.opened, s.openedErr = source.Source{Root: clone, Side: source.Repo}.Open()
	}
	return s.opened, s.openedErr
}

// ownPacks prints an error for each loop of the own packs of the repository,
// code 2, and a warning for each other problem. <idx> is the catalog, or nil:
// then it examines no name of a tool or of a catalog pack.
func (s *state) ownPacks(idx *source.Index) fail.Code {
	var packs *source.Packs
	if idx != nil {
		var err error
		if packs, err = idx.Source.ReadPacks(); err != nil {
			// The values stage and the later stages report it.
			idx = nil
		}
	}
	file := values.PacksFile(s.values)
	own := selection.ReadOwn(idx, packs, file, s.path(file))
	for _, w := range own.Others {
		s.r.Warn(w)
	}
	code := fail.OK
	for _, err := range own.Loops {
		code = max(code, s.logAll(err))
	}
	return code
}

// requiredTables writes an empty [tools.<name>] table into tools.toml
// for each required member of the pack base that has no table, so a user can
// add values to it. A dry run, and <listOnly> (check), write nothing and list
// the tables.
func (s *state) requiredTables(listOnly bool) fail.Code {
	named := map[string]bool{}
	for _, it := range s.vals.Sel {
		if it.Kind == "tools" {
			named[it.Name] = true
		}
	}
	names, err := selection.MissingTables(s.idx, selection.BasePack, named, s.asSubmodule())
	if err != nil {
		return s.logAll(err)
	}
	return s.e.AddTables(values.ToolsFile(s.values), names, "", listOnly)
}

// releases examines releases.toml of the values folder with its schema, when
// the file exists. It gives 2, after a message for each problem.
func (s *state) releases() fail.Code {
	p := values.ReleasesFile(s.values)
	if !isFile(p) {
		return fail.OK
	}
	raw, err := source.ReadTOML(p)
	if err != nil {
		s.log("cannot read " + s.path(p))
		return fail.Usage
	}
	return s.logAll(schema.CheckReleases(raw, s.path(p)))
}
