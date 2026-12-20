package scripts

import (
	"reflect"
	"strings"
	"testing"
)

func TestInputInstall(t *testing.T) {
	got := string(Input{Tool: "b", Home: "/h", Install: []Entry{{"a", "p"}, {"b", "mise"}}}.JSON())
	want := `{"tool":"b","values":{},"home":"/h","install":[{"key":"a","via":"p"},{"key":"b","via":"mise"}]}`
	if got != want {
		t.Errorf("input = %s, want %s", got, want)
	}
	got = string(Input{Tool: "b", Home: "/h", Install: []Entry{}}.JSON())
	if want = `{"tool":"b","values":{},"home":"/h","install":[]}`; got != want {
		t.Errorf("input with no package = %s, want %s", got, want)
	}
}

func TestListing(t *testing.T) {
	r := Runner{Shown: "macos/tools"}
	res := func(code int, out string) Result {
		return Result{Tool: "b", Name: Inventory, Ran: true, Code: code, Stdout: []byte(out), Stderr: []byte("broke\n")}
	}
	got, probs := r.Listing(res(0, `{"installed": [{"key": "a", "via": "p"}], "notes": ["n 1"]}`))
	if probs != nil || !reflect.DeepEqual(got, Listed{Installed: []Entry{{"a", "p"}}, Notes: []string{"n 1"}}) {
		t.Errorf("listing = %+v %v", got, probs)
	}
	if got, probs := r.Listing(Result{Tool: "b", Name: Inventory}); probs != nil || !reflect.DeepEqual(got, Listed{}) {
		t.Errorf("a script that did not run = %+v %v", got, probs)
	}
	for _, c := range []struct {
		name string
		res  Result
		want string
	}{
		{"exit 1", res(1, ""), "macos/tools/b/scripts/inventory: broke\nmacos/tools/b/scripts/inventory failed with exit code 1"},
		{"not JSON", res(0, "x"), "macos/tools/b/scripts/inventory: broke\nmacos/tools/b/scripts/inventory did not print a JSON object: invalid character 'x' looking for beginning of value"},
		{"unknown key", res(0, `{"other": []}`), "macos/tools/b/scripts/inventory: broke\nmacos/tools/b/scripts/inventory printed the key other - the keys are installed, present and notes"},
		{"not a list", res(0, `{"present": "p:a"}`), "macos/tools/b/scripts/inventory: broke\nmacos/tools/b/scripts/inventory printed present that is not a list of {\"key\", \"via\"} objects of strings"},
		{"an old prefixed key", res(0, `{"installed": ["p:a"]}`), "macos/tools/b/scripts/inventory: broke\nmacos/tools/b/scripts/inventory printed installed that is not a list of {\"key\", \"via\"} objects of strings"},
		{"no via", res(0, `{"installed": [{"key": "a"}]}`), "macos/tools/b/scripts/inventory: broke\nmacos/tools/b/scripts/inventory printed installed that is not a list of {\"key\", \"via\"} objects of strings"},
		{"not strings", res(0, `{"notes": [1]}`), "macos/tools/b/scripts/inventory: broke\nmacos/tools/b/scripts/inventory printed notes that is not a list of strings"},
	} {
		_, probs := r.Listing(c.res)
		var msgs []string
		for _, p := range probs {
			msgs = append(msgs, p.Error())
		}
		if got := strings.Join(msgs, "\n"); got != c.want {
			t.Errorf("%s: problems\n%s\nwant\n%s", c.name, got, c.want)
		}
	}
}
