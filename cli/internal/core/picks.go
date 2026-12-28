package core

import (
	"fmt"
	"slices"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/source"
	"github.com/virajp/bootstrap/cli/internal/values"
)

// PickState is one pick of PicksOf.
type PickState struct {
	values.Pick
	// Set: a layer gives the pick (a default, a contribution, a derive script,
	// the values file with the answers of the list, or the overrides file).
	// False with a Tool: the merge took the one candidate.
	Set bool
	// Overridden: the overrides file sets the pick, also to "", so no answer
	// changes it.
	Overridden bool
}

// PicksOf gives each pick of the { from } choices of the selection after the
// change list <l>, sorted by owner, then key: also a pick that is set, and a
// pick that the overrides file sets. The answers of l.Picks are in the
// result. It writes nothing, and runs no removal script, no migrate script
// and no dry run of the sync. The list is not of migrate: PicksOf reads no
// Init and no Scan.
func PicksOf(sd Side, l List, o Options) ([]PickState, error) {
	l.Init, l.Scan = false, false
	// PicksOnly: a merge that fails is an error.
	o.DryRun, o.PicksOnly, o.allPicks = true, true, true
	p, err := Plan(sd, l, o)
	if err != nil {
		return nil, err
	}
	return p.states, nil
}

// OpenPicks gives the picks of the plan that need an answer and that the
// overrides file does not set. No answer changes a pick of the overrides
// file: the warning of the plan names that file.
func (p *PlanResult) OpenPicks() []values.Pick {
	return slices.DeleteFunc(slices.Clone(p.Picks), func(pk values.Pick) bool {
		return pickIndex(p.Overridden, PickAnswer{Tool: pk.Owner, Key: pk.Key}) >= 0
	})
}

// SplitPicks gives the picks of <picks> to ask (each one with 2 or more
// candidates), and the picks to clear with no question (each wrong pick with
// fewer candidates).
func SplitPicks(picks []values.Pick) (ask, drop []values.Pick) {
	for _, pk := range picks {
		switch {
		case len(pk.Candidates) > 1:
			ask = append(ask, pk)
		case pk.Wrong():
			drop = append(drop, pk)
		}
	}
	return ask, drop
}

// PickAnswers gives the answers of the change list for <picks>, in their
// order, from the answers <given> of the user. A pick with no answer, or with
// an empty one, gets no entry, but a wrong pick is then cleared.
func PickAnswers(picks []values.Pick, given []PickAnswer) []PickAnswer {
	var out []PickAnswer
	for _, pk := range picks {
		ans := PickAnswer{Tool: pk.Owner, Key: pk.Key}
		for _, g := range given {
			if g.Tool == ans.Tool && g.Key == ans.Key {
				ans.Value = g.Value
			}
		}
		if ans.Value != "" || pk.Wrong() {
			out = append(out, ans)
		}
	}
	return out
}

// MissingPickLine gives the line of the pick <pk> with 2 or more candidates
// and no tool, which tells how to set it. It gives "" for each other pick.
func MissingPickLine(sd Side, pk values.Pick) string {
	if len(pk.Candidates) < 2 || pk.Tool != "" {
		return ""
	}
	how := fmt.Sprintf("run %s tools.%s.%s <candidate>", CmdName(false, "config set"), pk.Owner, pk.Key)
	if sd.Mac {
		// The Mac has no config command (D14).
		path := append([]string{"tools", pk.Owner}, strings.Split(pk.Key, ".")...)
		last := len(path) - 1
		how = fmt.Sprintf("set %s = %s in the table [%s] of %s, or press e on %s in %s",
			path[last], q(pk.Candidates[0]), strings.Join(path[:last], "."), sd.Show(sd.EditFile()), pk.Owner, CmdName(true, "tui"))
	}
	return fmt.Sprintf("%s of %s has no pick - %s (the candidates are %s)", pk.Key, pk.Owner, how, source.ChoiceList(pk.Candidates))
}
