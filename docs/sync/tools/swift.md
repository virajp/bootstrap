# The `swift` tool

Swift and SwiftPM from the host Xcode or Command Line Tools (macOS only), the
SwiftLint and swift-format gates, the compile gate `code:check:60-swift`, and
the Xcode and simulator lookup of the Xcode tasks.

| Property     | Value                                                                                                                                                                                                                          |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Root only    | No                                                                                                                                                                                                                             |
| Depends      | None                                                                                                                                                                                                                           |
| Parent       | None                                                                                                                                                                                                                           |
| Default envs | dev                                                                                                                                                                                                                            |
| Hosts        | macos                                                                                                                                                                                                                          |
| Seeds        | `.config/swiftlint.yml`, `.config/swift-format.json`, `.claude/skills/swift/references/local.md`, only with `claude` skills, `.claude/skills/swiftui/references/local.md`, only with `claude` skills and `swiftui` in `skills` |

## When the tool is relevant

The tool has `hosts = ["macos"]`. `bootstrap add tool <tool…>` and the new tool
of `bootstrap replace tool <old> <new>` refuse it on a host that is not macOS,
`bootstrap add pack <pack…> --project <name>` leaves it out there, and
`bootstrap detect` does
not propose it there. `sync` and `check` do not examine `hosts`, so a Linux CI
job still syncs a repository that has the tool.

- The repository has `Package.swift` or an `*.xcodeproj`.
- The repository has the `ios/` or `macos/` folder of a Flutter app.

`bootstrap detect` runs the detect script of the tool one time, in the root. It
reads the candidate folders of the repository (down to 4 levels below the root,
without a part `testdata`, `fixtures` or `__fixtures__`), and no folder inside a
`.xcodeproj` or `.xcworkspace` bundle. It gives `match` when a folder has
`Package.swift` or an `*.xcodeproj`, and reports each such folder as a project
of the tool (see "Scripts"). Setup, `code:check:60-swift` and `test:golden` skip
each folder inside a Flutter app, for example `ios/` and `macos/` (see "Tasks").

## What the tool ships

| Path in the repository                              | Kind      | Use                                                                                                           |
| --------------------------------------------------- | --------- | ------------------------------------------------------------------------------------------------------------- |
| `.config/mise/tasks/setup/deps/60-swift.py`         | Synced    | The task `setup:deps:60-swift`.                                                                               |
| `.config/mise/tasks/code/check/60-swift.py`         | Synced    | The task `code:check:60-swift`.                                                                               |
| `.config/mise/tasks/code/lint/80-swiftlint.py`      | Synced    | The task `code:lint:80-swiftlint`.                                                                            |
| `.config/mise/tasks/code/format/50-swift-format.py` | Synced    | The task `code:format:50-swift-format`.                                                                       |
| `.config/mise/tasks/test/golden/40-swift.py`        | Synced    | The part `test:golden:40-swift`.                                                                              |
| `.config/mise/tasks/_scripts/xcode.py`              | Library   | The library `xcode.py`, with `require_xcode` and `find_xcodeproj`.                                            |
| `.config/swiftlint.yml`                             | Seed      | The SwiftLint rules. The layout rules are off for swift-format.                                               |
| `.config/swift-format.json`                         | Seed      | The swift-format rules: 4 spaces, lines of 120 characters.                                                    |
| `.config/mise/conf.d/swift/mise.<env>.toml`         | Generated | The mise config of this tool.                                                                                 |
| `.claude/skills/swift/SKILL.md`                     | Template  | The Claude Code skill `swift`. Only with `claude` skills.                                                     |
| `.claude/skills/swift/references/conventions.md`    | Synced    | The conventions of the skill `swift`. Only with `claude` skills.                                              |
| `.claude/skills/swift/references/local.md`          | Seed      | The own rules of the repository for the skill `swift`. Only with `claude` skills.                             |
| `.claude/skills/swiftui/SKILL.md`                   | Template  | The Claude Code skill `swiftui`. Only with `claude` skills and `swiftui` in `skills`.                         |
| `.claude/skills/swiftui/references/conventions.md`  | Synced    | The conventions of the skill `swiftui`. Only with `claude` skills and `swiftui` in `skills`.                  |
| `.claude/skills/swiftui/references/local.md`        | Seed      | The own rules of the repository for the skill `swiftui`. Only with `claude` skills and `swiftui` in `skills`. |

The skill files have `when = "claude.skills"`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is
`true` (the default). The `swiftui` skill also has the condition
`swift.skills:swiftui`: the repository selects it with `skills = ["swiftui"]` in
`[tools.swift]`. Each `SKILL.md` names its `references/conventions.md` and
`references/local.md`. See [`claude-tool.md`](claude-tool.md).

## mise tools

| mise tool   | Version  | Environments |
| ----------- | -------- | ------------ |
| `swiftlint` | `latest` | dev, ci      |

Swift, SwiftPM, swift-format and `sourcekit-lsp` come from the developer folder
that `xcode-select` selects: a full Xcode for a project with an
`*.xcodeproj`, or the Command Line Tools for a project with only
`Package.swift`.

The tool declares the language server `sourcekit-lsp` (`.swift`, a startup
timeout of 1000 ms) with the source `host`: no mise pin, and `code:lsp:check`
finds it with `xcrun --find sourcekit-lsp`. The language server is in
[`docs/design/tools.md`](../../design/tools.md) ("The `[lsp]` table").
`bootstrap lsp` lists it, and `code:lsp:check` of the `mise` tool tests that it
resolves.

The tool also sets `os = "macos"` in `[mise_env.ci.settings]`. The `mise` tool
sets `os = "linux"` for ci, and `conf.d/swift/` loads after `conf.d/mise/`, so
this value wins.

## Tasks

| Task                          | Use                                                                                                                                                                              |
| ----------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `setup:deps:60-swift`         | Resolve the SwiftPM and Xcode package dependencies from `Package.resolved` in each run folder, then report the outdated ones. `--upgrade` resolves them again within the ranges. |
| `code:format:50-swift-format` | Check the format of the `.swift` files with `swift format lint --strict`, in the run folder of each file. `--fix` formats them.                                                  |
| `code:check:60-swift`         | The type check: compile each run folder that holds a file of the list, with `xcodebuild` for an Xcode project, else with `swift build`. No `--fix`.                              |
| `code:lint:80-swiftlint`      | Lint the `.swift` files with `swiftlint lint --strict`, in the run folder of each file. A warning is a failure.                                                                  |
| `test:golden:40-swift`        | A part of `test:golden`. Compare the views of each Xcode app against their golden images. `--record` records them again, then compares.                                          |

The swift entries have no `requires_found`: a repository with only an Xcode
project keeps the tasks.

The run folders of each task come from `helpers.project_folders("swift",
("Package.swift", "*.xcodeproj"))`: the declared projects of the tool
(`[tools.swift].projects`), else each folder with a `Package.swift` or an
`*.xcodeproj` in the git file list, down to 4 levels, without a `testdata`,
`fixtures` or `__fixtures__` part. A folder inside an `.xcodeproj` or
`.xcworkspace` bundle is not a candidate, and `*.xcworkspace` is not a manifest
name. A declared project with neither name gives one warning, and the task skips
it. The tool has no workspace reader. `setup:deps:60-swift`,
`code:check:60-swift` and `test:golden:40-swift` skip each folder inside a
Flutter project, for example `ios/` and `macos/`: `setup:deps:20-flutter` owns
it. SwiftLint and swift-format check the `.swift` files of that folder.

`setup:deps:60-swift` prints the header "Installing the Swift dependencies
..." ("Upgrading the Swift dependencies ..." with `--upgrade`), then one
subheader "in <folder> ..." for each run folder ("in the root ..." for the
root). It applies to `Package.swift` and to one `*.xcodeproj` of the folder,
and runs for both when both exist. More than one `*.xcodeproj` in a run folder
fails the task.

- `Package.swift`: a normal run is
  `swift package resolve --force-resolved-versions`. `--upgrade` runs
  `swift package update`. After the install, in each run, the subheader
  "Checking for outdated Swift dependencies in <folder> ..." runs
  `swift package update --dry-run`. A report that exits with a code that is
  not 0 gives one warning line, and the task continues.
- `*.xcodeproj`: a normal run is `xcodebuild -resolvePackageDependencies` with
  `-onlyUsePackageVersionsFromResolvedFile`, and the packages go to
  `.build/SourcePackages` of the run folder. `--upgrade` removes the
  project's `Package.resolved` and resolves again within the ranges, because
  `xcodebuild` has no update command. If the resolve fails, the task puts the
  old file back. An Xcode project has no outdated report.

On a host that is not macOS, the task prints nothing and exits 0. Thus `setup`
on a Linux CI host continues. It uses the developer folder that
`xcode-select` selects. An `*.xcodeproj` needs a full Xcode, and the task
fails when no Xcode is selected. A repository with only `Package.swift` needs
only the Command Line Tools, and the task fails when `swift` is not
available. A failed command prints one error line with the command, the
folder and the exit code, and the task exits with that code.

`code:lint` and `code:format` run SwiftLint and swift-format. Each of the two
gates skips without its tool (SwiftLint from mise, swift-format from the host)
and without a `.swift` file. The SwiftLint gate skips only when the mise config
does not declare SwiftLint. A declared tool that mise cannot find fails the
gate. Each of them gets its files from `gate_files`: the given files, else with
`--all` every file, else the uncommitted files. Its `# FILES` header takes the
`.swift` files and skips `*.generated.swift`, `.build/`, `.swiftpm/`, `Derived/`
and `DerivedData/`. Each file goes to the deepest run folder that holds it
(`helpers.project_of`). A file outside each run folder is not checked; with
`--debug`, the gate prints the line `drop <file>: outside each run folder` on
stderr. The gate runs once in each run folder, with the subheader "in <folder>
...". Each path is relative to the run folder and starts with `./`, so the tool
does not read a file name that starts with `-` as an option. The tool gets the
list through `xargs -0`, so a failure exits with the code of `xargs`. SwiftLint
and swift-format get only that list and the config file of the root, so the
`excluded` paths of the seed `.config/swiftlint.yml` do not act in a gate run:
put a path exclude in `code_files.excludes` of `[tools.mise]`. See
[`mise.md`](mise.md#the-file-sets-of-the-gates).

`code:check:60-swift` compiles projects, not files. It gets its list from
`gate_files` too, and its `# FILES` header also takes `Package.resolved` and
`*.pbxproj`. Each file selects the deepest run folder that holds it, and the
gate compiles each selected folder one time, under the header "Checking the
types with swift ..." and the subheader "in <folder> ...". It gives no file list
to the tool. Without the `swift` command, it prints nothing and exits 0.

- A folder with an `*.xcodeproj`, also when it has a `Package.swift`, runs
  `xcodebuild build-for-testing` with the project, the scheme `XCODE_SCHEME`
  (else the name of the project) and a generic destination of
  `SIMULATOR_PLATFORM` (else the iOS simulator), so it needs no simulator
  device. It builds in `.build/` of the folder, without code signing, and with
  the package versions of `Package.resolved`. With `check_tests = false` of
  `[tools.swift]`, the action is `build`.
- It compiles only the test targets that are in the test action of the scheme.
  With Xcode 27.2, `build-for-testing` exits 0 for a scheme with no tests. Thus
  the gate does not find a type error in a test target outside the scheme.
- More than one `*.xcodeproj` in a folder, no full Xcode, or another Xcode than
  `XCODE_VERSION` stops the gate with code 1.
- The gate builds with `-project`, as `test:golden:40-swift` does. A project
  that compiles only through an `*.xcworkspace` fails. Exclude its folder with
  `code_files.check.excludes` of `[tools.mise]`.
- Another folder with a `Package.swift` runs `swift build --build-tests
  --force-resolved-versions`, or with `check_tests = false` `swift build
  --force-resolved-versions`. A package with dependencies needs a current
  `Package.resolved`: the gate fails on a lockfile that is out of date, and
  never changes it.
- `swift build` compiles for the Mac. A package that builds only for iOS fails:
  exclude its folder with `code_files.check.excludes`.
- When a build with the tests fails, the gate also prints one info line that
  names `check_tests = false`. A Mac with only the Command Line Tools has no
  XCTest, so a package with XCTest tests fails there. The gate does not build
  again without the tests.

`test:golden:40-swift` has only the flag `--record`, because `test:golden`
passes the same arguments to each part. The other options are env values,
with a default:

| Value                   | Use                                                                                |
| ----------------------- | ---------------------------------------------------------------------------------- |
| `XCODE_SCHEME`          | The scheme whose test action holds the target. The name of the project by default. |
| `XCODE_SNAPSHOT_TARGET` | The snapshot test target to run, `SnapshotTests` by default.                       |
| `SIMULATOR_*`           | The simulator to render on. See `_scripts/xcode.py` below.                         |

- The part applies to each run folder with an `*.xcodeproj`. Without one, it
  prints nothing and exits 0.
- More than one `*.xcodeproj` in a folder fails it through `find_xcodeproj`,
  and no Xcode fails it through `require_xcode`.
- A project whose `xcodebuild -list` has no target `XCODE_SNAPSHOT_TARGET` is
  skipped. With no project left, the part prints nothing and exits 0.
- It runs `xcodebuild test -only-testing:<target>` with the packages of
  `Package.resolved`, in the run folder of each project. On a platform other
  than macOS, it needs `SIMULATOR_DEVICE` and `SIMULATOR_OS`, else it fails.
  For iOS, `require_xcode` finds them. `--record` records each golden first,
  then compares against the new ones. The failed comparisons leave their
  images in `.build/snapshot-artifacts` of the run folder.

`code:check:60-swift` reads `XCODE_SCHEME` and `SIMULATOR_PLATFORM` too, with
the same defaults.

The library `_scripts/xcode.py` is for the Xcode tasks, for example
`test:golden:40-swift`. `require_xcode(task)` fails when no Xcode is selected.
Then it sets the four values in `os.environ` and returns them as a dict. A value
that the repository sets wins:

| Value                | Without a value of the repository                                                                                                                                              |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `XCODE_VERSION`      | The selected Xcode. If the repository sets it, the selected Xcode must be that version, else the task fails. `code:check:60-swift` has the same rule, without `require_xcode`. |
| `SIMULATOR_PLATFORM` | `iOS`                                                                                                                                                                          |
| `SIMULATOR_OS`       | The newest available iOS runtime that has an iPhone of the rule below.                                                                                                         |
| `SIMULATOR_DEVICE`   | The available iPhone of that runtime with the highest model number and no other word in its name, for example `iPhone 17`.                                                     |

`find_xcodeproj(task, folder=None)` returns the one `*.xcodeproj` of the
folder (a path relative to the root), as a path relative to the root. Without
a folder, it uses the root. It prints nothing on success, and fails for none
or more than one.

## Scripts

The sync runs the scripts of the tool from the clone, and never copies them.

| Script           | Kind   | Use                                                                                                                      |
| ---------------- | ------ | ------------------------------------------------------------------------------------------------------------------------ |
| `scripts/detect` | detect | `match` with a `Package.swift` or an `*.xcodeproj` in a candidate folder, else `none`. Its `projects` are those folders. |

## Contributions

| Tool     | Shared file               | Items                                                                                                                                                                                                                  |
| -------- | ------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `vscode` | `.vscode/extensions.json` | `swiftlang.swift-vscode`                                                                                                                                                                                               |
| `claude` | `CLAUDE.md`               | The gate lines of `code:check:60-swift`, `code:format:50-swift-format` and `code:lint:80-swiftlint` (`[contributes.claude.claude_md.gates]`), and the dependency line `swift` (`[contributes.claude.claude_md.deps]`). |

The `claude` tool writes each line into the bootstrap section of
`CLAUDE.md`, only when the repository selects `claude`. See
[`claude-tool.md`](claude-tool.md).

## Values

The keys of `[tools.swift]` in `.config/bootstrap/tools.toml`:

| Key           | Use                                                                                                             |
| ------------- | --------------------------------------------------------------------------------------------------------------- |
| `env`         | The environments of the tool.                                                                                   |
| `projects`    | The declared projects of the tool (see "Tasks").                                                                |
| `check_tests` | Whether `code:check:60-swift` also compiles the test code. The default is `true`. `code:lint` does not read it. |
| `skills`      | A list of the optional skills of the tool. The one choice is `swiftui`. The default is `[]`.                    |

No questions. The keys of the values file are in
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File                                          | Used by                                                                                                         |
| --------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| `.config/mise/conf.d/zz-repo/mise.<env>.toml` | Optional. `XCODE_VERSION`, `XCODE_SCHEME`, `XCODE_SNAPSHOT_TARGET` and the `SIMULATOR_*` values in its `[env]`. |

## Adapt to the repository

1. The tool is for macOS only. There is no Linux toolchain. On a different
   host, `setup:deps:60-swift` skips. If the user develops on a different
   platform, tell the user.
2. For an `*.xcodeproj`, Xcode must be installed and selected:
   `sudo xcode-select -s /Applications/Xcode.app`. A repository with only
   `Package.swift` needs only the Command Line Tools:
   `xcode-select --install`.
3. Commit `Package.resolved` (for an `*.xcodeproj`, the file in
   `<project>/project.xcworkspace/xcshareddata/swiftpm/`). A normal run of
   `setup:deps:60-swift` installs only the versions that it names, and
   `code:check:60-swift` builds with them. The task does not read an
   `*.xcworkspace` or its `Package.resolved`.
4. In a Flutter app, `setup:deps:20-flutter` handles the `ios/` and `macos/`
   folders, and `setup:deps:60-swift` skips them. If the repository has more
   than one Swift project, declare them in `[tools.swift].projects`, or let the
   tasks find each folder with a `Package.swift` or an `*.xcodeproj`.
5. If the repository records golden images or needs one Xcode, set
   `XCODE_VERSION`, `SIMULATOR_PLATFORM`, `SIMULATOR_OS` and
   `SIMULATOR_DEVICE` in the `[env]` of
   `.config/mise/conf.d/zz-repo/mise.dev.toml`. A golden image is correct for
   one device only, and two machines can find two different simulators.
6. If the repository has its own SwiftLint or swift-format config, tell the
   user. SwiftLint and swift-format read only `.config/swiftlint.yml` and
   `.config/swift-format.json`.
7. If the app uses SwiftUI, ask the user whether to add `swiftui` to `skills`.
   The pack `swift-app-swiftui` also does this: see
   [`packs/stack-packs.md`](../packs/stack-packs.md).
8. To run the gates in CI, set `env = ["dev", "ci"]` in `[tools.swift]`.

   **CAUTION:** With `swift` in ci, mise downloads macOS binaries for each
   tool in ci. Thus each CI job of the repository must run on a macOS runner,
   for example `macos-latest` of GitHub Actions, or `saas-macos-medium-m1` of
   GitLab (beta, Premium and Ultimate only).

## Migration

- Delete the old stackgen copies: `conf.d/swiftlint/` and `conf.d/swiftui/`,
  and the task `code:lint:swift-format`. The format step 4 of
  `bootstrap migrate` deletes them, or asks.
- The format step 4 removes the old `test/golden` task of the swiftui pack of
  stackgen, at its old path or at `test/golden/50-local`. It knows each
  released version by its sha256 (`replaces`). A copy that the repository
  changed stays: compare it with the part, and delete it when the part does
  its job, else both run. The old `--target`, `--scheme` and simulator flags
  are now the env values above.
- The old `.config/swiftlint.yml` and `.config/swift-format.json` of stackgen
  stay as they are: the sync does not write a seed that exists.
- The tool step of `claude` deletes the old stackgen copy of
  `.claude/skills/swift/`, or asks about it.
- `code:check:60-swift` is a new gate. The tool step of `mise` asks about an
  own `code:check` task.
- An own copy of the skill `swiftui`: the next sync with `swiftui` in `skills`
  writes `SKILL.md` and `references/conventions.md` over it. Move the own rules
  to `references/local.md`. The other files of the folder stay.
