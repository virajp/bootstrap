package repo

import (
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/tmpl"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// toolValues is `_rs_tool_values`: it merges the values of the selected
// tools. The user values are each `[tools.<name>]` table of the values file
// without `env`. It gives the code of the merge, after its messages.
func (s *state) toolValues() fail.Code {
	over := s.vals.Over
	in := values.Input{
		Index:       s.idx,
		Selected:    s.res.Tools,
		Keep:        s.res.Keep,
		User:        s.vals.User,
		ShownRoot:   toolsShown,
		ShownValues: s.showTools,
		Overrides:   over,
		Derive:      s.derive,
		NoPickCheck: s.noPick,
		// The [install] and [overrides.install] tables of tools.toml, for
		// .install of a contribution render (D6).
		InstallValues: values.InstallValuesOf(s.vals.Raw),
		Getenv:        s.getenv,
	}
	m, err := values.Merge(in)
	if err != nil {
		return s.logAll(err)
	}
	// The .install of the file renders: a templated key or via, and an own
	// entry of a selected tool (D45), are examined here, in each sync and
	// check (D6).
	if s.install, err = values.InstallOf(in, m, nil); err != nil {
		return s.logAll(err)
	}
	if missing := questions.Missing(s.idx, s.res.Tools, s.vals.User, over); len(missing) > 0 {
		for _, g := range missing {
			what := "the question "
			if g.Group {
				what = "the group "
			}
			s.log(what + g.Name() + " has no answer in " + s.showTools + " - run bootstrap migrate")
		}
		return fail.Usage
	}
	s.all = m.All()
	s.allJSON = source.JSON(s.all)
	return fail.OK
}

// contexts holds the shared template context: the JSON text of
// `_rs_context`.
type contexts struct {
	shared  []byte
	install map[string]any // The .install of each template (D6).
}

// of gives the context of the templates of <tool>: the shared context plus
// `config`, the values of that tool (the file <tool>.json of
// `_rs_tool_contexts`).
func (c *contexts) of(tool string) (any, error) {
	v, err := tmpl.DecodeJSON(c.shared)
	if err != nil {
		return nil, err
	}
	m, ok := v.(map[string]any)
	if !ok {
		m = map[string]any{}
	}
	var config any
	if all, ok := m["all"].(map[string]any); ok {
		config = all[tool]
	}
	m["config"] = config
	m["install"] = c.install
	if c.install == nil {
		m["install"] = map[string]any{}
	}
	return m, nil
}

// contexts is `_rs_context`: the values of the values file, with `members`,
// `member_folders`, `member_types`, `member_tables` (the members that have a
// [members.<name>] table: a git submodule without one is a member too, but
// gets no flag of a task), `submodules`, `tools`, `extensions`,
// `cli_dir`, `precommit` and `all` merged in first, so a key of the same
// name in the values file cannot replace them. The keys `all` and `config` of
// the values file do not go in. It gives nil, after the messages, when the
// context cannot be built.
func (s *state) contexts() *contexts {
	rows, code := s.memberList("template context")
	if code != fail.OK {
		return nil
	}
	var names, folders, kinds []string
	for _, r := range rows {
		names = append(names, r.name)
		folders = append(folders, r.folder)
		kinds = append(kinds, r.kind)
	}
	// The git submodules alone: `members` also has the folder members.
	submodules := ""
	if isFile(s.root + "/.gitmodules") {
		submodules = s.submodules()
	}
	v, err := s.valuesDS()
	if err != nil {
		gomplateError(s.stderr, "failed to read datasource v ("+s.values+"): "+err.Error())
		return nil
	}
	all, err := tmpl.DecodeJSON([]byte(s.allJSON))
	if err != nil {
		return nil
	}
	ctx := map[string]any{"v": v, "all_values": all}
	var sources []ds
	env := map[string]string{
		"BOOTSTRAP_CLI_DIR":        s.dir + "/" + source.CLIDir,
		"BOOTSTRAP_MEMBERS":        strings.Join(names, "\n"),
		"BOOTSTRAP_MEMBER_FOLDERS": strings.Join(folders, "\n"),
		"BOOTSTRAP_MEMBER_TYPES":   strings.Join(kinds, "\n"),
		"BOOTSTRAP_MEMBER_TABLES":  strings.Join(memberTables(rows, v), "\n"),
		"BOOTSTRAP_SUBMODULES":     submodules,
		"BOOTSTRAP_TOOLS":          strings.Join(s.res.Tools, "\n"),
	}
	out, ok := s.gomplate(tmplContext, ctx, sources, env, false)
	if !ok {
		return nil
	}
	return &contexts{shared: []byte(out), install: s.install}
}

// memberTables gives the names of the members of <rows> that have a
// [members.<name>] table in the values <v>, in the order of <rows>. A git
// submodule without a table is a member, but not one of these (D99).
func memberTables(rows []member, v any) []string {
	m, _ := v.(map[string]any)
	tables, _ := m["members"].(map[string]any)
	var out []string
	for _, r := range rows {
		if _, ok := tables[r.name]; ok {
			out = append(out, r.name)
		}
	}
	return out
}
