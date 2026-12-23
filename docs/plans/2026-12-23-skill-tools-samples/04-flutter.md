# U4 — flutter: the flutter skill

- **Read first:** `repo/tools/flutter/tools.toml`, the skill `typescript` of
  `repo/tools/node/files/`, `bundles/dart-flutter.md` and each file of
  `app-framework/flutter` except `ux-gate`.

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

> D8: One skill, flutter, for each repository with a pubspec.yaml
> (requires_found) and claude.skills: the tool is selected only in a Flutter
> repository, so no list is necessary. The knowledge of flutter-ios and
> flutter-android of stackgen goes into this skill when it is customisation.
> ux-gate of the flutter pack does not come: it goes to vwf. A repository with
> an own copy of stackgen at the path of a new skill (95octane has cloudflare,
> effect and flutter) gets the skill of bootstrap at its next sync. This is
> accepted: git has the old text, and the migration prompt of plan 3 reads it
> from there and removes the old reference files.

> D13: No. The user ruled on 2026-10-08 (backlog item B94 of claude-plugins):
> remove the golden image process. The flutter skill has no golden rule. The
> dispatcher test:golden of the mise tool does not change.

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
1. **`repo/tools/flutter/files/.claude/skills/flutter/`** — the three files.
   Look
   for customisation in the pick of the state library, the project layout, the
   flavours, the signing and the test layout. The 14 files of `integrations/`
   are mostly docs of a package: keep one line for a package only when the owner
   chose it or uses it in a special way.
2. **`repo/tools/flutter/tools.toml`** — the three entries of D8.

## Verification

- The commit body lists each source file with its result: kept lines, or a
  pointer.
- `mise x -- mise run code:format --all` is green.

## Commit

`feat: add the flutter skill`
