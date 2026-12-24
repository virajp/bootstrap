# The stack packs

The packs of `repo/packs.toml` that add the tools and the values of one stack.
They share this file. The `base` pack has its own file, [`base.md`](base.md).

| Pack                | Members                                       | Labels                                                                                                                                                   |
| ------------------- | --------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `typescript-effect` | `node` with `skills = ["effect"]`, and `pnpm` | `title = "TypeScript · Effect"`, `axis = "project"`, `kind = "language-bundle"`, `platforms`: `packages`                                                 |
| `cloudflare-d1`     | `cloudflare` with `services = ["d1"]`         | `title = "Cloudflare D1"`, `axis = "backing"`, `kind = "cloud-provider"`                                                                                 |
| `dart-flutter`      | `flutter`                                     | `title = "Dart · Flutter"`, `axis = "project"`, `kind = "app-framework"`, `platforms`: `mobile`, `tablet`, `desktop`, `auto`, and `os` for each platform |

The labels are facts about the stack for a reader of the catalog, for example a
plugin. `bootstrap catalog --json` gives them, and the engine does not use them.

## When a pack is relevant

- `typescript-effect`: a `package.json` has `effect`, or the user selects Effect
  for a TypeScript project.
- `cloudflare-d1`: a Worker of the repository has a D1 binding, or the user
  selects D1.
- `dart-flutter`: the repository has a Flutter app.

No stack pack is necessary. Ask the user before you add one.

## What a pack adds

`bootstrap add pack <pack>` writes a `[tools.<name>]` table for each member, and
the values of the pack. The values also go to a member that the repository
already selects: an item goes at the end of its list, and the other items stay.
The values file keeps no record of the pack. The rules are in
[`docs/design/packs.md`](../../design/packs.md).

The tool files are [`node.md`](../tools/node.md),
[`pnpm.md`](../tools/pnpm.md), [`cloudflare.md`](../tools/cloudflare.md) and
[`flutter.md`](../tools/flutter.md). The `depends` of the members add more
tools: `cloudflare` adds `node`, and `flutter` adds `android`, `java` and
`kotlin`.

The skills `effect`, `cloudflare` and `flutter` also need the `claude` tool with
`skills = true`. No stack pack adds `claude`.

## Environments

Each tool of a pack gets the `env` of its table, else its own `default_envs`,
limited by `environments` of the values file.

## Questions

None. `typescript-effect` adds `pnpm`. A repository that uses `aube` must leave
out that member, because a repository selects one package manager:

```bash
bootstrap add pack typescript-effect --exclude pnpm
```

## Adapt to the repository

Do the items in "Adapt to the repository" and "Migration" of each tool file
of the pack.
