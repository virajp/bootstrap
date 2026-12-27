DECISION 2026-12-27 ★4 | repo:bootstrap, repo:claude-plugins, plugin:vwf |
repo.toml records the packs of each project in `packs` of `[projects.<name>]`,
and `add pack --project` is mandatory on the repo side | alt rejected: no
record, a record with no project, a warning for an unknown name

# The packs of a project

The user ruled this in the plan interview of
`docs/plans/2026-12-27-project-packs` on 2026-12-27. The full rulings are in the
`index.json` of that plan folder.

## The reversal (D1)

The rule was "The values file keeps no record of a pack". It is no longer true
on the repo side: `[projects.<name>]` has the optional list `packs`. The reason:
vwf reads the stack of a project only from `bootstrap`, and it needs the labels
of the packs of each project. The selected tools and their values do not name
the pack that added them, and two packs can have equal members and different
labels.

The rule stays for the Mac, because `macos.toml` has no projects. The sync still
selects only the tools of the `[tools.<name>]` tables: a record selects no tool.

## The rulings, in short

- **`--project` is mandatory (D2).** The user: "Let's make `project` mandatory,
  even if the repo is itself a project". `bootstrap add pack` without the flag
  is code 2 and writes nothing, also with one project. The reason: with an
  optional flag, a pack can be in the repository with no record, and a reader
  then does not see it. A pack of the whole repository goes on the project of
  the root (`folder = "."`, D15). `migrate` adds `base` with no project and no
  record.
- **An unknown name stops (D5).** The user: "Stop with an error". `check`, the
  sync and each command that plans a sync stop with code 2, before a write, when
  a recorded name is not a pack of the catalog or of `packs.toml`. The reason: a
  wrong name gives a reader no labels, and a warning is easy to miss. Thus a
  change that renames or removes a pack must have a migration step that corrects
  the lists.
- **The guard of an own pack (D6).** `config unset packs.<name>` stops with code
  2 while a project records the pack.
- **The removal (D7).** `config set` or `config unset` of
  `repo.projects.<name>.packs` changes the record, without a clone. There is no
  `remove pack`, and `remove tool` changes no record.
