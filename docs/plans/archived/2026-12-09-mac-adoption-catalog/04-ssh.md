# U4 — The ssh tool writes a Host block and a key file for each forge

- **Read first:** `macos/tools/ssh/tools.toml`,
  `macos/tools/ssh/files/.ssh/config.tmpl` and `config.identity.tmpl`, top
  to bottom, before editing.
- **Lazy-load:** `macos/tools/git/tools.toml` (the forge values of U3),
  `macos/tools/1password/tools.toml`, `macos/tools/orbstack/tools.toml` (the
  `includes` contribution, which stays).

## Ruling

> D6: The agent of a forge is <forge>_agent, else the ssh-agent pick of the
> mise tool (.all.mise.defaults.features.ssh-agent), else none. With an
> agent, its socket is .all.mise.features.ssh-agent.<agent>.socket. With
> none, ssh uses the macOS ssh-agent (SSH_AUTH_SOCK). A <forge>_agent that
> is not a key of .all.mise.features.ssh-agent stops the render with a
> message that names the candidates.

> D9: For each selected forge, before Host *: Host <host> with IdentityAgent
> "<socket>" (only when the forge has an agent), IdentityFile
> ~/.ssh/<host>.pub and IdentitiesOnly yes. ~/.ssh/github.com.pub and
> ~/.ssh/gitlab.com.pub always ship (perm 644): the auth key line of a
> selected forge, else only the header. Host* gets IdentityAgent from the
> ssh-agent pick of the mise tool, not from a contribution of the ssh tool.
> No private key file anywhere.

> D5: A forge is selected when its email (<forge>_email of [tools.git]) is
> set; <forge>_auth_key is its public key line.

> D19 (k) Verification greps of a folder use grep -rn.

## Edits

1. **`macos/tools/ssh/files/.ssh/config.tmpl`** — after `Include
   ~/.ssh/config.local` and before `Host *`: for `github.com` and
   `gitlab.com`, when `.all.git.<forge>_email` is set, the block of D9. The
   socket with `~` becomes `$HOME` as in the line of today
   (`regexp.Replace "^~" $.env.HOME`). In `Host *`, replace the
   `identity_agent` line: `IdentityAgent "<socket>"` of the ssh-agent pick,
   only when the pick is not empty.
2. **`macos/tools/ssh/files/.ssh/github.com.pub.tmpl`** and
   **`gitlab.com.pub.tmpl`** (new) — the header as comment lines, then the
   `<forge>_auth_key` of a selected forge, else nothing more.
3. **`macos/tools/ssh/tools.toml`** — two `[files]` entries for
   `.ssh/github.com.pub` and `.ssh/gitlab.com.pub`, `mode = "template"`,
   `perm = "644"`, `dir_perm = "700"`. Update the comment at the top: the
   tool reads the forge values of `git` and the ssh-agent pick of `mise`;
   `identity_agent` is not a contribution any more (`includes` stays).

## Verification

- With the header, `ssh-keygen -l -f <rendered .pub>` reads the key (U8's
  K2 run examines it). If ssh refuses the comment lines, report a QUESTION
  with the error text; do not drop the header.
- `grep -rn identity_agent macos/tools/ssh/` finds no line that reads
  `.config.identity_agent`.

## Guardrails

- Touch only `macos/tools/ssh/`. The git forge values are U3's; the mise
  picks are U1's.
- Never write or name a private key file.
- Delete with `rm`, never `git rm`.

## Commit

`feat: write an ssh Host block and a key file for each forge`
