# U5 — The three sample packs and the tests

- **Read first:** `repo/packs.toml`, the three bundle files at
  `stackgen-v9.0.0`, `e2e/repo/files/claude_test.go`,
  `e2e/repo/commands/release_test.go`, `e2e/repo/selection/selection_test.go`.

## Ruling

> D4: The user keeps the names p:<project>:<task>. The entry
> p/{project}/deploy.py has mode = "template", each = "projects.{project}" and
> when = ["cloudflare.deploy:{project}"]; [tools.cloudflare] deploy is a list
> with the default []. The file calls main(project, folder) of the library
> _scripts/cloudflare.py. The library uses cf, not wrangler, because the tool
> installs npm:cf. It first stops with code 1 when the folder of the project has
> no cloudflare.config.ts, and names cf migrate: cf reads only
> cloudflare.config.ts, and the Cloudflare docs tell a user with a wrangler
> config to run cf migrate before cf deploy. The docs differ about what cf
> deploy does before that (a stop, or a new config for the wrong Worker), so the
> task never calls it there. Then it runs, with helpers.run_tool in the folder,
> env NODE_ENV=production cf deploy: mise x sets the env of the mise config
> again, and the global config of the owner sets development, so the value must
> be set inside mise x. The libraries ship with their tool in each repository,
> as `_scripts/release.py` does. The flags --mode <mode> and --dry-run go to cf
> unchanged; there is no list of modes in bootstrap. cf builds the project
> itself and reports a missing credential itself. No wrangler.jsonc and no
> cloudflare.config.ts is shipped.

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

> D10: typescript-effect (node = { skills = ["effect"] }, pnpm = {}),
> cloudflare-d1 (cloudflare = { services = ["d1"] }) and dart-flutter (flutter =
> {}). labels takes title (the name of the bundle), axis, kind, platforms,
> artifact, default and os from the frontmatter of the bundle file at
> stackgen-v9.0.0, each only when the bundle has it, unchanged. description is
> one sentence for a user. A pack holds no other text. A repository with aube
> uses add pack typescript-effect --exclude pnpm; the docs of the pack say so.

## Edits

1. **`repo/packs.toml`** — the three packs of D10.
2. **`e2e/repo/files/`** — the `effect`, `flutter` and `cloudflare` skills come
   and
   go with their values; `SKILL.md` of `cloudflare` names only the selected
   services; `skills = ["efect"]` stops with code 2.
3. **`e2e/repo/selection/`** — `add pack typescript-effect`, then
   `add pack cloudflare-d1`, on a repository that has `node` already.
4. **`e2e/repo/commands/`, `e2e/repo/tasks/`** — two projects in `deploy` give
   `p:<project>:deploy` for each, with the folder of each; a wrong name and an
   own
   task file each stop the sync; the deploy task with a fake `cf`, and the icons
   task with a fake `npx`
   that writes a small PNG.
5. **`e2e/repo/detect/`** — `cloudflare.config.ts` gives `match` for
   `cloudflare`.

## Verification

- `mise x -- go test ./e2e/repo/files/ ./e2e/repo/selection/
  ./e2e/repo/commands/ ./e2e/repo/tasks/ ./e2e/repo/detect/` is green.
- `mise x -- mise run code:format --all` is green.

## Commit

`feat: add the first three stack packs`
