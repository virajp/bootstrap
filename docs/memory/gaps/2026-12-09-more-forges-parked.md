GAP 2026-12-09 ★1 | repo:bootstrap, tree:macos/tools/git, macos/tools/ssh,
plan:2026-12-09-mac-adoption-catalog | custom forge hosts and more than one
account on a forge | parked: when a user needs one

**Source** The planning of the Mac adoption on a used Mac, 2026-12-09. The
user said: "right now only these 2, we may add others (or custom) later" and
"One per forge".

The catalog folder gives `git` flat values for `github` and `gitlab` only
(`<forge>_email`, `_auth_key`, `_signing_key`, `_match`, `_agent`), and `ssh`
one `Host` block for each. A custom host (a self-hosted GitLab) or a second
account needs a new value model, possibly nested question keys in the engine.
