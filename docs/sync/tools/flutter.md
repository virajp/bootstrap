# The `flutter` tool

Flutter and Dart. The tool adds the `android` tool for the Android build.

| Property     | Value     |
| ------------ | --------- |
| Root only    | No        |
| Depends      | `android` |
| Parent       | None      |
| Default envs | dev, ci   |
| Seeds        | None      |

## When the tool is relevant

- The repository has `pubspec.yaml`.

`bootstrap detect` runs the detect script of the tool. It gives `match` when
`pubspec.yaml` depends on the flutter SDK (see "Scripts").

## What the tool ships

| Path in the repository                             | Kind      | Use                                                      |
| -------------------------------------------------- | --------- | -------------------------------------------------------- |
| `.config/mise/tasks/setup/deps/20-flutter.py`      | Synced    | The task `setup:deps:20-flutter`.                        |
| `.config/mise/tasks/code/format/10-dart.py`        | Synced    | The task `code:format:10-dart`.                          |
| `.config/mise/tasks/code/lint/20-dart.py`          | Synced    | The task `code:lint:20-dart`.                            |
| `.config/mise/conf.d/flutter/mise.<env>.toml`      | Generated | The mise config of this tool.                            |
| `.config/mise/tasks/_scripts/workspace_flutter.py` | Library   | The workspace reader: the members of each pub workspace. |

## The workspace reader

The library `_scripts/workspace_flutter.py` gives the workspace roots of the
tool and their members, from the native manifest. The key `workspace_reader` of
the tool names its `[tasks]` key. A workspace root is a candidate folder with a
`pubspec.yaml` that has a `workspace:` list (a pub workspace, Dart 3.6 or
newer). Its members are the folders that the list names and that have a
`pubspec.yaml` in the git file list. The reader reads the YAML with `mise x --
yq -o json`.

The library writes no manifest. Today no task and no engine command uses
it. A later change makes the tasks and `bootstrap detect` and
`bootstrap check` use it. The contract of a reader is in
[`docs/design/tools.md`](../../design/tools.md) ("Workspace readers").

## mise tools

| mise tool | Version | Environments |
| --------- | ------- | ------------ |
| `flutter` | `3`     | dev, ci      |

The tool has `android` in its `depends`, `android` has `java` and `kotlin`,
and `kotlin` has `java`. Thus the sync adds the three tools, in the
environments of `flutter` (dev and ci). `flutter` gets `kotlin` through
`android`: the ktlint and detekt gates, the seeds `.config/detekt.yml` and
`.config/ktlint.editorconfig`, `setup:deps:30-kotlin` and the Kotlin LSP. The
CI of the repository installs ktlint and detekt and runs the two gates. See
[`android.md`](android.md), [`java.md`](java.md) and [`kotlin.md`](kotlin.md).

The tool declares the language server `dart-lsp`
(`dart language-server --protocol=lsp`, for `.dart`). The `dart` command comes
with the `flutter` pin. The language server is in
[`docs/design/tools.md`](../../design/tools.md) ("The `[lsp]` table").
`bootstrap lsp` lists it, and `code:lsp:check` of the `mise` tool tests that it
resolves.

## Tasks

| Task                    | Use                                                                                                                                                                         |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:20-flutter` | Install the Dart, Flutter, CocoaPods and Gradle dependencies from the lockfiles, then report the outdated ones. `--upgrade` cleans the caches and lockfiles, then upgrades. |
| `code:format:10-dart`   | Check or format the `.dart` files of `gate_files`.                                                                                                                          |
| `code:lint:20-dart`     | Analyze the `.dart` files of `gate_files`. An info also fails the task (`--fatal-infos`). `dart analyze` only reports.                                                      |

The two Dart tasks apply only when the root has `pubspec.yaml`, and only to
the `.dart` files of their list: the given files, else with `--all` every
file, else the uncommitted files. Their `# FILES` header excludes the generated
files `*.g.dart`, `*.freezed.dart` and `*.mocks.dart`. With no such file, a
task prints nothing. See [`mise.md`](mise.md#the-file-sets-of-the-gates).

`setup:deps:20-flutter` uses CocoaPods only with `ios/Podfile`, and Gradle only
with an executable `android/gradlew`. It accepts the Android licenses. It
installs `platform-tools` with `android-sdk`, which comes from the `android`
tool.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                      |
| ---------------- | ------ | -------------------------------------------------------------------------------------------------------- |
| `scripts/detect` | detect | `match` when `pubspec.yaml` has `sdk: flutter`. `none` for a `pubspec.yaml` of Dart only, or without it. |

## Contributions

| Tool     | Shared file               | Items                                                                                                                                                                                |
| -------- | ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `vscode` | `.vscode/extensions.json` | `dart-code.dart-code`, `dart-code.flutter`                                                                                                                                           |
| `claude` | `CLAUDE.md`               | The gate lines of `code:format:10-dart` and `code:lint:20-dart` (`[contributes.claude.claude_md.gates]`), and the dependency line `flutter` (`[contributes.claude.claude_md.deps]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

The tool adds no hook. The `format` hook of `dprint` and the `lint` hook of
`linter` run the Dart tasks through `code:format` and `code:lint`.

## Values

Only `env`. No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File           | Used by                                                                 |
| -------------- | ----------------------------------------------------------------------- |
| `pubspec.yaml` | `setup:deps:20-flutter`. The task skips without it.                     |
| `pubspec.lock` | `setup:deps:20-flutter`. The install uses the versions of the lockfile. |

## Adapt to the repository

1. If the repository pins a different Flutter version, tell the user.
2. Move the repository-owned `[dart]` keys of `.vscode/settings.json` (see
   "Adapt to the repository" in `vscode.md`).

## Migration

- Remove `flutter` from the repository-owned mise files. For `android-sdk`
  and `java`, see `android.md` and `java.md`.
- M16 of `migrate.md` has the move of `android-sdk` and `java` out of
  `flutter`.
- If the Gradle build uses the Groovy DSL (`*.gradle`), do the migration of
  [`kotlin-dsl.md`](../kotlin-dsl.md) when the user agrees.
