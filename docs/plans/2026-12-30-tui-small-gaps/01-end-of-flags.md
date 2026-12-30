# U1 — The word -- ends the flags

- **Read first:** `parse`, `Run`, `Usage` and `argsOf` of
  `cli/internal/cli/cli.go`; `CommandText` of `cli/internal/core/effect.go`;
  `commandsOf` of `cli/internal/tui/toolkeys.go`.

## Ruling

> D1: The word -- ends the flags of each command. Each word after it is a
> name, a key or a value, also when it starts with -. The first word -- of the
> arguments always ends the flags, also right after a flag that needs a value:
> that flag then stops with <flag> needs a value. A -- that is the last word
> has no effect. A command that takes no argument refuses a word after the --
> with the message of today. A -- before the command word stays the error of
> today, -- is not a command. The hidden command toml does not change.

> D2: No. The search for --json in Run stops at the first word --, so a later
> --json is text.

> D3: bootstrap config set <key> -- <value>, with the -- only when the text of
> the value starts with -. CommandText gives the first text that config set
> reads as the value, also one that starts with -, and no text with a space
> before it. The function that builds the command (commandsOf) adds the --.

> D8: Neither shows it. The usage line of each command (argsOf, configUsage)
> and the hint use: bootstrap add tool <names> stay as they are. The help has
> the one line on --, and each usage error points to the help.

## Edits

1. **`cli/internal/cli/cli.go`** — `parse` and the search of `Run` obey D1 and
   D2. The help gets one line for `--` in the group of the flags: it ends the
   flags, for a value that starts with `-`.
2. **`cli/internal/core/effect.go`** — `CommandText` obeys D3. Correct its
   comment.
3. **`cli/internal/tui/toolkeys.go`** — `commandsOf` adds the `--` (D3).
   Correct the comment of `keyCommands` when it is no longer true.
4. **Tests.**
   - `cli/internal/cli/grammar_test.go`: `--` before a value that starts with
     `-`; a flag before the `--`; a `--json` after the `--` (no envelope); a
     `--`
     right after a flag that needs a value; a last `--`; a command with no
     argument and a word after the `--`.
   - `TestCommandText`: the text of a negative number and of `-x` is the value
     itself, for example `-3`. Remove the check that no text starts with `-`.
   - `TestFieldsDash`: the bottom pane shows
     `Same as: bootstrap config set tools.hobb.limit -- -3`. Correct its
     comment.
   - `e2e/repo/config/config_test.go`: with the tool `github` selected,
     `config set tools.github.min_age -- -3` writes `min_age = -3`, and
     `config get tools.github.min_age` gives -3. The case runs no sync.

## Verification

- `mise x -- go -C cli test ./internal/cli/ ./internal/core/ ./internal/tui/`
  is green, except a failure in a file that U2 owns.
- `mise x -- go test ./e2e/repo/config/` is green.
- `mise x -- mise run code:lint --all` is green.

## Guardrails

- Do not change `check.go`, `config_test.go` of core or a golden file: U2 owns
  them.
- Do not change a rule on what a value can be: only the command line changes.
- Each message for a wrong flag before the `--` stays as it is.

## Commit

`feat: the word -- ends the flags of a command`
