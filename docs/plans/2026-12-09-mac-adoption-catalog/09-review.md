# U9 — Review: the tools, the scripts, the wrapper and the tests

## Scope

U1 to U8: the branch delta since the branch base. D17: the folder lands
runnable files (the two `default-ssh-agent` scripts and the
`bitwarden-ssh-sign` wrapper) and the git and ssh config that git and ssh
run with, so this review runs `/code-review` and `/security-review` and the
two reviewers. Pay attention to: no private key file and no secret in a
rendered file (D9); the order of the Host blocks before `Host *` and
`IdentitiesOnly yes` (D9); the agent and signing program of each forge (D6);
the includeIf lines of each `_match` value (D8); the wrapper quotes `"$@"`
and sets only `SSH_AUTH_SOCK` (D11); the scripts change nothing and exit 0
(D10); `CHROME_EXECUTABLE` set only by the `mise` tool (D3); the
`/etc/shells` block keeps the other lines of the file (D12); a template that
renders an empty value where git or ssh expects one.
