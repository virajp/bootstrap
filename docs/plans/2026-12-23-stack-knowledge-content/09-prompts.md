# U9 — The vwf section, the migration prompt and the handoff prompt

- **Read first:** `docs/sync/vwf.md`, `docs/sync/index.md`,
  `docs/memory/gaps/2026-11-28-stackgen-tool-knowledge-moves-parked.md`, the
  final `repo/packs.toml`, and the lockfile format of stackgen
  (`plugins/stackgen/skills/stackgen-sync/` at `stackgen-v9.0.0`).

## Ruling

> D7: The user agreed that vwf reads bootstrap directly, with no payload. Menu:
> bootstrap catalog --json, the packs with labels, and packs of describe --json
> for the own packs. Compose: bootstrap config set packs.<name> '<JSON>'. Land:
> bootstrap add pack <name>. Conventions: .claude/skills/<skill>/SKILL.md, and
> for cloudflare, gcloud and firebase also references/<service>.md for each
> service of the pack that has the file; without it, the pointer in SKILL.md is
> enough. Update: mise run setup:configs. Remove: bootstrap remove tool, or
> config set with the shorter list. Project tasks: config set
> tools.cloudflare.deploy and tools.node.icons. A product that bootstrap does
> not know: the generator of vwf writes the skill, and the repository owns it.
> vwf keeps the pin of each project in its own config.

> D8: With a prompt, docs/sync/stackgen.md, that a user runs one time in each
> repository after the release of the new vwf. The steps, in this order: (1)
> Read .claude/stackgen/lock.yaml, and map each row to a tool, a skill or a
> service. (2) Compare each recorded file with its hash, before any sync. When a
> sync already wrote over a copy, compare the last version of the file before
> that sync, from git. Show the user each different file, and move an own rule
> to references/local.md only with a yes of the user. (3) Delete each recorded
> file below .claude/, except a row with source: generated (step 6): an
> unchanged one at once, and a different one after the user answered for its
> rules, with a yes or a no. git has the old text. A file outside .claude/, for
> example wrangler.jsonc, renovate.json or a task p/<project>/deploy.py, is not
> deleted: it stays as a file of the repository, and the report lists it. (4)
> Convert each own bundle of .claude/stackgen/bundles/ to an own pack when each
> of its parts has a row in the table, else show it to the user. (5) Select the
> tools and the values, commit on the work branch, then run mise run
> setup:configs, which needs a clean tree, and commit again. (6) A generated
> skill at a path that bootstrap now ships is handled as a different file: the
> bootstrap skill replaces it after step 2. Each other generated skill stays,
> and /vwf:setup of the new vwf takes over its record. (7) Remove
> .claude/stackgen/ last. MCP servers, settings keys and the local plugin that
> the lockfile names stay in place, and the report lists them. The work lands as
> one merge of one branch. A row whose source is not a pack or a bundle of
> stackgen-v9.0.0 (the retired tool/*, pack/language/* and similar sources) has
> no own row in the table: step 3 or the sync handles its files.

> D9: This plan does not edit claude-plugins. The file
> docs/memory/gaps/2026-12-23-claude-plugins-retire-stackgen-parked.md tells a
> session there what to do, as a parked record, because docs/prompts/ is in
> .gitignore and docs/memory/ is not: vwf reads bootstrap (D7); the generator,
> stackgen-skill-reviewer and stackgen-reputation, the ten neutral contracts,
> and ux-gate with web-ui and its copies for compose, swiftui and flutter go to
> vwf; the menu, template and sync skills, the packs and the bundles go away;
> the plugin stackgen retires; the open points of the parked record of
> 2026-11-28 are included. It gives the places outside plugins/stackgen that
> name these things, from the section Facts of index.md, as a start: the session
> there must search for each name itself. It also tells vwf that /vwf:setup must
> take over the record of a generated skill from .claude/stackgen/lock.yaml.

## Edits

1. **`docs/sync/vwf.md`** — a section "The stack of a project" with the commands
   of
   D7, one example of the JSON of a pack, and the table from the old pin names
   to
   the new ones. `bun` gives `pnpm-workspace`; a pack that D5 leaves out gives
   "no
   pack, remove the pin". Remove the text that makes stackgen an owner.
2. **`docs/sync/stackgen.md`** — the prompt of D8: the precondition (the new vwf
   is
   installed, the tree is clean), the table from each `source` of a lockfile row
   to a tool and a value, the steps, and the check at the end
   (`bootstrap check`, no lockfile, no file with the stackgen header). A row of
   a
   dropped skill gives "delete, no replacement".
3. **`docs/memory/gaps/2026-12-23-claude-plugins-retire-stackgen-parked.md`** —
   the prompt of
   D9.

## Verification

- Each of the 52 packs and the 62 bundles has a row in a table of
  `docs/sync/stackgen.md`.
- Do a dry read of `docs/sync/stackgen.md` against one local lockfile, with no
  write to that repository: each row has a result.
- `mise x -- mise run code:lint --all` is green.

## Guardrails

- Do not edit claude-plugins or a consumer.

## Commit

`docs: tell vwf, the consumers and claude-plugins how stackgen retires`
