# U7 — homebrew owns the /etc/shells block, and the shells contribute their paths

- **Read first:** the `tools.toml` of `homebrew`, `bash`, `zsh` and `fish`
  in `macos/tools/`, top to bottom, before editing.
- **Lazy-load:** `macos/tools/touchid-sudo/tools.toml` (a
  `[mise.bootstrap.files]` entry outside `$HOME`).

## Ruling

> D12: The homebrew tool owns one [mise.bootstrap.files."/etc/shells"] with
> id = "bootstrap" and a block of the paths that the shells contribute
> ([contributes.homebrew] shells = ["/opt/homebrew/bin/<shell>"]). mise keeps
> the other lines of the file and uses sudo for the change. The
> [mise.dotfiles] /etc/shells lines of bash, zsh and fish go. mise uses the
> most local declaration of one path as a whole, so only one tool declares
> /etc/shells.

> D19 (g) The /etc/shells block lists the shells in the order of the
> contributions (tool names); no sort.

Outside fact (Context7, `/jdx/mise`, `docs/bootstrap/files.md`): "Use `block`
and `id` instead of `source` or `content` to manage only a portion of a file.
mise inserts the block between marker comments named by the `id`."

> D20 (e): [mise.bootstrap.files."/etc/shells"] sets owner = "root", group =
> "wheel" and mode = "0644", as touchid-sudo sets them for sudo_local.

## Edits

1. **`macos/tools/homebrew/tools.toml`** — `[defaults] shells = []`. Add
   `[mise.bootstrap.files."/etc/shells"]` with `id = "bootstrap"`,
   `owner = "root"`, `group = "wheel"`, `mode = "0644"` (D20 e) and
   `block` a template: one line for each item of `.config.shells`, in the order
   of the list
   (D19 g).
   A comment: the Homebrew shells that the shell tools contribute; the
   change needs `sudo`, so the user runs `mise bootstrap` in a terminal.
2. **`macos/tools/bash/tools.toml`**, **`zsh/tools.toml`** and
   **`fish/tools.toml`** — remove the `[mise.dotfiles]`
   `/etc/shells/brew-<shell>`
   line (and its table header when it has no other key, and its comment).
   Add `[contributes.homebrew] shells = ["/opt/homebrew/bin/<shell>"]`. Add
   `homebrew` to `depends` when it is not there. fish keeps its `login_shell`
   and `[mise.bootstrap.user]`.
3. Update the comments at the top of the four files.

## Verification

- `grep -rn '/etc/shells' macos/tools/` finds the declaration of
  `homebrew` and comments only.
- U8 renders `conf.d/homebrew/mise.toml` with the block of the three shells.

## Guardrails

- Touch only the four tool folders.
- Keep `stage = "init"` of the shell tools.
- Delete with `rm`, never `git rm`.

## Commit

`feat: let homebrew own the /etc/shells block of the shells`
