DECISION 2026-12-28 ★4 | repo:bootstrap, tree:cli/internal/core,
tree:cli/internal/tui | a dependency gets no `[tools.<name>]` table, and a
removal never deletes the table of a tool that the command does not name | alt
rejected: a marker key such as `auto = true`, a question after each removal,
the delete of an empty table

# A dependency has no table

The user ruled this in the plan interview of
`docs/plans/2026-12-28-tui-parity` on 2026-12-28. The full rulings are in the
`index.json` of that plan folder.

## The reversal (D5)

The rule was "`remove tool` also removes each dependency of a removed tool that
has a `[tools.<name>]` table and that no other selected tool needs". It is no
longer true: only a tool that the command names loses its table.

The reason: `add tool` wrote the same empty table for a named tool and for a
dependency. Thus the file did not show which tools the user selected, and a
removal could delete a tool that the user wanted. A dependency that was not
needed since before the command stayed in silence.

## The rulings, in short

- **No table (D4).** The user: "No table". `add tool` writes a table only for a
  tool that the command names, and `add pack` only for a member of the pack. A
  table thus means that the user selected the tool. A dependency with no table
  leaves the selection when no tool needs it.
- **Keep and tell (D5).** The user: "Keep and tell". The table of each other
  tool
  stays, and one line names each tool that no other tool needs, with the command
  that removes it.
- **The environments (D24).** The user: "Follow kotlin". A dependency with no
  table gets the environments of the tools that need it, not its own
  `default_envs`. Thus `add tool kotlin` gives `java` only `dev`.

There is no new key, no new format and no migration step. An old table of a
dependency stays, because no file shows which ones the user selected.

The rules are in `docs/design/cli.md` ("`add` and `remove`") and
`docs/design/mise.md` ("The environments of a mise tool").

## The rejected alternatives

- **A marker key, for example `auto = true`, with a new format.** The table
  itself can give the same information with no new key.
- **A question after each removal.** An agent has no terminal, and the user must
  answer again for each tool.
- **A question for each old table, or the delete of an empty table at once.** An
  empty table can be a selection of the user.
- **The own `default_envs` for a dependency, or `dev` and `ci` as the default of
  `kotlin` (D24).** The rule of the engine does not change for one tool.
