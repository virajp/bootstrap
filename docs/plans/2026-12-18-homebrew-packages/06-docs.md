# U6 — Docs

- **Read first:** each doc of the list below, top to bottom at the lines the
  facts section of `index.md` names, before editing. Read
  `docs/sync/index.md` before you change `docs/sync/migrate.md`, and
  `docs/setup/index.md` in full before you change it.
- **Lazy-load:** the unit files of U1–U4 and the branch delta
  (`git diff <branch base>..HEAD`), for the exact names that the units wrote.

## Ruling

D14: "docs/design/cli.md:56-57 says that each tool installs only through mise
([mise.tools], and the entries of [mise.bootstrap.packages] on the Mac). The
user confirmed the reversal: on the Mac, Homebrew installs each key of
[packages] through the Brewfile. U6 writes
docs/memory/decisions/2026-12-18-homebrew-installs-packages.md."

D5 (the AI prompt): the migration "must help user to migrate all existing brew
tools to this new model" (the user). D9: "docs/setup/index.md gets a Homebrew
requirement item beside the standalone mise item."

D16 (the scan with no terminal and no `--yes` adds nothing and exits 1): the
AI prompt item runs `mac migrate` on a terminal or with `--yes`.

Each other ruling D1–D18 as `index.json` records it.

## Edits

1. Run `/vwf:docs-sync` over the branch delta, and apply its findings, each
   `DOCS FALSIFIED:` line that U1–U4 returned, and the list "Docs that describe
   today's behaviour" of `index.md`.
2. **`docs/design/cli.md`** — 56-57: on the Mac, each tool installs through
   mise (`[mise.tools]`) or through Homebrew (the keys of `[packages]`, which
   the Brewfile of the `homebrew` tool lists). The package scan (980-1035):
   `[packages]`, the own `[packages]` of `macos.toml`, and the scan of
   `mac migrate` from format 2 (D20). 474-500 ("`migrate` before `sync`"):
   the D28 and D29 exception, a Mac `macos.toml` with no `format` key or with
   `format` below 3 stops `mac
   sync` with code 2 and "run bootstrap mac migrate"; also the row of `sync`
   at 129. The script kinds (1571 and the input list,
   D19):
   the `before` script. Each other line of the list.
3. **`docs/design/tools.md`** — The script list (30, 362): `before`. The
   `[kinds]` section (275-311): keys of `[packages]`, and `brew-tap:` of
   `homebrew`. `.packages` (863-913): read from `[packages]` and
   `[overrides.packages]`; add `.all_packages`. The `[packages]` table as a
   top-level key of a Mac `tools.toml`, refused on the repo side.
4. **`docs/design/mise.md`** — Remove the package keys from the mise render;
   the overrides of packages (510-552) become `[overrides.packages]`; the own
   config (400-418): own packages go in `[packages]`, not `[mise.*]`.
5. **`docs/design/mac.md`** — `format` is `3` (173, 182-196); the 2→3 old
   form and its scan; the first setup (304-358) with the `before` step and
   `--no-bootstrap`; 5-7, 60, 280, 306-307: `updateall` installs the packages
   with `brew bundle` in `upgrade:brew`; the Homebrew check of the `homebrew`
   tool beside the mise check (141-155). `[packages]` and
   `[overrides.packages]` in the table of `macos.toml`.
   5a. **`docs/design/bootstrap-config.md:817-840`** ("Older forms of the values
   file") — It describes `format = 2` as the current form, with a Mac example
   (`devtools`), and its table row says "No `format = 2`". On the Mac, the
   current form is `format = 3`, and a `format = 2` file is an old form that
   `mac migrate` moves (D5, D28, D29). The repo side keeps its own format.
6. **`docs/design/packs.md:175-176`** — Only when a line names the package
   installer.
7. **`docs/setup/index.md`** —
   - A Homebrew requirement item beside requirement 2 (127-139): Homebrew at
     `/opt/homebrew`, installed with the official `curl` command; the `check`
     script of `homebrew` stops the sync without it.
   - The first setup (19-24, 110-117, 326, 330): `brew bundle install` of the
     `before` script, with the packages of the init-stage tools only (D23), then
     `mise bootstrap --yes` for the files, the shells
     and the user.
   - The apps in `/Applications` (403-433):
     `[overrides.packages."brew-cask:<name>"] appdir`,
     the Brewfile `cask_args`, and that `upgrade:brew` uninstalls a cask that
     no tool lists.
   - The update list (451-527): under item 4, a paragraph in the form of the
     other migrate notes: "Homebrew now installs the packages from the Brewfile
     and the next `updateall` uninstalls each formula, cask and tap that the
     Brewfile does not list. If `macos.toml` has `format = 2`, do M77 of
     `docs/sync/migrate.md` before the dry run." The item tells the agent: run
     `bootstrap mac migrate` on a terminal (or with `--yes` after the user
     agrees), show the user each added `[packages]` line and selected tool,
     remove a line only on the user's word, run `brew bundle cleanup --file
     ~/.config/brewfile --formula --cask --tap` without `--force` after the
     sync and show its list, and only when the list is empty or the user
     accepts it, run `mise run updateall`. The preview is
     `brew bundle cleanup --file ~/.config/brewfile --formula --cask --tap <
     /dev/null`:
     without `--force` and with no terminal it lists, removes nothing and
     exits 1. Never answer its prompt on a terminal: a yes uninstalls.
   - 437-439, 517, 542: what `updateall` installs, and that it skips the
     cleanup after a sync error (D24).
8. **`docs/setup/tools.md`** — The packages passage (94-112): Homebrew, not
   mise, installs the packages from the Brewfile; the key forms with
   `brew-tap:`; the cleanup and that App Store apps and VS Code extensions are
   never uninstalled. The `### homebrew` section (953-1018): the Brewfile, the
   `check` and `before` scripts, `upgrade:brew`, no `brew:casks`, the kinds.
   The `### mas` and `### mise` sections. In each tool section, the line
   "**Mise sections:** `[mise.bootstrap.packages]`" becomes the line of
   `[packages]` in the form that the file uses for a top-level table, and the
   taps of `claude-status`, `orca` and `sill` are `brew-tap:` keys. Line 42:
   the own `[packages]` of `macos.toml`.
9. **`docs/setup/migrate-dotfiles.md`** — 404, 417-420: the first setup and
   the Homebrew requirement.
10. **`docs/sync/migrate.md`** — A new item `## M77: Homebrew installs the
    Mac packages` after M76, in the form of M72: the format 2 to 3 migrate,
    the scan, that `mac sync` and `updateall` stop with code 2 until
    `mac migrate` runs (D28), the review of the added lines, the cleanup
    preview, and the
    removal of the own `[mise.bootstrap.packages]` by `mac migrate`.
11. **`docs/memory/decisions/2026-12-18-homebrew-installs-packages.md`** — The
    decisions doc of D14, in the form of the other files of that folder: the
    old rule, the new rule, the reason (the user: `mise bootstrap packages` is
    unreliable), and D1–D10 in short.
12. **`CLAUDE.md`** — The test passages of `e2e/mac` and `e2e/macostools`:
    the `[packages]` names, the migrate scan cases, the `before` script cases,
    the Brewfile render assertion and the `check` and `before` cases of
    `homebrew`. Do not touch the synced bootstrap section at the top.
13. **`README.md`** — Only when docs-sync finds a passage.

## Verification

- `rg -n 'mise\.bootstrap\.packages|mise bootstrap packages|brew:casks' docs
  CLAUDE.md README.md --glob '!docs/plans/**' --glob '!docs/memory/**'`
  finds only the lines of `docs/sync/migrate.md` and `docs/setup/index.md` that
  describe the old form and its migration.
- `rg -n 'installs only through mise' docs/design` finds nothing.
- `mise x -- mise run code:format --all` exits 0.

## Guardrails

- Do not touch a file outside `owns`.
- Do not edit the synced section at the top of `CLAUDE.md` (between the
  bootstrap markers).
- Do not edit `docs/plans/**`.

## Commit

`docs: document the Homebrew packages, format 3 and the before script`
