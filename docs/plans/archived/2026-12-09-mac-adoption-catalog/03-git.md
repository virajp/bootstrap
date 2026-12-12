# U3 — The git tool gets flat forge values for GitHub and GitLab

- **Read first:** `macos/tools/git/tools.toml` and each template of
  `macos/tools/git/files/.config/git/` (`config.tmpl`, `identity.tmpl`,
  `github.config.tmpl`, `gitlab.config.tmpl`, `allowed_signers.tmpl`), and
  `macos/tools/git/files/.claude/skills/git-identity/`, top to bottom,
  before editing.
- **Lazy-load:** `macos/tools/1password/tools.toml` (the old
  `[contributes.git] gpg.ssh.program`), `macos/tools/cli/tools.toml`
  (`projects_dir`), `docs/design/tools.md` (`[questions]`, `group`,
  `optional`).

## Ruling

> D5: Flat values of [tools.git] with a forge prefix, for github and gitlab:
> <forge>_email, <forge>_auth_key (a public key line, mandatory for a
> selected forge), <forge>_signing_key (a public key line, optional),
> <forge>_match (remote, folder or both; the default both) and <forge>_agent
> (the name of a tool that gives ssh-agent; the default ""). A forge is
> selected when its email is set. The two email questions keep group =
> "email", so at least one forge is selected. name stays. email_github,
> email_gitlab and signing_key go.

> D6: The agent of a forge is <forge>_agent, else the ssh-agent pick of the
> mise tool (.all.mise.defaults.features.ssh-agent), else none. With an
> agent, its signing program is
> .all.mise.features.ssh-agent.<agent>.sign_program.
> With none, git uses the default ssh-keygen. A <forge>_agent that is not a
> key of .all.mise.features.ssh-agent stops the render with a message that
> names the candidates.

> D8: The files github.config and gitlab.config always ship; the file of a
> forge that is not selected holds only the header. For a selected forge,
> <forge>.config has [user] name, email, and with a signing key:
> user.signingkey = "key::<signing key>", commit.gpgsign = true, tag.gpgsign =
> true, and gpg.ssh.program = the sign_program of the agent when there is
> one. The identity file includes <forge>.config only for a selected forge:
> <forge>_match remote gives the hasconfig https and ssh lines, folder the
> gitdir:<projects_dir>/<host>/ line, both all three. The global config keeps
> gpg.format = ssh and the allowedSignersFile, and loses commit.gpgsign and
> gpg.ssh.program. allowed_signers has one line for each selected forge with
> a signing key.

> D19 (a) [tag] forceSignAnnotated = true moves from config.tmpl into
> <forge>.config, beside the signing key. (h) A template stop uses test.Fail
> of the template engine.

## Edits

1. **`macos/tools/git/tools.toml`** —
   - `[defaults]`: add `github_match = "both"`, `gitlab_match = "both"`,
     `github_agent = ""`, `gitlab_agent = ""`.
   - `[choices]`: `github_match` and `gitlab_match` = `["remote", "folder",
     "both"]`.
   - `[questions]`: remove `email_github`, `email_gitlab` and `signing_key`.
     Add `github_email` (the detect and texts of `email_github`, `group =
     "email"`, the note: give at least one email; a forge with an email is
     selected), `gitlab_email` (the texts of `email_gitlab`, `group =
     "email"`), `github_auth_key` and `gitlab_auth_key` (`optional = true`;
     the question: which SSH public key logs in to <Forge>, the full line;
     `detect = "ssh-add -L | head -n 1"` for github only),
     `github_signing_key` and `gitlab_signing_key` (`optional = true`; the
     question: which SSH public key signs your <Forge> commits; empty means
     no signing). No question for `_match` and `_agent`: the AI steps set
     them.
   - Update the comments at the top.
2. **`config.tmpl`** — remove the `[commit] gpgsign = true` lines and the
   `[gpg "ssh"] program` line that reads `.config.gpg.ssh.program`, and the
   `[tag] forceSignAnnotated = true` lines (D19 a). Keep
   `gpg.format = ssh` and `allowedSignersFile`.
3. **`identity.tmpl`** — `[user]` keeps `name` and `email = <github_email or
   gitlab_email>`, and loses `signingkey`. For each forge with an email:
   the `includeIf` lines of its `_match` (D8). A forge with an email and no
   `_auth_key` stops the render: `git: set <forge>_auth_key in [tools.git]
   of macos.toml`.
4. **`github.config.tmpl`** and **`gitlab.config.tmpl`** — with no email of
   the forge, only the header. Else `[user]` name, email, and with a signing
   key `signingkey = "key::<key>"`, `[commit] gpgsign = true`, `[tag]
   gpgsign = true` and `forceSignAnnotated = true`, and `[gpg "ssh"] program =
   "<sign_program>"` of the
   agent of D6. A `_agent` that `.all.mise.features.ssh-agent` does not have:
   `test.Fail` (D19 h) with `git: <forge>_agent is <x>, but no selected tool
   gives the
   ssh-agent feature with that name - the candidates are …`.
5. **`allowed_signers.tmpl`** — one line `<email> namespaces="git" <signing
   key>` for each forge with an email and a signing key.
6. **The git-identity skill** (`SKILL.md.tmpl`, `references/`) — the texts
   that name `email_github`, `email_gitlab` or `signing_key`: the new keys
   and the forge model.

## Verification

- `grep -rn 'email_github\|email_gitlab\|signing_key"' macos/tools/git/`
  finds no old key (the `<forge>_signing_key` names are expected).
- The templates parse: U8 renders them in `e2e/macostools`.

## Guardrails

- Touch only `macos/tools/git/`. The ssh Host blocks and the `.pub` files
  are U4's; the mise picks are U1's.
- Do not read `.config.gpg.ssh.program` any more: no tool contributes it
  after U5.
- Keep each `Synced from bootstrap` header; the forge file of an unselected
  forge is the header only.
- Delete with `rm`, never `git rm`.

## Commit

`feat: give the git tool one set of values for each forge`
