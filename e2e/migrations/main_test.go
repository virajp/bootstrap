// Package migrations tests the migration scripts (D32): the format steps of
// repo/migrations/ and macos/migrations/, the steps and the removal scripts
// of the tools (<side>/tools/<tool>/migrations/), and the guarded library
// repo/migrations/_migrate.py.
//
// Each script has a fixture set below testdata/, one folder for each case:
//
//	testdata/repo-<N>/<case>/                     repo/migrations/<N>.py
//	testdata/mac-<N>/<case>/                      macos/migrations/<N>.py
//	testdata/tools/<side>/<tool>/<N>/<case>/      <side>/tools/<tool>/migrations/<N>.py
//	testdata/tools/<side>/<tool>/remove/<case>/   <side>/tools/<tool>/migrations/remove.py
//	testdata/library/<case>/                      the test script script.py of the case
//
// <side> is repo or macos. A case folder holds:
//
//   - code: the expected exit code.
//   - items.jsonl: the expected item lines, byte for byte (empty for none),
//     with @ROOT@ for the path of the scratch tree.
//   - before/: the input tree (the repository root, or HOME). A missing
//     before/ is an empty tree.
//   - after/: the expected tree. A missing after/ is the tree of before/.
//   - selection.json: the file that BOOTSTRAP_SELECTION names (optional).
//   - keep: the value of BOOTSTRAP_KEEP (optional). Without it, the variable is
//     not set.
//   - manifest.tsv: the file that BOOTSTRAP_MANIFEST names (optional). Without
//     it, BOOTSTRAP_MANIFEST names .config/bootstrap/repo-generated.tsv of the
//     root on the repo side, and a missing file on the Mac side.
//   - branches: repo side, optional: the branches of the scratch repository,
//     one for each line; the first is the checked-out branch. Without it, the
//     one branch main.
//   - git: repo side, optional: lines that set up the scratch repository
//     after the branches, run in order. A blank line and a line that starts
//     with # are skipped; each other line has exactly these fields:
//     commit <branch> adds one empty commit on top of the local branch
//     <branch> (checked out or not; the work tree does not change);
//     ref <ref> <rev> points the full ref <ref> (refs/..., for example
//     refs/remotes/origin/main) at the commit of <rev> (a branch, or for
//     example main~1); config <key> <value> runs git config <key> <value>
//     in the repository (a value with no space), for example
//     branch.develop.remote origin and branch.develop.merge
//     refs/heads/develop. For main ahead of develop: branches main
//     develop, then commit main.
//   - side: library cases only, optional: repo (the default) or macos.
//   - error: optional: a text that the stderr of the first run holds.
//   - home: Mac side, optional: the folder of the tree that is HOME and the
//     working folder (default: the tree itself).
//   - values: optional: the values folder, relative to the tree (default:
//     .config/bootstrap of HOME on the Mac side, of the root on the repo
//     side). With home, it can be outside HOME.
//
// A fixture file named _gitignore or _gitattributes is .gitignore or
// .gitattributes in the scratch tree, so git never applies it inside this
// repository.
package migrations

import (
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

func TestMain(m *testing.M) { harness.Main(m, nil, "repo", "macos", "e2e/migrations/testdata") }
