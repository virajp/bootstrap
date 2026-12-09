# U5 — 1password contributes to the ssh-agent feature and examines its socket

- **Read first:** `macos/tools/1password/tools.toml` and its `files/`, top to
  bottom, before editing.
- **Lazy-load:** `docs/design/tools.md` (the `default-<feature>` script: its
  input and its JSON output, written by the engine folder),
  `cli/internal/scripts/scripts.go` (the scripts run with bash).

## Ruling

> D2: [contributes.mise.features.ssh-agent.<tool>] socket = "<path, ~
> allowed>" and sign_program = "<path>" for an SSH agent.

> D7: Each ssh-agent contribution gives socket and sign_program.

> D10: scripts/default-ssh-agent of 1password and of bitwarden runs at each
> sync when the tool is the ssh-agent pick. It examines that the socket of
> the tool is a socket (test -S). With no socket it prints an error: the
> agent is off, and the setting of the app that turns it on. Else it prints
> nothing. It changes nothing.

> D19 (f) The scripts default-ssh-agent have no Synced from bootstrap header
> (a script is never copied); they get a purpose comment.

## Edits

1. **`macos/tools/1password/tools.toml`** — remove `[contributes.ssh]` and
   the `gpg.ssh.program` line of `[contributes.git]` (keep
   `[contributes.git.skill.lines]`). Add
   `[contributes.mise.features.ssh-agent.1password]` with `socket =
   "~/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock"` and
   `sign_program = "/Applications/1Password.app/Contents/MacOS/op-ssh-sign"`.
   Update the comment at the top.
2. **`macos/tools/1password/scripts/default-ssh-agent`** (new, mode 755) — a
   bash script with the shebang `#!/usr/bin/env bash` and a purpose
   comment, with no `Synced from bootstrap` header (D19 f). It reads nothing
   from stdin (it
   may discard it), examines `test -S "$HOME/Library/Group
   Containers/2BUA8C4S2C.com.1password/t/agent.sock"`, and with no socket
   prints one JSON object: `{"errors": ["the 1Password SSH agent is off: in
   1Password, open Settings > Developer and turn on Use the SSH agent"]}`.
   Else it prints nothing and exits 0.

## Verification

- `bash -n macos/tools/1password/scripts/default-ssh-agent` passes, and
  `mise x -- mise run code:lint --all` (ShellCheck) is green.
- `HOME=$(mktemp -d) bash macos/tools/1password/scripts/default-ssh-agent
  </dev/null` prints the error object, and it parses with `jq .`.

## Guardrails

- Touch only `macos/tools/1password/`.
- The script changes nothing on the Mac and never stops: exit 0 in each case.
- Delete with `rm`, never `git rm`.

## Commit

`feat: let 1password give the ssh-agent feature and examine its socket`
