# U9 — Review: the engine, the library and all scripts

## Scope

This review covers U1 to U8: the branch delta since the branch base. It is
the first and only review unit. It sits after U8, the last unit that lands
runnable code (the Go engine, the guarded library `_migrate.py`, the format
steps, the tool steps, `upgrade:brew`, and the `before` and `check` scripts of
`homebrew`), and before the docs unit, as D38 records. The security half
looks first at the scripts that change consumer files (D32, S9): each path
guard of `_migrate.py`, each delete, the scratch copy and the Mac restore of
`cli/internal/migrate/`, and the hidden `bootstrap toml` command.
