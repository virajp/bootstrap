package langtasks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// flutterFake is a fake flutter that exits with FAKE_PUB_GET_EXIT for
// `flutter pub get`, with FAKE_PUB_OUTDATED_EXIT for `flutter pub outdated`,
// and else as the fake of the harness does.
func flutterFake(c *Consumer) {
	c.T.Helper()
	exit := `exit "${FAKE_EXIT_FLUTTER:-0}"`
	src := fakeScript("flutter")
	if !strings.Contains(src, exit) {
		c.T.Fatal("the fake script of the harness has no exit line")
	}
	src = strings.Replace(src, exit, `case "${1:-} ${2:-}" in
  "pub get") exit "${FAKE_PUB_GET_EXIT:-0}" ;;
  "pub outdated") exit "${FAKE_PUB_OUTDATED_EXIT:-0}" ;;
esac
`+exit, 1)
	if err := os.WriteFile(filepath.Join(c.Bin, "flutter"), []byte(src), 0o755); err != nil {
		c.T.Fatal(err)
	}
}

// flutterConsumer makes a consumer with the flutter tool, the fake commands
// of its tasks and the files <files>.
func flutterConsumer(t *testing.T, files ...string) *Consumer {
	t.Helper()
	c := NewConsumer(t, []string{"flutter"}, files...)
	c.Fake("dart", "android", "pod")
	flutterFake(c)
	return c
}

const pubApp = "name: app\nenvironment:\n  sdk: ^3.5.0\ndependencies:\n  flutter:\n    sdk: flutter\n"

// flutterEnv is the environment of a flutter task: no ANDROID_HOME, so the
// task does not set the SDK of flutter.
func flutterEnv(env ...string) []string { return append([]string{"ANDROID_HOME="}, env...) }

// TestFlutterSetup: setup:deps:20-flutter runs in each run folder of the
// flutter tool, and the pods and the Gradle part of each Flutter project in
// its ios/ and android/ folders.
func TestFlutterSetup(t *testing.T) {
	t.Run("the root fallback", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, "pubspec.yaml", pubApp, "ios/Podfile", "platform :ios\n",
			"packages/util/pubspec.yaml", "name: util\n")
		c.FakeFile("android/gradlew")
		got, log := c.Run("setup:deps:20-flutter", flutterEnv()...)
		want := harness.Lines(
			".: flutter config --disable-analytics",
			".: dart --disable-analytics",
			".: android sdk install platform-tools",
			".: flutter pub get --enforce-lockfile",
			"ios: pod install --deployment",
			"android: gradlew dependencies --refresh-dependencies",
			".: flutter pub outdated --no-transitive",
			"ios: pod outdated --ignore-prerelease",
			"packages/util: flutter pub get --enforce-lockfile",
			"packages/util: flutter pub outdated --no-transitive",
		)
		ok := got == 0 && c.CallLines() == want && strings.Contains(log, "Installing the Flutter dependencies ...") &&
			strings.Contains(log, "in the root ...") && strings.Contains(log, "in packages/util ...") &&
			strings.Contains(log, "Checking for outdated Flutter dependencies in packages/util ...")
		harness.Check(t, "flutter setup: the root fallback runs in each folder with a pubspec.yaml", ok,
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("two declared projects", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, "pubspec.yaml", pubApp, "apps/a/pubspec.yaml", pubApp, "apps/b/pubspec.yaml", pubApp,
			"apps/c/pubspec.yaml", pubApp,
			"apps/none/README.md", "no manifest\n",
			".config/bootstrap/tools.toml", "[tools.flutter]\nprojects = [\"a\", \"b\", \"none\"]\n",
			".config/bootstrap/repo.toml",
			"[projects.a]\nfolder = \"apps/a\"\n\n[projects.b]\nfolder = \"apps/b\"\n\n[projects.none]\nfolder = \"apps/none\"\n")
		got, log := c.Run("setup:deps:20-flutter", flutterEnv()...)
		want := harness.Lines(
			".: flutter config --disable-analytics",
			".: dart --disable-analytics",
			"apps/a: flutter pub get --enforce-lockfile",
			"apps/a: flutter pub outdated --no-transitive",
			"apps/b: flutter pub get --enforce-lockfile",
			"apps/b: flutter pub outdated --no-transitive",
		)
		harness.Check(t, "flutter setup: the declared projects replace the root and the other folders",
			got == 0 && c.CallLines() == want, fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
		header := strings.Index(log, "Installing the Flutter dependencies ...")
		warn := strings.Index(log, "[WARN] the project folder apps/none of [tools.flutter] has no pubspec.yaml")
		harness.Check(t, "flutter setup: a declared folder with no pubspec.yaml gives a warning after the header",
			header >= 0 && warn > header, log)
	})

	t.Run("a pub workspace", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t,
			"pubspec.yaml", "name: ws\nenvironment:\n  sdk: ^3.5.0\nworkspace:\n  - packages/a\n  - packages/b\n",
			"packages/a/pubspec.yaml", pubApp+"resolution: workspace\n", "packages/a/ios/Podfile", "platform :ios\n",
			"packages/b/pubspec.yaml", "name: b\nresolution: workspace\n")
		got, log := c.Run("setup:deps:20-flutter", flutterEnv()...)
		want := harness.Lines(
			".: flutter config --disable-analytics",
			".: dart --disable-analytics",
			".: flutter pub get --enforce-lockfile",
			"packages/a/ios: pod install --deployment",
			".: flutter pub outdated --no-transitive",
			"packages/a/ios: pod outdated --ignore-prerelease",
		)
		harness.Check(t, "flutter setup: a pub workspace runs once in its root, and the pods of each member",
			got == 0 && c.CallLines() == want, fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("--upgrade", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, "pubspec.yaml", pubApp, "ios/Podfile", "platform :ios\n")
		got, log := c.Run("setup:deps:20-flutter", flutterEnv("usage_upgrade=true")...)
		want := harness.Lines(
			".: flutter config --disable-analytics",
			".: dart --disable-analytics",
			".: flutter pub upgrade",
			"ios: pod install",
			".: flutter pub outdated --no-transitive",
			"ios: pod outdated --ignore-prerelease",
		)
		harness.Check(t, "flutter setup: --upgrade stays within the ranges and cleans no cache and no lockfile",
			got == 0 && c.CallLines() == want && strings.Contains(log, "Upgrading the Flutter dependencies ..."),
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("a report that exits 1", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, "pubspec.yaml", pubApp)
		got, log := c.Run("setup:deps:20-flutter", flutterEnv("FAKE_PUB_OUTDATED_EXIT=1")...)
		harness.Check(t, "flutter setup: a report that exits 1 gives a warning, and the task exits 0",
			got == 0 && strings.Contains(log, "[WARN] flutter pub outdated --no-transitive exited with code 1 in the root."),
			fmt.Sprintf("exit %d\n%s", got, log))
	})

	t.Run("a failed install", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, "pubspec.yaml", pubApp, "packages/util/pubspec.yaml", "name: util\n")
		got, log := c.Run("setup:deps:20-flutter", flutterEnv("FAKE_PUB_GET_EXIT=3")...)
		want := harness.Lines(
			".: flutter config --disable-analytics",
			".: dart --disable-analytics",
			".: flutter pub get --enforce-lockfile",
		)
		harness.Check(t, "flutter setup: a failed install prints the error line and exits with its code",
			got == 3 && c.CallLines() == want &&
				strings.Contains(log, "[ERROR] flutter pub get --enforce-lockfile failed in the root with exit code 3."),
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("a declared tool that is missing", func(t *testing.T) {
		t.Parallel()
		for _, dir := range filepath.SplitList(harness.GetEnv(harness.Env(), "PATH")) {
			if _, err := exec.LookPath(filepath.Join(dir, "flutter")); err == nil {
				t.Skip("flutter is on PATH, so the case cannot make it missing")
			}
		}
		c := NewConsumer(t, []string{"flutter"}, "pubspec.yaml", pubApp, "mise.toml", "[tools]\nflutter = \"3\"\n")
		got, log := c.Run("setup:deps:20-flutter", flutterEnv()...)
		harness.Check(t, "flutter setup: a declared flutter that mise cannot find stops the task with code 1",
			got == 1 && strings.Contains(log, "flutter is declared in the mise config"), fmt.Sprintf("exit %d\n%s", got, log))
	})
}

// TestFlutterGates: the dart gates run in the run folder of each file, and
// code:lint:93-pub checks the lockfile of the run folder of each file. A file
// outside each run folder is dropped, and --debug prints it.
func TestFlutterGates(t *testing.T) {
	files := []string{"app/pubspec.yaml", pubApp, "app/pubspec.lock", "packages: {}\n",
		"app/lib/main.dart", "void main() {}\n", "other/x.dart", "void x() {}\n", "other/pubspec.lock", "packages: {}\n"}
	drop := func(file string) string { return "drop " + file + ": outside each run folder" }

	t.Run("code:format:10-dart", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, files...)
		got, log := c.Run("code:format:10-dart", "usage_files=app/lib/main.dart other/x.dart", "usage_debug=true")
		ok := got == 0 && c.CallLines() == "app: dart format --output=none --set-exit-if-changed ./lib/main.dart\n" &&
			strings.Contains(log, "Checking the format with dart format ...") && strings.Contains(log, drop("other/x.dart"))
		harness.Check(t, "dart format: a check runs in the run folder of its file, and drops a file outside", ok,
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("code:format:10-dart --fix", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, files...)
		got, log := c.Run("code:format:10-dart", "usage_files=app/lib/main.dart", "usage_fix=true")
		ok := got == 0 && c.CallLines() == "app: dart format ./lib/main.dart\n" &&
			strings.Contains(log, "Formatting with dart format ...")
		harness.Check(t, "dart format: --fix formats in the run folder of its file", ok,
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("code:lint:20-dart", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, files...)
		got, log := c.Run("code:lint:20-dart", "usage_files=app/lib/main.dart other/x.dart", "usage_debug=true")
		ok := got == 0 && c.CallLines() == "app: dart analyze --fatal-infos ./lib/main.dart\n" &&
			strings.Contains(log, "Linting with dart analyze ...") && strings.Contains(log, drop("other/x.dart"))
		harness.Check(t, "dart analyze: runs in the run folder of its file, and drops a file outside each run folder", ok,
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("a name that starts with -", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, append(files, "app/--x.dart", "void x() {}\n")...)
		fmtGot, fmtLog := c.Run("code:format:10-dart", "usage_files=app/--x.dart")
		lintGot, lintLog := c.Run("code:lint:20-dart", "usage_files=app/--x.dart")
		want := harness.Lines("app: dart format --output=none --set-exit-if-changed ./--x.dart",
			"app: dart analyze --fatal-infos ./--x.dart")
		harness.Check(t, "dart gates: a name that starts with - goes to the tool as ./<name>",
			fmtGot == 0 && lintGot == 0 && c.CallLines() == want,
			fmt.Sprintf("exit %d and %d\n%s%s\ncalls:\n%s", fmtGot, lintGot, fmtLog, lintLog, c.CallLines()))
	})

	t.Run("code:lint:93-pub", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, files...)
		got, log := c.Run("code:lint:93-pub", "usage_files=app/pubspec.yaml other/pubspec.lock", "usage_debug=true")
		ok := got == 0 && c.CallLines() == "app: flutter pub get --enforce-lockfile --dry-run\n" &&
			strings.Contains(log, "Linting with flutter pub ...") && strings.Contains(log, drop("other/pubspec.lock"))
		harness.Check(t, "flutter pub: checks the lockfile of the run folder of its file, and drops a file outside", ok,
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("code:lint:93-pub of a workspace member", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, "pubspec.yaml", "name: ws\nworkspace:\n  - packages/a\n", "pubspec.lock", "packages: {}\n",
			"packages/a/pubspec.yaml", "name: a\nresolution: workspace\n")
		got, log := c.Run("code:lint:93-pub", "usage_files=packages/a/pubspec.yaml", "FAKE_PUB_GET_EXIT=65")
		ok := got == 65 && c.CallLines() == ".: flutter pub get --enforce-lockfile --dry-run\n" &&
			strings.Contains(log, "[ERROR] flutter pub get --enforce-lockfile --dry-run failed in the root with exit code 65.")
		harness.Check(t, "flutter pub: a workspace member selects its workspace root, and a stale lockfile fails the gate",
			ok, fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})
}

// TestFlutterCheck: code:check:20-dart runs dart analyze in the run folder of
// each file, and only an error fails it.
func TestFlutterCheck(t *testing.T) {
	files := []string{"app/pubspec.yaml", pubApp, "app/lib/main.dart", "void main() {}\n",
		"app/lib/main.g.dart", "void g() {}\n", "packages/util/pubspec.yaml", "name: util\n",
		"packages/util/lib/util.dart", "void util() {}\n", "other/x.dart", "void x() {}\n"}
	const drop = "drop other/x.dart: outside each run folder"

	t.Run("one run folder", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, files...)
		got, log := c.Run("code:check:20-dart", "usage_files=app/lib/main.dart app/lib/main.g.dart other/x.dart")
		ok := got == 0 && c.CallLines() == "app: dart analyze --no-fatal-warnings ./lib/main.dart\n" &&
			strings.Contains(log, "Checking the types with dart analyze ...") && !strings.Contains(log, drop)
		harness.Check(t, "dart check: gives the files of the list to dart analyze --no-fatal-warnings", ok,
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("two run folders with --all and --debug", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, files...)
		got, log := c.Run("code:check:20-dart", "usage_all=true", "usage_debug=true")
		want := harness.Lines("app: dart analyze --no-fatal-warnings ./lib/main.dart",
			"packages/util: dart analyze --no-fatal-warnings ./lib/util.dart")
		ok := got == 0 && c.CallLines() == want && strings.Contains(log, drop)
		harness.Check(t, "dart check: runs once in each run folder, and --debug prints a file outside each", ok,
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("no file in a run folder", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, files...)
		got, log := c.Run("code:check:20-dart", "usage_files=other/x.dart")
		harness.Check(t, "dart check: with no file in a run folder, prints nothing and exits 0",
			got == 0 && log == "" && c.CallLines() == "", fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})

	t.Run("a failed gate", func(t *testing.T) {
		t.Parallel()
		c := flutterConsumer(t, files...)
		got, log := c.Run("code:check:20-dart", "usage_files=app/lib/main.dart", "FAKE_EXIT_DART=3")
		ok := got != 0 && c.CallLines() == "app: dart analyze --no-fatal-warnings ./lib/main.dart\n" &&
			strings.Contains(log, "[ERROR] dart analyze --no-fatal-warnings failed in app with exit code ")
		harness.Check(t, "dart check: a failed dart analyze prints the error line and fails the gate", ok,
			fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, c.CallLines()))
	})
}

// TestFlutterHookEnv: a git hook exports GIT_DIR, GIT_WORK_TREE and
// GIT_INDEX_FILE. With them, flutter reads the consumer as the git repository
// of its SDK, and its version becomes 0.0.0-unknown. So each flutter task
// gives flutter and dart an environment without them.
func TestFlutterHookEnv(t *testing.T) {
	files := []string{"app/pubspec.yaml", pubApp, "app/pubspec.lock", "packages: {}\n",
		"app/lib/main.dart", "void main() {}\n"}
	cases := []struct{ task, files string }{
		{"setup:deps:20-flutter", ""},
		{"code:format:10-dart", "app/lib/main.dart"},
		{"code:lint:20-dart", "app/lib/main.dart"},
		{"code:check:20-dart", "app/lib/main.dart"},
		{"code:lint:93-pub", "app/pubspec.lock"},
	}
	for _, tc := range cases {
		t.Run(tc.task, func(t *testing.T) {
			t.Parallel()
			c := flutterConsumer(t, files...)
			gitLog := filepath.Join(filepath.Dir(c.Log), "git-env.log")
			// Each fake flutter and dart also logs the git variables that it gets.
			for _, name := range []string{"flutter", "dart"} {
				path := filepath.Join(c.Bin, name)
				src := strings.Replace(harness.ReadFile(path), "#!/bin/sh\n", `#!/bin/sh
printf '%s %s GIT_DIR=%s GIT_WORK_TREE=%s GIT_INDEX_FILE=%s\n' `+name+
					` "${1:-}" "${GIT_DIR-unset}" "${GIT_WORK_TREE-unset}" "${GIT_INDEX_FILE-unset}" >> "$FAKE_GIT_LOG"
`, 1)
				if err := os.WriteFile(path, []byte(src), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			gitDir := filepath.Join(c.Root, ".git")
			got, log := c.Run(tc.task, flutterEnv("FAKE_GIT_LOG="+gitLog, "usage_files="+tc.files,
				"GIT_DIR="+gitDir, "GIT_WORK_TREE="+c.Root, "GIT_INDEX_FILE="+filepath.Join(gitDir, "index"))...)
			calls := ""
			if _, err := os.Stat(gitLog); err == nil {
				calls = harness.ReadFile(gitLog)
			}
			ok := got == 0 && calls != "" && !strings.Contains(calls, "="+gitDir) && !strings.Contains(calls, "="+c.Root)
			harness.Check(t, tc.task+": flutter and dart get no GIT_DIR, GIT_WORK_TREE or GIT_INDEX_FILE of a hook", ok,
				fmt.Sprintf("exit %d\n%s\ncalls:\n%s", got, log, calls))
		})
	}
}
