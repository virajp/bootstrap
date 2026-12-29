# `.config/bootstrap/` design

This document describes the values folder `.config/bootstrap/` of a repository,
each key of its files, and their old forms. It is the one place of these keys.
`bootstrap migrate` writes the folder in a consumer repository, and the adopting
AI gives the answers (see `docs/sync/index.md`). The sync and the templates of
`repo/tools/` read it. `bootstrap config get|set|unset|show` reads and writes
each key (see [cli.md](cli.md#the-command-line)). The keys of the Mac values
file are in [mac.md](mac.md#macostoml).

See also: [repo.md](repo.md), [packs.md](packs.md),
[tools.md](tools.md),
[mise.md](mise.md), [cli.md](cli.md) and [fnox.md](fnox.md).
The exit code of each rule that stops the sync or the render is in
[cli.md](cli.md#the-exit-codes).

## The files of the folder

| File                 | Holds                                                                                                                                              | Written by                                        |
| -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| `repo.toml`          | The facts of the repository: names, branches, commits, members, environments                                                                       | `bootstrap migrate`, `bootstrap config`, the sync |
| `tools.toml`         | The tool selection, the values of each tool, and the overrides                                                                                     | `bootstrap migrate`, `add`, `remove`, `config`    |
| `releases.toml`      | The release level of each project. Optional: only `bootstrap config set` and the TUI make it                                                       | `bootstrap config set releases.<project> <level>` |
| `packs.toml`         | The own packs of the repository. Optional: only `bootstrap config set` and the TUI make it. See [packs.md](packs.md#the-own-packs-of-a-repository) | `bootstrap config set packs.<name> <pack>`        |
| `repo-generated.tsv` | The manifest of the sync. See [repo.md](repo.md#the-manifest)                                                                                      | The sync                                          |
| `config-files.toml`  | The file lists of the gates, global and for each group, from `code_files` of the `mise` tool. See [mise.md](mise.md#the-file-sets-of-the-gates)    | The sync (a template file of the `mise` tool)     |

The three TOML files `repo.toml`, `tools.toml` and `releases.toml` carry
`format = 4`. The engine writes `format` first, after the header comments, in
a block of its own: a blank line follows it, because the dprint `sortKeys` of a
consumer sorts only the keys of one block. `bootstrap_commit` goes in the next
block. `packs.toml`, the manifest and
`config-files.toml` have no format line. The engine never reads
`config-files.toml` as a values file. A sync reads `packs.toml` only when a
project records a pack that the catalog does not have: see
[`[projects.<name>]`](#projectsname).

## Example

`repo.toml`:

```toml
format = 4

bootstrap_commit = ""
core_branches = [ "main", "develop" ]
default_branch = "develop"
environments = [ "dev", "ci" ]
product_name = "my-product"
repo_name = "my-repo"
repo_url = "https://github.com/me/my-repo"

[branches.main]
landing = "pr"
merge_from = [ "develop" ]

[branches.develop]
landing = "direct-merge"
merge_never = [ "main" ]

[commits]
scopes = [ "backend", "web" ]

[worktree]
files = [ ".config/mise.local.toml" ]

[members.web]
folder = "projects/web"
label = "Web"
type = "folder"
```

`tools.toml`:

```toml
format = 4

[tools.claude]

[tools.claude.plugins.project]
"vwf@my-marketplace" = "github:me/claude-plugins"

[tools.dprint]

[tools.fnox]

[tools.git]

[tools.github]

[tools.gitleaks]

[tools.grype]

[tools.linter]

[tools.mise]

[tools.node]
env = [ "dev", "ci" ]

[tools.osv-scanner]

[tools.pre-commit]

[tools.vscode]
```

`releases.toml`:

```toml
backend = "MINOR"
format = 4
web = "PATCH"
```

## Summary of the keys

`repo.toml`:

| Key                                 | Type            | Necessary | Read by                                                                                                                      |
| ----------------------------------- | --------------- | --------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `format`                            | Integer         | Yes       | The engine: `4`, the form of the file                                                                                        |
| `repo_name`                         | String          | Yes       | `mise.toml`, `gitleaks.toml`, `fnox.toml`                                                                                    |
| `product_name`                      | String          | No        | `fnox.toml`                                                                                                                  |
| `repo_url`                          | String          | No        | `github` tool, `[home].url` of a member                                                                                      |
| `core_branches`                     | List of strings | Yes       | The scripts of `git`                                                                                                         |
| `default_branch`                    | String          | No        | `setup:configs`, `git:pull`, `git:worktree:create`, `git:worktree:update`, `git:worktree:clean`, `git:land:finish`           |
| `[branches.<branch>].landing`       | String          | No        | `git:merge:<branch>`, the scripts of `git`; the landing of `default_branch`: `git:worktree:create`, `git:worktree:update`    |
| `[branches.<branch>].merge_from`    | List of strings | No        | `git:merge:<branch>`                                                                                                         |
| `[branches.<branch>].merge_never`   | List of strings | No        | `git:merge:<branch>`                                                                                                         |
| `[commits].style`                   | String          | No        | Nothing yet                                                                                                                  |
| `[commits].scopes`                  | List of strings | No        | `git-conventional-commits.yaml`                                                                                              |
| `environments`                      | List of strings | No        | The sync                                                                                                                     |
| `bootstrap_commit`                  | String          | No        | The sync writes it                                                                                                           |
| `[worktree].files`                  | List of strings | No        | `git:worktree:setup`, `git:worktree:delete`, `git:worktree:clean`, `git:land:close`, `git:land:finish`                       |
| `topology`                          | String          | No        | Nothing in bootstrap                                                                                                         |
| `topology_reason`                   | String          | No        | Nothing in bootstrap                                                                                                         |
| `[members.<name>]`                  | Table           | No        | The sync, `setup`, `setup:configs`, `git:worktree:setup`, `git:worktree:list`, `git:worktree:update`, `git:worktree:clean`   |
| `[members.<name>].folder`           | String          | No        | The sync, `setup`, `setup:configs`, `git:worktree:setup`, `git:worktree:list`, `git:worktree:update`, `git:worktree:clean`   |
| `[members.<name>].type`             | String          | Yes       | The sync, `setup`, `setup:configs`, `git:worktree:list`, `git:worktree:update`, `git:worktree:clean`                         |
| `[members.<name>].url`              | String          | No        | `git:worktree:list`, the sync of a missing sibling                                                                           |
| `[members.<name>].label`            | String          | No        | `setup`, `setup:configs`, `git:worktree:setup`                                                                               |
| `[members.<name>].worktree_install` | String          | No        | `git:worktree:setup`                                                                                                         |
| `[home]`                            | Table           | No        | The sync writes it; `git:worktree:list`                                                                                      |
| `[projects.<name>]`                 | Table           | No        | `detect`, `check`, `describe`; the sync, for a task entry with `each = "projects.{project}"`; vwf through `bootstrap config` |
| `[projects.<name>].folder`          | String          | Yes       | `detect`, `check`; the sync, as `[projects.<name>]`                                                                          |
| `[projects.<name>].packs`           | List of strings | No        | The sync, `check`, `describe`, `config unset packs.<name>`; `add pack` and the TUI write it; vwf through `bootstrap config`  |
| `[release.<project>.<kind>]`        | Table           | No        | The sync: one `release:<project>:<kind>` task for each table                                                                 |
| `[release.<project>.<kind>].<key>`  | See below       | No        | `release:<project>:<kind>`                                                                                                   |
| `[migrations].keep`                 | List of strings | No        | The migration steps and the removal scripts; the AI or the TUI writes it                                                     |

`tools.toml`:

| Key                                     | Type            | Necessary | Read by                                                                                |
| --------------------------------------- | --------------- | --------- | -------------------------------------------------------------------------------------- |
| `format`                                | Integer         | Yes       | The engine: `4`, the form of the file                                                  |
| `[tools.<folder>]`                      | Table           | No        | The sync                                                                               |
| `[tools.<folder>].env`                  | List of strings | No        | The sync                                                                               |
| `[tools.<folder>].projects`             | List of strings | No        | `check`, `describe`; `detect` writes it                                                |
| `[tools.<folder>].<key>`                | Any             | No        | The templates, the scripts and the `when` conditions of the tools                      |
| `[tools.<folder>.files."<target>"]`     | Table           | No        | The sync: the overrides of a shared file                                               |
| `[tools.claude].skills`                 | Boolean         | No        | The sync: the condition `claude.skills` of each skill entry of a tool (default `true`) |
| `[tools.claude.plugins.user]`           | Table           | No        | `setup:ai`                                                                             |
| `[tools.claude.plugins.project]`        | Table           | No        | `setup:ai`                                                                             |
| `[tools.claude.plugins].installed`      | List of strings | No        | `setup:ai`, which writes it                                                            |
| `[install."<key>"]`                     | Table           | No        | The sync: an own entry, with `via = "mise"`                                            |
| `[install_env.<env>."<key>"]`           | Table           | No        | The sync: an own entry for one environment                                             |
| `[overrides.tools.<folder>]`            | Table           | No        | The sync: the local values of a tool                                                   |
| `[overrides.install."<key>"]`           | Table or string | No        | The sync: the properties of an entry of a selected tool                                |
| `[overrides.install_env.<env>."<key>"]` | Table or string | No        | The sync: the properties of an environment entry of a selected tool                    |
| `[overrides.mise.<path>]`               | Any             | No        | The sync: a value of the mise config, not an install entry                             |
| `[overrides.mise_env.<env>.<path>]`     | Any             | No        | The sync: a value of the mise config of one environment, not an install entry          |

`releases.toml`:

| Key         | Type    | Necessary | Read by                               |
| ----------- | ------- | --------- | ------------------------------------- |
| `format`    | Integer | Yes       | The engine: `4`, the form of the file |
| `<project>` | String  | No        | `bootstrap config`; the release tasks |

Keys are snake case. A key of a question is a `[tools.<folder>].<key>`:
`bootstrap migrate` and `bootstrap add tool <tool…>` write the answer there. See
[cli.md](cli.md#the-questions).

The gate `code:lint:60-bootstrap` runs `bootstrap check` at each commit that
changes a file of the folder. See [repo.md](repo.md#bootstrap-check).

All the paths in this document are relative to the root of the consumer
repository.

## The schema

The engine checks each key of the folder against a schema, in
`cli/internal/schema`. `check`, the sync, `config` and each other command that
reads the values use it. An unknown key, a value of the wrong type, a value
outside its enum and a missing required key each stop the command with code 2,
and the message names the key and the file.

- `repo.toml` and `releases.toml`: one table of keys in Go, with the key path,
  the type, the enum values, the default and whether the key is required.
- `tools.toml`: a key of `[tools.<folder>]` is valid when the tool is in the
  catalog of the clone and the key is `env`, `files`, `projects`, one of its
  questions or `[defaults]`, or the first segment of the key of a `{ from }`
  entry of its `[choices]` (a pick at a dotted path below `[tools.<folder>]`). A
  tool that the clone does not have stops the
  selection with
  code 3. The keys of `[overrides.tools.*]` keep the rules of
  [cli.md](cli.md#the-values-of-a-tool). An old key that lives in `repo.toml`
  now (`[tools.git].commit_scopes`, `[tools.git.branch.*]`,
  `[tools.mise].worktree_files`) gets in `[tools.*]` the error of each key
  that is not a key of the tool, and no reader uses it in
  `[overrides.tools.*]`. Only the migration of an old form moves these keys
  (see [Old forms](#old-forms)).
- The rules between keys of `repo.toml`: each `[branches.<b>]` names a branch
  of `core_branches`; `default_branch` is a core branch; each
  `[members.<name>]` has a `type` and a name of letters, digits, `-` and `_`;
  a `sibling` member has a `url`; `[home]` has `folder` and `type`; each
  `[projects.<name>]` has a lowercase kebab-case name and a `folder` of the
  repository, and no two projects have one folder.
- The rule between the two files: each name of a `[tools.<folder>].projects`
  is a `[projects.<name>]` of `repo.toml`, and a `root_only` tool has no
  `projects`.
- The rule of the recorded packs: each name of a `[projects.<name>].packs` is a
  pack of the catalog or an own pack of `packs.toml`. See
  [`[projects.<name>]`](#projectsname).

`bootstrap config set` and `unset` refuse, with code 2, a change whose result
breaks a rule, and write nothing. They do not examine the rule of the recorded
packs, except `config unset packs.<name>`.

## The keys of `repo.toml`

### `format`

The form of the file. The value is `4`. `bootstrap migrate` writes it in a new
file and in a migrated file: each format step writes its number last. Another
value stops the command with code 2. A lower value, or no key `format`, is an
old form: see [Old forms](#old-forms).

### `repo_name`

The name of the repository, for example `my-repo`. It is a literal, not the
folder name of a worktree. A new `repo.toml` gets the name of the folder of the
repository.

| Output                  | Use                                                         |
| ----------------------- | ----------------------------------------------------------- |
| `.config/mise.toml`     | `REPO_NAME` in `[env]`                                      |
| `.config/gitleaks.toml` | The `title` of the gitleaks config (a seed)                 |
| `.config/fnox.toml`     | The profile and the keychain `service` or `prefix` (a seed) |

The `setup:vscode` task uses `REPO_NAME` as the name of the VS Code profile.

### `product_name`

The name of the product, for example `my-product`. Set it in each repository of
a product with members, the root included.

With this key, the fnox keychain uses it as `service`, and `<repo_name>/` as
`prefix`. Without this key, `service` is `repo_name` and there is no prefix.

### `repo_url`

The web URL of the repository, for example `https://github.com/me/my-repo`.

| Output                              | Use                                                     |
| ----------------------------------- | ------------------------------------------------------- |
| `.github/ISSUE_TEMPLATE/config.yml` | The links to the README and to the security advisories. |
| `[home].url` of each member         | The sync of a member writes it there.                   |

Without the key, the templates write no links.

### `core_branches`

The core branches of the repository, in order, for example
`["main", "develop"]`. Each one must exist in git, locally or on origin: the
check script of `git` stops the sync when one does not. A new `repo.toml` gets
each branch of `core_branch_candidates` of the catalog that exists, in the
order of the list: the `git` tool declares `["main", "develop"]` (see
[tools.md](tools.md#the-task-keys)). With none, it gets the current branch,
born or unborn, of any name. With a detached `HEAD` and no such branch,
`migrate` stops with code 2 and the hint "check out a branch, then run
bootstrap migrate again".

- `branch_pair` of `git` is true when the list has both `main` and `develop`.
  `has_main` and `has_develop` of `git` are true when the list has `main`, or
  `develop`: each gives the task `git:merge:<branch>` of that branch. See
  [repo.md](repo.md#the-branch-model-and-the-merge-tasks).
- `protected_branches` of `git` is each core branch whose landing is not
  `direct-commit`. See [repo.md](repo.md#the-protected-branches).

### `default_branch`

The base of each change: the branch that a new branch starts from, and that
the change lands on. It can be different from the default branch of the
remote. It must be in `core_branches`. Without the key, it is `develop` when
`develop` is a core branch, else `main` when `main` is a core branch, else the
first core branch. `helpers.default_branch()` gives it to the tasks.

- `setup:configs` starts `ops/bootstrap-sync` from it, and lands the sync on
  it. See [repo.md](repo.md#the-entry-tasks).
- `git:worktree:create` starts a new branch from it, and pushes the new
  branch when its `landing` is `pr`. See
  [repo.md](repo.md#the-worktree-tasks).
- `git:worktree:update` merges `origin/<default_branch>` (or the local branch
  without `origin`) into a work branch.
- `git:pull` brings it up to date with the core branches.

The check script of `git` refuses `default_branch = "main"` when `develop` is
a core branch and `[branches.main]` has neither `merge_from` nor
`merge_never`: the defaults let only `develop` merge into `main`, so a branch
from `main` cannot land.

### `[branches.<branch>].landing`

How a branch lands on `<branch>`. `<branch>` must be in `core_branches`.

| Value           | Effect                                                                                                                                                                                                                                                                           |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `pr`            | A push of the source branch, then a pull request with `gh` or `glab`, or the URL of an open request that exists. Nothing merges locally. On `default_branch`, `git:worktree:create` also pushes a new branch with an upstream, and `git:worktree:update` pushes after its merge. |
| `direct-merge`  | The default. A local merge, then a push: a fast-forward for `develop` into `main` when `develop` is a core branch, else `--no-ff`. The `no-commit-to-branch` hook refuses a direct commit.                                                                                       |
| `direct-commit` | The same merge as `direct-merge`, and a direct commit to the branch is allowed.                                                                                                                                                                                                  |

Each repository reads only the `[branches.<branch>]` of its own `repo.toml`,
with `bootstrap config get`. This applies to a repository without submodules,
to the root of a repository with submodules, and to each member. The merge
rules are in [repo.md](repo.md#the-branch-model-and-the-merge-tasks).

The check script of `git` refuses `landing = "direct-commit"` on
`[branches.main]` when `main` and `develop` are both core branches and
`[branches.develop]` does not have it.

### `[branches.<branch>].merge_from`

The only branches that can merge into the branch. An empty list gives no limit.

- A table with both `merge_from` and `merge_never` stops the merge, also when a
  list is empty.
- The defaults without both keys are in
  [repo.md](repo.md#the-branch-model-and-the-merge-tasks).

### `[branches.<branch>].merge_never`

The branches that must not merge into the branch. An empty list gives no limit.
The rule for both keys and the defaults are in
`[branches.<branch>].merge_from`.

### `[commits].style`

The commit model. The one value is `conventional`, the default. Nothing reads
it yet.

### `[commits].scopes`

The commit scopes of `.config/git-conventional-commits.yaml`, for example
`["backend", "web"]`.

- Without the key, or with an empty list, the scopes are the names of the
  `[members.*]` tables, sorted.
- Without members, the list of scopes is empty.

### `environments`

The mise environments of the repository, from the names of `env_names` of the
catalog (see [tools.md](tools.md#the-mise-keys)). A catalog where no tool
declares `env_names` and `main_env` has no environments.

- The main environment (`main_env`) is necessary. The other names are
  optional
- Without the key, the sync uses the main environment only and prints a
  message. Without `main_env` in the catalog, it uses no environment and prints
  no message. `migrate` writes `environments = [ "<main env>" ]` in a new
  `repo.toml`, and no line without `main_env`. `bootstrap config get
  environments` opens no catalog, so without a value in the file it gives
  `null`.
- An unknown name, or a list without the main environment, stops the sync.
- The sync writes `conf.d/<folder>/mise.<env>.toml` only for these
  environments. See [mise.md](mise.md).

### `bootstrap_commit`

The commit of the last sync without a failure that changed a file. The sync
writes it. An example has an empty value. See [cli.md](cli.md#bootstrap_commit).

### `[worktree].files`

The gitignored files that `git:worktree:setup` copies from the main worktree
into a new worktree, for example `[".config/mise.local.toml"]`.

- The task copies a file only in a linked worktree.
- It does not replace a file that exists.
- It prints a warning for a file that is not in the main worktree.
- Without the key, the task has no copy step.

`git:worktree:delete`, `git:worktree:clean`, `git:land:close` (after a landing
or a request) and `git:land:finish` keep a worktree when a copy of one of these
files differs from the main checkout, or when the main checkout does not have
it. The reason names the file.

### `topology` and `topology_reason`

The shape of the product: `repo`, `monorepo` or `multi-repo`, and the reason
for it in words. Bootstrap does not read them. A plugin reads and writes them
with `bootstrap config`.

### `[members.<name>]`

One table for each member of the repository. The member list of the sync is
the git submodules, then each `[members.<name>]` table that is not a
submodule: the folder members and the sibling members.

- A submodule without a table is a member of the sync. Its folder is its path.
  Its name is the `repo_name` of its own `.config/bootstrap/repo.toml`. Without
  that value, its name is its path with each `/` changed to `_`, for example
  `backend_lib`. A table whose `folder` is a submodule path gives that
  submodule its name. A submodule without a table gets no flag of a task.
- A member name is a flag and a part of a shell variable: it has only letters,
  digits, `-` and `_`. `check` and `bootstrap config set` refuse another name
  with code 2. See [repo.md](repo.md#the-template-context).
- A `folder` member must have its folder in the repository. If not, the render
  stops. A `sibling` member whose folder is not there is left out of the sync,
  with an info line that names its `url`.
- No member is the repository itself: a `folder` of `.` stops the render. The
  merge config of the repository is in `[branches.<branch>]`.
- The templates get these values. See
  [repo.md](repo.md#the-template-context). `MEMBERS` in
  `.config/mise.toml` is the list of the folders, with one space
  between them. No task reads it.
- The tasks read the members with `helpers.members()`: each `submodule` and
  `sibling` member that has a table, through `bootstrap config get
  repo.members`.
- `setup` and `setup:configs` get a `--<name>` flag and an `--all` flag only for
  the `submodule` and `sibling` members that have a table. They run in the
  folder of the member, through `mise run --cd`. A folder member of a monorepo
  is part of the tree of the root, so it gets no flag. `setup:configs` skips a
  member that is not on the machine, or that has no `.config/bootstrap/`, with a
  warning. `code:format`, `code:lint` and `code:check` have no member flags:
  each repository and each submodule runs its own. `git:worktree:setup` runs
  `worktree_install` for each member.

### `[members.<name>].folder`

The folder of the member, relative to the root of the repository, for example
`projects/web`. The folder of a sibling starts with `../`. The default is
`<name>`. A polyrepo has no members, so it has no `[members.<name>]` table.

### `[members.<name>].type`

`submodule`, `folder` or `sibling`. Required. The render stops when the type is
not correct: a `submodule` that is not in `.gitmodules`, or a `folder` or
`sibling` that is a submodule.

| Type        | The member                                                                 |
| ----------- | -------------------------------------------------------------------------- |
| `submodule` | A git submodule of the repository, with its own `.config/bootstrap/`.      |
| `folder`    | A folder of a monorepo, part of the tree of the root.                      |
| `sibling`   | A separate repository next to this one, with its own `.config/bootstrap/`. |

### `[members.<name>].url`

The URL of the repository of the member. Required for a `sibling` member.
`git:worktree:list` shows it, and the sync names it when the folder of a sibling
is not there.

### `[members.<name>].label`

The display name of the member in the headers of `setup`, `setup:configs` and
`git:worktree:setup`. The default is `<name>`.

### `[members.<name>].worktree_install`

The install command of the member for a new worktree, for example
`pnpm install`. `git:worktree:setup` runs it as
`mise x --cd <folder> -- bash -c <command>`, so the whole command line runs in
the folder of the member, also the part after `&&`. Without the key,
`git:worktree:setup` runs the own `git:worktree:setup` task of the member, if
the member has one.

### `[home]`

The back-link of a `submodule` or `sibling` member to its home repository. The
sync of the member writes it, when `setup:configs` of the home runs it with
`BOOTSTRAP_HOME` and `BOOTSTRAP_MEMBER`. A folder member gets none. The sync
adds the table at the end of `repo.toml`, with its keys in sorted order, and
keeps each other line of the file.

| Key      | Value                                                          |
| -------- | -------------------------------------------------------------- |
| `folder` | The path from the member back to the home, for example `..`.   |
| `type`   | `submodule` or `sibling`: the type of the member in the home.  |
| `url`    | The `repo_url` of the home. Without it, `[home]` has no `url`. |

A member with `type = "submodule"` leaves out the tools with
`root_only = true`. A sibling member is its own root, so it keeps them. A
repository without `[home].type` uses the git test: a git submodule leaves them
out. See [repo.md](repo.md#root_only). `git:worktree:list` uses `[home].folder`
to find the home of the product.

### `[projects.<name>]`

A project of the repository: a folder that builds one thing, for example a
package of a workspace or a Go module. Each repository lists its own projects.
vwf keeps the other facts of a project in its own files, by the same name.

```toml
[projects.web]
folder = "apps/web"

[projects.api]
folder = "services/api"
packs = [ "typescript-service-hono", "cloudflare-d1" ]
```

- The name is lowercase kebab case, for example `my-app`.
- `folder` is the path of the folder from the root of the repository, without
  `..`. `.` is the root. Two projects cannot have one folder.
- `packs` is the list of the packs of the project, by name. It is optional: a
  missing key and an empty list are the same. It records the packs, and it
  selects no tool. See [The packs of a project](#the-packs-of-a-project).
- `bootstrap detect` proposes the tables, and `detect --add` writes them. vwf
  writes a new one with `bootstrap config set repo.projects.<name>`. See
  [cli.md](cli.md#the-projects-of-detect).
- `bootstrap check` stops with code 2 when the folder is not there.
- `bootstrap config unset repo.projects.<name>` stops with code 2 while a tool
  lists the name. Else it also removes the `packs` of the project, with no stop.

The library `helpers.py` of the `mise` tool reads the projects of a tool with
`helpers.tool_projects(tool)`. The tasks of the language tools use the
projects: see [`[tools.<folder>].projects`](#toolsfolderprojects).

#### The packs of a project

`bootstrap add pack <pack…> --project <name>` writes the names into `packs`. A
reader, for example vwf, finds the labels of each pack in `bootstrap catalog`
and `bootstrap describe`. See [cli.md](cli.md#add-and-remove).

- The project of the root (`folder = "."`) has the packs of the whole
  repository, for example `ci-github-actions` or `workspace-pnpm`.
- Each name is a pack of `repo/packs.toml` of the clone, or a `[pack.<name>]`
  table of `packs.toml`, also one that is not valid. Else `bootstrap check`, the
  sync and each command that plans a sync stop with code 2, before a write:
  `[projects.<project>].packs in <file> names <pack>, which is not a pack of
  bootstrap or of this repository - remove it, or add the own pack`.
- These commands read `packs.toml` for this rule only when the catalog does not
  have a recorded name. When the file does not parse then, the message is its
  parse error. `check` with no clone examines no recorded name.
- To change the list by hand, use
  `bootstrap config set repo.projects.<name>.packs '<JSON list>'` or
  `bootstrap config unset repo.projects.<name>.packs`, or `p` on the pack in the
  TUI (see [cli.md](cli.md#the-tui)). The two commands examine only the form of
  the list, so they need no clone, and they also work when a wrong name stops
  the sync.
- A name that is two times in a list is valid and has no effect.
- `remove tool` changes no `packs` list, and the removal of a name from the list
  removes no tool.

### `[release.<project>.<kind>]`

One release of a project. `<project>` is the name of a `[projects.<name>]`
table of the same file. `<kind>` is a name in lowercase kebab case, for
example `prod`, `staging`, `production` or `local`. The `git` tool ships the
task
`release:<project>:<kind>` for each table, and `git:tag`. See
[repo.md](repo.md#the-release-tasks).

```toml
[projects.web]
folder = "web"

[release.web.prod]
preflight = [ "p:check" ]
tag = "web-v{version}"
type = "tag"
version = "package.json"
workflow = "release.yml"

[release.web.local]
args = [ "--target", "dev" ]
task = "p:local"
type = "task"
```

| Key         | Types | Necessary | Default | Meaning                                                                                                                              |
| ----------- | ----- | --------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `type`      | Both  | Yes       |         | `tag`: the release is a tag, and CI starts on it. `task`: an own task does the release, for example a build on this machine.         |
| `tag`       | tag   | Yes       |         | The name of the tag, with `{version}`, for example `"v{version}"`. Two tables of one file cannot have the same tag.                  |
| `version`   | tag   | No        | `tag`   | The source of the version: `tag`, the last tag of `tag`, or a `.json` file or a `Cargo.toml`, relative to the folder of the project. |
| `branch`    | tag   | No        |         | The core branch of the release commit and of the tag. Without it, the release task of `git` uses `main`.                             |
| `from`      | tag   | No        |         | Another tag kind of the project: the table promotes the last version of that kind. It has no `version`.                              |
| `preflight` | Both  | No        | `[]`    | The tasks that run first, for example `["p:check"]`.                                                                                 |
| `workflow`  | tag   | No        |         | The workflow file that the tag starts, for example `"release.yml"`. With `--push`, the task watches its run with `gh run watch`.     |
| `task`      | task  | Yes       |         | The own task that does the release. It owns each step: a build on this machine, or a bump and a tag.                                 |
| `args`      | task  | No        | `[]`    | Fixed arguments of `task`: the task runs `mise run <task> <args…>`. Two tables can share one task with different `args`.             |

`bootstrap check` stops with code 2 when the project is not a
`[projects.<name>]` table, the kind is not kebab case, a table has no type or a
key of the other type, a `tag` table has no `tag` or a `tag` without
`{version}`, two tables have one `tag`, `branch` is not a core branch,
`version` is not `tag` or a relative path in the folder of the project with no
empty, `.` or `..` part, `from` is not another tag kind without `from`, a
table has both `from` and `version`, or a project has more than one tag kind
without `from`. The engine checks only the path of a version file: the check
script of `git` refuses a version file that is not a `.json` file or a
`Cargo.toml`, and a file whose name is only `.json`. A change of a table needs
a sync, because the sync writes the tasks.

### `[migrations].keep`

A list of item ids of the migration steps, for example `[ "M76-env-pin" ]`. A
step that exits 6 prints an item for each open point (see
[cli.md](cli.md#the-migration-scripts)). When the user keeps a file as it is,
the AI writes the item id into this list with `bootstrap toml`, as the prompt of
the run says. In the TUI, the key `k` keeps an item, and Apply writes its id. A
step prints no item for an id of the list, so it can finish, and that question
does not come again. `[migrations]` has no other key.

## The keys of `tools.toml`

### `format`

The form of the file. The value is `4`, as in `repo.toml`.

### `[tools.<folder>]`

One table for each tool that the user selected, and for each required member of
the `base` pack, so that a user can write values in it. A dependency needs no
table: the sync selects it through `depends`. Each key is a folder
`repo/tools/<folder>/` of `bootstrap`.
`bootstrap add tool <tool…>`, `bootstrap add pack <pack…> --project <name>` and
`bootstrap remove tool <tool…>` change these tables. The sync writes an empty
table for each required member of `base` that has none, also when the user
deleted it by hand. See [cli.md](cli.md#the-tables-of-the-required-members). An
`env` in the table of a required tool can only add environments, and the sync
examines it. See [packs.md](packs.md#the-base-pack). A table for a dependency
also selects the tool, so the tool stays when no other tool needs it (see
[cli.md](cli.md#add-and-remove)). Its values follow the rule of a base or
dependency
tool in `[tools.<folder>].<key>`.

- `env` selects the environments, and each other key is a value of the tool. See
  `[tools.<folder>].<key>`
- The sync adds the `depends` of each tool, depth first
- All dependencies are configured for same environment as parent
- A tool that is installed for `dev` environment will have all it's dependencies
  configured for `dev`
- The `envs` of a dependency must include each environment of its parent. If
  not, the sync stops. See
  [mise.md](mise.md#the-environments-of-a-mise-tool)
- Without `[tools]`, the repository gets only the required members of the
  `base` pack, and the sync writes their tables
- A list, `tools = [...]`, is the old format. It stops the sync, and the
  message names the table format
- A folder that is not in `bootstrap` stops the sync
- A tool with `root_only = true` in a submodule member stops the sync. See
  [repo.md](repo.md#root_only)

### `[tools.<folder>].env`

The environments of the tool, for example `["dev", "ci"]`. Without the key,
the tool gets the `default_envs` of its `tools.toml`. See
[mise.md](mise.md#the-environments-of-a-mise-tool) for the rules of this list.

### `[tools.<folder>].projects`

The projects that the tool serves: names of `[projects.<name>]` tables of
`repo.toml`, for example `projects = ["web"]`. Without the key, the list is
empty. `bootstrap detect` proposes the names, and `detect --add` writes them.
`bootstrap check` runs the detect script of the tool one time, in the root,
and warns when the script no longer reports the folder of a project of the
list. The link also passes when a workspace reader gives the folder as a member
of a workspace of the tool, or as the root of a workspace with a member that
the script reports. `check` also warns when the script reports a project folder
that no project of the list covers. A `root_only` tool has no `projects`. See
[cli.md](cli.md#the-projects-of-detect).

`env` and `projects` are the engine keys of a tool: the values merge does not
merge them, and the `values` of a script of the tool do not have them.
`helpers.tool_projects(tool)` of the `mise` tool returns the projects of a tool
as a sorted list of `(name, folder)` tuples, with the folder of each
`[projects.<name>]` of `repo.toml`. It reads `[tools.<tool>].projects` only,
not `[overrides.tools.<tool>].projects`. A missing file, a file that is not
valid TOML, a `projects` value that is not a list of strings, and a name with
no `[projects.<name>]` table with a `folder` string, and a folder that is
absolute or has a `..` part after `posixpath.normpath`, stop the task with one
`print_error` line and `sys.exit(2)`.

The tasks use the projects. Each task of a language tool (`node`, `python`,
`flutter`, `swift`, `kotlin`, `android`, `go`, `rust`) takes its run folders
from `helpers.project_folders(tool, names, reader=None)`, which calls
`tool_projects`. The one exception is `code:check:80-tsc` of `node`: it runs in
the folders with a `tsconfig.json` in the git file list, and does not read the
projects. The rules of `project_folders`:

- With a `projects` list, the run folders are the folders of the projects; the
  root is not added. A project folder with no manifest name of the tool gives
  one warning, and the task skips it.
- Without the list, or with an empty list (the fallback), the run folders are
  the root and each folder down to 4 levels of the git file list
  (`git ls-files --cached --others --exclude-standard`) that holds a manifest
  name of the tool. A folder with a part `.git`, `.config`, `node_modules`,
  `vendor`, `testdata`, `fixtures` or `__fixtures__`, or inside a
  `.xcodeproj` or `.xcworkspace` bundle, is not a run folder. A declared
  project is never skipped for these parts.
- With the workspace reader of the tool, each run folder that is a member of a
  workspace is replaced by the workspace root, so the task runs once for the
  workspace. The go tasks use no reader: each `go.mod` folder is its own run
  folder.
- A Gradle tool (`kotlin`, `android`) uses the build root of a project: the
  folder, else its nearest parent folder with `settings.gradle.kts` or
  `settings.gradle`. Its setup and test tasks need an executable `gradlew` in
  the build root. A folder inside a Flutter project belongs to the
  `flutter` tool for setup. The detect script of a Gradle tool (`kotlin`,
  `android`, `java`) maps a declared folder in the same way: it reports the
  declared folder, and leaves out the build root that the folder maps to, so
  `check` gives no warning for a declared Gradle module.

A gate of a language maps each file to the nearest run folder that holds it
(`helpers.project_of`), and skips a file outside each run folder. The details
of each tool are in its file in `docs/sync/tools/`.

### `[tools.<folder>].<key>`

A value of the tool, for its templates and its scripts: one of its questions
or `[defaults]`, or a pick of a `{ from }` choice at its dotted path, for
example `[tools.mise.defaults.features]` with `ssh-agent = "1password"`. See
[tools.md](tools.md#the-from-choices).

```toml
[tools.node]
env = [ "dev", "ci" ]
registry = "https://registry.example.com"
```

The sync merges the value over the `[defaults]` of the tool and the
contributions
of the selected tools and the derived values, and a template reads the result
as `.config` or `.all`. See
[cli.md](cli.md#the-values-of-a-tool).

A template reads a key of `repo.toml` at its own path, for example
`.commits.scopes` or `.worktree.files`. The sync gives the tools no key of
`repo.toml` under an old name.

### `[tools.<folder>.files."<target>"]`

The overrides of the bootstrap items of a shared file of the tool, for example
`[tools.git.files.".gitignore"]` with `"*.log" = { "$mode" = "remove" }`. See
[cli.md](cli.md#overrides-of-a-shared-file). The own items of
the user go directly in the file.

### `[tools.claude].skills`

A boolean, a `[defaults]` of the `claude` tool, `true` by default. Each skill
entry of a tool, for example `.claude/skills/kotlin/SKILL.md` of `kotlin`, has
the condition `claude.skills`: with `true`, the sync writes the skills of the
selected tools to `.claude/skills/`; with `false`, or without the `claude`
tool, it writes none, and the stale rule removes the synced copies. The value
does not stop the bootstrap section of `CLAUDE.md` or the LSP plugin of
`setup:ai`. The `claude` tool also has
the tables `claude_md.deps` and `claude_md.gates`, empty by default: the other
tools fill them in `[contributes.claude.claude_md]`, and a user does not write
them. See [tools.md](tools.md#skills).

### `[tools.claude.plugins.user]` and `[tools.claude.plugins.project]`

The Claude plugins of each scope. Each key is `"<plugin>@<marketplace>" =
"<source>"`. Both are `[defaults]` of the `claude` tool, empty by default.
Another selected tool can add entries in `[contributes.claude]`, for example
`vwf@virajp-plugins` of `virajp-plugins`: `bootstrap config get` returns them
with `contributed_by`. See [repo.md](repo.md#the-claude-plugins).

### `[tools.claude.plugins].installed`

The record of `setup:ai`: a list of `"<plugin>@<marketplace>"`, the project
plugins that it installed, or found installed while listed. A `[defaults]` of
the `claude` tool, empty by default. `setup:ai` writes it with
`bootstrap config set`, and uninstalls a recorded plugin that leaves
`[tools.claude.plugins.project]`. A user does not write it. See
[repo.md](repo.md#the-claude-plugins).

### `[overrides.tools.<folder>]`

The local values of a tool, which win over its `[tools.<folder>]` table, with
the keys of that table. See [cli.md](cli.md#the-values-of-a-tool). A key of
`repo.toml` has no override: change it in `repo.toml`, with
`bootstrap config set`.

### `[install."<key>"]` and `[install_env.<env>."<key>"]`

The own install entries of the repository: a mise tool that no selected tool
ships, for example `[install."npm:cowsay"]` with `via = "mise"` and
`version = "latest"`. The key is the mise tool key, and the other properties
are the options of mise, as in the `[install]` table of a tool (see
[tools.md](tools.md)). An own repo entry installs only through mise: another
`via` stops the sync with code 2. An entry of `[install]` with no `envs` goes
into each environment; an entry with `envs`, and each entry of
`[install_env.<env>]`, go only into those environments. An own entry has no
`requires_found`. The sync renders the own entries into the generated folder
`conf.d/zz-install/` (the key `own_install_folder` of the `mise` tool). See
[mise.md](mise.md).

The key and the via identify an entry across the scopes `[install]` and
`[install_env.<env>]`. An own entry with the key and the via of an entry of a
selected tool stops the sync and `bootstrap check` with code 2 when the
environments of the two entries overlap (an `[install_env.<env>]` entry has
`<env>`, an `[install]` entry has its `envs`, else each environment). An own
entry that does not overlap stays and installs. The fix names the override of
the scope of the overlapping tool entry: `[overrides.install."<key>"]` for a
tool entry of `[install]`, else `[overrides.install_env.<env>."<key>"]`. See
[mise.md](mise.md#the-own-install-entries).
`bootstrap migrate` moves the `[tools]` keys of
`.config/mise/conf.d/zz-repo/` into these tables (format step 4).

### `[overrides.install."<key>"]` and `[overrides.install_env.<env>."<key>"]`

The local properties of an install entry of a selected tool, for example
`[overrides.install.node]` with `version = "24"`. A string is the version. The
`via` of an entry is fixed: an override that sets `via`, `envs`, `depends`,
`requires`, `requires_found` or `files` stops the sync with code 2. An override
of a key that no selected tool ships stops the sync with code 2, with the fix
"write an own entry". An override never changes an own entry: edit the own
entry directly.

The old paths `[overrides.mise.tools]`, the `packages` table of
`[overrides.mise.bootstrap]` and `[overrides.mise_env.<env>.tools]` stop the
sync with code 2, and the message names the new path.

### `[overrides.mise.<path>]` and `[overrides.mise_env.<env>.<path>]`

Values that replace the defaults of the mise config of the tools, for
example `[overrides.mise.env]` or `[overrides.mise.settings]`. They do not
change an install entry. See [mise.md](mise.md#the-overrides).

## The keys of `releases.toml`

### `<project>`

The release level of a project: `NONE`, `PATCH`, `MINOR` or `MAJOR`. The
default is `NONE`. `bootstrap config set releases.<project> <level>` keeps the
higher level when the file already has one, and creates the file with
`format = 4` when it is not there. `bootstrap config unset releases.<project>`
clears it. The task `release:<project>:<kind>` of a tag kind reads the level,
and its release commit clears it. The release tasks of the plugins still read
`.config/releases.yaml` until they move to `[release.<project>.<kind>]`;
`migrate` does not move that file.

## The keys of `packs.toml`

### `[pack.<name>]`

An own pack of the repository. The form and the rules are in
[packs.md](packs.md#the-own-packs-of-a-repository). `[pack.<name>]` is the only
key: another top-level key gets a warning and has no effect.

`bootstrap config` names a pack `packs.<name>`, and reads and writes it as a
whole. `config set` makes the file, and `config unset` of the last pack removes
it. `config unset` stops with code 2 while a project records the pack, except
when the catalog has a pack of that name. The tab Config of the TUI makes the
same edits (see [cli.md](cli.md#the-tab-config)).

## Reserved names

The sync merges these keys into the template context before the values:
`members`, `member_folders`, `member_types`, `member_tables`, `submodules`,
`tools`, `cli_dir`, `config` and `all`. Thus a key of the same name in the
values does not replace the value of the sync. `tools` of the values is the
input of the sync, not the value that the templates get. `member_tables` is the
names of the members that have a `[members.<name>]` table. The context also
has `member`, the old name of `[members.*]`, with the same tables.

## Old forms

A values file with a `format` below `4`, or with no key `format`, is an old
form. `bootstrap migrate` brings it to the newest form with the format steps of
`repo/migrations/` of the clone, then runs the pending tool steps of the
selected tools (see [cli.md](cli.md#the-migration-scripts)). The steps run in a
scratch copy of the repository, and the engine writes their changes only after
consent (a terminal answer, or `--yes`). A dry run of `migrate` shows the
change list and writes nothing.

`bootstrap sync` runs no migration step. With an old form, or with a tool step
that
did not run, `sync` (also with `--dry-run`, and `setup:configs` through it) and
`check` stop with code 2 and write nothing. The message names the old format or
the tool versions, and the hint is "run bootstrap migrate, then bootstrap sync".
The old file `.config/bootstrap.toml` alone stops each command but `migrate`
in the same way.

When a step needs a decision of the user, it prints an item, and `migrate` stops
with code 6 and prints a prompt for an AI app. Run `bootstrap migrate`. When it
exits 6, paste the prompt that it prints into an AI app. A person can also do
the migration in the TUI (see [cli.md](cli.md#the-migration-of-the-tui)). When
the user keeps a file as it is, the item id goes into
[`[migrations].keep`](#migrationskeep).

| Step                   | Input                                         | Output                                                                                         |
| ---------------------- | --------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `repo/migrations/2.py` | `.config/bootstrap.toml` with no key `format` | `format = 2`: a table for each tool of the old packs, and the old top-level keys moved (below) |
| `repo/migrations/3.py` | `.config/bootstrap.toml` with `format = 2`    | The values folder `.config/bootstrap/` with `format = 3` (below)                               |
| `repo/migrations/4.py` | The values folder with `format = 3`           | `format = 4`: the `[install]` tables, and the old files and keys of the repository (below)     |

The engine runs each step from the format of the file to the newest. For a
file at a format N above 1, it runs step N again first: a clean file finishes
step N with no change, and a file that still has a part of an old form gets
that part. Each step is idempotent, and writes its format number last.

### Step 2: the packs and the old top-level keys

A file with no key `format`, or with a `[packs.<name>]` table, is an older
form. Step 2 expands each `[packs.<name>]` table and the old implicit pack
`base` with the frozen copy of the packs file of before `format = 2`,
`repo/migrations/packs-v2/repo.toml` (only the `default = true` members, and
the nested packs). It writes a `[tools.<name>]` table for each such tool and
each new dependency that has no table, and removes the `[packs.*]` tables. A
new table gets the `env` of its old pack. A tool that already has a table keeps
its own `env`. When two old packs give one tool different `env` lists, the
table gets both. When one source has no `env`, the table has no `env`. A tool
of the frozen copy that the clone no longer has gets no table. A file with a
key `format` and a `[packs.*]` table, or another old key of the table below,
gets only that part: no tables of the pack `base`, and its format does not
change.

| Old form                | Step 2 moves it to                                                                                 |
| ----------------------- | -------------------------------------------------------------------------------------------------- |
| No key `format`         | A table for each tool of the old pack `base`                                                       |
| `[packs.<name>]`        | A `[tools.<name>]` table for each tool of the old pack, with the `env` of the pack                 |
| `commit_scopes`         | `[tools.git].commit_scopes` (step 3 moves it to `[commits].scopes`)                                |
| `[branch.<branch>]`     | `[tools.git.branch.<branch>]` (step 3 moves it to `[branches.<branch>]`)                           |
| `worktree_files`        | `[tools.mise].worktree_files` (step 3 moves it to `[worktree].files`)                              |
| `[claude.plugins.*]`    | `[tools.claude.plugins.*]`                                                                         |
| `extensions`            | `.vscode/extensions.json`, as own items of the shared file                                         |
| `[overrides.gitignore]` | `add`: lines of `.gitignore`. `remove`: `[tools.git.files.".gitignore"]` with `"$mode" = "remove"` |

The items of step 2: a `[packs.<name>]` table of a pack that the frozen copy
does not have, a `[tools.<name>]` table of a tool that the clone does not have,
and a `.vscode/extensions.json` that does not parse. With an item, the step
writes the rest, and no format.

### Step 3: the values folder

`.config/bootstrap.toml`, with its overrides file
`.config/bootstrap.overrides.toml` and its manifest
`.config/repo-generated.tsv`, is the old form of the values folder. Step 3
splits it:

- `repo.toml` gets each top-level key of the old file, with the moves of the
  table below, `core_branches` and `format = 3`.
- `tools.toml` gets its `[tools.*]` and `[overrides.*]` tables, without the
  keys that move to `repo.toml`, and `format = 3`.
- The `[tools.*]` tables of the overrides file go to `[overrides.tools.*]` of
  `tools.toml`. A key of the overrides file that moves to `repo.toml` goes
  there directly, and wins over the value of the old file.
- `.config/repo-generated.tsv` moves to `.config/bootstrap/repo-generated.tsv`.
- The old values file and the overrides file go.
- `.config/releases.yaml` stays where it is.

`core_branches` is the `main` and `develop` that exist in git, locally or on
origin, in that order. The comments of the old file stay.

| Old key                                                       | Step 3 moves it to                                                                                             |
| ------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| `[tools.git].commit_scopes`                                   | `[commits].scopes` of `repo.toml`                                                                              |
| `[tools.git.branch.<b>].merge_model = "pr"`                   | `[branches.<b>].landing = "pr"`                                                                                |
| `merge_model = "direct"` or none, with `direct_commit = true` | `[branches.<b>].landing = "direct-commit"`                                                                     |
| Each other `[tools.git.branch.<b>]`                           | `[branches.<b>].landing = "direct-merge"`                                                                      |
| `[tools.git.branch.<b>].merge_from`, `merge_never`            | `[branches.<b>]`, unchanged                                                                                    |
| `[tools.mise].worktree_files`                                 | `[worktree].files` of `repo.toml`                                                                              |
| `[member.<name>]`                                             | `[members.<name>]`; a table without `type` gets `submodule` when its folder is in `.gitmodules`, else `folder` |
| Each other top-level key                                      | `repo.toml`, unchanged                                                                                         |
| `[tools.*]` and `[overrides.*]`                               | `tools.toml`                                                                                                   |
| `.config/bootstrap.overrides.toml`                            | `[overrides.tools.*]` of `tools.toml`                                                                          |
| `.config/repo-generated.tsv`                                  | `.config/bootstrap/repo-generated.tsv`                                                                         |

`[commits].style = "conventional"` is written too. A sibling member and its
`url` are not migrated: add them with `bootstrap config set`.

The items of step 3: a `[tools.git.branch.<b>]` table of a branch that is not
`main` or `develop`, or that does not exist; no branch `main` and no branch
`develop`; and a values folder next to the old file. With an item, the step
writes nothing.

With both the old file and the folder, each command, `migrate` included, stops
with code 2 and the fix "remove one: compare .config/bootstrap.toml with
.config/bootstrap/". A leftover `.config/bootstrap.overrides.toml` next to the
folder is not read and stops nothing. A folder without `repo.toml` or
`tools.toml` stops each command but `migrate` with code 2; `migrate` creates the
missing file.

### Step 4: the `[install]` table and the old files

Step 4 moves the install entries to the `[install]` form and does the old
items of the repository:

- Each `[tools]` key of `.config/mise/conf.d/zz-repo/mise.<env>.toml` goes into
  the own
  [`[install]` or `[install_env.<env>]`](#installkey-and-install_envenvkey)
  of `tools.toml`, with `via = "mise"`. A key that a selected tool ships
  becomes an override of the changed properties.
- Each `[env]` or `[settings]` key of `zz-repo/mise.<env>.toml` that a selected
  tool ships for `<env>` goes, with no item, to
  [`[overrides.mise_env.<env>.env]` or `[overrides.mise_env.<env>.settings]`](mise.md#the-rule-of-zz-repo)
  of `tools.toml`. The effective value stays.
- `[overrides.mise.tools]` goes to `[overrides.install]`, and
  `[overrides.mise_env.<env>.tools]` to `[overrides.install_env.<env>]`.
- The own test tasks move into `50-local` parts (below), and a known old copy
  of a shipped part goes.
- `mise run setup:worktree` becomes `mise run git:worktree:setup` (below).
- The old files and keys of earlier versions of bootstrap go, for example
  `[overrides.graphifyignore]` and the files of the old repo-sync tool. A file
  with the `Synced from bootstrap` header, or with a row in the manifest, goes
  without a question. Each other old file is an item: the user decides.

`core_tools` in `repo.toml` is not used. The sync prints a message: delete it.
The `env` of each entry, else `default_envs`, decides the environments.

### The own test tasks

The `mise` tool ships the dispatchers `test`, `test:e2e` and `test:golden`. A
task of the repository at one of their paths is an old form. It is a regular
file that the manifest does not list, without the bootstrap header. Step 4
moves it:

| Old form, below `.config/mise/tasks/` | Step 4 moves it to     |
| ------------------------------------- | ---------------------- |
| `test`, `test/_default`               | `test/50-local`        |
| `test/e2e`, `test/e2e/_default`       | `test/e2e/50-local`    |
| `test/golden`, `test/golden/_default` | `test/golden/50-local` |

When the target exists, the step prints an item and moves nothing.

A known old copy of a part of a selected tool is not moved: step 4 deletes it.
It is a file at the old path or at `<group>/50-local` whose sha256 is in the
`replaces` of the part, for example the old `test/golden` task of the compose
pack of stackgen. See [tools.md](tools.md#the-tasks-table). A file at the old
path with another content is an item.

### The old worktree command

`mise run setup:worktree` runs the old name of `git:worktree:setup`, and no
task has that name now. It is an old form in the seed `.config/wt.toml` and in
a `[members.<name>].worktree_install` of `repo.toml`. Step 4 writes
`mise run git:worktree:setup` in its place, and the rest of the file or value
stays. Another file that names an old task name is an item.

## The location of the folder

The default path is `.config/bootstrap/`. `BOOTSTRAP_VALUES` names a different
folder; its files keep their names inside it. Without the folder, each command
except `bootstrap migrate`, `version`, `settings` and the `mac` commands stops
with code 2 and the fix "run bootstrap migrate". During `migrate` and each sync,
the
engine points `BOOTSTRAP_VALUES` at the temporary folder of the planned values,
so a script that runs `bootstrap config get` reads the new keys, also during a
migration. See [cli.md](cli.md#the-engine-variables).
