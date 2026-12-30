# U4 — Docs

- **Read first:** "The command line", "The TUI", "The check of the TUI",
  "`config`" and "The JSON contract" of `docs/design/cli.md`.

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

> D4: It shows the message alone, for each finding. The path of a finding
> always comes from its message (findingPath of cli/internal/repo/repo.go), so
> no information goes. The field path of the JSON does not change. This
> reverses the form <path>: <message> of D24 of the plan
> 2026-12-29-tui-complete.

## Edits

1. **`docs/design/cli.md`** — the word `--` of D1, near the usage errors; each
   passage that says "`--json` anywhere in the arguments" (D2); the
   bullet of `Same as:` that names a value that starts with `-` (D3); the row
   `config set` of the subcommands; the findings of the check screen (D4).
2. **`docs/memory/decisions/2026-12-30-end-of-flags.md`** — D1 to D4, with the
   reversal of D4 and the rejected alternatives, in the form of the newest
   record of that folder.
3. Run `vwf:docs-sync` over the delta of the run, with each `DOCS FALSIFIED:`
   line. Return a QUESTION for a passage outside `owns`.

## Verification

- `grep -n 'that the command line cannot read' docs/design/cli.md` finds no
  line. The passage on the `bootstrap` of `[runner]`, which also speaks of an
  argument that starts with `-`, stays.
- `mise x -- mise run code:format --all` and
  `mise x -- mise run code:lint --all` are green.

## Guardrails

- Do not edit a plan folder, an older decision record, or the bootstrap section
  of `CLAUDE.md`.
- Write STE100 text, wrapped at 80 columns.

## Commit

`docs: the word -- ends the flags of a command`
