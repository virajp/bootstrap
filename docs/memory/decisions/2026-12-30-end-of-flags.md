DECISION 2026-12-30 ★3 | repo:bootstrap, tree:cli/internal/cli,
tree:cli/internal/core, tree:cli/internal/tui | the first word `--` ends the
flags of each command, and the check screen shows the message of a finding alone
| alt rejected: a rule for `config set` only, a flag `--value`, a search of all
words for `--json`, the path before the message

# The word -- ends the flags of a command

The user ruled this in the plan interview of
`docs/plans/2026-12-30-tui-small-gaps`. The full rulings are in the `index.json`
of that plan folder.

Before this plan, the command line read each word that starts with `-` as a
flag. Thus `config set` could not take a value such as `-3`, and the TUI showed
no command for it.

## The rulings

- **The end of the flags (D1).** The first word `--` ends the flags of each
  command. Each word after it is a name, a key or a value, also when it starts
  with `-`. A flag that needs a value and has the `--` after it stops with
  `<flag> needs a value`. A `--` that is the last word has no effect. A command
  that takes no argument refuses a word after the `--`, and a `--` before the
  command word is not a command. The hidden command `toml` does not change.
- **The search for `--json` (D2).** The search in `Run` stops at the first word
  `--`, so a later `--json` is text.
- **`Same as:` (D3).** The TUI shows `bootstrap config set <key> -- <value>`,
  with the `--` only when the text of the value starts with `-`. `CommandText`
  gives the text, and `commandsOf` adds the `--`.
- **The check screen (D4).** It shows the message of each finding alone. The
  path of a finding always comes from its message (`findingPath` of
  `cli/internal/repo/repo.go`), so no information goes. The field `path` of the
  JSON does not change.

A decision of the run: `toml` is the exception of D1, so for `toml` the search
for `--json` (D2) reads all the words, as before.

## The reversal

D4 reverses the form `<path>: <message>` of the check screen, a part of D24 of
the plan `2026-12-29-tui-complete`. The reason: the screen showed the path of a
finding two times.

The rules are in `docs/design/cli.md` ("The command line", "The TUI", "The check
of the TUI" and "The JSON contract").

## The rejected alternatives

- **A rule for `config set` only (D1).** The parser is one function for all
  commands, and `--` is the usual form of a command line.
- **A flag `--value` (D1).** It is a second form for the same value.
- **A search of all words for `--json` (D2).** A value `--json` would change the
  output.
- **No line in `Same as:` (D3).** A command does it now.
- **The `--` in each command of `Same as:` (D3).** It is more to read with no
  gain.
- **The path before the message when the message does not have it (D4).** That
  case is not possible.
- **A message with no path in `repo` (D4).** It changes the CLI and the JSON.
