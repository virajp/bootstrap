# U1 — Declare the keys in the two mise tools

- **Read first:** `repo/tools/mise/tools.toml` and
  `macos/tools/mise/tools.toml`, top to bottom.
- **Lazy-load:** `docs/design/tools.md` (the top-level keys).

## Ruling

> D2: Two top-level keys of the repo mise tool: env_names = ["dev", "ci"], the
> allowed env names in the order of the files, and main_env = "dev". main_env
> has five roles: it must be in environments; it is the default of
> environments; it is the default envs of a mise tool with no envs; it is the
> one env that gets the $devonly sections; it is the env of the LSP servers of
> bootstrap lsp. Only one tool of the side declares each key (as tasks_root,
> plan 1 D5); a second one is an error of the catalog. The Mac side refuses
> both keys, because it has no envs. User, 2026-11-29: 'yes' (to option A).

> D3: A [runner] table on the mise tool of each side; each command is a list
> of arguments. Both sides: exec = ["mise", "x", "--"], the prefix of each
> tool call of the engine (the formatter which and bash -c, the scripts env -0
> and bash, the command of each bootstrap lsp server). Repo: tasks = ["mise",
> "tasks", "ls", "--json", "--no-global", "--hidden"], the task list of
> describe. Mac: path = "~/.local/bin/mise" and install_hint = "curl
> https://mise.run | sh", the mise check of the Mac sync, and bootstrap =
> ["mise", "bootstrap", "--yes"], the step after a Mac sync. --no-bootstrap
> stays a flag of the engine. User, 2026-11-29: 'yes' (to option A).

> D4: own_folder in [runner] of the mise tool of each side: "zz-repo" on the
> repo side, "zz-macos" on the Mac side. The engine checks that no tool folder
> sorts after it or has its name (source/check.go today), and on the Mac side
> writes the own file conf.d/<own_folder>/mise.toml from the [mise.*] tables
> of macos.toml. The conf.d path and the file names mise.<env>.toml stay in
> misegen: they are the mise format (D1). User, 2026-11-29: 'yes' (to option
> A).

> D10: As plan 1 (D8 of 2026-11-28-task-keys-engine): two folders, with a
> release by hand between them. The engine folder 2026-11-29-mise-keys-engine
> accepts and reads each new key and keeps the value of today when no tool
> declares it. The user cuts a release. The catalog folder
> 2026-11-29-mise-keys-catalog declares the keys and drops the fallbacks.
> User, 2026-11-29: approved at the shape gate.

> D13: repo/tools/mise/tools.toml: env_names = ["dev", "ci"], main_env =
> "dev", and [runner] with exec = ["mise", "x", "--"], tasks = ["mise",
> "tasks", "ls", "--json", "--no-global", "--hidden"] and own_folder =
> "zz-repo". macos/tools/mise/tools.toml: [runner] with exec = ["mise", "x",
> "--"], path = "~/.local/bin/mise", install_hint = "curl https://mise.run |
> sh", bootstrap = ["mise", "bootstrap", "--yes"] and own_folder = "zz-macos".
> Each new top-level key goes after the existing top-level keys of the file
> and before its first table; [runner] goes before [files], in the dprint
> format of the file.

## Edits

1. **`repo/tools/mise/tools.toml`** — add `env_names`, `main_env` and
   `[runner]` with `exec`, `tasks` and `own_folder`, the values of D13.
2. **`macos/tools/mise/tools.toml`** — add `[runner]` with `exec`, `path`,
   `install_hint`, `bootstrap` and `own_folder`, the values of D13.

## Verification

- `mise x -- dprint check repo/tools/mise/tools.toml
  macos/tools/mise/tools.toml` is green.
- With the installed engine (the release of the engine half) and
  `BOOTSTRAP_CLONE` at this worktree, `mise x -- bootstrap check 2>&1 | grep
  'tools/mise/tools.toml'` in this worktree finds no line: the engine reads
  the repo `mise` tool with no error. The plan gate (`e2e/macostools`) reads
  the Mac `mise` tool.

## Guardrails

- Touch only the two files. Change no other key.

## Commit

`feat: the mise tools declare the env names, the main env and the runner`
