# U3 — The tab Config of the Mac

- **Read first:** `cli/internal/tui/config.go`, `tui.go` (the tabs), `keys.go`,
  `toolkeys.go` and `detected.go`; "The files of `cli/`" of `docs/design/cli.md`
  for the update of a golden file.
- **Lazy-load:** `config_packs.go`, `change.go`, `review.go` and `form.go`.

## Ruling

> D7: A new config file MacValues of core, for the keys of macos.toml that are
> not of a tool: the paths ["config_repo"] and ["install", <key>, ...]. Its
> file is macos.toml, the same as ToolValues on the Mac, and its keys have no
> word before them. ToolValues stays the file of the tools.* keys, so each
> rule on the path of a tool stays as it is. The Mac side permits MacValues
> and ToolValues, and the repo side refuses MacValues. The CLI and the TUI use
> the same rules.

> D9: The same as an edit by hand. set takes a text that is not empty, writes
> the key as given, and examines no folder: the sync does. When the file had
> another value, set also prints: the links of $HOME into <old value> stop the
> next sync - it names each one, replace it by hand. A second line says: the
> link that holds macos.toml must point to the new folder, and the new folder
> must have the file. The sync makes each other link again when it is gone.
> The sync then stops with code 2, before any change, as today. In the TUI,
> the plan runs this check, so Apply writes nothing. One exception: the plan
> reads macos.toml from a temporary folder, so it does not see the link that
> holds macos.toml. When this is the only link, Apply writes the key through
> it, as an edit by hand does, and the sync then stops and names the link.
> unset removes the key, and the links stay.

> D13: Tools, Packs, Config and Detected, in this order, as on the repo side.
> The tab Config of the Mac has two groups. Config repo has the one row
> config_repo: e edits it, d unsets it, and n says Edit the row with e. Own
> packages has one row for each [install] entry of macos.toml, with e, n and
> d. The bottom pane, the marks, the review and the count of the changes work
> as on the repo side. The key m does nothing. This reverses the ruling of the
> plan 2026-12-29-tui-complete that the tab is for the repo side only.

> D14: A new row asks for the key, then for via and version. via has the
> choices of core: mise and each installer that a tool that is selected after
> the change list declares. The note of version says: for a mise tool, for
> example latest. The form of an entry of the file also has one field for each
> other property that the entry has, with the type of its value. A property
> that the entry does not have is a job for bootstrap mac config set or for a
> hand edit. key and via are necessary. A key that a row has already is
> refused. When the via of an entry is not one of the choices, for example a
> template, the field shows it as one more choice, and an Accept that keeps it
> changes nothing in the via. The rules of core then decide on the edit, as
> for the command.

> D15: A package that the user accepted on Detected shows as a new row in Own
> packages. e and d on it say Change it on the tab Detected, as for an
> accepted project. On Detected, a package whose key has an edit on the tab
> Config is refused with <key> is on the tab Config already, and the key a
> (accept all) skips it.

> D16: bootstrap mac config set or unset for each edit of the tab Config, and
> now also for each edit of a tool key on the tab Tools. The rules for the
> word -- and for a value that the command cannot read stay as they are.

## Edits

1. **`cli/internal/tui/tui.go`** — `sideTabs` gives the four tabs on the Mac.
2. **`cli/internal/tui/config.go`** — the groups of the side: the ones of today
   on the repo side, and the two of D13 on the Mac. `refreshConfig`,
   `configBottom`, `fileName`, `configLines`, the form, `newRow` and `removeRow`
   use the groups of the side. A field of the Mac groups has no schema key, so
   its type and its note come from the group or from its value. Put the rows of
   the Mac in a file of their own.
3. **`cli/internal/tui/detected.go`** — D15.
4. **`cli/internal/tui/toolkeys.go`** — `keyCommands` and `commandsOf` give the
   commands of the side (D16).
5. **`cli/internal/tui/keys.go`** — on the Mac, `m` is not a key of the tab
   Config.
6. **Tests and golden screens** — the tab with each group; `e`, `n` and `d` on
   a row; a new row with a key in use; an own package with one more property; a
   via that no selected tool gives; a package accepted on Detected and its row;
   the refusal on Detected and the key `a`; `Same as:` for each kind; the review
   and the count; and an Apply whose plan finds links into the old config repo
   and writes nothing. Correct the tests that expect three tabs on the Mac.

## Verification

- `mise x -- go -C cli test ./...` is green.
- `git diff --stat -- cli/internal/tui/testdata/screens`: each changed golden is
  a screen of the Mac side.
- `mise x -- mise run code:lint --all` is green.

## Guardrails

- The TUI holds no rule of its own on a value: `core` has each rule and each
  message of a refused value. The TUI decides only what it shows and its keys.
- Do not change the tab Config of the repo side.
- Do not edit a document: return a `DOCS FALSIFIED:` line.
- No test reads or writes the real `~/.config/bootstrap` or
  `~/.cache/bootstrap`.

## Commit

`feat: the tab Config of bootstrap mac tui`
