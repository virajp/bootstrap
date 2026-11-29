# Plan — The engine reads the mise env names, the main env and the mise runner from tools.toml (2026-11-29)

## Goal

After this plan lands, the engine accepts three new keys of `tools.toml` and
reads them: `env_names` and `main_env` on the repo side, and the `[runner]`
table (`exec`, `tasks`, `path`, `install_hint`, `bootstrap`, `own_folder`)
on each side. When no tool declares a key, the engine keeps the value of
today, so no consumer sees a difference.

This is the engine half of plan 2 of the chain that makes the engine
agnostic (D1 of `2026-11-28-task-keys-engine`): themes T2 (the mise env
model) and T3 (the mise paths and runner). mise stays the fixed config format
and runner of the engine; only the values move (D1). The catalog half is
`docs/plans/2026-11-29-mise-keys-catalog`; the user cuts an engine release by
hand between the two
(D10).

No recorded decision is reversed.

## Facts the survey established

The line numbers are of `main` at `e3b35cc`. Plan 1
(`2026-11-28-task-keys-engine`, `2026-11-28-task-keys-catalog`) lands first
and changes some of these files, so a unit finds each site by its literal.

- **The env names in the engine.** Four copies of `dev`, `ci`:
  `source.EnvNames` (`cli/internal/source/source.go:31`, read by
  `cli/internal/selection/repo.go:73-76` for `default_envs`);
  `misegen.EnvNames`, `envNamesText` and `EnvName()`
  (`cli/internal/misegen/misegen.go:35-58`, read by
  `cli/internal/repo/rules.go:189, :233-235` and `misegen.go:237-238`);
  `envNameOK` over `source.EnvNames` (`cli/internal/selection/repo.go:90-97`);
  `coll.Slice "dev" "ci"` in the templates
  (`cli/internal/misegen/templates.go:33, :47`); and
  `name != "dev" && name != "ci"` (`cli/internal/repo/rules.go:171-172`).
- **The main env `dev`.** `readEnvs` warns and uses `dev` without
  `environments` and needs `dev` (`cli/internal/repo/rules.go:165-167,
  :184-186`); `envRules` needs `dev` in each `env`
  (`rules.go:225, :244-246`); each `default_envs` needs `dev`
  (`cli/internal/source/check.go:96-106`); a mise tool with no `envs` is
  `dev` only (`cli/internal/misegen/misegen.go:226-228`); the `$devonly`
  sections are written only for `dev` (`templates.go:108, :127`); `bootstrap
  lsp` uses `dev` (`cli/internal/cli/lsp.go:52, :58, :89`); the default of
  `environments` (`cli/internal/schema/schema.go:75`); the line that `init`
  writes (`cli/internal/core/plan.go:656`); the usage examples
  (`cli/internal/values/values.go:141, :159`).
- **Env name to file.** `conf.d/<tool>/mise.<env>.toml`
  (`cli/internal/misegen/generate.go:286-301`,
  `cli/internal/repo/file.go:58-68`):
  the mise format, it stays (D1).
- **The mise commands.** `mise x --`: the formatter `which`
  (`cli/internal/repo/repo.go:427`) and `bash -c`
  (`cli/internal/repo/file.go:285`), the scripts `env -0` and `bash`
  (`cli/internal/scripts/scripts.go:144, :235`; the `Runner` is built at
  `cli/internal/repo/scripts.go:16`, `cli/internal/macos/scripts.go:11`,
  `cli/internal/core/state.go:216`), the LSP server command
  (`cli/internal/cli/lsp.go:66-67`). `mise tasks ls --json --no-global
  --hidden` (`cli/internal/core/tasks.go:17`, called by
  `cli/internal/cli/catalog.go:256`). The Mac mise check `checkMise`
  (`cli/internal/macos/sys.go:63-83`: `~/.local/bin/mise`, `curl
  https://mise.run | sh`), and the step `bootstrap()`
  (`cli/internal/macos/sys.go:104-131`: `mise bootstrap --yes`, the texts
  `Running mise bootstrap --yes`, `mise bootstrap failed with exit code %d`,
  `mise bootstrap done`).
- **The own folders.** `zz-repo`: the sort check
  (`cli/internal/source/check.go:71-72`); the seeds
  `conf.d/zz-repo/mise.dev.toml` and `mise.ci.toml` are already files of
  `repo/tools/mise/tools.toml`. `zz-macos`: the sort check
  (`check.go:228-229`), `ownTool` (`cli/internal/macos/macos.go:43`), the own
  file (`cli/internal/misegen/generate.go:313-362`).
- **The read order.** The repo sync runs `readEnvs`
  (`cli/internal/repo/repo.go:302`) before `s.src.Open()` (:306). The repo
  check runs its `envs` stage first (`repo.go:688`) and opens no index
  before its `scripts` stage; plan 1 adds an open before `old-forms`. The
  Mac sync runs `checkMise` (`cli/internal/macos/macos.go:251`) before the
  clone check and the index open (:293).
- **What stays (D5).** `MISE_PROJECT_ROOT` (`cli/internal/core/core.go:136-150`,
  `cli/internal/cli/values.go:121-123`); the hint `install it from
  https://mise.run` (`cli/internal/core/core.go:124-125`,
  `cli/internal/repo/repo.go:247-248`); `mise ls --global`
  (`cli/internal/core/packages.go:189`, plan 7); `cli/internal/oldform/`
  (plan 8).
- **The Mac side has no envs.** `macos/tools/*/tools.toml` has no
  `default_envs`, `envs` or `mise_env`, and the engine refuses them
  (`cli/internal/values/values.go:390, :418`, `templates.go:29, :80, :117`,
  `generate.go:183`).
- **The mise tools today.** `repo/tools/mise/tools.toml`: top-level
  `category`, `default_envs`, `depends`, `description`, `root_only`,
  `summary`, and `[mise_env.dev.*]`, `[mise_env.ci.settings]`.
  `macos/tools/mise/tools.toml`: top-level `category`, `depends`,
  `description`, `summary`. Neither has a key for the env names or the
  runner.
- **Tests that pin the values.** Unit: `cli/internal/misegen/misegen_test.go:37,
  :41`, `cli/internal/schema/schema_test.go:41`,
  `cli/internal/source/miseenv_test.go:18`, `cli/internal/cli/lsp_test.go:104,
  :145`, `cli/internal/scripts/scripts_test.go:86-103`,
  `cli/internal/macos/macos_test.go:58`,
  `cli/internal/selection/cases_test.go:189, :341`, the golden files of
  `cli/internal/misegen/testdata/golden/`. e2e:
  `e2e/repo/config/config_test.go:555-617` (the env messages),
  `e2e/mac/sync_test.go:256-268` (the install message), `e2e/mac/mac_test.go`
  and `e2e/internal/harness/harness.go:187` (the fake mise at
  `.local/bin/mise`).
- **Docs that describe the values.** `docs/design/mise.md` (:19-21, :84-126,
  :202-213, :251, :351, :386, :408-455), `docs/design/tools.md` (:48, :82-90,
  :397), `docs/design/cli.md` (:295, :895, the tool calls :1278-1295, the
  errors :2119-2126), `docs/design/mac.md` (the mise check and the bootstrap
  step), `docs/sync/tools/mise.md`, `docs/setup/tools.md` (the mise section).
- **Gates and commits.** The gate tasks are in `mise tasks ls --hidden`. The
  commit types are those of `.config/git-conventional-commits.yaml`, with no
  scope. The project is `bootstrap` (`cli/`, release `bootstrap@X.Y.Z`).

## Unit contract

Every unit prompt carries, in order: its ruling quoted from this plan, its
owned paths plus "touch nothing outside this list", the facts section, the
plan's shared files, and the return block below. A unit never bumps a version,
never runs a generator, never edits a doc, never adds a dependency the plan
does not list, never commits. A unit deletes with plain `rm`, never `git rm` —
it stages nothing. A unit never writes a lock file — the file a package
manager or a toolchain manager writes to pin what it resolved — with Write,
Edit, `sed` or a script: a lock file changes only as the output of the CLI
that owns it, the command the stack's package-manager conventions name, and
the unit keeps what that CLI wrote. A unit whose manifest change moves a lock
file lists that lock file in its `owns` beside the manifest.

A unit returns exactly this block and nothing else — no file contents, no diff:

    CHANGED: <path> — <one line>            (one per file)
    DECIDED: <what> — <why>                 (choices made inside scope, or none)
    DOCS FALSIFIED: <path> — <passage>      (reported, never edited; or none)
    QUESTION Q<n>: <the question, readable alone>
    OPTIONS Q<n>: <option 1, the recommendation> — <consequence> | <option 2> — <consequence> [| <option 3> | <option 4>]
    WHY Q<n>: <path:line or plan section> — <why the plan does not decide it>

The three QUESTION lines repeat per question, `n` counting from 1 in the
block, with two to four options; a block with no question carries the one
line `QUESTION: none`. A question is a point the plan does not decide and the
unit cannot settle inside its scope; the unit never proceeds on an
assumption.

A unit completes every edit that does not depend on an answer, never builds on
a part an answer can change, then returns all its open questions in one block.
Its edits stay uncommitted in the worktree. The orchestrator asks the user,
records each answer in `decisions`, and resumes the unit with the question ids
and answers; the resumed unit applies them and returns the whole block again
(the execute skill's `references/questions.md`).

## Out of scope

- Declaring the keys in `repo/tools/` and `macos/tools/`, and dropping the
  fallbacks: the catalog folder `2026-11-29-mise-keys-catalog`, after the
  release (D10).
- The mise format in `misegen` (section classes, locked keys, computed
  `depends`, the `conf.d` layout): it stays (D1).
- `MISE_PROJECT_ROOT`, the early `mise.run` hint, `mise ls --global`,
  `oldform`, and the catalog scripts that use `MISE_ENV`: D5.
- The vwf plugin and CI: not asked.

## Parked

- B31: plans 3 to 9 of the chain (T10 `bootstrap lsp`; T4+T11 branch model,
  commits, release, tool keys of repo.toml; T5 the `[base]` table; T6 project
  discovery; T7 Mac packages and the backup, with `mise ls --global`; T8 old
  forms as tool migrate scripts; T9 formatter conventions), each an engine
  folder and a catalog folder, then plan 10, the `code:check` group. The
  themes and their `file:line` pointers are in
  `docs/scratchpad/engine-hardcoding/report.md` of the main checkout and the
  design page `docs/scratchpad/engine-design/index.html`.
- B31: the catalog half of plan 2, `docs/plans/2026-11-29-mise-keys-catalog`.

## Launch

This folder is already committed and pushed on the branch it was planned on, so
the run's worktree — cut from the integration branch — can see it.

Run in a fresh context — a fresh session, or a runner that `all` dispatches —
whichever kind the plan is:

/vwf:execute docs/plans/2026-11-29-mise-keys-engine

or let the queue pick it, by priority:

/vwf:execute next

or run every runnable plan, highest priority first:

/vwf:execute all
