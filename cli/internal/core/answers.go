package core

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/macos"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/repo"
	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// CheckAnswers examines the answers <answers> of the selection <sel>, and
// gives each one by the name of its question. The answer of a flag must name
// a question of the selected tools, and an empty answer is only for an
// optional or a group question: else a problem with code 2.
func CheckAnswers(sel *Selected, answers []Answer) (map[string]string, error) {
	byName := map[string]questions.Question{}
	for _, qq := range questions.Of(sel.Idx, sel.Tools) {
		byName[qq.Name()] = qq
	}
	given := map[string]string{}
	var errs []error
	for _, ans := range answers {
		if ans.Flag == "" {
			given[ans.Name] = ans.Value
			continue
		}
		name, value, ok := strings.Cut(ans.Flag, "=")
		qq, known := byName[name]
		if !ok || !known {
			errs = append(errs, problem(fail.Usage, fmt.Sprintf("--answer %s: no question %s of the selected tools", ans.Flag, name), "the form is <tool>.<key>=<value>"))
			continue
		}
		if value == "" && qq.Necessary() {
			errs = append(errs, problem(fail.Usage, fmt.Sprintf("--answer %s: an empty answer is only for an optional or a group question", ans.Flag), fmt.Sprintf("give it with --answer %s=<value>", name)))
			continue
		}
		given[name] = value
	}
	if err := join(errs); err != nil {
		return nil, err
	}
	return given, nil
}

// Pending gives the questions of <sel> with no answer, in the order of the
// questions: each question with no answer in <given> and in the files, each
// question of a group with no answer that is not empty, and the last
// question of such a group. With <only>, it gives only the questions of
// those tools.
func Pending(sel *Selected, given map[string]string, only map[string]bool) []questions.Question {
	all := questions.Of(sel.Idx, sel.Tools)
	filled := func(q questions.Question) bool {
		if v, ok := given[q.Name()]; ok {
			return v != ""
		}
		v, ok := questions.Answer(sel.User, sel.Over, q)
		return ok && !questions.Empty(v)
	}
	open := map[string]bool{}
	last := map[string]int{}
	for i, qq := range all {
		if qq.Group == "" {
			continue
		}
		empty := true
		for _, m := range questions.Members(all, qq) {
			if filled(m) {
				empty = false
			}
		}
		open[qq.GroupName()] = empty
		last[qq.GroupName()] = i
	}
	var out []questions.Question
	for i, qq := range all {
		if only != nil && !only[qq.Tool] {
			continue
		}
		inOpen := qq.Group != "" && open[qq.GroupName()]
		_, flagged := given[qq.Name()]
		_, inFiles := questions.Answer(sel.User, sel.Over, qq)
		if (!flagged && (!inFiles || inOpen)) || (inOpen && last[qq.GroupName()] == i) {
			out = append(out, qq)
		}
	}
	return out
}

// PickAnswer is the answer of a { from } choice: the pick Value of the dotted
// key Key of the tool Tool. An empty Value removes a pick that is set.
type PickAnswer struct{ Tool, Key, Value string }

// PicksOf gives the picks of the { from } choices of the selection <sel> of
// the values <file> (the file or folder that SelectionOf read) on the side
// <sd>: the merge of its values as the sync merges them, with the derive
// scripts and the [overrides.mise] table, and no pick check. A merge that
// fails gives no pick: the sync reports its problems.
func PicksOf(sd Side, sel *Selected, file string) []values.Pick {
	res, err := mergeOf(sd, sel, file, nil)
	if err != nil || res == nil {
		return nil
	}
	return res.Picks
}

// mergeOf is the merge of PicksOf, with the user values <user> in place of
// sel.User when it is not nil.
func mergeOf(sd Side, sel *Selected, file string, user *source.Obj) (*values.Result, error) {
	if sel == nil || sel.Idx == nil || sel.Res == nil {
		return nil, nil
	}
	if user == nil {
		user = sel.User
	}
	in := values.Input{
		Index:       sel.Idx,
		Selected:    sel.Tools,
		Keep:        sel.Res.Keep,
		User:        user,
		ShownRoot:   sel.Idx.Source.ToolsShown(),
		Overrides:   sel.Over,
		NoPickCheck: true,
	}
	// The same derive step and [overrides.mise] table as the front-end of
	// the sync (macos.go toolValues, repo/context.go), so the candidates
	// are the ones of the next sync. The sync shows the stderr of a script.
	if sd.Mac {
		in.Derive = macos.Derive(sd.Home(), sel.Idx, io.Discard)
		in.MiseOverrides = values.MiseOverridesFile(file)
	} else {
		in.Derive = repo.Derive(sd.Root, file, sel.Idx, io.Discard)
		in.MiseOverrides = values.MiseOverridesOf(sel.Raw)
	}
	return values.Merge(in)
}

// CheckPicks examines the pick answers <answers> against the picks <picks>:
// each one must name a { from } choice of a selected tool, and its value
// must be empty or one of the candidates. Else a problem with code 2.
func CheckPicks(picks []values.Pick, answers []PickAnswer) error {
	var errs []error
	for _, ans := range answers {
		i := slices.IndexFunc(picks, func(p values.Pick) bool { return p.Owner == ans.Tool && p.Key == ans.Key })
		if i < 0 {
			errs = append(errs, problem(fail.Usage, fmt.Sprintf("%s of %s is not a { from } choice of the selected tools", ans.Key, ans.Tool), ""))
			continue
		}
		if ans.Value != "" && !slices.Contains(picks[i].Candidates, ans.Value) {
			errs = append(errs, problem(fail.Usage, fmt.Sprintf("%s is not a candidate of %s of %s", ans.Value, ans.Key, ans.Tool), "the candidates are "+source.ChoiceList(picks[i].Candidates)))
		}
	}
	return join(errs)
}
