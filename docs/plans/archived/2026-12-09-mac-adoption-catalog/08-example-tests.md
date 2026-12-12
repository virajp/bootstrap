# U8 — The example values file and the macostools tests

- **Read first:** `macos/examples/macos.toml` and
  `e2e/macostools/macostools_test.go`, top to bottom, before editing.
- **Lazy-load:** the `tools.toml` files that U1 to U7 changed, `CLAUDE.md`
  ("Tests", the `e2e/macostools` paragraph), `e2e/internal/harness/`.

## Ruling

> D5: Flat values of [tools.git] with a forge prefix: <forge>_email,
> <forge>_auth_key, <forge>_signing_key, <forge>_match, <forge>_agent. A
> forge is selected when its email is set. email_github, email_gitlab and
> signing_key go.

> D7: Each ssh-agent contribution gives socket and sign_program.
> e2e/macostools examines the rule for each tool of macos/tools/.

> D1: A user pick is [tools.mise.defaults.features] in macos.toml.

> D3: The mise shell files export CHROME_EXECUTABLE only when a chromium
> pick exists; with no pick the variable is not set.

> D19 (i) The example values file gets a real public key line that U8
> generates with ssh-keygen -t ed25519 in a scratch folder (only the .pub line
> goes in the file; the private key is deleted), so ssh-keygen -l reads the
> rendered .pub.

> D20 (a): The example keeps ssh-agent = "1password". A real sync in a scratch
> HOME has no agent socket, so the default-ssh-agent script gives an error and
> exit 1. U8 adds a helper in e2e/macostools that accepts exit 1 only when the
> one error line is the line of the agent script, and uses it in each case
> that runs the real sync of the example (macostools_test.go,
> vorssaint_test.go, claude_test.go); a case with any other error still fails.

> D22 (c): The ssh -G test and the check of K2 run ssh -G on a copy of the
> rendered config with the Include lines removed, because OpenSSH reads ~ in
> Include from the user account, not from HOME.

> D24 (a): The CHROME_EXECUTABLE case with no Chromium tool selected also
> removes [tools.mise.defaults.features] chromium from its copy of the
> example. (e) The ssh -G checks match IdentityFile by the suffix
> /.ssh/github.com.pub, because ssh -G expands ~ to the home of the user
> account, not to HOME.

## Edits

1. **`macos/examples/macos.toml`** — `[tools.git]`: the forge values for
   both forges (`github_email`, `github_auth_key`, `github_signing_key`,
   `gitlab_email`, `gitlab_auth_key`), with public key lines that you generate
   (D19 i:
   `ssh-keygen -t ed25519 -N '' -C example -f <scratch>/k`, copy the `.pub`
   line, delete both files), and no old key. `[tools.mise.defaults.features]`:
   `chromium = "google-chrome"`
   and `ssh-agent = "1password"` (the example selects six Chromium browsers
   and both managers when it selects them, so it needs a pick). Select
   `bitwarden` when the example selects each tool of the passwords category;
   else keep the selection.
2. **`e2e/macostools/macostools_test.go`** —
   - `testGitEmail` (about :449-482) and its helpers (`emptyEmail`,
     `answer`, `oneSigner`): the forge model. Cases: only `github_email`
     (the identity file has only GitHub includeIf lines; gitlab.config is
     the header only); only `gitlab_email`; no email (the sync stops: the
     group needs one); a forge with an email and no auth key (code 2, the
     message of U3); `github_match = "folder"` (only the gitdir line); a
     forge with no signing key (no `gpgsign` in its file, no
     allowed_signers line).
   - A new test: each `[contributes.mise.features.ssh-agent.<tool>]` of
     each tool of `macos/tools/` has a non-empty `socket` and
     `sign_program` (D7).
   - A new test: the ssh config of the example has a `Host github.com`
     block before `Host *`, with `IdentityFile ~/.ssh/github.com.pub` and
     `IdentitiesOnly yes`; `ssh -G github.com -F <copy>` shows them (match
     `IdentityFile` by the suffix `/.ssh/github.com.pub`,
     D24 e), where `<copy>` is the rendered
     config with its `Include` lines removed (D22 c) (skip
     with one line when `ssh` is not on PATH).
   - A new test: the three mise shell files (`01b-mise.bash`,
     `01b-mise.zsh`, `06-mise.fish`) export `CHROME_EXECUTABLE` with the
     executable of the pick; with an
     `[overrides.mise.bootstrap.packages."brew-cask:google-chrome"] appdir =
     "/Applications"` the value starts with `/Applications/`; with no
     Chromium tool selected (and the `chromium` pick removed from the copy,
     D24 a) they have no `CHROME_EXECUTABLE` line (D3).
   - A helper (for example `checkSyncExit`) that accepts exit 0, or exit 1
     when the one error line of the run is the line of the 1Password
     `default-ssh-agent` script; use it in place of `checkExit(0)` after each
     `runReal` of the example in `macostools_test.go`, `vorssaint_test.go`
     and `claude_test.go` (D20 a).
   - Keep the `driftAllowed` and the missing-question (`ssh_vault`) cases.

## Verification

- `mise x -- go test ./e2e/macostools/` is green.
- `mise x -- go test ./e2e/mac/` is green.

## Guardrails

- Touch only the example and `e2e/macostools/`. A failure in a tool is a
  QUESTION for the unit that owns the tool; do not edit `macos/tools/`.
- Delete with `rm`, never `git rm`.

## Commit

`test: examine the forges, the agents and the picks of the Mac tools`
