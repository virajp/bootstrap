package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/tomledit"
)

// tomlUsage is the help of the hidden command toml, the TOML writer of the
// migration scripts (D8). It is not in Usage, in the commands of contract,
// or in the list of an error.
const tomlUsage = `usage: bootstrap toml set <file> <path> <json-value>
       bootstrap toml delete <file> <path>
       bootstrap toml table <file> <path>

The TOML writer of the migration scripts. It keeps each comment of the file.

  set      set the key <path> to <json-value>: a JSON string, number, bool,
           array or object
  delete   delete the key or the table <path>, and each table above it that
           is then empty
  table    make sure that the table <path> exists

<path> is dot-separated; a part in quotes can hold dots and slashes, as in
TOML: install."virajp/tap/x". <file> is below the current folder, or below
BOOTSTRAP_VALUES, and is not a link. A file that already has the value is
not written.
`

// tomlCmd is `bootstrap toml set|delete|table <file> <path> [value]`.
func (a *app) tomlCmd(args []string) fail.Code {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			_, _ = fmt.Fprint(a.stdout, tomlUsage)
			return fail.OK
		}
	}
	want := map[string]int{"set": 3, "delete": 2, "table": 2}
	if len(args) == 0 || want[args[0]] == 0 || len(args)-1 != want[args[0]] {
		a.fail("bootstrap toml needs set <file> <path> <json-value>, delete <file> <path> or table <file> <path>", "run bootstrap toml --help")
		return fail.Usage
	}
	verb, file, text := args[0], args[1], args[2]
	path, err := tomlPath(text)
	if err != nil {
		a.fail("the path "+text+" is not valid: "+err.Error(), `write a dot-separated path, with a part in quotes for dots or slashes, for example install."a/b"`)
		return fail.Usage
	}
	p, code := a.tomlFile(file)
	if code != fail.OK {
		return code
	}
	cur, rerr := os.ReadFile(p)
	exists := rerr == nil
	if rerr != nil && !os.IsNotExist(rerr) {
		a.fail("cannot read "+file+": "+rerr.Error(), "")
		return fail.Other
	}
	var doc map[string]any
	if _, err := toml.Decode(string(cur), &doc); err != nil {
		a.fail("cannot read "+file+": "+err.Error(), "")
		return fail.Usage
	}
	old, found := tomlLookup(doc, path)
	var next []byte
	err = nil
	switch verb {
	case "set":
		value, ok := tomledit.Decode(args[3])
		if !ok {
			a.fail("the value "+args[3]+" is not one JSON value", `write a JSON string, number, bool, array or object, for example '"x"' or '[1, 2]'`)
			return fail.Usage
		}
		if found && sameValue(old, value) {
			return fail.OK
		}
		var ok2 bool
		if next, ok2 = tomledit.Set(cur, path, value); !ok2 {
			// yq gets the decoded value as JSON again, never the argument.
			var lit []byte
			if lit, err = json.Marshal(value); err == nil {
				next, err = core.EditTOML(cur, []string{yqKey(path) + " = " + string(lit)})
			}
		}
	case "delete":
		if !found {
			return fail.OK
		}
		var ok bool
		if next, ok = tomledit.Delete(cur, path, true); !ok {
			exprs := []string{"del(" + yqKey(path) + ")"}
			for n := len(path) - 1; n > 0; n-- {
				exprs = append(exprs, "del("+yqKey(path[:n])+" | select(length == 0))")
			}
			next, err = core.EditTOML(cur, exprs)
		}
	default:
		if found {
			if _, isTable := old.(map[string]any); !isTable {
				a.fail(text+" of "+file+" is a value, not a table", "")
				return fail.Usage
			}
			return fail.OK
		}
		var ok bool
		if next, ok = tomledit.EnsureTable(cur, path); !ok {
			next, err = core.EditTOML(cur, []string{yqKey(path) + " = (" + yqKey(path) + " // {})"})
		}
	}
	if err != nil {
		return a.logErr(err)
	}
	if exists && string(next) == string(cur) {
		return fail.OK
	}
	var check map[string]any
	if _, err := toml.Decode(string(next), &check); err != nil {
		a.fail("the change of "+file+" does not give valid TOML: "+err.Error(), "")
		return fail.Other
	}
	if err := writeAtomic(p, next); err != nil {
		a.fail("cannot write "+file+": "+err.Error(), "")
		return fail.Other
	}
	return fail.OK
}

// tomlFile gives the absolute path of <file>: below the current folder or
// below BOOTSTRAP_VALUES, with no link on the way below that folder (the
// folder itself can be a link). Each other file is code 2.
func (a *app) tomlFile(file string) (string, fail.Code) {
	p := file
	if !filepath.IsAbs(p) {
		p = filepath.Join(a.pwd, p)
	}
	p = filepath.Clean(p)
	var roots []string
	for _, r := range []string{a.pwd, a.getenv("BOOTSTRAP_VALUES")} {
		if r == "" {
			continue
		}
		roots = append(roots, filepath.Clean(r))
		if real, err := filepath.EvalSymlinks(r); err == nil {
			roots = append(roots, real)
		}
	}
	linked := false
	for _, root := range roots {
		rel, err := filepath.Rel(root, p)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, "../") {
			continue
		}
		cur, ok := root, true
		for _, part := range strings.Split(rel, string(filepath.Separator)) {
			cur = filepath.Join(cur, part)
			if fi, err := os.Lstat(cur); err == nil && fi.Mode()&os.ModeSymlink != 0 {
				ok = false
				break
			}
		}
		if ok {
			return p, fail.OK
		}
		linked = true
	}
	if linked {
		a.fail(file+" is a link or is below a link", "give the path of the file itself")
		return "", fail.Usage
	}
	a.fail(file+" is outside the current folder", "give a file below "+a.pwd)
	return "", fail.Usage
}

// tomlPath reads a dot-separated key path; a part in double or single
// quotes can hold dots and slashes.
func tomlPath(s string) ([]string, error) {
	var out []string
	rest := s
	for {
		rest = strings.TrimLeft(rest, " \t")
		var part string
		switch {
		case strings.HasPrefix(rest, `"`):
			end := 1
			for end < len(rest) && rest[end] != '"' {
				if rest[end] == '\\' {
					end++
				}
				end++
			}
			if end >= len(rest) {
				return nil, fmt.Errorf("a quote does not end")
			}
			p, err := strconv.Unquote(rest[:end+1])
			if err != nil {
				return nil, fmt.Errorf("the part %s does not read", rest[:end+1])
			}
			part, rest = p, rest[end+1:]
		case strings.HasPrefix(rest, "'"):
			end := strings.Index(rest[1:], "'")
			if end < 0 {
				return nil, fmt.Errorf("a quote does not end")
			}
			part, rest = rest[1:end+1], rest[end+2:]
		default:
			n := 0
			for n < len(rest) && (rest[n] == '_' || rest[n] == '-' || rest[n] >= '0' && rest[n] <= '9' || rest[n] >= 'a' && rest[n] <= 'z' || rest[n] >= 'A' && rest[n] <= 'Z') {
				n++
			}
			if n == 0 {
				return nil, fmt.Errorf("an empty part, or a part with a character that needs quotes")
			}
			part, rest = rest[:n], rest[n:]
		}
		out = append(out, part)
		rest = strings.TrimLeft(rest, " \t")
		if rest == "" {
			return out, nil
		}
		if !strings.HasPrefix(rest, ".") {
			return nil, fmt.Errorf("%q after the part %s", rest, part)
		}
		rest = rest[1:]
	}
}

// tomlLookup gives the value at <path> of <doc>.
func tomlLookup(doc map[string]any, path []string) (any, bool) {
	var cur any = doc
	for _, p := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = m[p]; !ok {
			return nil, false
		}
	}
	return cur, true
}

// sameValue tells if the TOML value <old> is the JSON value <v>: equal as
// JSON.
func sameValue(old, v any) bool {
	canon := func(x any) (any, bool) {
		b, err := json.Marshal(x)
		if err != nil {
			return nil, false
		}
		var out any
		return out, json.Unmarshal(b, &out) == nil
	}
	a, okA := canon(old)
	b, okB := canon(v)
	return okA && okB && reflect.DeepEqual(a, b)
}

// yqKey gives the yq path of <path>.
func yqKey(path []string) string {
	b := ""
	for _, p := range path {
		q, _ := json.Marshal(p)
		b += "[" + string(q) + "]"
	}
	return "." + b
}

// writeAtomic writes <b> into <p>: a temp file in its folder, then a
// rename. The file keeps its mode; a new file gets 0644 and its folder.
func writeAtomic(p string, b []byte) error {
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(p); err == nil {
		mode = fi.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".bootstrap-toml-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(b)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp, mode)
	}
	if err == nil {
		err = os.Rename(tmp, p)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}
