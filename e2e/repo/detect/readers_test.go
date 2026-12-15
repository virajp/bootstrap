package detect

import (
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

// The workspace readers of the catalog: detect and check run them from the
// clone (D12 1, 2, 4; D17 j).

// detectJSONForced is detectJSON after `git add -f` of the files <paths>,
// for a file that the .gitignore of the sync ignores, as go.work.
func detectJSONForced(paths ...string) func(c *rc.Case) int {
	return func(c *rc.Case) int {
		if code := c.Synced(); code != 0 {
			return code
		}
		harness.Git(c.T, c.Consumer, append([]string{"add", "-f", "--"}, paths...)...)
		return detectJSON(c)
	}
}

func TestReaders(t *testing.T) {
	rc.Run(t, rc.Spec{Name: "readers: a pnpm workspace with an excluded member", Code: 1, Values: devValues,
		Change: writeFiles("package.json={}", "pnpm-workspace.yaml=packages:\n  - apps/*\n  - \"!apps/docs\"",
			"apps/web/package.json={}", "apps/docs/package.json={}"),
		Call: detectJSON, Message: `"ok":false,"code":1`, Check: func(c *rc.Case) {
			// pnpm reports the root, the workspace root. apps/web is a member
			// of it, so it is not a project of its own and links through the
			// reader; apps/docs is excluded, so node finds it as a project.
			c.CheckThat("readers, pnpm: the projects",
				projectsJQ(c, `{"test":{"folder":"."},"docs":{"folder":"apps/docs"}}`, "data", "projects"))
			c.CheckThat("readers, pnpm: the links",
				projectsJQ(c, `{"node":["test","docs"],"pnpm":["test"]}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "readers: a uv workspace", Values: devValues,
		Change: writeFiles("pyproject.toml=[tool.uv.workspace]\nmembers = [\"pkgs/*\"]",
			"pkgs/a/pyproject.toml=[project]\nname = \"a\"", "pkgs/b/pyproject.toml=[project]\nname = \"b\""),
		Call: detectJSON, Check: func(c *rc.Case) {
			c.CheckThat("readers, uv: the projects",
				projectsJQ(c, `{"a":{"folder":"pkgs/a"},"b":{"folder":"pkgs/b"}}`, "data", "projects"))
			c.CheckThat("readers, uv: the links", projectsJQ(c, `{"python":["a","b"]}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "readers: a cargo workspace", Code: 1, Values: devValues,
		Change: writeFiles("Cargo.toml=[workspace]\nmembers = [\"crates/*\"]", "crates/x/Cargo.toml=[package]\nname = \"x\""),
		Call:   detectJSON, Check: func(c *rc.Case) {
			c.CheckThat("readers, cargo: the projects", projectsJQ(c, `{"x":{"folder":"crates/x"}}`, "data", "projects"))
			c.CheckThat("readers, cargo: the links", projectsJQ(c, `{"rust":["x"]}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "readers: a pub workspace of a tool that is not offered", Values: devValues,
		Change: writeFiles("pubspec.yaml=name: ws\nworkspace:\n  - packages/a", "packages/a/pubspec.yaml=name: a\nresolution: workspace"),
		Call:   detectJSON, Check: func(c *rc.Case) {
			// Dart only: flutter is not offered, but its reader runs and
			// gives the member as a project (D17 j).
			c.CheckThat("readers, pub: the projects", projectsJQ(c, `{"a":{"folder":"packages/a"}}`, "data", "projects"))
			c.CheckThat("readers, pub: no link", projectsJQ(c, `{}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "readers: a committed go.work", Code: 1, Values: devValues,
		Change: writeFiles("go.work=go 1.22\n\nuse ./svc/a", "svc/a/go.mod=module example.com/a"),
		Call:   detectJSONForced("go.work"), Check: func(c *rc.Case) {
			c.CheckThat("readers, go.work: the projects", projectsJQ(c, `{"a":{"folder":"svc/a"}}`, "data", "projects"))
			c.CheckThat("readers, go.work: the links", projectsJQ(c, `{"go":["a"]}`, "data", "links"))
		}})
	rc.Run(t, rc.Spec{Name: "readers: detect with a manifest that does not parse", Code: 2, Values: devValues,
		Change: writeFiles("Cargo.toml=[workspace"), Call: detectNo,
		Message: "repo/tools/rust/tasks/workspace_rust.py failed with exit code 2"})
	rc.Run(t, rc.Spec{Name: "readers: check with a manifest that does not parse", Code: 2, Values: devValues + `
[projects.web]
folder = "apps/web"

[tools.pnpm]
projects = [ "web" ]`, Change: writeFiles("package.json={}", "pnpm-workspace.yaml=packages: [", "apps/web/package.json={}"),
		Call: engineCall("check"), Message: "repo/tools/pnpm/tasks/workspace_pnpm.py failed with exit code 2",
		Check: func(c *rc.Case) { checkLogLacks(c, "readers, check: no link warning", "gives no match") }})
}
