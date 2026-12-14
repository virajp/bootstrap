package scripts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// writeScript writes the script <name> of <tool> below <dir>.
func writeScript(t *testing.T, dir, tool, name, body string) {
	t.Helper()
	p := filepath.Join(dir, tool, "scripts", name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestInputJSON(t *testing.T) {
	v := source.FromMap(map[string]any{"b": 1, "a": "x"}).(*source.Obj)
	got := string(Input{Tool: "git", Values: v, Repo: &Repo{Root: "/r", Name: "n"}}.JSON())
	want := `{"tool":"git","values":{"a":"x","b":1},"repo":{"root":"/r","name":"n","members":[]}}`
	if got != want {
		t.Errorf("repo input = %s, want %s", got, want)
	}
	// A detect script gets the candidate folders and the declared folders
	// of its tool; an empty list is [] (D2, D20).
	got = string(Input{Tool: "go", Repo: &Repo{Root: "/r", Name: "n"}, Folders: []string{".", "api"}, Declared: []string{}}.JSON())
	want = `{"tool":"go","values":{},"repo":{"root":"/r","name":"n","members":[]},"folders":[".","api"],"declared":[]}`
	if got != want {
		t.Errorf("detect input = %s, want %s", got, want)
	}
	got = string(Input{Tool: "fish", Home: "/h"}.JSON())
	if want = `{"tool":"fish","values":{},"home":"/h"}`; got != want {
		t.Errorf("mac input = %s, want %s", got, want)
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	root := t.TempDir()
	writeScript(t, dir, "a", Derive, "in=$(cat); printf '{\"tool\": %s, \"pwd\": \"%s\", \"n\": 2}' \"$(printf '%s' \"$in\" | sed 's/.*\"tool\":\\(\"[a-z]*\"\\).*/\\1/')\" \"$PWD\"\n")
	writeScript(t, dir, "b", Derive, "cat > /dev/null; echo 'not json'\n")
	writeScript(t, dir, "c", Check, "cat > /dev/null; echo 'first problem'; echo; echo 'second problem'; exit 2\n")
	writeScript(t, dir, "d", Check, "cat > /dev/null; echo 'oops' >&2; exit 3\n")
	writeScript(t, dir, "e", After, "cat > /dev/null; echo '{\"restart\": \"a new shell\"}'\n")
	writeScript(t, dir, "f", After, "cat > /dev/null\n")
	writeScript(t, dir, "g", Detect, "cat; echo; echo \"$PWD\"\n")
	r := Runner{ToolsDir: dir, Shown: "repo/tools", Root: root}
	res := r.Run([]Job{
		{Tool: "a", Name: Derive, Input: []byte(`{"tool":"a"}`)},
		{Tool: "b", Name: Derive},
		{Tool: "z", Name: Derive},
		{Tool: "c", Name: Check},
		{Tool: "d", Name: Check},
		{Tool: "e", Name: After},
		{Tool: "f", Name: After},
		{Tool: "g", Name: Detect, Input: Input{Tool: "g", Repo: &Repo{Root: root}, Folders: []string{".", "api"}, Declared: []string{"api"}}.JSON()},
	})
	if len(res) != 8 || res[0].Tool != "a" || res[2].Ran {
		t.Fatalf("results = %+v", res)
	}
	o, probs := r.Derived(res[0])
	realRoot, _ := filepath.EvalSymlinks(root)
	if probs != nil || o.Get("tool") != "a" || o.Get("n") != int64(2) || (o.Get("pwd") != root && o.Get("pwd") != realRoot) {
		t.Errorf("derive a = %s, %v", source.JSON(o), probs)
	}
	if _, probs := r.Derived(res[1]); len(probs) != 1 || !strings.Contains(probs[0].Error(), "repo/tools/b/scripts/derive did not print a JSON object") {
		t.Errorf("derive b = %v", probs)
	}
	if o, probs := r.Derived(res[2]); o != nil || probs != nil {
		t.Errorf("no script = %v, %v", o, probs)
	}
	if probs := r.Checked(res[3]); len(probs) != 2 || probs[0].Error() != "check script of c: first problem" || probs[1].Error() != "check script of c: second problem" {
		t.Errorf("check c = %v", probs)
	}
	if probs := r.Checked(res[4]); len(probs) != 2 || probs[0].Error() != "repo/tools/d/scripts/check: oops" ||
		probs[1].Error() != "repo/tools/d/scripts/check failed with exit code 3" {
		t.Errorf("check d = %v", probs)
	}
	if reason, probs := r.Restart(res[5]); reason != "a new shell" || probs != nil {
		t.Errorf("after e = %q, %v", reason, probs)
	}
	if reason, probs := r.Restart(res[6]); reason != "" || probs != nil {
		t.Errorf("after f = %q, %v", reason, probs)
	}
	// A detect script runs one time, in the root, with the folders and the
	// declared folders on stdin (D2, D20).
	if out := strings.Split(strings.TrimSpace(string(res[7].Stdout)), "\n"); res[7].Code != 0 || len(out) != 2 ||
		!strings.HasSuffix(out[0], `"folders":[".","api"],"declared":["api"]}`) || (out[1] != root && out[1] != realRoot) {
		t.Errorf("detect g = %d %q", res[7].Code, res[7].Stdout)
	}
}

// fakeMise puts a mise on PATH that logs each call to <log> and runs the
// command after `x --`. With <failEnv>, `mise x -- env -0` fails.
func fakeMise(t *testing.T, log string, failEnv bool) {
	t.Helper()
	bin := t.TempDir()
	fail := ""
	if failEnv {
		fail = `[ "$3" = env ] && exit 1` + "\n"
	}
	body := "#!/bin/bash\necho \"$*\" >> '" + log + "'\n" + fail + "shift 2\nexec \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "mise"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestRunEnvOnce: with the exec prefix mise x -- of today, mise resolves
// each folder of a Run once, and the scripts run with bash. When
// `mise x -- env -0` fails, each script runs as `mise x -- bash`.
func TestRunEnvOnce(t *testing.T) {
	for _, failEnv := range []bool{false, true} {
		dir := t.TempDir()
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
		log := filepath.Join(t.TempDir(), "log")
		fakeMise(t, log, failEnv)
		for _, tool := range []string{"a", "b", "c"} {
			writeScript(t, dir, tool, Detect, "cat > /dev/null; basename \"$PWD\"\n")
		}
		r := Runner{ToolsDir: dir, Shown: "repo/tools", Root: root, Exec: []string{"mise", "x", "--"}}
		res := r.Run([]Job{
			{Tool: "a", Name: Detect}, {Tool: "b", Name: Detect}, {Tool: "c", Name: Detect},
			{Tool: "a", Name: Detect, Dir: "sub"}, {Tool: "b", Name: Detect, Dir: "sub"},
		})
		for i, rs := range res {
			if want := map[bool]string{false: filepath.Base(root), true: "sub"}[i > 2]; rs.Code != 0 || strings.TrimSpace(string(rs.Stdout)) != want {
				t.Errorf("failEnv=%v job %d = %d %q %q", failEnv, i, rs.Code, rs.Stdout, rs.Stderr)
			}
		}
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		calls := strings.Count(string(b), "x -- env -0")
		bashes := strings.Count(string(b), "x -- bash")
		if calls != 2 || (!failEnv && bashes != 0) || (failEnv && bashes != 5) {
			t.Errorf("failEnv=%v mise calls:\n%s", failEnv, b)
		}
	}
}

// TestRunExec: the scripts run with the prefix of Exec, exec of [runner],
// in place of mise x --.
func TestRunExec(t *testing.T) {
	for _, failEnv := range []bool{false, true} {
		dir, root, bin := t.TempDir(), t.TempDir(), t.TempDir()
		log := filepath.Join(t.TempDir(), "log")
		fail := ""
		if failEnv {
			fail = `[ "$2" = env ] && exit 1` + "\n"
		}
		rx := filepath.Join(bin, "rx")
		body := "#!/bin/bash\necho \"$*\" >> '" + log + "'\n" + fail + "shift 1\nexec \"$@\"\n"
		if err := os.WriteFile(rx, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		writeScript(t, dir, "a", Detect, "cat > /dev/null; echo ok\n")
		r := Runner{ToolsDir: dir, Shown: "repo/tools", Root: root, Exec: []string{rx, "run"}}
		res := r.Run([]Job{{Tool: "a", Name: Detect}})
		if res[0].Code != 0 || strings.TrimSpace(string(res[0].Stdout)) != "ok" {
			t.Errorf("failEnv=%v result %+v", failEnv, res[0])
		}
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		want := "run env -0\n"
		if failEnv {
			want += "run bash " + r.Path("a", Detect) + "\n"
		}
		if string(b) != want {
			t.Errorf("failEnv=%v calls %q, want %q", failEnv, b, want)
		}
	}
}

// TestRunNoExec: with no exec prefix, each script runs with bash and the
// environment of the engine, and no runner is called (D7).
func TestRunNoExec(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	log := filepath.Join(t.TempDir(), "log")
	fakeMise(t, log, false)
	t.Setenv("BOOTSTRAP_NOEXEC_PROBE", "seen")
	writeScript(t, dir, "a", Detect, "cat > /dev/null; echo \"$BOOTSTRAP_NOEXEC_PROBE\"\n")
	r := Runner{ToolsDir: dir, Shown: "repo/tools", Root: root}
	res := r.Run([]Job{{Tool: "a", Name: Detect}})
	if res[0].Code != 0 || strings.TrimSpace(string(res[0].Stdout)) != "seen" {
		t.Errorf("job = %d %q %q", res[0].Code, res[0].Stdout, res[0].Stderr)
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Errorf("a runner was called: %v", err)
	}
}
