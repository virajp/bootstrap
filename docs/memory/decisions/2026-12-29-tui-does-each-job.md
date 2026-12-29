DECISION 2026-12-29 ★4 | repo:bootstrap, tree:cli/internal/tui,
tree:cli/internal/core | the TUI does each job of the CLI except a first
adoption, and each rule stays in `core` | alt rejected: show and stop, a
read-only pane of the members, a stop when a migration waits, a rule in the TUI
that `core` does not have

# The TUI does each job of the CLI

The user ruled this in the plan interview of
`docs/plans/2026-12-29-tui-complete` on 2026-12-29. The full rulings are in the
`index.json` of that plan folder.

A person can do each job of `bootstrap` in `bootstrap tui` and
`bootstrap mac tui`, except a first adoption and the commands for agents and
scripts. Before this plan, a person had to leave the TUI for a sync with no
change, a migration, a check, an edit of the values, `add pack --exclude`, the
record of a complete pack, and a removal that needs a decision.

## The rule on the logic (D36)

The user: "TUI is simply another way of interacting with bootstrap. The business
logic doesn't change due to that."

Each rule on what is valid, what a change writes and what stops is in
`cli/internal/core` or below it. The CLI and the TUI use the same function and
the same message. The TUI decides only how it shows a thing, and which key does
it. When the TUI refuses a key because of its own screen, another way in the TUI
must give the same result. Thus the rules of `config set` and `config unset`
moved from `cli/internal/cli` to `core`.

## The three reversals

- **A stopped plan (D5).** The rule was "Show and stop" (D3 of the plan
  `2026-12-28-tui-parity`): the review showed the open items and the commands to
  run in a terminal. The user: "Keep, or by hand". `k` keeps an item. For
  another answer, the user changes the file and `r` plans again. The reason: the
  user had to leave the TUI and lost the change list.
- **The right pane of the tab Packs (D7).** The rule of 2026-11-13 was that this
  pane is read-only. The user: "On the member row". `space` on a member leaves
  it out of a pack that the change list adds. The reason: `add pack --exclude`
  had no other way in the TUI.
- **A migration at the start (D18).** The rule was that `tui` stops with code 2
  when `migrate` has a change to make. Now the TUI shows a pending migration
  step and applies it after a consent. The reason: after an update of the
  catalog, the TUI was of no use before a run of the CLI. The user limited this
  with "Adopted only" (D4): a first adoption stays with `bootstrap migrate`.

## The other rulings, in short

- **On Apply (D1).** An edit of a value joins the change list. The review shows
  it, and Apply writes it and syncs.
- **A new tab (D2).** The tab Config edits `repo.toml`, `releases.toml` and
  `packs.toml`, on the repo side only, because the Mac has no such files. `e` on
  a tool shows all its keys, on both sides (D3).
- **A key `c` (D6).** The check has its own screen, and examines the files on
  disk.
- **Add and remove (D8).** `p` on a pack changes its records on the projects. No
  tool leaves with a record.
- **A sync with no consent (D10).** With an empty change list, `r` and `enter`
  run the sync of `bootstrap sync`, which has no consent either.

The rules are in `docs/design/cli.md` ("The TUI").

## The rejected alternatives

- **Write an edit at once, with or without a sync (D1).** The change list is the
  one place that shows a change before it is written.
- **One tab for all keys, or `$EDITOR` (D2).** The keys of a tool are with the
  tool, and an editor knows no schema.
- **A first adoption in the TUI, or a start of the CLI from the TUI (D4).**
- **`$EDITOR` for a decision, or only the key `k` (D5).** Only `k` gives no way
  to another answer.
- **A migration with no question, or read-only mode with old values (D18).** A
  migration needs the consent of the user, and the TUI cannot read an old
  format.
- **A window or a key `x` for the members of a pack (D7).**
- **A copy of the config rules in the TUI (D19, D36).** Two copies become
  different: during the run, a copy of a rule of `add pack` in the TUI gave a
  wrong refusal.
- **A flag `--keep` of the CLI (D22).** The answers of the TUI go to the scripts
  in the variable `BOOTSTRAP_KEEP`, and an old engine never sets it.
