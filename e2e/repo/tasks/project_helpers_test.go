package tasks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// projectsCall calls helpers.project_folders(<tool>, <names>, <reader>,
// <more>...) in <root>, and prints the JSON of the folders, then each warning
// on its own line after "WARNING: ". names, reader and each item of more are
// Python expressions. project_folders prints nothing itself, so the output
// has only these lines.
func projectsCall(t *testing.T, root, tool, names, reader string, more ...string) (int, string) {
	t.Helper()
	args := strings.Join(append([]string{fmt.Sprintf("%q", tool), names, reader}, more...), ", ")
	return helpersCall(t, root, fmt.Sprintf(`import json
folders, warnings = helpers.project_folders(%s)
print(json.dumps(folders))
for warning in warnings:
  print("WARNING:", warning)
`, args))
}

// withReader copies the working tree's reader of <tool> into the _scripts/
// folder of <root>.
func withReader(t *testing.T, root, tool string) {
	t.Helper()
	name := "workspace_" + tool + ".py"
	copyFile(t, filepath.Join(harness.Root, "repo", "tools", tool, "tasks", name),
		filepath.Join(root, ".config", "mise", "tasks", "_scripts", name))
}

// executable writes <path> with mode 755.
func executable(t *testing.T, path string) {
	t.Helper()
	harness.WriteFile(t, path, "#!/bin/sh\n")
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestProjectHelpers: the project helpers of the language tasks in
// helpers.py: project_folders, project_of, run_tool, build_root and
// in_flutter_project, and a reader that runs from the layout of the clone.
func TestProjectHelpers(t *testing.T) {
	sub := func(name string, f func(t *testing.T)) {
		t.Run(name, func(t *testing.T) { t.Parallel(); f(t) })
	}
	const noProjects = "[tools.python]\nversion = \"3\"\n"
	const values = ".config/bootstrap/tools.toml"
	const repoValues = ".config/bootstrap/repo.toml"
	const pyproject = "[project]\nname = \"p\"\n"
	const uvWorkspace = "[project]\nname = \"ws\"\n\n[tool.uv.workspace]\nmembers = [\"packages/*\"]\n"

	// project_folders: the fallback
	sub("fallback, the root", func(t *testing.T) {
		root := wsRoot(t, values, noProjects, repoValues, "", "pyproject.toml", pyproject)
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
		wsCheck(t, "project_folders: the fallback gives the root with the manifest", got, log, 0, `["."]`)
	})
	sub("fallback, a nested manifest", func(t *testing.T) {
		root := wsRoot(t, values, noProjects, repoValues, "",
			"README.md", "x\n",
			"apps/api/pyproject.toml", pyproject,
			"a/b/c/d/pyproject.toml", pyproject,
			"a/b/c/d/e/pyproject.toml", pyproject,
			"node_modules/x/pyproject.toml", pyproject,
		)
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
		wsCheck(t, "project_folders: the fallback without the manifest in the root gives each nested folder with it, "+
			"down to 4 levels, without node_modules", got, log, 0, `["a/b/c/d", "apps/api"]`)
	})
	sub("fallback, no manifest", func(t *testing.T) {
		root := wsRoot(t, values, noProjects, repoValues, "", "README.md", "x\n")
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
		wsCheck(t, "project_folders: the fallback without a manifest gives no folder", got, log, 0, `[]`)
	})
	sub("fallback, ignored and fixtures", func(t *testing.T) {
		root := wsRoot(t, values, noProjects, repoValues, "",
			".gitignore", "build/\n",
			"build/pyproject.toml", pyproject,
			"testdata/pyproject.toml", pyproject,
			"pkg/fixtures/one/pyproject.toml", pyproject,
			"web/__fixtures__/pyproject.toml", pyproject,
			"lib/pyproject.toml", pyproject,
		)
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
		wsCheck(t, "project_folders: the fallback skips an ignored folder and a part testdata, fixtures or "+
			"__fixtures__", got, log, 0, `["lib"]`)
	})
	sub("declared, in fixtures", func(t *testing.T) {
		root := wsRoot(t, values, "[tools.python]\nprojects = [\"fx\"]\n",
			repoValues, "[projects.fx]\nfolder = \"testdata/app\"\n",
			"testdata/app/pyproject.toml", pyproject,
		)
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
		wsCheck(t, "project_folders: a declared project in testdata is kept", got, log, 0, `["testdata/app"]`)
	})
	sub("fallback, a name with *", func(t *testing.T) {
		root := wsRoot(t, values, noProjects, repoValues, "",
			"App.xcodeproj/project.pbxproj", "x\n",
			"App.xcodeproj/sub/Package.swift", "x\n",
			"App.xcworkspace/inner/Package.swift", "x\n",
			"pkg/Package.swift", "x\n",
			"other/README.md", "x\n",
		)
		got, log := projectsCall(t, root, "swift", `("Package.swift", "*.xcodeproj")`, "None")
		wsCheck(t, "project_folders: *.xcodeproj matches a folder name; no candidate inside a bundle", got, log, 0,
			`[".", "pkg"]`)
	})
	sub("fallback, the git list only", func(t *testing.T) {
		root := wsRoot(t, values, noProjects, repoValues, "", ".gitignore", "pyproject.toml\n", "README.md", "x\n")
		harness.WriteFile(t, filepath.Join(root, "pyproject.toml"), pyproject)
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
		wsCheck(t, "project_folders: a manifest that git ignores is not a manifest", got, log, 0, `[]`)
	})

	// project_folders: the declared projects
	const twoProjects = "[projects.web]\nfolder = \"apps/web\"\n\n[projects.api]\nfolder = \"apps/api\"\n"
	sub("declared projects", func(t *testing.T) {
		root := wsRoot(t, values, "[tools.python]\nprojects = [\"web\", \"api\"]\n",
			repoValues, twoProjects,
			"pyproject.toml", pyproject,
			"apps/web/pyproject.toml", pyproject,
			"apps/api/pyproject.toml", pyproject,
			"apps/other/pyproject.toml", pyproject,
		)
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
		wsCheck(t, "project_folders: a projects list gives only its folders; the root is not added", got, log, 0,
			`["apps/api", "apps/web"]`)
	})
	sub("declared, no manifest", func(t *testing.T) {
		root := wsRoot(t, values, "[tools.python]\nprojects = [\"web\", \"api\"]\n",
			repoValues, twoProjects,
			"apps/web/pyproject.toml", pyproject,
			"apps/api/README.md", "x\n",
		)
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
		want := harness.Lines(`["apps/web"]`, "WARNING: the project folder apps/api of [tools.python] has no "+
			"pyproject.toml, so the task skips it.")
		harness.Check(t, "project_folders: a declared folder with no manifest returns one warning, prints nothing, "+
			"and is skipped",
			got == 0 && log == want, fmt.Sprintf("exit %d\n%s", got, log))
	})
	sub("declared, a bad projects value", func(t *testing.T) {
		root := wsRoot(t, values, "[tools.python]\nprojects = \"web\"\n", repoValues, twoProjects)
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
		wsCheck(t, "project_folders: a bad projects value stops the task as tool_projects does", got, log, 2, "")
	})

	for _, bad := range []string{"/etc", "../x", "a/../../x"} {
		sub("declared, the folder "+bad, func(t *testing.T) {
			root := wsRoot(t, values, "[tools.python]\nprojects = [\"bad\"]\n",
				repoValues, "[projects.bad]\nfolder = \""+bad+"\"\n")
			got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, "None")
			harness.Check(t, "project_folders: a declared folder "+bad+" stops the task with exit 2 and one error line",
				got == 2 && strings.Count(log, "\n") == 1 && strings.HasPrefix(log, "[ERROR] the folder "+bad+" "),
				fmt.Sprintf("exit %d\n%s", got, log))
		})
	}
	sub("_parents, an absolute folder", func(t *testing.T) {
		root := wsRoot(t)
		got, log := helpersCall(t, root, "print(helpers._parents('/a/b'))\n")
		wsCheck(t, "_parents: an absolute folder ends at / and does not loop", got, log, 0, "['/a', '/']")
	})

	// project_folders: the reader
	sub("reader, a workspace", func(t *testing.T) {
		root := wsRoot(t, values, noProjects, repoValues, "",
			"pyproject.toml", uvWorkspace,
			"packages/a/pyproject.toml", pyproject,
			"packages/b/pyproject.toml", pyproject,
			"tools/x/pyproject.toml", pyproject,
		)
		withReader(t, root, "python")
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, `"workspace_python"`)
		wsCheck(t, "project_folders: a workspace with two members collapses to its root", got, log, 0, `[".", "tools/x"]`)
	})
	sub("reader, a declared member", func(t *testing.T) {
		root := wsRoot(t, values, "[tools.python]\nprojects = [\"a\"]\n",
			repoValues, "[projects.a]\nfolder = \"packages/a\"\n",
			"pyproject.toml", uvWorkspace,
			"packages/a/pyproject.toml", pyproject,
		)
		withReader(t, root, "python")
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, `"workspace_python"`)
		wsCheck(t, "project_folders: a declared member collapses to a workspace root that is not declared", got, log, 0,
			`["."]`)
	})
	sub("reader, a ValueError", func(t *testing.T) {
		root := wsRoot(t, values, noProjects, repoValues, "", "pyproject.toml", "[project\n")
		withReader(t, root, "python")
		got, log := projectsCall(t, root, "python", `("pyproject.toml",)`, `"workspace_python"`)
		lines := strings.Split(strings.TrimSuffix(log, "\n"), "\n")
		harness.Check(t, "project_folders: a reader ValueError exits 2 with one error line",
			got == 2 && len(lines) == 1 && strings.HasPrefix(lines[0], "[ERROR] pyproject.toml"),
			fmt.Sprintf("exit %d\n%s", got, log))
	})

	// project_folders: Gradle
	const gradleNames = `("settings.gradle.kts", "settings.gradle")`
	const kotlinNone = "[tools.kotlin]\nversion = \"2\"\n"
	sub("gradle, fallback", func(t *testing.T) {
		root := wsRoot(t, values, kotlinNone, repoValues, "",
			"settings.gradle.kts", "x\n",
			"build-logic/settings.gradle.kts", "x\n",
			"tools/settings.gradle", "x\n",
			"other/settings.gradle", "x\n",
		)
		executable(t, filepath.Join(root, "gradlew"))
		executable(t, filepath.Join(root, "tools", "gradlew"))
		harness.WriteFile(t, filepath.Join(root, "other", "gradlew"), "x\n")
		got, log := projectsCall(t, root, "kotlin", gradleNames, "None")
		// "other" is below the root run folder, so it is an included build too.
		wsCheck(t, "project_folders: Gradle run folders need an executable gradlew; an included build is dropped",
			got, log, 0, `[".", "tools"]`)
	})
	sub("gradle, no gradlew", func(t *testing.T) {
		root := wsRoot(t, values, kotlinNone, repoValues, "", "app/settings.gradle", "x\n", "lib/settings.gradle", "x\n")
		executable(t, filepath.Join(root, "lib", "gradlew"))
		got, log := projectsCall(t, root, "kotlin", gradleNames, "None")
		want := harness.Lines(`["lib"]`, "WARNING: app/gradlew is missing or not executable, so the task skips app.")
		harness.Check(t, "project_folders: a Gradle folder with no gradlew outside each run folder returns one "+
			"warning and prints nothing",
			got == 0 && log == want, fmt.Sprintf("exit %d\n%s", got, log))
	})
	sub("gradle, a gate", func(t *testing.T) {
		root := wsRoot(t, values, kotlinNone, repoValues, "",
			"settings.gradle.kts", "x\n",
			"build-logic/settings.gradle.kts", "x\n",
			"app/settings.gradle", "x\n",
			"app/src/A.kt", "x\n",
		)
		executable(t, filepath.Join(root, "gradlew"))
		got, log := helpersCall(t, root, `import json
folders, warnings = helpers.project_folders("kotlin", ("settings.gradle.kts", "settings.gradle"), gradlew=False)
print(json.dumps([folders, warnings]))
print(json.dumps([helpers.project_of(f, folders) for f in ("app/src/A.kt", "build-logic/x.kts", "B.kt")]))
`)
		want := harness.Lines(`[[".", "app", "build-logic"], []]`, `["app", "build-logic", "."]`)
		harness.Check(t, "project_folders: with gradlew=False each folder with a settings file is a run folder, with "+
			"no gradlew check and no warning; project_of maps a file to the nearest of them",
			got == 0 && log == want, fmt.Sprintf("exit %d\n%s", got, log))
	})
	sub("gradle, skip_flutter", func(t *testing.T) {
		root := wsRoot(t, values, kotlinNone, repoValues, "",
			"mobile/pubspec.yaml", "name: m\ndependencies:\n  flutter:\n    sdk: flutter\n",
			"mobile/android/settings.gradle", "x\n",
			"jvm/settings.gradle.kts", "x\n",
		)
		executable(t, filepath.Join(root, "jvm", "gradlew"))
		got, log := projectsCall(t, root, "kotlin", gradleNames, "None", "skip_flutter=True")
		wsCheck(t, "project_folders: skip_flutter drops a build root inside a Flutter project before the gradlew "+
			"check, with no warning", got, log, 0, `["jvm"]`)
		got, log = projectsCall(t, root, "kotlin", gradleNames, "None")
		want := harness.Lines(`["jvm"]`,
			"WARNING: mobile/android/gradlew is missing or not executable, so the task skips mobile/android.")
		harness.Check(t, "project_folders: without skip_flutter the Flutter android/ folder with no gradlew returns "+
			"a warning", got == 0 && log == want, fmt.Sprintf("exit %d\n%s", got, log))
	})
	sub("gradle, declared", func(t *testing.T) {
		root := wsRoot(t, values, "[tools.kotlin]\nprojects = [\"feature\", \"mobile\"]\n",
			repoValues, "[projects.feature]\nfolder = \"jvm/feature\"\n\n[projects.mobile]\nfolder = \"mobile\"\n",
			"jvm/settings.gradle.kts", "x\n",
			"jvm/feature/build.gradle.kts", "x\n",
			"mobile/pubspec.yaml", "name: m\ndependencies:\n  flutter:\n    sdk: flutter\n",
			"mobile/android/settings.gradle", "x\n",
		)
		executable(t, filepath.Join(root, "jvm", "gradlew"))
		executable(t, filepath.Join(root, "mobile", "android", "gradlew"))
		got, log := projectsCall(t, root, "kotlin", gradleNames, "None")
		wsCheck(t, "project_folders: a declared Gradle folder gives its build root, and a declared Flutter project "+
			"its android/ folder", got, log, 0, `["jvm", "mobile/android"]`)
	})

	// project_of
	sub("project_of", func(t *testing.T) {
		root := wsRoot(t)
		script := `import json
folders = [".", "apps", "apps/web"]
print(json.dumps([helpers.project_of(f, folders) for f in ("apps/web/src/x.ts", "apps/api/x.ts", "README.md")]))
print(json.dumps(helpers.project_of("lib/x.py", ["apps/web", "apps"])))
print(json.dumps(helpers.project_of("apps/webx/a", ["apps/web"])))
`
		got, log := helpersCall(t, root, script)
		want := harness.Lines(`["apps/web", "apps", "."]`, "null", "null")
		harness.Check(t, "project_of: the deepest folder wins; a file outside each folder gives None",
			got == 0 && log == want, fmt.Sprintf("exit %d\n%s", got, log))
	})

	// run_tool
	sub("run_tool", func(t *testing.T) {
		root := wsRoot(t, "sub/x.txt", "x\n")
		script := `import os
root = os.environ["MISE_PROJECT_ROOT"]
os.chdir(root)
print(helpers.run_tool("sh", "-c", "exit 0"), flush=True)
print(helpers.run_tool("sh", "-c", "exit 3", cwd=os.path.join(root, "sub"), mise=False), flush=True)
print(helpers.run_tool("sh", "-c", "kill -TERM $$", label="the signal", mise=False), flush=True)
print(helpers.run_tool("sh", "-c", "exit 4"), flush=True)
`
		got, log := helpersCall(t, root, script)
		want := harness.Lines("0",
			"[ERROR] sh -c exit 3 failed in sub with exit code 3.", "3",
			"[ERROR] the signal failed in the root with exit code 1.", "1",
			"[ERROR] sh -c exit 4 failed in the root with exit code 4.", "4")
		harness.Check(t, "run_tool: code 0, code 3 with the folder, a signal as 1 with a label, and mise x",
			got == 0 && log == want, fmt.Sprintf("exit %d\n%s", got, log))
	})

	// build_root and in_flutter_project
	sub("build_root", func(t *testing.T) {
		root := wsRoot(t,
			"android-app/settings.gradle.kts", "x\n",
			"android-app/feature/x/build.gradle.kts", "x\n",
			"plain/build.gradle", "x\n",
		)
		script := `import json
print(json.dumps([helpers.build_root(f) for f in ("android-app/feature/x", "android-app", "plain")]))
`
		got, log := helpersCall(t, root, script)
		wsCheck(t, "build_root: a nested subproject gives its nearest parent with a settings file; none gives None",
			got, log, 0, `["android-app", "android-app", null]`)
	})
	sub("in_flutter_project", func(t *testing.T) {
		root := wsRoot(t,
			"app/pubspec.yaml", "name: app\ndependencies:\n  flutter:\n    sdk: flutter\n",
			"app/android/settings.gradle", "x\n",
			"plugin/pubspec.yaml", "name: plugin\nflutter:\n  plugin: {}\n",
			"pkg/pubspec.yaml", "name: pkg\nenvironment:\n  sdk: ^3.0.0\n",
			"pkg/lib/x.dart", "x\n",
		)
		script := `import json
print(json.dumps([helpers.in_flutter_project(f) for f in ("app/android", "app", "plugin/ios", "pkg/lib", ".")]))
`
		got, log := helpersCall(t, root, script)
		wsCheck(t, "in_flutter_project: below a pubspec.yaml with the flutter SDK or a flutter: key; not below a "+
			"Dart package", got, log, 0, `[true, true, true, false, false]`)
	})

	// A reader from the layout of the clone
	sub("reader from the clone", func(t *testing.T) {
		_, uv := gfTools(t)
		python, _ := gfTools(t)
		clone := filepath.Join(harness.Dir(t), "clone")
		copyFile(t, helpersPath(), filepath.Join(clone, "repo", "tools", "mise", "tasks", "helpers.py"))
		reader := filepath.Join(clone, "repo", "tools", "python", "tasks", "workspace_python.py")
		copyFile(t, filepath.Join(harness.Root, "repo", "tools", "python", "tasks", "workspace_python.py"), reader)
		root := filepath.Join(filepath.Dir(clone), "consumer")
		harness.Git(t, filepath.Dir(root), "init", "--quiet", "-b", "main", "--", root)
		harness.WriteFile(t, filepath.Join(root, "pyproject.toml"), uvWorkspace)
		harness.WriteFile(t, filepath.Join(root, "packages", "a", "pyproject.toml"), pyproject)
		in, err := json.Marshal(map[string]any{"tool": "python", "values": map[string]any{},
			"repo": map[string]any{"root": root}, "folders": []string{"."}})
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(uv, "run", "--quiet", "--python", python, "--script", reader)
		cmd.Dir = root
		cmd.Env = harness.SetEnv(harness.Env(), "BOOTSTRAP_HELPERS")
		cmd.Stdin = bytes.NewReader(in)
		out, err := cmd.CombinedOutput()
		want := `{"workspaces": [{"root": ".", "members": ["packages/a"]}]}` + "\n"
		harness.Check(t, "reader: from the clone layout, it imports helpers.py from ../../mise/tasks",
			err == nil && string(out) == want, fmt.Sprintf("%v\n%s", err, out))
	})
}

// TestGateFilesIntermixed: gate_files.py reads a flag between the gate and the
// files, as helpers.gate_files gives them (`<gate> --debug <file> <file>`).
// It runs the script with the python3 of PATH, as a task runs it with
// sys.executable, so test:60-python examines each Python minor (argparse of
// 3.11 refuses this order with parse_args).
func TestGateFilesIntermixed(t *testing.T) {
	t.Parallel()
	g := newGF(t)
	g.file("a/Cargo.lock")
	g.file("other/Cargo.lock")
	g.commit()
	env := harness.SetEnv(g.env, "MISE_PROJECT_ROOT="+g.dir)
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	cmd := exec.Command(python, "-B", miseTask("gate_files.py"), g.gate, "--debug", "a/Cargo.lock", "other/Cargo.lock")
	cmd.Dir = g.dir
	cmd.Env = env
	cmd.Stdout, cmd.Stderr = &out, &stderr
	runErr := cmd.Run()
	version, _ := exec.Command(python, "--version").Output()
	list := ""
	if p := strings.TrimRight(out.String(), "\n"); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			list = string(b)
			_ = os.Remove(p)
		}
	}
	harness.Check(t, "gate_files: a flag between the gate and the files ("+strings.TrimSpace(string(version))+
		") exits 0 and lists both files", runErr == nil && list == "a/Cargo.lock\nother/Cargo.lock\n",
		fmt.Sprintf("%v\nlist: %q\n%s", runErr, list, stderr.String()))
}
