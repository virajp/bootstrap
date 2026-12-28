# Adopt bootstrap, and change the tools of a repository, for vwf

These instructions are for an AI agent that works in a consumer repository.
This file is the one entry point of `bootstrap` for the vwf plugin. vwf reads
only this file. This file sends the agent to the other
files of `docs/sync/`. Each instruction uses the CLI `bootstrap`. Install it
with `mise use -g github:virajp/bootstrap`.

## How a plugin uses this file

1. Clone `bootstrap` into a temporary directory. `--filter=blob:none` gets
   all the commits, for the update check of `index.md`, but only the files of
   the newest commit:

   ```bash
   tmp=$(mktemp -d)
   git clone --quiet --filter=blob:none https://github.com/virajp/bootstrap.git "$tmp"
   ```

2. Read `"$tmp"/docs/sync/vwf.md`, this file.
3. Give the instructions of the next section to the agent that reads this
   file.
4. Remove the clone after the agent completes: `rm -rf "$tmp"`.

The plugin never reads or edits a file of `.config/bootstrap/` itself. It reads
and writes each value of a repository with `bootstrap config`, and the agent
that reads this file changes the tools with `bootstrap`.

| Job                       | Command                                                                                                                                                                                                                                      |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Check the contract        | `bootstrap contract --json`; `data.versions` must hold the version the plugin reads                                                                                                                                                          |
| Read the repository       | `bootstrap describe --json`: the values, tools (each with its `category` and its `projects`), members, task ports, LSP servers (`lsp`) and the own packs of the repository (`packs`)                                                         |
| Read the LSP servers      | `bootstrap lsp --json`; `data.servers` holds each server as a verbatim entry of Claude's `lspServers`                                                                                                                                        |
| Check the LSP servers     | `mise run code:lsp:check`: each server resolves in the dev env; exit 1 names the fix (`MISE_ENV=dev mise install` for a pinned server, the Xcode Command Line Tools (`xcode-select --install`) or Xcode for the host server `sourcekit-lsp`) |
| Read the tool catalog     | `bootstrap catalog --json`: the categories, tools and packs of the clone, each pack with its `labels` and the `values` of its members                                                                                                        |
| Read one value            | `bootstrap config get <key> --json`; `data` is `{"key", "value", "source"}`, with `contributed_by` when other tools contributed to the value                                                                                                 |
| Read all the values       | `bootstrap config show --json`; the own packs are not in it                                                                                                                                                                                  |
| Read the own packs        | `bootstrap config show packs --json`, or `packs` of `bootstrap describe --json` with only the valid packs                                                                                                                                    |
| Write one value           | `bootstrap config set <key> <value> --json`; `data` is `{"key", "value"}`                                                                                                                                                                    |
| Remove one value or table | `bootstrap config unset <key> --json`; `data` is `{"key"}`                                                                                                                                                                                   |
| Change the tools          | `bootstrap add`, `remove`, `replace`, `migrate` or `detect --add` with `--json` and `--dry-run`, then with `--yes`                                                                                                                           |

Each `--json` command prints one JSON envelope on stdout, on one line, and
each other line on stderr:

```text
{"contract":1,"command":"config get","ok":true,"code":0,"data":{"key":"repo.repo_name","value":"app","source":"file"},"errors":[],"warnings":[]}
```

The exit code is `code`, and `ok` is `true` only when `code` is `0`. Each item
of `errors` and `warnings` is `{"code", "message", "path"}`. A write command
with `--json` never prompts: without `--yes` or `--dry-run` it stops with code
2, and with `--yes` a question without an answer stops it with code 2 and lists
the question in `data.plan.pending`. `bootstrap migrate --json` exits 6 when
a migration step needs a decision, and `bootstrap remove` or `replace` with
`--json` when a removal script needs one: `data.prompt` holds the prompt, and
`data.items` the items, each `{"step", "id", "file", "key", "question",
"instruction"}`. `config get --format json` still prints
the bare `{"key", "value", "source"}`, with `contributed_by` when it has one,
for a script. The full contract is
"The JSON contract" of `docs/design/cli.md` in the clone.

A key starts with the file: `repo.<key>` for a fact of the repository,
`tools.<tool>.<key>` for a value of a tool, `releases.<project>` for a release
level (`NONE`, `PATCH`, `MINOR` or `MAJOR`), and `packs.<name>` for an own pack.
The keys a plugin uses
most:

| Key                            | Value                                                                                                                                                                   |
| ------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `repo.core_branches`           | The core branches, in order, for example `["main", "develop"]`.                                                                                                         |
| `repo.branches.<b>.landing`    | How a branch lands on `<b>`: `pr`, `direct-merge` (the default) or `direct-commit`. Under `pr` of the default branch, `git:worktree:create` pushes a new branch.        |
| `repo.commits.scopes`          | The commit scopes. The default is the names of the members.                                                                                                             |
| `repo.members.<name>`          | A member: `type` (`submodule`, `folder` or `sibling`), `folder`, `url`, `label`.                                                                                        |
| `repo.projects.<name>`         | A project: its `folder` from the root, `.` for the root, and its optional list `packs`. `bootstrap detect --add` writes the folder, and `bootstrap add pack` the packs. |
| `tools.<tool>.projects`        | The projects that the tool serves; its tasks run in them. `bootstrap detect --add` writes them.                                                                         |
| `repo.home`                    | In a member: the back-link to its home, `folder`, `type` and `url`. The sync writes it.                                                                                 |
| `repo.topology`                | `repo`, `monorepo` or `multi-repo`, with `repo.topology_reason`. Bootstrap does not read them.                                                                          |
| `packs.<name>`                 | An own pack of the repository, one JSON object: its members with their values, `description` and `labels`.                                                              |
| `tools.claude.plugins.<scope>` | The Claude Code plugins of the scope `user` or `project`, with the contributed entries.                                                                                 |

`get` of a `repo.*` or `releases.*` key that is not set exits 0 and prints its
default with `"source": "default"`, or `null`. `get` of a `tools.*` key prints
the value that a sync uses: the merge of the defaults, the contributions of
the other selected tools, the derive scripts and the file, in that order.
`source` names the winner: `file`, `derived`, `contributed` or `default`. A
value that other tools contributed to also has `contributed_by`, the list of
those tools. A tool that is not selected gives `null` with
`"source": "unselected"`. A `tools.*` key needs the catalog: `--clone`,
`BOOTSTRAP_CLONE` or the cache clone. `get` never fetches, so with no catalog
it exits 2 with no value. A key segment with a dot is double-quoted:
`repo.branches."release.1".landing`. The keys and their rules are in
`docs/design/bootstrap-config.md` of the clone.

A plugin runs the git actions of a repository through its `git:*` tasks, not
with raw git. `bootstrap describe --json` reports which of them the repository
has:

| Task                                                                              | Action                                                                                                                                                                                                                                                                                                                                                                   |
| --------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `git:merge:<branch> [<source>]`                                                   | Land a branch on the core branch `<branch>`, by its `landing`. The name is always the destination. Under `pr`, an open request from the source to the destination gets the push, and the task prints its URL and exits 0.                                                                                                                                                |
| `git:worktree:create <branch> [--from <base>] [--no-setup] [--trust] [--no-push]` | Add a worktree for the branch in `.worktrees/<branch>`, then trust and set it up. For a branch only on `origin`, the task runs `mise trust` and the setup only with consent, `--trust` or a yes on a terminal; without consent, it runs neither, prints the two commands to run after a review, and exits 0. A new branch tracks no upstream, except under `pr` (below). |
| `git:worktree:setup`                                                              | Set up the worktree that it runs in.                                                                                                                                                                                                                                                                                                                                     |
| `git:worktree:delete <branch>`                                                    | Remove the worktree of the branch, and the branch when a core branch, local or on `origin`, has each of its commits, or a merged request holds its tip. It refuses a locked worktree and work that the removal loses (see below).                                                                                                                                        |
| `git:worktree:update [--no-setup]`                                                | Merge the default branch into the work branch of the worktree, of its submodules and of its siblings. One JSON object when stdout is not a terminal.                                                                                                                                                                                                                     |
| `git:worktree:clean [--dry-run]`                                                  | Remove the finished worktrees and local branches, here and in each member. JSON Lines when stdout is not a terminal.                                                                                                                                                                                                                                                     |
| `git:land:open <name> --into <branch>`                                            | Open a change for a core branch: a locked worktree on a new local branch from the tip of `<branch>`. One JSON object.                                                                                                                                                                                                                                                    |
| `git:land:close <name> --into <branch> --message <text>`                          | Commit the change, rebase it on the tip, and land it with `git:merge:<branch>`. One JSON object.                                                                                                                                                                                                                                                                         |
| `git:land:abandon <name>`                                                         | Remove a change that does not land. One JSON object.                                                                                                                                                                                                                                                                                                                     |
| `git:land:finish <name> --into <branch>`                                          | Remove the branch of a change after its request merged. One JSON object.                                                                                                                                                                                                                                                                                                 |

The rules of each task are in `docs/sync/tools/git.md` of the clone.

In this file, "the clone" is that temporary directory. Each path in
`docs/sync/` and `repo/` is a path in the clone. The CLI `bootstrap` uses its
own clone in `~/.cache/bootstrap/`.

## The git workflow

bootstrap owns the git workflow of an agent. The `git` tool of the Mac side
ships the user-level skill `git-workflow`, at
`~/.claude/skills/git-workflow/SKILL.md`, when the `claude` tool of the Mac has
`skills = true`. A plugin calls the skill when it is present, and works without
it. The skill takes its decisions from `repo.toml`: `default_branch` (the base
of each new branch and the destination of each landing), `merge_from` and
`merge_never`, the `landing`, `[commits].scopes`, the members and the release
tables. It names no plugin.

A caller gives its preferences to the skill: isolate without a question, the
branch name, the start point of a new branch (the `--from` of
`git:worktree:create`, for example `origin/develop`), commit only, land and
clean without a question, land and keep the worktree, or the caller updates the
work branch itself (the skill then never runs `git:worktree:update`). With a
recorded consent of the caller, the skill asks nothing, because a question
stops an unattended run; a safety rule of the skill is the one exception. A
preference of the caller wins over the values of `repo.toml`, but never over
`merge_from`, `merge_never` or a safety rule.

Under the landing `pr` of the default branch, `git:worktree:create` pushes a
new branch to `origin` and sets its upstream (`--no-push` keeps it local), and
the skill pushes after each commit. Under `direct-merge` and `direct-commit`,
or without `origin`, a new branch stays local. A failed push keeps the worktree
with a warning and exit 0. No task uses a force push.

**The lock.** The git worktree lock is the only sign between a tool and the
cleanup. `git:land:open` locks its worktree with the reason
`git:land: <branch>`. A caller that must keep its own worktree locks it with
its own reason (`git worktree lock --reason <text> <path>`), and unlocks it
before the removal: `git:worktree:delete` and `git:worktree:clean` keep a
locked worktree, and `git:worktree:update` refuses only a `git:land: ` lock.

**The guards of `git:worktree:delete`.** Before the removal it refuses with
exit 1: a locked worktree, a submodule commit that no ref of `origin` has, a
submodule stash, and a copy of a `[worktree].files` file that differs from the
main checkout or that the main checkout does not have. It does no fetch.

### The JSON contract

The common rules of the output:

- stdout has only the JSON. All other text goes to stderr, also the output of
  each called task and of git.
- Exit 2 is a usage error, or a failure with no result in the list below:
  nothing on stdout. stderr has the reason, and names each item that stays.
- Each path is absolute, and each commit id is full. A key marked `?` is absent
  when it has no value. Only `url` can be `null`.
- Each task works with `mise run --cd <repo> <task>`, also when `<repo>` is a
  submodule. The shell can be in `<repo>`, in one of its worktrees or outside
  it, but not in a submodule of `<repo>`: that is exit 2.

`git:land:*` prints one JSON object, also on a terminal:

```text
git:land:open <name> --into <branch>
  0  {"worktree": str, "branch": str, "into": str, "base": str, "warning"?: str}
git:land:close <name> --into <branch> --message <text>
  0  {"landed": true, "commit": str, "warning"?: str}
  1  {"landed": false, "kind": "pr", "url": str|null, "branch": str, "warning"?: str}
  1  {"landed": false, "kind": "conflict", "files": [str], "reason": str, "warning"?: str}
  1  {"landed": false, "kind": "failed", "reason": str, "unpushed"?: true, "warning"?: str}
git:land:abandon <name>
  0  {"abandoned": true, "branch": str, "warning"?: str}
  1  {"abandoned": false, "branch": str, "reason": str}
git:land:finish <name> --into <branch>
  0  {"finished": true, "warning"?: str}
  1  {"finished": false, "reason": str, "command": str}
```

- `base` is the ref: `origin/<into>`, or `<into>` without a remote. The
  `warning` of `open` is a setup that failed: the worktree is usable. `open`
  makes a local branch with no upstream; a branch or an `origin/<name>` that
  exists is exit 2.
- A scratch branch has `branch.<name>.landBase` and the trailer
  `Git-Land: close` on its change commit. `close`, `abandon` and `finish`
  remove the `git:land: ` lock before they remove the worktree; another lock
  stops `close` with `failed` and `abandon` with `abandoned` false.
- After a landing or a request, `close` removes the worktree. A worktree that
  must stay, for example with a change inside a submodule, stays with a
  `warning`; `finish` then gives `finished` false with the `command`
  `mise run git:worktree:delete <name>`. After a conflict or a failure, the
  worktree, the branch and the lock stay. Under `pr`, a retry of `close` when
  `origin` has the branch does no rebase.
- `abandon` of a branch that is not a scratch branch runs `git:worktree:delete`:
  a kept branch gives `abandoned` true with a `warning`.
- `finish` needs the proof that a core branch on `origin` has each commit, or
  that a merged request into a core branch holds the tip (without `origin`,
  the local core branch counts). It keeps the branch
  on `origin`, with a `warning`, after a failed fetch or when `origin/<name>`
  has a commit that the local branch does not have.

`git:worktree:update [--no-setup]` prints one JSON object when stdout is not a
terminal, and text on a terminal:

```text
{"repositories": [{
  "path": str, "type": "root"|"submodule"|"sibling", "branch": str, "ref"?: str,
  "result": "moved"|"current"|"conflict"|"skipped"|"failed",
  "before": str, "after": str, "files"?: [str], "reason"?: str,
  "pushed": bool, "setup": "ran"|"failed"|"skipped", "warning"?: str}]}
```

- The order: each submodule with a work branch (a branch that is not a core
  branch of the submodule), the deepest first, then the worktree, then each
  sibling worktree with the same branch name. The merged ref is
  `origin/<default branch>`, else the local default branch without a remote.
- Each repository first has no uncommitted or untracked file, no merge in
  progress, no `git:land: ` lock, a fetch that passes, and no commit on its
  origin branch that the local branch lacks. If one check fails, no repository
  moves. A conflict aborts the merge of that repository, and the repositories
  that hold it do not move. The task commits no submodule pointer.
- `ref` is the merged ref, absent only when the values cannot be read.
  `before` and `after` are the ids of HEAD, equal unless the result is `moved`.
- `files` is present only for `conflict`. `reason` is present for `conflict`,
  `skipped` and `failed`.
- A submodule with no work branch is not listed.
- `pushed` is true only under the `pr` landing. A failed push gives `false` and
  a `warning`, and the result stays `moved`.
- Exit 0 when each result is `moved` or `current`, also with `setup` `failed`.
  Exit 1 for each `conflict`, `skipped` or `failed`.

`git:worktree:clean [--dry-run]` prints JSON Lines when stdout is not a
terminal, and text on a terminal:

```text
{"repository": str, "kind": "worktree"|"branch"|"folder"|"repository",
 "path"?: str, "branch"?: str,
 "result": "removed"|"would-remove"|"kept"|"reported"|"failed",
 "reason"?: str, "lock"?: str}
```

- A worktree is finished when a core branch on `origin` has each commit of its
  branch, or a merged request holds them (without `origin`, the local core
  branch counts); it has no uncommitted or untracked file; `origin` has each
  commit of each submodule, and no submodule has a stash; it has no lock; no
  process has its working folder in it; the quiet time of 24 hours is over;
  and each file of `[worktree].files` is the same as in the main checkout. A
  local branch with no worktree goes with the same proof and quiet time. The
  task never deletes a core branch, a branch with `landBase` or a branch on
  `origin`.
- `repository` is the path of the main checkout of the repository.
- `would-remove` comes only with `--dry-run`. `reported` is a folder that git
  does not list, or a worktree with no branch. The kind `repository` is only
  for a failed fetch, or for values that cannot be read.
- `lock` is the reason text of a locked worktree. `reason` is present for each
  result except `removed` and `would-remove`.
- A removed worktree and its branch give two lines.
- Exit 0 also when items stay. Exit 1 when a fetch or a removal failed, or when
  values cannot be read.

## Instructions

A repository that uses vwf selects the `virajp-plugins` tool
(`bootstrap add tool virajp-plugins`, or `[tools.virajp-plugins]` in an init
block). It adds the vwf lines to `.gitignore`, and the plugin
`vwf@virajp-plugins` to `[tools.claude.plugins.user]`, which `setup:ai`
installs. Only the root repository can select it. See
`docs/sync/tools/virajp-plugins.md` of the clone.

`bootstrap` registers the language servers in Claude Code: `setup:ai` of the
`claude` tool writes the plugin `bootstrap-lsp@skills-dir` at
`.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json`. A plugin writes no
LSP entry, because Claude Code uses only the first plugin that claims a file
extension. A plugin reads the servers with `bootstrap lsp --json` and tests them
with `mise run code:lsp:check`, never from `plugin.json`. The user commits a
changed `plugin.json` after `setup:ai`. See `docs/sync/tools/claude-tool.md` of
the clone.

An instruction adopts `bootstrap` in a product (`init`), adds tools (`add`)
or removes tools (`remove`), or adds or removes Claude Code plugins. In a
tools instruction, a name in the list is a tool folder of `repo/tools/`, a pack
of `repo/packs.toml`, or in `add` an own pack of the repository. It has this
format:

```text
bootstrap: add [<tool>, …]
reason: <why>
```

```text
bootstrap: remove [<tool>, …]
reason: <why>
```

One message can hold several instructions. Each instruction has its own
`reason:` line, directly after it. For example:

```text
bootstrap: add [flutter]
reason: the repository has a new Flutter app
```

A tools instruction that adds a pack also has a `project:` line, directly after
its `reason:` line. Each pack of the instruction goes on each named project. An
instruction with a tool and no pack has no such line:

```text
bootstrap: add [<pack>, …]
reason: <why>
project: <name>[, <name>]
```

For example:

```text
bootstrap: add [flutter-mobile]
reason: the project app is a Flutter app
project: app
```

The project is always from the caller: do not guess one. A pack of the whole
repository names the project of the root, the `[projects.<name>]` table with
`folder = "."`. The caller commits the result of a tools instruction, so one
message can cause only one `add pack` command. An instruction with a pack is
thus alone in its message, or only with other instructions that add only packs
and that have the same projects.

`bootstrap add pack --project` needs `bootstrap` 8.0.0 or newer
(`bootstrap --version`). With an older one, stop, and tell the user to update
it.

A plugins instruction names the scope, `user` or `project`. In `add`, each
item is `<name>@<marketplace>=<source>`, where `<source>` is the source of the
marketplace for `claude plugin marketplace add`. In `remove`, each item is
`<name>@<marketplace>`:

```text
bootstrap: add user plugins [<name>@<marketplace>=<source>, …]
reason: <why>
```

```text
bootstrap: remove project plugins [<name>@<marketplace>, …]
reason: <why>
```

For example:

```text
bootstrap: add user plugins [taste-skill@taste-skill=Leonxlnx/taste-skill]
reason: the user asked for the taste-skill plugin
```

An init instruction has one values block for each repository of the
product. A `repository:` line before the block gives the path of the
repository from the root of the base repository: `.` for the base, the path
of a git submodule, or the path of a sibling, for example `../acme-api`. The
block is the draft of the values of that repository in one TOML document: the
keys of `repo.toml` at the top level and in their tables (`[branches.*]`,
`[commits]`, `[members.*]`), and the tools and the plugins as `[tools.*]` and
`[tools.claude.plugins.*]` tables, in the format of `repo.toml` and
`tools.toml` of `repo/examples/` of the clone. The packs of a project are the
list `packs` of its `[projects.<name>]` table, the form of `repo.toml`: the
agent
adds them with `bootstrap add pack <pack…> --project <name>`. A block has no
`[packs.*]` table. It has no `format` and
no `bootstrap_commit`: `bootstrap` writes them:

````text
bootstrap: init
reason: <why>
repository: <path>
```toml
<the draft values file of that repository>
```
````

For example, for a base repository with one sibling:

````text
bootstrap: init
reason: /vwf:init survey of acme
repository: .
```toml
environments = [ "dev" ]
product_name = "acme"
repo_name = "acme-product"
repo_url = "https://github.com/example/acme-product"

[branches.main]
landing = "pr"

[members.acme-api]
folder = "../acme-api"
type = "sibling"
url = "https://github.com/example/acme-api"

[tools.claude]

[tools.virajp-plugins]
```
repository: ../acme-api
```toml
environments = [ "dev", "ci" ]
product_name = "acme"
repo_name = "acme-api"
repo_url = "https://github.com/example/acme-api"

[projects.acme-api]
folder = "."
packs = [ "ci-github-actions" ]

[projects.cli]
folder = "tools/cli"
packs = [ "python-cli" ]

[tools.python]

[tools.claude.plugins.user]
"taste-skill@taste-skill" = "Leonxlnx/taste-skill"
```
````

A `[branches.main]` or `[branches.develop]` table of a block can also have
`landing = "direct-commit"`, to allow a direct commit to that branch. See
"Step 2: Select the branch model" of `index.md`.

The instruction is the consent. The plugin asked the user before it sent the
instruction. Do not ask the user again to apply it. An init instruction is
the consent to start the adoption: `index.md` still asks each of its
questions, and the values of the blocks are the defaults.

## Before each instruction

Do these checks for all the instructions of the message before you change a
file. If a check stops, change nothing, and give its message to the caller.

| Condition                                                                                                                                                              | Message                                                                                                                                                           |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A tools or a plugins instruction, and the repository has no `.config/bootstrap/`.                                                                                      | The repository did not adopt `bootstrap`. Send `bootstrap: init` first.                                                                                           |
| A name is not a folder in `repo/tools/` of the clone, not a pack of `repo/packs.toml`, and not an own pack of the repository (`packs` of `bootstrap describe --json`). | `<name>` is not a tool or a pack of `bootstrap`.                                                                                                                  |
| A name of `add` is `base`, or a required tool of the `base` pack.                                                                                                      | `<tool>` is in the `base` pack. The sync always adds it.                                                                                                          |
| A tools instruction has a pack and no `project:` line.                                                                                                                 | `<pack>` needs a project. Add the line `project: <name>` after the `reason:` line. A pack of the whole repository names the project of the root (`folder = "."`). |
| A name of a `project:` line has no `[projects.<name>]` table in `repo.toml` of the repository.                                                                         | `<name>` is not a project of the repository. Add it with `bootstrap config set repo.projects.<name>.folder <folder>`, commit it, and send the instruction again.  |
| An instruction has a `project:` line and no pack.                                                                                                                      | Only an instruction that adds a pack has a `project:` line. Remove the line.                                                                                      |
| A message has a tools instruction with a pack, and also a tool to add, a tool to remove, a plugins instruction, or a pack with another `project:` line.                | One message can cause only one `add pack` command. Send the instructions one at a time, and commit between them.                                                  |
| A name of `remove` is a pack.                                                                                                                                          | `<name>` is a pack. `bootstrap` has no remove pack: name its tools.                                                                                               |

`bootstrap add tool <tool…>`, `bootstrap add pack <pack…> --project <name>` and
`bootstrap remove tool <tool…>` do the other checks. For example,
`bootstrap remove tool <tool…>` refuses a tool that another selected tool needs,
and names that tool. Give each message of a command that stops to the caller.

An init instruction has these checks too:

| Condition                                                                                                                                           | Message                                                                                                                   |
| --------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| The base repository is not a git work tree.                                                                                                         | `bootstrap` needs a git repository. Run `git init` first.                                                                 |
| The instruction has no `repository:` line, or a block has no `repository:` line before it.                                                          | Each values block needs a `repository: <path>` line before it.                                                            |
| Two blocks have the same path.                                                                                                                      | `<path>` has more than one values block. Keep one.                                                                        |
| A path exists, but it is not the root of a git work tree.                                                                                           | `<path>` is not the root of a git repository.                                                                             |
| A block is not valid TOML.                                                                                                                          | The values block of `<path>` is not valid TOML: `<error>`.                                                                |
| A block has a `[packs.*]` table.                                                                                                                    | The block of `<path>` has a `[packs.*]` table. Give each pack in `packs` of the `[projects.<name>]` table of its project. |
| A `[tools.*]` name of a block is not a tool of the clone, or a name in a `packs` list is not a pack of the clone or an own pack of that repository. | `<name>` in the block of `<path>` is not a tool or a pack of `bootstrap`.                                                 |

A plugins instruction has one more check:

| Condition                                                    | Message                                                                  |
| ------------------------------------------------------------ | ------------------------------------------------------------------------ |
| An item of `add` has no `=<source>`, or a plugin has no `@`. | `<item>` is not `<name>@<marketplace>=<source>`.                         |
| The scope is not `user` or `project`.                        | `<scope>` is not a plugin scope of `bootstrap`. Use `user` or `project`. |

These cases are not a stop:

- `init` for a repository that already has `.config/bootstrap/`, or the old
  `.config/bootstrap.toml`. The agent finds whether that repository is up to
  date, and does only the steps that are not.
- `init` with a path that does not exist. The agent asks whether to clone or
  to initialize that repository, or to skip it.
- `add` of a tool that is already selected changes nothing for that name.
  `bootstrap add tool <tool…>` tells so.
- `add` of a plugin that the table of that scope already has replaces its
  source.

## Before a command that writes

`bootstrap` writes no target that has changes that are not committed. It
stops with code 2, names each file, and writes nothing. Give that message to
the caller. Do not commit or discard the changes yourself.

A value that `bootstrap config set` or `bootstrap config unset` wrote is also
such a change. Thus each values file that the next command writes must be
committed before that command: `tools.toml`, and `repo.toml` when the command
writes a record of a pack or a project. `bootstrap replace` needs a clean work
tree. For a tools or
a
plugins instruction, the caller commits. For an init instruction, do as item 7
of step 5 of `index.md` tells you.

Each command that writes needs `--yes`, because the agent has no terminal.
The instruction is the consent, so give `--yes` after the dry run.

A sync, its dry run and `bootstrap check` stop with code 2 and write nothing
when the values file has an older format or a tool step did not run. The hint
is `run bootstrap migrate, then bootstrap sync`: run `bootstrap migrate`. When
`bootstrap migrate` exits 6, a migration step needs a decision. Ask the user
each item of `data.items`, write each answer with `bootstrap toml`, do each
instruction, as `data.prompt` says, then run `bootstrap migrate` again. See
"A repository that already has its values" of `index.md`. When
`bootstrap remove tool` or `bootstrap replace tool` exits 6, a removal script
needs a decision: do the same, then run that command again.

A command that writes can bring a shipped task with the name of an own task of
the repository, for example `code:check`. Before an `init` or an `add`, do the
steps of ["Own tasks with the name of a shipped
task"](index.md#own-tasks-with-the-name-of-a-shipped-task) of `index.md`. Ask
the user when the choice is not clear. The changes of these steps must be
committed before the command, so tell the caller when they are not.

## Init

1. Read `docs/sync/index.md` in the clone, and do its steps in each
   repository of the instruction. Use the clone of this file as the clone of
   its step 1.
2. Use the order of "A product with more than one repository" of `index.md`:
   the deepest submodules first, the siblings, then the base repository.
3. For each repository, use its values block as the defaults: of the tools
   in step 1, of the branch model in step 2, and of the values in step 6. Ask
   each question of `index.md`, also when the block has the
   answer. Only the user can skip a question.
4. In step 5 of `index.md`, give the `[tools.*]` names of the block that are
   not in the `base` pack to `bootstrap add tool <tool…>`. Then write the
   `folder` of each `[projects.<name>]` table of the block, commit it with the
   result of `add tool`, and run
   `bootstrap add pack <pack…> --project <name>` for the `packs` of the
   projects, as item 8 of that step tells you. Packs with the same projects go
   in one command, and the result of each command is committed before the next
   one. `add pack` writes the lists `packs`: do not write them yourself. Write
   the other values
   of the block in its step 6. Do not write a `[packs.*]` table: it is an old
   form. Write each value with `bootstrap config set`: a top-level key or a
   table of `repo.toml` as `repo.<key>`, a tool value as `tools.<tool>.<key>`.
5. For a repository that already has its values, start with "A repository
   that already has its values" of `index.md`.
6. A repository without a block gets no defaults. Ask the user whether to
   include it.

## Add

Put the tools of all the `add` instructions of one message in one
`bootstrap add tool` command, and the packs of all of them in one
`bootstrap add pack` command. A second command stops, because the result of the
first one is not committed.

1. For each tool of these instructions, read `docs/sync/tools/<tool>.md` in the
   clone. Do the items of its "Adapt to the repository" and "Migration"
   sections.
2. Get the questions of the tools, and find each answer as step 3 of
   `index.md` tells you:

   ```text
   bootstrap questions <tool…> --json
   ```

3. Run `bootstrap add tool <tool…> --answer <tool>.<key>=<value> --dry-run`.
   `bootstrap add tool <tool…>` writes a table for each named tool. The sync
   adds each tool of its `depends` with no table. The command asks the
   questions of the new tools, and syncs. Examine the change list.
4. Run the same command with `--yes` in place of `--dry-run`.

For a stack pack, read `docs/sync/packs/stack-packs.md`, and do its items. Then
do steps
3 and 4 with
`bootstrap add pack <pack…> --project <name> --answer <tool>.<key>=<value>`,
with
one `--project` for each name of the `project:` line, which is the same in each
of these instructions. For example, the
instruction for `flutter-mobile` above gives:

```bash
bootstrap add pack flutter-mobile --project app --dry-run
```

The command writes a `[tools.<name>]` table for each member of the pack that is
not selected, or that is selected only as a dependency. A new dependency gets no
table. The command also writes the values that the pack
gives, also for a member that is already selected: `data.plan.values` lists
them. It records each named pack at the end of `packs` of each named project,
in `repo.toml`: `data.plan.changes` has that change, with a note. A repository
that has the tools and the values of a pack already gets only the record, with
the same command.
Each new member gets its `default_envs`, and a new dependency gets the
environments of the tools that need it. An own pack of the repository has no
file in `docs/sync/packs/`.

## Remove

1. Run `bootstrap remove tool <tool…> --dry-run`. Examine the change list.
2. Run the same command with `--yes` in place of `--dry-run`.

`bootstrap remove tool <tool…>` removes the `[tools.<tool>]` table of each named
tool, and each dependency with no table that no other selected tool needs. It
keeps the table of each other tool. For a tool that stays and that no tool needs
any more, it gives the warning `<tool> stays: no other tool needs it - run
bootstrap remove tool <tool> to remove it`. Give that line to the caller. The
sync then removes the
files of these tools that the manifest `.config/bootstrap/repo-generated.tsv`
lists, and their items in
the shared files. A seed of a removed tool stays:
`bootstrap remove tool <tool…>` lists it. Ask the user whether to delete it.

The removal script of a tool runs before the sync. The script of `claude`
deletes the LSP plugin,
`.claude/skills/bootstrap-lsp/.claude-plugin/plugin.json`,
which the manifest does not list. For a `plugin.json` that the user wrote, the
command exits 6 with the item `claude-lsp-plugin`: see "Before a command that
writes".

`bootstrap remove tool <tool…>` refuses a `required` tool and a tool that
another selected tool needs. Give its message to the caller. To remove a tool
that another tool needs, put both tools in one instruction.

`bootstrap` has no remove pack. Remove the tools of the pack with
`bootstrap remove tool <tool…>`. It changes no `packs` list. Remove the
pack from the list of the project with
`bootstrap config set repo.projects.<name>.packs '<JSON list>'` and the shorter
list, or with `bootstrap config unset repo.projects.<name>.packs`.

## Add plugins

1. If the `claude` tool is not selected, do "Add" for `claude` first.
2. Add each plugin to the table of the scope with `bootstrap config set`:
   `bootstrap config set 'tools.claude.plugins.<scope>."<name>@<marketplace>"'
   <source>`.
   The key segment of a plugin has a dot or an `@`, so quote it.
3. Run `mise run setup:ai`, or `mise run setup`, which runs it. It installs
   each missing plugin. It updates the plugins only with
   `mise run setup:ai --upgrade`, which `setup --upgrade` runs.

## Remove plugins

1. Remove each plugin from the table of the scope:
   `bootstrap config unset
   'tools.claude.plugins.<scope>."<name>@<marketplace>"'`.
   Keep the table, also when it is empty.
2. Run `mise run setup:ai`. It uninstalls each project plugin that it
   installed, from its record `tools.claude.plugins.installed`, and that left
   `[tools.claude.plugins.project]`.
3. `setup:ai` never uninstalls a plugin at user scope, or a project plugin
   that is not in its record. Uninstall such a plugin by hand:
   `claude plugin uninstall --scope <scope> <name>@<marketplace>`.

A plugin that another tool contributes, for example `vwf@virajp-plugins` of
`virajp-plugins`, is not in the values file. Remove that tool instead.

## The stack of a project

vwf reads the stack of a project directly from `bootstrap`. No payload file
and no template file is between them. A stack is a pack: a pack of
`repo/packs.toml` of the clone, or an own pack of the repository. vwf keeps no
stack pin in its own config. The stack of a project is only in the config of
`bootstrap`: the packs of the project, the selected tools, their values (for
example `skills`,
`services` and `projects`) and the own packs. vwf reads it with
`bootstrap describe --json` and `bootstrap config get`. The list `packs` of
`repo.projects.<project>` names the packs of the project, and
`bootstrap add pack --project` writes it. vwf finds the labels of each name
(`platforms`, `axis`, `kind`, `artifact` and `os`) in `data.packs.labels` of
`bootstrap catalog --json`, and those of an own pack in `data.packs.labels` of
`bootstrap describe --json`. The packs of the whole repository are on the
project of the root (`folder = "."`).

| Job                         | Command                                                                                                                                                                                                                                                                           |
| --------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Read the menu               | `bootstrap catalog --json`: each pack with `labels` is a stack of the menu. `packs` of `bootstrap describe --json` gives the own packs of the repository.                                                                                                                         |
| Compose a stack             | `bootstrap config set packs.<name> '<JSON>' --json` writes an own pack of the repository (example below).                                                                                                                                                                         |
| Land a stack                | `bootstrap add pack <name> --project <project>`: do "Add" for a stack pack.                                                                                                                                                                                                       |
| Read the packs of a project | `bootstrap config get repo.projects.<project>.packs --json`: the list is `data.value`, or `null` with no recorded pack. For the labels, `bootstrap catalog --json` and `bootstrap describe --json`.                                                                               |
| Read the conventions        | `.claude/skills/<skill>/SKILL.md` of each skill that the pack gives. For `cloudflare`, `gcloud` and `firebase`, also `references/<service>.md` for each service of the pack that has the file. A service without the file has only its pointer in `SKILL.md`, and that is enough. |
| Update the stack            | `mise run setup:configs`.                                                                                                                                                                                                                                                         |
| Remove a part of a stack    | `bootstrap remove tool <tool…>` for a tool. For a skill or a service, `bootstrap config set tools.<tool>.<key> '<JSON list>'` with the shorter list.                                                                                                                              |
| Remove a pack of a project  | `bootstrap config set repo.projects.<project>.packs '<JSON list>'` with the shorter list, or `bootstrap config unset repo.projects.<project>.packs`. It removes the record, and no tool.                                                                                          |
| Give a project its tasks    | `bootstrap config set tools.cloudflare.deploy '<JSON list>'` for `p:<project>:deploy`, and `bootstrap config set tools.node.icons '<JSON list>'` for `p:<project>:icons`. Each item is a name of `repo.projects`.                                                                 |
| Add a product with no skill | `bootstrap` does not know the product: the generator of vwf writes its skill, and the repository owns that skill. `bootstrap` does not write it and does not remove it.                                                                                                           |

A pack gives the skill of each member tool, and one skill for each item of the
value `skills` of a member. `docs/sync/tools/<tool>.md` of the clone names the
skills of each tool. A skill has no copy in vwf: vwf reads the file that the
sync wrote.

An own pack has the form of a pack of `repo/packs.toml`: each member is a key
with its values, and `"pack:<name>"` names a pack in the pack. For example:

```bash
bootstrap config set packs.edge-api '{"description": "An HTTP service on Cloudflare Workers with Effect and D1.", "labels": {"title": "TypeScript · Effect · Workers", "axis": "project", "kind": "language-bundle", "platforms": ["service"]}, "pack:typescript-service-effect": {}, "cloudflare": {"services": ["workers-ssr", "d1"]}}' --json
```

The packs replace the stackgen bundles of `stackgen-v9.0.0`. An old vwf
config can still hold a stack pin with the name of a bundle. The bundle has the
pack that the table of the bundles in `docs/sync/stackgen.md` of the clone
gives:
many packs have a new name.
`docs/sync/stackgen.md` of the clone moves a repository
that stackgen shaped to the packs, and removes the old stack pins from the vwf
config.

## Gradle builds in the Groovy DSL

`bootstrap` uses the Kotlin DSL for Gradle. [`kotlin-dsl.md`](kotlin-dsl.md)
in the clone is a static prompt that migrates a Gradle build from the Groovy
DSL (`*.gradle`) to the Kotlin DSL (`*.gradle.kts`).

After an `init` or an `add` instruction, examine each repository that
changed. Its first section, "When the migration applies", gives the condition:
an executable `gradlew` at the root or in `android/`, and a `*.gradle` file
that git tracks in that folder. If the condition is true, tell the caller, and
do the steps of `kotlin-dsl.md` only when the user agrees. The instruction is
not the consent for this migration.

## After the change

If a command of `bootstrap` or `mise run setup:configs` fails, read its exit
code in "The exit codes" of `docs/sync/index.md`.

1. Show the changed files to the caller, with `git status --short`, in each
   repository that changed.
2. Show the `reason:` of each instruction to the caller.
3. For a tools or a plugins instruction, do not commit. The caller commits.
   For an init instruction, commit only if the user chose it in step 5 of
   `index.md`.
