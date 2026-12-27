DECISION 2026-12-27 ★4 | repo:bootstrap, repo/packs.toml, plugin:vwf | each
stack pack has a name by one convention, `<tool>[-<type>] (<tech>)`; 25 packs
get a new name and 7 packs are new | alt rejected: the names of the stackgen
bundles, an alias for each old name

# The names of the packs

The user ruled this in the plan interview of
`docs/plans/2026-12-27-project-packs` on 2026-12-27. The tables of the names are
in `08-pack-names.md` of that plan folder.

- **The convention (D17).** The shown name is `<tool>[-<type>] (<tech>)`, and it
  is the label `title`. The command name is the shown name with ` (` changed to
  `-` and `)` removed: `go-cli (bubbletea)` is `go-cli-bubbletea`. The reason: a
  pack name cannot have a space, and the old names had many forms, for example
  the technology first or the language first. The convention is not for `base`,
  the Mac packs and the own packs of a repository. `CLAUDE.md` ("The name of a
  pack") states it, and `TestPackNames` refuses a pack that does not follow it.
- **The names (D16).** The user approved each name: 25 packs get a new name, 36
  keep theirs and 7 are new, so there are 68 stack packs. The old names go, with
  no alias: `add pack` with an old name is code 3. No migration step is
  necessary, because no released engine records a pack, and on 2026-12-27 no
  repository of the user had an own pack that nests one. A later rename needs a
  migration step (D5 of `2026-12-27-project-packs.md`).
- **Flutter (D18).** The user: "Flutter is always written in dart so name it
  flutter (mobile), so that there's scope to add more packs like flutter
  (desktop) and flutter (site)". Thus `dart-flutter` is `flutter-mobile`, with
  the platforms `mobile`, `tablet` and `auto`. The platform `desktop` left its
  labels, because the later pack `flutter (desktop)` has it. The packs
  `flutter (desktop)` and `flutter (site)` do not exist yet.
