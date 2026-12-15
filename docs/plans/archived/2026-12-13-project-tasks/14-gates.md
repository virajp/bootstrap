# U14 — Gates

## Ruling

> The fixed gates unit: it runs the generators of this plan, then the wave
> and plan gate lines, and reports each result. It bumps no version.

> D15: One review unit U12 over U1 to U11 (runnable code; /code-review and
> /security-review). Execution teams; model opus. Release level MINOR for
> bootstrap (engine change); after the landing the self-sync, then the user
> cuts the engine release by hand. requires the plan
> 2026-12-12-workspace-readers (the readers and their helpers). backlog B21:
> this plan finishes it.

> D17: (a) G3: go never collapses a module into a go.work root in the tasks:
> each go module (each go.mod folder) is its own run folder, and the go tasks
> do not call the reader. The go reader serves the links of detect and check
> only. (b) G4: `project_folders` gives the reader the declared folders plus
> each of their parent folders up to and with the root, so a declared member
> whose workspace root is not declared still collapses. (c) G5: a file-list
> gate (dart, ruff, pyrefly, detekt, ktlint, swiftlint, swift-format) skips a
> file outside each run folder of its tool, as the gates of a module do. (d)
> G6: a setup:deps task prints one `print_header`, "Installing the <Language>
> dependencies ...", or with --upgrade "Upgrading the <Language> dependencies
> ..."; each run folder is a `print_subheader` "in <folder> ..." (the root as
> "in the root ..."), and the report of that folder is a second subheader
> "Checking for outdated <Language> dependencies in <folder> ...". This
> follows rule 2 of Task output; D9 (2) is read this way. (e) G7:
> `project_folders(tool`, names, reader=None) takes a tuple of manifest names;
> a name with `*` matches a file or folder name of the folder (for
> `*.xcodeproj`). kotlin and android use ("settings.gradle.kts",
> "settings.gradle", "gradlew"); a Gradle run folder must have an executable
> gradlew, else one `print_warn` line and the folder is skipped. (f) G8:
> android keeps the android/ folder of a Flutter project as a run folder for
> its lint, tests and SDK setup, as today; only kotlin setup skips a build
> root inside a Flutter project (as today, because flutter setup runs that
> Gradle). swift setup skips the ios/ of a Flutter project (flutter setup runs
> pod install). (g) G9: swift uses the names ("Package.swift",
> "`*.xcodeproj`", "`*.xcworkspace`") in each run folder, with the fallback of
> D16 and with a projects list. (h) G10: swift keeps the deletion of the Xcode
> Package.resolved on --upgrade, with its restore on failure: xcodebuild has
> no update command, and the new file stays within the ranges; this is the one
> exception to "never deletes a lockfile" of D4. (i) G11: when code:sec fails,
> setup keeps its exit code, still runs the members, and exits with that code
> at the end (the largest code when a member also fails). (j) G12: detect and
> check run the reader of each catalog tool that has `workspace_reader`,
> selected or not, so an adoption still proposes the members. (k) G13: a tool
> with no reader keeps the evidence-name link of today; the reader output
> replaces it only for a tool with a reader. node links like pnpm or aube
> through the evidence of its package.json in each member folder, as today.
> (l) G14: aube: U4 examines aube install --help; if aube has no
> --frozen-lockfile with --lockfile-only, U4 returns a QUESTION. (m) G15: U2
> deletes the allow entries of `cli/internal/source/notools_test.go` that the
> removed Go reader needed; U13 closes
> docs/memory/gaps/2026-12-13-notools-b21-allow-entries-parked.md. (n) G16: U3
> also owns `e2e/repo/commands/tasks_test.go` and changes TestSetupUpgrade.
> (o) G17: U4 also owns `e2e/repo/selection/selection_test.go` and removes the
> audit value from its expectation. (p) G18: U14 also owns
> `e2e/repo/detect/selection_test.go` and `e2e/repo/config/config_test.go`,
> and updates the expectations that the `requires_found` additions of wave 2
> change. (q) G19: U6 rewrites the deps line of
> repo/tools/flutter/tools.toml:21 for D4.

> D20: (a) G3: git:worktree:setup runs code:sec after each of its other steps,
> and prints "Worktree ready!" only when its exit code is 0, as D18 (a). (b) G4:
> U8 also owns `e2e/repo/files/claude_test.go` (gradleKotlinLines) for D18 (l);
> U2 does not own e2e/repo/files/. (c) G5: the verification of U2 excludes the
> tests that U14 updates (the TOML golden of cli/internal/source and
> `e2e/repo/config/config_test.go`); U14 runs them green. (d) G6: a declared
> project whose folder holds no manifest name of the tool gives one `print_warn`
> line in the task and is skipped. (e) G7: for kotlin and android, a declared
> project that is a Flutter project also gives its android/ folder as a Gradle
> candidate. (f) G8: swift uses the names `("Package.swift", "*.xcodeproj")`;
> `*.xcworkspace` is not a name, and no folder inside a .xcodeproj or
> .xcworkspace bundle is a candidate. (g) G10, G11: the D12 (6) warning uses the
> manifest names that the tasks of the tool pass to `project_folders` (and for
> android the AndroidManifest.xml rule of D18 g), not every `requires_found`
> name. (h) G13: for a tool that is not selected, the engine passes "tool" as
> its name and "values" as {}. (i) G14: Manifests and marker of projects.go go
> too. (j) G15: the harness of U1 creates a fake command for each name that the
> caller gives. (k) G16: the decisions doc of U13 records D19 and D20 too.

## Edits

1. In `cli/`: `UPDATE_GOLDEN=1 mise x -- go test ./internal/source
   ./internal/misegen`,
   and keep the result. A changed line that no `tools.toml` change of this
   plan explains is a QUESTION.
2. Update the expectations of `e2e/repo/detect/selection_test.go` and
   `e2e/repo/config/config_test.go` that the `requires_found` additions of
   wave 2 change (D17 p), and the TOML golden of `cli/internal/source` that U2
   leaves (D20 c).
3. Run each wave and plan gate line of `index.json`; report each result.

## Guardrails

- Bump no version; do not edit `cli/VERSION` (the release workflow writes it).

## Commit

`test: regenerate the golden files for the project tasks`
