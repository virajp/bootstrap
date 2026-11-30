# U1 — Parse and check env_names, main_env and [runner]

- **Read first:** `cli/internal/source/manifest.go`,
  `cli/internal/source/check.go`, `cli/internal/source/source.go`, top to
  bottom, before editing.
- **Lazy-load:** `cli/internal/source/inventory.go`,
  `cli/internal/source/miseenv_test.go`, `cli/internal/source/notools_test.go`,
  `docs/design/tools.md` (:46-90), `cli/internal/selection/form_test.go`,
  `e2e/mac/mac_test.go`.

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

> D6: Repo side: env_names, main_env, and [runner] with exec, tasks and
> own_folder. Mac side: [runner] with exec, path, install_hint, bootstrap and
> own_folder. The Mac side refuses env_names and main_env with the message of
> a repo-only key (source/check.go macosRules, 'is for repo tools only'); each
> side refuses a [runner] key of the other side, and an unknown [runner] key,
> with an error that names the key and the tool. Only one tool of a side
> declares env_names, main_env and each [runner] key; a second owner is an
> error that names both tools. env_names: a non-empty list of distinct names,
> each [a-z][a-z0-9-]*. main_env: a name of env_names; env_names and main_env
> come together, one without the other is an error. exec, tasks and bootstrap:
> a non-empty list of non-empty strings. path: a string that starts with '~/'
> and has more than that. install_hint: a non-empty string. own_folder: one
> path segment [a-z0-9][a-z0-9-]*. The Mac message for an unknown top-level
> key (cli/internal/source/check.go, the list of Mac keys) gains [runner]; U1
> changes the tests that pin it (cli/internal/selection/form_test.go,
> e2e/mac/mac_test.go). The same tool declares env_names and main_env; when
> two tools declare them, the catalog has the error 'env_names and main_env
> must be in the same tool: <tool a> declares env_names, <tool b> declares
> main_env'. The Mac mise check matches path as today: the real path of the
> mise on PATH must end with the part of path after '~' (/.local/bin/mise for
> ~~/.local/bin/mise); it does not expand '~~/' to HOME, so the e2e shim at
> <tmp>/shim/.local/bin/mise still passes. (Round 1; user, 2026-11-29: 'A for
> both'.) path and install_hint come together; one without the other is an
> error of the catalog that names the tool and the missing key. (Round 4;
> user, 2026-11-30: 'accept all six'.)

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

> D10: As plan 1 (D8 of 2026-11-28-task-keys-engine): two folders, with a
> release by hand between them. The engine folder 2026-11-29-mise-keys-engine
> accepts and reads each new key and keeps the value of today when no tool
> declares it. The user cuts a release. The catalog folder
> 2026-11-29-mise-keys-catalog declares the keys and drops the fallbacks.
> User, 2026-11-29: approved at the shape gate.

## Edits

1. **`cli/internal/source/manifest.go`** — add to `Manifest` the fields
   `EnvNames []string`, `MainEnv string` and a `Runner` value with `Exec`,
   `Tasks`, `Bootstrap []string`, `Path`, `InstallHint`, `OwnFolder string`
   (and a record of which keys are present). Read them in
   `LoadManifest`/`repoLines` and the Mac path with the D6 checks, as the
   other top-level keys emit their errors.
2. **`cli/internal/source/check.go`** — add to `Index` the declared
   `env_names`, `main_env` and each `[runner]` key of the side, each with its
   owner tool; a second owner is an error that names both tools (the pattern
   of `MiseOwner` and of `tasks_root` of plan 1). In `macosRules`, refuse
   `env_names` and `main_env` with "is for repo tools only"; on each side
   refuse a `[runner]` key of the other side and an unknown `[runner]` key
   (D6). The list of Mac keys in the unknown-key message gains `[runner]`.
   `path` and `install_hint` come together: one without the other is an
   error that names the tool and the missing key (D6).
3. **`cli/internal/source/check.go`** — the `default_envs` check (:96-106)
   uses the main env of the index (D2), with `dev` when no tool declares it
   (D7); its message keeps its text with the declared names (D8 of the
   folder: `has no <main_env>`, the example quotes `env_names`). The sort
   checks of `zz-repo` (:71-72) and `zz-macos` (:228-229) use `own_folder`
   of the side, with `zz-repo` and `zz-macos` when no tool declares it (D4,
   D7). `own_folder` is known only after the manifests are read: run the
   sort check right after the load loop, before each rule error (D7).
   U2 owns the late-folder goldens of `cli/internal/selection/testdata/`.
4. **`cli/internal/source/source.go`** — keep `EnvNames` as the fallback of
   this folder (D7). Add accessors that U2 reads: the env names and the main
   env of the side, and each `[runner]` value, each with a flag that says
   whether a tool declared it. They hold no fallback literal: the readers
   apply the fallback in the file that holds it today (D7). Name them as you see
   fit and report the
   names in `DECIDED:` lines.
5. **Tests** in `cli/internal/source/` — a case for each new key: a valid
   value; each D6 refusal (an empty or repeated `env_names`, a bad name,
   `main_env` not in `env_names`, one key without the other, an empty
   `exec`, a `path` without `~/`, a bad `own_folder`); a second owner of
   each key; each Mac refusal and each side refusal of `[runner]`; an
   unknown `[runner]` key; each accessor with and without a declared key;
   `default_envs`
   and the sort checks with a declared `main_env` and `own_folder` other
   than today's. Put fixtures in the existing fixture form of the package.
   `TestEngineNamesNoTool` stays green.
6. **`cli/internal/selection/form_test.go`** and **`e2e/mac/mac_test.go`** —
   change the pinned list of Mac keys: it gains `[runner]` (D6).

## Verification

- `mise x -- go test ./internal/source/...` in `cli/` is green, without
  `UPDATE_GOLDEN`. If only `testdata/toml-yq.golden` differs because of a new
  fixture, say so in a `DECIDED:` line: U5 regenerates it.
- `mise x -- go vet ./...` in `cli/` is green.
- `git diff --stat` touches only `cli/internal/source/`,
  `cli/internal/selection/form_test.go` and `e2e/mac/mac_test.go`.

## Guardrails

- Touch nothing outside the owned paths. U2 owns every reader.
- Do not regenerate the golden file: U5 owns it.
- Keep every fallback: with no declared key, each value equals today's.
- No string literal names a tool (`TestEngineNamesNoTool`).
- Delete with `rm`, never `git rm`.

## Commit

`feat: tools.toml declares the mise env names, the main env and the runner`
