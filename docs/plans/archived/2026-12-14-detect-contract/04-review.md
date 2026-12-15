# U4 — Review: the engine, the detect scripts and the e2e cases

## Scope

D9: one review unit over U1, U2 and U3: the branch delta since the branch base.
The engine and the detect scripts are runnable code that each consumer runs.
All covered units are edit units, so `/security-review` and the security
reviewer run alone. Pay attention to: each path of `projects` that the engine
refuses (absolute, `..`, not clean, not in `folders`) before it reaches a file
write of `--add`; the bash scripts quote each folder name (a space, a leading
`-`, a glob character); `jq_` gets no input that becomes code; a script never
reads outside the root; the engine names no tool or category
(`TestEngineNamesNoTool`).
