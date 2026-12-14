# U6 — Gates

## Ruling

> The fixed gates unit: it runs the generators of this plan, then the wave
> and plan gate lines, and reports each result. It bumps no version.

> D11: Stated at the gate, approved 2026-12-14. execution teams (the edit units
> and the wave reviewer can send messages to each other); model opus for each
> unit. Release level MINOR for bootstrap: new detect and check behaviour,
> nothing breaks for users. consent.merge true, end_all_run false. After
> landing: A1 the self-sync, A2 the archive of
> docs/plans/2026-12-13-project-tasks (its last gap G2 moves to this plan
> through gaps_of), A3 the archive of this folder only when it has no open gap.

> D12: Stated after the gate, from the folder template (the two fixed final
> units: docs, then gates, each in its own wave after the review). The gate
> showed the docs unit in wave 2 and no gates unit; the folder puts Docs U5 in
> wave 4 and Gates U6 in wave 5. U6 also owns the test expectations outside
> e2e/repo/detect/ that the new detect output changes (e2e/repo/selection/,
> e2e/repo/migrate/, e2e/repo/sync/); a break in another file is a QUESTION.

> D14: (10) K1 runs the worktree engine with --clone set to the worktree root,
> so it reads the new scripts. (11) The gate lines stay as written: mise run
> code:format --all, code:lint --all and code:precommit --all ran green through
> the plan 2026-12-13-project-tasks. (12) U6 also owns e2e/repo/commands/
> (catalog_test.go runs detect --add --yes --dry-run, json_test.go runs check
> --json).

> D15: User, 2026-12-14: '1a and 2a, your recommendations'. (1) Gap 1 (a): this
> repository tracks repo/tools/aube/files/aube-workspace.yaml and
> repo/tools/pnpm/files/pnpm-workspace.yaml, so detect here offers aube and pnpm
> with those folders and exits 1. This is accepted: no exclude list. K1 accepts
> exit 0 or 1 for detect; check must exit 0. (2) Gap 2 (a): when the root name
> (repo_name, else the basename of the root) is already the name of a project in
> another folder, the root gets the name root. When root is also in use, detect
> gives one warning that names the conflict, offers no root project, and tells
> the user to run bootstrap config set projects.<name>.folder . (with <name> a
> free name of their choice). In this repository [projects.bootstrap] has folder
> cli, so the root (the Go module of e2e/) is offered as root, with the link go.

> D16: (3) Under an old engine (no folders key), kotlin, android and java keep
> find -maxdepth 2 from the working folder, as apko, melange and docker do (D7
> (2), D13 (4)). With the new engine, the search one level below a Gradle build
> root reads the folders list, not find. (4) U6 also owns e2e/repo/config/ (its
> cases run check, which changes with D4).

> D17: Rulings review round 3, gaps 1 and 3-6 (fixed without a question). (1)
> D15 (1) is corrected by D13 (5): this repository also tracks
> repo/tools/aube/files/aube-workspace.yaml, so pnpm gives mismatch here; pnpm
> is not selected here, so it counts nothing. detect here offers aube with the
> folder repo/tools/aube/files and exits 1; K1 stays as written. (3) D13 (1) is
> corrected: the engine does not refuse a folder name with a line break.
> projects.Folders (cli/internal/projects/projects.go:167-185) splits git
> ls-files -z on NUL, the stdin JSON carries the name escaped, and jq_escapes
> it in the output. No new refusal. (4) D13 (8) wins over D5 (2): a folder that
> is a reader member of a workspace root that repo.toml declares or that this
> run offers is not offered as its own project, also when a script reports it in
> projects; it links through the reader as today. This agrees with D4 (3) (a
> member is covered by its workspace root) and with helpers.project_folders,
> which replaces a member with its workspace root. (5) D15 (2) 'in use' means
> the name of a project that repo.toml declares or that this run proposes for
> another folder. The other folder keeps its name; the root gets root, then the
> D15 (2) warning. (6) This plan also requires
> docs/plans/2026-12-13-engine-agnostic-catalog, because its U3 also owns
> docs/design/cli.md, docs/design/tools.md and CLAUDE.md. The priority becomes
> 50 (10 + 40), so the two plans never run at the same time.

## Edits

1. Run `mise x -- go test ./e2e/...` and change the expectations of
   `e2e/repo/selection/`, `e2e/repo/migrate/`, `e2e/repo/sync/`,
   `e2e/repo/commands/` and `e2e/repo/config/` that the
   new detect output changes. A break in any other file is a QUESTION.
2. Run each wave and plan gate line of `index.json`; report each result.

## Verification

- `mise x -- mise run code:lint --all` (the wave gate) and each plan gate line
  pass.

## Guardrails

- Bump no version; do not edit `cli/VERSION` (the release workflow writes it).

## Commit

`test: the e2e expectations of the detect contract`
