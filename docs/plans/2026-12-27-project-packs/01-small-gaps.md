# U1 — The four small gaps

- **Read first:** each owned file.
- **Lazy-load:** `repo/tools/gcloud/files/.claude/skills/gcloud/SKILL.md.tmpl`
  (the model of the dict), and the `references/` files of the `cloudflare`
  skill.

## Ruling

> D13: As those of gcloud and firebase: one dict in SKILL.md.tmpl with one
> entry for each choice of services: read `references/<service>.md`, then
> <URL> (Context7 `<id>`). The URL and the id come unchanged from the line
> "The docs:" of the reference file of the service.

> D14: teams, the default. The units of wave 1 own different paths.

## Edits

1. **`repo/tools/cloudflare/files/.claude/skills/cloudflare/SKILL.md.tmpl`**
   (G1) — add the dict `$docs` after the frontmatter, as in `gcloud`, with one
   entry for each of the 23 choices of `services`. The line of a service
   becomes ``- `<service>`: <the entry of $docs>``.
2. **`repo/tools/cloudflare/tools.toml:11`** (G2) — fold the comment lines at
   80 characters. Fold the comment of line 44 (81 characters) too.
3. **`repo/tools/node/tools.toml:209` and `:328`** (G3) — fold the two comment
   lines at 80 characters. Change no other long line: they hold values.
4. **`e2e/repo/files/skills_test.go`** — in the case of the selected services,
   examine that the line of `d1` has `references/d1.md`, its URL and its
   Context7 id. Add one case that selects all the choices of `services`, and
   examine that each has a line with `https://`.
5. **`e2e/repo/commands/catalog_test.go:88`** (G4) — make the check of "no
   label" tight: the log has `"base":{},"claude-code-plugin":` in place of
   `"labels":{` and `,"base":{},`.

## Verification

- `mise x -- go test ./e2e/repo/files/ -run TestValueSkills` is green.
- `mise x -- go test ./e2e/repo/commands/ -run Catalog` is green.
- No comment line of the two `tools.toml` files has more than 80 characters.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- Do not touch `cli/`.
- Do not edit a doc.

## Commit

`fix: close the small gaps of the stack skills`
