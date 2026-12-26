# The `firebase` tool

The Firebase CLI and the skill `firebase`. The repository owns its Firebase
config files.

| Property     | Value                                                                    |
| ------------ | ------------------------------------------------------------------------ |
| Root only    | No                                                                       |
| Depends      | `node`                                                                   |
| Parent       | None                                                                     |
| Default envs | dev, ci                                                                  |
| Seeds        | `.claude/skills/firebase/references/local.md`, only with `claude` skills |

## When the tool is relevant

- A script, a task or a CI job of the repository calls `firebase`.

`bootstrap detect` runs the detect script of the tool (see "Scripts"). It
finds `firebase.json`. A config file is not enough: the repository can use
the Firebase emulators in a container that installs its own CLI. Ask the user
before you add the tool.

## What the tool ships

| Path in the repository                              | Kind      | Use                                                                                                                         |
| --------------------------------------------------- | --------- | --------------------------------------------------------------------------------------------------------------------------- |
| `.config/mise/conf.d/firebase/mise.<env>.toml`      | Generated | The mise config of this tool.                                                                                               |
| `.claude/skills/firebase/SKILL.md`                  | Template  | The Claude Code skill `firebase`, with one line for each service of `services`. Only with `claude` skills.                  |
| `.claude/skills/firebase/references/conventions.md` | Synced    | The conventions of the skill. Only with `claude` skills.                                                                    |
| `.claude/skills/firebase/references/<service>.md`   | Synced    | The rules of one service, one file for each service of `services`. Only with `claude` skills and the service in `services`. |
| `.claude/skills/firebase/references/local.md`       | Seed      | The own rules of the repository for the skill. Only with `claude` skills.                                                   |

The skill files have the condition `claude.skills`: the sync writes them only
when the repository selects the `claude` tool and its value `skills` is `true`
(the default). The reference file of a service also has the condition
`firebase.services:<service>`. The line of each selected service in `SKILL.md`
names its reference file and the address of its documentation. See
[`claude-tool.md`](claude-tool.md).

## mise tools

| mise tool            | Version  | Environments |
| -------------------- | -------- | ------------ |
| `npm:firebase-tools` | `latest` | dev, ci      |

## Tasks

None.

## Scripts

| Script           | Kind   | Use                                                    |
| ---------------- | ------ | ------------------------------------------------------ |
| `scripts/detect` | detect | `match` with `firebase.json` at the root, else `none`. |

The sync runs the scripts from the clone of `bootstrap`, and never copies them.
See [`docs/design/tools.md`](../../design/tools.md).

## Contributions

None.

## Values

The keys of `[tools.firebase]` in `.config/bootstrap/tools.toml`:

| Key        | Use                                                                                                                                    |
| ---------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `env`      | The environments of the tool.                                                                                                          |
| `services` | A list of the Firebase services that the repository uses. The skill has one line and one reference file for each. The default is `[]`. |

The choices of `services` are `auth`, `firestore`, `messaging` and `storage`.

No questions. See
[`docs/design/bootstrap-config.md`](../../design/bootstrap-config.md).

## Files the repository supplies

| File                                    | Used by    |
| --------------------------------------- | ---------- |
| `firebase.json`, `.firebaserc`, others. | `firebase` |

The repository owns these files and their location. `bootstrap` does not ship,
seed or read them.

## Adapt to the repository

1. Find the Firebase services that the repository uses, for example in
   `firebase.json`. Show them, and ask the user which services to write in
   `services`. The packs of Firebase add them: see
   [`packs/stack-packs.md`](../packs/stack-packs.md).

## Migration

- Remove `npm:firebase-tools` and any other Firebase CLI entry from the
  repository-owned mise files.
- An own copy of the skill `firebase`: the next sync writes `SKILL.md` and
  `references/conventions.md` over it, and `references/<service>.md` for each
  service of `services`. Move the own rules to `references/local.md`. The other
  files of the folder stay.
