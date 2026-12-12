package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/contract"
	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/field"
	"github.com/virajp/bootstrap/cli/internal/questions"
	"github.com/virajp/bootstrap/cli/internal/source"
)

const askTOML = `
[questions.a]
question = "A?"
group = "g"
example = "pa"
note = "a note"
[questions.b]
question = "B?"
group = "g"
[questions.c]
question = "C?"
optional = true
[questions.d]
question = "D?"
example = "pd"
`

// catalogKeys holds the keys that each tool needs: a summary and a category
// of catalogFile, the categories file of the clone.
const (
	catalogKeys = "summary = \"A tool\"\ncategory = \"core\"\n"
	catalogFile = "[category.core]\ntitle = \"Core\"\n"
)

// envKeys and runnerTOML declare the env names, the main env and the
// [runner] of the repo mise tool of today on one tool of a test catalog:
// the engine has no fallback for them (D14).
const (
	envKeys    = "env_names = [ \"dev\", \"ci\" ]\nmain_env = \"dev\"\n"
	runnerTOML = "\n[runner]\nexec = [ \"mise\", \"x\", \"--\" ]\ntasks = [ \"mise\", \"tasks\", \"ls\", \"--json\", \"--no-global\", \"--hidden\" ]\n"
	// macRunnerTOML is the [runner] of the Mac mise tool of today.
	macRunnerTOML = "\n[runner]\nexec = [ \"mise\", \"x\", \"--\" ]\npath = \"~/.local/bin/mise\"\ninstall_hint = \"curl https://mise.run | sh\"\nbootstrap = [ \"mise\", \"bootstrap\", \"--yes\" ]\nown_folder = \"zz-macos\"\n"
)

// askIndex gives the Mac index of the tool t with the questions of askTOML,
// and of the tool u that needs t.
func askIndex(t *testing.T, tools map[string]string) *source.Index {
	t.Helper()
	root := t.TempDir()
	for name, text := range tools {
		p := filepath.Join(root, "macos", "tools", name, "tools.toml")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(catalogKeys+text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "macos", "categories.toml"), []byte(catalogFile), 0o644); err != nil {
		t.Fatal(err)
	}
	x, err := source.Source{Root: root, Side: source.Macos}.Open()
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func userOf(kv map[string]any) *source.Obj {
	tt := source.NewObj()
	for k, v := range kv {
		tt.Set(k, v)
	}
	o := source.NewObj()
	o.Set("t", tt)
	return o
}

// asker is a prompt that gives the queued texts and records each field.
type asker struct {
	texts []string
	specs []field.Spec
}

func (k *asker) prompt(s field.Spec) (string, error) {
	k.specs = append(k.specs, s)
	if len(k.texts) == 0 {
		return "", errors.New("interrupted")
	}
	v := k.texts[0]
	k.texts = k.texts[1:]
	return v, nil
}

type askRun struct {
	terminal bool
	user     map[string]any
	answers  []string
	texts    []string
}

func runAsk(t *testing.T, r askRun) ([][3]string, fail.Code, *asker, string, string) {
	t.Helper()
	sel := &core.Selected{Idx: askIndex(t, map[string]string{"t": askTOML}), Tools: []string{"t"}, User: userOf(r.user)}
	var stdout, stderr bytes.Buffer
	k := &asker{texts: r.texts}
	a := &app{stdout: &stdout, stderr: &stderr, getenv: func(string) string { return "" }, terminal: r.terminal, prompt: k.prompt}
	out, code := a.ask(true, sel, opts{answers: r.answers}, nil)
	return out, code, k, stdout.String(), stderr.String()
}

func TestAskFlagsFirst(t *testing.T) {
	out, code, k, _, _ := runAsk(t, askRun{terminal: true, answers: []string{"t.a=x", "t.c=", "t.d=y"}, texts: []string{"z"}})
	want := [][3]string{{"t", "a", "x"}, {"t", "b", "z"}, {"t", "c", ""}, {"t", "d", "y"}}
	if code != fail.OK || !reflect.DeepEqual(out, want) {
		t.Fatalf("code %d out %v", code, out)
	}
	if len(k.specs) != 1 || k.specs[0].Question != "B? (t.b)" || k.specs[0].Necessary {
		t.Errorf("specs = %+v", k.specs)
	}
}

func TestAskField(t *testing.T) {
	_, code, k, _, _ := runAsk(t, askRun{terminal: true, user: map[string]any{"b": "x"}, texts: []string{"1", "", "4"}})
	if code != fail.OK {
		t.Fatalf("code %d", code)
	}
	want := []field.Spec{
		{Question: "A? (t.a) Example: pa", Note: "a note"},
		{Question: "C? (t.c)"},
		{Question: "D? (t.d) Example: pd", Necessary: true},
	}
	if !reflect.DeepEqual(k.specs, want) {
		t.Errorf("specs = %+v, want %+v", k.specs, want)
	}
}

// The field starts with the full detected value, and the example is only in
// the question line. A detect that fails gives an empty field, not the
// example. A detect with 2 or more lines gives a list: a tab splits a value
// from its label, and a value that an earlier line gave is skipped. A
// detect reads the folder of its tool as BOOTSTRAP_TOOL_DIR.
func TestAskFieldDetect(t *testing.T) {
	const toml = `
[questions.e]
question = "E?"
detect = "echo 'ssh-ed25519 AAAAfull key comment'"
example = "ssh-ed25519 AAAA..."
[questions.f]
question = "F?"
detect = "echo no key; exit 1"
example = "ssh-ed25519 AAAA..."
[questions.g]
question = "G?"
detect = "printf 'k1\\tKey one\\nk2\\n\\nk1\\tagain\\n'"
[questions.h]
question = "H?"
detect = "basename \"$BOOTSTRAP_TOOL_DIR\""
`
	sel := &core.Selected{Idx: askIndex(t, map[string]string{"t": toml}), Tools: []string{"t"}, User: userOf(nil)}
	var stdout, stderr bytes.Buffer
	k := &asker{texts: []string{"x", "y", "k1", "t"}}
	a := &app{stdout: &stdout, stderr: &stderr, getenv: func(string) string { return "" }, terminal: true, prompt: k.prompt}
	if _, code := a.ask(true, sel, opts{}, nil); code != fail.OK {
		t.Fatalf("code %d, stderr %q", code, stderr.String())
	}
	want := []field.Spec{
		{Question: "E? (t.e) Example: ssh-ed25519 AAAA...", Proposal: "ssh-ed25519 AAAAfull key comment", Necessary: true},
		{Question: "F? (t.f) Example: ssh-ed25519 AAAA...", Necessary: true},
		{Question: "G? (t.g)", Proposal: "k1", Necessary: true, Choices: []field.Choice{{Value: "k1", Label: "Key one"}, {Value: "k2", Label: "k2"}}},
		{Question: "H? (t.h)", Proposal: "t", Necessary: true},
	}
	if !reflect.DeepEqual(k.specs, want) {
		t.Errorf("specs = %+v, want %+v", k.specs, want)
	}
}

func TestAskEmptyGroupAgain(t *testing.T) {
	// The files give the group only empty answers: init asks both again, then
	// the whole group again while it is empty.
	out, code, k, stdout, _ := runAsk(t, askRun{terminal: true, user: map[string]any{"a": "", "b": "", "c": "", "d": "v"}, answers: []string{"t.b="},
		texts: []string{"", "", "", "", "e"}})
	if code != fail.OK {
		t.Fatalf("code %d", code)
	}
	if want := [][3]string{{"t", "a", ""}, {"t", "b", "e"}}; !reflect.DeepEqual(out, want) {
		t.Errorf("out = %v, want %v", out, want)
	}
	if len(k.specs) != 5 || strings.Count(stdout, "Give at least one answer: a, b\n") != 2 {
		t.Errorf("%d fields, stdout %q", len(k.specs), stdout)
	}
}

func TestAskInterrupt(t *testing.T) {
	out, code, _, _, stderr := runAsk(t, askRun{terminal: true, user: map[string]any{"a": "x", "c": ""}})
	if code != fail.Usage || out != nil || !strings.Contains(stderr, "the question t.b has no answer") {
		t.Errorf("code %d out %v stderr %q", code, out, stderr)
	}
}

func TestAskNoTerminal(t *testing.T) {
	_, code, _, _, stderr := runAsk(t, askRun{})
	for _, w := range []string{
		"the group t.g has no answer", "give at least one with --answer <tool>.<key>=<value>: a, b",
		"the question t.c has no answer", "give it with --answer t.c=<value>, or leave it empty with --answer t.c=",
		"the question t.d has no answer", "give it with --answer t.d=<value>",
	} {
		// The fix line starts with a capital letter.
		if !strings.Contains(strings.ToLower(stderr), strings.ToLower(w)) {
			t.Errorf("stderr lacks %q:\n%s", w, stderr)
		}
	}
	if strings.Contains(stderr, "t.a has no answer") || strings.Contains(stderr, "t.d=<value>, or") || code != fail.Usage {
		t.Errorf("code %d stderr:\n%s", code, stderr)
	}
	// A values file that init wrote for the group passes.
	_, code, _, _, stderr = runAsk(t, askRun{user: map[string]any{"a": "", "b": "x", "c": "", "d": "v"}})
	if code != fail.OK {
		t.Errorf("code %d stderr %q", code, stderr)
	}
}

func TestAskEmptyFlag(t *testing.T) {
	_, code, _, _, stderr := runAsk(t, askRun{answers: []string{"t.d="}})
	if code != fail.Usage || !strings.Contains(stderr, "--answer t.d=: an empty answer is only for an optional or a group question") {
		t.Errorf("code %d stderr %q", code, stderr)
	}
	// The last --answer of a question wins.
	out, code, _, _, _ := runAsk(t, askRun{user: map[string]any{"b": "", "c": ""}, answers: []string{"t.a=1", "t.a=2", "t.d=v"}})
	if code != fail.OK || out[0] != [3]string{"t", "a", "2"} {
		t.Errorf("code %d out %v", code, out)
	}
}

func TestRefuse(t *testing.T) {
	old := source.GOOS
	defer func() { source.GOOS = old }()
	source.GOOS = "linux"
	x := askIndex(t, map[string]string{
		"base": "selectable = false\n",
		"u":    "depends = [\"base\"]\n",
		"v":    "depends = [\"base\"]\n",
		"w":    "",
	})
	// A Mac tool has no hosts: a host refusal needs a repo tool.
	x.Manifests["w"].Raw.Set("hosts", []any{"macos"})
	x.Manifests["w"].Hosts = []string{"macos"}
	var stderr bytes.Buffer
	a := &app{stderr: &stderr}
	if code := a.logErr(core.Refuse(x, []string{"u", "base", "w"})); code != fail.Usage {
		t.Errorf("code %d", code)
	}
	for _, w := range []string{"base is not selectable. Select u or v.", "w needs the host macos - this host is linux"} {
		if !strings.Contains(stderr.String(), w) {
			t.Errorf("stderr lacks %q: %s", w, stderr.String())
		}
	}
	if code := a.logErr(core.Refuse(x, []string{"u", "v"})); code != fail.OK {
		t.Errorf("code %d", code)
	}
	if core.Proposable(x.Manifests["base"]) || core.Proposable(x.Manifests["w"]) || !core.Proposable(x.Manifests["u"]) {
		t.Error("proposable")
	}
}

func runQuestions(t *testing.T, user map[string]any, json bool) string {
	t.Helper()
	sel := &core.Selected{Idx: askIndex(t, map[string]string{"t": askTOML}), Tools: []string{"t"}, User: userOf(user)}
	var stdout, stderr bytes.Buffer
	a := &app{stdout: &stdout, stderr: &stderr, getenv: func(string) string { return "" }, json: json}
	if code := a.printQuestions(true, sel, opts{json: json}); code != fail.OK {
		t.Fatalf("code %d stderr %q", code, stderr.String())
	}
	if json {
		// Run prints the envelope with the data of the command.
		contract.Write(&stdout, contract.Envelope{Command: "mac questions", Data: a.data})
	}
	return stdout.String()
}

func TestQuestionsJSON(t *testing.T) {
	var env struct {
		Contract int              `json:"contract"`
		Command  string           `json:"command"`
		Data     []map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(runQuestions(t, map[string]any{}, true)), &env); err != nil {
		t.Fatal(err)
	}
	if env.Contract != 1 || env.Command != "mac questions" {
		t.Errorf("envelope = %+v", env)
	}
	rows := env.Data
	want := []map[string]any{
		{"key": "a", "group": "g", "note": "a note", "optional": false},
		{"key": "b", "group": "g", "note": "", "optional": false},
		{"key": "c", "group": "", "note": "", "optional": true},
		{"key": "d", "group": "", "note": "", "optional": false},
	}
	if len(rows) != len(want) {
		t.Fatalf("rows = %v", rows)
	}
	for i, w := range want {
		for k, v := range w {
			if rows[i][k] != v {
				t.Errorf("row %d: %s = %v, want %v", i, k, rows[i][k], v)
			}
		}
	}
}

func TestQuestionsText(t *testing.T) {
	// An answer "" shows the ok glyph alone (D16); an optional question and
	// a group question of a group with an answer are not without an answer.
	out := runQuestions(t, map[string]any{"b": "x", "d": ""}, false)
	for _, w := range []string{
		"  a   A?\n      [INFO] no answer (group g has an answer)\n",
		"  b   B?\n      [OK] x\n",
		"  c   C?\n      [INFO] no answer (optional)\n",
		"  d   D?\n      [OK]\n",
		"[INFO] 4 questions · 2 answered\n",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
	if strings.Contains(out, "without an answer") {
		t.Errorf("output:\n%s", out)
	}
	// An all-empty group: each question of it is without an answer.
	out = runQuestions(t, map[string]any{"a": "", "c": "", "d": "v"}, false)
	for _, w := range []string{
		"  a   A?\n      [ERROR] no answer\n",
		"  b   B?\n      [ERROR] no answer\n",
		"[INFO] 4 questions · 2 answered · 2 without an answer\n",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
}

func TestWarnNotSelectable(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"base": catalogKeys + "selectable = false\n", "u": catalogKeys + "depends = [\"base\"]\n"} {
		p := filepath.Join(root, "macos", "tools", name, "tools.toml")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(root, "macos.toml")
	if err := os.WriteFile(file, []byte("[tools.base]\n[tools.u]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	a := &app{stderr: &stderr, pwd: root}
	a.warnNotSelectable(true, root, file)
	want := "[WARN] base is not selectable - remove [tools.base] from macos.toml; a tool that needs it selects it\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

// A detect with 2 or more lines gives each candidate in the JSON, with the
// first value as the proposal, and a text line for each label. A question
// without a detect has an empty list.
func TestQuestionsCandidates(t *testing.T) {
	const toml = `
[questions.k]
question = "K?"
detect = "printf 'v1\\tKey one\\nv2\\tKey two\\n'"
[questions.n]
question = "N?"
`
	sel := &core.Selected{Idx: askIndex(t, map[string]string{"t": toml}), Tools: []string{"t"}, User: userOf(nil)}
	run := func(asJSON bool) string {
		var stdout, stderr bytes.Buffer
		a := &app{stdout: &stdout, stderr: &stderr, getenv: func(string) string { return "" }, json: asJSON}
		if code := a.printQuestions(true, sel, opts{json: asJSON}); code != fail.OK {
			t.Fatalf("code %d stderr %q", code, stderr.String())
		}
		if asJSON {
			contract.Write(&stdout, contract.Envelope{Command: "mac questions", Data: a.data})
		}
		return stdout.String()
	}
	var env struct {
		Data []struct {
			Key        string                `json:"key"`
			Proposal   *string               `json:"proposal"`
			Source     *string               `json:"source"`
			Candidates []questions.Candidate `json:"candidates"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(run(true)), &env); err != nil {
		t.Fatal(err)
	}
	k, n := env.Data[0], env.Data[1]
	want := []questions.Candidate{{Value: "v1", Label: "Key one"}, {Value: "v2", Label: "Key two"}}
	if !reflect.DeepEqual(k.Candidates, want) || k.Proposal == nil || *k.Proposal != "v1" || *k.Source != "detect" {
		t.Errorf("k = %+v", k)
	}
	if n.Candidates == nil || len(n.Candidates) != 0 || n.Proposal != nil {
		t.Errorf("n = %+v", n)
	}
	out := run(false)
	if !strings.Contains(out, "      [INFO] candidate: Key one\n      [INFO] candidate: Key two\n") || strings.Contains(out, "proposal (detect)") {
		t.Errorf("output:\n%s", out)
	}
}
