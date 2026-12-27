GAP 2026-12-23 ★5 | repo:claude-plugins, plugin:stackgen, plugin:vwf,
plan:2026-12-23-stack-knowledge-content | the stackgen plugin retires: vwf
reads bootstrap directly, and the generator, the reviewer, the reputation
check, the neutral contracts and ux-gate go to vwf | parked: a change plan in
claude-plugins after plan 2026-12-23-stack-knowledge-content lands

**Source** The rulings D7 and D9 of the plan
`docs/plans/2026-12-23-stack-knowledge-content` of bootstrap, and the record
`docs/memory/decisions/2026-12-23-bootstrap-owns-stack-knowledge.md`. This
plan does not edit claude-plugins. This record is the prompt for a session in
claude-plugins (`$HOME/Projects/github.com/virajp/claude-plugins`).

## What bootstrap owns now

- Each skill of the 52 stackgen packs of `stackgen-v9.0.0` is a skill of a
  bootstrap tool, in `.claude/skills/<skill>/` of a consumer, with only the
  customisation of the owner and a pointer to the docs for the rest.
- Each of the 62 bundles has a pack in `repo/packs.toml` of bootstrap, with
  `labels` from the frontmatter of the bundle. `bun` has no pack of its own:
  `workspace-pnpm` replaces it. Many packs have a new name, by one convention
  (`docs/memory/decisions/2026-12-27-pack-names.md`): the table of the bundles
  in `docs/sync/stackgen.md` gives the pack of each bundle. Seven packs have no
  bundle.
- A repository that stackgen shaped moves with the prompt
  `docs/sync/stackgen.md` of bootstrap, after the release of the new vwf.

## What the change plan in claude-plugins does

1. **vwf reads bootstrap directly (D7), with no payload and no template
   file.** The commands are in "The stack of a project" of
   `docs/sync/vwf.md` of bootstrap:
   - Menu: `bootstrap catalog --json` (the packs with `labels`), and `packs`
     of `bootstrap describe --json` for the own packs of the repository.
   - Compose: `bootstrap config set packs.<name> '<JSON>'`.
   - Land: `bootstrap add pack <name> --project <project>`. `--project` is
     mandatory. In an instruction for `docs/sync/vwf.md`, vwf gives the line
     `project: <name>[, <name>]` directly after the `reason:` line of an `add`
     with a pack, and the list `packs` of `[projects.<name>]` in an init block.
     One message can cause only one `add pack` command.
   - Conventions: `.claude/skills/<skill>/SKILL.md`, and for `cloudflare`,
     `gcloud` and `firebase` also `references/<service>.md` for each service
     of the pack that has the file; without the file, the pointer in
     `SKILL.md` is enough.
   - Update: `mise run setup:configs`.
   - Remove: `bootstrap remove tool`, or `bootstrap config set` with the
     shorter list.
   - Project tasks: `bootstrap config set tools.cloudflare.deploy` and
     `tools.node.icons`.
   - A product that bootstrap does not know: the generator of vwf writes the
     skill, and the repository owns it.
   - vwf keeps no stack pin of its own (D19 of the plan, which replaces the
     pin line of D7). The stack of a project is only in the config of
     bootstrap: the packs of the project, the selected tools, their values
     (`skills`, `services`, `projects`) and the own packs, which vwf reads with
     `bootstrap describe --json` and `bootstrap config get`. Remove the stack
     pins from the schema of `.config/vwf.yaml` (`stacks: [stackgen]`,
     `stack.template`, `stack.services`, `stack.deploy`, `cicd`, `stylesheet`
     and the like) and from each skill that reads or writes them. The prompt
     `docs/sync/stackgen.md` removes the old pins of a consumer. The table of
     the bundles in `docs/sync/stackgen.md` maps an old pin to its pack.
   - Dependency: vwf needs the packs of each project for their labels
     (`platforms`, `axis`, `kind`, `artifact`, `os`). The value exists: the
     list `packs` of `[projects.<name>]` in `repo.toml`, which
     `bootstrap add pack --project` writes (the plan
     `docs/plans/2026-12-27-project-packs`, and
     `docs/memory/decisions/2026-12-27-project-packs.md`). vwf needs the first
     engine release that has it, 8.0.0: an older engine refuses `--project` and
     the key `packs` with code 2.
2. **These go to vwf:** the generator
   (`skills/stackgen-stack-template/references/generator.md`), the agent
   `stackgen-skill-reviewer`, the skill `stackgen-reputation` (with
   `references/signals.md` and `references/sources.md`), the ten neutral
   contracts of `assets/contracts/` (`audit`, `datastore`, `identity`,
   `local-stack`, `object-storage`, `observability`, `orchestration`,
   `release-trigger`, `secrets` and `web-head`), and `ux-gate` with the pack
   `framework/web-ui` and its copies in the packs `compose`, `swiftui` and
   `flutter`.
3. **These go away:** the skills `stackgen-stack-menu`,
   `stackgen-stack-template` (except the generator of item 2) and
   `stackgen-sync`, the packs and the bundles of `plugins/stackgen/stacks/`,
   and the assets that only they use.
4. **The plugin stackgen retires:** remove it from
   `.claude-plugin/marketplace.json`, its release tasks and its checks.
5. **`/vwf:setup` takes over the record of a generated skill** from
   `.claude/stackgen/lock.yaml`: each row with `source: generated` that the
   prompt `docs/sync/stackgen.md` keeps. The prompt runs `/vwf:setup` before
   it removes `.claude/stackgen/`.
6. **The points of the record of 2026-11-28, now resolved into this one**
   (`docs/memory/gaps/2026-11-28-stackgen-tool-knowledge-moves-resolved.md` of
   bootstrap). Examine each one at `develop`: do it, or close it because this
   retirement makes it void.
   - stackgen stops landing tool knowledge: the folder `tools/<slug>/`, the
     pnpm hook, its test task, its pre-commit hook and its CI step.
   - The materializer reads the conventions of a tool from the
     `references/conventions.md` of the consumer.
   - The one-time conversion of `stackgen-sync` for a row
     `tool/<slug>@<v>`.
   - Replace the line "The repo's mise skill, .claude/skills/mise/, lists every
     task." with a pointer to the bootstrap section of the repo `CLAUDE.md`,
     and fix the record
     `docs/memory/decisions/2026-11-26-mise-skill-is-bootstraps.md`.

## The places outside `plugins/stackgen` to start from

The survey of 2026-12-23 found these places at `develop` (`d75ec4f9`). They
are a start only: search for each name of items 2 to 5 yourself, because the
list is not complete.

- Contract and vwf: `plugins/vwf/assets/` (`stack-adapter.md`,
  `bootstrap-contract.md`, `harness.md`, `stack-vocabulary.md`,
  `vwf-config.md`, `execute-stages.md`),
  `plugins/vwf/agents/execute-ux-reviewer.md`,
  `plugins/vwf/skills/architecture/` (`SKILL.md`,
  `references/stack-menu.md`, `references/derive-from-product.md`),
  `plugins/vwf/skills/setup/references/materialize.md`,
  `plugins/vwf/skills/doctor/references/stack-checks.md`,
  `plugins/vwf/.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`.
- Code: `scripts/src/check.ts` (lines 1009 and 1050),
  `scripts/src/inventory.ts`, their tests,
  `.config/mise/tasks/p/plugins/inventory.py`,
  `.config/pre-commit-config.yaml`,
  `.config/mise/tasks/release/stackgen/{local,production}.py`.
- Docs: `readme.md:349`, `.claude/docs/repo-shape.md`, `.claude/skills/`
  (`plugin-authoring`, `skill-kit`, `stackgen-plugin`, `vwf-plugin`), and in
  `site/src/content/docs/`: `plugins/stackgen.md`, `plugins/vwf.md`,
  `how-to/operate/choosing-your-stack.md`, `how-to/greenfield/*.md`,
  `how-to/brownfield/onboard-existing-codebase.md` and
  `how-to/brownfield/migrate-old-vwf-repo.md`.

Order: after plan `2026-12-23-stack-knowledge-content` lands on `main` of
bootstrap, so the packs, the skills and `docs/sync/vwf.md` are final. The new
vwf releases before a consumer runs `docs/sync/stackgen.md`.
