DECISION 2026-12-15 ★4 | repo:bootstrap, repo/tools/, docs/sync/ | bootstrap
ships the task group `code:check`, the type check of each language, beside
`code:format` and `code:lint`; an empty run of a group is a warning with exit 0
| reverses the rule of 2026-10-23 in CLAUDE.md that bootstrap ships no
`code:check` group | alt rejected: gates only for the languages with no type
check, a full scan by default, a silent pass

# The group `code:check`

The user settled this in the change-plan interview of
`docs/plans/2026-12-15-code-check-group` (D1 to D15, D17 and D18) and in its run
(D19). D16 is about the run of the plan only.

## The reversal

`CLAUDE.md` listed a `code:check` task group with the items that `bootstrap`
does not ship on purpose: a check of a language was a `code:lint:<name>` task,
for example `code:lint:90-uv`. The user said: "Let's ensure that all languages
have `lint` and `type-check`. Any language where it cannot be separated, we can
have both available". The check of a lockfile stays in `code:lint`.

## The rulings

- **D1, the languages.** TypeScript, Python, Go, Rust, Dart, Swift, Kotlin and
  Android each have a `code:lint` gate and a `code:check` gate. The repeated
  work in Go, Dart and Android is accepted.
- **D2, the order.** `code` runs `code:format`, `code:check`, `code:lint` and
  `code:sec`, and stops at the first failure.
- **D3, the callers.** The user said "Commit and merge": the `mise` tool adds
  one pre-commit hook, `check`, and `git:merge:<branch>` runs it on all files.
  The hook can come before `format`, and this is accepted.
- **D4, the file set.** The three groups have the same base set: the given
  files, else with `--all` every file, else the uncommitted files. `--all` with
  files exits 2. A `code:check` gate has no `--fix`.
- **D5, no file.** The user said: "If these tasks do not scan any files, they
  raise a warning with exit 0". The dispatcher gives its gates a file path in
  `BOOTSTRAP_GATE_RAN`, and `print_header` creates the file. A gate of a
  repository that does not use `print_header` does not count.
- **D6, the lists.** The user said "Global plus group": the global lists of
  `code_files` stay, and `code_files.format`, `code_files.lint` and
  `code_files.check` apply after them. A pattern cannot hide a file from a
  compiler.
- **D7, the test code.** `code:check` includes it. `go`, `rust`, `swift`,
  `kotlin` and `android` have the value `check_tests` (default `true`). For
  Python and Dart the lists decide, and for TypeScript `tsconfig.json` decides.
- **D8, TypeScript.** `tsc --noEmit` in each folder with a `tsconfig.json`, with
  the `tsc` of `node_modules`, else of mise. A `tsconfig.json` with `references`
  needs `tsc --build --noEmit`, because plain `tsc --noEmit` exits 0 there, also
  with a type error (tested with 7.0.2). TypeScript before 5.6 refuses the two
  flags together, and the gate then fails.
- **D9, no `node_modules`.** The gate fails and names `mise run setup`, when the
  project has dependencies.
- **D10, Python and Rust.** `code:lint:50-pyrefly` is now
  `code:check:50-pyrefly`, and Rust gets the lint gate `code:lint:75-clippy`.
- **D11, Gradle.** The Kotlin gate compiles the modules without the Android
  Gradle plugin, and the Android gate those with it, only the modules of the
  changed files. Only the JVM and Android targets of a multiplatform module
  compile. Without the Android SDK, an Android build is skipped with a warning.
  The plan left out the Android target of the plugin
  `com.android.kotlin.multiplatform.library`. The user added it after the
  landing, on 2026-12-15: the Android gate runs `compileAndroidMain`,
  `compileAndroidHostTest` and `compileAndroidDeviceTest`. On 2026-12-16 the
  user added a warning of the Kotlin gate that names each target that no gate
  compiles, for example iOS or JS.
- **D12, own tasks.** The prompts of `docs/sync/` tell the agent to find each
  own task with the name of a shipped task before a sync, and to delete, move or
  rename it. The rule is for every task name. The consumers with an own
  `code:check` move later, each in its own repository.
- **D13, the names.** `10-android`, `20-dart`, `30-kotlin`, `40-go`,
  `50-pyrefly`, `60-swift`, `70-cargo` and `80-tsc`, with the rules of a
  `code:lint` gate. The header is "Checking the types with <tool> ...".
- **D14, Go, Rust and Dart.** `go vet ./...`, or `go build -o /dev/null ./...`
  without the tests; `cargo check --workspace --all-targets --locked`, or
  without `--all-targets`; `dart analyze --no-fatal-warnings`, so only an error
  fails.
- **D15, Swift.** `xcodebuild build-for-testing` (or `build`) for an Xcode
  project, with a generic destination, else `swift build --build-tests` (or
  `swift build`). A failed build with the tests is never tried again without
  them.
- **D17, Android is not tested.** The user said "Yes, ship untested". No real
  Android build tested the gate, only a fake `gradlew` did. Real builds
  tested the two Gradle gates after the landing, on 2026-12-15, with Gradle
  9.5.1, the Android plugin 9.3.3 and Kotlin 2.3.20. Each gate passed correct
  code and failed on a type error in the main code and in the test code.
- **D18, two limits.** The user said "Accept both": a project that compiles only
  through an Xcode workspace fails, and its folder goes in
  `code_files.check.excludes`; without the Android SDK, the Kotlin gate finds an
  Android build only by its `AndroidManifest.xml`.
- **D19, the Swift lockfile.** The user said "Always lock": both `swift build`
  commands have `--force-resolved-versions`. A package with dependencies needs a
  current `Package.resolved`, and the gate never changes it.

## Rejected

- D1: gates only for the languages with no type check today.
- D2: `code:lint` before `code:check`.
- D3: the hook at the merge only, or a run by hand only.
- D4: a scan of the full repository by default.
- D5: a silent pass, a failure, a warning of each gate, or a dispatcher that
  computes the lists itself.
- D6: the global list only.
- D7: the main code only, one switch for the repository, or no switch.
- D8: the `check` script of `package.json`, with `tsc` as the fallback.
- D9: a skip, which lets a type error pass, or a run with false errors.
- D10: pyrefly in both groups, or Rust with no lint gate.
- D11: both gates compile all modules, or also the release variant.
- D12: edits of the consumers in this plan, or a new check of the engine.
- D13: the language as the name of each part, or a `--fix` flag that does
  nothing.
- D14: `go build` for both values, or `dart analyze` in one group only.
- D15: SwiftPM packages only, or a named simulator device.
- D17: install the Android SDK first, or remove the Android gate.
- D18: support for `-workspace`, or a search for plugin names in the Gradle
  files.
- D19: the flag only when git lists a `Package.resolved`, or plain `swift
  build`.
