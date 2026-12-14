# U5 — TestEngineNamesNoTool splits words, folds case and examines the git values

- **Read first:** `cli/internal/source/notools_test.go`,
  `repo/tools/git/tools.toml`, `macos/tools/git/tools.toml`.
- **Lazy-load:** `cli/internal/source/source.go` (`readTOML`, `Obj`).

## Ruling

> D8 (more): The user: "Yes, read the kinds prefixes". The second pass
> also reads the [kinds] prefixes of every tools.toml of macos/tools/ and
> fails a literal word that equals a prefix without its trailing : (for
> example brew, brew-cask, mas). Until the catalog folder lands no tool
> has [kinds], so this source is empty and does not count for the rule
> that the pass fails with no value at all (that rule holds for the git
> values).

> D8: "agree with the scope". Each word of a literal is tested whole and
> also split on - (a : already splits words). The allow entry mas of
> internal/core/packages.go goes. A second pass reads core_branch_candidates,
> [defaults] and [choices] of repo/tools/git/tools.toml and
> macos/tools/git/tools.toml (every string leaf and list item) and fails a
> literal word that equals one of these values, with the stop list remote,
> folder, both. Allow entries for main: internal/selection/repo.go,
> internal/macos/macos.go and internal/macos/plan.go (the Mac stage main),
> internal/core/clone.go (the branch of the clone of bootstrap itself). The
> word git stays a frame tool.

> D9: the test compares words without case (a tool name in any case fails).

> D1: U5 deletes the allow entries uv, pnpm and aube of
> internal/projects/projects.go if any of them is still there, and adds
> none.

## Edits

1. **`cli/internal/source/notools_test.go`** —
   - Test each word whole and each part of it split on `-`, both in lower
     case against the lower-case tool names. `englishWords` stays.
   - Delete the `mas` entry of `internal/core/packages.go`, and the entries
     of `internal/projects/projects.go` (`uv`, `pnpm`, `aube`) if they exist.
   - Add a second pass, `TestEngineNamesNoGitValue` or a second loop: read
     the two git `tools.toml` files with the reader of the package, collect
     the string leaves and list items of `core_branch_candidates`,
     `[defaults]` and `[choices]` (lower case), drop the stop list `remote`,
     `folder`, `both`, and fail each literal word (whole or a `-` part)
     that equals a value, outside its own allow map: `main` in
     `internal/selection/repo.go`, `internal/macos/macos.go`,
     `internal/macos/plan.go` and `internal/core/clone.go`, with a reason
     comment each. `oldform/oldform.go` and `oldform/folder.go` stay exempt
     in both passes. The pass also reads the `[kinds]` prefixes of every
     `macos/tools/*/tools.toml` and fails a word that equals a prefix
     without its trailing `:`. The pass fails when it finds no git value at
     all, so a moved key cannot make it pass empty; the kinds source can be
     empty until the catalog folder lands.
   - Update the header comment of the file to describe both passes.

## Verification

- In `cli/`: `mise x -- go test ./internal/source/ -run
  'TestEngineNamesNoTool|TestEngineNamesNoGitValue'` is green.
- Put the literal `"Homebrew"`, then `"develop"`, in a scratch copy of a
  non-test file, run the test, see it fail, and remove the literal again;
  report the two results in `DECIDED:`. The prefix `brew-cask` fails only
  after the catalog folder adds `[kinds]`; add a unit case of the kinds
  source with a fixture `tools.toml` in `t.TempDir()` instead.

## Guardrails

- Edit only `notools_test.go`. If a literal outside the allow lists fails,
  return a QUESTION that names it; do not add an allow entry the ruling
  does not name.
- Delete with `rm`, never `git rm`.

## Commit

`test: TestEngineNamesNoTool splits words, folds case and examines the git
values`
