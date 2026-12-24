# The `flutter` tool

Flutter and Dart. The tool adds the `android` tool for the Android build.

| Property     | Value                                                                                        |
| ------------ | -------------------------------------------------------------------------------------------- |
| Root only    | No                                                                                           |
| Depends      | `android`                                                                                    |
| Parent       | None                                                                                         |
| Default envs | dev, ci                                                                                      |
| Seeds        | `.claude/skills/flutter/references/local.md`, only with `claude` skills and a `pubspec.yaml` |

## When the tool is relevant

- The repository has `pubspec.yaml`.

`bootstrap detect` runs the detect script of the tool one time, in the root.
It reads the candidate folders of the repository (down to 4 levels below the
root, without a part `testdata`, `fixtures` or `__fixtures__`). It gives `match`
when a `pubspec.yaml` depends on the
flutter SDK, and reports each such folder as a project of the tool. A
`pubspec.yaml` that only lists a pub workspace is not a project (see
"Scripts").

## What the tool ships

| Path in the repository                             | Kind      | Use                                                                                                      |
| -------------------------------------------------- | --------- | -------------------------------------------------------------------------------------------------------- |
| `.config/mise/tasks/setup/deps/20-flutter.py`      | Synced    | The task `setup:deps:20-flutter`.                                                                        |
| `.config/mise/tasks/code/format/10-dart.py`        | Synced    | The task `code:format:10-dart`.                                                                          |
| `.config/mise/tasks/code/check/20-dart.py`         | Synced    | The task `code:check:20-dart`.                                                                           |
| `.config/mise/tasks/code/lint/20-dart.py`          | Synced    | The task `code:lint:20-dart`.                                                                            |
| `.config/mise/tasks/code/lint/93-pub.py`           | Synced    | The task `code:lint:93-pub`.                                                                             |
| `.config/mise/conf.d/flutter/mise.<env>.toml`      | Generated | The mise config of this tool.                                                                            |
| `.config/mise/tasks/_scripts/workspace_flutter.py` | Library   | The workspace reader: the members of each pub workspace.                                                 |
| `.claude/skills/flutter/SKILL.md`                  | Template  | The Claude Code skill `flutter`. Only with `claude` skills and a `pubspec.yaml`.                         |
| `.claude/skills/flutter/references/conventions.md` | Synced    | The conventions of the skill `flutter`. Only with `claude` skills and a `pubspec.yaml`.                  |
| `.claude/skills/flutter/references/local.md`       | Seed      | The own rules of the repository for the skill `flutter`. Only with `claude` skills and a `pubspec.yaml`. |

The skill files have `when = "claude.skills"`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is
`true` (the default). They also have `requires_found = ["pubspec.yaml"]`.
`SKILL.md` names `references/conventions.md` and `references/local.md`. See
[`claude-tool.md`](claude-tool.md).

## The workspace reader

The library `_scripts/workspace_flutter.py` gives the workspace roots of the
tool and their members, from the native manifest. The key `workspace_reader` of
the tool names its `[tasks]` key. A workspace root is a candidate folder with a
`pubspec.yaml` that has a `workspace:` list (a pub workspace, Dart 3.6 or
newer). Its members are the folders that the list names and that have a
`pubspec.yaml` in the git file list. The reader reads the YAML with `mise x --
yq -o json`.

The library writes no manifest. The Flutter tasks use it through
`helpers.project_folders`: a member of a pub workspace is not a run folder, and
its workspace root is the run folder. `bootstrap detect` and `bootstrap check`
run it from the clone to link the members. The contract of a reader is in
[`docs/design/tools.md`](../../design/tools.md) ("Workspace readers").

## mise tools

| mise tool | Version | Environments |
| --------- | ------- | ------------ |
| `flutter` | `3`     | dev, ci      |

The tool has `android` in its `depends`, `android` has `java` and `kotlin`, and
`kotlin` has `java`. Thus the sync adds the three tools, in the environments of
`flutter` (dev and ci). `flutter` gets `kotlin` through `android`: the ktlint
and detekt gates, the compile gate `code:check:30-kotlin`, the seeds
`.config/detekt.yml` and `.config/ktlint.editorconfig`, `setup:deps:30-kotlin`
and the Kotlin LSP. The CI of the repository installs ktlint and detekt and runs
the gates. In the `android/` folder of a Flutter app, `code:check:30-kotlin`
does not run, and `code:check:10-android` of `android` compiles the modules. See
[`android.md`](android.md), [`java.md`](java.md) and [`kotlin.md`](kotlin.md).

The tool declares the language server `dart-lsp`
(`dart language-server --protocol=lsp`, for `.dart`). The `dart` command comes
with the `flutter` pin. The language server is in
[`docs/design/tools.md`](../../design/tools.md) ("The `[lsp]` table").
`bootstrap lsp` lists it, and `code:lsp:check` of the `mise` tool tests that it
resolves.

## Tasks

| Task                    | Use                                                                                                                                                                                                       |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:20-flutter` | Install the Dart, Flutter, CocoaPods and Gradle dependencies from the lockfiles in each run folder, then report the outdated ones. `--upgrade` upgrades the packages within the ranges of `pubspec.yaml`. |
| `code:format:10-dart`   | Check or format the `.dart` files of `gate_files`, in the run folder of each file.                                                                                                                        |
| `code:check:20-dart`    | The type check: analyze the `.dart` files of `gate_files`, in the run folder of each file. Only an error fails the task (`--no-fatal-warnings`). No `--fix`.                                              |
| `code:lint:20-dart`     | Analyze the `.dart` files of `gate_files`, in the run folder of each file. An info also fails the task (`--fatal-infos`). `dart analyze` only reports.                                                    |
| `code:lint:93-pub`      | Fail when a `pubspec.lock` does not exactly match its `pubspec.yaml`: `flutter pub get --enforce-lockfile --dry-run` in each run folder.                                                                  |

Each entry of the five tasks has `requires_found = ["pubspec.yaml"]`.

The run folders of each task come from `helpers.project_folders("flutter",
("pubspec.yaml",), reader="workspace_flutter")`: the declared projects of the
tool (`[tools.flutter].projects`), else each folder with a `pubspec.yaml` in
the git file list, down to 4 levels, without a `testdata`, `fixtures` or
`__fixtures__` part. The workspace reader replaces each member of a pub
workspace with its workspace root. A declared project with no `pubspec.yaml`
gives one warning, and the task skips it. Without a run folder, a task prints
nothing. A Flutter project owns its `ios/` and `android/` folders.

`setup:deps:20-flutter` prints the header "Installing the Flutter dependencies
..." ("Upgrading the Flutter dependencies ..." with `--upgrade`), then one
subheader "in <folder> ..." for each run folder ("in the root ..." for the
root):

- A normal run is `flutter pub get --enforce-lockfile`: the lockfile decides
  the versions, and a lockfile that does not match its manifest fails the
  install. `pod install --deployment` runs in each `ios/` folder with a
  `Podfile`.
- `--upgrade` runs `flutter pub upgrade`: the newest versions that the ranges
  of `pubspec.yaml` allow, with no new major version. It deletes no cache and
  no lockfile. `pod install` runs without `--deployment`, so a pod changes
  only when a plugin needs it.
- Gradle runs only with an executable `android/gradlew` in the project
  (`./gradlew dependencies --refresh-dependencies`).
- After the install, in each run and for each run folder, the subheader
  "Checking for outdated Flutter dependencies in <folder> ..." runs the
  report: `flutter pub outdated --no-transitive`, `pod outdated
  --ignore-prerelease` and, with the ben-manes versions plugin,
  `./gradlew dependencyUpdates`. A report that exits with a code that is not
  0 gives one warning line, and the task continues.

The task stops with code 1 when the mise config declares `flutter` and mise
cannot find it. `pod` is optional: without it on PATH, the task gives one
warning and skips the CocoaPods. A failed command prints one error line with
the command, the folder and the exit code, and the task exits with that code.
The task accepts the Android licenses. It installs `platform-tools` with
`android-sdk`, which comes from the `android` tool.

The three Dart gates and `code:lint:93-pub` get their files from `gate_files`:
the given files, else with `--all` every file, else the uncommitted files. The
`# FILES` header of the Dart gates takes the `.dart` files and excludes the
generated files `*.g.dart`, `*.freezed.dart` and `*.mocks.dart`. The header of
`code:lint:93-pub` takes `pubspec.yaml` and `pubspec.lock`. Each file goes to
the deepest run folder that holds it (`helpers.project_of`). A file outside
each run folder is not checked; with `--debug`, the gate prints the line
`drop <file>: outside each run folder` on stderr. With no file left, a gate
prints nothing. See [`mise.md`](mise.md#the-file-sets-of-the-gates).

- The Dart gates run once in each run folder, with one subheader for each
  folder. Each path is relative to the run folder and starts with `./`, so the
  tool does not read a file name that starts with `-` as an option. The tool
  gets the list through `xargs -0`, so a failure exits with the code of
  `xargs`. The header is "Checking the format with dart format ...",
  "Formatting with dart format ..." with `--fix`, "Checking the types with dart
  analyze ...", and "Linting with dart analyze ...". `dart analyze` only
  reports: with `--fix`, `code:lint:20-dart` prints one info line.
- `code:check:20-dart` and `code:lint:20-dart` run the same tool with a
  different limit. This repeated work is accepted. The lists of `code_files` of
  `[tools.mise]` decide whether the type check examines the test code: the tool
  has no `check_tests`.
- `code:lint:93-pub` checks each run folder with a `pubspec.lock` (a package
  that commits no lockfile has nothing to check). It has no `--fix` action:
  with `--fix`, it prints one info line that tells you to run
  `mise run setup --upgrade` after an edit of `pubspec.yaml`. The check can
  need the network.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                                                                                                                                                                                                       |
| ---------------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `scripts/detect` | detect | `match` when a `pubspec.yaml` of a candidate folder has `sdk: flutter`; its `projects` are those folders. `none` for a `pubspec.yaml` with a top-level `workspace:` key and no `lib/` folder beside it (it only lists a pub workspace), for a `pubspec.yaml` of Dart only, or without it. |

## Contributions

| Tool     | Shared file               | Items                                                                                                                                                                                                                                                                                                                                                     |
| -------- | ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `vscode` | `.vscode/extensions.json` | `dart-code.dart-code`, `dart-code.flutter`                                                                                                                                                                                                                                                                                                                |
| `claude` | `CLAUDE.md`               | The gate lines of `code:check:20-dart`, `code:format:10-dart`, `code:lint:20-dart` and `code:lint:93-pub` (`[contributes.claude.claude_md.gates]`), and the dependency line `flutter` (`[contributes.claude.claude_md.deps]`). The dependency line tells you to run `mise run setup --upgrade` after an edit of `pubspec.yaml`, and to commit both files. |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

The tool adds no hook. The `format` hook of `dprint`, the `check` hook of `mise`
and the `lint` hook of `linter` run the Dart tasks and `code:lint:93-pub`
through `code:format`, `code:check` and `code:lint`. A hook exports `GIT_DIR`,
`GIT_WORK_TREE` and `GIT_INDEX_FILE`, and with them flutter reads the
repository as the git repository of its SDK (version `0.0.0-unknown`). So each
task of the tool gives flutter, dart, pod and gradlew an environment without
them.

## Values

Only `env`. No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File           | Used by                                                                                                 |
| -------------- | ------------------------------------------------------------------------------------------------------- |
| `pubspec.yaml` | Each task. A folder with it is a run folder; without one, a task skips.                                 |
| `pubspec.lock` | `setup:deps:20-flutter` installs its versions, and `code:lint:93-pub` checks it against `pubspec.yaml`. |

## Adapt to the repository

1. If the repository pins a different Flutter version, tell the user.
2. Move the repository-owned `[dart]` keys of `.vscode/settings.json` (see
   "Adapt to the repository" in `vscode.md`).
3. If the app has flavors, write their names and the entry point in
   `.claude/skills/flutter/references/local.md`. The skill gives only the rules.

## Migration

- Remove `flutter` from the repository-owned mise files. For `android-sdk`
  and `java`, see `android.md` and `java.md`.
- `android` and `java` own `android-sdk` and `java` now. The tool step of
  `kotlin` of `bootstrap migrate` asks about a Gradle build that needs Java 21.
- An own copy of the skill `flutter`: the next sync writes `SKILL.md` and
  `references/conventions.md` over it. Move the own rules to
  `references/local.md`. The other files of the folder stay.
- If the Gradle build uses the Groovy DSL (`*.gradle`), do the migration of
  [`kotlin-dsl.md`](../kotlin-dsl.md) when the user agrees.
