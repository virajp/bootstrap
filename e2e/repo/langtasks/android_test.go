package langtasks

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/virajp/bootstrap/e2e/internal/harness"
)

// androidBuild gives the files of an Android Gradle build in <folder> ("."
// for the root), as path, content pairs: settings.gradle.kts, a module app/
// with the Android Gradle plugin, compileSdk and targetSdk 35, and its
// AndroidManifest.xml. <extra> is added to app/build.gradle.kts.
func androidBuild(folder, extra string) []string {
	p := func(name string) string {
		if folder == "." {
			return name
		}
		return folder + "/" + name
	}
	return []string{
		p("settings.gradle.kts"), "include(\":app\")\n",
		p("app/build.gradle.kts"), "plugins { id(\"com.android.application\")" + extra + " }\n" +
			"android {\n  compileSdk = 35\n  defaultConfig { targetSdk = 35 }\n}\n",
		p("app/src/main/AndroidManifest.xml"), "<manifest/>\n",
	}
}

// androidSDK makes an SDK folder with the platforms/ folder and the
// package.xml of each package of <installed>, and gives its path.
func androidSDK(t *testing.T, installed ...string) string {
	t.Helper()
	home := filepath.Join(harness.Dir(t), "sdk")
	if err := os.MkdirAll(filepath.Join(home, "platforms"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, pkg := range installed {
		harness.WriteFile(t, filepath.Join(home, filepath.FromSlash(pkg), "package.xml"), "<package/>\n")
	}
	return home
}

// androidImage is the emulator image of targetSdk 35 for this host.
func androidImage() string {
	abi := "x86_64"
	if runtime.GOARCH == "arm64" {
		abi = "arm64-v8a"
	}
	return "system-images/android-35/google_apis/" + abi
}

// allAndroidPackages are the packages of androidBuild.
func allAndroidPackages() []string {
	return []string{"platform-tools", "platforms/android-35", "emulator", androidImage()}
}

// newAndroid makes a consumer with the android tool, the files <files>, a
// fake gradlew in each folder of <gradlew> and the fake android CLI.
func newAndroid(t *testing.T, gradlew []string, files ...string) *Consumer {
	t.Helper()
	c := NewConsumer(t, []string{"android"}, files...)
	for _, folder := range gradlew {
		if folder == "." {
			c.FakeFile("gradlew")
		} else {
			c.FakeFile(folder + "/gradlew")
		}
	}
	return c
}

// TestAndroidSetup: setup:deps:10-android installs the SDK packages for each
// android run folder: the root fallback, the declared projects, --upgrade,
// a missing android CLI, a failed install, and the folders that it skips.
// The android tool has no workspace reader and no outdated report.
func TestAndroidSetup(t *testing.T) {
	t.Parallel()

	t.Run("root fallback", func(t *testing.T) {
		t.Parallel()
		c := newAndroid(t, []string{"."}, androidBuild(".", "")...)
		c.Fake("android")
		code, out := c.Run("setup:deps:10-android", "ANDROID_HOME="+androidSDK(t, allAndroidPackages()...))
		harness.Check(t, "android setup: the root fallback installs nothing when each package is installed",
			code == 0 && strings.Contains(out, "Installing the Android dependencies ...") &&
				strings.Contains(out, "in the root ...") && strings.Contains(out, "are installed") &&
				!strings.Contains(out, "[OK]") && c.CallLines() == "",
			fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})

	t.Run("declared projects", func(t *testing.T) {
		t.Parallel()
		files := append(androidBuild(".", ""), androidBuild("a", "")...)
		files = append(files, androidBuild("b", "")...)
		files = append(files,
			".config/bootstrap/tools.toml", "[tools.android]\nprojects = [\"a\", \"b\"]\n",
			".config/bootstrap/repo.toml", "[projects.a]\nfolder = \"a\"\n\n[projects.b]\nfolder = \"b\"\n")
		c := newAndroid(t, []string{".", "a", "b"}, files...)
		c.Fake("android")
		code, out := c.Run("setup:deps:10-android", "ANDROID_HOME="+androidSDK(t, allAndroidPackages()...))
		harness.Check(t, "android setup: the declared projects replace the root",
			code == 0 && strings.Contains(out, "in a ...") && strings.Contains(out, "in b ...") &&
				!strings.Contains(out, "in the root ..."),
			fmt.Sprintf("exit %d\n%s", code, out))
	})

	t.Run("declared project warning", func(t *testing.T) {
		t.Parallel()
		// The project c has no Gradle settings file in its folder or above it.
		files := append(androidBuild("a", ""), "c/README.md", "c\n",
			".config/bootstrap/tools.toml", "[tools.android]\nprojects = [\"a\", \"c\"]\n",
			".config/bootstrap/repo.toml", "[projects.a]\nfolder = \"a\"\n\n[projects.c]\nfolder = \"c\"\n")
		c := newAndroid(t, []string{"a"}, files...)
		c.Fake("android")
		code, out := c.Run("setup:deps:10-android", "ANDROID_HOME="+androidSDK(t, allAndroidPackages()...))
		header := strings.Index(out, "Installing the Android dependencies ...")
		warning := strings.Index(out, "[WARN] the project folder c of [tools.android] has no")
		harness.Check(t, "android setup: a declared project with no settings file gives one warning after the header",
			code == 0 && header >= 0 && warning > header && strings.Count(out, "[WARN]") == 1 &&
				strings.Contains(out, "in a ..."),
			fmt.Sprintf("exit %d\n%s", code, out))
	})

	t.Run("skipped folders", func(t *testing.T) {
		t.Parallel()
		// A plain JVM Gradle build (no AndroidManifest.xml) and the android/
		// folder of a Flutter project are not set up.
		files := []string{
			"jvm/settings.gradle.kts", "include(\":lib\")\n",
			"jvm/lib/build.gradle.kts", "plugins { id(\"com.android.library\") }\n",
			"pubspec.yaml", "name: app\nflutter:\n  uses-material-design: true\n",
		}
		files = append(files, androidBuild("android", "")...)
		c := newAndroid(t, []string{"jvm", "android"}, files...)
		c.Fake("android")
		code, out := c.Run("setup:deps:10-android", "ANDROID_HOME="+androidSDK(t))
		harness.Check(t, "android setup: a JVM build and the android/ folder of a Flutter project print nothing",
			code == 0 && out == "" && c.CallLines() == "", fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})

	t.Run("upgrade", func(t *testing.T) {
		t.Parallel()
		c := newAndroid(t, []string{"."}, androidBuild(".", "")...)
		c.Fake("android")
		code, out := c.Run("setup:deps:10-android", "usage_upgrade=true",
			"ANDROID_HOME="+androidSDK(t, allAndroidPackages()...))
		harness.Check(t, "android setup: --upgrade prints that the SDK packages have nothing to upgrade",
			code == 0 && strings.Contains(out, "Upgrading the Android dependencies ...") &&
				strings.Count(out, "have nothing to upgrade") == 1 && !strings.Contains(out, "Checking for outdated"),
			fmt.Sprintf("exit %d\n%s", code, out))
	})

	t.Run("missing tool", func(t *testing.T) {
		t.Parallel()
		files := append(androidBuild(".", ""), "mise.toml", "[tools]\nandroid-sdk = \"23\"\n")
		c := newAndroid(t, []string{"."}, files...)
		code, out := c.Run("setup:deps:10-android", "ANDROID_HOME="+androidSDK(t))
		harness.Check(t, "android setup: a declared android-sdk that mise cannot find stops the task with code 1",
			code == 1 && strings.Contains(out, "mise cannot find android"), fmt.Sprintf("exit %d\n%s", code, out))
	})

	t.Run("failed install", func(t *testing.T) {
		t.Parallel()
		c := newAndroid(t, []string{"."}, androidBuild(".", "")...)
		c.Fake("android")
		home := androidSDK(t, allAndroidPackages()[1:]...)
		code, out := c.Run("setup:deps:10-android", "ANDROID_HOME="+home, "FAKE_EXIT_ANDROID=3")
		harness.Check(t, "android setup: a failed install prints the error line and exits with its code",
			code == 3 && strings.Contains(out, "[ERROR] android sdk install platform-tools failed in the root with exit code 3.") &&
				c.CallLines() == ".: android sdk install platform-tools\n",
			fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})
}

// TestAndroidLint: code:lint:10-android maps each file to the nearest
// android run folder, and a file outside each run folder is not checked.
func TestAndroidLint(t *testing.T) {
	t.Parallel()
	layout := func(t *testing.T) *Consumer {
		files := append(androidBuild("app1", ""), androidBuild("app2", "")...)
		files = append(files,
			"jvm/settings.gradle.kts", "include(\":lib\")\n",
			"jvm/lib/build.gradle.kts", "plugins { kotlin(\"jvm\") }\n",
			"jvm/lib/src/main/kotlin/B.kt", "class B\n",
			"app1/app/src/main/kotlin/A.kt", "class A\n",
			"other/src/main/kotlin/C.kt", "class C\n",
			"pubspec.yaml", "name: app\nflutter:\n  uses-material-design: true\n",
			"android/app/src/main/kotlin/D.kt", "class D\n")
		files = append(files, androidBuild("android", "")...)
		return newAndroid(t, []string{"app1", "app2", "jvm", "android"}, files...)
	}
	lintCalls := func(c *Consumer) []string {
		var dirs []string
		for _, call := range c.Calls() {
			if call.Name == "gradlew" && len(call.Args) > 0 && call.Args[len(call.Args)-1] == ":bootstrapLint" {
				dirs = append(dirs, call.Dir)
			}
		}
		return dirs
	}

	t.Run("file mapping", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		code, out := c.Run("code:lint:10-android", "ANDROID_HOME="+androidSDK(t),
			"usage_files=app1/app/src/main/kotlin/A.kt jvm/lib/src/main/kotlin/B.kt other/src/main/kotlin/C.kt android/app/src/main/kotlin/D.kt")
		dirs := lintCalls(c)
		harness.Check(t, "android lint: a file inside a run folder is linted there, a file outside each run folder is not",
			code == 0 && strings.Contains(out, "Linting with Android lint ...") &&
				fmt.Sprint(dirs) == "[android app1]",
			fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})

	t.Run("outside only", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		code, out := c.Run("code:lint:10-android", "ANDROID_HOME="+androidSDK(t),
			"usage_files=other/src/main/kotlin/C.kt jvm/lib/src/main/kotlin/B.kt")
		harness.Check(t, "android lint: only files outside each run folder print nothing",
			code == 0 && out == "" && c.CallLines() == "", fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})

	t.Run("debug drop", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		code, out := c.Run("code:lint:10-android", "ANDROID_HOME="+androidSDK(t), "usage_debug=true",
			"usage_files=app1/app/src/main/kotlin/A.kt other/src/main/kotlin/C.kt")
		harness.Check(t, "android lint: --debug prints one drop line for a file outside each run folder",
			code == 0 && strings.Count(out, "drop other/src/main/kotlin/C.kt: outside each run folder\n") == 1 &&
				!strings.Contains(out, "drop app1/") && fmt.Sprint(lintCalls(c)) == "[app1]",
			fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})

	t.Run("failed lint", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		code, out := c.Run("code:lint:10-android", "ANDROID_HOME="+androidSDK(t), "FAKE_EXIT_GRADLEW=2",
			"usage_files=app1/app/src/main/kotlin/A.kt")
		harness.Check(t, "android lint: a failed lint prints the error line and exits with its code",
			code == 2 && strings.Contains(out, "[ERROR] ./gradlew lint failed in app1 with exit code 2."),
			fmt.Sprintf("exit %d\n%s", code, out))
	})
}

// TestAndroidCheck: code:check:10-android compiles the Android modules of the
// changed files in each android run folder.
func TestAndroidCheck(t *testing.T) {
	t.Parallel()
	const header = "Checking the types with Gradle ..."
	const task = "code:check:10-android"
	layout := func(t *testing.T, extra ...string) *Consumer {
		files := append(androidBuild("app1", ""), androidBuild("bare", "")...)
		files = append(files, androidBuild("android", "")...)
		files = append(files,
			"app1/app/src/main/kotlin/A.kt", "class A\n",
			"app1/lib/build.gradle.kts", "plugins { id(\"com.android.library\") }\n",
			"app1/lib/src/main/res/values/s.xml", "<resources/>\n",
			"bare/app/src/main/kotlin/B.kt", "class B\n",
			"pubspec.yaml", "name: app\nflutter:\n  uses-material-design: true\n",
			"android/app/src/main/kotlin/D.kt", "class D\n",
			"jvm/settings.gradle.kts", "include(\":lib\")\n",
			"jvm/lib/src/main/kotlin/J.kt", "class J\n")
		c := NewConsumer(t, []string{"android"}, append(files, extra...)...)
		for _, rel := range []string{"app1/gradlew", "android/gradlew", "jvm/gradlew"} {
			gradleCheckFake(t, c, rel)
		}
		return c
	}
	app := "usage_files=app1/app/src/main/kotlin/A.kt"

	t.Run("modules", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, app+" app1/lib/src/main/res/values/s.xml android/app/src/main/kotlin/D.kt "+
			"jvm/lib/src/main/kotlin/J.kt", "ANDROID_HOME="+androidSDK(t))
		gradleCheckRun(t, c, "android check: only the modules of the files are compiled, with their tests", got, 0, log,
			[]string{header, "Compiling the Android modules in android ...", "env modules=app tests=true\n",
				"Compiling the Android modules in app1 ...", "env modules=app,lib tests=true\n", "init script found",
				"multiplatform plugin found", "multiplatform task found"},
			[]string{"in jvm"}, harness.Lines(gradleCheckCall("android"), gradleCheckCall("app1")))
	})

	t.Run("whole build", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, app+" app1/settings.gradle.kts", "ANDROID_HOME="+androidSDK(t))
		gradleCheckRun(t, c, "android check: a settings file is for the whole build, so each module is compiled", got, 0,
			log, []string{"env modules= tests=true\n"}, nil, harness.Lines(gradleCheckCall("app1")))
	})

	t.Run("check_tests = false", func(t *testing.T) {
		t.Parallel()
		c := layout(t, ".config/bootstrap/tools.toml", "[tools.android]\ncheck_tests = false\n")
		got, log := c.Run(task, app, "ANDROID_HOME="+androidSDK(t))
		gradleCheckRun(t, c, "android check: check_tests = false leaves the tests out", got, 0, log,
			[]string{"env modules=app tests=false\n"}, nil, harness.Lines(gradleCheckCall("app1")))
	})

	t.Run("no Android SDK", func(t *testing.T) {
		t.Parallel()
		for name, home := range map[string]string{"no ANDROID_HOME": "", "no platforms folder": harness.Dir(t)} {
			c := layout(t)
			got, log := c.Run(task, app, "ANDROID_HOME="+home)
			gradleCheckRun(t, c, "android check: with "+name+", the build is skipped with one warning", got, 0, log,
				[]string{header, "[WARN] ANDROID_HOME names no Android SDK with a platforms folder, so the gate skips the " +
					"Android build in app1."}, nil, "")
		}
	})

	t.Run("no gradlew", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, "usage_files=bare/app/src/main/kotlin/B.kt", "ANDROID_HOME="+androidSDK(t))
		gradleCheckRun(t, c, "android check: a file of a build with no gradlew gives the header and the warning", got, 0,
			log, []string{header + "\n[WARN] bare/gradlew is missing or not executable, so the task skips bare."}, nil, "")
	})

	t.Run("a module with no task", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, app, "ANDROID_HOME="+androidSDK(t), "FAKE_NO_TASK=:app")
		gradleCheckRun(t, c, "android check: a module with no compile task gives one warning", got, 0, log,
			[]string{"[WARN] the module :app in app1 has no compileDebugSources or compileAndroidMain task, so the gate skips it."}, nil,
			harness.Lines(gradleCheckCall("app1")))
	})

	t.Run("debug", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, app+" jvm/lib/src/main/kotlin/J.kt", "usage_debug=true", "ANDROID_HOME="+androidSDK(t))
		gradleCheckRun(t, c, "android check: --debug prints one drop line for a file outside each run folder", got, 0,
			log, []string{"drop jvm/lib/src/main/kotlin/J.kt: outside each run folder\n"}, []string{"drop app1/"},
			harness.Lines(gradleCheckCall("app1")))
	})

	t.Run("outside only", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, "usage_files=jvm/lib/src/main/kotlin/J.kt", "ANDROID_HOME=")
		harness.Check(t, "android check: only files outside each android run folder print nothing",
			got == 0 && log == "" && c.CallLines() == "", fmt.Sprintf("exit %d\n%s\n%s", got, log, c.CallLines()))
	})

	t.Run("failed", func(t *testing.T) {
		t.Parallel()
		c := layout(t)
		got, log := c.Run(task, app, "ANDROID_HOME="+androidSDK(t), "FAKE_EXIT_GRADLEW=2")
		gradleCheckRun(t, c, "android check: a failed compile prints the error line and exits with its code", got, 2, log,
			[]string{"[ERROR] ./gradlew bootstrapCheck failed in app1 with exit code 2."}, nil,
			harness.Lines(gradleCheckCall("app1")))
	})
}

// TestAndroidTests: test:e2e:40-android and test:golden:40-android run in
// each android run folder that has the tests, and --record records, then
// verifies.
func TestAndroidTests(t *testing.T) {
	t.Parallel()

	t.Run("e2e", func(t *testing.T) {
		t.Parallel()
		files := append(androidBuild("a", ""), androidBuild("b", "")...)
		files = append(files, "a/app/src/androidTest/kotlin/T.kt", "class T\n")
		c := newAndroid(t, []string{"a", "b"}, files...)
		code, out := c.Run("test:e2e:40-android", "ANDROID_HOME="+androidSDK(t))
		harness.Check(t, "android e2e: only the run folder with src/androidTest runs its tests",
			code == 0 && c.CallLines() == "a: gradlew e2eDebugAndroidTest\n",
			fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})

	t.Run("golden verify", func(t *testing.T) {
		t.Parallel()
		files := append(androidBuild(".", "; id(\"io.github.takahirom.roborazzi\")"), androidBuild("b", "")...)
		c := newAndroid(t, []string{".", "b"}, files...)
		code, out := c.Run("test:golden:40-android")
		harness.Check(t, "android golden: verify runs in the run folder with the plugin",
			code == 0 && c.CallLines() == ".: gradlew verifyRoborazziDebug\n",
			fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})

	t.Run("golden record", func(t *testing.T) {
		t.Parallel()
		c := newAndroid(t, []string{"."}, androidBuild(".", "; id(\"app.cash.paparazzi\")")...)
		code, out := c.Run("test:golden:40-android", "usage_record=true")
		harness.Check(t, "android golden: --record records, then verifies",
			code == 0 && c.CallLines() == ".: gradlew recordPaparazziDebug\n.: gradlew verifyPaparazziDebug\n",
			fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})

	t.Run("golden failed", func(t *testing.T) {
		t.Parallel()
		c := newAndroid(t, []string{"."}, androidBuild(".", "; id(\"app.cash.paparazzi\")")...)
		code, out := c.Run("test:golden:40-android", "usage_record=true", "FAKE_EXIT_GRADLEW=4")
		harness.Check(t, "android golden: a failed record prints the error line, exits with its code and does not verify",
			code == 4 && strings.Contains(out, "[ERROR] ./gradlew recordPaparazziDebug failed in the root with exit code 4.") &&
				c.CallLines() == ".: gradlew recordPaparazziDebug\n",
			fmt.Sprintf("exit %d\n%s\n%s", code, out, c.CallLines()))
	})
}
