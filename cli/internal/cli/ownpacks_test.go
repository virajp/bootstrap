package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// TestConfigPacks: set, get, show and unset of an own pack.
func TestConfigPacks(t *testing.T) {
	dir, run := valuesRepo(t)
	file := filepath.Join(dir, "packs.toml")
	ok := func(want string, args ...string) {
		t.Helper()
		if code, out, errs := run(append([]string{"config"}, args...)...); code != fail.OK || !strings.Contains(out, want) || strings.Contains(out+errs, "bootstrap sync") {
			t.Errorf("%v: code %d, stdout %q, stderr %q", args, code, out, errs)
		}
	}
	text := func(want string) {
		t.Helper()
		if b, err := os.ReadFile(file); err != nil || string(b) != want {
			t.Errorf("packs.toml %v:\n%s", err, b)
		}
	}
	const head = "# The own packs of bootstrap for this repository. See docs/sync/index.md of bootstrap.\n"

	// No file.
	ok(`{"key":"packs","value":null,"source":"default"}`, "get", "packs")
	ok("{}", "show", "packs", "--format", "yaml")
	ok(`"data":{"key":"packs.web"}`, "unset", "packs.web", "--json")

	ok("", "set", "packs.web", `{"description":"Web","labels":{"tier":"x"},"a":{"list":["y"]},"b":{}}`)
	text(head + "\n[pack.web]\ndescription = \"Web\"\n\n[pack.web.a]\nlist = [ \"y\" ]\n\n[pack.web.b]\n\n[pack.web.labels]\ntier = \"x\"\n")
	ok(`{"key":"packs.web","value":{"a":{"list":["y"]},"b":{},"description":"Web","labels":{"tier":"x"}},"source":"file"}`, "get", "packs.web")
	// The whole pack is new.
	ok(`"data":{"key":"packs.web","value":{"a":{}}}`, "set", "packs.web", `{"a":{}}`, "--json")
	ok("", "set", "packs.all", `{"pack:web":{}}`)
	ok(`{"key":"packs","value":{"all":{"pack:web":{}},"web":{"a":{}}},"source":"file"}`, "get", "packs")
	ok(`"pack": {`, "show", "packs", "--format", "json")

	// config show with no name does not show them.
	if code, out, _ := run("config", "show", "--format", "json"); code != fail.OK || strings.Contains(out, "pack") {
		t.Errorf("show: code %d, %s", code, out)
	}

	// Another own pack names it.
	if code, _, errs := run("config", "unset", "packs.web"); code != fail.Usage || !strings.Contains(errs, "the own pack web is in the own packs all, so config unset cannot remove it") {
		t.Errorf("unset of a named pack: code %d, %s", code, errs)
	}
	ok("", "unset", "packs.all")
	text(head + "\n[pack.web]\n\n[pack.web.a]\n")
	ok("", "unset", "packs.web")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("the empty file stays: %v", err)
	}
}

// TestConfigPacksRefused: a refused write is code 2 and changes nothing.
func TestConfigPacksRefused(t *testing.T) {
	dir, clone, run := valuesRepoClone(t)
	writeFile(t, filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\na = { required = true }\n[pack.cat]\na = {}\n", 0o644)
	file := filepath.Join(dir, "packs.toml")
	const text = "# Mine.\nother = 1\n\n[pack.bad]\nnope = {}\n"
	writeFile(t, file, text, 0o644)
	for _, c := range []struct{ key, value, want string }{
		{"packs.cat", `{"a":{}}`, "cat is a pack of the catalog, so packs.cat cannot be set"},
		{"packs.base", `{"a":{}}`, "base is a pack of the catalog"},
		{"packs.a", `{"b":{}}`, "a is a bootstrap tool, so packs.a cannot be set"},
		{"packs.p", `[]`, "packs.p needs a JSON object, not []"},
		{"packs.p", `x`, "packs.p needs a JSON object, not x"},
		{"packs.p", `{"a":null}`, "packs.p has a value that TOML cannot hold"},
		{"packs.p", `{"nope":{}}`, "nope is not a bootstrap tool (named in pack p)"},
		{"packs.p", `{"a":{"required":true}}`, "required is not a value that a pack can give"},
		{"packs.p", `{"a":{"flag":"x"}}`, "flag is a string, but it is a boolean"},
		{"packs.p", `{"pack:bad":{}}`, "names the own pack bad, which is not valid"},
		{"packs.p", `{"A":{}}`, "A is not a bootstrap tool (named in pack p)"},
		{"packs.p", `{"a/files":{}}`, `"a/files" is not a bootstrap tool`},
		{"packs.p", `{".":{}}`, `"." is not a bootstrap tool`},
		{"packs.p", `{"..":{}}`, `".." is not a bootstrap tool`},
		{"packs.p", `{"m\u001b\u0007\n[OK]":{}}`, `"m\x1b\a\n[OK]" is not a bootstrap tool`},
		{"packs.n\x1b\a\n[OK]", `{}`, `"n\x1b\a\n[OK]" is not a name of a pack`},
		{`packs.".."`, `{}`, `".." is not a name of a pack`},
		{"packs", `{}`, "packs names each own pack"},
		{"packs.p.a", `{}`, "a key of the own packs is packs or packs.<name>"},
	} {
		if code, _, errs := run("config", "set", c.key, c.value); code != fail.Usage || !strings.Contains(errs, c.want) {
			t.Errorf("set %s %s: code %d, %s", c.key, c.value, code, errs)
		}
	}
	if code, _, errs := run("config", "unset", "packs"); code != fail.Usage {
		t.Errorf("unset packs: code %d, %s", code, errs)
	}
	if b, _ := os.ReadFile(file); string(b) != text {
		t.Errorf("packs.toml:\n%s", b)
	}
	// A pack that is not valid goes, and the file with another key stays.
	if code, _, errs := run("config", "unset", "packs.bad"); code != fail.OK {
		t.Errorf("unset packs.bad: code %d, %s", code, errs)
	}
	if b, _ := os.ReadFile(file); string(b) != "# Mine.\nother = 1\n" {
		t.Errorf("packs.toml:\n%s", b)
	}
}

// TestConfigPacksBroken: a file that does not parse stops a command on a packs
// key with code 2. Each other config command does not read it.
func TestConfigPacksBroken(t *testing.T) {
	dir, run := valuesRepo(t)
	writeFile(t, filepath.Join(dir, "packs.toml"), "[pack.p\n", 0o644)
	for _, args := range [][]string{
		{"get", "packs"}, {"get", "packs.p"}, {"set", "packs.p", `{"a":{}}`}, {"unset", "packs.p"}, {"show", "packs"},
	} {
		if code, _, errs := run(append([]string{"config"}, args...)...); code != fail.Usage || !strings.Contains(errs, "packs.toml: toml: ") {
			t.Errorf("%v: code %d, %s", args, code, errs)
		}
	}
	for _, args := range [][]string{
		{"get", "repo.repo_name"}, {"get", "tools.a.flag"}, {"set", "tools.a.count", "2"}, {"unset", "tools.a.count"}, {"show"}, {"show", "tools"},
	} {
		if code, _, errs := run(append([]string{"config"}, args...)...); code != fail.OK || strings.Contains(errs, "packs.toml") {
			t.Errorf("%v: code %d, %s", args, code, errs)
		}
	}
}

// TestConfigPacksLoop: config set never writes a loop of own packs, and it can
// repair a loop that a person wrote.
func TestConfigPacksLoop(t *testing.T) {
	for _, c := range []struct{ name, text, key, value, loop string }{
		{"itself", "[pack.q]\na = {}\n", "packs.p", `{"pack:p":{}}`, "p -> p"},
		{"two packs", "[pack.p]\n\"pack:q\" = {}\n[pack.q]\na = {}\n", "packs.q", `{"pack:p":{}}`, "q -> p -> q"},
		{"three packs", "[pack.p]\n\"pack:q\" = {}\n[pack.q]\n\"pack:r\" = {}\n[pack.r]\na = {}\n", "packs.r", `{"pack:p":{}}`, "r -> p -> q -> r"},
		// The own pack cat wins over the catalog pack cat in the pack p.
		{"the name of a catalog pack", "[pack.cat]\n\"pack:cat\" = {}\n\"pack:p\" = {}\n[pack.p]\na = {}\n", "packs.p", `{"pack:cat":{}}`, "p -> cat -> p"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, clone, run := valuesRepoClone(t)
			writeFile(t, filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\na = { required = true }\n[pack.cat]\na = {}\n", 0o644)
			file := filepath.Join(dir, "packs.toml")
			writeFile(t, file, c.text, 0o644)
			if code, _, errs := run("config", "set", c.key, c.value); code != fail.Usage || !strings.Contains(errs, "packs.toml: a pack loop: "+c.loop+"\n") {
				t.Errorf("code %d, %s", code, errs)
			}
			if b, _ := os.ReadFile(file); string(b) != c.text {
				t.Errorf("packs.toml:\n%s", b)
			}
		})
	}

	dir, run := valuesRepo(t)
	writeFile(t, filepath.Join(dir, "packs.toml"), "[pack.p]\n\"pack:q\" = {}\n[pack.q]\n\"pack:p\" = {}\n", 0o644)
	for _, args := range [][]string{{"packs.p", `{"a":{}}`}, {"packs.r", `{"pack:q":{}}`}} {
		if code, _, errs := run("config", "set", args[0], args[1]); code != fail.OK {
			t.Errorf("repair %v: code %d, %s", args, code, errs)
		}
	}
}

// TestConfigPacksText: a write that the line editor does not do, for a pack of
// dotted keys, writes each text exactly and changes no other key.
func TestConfigPacksText(t *testing.T) {
	t.Setenv("CANARY", "s3cret")
	for n := 1; n <= 3; n++ {
		dir, run := valuesRepo(t)
		file := filepath.Join(dir, "packs.toml")
		writeFile(t, file, "x = \"old\"\npack.p.a = {}\npack.q.a = {}\n", 0o644)
		text := strings.Repeat(`\`, n) + `(strenv(CANARY))` + strings.Repeat(`\`, n) + `(.x = "new")`
		obj, _ := json.Marshal(map[string]any{"description": text, "a": map[string]any{"list": []string{text}}})
		if code, _, errs := run("config", "set", "packs.p", string(obj)); code != fail.OK {
			t.Fatalf("code %d, %s", code, errs)
		}
		var got map[string]any
		if _, err := toml.DecodeFile(file, &got); err != nil {
			t.Fatal(err)
		}
		want := map[string]any{"x": "old", "pack": map[string]any{
			"p": map[string]any{"description": text, "a": map[string]any{"list": []any{text}}}, "q": map[string]any{"a": map[string]any{}}}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	}
}

// TestTomlText: the same for the command toml, for a value and for a key.
func TestTomlText(t *testing.T) {
	t.Setenv("CANARY", "s3cret")
	for n := 1; n <= 3; n++ {
		dir := realTemp(t)
		file := filepath.Join(dir, "f.toml")
		writeFile(t, file, "x = \"old\"\n[[l]]\na = 1\n", 0o644)
		text := strings.Repeat(`\`, n) + `(strenv(CANARY))` + strings.Repeat(`\`, n) + `(.x = "new")`
		val, _ := json.Marshal(text)
		if code, _, errs := tomlRun(t, dir, nil, "set", "f.toml", "t.'"+text+"'", string(val)); code != fail.OK {
			t.Fatalf("code %d, %s", code, errs)
		}
		var got map[string]any
		if _, err := toml.DecodeFile(file, &got); err != nil {
			t.Fatal(err)
		}
		if got["x"] != "old" || !reflect.DeepEqual(got["t"], map[string]any{text: text}) {
			t.Errorf("got %q", got)
		}
	}
}

// TestConfigPacksComment: a new value of a pack keeps the comment above the
// next pack.
func TestConfigPacksComment(t *testing.T) {
	dir, run := valuesRepo(t)
	file := filepath.Join(dir, "packs.toml")
	const next = "# The API.\n[pack.z]\na = {}\n"
	writeFile(t, file, "# Mine.\n[pack.p]\na = {}\n\n"+next, 0o644)
	if code, _, errs := run("config", "set", "packs.p", `{"b":{}}`); code != fail.OK {
		t.Fatalf("code %d, %s", code, errs)
	}
	if b, _ := os.ReadFile(file); string(b) != "# Mine.\n[pack.p]\n\n[pack.p.b]\n"+next {
		t.Errorf("packs.toml:\n%s", b)
	}
}

// TestConfigUnsetRecordedPack: config unset keeps an own pack that a project
// records, but not when the catalog has a pack of that name (D6).
func TestConfigUnsetRecordedPack(t *testing.T) {
	dir, clone, run := valuesRepoClone(t)
	writeFile(t, filepath.Join(clone, "repo", "packs.toml"), "[pack.base]\na = { required = true }\n[pack.cat]\na = {}\n", 0o644)
	file := filepath.Join(dir, "packs.toml")
	const text = "[pack.cat]\nb = {}\n[pack.free]\na = {}\n[pack.mine]\nnope = {}\n"
	writeFile(t, file, text, 0o644)
	repo, err := os.ReadFile(filepath.Join(dir, "repo.toml"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "repo.toml"), string(repo)+"\n[projects.web]\nfolder = \"web\"\npacks = [ \"mine\", \"cat\" ]\n\n[projects.api]\nfolder = \"api\"\npacks = [ \"mine\" ]\n", 0o644)
	stays := func(want string) {
		t.Helper()
		if b, _ := os.ReadFile(file); string(b) != want {
			t.Errorf("packs.toml:\n%s", b)
		}
	}
	code, _, errs := run("config", "unset", "packs.mine")
	if code != fail.Usage || !strings.Contains(errs, "the own pack mine is in the packs of the projects api, web, so config unset cannot remove it") ||
		!strings.Contains(errs, "Remove mine from projects.<project>.packs of each of them first") {
		t.Errorf("a recorded pack: code %d, %s", code, errs)
	}
	stays(text)
	if code, _, errs := run("config", "unset", "packs.cat"); code != fail.OK {
		t.Errorf("a recorded pack with the name of a catalog pack: code %d, %s", code, errs)
	}
	after := strings.TrimPrefix(text, "[pack.cat]\nb = {}\n")
	stays(after)

	// With no readable clone, only a recorded name stops.
	if err := os.RemoveAll(clone); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run("config", "unset", "packs.mine"); code == fail.OK || strings.Contains(errs, "in the packs of the projects") {
		t.Errorf("no clone, a recorded pack: code %d, %s", code, errs)
	}
	stays(after)
	if code, _, errs := run("config", "unset", "packs.free"); code != fail.OK {
		t.Errorf("no clone, another pack: code %d, %s", code, errs)
	}
}
