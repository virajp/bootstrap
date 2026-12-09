GAP 2026-12-09 ★1 | repo:bootstrap, tree:macos/tools,
plan:2026-12-09-mac-adoption-catalog | SSH keys from the Secure Enclave,
FIDO2 and Secretive | parked: when a user needs one

**Source** The planning of the Mac adoption on a used Mac, 2026-12-09. The
user ruled that no private key file is supported, and that a key source is a
bootstrap tool of each manager.

The research: Secretive keeps keys in the Secure Enclave and has the socket
`~/Library/Containers/com.maxgoedjen.Secretive.SecretAgent/Data/socket.ssh`;
it needs a signing wrapper (`sign_program` is mandatory). macOS can make a
Secure Enclave key with `sc_auth create-ctk-identity` and the
`SecurityKeyProvider /usr/lib/ssh-keychain.dylib`, which leaves a reference
file in `~/.ssh`. FIDO2 keys need the Homebrew openssh. Each one is a new
tool that contributes to the `ssh-agent` feature of the `mise` tool, or a new
model for a provider with no agent.
