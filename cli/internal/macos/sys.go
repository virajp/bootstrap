package macos

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/manifest"
)

// exists is the bash test -e: the path exists after symlinks.
func exists(path string) bool { _, err := os.Stat(path); return err == nil }

// isDir is the bash test -d: a folder after symlinks.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// isFile is the bash test -f: a regular file after symlinks.
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// pwd is $PWD of bash: the PWD variable when it names the current folder,
// else the physical path of the current folder.
func pwd(getenv func(string) string) string {
	p := getenv("PWD")
	if strings.HasPrefix(p, "/") {
		a, errA := os.Stat(p)
		b, errB := os.Stat(".")
		if errA == nil && errB == nil && os.SameFile(a, b) {
			return p
		}
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return p
}

// lookPath is `command -v <name>` of bash: the first executable file of that
// name in the folders of PATH. An empty folder is the current folder.
func lookPath(name, path string) string {
	for _, dir := range strings.Split(path, ":") {
		if dir == "" {
			dir = "."
		}
		p := dir + "/" + name
		info, err := os.Stat(p)
		if err != nil || info.IsDir() || syscall.Access(p, 1) != nil {
			continue
		}
		return p
	}
	return ""
}

// command finds the executable of <name>: a name with a "/" is a path, with
// a leading "~/" under HOME and a relative path against HOME, the folder the
// command runs in, and is used when it is an executable file; each other
// name is searched in PATH (lookPath) and made absolute, because the
// command runs in HOME. It gives "" when none is found.
func (s *state) command(name string) string {
	if !strings.Contains(name, "/") {
		p := lookPath(name, s.getenv("PATH"))
		if p == "" {
			return ""
		}
		if abs, err := filepath.Abs(p); err == nil {
			return abs
		}
		return p
	}
	if strings.HasPrefix(name, "~/") {
		name = s.getenv("HOME") + name[1:]
	} else if !strings.HasPrefix(name, "/") {
		name = s.getenv("HOME") + "/" + name
	}
	info, err := os.Stat(name)
	if err != nil || info.IsDir() || syscall.Access(name, 1) != nil {
		return ""
	}
	return name
}

// checkMise is `_ss_check_mise`: mise must be the standalone install at
// path of [runner], never a copy of a package manager. The real path of the
// command on PATH, the base name of path, must end with path after ~. Each
// link is followed, so a link into another folder also fails. It gives 2,
// after a message with install_hint of [runner]. Without path, there is no
// check (D7); path and install_hint come together.
func (s *state) checkMise() fail.Code {
	if s.idx == nil {
		return fail.OK
	}
	path, ok := s.idx.RunnerPath()
	if !ok {
		return fail.OK
	}
	hint, _ := s.idx.RunnerInstallHint()
	name := path[strings.LastIndex(path, "/")+1:]
	real := ""
	if found := lookPath(name, s.getenv("PATH")); found != "" {
		real = s.abs(found)
		if r, ok := manifest.Real(real); ok {
			real = r
		}
	}
	if !strings.HasSuffix(real, strings.TrimPrefix(path, "~")) {
		shown := real
		if shown == "" {
			shown = "no " + name + " on PATH"
		}
		s.log("%s must be installed with `%s` at %s, not from a package manager (found: %s)", name, hint, path, shown)
		return fail.Usage
	}
	return fail.OK
}

// output runs <name> with <args> and gives its stdout without the trailing
// newlines, as a bash command substitution. Its stderr is dropped.
func output(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimRight(string(out), "\n"), err
}

// gitHead is `git -C <dir> rev-parse HEAD`, or "" when it fails.
func gitHead(dir string) string {
	out, err := output("", "git", "-C", dir, "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	return out
}

// bootstrap runs bootstrap of [runner] in HOME, the step after a sync. It
// gives 1, after a message, when it fails. The caller runs it only when a
// tool declares bootstrap (D7).
func (s *state) bootstrap() fail.Code {
	args, _ := s.idx.RunnerBootstrap()
	// The words of a message: the arguments before the first flag.
	words := args
	for i, a := range args {
		if strings.HasPrefix(a, "-") {
			words = args[:i]
			break
		}
	}
	what := strings.Join(words, " ")
	s.r.Step("Running " + strings.Join(args, " "))
	rc := 127
	if bin := s.command(args[0]); bin != "" {
		rc = 0
		cmd := exec.Command(bin, args[1:]...)
		cmd.Dir = s.getenv("HOME")
		cmd.Stdout = s.stdout
		cmd.Stderr = s.stderr
		if err := cmd.Run(); err != nil {
			rc = 1
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				rc = ee.ExitCode()
				if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
					rc = 128 + int(ws.Signal())
				}
			}
		}
	}
	if rc != 0 {
		s.log("%s failed with exit code %d", what, rc)
		return fail.Other
	}
	s.r.Success(what + " done")
	return fail.OK
}
