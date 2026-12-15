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

// swiftFlutter is a Flutter project with an ios/ Xcode project; the swift
// tasks skip it, and the swift gates check its files.
var swiftFlutter = []string{
	"mobile/pubspec.yaml", "name: mobile\ndependencies:\n  flutter:\n    sdk: flutter\n",
	"mobile/ios/Runner.xcodeproj/project.pbxproj", "x\n",
}

// swiftNoManifest is the warning of a declared project d with no manifest.
const swiftNoManifest = "the project folder d of [tools.swift] has no Package.swift or *.xcodeproj, so the task skips it."

// skipSwift skips a case on a host that is not macOS: the swift tasks print
// nothing there.
func skipSwift(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("the swift tasks run on macOS only")
	}
}

// failOn writes the fake command <name>, which logs its call as Fake does,
// then exits with <code> when its arguments, joined with spaces, contain
// <part>, else with 0.
func failOn(c *Consumer, name, part string, code int) {
	c.T.Helper()
	logger := filepath.Join(c.Bin, "."+name+"-log")
	if err := os.WriteFile(logger, []byte(fakeScript(name)), 0o755); err != nil {
		c.T.Fatal(err)
	}
	script := fmt.Sprintf(`#!/bin/sh
FAKE_EXIT_%s=0 %s "$@"
case " $* " in *%s*) exit %d ;; esac
exit 0
`, strings.ToUpper(name), quote(logger), quote(part), code)
	if err := os.WriteFile(filepath.Join(c.Bin, name), []byte(script), 0o755); err != nil {
		c.T.Fatal(err)
	}
}

// plainLog drops the separator lines of the headers from <log>.
func plainLog(log string) string {
	var b strings.Builder
	for _, line := range strings.SplitAfter(log, "\n") {
		if line != "" && strings.Trim(line, "─⋆⋅☆ \n") == "" {
			continue
		}
		b.WriteString(line)
	}
	return b.String()
}

func swiftCheck(t *testing.T, name string, got int, log string, wantCode int, wantLog string, c *Consumer,
	wantCalls string) {
	t.Helper()
	log = plainLog(log)
	calls := c.CallLines()
	harness.Check(t, "swift: "+name, got == wantCode && log == wantLog && calls == wantCalls,
		fmt.Sprintf("exit %d (want %d)\n--- output\n%s--- want\n%s--- calls\n%s--- want\n%s", got, wantCode, log,
			wantLog, calls, wantCalls))
}

// TestSwiftSetup: setup:deps:60-swift runs in each run folder of the swift
// tool, with the outdated report of each SwiftPM package as a warning only.
func TestSwiftSetup(t *testing.T) {
	skipSwift(t)
	resolveXcode := "xcodebuild -resolvePackageDependencies -project App.xcodeproj -clonedSourcePackagesDirPath .build/SourcePackages"

	t.Run("root fallback", func(t *testing.T) {
		t.Parallel()
		files := append([]string{
			"Package.swift", "// root\n",
			"pkg/Package.swift", "// pkg\n",
			"apps/App/App.xcodeproj/project.pbxproj", "x\n",
		}, swiftFlutter...)
		c := NewConsumer(t, []string{"swift"}, files...)
		c.Fake("swift", "xcodebuild")
		got, log := c.Run("setup:deps:60-swift", "NO_COLOR=1")
		swiftCheck(t, "the root fallback finds a package and an Xcode project below the root, and skips a Flutter ios/",
			got, log, 0, harness.Lines(
				"Installing the Swift dependencies ...",
				"in the root ...",
				"Checking for outdated Swift dependencies in the root ...",
				"in apps/App ...",
				"in pkg ...",
				"Checking for outdated Swift dependencies in pkg ...",
			), c, harness.Lines(
				".: xcodebuild -version",
				".: swift package resolve --force-resolved-versions",
				".: swift package update --dry-run",
				"apps/App: "+resolveXcode+" -onlyUsePackageVersionsFromResolvedFile",
				"pkg: swift package resolve --force-resolved-versions",
				"pkg: swift package update --dry-run",
			))
	})

	t.Run("declared projects", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"swift"},
			"Package.swift", "// root, not declared\n",
			"a/Package.swift", "// a\n",
			"b/App.xcodeproj/project.pbxproj", "x\n",
			"c/Package.swift", "// c, not declared\n",
			"d/README.md", "no Swift manifest\n",
			".config/bootstrap/tools.toml", "[tools.swift]\nprojects = [\"a\", \"b\", \"d\"]\n",
			".config/bootstrap/repo.toml",
			"[projects.a]\nfolder = \"a\"\n\n[projects.b]\nfolder = \"b\"\n\n[projects.d]\nfolder = \"d\"\n",
		)
		c.Fake("swift", "xcodebuild")
		got, log := c.Run("setup:deps:60-swift", "NO_COLOR=1")
		swiftCheck(t, "two declared projects: only those folders, not the root; a project with no manifest is a warning after the header",
			got, log, 0, harness.Lines(
				"Installing the Swift dependencies ...",
				"[WARN] "+swiftNoManifest,
				"in a ...",
				"Checking for outdated Swift dependencies in a ...",
				"in b ...",
			), c, harness.Lines(
				".: xcodebuild -version",
				"a: swift package resolve --force-resolved-versions",
				"a: swift package update --dry-run",
				"b: "+resolveXcode+" -onlyUsePackageVersionsFromResolvedFile",
			))
	})

	t.Run("upgrade", func(t *testing.T) {
		t.Parallel()
		resolved := "App.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved"
		c := NewConsumer(t, []string{"swift"},
			"Package.swift", "// root\n",
			"App.xcodeproj/project.pbxproj", "x\n",
			resolved, "{}\n",
		)
		c.Fake("swift", "xcodebuild")
		got, log := c.Run("setup:deps:60-swift", "NO_COLOR=1", "usage_upgrade=true")
		_, err := os.Stat(filepath.Join(c.Root, resolved))
		swiftCheck(t, "--upgrade updates within the ranges: swift package update, and xcodebuild without the Xcode Package.resolved",
			got, log, 0, harness.Lines(
				"Upgrading the Swift dependencies ...",
				"in the root ...",
				"Checking for outdated Swift dependencies in the root ...",
			), c, harness.Lines(
				".: xcodebuild -version",
				".: swift package update",
				".: "+resolveXcode,
				".: swift package update --dry-run",
			))
		harness.Check(t, "swift: --upgrade deletes the Xcode Package.resolved before a resolve that passes",
			os.IsNotExist(err), fmt.Sprint(err))
	})

	t.Run("upgrade failure", func(t *testing.T) {
		t.Parallel()
		resolved := "App.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved"
		c := NewConsumer(t, []string{"swift"},
			"App.xcodeproj/project.pbxproj", "x\n",
			resolved, "{\"old\": true}\n",
		)
		c.Fake("swift")
		failOn(c, "xcodebuild", "-resolvePackageDependencies", 4)
		got, log := c.Run("setup:deps:60-swift", "NO_COLOR=1", "usage_upgrade=true")
		swiftCheck(t, "--upgrade with a failed xcodebuild: the error line and its code", got, log, 4, harness.Lines(
			"Upgrading the Swift dependencies ...",
			"in the root ...",
			"[ERROR] "+resolveXcode+" failed in the root with exit code 4.",
		), c, harness.Lines(
			".: xcodebuild -version",
			".: "+resolveXcode,
		))
		harness.Check(t, "swift: a failed --upgrade puts the old Xcode Package.resolved back",
			harness.ReadFile(filepath.Join(c.Root, resolved)) == "{\"old\": true}\n", "")
	})

	t.Run("report warning", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"swift"}, "Package.swift", "// root\n")
		failOn(c, "swift", "--dry-run", 1)
		got, log := c.Run("setup:deps:60-swift", "NO_COLOR=1")
		swiftCheck(t, "a report that exits 1 is one warning line, and the task exits 0", got, log, 0, harness.Lines(
			"Installing the Swift dependencies ...",
			"in the root ...",
			"Checking for outdated Swift dependencies in the root ...",
			"[WARN] swift package update --dry-run failed in the root with exit code 1.",
		), c, harness.Lines(
			".: swift --version",
			".: swift package resolve --force-resolved-versions",
			".: swift package update --dry-run",
		))
	})

	t.Run("missing tool", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"swift"}, "Package.swift", "// root\n")
		c.Fake("swift")
		got, log := c.Run("setup:deps:60-swift", "NO_COLOR=1", "FAKE_EXIT_SWIFT=1")
		swiftCheck(t, "no working swift stops the task with exit 1", got, log, 1, harness.Lines(
			"Installing the Swift dependencies ...",
			"[ERROR] swift is not available. Install the Command Line Tools: xcode-select --install",
		), c, harness.Lines(".: swift --version"))
	})

	t.Run("failed install", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"swift"}, "pkg/Package.swift", "// pkg\n")
		failOn(c, "swift", "resolve", 3)
		got, log := c.Run("setup:deps:60-swift", "NO_COLOR=1")
		swiftCheck(t, "a failed install: the error line with the folder, and the code of the tool", got, log, 3,
			harness.Lines(
				"Installing the Swift dependencies ...",
				"in pkg ...",
				"[ERROR] swift package resolve --force-resolved-versions failed in pkg with exit code 3.",
			), c, harness.Lines(
				".: swift --version",
				"pkg: swift package resolve --force-resolved-versions",
			))
	})

	t.Run("no project", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"swift"}, swiftFlutter...)
		c.Fake("swift", "xcodebuild")
		got, log := c.Run("setup:deps:60-swift", "NO_COLOR=1")
		swiftCheck(t, "only a Flutter ios/ project: the task prints nothing", got, log, 0, "", c, "")
	})
}

// TestSwiftGates: the swift gates check each file inside a run folder of the
// swift tool, in that folder, and skip a file outside each run folder.
func TestSwiftGates(t *testing.T) {
	skipSwift(t)
	files := append([]string{
		"pkg/Package.swift", "// pkg\n",
		"pkg/Sources/A.swift", "let a = 1\n",
		"other/B.swift", "let b = 1\n",
		"mobile/ios/Runner/C.swift", "let c = 1\n",
	}, swiftFlutter...)

	t.Run("swiftlint", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"swift"}, files...)
		c.Fake("swiftlint")
		got, log := c.Run("code:lint:80-swiftlint", "NO_COLOR=1", "usage_all=true")
		config := filepath.Join(c.Root, ".config", "swiftlint.yml")
		swiftCheck(t, "swiftlint: a file inside a run folder (also a Flutter ios/), not a file outside each one",
			got, log, 0, harness.Lines("Linting with SwiftLint ...", "in mobile/ios ...", "in pkg ..."), c,
			harness.Lines(
				"mobile/ios: swiftlint lint --strict --quiet --config "+config+" ./Runner/C.swift",
				"pkg: swiftlint lint --strict --quiet --config "+config+" ./Package.swift ./Sources/A.swift",
			))
	})

	t.Run("swiftlint failure", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"swift"}, files...)
		c.Fake("swiftlint")
		got, log := c.Run("code:lint:80-swiftlint", "NO_COLOR=1", "FAKE_EXIT_SWIFTLINT=2", "usage_files=pkg/Sources/A.swift")
		swiftCheck(t, "swiftlint: a failure gives the error line and the code of xargs", got, log, 1,
			harness.Lines("Linting with SwiftLint ...", "in pkg ...",
				"[ERROR] swiftlint lint failed in pkg with exit code 1."), c,
			harness.Lines("pkg: swiftlint lint --strict --quiet --config "+filepath.Join(c.Root, ".config",
				"swiftlint.yml")+" ./Sources/A.swift"))
	})

	t.Run("swiftlint outside", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"swift"}, files...)
		c.Fake("swiftlint")
		got, log := c.Run("code:lint:80-swiftlint", "NO_COLOR=1", "usage_files=other/B.swift")
		swiftCheck(t, "swiftlint: only a file outside each run folder: the gate prints nothing", got, log, 0, "", c, "")
	})

	for _, task := range []string{"code:lint:80-swiftlint", "code:format:50-swift-format"} {
		t.Run(task+" debug", func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"swift"}, files...)
			c.Fake("swift", "swiftlint")
			got, log := c.Run(task, "NO_COLOR=1", "usage_debug=true", "usage_files=other/B.swift pkg/Sources/A.swift")
			harness.Check(t, "swift: "+task+" --debug prints one line for a file outside each run folder",
				got == 0 && strings.Contains(log, "drop other/B.swift: outside each run folder\n") &&
					!strings.Contains(log, "drop pkg/Sources/A.swift"), fmt.Sprintf("exit %d\n%s", got, log))
		})
	}

	t.Run("leading dash", func(t *testing.T) {
		t.Parallel()
		c := NewConsumer(t, []string{"swift"}, append(files, "pkg/--x.swift", "let x = 1\n")...)
		c.Fake("swift", "swiftlint")
		lint, lintLog := c.Run("code:lint:80-swiftlint", "NO_COLOR=1", "usage_files=pkg/--x.swift")
		format, formatLog := c.Run("code:format:50-swift-format", "NO_COLOR=1", "usage_files=pkg/--x.swift")
		lintConfig := filepath.Join(c.Root, ".config", "swiftlint.yml")
		formatConfig := filepath.Join(c.Root, ".config", "swift-format.json")
		want := harness.Lines(
			"pkg: swiftlint lint --strict --quiet --config "+lintConfig+" ./--x.swift",
			".: swift format --version",
			"pkg: swift format lint --strict --parallel --configuration "+formatConfig+" ./--x.swift",
		)
		harness.Check(t, "swift: the gates give a file of the run folder as ./<path>, so a name that starts with - is no option",
			lint == 0 && format == 0 && c.CallLines() == want,
			fmt.Sprintf("exit %d, %d\n%s%s--- calls\n%s--- want\n%s", lint, format, lintLog, formatLog, c.CallLines(), want))
	})

	for _, fix := range []bool{false, true} {
		name := "swift-format check"
		header := "Checking the format with swift-format ..."
		command := "swift format lint --strict --parallel --configuration "
		if fix {
			name = "swift-format fix"
			header = "Formatting with swift-format ..."
			command = "swift format format --in-place --parallel --configuration "
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"swift"}, files...)
			c.Fake("swift")
			got, log := c.Run("code:format:50-swift-format", "NO_COLOR=1", "usage_all=true",
				fmt.Sprintf("usage_fix=%t", fix))
			config := filepath.Join(c.Root, ".config", "swift-format.json")
			swiftCheck(t, name+": a file inside a run folder, not a file outside each one", got, log, 0,
				harness.Lines(header, "in mobile/ios ...", "in pkg ..."), c, harness.Lines(
					".: swift format --version",
					"mobile/ios: "+command+config+" ./Runner/C.swift",
					"pkg: "+command+config+" ./Package.swift ./Sources/A.swift",
				))
		})
	}
}

// TestSwiftCheck: code:check:60-swift compiles each run folder of the swift
// tool that holds a file of the list, with xcodebuild for an Xcode project,
// else with swift build.
func TestSwiftCheck(t *testing.T) {
	skipSwift(t)
	const header = "Checking the types with swift ..."
	const hint = "[INFO] If the scheme has no tests, or this Mac has no XCTest (only the Command Line Tools), set" +
		" check_tests = false in [tools.swift] of .config/bootstrap/tools.toml"
	build := func(dir, action, scheme, platform string) string {
		return dir + ": xcodebuild " + action + " -project App.xcodeproj -scheme " + scheme +
			" -destination generic/platform=" + platform + " -derivedDataPath .build/DerivedData" +
			" -clonedSourcePackagesDirPath .build/SourcePackages -onlyUsePackageVersionsFromResolvedFile -quiet" +
			" CODE_SIGNING_ALLOWED=NO"
	}
	pkg := []string{"pkg/Package.swift", "// pkg\n", "pkg/Sources/A.swift", "let a = 1\n"}
	app := []string{"app/App.xcodeproj/project.pbxproj", "x\n", "app/App/B.swift", "let b = 1\n"}
	noTests := []string{".config/bootstrap/tools.toml", "[tools.swift]\ncheck_tests = false\n"}
	join := func(lists ...[]string) []string {
		var all []string
		for _, list := range lists {
			all = append(all, list...)
		}
		return all
	}
	const swiftVersion, xcodeVersion = ".: swift --version", ".: xcodebuild -version"

	for _, tc := range []struct {
		name  string
		files []string
		env   []string
		code  int
		log   []string
		calls []string
	}{
		{name: "a package and an Xcode project, each with its tests", files: join(pkg, app),
			log: []string{header, "in app ...", "in pkg ..."},
			calls: []string{swiftVersion, xcodeVersion, build("app", "build-for-testing", "App", "iOS Simulator"),
				"pkg: swift build --build-tests --force-resolved-versions"}},
		{name: "a package alone needs no xcodebuild", files: pkg, env: []string{"XCODE_VERSION=1.0"},
			log:   []string{header, "in pkg ..."},
			calls: []string{swiftVersion, "pkg: swift build --build-tests --force-resolved-versions"}},
		{name: "only the run folder of a given file", files: join(pkg, app),
			env: []string{"usage_all=", "usage_files=pkg/Sources/A.swift"}, log: []string{header, "in pkg ..."},
			calls: []string{swiftVersion, "pkg: swift build --build-tests --force-resolved-versions"}},
		{name: "a package and an Xcode project in one folder: xcodebuild only",
			files: []string{"Package.swift", "// root\n", "App.xcodeproj/project.pbxproj", "x\n"},
			log:   []string{header, "in the root ..."},
			calls: []string{swiftVersion, xcodeVersion, build(".", "build-for-testing", "App", "iOS Simulator")}},
		{name: "check_tests = false leaves the tests out", files: join(pkg, app, noTests),
			log: []string{header, "in app ...", "in pkg ..."},
			calls: []string{swiftVersion, xcodeVersion, build("app", "build", "App", "iOS Simulator"),
				"pkg: swift build --force-resolved-versions"}},
		{name: "XCODE_SCHEME and a right XCODE_VERSION", files: app,
			env: []string{"XCODE_SCHEME=Other", "XCODE_VERSION=26.0"}, log: []string{header, "in app ..."},
			calls: []string{swiftVersion, xcodeVersion, build("app", "build-for-testing", "Other", "iOS Simulator")}},
		{name: "SIMULATOR_PLATFORM iOS", files: app, env: []string{"SIMULATOR_PLATFORM=iOS"},
			log:   []string{header, "in app ..."},
			calls: []string{swiftVersion, xcodeVersion, build("app", "build-for-testing", "App", "iOS Simulator")}},
		{name: "SIMULATOR_PLATFORM macOS", files: app, env: []string{"SIMULATOR_PLATFORM=macOS"},
			log:   []string{header, "in app ..."},
			calls: []string{swiftVersion, xcodeVersion, build("app", "build-for-testing", "App", "macOS")}},
		{name: "SIMULATOR_PLATFORM tvOS Simulator", files: app, env: []string{"SIMULATOR_PLATFORM=tvOS Simulator"},
			log:   []string{header, "in app ..."},
			calls: []string{swiftVersion, xcodeVersion, build("app", "build-for-testing", "App", "tvOS Simulator")}},
		{name: "a wrong XCODE_VERSION stops the gate before a build", files: join(pkg, app),
			env: []string{"XCODE_VERSION=25.1"}, code: 1,
			log: []string{header,
				"[ERROR] code:check:60-swift: this repository needs Xcode 25.1, but Xcode 26.0 is selected",
				"[INFO] Select Xcode 25.1 with xcode-select -s, or set DEVELOPER_DIR to it"},
			calls: []string{swiftVersion, xcodeVersion}},
		{name: "the ios/ folder of a Flutter project is skipped",
			files: append([]string{"mobile/ios/Runner/C.swift", "let c = 1\n"}, swiftFlutter...),
			calls: []string{swiftVersion}},
		{name: "no swift: the gate prints nothing", files: join(pkg, app), env: []string{"FAKE_EXIT_SWIFT=1"},
			calls: []string{swiftVersion}},
		{name: "no full Xcode: one error line", files: app, env: []string{"FAKE_EXIT_XCODEBUILD=1"}, code: 1,
			log: []string{header, "[ERROR] code:check:60-swift: no Xcode is selected - xcodebuild -version failed." +
				" Install Xcode, then run: sudo xcode-select -s /Applications/Xcode.app"},
			calls: []string{swiftVersion, xcodeVersion}},
		{name: "two Xcode projects in one folder", files: join(app, []string{"app/Two.xcodeproj/project.pbxproj", "x\n"}),
			code: 1, log: []string{header, "[ERROR] code:check:60-swift: app has more than one *.xcodeproj:" +
				" app/App.xcodeproj app/Two.xcodeproj", "[INFO] Keep one project in app"},
			calls: []string{swiftVersion}},
		{name: "--debug prints one line for a file outside each run folder",
			files: join(pkg, []string{"other/B.swift", "let b = 1\n"}),
			env:   []string{"usage_all=", "usage_debug=true", "usage_files=other/B.swift pkg/Sources/A.swift"},
			log:   []string{"drop other/B.swift: outside each run folder", header, "in pkg ..."},
			calls: []string{swiftVersion, "pkg: swift build --build-tests --force-resolved-versions"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"swift"}, tc.files...)
			c.Fake("swift", "xcodebuild")
			// The fake swift prints nothing; the version of xcodebuild is
			// captured, and the output of its build is dropped here.
			const version = "Xcode 26.0"
			got, log := c.Run("code:check:60-swift", append([]string{"NO_COLOR=1", "usage_all=true", "XCODE_VERSION=",
				"XCODE_SCHEME=", "SIMULATOR_PLATFORM=", "FAKE_STDOUT_XCODEBUILD=" + version}, tc.env...)...)
			log = strings.ReplaceAll(log, version+"\n", "")
			want := ""
			if len(tc.log) > 0 {
				want = harness.Lines(tc.log...)
			}
			swiftCheck(t, "check: "+tc.name, got, log, tc.code, want, c, harness.Lines(tc.calls...))
		})
	}

	for _, tc := range []struct {
		name, fake, part, label, dir string
		files                        []string
		hint                         bool
		calls                        []string
	}{
		{name: "a failed swift build with the tests", fake: "swift", part: "build", dir: "pkg", files: pkg, hint: true,
			label: "swift build --build-tests --force-resolved-versions",
			calls: []string{swiftVersion, "pkg: swift build --build-tests --force-resolved-versions"}},
		{name: "a failed swift build without the tests", fake: "swift", part: "build", dir: "pkg",
			files: join(pkg, noTests), label: "swift build --force-resolved-versions",
			calls: []string{swiftVersion, "pkg: swift build --force-resolved-versions"}},
		{name: "a failed build-for-testing, with no second build", fake: "xcodebuild", part: "build-for-testing",
			dir: "app", files: app, hint: true, label: "xcodebuild build-for-testing",
			calls: []string{swiftVersion, xcodeVersion, build("app", "build-for-testing", "App", "iOS Simulator")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := NewConsumer(t, []string{"swift"}, tc.files...)
			c.Fake("swift", "xcodebuild")
			failOn(c, tc.fake, tc.part, 65)
			got, log := c.Run("code:check:60-swift", "NO_COLOR=1", "usage_all=true", "XCODE_VERSION=", "XCODE_SCHEME=",
				"SIMULATOR_PLATFORM=")
			want := []string{header, "in " + tc.dir + " ...",
				"[ERROR] " + tc.label + " failed in " + tc.dir + " with exit code 65."}
			if tc.hint {
				want = append(want, hint)
			}
			swiftCheck(t, "check: "+tc.name, got, log, 65, harness.Lines(want...), c, harness.Lines(tc.calls...))
		})
	}
}

// TestSwiftGolden: test:golden:40-swift runs once in each run folder with an
// Xcode project that has the snapshot target, and skips a Flutter ios/.
func TestSwiftGolden(t *testing.T) {
	skipSwift(t)
	t.Parallel()
	files := append([]string{
		"apps/A/A.xcodeproj/project.pbxproj", "x\n",
		"apps/B/B.xcodeproj/project.pbxproj", "x\n",
		"pkg/Package.swift", "// pkg, no Xcode project\n",
	}, swiftFlutter...)
	c := NewConsumer(t, []string{"swift"}, files...)
	c.Fake("xcodebuild")
	got, log := c.Run("test:golden:40-swift", "NO_COLOR=1", "usage_record=true", "SIMULATOR_PLATFORM=macOS",
		"XCODE_VERSION=", "XCODE_SCHEME=", "XCODE_SNAPSHOT_TARGET=",
		"FAKE_STDOUT_XCODEBUILD=Xcode 26.0\n    Targets:\n        SnapshotTests\n")
	test := func(dir, project string) string {
		return dir + ": xcodebuild test -project " + project + ".xcodeproj -scheme " + project +
			" -destination platform=macOS -only-testing:SnapshotTests -derivedDataPath .build/DerivedData" +
			" -clonedSourcePackagesDirPath .build/SourcePackages -onlyUsePackageVersionsFromResolvedFile" +
			" -resultBundlePath .build/golden.xcresult -collect-test-diagnostics never"
	}
	out := harness.FlattenLog(log)
	want := []string{"Recording and comparing the Swift goldens ...", "Recording the goldens in apps/A ...",
		"Comparing the goldens in apps/A ...", "Recording the goldens in apps/B ...", "Comparing the goldens in apps/B ..."}
	ok := got == 0
	for _, line := range want {
		ok = ok && strings.Contains(log, line)
	}
	calls := c.CallLines()
	wantCalls := harness.Lines(".: xcodebuild -version", "apps/A: xcodebuild -list -project A.xcodeproj",
		"apps/B: xcodebuild -list -project B.xcodeproj", test("apps/A", "A"), test("apps/A", "A"),
		test("apps/B", "B"), test("apps/B", "B"))
	harness.Check(t, "swift: test:golden --record records, then compares, in each Xcode run folder; a Flutter ios/ is skipped",
		ok && calls == wantCalls, fmt.Sprintf("exit %d\n%s\n--- calls\n%s--- want\n%s", got, out, calls, wantCalls))
}
