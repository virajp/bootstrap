package migrations

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// checker is the static check of a migration script (D32 S2), run with the
// python3 of PATH. stdin is a JSON list of {"path", "kind"}: kind "script"
// for a step or a removal script, "library" for a _*.py file of a tool. Its
// stdout is a JSON list of {"path", "errors", "ids", "finish"}: the refused
// parts, the literal item ids that the file can print (the id argument of
// item(), delete() and delete_known() of _migrate), and whether it calls
// finish().
const checker = `import ast
import json
import os
import re
import sys

REFUSED_IMPORTS = {
  "socket", "urllib", "http", "ftplib", "smtplib", "ssl", "ctypes", "subprocess",
  "asyncio", "multiprocessing", "pty", "telnetlib", "xmlrpc", "imaplib", "poplib",
  "nntplib", "socketserver", "webbrowser", "tempfile", "importlib", "builtins",
  "sqlite3", "shelve", "dbm", "signal", "threading", "concurrent",
}
OS_WRITE = {
  "remove", "unlink", "rmdir", "removedirs", "rename", "renames", "replace", "mkdir",
  "makedirs", "chmod", "lchmod", "fchmod", "chown", "lchown", "fchown", "link", "symlink",
  "truncate", "ftruncate", "write", "writev", "pwrite", "pwritev", "open", "fdopen",
  "mkfifo", "mknod", "utime", "chflags", "lchflags", "setxattr", "removexattr", "system",
  "popen", "fork", "forkpty", "kill", "killpg", "startfile", "sendfile", "copy_file_range",
  "splice", "chdir", "fchdir", "chroot", "putenv", "unsetenv", "umask",
}
SHUTIL_READ = {"which", "disk_usage", "get_terminal_size"}
METHOD_WRITE = {
  "write_text", "write_bytes", "touch", "mkdir", "unlink", "rmdir", "rename", "symlink_to",
  "hardlink_to", "link_to", "chmod", "lchmod", "rmtree", "writelines",
}
ENV_WRITE = {"pop", "popitem", "update", "setdefault", "clear", "__setitem__", "__delitem__"}
BUILTIN_REFUSED = {"eval", "exec", "__import__", "compile", "breakpoint", "globals", "vars", "locals"}
MODE = re.compile(r"^[rwxabtU+]{1,4}$")


def forbidden(mod, attr):
  top = mod.split(".")[0]
  if top == "os" and mod in ("os", "posix"):
    return attr in OS_WRITE or attr.startswith(("exec", "spawn", "posix_spawn"))
  if top == "shutil":
    return attr not in SHUTIL_READ
  if top == "io":
    return attr in ("open", "FileIO", "open_code")
  if top == "codecs":
    return attr == "open"
  return False


class Check(ast.NodeVisitor):
  def __init__(self, kind, siblings):
    self.kind = kind
    self.siblings = siblings
    self.errors = []
    self.ids = []
    self.finish = False
    self.modules = {}
    self.names = {}

  def err(self, node, text):
    self.errors.append(f"line {getattr(node, 'lineno', 0)}: {text}")

  def allowed_module(self, name, node):
    top = name.split(".")[0]
    if top in REFUSED_IMPORTS:
      self.err(node, f"import of {name}")
      return False
    if top == "_migrate" or top == "__future__" or top in self.siblings:
      return True
    if top not in sys.stdlib_module_names:
      self.err(node, f"import of {name}, which is not of the standard library")
      return False
    return True

  def visit_Import(self, node):
    for a in node.names:
      if self.allowed_module(a.name, node):
        self.modules[a.asname or a.name.split(".")[0]] = a.name if a.asname else a.name.split(".")[0]
    self.generic_visit(node)

  def visit_ImportFrom(self, node):
    mod = node.module or ""
    if node.level:
      self.err(node, "a relative import")
    elif self.allowed_module(mod, node):
      for a in node.names:
        if a.name == "*":
          self.err(node, f"from {mod} import *")
          continue
        if forbidden(mod, a.name):
          self.err(node, f"from {mod} import {a.name}")
        local = a.asname or a.name
        self.names[local] = (mod, a.name)
        if mod in ("os",) and a.name == "environ":
          self.modules[local] = "os.environ"
        elif (mod + "." + a.name) in ("os.path",):
          self.modules[local] = "os.path"
    self.generic_visit(node)

  def module_of(self, node):
    """The module that the expression <node> names: a name or an attribute chain of an imported module."""
    if isinstance(node, ast.Name):
      return self.modules.get(node.id)
    if isinstance(node, ast.Attribute):
      base = self.module_of(node.value)
      if base:
        return base + "." + node.attr
    return None

  def visit_Attribute(self, node):
    mod = self.module_of(node.value)
    if mod:
      if forbidden(mod, node.attr):
        self.err(node, f"{mod}.{node.attr}")
      if mod == "_migrate" and node.attr.startswith("_"):
        self.err(node, f"_migrate.{node.attr}: a private name of the library")
      if node.attr == "__dict__":
        self.err(node, f"{mod}.__dict__")
    self.generic_visit(node)

  def visit_Name(self, node):
    if node.id in BUILTIN_REFUSED or node.id == "__builtins__":
      if node.id not in self.names:
        self.err(node, f"{node.id}")
    self.generic_visit(node)

  def is_environ(self, node):
    return self.module_of(node) == "os.environ"

  def visit_Assign(self, node):
    for target in node.targets:
      self.env_target(target)
    self.generic_visit(node)

  def visit_AugAssign(self, node):
    self.env_target(node.target)
    self.generic_visit(node)

  def visit_Delete(self, node):
    for target in node.targets:
      self.env_target(target)
    self.generic_visit(node)

  def env_target(self, target):
    if isinstance(target, ast.Subscript) and self.is_environ(target.value):
      self.err(target, "a change of os.environ")

  def lib_call(self, func, name):
    """Tells if <func> is the function <name> of _migrate."""
    if isinstance(func, ast.Attribute) and func.attr == name:
      return self.module_of(func.value) == "_migrate"
    if isinstance(func, ast.Name):
      return self.names.get(func.id) == ("_migrate", name)
    return False

  def literal_id(self, node, call, pos, kw):
    arg = None
    if len(call.args) > pos:
      arg = call.args[pos]
    for k in call.keywords:
      if k.arg == kw:
        arg = k.value
    if isinstance(arg, ast.Constant) and isinstance(arg.value, str) and arg.value:
      self.ids.append(arg.value)
    else:
      self.err(node, "an item id that is not a literal string")

  def visit_Call(self, node):
    f = node.func
    if self.lib_call(f, "item"):
      self.literal_id(node, node, 0, "id")
    if self.lib_call(f, "delete"):
      self.literal_id(node, node, 1, "item_id")
    if self.lib_call(f, "delete_known"):
      self.literal_id(node, node, 2, "item_id")
    if self.lib_call(f, "finish"):
      self.finish = True
    if isinstance(f, ast.Name):
      if f.id in self.names and forbidden(*self.names[f.id]):
        self.err(node, f"{f.id}()")
      if f.id == "open" and f.id not in self.names:
        self.open_mode(node, 1, strict=True)
      if f.id in ("getattr", "setattr", "delattr") and node.args and self.module_of(node.args[0]):
        self.err(node, f"{f.id}() on the module {self.module_of(node.args[0])}")
    if isinstance(f, ast.Attribute):
      if self.is_environ(f.value) and f.attr in ENV_WRITE:
        self.err(node, f"os.environ.{f.attr}()")
      if f.attr in METHOD_WRITE and self.module_of(f.value) != "_migrate":
        self.err(node, f".{f.attr}()")
      if f.attr == "replace" and len(node.args) == 1 and not node.keywords and self.module_of(f.value) != "_migrate":
        self.err(node, ".replace() with one argument (Path.replace)")
      if f.attr == "open" and not self.module_of(f):
        self.open_mode(node, None, strict=False)
    self.generic_visit(node)

  def open_mode(self, node, pos, strict):
    mode = None
    for k in node.keywords:
      if k.arg == "mode":
        mode = k.value
    if mode is None and pos is not None and len(node.args) > pos:
      mode = node.args[pos]
    if mode is not None:
      if not (isinstance(mode, ast.Constant) and isinstance(mode.value, str)):
        self.err(node, "open() with a mode that is not a literal")
      elif mode.value not in ("r", "rb"):
        self.err(node, f"open() with the mode {mode.value!r}")
      return
    if not strict:
      for a in node.args[:2]:
        if isinstance(a, ast.Constant) and isinstance(a.value, str) and MODE.match(a.value) and set(a.value) & set("wxa+"):
          self.err(node, f"open() with the mode {a.value!r}")


def main():
  out = []
  for entry in json.load(sys.stdin):
    p, kind = entry["path"], entry["kind"]
    folder = os.path.dirname(p)
    siblings = {n[:-3] for n in os.listdir(folder) if n.startswith("_") and n.endswith(".py")}
    siblings.discard("_migrate")
    with open(p, encoding="utf-8") as f:
      src = f.read()
    c = Check(kind, siblings)
    try:
      c.visit(ast.parse(src, filename=p))
    except SyntaxError as e:
      c.errors.append(f"line {e.lineno}: {e.msg}")
    out.append({"path": p, "errors": c.errors, "ids": sorted(set(c.ids)), "finish": c.finish})
  json.dump(out, sys.stdout)


main()
`

// result is the answer of the checker for one file.
type result struct {
	Path   string   `json:"path"`
	Errors []string `json:"errors"`
	IDs    []string `json:"ids"`
	Finish bool     `json:"finish"`
}

// file is one file for the checker.
type file struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// runChecker runs the checker on <files>.
func runChecker(t *testing.T, files []file) map[string]result {
	t.Helper()
	dir := harness.Dir(t)
	prog := filepath.Join(dir, "check.py")
	harness.WriteFile(t, prog, checker)
	in, err := json.Marshal(files)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", "-B", "-I", prog)
	cmd.Dir = dir
	cmd.Env = harness.Env()
	cmd.Stdin = strings.NewReader(string(in))
	out, err := cmd.Output()
	if err != nil {
		msg := ""
		if ee, ok := err.(*exec.ExitError); ok {
			msg = string(ee.Stderr)
		}
		t.Fatalf("the checker: %v\n%s", err, msg)
	}
	var res []result
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("the checker: %v\n%s", err, out)
	}
	m := map[string]result{}
	for _, r := range res {
		m[r.Path] = r
	}
	return m
}

// script is one migration script of the work tree, with its fixture set.
type script struct {
	path string // the absolute path
	rel  string // the path relative to the root
	set  string // the fixture set
	lib  bool   // a _*.py library file of a tool
}

// scripts lists the format steps of repo/migrations/ and macos/migrations/,
// and the steps, the removal scripts and the library files of each tool.
// repo/migrations/_migrate.py is not in the list.
func scripts(t *testing.T) []script {
	t.Helper()
	harness.TrackInputs(t)
	var out []script
	for _, side := range []string{"repo", "macos"} {
		set := map[string]string{"repo": "repo-", "macos": "mac-"}[side]
		names, _ := filepath.Glob(filepath.Join(harness.Root, side, "migrations", "*.py"))
		for _, p := range names {
			base := strings.TrimSuffix(filepath.Base(p), ".py")
			rel, _ := filepath.Rel(harness.Root, p)
			if strings.HasPrefix(base, "_") {
				if rel != filepath.Join("repo", "migrations", "_migrate.py") {
					out = append(out, script{path: p, rel: filepath.ToSlash(rel), lib: true})
				}
				continue
			}
			out = append(out, script{path: p, rel: filepath.ToSlash(rel), set: set + base})
		}
		tools, _ := filepath.Glob(filepath.Join(harness.Root, side, "tools", "*", "migrations", "*.py"))
		for _, p := range tools {
			base := strings.TrimSuffix(filepath.Base(p), ".py")
			tool := filepath.Base(filepath.Dir(filepath.Dir(p)))
			rel, _ := filepath.Rel(harness.Root, p)
			s := script{path: p, rel: filepath.ToSlash(rel), set: "tools/" + side + "/" + tool + "/" + base}
			if strings.HasPrefix(base, "_") {
				s.set, s.lib = "", true
			}
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].rel < out[j].rel })
	return out
}

// TestStatic: S2, the static check of each script and each library file of
// a tool: no write, move, delete or mode change outside _migrate.py, no
// network module, no subprocess, no eval; each script starts with the
// shebang and the header, has mode 755, and calls finish().
func TestStatic(t *testing.T) {
	list := scripts(t)
	if len(list) == 0 {
		harness.Pass(t, "S2 no script yet")
		return
	}
	var files []file
	for _, s := range list {
		kind := "script"
		if s.lib {
			kind = "library"
		}
		files = append(files, file{Path: s.path, Kind: kind})
	}
	res := runChecker(t, files)
	for _, s := range list {
		r := res[s.path]
		harness.Check(t, "S2 "+s.rel+": no refused part", len(r.Errors) == 0, strings.Join(r.Errors, "\n"))
		if s.lib {
			continue
		}
		b, err := os.ReadFile(s.path)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.SplitN(string(b), "\n", 3)
		header := "# Synced from bootstrap: " + s.rel + ". Do not edit this file."
		ok := len(lines) == 3 && lines[0] == "#!/usr/bin/env -S uv run --script" && lines[1] == header
		harness.Check(t, "S2 "+s.rel+": shebang and header", ok, "line 1 must be the shebang of a uv script, and line 2: "+header)
		info, err := os.Stat(s.path)
		if err != nil {
			t.Fatal(err)
		}
		harness.Check(t, "S2 "+s.rel+": mode 755", info.Mode().Perm() == 0o755, fmt.Sprintf("mode %o", info.Mode().Perm()))
		harness.Check(t, "S2 "+s.rel+": calls finish()", r.Finish, "the script must call _migrate.finish() last")
	}
}

// caseIDs reads the item ids of each items.jsonl of the set <set>, by case.
func caseIDs(t *testing.T, set string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	dirs, _ := os.ReadDir(filepath.Join(testdata(), filepath.FromSlash(set)))
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(testdata(), filepath.FromSlash(set), d.Name(), "items.jsonl"))
		if err != nil {
			continue
		}
		ids := []string{}
		for _, l := range strings.Split(string(b), "\n") {
			if strings.TrimSpace(l) == "" {
				continue
			}
			var it struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal([]byte(l), &it); err != nil {
				t.Errorf("%s/%s/items.jsonl: %v", set, d.Name(), err)
				continue
			}
			ids = append(ids, it.ID)
		}
		out[d.Name()] = ids
	}
	return out
}

// TestCoverage: S3, each script has a case old-*, a case new-* (exit 0, no
// item, no change) and, for each item id that its source can print, a case
// whose items.jsonl has that id. An id of a library file of a tool needs a
// case of a script of that tool. Each fixture set names a script that exists.
func TestCoverage(t *testing.T) {
	list := scripts(t)
	var files []file
	for _, s := range list {
		files = append(files, file{Path: s.path, Kind: "script"})
	}
	res := map[string]result{}
	if len(files) > 0 {
		res = runChecker(t, files)
	}
	sets := map[string]bool{}
	toolIDs := map[string]map[string]bool{} // the ids of the cases of each tool folder
	for _, s := range list {
		if s.lib {
			continue
		}
		sets[s.set] = true
		cases := caseIDs(t, s.set)
		var hasOld, hasNew bool
		seen := map[string]bool{}
		for name, ids := range cases {
			hasOld = hasOld || strings.HasPrefix(name, "old-")
			hasNew = hasNew || strings.HasPrefix(name, "new-")
			for _, id := range ids {
				seen[id] = true
			}
		}
		harness.Check(t, "S3 "+s.rel+": an old-* case", hasOld, "add testdata/"+s.set+"/old-<name>/")
		harness.Check(t, "S3 "+s.rel+": a new-* case", hasNew, "add testdata/"+s.set+"/new-<name>/")
		var missing []string
		for _, id := range res[s.path].IDs {
			if !seen[id] {
				missing = append(missing, id)
			}
		}
		harness.Check(t, "S3 "+s.rel+": a case for each item id", len(missing) == 0, "no case prints: "+strings.Join(missing, ", "))
		dir := filepath.Dir(s.path)
		if toolIDs[dir] == nil {
			toolIDs[dir] = map[string]bool{}
		}
		for id := range seen {
			toolIDs[dir][id] = true
		}
	}
	for _, s := range list {
		if !s.lib {
			continue
		}
		var missing []string
		for _, id := range res[s.path].IDs {
			if !toolIDs[filepath.Dir(s.path)][id] {
				missing = append(missing, id)
			}
		}
		harness.Check(t, "S3 "+s.rel+": a case for each item id", len(missing) == 0, "no case of the folder prints: "+strings.Join(missing, ", "))
	}
	for _, f := range fixtures(t) {
		if f.set == "library" {
			continue
		}
		if !sets[f.set] {
			harness.Fail(t, "S3 the set "+f.set+" names a script", "no script "+f.script)
			sets[f.set] = true
		}
	}
	for _, f := range fixtures(t) {
		if !strings.HasPrefix(f.name, "new-") || f.set == "library" {
			continue
		}
		code, items := expected(t, f)
		same := len(diffTrees(readTree(t, filepath.Join(f.dir, "before"), true, ""), expectedTree(t, f), false)) == 0
		harness.Check(t, "S3 "+f.set+"/"+f.name+": no change", code == 0 && items == "" && same, "a new-* case exits 0, prints no item and changes nothing")
	}
}

// TestChecker: the static check refuses each refused part, and passes a
// script that uses only the library.
func TestChecker(t *testing.T) {
	harness.TrackInputs(t)
	dir := harness.Dir(t)
	head := "import os\nimport sys\nimport _migrate\n"
	bad := map[string]string{
		"open-w":          `open("x", "w")`,
		"open-mode-var":   `m = "w"` + "\n" + `open("x", m)`,
		"open-kw":         `open("x", mode="a")`,
		"path-open":       `import pathlib` + "\n" + `pathlib.Path("x").open("w")`,
		"os-remove":       `os.remove("x")`,
		"os-alias":        `import os as o` + "\n" + `o.unlink("x")`,
		"from-os":         `from os import rename`,
		"os-system":       `os.system("true")`,
		"os-exec":         `os.execv("/bin/true", ["true"])`,
		"os-spawn":        `os.spawnl(os.P_WAIT, "/bin/true", "true")`,
		"os-chmod":        `os.chmod("x", 0o777)`,
		"os-chdir":        `os.chdir("/")`,
		"shutil":          `import shutil` + "\n" + `shutil.rmtree("x")`,
		"write-text":      `import pathlib` + "\n" + `pathlib.Path("x").write_text("y")`,
		"path-unlink":     `import pathlib` + "\n" + `pathlib.Path("x").unlink()`,
		"path-replace":    `import pathlib` + "\n" + `pathlib.Path("x").replace("y")`,
		"subprocess":      `import subprocess`,
		"socket":          `import socket`,
		"urllib":          `import urllib.request`,
		"http":            `from http import client`,
		"ftplib":          `import ftplib`,
		"smtplib":         `import smtplib`,
		"ssl":             `import ssl`,
		"ctypes":          `import ctypes`,
		"eval":            `eval("1")`,
		"exec":            `exec("1")`,
		"dunder-import":   `__import__("os")`,
		"getattr":         `getattr(os, "remove")("x")`,
		"environ":         `os.environ["BOOTSTRAP_SIDE"] = "macos"`,
		"environ-update":  `os.environ.update({})`,
		"private":         `_migrate._write("x", b"")`,
		"third-party":     `import tomlkit`,
		"star":            `from os import *`,
		"id-not-literal":  `x = "a"` + "\n" + `_migrate.item(x, "f", "q")`,
		"id-fstring":      `_migrate.item(f"a{1}", "f", "q")`,
		"delete-id":       `x = "a"` + "\n" + `_migrate.delete("f", x, "q")`,
		"delete-known-id": `x = "a"` + "\n" + `_migrate.delete_known("f", ["00"], x, "q")`,
	}
	var files []file
	for name, body := range bad {
		p := filepath.Join(dir, name+".py")
		harness.WriteFile(t, p, head+body+"\n")
		files = append(files, file{Path: p, Kind: "script"})
	}
	good := filepath.Join(dir, "good.py")
	harness.WriteFile(t, good, head+`import json
import tomllib
with open("x", "rb") as f:
  pass
with open("x", encoding="utf-8") as f:
  pass
v = os.environ.get("HOME", "")
s = "a.b".replace(".", "/")
_migrate.write_text("a", "b")
_migrate.item("M01-a", "f", "q")
_migrate.delete("f", item_id="M02-b", question="q")
_migrate.delete_known("f", ["00"], "M03-c", "q")
_migrate.finish()
`)
	files = append(files, file{Path: good, Kind: "script"})
	res := runChecker(t, files)
	for name := range bad {
		r := res[filepath.Join(dir, name+".py")]
		harness.Check(t, "S2 refuses "+name, len(r.Errors) > 0, "no error")
	}
	r := res[good]
	harness.Check(t, "S2 passes a good script", len(r.Errors) == 0, strings.Join(r.Errors, "\n"))
	harness.Check(t, "S3 reads the literal ids", strings.Join(r.IDs, ",") == "M01-a,M02-b,M03-c" && r.Finish, fmt.Sprintf("%v, finish %v", r.IDs, r.Finish))
}
