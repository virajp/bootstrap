# U3 — The own packs of a repository

- **Read first:** `cli/internal/values/values.go`, `cli/internal/cli/values.go`,
  `cli/internal/cli/catalog.go`, `cli/internal/source/{packs,source}.go`,
  `cli/internal/core/{plan,state}.go`, `cli/internal/tui/packs.go`.
- **Lazy-load:** `docs/design/bootstrap-config.md`,
  `docs/design/cli.md` ("The JSON contract").

## Ruling

> D6: In .config/bootstrap/packs.toml, repo side only, with the same
> [pack.<name>] form, no format key (another top-level key gives a warning and
> has no other effect), the header of the values files and no one-line rule: the
> engine takes the decoded tables, with the members in name order. The user
> agreed on this file. An own pack cannot be base and cannot use required. It
> can name catalog tools, catalog packs (pack:<name>) and other own packs.
> pack:<name> in a catalog pack is always the catalog pack; in an own pack it is
> the own pack first, but inside an own pack that has the same name it is the
> catalog pack. The own packs of a loop are not valid. Only add pack, config,
> describe, the TUI and check read the file; a sync does not read it, so a
> problem in it never stops a sync. A file that does not parse stops the config
> commands on a packs key and config show packs, and add pack of a name that is
> not in the catalog, with code 2; each other config command does not read the
> file; add pack of a catalog pack, describe, the TUI and check give a warning
> and go on with no own pack. An own pack that names an own pack that is not
> valid is not valid too. One pack that is not valid gives a warning and is left
> out; add pack of it stops with code 2, and config unset can remove it. When an
> own pack has the name of a catalog pack, the own pack wins, with one warning.
> The values keys packs.<name> of bootstrap config write it: config set
> packs.<name> '<JSON object>' writes one whole pack after the same checks and
> refuses the name of a catalog pack or of a tool; config unset packs.<name>
> removes it, and stops with code 2 when another own pack names it; config get
> packs, config get packs.<name> and config show packs read it. config show with
> no name prints the three files as today, without packs. An empty file is
> removed.

> D7: bootstrap catalog --json gives labels (an object, {} when none) for each
> pack and values (an object, {} when none) for each member; it still needs no
> repository and gives only the packs of the clone. bootstrap describe --json
> gets the key packs: the own packs of the repository in the same shape. The
> contract stays version 1, because the change only adds fields.

> D8: No file of repo/ or macos/ uses the new forms in this plan, save the
> header comments of the two packs files. The user approved: the engine lands
> first, then the release of bootstrap by hand, then
> docs/plans/2026-12-23-skill-tools-samples. An engine of today stops each sync
> with code 2 on a member value.

## Edits

1. **`cli/internal/values/values.go`** — the name and the path of `packs.toml`.
2. **`cli/internal/source/`, `cli/internal/selection/`** — read the own packs
   with
   the reader of the catalog packs, with the file name of the own file in each
   message, and join the two sets by the rule of D6.
3. **`cli/internal/core/`** — `add pack` finds an own pack. The dry run and the
   write give the same result.
4. **`cli/internal/cli/values.go`** — the file name `packs` for `get`, `set`,
   `unset` and `show`. A change of it needs no sync.
5. **`cli/internal/cli/catalog.go`** — `packs` in `describe --json`. `list` does
   not
   change: it shows the selected tools and no pack.
6. **`cli/internal/repo/`** — `check` gives a warning for each problem of the
   own
   file, and exits as it does with another warning.
7. **`cli/internal/tui/packs.go`** — show the own packs after the catalog packs.
8. **Tests.** `e2e/repo/config/`: set, get, show and unset of a pack, the
   refused
   names, and a value that is not an object. `e2e/repo/selection/`: `add pack`
   of
   an own pack, of an own pack that names a catalog pack, and of a name that
   both
   have. `e2e/repo/commands/catalog_test.go`: `describe --json` with and without
   own packs. A sync with a broken own file exits 0, and `check` warns.

## Verification

- `mise x -- go test ./...` in `cli/` is green.
- `mise x -- go test ./e2e/repo/config/ ./e2e/repo/selection/
  ./e2e/repo/commands/` is green.
- `mise x -- mise run code:format --all` is green.

## Guardrails

- The sync never reads, writes or removes the own file.

## Commit

`feat: a repository can have its own packs`
