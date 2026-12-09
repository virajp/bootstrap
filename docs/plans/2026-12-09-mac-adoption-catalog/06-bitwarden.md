# U6 — bitwarden gets a build value, the ssh-agent feature and a signing wrapper

- **Read first:** `macos/tools/bitwarden/tools.toml` and
  `macos/tools/1password/tools.toml` (the model), top to bottom, before
  editing.
- **Lazy-load:** `macos/tools/google-chrome/tools.toml` (a template package
  key with `[choices]`), `macos/tools/claude/tools.toml` (a file with `perm =
  "755"`), `docs/design/tools.md` (the contribution templates and the
  `default-<feature>` script, written by the engine folder).

## Ruling

> D11: bitwarden gets a value build = "cask" with [choices] build =
> ["cask", "app-store"]. The package key is brew-cask:bitwarden or
> mas:1352778147. The socket is ~/.bitwarden-ssh-agent.sock (cask, the .dmg
> build) or
> ~/Library/Containers/com.bitwarden.desktop/Data/.bitwarden-ssh-agent.sock
> (app-store). The tool ships ~/.local/bin/bitwarden-ssh-sign (perm 755), a
> template that sets SSH_AUTH_SOCK to the socket of the build and runs
> ssh-keygen with the same arguments; sign_program is that path. User,
> 2026-12-09: 'yes, ship the wrapper'; 'the wrapper must adopt if Bitwarden
> is already installed'; 'yes, add the build value'.

> D2, D7: [contributes.mise.features.ssh-agent.bitwarden] socket and
> sign_program; both are mandatory.

> D10: scripts/default-ssh-agent examines that the socket of the tool is a
> socket (test -S). With no socket it prints an error: the agent is off, and
> the setting of the app that turns it on. Else it prints nothing.

> D19 (e) The source bitwarden-ssh-sign.tmpl has mode 755, as the other
> shebang templates. (f) The scripts default-ssh-agent have no Synced from
> bootstrap header; they get a purpose comment.

## Edits

1. **`macos/tools/bitwarden/tools.toml`** —
   - `depends = [ "ssh", "git" ]`, as `1password`.
   - `[defaults] build = "cask"` and `[choices] build = ["cask",
     "app-store"]`, with a comment: the build that is on the Mac.
   - `[mise.bootstrap.packages]`: one template key, `mas:1352778147` for
     `app-store`, else `brew-cask:bitwarden`, value `"latest"`.
   - `[contributes.mise.features.ssh-agent.bitwarden]`: `socket` a template
     on `.config.build` (the two paths of D11, with `~`), `sign_program =
     "~/.local/bin/bitwarden-ssh-sign"` written with the absolute form that
     git needs: use `<% .env.HOME %>/.local/bin/bitwarden-ssh-sign`.
   - `[files.".local/bin/bitwarden-ssh-sign"]`: `mode = "template"`, `perm =
     "755"`, `source = ".local/bin/bitwarden-ssh-sign.tmpl"`.
   - `[contributes.git.skill.lines]` `bitwarden = "Bitwarden: its SSH agent
     holds the keys, and ~/.local/bin/bitwarden-ssh-sign signs."`
   - A comment at the top: the build, the agent setting, the wrapper.
2. **`macos/tools/bitwarden/files/.local/bin/bitwarden-ssh-sign.tmpl`**
   (new, mode 755, D19 e) — `#!/usr/bin/env bash`, the header as comment lines,
   then
   `SSH_AUTH_SOCK="<socket of the build, $HOME form>" exec ssh-keygen "$@"`.
   Use `/usr/bin/ssh-keygen` (the system ssh-keygen; no Homebrew path).
3. **`macos/tools/bitwarden/scripts/default-ssh-agent`** (new, mode 755) —
   as the script of `1password` (a purpose comment, no header, D19 f), for
   the socket of the build. The script gets
   the values of the tool as JSON on stdin; read `build` from it with `jq -r
   '.values.build // "cask"'` (examine the input shape in
   `cli/internal/scripts/scripts.go` and use its key names). The error: `the
   Bitwarden SSH agent is off: in Bitwarden, open Settings > App settings
   and turn on Enable SSH agent`.

## Verification

- `bash -n` passes for the script and the rendered wrapper, and ShellCheck
  (`mise x -- mise run code:lint --all`) is green.
- The script with an empty `HOME` and each build prints the error object,
  and it parses with `jq .`.

## Guardrails

- Touch only `macos/tools/bitwarden/`.
- The script changes nothing and exits 0 in each case.
- Delete with `rm`, never `git rm`.

## Commit

`feat: let bitwarden give the ssh-agent feature with a signing wrapper`
