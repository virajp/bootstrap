# U4 — Docs

- **Read first:** `docs/design/mise.md`, `docs/design/tools.md`,
  `docs/sync/tools/mise.md` and the mise section of `docs/setup/tools.md`.
- **Lazy-load:** the vwf `docs-sync` skill
  (`/Users/virajpatel/Projects/github.com/virajp/claude-plugins/.dev-marketplace/plugins/vwf/skills/docs-sync/SKILL.md`).

## Ruling

> D1: mise stays the one fixed config format and task runner of the engine, as
> the 'tool calls' table of docs/design/cli.md says. Only the values move to
> the mise tool of each side: the env names, the main env, the mise commands
> of the engine and the own folder. misegen keeps the mise format: the section
> classes $entry, $folder and $devonly, the locked override keys, the computed
> depends and requires_found, the conf.d/<tool>/mise.<env>.toml layout and the
> mise and mise_env override tables, as internal/format keeps TOML and YAML.
> User, 2026-11-29: 'ok' (to option A).

> D13: repo/tools/mise/tools.toml: env_names = ["dev", "ci"], main_env =
> "dev", and [runner] with exec = ["mise", "x", "--"], tasks = ["mise",
> "tasks", "ls", "--json", "--no-global", "--hidden"] and own_folder =
> "zz-repo". macos/tools/mise/tools.toml: [runner] with exec = ["mise", "x",
> "--"], path = "~/.local/bin/mise", install_hint = "curl https://mise.run |
> sh", bootstrap = ["mise", "bootstrap", "--yes"] and own_folder = "zz-macos".
> Each new top-level key goes after the existing top-level keys of the file
> and before its first table; [runner] goes before [files], in the dprint
> format of the file.

> D2, D3, D4, D7, D8, D9, D14 of `index.json`: the keys, the behaviour with
> no key, the texts and the read order.

## Edits

1. Run `/vwf:docs-sync` over the branch delta and apply its findings, plus
   each `DOCS FALSIFIED:` line of U1 and U2.
2. **`docs/design/tools.md`**, **`docs/design/mise.md`**,
   **`docs/design/cli.md`**, **`docs/design/mac.md`** — remove the
   fallbacks that the engine half described: the values come only from the
   catalog, and a missing key has the result of D7.
3. **`docs/sync/tools/mise.md`** — the new keys of the repo `mise` tool.
4. **`docs/setup/tools.md`** — the mise section: the `[runner]` of the Mac
   `mise` tool.
5. **`docs/design/bootstrap-config.md`** — `environments`: remove the
   fallback names that the engine half described (D7, D8).
6. **`docs/design/repo.md`**, **`CLAUDE.md`** and **`README.md`** — only a
   passage that the change falsifies, if docs-sync finds one.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.
- `grep -rn "fallback" docs/design/mise.md` finds no passage about the env
  names or the runner.

## Guardrails

- Edit only the owned docs.
- Write in the style of the docs (ASD-STE100).

## Commit

`docs: the mise tools declare the env names and the runner`
