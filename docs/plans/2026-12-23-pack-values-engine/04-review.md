# U4 — Review: the engine change

The review of the range of U1, U2 and U3.

## Ruling

> D9: Yes, one, after U3: the change lands runnable Go code that writes the
> values files of each consumer.

> D10: teams, the default. The Go units run in sequence, because they edit the
> same packages.

Give special attention to these points: the write of a list into `tools.toml`
keeps comments and other keys; a condition with a `{name}` cannot ship a file
for
another project; the dry run and the write agree; an old string `when` keeps its
result.
