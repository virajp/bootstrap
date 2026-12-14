# U1 — The catalog parts that the current engine accepts

- **Read first:** every owned file, top to bottom, before editing.
- **Lazy-load:** `cli/internal/schema/schema.go` (`branchRules`,
  `versionFileOK`, `releaseRules`: the rules that move or loosen);
  `repo/tools/git/tasks/release.py` (`read_version`); the commit template
  `repo/tools/git/files/.config/git-conventional-commits.yaml.tmpl` (how a
  template reads a key of `repo.toml` at the top level, `.commits.scopes`);
  `cli/internal/source/check.go` (`macosRules`: only the Mac side refuses an
  unknown top-level key).

## Ruling

> D4: "Yes, engine checks the path, git check script the form". The engine
> accepts a version of [release.<project>.<kind>] that is "tag" or a relative
> path in the project folder with no empty, . or .. part.
> repo/tools/git/scripts/check refuses a version file that is not a .json
> file or a Cargo.toml (the forms of today), with a message that names the
> two forms.

> D5: compat goes completely: its git outputs (commit_scopes, branch,
> merge_model, direct_commit) have no reader, and setup-worktree.py.tmpl
> reads .worktree.files of repo.toml (as the commit template reads
> .commits.scopes) instead of .config.worktree_files.

> D4 (more): The check script also refuses a path whose last part is only
> .json (for example sub/.json), as the engine does today.

> D6: The repo git tool gets the top-level key core_branch_candidates =
> ["main", "develop"]. [...] The two rules of branchRules that name branches
> ('main direct-commit needs develop direct-commit', 'default_branch main
> with develop needs merge_from or merge_never on main') move into
> repo/tools/git/scripts/check. [...] The current engine ignores an unknown
> top-level key on the repo side (only macosRules refuses one), so U1 adds
> the key in this folder; keep K2 proves it.

> D12: The catalog changes that the released engine accepts (the git check
> script, core_branch_candidates, the worktree template) land in this
> folder, before the engine units.

## Edits

1. **`repo/tools/mise/tasks/setup-worktree.py.tmpl`** — read the list of
   files from `.worktree.files` (the `[worktree]` table of `repo.toml`, at
   the top level of the template context) in place of
   `.config.worktree_files`. Keep the behaviour: no key or an empty list
   gives the same output as today.
2. **`repo/tools/git/scripts/check`** — add three checks, in the style and
   output form of the checks that the script has today:
   - If `[branches.main]` has `landing = "direct-commit"` and `develop` is a
     core branch, `[branches.develop]` must also be `direct-commit`.
   - If `default_branch` is `main` and `develop` is a core branch,
     `[branches.main]` needs `merge_from` or `merge_never`.
   - Each `version` of `[release.<project>.<kind>]` that is not `"tag"` must
     end in `.json` with a name before it in its last part (`.json` and
     `sub/.json` are refused), or be `Cargo.toml` or end in `/Cargo.toml`. The
     message names the two forms, as the engine message of
     `versionFileOK` does today.
     Take the messages from the engine rules of today, so a consumer sees the
     same text.
3. **`repo/tools/git/tools.toml`** — add the top-level key
   `core_branch_candidates = ["main", "develop"]`, near the other top-level
   keys.

## Verification

- Run `repo/tools/git/scripts/check` by hand for each of the three new
  checks, one failing and one passing values folder each: the script reads
  its values through `bootstrap config get`, so run it in a scratch git
  repository with `.config/bootstrap/repo.toml`, with `BOOTSTRAP_BIN` set to
  the installed engine (`mise x -- which bootstrap`). Report the six results
  in `DECIDED:`. U2 adds the e2e cases, because
  until U2 the engine rules stop a run before the script runs.
- `mise x -- go test ./e2e/repo/migrate/ -run 'TestBranches|TestCommits'` is
  green.
- `mise x -- go test ./e2e/repo/tasks/ ./e2e/repo/commands/` is green (the
  worktree template).
- `mise x -- shellcheck repo/tools/git/scripts/check` reports nothing of
  severity warning or higher.
- Do not regenerate `cli/internal/source/testdata/toml-yq.golden`: U8 owns
  it. A failure of `TestTOMLMatchesYq` alone, on the line of
  `repo/tools/git/tools.toml`, is expected.

## Guardrails

- Do not touch `cli/`: U2 removes the engine rules.
- Delete with `rm`, never `git rm`.
- The check script runs with `bash` from the clone, with the JSON input on
  stdin (`docs/design/cli.md`, "The scripts of a tool").

## Commit

`feat: the git check script owns the branch rules and the version file form`
