package migrate

import (
	"fmt"
	"sort"
	"strings"

	"github.com/virajp/bootstrap/cli/internal/source"
)

// The stop of a sync while a step is pending (D29): a sync, its dry run and
// check stop with code 2 and write nothing. The caller gives the hint: the
// migrate command of its side, then its sync.

// Hint gives the hint of the stop of a sync of the side <side>.
func Hint(side string) string {
	if side == Macos {
		return "run bootstrap mac migrate, then bootstrap mac sync"
	}
	return "run bootstrap migrate, then bootstrap sync"
}

// FormatStop gives the message of the values file <shown> at the format
// <format> (FormatOf: 1 for no key format) when it is below <newest>, else
// "".
func FormatStop(shown string, format, newest int) string {
	if format <= 0 || format >= newest {
		return ""
	}
	if format == 1 {
		return fmt.Sprintf("%s has no key format: it is older than format %d", shown, newest)
	}
	return fmt.Sprintf("%s has format = %d, and this bootstrap needs format = %d", shown, format, newest)
}

// Pending gives each tool of <versions> (the version of each selected tool
// in the catalog; below 1 is 1) whose step did not run: a tool that is not
// new (D44) and whose recorded version is below its version, as
// "<tool> <recorded> to <version>", sorted by tool.
func Pending(versions map[string]int, recs Records) []string {
	var out []string
	for t, v := range versions {
		v = max(v, 1)
		if recs.New(t) || recs.Version(t) >= v {
			continue
		}
		out = append(out, fmt.Sprintf("%s %d to %d", t, recs.Version(t), v))
	}
	sort.Strings(out)
	return out
}

// ToolsStop gives the message of the tool steps <pending> (Pending), or "".
func ToolsStop(pending []string) string {
	switch len(pending) {
	case 0:
		return ""
	case 1:
		return "the tool step " + pending[0] + " did not run"
	}
	return "the tool steps " + strings.Join(pending, ", ") + " did not run"
}

// Versions gives the version of each tool of <tools> in the catalog <idx>
// (1 for a tool with no version key, or that the catalog does not have).
func Versions(idx *source.Index, tools []string) map[string]int {
	out := make(map[string]int, len(tools))
	for _, t := range tools {
		out[t] = 1
		if idx != nil {
			if m := idx.Manifests[t]; m != nil {
				out[t] = max(int(m.Version), 1)
			}
		}
	}
	return out
}
