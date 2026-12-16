package langtasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// kotlinChecksum is a gradle-wrapper.properties with a valid
// distributionSha256Sum.
const kotlinChecksum = "distributionSha256Sum=" +
	"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n"

// kotlinBuild gives the files of a Gradle build in <dir> ("." for the root):
// the settings file <settings> and the wrapper properties with a checksum.
// The gradlew of the build is a fake: see Consumer.FakeFile.
func kotlinBuild(dir, settings string) []string {
	return []string{filepath.Join(dir, settings), "rootProject.name = \"x\"\n",
		filepath.Join(dir, "gradle", "wrapper", "gradle-wrapper.properties"), kotlinChecksum}
}

// kotlinCalls gives the fake calls of <c> as lines, with the root of the
// consumer as <root>, the init script of setup:deps:30-kotlin as <init> and
// an argument file of detekt as @<argfile>.
func kotlinCalls(c *Consumer) string {
	var b strings.Builder
	for _, call := range c.Calls() {
		for i, a := range call.Args {
			switch {
			case strings.HasSuffix(a, "/resolve-all.gradle"):
				call.Args[i] = "<init>"
			case strings.HasPrefix(a, "@"):
				call.Args[i] = "@<argfile>"
			default:
				call.Args[i] = strings.ReplaceAll(a, c.Root, "<root>")
			}
		}
		b.WriteString(call.String() + "\n")
	}
	return b.String()
}

// kotlinCheck checks the exit code, the lines of the output, the lines that
// the output lacks and the fake calls of one run.
func kotlinCheck(t *testing.T, c *Consumer, name string, got, want int, log string, has, lacks []string,
	calls string) {
	t.Helper()
	ok := got == want && kotlinCalls(c) == calls
	for _, line := range has {
		ok = ok && strings.Contains(log, line)
	}
	for _, line := range lacks {
		ok = ok && !strings.Contains(log, line)
	}
	harness.Check(t, name, ok, fmt.Sprintf("exit %d, want %d\n%s\ncalls:\n%s", got, want, log, kotlinCalls(c)))
}

// TestKotlinSetupDeps: setup:deps:30-kotlin resolves each Gradle run folder of
// the kotlin tool against its lockfiles, then prints the outdated report.
func TestKotlinSetupDeps(t *testing.T) {
	t.Parallel()
	resolve := "gradlew --no-configuration-cache --init-script <init> bootstrapResolveAll"
	report := "gradlew --no-configuration-cache dependencyUpdates"

	t.Run("root fallback", func(t *testing.T) {
		t.Parallel()
		files := append(kotlinBuild(".", "settings.gradle.kts"), kotlinBuild("lib", "settings.gradle")...)
		files = append(files,
			// An included build with no gradlew, below the root build.
			"build-logic/settings.gradle.kts", "rootProject.name = \"logic\"\n",
			// The android/ build of a Flutter project belongs to flutter setup.
			"app/pubspec.yaml", "name: app\ndependencies:\n  flutter:\n    sdk: flutter\n",
			"app/android/settings.gradle", "include ':app'\n")
		c := NewConsumer(t, []string{"kotlin"}, files...)
		c.FakeFile("gradlew")
		c.FakeFile("lib/gradlew")
		c.FakeFile("app/android/gradlew")
		got, log := c.Run("setup:deps:30-kotlin")
		kotlinCheck(t, c, "kotlin setup: without projects, each Gradle build with a gradlew is a run folder", got, 0, log,
			[]string{"Installing the Kotlin dependencies ...", "in the root ...", "in lib ...",
				"Checking for outdated Kotlin dependencies in the root ...",
				"Checking for outdated Kotlin dependencies in lib ..."},
			[]string{"build-logic", "app/android", "[OK]"},
			harness.Lines(".: "+resolve, ".: "+report, "lib: "+resolve, "lib: "+report))
	})

	t.Run("no Gradle build", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"kotlin"}, "README.md", "a\n")
		c.FakeFile("gradlew")
		got, log := c.Run("setup:deps:30-kotlin")
		kotlinCheck(t, c, "kotlin setup: without a settings file, the task prints nothing", got, 0, log, nil, nil, "")
		harness.Check(t, "kotlin setup: without a settings file, the output is empty", log == "", log)
	})

	t.Run("declared projects", func(t *testing.T) {
		t.Parallel()
		files := append(kotlinBuild(".", "settings.gradle.kts"), kotlinBuild("a", "settings.gradle.kts")...)
		files = append(files, kotlinBuild("b", "settings.gradle")...)
		files = append(files, "b/sub/build.gradle.kts", "plugins {}\n",
			".config/bootstrap/tools.toml", "[tools.kotlin]\nprojects = [\"a\", \"b\"]\n",
			".config/bootstrap/repo.toml", "[projects.a]\nfolder = \"a\"\n\n[projects.b]\nfolder = \"b/sub\"\n")
		c := NewConsumer(t, []string{"kotlin"}, files...)
		c.FakeFile("gradlew")
		c.FakeFile("a/gradlew")
		c.FakeFile("b/gradlew")
		got, log := c.Run("setup:deps:30-kotlin")
		kotlinCheck(t, c, "kotlin setup: a projects list gives the build root of each project, not the root", got, 0,
			log, []string{"in a ...", "in b ..."}, []string{"in the root ..."},
			harness.Lines("a: "+resolve, "a: "+report, "b: "+resolve, "b: "+report))
	})

	t.Run("upgrade", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"kotlin"}, kotlinBuild(".", "settings.gradle.kts")...)
		c.FakeFile("gradlew")
		got, log := c.Run("setup:deps:30-kotlin", "usage_upgrade=true")
		kotlinCheck(t, c, "kotlin setup --upgrade: writes new lockfiles, then the report", got, 0, log,
			[]string{"Upgrading the Kotlin dependencies ...", "Checking for outdated Kotlin dependencies in the root ..."},
			nil, harness.Lines(".: "+resolve+" --write-locks --refresh-dependencies", ".: "+report))
	})

	t.Run("a report that fails", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"kotlin"}, kotlinBuild(".", "settings.gradle.kts")...)
		// The fake gradlew exits 1 only for dependencyUpdates.
		script := strings.Replace(fakeScript("gradlew"), "exit \"${FAKE_EXIT_GRADLEW:-0}\"",
			"case \" $* \" in *\" dependencyUpdates \"*) exit 1;; esac\nexit 0", 1)
		path := filepath.Join(c.Root, "gradlew")
		harness.WriteFile(t, path, script)
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
		got, log := c.Run("setup:deps:30-kotlin")
		kotlinCheck(t, c, "kotlin setup: a failed report is a warning, and the task exits 0", got, 0, log,
			[]string{"[WARN] ./gradlew dependencyUpdates failed in the root with exit code 1."}, []string{"[ERROR]"},
			harness.Lines(".: "+resolve, ".: "+report))
	})

	t.Run("a failed install", func(t *testing.T) {
		t.Parallel()
		files := append(kotlinBuild(".", "settings.gradle.kts"), kotlinBuild("lib", "settings.gradle.kts")...)
		c := NewConsumer(t, []string{"kotlin"}, files...)
		c.FakeFile("gradlew")
		c.FakeFile("lib/gradlew")
		got, log := c.Run("setup:deps:30-kotlin", "FAKE_EXIT_GRADLEW=3")
		kotlinCheck(t, c, "kotlin setup: a failed resolve prints the error line and exits with its code", got, 3, log,
			[]string{"[ERROR] ./gradlew bootstrapResolveAll failed in the root with exit code 3."},
			[]string{"in lib ..."}, harness.Lines(".: "+resolve))
	})

	t.Run("no checksum", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"kotlin"}, "settings.gradle.kts", "rootProject.name = \"x\"\n")
		c.FakeFile("gradlew")
		got, log := c.Run("setup:deps:30-kotlin")
		kotlinCheck(t, c, "kotlin setup: a wrapper with no distributionSha256Sum stops the task with exit 1", got, 1,
			log, []string{"[ERROR] gradle/wrapper/gradle-wrapper.properties in the root sets no valid"}, nil, "")
	})

	t.Run("no gradlew", func(t *testing.T) {
		t.Parallel()
		files := append(kotlinBuild("a", "settings.gradle.kts"), kotlinBuild("other", "settings.gradle.kts")...)
		files = append(files, ".config/bootstrap/tools.toml", "[tools.kotlin]\nprojects = [\"a\", \"o\"]\n",
			".config/bootstrap/repo.toml", "[projects.a]\nfolder = \"a\"\n\n[projects.o]\nfolder = \"other\"\n")
		c := NewConsumer(t, []string{"kotlin"}, files...)
		c.FakeFile("a/gradlew")
		got, log := c.Run("setup:deps:30-kotlin")
		kotlinCheck(t, c, "kotlin setup: a build root with no executable gradlew gives a warning after the header",
			got, 0, log, []string{"Installing the Kotlin dependencies ...\n[WARN] other/gradlew is missing or not executable"},
			[]string{"in other ..."}, harness.Lines("a: "+resolve, "a: "+report))
	})

	t.Run("only a build with no gradlew", func(t *testing.T) {
		t.Parallel()
		files := append(kotlinBuild("other", "settings.gradle.kts"),
			".config/bootstrap/tools.toml", "[tools.kotlin]\nprojects = [\"o\"]\n",
			".config/bootstrap/repo.toml", "[projects.o]\nfolder = \"other\"\n")
		c := NewConsumer(t, []string{"kotlin"}, files...)
		got, log := c.Run("setup:deps:30-kotlin")
		kotlinCheck(t, c, "kotlin setup: with no run folder, the task prints nothing, also no warning", got, 0, log,
			nil, nil, "")
		harness.Check(t, "kotlin setup: with no run folder, the output is empty", log == "", log)
	})
}

// kotlinGateFiles gives a consumer with the Gradle build app/ and the Kotlin
// files app/src/A.kt (inside the run folder) and scripts/b.kts (outside each
// run folder).
func kotlinGateFiles(t *testing.T, extra ...string) *Consumer {
	t.Helper()
	files := append(kotlinBuild("app", "settings.gradle.kts"), "app/src/A.kt", "class A\n",
		"scripts/b.kts", "println(1)\n")
	c := NewConsumer(t, []string{"kotlin"}, append(files, extra...)...)
	c.FakeFile("app/gradlew")
	return c
}

// kotlinPath gives PATH with the bin folder of <c> first, and without each
// folder of the test run that holds <name>.
func kotlinPath(c *Consumer, name string) string {
	parts := []string{c.Bin}
	for _, dir := range filepath.SplitList(harness.GetEnv(harness.Env(), "PATH")) {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			parts = append(parts, dir)
		}
	}
	return strings.Join(parts, string(os.PathListSeparator))
}

// kotlinDetektFake writes a fake detekt-cli in the bin folder of <c> that
// also prints its argument file.
func kotlinDetektFake(t *testing.T, c *Consumer) {
	t.Helper()
	script := strings.Replace(fakeScript("detekt-cli"), "exit \"${FAKE_EXIT_DETEKT_CLI:-0}\"",
		"for a in \"$@\"; do case \"$a\" in @*) cat \"${a#@}\";; esac; done\nexit \"${FAKE_EXIT_DETEKT_CLI:-0}\"", 1)
	harness.WriteFile(t, filepath.Join(c.Bin, "detekt-cli"), script)
	if err := os.Chmod(filepath.Join(c.Bin, "detekt-cli"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestKotlinGates: code:format:30-ktlint and code:lint:30-detekt run in the
// Gradle run folder of each file, and skip a file outside each run folder.
func TestKotlinGates(t *testing.T) {
	t.Parallel()
	given := "usage_files=app/src/A.kt scripts/b.kts"

	t.Run("ktlint", func(t *testing.T) {
		t.Parallel()
		c := kotlinGateFiles(t)
		c.Fake("ktlint")
		got, log := c.Run("code:format:30-ktlint", given, "usage_debug=true")
		kotlinCheck(t, c, "kotlin ktlint: a file runs in its run folder, a file outside each run folder is dropped",
			got, 0, log, []string{"Checking the format with ktlint ...", "in app ...",
				"drop scripts/b.kts: outside each run folder"}, nil,
			harness.Lines("app: ktlint --relative --editorconfig=<root>/.config/ktlint.editorconfig ./src/A.kt"))
	})

	t.Run("ktlint --fix", func(t *testing.T) {
		t.Parallel()
		c := kotlinGateFiles(t)
		c.Fake("ktlint")
		got, log := c.Run("code:format:30-ktlint", given, "usage_fix=true")
		kotlinCheck(t, c, "kotlin ktlint --fix: formats with ktlint --format", got, 0, log,
			[]string{"Formatting with ktlint ..."}, []string{"drop scripts/b.kts"},
			harness.Lines("app: ktlint --relative --editorconfig=<root>/.config/ktlint.editorconfig --format ./src/A.kt"))
	})

	t.Run("ktlint fails", func(t *testing.T) {
		t.Parallel()
		c := kotlinGateFiles(t)
		c.Fake("ktlint")
		got, log := c.Run("code:format:30-ktlint", given, "FAKE_EXIT_KTLINT=1")
		// GNU xargs exits 123 when the command exits 1 to 125; BSD xargs gives
		// the code of the command.
		want := 1
		if got == 123 {
			want = 123
		}
		kotlinCheck(t, c, "kotlin ktlint: a failed check prints the error line and exits with the code of xargs", got,
			want, log, []string{fmt.Sprintf("[ERROR] ktlint failed in app with exit code %d.", want)}, nil,
			harness.Lines("app: ktlint --relative --editorconfig=<root>/.config/ktlint.editorconfig ./src/A.kt"))
	})

	t.Run("only files outside each run folder", func(t *testing.T) {
		t.Parallel()
		c := kotlinGateFiles(t)
		c.Fake("ktlint")
		got, log := c.Run("code:format:30-ktlint", "usage_files=scripts/b.kts")
		kotlinCheck(t, c, "kotlin ktlint: with no file in a run folder, the gate prints nothing", got, 0, log, nil, nil,
			"")
		harness.Check(t, "kotlin ktlint: with no file in a run folder, the output is empty", log == "", log)
	})

	t.Run("ktlint in a Flutter android folder", func(t *testing.T) {
		t.Parallel()
		// The android/ folder of a Flutter project has no gradlew on the disk
		// (a Flutter android/.gitignore ignores it); the gate still checks it.
		c := NewConsumer(t, []string{"kotlin"},
			"fl/pubspec.yaml", "name: fl\ndependencies:\n  flutter:\n    sdk: flutter\n",
			"fl/android/settings.gradle.kts", "include(\":app\")\n",
			"fl/android/app/src/main/kotlin/M.kt", "class M\n")
		c.Fake("ktlint")
		got, log := c.Run("code:format:30-ktlint", "usage_files=fl/android/app/src/main/kotlin/M.kt")
		kotlinCheck(t, c, "kotlin ktlint: a Flutter android/ folder with no gradlew is a run folder of the gate", got, 0,
			log, []string{"in fl/android ..."}, []string{"[WARN]"},
			harness.Lines("fl/android: ktlint --relative --editorconfig=<root>/.config/ktlint.editorconfig "+
				"./app/src/main/kotlin/M.kt"))
	})

	t.Run("a file name that starts with -", func(t *testing.T) {
		t.Parallel()
		// gate_files refuses a leading - only on the path from the root; the
		// path in the run folder gets a ./ prefix, so it is never an option.
		c := kotlinGateFiles(t, "app/--x.kt", "class X\n")
		c.Fake("ktlint")
		got, log := c.Run("code:format:30-ktlint", "usage_files=app/--x.kt")
		kotlinCheck(t, c, "kotlin ktlint: a file name with a leading - reaches ktlint as ./--x.kt", got, 0, log, nil, nil,
			harness.Lines("app: ktlint --relative --editorconfig=<root>/.config/ktlint.editorconfig ./--x.kt"))
		d := kotlinGateFiles(t, "app/--x.kt", "class X\n")
		kotlinDetektFake(t, d)
		got, log = d.Run("code:lint:30-detekt", "usage_files=app/--x.kt")
		kotlinCheck(t, d, "kotlin detekt: a file name with a leading - reaches detekt as ./--x.kt", got, 0, log,
			[]string{harness.Lines("--input", "./--x.kt")}, nil,
			harness.Lines(".: detekt-cli --version", "app: detekt-cli @<argfile>"))
	})

	t.Run("ktlint missing", func(t *testing.T) {
		t.Parallel()
		c := kotlinGateFiles(t, "mise.toml", "[tools]\nktlint = \"latest\"\n")
		got, log := c.Run("code:format:30-ktlint", given, "PATH="+kotlinPath(c, "ktlint"))
		kotlinCheck(t, c, "kotlin ktlint: a declared ktlint that mise cannot find stops the gate with exit 1", got, 1,
			log, []string{"ktlint is declared in the mise config"}, nil, "")
	})

	t.Run("detekt", func(t *testing.T) {
		t.Parallel()
		c := kotlinGateFiles(t)
		kotlinDetektFake(t, c)
		got, log := c.Run("code:lint:30-detekt", given)
		args := strings.ReplaceAll(log, c.Root, "<root>")
		kotlinCheck(t, c, "kotlin detekt: a file runs in its run folder, a file outside each run folder is dropped",
			got, 0, args, []string{"Linting with detekt ...", "in app ...",
				harness.Lines("--input", "./src/A.kt", "--config", "<root>/.config/detekt.yml")}, []string{"b.kts"},
			harness.Lines(".: detekt-cli --version", "app: detekt-cli @<argfile>"))
	})

	t.Run("detekt fails", func(t *testing.T) {
		t.Parallel()
		c := kotlinGateFiles(t)
		c.Fake("detekt-cli")
		got, log := c.Run("code:lint:30-detekt", given, "FAKE_EXIT_DETEKT_CLI=2")
		kotlinCheck(t, c, "kotlin detekt: a failed lint prints the error line and exits with the code of detekt", got,
			2, log, []string{"[ERROR] detekt-cli failed in app with exit code 2."}, nil,
			harness.Lines(".: detekt-cli --version", "app: detekt-cli @<argfile>"))
	})
}

// gradleCheckFake writes a fake gradlew at <rel> that also prints the
// environment of a compile gate, as one line "env modules=<a,b> tests=<...>",
// examines its init script, and writes FAKE_NO_TASK to the report file of the
// gate and FAKE_ANDROID to its report file of the Android modules, when the
// gate names one.
func gradleCheckFake(t *testing.T, c *Consumer, rel string) {
	t.Helper()
	script := strings.Replace(fakeScript("gradlew"), "exit \"${FAKE_EXIT_GRADLEW:-0}\"", harness.Lines(
		`printf 'env modules=%s tests=%s\n' "$(printf '%s' "$BOOTSTRAP_CHECK_MODULES" | tr '\n' ',')" "$BOOTSTRAP_CHECK_TESTS"`,
		`for a in "$@"; do case "$a" in *.gradle) grep -q bootstrapCheck "$a" && echo "init script found"`,
		`  grep -q com.android.kotlin.multiplatform.library "$a" && echo "multiplatform plugin found"`,
		`  grep -q compileAndroidMain "$a" && echo "multiplatform task found";; esac; done`,
		`if [ -n "${FAKE_NO_TASK:-}" ]; then printf '%s\n' "$FAKE_NO_TASK" > "$BOOTSTRAP_CHECK_REPORT"; fi`,
		`if [ -n "${FAKE_ANDROID:-}" ] && [ -n "${BOOTSTRAP_CHECK_ANDROID_REPORT:-}" ]; then`,
		`  printf '%s\n' "$FAKE_ANDROID" > "$BOOTSTRAP_CHECK_ANDROID_REPORT"`,
		`fi`,
		`if [ -n "${FAKE_TARGETS:-}" ]; then printf ':lib\t%s\n' "$FAKE_TARGETS" > "$BOOTSTRAP_CHECK_TARGETS_REPORT"; fi`,
		`exit "${FAKE_EXIT_GRADLEW:-0}"`), 1)
	path := filepath.Join(c.Root, filepath.FromSlash(rel))
	harness.WriteFile(t, path, script)
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

// gradleCheckCalls gives the fake calls of <c> as lines, with the init script
// of a compile gate as <init>.
func gradleCheckCalls(c *Consumer) string {
	var b strings.Builder
	for _, call := range c.Calls() {
		for i, a := range call.Args {
			if strings.HasSuffix(a, "/check.gradle") {
				call.Args[i] = "<init>"
			}
		}
		b.WriteString(call.String() + "\n")
	}
	return b.String()
}

// gradleCheckCall is the call of a compile gate in the run folder <dir>.
func gradleCheckCall(dir string) string {
	return dir + ": gradlew --no-configuration-cache --no-configure-on-demand --init-script <init> :bootstrapCheck"
}

// gradleCheckRun checks the exit code, the lines of the output, the lines that
// the output lacks and the fake calls of one run of a compile gate.
func gradleCheckRun(t *testing.T, c *Consumer, name string, got, want int, log string, has, lacks []string,
	calls string) {
	t.Helper()
	ok := got == want && gradleCheckCalls(c) == calls
	for _, line := range has {
		ok = ok && strings.Contains(log, line)
	}
	for _, line := range lacks {
		ok = ok && !strings.Contains(log, line)
	}
	harness.Check(t, name, ok, fmt.Sprintf("exit %d, want %d\n%s\ncalls:\n%s", got, want, log, gradleCheckCalls(c)))
}

// TestKotlinCheck: code:check:30-kotlin compiles the modules of the changed
// files in each Gradle run folder of the kotlin tool.
func TestKotlinCheck(t *testing.T) {
	t.Parallel()
	const header = "Checking the types with Gradle ..."
	const task = "code:check:30-kotlin"
	// The build app/ with the modules lib and web/ui, the build droid/ with an
	// AndroidManifest.xml, the android/ build of a Flutter project, the build
	// bare/ with no gradlew, and a file outside each run folder.
	layout := func(t *testing.T, extra ...string) *Consumer {
		files := append(kotlinBuild("app", "settings.gradle.kts"),
			"app/lib/build.gradle.kts", "plugins {}\n", "app/lib/src/main/kotlin/A.kt", "class A\n",
			"app/web/ui/build.gradle", "plugins {}\n", "app/web/ui/src/main/java/B.java", "class B {}\n",
			"app/gradle.properties", "a=b\n", "app/gradle/libs.versions.toml", "[versions]\n",
			"app/build-logic/src/main/kotlin/P.kt", "class P\n", "app/scripts/s.kts", "println(1)\n",
			"droid/settings.gradle", "include ':app'\n", "droid/app/build.gradle", "plugins {}\n",
			"droid/app/src/main/AndroidManifest.xml", "<manifest/>\n", "droid/app/src/main/kotlin/D.kt", "class D\n",
			"fl/pubspec.yaml", "name: fl\ndependencies:\n  flutter:\n    sdk: flutter\n",
			"fl/android/settings.gradle", "include ':app'\n", "fl/android/app/src/F.kt", "class F\n",
			"bare/settings.gradle", "rootProject.name = 'x'\n", "bare/src/C.kt", "class C\n",
			"other/O.kt", "class O\n")
		c := NewConsumer(t, []string{"kotlin"}, append(files, extra...)...)
		for _, rel := range []string{"app/gradlew", "droid/gradlew", "fl/android/gradlew"} {
			gradleCheckFake(t, c, rel)
		}
		return c
	}
	lib := "usage_files=app/lib/src/main/kotlin/A.kt"

	t.Run("modules", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, lib+" app/web/ui/src/main/java/B.java other/O.kt fl/android/app/src/F.kt")
		gradleCheckRun(t, c, "kotlin check: only the modules of the files are compiled, with their tests", got, 0, log,
			[]string{header, "Compiling the Kotlin modules in app ...", "env modules=lib,web/ui tests=true\n",
				"init script found"},
			[]string{"drop "}, harness.Lines(gradleCheckCall("app")))
	})

	for _, file := range []string{"settings.gradle.kts", "gradle.properties", "gradle/libs.versions.toml",
		"build-logic/src/main/kotlin/P.kt"} {
		t.Run("whole build "+file, func(t *testing.T) {
			t.Parallel()
			c := layout(t)
			got, log := c.Run(task, lib+" app/"+file)
			gradleCheckRun(t, c, "kotlin check: "+file+" is for the whole build, so each module is compiled", got, 0, log,
				[]string{"env modules= tests=true\n"}, nil, harness.Lines(gradleCheckCall("app")))
		})
	}

	t.Run("root module", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, "usage_files=app/scripts/s.kts")
		gradleCheckRun(t, c, "kotlin check: a file in no module folder belongs to the root module", got, 0, log,
			[]string{"env modules=. tests=true\n"}, nil, harness.Lines(gradleCheckCall("app")))
	})

	t.Run("check_tests = false", func(t *testing.T) {
		t.Parallel()
		c := layout(t, ".config/bootstrap/tools.toml", "[tools.kotlin]\ncheck_tests = false\n")
		got, log := c.Run(task, lib)
		gradleCheckRun(t, c, "kotlin check: check_tests = false leaves the tests out", got, 0, log,
			[]string{"env modules=lib tests=false\n"}, nil, harness.Lines(gradleCheckCall("app")))
	})

	t.Run("no Android SDK", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, lib+" droid/app/src/main/kotlin/D.kt", "ANDROID_HOME=")
		gradleCheckRun(t, c, "kotlin check: without the SDK, an Android build is skipped with one warning", got, 0, log,
			[]string{"[WARN] ANDROID_HOME names no Android SDK with a platforms folder, so the gate skips the Android " +
				"build in droid.", "env modules=lib tests=true\n"},
			nil, harness.Lines(gradleCheckCall("app")))
		c = layout(t)
		got, log = c.Run(task, "usage_files=droid/app/src/main/kotlin/D.kt", "ANDROID_HOME="+androidSDK(t))
		gradleCheckRun(t, c, "kotlin check: with the SDK, an Android build runs", got, 0, log,
			[]string{"env modules=app tests=true\n"}, []string{"[WARN] ANDROID_HOME"}, harness.Lines(gradleCheckCall("droid")))
	})

	t.Run("no gradlew", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, "usage_files=bare/src/C.kt")
		gradleCheckRun(t, c, "kotlin check: a file of a build with no gradlew gives the header and the warning", got, 0,
			log, []string{header + "\n[WARN] bare/gradlew is missing or not executable, so the task skips bare."}, nil, "")
	})

	t.Run("a module with no task", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, lib, "FAKE_NO_TASK=:lib")
		gradleCheckRun(t, c, "kotlin check: a module with no compile task gives one warning", got, 0, log,
			[]string{"[WARN] the module :lib in app has no classes or compileKotlinJvm task, so the gate skips it."}, nil,
			harness.Lines(gradleCheckCall("app")))
	})

	t.Run("an Android module with no manifest", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, lib+" droid/app/src/main/kotlin/D.kt", "ANDROID_HOME="+androidSDK(t), "FAKE_ANDROID=:droid")
		gradleCheckRun(t, c, "kotlin check: a skipped Android module gives one warning only in a build with no manifest",
			got, 0, log,
			[]string{"[WARN] git lists no AndroidManifest.xml in app, so no gate compiles the Android code of :droid."},
			[]string{"AndroidManifest.xml in droid"}, harness.Lines(gradleCheckCall("app"), gradleCheckCall("droid")))
	})

	t.Run("a target that no gate compiles", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, lib, "FAKE_TARGETS=iosArm64, js")
		gradleCheckRun(t, c, "kotlin check: the targets that no gate compiles give one warning", got, 0, log,
			[]string{"[WARN] no gate compiles these targets of the module :lib in app: iosArm64, js."}, nil,
			harness.Lines(gradleCheckCall("app")))
	})

	t.Run("outside only", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, "usage_files=other/O.kt fl/android/app/src/F.kt")
		gradleCheckRun(t, c, "kotlin check: with no file in a run folder, the gate prints nothing", got, 0, log, nil, nil,
			"")
		harness.Check(t, "kotlin check: with no file in a run folder, the output is empty", log == "", log)
	})

	t.Run("debug", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, lib+" other/O.kt", "usage_debug=true")
		gradleCheckRun(t, c, "kotlin check: --debug prints one drop line for a file outside each run folder", got, 0, log,
			[]string{"drop other/O.kt: outside each run folder\n"}, []string{"drop app/"},
			harness.Lines(gradleCheckCall("app")))
	})

	t.Run("failed", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, lib, "FAKE_EXIT_GRADLEW=3")
		gradleCheckRun(t, c, "kotlin check: a failed compile prints the error line and exits with its code", got, 3, log,
			[]string{"[ERROR] ./gradlew bootstrapCheck failed in app with exit code 3."}, nil,
			harness.Lines(gradleCheckCall("app")))
	})
}
