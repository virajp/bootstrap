# U2 — node: the skills list, the effect skill and the icons task

- **Read first:** `repo/tools/node/tools.toml`, `repo/tools/node/files/`,
  `repo/tools/git/tasks/release.py.tmpl`, `repo/tools/git/tools.toml`
  (`[tasks]`), and the sources of `effect` and of `icons.py`.
- **Lazy-load:** `repo/tools/git/scripts/check`,
  `repo/tools/mise/tasks/helpers.py`, CLAUDE.md ("Task scripts").

## Ruling

> D1: The user ruled: "I want only customisation to be retained in skills. For
> anything that can be retrieved from documentation must point to `context7` or
> respective documentation sites. Apply this policy across board so that we have
> leaner and more relevant skills". A skill keeps only: a choice of the owner, a
> tie to bootstrap (a task, a value, a seed, a file location) and a trap that
> comes from the setup of the owner. A fact that the docs of the product give is
> removed, also when it is useful, and a pointer to the docs replaces it: the
> Context7 library id, which the unit finds with resolve-library-id, and the URL
> of the docs. An item with no customisation gets only its pointer. No code
> example stays, except the shape of an own helper that no docs can give. The
> full old text stays at the tag stackgen-v9.0.0 of claude-plugins. All text is
> ASD-STE100.

> D2: [tools.node] skills, a list with the default [] and the choices of the
> shipped skills: only effect in this plan. Each file entry of the skill has
> when = ["claude.skills", "node.skills:effect"]. The typescript skill keeps its
> test of tsconfig.json, because node is in each repository as a dependency of
> linter. The user approved the opt-in list.

> D5: The entry p/{project}/icons.py has the same form with [tools.node] icons,
> default [], and the library _scripts/icons.py. It reads
> public/brand/favicon.svg of the project folder and writes public/favicon.ico
> (16, 32 and 48 pixels), public/apple-touch-icon.png (180, with square corners:
> each rx and ry of a <rect> becomes 0), public/icon-192.png and
> public/icon-512.png, as icons.py of stackgen does. It renders with npx --yes
> sharp-cli@6 of the node tool, so it needs no package manager of the
> repository. It makes the square source with the re module and the .ico file
> with the struct module, so png-to-ico is not used. The reputation check of
> sharp-cli 6.1.2 on 2026-12-23 gave warn: one maintainer and no provenance; no
> advisory. The tool runs on a developer machine only, on an own SVG file.

> D6: The check script of the tool (scripts/check of cloudflare and of node)
> stops the sync with code 2 and names the project and the names of
> [projects.*]. The engine only tests the names that exist, so without this
> check a wrong name gives no task and no message. The script also stops with
> code 2 when the repository has an own file at p/<project>/deploy.py or
> p/<project>/icons.py, or the same name without .py, or a folder
> p/<project>/deploy/ or p/<project>/icons/ with a _default file, with no Synced
> from bootstrap header: the user removes the own file or takes the project off
> the list. So the sync never writes over an own task. virajp.dev and
> claude-plugins have such own tasks, and keep them until their owner changes
> them. A task in a [tasks] table of the mise config is not examined.

> D9: The form of today (docs/design/tools.md, Skills): SKILL.md as a template
> with the two header lines in the frontmatter, references/conventions.md as a
> copy, and the seed references/local.md. conventions.md holds at most 25 lines.
> The source of SKILL.md has at most 60 lines, and for cloudflare also one
> pointer line for each service, and a reference file of a service at most 40.
> The frontmatter and the lines of the Synced from bootstrap header do not
> count.

## Edits

0. **Precondition.** Read `cli/VERSION`. It must be newer than `7.0.1`, and
   `git tag --list 'bootstrap@*'` must have a tag that contains the commits of
   `2026-12-23-pack-values-engine`. If not, change nothing and return a gap: the
   user must release the engine first.
1. **`repo/tools/node/tools.toml`** — `[defaults] skills = []`, `icons = []`,
   `[choices] skills`, the three entries of the `effect` skill, the library and
   the task of D5.
2. **`repo/tools/node/files/.claude/skills/effect/`** — the three files. These
   are
   customisation, so they stay: Effect is mandatory in an Effect codebase and
   never comes into another one; the import from the barrel `@/effect`; the one
   coded error class and its fields; `withSpan` on each public method and its
   name form; the log helpers; one `config.ts`; Effect runs at the edge only;
   the import from `@effect/vitest`; the placement rules of the shared package
   from `bundles/typescript-effect.md`. The rest is a pointer. From
   `bundles/typescript-effect-cli.md`, keep the rules of the owner for a CLI
   (stderr, the exit codes and `--json`) in 3 lines or less. The bundles of hono
   and temporal wait for plan 3. The skill starts with one line: in an Effect
   codebase, its rules win over the `typescript` skill on errors, on async code
   and
   on the import from the barrel.
3. **`repo/tools/node/tasks/`** — the template and the library of D5.
4. **`repo/tools/node/scripts/check`** — D6 for `icons`.

## Verification

- `mise x -- shellcheck repo/tools/node/scripts/check` is green.
- Run the library on a scratch SVG: `file` shows a PNG of each size, and an ICO
  with three images.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Do not change the `typescript` skill: plan 3 cuts it.

## Commit

`feat: select the effect skill and the icons task of a project`
