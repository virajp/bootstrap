<!-- Shared with bootstrap: repo/tools/claude/files/CLAUDE.md.merge.toml. -->
<!-- A change in this file stays. A removed bootstrap item comes back at the next -->
<!-- sync, unless .config/bootstrap/tools.toml has an override for it. -->
<!-- bootstrap:start - the next sync writes this part again, and a change in it is lost -->

**Tasks**

- Run a task with `mise run <task>`, and list the tasks with `mise tasks`.
- The aggregate tasks are `setup`, `setup:deps`, `setup:secrets`, `code`,
  `code:format`, `code:check`, `code:lint`, `code:sec`, `code:precommit`,
  `test`, `test:e2e` and `test:golden`.
- A part of an aggregate has a number prefix for its run order, for example
  `code:lint:NN-<name>` or `setup:deps:NN-<name>`.
- To add a tool, run `bootstrap add tool <tool>`. Do not run a bare
  `mise use`, and do not edit a synced file (a file with the
  `Synced from bootstrap` header) by hand.
- Prefix each tool call with `mise x --`, for example `mise x -- dprint check`.
- An own task is a Python uv script below `.config/mise/tasks/` that imports
  `helpers` from `_scripts/`.

**Dependencies**

- Install the dependencies with `mise run setup`, and upgrade them with
  `mise run setup --upgrade`. Do not run the package manager directly.
- Write a range in the manifest. The lockfile holds the exact version.
- Ask the user before you add a dependency: name it and what it is for.
- For a merge conflict in a lockfile, take one side, then install again with
  `mise run setup`.
- Each go.mod folder is its own module: mise run setup downloads and verifies
  the versions of go.sum, and mise run setup --upgrade takes the newest minor
  and patch versions (a major is a new module path). Commit go.mod and go.sum
  together.
- mise run setup installs from the lockfile and fails when it does not agree
  with its package.json; after an edit of a package.json, run mise run setup
  --upgrade, which writes the lockfile inside the ranges and never edits a
  range, and commit both files.
- Python comes from mise: never run uv python install and never pin a Python
  version in uv; use uv sync --locked through mise run setup, never --frozen by
  hand.

**Gates**

- `code:check:40-go`: go vet compiles each Go module and its tests.
- `code:check:50-pyrefly`: pyrefly checks the types of the Python files, in a
  repository with a `pyproject.toml`.
- `code:check:80-tsc`: tsc --noEmit checks the types of each folder with a
  tsconfig.json.
- `code:format:05-dprint`: dprint checks the format of each file type that
  `dprint.jsonc` configures.
- `code:lint:05-linter`: the house linter (`@virajp.dev/linter`) lints the
  TypeScript, JavaScript, JSON, YAML, TOML, Markdown, CSS, HTML and Astro files.
- `code:lint:06-shellcheck`: ShellCheck finds the problems of severity warning
  or higher in the shell scripts.
- `code:lint:40-go`: golangci-lint lints each Go module.
- `code:lint:45-gomod`: each `go.mod` and `go.sum` must be tidy.
- `code:lint:60-bootstrap`: bootstrap check validates the values in
  `.config/bootstrap/`.
- `code:lint:70-ruff`: ruff lints the Python files, in a repository with a
  `pyproject.toml`.
- `code:lint:90-uv`: each `uv.lock` must agree with its `pyproject.toml`.
- `code:lint:91-node`: each pnpm or aube lockfile must agree with its
  package.json; mise run setup --upgrade writes it.
- `code:sec:10-gitleaks`: gitleaks finds secrets in the files and in the staged
  changes; its seed is `.config/gitleaks.toml`: fix the code, not the seed.
- `code:sec:20-grype`: grype finds the known vulnerabilities of the
  dependencies; its seed is `.config/grype.yaml`: fix the code, not the seed.
- `code:sec:30-osv-scanner`: osv-scanner finds the known vulnerabilities of the
  lockfiles and of the container images in the OSV database; its seed is
  `.config/osv-scanner.toml`: fix the code, not the seed.

<!-- bootstrap:end - add own text below this line -->

# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with
code in this repository.

## Purpose

This repository is the source of shared files for other repositories. Its only
application code is the sync engine in `cli/`: the Go module of the
engine, the CLI `bootstrap`. Its tests are Go tests in `cli/` and in `e2e/`,
and the task `test` runs them (see "Tests").
Other repositories copy files from it with their own `setup:configs` task. Read
`docs/design/index.md` for the contract of the sync.

## The engine is a platform: it knows no tool except mise and git

The engine `bootstrap` (`cli/`) is a platform. It knows no tool, except its
two frame tools:

- mise: bootstrap does not operate without mise, so the engine can generate
  the mise config, run `mise x` and read the mise paths.
- git: each consumer is a git repository, so the engine can run `git` for its
  own needs: the clone of bootstrap, the state of the repository, its members
  and its branches. The `git` tool of the catalog is not a frame tool: the
  engine does not write its values or its config, and it names no branch,
  for example `main` or `develop`.

All other knowledge of a tool is in the catalog, in the folder of that tool
(`tools.toml`, `files/`, `tasks/` and `scripts/`). This knowledge includes:

- The names of tools, apps, forges and agents, for example git, GitHub,
  1Password or Homebrew.
- Their paths, sockets, commands, keys and values.
- Task groups, ports, env names, branch names, package kinds, pack names and
  tool history. The one exception is the frame pack name `base`: the engine
  selects the required members of the pack `base`, and a side with no pack
  `base` selects no pack automatically (see
  `docs/memory/decisions/2026-12-13-base-pack-frame-name.md`).

Before you change `cli/`, find a solution in the catalog. Change the engine
only for a generic capability that names no tool and no domain, that each
tool can use, and that the catalog cannot give. For example, a list of the
SSH keys of a user is a detect script of the `git` tool that prints the keys;
the engine only shows the lines of a detect. `TestEngineNamesNoTool` and
`TestEngineNamesNoGitValue` examine a part of this rule: the second fails a
word that equals a value of the `git` tool (`core_branch_candidates`,
`[defaults]`, `[choices]`) or the via of an `[installers.<via>]` table of a
Mac tool. See
`docs/design/cli.md` ("The engine knows features, not
tools") and
`docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md`.

## Layout rule

The shared files of a repository are in `repo/tools/<tool>/`, one folder for
each tool: a `tools.toml`, the config files and merge specs in `files/`, the
task files in `tasks/`, the scripts in `scripts/` and the migration steps of
the tool in `migrations/` (`<N>.py` for the top-level `version = N` of its
`tools.toml`, and an optional `remove.py`). Each file of `files/` and
`tasks/` has an entry in `tools.toml`. A tool folder can also hold a Claude
Code skill in `files/.claude/skills/<skill>/`, with the condition
`claude.skills`
on each entry (see `docs/design/tools.md`, "Skills"). The `claude` tool of
`repo/tools/` owns the bootstrap section at the top of the `CLAUDE.md` of a
consumer, and the other tools add its dependency and gate lines. The engine runs
a script from the clone
and never copies it; this is also true for each migration script. The packs are
in
`repo/packs.toml`, outside each tool folder, so the
sync never copies it. The examples are in `repo/examples/`. The Mac tools are in
`macos/tools/<tool>/`, one folder for
each tool, and their packs are in `macos/packs.toml`. These
files are for this repository only:

- At the root: `README.md`, `CLAUDE.md` (except its bootstrap section, which
  the sync writes), `LICENSE`, `dprint.jsonc` (with the
  excludes of this repository), `eslint.config.mjs` and `go.mod` (the Go
  module of the end-to-end tests).
- `e2e/`: the end-to-end tests, Go tests of the root module (see "Tests").
- `repo/migrations/` and `macos/migrations/`: the format steps of each side
  (`<N>.py`; the newest repo format is 4 and the newest Mac format is 4), the
  frozen packs of the old format steps (`packs-v2/`), the prompt template
  `prompt.md.tmpl`, and the guarded library `repo/migrations/_migrate.py` that
  each step uses. `bootstrap migrate` and `bootstrap mac migrate` run them from
  the clone, so the sync never copies them. See `docs/design/cli.md` ("The
  migration scripts").
- `cli/`: the engine of the sync. It is not a tool, so the sync never
  copies it to a consumer. It is the Go module
  `github.com/virajp/bootstrap/cli` (`go.mod`, `cmd/bootstrap/` and
  `internal/`), the CLI `bootstrap` with the commands `migrate`, `tui`, `check`,
  `sync`, `questions`, `detect`, `add`, `remove`, `replace`, `list`, `config`
  (`get`, `set`, `unset` and `show` of a value or an own pack of
  `.config/bootstrap/`), `settings`, `contract`, `catalog`, `describe`, `lsp`
  and the group `mac` (`mac config` reads and writes `config_repo`, the own
  packages and the keys of the tools of `macos.toml`), and the hidden command
  `toml` (the TOML writer of the migration scripts, not for users). A plugin
  reads and drives it through the JSON envelope of `--json`: see
  `docs/design/cli.md` ("The JSON contract"). No Go file of the engine names a
  tool: `TestEngineNamesNoTool` examines this rule, and
  `TestEngineNamesNoGitValue` examines the values of the `git` tool and the vias
  of the `[installers.<via>]` tables. The engine also names no other domain
  knowledge (task groups, ports, task paths, env names, branch names, package
  kinds, pack names, tool history): the tool config owns it (see
  `docs/memory/decisions/2026-11-28-engine-names-no-domain-knowledge.md`). The
  pack name `base` is a frame name of the engine (see
  `docs/memory/decisions/2026-12-13-base-pack-frame-name.md`).
- `docs/design/`: the contract of the sync, one place for each rule (see "Where
  the rules are"). `docs/plans/`: the vwf plan index.
- `.config/mise/tasks/test/`: the parts of `test` of this repository: the
  task `test:10-go` (`10-go.py`), the runner (`50-local.py`) and the task
  `test:60-python` (`60-python.py`). They are Python
  uv scripts (see "Task scripts"). They are not in `repo/tools/` or
  `macos/tools/`, so no consumer gets them.
- `.github/workflows/release-engine.yml` and `cli/VERSION`: the release
  of the Go engine and the minimum version that a clone needs. A signed tag
  `bootstrap@X.Y.Z` on `main` starts the
  release, and the workflow writes `VERSION`. Do not edit `VERSION` by hand. See
  `docs/design/cli.md` ("The release of the engine").
- `.config/mise/tasks/vorssaint/diff.py`: the task `vorssaint:diff`. It compares
  a Vorssaint backup file with the defaults of `macos/tools/vorssaint/`, and
  exits 1 when a key differs or is missing.
- `macos/setup`: the bash script that prepares a new Mac, which the owner runs
  with `curl … | sh`. See `docs/design/mac.md` ("The entry tasks").
- `macos/fixtures/`: the fixtures of `e2e/mac`.
- `macos/examples/macos.toml`: the sample values file of the Mac side, and the
  model of `e2e/macostools`. A change to a Mac tool also changes this file
  when the tool needs a value or a selection, because `e2e/macostools` fails
  for an unselected tool.

`repo/examples/<example>/` holds sample values files (`repo.toml` and
`tools.toml`, the files of `.config/bootstrap/`), one folder for each
repository shape: `polyrepo`, `polyrepo-main`,
`polyrepo-develop`, `monorepo`, `repo-submodules` and `repo-siblings`.
`repo-submodules` also has the two files in each submodule folder, and
`repo-siblings` has them in each sibling folder only. The sync never
copies or generates them. `docs/sync/index.md` and `docs/sync/vwf.md`
use them as the model of a values file, so a change to the contract of the
values file changes the examples in the same commit.

Each example has an empty `bootstrap_commit`, so a consumer that copies an
example gets no wrong value: the sync replaces the empty line with the
commit of its sync. `e2e/repo/migrate` runs `bootstrap sync --dry-run` with each
example, in a consumer with its members. That case finds an unknown tool, a
wrong member, a wrong shape and an unknown key, because the schema of the
values refuses one.

`docs/sync/` tells an AI agent how to adopt `bootstrap` in a consumer
repository, how to bring it up to date, and how to add and remove tools after
the adoption. After the adoption, `setup:configs` (`bootstrap sync`) keeps the
consumer in sync.

- `docs/sync/index.md`: the adoption prompt. It runs
  `bootstrap questions --json` (the questions are in `.data` of the
  envelope), then `bootstrap migrate --answer …` and
  `bootstrap add tool <tool…> --answer …`, and
  `bootstrap add pack <pack…> --project <name>` for each stack pack, which also
  records the packs of an adopted repository. It also brings an adopted
  repository up to date with `bootstrap migrate`.
- `docs/sync/kotlin-dsl.md`: the static prompt that migrates a Gradle build
  from the Groovy DSL to the Kotlin DSL. `vwf.md` and the "Migration"
  sections of `kotlin.md`, `android.md` and `flutter.md` send an agent there.
- `docs/sync/vwf.md`: the entry point for the vwf plugin. It accepts the
  `init`, `add`, `remove`, `add plugins` and `remove plugins` instructions. A
  plugin names this path and no other bootstrap path.
- `docs/sync/stackgen.md`: the prompt that a user runs one time in a
  repository that the stackgen plugin shaped (with
  `.claude/stackgen/lock.yaml`), after the release of the new vwf. It maps each
  row of the lockfile to a tool, a skill or a service, deletes the old copies
  below `.claude/`, selects the tools and their values, and removes
  `.claude/stackgen/`.
- `docs/sync/tools/<tool>.md`: one file for each folder in `repo/tools/`, with
  the same sections in each file. The file of the `claude` tool is
  `claude-tool.md`, because a file system that ignores case reads `claude.md`
  as `CLAUDE.md`.
- `docs/sync/packs/`: the packs of `repo/packs.toml`, with the tools that they
  add and the questions of the adopting AI. `base` has its own file, `base.md`,
  and the stack packs share one, `stack-packs.md`.

`docs/setup/` tells an AI agent how to adopt `bootstrap` on a Mac, and how to
bring the Mac up to date with `bootstrap mac migrate`. After the adoption, the
task
`updateall:configs` (`bootstrap mac sync`) keeps the Mac in sync. The sync never
copies this folder.

- `docs/setup/index.md`: the Mac adoption prompt. It does the first adoption,
  and it brings a Mac up to date with `bootstrap_commit`.
- `docs/setup/migrate-dotfiles.md`: the method that moves a Mac from the symlink
  model of `macos-setup/dotfiles/` to `macos.toml` and the Mac sync.
- `docs/setup/tools.md`: the reference of the Mac tools, with one section for
  each folder in `macos/tools/`.

This repository is also a consumer of its own `base` pack and of the `claude`
tool. Its values are in `.config/bootstrap/`. `setup:configs` writes
the synced copies at the root (`.config/`, `.vscode/`, `.gitignore`,
`.gitattributes`, the bootstrap section at the top of `CLAUDE.md` and
`.claude/skills/`). Do not edit a synced copy. Change the
file in `repo/tools/<tool>/`, push it, then run `mise run setup:configs` here
too.

## Where the rules are

Each rule of the sync has one place in `docs/design/`. Read the doc before you
change the path:

- Read `docs/design/cli.md` before you change `cli/`.
- Read `docs/design/repo.md` before you change `cli/internal/repo`
  or the entry tasks of `repo/tools/mise/`.
- Read `docs/design/mac.md` before you change
  `cli/internal/macos` or the entry tasks of `macos/tools/mise/`.
- Read `docs/design/packs.md` before you change `repo/packs.toml` or
  `macos/packs.toml`.
- Read `docs/design/tools.md` and `docs/design/mise.md` before you change a
  `tools.toml`. `docs/design/mise.md` also holds
  `cli/internal/misegen`.
- Read `docs/design/bootstrap-config.md` before you change the keys of
  `.config/bootstrap/` or `cli/internal/schema`.
- Read `docs/design/fnox.md` before you change fnox.
- Read `docs/sync/index.md` before you change `docs/sync/`.
- Read `docs/setup/index.md` before you change the Mac adoption.
- Read `docs/setup/migrate-dotfiles.md` before you change the migration from
  `dotfiles/`.
- Read `docs/setup/tools.md` before you change a tool in `macos/tools/`.

Each shipped file that is neither a seed nor a merge source starts with the
`Synced from bootstrap` header: see `docs/design/tools.md` ("The header of a
source file").

## Task scripts

Task scripts are in `repo/tools/<tool>/tasks/`, each with a `[tasks."<path>"]`
entry in its `tools.toml`. The key is the path below `.config/mise/tasks/` in a
consumer. mise uses that path as the task name, for example
`git/merge/develop.py` is `git:merge:develop`. A `_default.py` file is the task
for the directory name. The `mise` tool ships each `_default.py`. A leaf task of
a group that an orchestrator runs with `own_tasks` (`code:format`, `code:check`,
`code:lint`, `code:sec`, `setup:deps`, `setup:secrets`, `test`, `test:e2e`,
`test:golden`) has a number prefix for its run order, for example
`code:lint:70-ruff`. The groups come from `dispatches` on the task entries of
the `mise` tool, and a leaf part matches its `part_pattern` (`^[0-9][0-9]-.`).
`own_tasks` skips a file without the prefix, and a helper file of a group folder
starts with `_`. Each task file is a Python uv script with the `.py` extension,
and a template is `<name>.py.tmpl`. mise removes `.py` from the task name when
no file without the extension has that name, so the part `70-ruff.py` is the
task `code:lint:70-ruff`, and `_default.py` is the task for the directory name.
The `mise` tool ships `test`, `test:e2e`, `test:golden`, `setup:deps` and
`setup:secrets` as dispatchers: each passes its arguments unchanged to each
part. With no part, a test dispatcher prints one line and a setup dispatcher
prints nothing; both exit 0. `setup` and `git:worktree:setup` run
`setup:secrets` and `setup:deps`, not their parts. See `docs/design/tools.md`
("The `[tasks]` table").

The rules of this section are for the tasks of `repo/tools/`, of
`macos/tools/<tool>/tasks/` and the own tasks of this repository. A Mac task
differs in these points:

- A Mac task that uses a function of the Mac library imports `helpers.py` of
  `macos/tools/mise/`, not the library of `repo/tools/`. The tasks
  `func:claude`, `func:code` and `keychain:delete` use no function of it, so
  they do not import it. The Mac library has the print functions
  (`print_header`, `print_subheader`, `print_wait`, `print_newline`,
  `print_error`, `print_success`, `print_warn`, `line_sep`), `took` (the text
  of a time in seconds), `task_exists` and `run_task_if_exists`, and no `tool`
  or `has_tool`. A
  Mac task calls a mise tool with `mise x --` (`dprint` in `updateall`), and
  finds each other command with `shutil.which`, for example `brew`, `claude`
  and `security`.
- Its preamble uses the user path:
  `sys.path.insert(0, os.path.expanduser("~/.config/mise/tasks/_scripts"))`.
- The entry task `updateall:configs` imports no library and reads its flags
  from `sys.argv`, because it runs under `mise run` and directly, with uv on
  PATH. See `docs/design/mac.md` ("The entry tasks").

- `_scripts/` contains libraries, not tasks. Each library is a Python module.
  A task imports a module (see "Python tasks" below).
  - `helpers.py`: the print functions (`print_header`, `print_success`,
    `print_wait`, and others), `bootstrap_get`, `tool_value`, `members`,
    `gate_files`, `usage_files`, `tool`, `has_tool`, `gate_tool`,
    `has_own_task`, `own_tasks`, `tool_projects`, `tracked_folders`,
    `glob_members`, `project_folders`, `project_of`, `run_tool`, `build_root`
    and `in_flutter_project`. Use these functions for all task output.
    `bold=True` makes a status line bold, and `file=sys.stderr` writes it on
    stderr. Each print function flushes its stream. `print_header` also creates
    the file that `BOOTSTRAP_GATE_RAN` names, when the variable is set and not
    empty (see rule 14 of "Task output"). A value of `.config/bootstrap/` has
    two readers. `bootstrap` is for a developer machine only, and CI does not
    install it (`disable_tools` of the `ci` layer of the `mise` tool), so a task
    that runs in CI uses `tool_value`. `tool_value(tool, key, default=None)`
    reads `tools.toml` of the values folder (`BOOTSTRAP_VALUES`, else
    `.config/bootstrap/`) with `tomllib`: `[overrides.tools.<tool>]` wins over
    `[tools.<tool>]`, else it returns `default`, which the caller gives as the
    `[defaults]` value of the tool. It applies no contribution and no derived
    value. A `tools.toml` that is missing or not valid TOML stops the task with
    `sys.exit(2)`. Today `setup:deps:70-pinact`, `code:sec:30-osv-scanner` and
    the `code:check` gates with the value `check_tests` use it.
    `bootstrap_get(key, repo=None)` is the reader of each other value, for a
    task that runs on a developer machine only: it returns the JSON answer of
    `bootstrap config get` as a dict (read `["value"]`), with `BOOTSTRAP_BIN`,
    else `mise x -- bootstrap`. A read failure stops the task with
    `sys.exit(1)`. No engine that answers (none, or one older than 4.0.0), an
    engine that refuses the read with code 2 (for example a `tools.*` key with
    no catalog, because `get` never fetches), another code or an answer that is
    not JSON stop it with `sys.exit(2)`. `core_branches(repo=None)` returns the
    list `core_branches`, and `default_branch(repo=None)` the base of each
    change: `default_branch`, else `develop` or `main` when it is a core branch,
    else the first core branch. `members(repo=None)` returns the submodule and
    sibling members of `[members.*]` as a list of `(name, folder, label, url)`
    tuples, and stops the task in the same way. `gate_files(gate, *args)` runs
    `gate_files.py` with `sys.executable` and returns the path of the list file.
    `usage_files()` returns the variadic `[files]` argument as a list
    (`shlex.split`). `tool(*args, **kwargs)` and `has_tool(name)` are the `mise
    x --` rule (see below). `tool_projects(tool)` returns the declared projects
    of a tool as a sorted list of `(name, folder)` tuples: each name of
    `[tools.<tool>].projects` of `tools.toml`, with the folder of
    `[projects.<name>]` of `repo.toml`, read with `tomllib` as `tool_value`
    reads; a bad file, list or name, and a folder that is absolute or has a `..`
    part after `posixpath.normpath`, stop the task with one `print_error` line
    and `sys.exit(2)`. `tracked_folders(folders, root=None)` returns the folders
    of the list that hold a file that `git ls-files -z --cached --others
    --exclude-standard` lists in `root`, else in `MISE_PROJECT_ROOT`, with no
    part `.git`, `.config`, `node_modules` or `vendor`, in the order of the
    list; a git failure stops the task with the code of git. `glob_members(root,
    folder, patterns, marker)` returns the members of a workspace: the folders
    below `folder` of that git file list that the patterns name (a pattern that
    starts with `!` excludes; `*`, `?`, `[...]` and `\` of Go `path.Match`
    within one path part, and `**` across parts) and that have
    `<member>/<marker>` in the list, sorted and relative to `root`. It never
    walks the file system. `project_folders(tool, names, reader=None,
    gradlew=True, skip_flutter=False)` returns the run folders of a language
    task and its warnings as a tuple `(folders, warnings)`: `folders` is a
    sorted list of POSIX paths relative to the root (`.` for the root), and it
    prints nothing, so the task prints each warning with `print_warn` after its
    header. `names` is a tuple of manifest names, matched against the git file
    list, never the file system; a name with `*` matches a file or folder name
    of the folder (`*.xcodeproj`). With the declared projects of
    `tool_projects(tool)`, the candidates are their folders (a folder with no
    manifest name gives one warning and is skipped); else (the fallback) the
    root and each folder of the git file list down to 4 levels with a manifest
    name, without a part `testdata`, `fixtures` or `__fixtures__` and not inside
    a `.xcodeproj` or `.xcworkspace` bundle. With a Gradle settings name in
    `names`, a declared folder gives its build root, and a declared Flutter
    project also its `android/` folder; with `gradlew`, a Gradle run folder
    needs an executable `gradlew` (an included build without one is dropped with
    no warning; another folder gives one warning and is skipped), and
    `gradlew=False` (the ktlint and detekt gates) skips that check; the two
    Gradle `code:check` gates also use it, to find a changed file of a build
    with no `gradlew`. `skip_flutter` drops each folder inside a Flutter project
    (`setup:deps:30-kotlin`, `setup:deps:10-android`, `setup:deps:60-swift`,
    `code:check:30-kotlin`, `code:check:60-swift` and `test:golden:40-swift`).
    With `reader` (the module name `workspace_<tool>`), each member of a
    workspace that the reader returns for the folders and their parent folders
    is replaced by its workspace root; a reader `ValueError` stops the task with
    one `print_error` line and `sys.exit(2)`. `project_of(file, folders)`
    returns the deepest folder of `folders` that holds `file` (relative to the
    root), else `None`. `run_tool(*args, cwd=None, label=None, mise=True,
    **kwargs)` runs `mise x -- <args>` (with `mise=False`, the command directly,
    for example `./gradlew`, `swift`, `xcodebuild` or `pod`) in `cwd`. On a code
    that is not 0 it prints one `print_error` line with the command (`label`,
    else the arguments), the folder (`the root` for `.`) and the exit code, and
    returns the code: a negative code (a signal) becomes 1, and a command that
    does not start gives 127. The caller exits with it. `build_root(folder)`
    returns the folder, else its nearest parent folder, with
    `settings.gradle.kts` or `settings.gradle` in the git file list, else
    `None`. `in_flutter_project(folder)` tells whether the folder or a parent
    folder holds a `pubspec.yaml` with a top-level `flutter:` key or the flutter
    SDK dependency.
  - `gate_files.py`: the file list of one `code:format`, `code:lint` or
    `code:check` gate. See the gate rules below.
  - `checks.py`: git predicates. They return a bool only and print nothing.
    The exceptions are `get_main_worktree_path`, which returns the path of
    the main worktree (for a submodule, the checkout of `core.worktree`), and
    `foreign_repository`, which returns the tuple (repository of the shell,
    repository of the task) when mise runs the task for another repository,
    else `None`: the shell is in a submodule or a nested repository of the
    tree of the task, and does not share its common git folder. The merge
    tasks, `git:worktree:delete`, `git:worktree:update`, `git:worktree:clean`
    and the `git:land:*` tasks stop on it.
  - `merge.py`: `merge_to_destination_branch`, which the
    `git:merge:<branch>` tasks use. It imports no other library of the `git`
    tool.
  - `worktree_checks.py`: the checks before a task removes a worktree or a
    branch: `list_worktrees`, `worktree_git_dir`, `repo_values`,
    `merged_request`, `branch_proof`, `worktree_state`, `submodule_problems`
    and `changed_copies`. It prints nothing; each check returns a value or a
    list of reasons, and a check that cannot run gives a reason.
  - `land.py`: `open_change`, `close`, `abandon` and `finish`, the steps of
    the `git:land:*` tasks. Each returns the dict of the JSON contract, or
    raises `LandError` (exit 2). It writes no line on stdout.
  - `release.py`: `main(project, kind)`, the steps of each
    `release:<project>:<kind>` task.
  - `cloudflare.py`: `main(project, folder)`, the steps of each
    `p:<project>:deploy` task.
  - `icons.py`: `main(project, folder)`, the steps of each `p:<project>:icons`
    task.
  - `placeholder.py`: for a task that no tool fills yet. A placeholder task
    contains the `# PLACEHOLDER` marker and always exits 0. Its notice names
    `/vwf:architecture` and `bootstrap add tool`, and the task of a tool
    replaces the file. Do not edit a placeholder in place. No task in
    `repo/tools/` uses it now.
  - `xcode.py`: `require_xcode`, `find_xcodeproj` and the simulator
    functions for the Apple tasks. `require_xcode(task)` returns a dict of
    the Xcode names and also sets them in `os.environ`.
    `find_xcodeproj(task, folder=None)` returns the path, relative to the
    root, of the one `*.xcodeproj` of the folder (the root when `folder` is
    `None`).
  - `worktrees_page.py`:
    `write_worktrees_page(rows, attention, now, folder="/tmp/code-worktrees")`,
    which writes the HTML page of `git:worktree:list`. It holds a small font
    with the glyphs of that task. `rows` is a list of dicts, one for each
    row; `attention` is a list of dicts in rank order; `now` is the time text
    of the page. It returns the path of the page, or `None` on a failure.
  - `workspace_<tool>.py`: the workspace reader of a language tool, which the
    key `workspace_reader` of the tool names. `workspaces(root, folders)`
    returns the workspace roots and their members from the native manifest.
    See `docs/design/tools.md` ("Workspace readers").

  The `mise` tool ships `helpers.py`, `gate_files.py`, `checks.py`,
  `placeholder.py` and `worktrees_page.py`, the `git` tool ships `merge.py`,
  `release.py`, `worktree_checks.py` and `land.py`,
  the `swift` tool ships `xcode.py`, the `cloudflare` tool ships
  `cloudflare.py`, the `node` tool ships `icons.py`, and the `pnpm`, `aube`,
  `python`,
  `rust`, `flutter` and `go` tools each ship their `workspace_<tool>.py`.
- Prefix each tool call with `mise x --`, for example `mise x -- dprint check`.
  To find whether a tool is available, use `mise x -- which <tool>`, not
  `command -v`. System commands (`git`, `awk`, `sed`) and `mise` itself do not
  get the prefix. The tools that mise does not install also do not get it, for
  example `xcodebuild`, `swift`, `pod`, `./gradlew`, the `tsc` of a
  `node_modules` folder and the VS Code `code` command. In a Python task,
  `helpers.tool(*args, **kwargs)` runs `mise x -- <args>` with `subprocess.run`,
  and `helpers.has_tool(name)` runs `mise x -- which <name>` and returns a bool.
  A system command runs with `subprocess` directly.
- Exception: a tool that a task must have in every repository and environment
  gets a place in the one `# MISE tools={...}` line of that task, for example
  `# MISE tools={uv="latest", pre-commit="latest"}`, and the
  task calls it without `mise x --` and finds it with `shutil.which`.
  `mise x` finds only the tools of a config file, and a repository before
  its first sync, or a shell without `MISE_ENV=dev`, has no config that
  names them. The tools are `github:virajp/bootstrap` in `setup:configs`,
  `pre-commit` in `setup:precommit`, `code:precommit` and the
  `git:merge:<branch>` tasks, and `dprint` in `setup:dprint`. A task reads
  JSON with the `json` module, not with yq or jq. TOML does not accept an
  inline table and a dotted key for the same table, so a task has no second
  `tools` line. The engine is the exception to this exception:
  `helpers.bootstrap_get`, `code:lsp:check` and the scripts of the tools call
  it as `BOOTSTRAP_BIN`,
  else `mise x -- bootstrap`, and find it with `mise x -- which bootstrap`.
  The tool calls of the engine in `cli/` are in
  `docs/design/cli.md` ("The tool calls").
- To find whether the repository has an optional task, use `has_own_task` and
  `own_tasks` from `helpers.py`. Do not use `mise tasks info`
  or a wildcard `mise run`. As mise does, both find a `.py` part:
  `has_own_task` reads `<file>` when it exists, else `<file>.py`, and
  `own_tasks` lists the part `NN-<name>.py` as `NN-<name>` when no
  `NN-<name>` exists. In a submodule, mise also finds the tasks of the root
  repository, and it runs them in the root directory.
- Each task works with `mise run --cd <repo>` and `mise -C <repo>` from any
  folder. mise runs a task in `MISE_PROJECT_ROOT`, so a task finds its
  repository there. `MISE_ORIGINAL_CWD` is the folder of the shell, not
  `<repo>`: a task uses it only as a hint, and never stops only because it is
  in another repository. The e2e cases of `--cd` run from another git
  repository.
- Tasks use `# MISE` and `# USAGE` header comments for metadata and flags,
  with a space, which dprint writes (mise also reads `#MISE` and `#USAGE`). A
  `# USAGE flag "--fix"` is available in the script as the environment
  variable `usage_fix`, which the task reads with
  `os.environ.get("usage_fix")`. Each search for a header line accepts both
  forms.
- Python tasks: the rules of a Python task or library file.
  - The file has the `.py` extension and mode 755. It has the form of
    `gate_files.py`: line 1 is the shebang
    `#!/usr/bin/env -S uv run --script`, lines 2-3 are the
    `Synced from bootstrap` header, then the
    `# /// script` block with `requires-python = ">=3.11"` and
    `dependencies = []`, then the `# MISE` lines with
    `# MISE tools={uv="latest"}` (plus the tool of the
    exception above), then the `# USAGE` lines. A
    library also has `# MISE hide=true` and a description, so `mise tasks`
    does not list it. 3.11 is the lowest Python of the tasks. The line names
    no `python`, so each task runs on the Python of the mise config of the
    repository, its pin, and the repository has one Python; `python` is a
    required member of the `base` pack (see
    `docs/memory/decisions/2026-12-06-task-python-from-config.md`). The Mac
    tasks keep `python="3"`.
  - Use the standard library only (`dependencies = []`). A third-party
    package needs a plan that names it and a reputation check that passes
    (the skill `stackgen-reputation`, which moves to the vwf plugin).
  - A task imports the libraries with this preamble, before the first import
    of a library:

    ```python
    sys.dont_write_bytecode = True
    sys.path.insert(0, f"{os.environ['MISE_PROJECT_ROOT']}/.config/mise/tasks/_scripts")
    import helpers  # noqa: E402
    ```

    `sys.dont_write_bytecode` stops a `__pycache__` folder below
    `.config/mise/tasks/`. A hand check imports with `python -B`. ruff
    reports the `# noqa: E402` of the preamble as RUF100, so a hand ruff
    check of a task runs with `--extend-ignore RUF100`.
  - A file that mise runs as a task in the consumer uses the preamble above.
    The engine also runs Python files from its clone: the six workspace
    readers, which `detect` and `check` run, and each migration step and
    removal script (`migrations/<N>.py` and `migrations/remove.py`), which
    `migrate`, `remove` and `replace` run. A migration step or a removal
    script imports `_migrate` from `repo/migrations/` of `BOOTSTRAP_CLONE`
    (see `docs/design/cli.md`, "The library"). A workspace reader uses these
    lines in place of the `MISE_PROJECT_ROOT` line, because mise did not start
    it and the consumer can have no `_scripts/` yet:

    ```python
    _HERE = os.path.dirname(os.path.abspath(__file__))
    sys.path.insert(0, _HERE)
    if not os.path.isfile(os.path.join(_HERE, "helpers.py")):
      sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(_HERE)), "mise", "tasks"))
    if os.environ.get("BOOTSTRAP_HELPERS", ""):
      sys.path.insert(0, os.environ["BOOTSTRAP_HELPERS"])
    ```

    In a consumer, the folder of the file is `_scripts/`, which holds
    `helpers.py`. In the clone, `helpers.py` is in `../../mise/tasks` of the
    file (the catalog layout). The engine sets no `BOOTSTRAP_HELPERS`; a
    caller that sets it names the folder of `helpers.py`, and it wins.
  - `bootstrap_get`, `tool_value`, `members`, `tool_projects` and
    `tracked_folders` stop the task with `sys.exit` (code 1 or 2, or the code
    of git), so a task does not catch their exit. `workspaces()` of a
    workspace reader raises `ValueError` for a manifest or input error, and a
    git failure in it stops the task with the code of git.
  - dprint (its ruff plugin) is the one formatter of a `.py` file. The ruff
    and pyrefly gates run only in a repository with a `pyproject.toml`, and
    skip `.config/mise/tasks/`.
- Only the `init` task is in mise config (`[mise.tasks.init]` of
  `repo/tools/mise/tools.toml`, always dev). It makes the task scripts
  executable. The task files load in every environment.
- A gate of a language is a `code:format:<gate>`, `code:lint:<gate>` or
  `code:check:<gate>` task in the tool of that language, for example
  `code:lint:70-ruff` in `python`. A `code:check` gate is the type check of the
  language. `code:lint:60-bootstrap` of `mise` follows the same rules for the
  files of the values folder `.config/bootstrap/`:
  - When the mise config does not declare its tool, or without a file of its
    language, the gate prints nothing and exits 0. The gate finds its tool with
    `helpers.gate_tool(<command>, <key>)`: True when `mise x -- which <command>`
    finds it, False when `mise ls --current` has no tool key `<key>`. A declared
    tool that mise cannot find stops the gate with code 1, because a gate that
    skips a failed install passes with no check. `code:check:10-android`,
    `code:check:30-kotlin` and `code:check:60-swift` have no `gate_tool` call,
    because `gradlew` is in the repository and `swift` is on the host.
    `code:check:80-tsc` calls it only when no `node_modules` folder has `tsc`. A
    gate of a language also does not apply when its tool has no run folder
    (`helpers.project_folders`; for `code:check:80-tsc`, the folders with a
    `tsconfig.json`). The task files load in every environment, also where the
    tool is not installed.
  - It gets its files only from `helpers.gate_files`, called as
    `helpers.gate_files(__file__, <its flags>, *helpers.usage_files())`, which
    returns the path of the list. The gate deletes the list in a `finally`
    block. The list is a temporary file with one path for each line, and an
    empty file means that the gate does not apply. The base set is the given
    files, else with `--all` every file of the repository, else the uncommitted
    files (staged, changed and new). Then four filters remove files, in this
    order: the repository filter (a submodule, a nested repository, a symlink, a
    deleted file, a path that git does not list or ignores, and a name with a
    line break or a leading `-`), the global lists `code_files` of the `mise`
    tool (`.config/bootstrap/config-files.toml`), the lists of the group of the
    gate (`code_files.format`, `code_files.lint` or `code_files.check`, from the
    folder `code/<group>/` of the gate file), and the `# FILES` header of the
    gate. In a gate run, `gate_files` is the only filter of the file names: a
    gate has no own filter and no `--force-exclude`, and each tool gets only
    that list (dprint with `--stdin-files`, detekt through its argument file,
    each other tool through `xargs -0` with the list on stdin, its line breaks
    changed to NUL). A gate that examines a whole project, for example a
    compiler, gives its tool no list: the list decides only whether the gate
    runs, so a pattern cannot hide a file from a compiler. `--debug` prints each
    removed file on stderr. A gate of a language then maps each file with
    `helpers.project_of` to a run folder of its tool, and skips a file outside
    each run folder; with `--debug` it prints `drop <file>: outside each run
    folder` on stderr. A file-list gate (dart, ruff, pyrefly, detekt, ktlint,
    swiftlint, swift-format) runs once in each run folder of its files, and
    gives its tool each path relative to that folder with a `./` prefix, so a
    name that starts with `-` is never a flag; a config path goes to the tool as
    an absolute path. A gate through `xargs -0` exits with the code of `xargs`
    (1 on BSD, 123 on GNU) when the tool fails, not with the code of the tool.
    `--debug` passes no verbose flag to the tool.
  - The `# FILES` header of a gate, right after its `# USAGE` lines, names
    the files of its language: `# FILES include="..." exclude="..."` and, for
    ShellCheck, `shebang="..."`. See `docs/design/tools.md` ("The `#FILES`
    header of a gate").
  - Each `code:format` and `code:lint` gate declares `--all`, `--fix`, `--debug`
    and the variadic `[files]`. A `code:check` gate declares the same, but no
    `--fix`, because a type check fixes nothing. Each has one help text: `--all`
    "check every file of the repository", `--fix` "fix the problems that the
    tool can fix", `--debug` "print each file that the gate drops, on stderr",
    `[files]` "the files to check". A gate of a module (android, go, gomod, uv,
    clippy, the lockfile gates `91-node`, `92-cargo` and `93-pub`, and each
    `code:check` gate except `20-dart` and `50-pyrefly`) maps each file of its
    list to the nearest run folder that holds it, and runs once in each such
    folder. A lockfile gate has no fix: with `--fix` it prints one `print_info`
    line. The lockfile gates and `90-uv` and `45-gomod` can need the network.
  - Without `--fix`, a format task is the check of its tool. Do not add a
    lint task that runs the same check, for example `code:lint:ktlint` next
    to `code:format:30-ktlint`.
  - Its config file, when it has one, is a seed.

`bootstrap` does not ship these items on purpose. Do not add them again
without a new reason:

- `code:count`: it only counts the lines of code.
- `.config/claude-status.json`: claude-status finds the name of the
  repository from `origin`. The file is plain JSON, so it cannot have the
  bootstrap header.
- `.config/miserc.toml` with `env_conf_d` in a repository: the sync writes only
  folder fragments `conf.d/<tool>/mise.<env>.toml`, and that setting does not
  apply to them. The `mise` tool of `macos/tools/` ships the user-level
  `.config/mise/miserc.toml` with that setting.

## Task output: headers and subheaders

An orchestrator is a task that runs other tasks with `mise run`. A leaf is a
task that runs only commands.

1. A task first checks whether it applies. If it does not apply, it prints
   nothing and exits 0. For example, `setup:deps:50-python` without a
   `pyproject.toml`.
2. A leaf prints `print_header` first, and only once. Nothing comes before
   it.
3. Each later step of a leaf that needs separation is a `print_subheader`.
4. Status lines (`print_wait`, `print_success`, `print_info`, `print_warn`,
   `print_error`) go under a header or a subheader. They never replace one.
5. An orchestrator prints nothing for a `mise run`. The subtask prints its own
   header. Exception: before `mise run --cd <member>`, it prints a header that
   names the member, because a member is a separate repository. Exception: on
   a terminal, the Mac `updateall` prints the time line of a step after its
   `mise run`, for example `upgrade:brew (3m 41s)`.
6. A group of commands in an orchestrator is its own subtask, for example
   `setup:linter`. A single direct command in an orchestrator gets a
   `print_header`, because it is at the level of the sibling subtasks.
7. The top-level orchestrator ends with `helpers.line_sep1()` and
   `helpers.print_success("<Done message>")`, not with a header. The Mac
   library has no `line_sep1`, so the Mac `updateall` ends with
   `helpers.print_header`: "Setup complete!", and on a terminal
   "Setup complete! (<time> total)".
8. Header and subheader text is an "-ing" verb phrase with " ..." at the end,
   for example "Installing pre-commit hooks ...".
9. A task that runs only inside a git hook (`code:git-config`) prints status
   lines only, no header.
10. Exception to rules 2 and 5: `code:sec` prints a `print_header` before it
    runs its `code:sec:<scanner>` tasks. Each scanner task prints only a
    `print_subheader` under that header. With `--staged`, a scanner task
    without a staged mode prints nothing.
11. Exception to rule 2: when its output is not a terminal, `git:worktree:list`
    prints only JSON Lines, because an agent reads each line.
12. Exception to rule 2: with `--debug`, the drop lines of `gate_files` go to
    stderr and can come before the header of a gate, also of a gate with an
    empty list. The `drop <file>: outside each run folder` lines of a gate of
    a language (`helpers.project_of`) also go to stderr, and can also come
    before its header.
13. A `setup:deps` task prints one `print_header`, "Installing the
    <Language> dependencies ...", or with `--upgrade` "Upgrading the
    <Language> dependencies ...". Each run folder is a `print_subheader`
    "in <folder> ..." ("in the root ..." for `.`), and the outdated report
    of that folder is a second subheader "Checking for outdated <Language>
    dependencies in <folder> ...". A report that fails prints one
    `print_warn` line and never changes the exit code. No `setup:deps` task
    prints a success line. A gate header names its tool: "Linting with
    <tool> ...", or for a format gate "Checking the format with <tool> ..."
    and with `--fix` "Formatting with <tool> ...", or for a `code:check`
    gate "Checking the types with <tool> ...". The warnings of
    `project_folders` come after the header.
14. Exception to rules 1 and 5: `code:format`, `code:lint` and `code:check`
    print one `print_warn` line, `<group>: no gate had a file to examine.`, and
    exit 0 when no gate examined a file, also when the group has no gate.
    Without `--all` and without files, ` Use --all to examine every file.`
    follows it. The task gives its gates a file path in `BOOTSTRAP_GATE_RAN`,
    and `print_header` creates that file, so a gate must print its header only
    when it has work. A single gate that a user runs stays silent.

## Tests

The tests are Go tests, in two Go modules: `cli/` (the unit tests of the
engine) and the root module `github.com/virajp/bootstrap` (`go.mod` at the
root), with the end-to-end tests in `e2e/`. The end-to-end tests run the
engine, built from the working tree's `cli/`, with the working tree's
`repo/` and `macos/`, against scratch consumers and scratch homes. The root
module holds them because `go test` keeps a result only for the files inside
the module of the test (see "The test cache" below).

- `e2e/internal/harness`: the common parts. `Main` (the `TestMain` of each
  package) opens each file of the inputs of the package, builds the engine
  once (or uses `BOOTSTRAP_BIN`, an absolute path), and writes the mise shim.
  The environment of a case has `BOOTSTRAP_VERBOSE=1`, so a case compares the
  per-file log lines of the sync (the cases of the default output unset it;
  see `docs/design/cli.md`, "The output of a run"), `BOOTSTRAP_CONFIG` at a
  missing path, so the config file of the user never changes a case (see
  `docs/design/cli.md`, "The config file"), and no `GIT_*` variable of a git
  hook, so a scratch repository never writes to this repository.
- The mise shim: `mise x -- <command>` runs the command directly, with the
  PATH of the test run, and each other `mise` call goes to the real mise. A
  `mise x` costs 0.1 s alone and more than 1 s under load, and the engine
  makes one for each folder of its scripts. A case with `RealMise` uses the
  real mise. The shim is at a path that ends in `.local/bin/mise`, because
  `bootstrap mac sync` accepts only such a path.
- `e2e/internal/repocase`: the runner of a repo case (`rc.Run`, `rc.Check`):
  a clone of the bootstrap copy (`repo/` and `cli/VERSION`; all of `cli/` with
  `FullCLI`), a copy of a consumer, the values folder of the case, then
  `bootstrap sync --dry-run`, `bootstrap check` or the `Call` of the case.
- `e2e/repo/sync`, `config`, `files`, `migrate`, `selection`, `detect` and
  `commands`: the repo cases. They run `bootstrap sync --dry-run`,
  `bootstrap check` and, for a case that compares a written file,
  `bootstrap sync`; the time cases (`TestTime` of `e2e/repo/sync`) run
  `bootstrap sync` with and without `--dry-run` on a terminal of
  `script -q /dev/null` (the last line ends with the time), and a sync without a
  terminal and a `check` (no time); the migrate cases run `bootstrap migrate` on
  a new values
  folder (`format = 4`), on an old values file and on its migration to
  `.config/bootstrap/`, a file at `format = 2` with a `[packs.*]` table (the
  step 2 runs again), a step that needs a decision (code 6 and the prompt,
  the stop writes nothing, and a dry run that writes nothing), the decision
  loop with no commit (code 6 with a clean tree, the keep answer, code 0, then
  "Nothing to change"), the tool steps (a catch-up step runs once and writes its
  version row; a new tool runs no step), the stop of a sync with a pending
  step (code 2), a failed step (the repository stays), an error after the
  steps that names the real values file, not its scratch copy, and the
  zz-repo cases: `migrate` moves a `zz-repo` `[tools]` key and a shipped
  `[settings]` key with code 0, also after a decision, and then `check` exits
  0; a check script that fails after the writes puts the repository back, with
  code 2;
  the selection cases run `bootstrap add tool <tool…>`,
  `bootstrap add pack <pack…> --project <name>`,
  `bootstrap remove tool <tool…>` (also with
  the `migrations/remove.py` of the tool, and the decision loop of a removal
  script with no commit, a case of `e2e/repo/detect`: code 6, the keep answer,
  then code 0),
  `bootstrap replace tool <old> <new>` and `bootstrap detect --add`; the
  dependency cases of `e2e/repo/detect` (`TestDependencyTables`) run `add tool`
  and `remove tool` with a tool that has dependencies: only the named tool gets
  a table, a dependency with no table leaves, and a table that stays gives one
  line, with `--json` a warning; the case `TestDependencyEnvs` examines the
  environments of `java` with and without `env` of `kotlin`; `TestPutBack`
  fails a sync after a change of `repo.toml` only, and only that file goes back;
  `TestSyncAnswer` examines the hint of `sync --answer`; the `when`
  cases (`TestWhenList`) sync entries with a list of conditions: an item of a
  list value, a `{name}` item with `each`, an item that leaves the list (the
  sync removes the file), a string with a `:` (code 2) and the `[choices]` of a
  list value; the pack cases (`TestPackRules`, `TestCatalogPackValues`) examine
  the rules, the labels and the member values of a pack, and `add pack` with
  values; the stack pack case (`TestStackPacks`) runs `add pack` with
  `typescript-library-effect`, then `cloudflare-d1`, and with
  `typescript-library-effect --exclude pnpm` in a repository with `aube`, and
  examines
  the values and the skill files; the catalog pack case
  (`TestEachCatalogPack`) reads each pack name of `repo/packs.toml` and runs
  `bootstrap add pack <pack> --project root --dry-run` with code 0; the pack
  name
  case (`TestPackNames`) reads each `title` of `repo/packs.toml` and fails for a
  pack that does not follow "The name of a pack"; the pack project cases
  (`TestPackProjects`) run `add pack --project` and compare `repo.toml` and
  `tools.toml`: two packs on two projects, the same command again, only the
  record, a nested pack, an own pack, the project of the root, a dry run (also
  with `--json`), each refused form (code 2), a `repo.toml` with a change that
  is
  not committed, and a sync that fails (both files go back); the project packs
  cases of `e2e/repo/config` (`TestProjectPacks`) run `config set|get|unset` of
  `repo.projects.<name>.packs`, and `check`, `sync` and `add tool` with a
  recorded catalog pack, own pack and unknown pack (code 2), with a `packs.toml`
  that does not parse and with no catalog, and `config unset` of a recorded own
  pack (code 2, and code 5 with no clone); the own pack cases
  (`TestOwnPacks`, `TestDescribeOwnPacks`) run `config`, `add pack`, `describe`
  and `check` with `.config/bootstrap/packs.toml`; the config verb cases run
  `bootstrap config get|set|unset|show`; the settings cases point
  `BOOTSTRAP_CONFIG` or `--config` at a file of the case; the JSON cases run
  `--json` on `contract`, `catalog`, `describe`, `lsp`, `questions`, `config`,
  `check` and `add`, and compare the envelope on stdout; the project cases run
  `bootstrap detect --json`, `detect`, `detect --add --yes` and `check` in a
  scratch consumer with project folders,
  where each detect script runs one time, in the root, and reports its
  projects: the root beside other projects, a project inside a project of
  another tool, a folder below `testdata` or `fixtures` and a folder 5 levels
  down (not projects), the uncovered warning of `check`, a tool with no
  projects list (no warning), a script that prints `none` with a project
  (code 2), the root name in use (`root`) and the root name and `root` in use
  (a warning), a declared Gradle module whose build root the script finds and
  a node member of a pnpm workspace whose root is a declared node project (no
  warning); the old engine cases (`TestDetectOldEngine`) run the detect script
  of `node` and `go` in a subfolder with no `folders` on stdin, as an older
  engine runs it, and expect the result of that folder alone; the reader
  cases (`TestReaders`) run `detect --json` and `check` with the workspace
  readers of the clone: a pnpm workspace with an excluded member (the root is
  a project, and a member links through the reader), a uv and a
  cargo workspace, a pub workspace of a tool that is not offered, a committed
  `go.work`, and a manifest that does not parse (code 2 in `detect` and in
  `check`). The examples cases run `bootstrap sync --dry-run` with each example
  of `repo/examples/`. The zz-repo cases (`TestZzRepo`) run the check script of
  `mise` through the sync, `bootstrap check` and directly: each `[tools]` key
  (refused, with the move to `[install_env.<env>]` of `tools.toml`), each
  refused key of `[env]` and `[settings]` with its exact line (also with the
  `env`
  fix, and with the fix of each line written, the sync passes), each permitted
  key, a file that yq cannot parse, file names with control characters, a byte
  order mark, and an engine, yq, jq or `mise registry` that fails. The claude
  files cases run `bootstrap sync` and examine
  the bootstrap section at the top of `CLAUDE.md` (the own text of the user
  stays after `bootstrap:end`), the header of each `SKILL.md`, the skills of the
  selected tools, and the kotlin-only lines of the `gradle` skill. The value
  skill cases (`TestValueSkills`) run `bootstrap sync` and examine that the
  skills `effect`, `flutter` and `cloudflare` come and go with their value or
  their tool, that `flutter` needs a `pubspec.yaml`, that `cloudflare` names
  only the services of `services` and has `references/d1.md` only with `d1`,
  that
  its line of `d1`, and the line of each choice of `services`, names the
  reference file and the documentation, and
  that a skill name that is not a choice stops the sync with code 2. The stack
  skill cases (`TestStackSkills`) run `bootstrap sync` with the skills of the
  stack packs: `gcloud` and `firebase` with only the reference files of their
  `services` (and `gcloud` stays when `firebase` goes), `audit-store` with
  only the part of its `datastore`, `compose` that comes and goes with
  `skills` of `android` (and no `android` skill with no Gradle settings file),
  and `swiftui` that comes and goes with `skills` of `swift`. The
  tool-test-part cases read an old stackgen copy of the
  compose `test/golden` task from the claude-plugins clone of
  `CLAUDE_PLUGINS_CLONE`; without it, each of the four cases is skipped with
  one line.
- `e2e/repo/commands` and `e2e/repo/tasks`: the rendered tasks. The entry cases
  run `setup:configs` with a fake engine (also its branch, commit and landing
  with the real merge task) and with the real engine, and the clone, lock and
  version cases; the landing cases run `git:merge:main` with the real merge
  library, and the other merge cases run it with a stub `_scripts/merge.py`; the
  worktree cases run `git:worktree:create` with `--no-setup` and
  `git:worktree:delete`; the from-origin cases run `git:worktree:create` for a
  branch only on `origin` with a fake mise that logs each trust and setup call:
  with `--trust`, with no terminal, with `--no-setup`, with a local branch (no
  question), and with a yes and a no on a terminal of `script -q /dev/null`
  (skipped with one line when `script` is not on PATH); the paranoid case runs
  `git:worktree:create` with the real mise in paranoid mode, outside each
  trusted path; the git-config cases run
  `code:git-config` with an old git that refuses `git config unset`, with a key
  with two values, and without `--fix`; the list cases run `git:worktree:list`
  and examine the shell quoting of each command and fix of the JSON Lines and,
  with a fake git, the one `for-each-ref` call of the branch facts and the 30 s
  timeout of a git call; the LSP cases run `code:lsp:check`, the setup:ai cases
  `setup:ai` (the listed plugins and their record, and the LSP plugin
  `.claude/skills/bootstrap-lsp/`: the write, a second run with no write, no
  server, a failed `bootstrap lsp`, a folder or a link at the path, no `claude`,
  no `bootstrap`, and a git submodule), the setup case `setup`, the scan cases
  (`TestSetupScan`) `setup`
  with a mise shim that logs each `mise run` (`setup:ai` in each run, with
  `--upgrade` only when `setup` has it, `code:sec` last, and a failed `code:sec`
  that still runs the member, then exits with its code) and `git:worktree:setup`
  (`code:sec` last, and a failed `code:sec`), the precommit cases
  `code:precommit` with and without `--all`, the setup precommit cases
  `setup:precommit` with a `core.hooksPath` of `.git/config`, of an included
  file and of `GIT_CONFIG_*`, the pull cases `git:pull` with and without
  `--all`, the pull failure cases `git:pull --all` with a branch of `origin`
  that starts with `-` (skipped) and `git:pull` with a tag of `origin` that
  differs from the local tag (the git message and the two fixes), the worktree
  base cases (a new branch has no upstream), and the case that lands a worktree
  from `--from origin/main` with `git:merge:main`; the worktree guard cases
  (`TestWorktreeDeleteGuards`, `TestWorktreeDeleteProof`) run
  `git:worktree:delete` with a submodule commit only local, a submodule stash,
  a nested submodule, a lock, a gone folder with and without a submodule git
  folder, a changed and an extra copy of `[worktree].files`, and the proof of
  the branch (a core branch on `origin` or local, a merged request with a fake
  `gh`); the create push cases (`TestWorktreeCreatePush`) run
  `git:worktree:create` under `pr` (a push with an upstream, `--no-push`, a
  failed push), under `pr` with no `origin` and under `direct-merge`; the open
  request cases (`TestMergeOpenRequest`) run `git:merge:main` under `pr` with
  and without an open request; the run-cd cases (`TestWorktreeShellRunCd`) run
  `git:merge:main` and `git:worktree:delete` from the shell of a worktree with
  `--cd` to its main checkout; the git:land cases (`TestLandOpen`,
  `TestLandSetup`, `TestLandClose`, `TestLandPr`, `TestLandLimits`,
  `TestLandRunCd`) run `git:land:open`, `close`, `abandon` and `finish` and
  compare the JSON object and the exit code: with and without a remote, under
  `pr`, a failed create and a missing task, a failed setup, the files of the
  setup, a setup that moves a submodule, a landing, a failed merge and a retry,
  a rebase conflict, the main checkout mid-merge, a failed push, a missing
  merge task and the shell in the worktree, `pr` then finish, a retry with the
  branch on `origin`, a failed fetch that keeps the branch on `origin`, a
  commit on `origin` that no proof holds, the old marks and a foreign lock, a
  refused removal, a change inside a submodule, a submodule stash and commit,
  `--cd` and a nested repository, and a submodule; the update cases
  (`TestWorktreeUpdate`) run `git:worktree:update`: moved, current and the
  setup, the checks, a conflict and a hook, no remote, `pr`, submodules, a
  nested work branch, and a submodule conflict with a sibling; the clean cases
  (`TestWorktreeClean`) run `git:worktree:clean` with and without `--dry-run`:
  each condition of a finished worktree (not merged, a change, an untracked
  file, a lock, a process with a fake `lsof`, no `lsof`, the quiet time, a
  changed copy, a change between the checks, a squash merge with a merged
  request), a branch name with `/`, a detached worktree, a gone folder, a
  `landBase` branch, a local branch with no worktree, an unlisted folder, a
  failed fetch, a run from a linked worktree, submodules and members, and a
  member with values that cannot be read; the project task cases
  (`TestProjectTasksSynced`, `TestProjectTasksRefused`) sync
  `p:<project>:deploy` and `p:<project>:icons` for each project of `deploy` of
  `cloudflare` and of `icons` of `node`: one task for each project of the list,
  no task for a project that leaves the list, and the stop with code 2 and no
  written task for an own task file and for a wrong project name; the deploy
  case (`TestDeployTask`) runs the task file with a fake `cf`: the stop with
  only a
  wrangler config, the folder, `NODE_ENV=production`, the flags and the exit
  code; the icons case (`TestIconsTask`) runs the task file with a fake `npx`:
  no source file, a failed render that writes no icon, and the bytes of each
  icon; no case runs the real `cf` or downloads `sharp-cli`; the gate_files
  cases run the
  working tree's `gate_files.py` in a scratch repository with `--debug`, also
  with a `]` right after `[` or `[!` and with a pattern that does not compile
  (exit 2), and the intermixed case (`TestGateFilesIntermixed`) runs
  `gate_files.py <gate> --debug <file> <file>` with the `python3` of PATH, so
  `test:60-python` runs it on Python 3.11, and expects exit 0 and both
  files (`parse_intermixed_args` reads a flag between the gate and the files);
  the `run_gate` cases run `code:lint:60-bootstrap`; the gate_tool cases run
  `helpers.gate_tool` with a found, an undeclared and a declared but missing
  tool; the gitleaks cases run `code:sec:10-gitleaks --staged` with and without
  a staged secret, and with `usage_debug` the log of a found secret shows no
  part of it; the orchestrator case runs `code:lint` with `--all` and files, and
  expects exit 2; the group cases run `code:format`, `code:lint` and
  `code:check` with a probe gate: the warning when no gate had a file
  (`TestGroupWarning`), the order of `code` and its stop at the first failure
  (`TestGroupOrder`), the lists of each group in `gate_files`
  (`TestGroupFiles`), and the synced lists, `dprint.jsonc` and the hook `check`
  with pre-commit, also with a file named `--help` (`TestGroupSync`); the Python
  part cases run `own_tasks`, `has_own_task` and the `--all` search with `.py`
  parts; the workspace helper cases (`TestWorkspaceHelpers`) run `tool_projects`
  (two projects, none, an unknown name, no `repo.toml`, `BOOTSTRAP_VALUES`, a
  bad list and a name two times), `tracked_folders` (with `MISE_PROJECT_ROOT`,
  with `root` and outside git) and `glob_members` (in the root and in a
  subfolder); the workspace reader cases (`TestWorkspaceNode` for pnpm and aube,
  `TestWorkspacePython`, `TestWorkspaceRust`, `TestWorkspaceFlutter` and
  `TestWorkspaceGo`) run each reader as a script in a scratch repository: the
  members of its manifest (with the `!` patterns of pnpm and aube, the `exclude`
  of uv and Cargo, a plain Cargo member below an `exclude` path, and the `use`
  forms of `go.work`), a member with no marker, an ignored member, a manifest
  with no workspace, an ignored `go.work`, a folder 5 levels down and a manifest
  that does not parse (exit 2); the project helper cases (`TestProjectHelpers`)
  run `project_folders` (the fallback with the root, a nested manifest, no
  manifest, the ignored and fixture folders, a name with `*` and the git list
  only; the declared projects, a declared folder with no manifest, a declared
  fixture folder and a bad projects value; a reader with a workspace, a declared
  member and a `ValueError`; the Gradle fallback, no `gradlew`, a gate with
  `gradlew=False`, `skip_flutter` and a declared Flutter project), `project_of`,
  `run_tool`, `build_root`, `in_flutter_project`, and a reader that runs from
  the layout of the clone.
- `e2e/repo/langtasks`: the language tasks of `node`, `python`, `flutter`,
  `swift`, `kotlin`, `android`, `go` and `rust`. The harness (`harness_test.go`)
  makes a scratch consumer: a git repository with a values folder, the task
  files of the tools and the libraries of the `mise` tool below
  `.config/mise/tasks/`, and a fake bin folder first on PATH with a fake command
  for each name that the case gives (for example `pnpm`, `uv`, `cargo`, `go`,
  `flutter`, `swift`, `tsc`, `gradlew` or `pod`). Each fake command logs its
  arguments and its folder, and exits with a code from an environment variable.
  The cases of each tool (`<tool>_test.go`) examine the run folders (the
  fallback, the declared projects, the workspace members skipped), `--upgrade`
  within the ranges, the outdated report as a warning, a declared tool that is
  missing (exit 1), the error line and the exit code, the gates with the map of
  the files to the run folders, and the command of each `code:check` gate, also
  with `check_tests = false` where the tool has it.
- `e2e/repo/pylib`: the Python libraries against fixed results. Each case
  copies the libraries of the working tree's `repo/` into a scratch
  `_scripts/`, runs a Python probe that imports a module, and compares the
  output bytes, the exit code and the return values with the fixed results
  of the old shell libraries in `e2e/repo/pylib/testdata/shell.json`. Two
  cases have no shell result: the submodule case of `get_main_worktree_path`
  expects the checkout of `core.worktree`, and `TestChecksUntracked` expects
  that `has_uncommitted_changes` does not count an untracked file. The
  `worktree_checks.py` cases have no shell result either:
  `TestForeignRepository` (a nested repository is foreign; a subfolder, a
  linked worktree and a folder outside the tree are not),
  `TestWorktreeChecksList` (the branch, the lock, the state, and the git
  folder of a gone worktree), `TestWorktreeChecksValues` (the fallback without
  `.config/bootstrap/`, the engine answers, a failed engine),
  `TestWorktreeChecksProof` (origin first, a local core branch, a merged
  request with each rule of D5) and `TestWorktreeChecksState` (the changes, an
  operation in progress, the submodule problems and the changed copies).
- `e2e/mac`: `bootstrap mac sync` against the fixtures in `macos/fixtures/`,
  with the exit code, the output and the files of each case. The entry cases
  run the task `updateall:configs` of `macos/tools/mise/` against a local bare
  origin, also with `--migrate`. The `updateall` case runs that task with a fake
  mise, with and without a terminal: the migrate comes first, and its codes
  4 and 6 stop the task. The download cases run `upgrade:macos:download` with
  fake `arch`, `softwareupdate` and `mas` commands, also with
  `BOOTSTRAP_MAS_SIGNED_IN`
  `yes` (mas upgrade runs) and `no` (a warning and no mas upgrade). The brew
  cases run `upgrade:brew` with a fake `brew` and `BOOTSTRAP_MAS_SIGNED_IN`
  `yes` and `no` (one warning line), and with a failed `brew bundle install`
  (exit 1, no cleanup). The `updateall` brew case runs `updateall` with a fake
  mise and fnox: exit 1 of `upgrade:brew` or `upgrade:vscode` runs the later
  steps and exits 1 at the end, and another code stops it. The `updateall`
  time cases run `updateall` with a fake mise, with and without a terminal. They
  examine the time line of each step, the time on an error line, and the total.
  One case runs `took` of `helpers.py` with the values of the Go test
  `TestTook`. The time cases (`TestTime`) run the engine on a terminal of
  `script -q /dev/null`. The last line of `mac sync` ends with the time, also
  with `--dry-run`. `mac check`, `mac add tool` and a sync without a terminal
  show no time. The pick cases run
  the `{ from }` pick
  rule with 1 and 2 candidates and a wrong pick, a plan and a terminal answer
  of `mac add tool`, `mac remove tool` with a wrong pick of the values file,
  of a default and of the overrides file, and `mac detect --add` with no tool
  to add (a plain `detect` runs no derive script; the picks-only plan runs them
  once and no sync). One of them examines the hint of `mac sync --answer`. The
  dependency cases run `mac add tool` and `mac remove tool`: a dependency with
  no table leaves with its files, and a table that stays gives one line. The
  detect cases run `mac detect` with the inventory
  scripts of the fixture backends `fmlaback` and `appcmd` and the fake
  commands `fmlalist` and `applist`: the offers and the auto-add of the
  backend tool, a note when a fake command is missing, and code 2 for a script
  that fails or prints no JSON object. The override table case merges an
  `[overrides.install."<key>"]` table into the entry of a tool. The `when`
  cases run a list of conditions, and a string with a `:` and a `{name}` (code 2
  each). The add pack case gives the values of a pack to a tool of the file. The
  feature
  script cases run `default-<feature>` with a warning, an error, an exit code,
  a restart (exit 4 wins) and a dry run (no script). The contribution render
  cases render a contribution template with `.install`, with and without an
  `[overrides.install]` of the entry. The stop cases: a pending format step
  stops `mac sync` and `mac check` with code 2 and the hint (D29). The
  migrate cases: a new `macos.toml` has `format = 4`; a step that needs a
  decision stops `mac migrate` with code 6 and the prompt; a stop after a
  finished step writes nothing; the keep loop of `mac remove tool` (code 6,
  the keep answer with no commit, then code 0); the package scan
  of `mac migrate` (with `--yes`, on a terminal with a declined tool, a dry
  run with no scan, and an inventory script that fails: code 2 and no
  `macos.toml`). The before cases: the first setup runs the `before` script
  of each init-stage tool after it writes the manifest and before
  `mise bootstrap`; a script that exits 1 stops it with code 1; a sync,
  `--no-bootstrap` and a dry run run no `before` script. The config repo cases
  sync with the key `config_repo`: the links into the clone, a dry run, and a
  conflict and a missing clone (code 2 each). They also sync a target with
  `root = "config-repo"` and examine its `@config-repo/` row. Two of them run
  `mac migrate` with the old key `backup` and an old `@backup/` row, then a
  sync: the key and the row get the new names, and the file of the clone stays.
  When the old file does not select the tool, the sync removes that file. The
  config cases (`TestConfig`) run `mac config set` and `unset` of `config_repo`,
  of a key of a tool, and of an own package, with the added
  `version = "latest"`. They set a via that no selected tool declares (code 2),
  and a new `config_repo` with links into the old folder (two lines, then code 2
  of the sync). They also run `show`, and `get` of a default, a derived value
  and a file value. Each case has its own temporary `HOME`.
- `e2e/macostools`: `bootstrap mac sync` with each tool of `macos/tools/` and a
  copy of `macos/examples/macos.toml`, in a temporary `HOME`. No `[files]`
  table gives `mode = "seed"` to a JSON, YAML or TOML target; the example
  selects each tool and each rendered file parses; an example without the
  answer `ssh_vault` of `1password` stops the sync with code 2; the mas cases
  (`TestMasSignedIn`): `signed_in = "no"` gives a Brewfile with no `mas` line
  and `BOOTSTRAP_MAS_SIGNED_IN = "no"` in the mise env of `mas`, `"yes"` gives
  the `mas` lines, and a missing answer and a value that is not a choice stop
  the sync with code 2; a mise tool on
  both sides of `repo/tools/` and `macos/tools/` has one version and one
  `depends`, and a mise setting on both sides has one value (an intended
  difference goes in `driftAllowed`, with a reason); the git cases: a forge
  is selected when its email is set, the group `email` needs one, a selected
  forge needs its auth key, `<forge>_match` and the signing key give its
  lines, and a `<forge>_agent` that no tool gives stops the sync; each
  `ssh-agent` contribution of each tool gives a `socket` and a
  `sign_program`; the ssh forge cases: a Host block for each forge, which
  `ssh -G` reads, with the `IdentityAgent` of `<forge>_agent`, else of the
  pick (`ssh -G` reads a copy with no Include line, and matches
  `IdentityFile` by its suffix, because it reads `~` from the user account);
  the `CHROME_EXECUTABLE` cases: the mise shell files export the executable of
  the `chromium` pick, and nothing with no pick. A real sync of the example
  exits 0, or 1 with only the error of the `default-ssh-agent` script of
  `1password`, the `ssh-agent` pick of the example, because a scratch `HOME`
  has no agent socket. The claude cases: with `config_repo`,
  `~/.claude/skills/secrets/`, the npm hook and its `PreToolUse` item are in
  `$HOME`, `~/.claude/skills/git-workflow/` with its six files is in `$HOME`,
  and its seed `references/local.md` keeps a change of the user,
  `mac-setup/` and `git-identity/` are real files in the clone, and a
  foreign item of `~/.claude/skills/` stays a real item in `$HOME`; without
  `config_repo`, the two skills of the clone are skipped; with `skills = false`,
  no skill file is below `$HOME`; the skill limits case examines the line
  limits of each source file of `git-workflow` and the 80 characters of each
  counted line; the hook cases run the
  synced hook. The vorssaint backup case runs the synced task
  `vorssaint:backup` with a fake `defaults`, and a sync then writes its table
  of `macos.toml` into `conf.d/zz-macos/`. The upgrade vscode case
  (`TestUpgradeVSCode`) runs the synced task `upgrade:vscode` with a fake
  `code`: one call with each extension and `NODE_USE_SYSTEM_CA=1`, and exit 1
  for a failed or a missing `code`. The question key case runs the
  script `question-ssh-key` of `git` with a scratch `ssh-agent`, key files in
  a scratch `HOME` and a fake `gh`: the forge key comes first, an agent key
  shows each source, and no key prints nothing. The inventory cases
  (`TestInventoryHomebrew`, `TestInventoryMas`) run the `inventory` script of
  `homebrew` and of `mas` directly, with a fake `brew` or `mas`, the `jq` of
  PATH (skipped with one line when jq is not on PATH) and a scratch `HOME`:
  the installed and present entries, each a key and a via (each leaf formula,
  also a dependency that no formula needs now, and each cask; a tapped
  catalog key matches its short brew name, a tapped brew line with no key
  keeps its tap, and two keys with one short name both match), an indented `mas
  list` line and a line with no
  leading number, `No installed apps found` (an empty list), a missing command
  (one note, exit 0), and a command that fails (exit 1 with its stderr). The
  homebrew cases (`TestBrewfile`, `TestBrewfileCraftedKeys`,
  `TestBrewfileOwnMas`, `TestHomebrewCheck`, `TestHomebrewBefore`) render the
  Brewfile of the example (the `cask_args` line, a tap line for each key with
  two slashes, one `brew`, `cask` and `mas` line for each entry, each value a
  single-quoted Ruby string) and run the `check` and `before` scripts of
  `homebrew` with `BOOTSTRAP_BREW`.
- `e2e/migrations`: the migration scripts (`repo/migrations/`,
  `macos/migrations/`, the `migrations/` folder of each tool, and
  `_migrate.py`). `TestCases` runs each case folder of `testdata/` (`repo-<N>/`,
  `mac-<N>/`, `tools/<side>/<tool>/<N>/` and `library/`) two times in a scratch
  tree, and compares the exit code, the item lines and the whole tree byte for
  byte; the second run changes nothing. The file `keep` of a case is the value
  of `BOOTSTRAP_KEEP` (the `library/keep-*` cases: the variable, the variable
  with the list of the file, and two values that are not valid). `TestStatic`
  reads each script with the Python `ast` module and refuses a write, a delete
  or a move outside the library, a network module and a subprocess call outside
  the library. `TestCoverage` refuses a script with no old-form case, no
  already-new case, or no case for an item id that it can print. See
  `docs/design/cli.md` ("The migration scripts").

Each check of a case logs one line `CHECK <name>`, and each step of a case one
line `TIMING <step> <seconds>s`. The cases run in parallel (`t.Parallel`), and
`go test` runs the packages in parallel. A case writes only below its own
folder; `HARNESS_KEEP=1` keeps the folder of a failed case, and
`HARNESS_KEEP=all` keeps each folder. The tests need no network when
gomplate, jq, yq, uv and the latest Python are installed. `test:60-python`
also needs an installed patch of Python 3.11 and of the newest minor: its
first run installs a missing minor with `mise install python@3.N`, and
it asks `mise latest python` for the newest minor, which needs the network
(without it, the part prints a warning and stops at the newest installed
minor).

The test cache: `go test` runs a package again only when the package, a file
that it opened, or an environment variable that it read changed. `Main` opens
each file of `cli/` and of the inputs of the package (`repo/`, `macos/`), so a
change to one of them runs the packages that read it, and only them. The
cache key also has the variables that a test read, PATH included: mise gives
the tool folders of a task in a different order on each run, so `test`
sorts them first. A change to an outside tool (gomplate, yq, mise) changes
PATH only when its version folder changes; use `--all` after such a
change. The slots: a case runs only while it holds one of the slots that
all test packages share (one for each CPU, `HARNESS_SLOTS` to change), so
the packages share the CPUs and do not overload them. `go test` keeps one
result for each package, so `test:60-python` gives each of its Python minors its
own
Go build cache, `<go env GOCACHE>-py3.N`, and the harness reads `UV_PYTHON`,
so the cache key has the Python of the run. The time limit: `test:50-local` and
`test:60-python` give each `go test` call `-timeout=30m`, also with `--all`. The
value is a part of the cache key, so a change to it runs each package again.

The tasks:

- `test` (the dispatcher of the `mise` tool) runs the parts of this
  repository in number order: `test:10-go`, then `test/50-local`, which runs
  gotestsum in the two modules at the same time. `mise run test --all` runs each
  test again
  (`go test -count=1`). Each run writes the JSON log of `go test -json` to
  `${XDG_STATE_HOME:-$HOME/.local/state}/bootstrap/test-runs/<UTC time>.json`
  and prints the slowest tests (`gotestsum tool slowest`). Then
  `test:60-python` runs.
- `test:60-python` runs the packages `e2e/repo/tasks`, `e2e/repo/commands`,
  `e2e/repo/pylib`, `e2e/repo/migrate`, `e2e/repo/detect`,
  `e2e/repo/langtasks`, `e2e/mac`, `e2e/macostools` and `e2e/migrations` once
  on the lowest Python minor (3.11) and once on the newest minor, the
  major.minor of `mise latest python` (30 s timeout; on a failure, the newest
  installed minor and one warning), each on the newest installed plain `X.Y.Z`
  patch of that minor. It does not test the minors between them, because a
  break shows on the lowest or the newest minor, and each minor takes 7 to 15
  minutes. It skips the minor of the `python3` of PATH (the pin), because
  `test:50-local` already ran each package on it; with no other minor, it
  prints one `print_info` line and exits 0. It installs a missing minor with
  `mise install python@3.N` before any test runs. Each
  run sets `UV_PYTHON`, puts the bin folder of that Python first on PATH and
  sets `GOCACHE`. It writes no JSON log and prints no slowest tests; it prints
  one error line for each failed minor and exits 1 when one fails. `--all`
  runs each test again.
- `test:10-go` runs `go vet` and a `gofmt` check in the two modules. Some unit
  tests compare a case with a golden file in `testdata/`; see
  `docs/design/cli.md` ("The files of `cli/`"). The screens of the TUI also have
  golden files, in `cli/internal/tui/testdata/screens/`: see the same section.
  `TestEngineNamesNoTool` fails when a string literal of the engine code names a
  tool, outside its allow list, and `TestEngineNamesNoGitValue` when it names a
  value of the `git` tool or the via of an `[installers.<via>]` table. The task
  runs the Go of the `go` tool, which this repository selects.
- To run one package or one case: `mise x -- go test ./e2e/repo/detect/` or
  `mise x -- go test ./e2e/repo/detect/ -run 'TestDetect/detect_--yes'`.

No hook and no `git:merge:<branch>` task runs a test, because a consumer does
not have the tests. Run `mise run test` by hand before you commit.

## The name of a pack

Each pack of `repo/packs.toml`, except `base`, follows the convention
`<tool>[-<type>] (<tech>)`, for example `go-cli (bubbletea)`, `rust-cli` and
`static-site (zola)`:

- This is the shown name, the label `title` of the pack. The command name, the
  key `[pack.<name>]`, is the shown name with ` (` changed to `-` and `)`
  removed, because a pack name cannot have a space: `go-cli (bubbletea)` is
  `go-cli-bubbletea`.
- `<tool>` is the language, the tool or the purpose. `<type>` is the kind of
  program: `cli`, `library`, `service`, `worker`, `webapp`, `app`, `agent` or
  `site`. `<tech>` is the framework, the product or the target that makes the
  pack different. A pack with no such thing has no parentheses.
- Each part is lower case with hyphens.

A new or a renamed pack follows the convention, and the user approves each new
name. `TestPackNames` refuses a pack that does not follow it. The convention is
not for the Mac packs and the own packs of a repository. A change that renames
or removes a pack also needs a migration step: see `docs/design/packs.md` ("The
packs of a project").

## Change a shared file

1. Change the file in `repo/tools/<tool>/`.
2. If the change adds, removes or changes a file, a mise tool, a task, a hook,
   a seed or a value of the tool, change `docs/sync/tools/<tool>.md` too
   (`claude-tool.md` for `claude`). A
   new tool needs a new file in `docs/sync/tools/`, and a line in the list of
   `docs/sync/index.md`. A removed file needs a row in "Files that bootstrap no
   longer ships" of `docs/sync/index.md`. A structural change needs a
   migration step: a format step (`repo/migrations/<N>.py` or
   `macos/migrations/<N>.py`) for the structure of bootstrap, or a tool step
   (`migrations/<N>.py` with the top-level `version = N` of the tool) for one
   tool; see `docs/design/cli.md` ("The migration scripts"). A change to
   `repo/packs.toml` changes `docs/sync/packs/base.md` or
   `docs/sync/packs/stack-packs.md` too, and a new stack pack needs a row in the
   table of `stack-packs.md`. A
   change to a tool in `macos/tools/` changes its section in
   `docs/setup/tools.md` too.
3. Commit on a local work branch. Land it on `main` with
   `mise run git:merge:main <branch>`, which merges and pushes.
4. In this repository and in each consumer repository, run
   `mise run setup:configs` on a clean tree, on a core branch. It syncs on the
   branch `ops/bootstrap-sync` from the current branch, commits
   `ops: sync bootstrap <commit>`, lands the branch on that core branch with
   `git:merge:<branch>` and deletes it. On another branch, it syncs in place
   and leaves the changes uncommitted. The
   sync also updates `bootstrap_commit`, which stays one merge behind `main`.
