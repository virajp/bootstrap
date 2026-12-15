# U10 — Docs

- **Read first:** each owned doc that an edit names; the `DOCS FALSIFIED` lines
  of
  U1 to U8.
- **Lazy-load:** the task files of U1 to U8.

## Ruling

> D1: User, 2026-12-15: 'Let's ensure that all languages have `lint` and
> `type-check`. Any language where it cannot be separated, we can have both
> available'. TypeScript, Python, Go, Rust, Dart, Swift, Kotlin and Android each
> have a code:lint gate and a code:check gate. The repeated work in Go, Dart and
> Android is accepted. This reverses the CLAUDE.md rule that bootstrap ships no
> code:check group.

> D2: Stated, approved at the gate: code runs code:format, code:check,
> code:lint, code:sec, and stops at the first failure. A type error thus shows
> as a code:check failure.

> D3: User, 2026-12-15: 'Commit and merge'. The mise tool contributes one
> pre-commit hook, id check, entry 'mise x -- mise run code:check',
> pass_filenames = true, require_serial = true, language system.
> git:merge:<branch> runs it on all files, as it does each hook. The place of
> the hook in .pre-commit-config.yaml follows the order of the tools, so it can
> be before the format hook; this is accepted, because pre-commit runs each
> hook.

> D4: User, 2026-12-15: 'By default these tasks will only scan uncommitted files
> (staged or not)' and 'These tasks must work independently (user or AI
> triggered) as well as with `pre-commit` hooks'. code:format, code:lint and
> code:check use the same base set of gate_files: the given files, else with
> --all every file, else the uncommitted files. --all with files stops with
> exit 2. code:check declares --all, --debug and [files], and no --fix, because
> a
> type check fixes nothing.

> D5: User, 2026-12-15: 'If these tasks do not scan any files, they raise a
> warning with exit 0'. The dispatcher of code:format, code:lint and code:check
> makes a temporary file path and gives it to its gates in the environment
> variable BOOTSTRAP_GATE_RAN. print_header of helpers.py creates that file when
> the variable is set and not empty. A gate prints its header only when it has
> work (rule 2 of Task output), so a missing file after the last gate means that
> no gate examined a file. The dispatcher then prints one print_warn line,
> '<group>: no gate had a file to examine.', with ' Use --all to examine every
> file.' after it when the run had no --all and no files, and exits 0 with no
> success line. A single gate that a user runs directly stays silent. A gate of
> a repository that does not use print_header of helpers is not counted; this is
> accepted.

> D6: User, 2026-12-15: 'Global plus group', after 'Can we have exclude pattern
> that are honored by all the checks, linters, formatter ?'. code_files.includes
> and code_files.excludes of [tools.mise] stay the global lists. New:
> code_files.format, code_files.lint and code_files.check, each with includes
> and excludes, default []. config-files.toml gets the tables [format], [lint]
> and [check]. gate_files takes the group from the name of the folder of the
> gate file (code/<group>/) and applies, in this order: the repository filter,
> the global lists, the group lists, the # FILES header. The --debug layer of a
> group drop is 'group'. A missing table gives empty lists, and a gate in
> another folder has no group list. An empty includes means every file. The
> dprint merge spec also renders code_files.format.excludes. A gate that
> compiles a project uses the lists only to decide if it runs for a changed
> file: a pattern cannot hide a file from a compiler.

> D7: User, 2026-12-15: 'This way we can include tests as well but allow repos
> to decide what it must exclude or include', then 'Switch per language'.
> code:check includes the test code. The tools go, rust, swift, kotlin and
> android each get the value check_tests, default true, in [defaults], which the
> gate reads with helpers.tool_value(<tool>, 'check_tests', True). false leaves
> the test code out. For Python and Dart the code_files lists decide, and for
> TypeScript tsconfig.json decides. The lint gates do not read check_tests.

> D8: User, 2026-12-15: 'Always `tsc` with `--no-emit` and it must work whether
> or not `tsc` is installed so leverage `mise` if `tsc` is not installed with
> `node-modules`'. The flag of tsc is --noEmit. The gate runs one time in each
> folder that holds a tsconfig.json and is the nearest such folder of a file of
> the list. tsc is node_modules/.bin/tsc of that folder, else of its nearest
> parent folder up to the repository root, else 'mise x -- tsc'. The pin
> npm:typescript moves from [mise_env.dev.tools] to [mise.tools] with envs dev
> and ci. When the JSON of 'tsc --showConfig' has a non-empty references list,
> the command is 'tsc --build --noEmit', else 'tsc --noEmit': a scratch test
> with TypeScript 7.0.2 showed that plain 'tsc --noEmit' exits 0 for a
> tsconfig.json with files [] and references to a config with a type error. When
> --showConfig fails, the gate runs plain 'tsc --noEmit', which prints the
> error. The same test with correct types exited 0, and --showConfig printed the
> references, also with 5.6.3 and 5.9.3. TypeScript before 5.6 refuses --noEmit
> with --build (TS5094, tested with 5.5.4): the gate then fails with the error
> of tsc and one print_error line, 'a tsconfig.json with references needs
> TypeScript 5.6 or newer'. It does not use the tsc of mise in its place.
> --build writes a .tsbuildinfo file, which the git tool ignores already
> (*.tsbuildinfo).

> D9: Stated, approved at the gate: when the nearest package.json at or above
> the folder of the tsconfig.json has a non-empty dependencies or
> devDependencies, and no folder from there up to the repository root has
> node_modules, the gate prints one print_error line that names the folder and
> 'mise run setup', and exits 1. A project with no dependencies runs as usual.

> D10: Approved at the gate: code:lint:50-pyrefly becomes code:check:50-pyrefly
> with the same command and file rules. Rust gets the lint gate
> code:lint:75-clippy: 'cargo clippy --workspace --all-targets --locked -- -D
> warnings'; with --fix, 'cargo clippy --fix --allow-dirty --allow-staged
> --workspace --all-targets --locked -- -D warnings'.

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

> D12: User, 2026-12-15: 'This plan must also add to AI prompts which are used
> to do migration to handle conflicts with the other repo-owned tasks'.
> docs/sync/index.md, docs/sync/vwf.md and the new item M75 of migrate.md tell
> the agent, before a sync: (1) compare the name of each task that the
> repository owns, a file below .config/mise/tasks/ with no bootstrap header, or
> a [tasks] entry of a mise TOML file such as conf.d/zz-repo/, with the names of
> the shipped tasks; a file <name>.py and a folder <name>/_default.py have the
> same name, and mise then runs the shipped one and shows the other as <name>.py
> with no error; a [tasks] entry of a TOML file has the opposite effect: mise
> runs it in place of the shipped file, so the shipped group never runs (both
> tested 2026-12-15); (2) for each conflict, delete the own task when a shipped
> gate does its work, else move it to a numbered part of the group, else rename
> it, and ask the user when the choice is not clear; (3) change each caller:
> aliases, tasks, CI jobs, docs and the gate lines of plans, where a gate line
> on a clean tree needs --all. The rule is for every task name, not only
> code:check. 95octane/backend, 95octane/devops and virajp/linter move later,
> each in its own repository.

> D13: Stated: code:check:10-android, 20-dart, 30-kotlin, 40-go, 50-pyrefly,
> 60-swift, 70-cargo and 80-tsc, each file code-check-<name>.py in the folder of
> its tool. A check gate follows each rule of a code:lint gate (gate_tool,
> gate_files, project_folders, project_of, run_tool, the --debug drop lines,
> requires_found as the lint gate of the same tool, except 80-tsc, which needs a
> tsconfig.json), but declares no --fix. Its header is 'Checking the types with
> <tool> ...'.

> D14: Approved at the gate: Go 'go vet ./...', and with check_tests = false 'go
> build -o /dev/null ./...' (a scratch test: go build ignored a type error in a
> test file, found one in the main code and wrote no file). A module where 'go
> list ./...' prints no package gives one print_warn line and is skipped,
> because go vet exits 1 with 'no packages to vet' there (tested). When go list
> fails, the gate runs its command, which prints the error. Rust 'cargo check
> --workspace --all-targets --locked', and with check_tests = false the same
> without --all-targets. cargo writes the folder target/ in the folder of the
> workspace; the shipped .gitignore ignores only /target/ of the root, so a
> repository with a nested workspace ignores its own folder, and
> docs/sync/tools/rust.md says so. Dart 'dart analyze --no-fatal-warnings' with
> the files of the list, so only errors fail; code:lint:20-dart keeps
> --fatal-infos.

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

Run `vwf:docs-sync` over the branch delta. Then make sure that each of these
passages is correct:

1. **`CLAUDE.md`**, outside its bootstrap section, which the sync writes —
   remove the `code:check` item of "`bootstrap` does not ship these items on
   purpose". Change the `own_tasks` groups, the `gate_files.py` line, the gate
   rules (a gate is a `code:format`, `code:lint` or `code:check` task; the
   file-list gates; the flags of a check gate), "Task output" (the header of a
   check gate, and a new exception for the warning of D5) and "Tests".
2. **`docs/design/mise.md`** — the orchestrator table, the file sets (the group
   lists, the layer `group`), the run-once gates, the task table and the ports.
3. **`docs/design/tools.md`** (the declared groups, the pyrefly gate, the
   `# FILES` header), **`bootstrap-config.md`**, **`repo.md`** and
   **`packs.md`** — each list of the groups.
4. **`docs/sync/tools/`** — `mise.md`, `node.md`, `python.md`, `go.md`,
   `rust.md`,
   `flutter.md`, `swift.md`, `kotlin.md`, `android.md` and `dprint.md`: the new
   tasks, the values `check_tests` and `code_files.<group>`, the hook, the pin.
5. **`docs/sync/migrate.md`** — the new item **M75**: the group, the moved
   pyrefly gate, the new clippy gate, the warning, the group lists,
   `check_tests`, and the steps of D12. It says that a landing of the sync can
   stop on a new type error, and that a build that a type check needs first (for
   example a shared package) goes in a part with a lower number, for example
   `code/check/10-<name>.py`. Correct the row of M3 that says to keep
   `code:check`, and the old row at `code/check/uv`. Add M75 to each table that
   lists the items.
6. **`docs/sync/index.md`** — the conflict steps of D12 in the adoption and in
   the
   update of an adopted repository, before the sync; the file lists; the
   pyrefly line; the row of `code/lint/50-pyrefly.py` in "Files that bootstrap
   no longer ships".
7. **`docs/sync/vwf.md`** — the conflict steps of D12, as a link to
   `index.md`.
8. **`docs/memory/decisions/2026-12-15-code-check-group.md`** (new) — the
   decision record of D1 to D15, with the reversal. Add one note line to
   `2026-11-28-engine-names-no-domain-knowledge.md`: plan 10 is done.

## Verification

- `grep -rn 'code:lint:50-pyrefly' docs/design docs/sync CLAUDE.md` shows only
  the
  history in `migrate.md` and the bootstrap section of `CLAUDE.md`.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  pass.

## Guardrails

- Do not edit the bootstrap section at the top of `CLAUDE.md`, or a synced copy
  below `.config/`: the self-sync after the landing writes them.
- Do not change a file below `docs/plans/archived/`.
- Write in the style of each doc.

## Commit

`docs: describe the code:check group and its migration`
