package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/migrate"
	"github.com/virajp/bootstrap/cli/internal/questions"
)

// TestDecisionData: the data of a stop for a decision has the plan, the
// outcomes, the prompt and the items with their step; no item is [].
func TestDecisionData(t *testing.T) {
	d := decisionDataOf(writeData{Plan: planData{Changes: []changeData{}, Files: []fileData{}, Skipped: []skipData{},
		Pending: []pendingData{}, Notes: []string{}, Values: []valueData{}}, Outcomes: []outcomeData{}}, "p", []migrate.Item{
		{Step: "repo/migrations/4.py", ID: "a", File: "x", Question: "q"},
		{Step: "repo/tools/t/migrations/2.py", ID: "b", File: "y", Key: "k", Question: "q2", Instruction: "i"},
	})
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"plan":{"changes":[],"files":[],"skipped":[],"pending":[],"notes":[],"values":[]},"outcomes":[],"prompt":"p","items":[` +
		`{"step":"repo/migrations/4.py","id":"a","file":"x","question":"q"},` +
		`{"step":"repo/tools/t/migrations/2.py","id":"b","file":"y","key":"k","question":"q2","instruction":"i"}]}`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
	if b, _ := json.Marshal(decisionDataOf(writeData{}, "p", nil)); !json.Valid(b) || !strings.HasSuffix(string(b), `"items":[]}`) {
		t.Errorf("no item: %s", b)
	}
}

// TestPendingJSONHint: the hint of a pending question names config set on the
// repo side only: the Mac has no config command (D14).
func TestPendingJSONHint(t *testing.T) {
	const answer = ", or give it with --answer <tool>.<key>=<value>"
	for _, c := range []struct {
		sd   core.Side
		want string
	}{
		{repoSide, "set each with bootstrap config set tools.<tool>.<key> <value>" + answer},
		{macSide, "add each to its [tools.<tool>] table of macos.toml" + answer},
	} {
		a, _, _ := pickApp("", false, true)
		a.pendingJSON(&core.PlanResult{Side: c.sd, Pending: []questions.Question{{Tool: "q", Key: "k"}}}, opts{})
		if want := "the questions q.k have no answer; nothing written - " + c.want; len(a.errors) != 1 || a.errors[0].Message != want {
			t.Errorf("errors %+v, want %q", a.errors, want)
		}
	}
}
