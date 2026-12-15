# U8 — The Kotlin and Android gates

- **Read first:** each owned file, and the lint gate of the same tool, the model
  of the new gate.
- **Lazy-load:** `repo/tools/android/tasks/code-lint-android.py` (the init
  script and `module_of`), `repo/tools/kotlin/tasks/setup-deps-kotlin.py`.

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

> D11: Approved at the gate: the Kotlin gate compiles the modules without the
> Android Gradle plugin, and the Android gate compiles the modules with it, so
> no module compiles two times. Each uses an init script as code-lint-android.py
> does, and compiles only the modules of the changed files; a file of the whole
> build selects every module: for Android the list of code-lint-android.py, and
> for Kotlin the folders gradle/, build-logic/ and buildSrc/ and the root files
> settings.gradle(.kts), build.gradle(.kts), gradle.properties and
> libs.versions.toml. Kotlin: the tasks classes and, with check_tests,
> testClasses; in a multiplatform module (the plugin
> org.jetbrains.kotlin.multiplatform), also one with the Android plugin,
> compileKotlinJvm and, with check_tests, compileTestKotlinJvm, the names in the
> Kotlin docs for the target jvm(). Only the JVM and Android targets of a
> multiplatform module are compiled; the other targets and a JVM target with
> another name are not, and docs/sync/tools/kotlin.md says so. A module for
> which neither gate finds a task gives one print_warn line in the gate that
> owns it (Android with the Android plugin, else Kotlin) and is skipped.
> Android: each task that matches ^compile([A-Z]\w*)?DebugSources$ and, with
> check_tests, ^compile([A-Z]\w*)?Debug(UnitTest|AndroidTest)Sources$. An
> Android module is a project with the plugin com.android.base. Without the
> Android SDK (no ANDROID_HOME, or no platforms folder in it), Gradle cannot
> configure an Android build: the Android gate, and the Kotlin gate for a run
> folder below which git lists an AndroidManifest.xml, print the header and one
> print_warn line that names the folder and the missing SDK, skip that folder
> and go on. The two gates have no gate_tool call, because their tool is the
> gradlew of the repository: a missing Java makes gradlew fail, and the gate
> exits with its code. When a changed file belongs to a Gradle build with no
> executable gradlew, project_folders gives only its warning: the gate prints
> the header and that warning, and exits 0. A gate that prints its header counts
> as a gate that examined a file (D5), also when Gradle then finds no module for
> it. The Android target of the plugin com.android.kotlin.multiplatform.library
> is not compiled: docs/sync/tools/android.md says so.

> D13: Stated: code:check:10-android, 20-dart, 30-kotlin, 40-go, 50-pyrefly,
> 60-swift, 70-cargo and 80-tsc, each file code-check-<name>.py in the folder of
> its tool. A check gate follows each rule of a code:lint gate (gate_tool,
> gate_files, project_folders, project_of, run_tool, the --debug drop lines,
> requires_found as the lint gate of the same tool, except 80-tsc, which needs a
> tsconfig.json), but declares no --fix. Its header is 'Checking the types with
> <tool> ...'.

> D17: User, 2026-12-15: 'Yes, ship untested'. No Android SDK was found on this
> Mac. U8 proves the Android gate with the fake gradlew of the e2e harness only,
> and it is not a QUESTION. docs/sync/tools/android.md, M75 and the final report
> of the run say that no real Android build tested the gate.

> D18: User, 2026-12-15: 'Accept both'. (1) code:check:60-swift builds the Xcode
> project with -project, as test:golden:40-swift. A project that compiles only
> through a workspace fails there, and its repository excludes the folder with
> code_files.check.excludes; docs/sync/tools/swift.md says so. (2) Without the
> Android SDK, the Kotlin gate finds an Android build only by its
> AndroidManifest.xml. A build that applies an Android plugin with no manifest
> is not skipped, and a failure of Gradle there is accepted;
> docs/sync/tools/kotlin.md says so.

## Edits

1. **`repo/tools/kotlin/tasks/code-check-kotlin.py`** (new) — the gate
   `code:check:30-kotlin` of D11 and D7.
   `# FILES include="*.kt *.kts *.java *.gradle gradle.properties
   libs.versions.toml"`.
   The list of the whole-build files is in D11. The run folders:
   `helpers.project_folders("kotlin", ("settings.gradle.kts",
   "settings.gradle"), skip_flutter=True)`.
2. **`repo/tools/android/tasks/code-check-android.py`** (new) — the gate
   `code:check:10-android` of D11 and D7, with the `# FILES` header, the run
   folders and the module map of `code-lint-android.py`.
3. **`repo/tools/kotlin/tools.toml`**, **`repo/tools/android/tools.toml`** —
   the `[tasks]` entries with the `requires_found` of the lint gate of each
   tool; `check_tests = true` in `[defaults]`; the gate lines
   `"code:check:30-kotlin" = "Gradle compiles the Kotlin modules of the changed
   files and their tests."`
   and `"code:check:10-android" = "Gradle compiles the Android modules of the
   changed files and their tests."`.
4. **`repo/tools/kotlin/files/.claude/skills/kotlin/references/conventions.md`**
   —
   the line about `mise run code` also names the compile gate.
5. **`kotlin_test.go`, `android_test.go`** — `TestKotlinCheck` and
   `TestAndroidCheck`: the modules of the changed files, a build file of the
   whole build, `check_tests = false`, no Android SDK (both gates), no
   executable
   `gradlew`, `--debug` and a
   failed gate. Examine the environment and the arguments of the fake `gradlew`.

## Verification

- `mise x -- go test ./e2e/repo/langtasks/ -run 'TestKotlin|TestAndroid'`.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  pass.
- A real run on this Mac, in a scratch Gradle build with one Kotlin JVM module
  and one multiplatform module with the target jvm(): a type error in the main
  code
  and then in a test. Report each command and its exit
  code. If a Kotlin task name of D11 does not work, return a QUESTION. The
  Android
  gate has no real run (D17).

## Guardrails

- Do not change the lint gates. The two gates are separate files and share no
  new library.
- Touch no doc below `docs/`, not `CLAUDE.md` and not `README.md`: report each
  false passage as `DOCS FALSIFIED`.
- Do not edit a golden file below `cli/`: U11 makes them again.
- Delete with `rm`, never `git rm`.
- A shipped file has mode 755 when it is a task, and the header
  `# Synced from bootstrap: <path>. Do not edit this file.` with its own path.

## Commit

`feat: add the Kotlin and Android type-check gates`
