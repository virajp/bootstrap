# The `kotlin` tool

The Kotlin language server, the ktlint and detekt gates, the compile gate
`code:check:30-kotlin`, and the task that resolves the Gradle dependencies
against the lockfiles.

| Property     | Value                                                                                                                       |
| ------------ | --------------------------------------------------------------------------------------------------------------------------- |
| Root only    | No                                                                                                                          |
| Depends      | `java`                                                                                                                      |
| Parent       | None                                                                                                                        |
| Default envs | dev                                                                                                                         |
| Seeds        | `.config/ktlint.editorconfig`, `.config/detekt.yml`, `.claude/skills/kotlin/references/local.md`, only with `claude` skills |

## When the tool is relevant

- The repository has Kotlin code: `*.kt` or `*.kts` files, for example the
  Android part of a Flutter app.
- The `android` tool adds it: `android` has `kotlin` in its `depends`, and
  `flutter` has `android`. `flutter` gets `kotlin` through `android`: the ktlint
  and detekt gates, the compile gate `code:check:30-kotlin`, the seeds
  `.config/detekt.yml` and `.config/ktlint.editorconfig`, `setup:deps:30-kotlin`
  and the Kotlin LSP.
- The user edits Kotlin with an editor or an agent that uses a language
  server.
- The repository has a Gradle build: a folder with `settings.gradle.kts` or
  `settings.gradle`. The sync writes the four tasks only when it finds one
  of these files (`requires_found`). `setup:deps:30-kotlin` needs an
  executable `gradlew` and a `distributionSha256Sum` in
  `gradle/wrapper/gradle-wrapper.properties` in each run folder. It checks
  the lockfiles only of the projects with `dependencyLocking`. The `android/`
  build of a Flutter app is for `setup:deps:20-flutter`, not for this task.

`bootstrap detect` runs the detect script of the tool one time, in the root.
It gives `match` when a Gradle file uses the Kotlin plugin. It reports each
Gradle build root (a folder with `settings.gradle.kts` or `settings.gradle`,
down to 4 levels below the root, outside each Flutter project) whose build
files use the plugin as a project of the tool. A Gradle module is not a
project: for a declared module folder, the script reports the folder and
leaves out its build root (see "Scripts").

## What the tool ships

| Path in the repository                            | Kind      | Use                                                                                |
| ------------------------------------------------- | --------- | ---------------------------------------------------------------------------------- |
| `.config/mise/tasks/setup/deps/30-kotlin.py`      | Synced    | The task `setup:deps:30-kotlin`. Only with a Gradle settings file.                 |
| `.config/mise/tasks/code/format/30-ktlint.py`     | Synced    | The task `code:format:30-ktlint`. Only with a Gradle settings file.                |
| `.config/mise/tasks/code/check/30-kotlin.py`      | Synced    | The task `code:check:30-kotlin`. Only with a Gradle settings file.                 |
| `.config/mise/tasks/code/lint/30-detekt.py`       | Synced    | The task `code:lint:30-detekt`. Only with a Gradle settings file.                  |
| `.config/ktlint.editorconfig`                     | Seed      | The ktlint rules: `ktlint_official`, lines of 120.                                 |
| `.config/detekt.yml`                              | Seed      | The changes to the default detekt rules.                                           |
| `.config/mise/conf.d/kotlin/mise.<env>.toml`      | Generated | The mise config of this tool.                                                      |
| `.claude/skills/kotlin/SKILL.md`                  | Template  | The Claude Code skill `kotlin`. Only with `claude` skills.                         |
| `.claude/skills/kotlin/references/conventions.md` | Synced    | The conventions of the skill `kotlin`. Only with `claude` skills.                  |
| `.claude/skills/kotlin/references/local.md`       | Seed      | The own rules of the repository for the skill `kotlin`. Only with `claude` skills. |

The skill files have `when = "claude.skills"`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is
`true` (the default). `SKILL.md` names `references/conventions.md` and
`references/local.md`. See [`claude-tool.md`](claude-tool.md).

## mise tools

| mise tool              | Version  | Environments | Note                                                                                |
| ---------------------- | -------- | ------------ | ----------------------------------------------------------------------------------- |
| `ktlint`               | `latest` | dev, ci      | The layout gate.                                                                    |
| `github:detekt/detekt` | `latest` | dev, ci      | The correctness gate. `detekt-cli` runs on the JDK of `java`.                       |
| `http:kotlin-lsp`      | `latest` | dev          | From the JetBrains downloads, for macOS arm64 and x64 only. In `[install_env.dev]`. |

`kotlin-lsp` is in `[install_env.dev]`, not in `[install]`. Thus it
stays in dev, and it does not stop `kotlin` in ci.

The tool declares the language server `kotlin-lsp` (`kotlin-lsp --stdio`, for
`.kt` and `.kts`), from the `http:kotlin-lsp` pin. The language server is in
[`docs/design/tools.md`](../../design/tools.md) ("The `[lsp]` table").
`bootstrap lsp` lists it, and `code:lsp:check` of the `mise` tool tests that it
resolves.

## Tasks

| Task                    | Use                                                                                                                                                                                                                   |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:30-kotlin`  | In each run folder: resolve the resolvable configurations of each Gradle project, fail when the resolve does not match the lockfiles, then the report of the outdated dependencies. `--upgrade` writes the lockfiles. |
| `code:format:30-ktlint` | Check the format of the Kotlin files with ktlint, in the run folder of each file. `--fix` formats them.                                                                                                               |
| `code:check:30-kotlin`  | The type check: compile the Gradle modules of the changed files that have no Android Gradle plugin, with `./gradlew`. No `--fix`.                                                                                     |
| `code:lint:30-detekt`   | Lint the Kotlin files with detekt, in the run folder of each file.                                                                                                                                                    |

The run folders of `setup:deps:30-kotlin`:

- The task gets its run folders from `helpers.project_folders` with the names
  `settings.gradle.kts` and `settings.gradle`. With a `projects` list in
  `[tools.kotlin]`, each declared project gives its Gradle build root: the
  project folder, else its nearest parent folder with a settings file. A
  declared Flutter project also gives its `android/` folder. A declared
  project with no build root gives one warning and the task skips it.
  Without a `projects` list, each folder with a settings file, to a depth of
  4, is a run folder. That search skips the folders with a part `testdata`,
  `fixtures` or `__fixtures__`.
- The task skips each run folder inside a Flutter project (a folder with a
  `pubspec.yaml` that has a `flutter:` key or the `sdk: flutter` dependency).
  `setup:deps:20-flutter` builds that Gradle build.
- Each run folder needs a `gradlew` that is executable on the disk. A folder
  without it below another run folder, for example an included build such as
  `build-logic/`, is dropped with no line. Each other folder without it gives
  one warning, and the task skips it.
- Without a run folder, the task prints nothing.
- The task prints one header, "Installing the Kotlin dependencies ...", or
  with `--upgrade` "Upgrading the Kotlin dependencies ...". Each run folder is
  a subheader "in <folder> ..." ("in the root ..." for the root).

In each run folder:

- The task fails when `gradle/wrapper/gradle-wrapper.properties` has no
  `distributionSha256Sum` of 64 hex digits.
- A normal run sets `LockMode.STRICT` on the settings buildscript classpath,
  and on each project and on its buildscript classpath, then resolves without
  `--write-locks`. Gradle enforces the lockfiles on the disk: a dynamic version
  stays at its locked version, and a
  resolve that does not match a lockfile fails. A locked configuration with no
  lock state also fails, for example a new module without a lockfile. The Gradle
  output names the project and the configuration. On a failure of
  `./gradlew`, the task prints one error line with the command, the folder and
  the exit code, and it exits with the code of `./gradlew`. It tells the user
  to run `--upgrade` only if the output names the dependency lock state. The
  run changes no file.
- The task resolves each resolvable configuration, except the legacy
  `default` and `archives` configurations. A configuration from
  `configurations.create()`, for example of detekt or ktlint, is also
  consumable. The task resolves it, so its lock is examined and written.
- Gradle writes a lockfile only for a project with `dependencyLocking`. The
  task does not check a project without it. When no project has it, the
  normal run prints a warning and passes. The task finds the lockfiles below
  the build root, but not in a folder with `.git` or `settings.gradle(.kts)`:
  a git submodule or a nested Gradle build.
- Each `./gradlew` call of the task passes `--no-configuration-cache`. The
  resolve and `dependencyUpdates` cannot use the configuration cache, so Gradle
  prints no cache warnings.
- `--upgrade` resolves with `--write-locks --refresh-dependencies` and keeps
  the new lockfiles. It ends with "Commit the new lockfiles." when the resolve
  added, changed or removed a lockfile. It compares a checksum of each
  lockfile before and after the resolve, so it does not use git. It ends with
  a warning when the build has no lockfile.
- The report: in each run, with and without `--upgrade`, the task runs
  `./gradlew dependencyUpdates` under the subheader "Checking for outdated
  Kotlin dependencies in <folder> ...". The task comes from the ben-manes
  plugin `com.github.ben-manes.versions`. Without that task, one info line
  and no report. The report is a warning only: a failure gives one warning
  line with the command and its code, and it does not change the exit code of
  the task.
- The task prints no success line.

`code:format:30-ktlint` checks the Kotlin files with ktlint, and `--fix` formats
them. `code:lint:30-detekt` lints them with detekt. `code:format` and
`code:lint` run them. Each of the two gates skips when the mise config does not
declare its tool, and without a Kotlin file. A declared tool that mise cannot
find fails the gate. The rules of the two gates:

- Each gate gets its files from `gate_files`: the given files, else with
  `--all` every file, else the uncommitted files. It never reads an ignored
  folder. Its `# FILES` header takes the `.kt` and `.kts` files, and skips the
  files in a `generated/` folder. See
  [`mise.md`](mise.md#the-file-sets-of-the-gates).
- Each gate maps each file to the nearest Gradle run folder that holds it.
  The run folders of a gate are those of the setup task, but without the
  `gradlew` check and without the Flutter skip: a folder with a settings file
  is a run folder, also the `android/` folder of a Flutter project. A file
  outside each run folder is not checked. With `--debug`, the gate prints
  `drop <file>: outside each run folder` on stderr for it.
- Each gate runs its tool once in each run folder, under a subheader
  "in <folder> ...". The tool gets the path of each file relative to the run
  folder, with a `./` prefix, so a file name that starts with `-` is never an
  option. ktlint gets the files through `xargs -0`, so on a failure the gate
  exits with the code of `xargs`. detekt gets them through its argument file.
- ktlint reads `.config/ktlint.editorconfig`, and detekt reads
  `.config/detekt.yml` on the default rules (`--build-upon-default-config`),
  each with the absolute path below the repository root. A path with
  whitespace, or with the separator of `--input`, is skipped with a warning.
- `--debug` only prints the files that the gate drops. It passes no debug
  flag to the tool. detekt fixes nothing, so its `--fix` changes nothing.

`code:check:30-kotlin` compiles modules, not files, under the header "Checking
the types with Gradle ...". Its tool is the `gradlew` of the repository, so it
does not depend on a mise tool of the mise config:

- Its `# FILES` header takes the `.kt`, `.kts`, `.java` and `.gradle` files,
  `gradle.properties` and `libs.versions.toml`.
- The run folders are those of `setup:deps:30-kotlin`: each needs an executable
  `gradlew`, and the `android/` folder of a Flutter project is skipped
  (`code:check:10-android` compiles it). When a changed file belongs to a build
  with no executable `gradlew`, the gate prints its header and the warning, and
  exits 0.
- Each file selects its module: the nearest folder with `build.gradle.kts` or
  `build.gradle`, else the root of the build. A file in `gradle/`,
  `build-logic/` or `buildSrc/`, and `settings.gradle(.kts)`,
  `build.gradle(.kts)`, `gradle.properties` or `libs.versions.toml` in the root
  of the build, select each module. So does a folder with no Gradle project.
- The gate runs `./gradlew` one time in each run folder, with a temporary init
  script, `--no-configuration-cache` and `--no-configure-on-demand`. The script
  runs `classes` and `testClasses` of each selected module, or in a
  multiplatform module (`org.jetbrains.kotlin.multiplatform`) `compileKotlinJvm`
  and `compileTestKotlinJvm`. With `check_tests = false` of `[tools.kotlin]`, it
  leaves out `testClasses` and `compileTestKotlinJvm`.
- The init script skips `buildSrc/` and each included build: the gate runs none
  of their tasks itself.
- In a multiplatform module, the gates compile only the JVM and Android targets.
  They do not compile the other targets, for example iOS or JS, or a JVM target
  with another name than `jvm`. The gate gives one warning for each selected
  module with such a target, and the warning names the targets.
- The gate does not compile the modules that depend on a selected module. Thus a
  change in one module can break another module, and the gate passes.
  `mise run code:check --all` compiles each module.
- A module with the Android Gradle plugin is for `code:check:10-android` of the
  [`android`](android.md) tool, so no module compiles two times. The JVM target
  of a multiplatform module with that plugin stays in this gate.
- A selected module with none of these tasks gives one warning, and the gate
  skips it. With a file of the whole build, this holds only for a module with a
  build file.
- Without an Android SDK (`ANDROID_HOME` with a `platforms/` folder), Gradle
  cannot configure an Android build. The gate then prints one warning, and skips
  each run folder below which git lists an `AndroidManifest.xml`. It finds an
  Android build only by that file: a build that applies an Android plugin with
  no manifest is not skipped, and Gradle can fail there. This is accepted.
- In a build with no `AndroidManifest.xml`, `code:check:10-android` does not
  run. The gate then gives one warning for each module with an Android plugin,
  because no gate compiles its Android code.
- A failure of `./gradlew` prints one error line, and the gate exits with its
  code.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ---------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/detect` | detect | `match` when a `*.gradle`, `*.gradle.kts` or `libs.versions.toml` file of a Gradle build root, or of a folder one level below it, names `kotlin(` or `org.jetbrains.kotlin`; with no project (no build root, or only build roots inside a Flutter project), a file at the root or one level below it, outside each Flutter project. Else `none`. Its `projects` are the build roots, and each declared folder that maps to one in place of its build root. |

## Contributions

| Tool     | Shared file | Items                                                                                                                                                                                                           |
| -------- | ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `claude` | `CLAUDE.md` | The gate lines of `code:check:30-kotlin`, `code:format:30-ktlint` and `code:lint:30-detekt` (`[contributes.claude.claude_md.gates]`), and the dependency line `kotlin` (`[contributes.claude.claude_md.deps]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

The keys of `[tools.kotlin]` in `.config/bootstrap/tools.toml`:

| Key           | Use                                                                                                              |
| ------------- | ---------------------------------------------------------------------------------------------------------------- |
| `env`         | The environments of the tool.                                                                                    |
| `projects`    | The declared projects of the tool (see "Tasks").                                                                 |
| `check_tests` | Whether `code:check:30-kotlin` also compiles the test code. The default is `true`. `code:lint` does not read it. |

No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

None.

## Adapt to the repository

1. `kotlin-lsp` has binaries for macOS only. If the user develops on a
   different platform, tell the user. ktlint and detekt work on macOS and
   Linux.
2. In an `android` or `flutter` repository, `kotlin` gets the environments of
   `android` (dev and ci). Thus CI installs ktlint and detekt and runs the
   gates, and `java` is in ci too. `kotlin-lsp` stays in dev only. In a
   repository without `android`, to run the gates in CI, set
   `env = ["dev", "ci"]` in `[tools.kotlin]`. Then `java` is in ci too.
3. The tool adds `java` as a dependency, and `java` gets the environments of
   `kotlin`. Without `android`, that is dev only. Another selected tool can put
   `java` in CI through its `depends` (for example `android`, and `flutter`
   through `android`). `setup` runs
   `setup:deps:30-kotlin` in every environment, and the task runs `./gradlew`
   in each run folder. If a run folder has an executable `./gradlew`, CI runs
   `mise run setup`, and `java` is not in CI, add `[tools.java]` to the values
   file. See [`java.md`](java.md).
4. If a project of a Gradle build does not lock its dependencies, tell
   the user that `setup:deps:30-kotlin` does not check that project. It is
   checked after the project has
   `dependencyLocking { lockAllConfigurations() }` and its lockfile is
   committed (`mise run setup:deps:30-kotlin --upgrade` writes it).
5. If `gradle/wrapper/gradle-wrapper.properties` has no
   `distributionSha256Sum`, tell the user to add the checksum that Gradle
   publishes for the distribution.
6. In a Flutter app, the Gradle build is in `android/`, and
   `setup:deps:20-flutter` handles it. `setup:deps:30-kotlin` skips it, but
   the ktlint and detekt gates check its files, and `code:check:10-android`
   compiles its modules.
7. If the repository has more than one Gradle build, and the search to a
   depth of 4 does not find the correct builds, declare the projects
   (`bootstrap detect --add`), and give their names in the `projects` list of
   `[tools.kotlin]`.
8. If the repository has its own ktlint `.editorconfig` or detekt config, tell
   the user. The gates read only `.config/ktlint.editorconfig` and
   `.config/detekt.yml`.

## Migration

`bootstrap migrate` runs the tool step
`repo/tools/kotlin/migrations/2.py`, which brings an older form of this tool
to version 2. It asks about a Gradle build that needs Java 21, because the
`java` tool gives `lts` now. When `bootstrap migrate` exits 6, paste its prompt
into an AI app. See
[The migration scripts](../../design/cli.md#the-migration-scripts).

- Remove `http:kotlin-lsp` from the repository-owned mise files.
- Delete the old stackgen copies: `conf.d/ktlint/` and `conf.d/detekt/`, and
  the task `code:lint:ktlint`. The format step 4 deletes them, or asks.
- The old `.config/ktlint.editorconfig` and `.config/detekt.yml` of stackgen
  stay as they are: the sync does not write a seed that exists.
- If the Gradle build uses the Groovy DSL (`*.gradle`), do the migration of
  [`kotlin-dsl.md`](../kotlin-dsl.md) when the user agrees.
- The tool step of `claude` deletes the old stackgen copy of
  `.claude/skills/kotlin/`, or asks about it.
- `code:check:30-kotlin` is a new gate. The tool step of `mise` asks about an
  own `code:check` task.
