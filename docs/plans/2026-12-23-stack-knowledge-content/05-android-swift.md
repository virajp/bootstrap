# U5 — android and swift

- **Read first:** `docs/memory/decisions/2026-12-23-lean-skill-samples.md`, the
  three sample skills in `repo/tools/{node,flutter,cloudflare}/`, and the packs
  of U5, and the `swift` skill of today.

## Ruling

> D1: The user ruled: "I want only customisation to be retained in skills. For
> anything that can be retrieved from documentation must point to `context7` or
> respective documentation sites. Apply this policy across board so that we have
> leaner and more relevant skills". A skill keeps only: a choice of the owner, a
> tie to bootstrap (a task, a value, a seed, a file location) and a trap that
> comes from the setup of the owner. A pointer (the Context7 library id, which
> the unit finds with resolve-library-id, and the URL of the docs) replaces each
> other text. An item with no customisation gets no skill and no reference file.
> The size limits are 60 lines for the source of SKILL.md (the rendered file can
> be longer by one line for each selected service), 25 for
> references/conventions.md and 40 for a reference file. The three sample skills
> of plan 2 (effect, flutter, cloudflare with d1) and the record of their review
> are the model. All text is ASD-STE100.

> D2: The packs, the conventions.md files and the text below the frontmatter of
> the bundles, all at stackgen-v9.0.0. Text of a bundle goes to the skill of the
> product that it is about. For the parts with no pack (hono, react, refine,
> turbo, npm-registry, pulumi and the framework temporal), the bundles are the
> first source. The skills that the generator wrote in the local repositories
> linter, backend and devops are only a second source: a unit copies nothing
> from them, and lists in its report each rule there that looks like
> customisation. The unit writes each such rule in its report file as CANDIDATE:
> <skill>: <rule>, and the user decides later. The report file of a unit is
> docs/plans/2026-12-23-stack-knowledge-content/report-<unit id>.md, for example
> report-u2.md; the unit owns it, it lands with the unit, and it goes to the
> archive with the folder. The bundles kotlin-library, pnpm-workspace and
> typescript-parseargs-cli belong to U1, and swift-package to U5. A rule about
> Effect in a bundle of U2 goes to the effect skill. The Effect rules of
> typescript-cloudflare-agents go to references/agents.md (U3), and those of
> typescript-effect-temporal to the temporal skill (U7), because they are about
> that product. The text of claude-code-plugin is dropped, because the docs of
> Claude Code give it.

> D3: node: more items of skills, one skill for each. cloudflare: a reference
> file for each service with customisation; the list services has all of them
> already. gcloud: one skill gcloud, with services cloud-run, cloud-sql and gke.
> firebase: one skill firebase, with services auth, firestore, messaging and
> storage. android: one skill android with a file test of the Gradle files, and
> compose as [tools.android] skills = ["compose"]. swift: swiftui as
> [tools.swift] skills = ["swiftui"]. fnox: one skill fnox. github: one skill
> github-actions, with the file test .github/workflows. pulumi: one skill
> pulumi. Each list has the default [] and [choices]. Each entry also has the
> condition claude.skills.

> D5: For a skill of its own: the tool does not ship it, its name is not a
> choice, and no pack names it. For a service of cloudflare, gcloud or firebase:
> only its reference file is absent; the choice, the pointer in SKILL.md and the
> pack stay. A pack that loses its one skill keeps the tool with {}, because the
> tool and the labels still have a use; only a pack with no member goes away.
> The unit writes it in its report file as NO SKILL: <name>. For a tool of the
> category skills, the tool folder also goes away, so its pack has no member and
> U8 leaves it out with a line in its report file. Each of the eight skills of
> today stays: the survey read them, and each has choices of the owner. So no
> consumer loses a skill, and no migration script changes.

> D12: No. The user ruled on 2026-10-08 (backlog item B94 of claude-plugins):
> remove the golden image process from the Flutter and SwiftUI packs. On
> 2026-12-23 the user ruled that this also covers Compose. So flutter, swiftui
> and compose have no golden rule. The gates and the tasks test:golden of the
> tools do not change in this plan.

## Edits

0. **Precondition.** Read
   `docs/memory/decisions/2026-12-23-lean-skill-samples.md`.
   If it does not exist, or has no line `Accepted: yes`, change
   nothing and return a gap. Its remarks win over D1 where they are different.
1. **`repo/tools/android/`** — the skill `android`, and `compose` by the list.
2. **`repo/tools/swift/`** — the cut of the skill `swift`, and `swiftui` by the
   list.

## Verification

- `BOOTSTRAP_CLONE=$PWD mise x -- bootstrap catalog --json` exits 0.
- `wc -l` of each skill file is inside the limits of D1.
- The report file of the unit lists each source file with its result: kept
  lines,
  a pointer, or `NO SKILL`.
- `mise x -- mise run code:format --all` is green.

## Commit

`feat: add the android, compose and swiftui skills`
