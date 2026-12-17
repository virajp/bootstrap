DECISION 2026-12-15 ★4 | repo:bootstrap, repo/tools/mise/, docs/sync/ |
bootstrap refuses a `[tools]`, `[env]` or `[settings]` key of
`conf.d/zz-repo/mise.<env>.toml` that it ships and that the repository can set
in `.config/bootstrap/`, with a check script of the `mise` tool; the sync and
`bootstrap check` stop with code 2 and name the fix | changes the rule of
`docs/design/mise.md` that a value in `zz-repo` wins over the value of each
tool | alt rejected: only `[tools]`, a warning with exit 0, a rule in the Go
engine, a move by `bootstrap migrate`

# A `zz-repo` pin of what bootstrap ships

The user settled this in the change-plan interview of
`docs/plans/2026-12-15-zz-repo-pins` (D1 to D12) and in its run (D13 to D15).
D10 is about the run of the plan only. The plan finishes B33.

## The reason

mise loads `conf.d/zz-repo/` last, so a pin there also wins over an override of
`tools.toml`, with no message. Of the 12 adopted repositories on this Mac, two
had such a key.

## The rulings

- **D1, the keys.** The user said: "Also env, settings". The rule examines
  `[tools]`, `[env]` and `[settings]` of each `zz-repo/mise.<env>.toml`. A leaf
  of `[env]` or `[settings]` is refused when a selected tool ships a leaf with
  the same path. The keys below `env._` and `minimum_release_age_excludes` stay
  permitted, because mise adds the items of all files together; mise does not
  do so for `disable_tools`, so it is refused. A setting below `pypi` is
  compared as the one below `pipx`. `[env]` is compared by the name of the
  variable, in each form. `[shell_alias]`, `[tasks]` and each other table stay
  permitted. `mise.local.toml` and `mise.<env>.local.toml` are personal and
  not examined.
- **D2, a tool that is not selected.** The user said: "Refuse it too". A
  `[tools]` entry is refused when any tool of the catalog has that mise tool
  and covers the environment of the file. Thus each new mise tool of the
  catalog gets an item in `docs/sync/migrate.md`.
- **D3, the move.** The user said: "By hand, with M76". `bootstrap migrate`
  moves nothing. The lines name M76 of `docs/sync/migrate.md`.
- **D4, the place.** A new check script, `repo/tools/mise/scripts/check`, as
  the Python floor is in the check script of `python`. The engine does not
  change. The rule is for the repo side only: `zz-macos` does not change.
- **D5, the names.** Both names are compared without `[options]` and `core:`,
  with `pypi:` as `pipx:`, `nodejs` as `node` and `golang` as `go`. Two names
  are the same tool when they share a backend of `mise registry --json`.
  Without that answer, the names alone are compared.
- **D6, the environments.** An entry of `[mise.tools]` covers its `envs` (the
  default is `main_env`), and an entry of `[mise_env.<env>.tools]` covers
  `<env>`; with `requires_found`, only when one of the names exists. `[env]`
  and `[settings]` of `[mise]` cover the environments of the `[mise.tools]`
  entries of that `tools.toml`, else its `default_envs`. Only an environment
  of `environments` counts. `zz-repo/mise.toml` is not examined, because the
  files of bootstrap win over it. When the `env` list of a selected tool
  leaves out a covered environment, the key is still refused.
- **D7, the selection.** The script reads the catalog from its clone first,
  and stops with 0 when no key matches. Only for a match does it ask the
  engine (`bootstrap describe --json`). A code 1 of the engine stays 1, and
  any other failure gives one line and code 2.
- **D8, the lines.** One line on stdout for each refused key, then exit 2. A
  line never shows a value of the file. The line of a selected tool names
  `[overrides.mise_env.<env>.<table>]`; the line of a tool that is not
  selected names `bootstrap add tool <tool>`, after the removal, because `add`
  also runs the check.
- **D9, an environment with no entry.** An override cannot add a key or change
  the `envs` of a mise tool, so such a value stays permitted (D12). M76 names
  `env` of `[tools.<tool>]` as the fix.
- **D11, the keys of `.config/mise.toml`.** The user said: "Refuse them too",
  then "Approve" for an override of them. `[mise.settings]` of the `mise` tool
  holds `activate_aggressive`, `all_compile`, `env_shell_expand`, `gpg_verify`,
  `lockfile` and `minimum_release_age`, with the values of
  `.config/mise.toml`, and a comment at each place names the other. The sync
  writes them in each `conf.d/mise/mise.<env>.toml`, so the overrides change
  them. `REPO_NAME` and `MEMBERS` are refused, and the line names `repo_name`
  or `[members.*]` of `repo.toml`.
- **D12, the limit of the rule.** The user said: "all settings that we are
  blocking / rejecting, must be overridable by user, otherwise this will block
  user from adopting bootstrap". bootstrap refuses a key only when the user can
  set the same value in `.config/bootstrap/`. Permitted are: a key in an
  environment that the catalog entry does not cover; a list of versions, or an
  option that the shipped entry does not have, which also sets its own version
  with no check; an `[env]` table with a key other than `value` that the
  shipped value does not have; a pin of the alternative of a selected tool. One
  value stays blocked on purpose: a Python below 3.11.
- **D13, the `env` fix of a selected tool.** The user said: "Name the env fix
  too". When the `env` list of the selected tool leaves out the environment of
  the file, the line also tells the user to add the environment to `env` of
  `[tools.<tool>]`, so the fix of the line works.
- **D14, the `env` fix of a tool that is not selected.** The user said: "Yes,
  name env too". When the `default_envs` of the tool leaves out the
  environment of the file, the line also tells the user to set `env` of
  `[tools.<tool>]` after the add.
- **D15, a file that yq cannot parse.** The user said: "yes, accept it". The
  file stops the sync with code 2, also a valid TOML file that mise reads. The
  line names the forms that yq refuses: a binary number (`0b11`), `inf`, `nan`,
  a date or a time that is not as `2026-01-31T07:32:00Z`, and a comment in an
  inline table.

## Rejected

- D1: only `[tools]`.
- D2: a warning with exit 0.
- D3: `bootstrap migrate` writes the overrides and edits `zz-repo`.
- D4: a rule in the Go engine.
- D5: compare the names as written.
- D6: compare each key with each environment, also where bootstrap writes no
  entry.
- D7: compute the selection again in bash.
- D8: a message with the value of the key.
- D9: refuse it with no fix.
- D11: leave them out of the rule; refuse them with no override; values in
  `[tools.mise.settings]`, which cannot hold a value for one environment.
- D12: an engine change that lets an override add an option; refuse a key with
  no override.
- D13: permit the key in that case; keep the line and rely on M76.
- D14: keep the D8 line and rely on M76.
- D15: skip a file that yq cannot parse, with a warning, and examine no key of
  it.
