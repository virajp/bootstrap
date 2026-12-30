# U4 — Review: the rename, the command and the tab

## Scope

U1, U2 and U3: the delta of the run since its branch base, with its own commits,
its merge resolutions and each file that conflicted in an update. The reason is
D17: the change lands runnable code that moves a values file and writes the
values of a Mac.

Examine with care: the step `macos/migrations/4.py` never loses a value, and
loses a comment only in the case that D4 names. The old rows of the manifest
never let the sync remove a file outside the config repo. A key or a value of
`mac config` never leaves `macos.toml`.
