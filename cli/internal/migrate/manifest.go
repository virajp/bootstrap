package migrate

import (
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/fail"
)

// VersionTag starts the version row of a tool in the manifest of a side
// (repo-generated.tsv, macos-generated.tsv): "#version<TAB><tool><TAB><N>".
// The manifest reader of an older engine skips a line that starts with "#",
// so it ignores the row (D31).
const VersionTag = "#version"

// VersionRow gives the version row of the tool <tool> at <n>, with no line
// break.
func VersionRow(tool string, n int) string {
	return VersionTag + "\t" + tool + "\t" + strconv.Itoa(n)
}

// VersionRows gives the version rows of <versions>, sorted by tool.
func VersionRows(versions map[string]int) []string {
	names := make([]string, 0, len(versions))
	for t := range versions {
		names = append(names, t)
	}
	sort.Strings(names)
	out := make([]string, len(names))
	for i, t := range names {
		out[i] = VersionRow(t, versions[t])
	}
	return out
}

// ParseVersionRow reads the version row <line>. ok is false for a line that
// is not a version row.
func ParseVersionRow(line string) (tool string, n int, ok bool) {
	parts := strings.Split(line, "\t")
	if len(parts) != 3 || parts[0] != VersionTag || parts[1] == "" {
		return "", 0, false
	}
	n, err := strconv.Atoi(parts[2])
	if err != nil || n < 1 {
		return "", 0, false
	}
	return parts[1], n, true
}

// Records is what a manifest holds for the runtime: the recorded version of
// each tool, and the tools with a file row.
type Records struct {
	Versions map[string]int
	Files    map[string]bool
}

// ReadRecords reads the manifest <path>. A missing file has no record, and
// neither has a manifest that is not a regular file (a link, a FIFO): it is
// never read, and the sync refuses it. A line that starts with VersionTag
// and is not a version row is code 2.
func ReadRecords(path string) (Records, error) {
	r := Records{Versions: map[string]int{}, Files: map[string]bool{}}
	if fi, err := os.Lstat(path); os.IsNotExist(err) || err == nil && !fi.Mode().IsRegular() {
		return r, nil
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return r, nil
	}
	if err != nil {
		return r, fail.Wrap(fail.Other, err, "cannot read %s", path)
	}
	for _, line := range strings.Split(string(b), "\n") {
		switch {
		case strings.HasPrefix(line, VersionTag+"\t"):
			tool, n, ok := ParseVersionRow(line)
			if !ok {
				return r, fail.New(fail.Usage, "%s: %q is not a version row %s<TAB><tool><TAB><N>", path, line, VersionTag)
			}
			r.Versions[tool] = n
		case line == "" || strings.HasPrefix(line, "#"):
		default:
			if tool, _, ok := strings.Cut(line, "\t"); ok && tool != "" {
				r.Files[tool] = true
			}
		}
	}
	return r, nil
}

// New tells if the tool <tool> is new: the manifest has no version row and
// no file row of it (D44).
func (r Records) New(tool string) bool {
	_, has := r.Versions[tool]
	return !has && !r.Files[tool]
}

// Version gives the recorded version of <tool>: 1 with no row.
func (r Records) Version(tool string) int {
	if n, has := r.Versions[tool]; has {
		return n
	}
	return 1
}
