package values

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/source"
)

// Input is the input of Merge.
type Input struct {
	Index *source.Index // The tools.toml files of the clone.
	// Selected holds the selected tool names, and Keep the base and dependency
	// tool names. Both can hold a name twice, and they need no order.
	Selected, Keep []string
	User           *source.Obj // The user values: tool name to table.
	ShownRoot      string      // The folder of the tools in a message, for example repo/tools.
	ShownValues    string      // The values file in a message.
	// Overrides holds the `[tools.<name>]` tables of the overrides file. They
	// win over all.
	Overrides *source.Obj
	// Derive runs the derive scripts. It gets the selected tools and their
	// values of levels 1 and 2, and gives the values of level 3 of each tool
	// (nil for a tool without a derive script).
	Derive func(tools []string, base map[string]*source.Obj) (map[string]*source.Obj, error)
	// NoPickCheck: Merge applies the pick rule of the { from } choices, but
	// reports no pick problem (a missing or a wrong pick).
	NoPickCheck bool
	// InstallValues holds the [install], [install_env] and
	// [overrides.install] tables of the values file (InstallValuesOf), nil
	// when there is none. The render of a contribution reads them for
	// .install (D6).
	InstallValues *source.Obj
	// Getenv reads HOME and USER of .env and each env.Getenv of a
	// contribution render, as misegen reads them. Nil reads the process
	// environment.
	Getenv func(string) string
}

// Pick is the pick of one { from } choice of a selected tool.
type Pick struct {
	Owner string // The tool of the [choices] entry.
	Key   string // The dotted choice key.
	From  string // The from path.
	// Tool is the pick: "" for none. A value that is not a string is its
	// JSON text.
	Tool string
	// Candidates are the keys of the table at the from path that are names
	// of selected tools, sorted.
	Candidates []string
}

// Wrong tells if the pick is set to a tool that is not one of its
// candidates.
func (p Pick) Wrong() bool { return p.Tool != "" && !slices.Contains(p.Candidates, p.Tool) }

// Missing tells if the pick needs an answer: it has no tool and 2 or more
// candidates, or it is wrong.
func (p Pick) Missing() bool { return (p.Tool == "" && len(p.Candidates) > 1) || p.Wrong() }

// Result holds the merged values of the selected tools.
type Result struct {
	Tools  []string               // The selected tools, sorted, without a repeat.
	Values map[string]*source.Obj // The merged values of each tool.
	// Derived holds the values of level 3 of each tool whose derive script
	// gave a value, for config get (D35).
	Derived map[string]*source.Obj
	// Picks holds one pick for each { from } choice of each selected tool,
	// sorted by owner, then key.
	Picks []Pick
}

// Lines gives the `ctx<TAB><tool><TAB><json>` lines of `_se_values`, one for
// each selected tool, each with a trailing newline.
func (r *Result) Lines() string {
	var b strings.Builder
	for _, t := range r.Tools {
		b.WriteString("ctx\t" + t + "\t" + source.JSON(r.Values[t]) + "\n")
	}
	return b.String()
}

// All gives the values of all the tools as one object: the tool name to its
// values, in tool-name order.
func (r *Result) All() *source.Obj {
	o := source.NewObj()
	for _, t := range r.Tools {
		o.Set(t, r.Values[t])
	}
	return o
}

// pathErr is the error of the three merge functions that can fail.
type pathErr struct {
	path []string
	a, b string // The jq types, for the type change.
}

func appendNew(a, b []any) []any {
	out := append([]any(nil), a...)
	for _, x := range b {
		dup := false
		for _, e := range out {
			if source.Equal(e, x) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, x)
		}
	}
	return out
}

// replaceMerge: a later layer. Tables merge deeply, any other value replaces.
func replaceMerge(a, b any) any {
	ao, ok1 := a.(*source.Obj)
	bo, ok2 := b.(*source.Obj)
	if ok1 && ok2 {
		out := ao.Clone()
		for _, k := range bo.Keys() {
			out.Set(k, replaceMerge(ao.Get(k), bo.Get(k)))
		}
		return out
	}
	return b
}

// contributionMerge: the contributions over [defaults], and the user values of
// a tool that is not a base or dependency tool. Tables merge, lists append,
// else <b> wins.
func contributionMerge(a, b any) any {
	ao, ok1 := a.(*source.Obj)
	bo, ok2 := b.(*source.Obj)
	if ok1 && ok2 {
		out := ao.Clone()
		for _, k := range bo.Keys() {
			out.Set(k, contributionMerge(ao.Get(k), bo.Get(k)))
		}
		return out
	}
	al, ok1 := a.([]any)
	bl, ok2 := b.([]any)
	if ok1 && ok2 {
		return appendNew(al, bl)
	}
	return b
}

// contributorsMerge: two contributions. Two different values that are not both
// tables or both lists are an error with their path.
func contributorsMerge(a, b any, p []string) (any, *pathErr) {
	if a == nil {
		return b, nil
	}
	ao, ok1 := a.(*source.Obj)
	bo, ok2 := b.(*source.Obj)
	if ok1 && ok2 {
		out := ao.Clone()
		for _, k := range bo.Keys() {
			v, err := contributorsMerge(ao.Get(k), bo.Get(k), append(append([]string(nil), p...), k))
			if err != nil {
				return nil, err
			}
			out.Set(k, v)
		}
		return out, nil
	}
	al, ok1 := a.([]any)
	bl, ok2 := b.([]any)
	if ok1 && ok2 {
		return appendNew(al, bl), nil
	}
	if source.Equal(a, b) {
		return a, nil
	}
	return nil, &pathErr{path: p}
}

// keepMerge: the user values of a base or dependency tool. A value whose type
// differs from the merged one is an error with its path and both types.
func keepMerge(a, b any, p []string) (any, *pathErr) {
	if a == nil {
		return b, nil
	}
	ao, ok1 := a.(*source.Obj)
	bo, ok2 := b.(*source.Obj)
	if ok1 && ok2 {
		out := ao.Clone()
		for _, k := range bo.Keys() {
			v, err := keepMerge(ao.Get(k), bo.Get(k), append(append([]string(nil), p...), k))
			if err != nil {
				return nil, err
			}
			out.Set(k, v)
		}
		return out, nil
	}
	al, ok1 := a.([]any)
	bl, ok2 := b.([]any)
	if ok1 && ok2 {
		return appendNew(al, bl), nil
	}
	if source.Kind(a) != source.Kind(b) {
		return nil, &pathErr{path: p, a: source.Kind(a), b: source.Kind(b)}
	}
	return b, nil
}

// typeWord is a jq type as the TOML word for it.
func typeWord(t string) string {
	switch t {
	case "object":
		return "table"
	case "array":
		return "list"
	}
	return t
}

func getpath(v any, path []string) any {
	for _, k := range path {
		o, ok := v.(*source.Obj)
		if !ok {
			return nil
		}
		v = o.Get(k)
	}
	return v
}

func tableOf(v any) *source.Obj {
	if o, ok := v.(*source.Obj); ok {
		return o
	}
	return source.NewObj()
}

// shapeMessages gives the messages of the tables of the manifest <t> of <tool>.
func shapeMessages(shown, tool string, t *source.Obj) []string {
	at := fmt.Sprintf("%s/%s/tools.toml: ", shown, tool)
	var out []string
	if t.Has("defaults") {
		if _, ok := t.Get("defaults").(*source.Obj); !ok {
			out = append(out, at+"[defaults] must be a table")
		}
	}
	if t.Has("questions") {
		qs, ok := t.Get("questions").(*source.Obj)
		if !ok {
			out = append(out, at+"[questions] must be a table of [questions.<key>] tables")
		} else {
			for _, q := range qs.Keys() {
				e, ok := qs.Get(q).(*source.Obj)
				if !ok {
					out = append(out, fmt.Sprintf("%s[questions.%s] must be a table", at, q))
					continue
				}
				for _, k := range e.Keys() {
					if !source.QuestionKey(k) {
						out = append(out, fmt.Sprintf("%s[questions.%s] %s is not a key of a question - the keys are %s", at, q, k, source.QuestionKeys))
					}
				}
				for _, text := range source.QuestionTypes(q, e) {
					out = append(out, at+text)
				}
				if !e.Has("question") {
					out = append(out, fmt.Sprintf("%s[questions.%s] needs a question string", at, q))
				} else if _, ok := e.Get("question").(string); !ok {
					out = append(out, fmt.Sprintf("%s[questions.%s] question must be a string", at, q))
				}
				if e.Has("detect") {
					if _, ok := e.Get("detect").(string); !ok {
						out = append(out, fmt.Sprintf("%s[questions.%s] detect must be a string (a shell command)", at, q))
					}
				}
			}
		}
	}
	if t.Has("choices") {
		for _, text := range source.ChoicesMessages(t.Get("choices")) {
			out = append(out, at+text)
		}
		for _, text := range source.DefaultsMessages(t) {
			out = append(out, at+text)
		}
	}
	if t.Has("contributes") {
		cs, ok := t.Get("contributes").(*source.Obj)
		if !ok {
			out = append(out, at+"[contributes] must be a table of [contributes.<tool>] tables")
		} else {
			for _, o := range cs.Keys() {
				if _, ok := cs.Get(o).(*source.Obj); !ok {
					out = append(out, fmt.Sprintf("%s[contributes.%s] must be a table", at, o))
				}
			}
		}
	}
	return out
}

func sortedUnique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// Merge merges the values of the selected tools, as `_se_values` does. The
// error holds each message of bash in its order, and the code is 3 when a
// contribution names a tool that bootstrap does not have, else 2. With no
// selected tool, the result is empty. A contribution that holds a template
// is rendered first (renderMerge).
func Merge(in Input) (*Result, error) {
	if needsRender(in) {
		return renderMerge(in)
	}
	return mergePass(in, pass{})
}

// pass changes one run of mergePass. first: pass 1 of the render of the
// contributions, which reports no contributor conflict and no choice, pick
// or feature problem. contribs, when set, holds the rendered contributions
// of each tool.
type pass struct {
	first    bool
	contribs map[string]*source.Obj
}

// mergePass is one run of the merge of Merge.
func mergePass(in Input, ps pass) (*Result, error) {
	names := sortedUnique(in.Selected)
	res := &Result{Tools: names, Values: map[string]*source.Obj{}, Derived: map[string]*source.Obj{}}
	if len(names) == 0 {
		return res, nil
	}
	keep := map[string]bool{}
	for _, k := range in.Keep {
		keep[k] = true
	}
	root := map[string]bool{}
	for _, n := range in.Index.Names {
		root[n] = true
	}
	// The picked manifest of each tool: defaults, questions and contributes.
	raw := map[string]*source.Obj{}
	defaults := map[string]*source.Obj{}
	contribs := map[string]*source.Obj{}
	for _, n := range names {
		m, ok := in.Index.Manifests[n]
		if !ok {
			return nil, fail.New(fail.Usage, "cannot read the tools.toml files of the selected tools")
		}
		raw[n] = m.Raw
		defaults[n] = tableOf(m.Raw.Get("defaults"))
		c := source.NewObj()
		if co, ok := m.Raw.Get("contributes").(*source.Obj); ok {
			for _, k := range co.Keys() {
				if _, ok := co.Get(k).(*source.Obj); ok {
					c.Set(k, co.Get(k))
				}
			}
		}
		contribs[n] = c
		if ps.contribs != nil && ps.contribs[n] != nil {
			contribs[n] = ps.contribs[n]
		}
	}

	var bad2, bad3 []string
	for _, n := range names {
		bad2 = append(bad2, shapeMessages(in.ShownRoot, n, raw[n])...)
	}
	for _, t := range names {
		for _, o := range contribs[t].Keys() {
			if !root[o] {
				bad3 = append(bad3, fmt.Sprintf("%s/%s/tools.toml: [contributes.%s] names a tool that bootstrap does not have", in.ShownRoot, t, o))
			}
		}
	}

	type contribution struct {
		n   string
		v   any
		bad string
	}
	var contributions []contribution
	for _, n := range names {
		var from []string
		for _, t := range names {
			if contribs[t].Has(n) {
				from = append(from, t)
			}
		}
		acc := any(source.NewObj())
		var failed *pathErr
		failTool := ""
		for _, t := range from {
			v, err := contributorsMerge(acc, contribs[t].Get(n), nil)
			if err != nil && ps.first {
				// Pass 1 skips a conflict: pass 2 reports it.
				continue
			}
			if err != nil {
				failed, failTool = err, t
				break
			}
			acc = v
		}
		if failed == nil {
			contributions = append(contributions, contribution{n: n, v: acc})
			continue
		}
		first := "null"
		for _, t := range from {
			if t < failTool && getpath(contribs[t].Get(n), failed.path) != nil {
				first = t
				break
			}
		}
		contributions = append(contributions, contribution{n: n, bad: fmt.Sprintf("%s/%s/tools.toml and %s/%s/tools.toml set [contributes.%s] %s to different values - remove one",
			in.ShownRoot, first, in.ShownRoot, failTool, n, strings.Join(failed.path, "."))})
	}

	var probs []*fail.Error
	for _, m := range bad2 {
		probs = append(probs, fail.New(fail.Usage, "%s", m))
	}
	for _, m := range bad3 {
		probs = append(probs, fail.New(fail.Missing, "%s", m))
	}
	for _, c := range contributions {
		if c.bad != "" {
			probs = append(probs, fail.New(fail.Usage, "%s", c.bad))
		}
	}
	if len(probs) > 0 {
		return nil, source.Problems(probs)
	}

	// Levels 1 and 2: the defaults, then the contributions.
	base := map[string]*source.Obj{}
	for _, x := range contributions {
		base[x.n] = asObj(contributionMerge(defaults[x.n], x.v))
	}
	// Level 3: the output of the derive script of each tool wins over 1 and 2.
	if in.Derive != nil {
		derived, err := in.Derive(names, base)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			if d := derived[n]; d != nil {
				base[n] = asObj(replaceMerge(base[n], d))
				if d.Len() > 0 {
					res.Derived[n] = d
				}
			}
		}
	}

	type merged struct {
		n   string
		v   *source.Obj
		bad string
	}
	var mergedList []merged
	for _, x := range contributions {
		b := base[x.n]
		user := any(source.NewObj())
		if in.User != nil && in.User.Has(x.n) && in.User.Get(x.n) != nil {
			user = in.User.Get(x.n)
		}
		var v *source.Obj
		if keep[x.n] {
			kv, err := keepMerge(b, user, nil)
			if err != nil {
				mergedList = append(mergedList, merged{n: x.n, bad: fmt.Sprintf("[tools.%s] of %s sets %s to a %s, but it is a %s in the base or dependency tool %s - write a %s there (a list adds its items)",
					x.n, in.ShownValues, strings.Join(err.path, "."), typeWord(err.b), typeWord(err.a), x.n, typeWord(err.a))})
				continue
			}
			v = asObj(kv)
		} else {
			// Tables merge, a list appends its new items, and any other value
			// replaces the merged one.
			v = asObj(contributionMerge(b, user))
		}
		// The overrides file wins over all.
		if in.Overrides != nil && in.Overrides.Has(x.n) {
			if o, ok := in.Overrides.Get(x.n).(*source.Obj); ok {
				v = asObj(replaceMerge(v, o))
			}
		}
		mergedList = append(mergedList, merged{n: x.n, v: v})
	}
	selected := map[string]bool{}
	for _, n := range names {
		selected[n] = true
	}
	for i, m := range mergedList {
		if m.bad != "" {
			probs = append(probs, fail.New(fail.Usage, "%s", m.bad))
			continue
		}
		if !ps.first {
			probs = append(probs, choiceProblems(in, m.n, raw[m.n], m.v)...)
		}
		v, picks, bad, hard := pickRule(in, m.n, raw[m.n], m.v, selected)
		mergedList[i].v = v
		res.Picks = append(res.Picks, picks...)
		if !ps.first {
			probs = append(probs, hard...)
		}
		if !in.NoPickCheck && !ps.first {
			probs = append(probs, bad...)
		}
	}
	if !ps.first {
		probs = append(probs, featureProblems(in, names, raw)...)
	}
	if len(probs) > 0 {
		return nil, source.Problems(probs)
	}
	for _, m := range mergedList {
		res.Values[m.n] = m.v
	}
	return res, nil
}

// CheckChoices applies the rule of [choices] of a sync (choiceProblems) to the
// key <path> of the table of <tool> in the values <user>, before a sync: also
// to each key below it, and to a table above it. <idx> gives the manifest of
// the tool. A key that the overrides <over> set is not examined: they win over
// the values file. <shownValues> is the values file as a message names it.
func CheckChoices(idx *source.Index, user, over *source.Obj, tool string, path []string, shownValues string) error {
	m := idx.Manifests[tool]
	if m == nil || user == nil {
		return nil
	}
	v := source.NewObj()
	for k := range source.Choices(m.Raw) {
		segs := strings.Split(k, ".")
		n := min(len(segs), len(path))
		if !slices.Equal(segs[:n], path[:n]) || (over != nil && getpath(over.Get(tool), segs) != nil) {
			continue
		}
		if val := getpath(user.Get(tool), segs); val != nil {
			v = setPath(v, segs, val)
		}
	}
	return source.Problems(choiceProblems(Input{ShownValues: shownValues}, tool, m.Raw, v))
}

// choiceProblems gives a problem for each value of the merged values <v> of
// <tool> that is not one of its [choices] in the manifest <raw>. Each item of
// a list must be one of them. A string for a list of [defaults], or a list for
// a string, is a problem too.
func choiceProblems(in Input, tool string, raw, v *source.Obj) []*fail.Error {
	choices := source.Choices(raw)
	keys := make([]string, 0, len(choices))
	for k := range choices {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []*fail.Error
	for _, k := range keys {
		val := getpath(v, strings.Split(k, "."))
		if val == nil {
			continue
		}
		s, isString := val.(string)
		l, isList := val.([]any)
		def := getpath(tableOf(raw.Get("defaults")), strings.Split(k, "."))
		_, defString := def.(string)
		_, defList := def.([]any)
		if isString && defList || isList && defString {
			out = append(out, fail.New(fail.Usage, "[tools.%s] of %s sets %s to a %s, but it is a %s in [defaults] of the tool - write a %s there",
				tool, in.ShownValues, k, typeWord(source.Kind(val)), typeWord(source.Kind(def)), typeWord(source.Kind(def))))
			continue
		}
		if isString && slices.Contains(choices[k], s) {
			continue
		}
		if isList {
			if wrong := source.NotChoices(l, choices[k]); len(wrong) > 0 {
				out = append(out, fail.New(fail.Usage, "[tools.%s] of %s sets %s to a list with %s, not one of its choices - the choices are %s",
					tool, in.ShownValues, k, strings.Join(wrong, ", "), source.ChoiceList(choices[k])))
			}
			continue
		}
		out = append(out, fail.New(fail.Usage, "[tools.%s] of %s sets %s to %s, which is not one of its choices - the choices are %s",
			tool, in.ShownValues, k, source.JSON(val), source.ChoiceList(choices[k])))
	}
	return out
}

// pickRule applies the pick rule to each { from } choice of <tool>, in key
// order, on its merged values <v>: the candidates are the keys of the table
// at the from path that are <selected> tools. A missing or empty value gets
// "" with 0 candidates and the candidate with 1; with 2 or more it is a
// problem. A value that is set and is not a candidate is a problem. It gives
// the values, with the tables of the key path that a set value needs, the
// picks and the problems. It also gives a hard problem, which NoPickCheck
// does not hide, for each choice key with a value that is not a table at a
// parent segment: the rule never replaces that value.
func pickRule(in Input, tool string, raw, v *source.Obj, selected map[string]bool) (*source.Obj, []Pick, []*fail.Error, []*fail.Error) {
	from := source.ChoicesFrom(raw)
	keys := make([]string, 0, len(from))
	for k := range from {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var picks []Pick
	var bad, hard []*fail.Error
	for _, k := range keys {
		path := strings.Split(k, ".")
		if at, val, ok := nonTableParent(v, path); !ok {
			hard = append(hard, fail.New(fail.Usage, "the values of %s set %s to %s, which is not a table - the [choices] key %s needs a table there",
				tool, tomlKey(at), strings.TrimSpace(source.JSON(val)), k))
			continue
		}
		var cands []string
		if t, ok := getpath(v, strings.Split(from[k], ".")).(*source.Obj); ok {
			for _, c := range t.Keys() {
				if selected[c] {
					cands = append(cands, c)
				}
			}
		}
		sort.Strings(cands)
		pick := Pick{Owner: tool, Key: k, From: from[k], Candidates: cands}
		val := getpath(v, path)
		s, isString := val.(string)
		switch {
		case val == nil || (isString && s == ""):
			switch len(cands) {
			case 0:
				v = setPath(v, path, "")
			case 1:
				v = setPath(v, path, cands[0])
				pick.Tool = cands[0]
			default:
				// With NoPickCheck the sync goes on with no pick: the
				// templates see "", as with 0 candidates.
				v = setPath(v, path, "")
				bad = append(bad, fail.New(fail.Usage, "[tools.%s] of %s has no pick for %s - the candidates are %s - add %s = %s to [tools.%s]",
					tool, in.ShownValues, k, source.ChoiceList(cands), tomlKey(path), source.JSON(cands[0]), tool))
			}
		case !isString:
			pick.Tool = strings.TrimSpace(source.JSON(val))
			bad = append(bad, wrongPick(in, tool, k, from[k], val, cands))
		default:
			pick.Tool = s
			if !slices.Contains(cands, s) {
				bad = append(bad, wrongPick(in, tool, k, from[k], val, cands))
			}
		}
		picks = append(picks, pick)
	}
	return v, picks, bad, hard
}

// nonTableParent finds the first parent segment of <path> in <v> whose value
// is set and is not a table. It gives that key path and its value, and false;
// true when each parent is a table or missing.
func nonTableParent(v *source.Obj, path []string) ([]string, any, bool) {
	cur := v
	for i := 0; i < len(path)-1; i++ {
		e := cur.Get(path[i])
		if e == nil {
			return nil, nil, true
		}
		t, ok := e.(*source.Obj)
		if !ok {
			return path[:i+1], e, false
		}
		cur = t
	}
	return nil, nil, true
}

// wrongPick is the problem of a pick <val> of <key> of <tool> that is not one
// of the candidates <cands> of <from>.
func wrongPick(in Input, tool, key, from string, val any, cands []string) *fail.Error {
	list := "none"
	if len(cands) > 0 {
		list = source.ChoiceList(cands)
	}
	return fail.New(fail.Usage, "[tools.%s] of %s sets %s to %s, which is not one of the tools that give %s - the candidates are %s",
		tool, in.ShownValues, key, strings.TrimSpace(source.JSON(val)), from, list)
}

// bareKeyRe is the form of a bare TOML key.
var bareKeyRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// tomlKey gives the dotted key <path> as a TOML key: each segment bare when
// it can be, else quoted.
func tomlKey(path []string) string {
	segs := make([]string, len(path))
	for i, p := range path {
		segs[i] = p
		if !bareKeyRe.MatchString(p) {
			segs[i] = strings.TrimSpace(source.JSON(p))
		}
	}
	return strings.Join(segs, ".")
}

// setPath gives a copy of <v> with <val> at <path>: each table of the path is
// a copy, and a missing one is a new table. pickRule calls it only when no
// parent segment of <path> holds a value that is not a table
// (nonTableParent).
func setPath(v *source.Obj, path []string, val any) *source.Obj {
	out := v.Clone()
	if len(path) == 1 {
		out.Set(path[0], val)
		return out
	}
	next, ok := out.Get(path[0]).(*source.Obj)
	if !ok {
		next = source.NewObj()
	}
	out.Set(path[0], setPath(next, path[1:], val))
	return out
}

// featureProblems gives a problem for each two { from } choices of the
// selected tools <names> whose keys end in the same last segment.
func featureProblems(in Input, names []string, raw map[string]*source.Obj) []*fail.Error {
	first := map[string]string{}
	var out []*fail.Error
	for _, n := range names {
		from := source.ChoicesFrom(raw[n])
		keys := make([]string, 0, len(from))
		for k := range from {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			seg := source.LastSegment(k)
			where := fmt.Sprintf("%s/%s/tools.toml [choices] %s", in.ShownRoot, n, k)
			if f, ok := first[seg]; ok {
				out = append(out, fail.New(fail.Usage, "%s and %s end in the same segment %s - rename one", f, where, seg))
				continue
			}
			first[seg] = where
		}
	}
	return out
}

func asObj(v any) *source.Obj {
	if o, ok := v.(*source.Obj); ok {
		return o
	}
	return source.NewObj()
}

// Origin is the origin of a value of a tool, for config get (D15, D20,
// D34, D35).
type Origin struct {
	Value  any
	Source string // "file", "derived", "contributed" or "default".
	// ContributedBy names the tools whose [contributes.<tool>] changed the
	// value, sorted; empty when no contribution changed it.
	ContributedBy []string
}

// OriginOf gives the value at <path> of the selected tool <tool> in the
// merged values <res>: the defaults, the contributions of the selected tools
// <selected>, the derive scripts, the file and the overrides, in the order
// of Merge. <user> holds the user values and <over> the
// [overrides.tools.<name>] tables (tool name to table, <over> can be nil).
// The source names the last layer of that order that has the path: "file"
// when the user values or the overrides have it, else "derived" when the
// derive script of the tool gave it, else "contributed" when a contribution
// changed the value, else "default".
func OriginOf(idx *source.Index, res *Result, user, over *source.Obj, selected []string, tool string, path []string) Origin {
	merged := getpath(res.Values[tool], path)
	var defs any = source.NewObj()
	if m := idx.Manifests[tool]; m != nil {
		defs = tableOf(m.Raw.Get("defaults"))
	}
	// inFile: the values file has the path. A file without the table of the
	// tool has no path, also the empty one of a whole table.
	inFile := false
	var own any = source.NewObj()
	if user != nil && user.Get(tool) != nil {
		own = user.Get(tool)
		inFile = getpath(own, path) != nil
	}
	var mine any = source.NewObj()
	if over != nil {
		if o, ok := over.Get(tool).(*source.Obj); ok {
			mine = o
			inFile = inFile || getpath(mine, path) != nil
		}
	}
	var derived any = source.NewObj()
	if d := res.Derived[tool]; d != nil {
		derived = d
	}
	// plain: the merge without the contributions.
	plain := getpath(replaceMerge(contributionMerge(replaceMerge(defs, derived), own), mine), path)
	o := Origin{Value: merged, Source: "default"}
	if !source.Equal(merged, plain) {
		for _, t := range sortedUnique(selected) {
			m := idx.Manifests[t]
			if m == nil || t == tool {
				continue
			}
			co, ok := m.Raw.Get("contributes").(*source.Obj)
			if !ok {
				continue
			}
			if getpath(co.Get(tool), path) != nil {
				o.ContributedBy = append(o.ContributedBy, t)
			}
		}
	}
	switch {
	case inFile:
		o.Source = "file"
	case res.Derived[tool] != nil && getpath(derived, path) != nil:
		o.Source = "derived"
	case len(o.ContributedBy) > 0:
		o.Source = "contributed"
	}
	return o
}

// EngineKeys are the keys of a [tools.<name>] entry that the engine reads
// itself: ReadRepo leaves them out of the user values, so Merge never merges
// them (D34). projects names the [projects.<name>] tables of repo.toml
// that the tool serves.
var EngineKeys = []string{"env", "projects"}

// EngineOrigin gives the value at <path> of the tool of the manifest <m>
// when <path> starts with an engine key, and false otherwise: the value of
// the entry <entry> of the values file (source "file"), else the default
// of the engine (source "default"). The default of env is the
// default_envs of the tool (D34), and the default of projects is [].
func EngineOrigin(m *source.Manifest, entry *source.Obj, path []string) (Origin, bool) {
	engine := false
	for _, k := range EngineKeys {
		engine = engine || (len(path) > 0 && path[0] == k)
	}
	if !engine {
		return Origin{}, false
	}
	if entry != nil && entry.Has(path[0]) {
		return Origin{Value: getpath(entry, path), Source: "file"}, true
	}
	def := source.NewObj()
	if m != nil {
		envs := make([]any, len(m.DefaultEnvs))
		for i, e := range m.DefaultEnvs {
			envs[i] = e
		}
		def.Set("env", envs)
	}
	def.Set("projects", []any{})
	return Origin{Value: getpath(def, path), Source: "default"}, true
}
