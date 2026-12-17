# U3 — Docs

- **Read first:** each passage that an edit names; the `DOCS FALSIFIED` lines of
  U1.
- **Lazy-load:** `repo/tools/mise/scripts/check`.

## Ruling

> D1: User, 2026-12-15: 'Also env, settings'. In each mise.<env>.toml of
> .config/mise/conf.d/zz-repo/, the rule examines [tools], [env] and
> [settings]. A leaf of [env] or [settings] is refused when a selected tool
> ships a leaf with the same path. The keys below `env._` (for example
> `_.path`) stay permitted, and so does the setting
> minimum_release_age_excludes, because mise adds the items of all files
> together, so the key replaces nothing (tested 2026-12-15). mise does not do
> so for disable_tools, so that key is refused. A setting below pypi is
> compared as the one below pipx, because mise reads both names (tested);
> another second name that mise can have is a limit that the docs name. [env]
> is compared by the name of the variable, as a string, as a table
> (GOTOOLCHAIN = { value = ... }) or in [[env]], because mise sets the
> variable for each form (tested). [shell_alias], [tasks] and each other table
> stay permitted. mise.local.toml and mise.<env>.local.toml are not examined:
> .gitignore ignores them, so they are personal. mise reads no other file name
> there (tested).

> D2: User, 2026-12-15: 'Refuse it too'. A [tools] entry is refused when any
> tool of the catalog has that mise tool and covers the environment of the
> file (D6), selected or not, within the limits of D12. A tool that the
> catalog does not have stays permitted, with no message. Consequence,
> approved at the gate: a new catalog tool can stop the next sync of a
> repository that pins it in zz-repo, so each new mise tool of the catalog
> gets an item in docs/sync/migrate.md.

> D3: User, 2026-12-15: 'By hand, with M76'. bootstrap migrate moves nothing.
> The new item of docs/sync/migrate.md is M76, or the next free number when
> M76 is in use; the error lines name the same number. virajp/linter
> (npm.package_manager) and virajp/docker-images (apko, cosign, crane,
> melange) follow it in their own repositories, not in this plan.

> D4: Approved at the gate: in a new check script of the mise tool,
> repo/tools/mise/scripts/check, as the Python floor is in the check script of
> python. The engine does not change. The sync and bootstrap check run the
> script from the clone, before a write. The rule is for the repo side only:
> zz-macos does not change, and so do the other mise files of the repository.

> D5: Stated: both names are compared in one form: without [options] at the
> end (D12 examines them) and without core:, with pypi: as pipx:, with nodejs
> as node and golang as go (mise ls gives node and go for them, tested), and
> two names are the same tool when they share a backend of the mise registry,
> where a name that is a backend stands for itself. Thus aqua:jqlang/jq is jq,
> github-cli is gh, firebase is npm:firebase-tools, and npm:pnpm is pnpm.
> 'mise registry --json' gives short and backends from the binary, in 0.03 s.
> When that command fails, the script compares without the backends.

> D6: Stated, changed by D12: an entry of [mise.tools] covers the environments
> of its envs (the default is main_env), and an entry of
> [mise_env.<env>.tools] covers <env>; with requires_found, only when one of
> the names exists, by the search rule of docs/design/repo.md
> (requires_found). The [env] and [settings] tables of [mise] cover each
> environment that an entry of [mise.tools] of that tools.toml covers, without
> its requires_found, or the default_envs when it has no such entry; those of
> [mise_env.<env>] cover <env>. Only an environment in environments of
> repo.toml counts (.data.repo.environments of describe; when the key is
> absent, it is the list with only main_env of repo/tools/mise/tools.toml, as
> in the sync). mise.<env>.toml is compared with <env>. The file mise.toml of
> zz-repo is not examined: the mise.<env>.toml files of bootstrap and
> .config/mise.toml win over it, so its keys replace no value of bootstrap
> (tested). When the env list of a selected tool leaves out a covered
> environment, the key is still refused, because the user can add it there.

> D7: Stated: it reads the catalog from its own clone first, and stops with 0
> when no key matches. Only for a match does it run 'bootstrap describe
> --json' (BOOTSTRAP_BIN, else mise x -- bootstrap) with BOOTSTRAP_CLONE set
> to the clone of the script, and reads .data.tools[].name, which has the
> dependencies and the required members too. Tested with 6.9.0: a sync that
> fetches its own clone does not wait for a lock. When describe fails, the
> script stops as the check script of python does: code 1 stays 1, any other
> code prints one line and gives 2.

> D8: Stated: one line on stdout for each refused key of a file, then exit 2.
> Selected tool: '[<table>] <key> in <file>: the bootstrap tool <tool> ships
> it - remove it, and set the value in [<override>] of
> .config/bootstrap/tools.toml (M76 of docs/sync/migrate.md)'. <override> is
> overrides.mise_env.<env>.<table>, with the environment of the file. An
> environment override also works for a key of [mise.*] (tested). For a tool,
> the table is tools.<name> with the shipped name, quoted when TOML needs it,
> not the name of the file, and the line ends the table with the key version.
> For an [env] value that bootstrap ships as a table, for example
> CLOUDSDK_PYTHON, the table is env.<name>, with the key value. When two
> selected tools ship the key, the one line names each, with ', ' between
> them. Tool not selected: '[tools] <key> in <file>: bootstrap has it in the
> tool <tool> - remove it, then run bootstrap add tool <tool> (M76 of
> docs/sync/migrate.md)'. The removal comes first, because add also runs the
> check. A value of the file is never in a line. A file that is not valid TOML
> gives 'cannot read <file>' and exit 2. For a file of the active environment,
> mise fails before the script starts, and its own error stops the sync; this
> is accepted.

> D9: Approved at the gate, changed by D12: an override cannot add a key, and
> cannot change the envs or the requires_found of a mise tool. Such a value is
> permitted in zz-repo (D12). M76 names env of [tools.<tool>] as the fix when
> the env list of a selected tool leaves out an environment that the catalog
> entry covers.

> D11: User, 2026-12-15: 'Refuse them too', then 'Approve' for an override of
> them. repo/tools/mise/tools.toml gets a [mise.settings] table with
> activate_aggressive, all_compile, env_shell_expand, gpg_verify, lockfile and
> minimum_release_age, with the values of .config/mise.toml. The sync then
> writes them in conf.d/mise/mise.<env>.toml too, which wins over
> .config/mise.toml. Thus [overrides.mise.settings] and
> [overrides.mise_env.<env>.settings] change them, and the rule and the line
> of D8 apply to them as to each other shipped key. Tested in a scratch clone
> with 6.9.0 and no engine change: each of the six for all environments,
> gpg_verify for ci only, and the defaults do not change. .config/mise.toml
> keeps its values as the base for a run with no MISE_ENV, where no override
> applies; this is accepted, because no file of zz-repo wins over it there
> today (tested). A comment at each of the two places names the other, because
> the values must agree. [env] REPO_NAME and MEMBERS are refused in each
> mise.<env>.toml, with the line '[env] <key> in <file>: bootstrap sets it
> from <source> of .config/bootstrap/repo.toml - remove it, and change
> <source> (M76 of docs/sync/migrate.md)', where <source> is repo_name or
> [members.*].

> D12: User, 2026-12-15: 'all settings that we are blocking / rejecting, must
> be overridable by user, otherwise this will block user from adopting
> bootstrap', then 'Approve' for this rule: bootstrap refuses a key only when
> the user can set the same value in .config/bootstrap/. Each other key stays
> permitted in zz-repo, with no message. Permitted are thus: (a) a pin or a
> key in an environment that the catalog entry does not cover (D6); (b) a tool
> entry that no override can express: a list of versions, or a table or a name
> with [options] that has an option that the shipped entry does not have, for
> example postinstall; (c) an [env] table with a key other than value that the
> shipped value does not have, for example tools = true over a string; a table
> with only value is the same as a string, so it is refused; (d) a pin of a
> tool that is the alternative of a selected tool, for example aube with pnpm
> selected: the catalog folder of the one has scripts/migrate-<the other>, and
> the two cannot be selected together. A pin of (b) also sets its own version
> with no check; this limit is accepted and the docs name it. Tested with
> 6.9.0: an override works for 86 of the 87 shipped [tools], [env] and
> [settings] keys, and cargo:cargo-edit was not written because the test had
> no Cargo.toml. One value stays blocked on purpose: a Python below 3.11, by
> the check script of python.

## Edits

1. **`docs/design/mise.md`**: "`zz-repo` and `zz-macos`" gets the rule, with a
   table of the refused keys, the keys of `.config/mise.toml` (D11) and the
   permitted cases and limits of D12. The sentence that a value in
   `zz-repo` wins over the value of each tool names the rule. The settings table
   of
   `.config/mise.toml` lists keys that the template does not ship (`raw`,
   `status.missing_tools`, `task.*`): remove these rows, so that the table
   agrees
   with the template. The section says
   that the `mise` tool ships six of the settings a second time, and how to
   override them (D11).
2. **`docs/design/repo.md`**: where it names the check scripts of `git` and
   `fnox`,
   add the one of `mise`.
3. **`docs/sync/tools/mise.md`**: the script in "Scripts"; the seed row of the
   files table; step 3 of "Adapt to the repository", which now sends each
   shipped
   key to the overrides and only the other keys to `zz-repo`; M76 in
   "Migration"; the six settings in
   "mise tools".
4. **`docs/sync/index.md`**: the bullets about a different default and about own
   mise config, and the sentence "Put a new key in `conf.d/zz-repo/`" after the
   override example.
5. **`docs/sync/migrate.md`**: the new item M76, with these steps: run
   `bootstrap check`; for each line of a selected tool, remove the key and write
   the override; for `REPO_NAME` and `MEMBERS`, change `repo.toml`; use
   `[overrides.mise.*]` in place of one override for
   each environment when all files have the same value; for each line
   of another tool, remove the pin, commit, then run
   `bootstrap add tool <tool>`, and write an override when the removed pin had
   another version; when the env list of the tool leaves out the
   environment, add it to `env` of `[tools.<tool>]`; run `bootstrap check`
   again, then commit. Also
   correct M5 and each other item that moves a value to `zz-repo`, so that a
   shipped key goes to the overrides. Step 3 of M5 says that the shared settings
   supply `task.timings`; the template does not, so remove that statement.
6. **`CLAUDE.md`**, "Change a shared file": a new mise tool in the catalog, also
   in a new tool folder, gets an item in `docs/sync/migrate.md` for the
   repositories that pin it in `zz-repo` (D2). "Tests": the cases of
   `TestZzRepo` in one sentence.
7. **`docs/memory/decisions/2026-12-15-zz-repo-pins.md`** (new): D1 to D9, D11
   and D12 with
   the rejected options of the list below, in the form of the records beside it.

The rejected options:

- D1: Only [tools].
- D2: A warning with exit 0.
- D3: bootstrap migrate writes the overrides and edits zz-repo.
- D4: A rule in the Go engine.
- D5: Compare the names as written.
- D6: Compare each key with each environment, also where bootstrap writes no
  entry.
- D7: Compute the selection again in bash.
- D8: A message with the value of the key.
- D9: Refuse it with no fix.
- D11: Leave them out of the rule; refuse them with no override; values in
  [tools.mise.settings], which cannot hold a value for one environment.
- D12: An engine change that lets an override add an option; refuse a key with
  no override.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  pass.

## Guardrails

- `docs/sync/tools/melange.md`, `swift.md` and `android.md` name own `[env]`
  values for `zz-repo`. bootstrap ships none of these keys, so they stay.
- Do not edit the bootstrap section of `CLAUDE.md`.

## Commit

`docs: the zz-repo rule and M76`
