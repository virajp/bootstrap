# U2 — Drop the fallbacks and the fixed env lists of the engine

- **Read first:** the accessors of `cli/internal/source/` that the engine
  half added, and their readers (`grep -rn` for their names in
  `cli/internal/`).
- **Lazy-load:** `docs/plans/2026-11-29-mise-keys-engine/index.json` (D7, D8,
  D9), the tests that
  the facts section names.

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
> apply the fallback. (Round 2 and round 3, planner.) In the catalog folder,
> with no env_names and main_env, bootstrap lsp lists no server: no tool is in
> an env, so no mise.<env>.toml installs a server. (Round 3, planner.) Two
> sentences above apply to the engine folder only: 'U2 regenerates a
> late-folder golden' and 'Each fallback literal of D7 stays in the file that
> holds it today'. In this catalog folder, U2 regenerates no late-folder
> golden, and it removes the fallback literals (D14). The catalog folder keeps
> the rule of the engine folder that path and install_hint come together.
> (Round 4; user, 2026-11-30: 'accept all six'.)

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
> PATH' today). (Round 2, planner.) In the catalog folder, an open index with
> no declared main_env is the same as no index: the schema default of
> environments gives no value, and init writes no environments line. (Round 3,
> planner.) With no declared main_env, the usage text of
> cli/internal/values/values.go (:141, :159) gives no example line for env.
> (Round 4; user, 2026-11-30: 'accept all six'.)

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

> D14: source.EnvNames, misegen.EnvNames, misegen.EnvName's fixed list and
> each fallback value of D7 leave the engine; the readers use only the
> declared values. Each test fixture catalog of cli/ and e2e/ that needs an
> env or a [runner] value declares it (env_names and main_env on its mise
> tool, or the tool of the fixture that stands for it). macos/fixtures/ gains
> a [runner] where a case needs the check or the bootstrap step.
> TestEngineNamesNoTool stays green; a new string literal 'dev', 'ci',
> 'zz-repo', 'zz-macos', '~/.local/bin/mise' or 'mise.run' in a non-test Go
> file of cli/internal/ (except oldform/, core/core.go and repo/repo.go of D5,
> and core/packages.go of plan 7) is a finding of the review. The TUI next
> line 'MISE_ENV=dev mise run setup' (cli/internal/tui/review.go) is not in
> this folder: plan 1 moves it to [hints] next (D7 of
> 2026-11-28-task-keys-engine), so it is gone before this folder runs. U2
> checks with go test ./... without TestTOMLMatchesYq
> (cli/internal/source/toml_test.go), whose golden U5 regenerates after the
> change of U1. The gate lines 'mise x -- mise run <task> --all' stay: a flag
> after the task name goes to the task. (Round 1, planner.) U2 owns cli/ but
> leaves cli/internal/source/testdata/toml-yq.golden untouched: U5 owns it
> (S2). (Round 3, planner.) U2 removes the entry for cli/internal/macos/sys.go
> and 'curl' from the allow list of TestEngineNamesNoTool
> (cli/internal/source/notools_test.go), because U2 removes that literal; an
> allow-list entry with no match is stale. (Round 4; user, 2026-11-30: 'accept
> all six'.)

## Edits

1. **The fallbacks.** Remove `source.EnvNames`, `misegen.EnvNames` and each
   fallback value of D7 from the accessors and the readers; apply the
   catalog-folder branch of D7, D8 and D9: no declared key gives the
   behaviour that D7 names for the catalog folder.
2. **Tests and fixtures.** Each test catalog in `cli/` and `e2e/`, and each
   fixture of `macos/fixtures/`, that needs an env or a `[runner]` value
   declares it (D14). Change the tests of the fallbacks into tests of the
   catalog-folder behaviour of D7.
3. **`TestEngineNamesNoTool`** stays green. Remove the entry
   `"internal/macos/sys.go": curl` from its allow list
   (`cli/internal/source/notools_test.go:52`): this unit removes that
   literal (D14).
4. **The usage examples** of `cli/internal/values/values.go` (:141, :159):
   with no declared `main_env`, the usage text gives no example line for
   `env` (D8).
5. **No late-folder golden.** This unit regenerates no golden of
   `cli/internal/selection/testdata/`; that step is for the engine folder
   only (D7).

## Verification

- `mise x -- go test ./... -skip TestTOMLMatchesYq` in `cli/` is green: U5
  regenerates the golden of that test after the change of U1 (D14).
- `grep -rnE '"dev", "ci"|"zz-repo"|"zz-macos"|"[^"]*local/bin/mise'
  cli/internal --include='*.go' | grep -v _test.go | grep -v oldform/` finds
  no string literal (a comment does not match, because the pattern needs a
  quote).
- Keeps K1 and K2 of `index.json` pass.

## Guardrails

- Touch nothing outside the owned paths. Do not edit the two `tools.toml`
  files of U1.
- Do not touch the items that D5 keeps.

## Commit

`refactor: the engine reads only the declared mise env names and runner`
