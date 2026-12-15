# U7 — The Swift gate

- **Read first:** each owned file, and the lint gate of the same tool, the model
  of the new gate.
- **Lazy-load:** `repo/tools/swift/tasks/code-format-swift-format.py` (the
  search for the toolchain), `repo/tools/swift/tasks/test-golden-swift.py` (the
  xcodebuild arguments), `repo/tools/swift/tasks/xcode.py`.

## Ruling

> D1: User, 2026-12-15: 'Let's ensure that all languages have `lint` and
> `type-check`. Any language where it cannot be separated, we can have both
> available'. TypeScript, Python, Go, Rust, Dart, Swift, Kotlin and Android each
> have a code:lint gate and a code:check gate. The repeated work in Go, Dart and
> Android is accepted. This reverses the CLAUDE.md rule that bootstrap ships no
> code:check group.

> D7: User, 2026-12-15: 'This way we can include tests as well but allow repos
> to decide what it must exclude or include', then 'Switch per language'.
> code:check includes the test code. The tools go, rust, swift, kotlin and
> android each get the value check_tests, default true, in [defaults], which the
> gate reads with helpers.tool_value(<tool>, 'check_tests', True). false leaves
> the test code out. For Python and Dart the code_files lists decide, and for
> TypeScript tsconfig.json decides. The lint gates do not read check_tests.

> D13: Stated: code:check:10-android, 20-dart, 30-kotlin, 40-go, 50-pyrefly,
> 60-swift, 70-cargo and 80-tsc, each file code-check-<name>.py in the folder of
> its tool. A check gate follows each rule of a code:lint gate (gate_tool,
> gate_files, project_folders, project_of, run_tool, the --debug drop lines,
> requires_found as the lint gate of the same tool, except 80-tsc, which needs a
> tsconfig.json), but declares no --fix. Its header is 'Checking the types with
> <tool> ...'.

> D15: Approved at the gate: a run folder with an *.xcodeproj uses xcodebuild:
> 'build-for-testing', or 'build' with check_tests = false, with -project,
> -scheme (XCODE_SCHEME, else the name of the project), -destination
> (generic/platform=macOS when SIMULATOR_PLATFORM is macOS, generic/platform=iOS
> Simulator when it is iOS or not set, else generic/platform=<its value> with no
> change, as test-golden-swift.py), -derivedDataPath .build/DerivedData,
> -clonedSourcePackagesDirPath .build/SourcePackages,
> -onlyUsePackageVersionsFromResolvedFile, -quiet and CODE_SIGNING_ALLOWED=NO.
> More than one Xcode project in the folder stops the gate with exit 1, through
> xcode.find_xcodeproj. When build-for-testing fails, the gate does not try
> build: it prints one print_info line that names check_tests = false of
> [tools.swift] for a scheme with no tests, and exits with the code. Another run
> folder with a Package.swift uses 'swift build --build-tests', or 'swift build'
> with check_tests = false. When the build with the tests fails, also for a Mac
> with only the Command Line Tools, which have no XCTest, the gate prints the
> same print_info line and exits with the code; it does not build again without
> the tests. The ios/ folder of a Flutter project is skipped
> (skip_flutter=True). Without the swift command the gate does not apply, as
> swift-format. When xcodebuild -version fails (no full Xcode), an Xcode run
> folder gives one print_error line and exit 1; the gate does not call
> xcode.require_xcode, because it needs no simulator device. When XCODE_VERSION
> is set and differs from the selected Xcode, the gate fails with the two lines
> of require_xcode. A package that builds only for iOS cannot use swift build:
> its repository excludes it with code_files.check.excludes.

> D18: User, 2026-12-15: 'Accept both'. (1) code:check:60-swift builds the Xcode
> project with -project, as test:golden:40-swift. A project that compiles only
> through a workspace fails there, and its repository excludes the folder with
> code_files.check.excludes; docs/sync/tools/swift.md says so. (2) Without the
> Android SDK, the Kotlin gate finds an Android build only by its
> AndroidManifest.xml. A build that applies an Android plugin with no manifest
> is not skipped, and a failure of Gradle there is accepted;
> docs/sync/tools/kotlin.md says so.

## Edits

1. **`repo/tools/swift/tasks/code-check-swift.py`** (new) — the gate
   `code:check:60-swift` of D15 and D7.
   `# FILES include="*.swift Package.swift Package.resolved *.pbxproj"`, with
   the excludes of `code-lint-swiftlint.py`.
2. **`repo/tools/swift/tools.toml`** — `[tasks."code/check/60-swift.py"]`;
   `check_tests = true` in `[defaults]`; the gate line
   `"code:check:60-swift" = "swift build or xcodebuild compiles each Swift
   project and its tests."`.
3. **`repo/tools/swift/files/.claude/skills/swift/references/conventions.md`** —
   the line about `mise run code` also names the compile gate.
4. **`e2e/repo/langtasks/swift_test.go`** — `TestSwiftCheck`: a package, an
   Xcode project, both in one folder (xcodebuild only), `check_tests = false`,
   `XCODE_SCHEME`, `SIMULATOR_PLATFORM` with `macOS` and `tvOS Simulator`, a
   wrong
   `XCODE_VERSION`, the `ios/` folder of a Flutter
   project, no `swift`, no `xcodebuild`, two Xcode projects in one folder,
   `--debug` and a failed gate.

## Verification

- `mise x -- go test ./e2e/repo/langtasks/ -run 'TestSwift'`.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  pass.
- A real run on this Mac, in a scratch folder: a Swift package with a type error
  in
  a source and then in a test, and an Xcode project when one can be made without
  a download. Report each command and its exit code. If an argument of D15 does
  not work, return a QUESTION with the output.

## Guardrails

- Do not change `xcode.py`.
- Touch no doc below `docs/`, not `CLAUDE.md` and not `README.md`: report each
  false passage as `DOCS FALSIFIED`.
- Do not edit a golden file below `cli/`: U11 makes them again.
- Delete with `rm`, never `git rm`.
- A shipped file has mode 755 when it is a task, and the header
  `# Synced from bootstrap: <path>. Do not edit this file.` with its own path.

## Commit

`feat: add the Swift type-check gate`
