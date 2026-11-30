# U4 — Docs

- **Read first:** `docs/design/mise.md`, `docs/design/tools.md` and
  `docs/design/cli.md`, the sections the edits name.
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

> D2, D3, D4, D6, D7, D8, D9 of `index.json`: the keys, their sides, their
> checks, the fallbacks, the texts and the read order.

## Edits

1. Run `/vwf:docs-sync` over the branch delta and apply its findings, plus
   each `DOCS FALSIFIED:` line of U1 and U2.
2. **`docs/design/tools.md`** — the top-level key table: rows for
   `env_names`, `main_env` and `[runner]`, with the side of each (D6). The
   env rules (:82-90): the names and the main env come from the catalog,
   with `dev`, `ci` and `dev` as the fallback while no tool declares them.
3. **`docs/design/mise.md`** — the envs (:19-21, :110-126), the dev-only
   sections (:206-213), the default `envs` of a mise tool (:386), the env
   algorithm (:408-431) and the own folders: they use the declared names,
   with the fallback.
4. **`docs/design/cli.md`** — the tool calls (:1278-1295): the commands come
   from `[runner]`, with the fallback; the `init` line (:295); the read
   order of the sync and the check (D9).
5. **`docs/design/mac.md`** — the mise check and the bootstrap step come
   from `[runner]` of the Mac `mise` tool; the mise check runs after the
   catalog opens (D9).
6. **`docs/design/bootstrap-config.md`** (:337-341) — `environments`: the
   names come from `env_names` and the necessary env and the default from
   `main_env`, with `dev`, `ci` and `dev` while no tool declares them (D8).
7. **`docs/design/repo.md`**, **`CLAUDE.md`** and **`README.md`** — only a
   passage that the change falsifies, if docs-sync finds one.

## Verification

- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all` are green.
- `grep -n "env_names\|main_env\|\[runner\]" docs/design/tools.md` finds
  each new key.

## Guardrails

- Edit only the owned docs. Describe the fallback as temporary: the catalog
  folder `2026-11-29-mise-keys-catalog` removes it.
- Write in the style of the docs (ASD-STE100).

## Commit

`docs: the mise keys of tools.toml`
