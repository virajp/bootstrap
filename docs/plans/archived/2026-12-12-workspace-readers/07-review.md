# U7 — Review: the helpers, the readers and their tests

## Scope

U1 to U6: the branch delta since the branch base. D14: the helpers and the
readers are runnable code that each consumer runs, so this review runs
`/code-review` and `/security-review` and the two reviewers. Pay attention
to: the glob rules match `projects.Glob` (D12 c); no ignored, submodule,
`.git`, `.config`, `node_modules` or `vendor` folder is ever a member (D8);
the reader contract of D9 (sorted members, the root never a member, exit 2
with one stderr line); `yq` and `git` are called with an argument list, never
through a shell, so a path with a space or a quote is safe; the import
preamble of D15; a test whose fake could pass for the wrong reason.
