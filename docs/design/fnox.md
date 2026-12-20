# fnox design

This document records the design decisions for the `fnox` tool and for the
tasks that use it. The decisions come from a design session on 2026-10-20.
They are not implemented yet. See [Backlog](#backlog).

The profile rule of 2026-11-01 replaces the profile decisions of 2026-10-20.
It is implemented. See [The profile rule](#the-profile-rule).

## The profile rule

The user stated the rule on 2026-11-01: no repository uses the fnox `default`
profile. The `default` profile is allowed only in the user-level fnox
settings, so a repository never gets values from `default`.

- Each repository has 1 or more named profiles. A repository with one profile
  uses its `repo_name` as the profile name.
- The profiles live only in `.config/fnox.toml`, as
  `[profiles.<name>.secrets]` tables. The values file has no key for them.
- The top-level `[secrets]` table is the `default` profile, so the file does
  not have it, also not an empty one.
- Each `fnox` call passes `-P <name>`. The `fnox` tool does not set
  `FNOX_PROFILE`.
- The check script of the `fnox` tool examines `.config/fnox.toml` when
  `fnox` is selected. The sync and `bootstrap check` stop with code 2 on a
  top-level `[secrets]` table, a `[profiles.default]` table, or no named
  profile. The message ends with `(run bootstrap migrate)`. The tool step
  `repo/tools/fnox/migrations/3.py` moves the secrets of a top-level
  `[secrets]` table to the profile of the repository when the file has no
  named profile, and asks the user about a `[profiles.default]` table.

## The exception of the user token

The user stated the exception on 2026-12-06. One repo task,
`setup:deps:70-pinact` of the `github` tool, reads a secret of the user-level
fnox config, not of the repository.

- The repository config cannot read a user-level secret: `.config/fnox.toml`
  has `root = true`, the `fnox` tool sets `FNOX_CONFIG_DIR` to the
  `.config/fnox/` folder of the repository, and its keychain provider uses the
  service of the repository.
- The task names the user-level file:
  `fnox -c ~/.config/fnox/config.toml -P pinact exec -- mise x -- pinact …`.
  With a path, `-c` loads that file. The `fnox` tool of `macos/tools/` ships
  the file, with the profile `pinact`. It maps the Keychain item
  `global/GITHUB_API_TOKEN` (service `fnox`) to `GITHUB_TOKEN`, with
  `env = "exec"`, so only the pinact command gets it.
- The token is read-only. The task does not use `gh auth token`, because that
  token can write to GitHub.
- The profile rule stays correct: `pinact` is a profile of the user-level
  config, not of a repository.
- The task does not need the `fnox` tool of the repository. Without fnox on
  the `PATH`, or without the profile, it prints a warning, and the setup
  continues.

No other repo task reads the user-level config. A new exception needs a new
decision of the user.

## The rule for run tasks

Each task that runs the application uses fnox to supply the secrets, with a
profile. The user stated the rule as:

> Every task that run the application must use `fnox` to provide secrets along
> with the specific profile.

The task runs the command through fnox, with a named profile (see
[The profile rule](#the-profile-rule)):

```bash
mise x -- fnox -P <profile> exec -- <command>
```

The task runs `fnox exec` from the folder of its project. Thus fnox loads the
shared files of `.config/` and the files of that project folder.

## The secret helper

A run task does not call fnox directly. It calls a helper of
`_scripts/helpers.py`, for example `helpers.run_with_secrets(<command>)`. The
helper selects the secrets source:

| Condition                                  | The helper runs                                 |
| ------------------------------------------ | ----------------------------------------------- |
| fnox is available (`mise x -- which fnox`) | `mise x -- fnox -P <profile> exec -- <command>` |
| doppler is available                       | `doppler run -- <command>`                      |
| neither                                    | `<command>`                                     |

A values file that selects both `fnox` and `doppler` stops the sync with
code 2. The helper and this check are not built yet.

## Environments

| Environment | Secrets source                                                |
| ----------- | ------------------------------------------------------------- |
| `dev`       | fnox. The `age` key comes from the keychain.                  |
| `ci`        | fnox. The `age` key comes from the secrets manager of the CI. |

The current `fnox` tool installs fnox in dev only. The new design installs it
in dev and ci.

## Provider and files

- fnox uses the `age` provider. The encrypted values are in the fnox config
  files, and git tracks them.
- Profiles are mandatory in a repository that uses fnox. They are
  `[profiles.<name>]` tables (see [The profile rule](#the-profile-rule)).
- In dev, the `keychain` provider supplies the `age` key (the identity).
- In ci, the secrets manager of the CI supplies the `age` key.

## Folders limit the exposure of secrets

Each project folder has its own profile files. A task of a project gets only
the shared secrets and the secrets of that project.

The files of one environment each (`fnox.dev.toml`, `fnox.ci.toml`) in this
tree come from the superseded profile decision. The profile rule keeps the
profiles in `[profiles.<name>]` tables. How a project folder keeps its own
secrets under that rule is an open point.

```text
repo/
├── .config/
│   ├── fnox.toml               # root = true;
│   ├── fnox.dev.toml           # age-dev provider; dev secrets shared by every project
│   └── fnox.ci.toml            # age-ci provider;  CI secrets shared by every project
├── packages/
│   └── common/                 # no fnox files
└── projects/
    ├── service/
    │   ├── fnox.dev.toml       # service-only dev secrets
    │   └── fnox.ci.toml        # service-only CI secrets
    ├── worker/
    │   ├── fnox.dev.toml
    │   └── fnox.ci.toml
    └── console/
        ├── fnox.dev.toml
        └── fnox.ci.toml
```

## Projects and members

Each task belongs to one project. A project is the repository itself, or one
project or package of a monorepo. The `MEMBERS` list names the members of a
monorepo.

A git submodule is also in `MEMBERS`, but the parent repository does not
create tasks for it. The user stated:

> a parent repo will always call the task in the submodule if needed and never
> run the task directly in the parent repo

## Superseded decisions

These decisions came before the final design. They are not used.

- The profile is the mise environment, `dev` or `ci`: the first name of
  `MISE_ENV`. A profile is a file, `fnox.<profile>.toml`, not a
  `[profiles.<name>]` table, with one file for each environment. The profile
  rule of 2026-11-01 replaces this decision.
- The profile is the project name: a name of `MEMBERS`, or `repo_name` in a
  repository without members. The decision of 2026-10-20 used the
  environment as the profile, and the folder as the project.
- In `ci`, the task runs the command directly, because the CI supplies its own
  secrets as environment variables. The final design uses fnox in `ci` too.

## Fact from the fnox documentation

The fnox documentation (Context7 `/jdx/fnox`) gives this merge order, from
the lowest to the highest priority:

1. The global config, `~/.config/fnox/config.toml`.
2. The `fnox.toml` of the outer folder.
3. The `fnox.<profile>.toml` of the outer folder, for each active profile.
4. The `fnox.local.toml` of the outer folder.
5. The same three files of each inner folder.

`root = true` stops the search of the parent folders. The global config still
loads. The current `fnox` tool sets `FNOX_CONFIG_DIR` to `.config/fnox/` for
this reason.

## Open points

- Under the profile rule, how does a project folder keep its own secrets? Two
  possible ways: a `fnox.toml` in the project folder with its own
  `[profiles.<name>.secrets]` tables, or one named profile for each project in
  `.config/fnox.toml`. This is not decided.

- The docs say that fnox loads "discovered project directories". The project
  folders in the design have no `fnox.toml`. It is possible that fnox does not
  load `projects/service/fnox.dev.toml` without a `fnox.toml` in the same
  folder. Test it with `mise x -- fnox config-files` from a project folder.
- The tasks that count as "tasks that run the application" are not decided:
  the start of the app only, or also the tests and the release build. Their
  names are not decided.

## Backlog

- Change the `fnox` tool to this design: dev and ci, the `age` provider, the
  `age` key from the keychain in dev and from the CI secrets in ci, and the
  secrets of each project apart from the others. Include the test of the open
  point about the project folders.
