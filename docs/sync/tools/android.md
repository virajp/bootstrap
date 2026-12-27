# The `android` tool

The Android SDK command-line tools, the Android lint gate and the compile gate
`code:check:10-android`.

| Property     | Value                                                                                                                                                                                                 |
| ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Root only    | No                                                                                                                                                                                                    |
| Depends      | `java`, `kotlin`                                                                                                                                                                                      |
| Parent       | None                                                                                                                                                                                                  |
| Default envs | dev, ci                                                                                                                                                                                               |
| Seeds        | `.claude/skills/android/references/local.md`, only with `claude` skills and a Gradle settings file. `.claude/skills/compose/references/local.md`, only with `claude` skills and `compose` in `skills` |

## When the tool is relevant

- The repository has an Android build: a Gradle build with the Android Gradle
  plugin, in the Kotlin DSL (`settings.gradle.kts`) or the Groovy DSL
  (`settings.gradle`), or the `android/` folder of a Flutter app. The sync
  writes the five tasks only when it finds `settings.gradle.kts` or
  `settings.gradle` (`requires_found`).
- The `flutter` tool adds it: `flutter` has `android` in its `depends`.

`bootstrap detect` runs the detect script of the tool one time, in the root.
It gives `match` when a Gradle file uses the Android Gradle plugin. It reports
each Gradle build root (a folder with `settings.gradle.kts` or
`settings.gradle`, down to 4 levels below the root) whose build files use the
plugin as a project of the tool. It skips each build root inside a Flutter
app, for example its `android/` folder, but it reports a declared Flutter
project whose `android/` folder is such a build root. A Gradle module is not a
project: for a declared module folder, the script reports the folder and
leaves out its build root (see "Scripts").

## What the tool ships

| Path in the repository                             | Kind      | Use                                                                                                            |
| -------------------------------------------------- | --------- | -------------------------------------------------------------------------------------------------------------- |
| `.config/mise/tasks/setup/deps/10-android.py`      | Synced    | The task `setup:deps:10-android`. Only with a Gradle settings file.                                            |
| `.config/mise/tasks/code/check/10-android.py`      | Synced    | The task `code:check:10-android`. Only with a Gradle settings file.                                            |
| `.config/mise/tasks/code/lint/10-android.py`       | Synced    | The task `code:lint:10-android`. Only with a Gradle settings file.                                             |
| `.config/mise/tasks/test/e2e/40-android.py`        | Synced    | The part `test:e2e:40-android`. Only with a Gradle settings file.                                              |
| `.config/mise/tasks/test/golden/40-android.py`     | Synced    | The part `test:golden:40-android`. Only with a Gradle settings file.                                           |
| `.config/mise/conf.d/android/mise.<env>.toml`      | Generated | The mise config of this tool.                                                                                  |
| `.claude/skills/android/SKILL.md`                  | Template  | The Claude Code skill `android`. Only with `claude` skills and a Gradle settings file.                         |
| `.claude/skills/android/references/conventions.md` | Synced    | The conventions of the skill `android`. Only with `claude` skills and a Gradle settings file.                  |
| `.claude/skills/android/references/local.md`       | Seed      | The own rules of the repository for the skill `android`. Only with `claude` skills and a Gradle settings file. |
| `.claude/skills/compose/SKILL.md`                  | Template  | The Claude Code skill `compose`. Only with `claude` skills and `compose` in `skills`.                          |
| `.claude/skills/compose/references/conventions.md` | Synced    | The conventions of the skill `compose`. Only with `claude` skills and `compose` in `skills`.                   |
| `.claude/skills/compose/references/local.md`       | Seed      | The own rules of the repository for the skill `compose`. Only with `claude` skills and `compose` in `skills`.  |

The skill files have the condition `claude.skills`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is `true`
(the default). The `android` skill also has
`requires_found = ["settings.gradle.kts", "settings.gradle"]`, as the tasks, so
a Flutter app with an `android/` folder also gets it. The `compose` skill has
the condition `android.skills:compose`: the repository selects it with
`skills = ["compose"]` in `[tools.android]`. Each `SKILL.md` names its
`references/conventions.md` and `references/local.md`. See
[`claude-tool.md`](claude-tool.md).

## mise tools

| mise tool     | Version | Environments | Note                                                                   |
| ------------- | ------- | ------------ | ---------------------------------------------------------------------- |
| `android-sdk` | `23`    | dev, ci      | Runs on the JDK of `java`. Sets `ANDROID_HOME` and `ANDROID_SDK_ROOT`. |

The tool has `java` and `kotlin` in its `depends`, and `kotlin` has `java`.
`java` stays a direct dependency, because the mise `depends` of a tool come from
its direct `depends` only, and `android-sdk` needs the JDK of `java`. `flutter`
gets `kotlin` through `android`: the ktlint and detekt gates, the compile gate
`code:check:30-kotlin`, the seeds `.config/detekt.yml` and
`.config/ktlint.editorconfig`, `setup:deps:30-kotlin` and the Kotlin LSP. The
sync adds both tools, in the environments of `android` (dev and ci). Thus the CI
of the repository installs ktlint and detekt and runs the gates. See
[`java.md`](java.md) and [`kotlin.md`](kotlin.md).

## Tasks

| Task                     | Use                                                                                                                                                                                                  |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:10-android`  | In each run folder: install `platform-tools`, the platform of `compileSdk`, `emulator` and the emulator image. `--upgrade` prints one info line and installs the same packages.                      |
| `code:check:10-android`  | The type check: compile the debug variants of the Android modules of the changed files, in the run folder of each file. No `--fix`.                                                                  |
| `code:lint:10-android`   | Run Android lint on the Gradle modules of the given files, in the run folder of each file. `--fix` runs `lintFix`.                                                                                   |
| `test:e2e:40-android`    | A part of `test:e2e`. In each run folder: run the instrumented tests on a Gradle managed device, or on the connected device.                                                                         |
| `test:golden:40-android` | A part of `test:golden`. In each run folder: verify the screens against their golden images with Roborazzi or Paparazzi. `--record` records them again, then verifies against the new golden images. |

The run folders: each task gets the Gradle run folders of
`helpers.project_folders` with the names `settings.gradle.kts` and
`settings.gradle`, as `setup:deps:30-kotlin` does (see
[`kotlin.md`](kotlin.md)). With a `projects` list in `[tools.android]`, each
declared project gives its Gradle build root, and a declared Flutter project
also gives its `android/` folder. Without a `projects` list, each folder with a
settings file, to a depth of 4, is a run folder. A run folder needs a `gradlew`
that is executable on the disk: an included build without it is dropped with no
line, and each other folder without it gives one warning. Then an android run
folder is a Gradle run folder below which git lists an `AndroidManifest.xml`. A
plain Kotlin/JVM Gradle build is not an android run folder. The type check, the
lint and the two test parts also use the `android/` folder of a Flutter app.
`setup:deps:10-android` skips each run folder inside a Flutter project, because
`setup:deps:20-flutter` handles it. Without a run folder, a task prints nothing.
Each task prints the warnings after its header, and each run folder gets a
subheader that names it ("the root" for the root).

`setup:deps:10-android` applies only to a run folder where a `*.gradle.kts`
or `*.gradle` file, `build-logic/` or `gradle/libs.versions.toml` applies
`com.android.application` or `com.android.library`. The Kotlin DSL and the
Groovy DSL are supported. The detects read only the files that git tracks or
does not ignore, so an ignored folder, for example `.worktrees/` or
`node_modules`, is not read. When the mise config does not declare
`android-sdk`, the task prints nothing; a declared `android-sdk` that mise
cannot find stops the task with exit 1. The task prints one header,
"Installing the Android dependencies ...", or with `--upgrade` "Upgrading the
Android dependencies ..." and one info line: the SDK packages have no
lockfile and nothing to upgrade, so the task installs the same packages. It
prints no outdated report. In each run folder:

- The level is the env value `COMPILE_SDK`, else the first `compileSdk` in the
  `build.gradle.kts` and `*.gradle` files, then in the text files of
  `build-logic/`, then in `gradle/libs.versions.toml`. Only a literal number
  counts, with `=`, `(` or a space (`compileSdk = 36`, `compileSdkVersion(34)`,
  `compileSdk 35`, `compileSdkVersion 35`), or quoted in the version catalog
  (`compileSdk = "36"`). Without a level, the task fails and names the run
  folder. A bare level of 37 or more becomes `<level>.0`.
- The emulator image is the env value `EMULATOR_IMAGE`, else
  `system-images/android-<targetSdk>/google_apis`, with `targetSdk` found as
  `compileSdk`. Without a `targetSdk` level, the task fails and tells the user
  to set `EMULATOR_IMAGE`. The task adds the ABI of the host: `arm64-v8a` on
  arm64, else `x86_64`. The ids use `/`, the form of `android sdk list`; an
  `EMULATOR_IMAGE` with `;` (the sdkmanager form) is accepted.
- A package is installed when `$ANDROID_HOME/<id>/package.xml` exists. The
  `android-sdk` mise tool sets `ANDROID_HOME`; if it is not set, the task fails
  and names it. If the image is not installed, the task checks it against
  `android sdk list --all`. For an image from `targetSdk`, an installed
  `_ps16k` variant counts as the image: the task uses it and names it. If that
  image is not in the list and its `_ps16k` variant is, the task installs the
  variant and names it. From `android-37.1`, only the `_ps16k` images exist. If
  neither is there, the task fails and names both. The task never replaces an
  `EMULATOR_IMAGE`: if it is not in the list, the task fails and names it.
- It installs the packages of `platform-tools`, `platforms/android-<level>`,
  `emulator` and the image that are not installed, with `android sdk install`
  of the `android-sdk` mise tool. When all four are installed, the task prints
  one info line, and it does not list or install, so it needs no network. Only
  the image is checked against the list. The install accepts the SDK license
  and writes `licenses/`. A failed install prints one error line with the
  command, the folder and the exit code, and the task exits with that code.
- Before the install, a folder of a package to install that has no
  `package.xml` is left from an install that did not complete. The task fails,
  names each such folder, and tells the user to delete it.
- After the install, each package must have its `package.xml`. An unknown
  platform or image id that installs nothing fails the task, and the task
  names the id.
- The task prints no success line.

`code:lint:10-android` applies only when `$ANDROID_HOME/platforms` exists, and
only to the android run folders. It gets its files from `gate_files`: the
given files, else with `--all` every file, else the uncommitted files (see
[`mise.md`](mise.md#the-file-sets-of-the-gates)). Its `# FILES`
header takes only a `src/` `.kt`, `.java` or `.xml` file, a `*.gradle.kts`, a
`*.gradle`, a `*.pro`, `libs.versions.toml`, `lint.xml` or `lint-baseline.xml`.
It maps each file to the nearest android run folder that holds it. A file
outside each run folder is not checked; with `--debug`, the gate prints
`drop <file>: outside each run folder` on stderr for it. `--debug` passes no
debug flag to Gradle. In each run folder, under the subheader "Linting the
modules in <folder> ...", it lints only the modules of those files: the
nearest folder with `build.gradle.kts` or `build.gradle`, else the run folder.
The task finds the Gradle project whose `projectDir` is that folder, so a
`projectDir` that `settings.gradle(.kts)` changes is found too. A folder with no
project lints every module. A file in `gradle/`, `build-logic/` or `buildSrc/`
(not a Gradle project), `settings.gradle.kts`, `settings.gradle`, or the
`build.gradle.kts`, `build.gradle`, `lint.xml` or `lint-baseline.xml` of the
run folder lints every module. Another file directly in the run folder lints
only its root project. Every module is each Gradle project below the run folder,
so the pub plugins of a Flutter app, which are projects of its `android/` build,
are not linted. A temporary init script runs `lint` (`lintFix` with `--fix`) in
each of these modules that has the task; a module without the Android Gradle
plugin has none and is skipped. A failure of `./gradlew` prints one error line
with the command, the folder and the exit code, and the gate exits with that
code.

`code:check:10-android` compiles under the header "Checking the types with
Gradle ...". It takes the same files as the lint, and finds the modules in the
same way:

- A module is for this gate when it has an Android Gradle plugin
  (`com.android.base` or `com.android.kotlin.multiplatform.library`).
  `code:check:30-kotlin` of the [`kotlin`](kotlin.md) tool
  compiles each other module, so no module compiles two times. A change of
  `gradle.properties` starts only the Kotlin gate.
- It runs `./gradlew` one time in each run folder, with a temporary init script,
  `--no-configuration-cache` and `--no-configure-on-demand`. The script runs
  each `compile<Variant>DebugSources` task of the modules, and also
  `compile<Variant>DebugUnitTestSources` and
  `compile<Variant>DebugAndroidTestSources`. With `check_tests = false` of
  `[tools.android]`, it leaves out the two test tasks. It does not compile the
  release variants.
- The init script skips `buildSrc/` and each included build: the gate runs none
  of their tasks itself.
- In a multiplatform module with the plugin
  `com.android.kotlin.multiplatform.library`, it runs `compileAndroidMain`, and
  also `compileAndroidHostTest` and `compileAndroidDeviceTest` when the module
  has them. `check_tests = false` leaves out these two.
- The gate does not compile the modules that depend on a selected module. Thus a
  change in one module can break another module, and the gate passes.
  `mise run code:check --all` compiles each module.
- An Android module with none of these tasks gives one warning, and the gate
  skips it.
- Without an Android SDK (`ANDROID_HOME` with a `platforms/` folder), the gate
  prints its header and one warning for each run folder, and skips it. The lint
  prints nothing then.
- The gate runs only in a build with an `AndroidManifest.xml`. For another
  build, the Kotlin gate warns about each module with an Android plugin:
  no gate compiles its Android code.
- When a changed file belongs to an Android build with no executable `gradlew`,
  the gate prints its header and the warning, and exits 0.
- A failure of `./gradlew` prints one error line, and the gate exits with its
  code.

The two test parts run in each android run folder, also the `android/` folder
of a Flutter app. `test:e2e` and
`test:golden` pass the same arguments to each part, so `test:e2e:40-android`
has no flag and `test:golden:40-android` has only `--record`. The other
options are env values, with a default:

| Value               | Use                                                                                                                                              |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ANDROID_VARIANT`   | The build variant, `debug` by default. Both parts read it.                                                                                       |
| `ANDROID_DEVICE`    | The managed device of `testOptions.managedDevices` for `test:e2e:40-android`, `e2e` by default.                                                  |
| `ANDROID_CONNECTED` | `true` runs `connected<Variant>AndroidTest` on the device or emulator already attached, and `ANDROID_DEVICE` does not apply. `false` by default. |

- `test:e2e:40-android` applies only to a run folder where a module has a
  `src/androidTest` folder. Without such a run folder, it prints nothing and
  exits 0. In each run folder, it runs `<device><Variant>AndroidTest`, or
  `connected<Variant>AndroidTest`. Without an Android SDK at `ANDROID_HOME`, it
  fails and tells the user to run `mise run setup`. In CI (`CI` set), the
  managed emulator uses the software renderer.
- `test:golden:40-android` finds the library from the plugin ids in
  `settings.gradle(.kts)`, each `build.gradle(.kts)` and
  `gradle/libs.versions.toml`: `io.github.takahirom.roborazzi` runs
  `verifyRoborazzi<Variant>` and `app.cash.paparazzi` runs
  `verifyPaparazzi<Variant>`. With both ids, it runs both. With `--record`,
  it first runs `record…`, then the `verify…` tasks against the new golden
  images. A run folder without either id is skipped; without such a run
  folder, the part prints nothing and exits 0.
- A part that applies and fails prints one error line with the command, the
  folder and the exit code, and exits with the code of Gradle.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| ---------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/detect` | detect | `match` when a `*.gradle`, `*.gradle.kts` or `libs.versions.toml` file of a Gradle build root, or of a folder one level below it, names `com.android.application`, `com.android.library` or `com.android.tools.build`; with no project (no build root, or only build roots inside a Flutter project), a file at the root or one level below it, outside each Flutter project. Else `none`. Its `projects` are the build roots, and each declared folder that maps to one in place of its build root. |

## Contributions

| Tool     | Shared file | Items                                                                                                                                                                                     |
| -------- | ----------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `claude` | `CLAUDE.md` | The gate lines of `code:check:10-android` and `code:lint:10-android` (`[contributes.claude.claude_md.gates]`), and the dependency line `android` (`[contributes.claude.claude_md.deps]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

The keys of `[tools.android]` in `.config/bootstrap/tools.toml`:

| Key           | Use                                                                                                                                     |
| ------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `env`         | The environments of the tool.                                                                                                           |
| `projects`    | The declared projects of the tool (see "Tasks").                                                                                        |
| `check_tests` | Whether `code:check:10-android` also compiles the unit tests and the device tests. The default is `true`. `code:lint` does not read it. |
| `skills`      | A list of the optional skills of the tool. The one choice is `compose`. The default is `[]`.                                            |

No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File                                          | Used by                                                                                                |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| `.config/mise/conf.d/zz-repo/mise.<env>.toml` | Optional. `COMPILE_SDK`, `EMULATOR_IMAGE` and the `ANDROID_*` values of the test parts in its `[env]`. |

## Adapt to the repository

1. If the repository sets `ANDROID_HOME` by hand, tell the user that the tool
   sets it.
2. If `setup:deps:10-android` finds no `compileSdk` level, for example when it
   comes from a variable such as `libs.versions.sdk.get().toInt()`, set
   `COMPILE_SDK` in the `[env]` of
   `.config/mise/conf.d/zz-repo/mise.<env>.toml`. If it finds no `targetSdk`
   level, or for another image, set `EMULATOR_IMAGE` there, for example
   `system-images/android-36/google_apis_playstore`.
3. If the test parts need another variant, managed device or the connected
   device, set `ANDROID_VARIANT`, `ANDROID_DEVICE` or `ANDROID_CONNECTED`
   there too.
4. If the app uses Jetpack Compose, ask the user whether to add `compose` to
   `skills`. The pack `kotlin-app-compose` also does this: see
   [`packs/stack-packs.md`](../packs/stack-packs.md).
5. If the repository has more than one Android build, and the search to a
   depth of 4 does not find the correct builds, declare the projects
   (`bootstrap detect --add`), and give their names in the `projects` list of
   `[tools.android]`.

## Migration

- Remove `android-sdk` from the repository-owned mise files.
- `bootstrap migrate` removes the old stackgen copies of the test tasks: the
  `test/e2e` task of the android pack and the `test/golden` task of the
  compose pack, at their old path or at `<group>/50-local`. It knows them by
  their sha256 (`replaces`). A copy that the repository changed stays: compare
  it with the part, and delete it when the part does its job, else both run.
- If the Gradle build uses the Groovy DSL (`*.gradle`), do the migration of
  [`kotlin-dsl.md`](../kotlin-dsl.md) when the user agrees.
- `code:check:10-android` is a new gate. The tool step of `mise` asks about
  an own `code:check` task.
- An own copy of the skill `android` or `compose`: the next sync writes
  `SKILL.md` and `references/conventions.md` over it. Move the own rules to
  `references/local.md`. The other files of the folder stay.
