# U2 — Read the keys in the env rules, misegen, the defaults, lsp, the runner calls and the Mac sync

- **Read first:** the accessors that U1 added to `cli/internal/source/`
  (the `DECIDED:` lines of U1), then `cli/internal/repo/rules.go`
  (:156-250), `cli/internal/misegen/misegen.go`,
  `cli/internal/misegen/templates.go`, `cli/internal/macos/sys.go`.
- **Lazy-load:** `cli/internal/repo/repo.go`, `cli/internal/repo/file.go`,
  `cli/internal/scripts/scripts.go`, `cli/internal/cli/lsp.go`,
  `cli/internal/core/tasks.go`, `cli/internal/cli/catalog.go`,
  `cli/internal/schema/schema.go`, `cli/internal/core/plan.go`,
  `cli/internal/values/values.go`, `cli/internal/selection/repo.go`,
  `cli/internal/macos/macos.go`, `cli/internal/misegen/generate.go`.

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

> D5: MISE_PROJECT_ROOT stays: the engine reads it to find the repository, the
> values folder and through them the clone, before any catalog can open
> (cli/internal/core/core.go, cli/internal/cli/values.go). The hints 'mise is
> not available - install it from https://mise.run' of
> cli/internal/core/core.go and cli/internal/repo/repo.go stay: they print
> before the catalog opens. 'mise ls --global --installed --json'
> (cli/internal/core/packages.go) stays for plan 7 (T7, the Mac packages). The
> oldform package stays for plan 8. The catalog scripts that set or test
> MISE_ENV=dev (repo/tools/docker/tasks/setup-external-*.py,
> repo/tools/mise/tasks/code-lsp-check.py) are catalog data, not engine code:
> no change.

> D7: Engine folder: a missing key gives the value of today (env_names dev,
> ci; main_env dev; exec mise x --; tasks mise tasks ls --json --no-global
> --hidden; path ~/.local/bin/mise; install_hint curl https://mise.run | sh;
> bootstrap mise bootstrap --yes; own_folder zz-repo and zz-macos), so no
> consumer sees a change. Catalog folder: no env_names and main_env means the
> repo side has no envs, as the Mac side today: the sync writes no
> mise.<env>.toml, and a values file with a name in environments or env stops
> with the message that the name is not one of the (empty) list; no exec means
> that the engine runs each tool directly (the formatter command found with
> exec.LookPath, the scripts with bash and the environment of the engine, an
> LSP server with its own command); no tasks means that describe lists no task
> and no port is present; no path means no mise check; no bootstrap means no
> bootstrap step (as --no-bootstrap); no own_folder means no sort check on the
> repo side, and on the Mac side no own file, where own [mise.*] tables in
> macos.toml stop the sync with an error that names [runner] own_folder. User,
> 2026-11-29: approved at the shape gate. The sort check of own_folder moves
> from before the load loop of the manifests (today) to right after it, before
> each rule error, because own_folder is known only after the manifests load;
> a load error of a tool now comes before the sort error. U2 regenerates a
> late-folder golden of cli/internal/selection/testdata/ that changes only by
> that order, and reports any other change as a QUESTION. Each fallback
> literal of D7 stays in the file that holds it today (for example the
> install_hint fallback in cli/internal/macos/sys.go), so the allow list of
> TestEngineNamesNoTool does not change: the accessors of cli/internal/source/
> give the declared value and whether a tool declared it, and the readers
> apply the fallback. (Round 2 and round 3, planner.)

> D8: The default of environments (cli/internal/schema/schema.go) and the line
> that init writes (cli/internal/core/plan.go, environments = ["dev"]) take
> [main_env] when the catalog index is open; without an index, the engine
> folder uses ["dev"] and the catalog folder gives no default (init writes no
> environments line). The messages keep their text of today with the declared
> names: 'is not one of dev, ci' joins env_names with ', '; 'must include
> dev', 'has no dev - each tool must be in dev', 'lists no environments -
> using dev only' name main_env; the examples env = ["dev", "ci"] and
> default_envs = ["dev", "ci"] quote env_names; the usage example env =
> ["dev"] of cli/internal/values/values.go names main_env. The gomplate
> templates of cli/internal/misegen/templates.go get env_names and main_env as
> data, in place of coll.Slice "dev" "ci" and eq $env "dev". The Mac messages
> of [runner]: the mise check prints 'mise must be installed with
> `<install_hint>` at <path>, not from a package manager (found: <real
> path>)', where 'mise' is the base name of path; the bootstrap step prints
> 'Running <bootstrap joined by spaces>', and '<words> failed with exit code
> <n>' and '<words> done', where <words> are the arguments before the first
> one that starts with '-'. With the declared values of today each text is the
> same as today. User, 2026-11-29: approved at the shape gate. When no mise is
> on PATH, the found part reads 'no <base name of path> on PATH' ('no mise on
> PATH' today). (Round 2, planner.)

> D9: Repo sync: it opens the index (s.src.Open() in
> cli/internal/repo/repo.go) before readEnvs, which runs before the open
> today. Repo check: it opens the index before its envs stage when
> BOOTSTRAP_CLONE is set, the same open that plan 1 (D10 of
> 2026-11-28-task-keys-engine) adds before old-forms, moved one stage earlier;
> when the index cannot open, the envs and env-rules stages use the fallback
> of the folder (engine folder: dev, ci and dev; catalog folder: they check
> only that environments is a list of strings and that each env names an env
> of environments, and run no name or main_env rule). Mac sync: checkMise runs
> after the Mac index opens (cli/internal/macos/macos.go, s.src.Open()), not
> before the clone check. Each other reader already has the index: the
> formatter calls and the scripts.Runner (built from the index of the side;
> Runner gains the exec prefix), describe (core.TaskNames gains the tasks
> command), bootstrap lsp (sel.Idx), the Mac bootstrap step, misegen (its
> caller passes the names). A reader that cannot reach the index returns a
> QUESTION.

> D10: As plan 1 (D8 of 2026-11-28-task-keys-engine): two folders, with a
> release by hand between them. The engine folder 2026-11-29-mise-keys-engine
> accepts and reads each new key and keeps the value of today when no tool
> declares it. The user cuts a release. The catalog folder
> 2026-11-29-mise-keys-catalog declares the keys and drops the fallbacks.
> User, 2026-11-29: approved at the shape gate.

## Edits

1. **The read order (D9).** `cli/internal/repo/repo.go`: the sync opens the
   index before `readEnvs`; the check opens the index before its `envs`
   stage when `BOOTSTRAP_CLONE` is set (reuse the open that plan 1 added
   before `old-forms`). `cli/internal/macos/macos.go`: `checkMise` runs after
   the Mac index opens.
2. **The env rules.** `cli/internal/repo/rules.go` (`readEnvs`,
   `envRules`), `cli/internal/selection/repo.go` (`default_envs`): the names
   and the main env come from the index (U1 accessors), with the fallback of
   D7; the messages follow D8.
3. **misegen.** `cli/internal/misegen/misegen.go` (`EnvNames`, `EnvName`,
   the default `envs` of a mise tool), `templates.go` (`coll.Slice "dev"
   "ci"`, `eq $env "dev"`) and `generate.go` (`zz-macos`): take the names,
   the main env and `own_folder` from the caller, as data of the templates.
   Keep `misegen.EnvNames` as the fallback of this folder.
4. **The defaults and the messages.** `cli/internal/schema/schema.go` (the
   default of `environments`), `cli/internal/core/plan.go` (the line that
   `init` writes), `cli/internal/values/values.go` (the usage examples):
   D8.
5. **bootstrap lsp.** `cli/internal/cli/lsp.go`: the env is the main env;
   the server `command` is the first word of `exec` and `args` the rest of
   `exec`, then the server command and its args (D3, D7).
6. **The runner calls.** `cli/internal/repo/repo.go` (formatter `which`),
   `cli/internal/repo/file.go` (formatter `bash -c`),
   `cli/internal/scripts/scripts.go` (`env -0`, `bash`; `Runner` gains the
   `exec` prefix, set where it is built in `cli/internal/repo/scripts.go`,
   `cli/internal/macos/scripts.go` and `cli/internal/core/state.go`),
   `cli/internal/core/tasks.go` (`TaskNames` takes the `tasks` command,
   from `cli/internal/cli/catalog.go`).
7. **The Mac sync.** `cli/internal/macos/sys.go` (`checkMise`, `bootstrap`)
   and `cli/internal/macos/macos.go` (`ownTool`): `path`, `install_hint`,
   `bootstrap` and `own_folder` of the index, the texts of D8.
8. **Tests** — keep each test of today green through the fallbacks, and add
   a case for each reader with declared values other than today's: other
   env names and main env (a file `mise.<name>.toml`, the `$devonly`
   sections in the main env only, the LSP env, the messages), an `exec`
   prefix other than `mise x --` (the formatter, the scripts, the LSP
   command), a `tasks` command, a Mac `path`, `install_hint`, `bootstrap`
   and `own_folder`, and the read order of D9 (the sync and the check of a
   repo with a catalog that declares `env_names`). Regenerate a late-folder
   golden of `cli/internal/selection/testdata/` that changes only because a
   load error now comes before the sort error (D7).

## Verification

- `mise x -- go test ./...` in `cli/` is green.
- `mise x -- go vet ./...` in `cli/` is green.
- Keeps K1 and K2 of `index.json` pass.

## Guardrails

- Touch nothing outside the owned paths. Do not edit `cli/internal/source/`:
  if an accessor is missing, return a QUESTION.
- Keep every fallback: with no declared key, each value and each text equals
  today's.
- Do not touch `cli/internal/oldform/`, `MISE_PROJECT_ROOT`, the early
  `mise.run` hints or `mise ls --global` (D5).
- No string literal names a tool (`TestEngineNamesNoTool`).

## Commit

`feat: the engine reads the mise env names, the main env and the runner`
